package guard

// A scanned PDF page is a picture, read back by poppler: one black and white
// picture at 200 dpi a page, no text a reader can select under it, the same
// picture compressed or not, and as many lines of print in it as the manifest
// gives in ocr_text, each as long as its words.

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"image"
	"image/png"
	"io"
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
)

// Named for the reference tool so the CI job that installs poppler runs it.
//
// What OCR reads off a page is not asked here: Tesseract is not in CI, and
// tools/probes/pdfocr asks it on a real file (docs/PDF-PR2-2026-12-15.md
// section 11). What is asked is everything that does not need it: that the
// picture is there and is the one the manifest describes.
func TestEveryScannedPdfPageSurvivesItsReferenceTool(t *testing.T) {
	if _, err := exec.LookPath("pdfimages"); err != nil {
		t.Skip("pdfimages is not installed, so no scanned page was read back - install poppler to run this")
	}
	// Poppler's own, asked once: Xpdf's pdftotext answers to the same name
	// and popplerTool gives nothing for it.
	pdftotext := popplerTool("pdftotext")
	if pdftotext == "" {
		t.Skip("poppler's pdftotext is not installed, so no scanned page was read back - install poppler to run this")
	}
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatalf("pdf is not registered: %v", err)
	}
	cases := []struct {
		name string
		set  map[string]string
		// selectable is whether the page has words a reader can select: the
		// words of links and a form, drawn over the scan.
		selectable bool
		// damage is what the label says is broken, so a label longer than a
		// line of the page can be asked for.
		damage string
	}{
		{"a scan of two pages of A4", map[string]string{"content": "scan", "pages": "2"}, false, ""},
		// The backs of one-sided sheets: an empty sheet every second page,
		// with no print in its picture and none in ocr_text.
		{"a compressed scan with every second page blank", map[string]string{"content": "scan", "compression": "default", "blank_pages": "even", "pages": "4"}, false, ""},
		{"a compressed scan on pages of every size", map[string]string{"content": "scan", "compression": "default", "page_size": "mixed", "orientation": "mixed", "pages": "6"}, false, ""},
		{"a scan under links, a form and a picture on the shortest page", map[string]string{
			"content": "scan", "compression": "best", "page_size": "a5", "orientation": "landscape",
			"links": "both", "form_fields": "all", "images": "png", "pages": "2",
		}, true, ""},
		// 82 characters on a line that holds 54: the picture shows the start,
		// ocr_text says so, and the file claims no label (review of #288).
		{"a label longer than a line of the narrowest page", map[string]string{"content": "scan", "page_size": "a5", "pages": "1"}, false,
			"pdf-xref-offsets then pdf-startxref"},
	}
	compressed := 0
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path, plan := writeScan(t, d, c.set, c.damage)
			if c.damage != "" && plan.Properties[format.PropertyLabelEmbedded] != false {
				t.Errorf("a scan whose label does not fit a line says label_embedded %v", plan.Properties[format.PropertyLabelEmbedded])
			}
			pages, _ := strconv.Atoi(c.set["pages"])
			text, _ := plan.Properties["ocr_text"].([]string)
			if len(text) != pages {
				t.Fatalf("the manifest gives ocr_text for %d pages of %d", len(text), pages)
			}
			if got := plan.Properties["content_streams"]; got != pages {
				t.Errorf("the manifest says %v content streams, and a scanned page draws from one", got)
			}

			for _, p := range scanListProblems(readPdfImages(t, path), pages) {
				t.Error(p)
			}
			out, err := exec.Command(pdftotext, "-enc", "UTF-8", path, "-").Output()
			if err != nil {
				t.Fatalf("pdftotext refused the file: %v", err)
			}
			if selectable := strings.TrimSpace(strings.ReplaceAll(string(out), "\f", "")); c.selectable != (selectable != "") || strings.Contains(selectable, "Page 1 of") {
				t.Errorf("pdftotext reads %q off the pages, and the words a reader can select are only those of links and a form", selectable)
			}

			// The same picture, compressed or not, as poppler decodes it.
			pictures := scanPictures(t, path, pages)
			if c.set["compression"] != "" {
				compressed++
				for _, p := range scanStreamProblems(path, pages) {
					t.Error(p)
				}
				twinSet := map[string]string{"compression": "none"}
				for k, v := range c.set {
					if k != "compression" {
						twinSet[k] = v
					}
				}
				twinPath, _ := writeScan(t, d, twinSet, c.damage)
				for i, twin := range scanPictures(t, twinPath, pages) {
					if !samePixels(pictures[i], twin) {
						t.Errorf("page %d shows another picture compressed than with compression none", i+1)
					}
				}
			}
			blank := blankPagesWanted(c.set["blank_pages"], pages)
			for i, picture := range pictures {
				// A blank page says nothing, and its picture shows no print -
				// asked of the setting, so a page drawn with print and said
				// in ocr_text is caught as well.
				var lines []string
				if slices.Contains(blank, i+1) {
					if text[i] != "" {
						t.Errorf("page %d is blank and ocr_text gives it %q", i+1, text[i])
					}
				} else {
					lines = strings.Split(text[i], "\n")
				}
				for _, p := range printProblems(picture, lines) {
					t.Errorf("page %d: %s", i+1, p)
				}
			}

			// The checks see what they are for: a line of print gone, a line
			// one character longer than its words, and a stream whose
			// checksum is wrong.
			lines := strings.Split(text[0], "\n")
			if len(printProblems(pictures[0], lines[:len(lines)-1])) == 0 {
				t.Error("canary: a page with one line of print more than the manifest gives was not seen")
			}
			longer := append([]string{lines[0] + "x"}, lines[1:]...)
			if len(printProblems(pictures[0], longer)) == 0 {
				t.Error("canary: a line one character longer than its print was not seen")
			}
		})
	}
	if compressed < 2 {
		t.Fatalf("%d cases were compressed, so the compressed picture was never compared with its twin", compressed)
	}
	if len(scanStreamProblemsIn([]byte("<</Length 3/Type/XObject/Subtype/Image/Width 8/Height 1/ColorSpace/DeviceGray/BitsPerComponent 1/Filter/FlateDecode>>\nstream\nabc"), 1)) == 0 {
		t.Error("canary: a compressed picture that is not deflate was not seen")
	}
}

