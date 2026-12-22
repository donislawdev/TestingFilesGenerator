package guard

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

// Every PDF setting is read back by a reader that is not ours.
//
// The reference tool guard opens one PDF at its default settings, and the
// reader it asks - pdftotext - sees the words on the page and nothing else. A
// title that never reached the file, a page that was meant to lie wide and
// stands upright, a date written in the wrong zone: every one of those leaves
// the text, the size and the determinism exactly as they were. Twelve settings
// arrived on 2026-09-29 and none of them was visible to any guard until this.
//
// pdfinfo answers for all of them: the eight fields of the information
// dictionary, the size and the turn of every page, the version in the header.
// It is poppler, where pdftotext here is Xpdf, so it is a second engine as well
// as a second question.
//
// The reader has to be able to say no, or its yes means nothing. So the file
// with no settings is asked about the fields nobody set, and a field it
// reports there is a failure - the same reader that reads an author back has
// to report none when there is none.
//
// Named for the reference tool so the CI job that installs poppler runs it.
// Without pdfinfo it skips, and says so.
//
// The bookmarks and the links are asked of pdftohtml, poppler's as well, which
// writes the bookmarks as an outline and a link as the words under it with
// where it leads. Every case says what it must print, and a case that set
// neither must print none - the file with nothing set is the negative control.
func TestEveryPdfSettingSurvivesItsReferenceTool(t *testing.T) {
	for _, tool := range []string{"pdfinfo", "pdftohtml", "pdfdetach", "pdftoppm", "pdfimages"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed, so no PDF setting was read back - install poppler to run this", tool)
		}
	}
	pdftotext := popplerTool("pdftotext")
	if pdftotext == "" {
		t.Skip("poppler's pdftotext is not installed, so no PDF setting was read back - install poppler to run this")
	}
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatalf("pdf is not registered: %v", err)
	}

	cases := append(append(pdfWitnessCases(), pdfCompressionCases()...), pdfLockWitnessCases()...)

	// Every setting the format declares is set by at least one case. A setting
	// added tomorrow with no case here would otherwise be one this guard never
	// asks about, and it would stay green.
	covered := map[string]bool{}
	for _, c := range cases {
		for k := range c.set {
			covered[k] = true
		}
	}
	// A password keeps every tool here out, so a locked document with one is
	// read back by TestEveryLockedPdfSurvivesItsReferenceTool, which opens it
	// with the password, and its cases count here.
	for _, c := range pdfLockCases() {
		for k := range c.set {
			covered[k] = true
		}
	}
	for _, p := range d.Properties {
		if !covered[p.Name] {
			t.Errorf("pdf declares %s and no case here sets it, so nothing reads it back", p.Name)
		}
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := writePdf(t, d, c.set)
			info := readPdfinfo(t, path)
			for key, want := range c.want {
				got, ok := info[key]
				switch {
				case want == "" && ok:
					t.Errorf("pdfinfo reports %s %q in a file where nobody set it", key, got)
				case want != "" && !ok:
					t.Errorf("pdfinfo reports no %s, and the file was asked for %q", key, want)
				case want != "" && !strings.HasPrefix(got, want):
					t.Errorf("pdfinfo reads %s as %q, and the file was asked for %q", key, got, want)
				}
			}
			if got, want := readPdfStructure(t, path), slices.Sorted(slices.Values(c.structure)); !slices.Equal(got, want) {
				t.Errorf("pdftohtml reads the bookmarks and links as\n%q\nand the file was asked for\n%q", got, want)
			}
			widgets := pdfWidgets(t, path)
			if len(widgets) != c.widgets {
				t.Errorf("the file has %d form fields a person can click, and was asked for %d", len(widgets), c.widgets)
			}
			pages, _ := strconv.Atoi(info["Pages"])
			// A first page that is blank has no words to ask about, and
			// checkPdfBlankPages asks it for none.
			var words []pageWord
			if !slices.Contains(blankPagesWanted(c.set["blank_pages"], pages), 1) {
				words = readPdfWords(t, pdftotext, path)
			}
			if len(widgets) > 0 {
				checkPdfForm(t, path, widgets, words)
			}
			checkPdfContent(t, path, c.set["content"], words)
			checkPdfPictures(t, path, c.set["images"], pages, blankPagesWanted(c.set["blank_pages"], pages), words, widgets)
			checkPdfCompression(t, d, pdftotext, path, c.set, words, pages)
			checkPdfAnnots(t, path, len(widgets) > 0 || slices.ContainsFunc(c.structure, func(s string) bool { return strings.HasPrefix(s, "link ") }))
			checkPdfAttachments(t, path, c.set)
			checkPdfBlankPages(t, pdftotext, path, c.set, pages)
			if res := oracle.Strict("pdf", path); res.Available && res.Err != nil {
				t.Errorf("the structural check refuses it: %v", res.Err)
			}
		})
	}
}

