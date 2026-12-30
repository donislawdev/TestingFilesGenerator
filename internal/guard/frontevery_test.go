package guard

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The form that changes all the formats of a set at once.

// inEvery is the address of a box of that form.
func inEvery(key string) string { return "every." + key }

// ofFormats is a set with a part of each of these formats, and the form of all of them.
func ofFormats(ids ...string) (*state.Set, *state.Every) {
	set := state.NewSet("out")
	for _, id := range ids {
		set.Add(id)
	}
	return set, state.EveryPart(set)
}

// TestABoxOfAllFormatsSaysWhereTheyDiffer gives parts equal and different values and reads
// the box that stands for them. It must not show the value of one as if all had it.
func TestABoxOfAllFormatsSaysWhereTheyDiffer(t *testing.T) {
	first, second := core.TargetAddress(1, recipe.KeySize), core.TargetAddress(2, recipe.KeySize)
	for name, row := range map[string]struct {
		do              func(set *state.Set)
		key             string
		value, or, says string
	}{
		"nobody changed anything":        {func(*state.Set) {}, recipe.KeySize, "1 MB", "", "1 048 576 B"},
		"one size written in two ways":   {func(s *state.Set) { s.Put(first, "2 MB"); s.Put(second, "2mb") }, recipe.KeySize, "2 MB", "", "2 097 152 B"},
		"two sizes":                      {func(s *state.Set) { s.Put(first, "2 MB") }, recipe.KeySize, "", words.Different, words.DifferentWhere},
		"an empty number, which is one":  {func(s *state.Set) { s.Put(core.TargetAddress(1, recipe.KeyCount), "") }, recipe.KeyCount, "", "1", ""},
		"two numbers":                    {func(s *state.Set) { s.Put(core.TargetAddress(1, recipe.KeyCount), "7") }, recipe.KeyCount, "", words.Different, words.DifferentWhere},
		"a purpose that one of them has": {func(s *state.Set) { s.Put(core.TargetAddress(2, recipe.KeyPurpose), "smoke") }, recipe.KeyPurpose, "", words.DifferentEach, ""},
	} {
		set, every := ofFormats("pdf", "docx")
		row.do(set)
		box := fieldAt(every.Form(state.Wrong{}), inEvery(row.key))
		if box.Value != row.value || box.Empty != row.or || box.Beside != row.says {
			t.Errorf("%s: the box holds %q, says %q while it is empty and %q beside it", name, box.Value, box.Empty, box.Beside)
		}
	}

	// A choice has nothing to be left empty with, so it says that they differ as one of its
	// values. Picking that one again changes nothing.
	set, every := ofFormats("pdf", "docx")
	set.Put(core.TargetAddress(1, core.KeyDamage), "truncate")
	broken := fieldAt(every.Form(state.Wrong{}), inEvery(core.KeyDamage))
	if len(broken.Options) == 0 || broken.Options[0] != (page.Option{Value: broken.Value, Label: words.DifferentEach}) {
		t.Fatalf("one of the two is damaged, and the choice is %+v", broken)
	}
	set.Put(broken.At, broken.Value)
	if every.Changed() == false || set.Value(core.TargetAddress(1, core.KeyDamage)) != "truncate" || set.Value(core.TargetAddress(2, core.KeyDamage)) != "" {
		t.Error("picking what says that they differ changed them")
	}

	// Sizes given in different ways: there is no one box for a size, and none of the ways is on.
	set, every = ofFormats("pdf", "docx")
	if every.SizeBox() != inEvery(recipe.KeySize) {
		t.Fatalf("two exact sizes are given in %q", every.SizeBox())
	}
	set.Put(core.TargetAddress(2, state.KeyWay), state.WayLimit)
	way := fieldAt(every.Form(state.Wrong{}), inEvery(state.KeyWay))
	if every.SizeBox() != "" || way.Beside != words.DifferentEach || slices.ContainsFunc(way.Options, func(o page.Option) bool { return o.Value == way.Value }) {
		t.Errorf("one is an exact size and one is around a limit, and the ways are %+v", way)
	}
}

// TestOneSmallestSizeIsRightForAllFormats asks for a size that is too small for each of
// them. The button under the common box has to offer one that all of them can be made in.
func TestOneSmallestSizeIsRightForAllFormats(t *testing.T) {
	set, every := ofFormats("txt", "pdf", "docx", "xlsx")
	size := inEvery(recipe.KeySize)
	set.Put(size, "200")
	_, wrong := looked(t, set)
	box := fieldAt(every.Form(wrong), size)
	if box.Problem == "" || len(box.Fixes) == 0 {
		t.Fatalf("200 bytes are too few for a PDF, and the box says %+v", box)
	}
	// The canary: the others need less, so their button would leave one that is wrong.
	needed := map[string]bool{}
	for i := range set.Parts {
		for _, fix := range fieldAt(set.Form(i, wrong), core.TargetAddress(i+1, recipe.KeySize)).Fixes {
			needed[fix.Value] = true
		}
	}
	if len(needed) < 2 {
		t.Fatalf("all of them need %v, so any button would be right", needed)
	}
	set.Put(size, box.Fixes[0].Value)
	if _, wrong := looked(t, set); wrong.Any() {
		t.Errorf("%q was pressed, and there is still something wrong: %s", box.Fixes[0].Label, everythingWrong(set, wrong))
	}
}

