package guard

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/fromrecipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// offShelf is what is wrong with shelves that should hold each of these things once.
func offShelf(shelves []catalog.Shelf, all []string) (wrong []string) {
	times := map[string]int{}
	for _, s := range shelves {
		for _, one := range s.Rows {
			times[one.ID]++
			if one.Icon == "" {
				wrong = append(wrong, one.ID+" has no mark")
			}
		}
	}
	for _, id := range all {
		if times[id] != 1 {
			wrong = append(wrong, id+" does not stand there once")
		}
		delete(times, id)
	}
	for id := range times {
		wrong = append(wrong, id+" is none of them")
	}
	return wrong
}

// TestEveryPresetIsOnTheShelfWithAllItsSettings asks for the row of every preset, and for a
// box for everything a command can set in it.
func TestEveryPresetIsOnTheShelfWithAllItsSettings(t *testing.T) {
	ids := preset.IDs()
	if len(ids) < 9 {
		t.Fatalf("only %d presets are registered", len(ids))
	}
	if wrong := offShelf(catalog.Presets(), ids); len(wrong) > 0 {
		t.Error(wrong)
	}
	// The canary: one more preset, one that is gone and one without a mark are noticed.
	planted := []catalog.Shelf{{Title: "x", Rows: []catalog.Shelved{{ID: "a", Icon: "ruler"}, {ID: "gone", Icon: "ruler"}, {ID: "b"}}}}
	if wrong := offShelf(planted, []string{"a", "b", "new"}); len(wrong) != 3 {
		t.Fatalf("three things are wrong with the planted shelf, and there is said %v", wrong)
	}
	set := state.NewReadymade(t.TempDir())
	if work, _ := set.Settling(maker); work != nil {
		t.Error("presets are worked out before anybody comes to them")
	}
	for _, id := range ids {
		p, err := preset.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		set.Choose(id)
		boxes := map[string]page.Field{}
		for _, f := range page.Fields(set.Form(state.Wrong{})) {
			boxes[f.At] = f
		}
		for _, one := range append(p.Globals(), p.Parameters...) {
			box, there := boxes[recipe.KeyWith+"."+one.Name]
			switch {
			case !there:
				t.Errorf("%s has no box for %s", id, one.Name)
			case box.Name == "" || box.Help == "" || strings.Contains(box.Name, "-"):
				t.Errorf("%s: the box for %s is called %q and explained as %q", id, one.Name, box.Name, box.Help)
			case len(box.Options) > 0 && !slices.ContainsFunc(box.Options, func(o page.Option) bool { return o.Value == box.Value }):
				t.Errorf("%s: the box for %s holds %q, which is none of its values", id, one.Name, box.Value)
			case one.Default != "" && box.Value == "" && !strings.EqualFold(strings.ReplaceAll(box.Empty, " ", ""), one.Default):
				t.Errorf("%s: nobody can see that %s is %s by itself: the box says %q", id, one.Name, one.Default, box.Empty)
			}
		}
		if set.RunTitle() == "" || set.Question() == "" || len(set.Finds()) == 0 {
			t.Errorf("%s does not say what it is for", id)
		}
	}
}

// otherSettings is every preset with one setting that is not the one it comes with.
var otherSettings = map[string][2]string{
	"empty-and-minimal": {"formats", "txt,png"}, "filename-handling": {"format", "csv"}, "pdf-intake": {"pages", "2"},
	"picture-sizes": {"groups", "screens"}, "server-limits": {"stack", "php"}, "size-boundaries": {"limit", "3mb"},
	"tabular-import": {"rows", "20"}, "text-encoding": {"sample", "8kb"}, "upload-validation": {"bulk", "3"},
}

