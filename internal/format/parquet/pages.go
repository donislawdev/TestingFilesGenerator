package parquet

import (
	"encoding/binary"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// pageRows is the most rows a page holds. A page is made in memory before it is
// written, because its size stands in front of it.
const pageRows = 8192

// part is what one page holds: n rows of the column c from row at of a group,
// counted from zero. first is the rows of the file before that group, and tail
// how much longer the last text of the page is.
type part struct {
	*table
	c                         *column
	group, first, at, n, tail int64
}

// card is which of the eight values of the column a row of the group has. The
// first row of the file has the first value whatever the seed, so the smallest
// file has one size.
func (p *part) card(row int64) int64 {
	block := p.group<<32 | row/deck
	from := core.Drawn(p.seed, block, p.c.shuffled, 4*deck)
	step, start := from/deck*2+1, from%deck
	if block == 0 {
		start = 0
	}
	place := (row*step + start) % deck
	return place ^ place>>1
}

// has is whether a row has a value in the column, by the card of the row.
func (p *part) has(card int64) bool {
	return !p.c.optional || p.nulls == noNulls || p.nulls == someNulls && card < deck-missing
}

// extent is what the rows of a page take: how many of them have a value,
// and the bytes of their texts without the lengths in front.
type extent struct{ values, text int64 }

func (e *extent) add(o extent, times int64) {
	e.values += o.values * times
	e.text += o.text * times
}

// ofCard is one row with this card.
func (p *part) ofCard(card int64) extent {
	if !p.has(card) {
		return extent{}
	}
	e := extent{values: 1}
	if texts := p.c.texts; len(texts) > 0 {
		e.text = int64(len(texts[card%int64(len(texts))]))
	}
	return e
}

func (p *part) extent() extent {
	if p.c.shuffled == 0 {
		return extent{values: p.n}
	}
	var whole, out extent
	for card := range int64(deck) {
		whole.add(p.ofCard(card), 1)
	}
	out.add(whole, p.n/deck)
	for row := p.at + p.n/deck*deck; row < p.at+p.n; row++ {
		out.add(p.ofCard(p.card(row)), 1)
	}
	return out
}

// eighths is how many whole eights hold n.
func eighths(n int64) int64 { return (n + 7) / 8 }

// indexWidth is the bits that point at one of eight values.
const indexWidth = 3

// pageSize is the bytes of the page. appendTo makes the page itself, and a guard
// makes files of every size, so the two cannot drift apart unseen.
func (p *part) pageSize() int64 {
	c, e, size := p.c, p.extent(), p.tail
	if c.optional {
		size += 4 + p.levelSize()
	}
	switch {
	case c.dictionary && e.values == 0:
		return size + 1
	case c.dictionary:
		return size + 1 + varintSize(runHead(e.values)) + eighths(e.values)*indexWidth
	case c.physical == boolean:
		return size + eighths(p.n)
	case c.physical == byteArray:
		size += e.text + 4*e.values
		if c.numbered {
			size += numberWidth * e.values
		}
		return size
	}
	return size + e.values*c.width
}

// appendTo adds the page to dst.
func (p *part) appendTo(dst []byte) []byte {
	c := p.c
	if c.optional {
		start := len(dst)
		dst = p.levels(append(dst, 0, 0, 0, 0))
		binary.LittleEndian.PutUint32(dst[start:], uint32(len(dst)-start-4))
	}
	switch {
	case c.dictionary:
		return p.pointers(dst)
	case c.physical == boolean:
		return p.flags(dst)
	}
	for row := p.at; row < p.at+p.n; row++ {
		card := int64(0)
		if c.shuffled != 0 {
			card = p.card(row)
		}
		if !p.has(card) {
			continue
		}
		if c.physical != byteArray {
			dst = p.spoil.value(c, p.first+row, c.fixed(dst, p.seed, p.first+row+1))
			continue
		}
		longer := int64(0)
		if row == p.at+p.n-1 {
			longer = p.tail
		}
		dst = p.text(dst, card, p.first+row+1, longer)
	}
	return dst
}

// text is the value of a column of text in row n of the file, with its length in
// front and longer more bytes of words behind it.
func (p *part) text(dst []byte, card, n, longer int64) []byte {
	c := p.c
	value := c.texts[card%int64(len(c.texts))]
	size := int64(len(value)) + longer
	if c.numbered {
		size += numberWidth
	}
	dst = binary.LittleEndian.AppendUint32(dst, uint32(size))
	start := len(dst)
	dst = append(dst, value...)
	if c.numbered {
		dst = entryfile.Padded(append(dst, ' '), core.Drawn(p.seed, n, drawNumber, 1_000_000), numberWidth-1)
		p.spoil.note(n, dst[start:])
	}
	if longer > 0 {
		dst = core.AppendFiller(append(dst, ' '), entryfile.Words(), longer-1, nil)
	}
	return dst
}

// runHead is the number in front of a run of values packed in eights.
func runHead(values int64) uint64 { return uint64(eighths(values)<<1 | 1) }

// packedRun is the head of such a run.
func packedRun(dst []byte, values int64) []byte { return binary.AppendUvarint(dst, runHead(values)) }

// levelSize is the bytes of the levels.
func (p *part) levelSize() int64 {
	if p.nulls != someNulls {
		return varintSize(uint64(p.n<<1)) + 1
	}
	return varintSize(runHead(p.n)) + eighths(p.n)
}

// levels says which rows have a value, one bit each. When all of them do or none
// does, it is one run that says so once.
func (p *part) levels(dst []byte) []byte {
	if p.nulls != someNulls {
		return append(binary.AppendUvarint(dst, uint64(p.n<<1)), flag(p.nulls == noNulls))
	}
	return packed(packedRun(dst, p.n), 1, p.n, func(i int64) (uint32, bool) {
		return uint32(flag(p.has(p.card(p.at + i)))), true
	})
}

// pointers is a page that points at the values in the dictionary.
func (p *part) pointers(dst []byte) []byte {
	dst = append(dst, indexWidth)
	values := p.extent().values
	if values == 0 {
		return dst
	}
	return packed(packedRun(dst, values), indexWidth, p.n, func(i int64) (uint32, bool) {
		card := p.card(p.at + i)
		return uint32(card % int64(len(p.c.texts))), p.has(card)
	})
}

// flags is a page of yes and no, one bit each.
func (p *part) flags(dst []byte) []byte {
	return packed(dst, 1, p.n, func(i int64) (uint32, bool) {
		return uint32(core.Drawn(p.seed, p.first+p.at+i+1, drawActive, 2)), true
	})
}

// packed adds a number of so many bits for each of n rows that has one, the
// first in the lowest bits. They come in eights, so the last eight is filled up
// with zeros.
func packed(dst []byte, width int, n int64, value func(i int64) (bits uint32, has bool)) []byte {
	held, kept, count := uint32(0), 0, 0
	add := func(bits uint32) {
		held |= bits << kept
		kept += width
		count++
		for kept >= 8 {
			dst = append(dst, byte(held))
			held >>= 8
			kept -= 8
		}
	}
	for i := range n {
		if bits, has := value(i); has {
			add(bits)
		}
	}
	for count%8 != 0 {
		add(0)
	}
	return dst
}

// dictionaryPage is the values of a column of text once each.
func dictionaryPage(dst []byte, c *column) []byte {
	for _, value := range c.texts {
		dst = append(binary.LittleEndian.AppendUint32(dst, uint32(len(value))), value...)
	}
	return dst
}

// dictionarySize is the bytes of that page.
func dictionarySize(c *column) int64 {
	n := int64(0)
	for _, value := range c.texts {
		n += 4 + int64(len(value))
	}
	return n
}
