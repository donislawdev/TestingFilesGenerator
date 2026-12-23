package nacha

import (
	"sort"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

const (
	// width is the characters of a record without its line ending.
	width = 94
	// blocking is the records of a block.
	blocking = 10
	// titleWidth is the characters of the title of a payment.
	titleWidth = 80
	// mostCounted is as far as the end of a file counts its blocks, and its
	// batches too: six digits each.
	mostCounted = 999_999
	// blanks is the spaces the last record ends with.
	blanks = 39
)

// grid is where the records of a file fall. The size of every part follows from
// here, so the plan and the writing cannot disagree about it.
type grid struct {
	// line is the bytes of a record with its line ending.
	line int64
	// batch is the payments of a full batch.
	batch int64
	// each is the records a payment takes, titled how many payments at the
	// front take one more for the label, and least the fewest payments that
	// carry the whole label.
	each, titled, least int64
	// blocked is whether the records are filled up to whole blocks.
	blocked bool
	// missing is the bytes the last record is short of.
	missing int64
	// most is the most payments whose batches and blocks the end of a file has
	// the digits to count.
	most int64
}

// newGrid is the grid of a file whose label has this many characters.
func newGrid(v entryfile.Values, label int) grid {
	pieces := int64(label+titleWidth-1) / titleWidth
	g := grid{
		line: width + int64(len(eol(v))), batch: int64(v.Number(BatchEntries)),
		each: 1, titled: pieces, least: max(pieces, 1),
		blocked: !v.Has(noPadding),
	}
	if v.On(Addenda) {
		g.each, g.titled = 2, 0
	}
	if v.Has(trimmed) {
		g.missing = blanks
	}
	g.most = g.counted()
	return g
}

func (g grid) counted() int64 {
	payments := int64(sort.Search(mostCounted*blocking, func(n int) bool {
		more := int64(n) + 1
		return g.batches(more) > mostCounted || blocks(g.records(more)) > mostCounted
	}))
	for !g.takes(payments) {
		payments--
	}
	return payments
}

// eol is what ends every record.
func eol(v entryfile.Values) string {
	if v.Of(entryfile.LineEnding) == noBreaks {
		return ""
	}
	return v.EOL()
}

func (g grid) batches(payments int64) int64 { return (payments + g.batch - 1) / g.batch }

// records is how many records a file of this many payments has: one at each end
// of the file, one at each end of every batch and what the payments take.
func (g grid) records(payments int64) int64 {
	return 2 + 2*g.batches(payments) + payments*g.each + min(payments, g.titled)
}

// filled is the same with the records that fill the last block.
func (g grid) filled(payments int64) int64 {
	n := g.records(payments)
	if g.blocked {
		n = blocks(n) * blocking
	}
	return n
}

func blocks(records int64) int64 { return (records + blocking - 1) / blocking }

// size is the bytes of a file of this many payments with nothing after it.
func (g grid) size(payments int64) int64 { return g.filled(payments)*g.line - g.missing }

// takes is whether a file may have this many payments. The pitfall of a file
// that is not filled up to whole blocks needs one whose records do not happen to
// make whole blocks.
func (g grid) takes(payments int64) bool {
	return g.blocked || g.records(payments)%blocking != 0
}

// next is the fewest payments a file may have, counted from this many.
func (g grid) next(payments int64) int64 {
	for !g.takes(payments) {
		payments++
	}
	return payments
}

// smallest is the smallest file there is.
func (g grid) smallest() int64 { return g.size(g.next(g.least)) }

// fit is the most payments that fit in a file of this size, which is at least
// the smallest one.
func (g grid) fit(size int64) int64 {
	payments := int64(sort.Search(int(size/g.line)+1, func(n int) bool { return g.size(int64(n)) > size })) - 1
	// One more payment can take a batch too many in a block that was half empty.
	payments = min(payments, g.most)
	for !g.takes(payments) {
		payments--
	}
	return payments
}

// payments is how many payments a file of this size has. One that will be cut
// (format.Request.CutAt) has as many as two more blocks take: its last record
// then stands behind every byte that stays, so a cut never falls in the empty
// lines and never leaves a whole file. The bytes behind it are not written.
func (g grid) payments(size int64, cut bool) int64 {
	if cut {
		size += 2 * blocking * g.line
	}
	return g.fit(size)
}

// above is the smallest size over that of this many payments which a file has
// with nothing after it.
func (g grid) above(payments int64) int64 {
	most := g.size(payments)
	for g.size(payments) == most {
		payments = g.next(payments + 1)
	}
	return g.size(payments)
}

// largest is the largest file whose blocks and batches the format can count.
func (g grid) largest() int64 { return g.size(g.most) }

// refuse is the refusal of a size no file of this grid has.
func (g grid) refuse(size int64) error {
	if least := g.smallest(); size < least {
		return &format.BelowMinimumError{
			Format: name, Requested: size, Minimum: least,
			Reason: core.Says("nacha.HoldsWholeBlocks", "a file holds at least one payment, with a record at each end of its batch and of the file"),
			Hint:   core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", least)),
		}
	}
	most := g.largest()
	if size <= most {
		return nil
	}
	refused := &format.AboveMaximumError{
		Format: name, Requested: size, Maximum: most,
		Reason: core.Says("nacha.CountsInSixDigits", "the end of the file counts its blocks and its batches in six digits each"),
		Hint:   core.Says("nacha.AskForBOrLess", "Ask for %d B or less.", core.A("Most", most)),
	}
	if g.batches(g.most+1) > mostCounted {
		refused.Hint = core.Says("nacha.AskForLessOrLargerBatches", "Ask for %d B or less, or raise batch_entries.", core.A("Most", most))
	}
	return refused
}
