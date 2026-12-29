package guard

import (
	"errors"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// brokenRecipes are documents that refuse, one per refusal that names its own
// setting. Written out rather than generated, because what is being checked is
// the WORDING of each refusal and a generated document would only produce the
// ones somebody thought to generate.
var brokenRecipes = map[string]string{
	"no id": `version: 1
targets:
  - format: txt
    size: 1kb
`,
	"no size": `version: 1
targets:
  - id: a
    format: txt
`,
	"duplicate id": `version: 1
targets:
  - id: a
    format: txt
    size: 1kb
  - id: a
    format: txt
    size: 1kb
`,
	"count that is not a number": `version: 1
targets:
  - id: a
    format: txt
    size: 1kb
    count: "many"
`,
	"size and range together": `version: 1
targets:
  - id: a
    format: txt
    size: 1kb
    size-range: 1kb-2kb
`,
	"boundary and range together": `version: 1
targets:
  - id: a
    format: txt
    boundary: 10kb
    size-range: 1kb-2kb
`,
	"count beside a boundary": `version: 1
targets:
  - id: a
    format: txt
    boundary: 10kb
    count: 3
`,
	"boundary of nothing": `version: 1
targets:
  - id: a
    format: txt
    boundary: 0
`,
	"a size that is not a size": `version: 1
targets:
  - id: a
    format: txt
    size: "abc"
`,
	"a range that runs backwards": `version: 1
targets:
  - id: a
    format: txt
    size-range: 8kb-1kb
`,
}

// refusalsOfBrokenRecipes is every problem those documents produce.
func refusalsOfBrokenRecipes(t *testing.T) []recipe.Problem {
	t.Helper()
	var out []recipe.Problem
	for name, doc := range brokenRecipes {
		_, err := recipe.Parse([]byte(doc), name)
		if err == nil {
			t.Fatalf("%q was supposed to be refused and was not", name)
		}
		var bad *recipe.ValidationError
		if !errors.As(err, &bad) {
			continue
		}
		out = append(out, bad.Problems...)
	}
	if len(out) == 0 {
		t.Fatal("no refusal was collected, so this guard is asserting about nothing")
	}
	return out
}

// TestNoRefusalEverShowsASlotToAPerson is the one thing a slot must never do.
//
// A slot marks where a refusal names the setting it is about, so the command
// line can say "id" where a window says "Group name" - see core.SettingSlot. It
// is machinery and not a word, so a sentence that carries one and is never
// asked to render it puts "{setting}" in front of somebody.
//
// That is the failure this mechanism can have that the old one could not, and
// it is invisible from the side that writes the sentence: a slot added to a
// refusal whose type has no InTheWordsOf compiles, passes vet, and reads
// correctly in the source. Only a person running the tool would see it.
//
// Both renderings are asked for, because they are separate paths: Error is what
// the command line prints and InTheWordsOf is what a window shows, and a type
// that renders one and forgets the other is exactly the shape this catches.
func TestNoRefusalEverShowsASlotToAPerson(t *testing.T) {
	leaks := func(t *testing.T, where, message string) {
		t.Helper()
		for _, slot := range []string{core.SettingSlot, core.ArticleSlot} {
			if strings.Contains(message, slot) {
				t.Errorf("%s shows %q to a person:\n  %s", where, slot, message)
			}
		}
	}

	for _, p := range refusalsOfBrokenRecipes(t) {
		leaks(t, "the command line", p.Error())
		leaks(t, "a window", p.InTheWordsOf("Group name"))
		// The empty name is what a field with no label would ask for, and it
		// has to leave the sentence readable rather than half rendered.
		leaks(t, "a field with no label", p.InTheWordsOf(""))
	}

	// A size is parsed one layer below the recipe and refuses in its own words,
	// so it is a second path to the same mistake.
	for _, bad := range []string{"", "abc", "10qb", "-1", "1e5", "1.5b"} {
		if _, err := core.ParseSize(bad); err != nil {
			leaks(t, "a refused size", err.Error())
			var reworded interface{ InTheWordsOf(string) string }
			if errors.As(err, &reworded) {
				leaks(t, "a refused size in a window", reworded.InTheWordsOf("Size"))
			}
		}
	}

	// A declared setting refuses through the registry, which assembles its
	// sentence rather than writing it out.
	value := &format.PropertyValueError{
		Format: "png", Key: "width", Value: "99999",
		Reason: said("it takes a whole number of pixels from 1 to 20000"),
	}
	leaks(t, "the command line", value.Error())
	leaks(t, "a window", value.InTheWordsOf("Width"))
}