type pdfWitnessCase struct {
	name string
	set  map[string]string
	// want is what pdfinfo has to print for a key, compared as a prefix
	// because poppler shortens a zone of +02:00 to +02. An empty value is a
	// key it must NOT print.
	want map[string]string
	// structure is every bookmark and link pdftohtml has to find, in the
	// words of readPdfStructure, and nothing more. None for a case that asked
	// for neither.
	structure []string
	// widgets is how many places of the first page a person clicks to fill
	// the form in - two for the radio buttons, one for every other field.
	widgets int
}

// pdfOutlineItem and pdfLink are the two lines of pdftohtml -xml this guard
// reads: a bookmark with the page it leads to, and the words of a link with
// where it leads - another page of the file as name.html#page, or an address.
var (
	pdfOutlineItem = regexp.MustCompile(`<item page="(\d+)">([^<]*)</item>`)
	pdfLink        = regexp.MustCompile(`<a href="([^"]*)">([^<]*)</a>`)
	pdfOwnPage     = regexp.MustCompile(`^[^#"]*\.html#(\d+)$`)
	pdfPage        = regexp.MustCompile(`(?s)<page number="(\d+)"(.*?)</page>`)
)

// readPdfStructure is every bookmark, as "bookmark PAGE TITLE", and every link
// with the page it stands on, as "link on PAGE to PAGE WORDS" for one inside
// the file or "link on PAGE to ADDRESS WORDS" for one out of it, sorted.
//
// The page a link stands on is part of the answer, because without it a
// document whose every page links to itself reads, sorted, exactly like one
// whose every page links to the next - measured on 2026-12-15, when this guard
// stayed green on that break.
func readPdfStructure(t *testing.T, path string) []string {
	t.Helper()
	cmd := exec.Command("pdftohtml", "-xml", "-i", "-q", "-stdout", "-enc", "UTF-8", path)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("pdftohtml refused the file: %v %s", err, stderr.String())
	}
	// The reader answered in the shape this guard reads, or finding nothing
	// would read as a file with no bookmarks and no links.
	if !strings.Contains(string(out), "<pdf2xml") || !strings.Contains(string(out), "<page ") {
		t.Fatalf("pdftohtml printed nothing this guard can read - every case would find no links:\n%s", out)
	}
	var found []string
	for _, m := range pdfOutlineItem.FindAllStringSubmatch(string(out), -1) {
		found = append(found, "bookmark "+m[1]+" "+m[2])
	}
	for _, page := range pdfPage.FindAllStringSubmatch(string(out), -1) {
		for _, m := range pdfLink.FindAllStringSubmatch(page[2], -1) {
			to := m[1]
			if own := pdfOwnPage.FindStringSubmatch(to); own != nil {
				to = own[1]
			}
			found = append(found, "link on "+page[1]+" to "+to+" "+m[2])
		}
	}
	found = append(found, readPdfAttachments(t, path)...)
	slices.Sort(found)
	return found
}

// pdfEmbedded and pdfEmbeddedName are the lines of pdfdetach -list: how many
// files the document carries, then one line a file.
var (
	pdfEmbedded     = regexp.MustCompile(`(?m)^(\d+) embedded files?\s*$`)
	pdfEmbeddedName = regexp.MustCompile(`(?m)^\d+: (.+?)\s*$`)
)

// readPdfAttachments is every file the document carries, as "attachment
// NAME", asked of pdfdetach - poppler's too.
func readPdfAttachments(t *testing.T, path string) []string {
	t.Helper()
	out, err := exec.Command("pdfdetach", "-list", "-enc", "UTF-8", path).CombinedOutput()
	if err != nil {
		t.Fatalf("pdfdetach refused the file: %v %s", err, out)
	}
	// The count line is there for a document carrying nothing as well, so a
	// reader that printed nothing is told apart from a document with nothing.
	count := pdfEmbedded.FindStringSubmatch(string(out))
	if count == nil {
		t.Fatalf("pdfdetach printed no count of embedded files - every case would find none:\n%s", out)
	}
	var found []string
	for _, m := range pdfEmbeddedName.FindAllStringSubmatch(string(out), -1) {
		found = append(found, "attachment "+m[1])
	}
	if fmt.Sprint(len(found)) != count[1] {
		t.Errorf("pdfdetach counts %s embedded files and lists %d:\n%s", count[1], len(found), out)
	}
	return found
}

