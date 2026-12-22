package guard

// The pictures of a PDF as poppler finds, decodes and places them.

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// pdfImageRow is one line of pdfimages -list: a picture drawn on a page.
type pdfImageRow struct {
	page, width, height int
	colour, enc         string
}

// readPdfImages is every picture pdfimages -list finds in the PDF at path.
func readPdfImages(t *testing.T, path string) []pdfImageRow {
	t.Helper()
	out, err := exec.Command("pdfimages", "-list", path).Output()
	if err != nil {
		t.Fatalf("pdfimages -list refused the file: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 || !strings.HasPrefix(lines[0], "page") {
		t.Fatalf("pdfimages -list printed no heading this guard knows:\n%s", out)
	}
	var rows []pdfImageRow
	for _, l := range lines[2:] {
		f := strings.Fields(l)
		if len(f) < 9 {
			t.Fatalf("pdfimages -list printed a line this guard cannot read: %q", l)
		}
		page, _ := strconv.Atoi(f[0])
		w, _ := strconv.Atoi(f[3])
		h, _ := strconv.Atoi(f[4])
		rows = append(rows, pdfImageRow{page: page, width: w, height: h, colour: f[5] + " " + f[6] + " " + f[7], enc: f[8]})
	}
	return rows
}

// pictureEncoding is how pdfimages names the picture of each value of images.
var pictureEncoding = map[string]string{"jpg": "jpeg", "png": "image"}

// pictureListProblems is what is wrong with the pictures pdfimages found in a
// document of pages pages asked for images: one on every page, of the size,
// colours and encoding asked for - and none at all when nobody asked.
func pictureListProblems(rows []pdfImageRow, images string, pages int, blank []int) []string {
	if images == "" || images == "none" {
		if len(rows) > 0 {
			return []string{fmt.Sprintf("a document nobody asked for pictures has %d", len(rows))}
		}
		return nil
	}
	var problems []string
	seen := map[int]int{}
	for _, r := range rows {
		seen[r.page]++
		if r.width != 360 || r.height != 240 || r.colour != "rgb 3 8" || r.enc != pictureEncoding[images] {
			problems = append(problems, fmt.Sprintf("page %d has a picture of %dx%d, %s, %s, where %s was asked for", r.page, r.width, r.height, r.colour, r.enc, images))
		}
	}
	for p := 1; p <= pages; p++ {
		switch blankPage := slices.Contains(blank, p); {
		case blankPage && seen[p] != 0:
			problems = append(problems, fmt.Sprintf("page %d is blank and has %d pictures", p, seen[p]))
		case !blankPage && seen[p] != 1:
			problems = append(problems, fmt.Sprintf("page %d has %d pictures, and every page that is not blank has to have one", p, seen[p]))
		}
	}
	return problems
}

// pdfImagePlace is a picture on the first page as pdftohtml -xml -zoom 1
// places it, in points from the top left corner.
var pdfImagePlace = regexp.MustCompile(`<image top="(-?\d+)" left="(-?\d+)" width="(\d+)" height="(\d+)"`)

// pdfFirstPage is the size of the first page pdftohtml describes.
var pdfFirstPage = regexp.MustCompile(`<page number="1"[^>]* height="(\d+)" width="(\d+)">`)

// pictureOnFirstPage is where the picture of the first page stands, counted
// from the bottom like a field, and the size of the page.
func pictureOnFirstPage(t *testing.T, path string) (pdfRect, float64, float64) {
	t.Helper()
	prefix := filepath.Join(t.TempDir(), "page")
	if out, err := exec.Command("pdftohtml", "-xml", "-zoom", "1", "-f", "1", "-l", "1", "-q", path, prefix).CombinedOutput(); err != nil {
		t.Fatalf("pdftohtml refused the file: %v %s", err, out)
	}
	data, err := os.ReadFile(prefix + ".xml")
	if err != nil {
		t.Fatalf("pdftohtml wrote no description: %v", err)
	}
	page := pdfFirstPage.FindSubmatch(data)
	places := pdfImagePlace.FindAllSubmatch(data, -1)
	if page == nil || len(places) != 1 {
		t.Fatalf("pdftohtml describes %d pictures on the first page, and it has one:\n%s", len(places), data)
	}
	n := make([]float64, 4)
	for i := range n {
		n[i], _ = strconv.ParseFloat(string(places[0][i+1]), 64)
	}
	height, _ := strconv.ParseFloat(string(page[1]), 64)
	width, _ := strconv.ParseFloat(string(page[2]), 64)
	top, left, w, h := n[0], n[1], n[2], n[3]
	return pdfRect{left, height - top - h, left + w, height - top}, width, height
}

// placeProblems is what is wrong with where the picture stands: off the page,
// not three to two, or on a word or a field. pdftohtml rounds to a point, so
// the picture is taken a point smaller on every side.
func placeProblems(at pdfRect, width, height float64, words []pageWord, widgets []pdfRect) []string {
	var problems []string
	if at.x0 < 0 || at.y0 < 0 || at.x1 > width || at.y1 > height {
		problems = append(problems, fmt.Sprintf("the picture at %v is not inside the page of %gx%g", at, width, height))
	}
	if w, h := at.x1-at.x0, at.y1-at.y0; h <= 0 || w/h < 1.45 || w/h > 1.55 {
		problems = append(problems, fmt.Sprintf("the picture is drawn %gx%g, which is not three to two", w, h))
	}
	inner := pdfRect{at.x0 + 1, at.y0 + 1, at.x1 - 1, at.y1 - 1}
	for _, w := range words {
		if inner.overlaps(w.area) {
			problems = append(problems, fmt.Sprintf("the word %q stands on the picture", w.text))
		}
	}
	for i, f := range widgets {
		if inner.overlaps(f) {
			problems = append(problems, fmt.Sprintf("field %d stands on the picture", i+1))
		}
	}
	return problems
}

// checkPdfPictures asks poppler about the pictures of the PDF at path, asked
// for as images on pages pages of which the pages in blank show nothing, and
// runs each check once on what must fail it.
func checkPdfPictures(t *testing.T, path, images string, pages int, blank []int, words []pageWord, widgets []pdfRect) {
	t.Helper()
	rows := readPdfImages(t, path)
	for _, p := range pictureListProblems(rows, images, pages, blank) {
		t.Error(p)
	}
	// A document with no picture at all has been reported above, and has no
	// first row to take away and nothing to place.
	if images == "" || images == "none" || len(rows) == 0 {
		return
	}
	if len(pictureListProblems(rows[1:], images, pages, blank)) == 0 {
		t.Error("canary: a page without its picture was not seen")
	}

	at, width, height := pictureOnFirstPage(t, path)
	for _, p := range placeProblems(at, width, height, words, widgets) {
		t.Error(p)
	}
	middle := pageWord{text: "canary", area: pdfRect{(at.x0 + at.x1) / 2, (at.y0 + at.y1) / 2, (at.x0+at.x1)/2 + 10, (at.y0+at.y1)/2 + 8}}
	if len(placeProblems(at, width, height, append(words[:len(words):len(words)], middle), widgets)) == 0 {
		t.Error("canary: a word in the middle of the picture was not seen")
	}

	for _, p := range colourProblems(decodedPicture(t, path), images) {
		t.Error(p)
	}
	if len(colourProblems(image.NewGray(image.Rect(0, 0, 360, 240)), images)) == 0 {
		t.Error("canary: a black picture passed for the one drawn")
	}
}

// decodedPicture is the picture of the first page as poppler decodes it.
func decodedPicture(t *testing.T, path string) image.Image {
	t.Helper()
	prefix := filepath.Join(t.TempDir(), "picture")
	if out, err := exec.Command("pdfimages", "-png", "-f", "1", "-l", "1", path, prefix).CombinedOutput(); err != nil {
		t.Fatalf("pdfimages could not take the picture out: %v %s", err, out)
	}
	f, err := os.Open(prefix + "-000.png")
	if err != nil {
		t.Fatalf("pdfimages wrote no picture: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("the picture pdfimages wrote is not a PNG: %v", err)
	}
	return img
}

// colourProblems is what is wrong with the colours of a decoded picture: the
// grey it is filled with has to be the most common colour, exactly for the
// rows of a PNG and near it for a JPEG, and the darker grey of its drawing
// has to be there too.
func colourProblems(img image.Image, images string) []string {
	counts := map[[3]uint8]int{}
	dark := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			c := [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8)}
			counts[c]++
			if c[0] < 110 && c[1] < 110 && c[2] < 110 {
				dark++
			}
		}
	}
	var common [3]uint8
	for c, n := range counts {
		if n > counts[common] {
			common = c
		}
	}
	slack := 0
	if images == "jpg" {
		slack = 4
	}
	var problems []string
	for _, ch := range common {
		if d := int(ch) - 0xcc; d < -slack || d > slack {
			problems = append(problems, fmt.Sprintf("the picture is mostly %v, not the grey of 204 it is filled with", common))
			break
		}
	}
	if dark < 500 {
		problems = append(problems, fmt.Sprintf("the picture has %d dark pixels, so its drawing is not there", dark))
	}
	return problems
}
