package pdf

// The document itself: its objects, the cross reference table and the trailer.

import (
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// places is where the parts of a document start, for its map: the first
// object, the last, and the cross reference table the trailer follows - and
// the places inside them a damage can be aimed at (bodyPlaces).
type places struct {
	objects, last, xref int64
	named               []format.Place
}

// document builds everything up to the trailer, and the closing lines, of a
// document with front bytes of padding between its header lines and its first
// object (splitForACut).
//
// The two are returned apart because the padding goes between them. The
// closing lines carry the offset of the cross reference table, which sits in
// the first part and therefore does not move. The front padding is not in the
// first part - the writer puts it in at at.objects, inside the first part,
// which is always bytes - but every offset counts it. The cross reference
// table writes each offset in ten digits, so the first part is the same length
// whatever front is.
func document(m memo, front int64) (parts []part, suffix []byte, at places, err error) {
	var body body
	// The version is the one asked for and nothing else follows from it: but
	// for AES encryption, which aesNeedsVersion keeps at 1.7, the file uses
	// nothing newer than 1.4, so every version offered here is true of it. 2.0 is not offered, because it requires things this file does not
	// have yet - a file identifier and the widths of the font's characters.
	body.WriteString("%PDF-" + m.opts.version + "\n")
	// A comment of high bytes tells any tool handling the file that it is
	// binary, which stops a transfer from mangling the line endings.
	body.Write([]byte{'%', 0xe2, 0xe3, 0xcf, 0xd3, '\n'})

	objects, n := objectsOf(m), numbersOf(m.opts, len(m.files))
	if m.lock != nil {
		if objects, err = m.lock.seal(objects, n.encrypt); err != nil {
			return nil, nil, places{}, err
		}
	}
	offsets := writeObjects(&body, objects)

	at = places{objects: offsets[0], last: offsets[len(offsets)-1], xref: body.offset()}
	fmt.Fprintf(&body, "xref\n0 %d\n", len(offsets)+1)
	body.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&body, "%010d 00000 n \n", off+front)
	}
	at.named = bodyPlaces(objects, offsets, at.xref, body.offset())
	fmt.Fprintf(&body, "trailer\n<</Size %d/Root %s/Info %s%s>>\n", len(offsets)+1, ref(catalogNumber), ref(infoNumber),
		m.lock.trailer(n.encrypt))

	return body.finish(), closing(at.xref + front), at, nil
}

// objectsOf is every object of the document m describes, in the order of
// their numbers.
func objectsOf(m memo) []object {
	pages := m.opts.pages
	kids := make([]string, 0, pages)
	for i := 0; i < pages; i++ {
		kids = append(kids, ref(pageNumber(i)))
	}
	n := numbersOf(m.opts, len(m.files))
	var f form
	if n.form > 0 {
		f = formOf(m.opts, sheetOf(m, 0), n.form)
	}

	objects := make([]object, 0, n.end-1)
	objects = append(objects,
		plain(catalog(n, f, m.files, m.lock.extensions())),
		plain(fmt.Sprintf("<</Type/Pages/Kids[%s]/Count %d>>", strings.Join(kids, " "), pages)),
		plain("<</Type/Font/Subtype/Type1/BaseFont/Helvetica/Encoding/WinAnsiEncoding>>"),
		plain(infoObject(m)),
	)

	objects = append(objects, pageObjects(m, n, f)...)
	// What every compressed page shows, already compressed. The data ends
	// wherever deflate ends it, so the line break before endstream is the
	// document's own, as it is for a picture.
	for _, data := range m.bodies {
		o := streamed("/Filter/FlateDecode", data)
		o.binary = true
		objects = append(objects, o)
	}
	if n.outline > 0 {
		objects = append(objects, outline(n.outline, pages)...)
	}
	objects = append(objects, linkObjects(m)...)
	objects = append(objects, f.objects...)
	if n.picture > 0 {
		objects = append(objects, pictureObject(*m.picture))
	}
	// The scans are written when the document is, as the attached files are.
	for _, p := range m.scans {
		objects = append(objects, sourceStream(p.entries(), scanSource{page: p, label: m.label, longest: m.scanLongest}))
	}
	if n.encrypt > 0 {
		objects = append(objects, plain(m.lock.dictionary()))
	}
	if n.files > 0 {
		objects = append(objects, fileObjects(m.files, n.files)...)
	}
	return objects
}

