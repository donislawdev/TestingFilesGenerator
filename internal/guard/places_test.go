package guard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The places of a format's structure a damage can be aimed at
// (format.Place, docs/PDF-PR2-2026-12-15.md section 13): marked by the
// generator, read back here from the file's own bytes, and refused where a
// format has none.

// placeRecorder keeps the bytes a generator writes, every place it marks, and
// every mark that came after a byte of its own place had gone out - the order
// a damage aimed at the place needs, since it holds the bytes back as they
// arrive.
type placeRecorder struct {
	bytes.Buffer
	marks []format.Place
	late  []string
}

func (r *placeRecorder) MarkPlace(p format.Place) {
	if int64(r.Len()) > p.At {
		r.late = append(r.late, fmt.Sprintf("%s marked at %d after %d B had gone out", p.Name, p.At, r.Len()))
	}
	r.marks = append(r.marks, p)
}

// placeReader says what is wrong with the bytes a place was marked on, or
// nothing when they are what the place is called. It sees every mark of the
// file, for a place that is read through another one - an object number
// through the cross reference table.
type placeReader func(file []byte, p format.Place, all []format.Place) string

// placeReaders reads each place every format declares, written to the
// format's rules rather than to the generator's code. A place with no reader
// here is red in the guard below, so a new place is read back the day it is
// declared.
var placeReaders = map[string]placeReader{
	// ISO 32000-1 section 7.5.4: the keyword xref, then the subsections, and
	// the trailer right after the last entry.
	"pdf.xref": func(file []byte, p format.Place, _ []format.Place) string {
		b := file[p.At : p.At+p.Length]
		switch {
		case !bytes.HasPrefix(b, []byte("xref")):
			return "does not start with the keyword xref"
		case !bytes.HasPrefix(file[p.At+p.Length:], []byte("trailer")):
			return "is not followed by the trailer"
		case !bytes.Contains(b, []byte(" n")):
			return "holds no entry of an object in use"
		}
		return ""
	},
	// Section 7.5.5: the offset of the cross reference table, on the line
	// after the keyword startxref.
	"pdf.startxref": func(file []byte, p format.Place, _ []format.Place) string {
		n, why := placeNumber(file, p)
		switch {
		case why != "":
			return why
		case !bytes.HasSuffix(bytes.TrimRight(file[:p.At], "\r\n"), []byte("startxref")):
			return "does not follow the keyword startxref"
		case n >= int64(len(file)) || !bytes.HasPrefix(file[n:], []byte("xref")):
			return fmt.Sprintf("says the table is at %d, and no table starts there", n)
		}
		return ""
	},
	// Section 7.5.5: the last line of the file.
	"pdf.eof": func(file []byte, p format.Place, _ []format.Place) string {
		switch {
		case string(file[p.At:p.At+p.Length]) != "%%EOF":
			return fmt.Sprintf("holds %q rather than %%%%EOF", file[p.At:p.At+p.Length])
		case len(bytes.TrimSpace(file[p.At+p.Length:])) != 0:
			return "is not the end of the file"
		}
		return ""
	},
	// Section 7.3.8: the number of bytes from the line after the keyword
	// stream to the end of line before endstream.
	"pdf.stream-length": func(file []byte, p format.Place, _ []format.Place) string {
		n, why := placeNumber(file, p)
		if why != "" {
			return why
		}
		if !bytes.HasSuffix(file[:p.At], []byte("/Length ")) {
			return "is not the value of a /Length key"
		}
		// The dictionary this value is in ends, and the keyword stream and
		// one end of line follow it.
		keyword := streamKeyword.FindIndex(file[p.At:])
		if keyword == nil {
			return "is followed by no stream"
		}
		end := p.At + int64(keyword[1]) + n
		if end > int64(len(file)) || !bytes.HasPrefix(bytes.TrimLeft(file[end:], "\r\n"), []byte("endstream")) {
			return fmt.Sprintf("says the stream is %d B, and endstream does not follow that many", n)
		}
		return ""
	},
	// Section 7.7.2: the catalog's page tree, an object of type Pages, found
	// through the cross reference table as a reader finds it.
	"pdf.pages": func(file []byte, p format.Place, all []format.Place) string {
		n, why := placeNumber(file, p)
		switch {
		case why != "":
			return why
		case !bytes.HasSuffix(file[:p.At], []byte("/Pages ")) || !bytes.HasPrefix(file[p.At+p.Length:], []byte(" 0 R")):
			return "is not the object number of a /Pages reference"
		}
		at, ok := pdfObjectAt(file, all, n)
		if !ok {
			return fmt.Sprintf("names object %d, which the cross reference table does not hold", n)
		}
		end := bytes.Index(file[at:], []byte("endobj"))
		if end < 0 || !bytes.Contains(file[at:at+int64(end)], []byte("/Type/Pages")) {
			return fmt.Sprintf("names object %d, which is not a page tree", n)
		}
		return ""
	},
}

