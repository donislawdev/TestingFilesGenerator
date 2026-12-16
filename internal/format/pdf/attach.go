package pdf

// The files a document carries: planned before a byte is written, and written
// by their own generators straight into the document.

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
)

// The keys of the three attachment settings, the words eml uses for its own.
const (
	attachmentsKey      = "attachments"
	attachmentFormatKey = "attachment_format"
	attachmentSizeKey   = "attachment_size"

	// attachedFiles is the block of settings for the files a document
	// carries, the heading eml gives its own.
	attachedFiles = "Attached files"

	// largestCarried is the most the attached files of one document may
	// come to, the largest message eml plans. Far above anything a disk
	// holds, and far enough below the int64 every offset is counted in that
	// the document's own objects added to them cannot wrap round: three
	// files of 2^62 B wrapped to a document of 1 kB, planned without a word,
	// on 2026-12-15.
	largestCarried = int64(1) << 60
)

var members = format.Members{Count: attachmentsKey, Format: attachmentFormatKey, Size: attachmentSizeKey}

// door is how this format names its contents, for archive.GroupsThrough. A
// document may carry a document: the one inside has the settings nobody
// changed, and those attach nothing, so it goes one deep and no further.
var door = archive.Door{
	Members:      members,
	DefaultCount: 0,
	Fewer:        core.Says("pdf.AskForAttachmentsOrFewer", "Ask for %d attachments or fewer.", core.A("Max", archive.MaxMembers)),
	Nests:        true,
}

// attached is one file the document carries.
type attached struct {
	desc format.Descriptor
	plan format.Plan
	// name is the file's name in the document, as a reader lists it.
	name string
}

// attachments plans every file the document carries, in the order the
// groups r describes give them, with seeds derived from the document's seed
// and their place in it (RC4), numbered per format the way eml and the
// archives number theirs. The groups come back too, for the manifest.
func attachments(ctx context.Context, r format.Request) ([]*attached, []format.Content, error) {
	groups, err := archive.GroupsThrough("pdf", r, door)
	if err != nil {
		return nil, nil, err
	}
	var out []*attached
	numbered := map[string]int{}
	for _, g := range groups {
		if out, err = planGroup(ctx, r, g, out, numbered); err != nil {
			return nil, nil, err
		}
	}
	if err := carriedFits(out); err != nil {
		return nil, nil, err
	}
	return out, groups, nil
}

// carriedFits refuses attached files that come to more than largestCarried,
// counted so that the sum itself cannot wrap round on the way.
func carriedFits(files []*attached) error {
	var total int64
	for _, f := range files {
		var err error
		if total, err = core.AddSizes(total, f.plan.Bytes); err != nil {
			return err
		}
	}
	if total <= largestCarried {
		return nil
	}
	return &format.AboveMaximumError{
		Format:    "PDF",
		Requested: total,
		Maximum:   largestCarried,
		Reason:    core.Says("pdf.TheAttachedFilesComeToMore", "the attached files come to more than a document of this build can count to the byte"),
		Hint:      core.Says("pdf.AskForFewerOrSmallerAttached", "Ask for fewer or smaller attached files."),
	}
}

// planGroup plans the files of one group after those in out, numbering
// each format on from where numbered left it.
func planGroup(ctx context.Context, r format.Request, g format.Content, out []*attached, numbered map[string]int) ([]*attached, error) {
	desc, err := format.Get(g.Format)
	if err != nil {
		return nil, err
	}
	for range g.Count {
		req := format.Request{Bytes: g.Bytes, Seed: core.FileSeed(r.Seed, len(out)), Label: r.Label}
		plan, err := format.PlanWith(ctx, desc.Generator, req)
		if err != nil {
			return nil, format.MemberRefused(ctx, core.Says("pdf.TheAttachedFileCannotBe",
				"pdf: the attached %s file cannot be made: %w", core.A("Format", desc.ID), core.A("Err", err)), err)
		}
		numbered[desc.ID]++
		name := fmt.Sprintf("%s_%04d%s", desc.ID, numbered[desc.ID], desc.Extension)
		out = append(out, &attached{desc: desc, plan: plan, name: name})
	}
	return out, nil
}

// fileObjects is the specification of every attached file, numbered from
// first, and their streams after them, which come last in the document so
// that no object of the document's own stands behind a file of any size.
func fileObjects(files []*attached, first int) []object {
	objects := make([]object, 0, 2*len(files))
	for i, f := range files {
		objects = append(objects, plain(fmt.Sprintf("<</Type/Filespec/F(%s)/EF<</F %s>>>>",
			escapeString(f.name), ref(first+len(files)+i))))
	}
	for _, f := range files {
		objects = append(objects, sourceStream("/Type/EmbeddedFile/Subtype/"+pdfName(f.desc.MediaType), f))
	}
	return objects
}

// embeddedFiles is the entry of the catalog that lists the attached files by
// name, the specification of each numbered from first. A reader looks a name
// up by halving, so the names go in the order of their bytes.
func embeddedFiles(files []*attached, first int) string {
	order := make([]int, len(files))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return files[order[a]].name < files[order[b]].name })
	var b strings.Builder
	b.WriteString("/Names<</EmbeddedFiles<</Names[")
	for n, i := range order {
		if n > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "(%s) %s", escapeString(files[i].name), ref(first+i))
	}
	b.WriteString("]>>>>")
	return b.String()
}

// pdfName is s written as a PDF name, every byte outside the printable ones
// or among the delimiters written as #XX - the slash of a media type included.
func pdfName(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '!' || c > '~' || strings.IndexByte("()<>[]{}/%#", c) >= 0 {
			fmt.Fprintf(&b, "#%02X", c)
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func (f *attached) length() int64 { return f.plan.Bytes }

func (f *attached) writeTo(ctx context.Context, w io.Writer) error { return writeAttached(ctx, w, f) }

// writeAttached writes one attached file through its own generator. Its marks
// go nowhere, because a file inside a file maps its own regions and not the
// document's (format.Mark), and a file that comes out other than its plan is a
// defect - every offset after it rests on that size.
func writeAttached(ctx context.Context, w io.Writer, f *attached) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c := format.Counter{W: w}
	if err := f.desc.Generator.Write(ctx, &c, f.plan); err != nil {
		return err
	}
	if c.N != f.plan.Bytes {
		return core.Defect(fmt.Errorf("pdf: the attached %s file came out as %d B where its plan gives %d B",
			f.desc.ID, c.N, f.plan.Bytes))
	}
	return nil
}

// describeAttachments adds what the manifest says about the attached files:
// how many, what they are and how many bytes they come to - the keys eml gives
// its own, so a test written against one reads the other the same way.
func describeAttachments(props map[string]any, files []*attached, groups []format.Content) {
	props[attachmentsKey] = len(files)
	if len(files) == 0 {
		return
	}
	var raw int64
	for _, f := range files {
		raw += f.plan.Bytes
	}
	props["contains"] = archive.ContentSummary(groups)
	props["attachment_bytes"] = raw
	if len(groups) == 1 {
		props[attachmentFormatKey] = groups[0].Format
		props[attachmentSizeKey] = groups[0].Bytes
	}
}

// beyondTheTable refuses attached files that would put an object further into
// the document than its cross reference table can point (largestOffset).
func beyondTheTable(at int64) error {
	return core.Refuse(core.Says("pdf.AttachedFilesBeyondTheTable",
		"pdf: the last attached file would start at %d B, and a PDF can point at nothing that starts after %d B. "+
			"Ask for fewer or smaller attached files, since only the last one may reach past that point, or put them in a zip.",
		core.A("At", at), core.A("Largest", int64(largestOffset))))
}
