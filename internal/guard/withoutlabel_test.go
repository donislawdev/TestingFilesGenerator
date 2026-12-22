package guard

import (
	"fmt"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

// Turning the label off is one flag on a command that already works, so it must
// not turn that command into a refusal. Until 2026-12-22 it did: a deck and a
// workbook keep the label in place of a longer line of filler, so without it
// the same file needed 32 B more, and a preset asking for the smallest file of
// each format was refused under --clean every time.

// raisedWithoutLabel says how far the smallest size of a format grows when the
// label is taken away, or nothing when it does not.
func raisedWithoutLabel(smallest func(format.Request) int64, properties map[string]string) string {
	with := smallest(format.Request{Label: true, Properties: properties})
	without := smallest(format.Request{Properties: properties})
	if without <= with {
		return ""
	}
	return fmt.Sprintf("%d B with a label and %d B without one", with, without)
}

func TestTurningTheLabelOffNeverNeedsABiggerFile(t *testing.T) {
	planted := func(r format.Request) int64 {
		if r.Label {
			return 4809
		}
		return 4841
	}
	if raisedWithoutLabel(planted, nil) == "" {
		t.Fatal("a format that grows without its label is not noticed, so nothing below is evidence")
	}

	shapes := map[string][]map[string]string{
		"pptx": {{"slides": "3"}},
		"xlsx": {{"rows": "40", "columns": "7"}},
		"docx": {{"paragraphs": "5"}},
	}
	for _, d := range format.All() {
		for _, properties := range append(shapes[d.ID], nil) {
			if grown := raisedWithoutLabel(d.SmallestAccepted, properties); grown != "" {
				t.Errorf("%s with the settings %v: %s", d.ID, properties, grown)
			}
		}
	}
}

func TestEveryPresetCanBeMadeWithoutLabels(t *testing.T) {
	presets := preset.All()
	if len(presets) == 0 {
		t.Fatal("no preset is registered - this guard would pass without checking anything")
	}
	for _, p := range presets {
		t.Run(p.ID, func(t *testing.T) {
			code, _, errOut := run(t, "generate", "--preset", p.ID, "--clean", "--dry-run", "--out", t.TempDir())
			if code != cli.ExitOK {
				t.Errorf("the preset is refused with --clean, exit %d:\n%s", code, errOut)
			}
		})
	}
}
