// Package pdf generates PDF documents.
//
// The highest fidelity bar in Tier 1 - the file has to open in Adobe, not
// merely satisfy a parser.
package pdf

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

const generatorVersion = "1"

func init() {
	format.Register(format.Descriptor{
		ID:          "pdf",
		Name:        "Portable Document Format",
		Extension:   ".pdf",
		MediaType:   "application/pdf", // IANA, RFC 8118
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,
		MinBytes:    minimumBytes(),

		Padding: format.PaddingChannel{
			Name:     "comment block after the trailer",
			Where:    format.PlacementEnd,
			Capacity: 0,
		},
		Label:  format.LabelVisible,
		Oracle: "pdftotext",
		// The metadata of the document starts folded: eight boxes of title,
		// author and dates most runs leave as they are (UX-GUI-002). So do
		// the forms and links and the attached files, off in most runs.
		Properties: format.Folding(format.Folding(format.Folding(format.Folding(format.Folding(format.Requiring(properties, pageRules...),
			documentProperties), formsAndLinks), attachedFiles), pageContentGroup), lockGroup),
		Container:        &members,
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

type memo struct {
	opts  options
	seed  uint64
	label string
	// files are the files the document carries, planned and not yet made.
	files []*attached
	// picture is the picture every page shows, nil for a document without.
	picture *encodedPicture
	// scans is the picture of every page of a scanned document, nil for
	// another, and scanLongest set while the document is laid out with every
	// page at the longest picture any seed gives it (longestLength).
	scans       []*scanPage
	scanLongest bool
	// lock is the lock of a locked document, worked out once a file because
	// the AES-256 one costs milliseconds, and nil for another.
	lock *lock
	// parts is everything up to and including the trailer: the document's
	// own bytes, a few kilobytes a page, and the attached files between them,
	// which their generators write when the document is written.
	parts []part
	// bodies is what every page of a compressed document shows, compressed,
	// and longest the longest variant of each page - views into layouts, nil
	// for a document that compresses nothing. A document built from longest
	// is the longest any seed gives, and the smallest size it may be asked
	// for.
	bodies, longest [][]byte
	// suffix is startxref, the offset and the closing marker. Its length does
	// not depend on the padding, because the offset it carries points at the
	// cross reference table, which sits before the padding.
	suffix []byte
	// at is where the objects and the cross reference table start in parts.
	at places
	// front is the padding between the header lines and the first object,
	// which only a document a damage will cut has (splitForACut), and padLen
	// the padding behind the trailer.
	front, padLen int64
}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	return g.PlanContext(context.Background(), r)
}

// PlanContext is Plan, stoppable between one attached file and the next.
func (generator) PlanContext(ctx context.Context, r format.Request) (format.Plan, error) {
	m, groups, err := memoOf(ctx, r)
	if err != nil {
		return format.Plan{}, err
	}
	opts, files := m.opts, m.files
	// One number answers both questions: how much padding this file needs, and
	// what is too small to make. Every line of body text is the same width
	// whatever the seed drew, so the smallest document this format can produce
	// is the same for everybody - see lineWidth.
	bare, err := layOut(&m, r)
	if err != nil {
		return format.Plan{}, err
	}
	if r.SizeFromContents {
		// A document asked to be as large as what it carries is the
		// document with no padding.
		r.Bytes = bare
	}
	floor, err := floorOf(m, r, bare)
	if err != nil {
		return format.Plan{}, err
	}

	// A scanned page draws its label in the picture, and a line holds so many
	// characters, so a long label - two damages on A5 standing - is cut. The
	// file then says it carries no readable label, as a picture does
	// (imagelabel.Claim), and ocr_text holds what is drawn.
	labelled, labelNote := scannedLabel(m, r.Label)
	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties:  described(m, labelled),
		// The attached files are written one after another, so what writing
		// holds at once is the most any one of them holds.
		Holds: format.OneAtATime(m.files, func(f *attached) format.Plan { return f.plan }),
		Notes: format.NotesInside(m.files, func(_ int, f *attached) (string, format.Plan) { return f.name, f.plan }),
	}
	describeAttachments(p.Properties, m.files, groups)
	p.Notes = append(p.Notes, lockNotes(opts.lock)...)
	p.Notes = append(p.Notes, labelNote...)

	switch {
	case r.Bytes == bare && floor == bare:
		m.padLen = 0
	case r.Bytes < floor:
		return format.Plan{}, &format.BelowMinimumError{
			Format:    "PDF",
			Requested: r.Bytes,
			Minimum:   floor,
			Reason:    floorReason(m, r.Label, floor != bare),
			Hint:      core.Says("format.AskForBOrMore2", "Ask for %d B or more%s.", core.A("Floor", floor), core.A("CleanHint", cleanHint(r.Label, opts, len(files), fewestPages(r.Properties)))),
		}
	case r.Bytes < bare+minComment:
		// A comment is a per cent sign and a newline at the very least, so
		// exactly one byte above the bare document cannot be produced.
		return format.Plan{}, &format.BelowMinimumError{
			Format:    "PDF",
			Requested: r.Bytes,
			Minimum:   bare + minComment,
			Reason:    core.Says("format.ThisDocumentIsExactlyBAnd", "this document is exactly %d B and the shortest comment that could pad it is %d B, so one byte more than the document is the single size in between that cannot be reached", core.A("Bare", bare), core.A("MinComment", minComment)),
			Hint:      core.Says("format.AskForExactlyBOrFor", "Ask for exactly %d B or for %d B or more.", core.A("Bare", bare), core.A("Bare2", bare+minComment)),
		}
	default:
		m.padLen = r.Bytes - bare
	}
	if m.front, m.padLen = splitForACut(m, r.Bytes, r.CutAt); m.front > 0 {
		if m.parts, m.suffix, _, err = document(m, m.front); err != nil {
			return format.Plan{}, err
		}
	}

	p.Memo = m
	return p, nil
}

// floorOf is the smallest size the document m describes may be asked for,
// bare being its length as it is.
//
// A compressed document is as long as its words compress to, which the seed
// decides. The smallest size has to suit every seed, so it is the document
// whose every page holds its longest variant, and a comment's worth more -
// padding is then never the one byte no comment can be. Built only for a
// request close enough to need it.
func floorOf(m memo, r format.Request, bare int64) (int64, error) {
	if r.SizeFromContents || !m.opts.compressed() || r.Bytes >= longestAtMost(m, bare)+minComment {
		return bare, nil
	}
	longest, err := longestLength(m)
	return longest + minComment, err
}

// floorReason is why the document m describes cannot be smaller than its
// floor: what it carries, and for a compressed one whose floor is its longest
// variant, the seed.
func floorReason(m memo, labelled, longest bool) core.Said {
	if longest {
		return core.Says("pdf.LongestPageNeeds", "a compressed %s%s needs that much before any padding when every page holds the longest text a seed can draw, and the smallest size has to suit every seed", core.A("Opts", documentWords(m.opts)), core.A("Carrying", carrying(labelled, m.opts, len(m.files))))
	}
	return core.Says("format.AAlreadyNeedsThatMuchBefore", "a %s%s already needs that much before any padding", core.A("Opts", documentWords(m.opts)), core.A("Carrying", carrying(labelled, m.opts, len(m.files))))
}

// settleRounds is how many times layOut lays a document out again for its
// label. One more digit in the size makes the document longer by a byte for
// every place the label stands, so the length only grows with the label and
// two or three rounds agree.
const settleRounds = 8

// layOut puts the document m describes into m and answers its length with no
// padding.
//
// A document asked to be as large as what it carries states that length in
// its label, which was made before the length was known: the footer and the
// title of one carrying a file said 0 B on 2026-12-15. The label's digits
// move the length, so it is laid out again until the two agree, the way eml
// settles its own (eml.settle).
func layOut(m *memo, r format.Request) (int64, error) {
	var err error
	if m.parts, m.suffix, m.at, err = document(*m, 0); err != nil {
		return 0, err
	}
	bare := sizeOf(m.parts) + int64(len(m.suffix))
	for round := 0; r.SizeFromContents && r.Label && m.label != r.LabelSized("pdf", bare); round++ {
		if round == settleRounds {
			return 0, core.Defect(fmt.Errorf("pdf: the label and the length did not agree in %d rounds, the last at %d B", settleRounds, bare))
		}
		m.label = r.LabelSized("pdf", bare)
		if m.parts, m.suffix, m.at, err = document(*m, 0); err != nil {
			return 0, err
		}
		bare = sizeOf(m.parts) + int64(len(m.suffix))
	}
	if m.at.last > largestOffset {
		return 0, beyondTheTable(m.at.last)
	}
	return bare, nil
}

// memoOf is the document a request asks for before its size is worked out:
// its settings, the files it carries, its label and the picture its pages
// show - and the groups of files it was asked to carry, for the manifest.
func memoOf(ctx context.Context, r format.Request) (memo, []format.Content, error) {
	opts, err := readOptions(r.Properties)
	if err != nil {
		return memo{}, nil, err
	}
	files, groups, err := attachments(ctx, r)
	if err != nil {
		return memo{}, nil, err
	}
	m := memo{opts: opts, seed: r.Seed, files: files}
	if r.Label {
		m.label = r.LabelText("pdf")
	}
	if m.bodies, m.longest, err = pageBodies(m); err != nil {
		return memo{}, nil, err
	}
	if m.picture, err = pictureOf(opts); err != nil {
		return memo{}, nil, err
	}
	if m.scans, err = scanPages(m, r.Label); err != nil {
		return memo{}, nil, err
	}
	if m.lock, err = lockOf(opts.lock, r.Seed); err != nil {
		return memo{}, nil, err
	}
	return m, groups, nil
}

// described is what the manifest says about the file: what is in it, so a
// test can assert on it without opening the PDF.
//
// A value the document carries is always here, and a value it does not carry
// is not - an author nobody asked for is absent from both. The alternative,
// only what differs from the defaults, would make every consumer know the
// defaults of this build to read the manifest of it.
func described(m memo, labelled bool) map[string]any {
	o := m.opts
	props := map[string]any{
		"pages":                      o.pages,
		"page_size":                  o.sizeName,
		"orientation":                o.orientation,
		"rotate":                     o.rotate,
		"pdf_version":                o.version,
		"fonts_embedded":             false,
		format.PropertyLabelEmbedded: labelled,
		"compressed":                 o.compressed(),
		"content_streams":            contentStreams(o),
		"title":                      titleOf(m),
		"producer":                   o.info.producer,
		"form_fields":                o.formFields,
		"content":                    o.content,
		"images":                     o.images,
		"bookmarks":                  o.bookmarks,
		"links":                      o.links,
		"encryption":                 o.lock.method,
	}
	if o.sizeName == mixed {
		cycle := make([]string, 0, len(o.sizes))
		for _, s := range o.sizes {
			cycle = append(cycle, s.name)
		}
		props["page_size_cycle"] = cycle
	}
	for key, value := range map[string]string{
		"author": o.info.author, "subject": o.info.subject,
		"keywords": o.info.keywords, "creator": o.info.creator,
	} {
		if value != "" {
			props[key] = value
		}
	}
	for key, d := range map[string]date{"created": o.info.created, "modified": o.info.modified} {
		if d.pdf != "" {
			props[key] = d.asked
		}
	}
	if o.lock.locked() {
		props["password"] = o.lock.password
		props[ownerPasswordKey] = o.lock.ownerOrPassword()
		props[permissionsKey] = o.lock.permissions
	}
	if m.scans != nil {
		text := make([]string, 0, len(m.scans))
		for _, p := range m.scans {
			text = append(text, p.ocrText(m.label))
		}
		props["ocr_text"] = text
	}
	return props
}

// contentStreams is how many streams the pages draw from: one a page, and a
// second for what a compressed page shows.
func contentStreams(o options) int {
	if o.splitsPages() {
		return 2 * o.pages
	}
	return o.pages
}

// longestAtMost is a length the document m describes never exceeds with every
// page showing its longest variant, bare being its length as it is: what each
// longest variant adds, the digits that adds to its /Length, and ten for the
// offset after startxref, which never has more (largestOffset).
//
// So a request at least this large is above the smallest size without the
// document being built twice, which doubled the time a plan of 20 pages took,
// 2.6 ms to 5.1 ms (2026-12-15). Only a request below it pays for
// longestLength, and that is the one a refusal has to name the size for.
func longestAtMost(m memo, bare int64) int64 {
	grow := int64(10)
	// What each longest variant adds, encrypted when the document is locked:
	// AES grows a stream a block at a time, so the difference can be a block
	// more than the plain one.
	more := func(longest, length int64) int64 {
		longest = m.lock.sealedLength(longest)
		return longest - m.lock.sealedLength(length) + int64(len(strconv.FormatInt(longest, 10)))
	}
	for i, body := range m.bodies {
		grow += more(int64(len(m.longest[i])), int64(len(body)))
	}
	for _, p := range m.scans {
		grow += more(p.longest, p.length)
	}
	return bare + grow
}

// longestLength is how long the document m describes comes to when every page
// shows its longest variant.
func longestLength(m memo) (int64, error) {
	m.bodies, m.scanLongest = m.longest, true
	parts, suffix, _, err := document(m, 0)
	return sizeOf(parts) + int64(len(suffix)), err
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("pdf: the plan was not produced by this generator"))
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// The map, all of it known from the plan: the header lines, the comment
	// in front of the objects a document a damage cuts has, the objects - the
	// pages and what they draw with - the cross reference table and the
	// trailer, the comment that makes up the size, and startxref with the
	// closing marker. The padding behind stands between two parts of the end.
	objects := m.at.objects + m.front
	table := m.at.xref + m.front
	behind := sizeOf(m.parts) + m.front
	format.Mark(w, format.RoleStructure, 0, m.at.objects)
	format.Mark(w, format.RolePadding, m.at.objects, m.front)
	format.Mark(w, format.RoleContent, objects, table-objects)
	format.Mark(w, format.RoleEnd, table, behind-table)
	format.Mark(w, format.RolePadding, behind, m.padLen)
	format.Mark(w, format.RoleEnd, behind+m.padLen, int64(len(m.suffix)))
	markPlaces(w, m, behind+m.padLen)

	// The first part is always bytes - the header lines and the objects
	// before any attached file - and the padding in front goes inside it.
	first := m.parts[0].bytes
	if _, err := w.Write(first[:m.at.objects]); err != nil {
		return err
	}
	if err := writeComment(ctx, w, m.seed, m.front); err != nil {
		return err
	}
	if _, err := w.Write(first[m.at.objects:]); err != nil {
		return err
	}
	for _, p := range m.parts[1:] {
		if err := writePart(ctx, w, p); err != nil {
			return err
		}
	}
	if err := writeComment(ctx, w, m.seed, m.padLen); err != nil {
		return err
	}
	_, err := w.Write(m.suffix)
	return err
}

// writePart writes one part after the first: bytes as they are, or a source
// as it writes itself.
func writePart(ctx context.Context, w io.Writer, p part) error {
	if p.src != nil {
		return p.src.writeTo(ctx, w)
	}
	_, err := w.Write(p.bytes)
	return err
}