func pdfWitnessCases() []pdfWitnessCase {
	return []pdfWitnessCase{
		{
			name: "nothing set",
			set:  map[string]string{},
			want: map[string]string{
				"Producer": "Testing Files Generator", "CreationDate": "2020-01-01T00:00:00",
				"Author": "", "Subject": "", "Keywords": "", "Creator": "", "ModDate": "",
				"PDF version": "1.7", "Pages": "1", "Form": "none",
				"Page    1 size": "595 x 842", "Page    1 rot": "0",
			},
		},
		{
			name: "every field of the document",
			set: map[string]string{
				"title": "Zażółć (gęślą) jaźń", "author": "Jan Kowalski", "subject": "Invoices",
				"keywords": "a, b", "creator": "Microsoft Word", "producer": "Producer 1.0",
				"created": "2024-02-29T13:45:00+02:00", "modified": "1999-12-31T23:59:59Z",
			},
			want: map[string]string{
				"Title": "Zażółć (gęślą) jaźń", "Author": "Jan Kowalski", "Subject": "Invoices",
				"Keywords": "a, b", "Creator": "Microsoft Word", "Producer": "Producer 1.0",
				"CreationDate": "2024-02-29T13:45:00+02", "ModDate": "1999-12-31T23:59:59",
			},
		},
		{
			name: "no creation date",
			set:  map[string]string{"created": "none", "modified": "2024-02-29"},
			want: map[string]string{"CreationDate": "", "ModDate": "2024-02-29T00:00:00"},
		},
		{
			// Six pages walk the cycle once and start it again, with every
			// second page lying wide.
			name: "mixed sizes both ways up, turned, under the older header",
			set: map[string]string{
				"pages": "6", "page_size": "mixed", "orientation": "mixed",
				"rotate": "90", "pdf_version": "1.4",
			},
			want: pagesWant("1.4", "90",
				"595 x 842", "792 x 612", "612 x 1008", "1191 x 842", "420 x 595", "842 x 595"),
		},
		{
			name: "one size lying wide",
			set:  map[string]string{"pages": "2", "page_size": "a5", "orientation": "landscape", "rotate": "270"},
			want: pagesWant("1.7", "270", "595 x 420", "595 x 420"),
		},
		{
			// The last page leads back to the first, and only the first page
			// links out of the document.
			name: "a bookmark for every page and both kinds of link",
			set:  map[string]string{"pages": "3", "bookmarks": "pages", "links": "both"},
			want: map[string]string{"Pages": "3"},
			structure: []string{
				"bookmark 1 Page 1", "bookmark 2 Page 2", "bookmark 3 Page 3",
				"link on 1 to 2 Next page", "link on 2 to 3 Next page", "link on 3 to 1 Next page",
				"link on 1 to https://example.com/ https://example.com/",
			},
		},
		{
			// The smallest page lying wide has room for the links above its
			// body text.
			name:      "links to the next page on small pages lying wide",
			set:       map[string]string{"pages": "2", "page_size": "a5", "orientation": "landscape", "links": "internal"},
			want:      pagesWant("1.7", "0", "595 x 420", "595 x 420"),
			structure: []string{"link on 1 to 2 Next page", "link on 2 to 1 Next page"},
		},
		{
			// A blank page has no link and no picture of its own, and a page
			// before it still leads to it. Compressed, so a blank page draws
			// from two empty streams, and a bookmark for every page.
			name: "every second page blank under links, bookmarks and a picture, compressed",
			set: map[string]string{
				"pages": "5", "blank_pages": "even", "links": "internal", "bookmarks": "pages", "compression": "default",
				"images": "jpg",
			},
			want: map[string]string{"Pages": "5"},
			structure: []string{
				"bookmark 1 Page 1", "bookmark 2 Page 2", "bookmark 3 Page 3", "bookmark 4 Page 4", "bookmark 5 Page 5",
				"link on 1 to 2 Next page", "link on 3 to 4 Next page", "link on 5 to 1 Next page",
			},
		},
		{
			name: "every page blank on mixed paper",
			set:  map[string]string{"pages": "3", "blank_pages": "all", "page_size": "mixed", "orientation": "mixed"},
			want: pagesWant("1.7", "0", "595 x 842", "792 x 612", "612 x 1008"),
		},
		{
			// Two of one format and named in its order, the way eml and the
			// archives name what they carry.
			name:      "attached files",
			set:       map[string]string{"attachments": "2", "attachment_format": "csv", "attachment_size": "2kb"},
			want:      map[string]string{"Pages": "1"},
			structure: []string{"attachment csv_0001.csv", "attachment csv_0002.csv"},
		},
		{
			// The shortest first page there is, under both kinds of link: the
			// form has the least room here, and every other paper is taller.
			name: "a form of every kind on the shortest first page",
			// The table under it has room for one row of items.
			set: map[string]string{
				"form_fields": "all", "pages": "2", "page_size": "a5", "orientation": "landscape", "links": "both",
				"content": "table",
			},
			want: map[string]string{"Form": "AcroForm", "Pages": "2"},
			structure: []string{
				"link on 1 to 2 Next page", "link on 2 to 1 Next page",
				"link on 1 to https://example.com/ https://example.com/",
			},
			widgets: 6,
		},
		{
			// The narrowest: every field still ends inside the page.
			name:    "a form of every kind on the narrowest page",
			set:     map[string]string{"form_fields": "all", "page_size": "a5"},
			want:    map[string]string{"Form": "AcroForm"},
			widgets: 6,
		},
		{
			name: "a table on the narrowest page",
			set:  map[string]string{"content": "table", "page_size": "a5"},
			want: map[string]string{"Pages": "1"},
		},
		{
			name: "a picture as a JPEG on pages of every size",
			set:  map[string]string{"images": "jpg", "pages": "5", "page_size": "mixed", "content": "table"},
			want: map[string]string{"Pages": "5"},
		},
		{
			// The least room a picture has: under both links and the whole
			// form, on the shortest paper.
			name: "a picture as the rows of a PNG under a form on the shortest page",
			set: map[string]string{
				"images": "png", "form_fields": "all", "pages": "2", "page_size": "a5", "orientation": "landscape", "links": "both",
			},
			want: map[string]string{"Form": "AcroForm", "Pages": "2"},
			structure: []string{
				"link on 1 to 2 Next page", "link on 2 to 1 Next page",
				"link on 1 to https://example.com/ https://example.com/",
			},
			widgets: 6,
		},
		{
			name: "a print test",
			set:  map[string]string{"content": "print-test"},
			want: map[string]string{"Pages": "1"},
		},
		{
			name:    "a single field to type in",
			set:     map[string]string{"form_fields": "text"},
			want:    map[string]string{"Form": "AcroForm"},
			widgets: 1,
		},
		{
			name:      "a link out of a single page",
			set:       map[string]string{"links": "external"},
			want:      map[string]string{"Pages": "1"},
			structure: []string{"link on 1 to https://example.com/ https://example.com/"},
		},
	}
}