// TestEveryRefusedPartIsToldOfAtOnce gives every format a size of one byte. The engine ends
// at the first part it refuses, and a person has to see all of them. They wait a second for
// that and no longer, so a slow computer tells of fewer: here the clock stands still.
func TestEveryRefusedPartIsToldOfAtOnce(t *testing.T) { synctest.Test(t, everyRefusedPart) }

func everyRefusedPart(t *testing.T) {
	set, every := ofFormats(format.IDs()...)
	set.Put(inEvery(recipe.KeySize), "1")
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatal(err)
	}
	// The canary: what the engine says is one of them.
	_, first := engine.PlanContext(t.Context(), settled.Copies(), settled.Options)
	if alone := set.Place(first); len(alone.Parts) != 1 {
		t.Fatalf("the engine told of the parts %v itself", alone.Parts)
	}
	_, wrong := looked(t, set)
	for i, p := range set.Parts {
		alone := state.NewSet("out")
		alone.Add(p.Format)
		alone.Put(core.TargetAddress(1, recipe.KeySize), "1")
		if _, own := looked(t, alone); own.Any() != slices.Contains(wrong.Parts, i) {
			t.Errorf("%s refuses one byte: %v, and among all of them it is said to: %v", p.ID, own.Any(), !own.Any())
		}
	}

	// A refusal about something else does not hide the ones after it.
	set, _ = ofFormats("pdf", "zip", "docx")
	set.Put(core.TargetAddress(1, recipe.KeyCount), "none")
	if _, wrong := looked(t, set); len(wrong.Parts) != 1 {
		t.Fatalf("a number of files that is none is refused in %v", wrong.Parts)
	}
	set.Put(core.TargetAddress(1, recipe.KeyCount), "1")
	set.Put(core.TargetAddress(1, recipe.KeyName), "a/b")
	set.Put(core.TargetAddress(3, recipe.KeySize), "1")
	if _, wrong := looked(t, set); !slices.Equal(wrong.Parts, []int{0, 2}) || every == nil {
		t.Errorf("the first and the last one are wrong, and these are marked: %v (%s)", wrong.Parts, everythingWrong(set, wrong))
	}
}

// TestNoSwitchStandsForManyFormats builds the form for each format beside a PDF, and for
// each damage. A switch is on or off and cannot say that the parts differ, so a setting that
// comes to this form as one needs another control first.
func TestNoSwitchStandsForManyFormats(t *testing.T) {
	switches := func(fields []page.Field) (out []string) {
		for _, f := range fields {
			if !slices.Contains([]page.Kind{page.Text, page.Number, page.Choice, page.Few, page.Several}, f.Kind) {
				out = append(out, f.At)
			}
		}
		return out
	}
	asked := 0
	for _, d := range format.All() {
		set, every := ofFormats("pdf", d.ID, d.ID)
		for _, way := range []string{state.WayExact, state.WayRange, state.WayLimit} {
			set.Put(inEvery(state.KeyWay), way)
			fields := shown(every.Form(state.Wrong{}))
			asked += len(fields)
			if found := switches(fields); len(found) > 0 {
				t.Errorf("PDF and %s, %s: %v", d.ID, way, found)
			}
		}
	}
	for _, d := range damage.All() {
		set, every := ofFormats("pdf", "pdf")
		set.Put(inEvery(core.KeyDamage), d.ID)
		fields := shown(every.Form(state.Wrong{}))
		asked += len(fields)
		if found := switches(fields); len(found) > 0 {
			t.Errorf("two PDF files with the damage %s: %v", d.ID, found)
		}
	}
	if asked < 1000 {
		t.Fatalf("only %d boxes were looked at", asked)
	}
	if found := switches([]page.Field{{At: "a planted one", Kind: page.Switch}}); len(found) != 1 {
		t.Fatal("a switch was planted and is not found")
	}
}

