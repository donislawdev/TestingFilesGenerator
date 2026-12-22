package guard

// Blank pages of a PDF: the pages blank_pages names show nothing when a
// reader that is not ours draws them, the others show ink, and the manifest
// names exactly the pages that are blank (docs/PDF-BLANK-PAGES-2026-12-21.md).

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// blankPagesWanted is the pages blank_pages leaves blank in a document of
// pages, counted from 1 - written here from the words of the setting rather
// than read from the format, so the two are asked against each other.
func blankPagesWanted(value string, pages int) []int {
	var out []int
	for p := 1; p <= pages; p++ {
		if value == "all" || (value == "even" && p%2 == 0) || (value == "last" && p == pages) {
			out = append(out, p)
		}
	}
	return out
}

// blankProblems is what is wrong with pages as drawn, when the pages in blank
// should show nothing and every other page some ink.
func blankProblems(pages []grayPage, blank []int) []string {
	var out []string
	for i, page := range pages {
		dark, inked := 0, false
		for _, v := range page.pixels {
			if v < 255 {
				dark++
			}
			inked = inked || v < 128
		}
		switch want := slices.Contains(blank, i+1); {
		case want && dark > 0:
			out = append(out, fmt.Sprintf("page %d is to be blank and %d of its pixels are not white", i+1, dark))
		case !want && !inked:
			out = append(out, fmt.Sprintf("page %d is to show something and is blank", i+1))
		}
	}
	return out
}

// checkPdfBlankPages draws every page of the PDF at path and asks blankProblems
// of them, and asks pdftotext for no words on a blank page. Asked of a case
// that set blank_pages and of the case that set nothing, whose one page has to
// show something - the negative control.
func checkPdfBlankPages(t *testing.T, pdftotext, path string, set map[string]string, pages int) {
	t.Helper()
	value, asked := set["blank_pages"]
	if !asked && len(set) > 0 {
		return
	}
	shown := make([]grayPage, pages)
	for i := range shown {
		shown[i] = renderPdfAt(t, path, i+1, 18, true)
	}
	blank := blankPagesWanted(value, pages)
	for _, p := range blankProblems(shown, blank) {
		t.Error(p)
	}
	// The canary: every page read against the opposite of what it is.
	var opposite []int
	for p := 1; p <= pages; p++ {
		if !slices.Contains(blank, p) {
			opposite = append(opposite, p)
		}
	}
	if got := blankProblems(shown, opposite); len(got) != pages {
		t.Errorf("canary: the pages read against the opposite of what they are gave %d problems of %d: %q", len(got), pages, got)
	}
	for _, p := range blank {
		at := strconv.Itoa(p)
		out, err := exec.Command(pdftotext, "-f", at, "-l", at, path, "-").Output()
		if err != nil {
			t.Fatalf("pdftotext refused page %d: %v", p, err)
		}
		if words := strings.TrimSpace(string(out)); words != "" {
			t.Errorf("page %d is to be blank and pdftotext reads %q on it", p, words)
		}
	}
}

// TestAPdfSaysWhichOfItsPagesAreBlank asks the plan of every value of
// blank_pages, on one to five pages of text and of scans, for the pages the
// manifest names, whether the label is claimed, and the text of each scan -
// what a test of blank page detection reads instead of drawing the file.
func TestAPdfSaysWhichOfItsPagesAreBlank(t *testing.T) {
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatal(err)
	}
	// The canary: the rule written here tells the values apart.
	if slices.Equal(blankPagesWanted("even", 4), blankPagesWanted("last", 4)) || blankPagesWanted("none", 4) != nil {
		t.Fatal("blankPagesWanted gives even and last the same pages, or blank pages to none, so the comparison below proves nothing")
	}
	asked := 0
	for _, value := range []string{"none", "all", "even", "last"} {
		for _, content := range []string{"text", "scan"} {
			for pages := 1; pages <= 5; pages++ {
				if pages == 1 && (value == "even" || value == "last") {
					continue
				}
				props := map[string]string{"blank_pages": value, "content": content, "pages": strconv.Itoa(pages)}
				if content == "scan" {
					props["compression"] = "default"
				}
				plan, err := d.Generator.Plan(format.Request{Bytes: 1 << 20, Seed: 7, Label: true, Properties: props})
				if err != nil {
					t.Errorf("%v: %v", props, err)
					continue
				}
				asked++
				want := blankPagesWanted(value, pages)
				got, _ := plan.Properties["blank_page_numbers"].([]int)
				_, listed := plan.Properties["blank_page_numbers"]
				if !slices.Equal(got, want) || listed != (want != nil) {
					t.Errorf("%v: the manifest names blank pages %v (listed %v), and the pages blank are %v", props, got, listed, want)
				}
				if labelled := plan.Properties[format.PropertyLabelEmbedded] == true; labelled == (value == "all") {
					t.Errorf("%v: the manifest says the label is shown: %v", props, labelled)
				}
				if content == "scan" {
					text, _ := plan.Properties["ocr_text"].([]string)
					for i, page := range text {
						if (page == "") != slices.Contains(want, i+1) {
							t.Errorf("%v: page %d of the scan says %q", props, i+1, page)
						}
					}
				}
			}
		}
	}
	if asked != 2*(5+5+4+4) {
		t.Fatalf("%d documents were planned where 36 were meant to be, so a value was left out", asked)
	}

	// A blank page refers to no picture and nothing to click, as well as
	// drawing none: a detector that reads what a page uses would take it for
	// a page with content otherwise, and a reader draws nothing either way.
	props := map[string]string{"pages": "4", "blank_pages": "even", "images": "png", "links": "both"}
	plan, err := d.Generator.Plan(format.Request{Bytes: 64 << 10, Seed: 7, Label: true, Properties: props})
	if err != nil {
		t.Fatal(err)
	}
	var file bytes.Buffer
	if err := d.Generator.Write(context.Background(), &file, plan); err != nil {
		t.Fatal(err)
	}
	pages := pdfPageObject.FindAllString(file.String(), -1)
	if len(pages) != 4 {
		t.Fatalf("%d page objects were read of 4, so the pages below were not asked", len(pages))
	}
	for i, page := range pages {
		uses := strings.Contains(page, "/XObject") || strings.Contains(page, "/Annots")
		if blank := i%2 == 1; uses == blank {
			t.Errorf("page %d (blank %v) refers to a picture or to links: %v\n%s", i+1, blank, uses, page)
		}
	}
}

// pdfPageObject is a page object as this tool writes it, on one line.
var pdfPageObject = regexp.MustCompile(`<</Type/Page/Parent [^\n]*`)