// streamKeyword is the end of a stream's dictionary, the keyword stream and
// the end of line its data starts after (ISO 32000-1 section 7.3.8.1).
var streamKeyword = regexp.MustCompile(`^[^>]*>>[ \t\r\n]*stream(\r\n|\n)`)

// placeNumber is the decimal number a place holds, or why it holds none.
func placeNumber(file []byte, p format.Place) (int64, string) {
	b := file[p.At : p.At+p.Length]
	n, err := strconv.ParseInt(string(b), 10, 64)
	if err != nil || bytes.ContainsFunc(b, func(r rune) bool { return r < '0' || r > '9' }) {
		return 0, fmt.Sprintf("holds %q, which is not a number", b)
	}
	return n, ""
}

// pdfObjectAt is where the cross reference table among the marks says object
// n starts. Read from the table rather than by searching for "n 0 obj",
// because an attached PDF carries objects of the same numbers inside it.
func pdfObjectAt(file []byte, all []format.Place, n int64) (int64, bool) {
	for _, m := range all {
		if m.Name != "pdf.xref" {
			continue
		}
		lines := bytes.Split(file[m.At:m.At+m.Length], []byte("\n"))
		if int(n)+2 >= len(lines) || len(lines[n+2]) < 10 {
			return 0, false
		}
		at, err := strconv.ParseInt(string(lines[n+2][:10]), 10, 64)
		return at, err == nil && at < int64(len(file))
	}
	return 0, false
}

// placeExtras are settings together, beyond the one-at-a-time sweep, for a
// format whose places move with them: a PDF compressed, locked, scanned and
// carrying attached PDFs of its own, whose objects share numbers with the
// document's.
var placeExtras = map[string][]map[string]string{
	"pdf": {
		{"compression": "best", "encryption": "aes-256", "pdf_version": "1.7", "form_fields": "all", "links": "both"},
		{"attachments": "2", "attachment_format": "pdf", "attachment_size": "4kb"},
		{"content": "scan", "compression": "default", "encryption": "rc4-128"},
		{"pages": "5", "bookmarks": "pages", "images": "png"},
	},
}

// Every place a format declares is marked exactly once on every file it
// writes, before the place's first byte goes out, on bytes that are what the
// place is called - for every setting moved on its own and the combinations
// in placeExtras, at the smallest size and at 256 kB.
//
// The marks are the generator's word, and a damage aimed at a place changes
// whatever bytes it was told about: a mark one byte off breaks a byte nobody
// meant, and the manifest names the damage it intended. The readers above are
// the second word, written to the format's rules.
//
// Canary: every mark of the first file moved one byte on must be refused by
// its reader, so a reader that accepts anything is red here.
func TestEveryPlaceAFormatDeclaresIsMarkedOnceWhereItsBytesAre(t *testing.T) {
	files, read := 0, 0
	for _, f := range format.All() {
		declared := format.Places(f)
		if len(declared) == 0 {
			continue
		}
		for _, name := range declared {
			if placeReaders[name] == nil {
				t.Errorf("%s declares the place %s, and this guard has no reader for it", f.ID, name)
			}
		}
		settings := append(append([]map[string]string{{}}, settingVariants(f)...), placeExtras[f.ID]...)
		for n, setting := range settings {
			_, err := f.Generator.Plan(format.Request{Bytes: 256 << 10, Label: true, Properties: setting})
			var below *format.BelowMinimumError
			if err != nil && !errors.As(err, &below) {
				if n >= len(settings)-len(placeExtras[f.ID]) {
					t.Errorf("%s refuses the combination %v this guard was written for: %v", f.ID, setting, err)
				}
				continue
			}
			smallest := f.SmallestAccepted(format.Request{Label: true, Properties: setting})
			for _, from := range []int64{smallest, max(smallest, 256<<10)} {
				size := healthySizeFrom(t, f, setting, from)
				where := fmt.Sprintf("%s at %d B with %v", f.ID, size, setting)
				file, marks := writeWithPlaces(t, f, setting, size)
				files++
				read += readPlacesBack(t, where, declared, file, marks)
				if files == 1 {
					placeCanary(t, where, file, marks)
				}
			}
		}
	}
	if files == 0 || read == 0 {
		t.Fatalf("%d file(s) written and %d place(s) read back, so no place was held to its bytes", files, read)
	}
	t.Logf("%d place(s) read back on %d file(s)", read, files)
}

