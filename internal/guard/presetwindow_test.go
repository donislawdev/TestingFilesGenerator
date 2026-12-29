package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

func manifestText(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatalf("reading the manifest from %s: %v", dir, err)
	}
	return string(raw)
}

// A text setting says what sort of text it takes.
//
// "text" was the whole of what a text setting could say about itself, and under
// a field that reads as no description at all - seen on screen on 2026-08-05 as
// "text, default 1B,1kb,1mb", where the value wanted is a list of sizes. The
// declaration knew that and had nowhere to put it.
func TestNoTextSettingDescribesItselfAsText(t *testing.T) {
	checked := 0
	for _, p := range preset.All() {
		for _, param := range p.Parameters {
			if param.Kind != format.PropertyText {
				continue
			}
			checked++
			if strings.HasPrefix(param.Allowed(), "text") {
				t.Errorf("%s.%s announces itself as %q, which is a word where a description should be",
					p.ID, param.Name, param.Allowed())
			}
			if param.Shape == "" {
				t.Errorf("%s.%s is free text and declares no shape, so nothing can say what it takes",
					p.ID, param.Name)
			}
		}
	}
	for _, d := range format.All() {
		for _, param := range d.Properties {
			if param.Kind == format.PropertyText && param.Shape == "" {
				t.Errorf("%s.%s is free text and declares no shape", d.ID, param.Name)
			}
		}
	}
	if checked == 0 {
		t.Skip("no text setting is declared in this build")
	}
	t.Logf("%d text setting(s), each declaring what it takes", checked)
}
