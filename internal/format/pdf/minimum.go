package pdf

// The smallest document this format produces, and how a refusal explains it.

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// documentWords names the document a refusal is about, the way a person would:
// "1 page A4 document", "3 page mixed size upright and landscape document".
// The words for the settings nobody changed are the words this refusal always
// used.
func documentWords(o options) core.Said {
	size := core.Says("pdf.Size", "%s", core.A("Size", core.Choice{Of: "page_size", Value: o.sizeName}))
	if o.sizeName == mixed {
		size = core.Says("pdf.MixedSize", "mixed size")
	}
	switch o.orientation {
	case orientLandscape:
		return core.Says("pdf.DocumentLandscape", "%d page %s landscape document", core.A("Pages", o.pages), core.A("Size", size))
	case mixed:
		return core.Says("pdf.DocumentMixed", "%d page %s upright and landscape document", core.A("Pages", o.pages), core.A("Size", size))
	}
	return core.Says("pdf.Document", "%d page %s document", core.A("Pages", o.pages), core.A("Size", size))
}

// carrying and cleanHint keep the message about the minimum honest. The
// figure in the registry is the smallest document with no label and nothing
// said about it, so a user who left the label on, or typed a title, and hits
// the limit needs to be told why the number they were shown is not the number
// they got.
func carrying(label bool, o options, files int) core.Said {
	var what core.Conjoined
	if label {
		what = append(what, core.Says("pdf.TheLabel", "the self describing label"))
	}
	if o.info.asked {
		what = append(what, core.Says("pdf.TheProperties", "the document properties that were set"))
	}
	switch o.content {
	case contentTable:
		what = append(what, core.Says("pdf.TheTable", "a table on every page"))
	case contentPrintTest:
		what = append(what, core.Says("pdf.ThePrintTest", "a print test on every page"))
	case contentScan:
		what = append(what, core.Says("pdf.TheScan", "a scanned picture of every page"))
	}
	if o.images != imagesNone {
		what = append(what, core.Says("pdf.ThePicture", "a picture on every page"))
	}
	if o.formFields != none {
		what = append(what, core.Says("pdf.TheForm", "a form"))
	}
	if o.bookmarks != none {
		what = append(what, core.Says("pdf.TheBookmarks", "a bookmark for every page"))
	}
	if o.linksWithin() {
		what = append(what, core.Says("pdf.TheNextPageLinks", "a link to the next page on every page"))
	}
	if o.linksOut() {
		what = append(what, core.Says("pdf.TheAddressLink", "a link out of the document"))
	}
	if files > 0 {
		what = append(what, core.Says("pdf.TheAttachedFiles", "%d attached files", core.A("Files", files)))
	}
	if o.lock.locked() {
		what = append(what, core.Says("pdf.TheEncryption", "the encryption"))
	}
	if len(what) == 0 {
		return core.Said{}
	}
	return core.Says("pdf.Carrying", " carrying %s", core.A("What", what))
}

// cleanHint is what a person can do besides asking for more bytes: fewer
// pages, shorter document properties, or a part left out. Fewer pages means
// down to fewest, the fewest the other settings allow - a link to the next
// page and mixed pages need two - and a document already that short is not
// told to set pages at all.
func cleanHint(label bool, o options, files int, fewest int64) core.Said {
	drop := droppable(label, o, files)
	if int64(o.pages) <= fewest {
		return fewestPagesHint(drop, o.info.asked)
	}
	switch {
	case len(drop) > 0 && o.info.asked:
		return core.Says("pdf.HintAll", ", ask for fewer pages by setting pages to %d, shorten the document properties, or drop %s", core.A("Pages", fewest), core.A("What", drop))
	case len(drop) > 0:
		return core.Says("pdf.HintDrop", ", ask for fewer pages by setting pages to %d, or drop %s", core.A("Pages", fewest), core.A("What", drop))
	case o.info.asked:
		return core.Says("pdf.HintProperties", ", ask for fewer pages by setting pages to %d, or shorten the document properties", core.A("Pages", fewest))
	}
	return core.Says("pdf.HintPages", " or ask for fewer pages by setting pages to %d", core.A("Pages", fewest))
}

// fewestPagesHint is cleanHint for a document with as few pages as its
// settings allow, and nothing for one that carries nothing a person can leave
// out.
func fewestPagesHint(drop core.Conjoined, asked bool) core.Said {
	switch {
	case len(drop) > 0 && asked:
		return core.Says("pdf.HintShortenOrDrop", ", shorten the document properties, or drop %s", core.A("What", drop))
	case len(drop) > 0:
		return core.Says("pdf.HintOnlyDrop", " or drop %s", core.A("What", drop))
	case asked:
		return core.Says("pdf.HintOnlyProperties", " or shorten the document properties")
	}
	return core.Said{}
}

// droppable is what the document carries that a person can leave out: the
// label, and every part a setting added.
func droppable(label bool, o options, files int) core.Conjoined {
	var drop core.Conjoined
	if label {
		drop = append(drop, core.Says("pdf.DropLabel", "the label"))
	}
	switch o.content {
	case contentTable:
		drop = append(drop, core.Says("pdf.DropTable", "the table"))
	case contentPrintTest:
		drop = append(drop, core.Says("pdf.DropPrintTest", "the print test"))
	case contentScan:
		drop = append(drop, core.Says("pdf.DropScan", "the scan"))
	}
	if o.images != imagesNone {
		drop = append(drop, core.Says("pdf.DropPictures", "the pictures"))
	}
	if o.formFields != none {
		drop = append(drop, core.Says("pdf.DropForm", "the form"))
	}
	if o.bookmarks != none {
		drop = append(drop, core.Says("pdf.DropBookmarks", "the bookmarks"))
	}
	if o.links != none {
		drop = append(drop, core.Says("pdf.DropLinks", "the links"))
	}
	if files > 0 {
		drop = append(drop, core.Says("pdf.DropAttachedFiles", "the attached files"))
	}
	if o.lock.locked() {
		drop = append(drop, core.Says("pdf.DropEncryption", "the encryption"))
	}
	return drop
}

// minimumBytes is the smallest document this generator can produce: one A4
// page with no label and every setting at its default. Measured at start up
// rather than guessed.
func minimumBytes() int64 {
	opts, err := readOptions(nil)
	if err != nil {
		panic("pdf: the default settings are refused: " + err.Error())
	}
	parts, suffix, _, err := document(memo{opts: opts}, 0)
	if err != nil {
		panic("pdf: the default document cannot be laid out: " + err.Error())
	}
	return sizeOf(parts) + int64(len(suffix))
}
