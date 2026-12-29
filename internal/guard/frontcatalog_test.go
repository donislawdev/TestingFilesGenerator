package guard

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestAFormatIsKnownByEveryEndingItCanHave asks for a format by each ending its
// files can have, the way a list shows it and the way somebody searches for it.
func TestAFormatIsKnownByEveryEndingItCanHave(t *testing.T) {
	// An ending two formats share belongs to the one it is the usual ending of.
	usual := map[string]string{"json": "json"}
	for _, d := range format.All() {
		for _, ext := range d.Extensions() {
			// A list goes by what is after the last dot, as gz of a tar.gz.
			ending := ext[strings.LastIndex(ext, ".")+1:]
			want := d.ID
			if owner := usual[ending]; owner != "" {
				want = owner
			}
			if got := catalog.BySheet(ending); got.ID != want || got.Sheet != ending {
				t.Errorf("a file ending in %s is taken for %s and is %s", ext, got.ID, want)
			}
			if !finds(ending, d.ID) {
				t.Errorf("searching for %q does not show %s", ending, d.ID)
			}
		}
	}
	for typed, want := range map[string]string{"yml": "yaml", "JPEG": "jpg", "tgz": "targz", "htm": "html", "sta": "mt940"} {
		if !finds(typed, want) {
			t.Errorf("searching for %q does not show %s", typed, want)
		}
	}
	// The canaries: an ending of nothing is no format, and a search can miss.
	if got := catalog.BySheet("nosuch"); got.ID == "txt" || finds("nosuch", "txt") {
		t.Fatalf("an ending nobody has is taken for %s", got.ID)
	}
}

func finds(typed, id string) bool {
	return slices.ContainsFunc(catalog.Find(typed, catalog.Every), func(f catalog.Format) bool { return f.ID == id })
}

// TestAnotherFormatLeavesNoEndingBehind gives a part a name with each ending its
// files can have and makes it a part of another format. The ending has to go with
// the format, or a PDF would be called export.json.
func TestAnotherFormatLeavesNoEndingBehind(t *testing.T) {
	names := 0
	for _, d := range format.All() {
		to := "pdf"
		if d.ID == to {
			to = "png"
		}
		for _, ext := range d.Extensions() {
			for _, name := range []string{"export.v2" + ext, "export.v2" + strings.ToUpper(ext)} {
				set := state.NewSet(t.TempDir())
				at := core.TargetAddress(set.Add(d.ID)+1, recipe.KeyName)
				set.Put(at, name)
				set.Change(0, to)
				if got := set.Value(at); got != "export.v2" {
					t.Errorf("%s made into %s is called %q", name, to, got)
				}
				names++
			}
		}
	}
	// The canaries: a format can have more than one ending, and a name with the
	// ending of neither format is left as it is.
	if names <= 2*len(format.All()) {
		t.Fatal("no format has an ending besides its usual one, so this asked for nothing new")
	}
	set := state.NewSet(t.TempDir())
	at := core.TargetAddress(set.Add("txt")+1, recipe.KeyName)
	set.Put(at, "export.old")
	if set.Change(0, "pdf"); set.Value(at) != "export.old" {
		t.Errorf("a name that did not end like the format is now %q", set.Value(at))
	}
}

// TestTypingInOneBoxForgivesOnlyThatBox puts a refusal at a box and one at none.
// While somebody types in that box it is taken to be right, and the other refusal
// stays.
func TestTypingInOneBoxForgivesOnlyThatBox(t *testing.T) {
	set := state.NewSet(t.TempDir())
	set.Add("txt")
	at := core.TargetAddress(1, recipe.KeySize)
	set.Put(at, "nothing like a size")
	_, refused := set.Settle(maker)
	if refused == nil {
		t.Fatal("a size of words is taken, so there is no refusal to forgive")
	}
	nowhere := errors.New("two parts want one name")
	wrong := set.Place(errors.Join(refused, nowhere))
	if !wrong.At(at) || len(wrong.Loose) != 1 {
		t.Fatalf("the box is wrong: %v, and %d refusals have none", wrong.At(at), len(wrong.Loose))
	}
	left := wrong.Without(at)
	if left.At(at) || !left.Any() || len(left.Loose) != 1 || !errors.Is(left.Loose[0], nowhere) {
		t.Errorf("typing in one box left %v wrong and %d refusals without a box", left.At(at), len(left.Loose))
	}
	// The canary: with nothing else wrong, nothing is left.
	if set.Place(refused).Without(at).Any() {
		t.Error("the only wrong box is typed in and something is still wrong")
	}
}