// writeWithPlaces writes one file through a place recorder.
func writeWithPlaces(t *testing.T, f format.Descriptor, setting map[string]string, size int64) ([]byte, *placeRecorder) {
	t.Helper()
	p, err := f.Generator.Plan(format.Request{Bytes: size, Label: true, Seed: 11, Properties: setting})
	if err != nil {
		t.Fatalf("%s at %d B with %v: planning: %v", f.ID, size, setting, err)
	}
	rec := &placeRecorder{}
	if err := f.Generator.Write(t.Context(), rec, p); err != nil {
		t.Fatalf("%s at %d B with %v: writing: %v", f.ID, size, setting, err)
	}
	if int64(rec.Len()) != size {
		t.Fatalf("%s at %d B with %v: wrote %d B", f.ID, size, setting, rec.Len())
	}
	return rec.Bytes(), rec
}

// readPlacesBack holds one file's marks to the places declared and to their
// bytes, and counts the places it read.
func readPlacesBack(t *testing.T, where string, declared []string, file []byte, rec *placeRecorder) int {
	t.Helper()
	for _, late := range rec.late {
		t.Errorf("%s: %s, and a damage aimed at it would let those bytes through unchanged", where, late)
	}
	seen := map[string]int{}
	read := 0
	for _, m := range rec.marks {
		seen[m.Name]++
		if !strings.Contains(","+strings.Join(declared, ",")+",", ","+m.Name+",") {
			t.Errorf("%s: marks %s, which the format does not declare, so no damage can be refused for want of it", where, m.Name)
			continue
		}
		if m.At < 0 || m.Length <= 0 || m.At+m.Length > int64(len(file)) {
			t.Errorf("%s: %s is marked at %d for %d B in a file of %d B", where, m.Name, m.At, m.Length, len(file))
			continue
		}
		if why := placeReaders[m.Name](file, m, rec.marks); why != "" {
			t.Errorf("%s: the place %s at %d for %d B %s", where, m.Name, m.At, m.Length, why)
		}
		read++
	}
	for _, name := range declared {
		if seen[name] != 1 {
			t.Errorf("%s: %s is marked %d time(s), and a damage aimed at it needs it once", where, name, seen[name])
		}
	}
	return read
}

// placeCanary moves each mark one byte on and wants its reader to refuse it.
func placeCanary(t *testing.T, where string, file []byte, rec *placeRecorder) {
	t.Helper()
	for _, m := range rec.marks {
		moved := m
		moved.At++
		if moved.At+moved.Length > int64(len(file)) {
			moved.At -= 2
		}
		if placeReaders[m.Name](file, moved, rec.marks) == "" {
			t.Errorf("canary: %s with %s moved to %d is read back as the place, so its reader accepts a mark a byte off", where, m.Name, moved.At)
		}
	}
}

