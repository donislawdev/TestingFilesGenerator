package pdf

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// The places of a document's structure a damage can be aimed at
// (format.Place). Each is in every document this package writes, and each is
// known from the plan, so all are marked before the first byte, as the map of
// roles is.
const (
	// placeXref is the cross reference table, from xref to the line before
	// the trailer.
	placeXref = "pdf.xref"
	// placeStartxref is the digits of the offset after startxref.
	placeStartxref = "pdf.startxref"
	// placeEOF is the end of file marker, %%EOF.
	placeEOF = "pdf.eof"
	// placeStreamLength is the digits of the length the first stream of the
	// document declares.
	placeStreamLength = "pdf.stream-length"
	// placePages is the digits of the object number the catalog's /Pages
	// points at.
	placePages = "pdf.pages"
)

// Places is every place a document marks while it is written.
func (generator) Places() []string {
	return []string{placeXref, placeStartxref, placeEOF, placeStreamLength, placePages}
}

// bodyPlaces is where the places inside the objects and the cross reference
// table lie in a document laid out by writeObjects, counted without the
// padding in front: the first stream's length, the catalog's /Pages, and the
// table from xref to trailer.
func bodyPlaces(objects []object, offsets []int64, xref, trailer int64) []format.Place {
	places := []format.Place{{Name: placeXref, At: xref, Length: trailer - xref}}
	for i, o := range objects {
		if o.src == nil && !o.isStream {
			continue
		}
		length := int64(len(o.stream))
		if o.src != nil {
			length = o.src.length()
		}
		at := offsets[i] + int64(len(objectHeader(i+1))+len("<</Length "))
		places = append(places, format.Place{Name: placeStreamLength, At: at, Length: int64(len(strconv.FormatInt(length, 10)))})
		break
	}
	// The catalog starts with its page tree, before any string the lock
	// could lengthen, so the offset holds for a locked document too.
	in := strings.Index(objects[catalogNumber-1].value, "/Pages ") + len("/Pages ")
	at := offsets[catalogNumber-1] + int64(len(objectHeader(catalogNumber))+in)
	return append(places, format.Place{Name: placePages, At: at, Length: int64(len(strconv.Itoa(pagesNumber)))})
}

// objectHeader is the line an object starts with.
func objectHeader(number int) string { return fmt.Sprintf("%d 0 obj\n", number) }

// markPlaces marks every place of the document m describes on w, the padding
// in front counted into the places after it and the padding behind into the
// closing lines.
func markPlaces(w io.Writer, m memo, closingAt int64) {
	for _, p := range m.at.named {
		format.MarkPlace(w, p.Name, p.At+m.front, p.Length)
	}
	digits := int64(len(m.suffix) - len("startxref\n") - len("\n%%EOF\n"))
	format.MarkPlace(w, placeStartxref, closingAt+int64(len("startxref\n")), digits)
	format.MarkPlace(w, placeEOF, closingAt+int64(len(m.suffix)-len("%%EOF\n")), int64(len("%%EOF")))
}
