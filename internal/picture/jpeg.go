package picture

import (
	"encoding/binary"
	"math/bits"
)

// Writing a JPEG: one pass over the picture from the top (baseline, ITU-T T.81),
// which is what every program reads. A file that shows itself in ever finer
// passes came out no smaller once the codes were made for the picture.

// The markers written, each after a full byte.
const (
	markerStart  = 0xD8
	markerEnd    = 0xD9
	markerApp0   = 0xE0
	markerApp2   = 0xE2
	markerTables = 0xDB
	markerFrame  = 0xC0
	markerCodes  = 0xC4
	markerScan   = 0xDA
)

// Encode is the file of a trial. profile is the colour profile it carries, or
// nothing for a picture in the colours every screen is made for.
func (c *Coefs) Encode(t *Trial, profile []byte) []byte {
	head := c.head(t)
	out := make([]byte, 0, int(t.Bytes)+len(profile)+256)
	out = append(out, head[:2]...)
	out = append(out, jfif...)
	out = appendProfile(out, profile)
	out = append(out, head[2+len(jfif):]...)
	w := &bitWriter{out: out}
	c.each(t.tables, t.pricedBy, func(kind, first int, block *[64]int16) {
		w.first(t.books.first[kind], first)
		w.rest(t.books.rest[kind], block)
	}, nil)
	return append(w.done(), 0xFF, markerEnd)
}

// jfif says the pixels are square and how large they are printed is unknown.
var jfif = []byte{0xFF, markerApp0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1, 0, 1, 0, 0}

// head is everything before the picture itself.
func (c *Coefs) head(t *Trial) []byte {
	out := append([]byte{0xFF, markerStart}, jfif...)
	kinds := c.kinds()
	for _, kind := range kinds {
		table := t.tables.Light
		if kind == 1 {
			table = t.tables.Colour
		}
		part := []byte{byte(kind)}
		for _, v := range table {
			part = append(part, byte(v))
		}
		out = segment(out, markerTables, part)
	}
	frame := []byte{8}
	frame = binary.BigEndian.AppendUint16(frame, uint16(c.H))
	frame = binary.BigEndian.AppendUint16(frame, uint16(c.W))
	frame = append(frame, byte(len(c.parts)))
	scan := []byte{byte(len(c.parts))}
	for i, p := range c.parts {
		kind := byte(min(i, 1))
		frame = append(frame, byte(i+1), byte(p.each<<4|p.each), kind)
		scan = append(scan, byte(i+1), kind<<4|kind)
	}
	out = segment(out, markerFrame, frame)
	for _, kind := range kinds {
		out = segment(out, markerCodes, codesPart(byte(kind), t.books.first[kind]))
		out = segment(out, markerCodes, codesPart(0x10|byte(kind), t.books.rest[kind]))
	}
	return segment(out, markerScan, append(scan, 0, 63, 0))
}

func codesPart(id byte, b *codebook) []byte {
	part := append([]byte{id}, b.perLength[1:]...)
	return append(part, b.symbols...)
}

func segment(out []byte, marker byte, part []byte) []byte {
	out = append(out, 0xFF, marker)
	out = binary.BigEndian.AppendUint16(out, uint16(len(part)+2))
	return append(out, part...)
}

// profileName stands before every piece of a colour profile in a JPEG
// (ICC.1:2022, annex B.4).
const profileName = "ICC_PROFILE\x00"

// appendProfile adds a colour profile, in as many pieces as it takes: a segment
// holds less than 64 KB.
func appendProfile(out, profile []byte) []byte {
	const most = 65533 - len(profileName) - 2
	pieces := (len(profile) + most - 1) / most
	if pieces > 255 {
		return out
	}
	for i := range pieces {
		piece := profile[i*most : min((i+1)*most, len(profile))]
		part := append([]byte(profileName), byte(i+1), byte(pieces))
		out = segment(out, markerApp2, append(part, piece...))
	}
	return out
}

// bitWriter gathers codes into bytes. A full byte in the picture is followed by
// a zero, so it is not taken for a marker.
type bitWriter struct {
	out   []byte
	held  uint64
	count uint
}

func (w *bitWriter) put(value uint32, n uint8) {
	w.held = w.held<<n | uint64(value)
	w.count += uint(n)
	for w.count >= 8 {
		w.count -= 8
		b := byte(w.held >> w.count)
		w.out = append(w.out, b)
		if b == 0xFF {
			w.out = append(w.out, 0)
		}
	}
}

// symbol writes a code and the bits that follow it: the number itself, and one
// less than nought as what is one step under it.
func (w *bitWriter) symbol(b *codebook, s uint8, v int, size int) {
	w.put(uint32(b.code[s]), b.length[s])
	if size == 0 {
		return
	}
	if v < 0 {
		v--
	}
	w.put(uint32(v)&(1<<size-1), uint8(size))
}

func (w *bitWriter) first(b *codebook, v int) {
	size := bits.Len(uint(abs(v)))
	w.symbol(b, uint8(size), v, size)
}

func (w *bitWriter) rest(b *codebook, block *[64]int16) {
	run := 0
	for _, v := range block[1:] {
		if v == 0 {
			run++
			continue
		}
		for ; run > 15; run -= 16 {
			w.symbol(b, symbolSixty, 0, 0)
		}
		size := bits.Len16(uint16(absolute(v)))
		w.symbol(b, uint8(run<<4|size), int(v), size)
		run = 0
	}
	if run > 0 {
		w.symbol(b, symbolEnd, 0, 0)
	}
}

// done fills the last byte up with ones, as the standard asks.
func (w *bitWriter) done() []byte {
	if w.count > 0 {
		w.put(1<<(8-w.count)-1, uint8(8-w.count))
	}
	return w.out
}