// TestEveryPlaceADamageAimsAtIsMarkedByAFormat holds the two lists of places
// to each other: the ones damages aim at, and the ones formats declare.
//
// A damage aimed at a place no format declares fits no format, so every run
// naming it is refused and it sits in every menu of nothing. A place a format
// marks and no damage aims at is work done on every file for nobody.
func TestEveryPlaceADamageAimsAtIsMarkedByAFormat(t *testing.T) {
	declared := map[string][]string{}
	for _, f := range format.All() {
		for _, p := range format.Places(f) {
			declared[p] = append(declared[p], f.ID)
		}
	}
	aimed := map[string]string{}
	for _, d := range damage.All() {
		if d.Place == "" {
			continue
		}
		if len(declared[d.Place]) == 0 {
			t.Errorf("%s is aimed at %s, which no format marks", d.ID, d.Place)
		}
		if len(d.Formats()) != len(declared[d.Place]) {
			t.Errorf("%s fits %v and %s is marked by %v", d.ID, d.Formats(), d.Place, declared[d.Place])
		}
		aimed[d.Place] = d.ID
	}
	for p, formats := range declared {
		if aimed[p] == "" {
			t.Errorf("%v mark %s, and no damage is aimed at it", formats, p)
		}
	}
	if len(aimed) == 0 {
		t.Fatal("no damage is aimed at a place, so neither list was held to the other")
	}
}

// A damage aimed at a place changes the place's bytes and nothing else, and
// trusts a mark only when it came in time: before the place's first byte,
// once, and with bytes in it. Anything else stops the file, because the bytes
// would go out unchanged under a manifest naming the damage. A file that never
// marks the place, or ends inside it, keeps every byte and the chain names the
// damage that changed nothing, which the engine refuses (NoChangeError).
//
// Asked through the chain as the engine opens it, with the place's bytes
// arriving in pieces that cross its edges.
func TestADamageAimedAtAPlaceTrustsOnlyAMarkMadeInTime(t *testing.T) {
	d, err := damage.Get(damage.PdfEOFMarker)
	if err != nil {
		t.Fatal(err)
	}
	chain := damage.Chain{{ID: d.ID}}
	body := []byte("0123456789%%EOF\n")
	run := func(steps func(w io.Writer) error) (string, string, error) {
		var out bytes.Buffer
		w, streams, err := chain.Open(&out, damage.File{Bytes: int64(len(body)), Seed: 1})
		if err != nil {
			t.Fatal(err)
		}
		if err := steps(w); err != nil {
			return out.String(), "", err
		}
		err = chain.Finish(streams)
		return out.String(), chain.Idle(streams), err
	}
	write := func(w io.Writer, from, to int) error {
		_, err := w.Write(body[from:to])
		return err
	}

	// In time, with an unrelated place marked first and the bytes in three
	// pieces, two of them crossing the edges of the place.
	got, idle, err := run(func(w io.Writer) error {
		format.MarkPlace(w, "pdf.xref", 0, 4)
		format.MarkPlace(w, d.Place, 10, 5)
		return errors.Join(write(w, 0, 11), write(w, 11, 13), write(w, 13, len(body)))
	})
	if err != nil || idle != "" || got != "0123456789%%EOX\n" {
		t.Errorf("marked in time: wrote %q, idle %q, err %v - want the marker changed and nothing else", got, idle, err)
	}

	for name, steps := range map[string]func(w io.Writer) error{
		"marked after its first byte went out": func(w io.Writer) error {
			if err := write(w, 0, 11); err != nil {
				return err
			}
			format.MarkPlace(w, d.Place, 10, 5)
			return write(w, 11, len(body))
		},
		"marked twice": func(w io.Writer) error {
			format.MarkPlace(w, d.Place, 10, 5)
			format.MarkPlace(w, d.Place, 10, 5)
			return write(w, 0, len(body))
		},
		"marked with no bytes": func(w io.Writer) error {
			format.MarkPlace(w, d.Place, 10, 0)
			return write(w, 0, len(body))
		},
	} {
		if _, _, err := run(steps); err == nil {
			t.Errorf("a place %s was trusted, so the file went out with the place unchanged", name)
		}
	}

	for name, steps := range map[string]func(w io.Writer) error{
		"never marked": func(w io.Writer) error { return write(w, 0, len(body)) },
		"ended inside": func(w io.Writer) error {
			format.MarkPlace(w, d.Place, 10, 5)
			return write(w, 0, 12)
		},
	} {
		got, idle, err := run(steps)
		want := string(body)
		if name == "ended inside" {
			want = string(body[:12])
		}
		if err != nil || idle != d.ID || got != want {
			t.Errorf("a place %s: wrote %q, idle %q, err %v - want every byte kept and %s named as changing nothing",
				name, got, idle, err, d.ID)
		}
	}
}

