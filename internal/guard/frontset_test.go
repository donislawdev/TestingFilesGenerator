package guard

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The set of files a window and a terminal screen put together is values under
// addresses, and nothing on a screen decides whether they are right. These ask
// the three things a person would notice: a format is made from what the screen
// starts with, a refusal is shown where it can be put right, and the list beside
// the form is the list that will be made.

// TestEveryFormatIsMadeFromWhatTheScreenStartsWith adds each format to an empty
// set and presses nothing else.
func TestEveryFormatIsMadeFromWhatTheScreenStartsWith(t *testing.T) {
	for _, d := range format.All() {
		set := state.NewSet(t.TempDir())
		set.Add(d.ID)
		// One file, since a thousand would say no more and take a thousand times as long.
		set.Put(core.TargetAddress(1, recipe.KeyCount), "1")
		if _, wrong := looked(t, set); wrong.Any() {
			t.Errorf("%s cannot be made from what the screen starts with: %v", d.ID, everythingWrong(set, wrong))
		}
		if fields := shown(set.Form(0, state.Wrong{})); len(fields) < 5 {
			t.Errorf("the form of %s has %d fields, so this asked an empty screen", d.ID, len(fields))
		}
	}
	// The canary: a size no PDF has must be refused, and at its own box with a
	// press that puts it right.
	set := state.NewSet(t.TempDir())
	set.Add("pdf")
	size := core.TargetAddress(1, recipe.KeySize)
	set.Put(size, "1 B")
	_, wrong := looked(t, set)
	if wrong.First() != size {
		t.Fatalf("a PDF of 1 B is refused at %q and has to be at %q", wrong.First(), size)
	}
	fixes := fieldAt(set.Form(0, wrong), size).Fixes
	if len(fixes) == 0 {
		t.Fatal("a size under the minimum offers no press that puts it right")
	}
	set.Put(size, fixes[0].Value)
	if _, wrong := looked(t, set); wrong.Any() {
		t.Errorf("the size offered is refused as well: %v", everythingWrong(set, wrong))
	}
}

// TestARefusedSettingIsShownAtItsOwnBox puts a value no format takes into each
// number and text of a list, for every format and every damage.
func TestARefusedSettingIsShownAtItsOwnBox(t *testing.T) {
	asked := 0
	for _, d := range format.All() {
		set := state.NewSet(t.TempDir())
		set.Add(d.ID)
		for _, f := range shown(set.Form(0, state.Wrong{})) {
			if f.Kind != page.Number {
				continue
			}
			held := set.Value(f.At)
			set.Put(f.At, "no number")
			_, wrong := looked(t, set)
			set.Put(f.At, held)
			asked++
			if !wrong.At(f.At) || len(wrong.Loose) > 0 {
				t.Errorf("%s: words typed into %q (%s) are refused at %q", d.ID, f.Name, f.At, everythingWrong(set, wrong))
			}
		}
	}
	for _, d := range damage.All() {
		on := "pdf"
		set := state.NewSet(t.TempDir())
		set.Add(on)
		set.Put(core.TargetAddress(1, core.KeyDamage), d.ID)
		for _, p := range d.Parameters {
			at := core.TargetAddress(1, core.DamageAddress(1, p.Name))
			if fieldAt(set.Form(0, state.Wrong{}), at).At == "" {
				t.Errorf("%s has %s and the form shows no box for it", d.ID, p.Name)
			}
			set.Put(at, "no number")
			_, wrong := looked(t, set)
			set.Put(at, p.Default)
			asked++
			if !wrong.At(at) {
				t.Errorf("%s: words typed into %s are refused at %q", d.ID, at, everythingWrong(set, wrong))
			}
		}
	}
	if asked < 100 {
		t.Fatalf("only %d boxes were asked, so the forms were not read", asked)
	}
	// Both boxes of a range are one key of a recipe, and the wrong one is marked.
	for _, at := range []string{state.KeyLeast, state.KeyMost} {
		set := state.NewSet(t.TempDir())
		set.Add("txt")
		set.Put(core.TargetAddress(1, state.KeyWay), state.WayRange)
		set.Put(core.TargetAddress(1, at), "no number")
		if _, wrong := looked(t, set); wrong.First() != core.TargetAddress(1, at) {
			t.Errorf("words in %s are refused at %q", at, wrong.First())
		}
	}
}

