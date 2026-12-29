package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
)

// TestEveryFormatHasADrawing holds the symbols of the catalogue to the drawings that are in
// the program. A name with no file behind it paints nothing and says nothing, so a new
// format would stand there with an empty sheet.
func TestEveryFormatHasADrawing(t *testing.T) {
	drawings := drawingsOfFormats(t)
	formats := append(catalog.Formats(), catalog.BySheet("nosuch"), catalog.Of("nosuch"))
	for _, f := range withoutADrawing(formats, drawings) {
		t.Errorf("%s has the symbol %q, and there is no such drawing in internal/gui/kit/icons/formats", f.ID, f.Symbol)
	}
	for _, name := range drawings {
		if !slices.ContainsFunc(formats, func(f catalog.Format) bool { return f.Symbol == name }) {
			t.Errorf("icons/formats/%s.svg is carried by the program and no format has it", name)
		}
	}
	// The canary: a format whose symbol was mistyped.
	planted := []catalog.Format{{ID: "planted", Symbol: "photograph"}, {ID: "forgotten"}}
	if got := withoutADrawing(planted, drawings); len(got) != len(planted) {
		t.Fatalf("two formats without a drawing were planted, and %d found", len(got))
	}
}

func withoutADrawing(formats []catalog.Format, drawings []string) []catalog.Format {
	return slices.DeleteFunc(slices.Clone(formats), func(f catalog.Format) bool { return slices.Contains(drawings, f.Symbol) })
}

// drawingsOfFormats is the names of the drawings that can be drawn: the window reads the
// paths of a file and nothing else of it.
func drawingsOfFormats(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(repoRoot(t), "internal", "gui", "kit", "icons", "formats", "*.svg"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no drawings of formats were found: %v", err)
	}
	path := regexp.MustCompile(`<path[^>]*? d="([^"]+)"`)
	names := make([]string, 0, len(files))
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		found := path.FindAllStringSubmatch(string(raw), -1)
		for _, m := range found {
			if _, err := ui.ParseVectorPath(m[1]); err != nil {
				t.Errorf("%s has a path the window cannot draw: %v", filepath.Base(file), err)
			}
		}
		if len(found) == 0 {
			t.Errorf("%s has no path, so nothing of it would be drawn", filepath.Base(file))
		}
		names = append(names, strings.TrimSuffix(filepath.Base(file), ".svg"))
	}
	return names
}