// TestADamageAimedAtAPlaceIsRefusedForAFormatWithoutIt asks the engine, the
// recipe reader and the command line about a damage aimed at a PDF's
// structure on a PNG, and about one in a list with a damage that can cut its
// place away or write over it - each refused before a byte is written. The
// controls are the same damages on a PDF, alone and beside each other and
// beside junk after the end, which must all be planned.
func TestADamageAimedAtAPlaceIsRefusedForAFormatWithoutIt(t *testing.T) {
	plan := func(f string, chain damage.Chain) error {
		_, err := engine.Plan([]engine.Target{{ID: "t", Format: f, Sizes: engine.Uniform(1, 64<<10), Damage: chain}},
			engine.Options{OutDir: t.TempDir(), Seed: 5})
		return err
	}
	parse := func(f string, ids ...string) error {
		_, err := recipe.Parse([]byte("version: 1\ntargets:\n  - id: t\n    format: "+f+"\n    size: 64kb\n"+
			"    damage: ["+strings.Join(ids, ", ")+"]\n"), "r.yaml")
		return err
	}
	command := func(f string, ids ...string) (int, int, string) {
		dir := t.TempDir()
		args := []string{"generate", "--format", f, "--size", "64kb", "--out", dir}
		for _, id := range ids {
			args = append(args, "--damage", id)
		}
		var errOut bytes.Buffer
		code := cli.Run(context.Background(), args, io.Discard, &errOut)
		left, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		return code, len(left), errOut.String()
	}

	var aimed *damage.PlaceError
	if err := plan("png", damage.Chain{{ID: damage.PdfStartxref}}); !errors.As(err, &aimed) {
		t.Errorf("the engine planned %s on a png: %v", damage.PdfStartxref, err)
	}
	if err := parse("png", damage.PdfStartxref); err == nil || !strings.Contains(err.Error(), "made for pdf files") {
		t.Errorf("the recipe reader read %s on a png without the refusal: %v", damage.PdfStartxref, err)
	}
	if code, left, said := command("png", damage.PdfStartxref); code != cli.ExitFormat || left != 0 {
		t.Errorf("the command line ended with %d and left %d file(s) for %s on a png: %s", code, left, damage.PdfStartxref, said)
	}

	for _, c := range []struct {
		ids  []string
		says string
	}{
		{[]string{damage.ZeroHead, damage.PdfEOFMarker}, "can write over"},
		{[]string{damage.PdfXrefOffsets, damage.Truncate}, "can cut away"},
		// The second can undo the first: nine of pdf-stream-length give the
		// length back (review of #288).
		{[]string{damage.PdfStreamLength, damage.PdfStreamLength}, "in the list twice"},
	} {
		chain := damage.Chain{{ID: c.ids[0]}, {ID: c.ids[1]}}
		var over *damage.OverwrittenError
		if err := plan("pdf", chain); !errors.As(err, &over) {
			t.Errorf("the engine planned %v on a pdf: %v", c.ids, err)
		}
		if err := parse("pdf", c.ids...); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("the recipe reader read %v on a pdf without the refusal: %v", c.ids, err)
		}
		if code, left, said := command("pdf", c.ids...); code != cli.ExitUsage || left != 0 {
			t.Errorf("the command line ended with %d and left %d file(s) for %v: %s", code, left, c.ids, said)
		}
	}

	for _, ids := range [][]string{
		{damage.PdfStartxref},
		{damage.PdfXrefOffsets, damage.PdfEOFMarker, damage.PdfStreamLength},
		{damage.PdfMissingPages, damage.AppendJunk},
	} {
		chain := damage.Chain{}
		for _, id := range ids {
			chain = append(chain, damage.Spec{ID: id})
		}
		if err := plan("pdf", chain); err != nil {
			t.Errorf("the engine refused %v on a pdf: %v", ids, err)
		}
		if err := parse("pdf", ids...); err != nil {
			t.Errorf("the recipe reader refused %v on a pdf: %v", ids, err)
		}
	}
}