// TestTheListBesideTheFormIsTheListThatIsMade compares the few files a screen
// plans while somebody types with the whole plan, for each way to give a size.
func TestTheListBesideTheFormIsTheListThatIsMade(t *testing.T) {
	const files = 30
	for _, way := range []string{state.WayExact, state.WayRange, state.WayLimit, state.WaySmallest} {
		set := state.NewSet(t.TempDir())
		for i, id := range []string{"txt", "png", "zip"} {
			set.Add(id)
			at := func(key string) string { return core.TargetAddress(i+1, key) }
			set.Put(at(recipe.KeyCount), strconv.Itoa(files))
			if way != state.WaySmallest || id == "png" {
				set.Put(at(state.KeyWay), way)
			}
		}
		if way == state.WaySmallest {
			for _, side := range []string{"width", "height"} {
				set.Put(core.TargetAddress(2, core.KeyProperties+"."+side), "40")
			}
		}
		look, wrong := looked(t, set)
		if wrong.Any() {
			t.Errorf("%s: %v", way, everythingWrong(set, wrong))
			continue
		}
		settled, err := set.Settle(maker)
		if err != nil {
			t.Fatal(err)
		}
		whole, err := engine.PlanContext(context.Background(), settled.Targets, settled.Options)
		if err != nil {
			t.Fatal(err)
		}
		if int64(len(whole)) != look.Sum.Files {
			t.Errorf("%s: the bar says %d files and %d are planned", way, look.Sum.Files, len(whole))
		}
		if said := differentFrom(whole, look.Rows); said != "" {
			t.Errorf("%s: %s", way, said)
		}
		// The canary: a list with one size changed has to be told apart.
		look.Rows[len(look.Rows)-1].Bytes++
		if differentFrom(whole, look.Rows) == "" {
			t.Fatal("a list with a wrong size passes for the one that is made")
		}
	}
}

// differentFrom is where the rows of a look are not the first files of each part
// of a plan.
func differentFrom(whole []engine.PlannedFile, rows []state.LookRow) string {
	next := map[string]int{}
	byPart := map[string][]engine.PlannedFile{}
	for _, f := range whole {
		byPart[f.Target.ID] = append(byPart[f.Target.ID], f)
	}
	ids := []string{"txt", "png", "zip"}
	for _, r := range rows {
		id := ids[r.Part]
		if next[id] >= len(byPart[id]) {
			return fmt.Sprintf("the list has more files of %s than the plan", id)
		}
		f := byPart[id][next[id]]
		next[id]++
		if f.Name != r.Name || f.Plan.Bytes != r.Bytes || f.Expected().Outcome != r.Outcome {
			return fmt.Sprintf("the list says %s of %d B (%s) and the plan %s of %d B (%s)",
				r.Name, r.Bytes, r.Outcome, f.Name, f.Plan.Bytes, f.Expected().Outcome)
		}
	}
	if len(next) != len(ids) {
		return fmt.Sprintf("the list shows files of %d formats and the set has %d", len(next), len(ids))
	}
	return ""
}

// TestEveryDamageHasANameOnTheScreen asks for words where the register has an id.
func TestEveryDamageHasANameOnTheScreen(t *testing.T) {
	for _, d := range damage.All() {
		if words.DamageName(d.ID) == d.ID {
			t.Errorf("the damage %s has no name in internal/front/words", d.ID)
		}
	}
	if words.DamageName("not-a-damage") != "not-a-damage" {
		t.Fatal("a damage nobody named is given a name, so this could miss one")
	}
}

// TestAPartPutBackIsStillMade takes a part out, adds the same format again and
// then presses Undo, which brings back a part whose id is taken by now.
func TestAPartPutBackIsStillMade(t *testing.T) {
	set := state.NewSet(t.TempDir())
	set.Add("txt")
	gone := set.Remove(0)
	set.Add("txt")
	if set.Parts[0].ID != gone.ID {
		t.Fatalf("the new part is called %s and the one before it %s, so they cannot meet", set.Parts[0].ID, gone.ID)
	}
	set.Insert(0, gone)
	look, wrong := looked(t, set)
	if wrong.Any() || look.Sum.Files != 2 {
		t.Errorf("two parts of one file give %d, refused at %q", look.Sum.Files, everythingWrong(set, wrong))
	}
}