// TestAPresetOfTheWindowIsTheOneOfTheCommandLine compares what a screen makes of a preset
// with what the command line makes: the files that are asked for, and what the manifest
// says of the preset, where a value nobody gave has to stay one the program gave.
func TestAPresetOfTheWindowIsTheOneOfTheCommandLine(t *testing.T) {
	set := state.NewReadymade(t.TempDir())
	for _, id := range preset.IDs() {
		one, there := otherSettings[id]
		if !there {
			t.Errorf("no setting of %s is changed here", id)
			continue
		}
		set.Choose(id)
		var alone []engine.Target
		for _, given := range []preset.Args{{}, {one[0]: one[1]}} {
			for name, value := range given {
				set.Put(recipe.KeyWith+"."+name, value)
			}
			expanded, err := preset.Expand(id, given)
			if err != nil {
				t.Fatalf("%s with %v: %v", id, given, err)
			}
			rec, err := recipe.Parse(expanded.Source, id)
			if err != nil {
				t.Fatal(err)
			}
			hash, err := recipe.Hash(expanded.Source)
			if err != nil {
				t.Fatal(err)
			}
			work, slow := set.Settling(maker)
			settled, err := work()
			if err != nil || !slow {
				t.Fatalf("%s with %v on the screen: %v, slow %v", id, given, err, slow)
			}
			if !reflect.DeepEqual(settled.Targets, fromrecipe.Targets(rec)) {
				t.Errorf("%s with %v asks for other files", id, given)
			}
			if reflect.DeepEqual(settled.Targets, alone) {
				t.Errorf("%s asks for the same files with %v and without it, so this compares nothing", id, given)
			}
			alone = settled.Targets
			if !reflect.DeepEqual(settled.Options.Preset, fromrecipe.Preset(expanded)) || settled.Options.RecipeHash != hash {
				t.Errorf("%s with %v is recorded as %+v and not as %+v", id, given, settled.Options.Preset, fromrecipe.Preset(expanded))
			}
			for _, n := range settled.Notes {
				// A slot nobody filled in is a word of the program and not of a person.
				if strings.ContainsAny(n.Says, "{}") {
					t.Errorf("%s says %q", id, n.Says)
				}
			}
			for _, n := range expanded.Spoken() {
				if strings.ContainsAny(n.Said.String(), "{}") {
					t.Errorf("the command line says of %s: %s", id, n.Said)
				}
			}
			if len(settled.Notes) != len(expanded.Spoken()) {
				t.Errorf("%s with %v says %v, and %d things are to be said", id, given, settled.Notes, len(expanded.Spoken()))
			}
		}
	}
}

// TestAPresetMakesTheSameFilesOnBothSurfaces runs one of them both ways.
func TestAPresetMakesTheSameFilesOnBothSurfaces(t *testing.T) {
	window, terminal := t.TempDir(), t.TempDir()
	set := state.NewReadymade(window)
	set.Choose("size-boundaries")
	set.Put("with.limit", "40 KB")
	set.Put("with.spread", "1B,1kb")
	set.Put(recipe.KeySeed, "7")
	work, _ := set.Settling(maker)
	settled, err := work()
	if err != nil {
		t.Fatal(err)
	}
	run, ok := results.Make("one", "here", settled)(t.Context(), func(jobs.Progress) {}).(*results.Run)
	if !ok || run.Err != nil || run.Made == 0 || run.From != "here" {
		t.Fatalf("the run came to %+v", run)
	}
	// The line is the one the window copies, with the other folder.
	c, err := command.OfSet(set.Document(), settled)
	if err != nil {
		t.Fatal(err)
	}
	line := argumentsOf(t, c)
	line[slices.Index(line, commandline.Out)+1] = terminal
	if slices.Contains(line, "--format") {
		t.Errorf("the line gives values nobody changed: %q", line)
	}
	if code, said := tfg(line...); code != 0 {
		t.Fatalf("%q ended with %d: %s", line, code, said)
	}
	made, asked := contentsOf(t, window), contentsOf(t, terminal)
	for _, notes := range []map[string]string{made, asked} {
		// The manifest and what is written for assistants name the program and the time.
		maps.DeleteFunc(notes, func(name, _ string) bool { return filepath.Ext(name) != ".pdf" })
	}
	if len(made) != int(run.Made) || !maps.Equal(made, asked) {
		t.Errorf("the window made %d files and the command %d, or they differ", len(made), len(asked))
	}
	a, b := presetOf(t, window), presetOf(t, terminal)
	if !reflect.DeepEqual(a.Run.Preset, b.Run.Preset) || a.Run.Preset == nil {
		t.Errorf("the manifests say %+v and %+v of the preset", a.Run.Preset, b.Run.Preset)
	}
}

// TestAManifestNamesTheRecipeOfItsCommand gives the manifest of a preset another name, which
// only a recipe can hold. The command then saves one, and the manifest names that file.
func TestAManifestNamesTheRecipeOfItsCommand(t *testing.T) {
	set := state.NewReadymade(t.TempDir())
	set.Choose("size-boundaries")
	for name, saves := range map[string]bool{"": false, "list.json": true} {
		set.Put(recipe.KeyOutputManifest, name)
		work, _ := set.Settling(maker)
		settled, err := work()
		if err != nil {
			t.Fatal(err)
		}
		c, err := command.OfSet(set.Document(), settled)
		if err != nil {
			t.Fatal(err)
		}
		ready, err := command.Write(c)
		if err != nil {
			t.Fatal(err)
		}
		if named := strings.Contains(ready.Text, commandline.RecipeFile(settled.Options.RecipeHash)); named != saves {
			t.Errorf("with a manifest called %q the command names the recipe %s: %v\n%s", name, settled.Options.RecipeHash, named, ready.Text)
		}
	}
}

