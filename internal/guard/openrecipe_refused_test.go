package guard

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// What Several batches refuses around Open recipe: a file the screen cannot
// take, an answer that arrives too late to be the one the screen is waiting
// for, and a damage setting Preview refuses in a batch that was opened.
// Apart from openrecipe_test.go, which holds the files the screen does take.

// TestARecipeThatIsNotOpenedLeavesTheScreenAsItWas opens files the screen
// cannot take - one the reader refuses, and recipes this screen has no
// place for: a label of a target's own, a batch broken two ways, more
// batches or more rows inside than the screen holds, an archive holding
// nothing - over a form with something typed in it. Each is said, under
// the name of the file, and the form is the one that was there: the same
// batches, and the same recipe copied out of it.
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
	// Spread over two archives, so the ceiling is asked of the recipe rather
	// than of one target.
	var rows strings.Builder
	rows.WriteString(head)
	for _, id := range []string{"first", "second"} {
		rows.WriteString("  - id: " + id + "\n    format: zip\n    contains:\n")
		for range window.MostRowsInsideOpened/2 + 1 {
			rows.WriteString("      - format: txt\n        size: 1kb\n")
		}
	}
	cases := []struct {
		name, src, says string
	}{
		// What the reader said is the refusal of these two, asked of it here
		// rather than written out, so the case holds the screen to showing it
		// however the reader words it.
		{"broken.yaml", "targets: [", ""},
		{"own-label.yaml", head + one("labelled", "    label: true\n"), ""},
		{"two-ways.yaml", head + one("twice", "    damage:\n      - truncate\n      - zero-head\n"),
			text.RecipeDamagedSeveralWays("twice", 2)},
		{"too-many.yaml", many.String(),
			text.RecipeTooManyBatches(window.MostBatchesOpened+1, window.MostBatchesOpened)},
		{"too-many-rows.yaml", rows.String(),
			text.RecipeTooManyRowsInside(window.MostRowsInsideOpened+2, window.MostRowsInsideOpened)},
		{"empty-archive.yaml", head + "  - id: nothing\n    format: zip\n    contains: []\n",
			text.RecipeValueNotShown(recipe.TargetAddress(1, recipe.KeyContains), "[]")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := preset.ReadRecipe([]byte(c.src), c.name); (err == nil) != (c.name != "broken.yaml") {
				t.Fatalf("the reader answers %v, so this case is not the file it says it is", err)
			}
			if c.says == "" {
				c.says = readerSays(t, []byte(c.src), c.name)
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

// readerSays is the first thing the reader says about a file it refuses, as
// the screen words a refusal.
func readerSays(t *testing.T, src []byte, name string) string {
	t.Helper()
	_, err := preset.OpenRecipe(src, name)
	if err == nil {
		t.Fatalf("%s is opened by the reader, so there is no refusal of it to show", name)
	}
	if joined, several := err.(interface{ Unwrap() []error }); several && len(joined.Unwrap()) > 0 {
		err = joined.Unwrap()[0]
	}
	said := core.ShownText(text.Refusal(err, ""))
	if said == "" {
		t.Fatalf("the reader's refusal of %s says nothing, so asking the screen for it would prove nothing", name)
	}
	return said
}

// TestAFileReadWhileARunWentChangesNothing holds a file in the middle of being
// read, runs Preview over the form and lets the file go once the run is over,
// and asks that the form is still the one the run was started from - the run
// gave the button back, and somebody may have gone on with that form. Then
// the same file is opened with nothing in between, so the form staying is
// known to be the run's doing rather than the file's.
func TestAFileReadWhileARunWentChangesNothing(t *testing.T) {
	host := newFakeHost(t)
	screen := window.NewRecipe(host)
	body := screen.Object()
	fields := screen.Fields()
	setBox(t, fields, recipe.KeyOutputDir, t.TempDir())
	chooserIn(t, fields, recipe.TargetAddress(1, recipe.KeyFormat)).SetSelected("txt")
	setBox(t, fields, recipe.TargetAddress(1, recipe.KeyID), "kept")
	setBox(t, fields, recipe.TargetAddress(1, recipe.KeySize), "1kb")
	path := recipeFileAt(t, "other.yaml", []byte("version: 1\ntargets:\n  - id: opened\n    format: txt\n    size: 1kb\n"))

	read, release := make(chan struct{}), make(chan struct{})
	screen.HoldOpening(func() { close(read); <-release })
	host.pickedRecipe = path
	pressNamed(t, body, text.ButtonOpenRecipe())
	<-read
	screen.HoldOpening(nil)
	open := buttonNamed(body, text.ButtonOpenRecipe())
	if open == nil || !open.Disabled() {
		close(release)
		t.Fatal("Open recipe is offered while its file is being read, so this guard is not in the state it means to be")
	}
	pressNamed(t, body, text.ButtonPreview())
	screen.Settled()
	if open.Disabled() {
		close(release)
		t.Fatal("Open recipe is still off after Preview, so no run ended while the file was read")
	}
	close(release)
	join(host)
	if ids := batchIDs(t, screen); !slices.Equal(ids, []string{"kept"}) {
		t.Errorf("a file whose reading began before a run arrived after it and replaced the form with %q", ids)
	}

	openRecipe(t, host, body, path)
	if ids := batchIDs(t, screen); !slices.Equal(ids, []string{"opened"}) {
		t.Fatalf("the same file opened with no run in between gives %q, so it is not a file the screen opens", ids)
	}
}

// TestARefusalAboutADamageSettingMarksTheBoxOfThatBatch chooses a damage on
// the second of two batches with a setting out of its range, and asks that
// the refusal outlines that setting of that batch - the damage is set inside
// a fold of its own, under addresses the reader writes differently from the
// other settings of a batch.
func TestARefusalAboutADamageSettingMarksTheBoxOfThatBatch(t *testing.T) {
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
	setBox(t, screen.Fields(), recipe.TargetAddress(2, setting), pastTheEnd(t, damage.Truncate, damage.SettingMissing))
	pressNamed(t, body, text.ButtonPreview())
	join(host)
	if saying := saidBy(t, screen.Fields(), recipe.TargetAddress(2, setting)); saying == "" {
		t.Errorf("nothing is marked at the damage setting of the second batch.\n%s", allSaid(screen.Fields()))
	}
	if saying := saidBy(t, screen.Fields(), recipe.TargetAddress(1, recipe.KeyID)); saying != "" {
		t.Errorf("the first batch is marked, and its damage was never chosen: %s", saying)
	}
}
