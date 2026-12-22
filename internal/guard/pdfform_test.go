package guard

// The form of a PDF as a reader draws it: every field where the file says it
// is, drawn by the appearance the file gives it, and clear of every word on
// the page. Asked of poppler - pdftoppm draws the first page and pdftotext
// says where each of its words stands.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"testing"
)

// popplerTool is the path of poppler's own tool name, or nothing when there is
// none. Git for Windows puts Xpdf's pdftotext on the path ahead of poppler's,
// and Xpdf's has no -bbox (measured 2026-12-15) - so the one beside pdftoppm
// is asked first, and the one used has to say it is poppler's.
func popplerTool(name string) string {
	var candidates []string
	if ppm, err := exec.LookPath("pdftoppm"); err == nil {
		sibling := filepath.Join(filepath.Dir(ppm), name)
		if runtime.GOOS == "windows" {
			sibling += ".exe"
		}
		candidates = append(candidates, sibling)
	}
	if p, err := exec.LookPath(name); err == nil {
		candidates = append(candidates, p)
	}
	for _, c := range candidates {
		if out, _ := exec.Command(c, "-v").CombinedOutput(); bytes.Contains(out, []byte("Poppler")) {
			return c
		}
	}
	return ""
}

// pdfWidgetRect is the area of a field a person clicks, as this tool writes it.
var pdfWidgetRect = regexp.MustCompile(`/Subtype/Widget/Rect\[(\d+) (\d+) (\d+) (\d+)\]`)

// pdfRect is an area of a page in points, from its lower left corner as a PDF
// counts them.
type pdfRect struct{ x0, y0, x1, y1 float64 }

func (r pdfRect) overlaps(o pdfRect) bool {
	return r.x0 < o.x1 && o.x0 < r.x1 && r.y0 < o.y1 && o.y0 < r.y1
}

// pdfWidgets is the area of every field in the file at path.
func pdfWidgets(t *testing.T, path string) []pdfRect {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	var out []pdfRect
	for _, m := range pdfWidgetRect.FindAllSubmatch(data, -1) {
		var v [4]float64
		for i := range v {
			v[i], _ = strconv.ParseFloat(string(m[i+1]), 64)
		}
		out = append(out, pdfRect{v[0], v[1], v[2], v[3]})
	}
	return out
}

// grayPage is a page as poppler draws it: a byte a pixel from black at 0 to
// white at 255 in grey, three bytes a pixel in colour. At 72 dots an inch a
// pixel is a point.
type grayPage struct {
	width, height, channels int
	pixels                  []byte
}

// at is the pixel at x, y counted the way the PDF counts, from the bottom.
func (p grayPage) at(x, y int) byte {
	row := p.height - 1 - y
	if x < 0 || x >= p.width || row < 0 || row >= p.height {
		return 255
	}
	return p.pixels[(row*p.width+x)*p.channels]
}

// colour is the pixel x across and row down from the top left corner, as
// red, green and blue - all three the same on a grey page.
func (p grayPage) colour(x, row int) [3]byte {
	if x < 0 || x >= p.width || row < 0 || row >= p.height {
		return [3]byte{255, 255, 255}
	}
	i := (row*p.width + x) * p.channels
	if p.channels == 1 {
		return [3]byte{p.pixels[i], p.pixels[i], p.pixels[i]}
	}
	return [3]byte{p.pixels[i], p.pixels[i+1], p.pixels[i+2]}
}

// renderPdfPage is the first page of the PDF at path as poppler draws it, in
// grey at 72 dots an inch.
func renderPdfPage(t *testing.T, path string) grayPage {
	t.Helper()
	return renderPdf(t, path, 72, true)
}

// renderPdf is the first page of the PDF at path at dpi dots an inch, in grey
// or in colour.
func renderPdf(t *testing.T, path string, dpi int, gray bool) grayPage {
	t.Helper()
	return renderPdfAt(t, path, 1, dpi, gray)
}

// renderPdfAt is page of the PDF at path, counted from 1, as renderPdf draws
// the first.
func renderPdfAt(t *testing.T, path string, page, dpi int, gray bool) grayPage {
	t.Helper()
	prefix := filepath.Join(t.TempDir(), "page")
	at := strconv.Itoa(page)
	args := []string{"-r", strconv.Itoa(dpi), "-f", at, "-l", at, "-singlefile"}
	magic, ext, channels := "P6", ".ppm", 3
	if gray {
		args = append(args, "-gray")
		magic, ext, channels = "P5", ".pgm", 1
	}
	// Its complaints about fonts it has no file for are no answer about the
	// page, so only its exit is read.
	if out, err := exec.Command("pdftoppm", append(args, path, prefix)...).CombinedOutput(); err != nil {
		t.Fatalf("pdftoppm refused the file: %v %s", err, out)
	}
	data, err := os.ReadFile(prefix + ext)
	if err != nil {
		t.Fatalf("pdftoppm wrote no picture: %v", err)
	}
	p := grayPage{channels: channels}
	var got string
	var depth int
	r := bytes.NewReader(data)
	if _, err := fmt.Fscan(r, &got, &p.width, &p.height, &depth); err != nil || got != magic || depth != 255 {
		t.Fatalf("pdftoppm wrote a picture this guard cannot read: %v, %q of depth %d", err, got, depth)
	}
	// One byte of white space ends the header, and the pixels follow.
	p.pixels = data[len(data)-r.Len()+1:]
	if len(p.pixels) != p.width*p.height*channels {
		t.Fatalf("pdftoppm wrote %d pixels for a page of %d by %d", len(p.pixels), p.width, p.height)
	}
	return p
}