// pagesWant is the size and turn of each page, and the header version.
func pagesWant(version, rot string, sizes ...string) map[string]string {
	want := map[string]string{"PDF version": version, "Pages": fmt.Sprint(len(sizes))}
	for i, s := range sizes {
		want[fmt.Sprintf("Page %4d size", i+1)] = s
		want[fmt.Sprintf("Page %4d rot", i+1)] = rot
	}
	return want
}

// pdfWitnessSeed is the seed of every document the witness writes, and so
// the one its attached files derive theirs from.
const pdfWitnessSeed = 7741

func writePdf(t *testing.T, d format.Descriptor, props map[string]string) string {
	t.Helper()
	plan, err := d.Generator.Plan(format.Request{Bytes: 64 * 1024, Seed: pdfWitnessSeed, Label: true, Properties: props})
	if err != nil {
		t.Fatalf("planning: %v", err)
	}
	path := filepath.Join(t.TempDir(), "sample.pdf")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("creating %s: %v", path, err)
	}
	err = d.Generator.Write(context.Background(), f, plan)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatalf("writing: %v", err)
	}
	return path
}

// pdfinfoLine is one "Key: value" line. The key may hold spaces - "Page    1
// size" - so it is everything up to the first colon followed by spaces.
var pdfinfoLine = regexp.MustCompile(`^([^:]+):\s+(.*)$`)

func readPdfinfo(t *testing.T, path string) map[string]string {
	t.Helper()
	cmd := exec.Command("pdfinfo", "-enc", "UTF-8", "-isodates", "-f", "1", "-l", "9999", path)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("pdfinfo refused the file: %v %s", err, stderr.String())
	}
	if strings.TrimSpace(stderr.String()) != "" {
		t.Errorf("pdfinfo complained: %s", stderr.String())
	}
	info := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
		if m := pdfinfoLine.FindStringSubmatch(line); m != nil {
			info[m[1]] = strings.TrimSpace(m[2])
		}
	}
	// The reader answered in the shape this guard reads, or every comparison
	// above is against an empty map and a missing key reads as "not set".
	if info["Pages"] == "" || info["PDF version"] == "" {
		t.Fatalf("pdfinfo printed nothing this guard can read - the comparisons would all be against nothing:\n%s", out)
	}
	return info
}
