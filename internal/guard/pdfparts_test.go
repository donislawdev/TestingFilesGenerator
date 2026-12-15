package guard

// The parts of a PDF a reader does not draw: what can be clicked on a page,
// listed by reference, and the files the document carries, byte for byte.
// And three answers of the planner about them: attached files too large to
// count, a size from what the document carries, and the fewest pages a
// refusal suggests.

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
)

// pdfAnnots is the entry of a page listing what can be clicked on it, and
// pdfAnnotRefs what it has to hold: references to objects, one or more.
var (
	pdfAnnots    = regexp.MustCompile(`/Annots\[([^\]]*)\]`)
	pdfAnnotRefs = regexp.MustCompile(`^\d+ 0 R( \d+ 0 R)*$`)
)

// annotsProblems is every list of what can be clicked on a page that holds
// anything but references, and how many lists there are. A page lists its
// links and fields by reference (ISO 32000-1, the Annots entry of a page):
// written inside the list, pdfcpu checking strictly refused the links on
// 2026-12-15.
func annotsProblems(raw []byte) ([]string, int) {
	var problems []string
	lists := pdfAnnots.FindAllSubmatch(raw, -1)
	for _, m := range lists {
		if !pdfAnnotRefs.Match(m[1]) {
			problems = append(problems, fmt.Sprintf("a page lists what can be clicked as %q, not by reference", m[1]))
		}
	}
	return problems, len(lists)
}

// checkPdfAnnots reads the lists of what can be clicked in the PDF at path:
// each holds references only, and a document with links or fields has one.
func checkPdfAnnots(t *testing.T, path string, clickable bool) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	problems, lists := annotsProblems(raw)
	for _, p := range problems {
		t.Error(p)
	}
	if clickable && lists == 0 {
		t.Error("the document has links or fields and no page lists them, so nothing here was read")
	}
	if got, _ := annotsProblems([]byte("/Annots[<</Type/Annot/Subtype/Link>>]")); len(got) == 0 {
		t.Error("canary: a link written inside the list was not seen")
	}
}

// checkPdfAttachments takes every file out of the PDF at path with pdfdetach
// and holds each to the file its own format writes alone, for the size set
// and the seed the document derives from its own and the file's place.
func checkPdfAttachments(t *testing.T, path string, set map[string]string) {
	t.Helper()
	count, _ := strconv.Atoi(set["attachments"])
	if count == 0 {
		return
	}
	if set["attachment_size"] != "2kb" {
		t.Fatalf("the attached files are held to the 2048 B htmlPictureAlone writes, and this case asks for %s", set["attachment_size"])
	}
	d, err := format.Get(set["attachment_format"])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if out, err := exec.Command("pdfdetach", "-saveall", "-o", dir, path).CombinedOutput(); err != nil {
		t.Fatalf("pdfdetach could not take the files out: %v %s", err, out)
	}
	got := map[string][]byte{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if got[e.Name()], err = os.ReadFile(filepath.Join(dir, e.Name())); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string][]byte{}
	for i := range count {
		want[fmt.Sprintf("%s_%04d%s", d.ID, i+1, d.Extension)] = htmlPictureAlone(t, d, core.FileSeed(pdfWitnessSeed, i))
	}
	for _, p := range attachedProblems(got, want) {
		t.Error(p)
	}
	for name, b := range got {
		wrong := bytes.Clone(b)
		wrong[len(wrong)/2] ^= 1
		if len(attachedProblems(map[string][]byte{name: wrong}, map[string][]byte{name: b})) == 0 {
			t.Error("canary: a file of the right name with one byte changed was not seen")
		}
		break
	}
}

// attachedProblems is every file taken out that is not the file wanted under
// its name, and every file wanted that was not there.
func attachedProblems(got, want map[string][]byte) []string {
	var problems []string
	for name, w := range want {
		g, ok := got[name]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("the document does not carry %s", name))
		case len(g) != len(w):
			problems = append(problems, fmt.Sprintf("%s is %d B and its format writes it %d B", name, len(g), len(w)))
		case !bytes.Equal(g, w):
			problems = append(problems, fmt.Sprintf("%s is %d B as asked, and not the bytes its format writes for its seed", name, len(g)))
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			problems = append(problems, fmt.Sprintf("the document carries %s, which nobody asked for", name))
		}
	}
	return problems
}

// Attached files too large to count are refused, before any offset of the
// document wraps round. Three files of 2^62 B wrapped to a plan of a 1 kB
// document on 2026-12-15, with nothing said, and one just under the largest
// int64 did the same.
func TestAPdfWhoseAttachedFilesAreTooLargeToCountIsRefused(t *testing.T) {
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatal(err)
	}
	plan := func(count int, size int64) error {
		r := format.Request{Seed: 1, Label: true, Properties: map[string]string{
			"attachments": strconv.Itoa(count), "attachment_format": "txt", "attachment_size": strconv.FormatInt(size, 10) + "b"}}
		r.Bytes = d.SmallestAccepted(r)
		_, err := d.Generator.Plan(r)
		return err
	}
	for _, c := range []struct {
		count int
		size  int64
		above bool
	}{
		{3, 1 << 62, false},
		{1, math.MaxInt64 - 1000, true},
		{3, 1<<59 + 1<<58, true},
	} {
		err := plan(c.count, c.size)
		var above *format.AboveMaximumError
		switch {
		case err == nil:
			t.Errorf("%d files of %d B were planned", c.count, c.size)
		case core.IsDefect(err):
			t.Errorf("%d files of %d B were refused as a fault of the program: %v", c.count, c.size, err)
		case c.above && (!errors.As(err, &above) || above.Maximum != 1<<60):
			t.Errorf("%d files of %d B gave %v, and not a refusal naming %d B as the most", c.count, c.size, err, int64(1)<<60)
		}
	}
	// The same planner takes attached files it can count, so the refusals
	// above are about their size.
	if err := plan(2, 1024); err != nil {
		t.Errorf("two files of 1 kB were refused: %v", err)
	}
}