// pageObjects is every page of the document m describes and what it draws,
// a page and then its content.
func pageObjects(m memo, n numbers, f form) []object {
	// A page that asks to be turned says so after its paper, and a page that
	// does not says nothing - an explicit /Rotate 0 would be bytes the file
	// never had before it could be turned.
	rotate := ""
	if m.opts.rotate != 0 {
		rotate = fmt.Sprintf("/Rotate %d", m.opts.rotate)
	}
	objects := make([]object, 0, 2*m.opts.pages)
	for i := 0; i < m.opts.pages; i++ {
		paper := m.opts.geometry(i)
		contents := ref(contentNumber(i))
		if n.scans == 0 && n.bodies > 0 {
			contents = fmt.Sprintf("[%s %s]", contents, ref(n.bodies+i))
		}
		objects = append(objects,
			plain(fmt.Sprintf("<</Type/Page/Parent %s/MediaBox[0 0 %d %d]%s/Contents %s/Resources<</Font<</F1 %s>>%s>>%s>>",
				ref(pagesNumber), paper.width, paper.height, rotate, contents, ref(fontNumber),
				drawnPictures(n, i, m.opts.blankPage(i)), annotations(m.opts, n, i, f.widgets))),
			streamed("", []byte(drawnOn(m, n, i))),
		)
	}
	return objects
}

// drawnOn is what the first stream of page i draws.
//
// A compressed page draws from two streams, its frame and then what it shows
// (ISO 32000-1 section 7.8.2), and an uncompressed one from one, as it always
// has. A scanned page draws its picture, compressed or not. What a compressed
// page shows is already in m.bodies, and a scanned page shows a picture, so
// the text of a page is made only for a page that draws it - 5000 tables are
// not drawn to be thrown away.
//
// A blank page draws nothing, or only the picture of an empty sheet when the
// pages are scans, and keeps its objects and their numbers.
func drawnOn(m memo, n numbers, i int) string {
	blank := m.opts.blankPage(i)
	switch {
	case blank && n.scans > 0:
		return drawScan(m.opts.geometry(i))
	case blank:
		return ""
	case n.scans > 0:
		return scanFrame(m, sheetOf(m, i), i)
	case n.bodies > 0:
		return pageFrame(m, sheetOf(m, i), i)
	}
	return pageContent(m, sheetOf(m, i), i)
}

// numbers is where the objects a setting adds start, each 0 for a document
// without them, and end the number after the last object. They come after
// the last page in the order of the fields, which is the order objectsOf
// writes them in.
//
// The attached files come last of all, their specifications and then their
// streams, so that only a file's own object can stand behind a file of any
// size and nothing of the document's own is pushed towards largestOffset. The
// scans, a picture a page, come right before them for the same reason, and
// the encryption dictionary between the two.
type numbers struct {
	bodies  int
	outline int
	links   int
	form    int
	picture int
	scans   int
	encrypt int
	files   int
	end     int
}

func numbersOf(o options, files int) numbers {
	next := pageNumber(o.pages)
	var n numbers
	if o.splitsPages() {
		n.bodies, next = next, next+o.pages
	}
	if o.bookmarks == bookmarksPages {
		n.outline, next = next, next+1+o.pages
	}
	if k := linkCount(o); k > 0 {
		n.links, next = next, next+k
	}
	if k := formSize(o); k > 0 {
		n.form, next = next, next+k
	}
	if o.images != imagesNone {
		n.picture, next = next, next+1
	}
	if o.content == contentScan {
		n.scans, next = next, next+o.pages
	}
	if o.lock.locked() {
		n.encrypt, next = next, next+1
	}
	if files > 0 {
		n.files, next = next, next+2*files
	}
	n.end = next
	return n
}

// catalog is the root of the document. A document with bookmarks asks the
// reader to open with them showing, or a person would have to know to look.
// One with a form lists its fields, and one with attached files lists them
// by name. extensions is what a lock adds (lock.extensions).
func catalog(n numbers, f form, files []*attached, extensions string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<</Type/Catalog/Pages %s%s", ref(pagesNumber), extensions)
	if n.outline > 0 {
		fmt.Fprintf(&b, "/Outlines %s/PageMode/UseOutlines", ref(n.outline))
	}
	if n.form > 0 {
		b.WriteString(acroForm(f.fields))
	}
	if n.files > 0 {
		b.WriteString(embeddedFiles(files, n.files))
	}
	b.WriteString(">>")
	return b.String()
}

// closing is startxref, the offset of the cross reference table it points at,
// and the end of file marker.
func closing(xref int64) []byte {
	return []byte(fmt.Sprintf("startxref\n%d\n%%%%EOF\n", xref))
}
