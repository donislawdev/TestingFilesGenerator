package guard

import (
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestARefusalIsShownInThePartThatCausedIt puts one wrong value into the second
// part of a set, or into the settings of the whole run, and asks where a screen
// would show the refusal. The part before it is right and has the same boxes, so
// a refusal that lost its position lands there or in no box at all.
//
// The canary is the set before anything is spoiled, in which nothing is wrong.
func TestARefusalIsShownInThePartThatCausedIt(t *testing.T) {
	part := func(key string) string { return core.TargetAddress(2, key) }
	for _, c := range []struct{ what, format, at, value string }{
		{"a size the format cannot deliver", "pdf", part(recipe.KeySize), "10"},
		{"a name no system stores everywhere", "txt", part(recipe.KeyName), "a<b.txt"},
		{"a value a setting of the format will not take", "bmp", part(recipe.KeyProperties + ".width"), "99999"},
		{"no files at all", "txt", part(recipe.KeyCount), "0"},
		{"more files than one run makes", "txt", part(recipe.KeyCount), "900000000"},
		{"a name of the list of files no system stores everywhere", "txt", recipe.KeyOutputManifest, "report|1.json"},
		{"no folder to write into", "txt", recipe.KeyOutputDir, ""},
	} {
		set := state.NewSet(t.TempDir())
		set.Add(c.format)
		set.Add(c.format)
		if _, wrong := looked(t, set); wrong.Any() {
			t.Fatalf("%s: two parts of %s are refused before anything is spoiled: %s", c.what, c.format, everythingWrong(set, wrong))
		}
		set.Put(c.at, c.value)
		if _, wrong := looked(t, set); !wrong.At(c.at) || len(wrong.Loose) > 0 {
			t.Errorf("%s: %q in %s is refused at %q, %s", c.what, c.value, c.at, wrong.First(), everythingWrong(set, wrong))
		}
	}
}
