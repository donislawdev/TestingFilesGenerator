package guard

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// onScreen is a recipe in the boxes of the screen it belongs to, and what they say it is.
func onScreen(doc recipe.Document) (recipe.Document, []page.Field, error) {
	if state.ReadymadeAlone(doc) {
		r, err := state.OpenReadymade(doc)
		if err != nil {
			return recipe.Document{}, nil, err
		}
		return r.Document(), page.Fields(r.Form(state.Wrong{})), nil
	}
	s, err := state.OpenSet(doc)
	if err != nil {
		return recipe.Document{}, nil, err
	}
	fields := page.Fields(append(s.Whole(state.Wrong{}), state.FormOfBase(s, state.Wrong{})...))
	for i := range s.Parts {
		fields = append(fields, page.Fields(s.Form(i, state.Wrong{}))...)
	}
	return s.Document(), fields, nil
}

// comesBackAs reads a recipe once as it is and once from the boxes it was put into, and says
// how the two differ, or nothing.
func comesBackAs(src []byte, change func(*recipe.Document)) (string, error) {
	want, err := preset.ReadRecipe(src, "opened.yaml")
	if err != nil {
		return "", err
	}
	doc, err := preset.OpenRecipe(src, "opened.yaml")
	if err != nil {
		return "", err
	}
	change(&doc)
	held, _, err := onScreen(doc)
	if err != nil {
		return "", err
	}
	composed, err := recipe.Compose(held)
	if err != nil {
		return "", err
	}
	got, err := preset.ReadRecipe(composed, "opened.yaml")
	if err != nil {
		return fmt.Sprintf("the boxes make a recipe that is refused: %v\n%s", err, composed), nil
	}
	return sameReading(withoutWords(want), withoutWords(got)), nil
}

// withoutWords forgets how a size was written, which is for a person: 1kb - 4kb is 1kb-4kb.
// No settings are the same as an empty list of them.
func withoutWords(read *preset.Read) *preset.Read {
	out, rec := *read, *read.Recipe
	rec.Targets = slices.Clone(rec.Targets)
	for i := range rec.Targets {
		rec.Targets[i].Size = ""
		if len(rec.Targets[i].Properties) == 0 {
			rec.Targets[i].Properties = nil
		}
	}
	out.Recipe = &rec
	return &out
}

// TestEveryReadyRecipeOpensInTheWindow puts every recipe of the gallery, every preset as it is
// written out and a recipe with a bit of everything into the boxes of a screen, and reads the
// boxes back: they make the same files.
//
// The canary drops the damage of each recipe that has one before it is opened. The files are
// others then, and the comparison has to see it.
func TestEveryReadyRecipeOpensInTheWindow(t *testing.T) {
	all := recipesToOpen(t)
	seen := 0
	for _, name := range sortedNames(all) {
		differs, err := comesBackAs(all[name], func(*recipe.Document) { /* as it is */ })
		if err != nil || differs != "" {
			t.Errorf("%s comes back another one: %s (%v)", name, differs, err)
			continue
		}
		damaged := false
		differs, err = comesBackAs(all[name], func(doc *recipe.Document) {
			for i := range doc.Targets {
				damaged = damaged || len(doc.Targets[i].Damage) > 0
				doc.Targets[i].Damage = nil
			}
		})
		if damaged {
			seen++
			if err == nil && differs == "" {
				t.Errorf("CANARY: %s without its damage passes for the same files", name)
			}
		}
	}
	if seen == 0 {
		t.Error("CANARY: no recipe has damaged files, so nothing was dropped")
	}
}