// TestAnEmptyNumberOfFilesIsOneAndSaysSo empties the box, which a recipe reads as
// one file, so the box and the name of the part have to say one as well.
func TestAnEmptyNumberOfFilesIsOneAndSaysSo(t *testing.T) {
	set := state.NewSet(t.TempDir())
	set.Add("txt")
	at := core.TargetAddress(1, recipe.KeyCount)
	if set.Title(0) != "1 x TXT" || set.Note(0) != "1 MB" {
		t.Errorf("a new part is called %q, %q, and it is one file", set.Title(0), set.Note(0))
	}
	set.Put(at, "10")
	if set.Title(0) != "10 x TXT" || set.Note(0) != "1 MB each" {
		t.Errorf("ten files are called %q, %q", set.Title(0), set.Note(0))
	}
	for _, typed := range []string{"", "  "} {
		set.Put(at, typed)
		look, wrong := looked(t, set)
		if wrong.Any() {
			if typed == "" {
				t.Errorf("an empty box is refused: %s", wrong.Says())
			}
			// Spaces may be refused. Then the box says so and that is an answer too.
			continue
		}
		field := fieldAt(set.Form(0, wrong), at)
		if look.Sum.Files != 1 || field.Empty != "1" || set.Title(0) != "1 x TXT" {
			t.Errorf("%q files makes %d, the empty box says %q and the part is called %q", typed, look.Sum.Files, field.Empty, set.Title(0))
		}
	}
}

// TestAWholeFileHoldsWhatItsNameSays asks for the reason beside a correct file of
// each format under every ending it can have, and changes a part with such a name
// into another format, which has to leave the ending behind.
func TestAWholeFileHoldsWhatItsNameSays(t *testing.T) {
	why := func(id, name string) string {
		return results.Because(name, 10, results.Origin{Format: id, Outcome: manifest.OutcomeAccept})
	}
	for _, d := range format.All() {
		for _, ext := range d.Extensions() {
			for _, name := range []string{"backup" + ext, "v1.2" + strings.ToUpper(ext)} {
				if got := why(d.ID, name); got != words.WhyCorrect {
					t.Errorf("a correct %s called %s is said to be: %s", d.ID, name, got)
				}
			}
		}
		set := state.NewSet(t.TempDir())
		at := core.TargetAddress(set.Add(d.ID)+1, recipe.KeyName)
		set.Put(at, "backup"+d.Extension)
		other := "txt"
		if d.ID == other {
			other = "png"
		}
		set.Change(0, other)
		if got := set.Value(at); got != "backup" {
			t.Errorf("files called backup%s are called %s once they are %s", d.Extension, got, other)
		}
	}
	// The canary: a name that says something else.
	if why("pdf", "backup.png") == words.WhyCorrect || why("targz", "backup.tar") == words.WhyCorrect {
		t.Fatal("a file that holds another format than its name says passes for a correct one")
	}
}

// TestAFirstLetterCanBeAnyLetter gives a capital to words of languages whose
// letters take more than a byte.
func TestAFirstLetterCanBeAnyLetter(t *testing.T) {
	table := map[string]string{
		"exact": "Exact", "pdf": "PDF", "\u0432\u044b\u0431\u043e\u0440": "\u0412\u044b\u0431\u043e\u0440",
		"\u017c\u00f3\u0142ty": "\u017b\u00f3\u0142ty", "\u9009\u62e9": "\u9009\u62e9", "": "",
	}
	wrong := func(shown func(string) string) (out []string) {
		for said, want := range table {
			if got := shown(said); got != want {
				out = append(out, fmt.Sprintf("%q is shown as %q and should be %q", said, got, want))
			}
		}
		return out
	}
	for _, said := range wrong(words.Choice) {
		t.Error(said)
	}
	// The canary: the first byte is not the first letter in most languages.
	if len(wrong(func(s string) string { return strings.ToUpper(s[:min(1, len(s))]) + s[min(1, len(s)):] })) == 0 {
		t.Fatal("a letter cut in two passes, so this cannot tell")
	}
	if words.InSentence("") != "" || words.InSentence("\u017b\u00f3\u0142ty") != "\u017c\u00f3\u0142ty" {
		t.Error("a sentence that begins with a letter of two bytes, or with none, is broken inside another one")
	}
	for said, want := range map[string]string{
		"the folder is a file": "The folder is a file.", "PDF cannot be smaller.": "PDF cannot be smaller.",
		"pdf_0001.pdf is there already": "pdf_0001.pdf is there already.", "targets[1].size is no size": "targets[1].size is no size.",
	} {
		if got := words.Sentence(said); got != want {
			t.Errorf("the refusal %q is shown as %q", said, got)
		}
	}
}

