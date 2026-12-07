package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Opening a recipe into the Several batches screen, docs/OPEN-RECIPE-2026-12-07.md.

// recipesToOpen is every recipe somebody is handed ready made: the gallery of
// the site, and every preset as tfg preset eject writes it. By name, so a
// failure says which. With them one written here, holding the parts of a
// recipe none of those happens to use - see partsOpened.
func recipesToOpen(t *testing.T) map[string][]byte {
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
func everyPartRecipe(t *testing.T) []byte {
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
`)
}

// everyPart is everyPartRecipe taken apart.
func everyPart(t *testing.T) recipe.Document {
	t.Helper()
	d, err := recipe.Decompose(everyPartRecipe(t), "every-part.yaml")
	if err != nil {
		t.Fatalf("the recipe of every part does not open: %v", err)
	}
	return d
}

// partsOpened names the parts of a recipe a document has, so a guard can ask
// that every one of them was opened at least once.
func partsOpened(d recipe.Document) []string {
	var parts []string
	add := func(name string, has bool) {
		if has {
			parts = append(parts, name)
		}
	}
	add("a label switched off", d.Label != nil && !*d.Label)
	add("a manifest of its own name", d.Manifest != "")
	add("a folder named in full", filepath.IsAbs(filepath.FromSlash(d.OutDir)))
	add("a preset with a value", len(d.With) > 0)
	for _, t := range d.Targets {
		add("a size from a range", t.SizeRange != "")
		add("a boundary", t.Boundary != "")
		add("the smallest size", t.Size == core.SizeSmallest)
		add("files inside", len(t.Contains) > 0)
		add("a name to send it under", t.SendAs != "")
		add("an expected reason", t.ExpectedReason != "")
		add("a setting of a format", len(t.Properties) > 0)
		add("a damage with a setting", len(t.Damage) == 1 && len(t.Damage[0].Values) > 0)
	}
	return parts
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

// recipeFileAt writes a recipe into a folder of its own and answers its path.
func recipeFileAt(t *testing.T, name string, src []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, src, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// openRecipe presses Open recipe with the picker answering path, and waits
// until the file is on the screen or refused.
func openRecipe(t *testing.T, host *fakeHost, body fyne.CanvasObject, path string) {
	t.Helper()
	host.pickedFile = path
	asked := host.askedFile
	pressNamed(t, body, text.ButtonOpenRecipe())
	join(host)
	if host.askedFile != asked+1 {
		t.Fatalf("Open recipe asked for a file %d times", host.askedFile-asked)
	}
	if b := buttonNamed(body, text.ButtonOpenRecipe()); b == nil || b.Disabled() {
		t.Fatal("Open recipe is not offered again once the file was answered")
	}
}

// recipeCopiedFrom is the recipe Copy command saves, cut out of the script it
// puts on the clipboard: the text between the line that opens it and the
// line the shell reads as its end - commandline.Script.Write.
func recipeCopiedFrom(t *testing.T, host *fakeHost, body fyne.CanvasObject, settled func()) []byte {
	t.Helper()
	script := copiedFrom(t, host, body, settled)
	ends := func(line string) bool { return line == "TFG_EOF" }
	if commandline.ShellFor(runtime.GOOS) == commandline.PowerShell {
		ends = func(line string) bool { return strings.HasPrefix(line, "'@") }
	}
	lines := strings.Split(script, "\n")
	for i := 1; i < len(lines); i++ {
		if ends(lines[i]) {
			return []byte(strings.Join(lines[1:i], "\n") + "\n")
		}
	}
	t.Fatalf("no end of the recipe in the copied script:\n%s", script)
	return nil
}

// defaultOf is what a declaration says a setting is when nothing states it.
func defaultOf(declared []format.Property, name string) (string, bool) {
	for _, p := range declared {
		if p.Name == name {
			return p.Default, p.Default != ""
		}
	}
	return "", false
}

// withoutUnwrittenDefaults is what a screen states, less what the file did
// not write and the declaration defaults to. A menu cannot be empty, so a
// setting a file leaves to its default comes back from the screen stated at
// it - a default present and a default absent are the same to a format
// (parts.PropertyField.Chosen). Only those: a value the file wrote stays, and
// so does any value the declaration does not default to.
func withoutUnwrittenDefaults(stated, written map[string]string, declared []format.Property) map[string]string {
	out := map[string]string{}
	for name, value := range stated {
		if _, wrote := written[name]; !wrote {
			if def, ok := defaultOf(declared, name); ok && def == value {
				continue
			}
		}
		out[name] = value
	}
	return noneIfEmpty(out)
}

// noneIfEmpty is nil for an empty set, so a document that wrote no settings
// and one that wrote an empty list of them compare equal.
func noneIfEmpty(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

// asOpened is a document read from a screen, put beside the one read from the
// file it was opened from: the screen's menus at their defaults are taken out
// where the file did not write them, and the label switch, which is always on
// or off, is compared as the file means it. The output folder is the caller's.
func asOpened(t *testing.T, screen, file recipe.Document) (recipe.Document, recipe.Document) {
	t.Helper()
	on := func(d recipe.Document) *bool {
		v := d.Label == nil || *d.Label
		return &v
	}
	screen.Label, file.Label = on(screen), on(file)
	file.With = noneIfEmpty(file.With)
	if screen.Extends != "" {
		p, err := preset.Get(screen.Extends)
		if err != nil {
			t.Fatalf("the screen builds on %q: %v", screen.Extends, err)
		}
		screen.With = withoutUnwrittenDefaults(screen.With, file.With, append(slices.Clone(p.Parameters), p.Globals()...))
	}
	if len(screen.Targets) != len(file.Targets) {
		return screen, file
	}
	for i := range screen.Targets {
		s, f := &screen.Targets[i], &file.Targets[i]
		f.Properties = noneIfEmpty(f.Properties)
		if d, err := format.Get(s.Format); err == nil {
			s.Properties = withoutUnwrittenDefaults(s.Properties, f.Properties, d.Properties)
		}
		if len(s.Damage) == 1 && len(f.Damage) == 1 {
			f.Damage[0].Values = noneIfEmpty(f.Damage[0].Values)
			if d, err := damage.Get(s.Damage[0].Type); err == nil {
				s.Damage[0].Values = withoutUnwrittenDefaults(s.Damage[0].Values, f.Damage[0].Values, d.Parameters)
			}
		}
	}
	return screen, file
}

// TestEveryReadyMadeRecipeOpensOnTheScreenAsTheRecipeItIs opens every recipe
// somebody is handed ready made on the Several batches screen, copies the
// recipe of the screen back out with Copy command, and asks that it is the
// file: every value in the box it was written for, nothing lost and nothing
// added but the menus a screen cannot leave empty.
//
// The output folder is held to where the recipe says, from the folder the
// file is in - the gallery writes ./name beside the recipe - and a recipe
// that names none leaves the folder typed on the screen as it was. Asserted
// that both kinds were opened, so the guard cannot pass on one of them alone,
// and that every part of a recipe the screen has a box for was among them.
//
// The canary changes one box after the last recipe is open, and asks that the
// comparison sees it.
func TestEveryReadyMadeRecipeOpensOnTheScreenAsTheRecipeItIs(t *testing.T) {
	all := recipesToOpen(t)
	relative, none := 0, 0
	seen := map[string]bool{}
	var last struct {
		host   *fakeHost
		screen *window.Recipe
		file   recipe.Document
	}
	for _, name := range sortedNames(all) {
		t.Run(name, func(t *testing.T) {
			src := all[name]
			file, err := preset.OpenRecipe(src, name)
			if err != nil {
				t.Fatalf("does not open: %v", err)
			}
			host := newFakeHost(t)
			screen := window.NewRecipe(host)
			body := screen.Object()
			typed := t.TempDir()
			setBox(t, screen.Fields(), recipe.KeyOutputDir, typed)

			for _, part := range partsOpened(file) {
				seen[part] = true
			}
			path := recipeFileAt(t, name, src)
			openRecipe(t, host, body, path)
			if said := text.RecipeOpened(name, len(file.Targets)); !strings.Contains(textIn(body), said) {
				t.Fatalf("the screen does not say %q. It says: %s", said, textIn(body))
			}
			copied, err := recipe.Decompose(recipeCopiedFrom(t, host, body, screen.Settled), name)
			if err != nil {
				t.Fatalf("the recipe copied from the screen does not read: %v", err)
			}

			want := typed
			switch {
			case file.OutDir == "":
				none++
			case filepath.IsAbs(file.OutDir):
				want = file.OutDir
			default:
				relative++
				want = filepath.Join(filepath.Dir(path), file.OutDir)
			}
			if filepath.Clean(copied.OutDir) != filepath.Clean(want) {
				t.Errorf("the files would land in %s, and the recipe says %q from %s", copied.OutDir, file.OutDir, filepath.Dir(path))
			}
			copied.OutDir, file.OutDir = "", ""
			got, wantDoc := asOpened(t, copied, file)
			if !reflect.DeepEqual(got, wantDoc) {
				t.Errorf("the screen holds another recipe than the file.\nfile:   %+v\nscreen: %+v", wantDoc, got)
			}
			last.host, last.screen, last.file = host, screen, file
		})
	}
	if relative == 0 || none == 0 {
		t.Errorf("%d recipes name a folder beside them and %d name none, and the guard has to open both kinds", relative, none)
	}
	for _, part := range partsOpened(everyPart(t)) {
		if !seen[part] {
			t.Errorf("no recipe opened had %s, so the guard never asked whether the screen holds it", part)
		}
	}
	if len(seen) < 10 {
		t.Errorf("the recipes opened had %d parts of a recipe between them: %v", len(seen), seen)
	}

	if last.screen == nil || len(last.file.Targets) == 0 {
		t.Fatal("CANARY: no recipe with a batch was opened, so there is nothing to change")
	}
	at := recipe.TargetAddress(1, recipe.KeyCount)
	setBox(t, last.screen.Fields(), at, boxText(t, last.screen.Fields(), at)+"1")
	copied, err := recipe.Decompose(recipeCopiedFrom(t, last.host, last.screen.Object(), last.screen.Settled), "canary")
	if err != nil {
		t.Fatalf("CANARY: the changed screen does not copy: %v", err)
	}
	copied.OutDir, last.file.OutDir = "", ""
	if got, want := asOpened(t, copied, last.file); reflect.DeepEqual(got, want) {
		t.Error("CANARY: a count changed on the screen compares as the file, so the comparison above cannot see a value that went astray")
	}
}

// TestARecipeThatIsNotOpenedLeavesTheScreenAsItWas opens four files the
// screen cannot take - one the reader refuses, one that is a recipe this
// screen has no place for, one that breaks a batch two ways and one with
// more batches than the screen holds - over a form with something typed in
// it. Each is said, under the name of the file, and the form is the one that
// was there: the same batches, and the same recipe copied out of it.
func TestARecipeThatIsNotOpenedLeavesTheScreenAsItWas(t *testing.T) {
	head := "version: 1\ntargets:\n"
	one := func(id, more string) string {
		return "  - id: " + id + "\n    format: txt\n    size: 1kb\n" + more
	}
	var many strings.Builder
	many.WriteString(head)
	for i := range window.MostBatchesOpened + 1 {
		many.WriteString(one(fmt.Sprintf("batch_%d", i), ""))
	}
	cases := []struct {
		name, src, says string
	}{
		{"broken.yaml", "targets: [", ""},
		{"own-label.yaml", head + one("labelled", "    label: true\n"), ""},
		{"two-ways.yaml", head + one("twice", "    damage:\n      - truncate\n      - zero-head\n"),
			text.RecipeDamagedSeveralWays("twice", 2)},
		{"too-many.yaml", many.String(),
			text.RecipeTooManyBatches(window.MostBatchesOpened+1, window.MostBatchesOpened)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := preset.ReadRecipe([]byte(c.src), c.name); (err == nil) != (c.name != "broken.yaml") {
				t.Fatalf("the reader answers %v, so this case is not the file it says it is", err)
			}
			host := newFakeHost(t)
			screen := window.NewRecipe(host)
			body := screen.Object()
			setBox(t, screen.Fields(), recipe.KeyOutputDir, t.TempDir())
			setBox(t, screen.Fields(), recipe.TargetAddress(1, recipe.KeyID), "kept")
			before := recipeCopiedFrom(t, host, body, screen.Settled)

			openRecipe(t, host, body, recipeFileAt(t, c.name, []byte(c.src)))
			said := textIn(body)
			if !strings.Contains(said, text.RecipeNotOpened(c.name)) || !strings.Contains(said, c.says) {
				t.Errorf("the screen does not say %q and %q. It says: %s", text.RecipeNotOpened(c.name), c.says, said)
			}
			if ids := batchIDs(t, screen); !slices.Equal(ids, []string{"kept"}) {
				t.Errorf("the screen holds the batches %q after a file that was not opened", ids)
			}
			if after := recipeCopiedFrom(t, host, body, screen.Settled); string(after) != string(before) {
				t.Errorf("the recipe of the screen changed with a file that was not opened.\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
}

// TestUndoAfterOpeningARecipePutsBackTheFormThatWasThere opens a recipe over
// a form with something typed in every part of it, and asks that Undo puts
// the form back - the same recipe copied out of it, and the same boxes, so
// what was typed and not yet in any recipe comes back with them.
func TestUndoAfterOpeningARecipePutsBackTheFormThatWasThere(t *testing.T) {
	all := recipesToOpen(t)
	var name string
	for _, n := range sortedNames(all) {
		if strings.HasPrefix(n, "preset-") {
			name = n
			break
		}
	}
	if name == "" {
		t.Fatal("no preset to open, and a recipe building on one is what changes the most of the form")
	}
	host := newFakeHost(t)
	screen := window.NewRecipe(host)
	body := screen.Object()
	fields := screen.Fields()
	setBox(t, fields, recipe.KeyOutputDir, t.TempDir())
	setBox(t, fields, recipe.KeySeed, "77")
	setBox(t, fields, recipe.KeyOutputManifest, "before.json")
	setBox(t, fields, recipe.TargetAddress(1, recipe.KeyID), "kept")
	box := entryIn(t, fields, recipe.TargetAddress(1, recipe.KeyID))
	before := recipeCopiedFrom(t, host, body, screen.Settled)

	openRecipe(t, host, body, recipeFileAt(t, name, all[name]))
	if slices.Equal(batchIDs(t, screen), []string{"kept"}) || boxText(t, fields, recipe.KeySeed) == "77" {
		t.Fatalf("the recipe did not replace the form, so Undo has nothing to put back. The screen says: %s", textIn(body))
	}
	pressNamed(t, body, text.ButtonUndo())
	if after := recipeCopiedFrom(t, host, body, screen.Settled); string(after) != string(before) {
		t.Errorf("Undo did not put the form back.\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if entryIn(t, screen.Fields(), recipe.TargetAddress(1, recipe.KeyID)) != box {
		t.Error("Undo put back a new box in place of the one that was there, so whatever it held and no recipe carries is gone")
	}
	if buttonNamed(body, text.ButtonUndo()) != nil {
		t.Error("Undo is still offered once it was used")
	}
}

// TestACopiedBatchIsTheBatchItWasCopiedFrom copies every batch of the recipe
// with every part a batch can hold, and asks that each copy goes into the
// recipe of the screen as the batch it came from but for its name: the
// format's settings, the files inside, the damage and its settings, the way
// the size is given and the notes for the manifest included. Read back
// through Copy command, so a part a batch gains later is in the comparison
// without anybody adding it here.
func TestACopiedBatchIsTheBatchItWasCopiedFrom(t *testing.T) {
	src := everyPartRecipe(t)
	file, err := recipe.Decompose(src, "every-part.yaml")
	if err != nil {
		t.Fatal(err)
	}
	n := len(file.Targets)
	host := newFakeHost(t)
	screen := window.NewRecipe(host)
	body := screen.Object()
	openRecipe(t, host, body, recipeFileAt(t, "every-part.yaml", src))
	// From the last, so the batches still to be copied keep their place.
	for k := n; k >= 1; k-- {
		copies := buttonsNamed(body, text.ButtonDuplicateBatch())
		if len(copies) != 2*n-k {
			t.Fatalf("%d Duplicate buttons on a screen of %d batches", len(copies), 2*n-k)
		}
		copies[k-1].OnTapped()
	}
	for k := 1; k <= n; k++ {
		setBox(t, screen.Fields(), recipe.TargetAddress(2*k, recipe.KeyID), file.Targets[k-1].ID+"_copy")
	}
	copied, err := recipe.Decompose(recipeCopiedFrom(t, host, body, screen.Settled), "copied")
	if err != nil {
		t.Fatalf("the screen with the copies does not copy: %v", err)
	}
	if len(copied.Targets) != 2*n {
		t.Fatalf("%d batches in the recipe of the screen, where %d were copied", len(copied.Targets), n)
	}
	for k := 0; k < n; k++ {
		original, copy := copied.Targets[2*k], copied.Targets[2*k+1]
		if copy.ID != original.ID+"_copy" {
			t.Fatalf("batch %d is %q, where the copy of %q was named", 2*k+2, copy.ID, original.ID)
		}
		copy.ID = original.ID
		if !reflect.DeepEqual(original, copy) {
			t.Errorf("the copy of %s differs from it.\nbatch: %+v\ncopy:  %+v", original.ID, original, copy)
		}
	}
}

// TestARefusalAboutADamageSettingMarksTheBoxOfThatBatch chooses a damage on
// the second of two batches with a setting out of its range, and asks that
// the refusal outlines that setting of that batch - the damage is set inside
// a fold of its own, under addresses the reader writes differently from the
// other settings of a batch.
func TestARefusalAboutADamageSettingMarksTheBoxOfThatBatch(t *testing.T) {
	d, err := damage.Get(damage.Truncate)
	if err != nil {
		t.Fatal(err)
	}
	var most int64
	for _, p := range d.Parameters {
		if p.Name == damage.SettingMissing {
			most = p.Max
		}
	}
	if most == 0 {
		t.Fatalf("%s declares no upper end of %s, so no value of it is out of range", damage.Truncate, damage.SettingMissing)
	}
	host := newFakeHost(t)
	screen := window.NewRecipe(host)
	body := screen.Object()
	pressNamed(t, body, text.ButtonAddBatch())
	fields := screen.Fields()
	setBox(t, fields, recipe.KeyOutputDir, t.TempDir())
	for i := 1; i <= 2; i++ {
		setBox(t, fields, recipe.TargetAddress(i, recipe.KeyID), fmt.Sprintf("batch_%d", i))
		setBox(t, fields, recipe.TargetAddress(i, recipe.KeySize), "10kb")
	}
	menu := chooserIn(t, fields, recipe.TargetAddress(2, recipe.KeyDamage))
	if menu.SetSelected(damage.Truncate); menu.Selected != damage.Truncate {
		t.Fatalf("the damage menu of the second batch does not offer %s", damage.Truncate)
	}
	setting := "damage[1]." + damage.SettingMissing
	setBox(t, screen.Fields(), recipe.TargetAddress(2, setting), fmt.Sprint(most+1))
	pressNamed(t, body, text.ButtonPreview())
	join(host)
	if saying := saidBy(t, screen.Fields(), recipe.TargetAddress(2, setting)); saying == "" {
		t.Errorf("nothing is marked at the damage setting of the second batch.\n%s", allSaid(screen.Fields()))
	}
	if saying := saidBy(t, screen.Fields(), recipe.TargetAddress(1, recipe.KeyID)); saying != "" {
		t.Errorf("the first batch is marked, and its damage was never chosen: %s", saying)
	}
}
