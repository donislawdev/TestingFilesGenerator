package guard

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestEveryBoxChangesWhatIsMade puts another value into every box a set can show and
// asks what the engine is handed: other files, or a refusal. A box whose value is lost
// on the way looks filled in and changes nothing, and no other guard would say so.
//
// The canary is a value put at an address no box has, which has to be seen as lost.
func TestEveryBoxChangesWhatIsMade(t *testing.T) {
	asked := map[string]bool{}
	for _, c := range setsWithEveryBox(t) {
		set := c.fresh()
		before := handedOver(t, set)
		if handedOver(t, c.fresh()) != before {
			t.Fatalf("%s: the same set twice is not the same, so any box would seem to change it", c.what)
		}
		boxes := append(shown(set.Form(0, state.Wrong{})), shown(set.Whole(state.Wrong{}))...)
		boxes = append(boxes, page.Field{At: recipe.KeyOutputDir, Kind: page.Text})
		for _, box := range boxes {
			if !changes(c.fresh(), before, box.At, otherValue(box, set.Value(box.At))) {
				t.Errorf("%s: another value in %q (%s) makes the same files", c.what, box.Name, box.At)
			}
			_, key := state.Position(box.At)
			asked[key] = true
		}
		if changes(c.fresh(), before, core.TargetAddress(1, "no-such-box"), "7") {
			t.Fatalf("%s: a value in no box counts as one that arrived, so this cannot tell", c.what)
		}
	}
	for _, key := range []string{
		recipe.KeySeed, recipe.KeyOutputDir, recipe.KeyOutputManifest, recipe.KeyDefaultsLabel, state.KeyEarlier,
		recipe.KeyCount, recipe.KeyName, recipe.KeySize, recipe.KeySizeRange, state.KeyMost, recipe.KeyBoundary,
		recipe.KeyGroup, recipe.KeyPurpose, recipe.KeySendAs, recipe.KeyExpected, recipe.KeyExpectedReason, core.KeyDamage,
	} {
		if !asked[key] {
			t.Errorf("no set of this guard shows a box for %s", key)
		}
	}
}

// aSetToAsk is a set of one part, made anew for each box, and what it is for.
type aSetToAsk struct {
	what  string
	fresh func() *state.Set
}

// setsWithEveryBox is a part of every format, of every damage, and with each choice
// that brings boxes of its own.
func setsWithEveryBox(t *testing.T) (out []aSetToAsk) {
	folder := t.TempDir()
	with := func(what, id string, then func(*state.Set)) {
		out = append(out, aSetToAsk{what, func() *state.Set {
			set := state.NewSet(folder)
			set.Add(id)
			then(set)
			return set
		}})
	}
	put := func(key, value string) func(*state.Set) {
		return func(set *state.Set) { set.Put(core.TargetAddress(1, key), value) }
	}
	for _, d := range format.All() {
		with(d.ID, d.ID, func(*state.Set) {})
	}
	for _, d := range damage.All() {
		with("a part damaged by "+d.ID, "pdf", put(core.KeyDamage, d.ID))
	}
	with("a range of sizes", "txt", put(state.KeyWay, state.WayRange))
	with("sizes around a limit", "txt", put(state.KeyWay, state.WayLimit))
	with("files to be refused", "txt", put(recipe.KeyExpected, manifest.OutcomeReject))
	with("an archive with files in it", "zip", func(set *state.Set) { set.AddInside(state.ContainsAt(0)) })
	return out
}

// otherValue is a value a box does not hold now: another of its choices, or a number
// that is also a text.
func otherValue(box page.Field, held string) string {
	if box.Kind == page.Switch {
		return strconv.FormatBool(held != "true")
	}
	if i := slices.IndexFunc(box.Options, func(o page.Option) bool { return o.Value != held }); i >= 0 {
		return box.Options[i].Value
	}
	if held == "7" {
		return "8"
	}
	return "7"
}

// changes is whether a value in a box makes other files or a refusal.
func changes(set *state.Set, before, at, value string) bool {
	set.Put(at, value)
	settled, err := set.Settle(maker)
	return err != nil || told(settled) != before
}

func handedOver(t *testing.T, set *state.Set) string {
	t.Helper()
	settled, err := set.Settle(maker)
	if err != nil {
		t.Fatalf("a set nobody has changed yet is refused: %v", err)
	}
	return told(settled)
}

// told is everything a run is made from, in words that can be compared. The recipe
// itself and its checksum are left out: they show that a value was written down, and
// the question is whether it was read.
func told(s state.Settled) string {
	s.Options.RecipeHash = ""
	return fmt.Sprintf("%+v\n%+v", s.Targets, s.Options)
}