// writeScan writes a PDF with props large enough for its scans, and returns
// its path and plan.
func writeScan(t *testing.T, d format.Descriptor, props map[string]string, damage string) (string, format.Plan) {
	t.Helper()
	plan, err := d.Generator.Plan(format.Request{Bytes: 8 << 20, Seed: pdfWitnessSeed, Label: true, Damage: damage, Properties: props})
	if err != nil {
		t.Fatalf("planning: %v", err)
	}
	path := filepath.Join(t.TempDir(), "scan.pdf")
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
	return path, plan
}

// pdfImagesDPI is the resolution pdfimages -list gives a picture, across and
// down - its last columns but two.
var pdfImagesDPI = regexp.MustCompile(`(?m)^\s*(\d+)\s+\d+\s+image\s+\d+\s+\d+\s+gray\s+1\s+1\s+image\s+\S+\s+\d+\s+\d+\s+(\d+)\s+(\d+)\s`)

// scanListProblems is what is wrong with the pictures of a scanned document as
// pdfimages lists them: every page has one black and white picture, and any
// other picture is the one a setting adds.
func scanListProblems(rows []pdfImageRow, pages int) []string {
	var problems []string
	scans := map[int]int{}
	for _, r := range rows {
		if r.colour == "gray 1 1" {
			scans[r.page]++
		}
	}
	for page := 1; page <= pages; page++ {
		if scans[page] != 1 {
			problems = append(problems, fmt.Sprintf("page %d has %d black and white pictures, and a scanned page has one", page, scans[page]))
		}
	}
	return problems
}

// scanPictures is the black and white picture of every page, as poppler
// decodes them, with its resolution checked on the way.
func scanPictures(t *testing.T, path string, pages int) []image.Image {
	t.Helper()
	list, err := exec.Command("pdfimages", "-list", path).Output()
	if err != nil {
		t.Fatalf("pdfimages -list refused the file: %v", err)
	}
	dpi := pdfImagesDPI.FindAllStringSubmatch(string(list), -1)
	if len(dpi) != pages {
		t.Fatalf("pdfimages lists %d black and white pictures with a resolution for %d pages:\n%s", len(dpi), pages, list)
	}
	for _, m := range dpi {
		if m[2] != "200" || m[3] != "200" {
			t.Errorf("the picture of page %s is %s by %s dpi, and a scan is 200", m[1], m[2], m[3])
		}
	}
	dir := t.TempDir()
	if out, err := exec.Command("pdfimages", "-png", path, filepath.Join(dir, "p")).CombinedOutput(); err != nil {
		t.Fatalf("pdfimages could not take the pictures out: %v %s", err, out)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "p-*.png"))
	var out []image.Image
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("pdfimages wrote %s, which is not a PNG: %v", name, err)
		}
		// The picture a setting adds is in colour, and is not a scan.
		if _, gray := img.(*image.Gray); gray {
			out = append(out, img)
		}
	}
	if len(out) != pages {
		t.Fatalf("pdfimages wrote %d black and white pictures for %d pages", len(out), pages)
	}
	return out
}