// FuzzAllFormatsAtOnce builds any set twice. One is changed in the form of all its formats
// and the other one part after part, and they have to stay the same set. Then Undo has to
// bring back what was there when the form was opened.
func FuzzAllFormatsAtOnce(f *testing.F) {
	f.Add([]byte{0, 1, 0, 0, 2, 0, 0, 9, 0}, []byte{1, 0, 2, 1}, "5 MB", "3")
	f.Add([]byte{0, 1, 0, 1, 0, 0, 4, 0, 9}, []byte{0, 5, 1, 2, 4, 1, 5, 3}, "smallest", "")
	f.Add([]byte{0, 45, 0, 5, 0, 0, 0, 3, 0}, []byte{1, 1, 5, 2, 2, 0}, "1kb", "different in each")
	f.Add([]byte{0, 7, 0, 0, 7, 0}, []byte{200, 0, 3, 1}, "pdf", "pdf-2 pdf")
	f.Add([]byte{0, 1, 0, 0, 1, 0, 0, 1, 0}, []byte{0, 1, 1, 1}, "5 MB", "3")
	f.Fuzz(func(t *testing.T, moves, presses []byte, one, two string) {
		formats := format.All()
		set, twin := state.NewSet("out"), state.NewSet("out")
		for len(moves) >= 3 && len(set.Parts) < 5 {
			m := step{moves[0], int(moves[1]), moves[2], one, two}
			move(t, set, formats, m)
			move(t, twin, formats, m)
			moves = moves[3:]
		}
		every := state.EveryPart(set)
		if len(set.Parts) == 0 {
			if len(shown(every.Form(state.Wrong{}))) != 0 || every.Changed() {
				t.Fatal("a set of nothing has settings")
			}
			return
		}
		opened := set.Document()
		on := make([]string, len(set.Parts))
		for i, p := range set.Parts {
			on[i] = p.ID
		}
		for presses = presses[:min(len(presses), 24)]; len(presses) >= 2; presses = presses[2:] {
			fields := shown(every.Form(state.Wrong{}))
			field, value := fields[int(presses[0])%len(fields)], []string{one, two}[presses[1]%2]
			switch {
			case field.Kind == page.Several:
				on = idsOf(set, on, presses[1])
				value = placesOf(set, on)
			case len(field.Options) > 0:
				value = field.Options[int(presses[1])%len(field.Options)].Value
			}
			set.Put(field.At, value)
			if field.Kind == page.Several {
				if now := fieldAt(every.Form(state.Wrong{}), field.At).Value; now != value {
					t.Fatalf("the parts %q were chosen, and the form is about %q", value, now)
				}
			}
			if field.Kind != page.Several && value != "different in each" {
				for i, p := range twin.Parts {
					if slices.Contains(on, p.ID) {
						twin.Put(core.TargetAddress(i+1, strings.TrimPrefix(field.At, "every.")), value)
					}
				}
			}
			if !reflect.DeepEqual(set.Document(), twin.Document()) {
				t.Fatalf("%q was put into %s of %v:\n%+v\none after another it is\n%+v", value, field.At, on, set.Document(), twin.Document())
			}
			standsForAll(t, set, on, every.Form(state.Wrong{}))
		}
		every.Undo()
		if every.Changed() || !reflect.DeepEqual(set.Document(), opened) {
			t.Fatalf("after Undo there is\n%+v\nand there was\n%+v", set.Document(), opened)
		}
	})
}

// placesOf is where parts stand in a set, as the form of all formats has it.
func placesOf(set *state.Set, ids []string) string {
	var places []string
	for i, p := range set.Parts {
		if slices.Contains(ids, p.ID) {
			places = append(places, itoa(i))
		}
	}
	return strings.Join(places, " ")
}

// idsOf is the parts of a set that a press leaves on, or the ones that were on before when
// it would leave none.
func idsOf(set *state.Set, before []string, press byte) (on []string) {
	for i, p := range set.Parts {
		if press&(1<<i) != 0 {
			on = append(on, p.ID)
		}
	}
	if len(on) == 0 {
		return before
	}
	return on
}

// standsForAll holds each box of the form against the boxes of the parts it stands for.
func standsForAll(t *testing.T, set *state.Set, on []string, cards []page.Card) {
	t.Helper()
	there := map[string]bool{}
	for _, box := range shown(cards) {
		if there[box.At] {
			t.Fatalf("two boxes have the address %s", box.At)
		}
		there[box.At] = true
		key := strings.TrimPrefix(box.At, "every.")
		if key == recipe.KeyName {
			t.Fatal("one name for the files of several parts cannot be made")
		}
		if box.Kind == page.Several {
			continue
		}
		if box.Kind == page.Choice && !slices.ContainsFunc(box.Options, func(o page.Option) bool { return o.Value == box.Value }) {
			t.Fatalf("%s holds %q, which is none of %+v", box.At, box.Value, box.Options)
		}
		for i, p := range set.Parts {
			if !slices.Contains(on, p.ID) {
				continue
			}
			own := fieldAt(set.Form(i, state.Wrong{}), core.TargetAddress(i+1, key))
			if own.At == "" {
				t.Fatalf("%s stands for a box that %s has not", box.At, p.ID)
			}
			// An empty box holds what it says while it is empty, and 1 MB is 1mb.
			holds := own.Value
			if holds == "" && own.Kind == page.Number {
				holds = own.Empty
			}
			one := box.Value == holds || sizeIn(box.Value) >= 0 && sizeIn(box.Value) == sizeIn(holds)
			if box.Value != "" && box.Value != "different in each" && !one {
				t.Fatalf("%s holds %q, and %s %q", box.At, box.Value, p.ID, holds)
			}
		}
	}
}

