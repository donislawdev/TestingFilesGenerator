package guard

// A compressed PDF page shows what the same page shows uncompressed.
//
// compression moves what a page shows - its text, its table or its print test
// - into a second stream squeezed with deflate. The heading and the label stay
// in the first, so a reader that skipped the second stream still finds words
// on the page, and a guard asking only whether there are words stays green.
// So the compressed page is read beside its twin, the same document written
// with compression none: the rows poppler finds have to stand at the same
// heights on both. The words differ - a compressed page draws its text from a
// fixed set of variants - but where the rows stand does not.
//
// And the setting has to reach the file at all. The compressed document
// carries one stream marked FlateDecode for every page beyond what its twin
// carries, and a setting that changed nothing leaves the two counts equal.

import (
	"bytes"
	"fmt"
	"maps"
	"math"
	"os"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// pdfCompressionCases are the cases of TestEveryPdfSettingSurvivesItsReferenceTool
// that compress their pages, one for each kind of content and each level.
func pdfCompressionCases() []pdfWitnessCase {
	return []pdfWitnessCase{
		{
			// Every size of paper both ways up, so each height a first line
			// of text can start at is in one file.
			name: "compressed text on pages of every size",
			set:  map[string]string{"compression": "default", "pages": "6", "page_size": "mixed", "orientation": "mixed"},
			want: map[string]string{"Pages": "6"},
		},
		{
			// The least room a compressed table has, under the links and
			// the whole form.
			name: "a compressed table under a form on the shortest page",
			set: map[string]string{
				"compression": "best", "content": "table", "form_fields": "all",
				"pages": "2", "page_size": "a5", "orientation": "landscape", "links": "both",
			},
			want: map[string]string{"Form": "AcroForm", "Pages": "2"},
			structure: []string{
				"link on 1 to 2 Next page", "link on 2 to 1 Next page",
				"link on 1 to https://example.com/ https://example.com/",
			},
			widgets: 6,
		},
		{
			name: "a compressed print test",
			set:  map[string]string{"compression": "fast", "content": "print-test"},
			want: map[string]string{"Pages": "1"},
		},
	}
}

// checkPdfCompression asks the PDF at path, written with the settings set,
// what its twin with compression none answers. A document nobody asked to
// compress is not asked. Each check is also run once on what must fail it.
func checkPdfCompression(t *testing.T, d format.Descriptor, pdftotext, path string, set map[string]string, words []pageWord, pages int) {
	t.Helper()
	if level := set["compression"]; level == "" || level == "none" {
		return
	}
	plain := maps.Clone(set)
	plain["compression"] = "none"
	twinPath := writePdf(t, d, plain)
	twin := readPdfWords(t, pdftotext, twinPath)

	// Every page, because a page of each size of paper is a page after the
	// first, and words holds the first only.
	for page := 1; page <= pages; page++ {
		got, plain := words, twin
		if page > 1 {
			got, plain = readPdfPageWords(t, pdftotext, path, page), readPdfPageWords(t, pdftotext, twinPath, page)
		}
		for _, p := range rowProblems(got, plain) {
			t.Errorf("page %d: %s", page, p)
		}
	}
	if len(rowProblems(wordRows(twin)[0], twin)) == 0 {
		t.Error("canary: a page showing only its heading was not told apart from its twin")
	}
	if last := readPdfPageWords(t, pdftotext, twinPath, pages); len(rowProblems(wordRows(last)[0], last)) == 0 {
		t.Error("canary: the last page showing only its heading was not told apart from its twin")
	}

	got, plainCount := flateStreams(t, path), flateStreams(t, twinPath)
	if p := streamProblem(got, plainCount, pages); p != "" {
		t.Error(p)
	}
	if streamProblem(plainCount, plainCount, pages) == "" {
		t.Error("canary: a compressed file with no more FlateDecode streams than its twin was not seen")
	}
}

// rowProblems is where the rows of a compressed page stand apart from the rows
// of its twin: a different number of them, or one at another height.
func rowProblems(got, twin []pageWord) []string {
	g, w := rowHeights(got), rowHeights(twin)
	if len(g) != len(w) {
		return []string{fmt.Sprintf("the compressed page shows %d rows of words and its twin with compression none %d", len(g), len(w))}
	}
	var out []string
	for i := range g {
		if math.Abs(g[i]-w[i]) > 1 {
			out = append(out, fmt.Sprintf("row %d stands at %.1f on the compressed page and at %.1f on its twin", i+1, g[i], w[i]))
		}
	}
	return out
}

// rowHeights is how far down the page every row of words stands, from the top.
func rowHeights(words []pageWord) []float64 {
	rows := wordRows(words)
	out := make([]float64, len(rows))
	for i, r := range rows {
		out[i] = r[0].area.y1
	}
	return out
}

// streamProblem is what is wrong when a compressed document of pages pages
// carries got streams marked FlateDecode and its twin twin of them, or "".
func streamProblem(got, twin, pages int) string {
	if got == twin+pages {
		return ""
	}
	return fmt.Sprintf("the compressed file carries %d streams marked FlateDecode and its twin %d, "+
		"and every one of its %d pages should have added one", got, twin, pages)
}

// flateStreams is how many streams of the file at path say they are deflated.
func flateStreams(t *testing.T, path string) int {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return bytes.Count(raw, []byte("/Filter/FlateDecode"))
}