// A document asked to be as large as what it carries states that size in its
// label, in the footer of every page and in its title. Its label was made
// before the size was known and said 0 B until 2026-12-15. The sizes of the
// file it carries are swept across the one that takes the document from four
// digits to five, where one more digit in the label moves the length again.
func TestAPdfSizedFromWhatItCarriesStatesThatSizeInItsLabel(t *testing.T) {
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatal(err)
	}
	const seed = 5
	short, long := false, false
	for size := int64(6250); size <= 6450; size++ {
		p, err := d.Generator.Plan(format.Request{Seed: seed, Label: true, SizeFromContents: true,
			Contains: []format.Content{{Format: "txt", Count: 1, Bytes: size}}})
		if err != nil {
			t.Fatalf("a document carrying %d B: %v", size, err)
		}
		short, long = short || p.Bytes < 10000, long || p.Bytes >= 10000
		want := fmt.Sprintf("tfg - pdf - %d B - seed %s", p.Bytes, core.SeedLabel(seed))
		if got := fmt.Sprint(p.Properties["title"]); got != want {
			t.Fatalf("a document of %d B carrying %d B is titled %q", p.Bytes, size, got)
		}
		if size == 6250 {
			checkLabelsInFile(t, d, p, want)
		}
	}
	if !short || !long {
		t.Errorf("the sweep never took the document from four digits to five (below: %t, above: %t)", short, long)
	}
}

// pdfLabelSize is the size a label in a document states.
var pdfLabelSize = regexp.MustCompile(`tfg - pdf - (\d+) B`)

// checkLabelsInFile writes the document of p and reads every label in it:
// one on its page and one as its title, each stating want.
func checkLabelsInFile(t *testing.T, d format.Descriptor, p format.Plan, want string) {
	t.Helper()
	var buf bytes.Buffer
	if err := d.Generator.Write(t.Context(), &buf, p); err != nil {
		t.Fatal(err)
	}
	labels := pdfLabelSize.FindAll(buf.Bytes(), -1)
	if len(labels) < 2 {
		t.Fatalf("the document has %d labels, and has to have one on its page and one as its title", len(labels))
	}
	for _, l := range labels {
		if !strings.HasPrefix(want, string(l)) {
			t.Errorf("the document of %d B carries the label %q", buf.Len(), l)
		}
	}
}

// pdfFewerPages is the suggestion of fewer pages in a refusal of a size.
var pdfFewerPages = regexp.MustCompile(`setting pages to (\d+)`)

// A refusal of a size suggests fewer pages only as few as the other settings
// allow: a link to the next page and mixed pages need two. It suggested one
// page to every document of more until 2026-12-15, and the next run was
// refused for the pages. A document already that short is not told to set
// pages at all.
func TestTheFewestPagesAPdfRefusalSuggestsAreAccepted(t *testing.T) {
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		set    map[string]string
		fewest string
	}{
		{map[string]string{"pages": "3"}, "1"},
		{map[string]string{"pages": "3", "links": "external"}, "1"},
		{map[string]string{"pages": "3", "links": "both"}, "2"},
		{map[string]string{"pages": "3", "page_size": "mixed"}, "2"},
		{map[string]string{"pages": "4", "orientation": "mixed"}, "2"},
		{map[string]string{"pages": "2", "links": "internal"}, ""},
		{map[string]string{"pages": "1", "author": "Accounts"}, ""},
	}
	for _, c := range cases {
		hint := pdfSizeHint(t, d, c.set)
		got := ""
		if m := pdfFewerPages.FindStringSubmatch(hint); m != nil {
			got = m[1]
		}
		if got != c.fewest {
			t.Errorf("%v: the refusal suggests pages %q, and %q is the fewest these settings allow: %s", c.set, got, c.fewest, hint)
			continue
		}
		if got == "" {
			continue
		}
		fewer := map[string]string{}
		for k, v := range c.set {
			fewer[k] = v
		}
		fewer["pages"] = got
		if err := d.CheckProperties(fewer); err != nil {
			t.Errorf("%v: following the suggestion of %s pages is refused: %v", c.set, got, err)
		}
	}
}

// pdfSizeHint is what the refusal of a document of 100 B with set and no
// label suggests besides more bytes.
func pdfSizeHint(t *testing.T, d format.Descriptor, set map[string]string) string {
	t.Helper()
	if err := d.CheckProperties(set); err != nil {
		t.Fatalf("%v is refused for its settings, so its size was never asked: %v", set, err)
	}
	_, err := d.Generator.Plan(format.Request{Bytes: 100, Seed: 1, Properties: set})
	var below *format.BelowMinimumError
	if !errors.As(err, &below) {
		t.Fatalf("%v at 100 B gave %v, not a refusal of its size", set, err)
	}
	return below.Instead()
}