// presetOf is the manifest of the run in a folder.
func presetOf(t *testing.T, folder string) manifest.Manifest {
	t.Helper()
	var out manifest.Manifest
	raw, err := os.ReadFile(filepath.Join(folder, "manifest.json"))
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// argumentsOf is the words of a command after the program.
func argumentsOf(t *testing.T, c commandline.Command) []string {
	t.Helper()
	ready, err := command.Write(c)
	if err != nil {
		t.Fatal(err)
	}
	line, err := readLine(ready.Text, commandline.ShellFor(runtime.GOOS))
	if err != nil {
		t.Fatalf("the line cannot be read: %v\n%s", err, ready.Text)
	}
	return withoutProgram(line)
}

// FuzzSettingsOfAPreset types anything into a setting of a preset. It is made or it is
// refused: at the box it is about when the setting itself does not take it, and always in
// words that say something. What was typed is what the manifest says was asked for.
func FuzzSettingsOfAPreset(f *testing.F) {
	// The ones that are laid out in no time.
	quick := []string{"size-boundaries", "upload-validation", "server-limits", "tabular-import", "text-encoding", "filename-handling"}
	for i, value := range []string{"", "10mb", "0", "-1", "nginx", "png", "9999999999999999999", "1 KB, 2 KB", "\x00", "{index}", "all", "../..", "\u202ePDF"} {
		f.Add(uint8(i), uint8(i), value)
	}
	f.Fuzz(func(t *testing.T, which, at uint8, value string) {
		id := quick[int(which)%len(quick)]
		p, err := preset.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		all := append(p.Globals(), p.Parameters...)
		one := all[int(at)%len(all)]
		set := state.NewReadymade(t.TempDir())
		set.Choose(id)
		box := recipe.KeyWith + "." + one.Name
		set.Put(box, value)
		work, _ := set.Settling(maker)
		settled, err := work()
		wrong := set.Place(err)
		if wrong.Any() != (err != nil) {
			t.Fatalf("%s with %s %q: %v is placed as %+v", id, one.Name, value, err, wrong)
		}
		if err == nil {
			if got := settled.Options.Preset.Parameters[one.Name]; value != "" && got != value && !sameSize(got, value) {
				t.Fatalf("%s: %q was typed into %s, and the manifest says %q", id, value, one.Name, got)
			}
			return
		}
		if said := wrong.Says(); said == "" || strings.Contains(said, recipe.KeyWith+".") {
			t.Fatalf("%s with %s %q is refused in the words %q", id, one.Name, value, said)
		}
		if refusedAlone(p, one, value) && !wrong.At(box) {
			t.Fatalf("%s: %s does not take %q, and its box is not marked: %v", id, one.Name, value, err)
		}
		if set.Forgive(wrong, box).At(box) {
			t.Fatalf("%s: %s stays wrong while somebody types in it", id, one.Name)
		}
	})
}

// sameSize says that two texts are one size, such as 3mb and 3 MB.
func sameSize(a, b string) bool {
	one, err := core.ParseSize(a)
	other, failed := core.ParseSize(b)
	return err == nil && failed == nil && one == other
}

// refusedAlone says that the declaration of a setting refuses a value.
func refusedAlone(p preset.Preset, one format.Property, value string) bool {
	return slices.Contains(p.ParameterNames(), one.Name) && p.Check(preset.Args{one.Name: value}) != nil
}

// TestATotalIsExactOnceEveryFileIsPlanned looks at a set whose files are as large as what
// is inside them, which no form can add up.
func TestATotalIsExactOnceEveryFileIsPlanned(t *testing.T) {
	set := state.NewReadymade(t.TempDir())
	set.Choose("server-limits")
	work, _ := set.Settling(maker)
	settled, err := work()
	if err != nil {
		t.Fatal(err)
	}
	if state.SumOf(settled.Targets).Counted() {
		t.Fatal("the total of this set is known from the form, so this asks nothing")
	}
	look, err := settled.Look(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	planned, err := engine.PlanContext(t.Context(), settled.Copies(), settled.Options)
	if err != nil {
		t.Fatal(err)
	}
	total := int64(0)
	for _, f := range planned {
		total += f.Plan.Bytes
	}
	if !look.Sum.Counted() || look.Sum.Least != total || look.Sum.Most != total {
		t.Errorf("the total is said to be %+v, and it is %d", look.Sum, total)
	}
}