// FuzzSetOnTheScreen does what somebody can do to a set, in any order and with
// any text, and asks for the promises of the screen: nothing falls over, a box
// holds what was typed into it, two parts never share a name, no two boxes share
// an address, and what is wrong is shown in a box that is there.
func FuzzSetOnTheScreen(f *testing.F) {
	f.Add([]byte{0, 0, 0, 4, 1, 1, 4, 3, 2, 1, 0, 0}, "1 MB", "raport {n}")
	f.Add([]byte{0, 1, 0, 5, 0, 0, 5, 0, 0, 6, 1, 0, 4, 9, 1, 3, 0, 20}, "", "a\x00b")
	f.Add([]byte{0, 40, 0, 0, 40, 0, 1, 0, 0, 2, 1, 0, 3, 0, 7, 4, 200, 200}, "-1", "../up.txt")
	f.Add([]byte{0, 39, 0, 4, 0, 1, 4, 12, 0, 3, 0, 0}, "99999999999999999999", "{")
	f.Add([]byte{0, 0, 0, 2, 0, 200}, "", "")
	f.Fuzz(func(t *testing.T, moves []byte, one, two string) {
		set := state.NewSet("out")
		formats := format.All()
		// Enough for any order of three moves, and short enough for a search.
		for len(moves) >= 3 && len(set.Parts) < 6 {
			move(t, set, formats, step{moves[0], int(moves[1]), moves[2], one, two})
			moves = moves[3:]
		}
		if len(set.Parts) == 0 {
			return
		}
		settled, err := set.Settle(maker)
		if err == nil && len(settled.Targets) != len(set.Parts) {
			t.Fatalf("%d parts settled into %d targets", len(set.Parts), len(settled.Targets))
		}
		wrong := set.Place(err)
		if (err != nil) != wrong.Any() {
			t.Fatalf("refused with %v and the screen shows nothing", err)
		}
		seen, ids := map[string]bool{}, map[string]bool{}
		for i, p := range set.Parts {
			if ids[p.ID] {
				t.Fatalf("two parts are called %s", p.ID)
			}
			ids[p.ID] = true
			for _, field := range shown(set.Form(i, wrong)) {
				if seen[field.At] {
					t.Fatalf("two boxes have the address %s", field.At)
				}
				seen[field.At] = true
				if wrong.At(field.At) != (field.Problem != "") {
					t.Fatalf("%s is wrong and says nothing, or the other way round", field.At)
				}
			}
		}
		if at := wrong.First(); at != "" && !seen[at] && core.AddressNamesATarget(at) {
			t.Fatalf("%v is refused at %s and no box has that address", err, at)
		}
	})
}

// step is one thing somebody does to a set: what it is, to which part, box or
// format, with which other one, and the two texts there are to type.
type step struct {
	what     byte
	which    int
	with     byte
	one, two string
}

// move does one step.
func move(t *testing.T, set *state.Set, formats []format.Descriptor, s step) {
	id := formats[s.which%len(formats)].ID
	if len(set.Parts) == 0 || s.what%7 == 0 {
		set.Add(id)
		return
	}
	at := s.which % len(set.Parts)
	switch s.what % 7 {
	case 1:
		set.Copy(at)
	case 2:
		places, gone := len(set.Parts), set.Remove(at)
		if s.with >= 128 {
			// The same format once more, before Undo brings the first one back.
			set.Add(gone.Format)
		}
		set.Insert(int(s.with)%places, gone)
	case 3:
		set.Change(at, formats[int(s.with)%len(formats)].ID)
	case 4:
		putInto(t, set, at, s)
	case 5:
		set.AddInside(state.ContainsAt(at))
	case 6:
		for _, card := range set.Form(at, state.Wrong{}) {
			if n := len(card.Groups); card.ID == state.CardInside && n > 0 {
				set.DropInside(card.Groups[int(s.with)%n].Drop)
			}
		}
	}
}