// TestWhatNoBoxHoldsIsNamed opens recipes the command line takes and the window has no place
// for. Each is refused with the line that is in the way, and never opened without it.
func TestWhatNoBoxHoldsIsNamed(t *testing.T) {
	head := "version: 1\ntargets:\n"
	many := func(n int, one string) string {
		var out strings.Builder
		out.WriteString(head)
		for i := range n {
			fmt.Fprintf(&out, one, i)
		}
		return out.String()
	}
	for name, c := range map[string]struct {
		recipe string
		says   []string
	}{
		"two damages": {head + "  - {id: twice, format: txt, size: 9kb, damage: [{type: truncate, missing: 20}, zero-head]}\n",
			[]string{"twice", "more than one kind of damage"}},
		"an archive that holds nothing": {head + "  - {id: hollow, format: zip, size: 9kb, contains: []}\n", []string{"contains", "[]", "hollow"}},
		"too many parts":                {many(state.MostParts+1, "  - {id: t%d, format: txt, size: 9}\n"), []string{"101", "100"}},
		"too many rows inside":          {many(state.MostInside/50+1, "  - {id: t%d, format: zip, contains: ["+strings.Repeat("{format: txt, count: 1, size: 9},", 50)+"]}\n"), []string{"250", "200"}},
		"a file for each part":          {many(state.MostParts, "  - {id: t%d, format: txt, size: 9}\n"), nil},
	} {
		doc, err := preset.OpenRecipe([]byte(c.recipe), "odd.yaml")
		if err != nil {
			t.Errorf("%s: the reader refuses it, so nothing is asked here: %v", name, err)
			continue
		}
		_, _, err = onScreen(doc)
		var refused *state.NotShownError
		if c.says == nil {
			if err != nil {
				t.Errorf("CANARY: %s is as much as the window takes, and it says %v", name, err)
			}
			continue
		}
		if !errors.As(err, &refused) {
			t.Errorf("%s was opened, and the window shows other files (%v)", name, err)
			continue
		}
		for _, word := range c.says {
			if !strings.Contains(err.Error(), word) {
				t.Errorf("%s: %q is not named in: %v", name, word, err)
			}
		}
	}
}

// TestANameFromARecipeIsKept opens names a box would have put right, had somebody typed them.
// They stay as they were written until somebody types into the box.
func TestANameFromARecipeIsKept(t *testing.T) {
	for _, name := range []string{"README", " x.txt", "report {index:04}.txt", "v1.2", "a.", ".env", "{index:04}", "{index:04}.pdf"} {
		s, err := state.OpenSet(recipe.Document{Targets: []recipe.TargetDraft{{ID: "txt", Format: "txt", Size: "9", Name: name}}})
		if err != nil {
			t.Errorf("%q: %v", name, err)
			continue
		}
		if got := s.Document().Targets[0].Name; got != name {
			t.Errorf("the recipe says %q, and the window %q", name, got)
		}
		at := "targets[1]." + recipe.KeyName
		s.Put(at, "README")
		if got := s.Document().Targets[0].Name; got != "README.txt" {
			t.Errorf("README typed over %q gives %q, and a name that is typed gets the ending of its format", name, got)
		}
	}
	// A copy starts with names of its own, and another format keeps a whole name whole.
	s, err := state.OpenSet(recipe.Document{Targets: []recipe.TargetDraft{{ID: "txt", Format: "txt", Size: "9", Name: "README"}}})
	if err != nil {
		t.Fatal(err)
	}
	if at := s.Copy(0); s.Document().Targets[at].Name != "" {
		t.Errorf("the copy is called %q as well", s.Document().Targets[at].Name)
	}
	s.Change(0, "pdf")
	if got := s.Document().Targets[0].Name; got != "README" {
		t.Errorf("README made into a PDF is called %q", got)
	}
}

