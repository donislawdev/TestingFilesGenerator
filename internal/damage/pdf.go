package damage

import (
	"bytes"
	"io"
)

// The damages aimed at the structure of a PDF, each at one place the pdf
// format marks (internal/format/pdf, Places) and each keeping the length of
// the file.
//
// The policy of each was read from ten readers on 2026-12-16 (qpdf, poppler,
// pikepdf, PyMuPDF, MuPDF, Ghostscript, PDFium, pdf.js, pypdf, pypdf strict),
// on a plain file and on one with a form, links, an attached file and
// compressed pages (docs/PDF-PR2-2026-12-15.md section 13.4). A wrong cross
// reference table, a wrong startxref and a missing end of file marker are
// repaired, and the pages drawn as they were, by every reader but pypdf, which
// refuses a file with no end of file marker and, when strict, one whose
// startxref is wrong. A wrong stream length is read three ways - drawn as it
// was, drawn differently, refused. A catalog with no page tree is refused by
// all ten, the one certain reject of the five.

// The places of a PDF this file aims at, the names the pdf format marks them
// by. TestEveryPlaceADamageAimsAtIsMarkedByAFormat holds the two lists to each
// other.
const (
	pdfXref         = "pdf.xref"
	pdfStartxref    = "pdf.startxref"
	pdfEOF          = "pdf.eof"
	pdfStreamLength = "pdf.stream-length"
	pdfPages        = "pdf.pages"
)

// The ids of the damages below. Public names under untouchable rule 10.
const (
	PdfXrefOffsets  = "pdf-xref-offsets"
	PdfStartxref    = "pdf-startxref"
	PdfEOFMarker    = "pdf-eof-marker"
	PdfStreamLength = "pdf-stream-length"
	PdfMissingPages = "pdf-missing-pages"
)

func init() {
	for _, d := range []Descriptor{
		{
			ID: PdfXrefOffsets, Place: pdfXref, Open: aimedAt(pdfXref, laterOffsets),
			Detail: "Moves every offset in the cross reference table of a PDF one byte further, " +
				"so no object is where the table says it is.",
			Policy: []PolicyCase{{Format: "pdf",
				Why: "PDF readers rebuild a cross reference table that points at the wrong bytes from the objects themselves, some with a warning."}},
		},
		{
			ID: PdfStartxref, Place: pdfStartxref, Open: aimedAt(pdfStartxref, zeroDigits),
			Detail: "Points the startxref line at the end of a PDF at the first byte of the file, " +
				"where there is no cross reference table.",
			Policy: []PolicyCase{{Format: "pdf",
				Why: "Most PDF readers search the file for its objects when startxref points at the wrong place, and strict ones refuse it."}},
		},
		{
			ID: PdfEOFMarker, Place: pdfEOF, Open: aimedAt(pdfEOF, endMarkerGone),
			Detail: "Changes the %%EOF line that ends a PDF to %%EOX, so the file has no end of file marker.",
			Policy: []PolicyCase{{Format: "pdf",
				Why: "Most PDF readers draw a file with no end of file marker, and some refuse it."}},
		},
		{
			ID: PdfStreamLength, Place: pdfStreamLength, Open: aimedAt(pdfStreamLength, firstDigitUp),
			Detail: "Makes the length the first stream of a PDF declares wrong, " +
				"so a reader that trusts it reads past the end of the stream or stops short of it.",
			Policy: []PolicyCase{{Format: "pdf",
				Why: "PDF readers look for the end of a stream whose length is wrong in different ways, " +
					"so some draw the page as it was, some draw it differently and strict ones refuse the file."}},
		},
		{
			ID: PdfMissingPages, Place: pdfPages, Open: aimedAt(pdfPages, zeroDigits),
			Detail: "Points the catalog of a PDF at a page tree that is not in the file, " +
				"so the document has no pages a reader can find. " +
				"Readers refuse such a file or open it with no pages.",
		},
	} {
		// A place is in every file of the formats that mark it, and the
		// smallest such file is that format's own minimum - nothing here
		// asks for more.
		d.Floor = func(Values) int64 { return 0 }
		Register(d)
	}
}

// aimedAt opens a damage that changes the place called place with fix.
func aimedAt(place string, fix func([]byte)) func(Values, File, io.Writer) (Stream, error) {
	return func(_ Values, _ File, out io.Writer) (Stream, error) {
		return newPlaceStream(out, place, fix), nil
	}
}

// laterOffsets moves the offset of every object in use in a cross reference
// table one byte on. Each entry is twenty bytes - ten digits of offset, five
// of generation, n or f - so the table keeps its length. An offset of ten
// nines, which no file this tool writes reaches, moves one byte back instead.
func laterOffsets(table []byte) {
	for line := range bytes.Lines(table) {
		if len(line) == 20 && line[17] == 'n' && allDigits(line[:10]) {
			addOne(line[:10])
		}
	}
}

// addOne adds one to the decimal number digits spell, in place, or takes one
// away from a number that one more would make longer.
func addOne(digits []byte) {
	if !bytes.ContainsFunc(digits, func(r rune) bool { return r != '9' }) {
		digits[len(digits)-1] = '8'
		return
	}
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] < '9' {
			digits[i]++
			return
		}
		digits[i] = '0'
	}
}

// zeroDigits turns every digit to 0: an offset to the first byte of the file,
// an object number to the one no object has.
func zeroDigits(digits []byte) {
	for i, c := range digits {
		if c >= '0' && c <= '9' {
			digits[i] = '0'
		}
	}
}

// endMarkerGone turns %%EOF into %%EOX.
func endMarkerGone(marker []byte) {
	marker[len(marker)-1] = 'X'
}

// firstDigitUp raises the first digit of a number by one, 9 going to 1, so
// the number is wrong and as long as it was.
func firstDigitUp(digits []byte) {
	if digits[0] == '9' {
		digits[0] = '1'
		return
	}
	digits[0]++
}

func allDigits(b []byte) bool {
	return !bytes.ContainsFunc(b, func(r rune) bool { return r < '0' || r > '9' })
}
