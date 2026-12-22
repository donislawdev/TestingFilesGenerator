package pdf

// Blank pages: pages that keep their paper and show nothing, the way the backs
// of one-sided sheets come out of a two-sided scan
// (docs/PDF-BLANK-PAGES-2026-12-21.md).

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
)

const (
	blankPagesKey = "blank_pages"

	blankAll  = "all"
	blankEven = "even"
	blankLast = "last"

	// blankBody is the layout of what a blank page of a compressed document
	// shows: nothing, compressed, the same for every seed.
	blankBody = "blank"
)

// blankPage reports whether page i, counted from 0, is blank.
func (o options) blankPage(i int) bool {
	switch o.blankPages {
	case blankAll:
		return true
	case blankEven:
		return i%2 == 1
	case blankLast:
		return i == o.pages-1
	}
	return false
}

// shownBefore is how many pages before page i show something, which is
// where the link of page i stands among the links (linkObjects). For a
// document without blank pages it is i, so its links keep their numbers.
// Worked out rather than counted, because every page of five thousand asks.
func (o options) shownBefore(i int) int {
	switch o.blankPages {
	case blankAll:
		return 0
	case blankEven:
		// Pages 0, 2, 4 and so on show something.
		return (i + 1) / 2
	case blankLast:
		return min(i, o.pages-1)
	}
	return i
}

// blankNumbers is the pages that are blank, counted from 1 as a reader counts
// them, for the manifest - nil for a document without.
func (o options) blankNumbers() []int {
	var out []int
	for i := range o.pages {
		if o.blankPage(i) {
			out = append(out, i+1)
		}
	}
	return out
}

// whileAPageShows is when what a page adds to its top - a picture, the words
// of a link, a form - changes the file: while some page is not blank.
var whileAPageShows = format.When(blankPagesKey, none, blankEven, blankLast).
	For(core.Says("pdf.APageThatIsNotBlankShowsIt", "only a page that is not blank shows it"))

// blankNeedsTwo is the rule blank even and last pages have: two pages or more,
// or the only page would be blank and the manifest would say every second page
// or the last one is.
var blankNeedsTwo = format.Requirement{
	When:    format.When(blankPagesKey, blankEven, blankLast),
	Must:    format.Is{Setting: "pages", AtLeast: 2},
	Because: core.Says("pdf.BlankEvenOrLastNeedsTwo", "blank even or last pages need at least two pages"),
}

// allBlankShowsNoContent is the rule what pages show has when every page is
// blank: text, the default, or a scan, which is then the picture of an empty
// sheet. A table or a print test would be asked for and drawn on no page.
var allBlankShowsNoContent = format.Requirement{
	When:    format.When(blankPagesKey, blankAll),
	Must:    format.Is{Setting: "content", Values: []string{contentText, contentScan}},
	Because: core.Says("pdf.ABlankPageShowsNoTable", "a blank page shows no table and no print test"),
}

// allBlankCompressesNothing is the rule blank pages have in a compressed
// document that is not a scan: not every page can be blank, since there is
// nothing on a blank page to compress, and attached files are never
// compressed. Carried by blank_pages and not by compression, which every
// container declares the same way (archive.Axes).
var allBlankCompressesNothing = format.Requirement{
	When:    format.When(archive.Compression, archive.CompressFast, archive.CompressDefault, archive.CompressBest).And(format.When("content", contentText)),
	Must:    format.Is{Setting: blankPagesKey, Values: []string{none, blankEven, blankLast}},
	Because: core.Says("pdf.BlankPagesHaveNothingToCompress", "blank pages have nothing to compress unless they are scans"),
}

// labelShown is whether the document m describes carries its label for the
// manifest, and the note when it does not though it was asked for: every page
// is blank, so it is in no picture and no footer, or a scanned page cuts it.
func labelShown(m memo, asked bool) (bool, []format.Note) {
	if !asked || m.opts.blankPages != blankAll {
		return scannedLabel(m, asked)
	}
	return false, []format.Note{{
		Code: "label_omitted",
		Detail: core.Says("pdf.BlankPagesShowNoLabel",
			"Every page of this file is blank, so no page shows its label. Its name and the manifest still identify it."),
	}}
}
