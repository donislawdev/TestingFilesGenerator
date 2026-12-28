// Package multipart generates the body of an HTTP request that uploads files
// the way an HTML form does (multipart/form-data, RFC 7578): each file in a
// part of its own, under one field.
//
// The file on the disk is the whole body, so its size is the size of the
// request a server's limit is checked against - nginx's client_max_body_size,
// PHP's post_max_size, Spring Boot's max-request-size - to the byte. The
// manifest gives the Content-Type line, boundary included, to send it under.
// docs/API-TESTING-2026-12-16.md section 11 has the measurements this is built
// on, and section 11.18 why the last file is what makes up the size.
package multipart

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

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
	ID = "multipart"

	generatorVersion = "1"

	// maxBody is the largest body this format plans. Far above anything a
	// disk holds, and far enough below the int64 every size here is counted in
	// that adding the parts up cannot wrap round.
	maxBody = int64(1) << 60

	// noteResized is the code of the note a body gives when its size moved
	// the last file away from the size the recipe gave it.
	noteResized = "last_file_resized"
)

func init() {
	format.Register(format.Descriptor{
		ID:          ID,
		Name:        "Form upload body",
		Extension:   ".multipart",
		MediaType:   "multipart/form-data", // IANA, RFC 7578
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,
		MinBytes:    format.WorkedOut(minimumBytes),

		Padding: format.PaddingChannel{
			// Nothing outside the files is free in a form body: the eight
			// parsers of section 11.17 refuse a preamble, an epilogue or an
			// extra field long before any size a test asks for.
			Name:  "the last file in the body, which grows or shrinks to the size asked for",
			Where: format.PlacementInside,
		},
		Label:            format.LabelInternal,
		Oracle:           "python-email-form",
		Properties:       properties(),
		Container:        &members,
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

// minimumBytes is the smallest body the default settings make: one empty
// file of the default format, measured by the code that writes it.
func minimumBytes() int64 {
	desc, err := format.Get(archive.DefaultFormat)
	if err != nil {
		panic(fmt.Sprintf("multipart: the default file format %q is not registered yet, so the smallest body cannot be worked out", archive.DefaultFormat))
	}
	s, err := parse(nil)
	if err != nil {
		panic(fmt.Sprintf("multipart: the default settings do not parse: %v", err))
	}
	boundary := boundaryOf(0)
	head := headOf(s, boundary, fileName(desc, 1), desc.MediaType)
	return int64(len(head)+len(s.eol)+len(closingOf(s, boundary))) + desc.MinBytes()
}

// fileName is the name of a file in the body when the recipe gives none: the
// format, its number among the files of that format, and the extension - the
// names eml gives the files it attaches.
func fileName(desc format.Descriptor, n int) string {
	return fmt.Sprintf("%s_%04d%s", desc.ID, n, desc.Extension)
}

// IsRequestBody says a kit sends the file as the whole body of its request
// (format.RequestBody).
func (generator) IsRequestBody() {}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	return g.PlanContext(context.Background(), r)
}

// PlanContext is Plan, stoppable between one file of the body and the next.
func (generator) PlanContext(ctx context.Context, r format.Request) (format.Plan, error) {
	if !r.SizeFromContents && r.Bytes > maxBody {
		return format.Plan{}, aboveLargest(r.Bytes)
	}
	s, err := parse(r.Properties)
	if err != nil {
		return format.Plan{}, err
	}
	groups, err := archive.GroupsThrough(ID, r, door)
	if err != nil {
		return format.Plan{}, err
	}
	if err := nameCarried(r, s, groups); err != nil {
		return format.Plan{}, err
	}
	b, err := planBody(ctx, r, s, groups)
	if err != nil {
		return format.Plan{}, err
	}
	return describe(b, groups), nil
}

// body is a planned body, handed from Plan to Write.
type body struct {
	s        settings
	boundary string
	closing  string
	parts    []part
	// empty is the head of the one part a form with no file chosen sends, and
	// nothing when the body carries files.
	empty string
	size  int64
	// fileBytes is what the files add up to, and exact whether every one of
	// them is counted rather than estimated.
	fileBytes int64
	exact     bool
	notes     []format.Note
}

// slot is a file in the body before it is planned.
type slot struct {
	desc  format.Descriptor
	name  string
	head  string
	asked int64
}

// planBody plans every file of the body. The files are real files of another
// format, each valid on its own, with seeds derived from the body's seed and
// their place in it (RC4), numbered per format across the body - eml's rules
// for the files it attaches.
//
// When the body has a size, every file but the last is the size the recipe
// gives it, and the last takes what is left (section 11.18). Every byte that
// is not a file is known before any file is planned, because the files go
// into the body as they are.
func planBody(ctx context.Context, r format.Request, s settings, groups []format.Content) (*body, error) {
	b := &body{s: s, boundary: boundaryOf(r.Seed), exact: true}
	b.closing = closingOf(s, b.boundary)
	slots, err := slotsOf(r, s, b.boundary, groups)
	if err != nil {
		return nil, err
	}
	if len(slots) == 0 {
		return emptyBody(b, r)
	}
	frame := int64(len(b.closing))
	for _, sl := range slots {
		frame += int64(len(sl.head) + len(s.eol))
	}
	last := len(slots) - 1
	for i, sl := range slots[:last] {
		if err := b.add(ctx, r, sl, i, sl.asked); err != nil {
			return nil, err
		}
	}
	if r.SizeFromContents {
		if err := b.add(ctx, r, slots[last], last, slots[last].asked); err != nil {
			return nil, err
		}
	} else if err := b.fill(ctx, r, slots[last], last, frame); err != nil {
		return nil, err
	}
	b.size = frame + b.fileBytes
	if b.size > maxBody {
		return nil, tooLarge(b.size)
	}
	if !r.SizeFromContents && b.size != r.Bytes {
		return nil, core.Defect(fmt.Errorf("multipart: the body comes to %d B and %d B were planned", b.size, r.Bytes))
	}
	return b, nil
}

// slotsOf names every file of the body and writes the lines above it.
func slotsOf(r format.Request, s settings, boundary string, groups []format.Content) ([]slot, error) {
	total := 0
	for _, g := range groups {
		total += g.Count
	}
	out := make([]slot, 0, total)
	numbered := map[string]int{}
	for _, g := range groups {
		desc, err := format.Get(g.Format)
		if err != nil {
			return nil, err
		}
		for range g.Count {
			numbered[desc.ID]++
			name := nameOf(r, desc, numbered[desc.ID])
			out = append(out, slot{desc: desc, name: name, head: headOf(s, boundary, name, desc.MediaType), asked: g.Bytes})
		}
	}
	return out, nil
}

// nameOf is the name the n-th file of its format goes under: the one send-as
// gives, or one made of the format and the number.
func nameOf(r format.Request, desc format.Descriptor, n int) string {
	if r.SendAs != "" {
		return r.SendAs
	}
	return fileName(desc, n)
}

// nameCarried refuses send-as where the body would write no file name: with
// filename_style none, or with no file in it. Taken, the name would be lost
// without a word (rule 6), since a kit sends the body as it is and cannot put
// it back. json-base64 refuses the same with name_field none.
func nameCarried(r format.Request, s settings, groups []format.Content) error {
	if r.SendAs == "" {
		return nil
	}
	if s.names == NoName {
		return &format.PropertyValueError{Format: ID, Key: FilenameStyle, Value: NoName,
			Reason: core.Says("multipart.NoNameForSendAs", "send-as gives the files a name, and with filename_style none the body writes no file name"),
			Remedy: core.Says("multipart.NoNameForSendAsFix", "Choose another filename_style, or drop send-as")}
	}
	files := 0
	for _, g := range groups {
		files += g.Count
	}
	if files == 0 {
		return &format.PropertyValueError{Format: ID, Key: Files, Value: "0",
			Reason: core.Says("multipart.NoFileForSendAs", "send-as gives the files a name, and a body with no file has none to give it"),
			Remedy: core.Says("multipart.NoFileForSendAsFix", "Ask for at least one file, or drop send-as")}
	}
	return nil
}

// emptyBody is the body of a form with no file chosen: one part with an empty
// name and no bytes, which is what a browser sends (section 11.10). Its size
// is fixed, so it is the one size this format has to refuse above as well as
// below.
func emptyBody(b *body, r format.Request) (*body, error) {
	b.empty = headOf(b.s, b.boundary, "", "")
	b.size = int64(len(b.empty) + len(b.s.eol) + len(b.closing))
	if r.SizeFromContents || r.Bytes == b.size {
		return b, nil
	}
	// One size fits, so the advice names it on both sides: "or more" below
	// would send a person to a size refused from above.
	reason := core.Says("multipart.ABodyWithNoFileIsOnePart", "a body with no file chosen is one empty part and its boundaries")
	hint := core.Says("multipart.AskForTheEmptyBodyOrFiles", "Ask for %d B, or for at least one file to take the rest.", core.A("Size", b.size))
	if r.Bytes < b.size {
		return nil, &format.BelowMinimumError{Format: "multipart", Requested: r.Bytes, Minimum: b.size, Reason: reason, Hint: hint}
	}
	return nil, &format.AboveMaximumError{Format: "multipart", Requested: r.Bytes, Maximum: b.size, Reason: reason, Hint: hint}
}

// add plans one file of the size asked and puts it in the body.
func (b *body) add(ctx context.Context, r format.Request, sl slot, place int, size int64) error {
	cp, err := format.PlanWith(ctx, sl.desc.Generator, format.Request{Bytes: size, Seed: core.FileSeed(r.Seed, place), Label: r.Label})
	if err != nil {
		return format.MemberRefused(ctx, core.Says("multipart.TheFileCannotBe", "multipart: the %s file cannot be made: %w", core.A("Format", sl.desc.ID), core.A("Err", err)), err)
	}
	return b.put(sl, cp)
}

// put counts a planned file into the body.
func (b *body) put(sl slot, cp format.Plan) error {
	if cp.Bytes > maxBody {
		return tooLarge(cp.Bytes)
	}
	if b.fileBytes += cp.Bytes; b.fileBytes > maxBody {
		return tooLarge(b.fileBytes)
	}
	b.exact = b.exact && cp.Exact
	b.parts = append(b.parts, part{desc: sl.desc, plan: cp, name: sl.name, head: sl.head})
	return nil
}

// fill plans the last file at what the body has left once its frame and the
// other files are counted. A size the file refuses is the body's size refused:
// the refusal names the body's own floor or ceiling, worked out from the
// file's, so a search for the smallest body jumps straight to it.
func (b *body) fill(ctx context.Context, r format.Request, sl slot, place int, frame int64) error {
	before := frame + b.fileBytes
	rest := max(r.Bytes-before, 0)
	cp, err := format.PlanWith(ctx, sl.desc.Generator, format.Request{Bytes: rest, Seed: core.FileSeed(r.Seed, place), Label: r.Label})
	if err == nil && r.Bytes < before {
		// Even an empty file does not fit. The smallest body is the frame and
		// the other files with this file at its smallest, which an empty one
		// that planned is.
		err = &format.BelowMinimumError{Minimum: 0}
	}
	var below *format.BelowMinimumError
	var above *format.AboveMaximumError
	switch {
	case errors.As(err, &below):
		return &format.BelowMinimumError{Format: "multipart", Requested: r.Bytes, Minimum: before + below.Minimum, AtLeast: below.AtLeast,
			Reason: framed(),
			Hint:   core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", before+below.Minimum))}
	case errors.As(err, &above):
		return &format.AboveMaximumError{Format: "multipart", Requested: r.Bytes, Maximum: before + above.Maximum,
			Reason: core.Says("multipart.TheLastFileHasAMaximum", "the last file takes what the body has left, and a %s file is at most %d B",
				core.A("Format", sl.desc.ID), core.A("Most", above.Maximum)),
			Hint: core.Says("multipart.AskForBOrLess", "Ask for %d B or less.", core.A("Most", before+above.Maximum))}
	case err != nil:
		return format.MemberRefused(ctx, core.Says("multipart.TheFileCannotBe", "multipart: the %s file cannot be made: %w", core.A("Format", sl.desc.ID), core.A("Err", err)), err)
	}
	if stated(r) && cp.Bytes != sl.asked {
		b.notes = append(b.notes, format.Note{Code: noteResized, Detail: core.Says("multipart.TheLastFileIsResized",
			"The body is %d B, so its last file, %s, is %d B rather than the %d B asked for. The other files keep their sizes.",
			core.A("Bytes", r.Bytes), core.A("Name", sl.name), core.A("Got", cp.Bytes), core.A("Asked", sl.asked))})
	}
	return b.put(sl, cp)
}

// stated says the recipe gave the files a size of its own - through contains
// or through file_size. A size nobody gave is the default, and the body's
// size replacing it says nothing anybody asked for.
func stated(r format.Request) bool {
	return r.Contains != nil || r.Properties[FileSize] != ""
}

// framed is why a body is as large as it is, for the refusal of a size below
// it.
func framed() core.Said {
	return core.Says("multipart.ABodyHoldsItsFilesAndFrame", "a form body holds a boundary line and part headers around every file, and the files themselves")
}

// aboveLargest refuses a body asked for above the largest this format counts
// in, before the files it carries are planned.
func aboveLargest(asked int64) error {
	return &format.AboveMaximumError{
		Format:    "multipart",
		Requested: asked,
		Maximum:   maxBody,
		Reason:    core.Says("multipart.ABodyThisLargeCannotBe", "a body this large cannot be counted to the byte in this build"),
		Hint:      core.Says("multipart.AskForBOrLess", "Ask for %d B or less.", core.A("Most", maxBody)),
	}
}

// tooLarge refuses files that add up past maxBody.
func tooLarge(asked int64) error {
	return &format.AboveMaximumError{
		Format:    "multipart",
		Requested: asked,
		Maximum:   maxBody,
		Reason:    core.Says("multipart.ABodyThisLargeCannotBe", "a body this large cannot be counted to the byte in this build"),
		Hint:      core.Says("multipart.AskForSmallerFiles", "Ask for fewer or smaller files."),
	}
}

// describe is the plan and what reaches the manifest - public names under
// rule 10, approved on 2026-12-16 (docs/API-TESTING-2026-12-16.md section
// 11.16).
func describe(b *body, groups []format.Content) format.Plan {
	labelled := false
	for _, p := range b.parts {
		if on, _ := p.plan.Properties[format.PropertyLabelEmbedded].(bool); on {
			labelled = true
		}
	}
	p := format.Plan{
		Bytes:       b.size,
		Exact:       b.exact,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			format.PropertyContentType:   "multipart/form-data; boundary=" + b.boundary,
			"boundary":                   b.boundary,
			Field:                        b.s.field,
			Files:                        len(b.parts),
			"contains":                   archive.ContentSummary(asMade(groups, b)),
			"file_bytes":                 b.fileBytes,
			format.PropertyLabelEmbedded: labelled,
		},
		Memo: b,
	}
	plan := func(p part) format.Plan { return p.plan }
	p.Holds = format.OneAtATime(b.parts, plan)
	p.Notes = append(slices.Clone(b.notes), format.NotesInside(b.parts, func(_ int, p part) (string, format.Plan) { return p.name, p.plan })...)
	return p
}

// asMade is the groups of files as the body holds them: the last file on a
// group of its own when the body's size gave it another size than the rest
// of its group, so contains in the manifest never states a size no file has.
func asMade(groups []format.Content, b *body) []format.Content {
	out := slices.Clone(groups)
	if len(b.parts) == 0 {
		return out
	}
	got := b.parts[len(b.parts)-1].plan.Bytes
	for i := len(out) - 1; i >= 0; i-- {
		g := out[i]
		if g.Count == 0 {
			continue
		}
		if g.Bytes == got {
			return out
		}
		if g.Count == 1 {
			out[i].Bytes = got
			return out
		}
		out[i].Count--
		return slices.Insert(out, i+1, format.Content{Format: g.Format, Count: 1, Bytes: got})
	}
	return out
}

// Write writes the body and marks its map: the lines above the first file
// are structure, everything from the first file's first byte to the last
// file's last byte is content - the lines between files with them, as an
// archive's entries are content with their headers - and the closing line is
// the end.
func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	b, ok := p.Memo.(*body)
	if !ok {
		return core.Defect(fmt.Errorf("multipart: the plan was not produced by this generator"))
	}
	o := &out{w: w}
	eol := b.s.eol
	if len(b.parts) == 0 {
		format.Mark(w, format.RoleStructure, 0, int64(len(b.empty)))
		o.put(b.empty)
		format.Mark(w, format.RoleEnd, o.n, int64(len(eol)+len(b.closing)))
		o.put(eol, b.closing)
		return o.err
	}
	first := int64(len(b.parts[0].head))
	content := b.size - first - int64(len(eol)+len(b.closing))
	format.Mark(w, format.RoleStructure, 0, first)
	for i := range b.parts {
		o.file(ctx, &b.parts[i], i == 0, content)
		if o.err != nil {
			// A damage that cuts the body stops the writing here, and a mark
			// after the cut would put the end where the cut fell.
			return o.err
		}
		if i == len(b.parts)-1 {
			format.Mark(w, format.RoleEnd, o.n, int64(len(eol)+len(b.closing)))
		}
		o.put(eol)
	}
	o.put(b.closing)
	return o.err
}

// out is the body being written: where it is, and the first error, after
// which nothing more is written.
type out struct {
	w   io.Writer
	n   int64
	err error
}

// put writes the lines given, in order.
func (o *out) put(lines ...string) {
	for _, l := range lines {
		if o.err != nil {
			return
		}
		n, err := io.WriteString(o.w, l)
		o.n += int64(n)
		o.err = err
	}
}

// file writes one part's lines and its file, made by its own generator as it
// is written. The file writes through a counter rather than to w, so the marks
// of its own map go nowhere rather than into the body's (format.Mark).
func (o *out) file(ctx context.Context, p *part, first bool, content int64) {
	o.put(p.head)
	if o.err != nil {
		return
	}
	if first && content > 0 {
		format.Mark(o.w, format.RoleContent, o.n, content)
	}
	c := format.Counter{W: o.w}
	if err := p.desc.Generator.Write(ctx, &c, p.plan); err != nil {
		o.err = err
		return
	}
	o.n += c.N
	if c.N != p.plan.Bytes {
		o.err = core.Defect(fmt.Errorf("multipart: the %s file %s came out as %d B where its plan gives %d B", p.desc.ID, p.name, c.N, p.plan.Bytes))
	}
}