// TestAPresetCanBeChangedFileByFile writes the files of every preset out as parts of a set,
// also of those a ready recipe builds on. The run stays the same one, file by file, except
// that the manifest no longer says which preset it was.
func TestAPresetCanBeChangedFileByFile(t *testing.T) {
	sources := map[string][]byte{}
	for name, src := range recipesToOpen(t) {
		if doc, err := preset.OpenRecipe(src, name); err == nil && doc.Extends != "" {
			sources[name] = src
		}
	}
	if len(sources) == 0 {
		t.Error("no recipe of the gallery builds on a preset, so no files stand beside one here")
	}
	for _, id := range preset.IDs() {
		sources[id] = []byte("version: 1\nextends: preset:" + id + "\n")
	}
	for _, name := range sortedNames(sources) {
		doc, err := preset.OpenRecipe(sources[name], name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		s, err := state.OneByOne(doc)
		if err != nil {
			t.Errorf("%s cannot be shown file by file: %v", name, err)
			continue
		}
		before, errBefore := state.OpenSet(doc)
		if errBefore != nil {
			t.Errorf("%s cannot be built on: %v", name, errBefore)
			continue
		}
		one, errOne := before.Settle(state.Maker{})
		other, errOther := s.Settle(state.Maker{})
		if errOne != nil || errOther != nil {
			t.Errorf("%s: %v, and file by file: %v", name, errOne, errOther)
			continue
		}
		if len(one.Targets) != len(s.Parts) || !reflect.DeepEqual(one.Targets, other.Targets) {
			t.Errorf("%s makes other files once it is taken apart", name)
		}
		if one.Options.Preset == nil || other.Options.Preset != nil {
			t.Errorf("%s: the manifest names the preset %+v, and %+v once it is taken apart", name, one.Options.Preset, other.Options.Preset)
		}
		s.Put("targets[1]."+recipe.KeyPurpose, "another one")
		if changed, err := s.Settle(state.Maker{}); err != nil || reflect.DeepEqual(one.Targets, changed.Targets) {
			t.Errorf("CANARY: %s with another purpose passes for the same files (%v)", name, err)
		}
	}
}

// TestARefusalBesideAPresetComesToItsBox makes three mistakes in a set that is built on a
// preset, one at a time: in the setting of the preset, in a file beside it that no reader
// can judge, and in one it can. The engine counts the files of the preset as well, and a
// box of the set is found without them.
func TestARefusalBesideAPresetComesToItsBox(t *testing.T) {
	for _, c := range []struct{ at, value string }{
		{"with.limit", "5xb"},
		{"with.limit", "2kb"},
		{"targets[2]." + recipe.KeySize, "1"},
		{"targets[2]." + recipe.KeySize, "5xb"},
	} {
		r := state.NewReadymade(t.TempDir())
		r.Choose("size-boundaries")
		s := state.BuildOn(r)
		s.Add("txt")
		s.Add("pdf")
		if w := placed(t, s); w.Any() {
			t.Fatalf("CANARY: a set without a mistake has one: %s", w.Says())
		}
		s.Put(c.at, c.value)
		w := placed(t, s)
		if !w.At(c.at) || w.First() != c.at || len(w.Loose) > 0 {
			t.Errorf("%s is %s, and what is wrong is said at %q: %s", c.at, c.value, w.First(), w.Says())
		}
		if own := strings.HasPrefix(c.at, "with."); w.InBase() != own || w.InWhole() || (len(w.Parts) == 0) != own {
			t.Errorf("%s is %s, and the list marks the preset: %v, the whole set: %v, the parts: %v", c.at, c.value, w.InBase(), w.InWhole(), w.Parts)
		}
	}
}

// placed is what is wrong with a set, as a screen finds it out.
func placed(t *testing.T, s *state.Set) state.Wrong {
	t.Helper()
	work, slow := state.Of(s).Settling(state.Maker{})
	if !slow {
		t.Error("a set on a preset is worked out while the window waits")
	}
	set, err := work()
	if err == nil {
		_, err = set.Look(t.Context())
	}
	return s.Place(err)
}

// FuzzARecipeOpensWholeOrNotAtAll takes every recipe the reader takes. In the boxes it makes
// the same files, or it is refused by name, and every list shows a value it has.
func FuzzARecipeOpensWholeOrNotAtAll(f *testing.F) {
	all := recipesToOpen(f)
	for _, name := range slices.Sorted(maps.Keys(all)) {
		if len(all[name]) < 4096 {
			f.Add(all[name])
		}
	}
	for _, one := range []string{
		"{id: a, format: txt, size: 1kb, name: 'x\ty'}", "{id: a, format: txt, size-range: '1kb - 4kb', count: 2}", "{id: a, format: zip, size: 9kb, contains: []}",
		"{id: a, format: txt, size: 1kb, damage: [zero-head, {type: truncate, missing: 1}]}", "{id: a, format: png, size: smallest, properties: {width: 10}}",
		"{id: a, format: pdf, size: 50kb, properties: {pages: }}", "{id: a, format: pdf, size: 50kb, properties: {password: ''}}",
		"{id: a, format: txt, size: 1kb, expected: {outcome: reject, reason: too_large}, count: 01}",
	} {
		f.Add([]byte("version: 1\ntargets:\n  - " + one + "\n"))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		if len(src) > 8192 {
			return
		}
		doc, err := preset.OpenRecipe(src, "opened.yaml")
		if err != nil || len(doc.Targets) > 8 {
			return
		}
		_, fields, err := onScreen(doc)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatalf("refused, and nothing says why:\n%s", src)
			}
			return
		}
		differs, err := comesBackAs(src, func(*recipe.Document) { /* as it is */ })
		if err != nil || differs != "" {
			t.Fatalf("in the window it is another recipe: %s (%v)\n%s", differs, err, src)
		}
		for _, field := range fields {
			if len(field.Options) > 0 && !slices.ContainsFunc(field.Options, func(o page.Option) bool { return o.Value == field.Value }) {
				t.Fatalf("%s holds %q, and its list has no such value:\n%s", field.At, field.Value, src)
			}
		}
	})
}