// pdfWord is one word of a page and its area, as pdftotext -bbox writes it.
var pdfWord = regexp.MustCompile(`<word xMin="([\d.]+)" yMin="([\d.]+)" xMax="([\d.]+)" yMax="([\d.]+)">([^<]*)</word>`)

type pageWord struct {
	text string
	area pdfRect
}

// pdfPageHeight is the height of the first page pdftotext -bbox describes.
var pdfPageHeight = regexp.MustCompile(`<page width="[\d.]+" height="([\d.]+)">`)

// readPdfWords is every word of the first page of the PDF at path, with its
// area counted from the bottom like a field's.
func readPdfWords(t *testing.T, pdftotext, path string) []pageWord {
	t.Helper()
	words := readPdfPageWords(t, pdftotext, path, 1)
	// A page that is not blank always has its heading, so a first page with
	// no words is a reader that answered in some other shape.
	if len(words) == 0 {
		t.Fatalf("pdftotext found no word on the first page of %s", path)
	}
	return words
}

// readPdfPageWords is readPdfWords for the page numbered number, from one,
// and no words for a page that is blank (blank_pages).
func readPdfPageWords(t *testing.T, pdftotext, path string, number int) []pageWord {
	t.Helper()
	n := strconv.Itoa(number)
	out, err := exec.Command(pdftotext, "-bbox", "-enc", "UTF-8", "-f", n, "-l", n, path, "-").Output()
	if err != nil {
		t.Fatalf("pdftotext refused the file: %v", err)
	}
	page := pdfPageHeight.FindStringSubmatch(string(out))
	if page == nil {
		t.Fatalf("pdftotext described no page:\n%s", out)
	}
	h, _ := strconv.ParseFloat(page[1], 64)
	var words []pageWord
	for _, m := range pdfWord.FindAllStringSubmatch(string(out), -1) {
		var v [4]float64
		for i := range v {
			v[i], _ = strconv.ParseFloat(m[i+1], 64)
		}
		words = append(words, pageWord{text: m[5], area: pdfRect{v[0], h - v[3], v[2], h - v[1]}})
	}
	return words
}

// formProblems is what is wrong with the fields of a page: one off the page,
// two on top of each other, a word in a field, a field whose border the
// reader did not draw or whose inside it did not leave clear.
//
// The border is asked at the left edge halfway up, where a box and a circle
// both have it - a grey line one point wide, a little inside the edge.
func formProblems(widgets []pdfRect, page grayPage, words []pageWord) []string {
	var problems []string
	for i, w := range widgets {
		if w.x0 < 0 || w.y0 < 0 || w.x1 > float64(page.width) || w.y1 > float64(page.height) {
			problems = append(problems, fmt.Sprintf("field %d at %v is not all on the page", i+1, w))
		}
		for j := i + 1; j < len(widgets); j++ {
			if w.overlaps(widgets[j]) {
				problems = append(problems, fmt.Sprintf("fields %d and %d overlap", i+1, j+1))
			}
		}
		for _, word := range words {
			if w.overlaps(word.area) {
				problems = append(problems, fmt.Sprintf("the word %q stands in field %d", word.text, i+1))
			}
		}
		x, y := int(w.x0), int((w.y0+w.y1)/2)
		if edge := min(page.at(x-1, y), page.at(x, y), page.at(x+1, y)); edge > 160 {
			problems = append(problems, fmt.Sprintf("the reader drew no border at the left of field %d (%d)", i+1, edge))
		}
		if inside := page.at(int((w.x0+w.x1)/2), y); inside < 230 {
			problems = append(problems, fmt.Sprintf("field %d is not clear inside (%d)", i+1, inside))
		}
	}
	return problems
}

// checkPdfForm asks poppler about the fields of the PDF at path, and proves on
// the same file that the asking can fail: a copy whose fields have lost their
// appearances must show no border, and a word moved into a field must be seen.
func checkPdfForm(t *testing.T, path string, widgets []pdfRect, words []pageWord) {
	t.Helper()
	page := renderPdfPage(t, path)
	for _, p := range formProblems(widgets, page, words) {
		t.Error(p)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	// Renamed, not removed, so every offset still lands on its object.
	hidden := filepath.Join(t.TempDir(), "hidden.pdf")
	if err := os.WriteFile(hidden, bytes.ReplaceAll(data, []byte("/AP<<"), []byte("/XP<<")), 0o600); err != nil {
		t.Fatalf("writing %s: %v", hidden, err)
	}
	if got := formProblems(widgets, renderPdfPage(t, hidden), words); len(got) < len(widgets) {
		t.Errorf("canary: with the appearances hidden the reader still drew %d of %d borders, "+
			"so this check cannot tell a field drawn from one not drawn: %q", len(widgets)-len(got), len(widgets), got)
	}
	moved := append(append([]pageWord{}, words...), pageWord{text: "moved", area: widgets[0]})
	if got := formProblems(widgets, page, moved); len(got) == 0 {
		t.Error("canary: a word standing in the first field was not seen")
	}
}