// sizeIn is a size in bytes, or -1 for what is none.
func sizeIn(text string) int64 {
	n, err := core.ParseSize(text)
	if err != nil {
		return -1
	}
	return n
}

// TestTheIdOfAPartMayBeAnything opens a recipe whose ids are no names a file can have. Each has
// a name for its files, so the recipe is a right one. What is wrong with one part is told of that
// part alone, and once, and every part can be left out of a change and taken in again.
func TestTheIdOfAPartMayBeAnything(t *testing.T) {
	ids := []string{"docs/invoices", "my invoices", "a: {b}", strings.Repeat("long", 100), "last one"}
	src := "version: 1\ntargets:\n"
	for i, id := range ids {
		src += "  - {id: '" + id + "', format: pdf, size: 9 KB, name: 'n" + itoa(i) + "_{index:04}.pdf'}\n"
	}
	doc, err := preset.OpenRecipe([]byte(src), "ids.yaml")
	if err != nil {
		t.Fatal(err)
	}
	set, err := state.OpenSet(doc)
	if err != nil {
		t.Fatal(err)
	}
	set.Put(recipe.KeyOutputDir, t.TempDir())
	if _, wrong := looked(t, set); wrong.Any() {
		t.Fatalf("the recipe is a right one, and the window says: %s", everythingWrong(set, wrong))
	}
	last := len(ids) - 1
	set.Put(core.TargetAddress(last+1, recipe.KeySize), "1")
	began := time.Now()
	_, wrong := looked(t, set)
	if !slices.Equal(wrong.Parts, []int{last}) || len(wrong.Loose) > 0 {
		t.Errorf("the last part is too small, and wrong are %v: %s", wrong.Parts, everythingWrong(set, wrong))
	}
	if took := time.Since(began); took > 900*time.Millisecond {
		t.Errorf("one wrong part was looked at for %v", took)
	}

	every := state.EveryPart(set)
	which := func() page.Field { return fieldAt(every.Form(state.Wrong{}), state.EveryParts) }
	all := strings.Fields(which().Value)
	if len(all) != len(ids) || len(which().Options) != len(ids) {
		t.Fatalf("the form is about %q, of %+v", which().Value, which().Options)
	}
	for i, id := range ids {
		if said := which().Options[i].Label; !strings.HasPrefix(id, strings.TrimSuffix(said, "...")) || len(said) > 100 {
			t.Errorf("the part %q is called %q", id, said)
		}
		set.Put(state.EveryParts, strings.Join(slices.Delete(slices.Clone(all), i, i+1), " "))
		set.Put(inEvery(recipe.KeyCount), itoa(i+3))
		for j := range ids {
			if changed := set.Value(core.TargetAddress(j+1, recipe.KeyCount)) == itoa(i+3); changed == (i == j) {
				t.Errorf("%q was left out, and %q was changed: %v", id, ids[j], changed)
			}
		}
		set.Put(state.EveryParts, strings.Join(all, " "))
	}
}

// TestAPartIsCalledByTheNameItWasGiven opens parts whose ids are the ones a new part gets, and
// others that only look like those. The first are called by their files, and the others by the
// name somebody gave them, or two of them would look the same in the list.
func TestAPartIsCalledByTheNameItWasGiven(t *testing.T) {
	for id, given := range map[string]bool{
		"pdf": false, "pdf-2": false, "pdf-10": false,
		"pdf-007": true, "pdf-02": true, "pdf-+3": true, "pdf--1": true, "pdf-0": true, "pdf-1": true, "pdf-": true, "pdf-x": true, "txt": true,
	} {
		set, err := state.OpenSet(recipe.Document{Targets: []recipe.TargetDraft{{ID: id, Format: "pdf", Count: "1", Size: "9 KB"}}})
		if err != nil {
			t.Fatalf("%q: %v", id, err)
		}
		if title := set.Title(0); (title == id) != given {
			t.Errorf("the part %q is called %q", id, title)
		}
	}
}
