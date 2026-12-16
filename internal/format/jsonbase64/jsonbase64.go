// Package jsonbase64 generates the body of an HTTP request that uploads one
// file inside JSON, in base64, the way many APIs take a file:
// {"filename":"...","content_type":"...","file":"<base64>"}.
//
// The file on the disk is the whole body, so its size is the size of the
// request a server's limit is checked against, to the byte. base64 makes the
// body a third larger than the file, which is the test: a file of three
// quarters of the limit is refused. docs/API-TESTING-2026-12-16.md section
// 11.16 has the design and section 11.17 the decoders measured.
package jsonbase64

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"

	// The default file of a body is a txt, and the smallest body is worked
	// out with it while this package registers. Without the import Go starts
	// the packages in the order of their paths, and txt comes after this one.
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/txt"
)

const (
	// ID is the format's name, in recipes and in refusals.
	ID = "json-base64"

	generatorVersion = "1"

	// maxBody is the largest body this format plans, for the reason
	// multipart gives.
	maxBody = int64(1) << 60

	// mimeLine is how many characters of base64 a line of mime holds, and
	// mimeBreak the line break between two, written into the JSON string as
	// its escapes.
	mimeLine  = 76
	mimeBreak = `\r\n`
)

func init() {
	format.Register(format.Descriptor{
		ID:          ID,
		Name:        "JSON body with a file in base64",
		Extension:   ".json",
		MediaType:   "application/json", // IANA, RFC 8259
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,
		MinBytes:    minimumBytes(),

		Padding: format.PaddingChannel{
			// base64 grows four characters at a time, and the up to three
			// bytes it cannot reach are white space, which RFC 8259 section
			// 2 allows around a closing brace.
			Name:  "the file in the body, and spaces before the closing brace",
			Where: format.PlacementEnd,
		},
		Label:            format.LabelInternal,
		Oracle:           "python-json-base64",
		Properties:       properties(),
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

// minimumBytes is the smallest body the default settings make: an empty file
// of the default format, measured by the code that writes it.
func minimumBytes() int64 {
	desc, err := format.Get(archive.DefaultFormat)
	if err != nil {
		panic(fmt.Sprintf("json-base64: the default file format %q is not registered yet, so the smallest body cannot be worked out", archive.DefaultFormat))
	}
	s, err := parse(format.Request{})
	if err != nil {
		panic(fmt.Sprintf("json-base64: the default settings do not parse: %v", err))
	}
	d := docOf(s, fileName(desc))
	return d.frame() + encodedLength(s.encoding, desc.MinBytes)
}

// fileName is the name of the file when the recipe gives none.
func fileName(desc format.Descriptor) string {
	return desc.ID + "_0001" + desc.Extension
}

// IsRequestBody says a kit sends the file as the whole body of its request
// (format.RequestBody).
func (generator) IsRequestBody() {}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	return g.PlanContext(context.Background(), r)
}

// PlanContext is Plan, stoppable while the file inside is planned.
func (generator) PlanContext(ctx context.Context, r format.Request) (format.Plan, error) {
	if r.Bytes > maxBody {
		return format.Plan{}, aboveLargest(r.Bytes)
	}
	s, err := parse(r)
	if err != nil {
		return format.Plan{}, err
	}
	desc, err := format.Get(s.format)
	if err != nil {
		return format.Plan{}, err
	}
	name := r.SendAs
	if name == "" {
		name = fileName(desc)
	}
	d := docOf(s, name)
	room := r.Bytes - d.frame()
	n := largestFitting(s.encoding, max(room, 0))
	cp, err := format.PlanWith(ctx, desc.Generator, format.Request{Bytes: n, Seed: core.FileSeed(r.Seed, 0), Label: r.Label})
	if err == nil && room < 0 {
		err = &format.BelowMinimumError{Minimum: 0}
	}
	if err != nil {
		return format.Plan{}, refused(ctx, r, d, desc, err)
	}
	d.file, d.fileDesc = cp, desc
	d.spaces = room - encodedLength(s.encoding, cp.Bytes)
	return describe(d, r), nil
}

// refused turns a size the file refuses into the body's size refused, with
// the body's own floor or ceiling worked out from the file's, and any other
// refusal into the file's.
func refused(ctx context.Context, r format.Request, d *doc, desc format.Descriptor, err error) error {
	var below *format.BelowMinimumError
	var above *format.AboveMaximumError
	switch {
	case errors.As(err, &below):
		least := d.frame() + encodedLength(d.s.encoding, below.Minimum)
		return &format.BelowMinimumError{Format: ID, Requested: r.Bytes, Minimum: least, AtLeast: below.AtLeast,
			Reason: core.Says("jsonbase64.ABodyHoldsItsKeysAndFile", "a JSON body holds its keys and the file in base64, which is a third larger than the file"),
			Hint:   core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", least))}
	case errors.As(err, &above):
		// The largest body whose file is not past the file's largest: base64
		// of the next size up, one byte short of it.
		most := d.frame() + encodedLength(d.s.encoding, above.Maximum+1) - 1
		return &format.AboveMaximumError{Format: ID, Requested: r.Bytes, Maximum: most,
			Reason: core.Says("jsonbase64.TheFileHasAMaximum", "the file takes what the keys leave, and a %s file is at most %d B",
				core.A("Format", desc.ID), core.A("Most", above.Maximum)),
			Hint: core.Says("jsonbase64.AskForBOrLess", "Ask for %d B or less.", core.A("Most", most))}
	}
	return format.MemberRefused(ctx, core.Says("jsonbase64.TheFileCannotBe", "json-base64: the %s file cannot be made: %w", core.A("Format", desc.ID), core.A("Err", err)), err)
}

// aboveLargest refuses a body asked for above the largest this format counts
// in, before the file is planned.
func aboveLargest(asked int64) error {
	return &format.AboveMaximumError{
		Format:    ID,
		Requested: asked,
		Maximum:   maxBody,
		Reason:    core.Says("jsonbase64.ABodyThisLargeCannotBe", "a body this large cannot be counted to the byte in this build"),
		Hint:      core.Says("jsonbase64.AskForBOrLess", "Ask for %d B or less.", core.A("Most", maxBody)),
	}
}

// encodedLength is how many characters n bytes take in the JSON string.
func encodedLength(encoding string, n int64) int64 {
	if encoding == Base64URL {
		// No = at the end: four characters for three bytes, and two or three
		// for the one or two left over.
		return n/3*4 + [3]int64{0, 2, 3}[n%3]
	}
	chars := (n + 2) / 3 * 4
	if encoding == MIME && chars > 0 {
		chars += (chars - 1) / mimeLine * int64(len(mimeBreak))
	}
	return chars
}

// largestFitting is the largest file whose base64 fits in room characters.
// The length only grows with the file, so it is found by halving.
func largestFitting(encoding string, room int64) int64 {
	lo, hi := int64(0), room
	for lo < hi {
		mid := lo + (hi-lo+1)/2
		if encodedLength(encoding, mid) <= room {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// doc is a planned body, handed from Plan to Write.
type doc struct {
	s settings
	// open is every byte in front of the base64: the brace, the name and the
	// type with their keys, the file's key and the opening quote, and a data
	// URL's head.
	open     string
	file     format.Plan
	fileDesc format.Descriptor
	// spaces is the white space before the closing brace.
	spaces int64
}

// docOf lays out the bytes around the file.
func docOf(s settings, name string) *doc {
	media := format.KnownNameTypes().Of(name)
	var b strings.Builder
	b.WriteString("{")
	if s.name != NoKey {
		b.WriteString(quoted(s.name) + ":" + quoted(name) + ",")
	}
	if s.kind != NoKey {
		b.WriteString(quoted(s.kind) + ":" + quoted(media) + ",")
	}
	b.WriteString(quoted(s.field) + `:"`)
	if s.encoding == DataURI {
		b.WriteString(jsonEscaped("data:" + media + ";base64,"))
	}
	return &doc{s: s, open: b.String()}
}

// frame is every byte of the body but the base64 and the spaces: what is in
// front of it, the closing quote and the closing brace.
func (d *doc) frame() int64 { return int64(len(d.open)) + 2 }

// quoted is text as a JSON string.
func quoted(text string) string { return `"` + jsonEscaped(text) + `"` }

// jsonEscaped is text with what RFC 8259 section 7 requires escaped: the
// quote, the backslash and every control character. Everything else is
// written as it is, in UTF-8, which every parser reads.
func jsonEscaped(text string) string {
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < 0x20:
			fmt.Fprintf(&b, `\u%04x`, c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// describe is the plan and what reaches the manifest - public names under
// rule 10, approved on 2026-12-16 (docs/API-TESTING-2026-12-16.md section
// 11.16).
func describe(d *doc, r format.Request) format.Plan {
	labelled, _ := d.file.Properties[format.PropertyLabelEmbedded].(bool)
	encoded := encodedLength(d.s.encoding, d.file.Bytes)
	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       d.file.Exact,
		Determinism: format.DeterminismByte,
		Holds:       d.file.Holds,
		Properties: map[string]any{
			format.PropertyContentType:   "application/json",
			Field:                        d.s.field,
			NameField:                    d.s.name,
			TypeField:                    d.s.kind,
			FileEncoding:                 d.s.encoding,
			"file_bytes":                 d.file.Bytes,
			"encoded_bytes":              encoded,
			format.PropertyLabelEmbedded: labelled,
		},
		Memo: d,
	}
	name := r.SendAs
	if name == "" {
		name = fileName(d.fileDesc)
	}
	p.Notes = format.NotesInside([]format.Plan{d.file}, func(_ int, f format.Plan) (string, format.Plan) { return name, f })
	return p
}

// Write writes the body and marks its map: everything in front of the base64
// is structure, the base64 is content, and the closing quote and brace are
// the end, with the spaces between them the padding.
func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	d, ok := p.Memo.(*doc)
	if !ok {
		return core.Defect(fmt.Errorf("json-base64: the plan was not produced by this generator"))
	}
	at := int64(len(d.open))
	format.Mark(w, format.RoleStructure, 0, at)
	if _, err := io.WriteString(w, d.open); err != nil {
		return err
	}
	encoded := encodedLength(d.s.encoding, d.file.Bytes)
	if encoded > 0 {
		format.Mark(w, format.RoleContent, at, encoded)
	}
	c := format.Counter{W: w}
	if err := d.encode(ctx, &c); err != nil {
		return err
	}
	if c.N != encoded {
		return core.Defect(fmt.Errorf("json-base64: the file came out as %d characters where its plan gives %d", c.N, encoded))
	}
	at += encoded
	format.Mark(w, format.RoleEnd, at, 1)
	format.Mark(w, format.RolePadding, at+1, d.spaces)
	format.Mark(w, format.RoleEnd, at+1+d.spaces, 1)
	_, err := io.WriteString(w, `"`+strings.Repeat(" ", int(d.spaces))+"}")
	return err
}

// encode writes the file, made by its own generator as it is written, through
// the encoder the encoding asks for. The file writes to an encoder rather
// than to w, so the marks of its own map go nowhere rather than into the
// body's (format.Mark).
func (d *doc) encode(ctx context.Context, w io.Writer) error {
	enc := base64.StdEncoding
	if d.s.encoding == Base64URL {
		enc = base64.RawURLEncoding
	}
	var to io.Writer = w
	if d.s.encoding == MIME {
		to = &lines{w: w}
	}
	e := base64.NewEncoder(enc, to)
	if err := d.fileDesc.Generator.Write(ctx, e, d.file); err != nil {
		return err
	}
	return e.Close()
}

// lines breaks base64 into lines of 76 characters with the escapes of a CR
// and an LF between them. The break goes in front of the next character
// rather than after the 76th, so the last line never ends in one.
type lines struct {
	w   io.Writer
	col int
}

func (l *lines) Write(p []byte) (int, error) {
	written := 0
	for len(p) > 0 {
		if err := l.breakWhenFull(); err != nil {
			return written, err
		}
		k := min(mimeLine-l.col, len(p))
		if err := core.WriteAll(l.w, p[:k]); err != nil {
			return written, err
		}
		l.col += k
		written += k
		p = p[k:]
	}
	return written, nil
}

// breakWhenFull starts a new line once the one being written holds 76
// characters.
func (l *lines) breakWhenFull() error {
	if l.col < mimeLine {
		return nil
	}
	l.col = 0
	_, err := io.WriteString(l.w, mimeBreak)
	return err
}