// putInto gives one box of a form a value: a choice one of its own, any other
// box one of the two texts.
func putInto(t *testing.T, set *state.Set, at int, s step) {
	fields := shown(set.Form(at, state.Wrong{}))
	field := fields[s.which%len(fields)]
	value := []string{s.one, s.two}[int(s.with)%2]
	if len(field.Options) > 0 {
		value = field.Options[int(s.with)%len(field.Options)].Value
	} else if field.Kind == page.Switch {
		value = strconv.FormatBool(s.with%2 == 0)
	}
	set.Put(field.At, value)
	if got := set.Value(field.At); got != value {
		t.Fatalf("%q was put into %s, which holds %q", value, field.At, got)
	}
}

// ---- what the guards above ask with

// looked is the first files of a set, or what is wrong with it.
func looked(t *testing.T, set *state.Set) (state.Look, state.Wrong) {
	t.Helper()
	settled, err := set.Settle(maker)
	if err != nil {
		return state.Look{}, set.Place(err)
	}
	look, err := settled.Look(context.Background())
	return look, set.Place(err)
}

// shown is every field of a form.
func shown(cards []page.Card) []page.Field { return page.Fields(cards) }

func fieldAt(cards []page.Card, at string) page.Field {
	fields := shown(cards)
	if i := slices.IndexFunc(fields, func(f page.Field) bool { return f.At == at }); i >= 0 {
		return fields[i]
	}
	return page.Field{}
}

// everythingWrong is what the screen would say, with where it would say it.
func everythingWrong(set *state.Set, wrong state.Wrong) string {
	var out []string
	for i := range set.Parts {
		for _, f := range shown(set.Form(i, wrong)) {
			if f.Problem != "" {
				out = append(out, f.At+": "+f.Problem)
			}
		}
	}
	for _, err := range wrong.Loose {
		out = append(out, "in no box: "+err.Error())
	}
	if at := wrong.First(); len(out) == 0 && at != "" {
		out = append(out, "at a box that is not there: "+at)
	}
	return strings.Join(out, " | ")
}

// TestADamagedPartIsToldFromAWholeOne puts the same files into a set twice and
// breaks the second ones. What stands under their names is all a person has to tell
// the two apart by in the list of the set.
func TestADamagedPartIsToldFromAWholeOne(t *testing.T) {
	set := state.NewSet(t.TempDir())
	set.Copy(set.Add("pdf"))
	if set.Note(0) != set.Note(1) {
		t.Fatalf("a part and its copy are told apart already, by %q and %q", set.Note(0), set.Note(1))
	}
	set.Put(core.TargetAddress(2, core.KeyDamage), damage.Truncate)
	if set.Note(0) == set.Note(1) {
		t.Errorf("both parts say %q, and the files of one are damaged", set.Note(0))
	}
}

// TestEveryFileOfASetIsCountedByItsAnswer asks a set of three parts what a system
// should do with its files. The look holds the first files of each part alone, and
// the numbers have to be of all of them.
func TestEveryFileOfASetIsCountedByItsAnswer(t *testing.T) {
	set := state.NewSet(t.TempDir())
	for _, id := range []string{"txt", "pdf", "png"} {
		set.Add(id)
	}
	for at, value := range map[string]string{
		core.TargetAddress(1, recipe.KeyCount): "500", core.TargetAddress(1, recipe.KeySize): "1 KB",
		core.TargetAddress(2, recipe.KeyCount): "2", core.TargetAddress(2, core.KeyDamage): damage.Truncate,
		core.TargetAddress(3, state.KeyWay): state.WayLimit,
	} {
		set.Put(at, value)
	}
	look, wrong := looked(t, set)
	if wrong.Any() {
		t.Fatalf("the set is refused: %s", wrong.Says())
	}
	if len(look.Rows) >= 500 {
		t.Fatalf("the look holds %d files, so counting them would do", len(look.Rows))
	}
	want := map[string]int64{manifest.OutcomeAccept: 500, manifest.OutcomeReject: 2, manifest.OutcomeUnspecified: 3}
	if got := look.Outcomes(); !maps.Equal(got, want) {
		t.Errorf("the files are counted as %v, and there are %v", got, want)
	}
}