func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if inked(a, x, y) != inked(b, x, y) {
				return false
			}
		}
	}
	return true
}

func inked(img image.Image, x, y int) bool {
	r, _, _, _ := img.At(x, y).RGBA()
	return r < 0x8000
}

// printProblems is what is wrong with the lines of print in a picture, against
// the lines the manifest gives for it: as many runs of rows with ink, top to
// bottom, as there are lines, and each as wide as its words - the margin, then
// fourteen pixels a character, the last of them at least half inked.
func printProblems(picture image.Image, lines []string) []string {
	b := picture.Bounds()
	type run struct{ left, right int }
	var runs []run
	open := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		left, right := -1, -1
		for x := b.Min.X; x < b.Max.X; x++ {
			if inked(picture, x, y) {
				if left < 0 {
					left = x
				}
				right = x
			}
		}
		switch {
		case left >= 0 && !open:
			runs = append(runs, run{left, right})
			open = true
		case left >= 0:
			runs[len(runs)-1].left = min(runs[len(runs)-1].left, left)
			runs[len(runs)-1].right = max(runs[len(runs)-1].right, right)
		default:
			open = false
		}
	}
	if len(runs) != len(lines) {
		return []string{fmt.Sprintf("the picture has %d lines of print and the manifest gives %d", len(runs), len(lines))}
	}
	const margin, advance = 200, 14
	var problems []string
	for i, r := range runs {
		chars := len(lines[i])
		if r.left < margin || r.right < margin+(chars-1)*advance+advance/2 || r.right >= margin+chars*advance {
			problems = append(problems, fmt.Sprintf("line %d of print runs from %d to %d, and %q is %d characters from %d", i+1, r.left, r.right, lines[i], chars, margin))
		}
	}
	return problems
}

// pdfScanStream is the start of the stream of a compressed scan as this
// generator writes it: its length, and its dictionary.
var pdfScanStream = regexp.MustCompile(`<</Length (\d+)/Type/XObject/Subtype/Image/Width (\d+)/Height (\d+)/ColorSpace/DeviceGray/BitsPerComponent 1/Filter/FlateDecode>>\nstream\n`)

// scanStreamProblems is what is wrong with the compressed pictures of the
// PDF at path as Go's own zlib reads them - which, unlike most readers of a
// PDF, checks the Adler-32 at the end, the one sum this generator works out
// from the sums of the bands rather than from the rows.
func scanStreamProblems(path string, pages int) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{err.Error()}
	}
	return scanStreamProblemsIn(data, pages)
}

func scanStreamProblemsIn(data []byte, pages int) []string {
	var problems []string
	found := pdfScanStream.FindAllSubmatchIndex(data, -1)
	if len(found) != pages {
		return []string{fmt.Sprintf("%d compressed scans found for %d pages", len(found), pages)}
	}
	for i, m := range found {
		n, _ := strconv.Atoi(string(data[m[2]:m[3]]))
		w, _ := strconv.Atoi(string(data[m[4]:m[5]]))
		h, _ := strconv.Atoi(string(data[m[6]:m[7]]))
		if m[1]+n > len(data) {
			problems = append(problems, fmt.Sprintf("the scan of page %d runs past the end of the file", i+1))
			continue
		}
		z, err := zlib.NewReader(bytes.NewReader(data[m[1] : m[1]+n]))
		if err != nil {
			problems = append(problems, fmt.Sprintf("the scan of page %d is not zlib: %v", i+1, err))
			continue
		}
		raw, err := io.ReadAll(z)
		if err != nil {
			problems = append(problems, fmt.Sprintf("the scan of page %d does not decompress: %v", i+1, err))
			continue
		}
		if want := (w + 7) / 8 * h; len(raw) != want {
			problems = append(problems, fmt.Sprintf("the scan of page %d decompresses to %d B, and %d by %d pixels are %d", i+1, len(raw), w, h, want))
		}
	}
	return problems
}
