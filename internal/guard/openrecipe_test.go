package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Opening a recipe into the Several batches screen, docs/OPEN-RECIPE-2026-12-07.md.

// recipesToOpen is every recipe somebody is handed ready made: the gallery of
// the site, and every preset as tfg preset eject writes it. By name, so a
// failure says which. With them one written here, holding the parts of a
// recipe none of those happens to use - see partsOpened.
func recipesToOpen(t testing.TB) map[string][]byte {
	t.Helper()
	out := map[string][]byte{"every-part.yaml": everyPartRecipe(t)}
	gallery := filepath.Join(repoRoot(t), filepath.FromSlash(recipeGalleryDir))
	files, err := filepath.Glob(filepath.Join(gallery, "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no recipe in %s - the guard would open nothing", gallery)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(f)] = src
	}
	for _, id := range preset.IDs() {
		e, err := preset.Expand(id, preset.Args{})
		if err != nil {
			t.Fatalf("preset %s: %v", id, err)
		}
		out["preset-"+id+".yaml"] = e.Source
	}
	return out
}

// everyPartRecipe is a recipe with the parts of one that no ready made recipe
// uses: a damage with a setting of its own, a size from a range, a boundary,
// the smallest size, files inside an archive, a name to send a file under, a
// reason it is expected to be refused for, the label switched off, a manifest
// of its own name and a folder named in full.
func everyPartRecipe(t testing.TB) []byte {
	t.Helper()
	out := filepath.ToSlash(filepath.Join(t.TempDir(), "every-part"))
	return []byte(`version: 1
seed: 31
defaults:
  label: false
output:
  dir: '` + out + `'
  manifest: record.json
targets:
  - id: ranged
    format: txt
    count: 3
    size-range: 1kb-4kb
    group: ranges
    purpose: a size drawn from a range
    send-as: "../ranged.txt"
    damage:
      - type: truncate
        missing: 20
    expected:
      outcome: reject
      reason: content_malformed
  - id: edges
    format: txt
    boundary: 2kb
    properties:
      bom: true
  - id: packed
    format: zip
    size: 64kb
    contains:
      - format: pdf
        count: 2
        size: 8kb
  - id: least
    format: png
    size: smallest
    properties:
      width: 40
      height: 30
`)
}

// sortedNames is the names of a set of recipes in order, so a failure is
// reported in the same place every run.
func sortedNames(all map[string][]byte) []string {
	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// sameReading says how two readings of a recipe differ, or nothing. The recipe
// and the preset settled under it, which is everything a run is made of.
func sameReading(a, b *preset.Read) string {
	if !reflect.DeepEqual(a.Recipe, b.Recipe) {
		return "the recipes differ"
	}
	if (a.Expansion == nil) != (b.Expansion == nil) {
		return "one builds on a preset and the other does not"
	}
	if a.Expansion != nil && !reflect.DeepEqual(a.Expansion.Settled, b.Expansion.Settled) {
		return "the preset is settled differently"
	}
	return ""
}

// recomposed is a recipe taken apart, changed by change, and composed and read
// again.
func recomposed(t *testing.T, name string, src []byte, change func(*recipe.Document)) (*preset.Read, error) {
	t.Helper()
	doc, err := preset.OpenRecipe(src, name)
	if err != nil {
		return nil, fmt.Errorf("does not open: %w", err)
	}
	change(&doc)
	composed, err := recipe.Compose(doc)
	if err != nil {
		return nil, fmt.Errorf("does not compose: %w", err)
	}
	got, err := preset.ReadRecipe(composed, name)
	if err != nil {
		return nil, fmt.Errorf("composed is refused: %w", err)
	}
	return got, nil
}

// TestARecipeTakenApartComposesTheSameRun holds Decompose to being Compose
// run backwards: every ready made recipe, taken apart into the text a screen
// holds and composed again, is read into the same run as the file.
//
// The canary takes the damage out of every recipe that has one, which is the
// part Decompose first came without, and asks that the comparison sees it -
// and that some recipe has damage at all, or the canary proves nothing.
func TestARecipeTakenApartComposesTheSameRun(t *testing.T) {
	all := recipesToOpen(t)
	damaged := 0
	for _, name := range sortedNames(all) {
		src := all[name]
		want, err := preset.ReadRecipe(src, name)
		if err != nil {
			t.Fatalf("%s does not read: %v", name, err)
		}
		got, err := recomposed(t, name, src, func(*recipe.Document) {})
		if err != nil {
			t.Errorf("%s %v", name, err)
			continue
		}
		if why := sameReading(want, got); why != "" {
			t.Errorf("%s: %s once taken apart and composed again", name, why)
		}

		hadDamage := false
		lost, err := recomposed(t, name, src, func(d *recipe.Document) {
			for i := range d.Targets {
				hadDamage = hadDamage || len(d.Targets[i].Damage) > 0
				d.Targets[i].Damage = nil
			}
		})
		if !hadDamage {
			continue
		}
		damaged++
		if err == nil && sameReading(want, lost) == "" {
			t.Errorf("CANARY: %s composed without its damage reads as the same run, so this comparison cannot see a part Decompose leaves out", name)
		}
	}
	if damaged == 0 {
		t.Error("CANARY: no ready made recipe breaks its files, so the canary above compared nothing")
	}
}
