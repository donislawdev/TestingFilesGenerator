package guard

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
	"testing/synctest"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/preferences"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// leftOff presses the switch in the settings that keeps the set for the next start.
func (w *visit) leftOff() {
	w.t.Helper()
	w.does(w.Press(words.PlaceSettings))
	at := kit.ControlOf(preferences.KeyResume)
	w.does(w.Reach(scrollOfSettings, at))
	w.does(w.Press(at))
	w.does(w.Press(words.PlaceCreate))
}

// keptIn is what a file remembers.
func keptIn(t *testing.T, file ownfile.File) kept.Kept {
	t.Helper()
	now, err := kept.Read(file)
	if err != nil || len(now.Unread) > 0 {
		t.Fatalf("the file cannot be read back: %+v, %v", now, err)
	}
	return now
}

// holdsSet is a file that has kept a set, and what else it says about it.
func holdsSet(t *testing.T, src string, opening int64) ownfile.File {
	t.Helper()
	file := newFile(t)
	r := remember(t, file.Path())
	r.Change(func(k *kept.Kept) {
		k.Start(true)
		k.Leave(src)
		k.Opening = opening
	})
	r.Finish()
	return file
}

const aSetOfTwo = "version: 1\ntargets:\n  - {id: txt, format: txt, count: 2, size: 9b}\n  - {id: pdf, format: pdf, size: 5kb}\n"

// TestTheWindowStartsWithTheLastSet closes the window over a set and opens it again. Nothing
// of the set is written before somebody asks for that. After it the next window has the set,
// the same one when a box held half a number, and a preset comes back among the presets.
func TestTheWindowStartsWithTheLastSet(t *testing.T) {
	file, folder := newFile(t), t.TempDir()
	const secret = "open-sesame"
	set := func(w *visit) {
		w.picks(catalog.Of("txt"))
		w.does(w.Type(howMany, "3"))
		w.adds("pdf")
		w.does(w.Type(boxOfPart(2, recipe.KeyName), secret))
		w.sees(words.CreateMany(4), true)
	}
	w := visitWith(t, folder, file, size{1360, 860, 1})
	set(w)
	w.app.Finish(nil)
	if now := keptIn(t, file); now.Last != (kept.Last{}) || strings.Contains(string(mustReadOr(file)), secret) {
		t.Fatalf("nobody asked for it, and the file holds the set: %+v", now.Last)
	}

	w = visitWith(t, folder, file, size{1360, 860, 1})
	w.leftOff()
	set(w)
	w.does(w.Type(boxOfPart(2, recipe.KeyCount), "2"))
	w.sees(words.CreateMany(5), true)
	w.does(w.Type(boxOfPart(2, recipe.KeyCount), "2x"))
	// Somebody looks at other screens before they close the window.
	w.opensPreset("upload-validation")
	w.does(w.Press(words.PlaceResults))
	w.app.Finish(nil)
	if !strings.Contains(keptIn(t, file).Set, secret) {
		t.Fatalf("the set was asked for, and the file holds %q", keptIn(t, file).Set)
	}

	w = visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.sees(words.LastSet, true)
	w.has("the start", "3 x TXT, 1 MB each", "2 x PDF, 1 MB each")
	w.sees(words.CreateMany(5), true)
	w.sees(filepath.Base(folder), true)
	// A window that is only looked at keeps what it began with.
	w.app.Finish(nil)

	w = visitWith(t, folder, file, size{1360, 860, 1})
	w.sees(words.LastSet, true)
	w.opensPreset("size-boundaries")
	w.does(w.Type(spreadOfIt, "1B"))
	w.does(w.Type(limitOfIt, "40 KB"))
	w.sees(words.CreateMany(3), true)
	w.app.Finish(nil)
	w = visitWith(t, folder, file, size{1360, 860, 1})
	w.sees(titleOf("size-boundaries"), true)
	w.sees(words.LastSet, true)
	w.boxHolds("the start", limitOfIt, "40 KB")
	if w.Sees(words.Undo) {
		t.Error("there is a way back to a preset nobody has seen")
	}

	// What somebody put away does not come back.
	w.does(w.Press(words.PlaceCreate))
	w.picks(catalog.Of("txt"))
	w.does(w.Press(words.PartRemove))
	w.app.Finish(nil)
	w = visitWith(t, folder, file, size{1360, 860, 1})
	w.does(w.Settle())
	if now := keptIn(t, file).Last; now.Set != "" || !now.Resume || !w.Sees(words.GalleryTitle) {
		t.Errorf("the set was emptied, and the next window starts with %+v", now)
	}
}

func mustReadOr(file ownfile.File) []byte {
	content, _ := file.Read()
	return content
}

// TestASetIsKeptWhenItsFilesAreMade makes files and reads what the window remembers while it
// is still open: a computer that is switched off closes no window.
func TestASetIsKeptWhenItsFilesAreMade(t *testing.T) {
	file := newFile(t)
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.leftOff()
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howLarge, "9 B"))
	w.sees(words.CreateMany(1), true)
	w.waits("the switch in the file", func() bool { return keptIn(t, file).Resume })
	if now := keptIn(t, file); now.Set != "" {
		t.Fatalf("nothing was made, and the set is kept already: %q", now.Set)
	}
	w.does(w.Press(words.CreateMany(1)))
	w.waits("the set in the file", func() bool { return strings.Contains(keptIn(t, file).Set, "txt") })
}

// TestALastSetThatEndedTheProgramIsAskedAbout has a file of a program that ended while it
// opened the set. The set stays away until somebody wants it, and a window that stands with it
// says so in the file.
func TestALastSetThatEndedTheProgramIsAskedAbout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		file := holdsSet(t, aSetOfTwo, 0)
		w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
		w.sees(words.LastSet, true)
		synctest.Wait()
		if keptIn(t, file).Opening == 0 {
			t.Error("the set is being opened, and the file does not say so. If it ended the program, it would do so at every start")
		}
		// Somebody pressed the icon of the program twice.
		w = visitWith(t, t.TempDir(), file, size{1360, 860, 1})
		w.sees(words.LastSet, true)
		time.Sleep(10 * time.Second)
		w.does(w.Settle())
		synctest.Wait()
		if keptIn(t, file).Opening != 0 {
			t.Error("the window stands with the set, and the next one would ask whether to open it")
		}

		file = holdsSet(t, aSetOfTwo, time.Now().Add(-time.Minute).Unix())
		w = visitWith(t, t.TempDir(), file, size{1360, 860, 1})
		w.sees(words.LastSetAsk, true)
		synctest.Wait()
		w.does(w.Settle())
		if w.Sees(words.LastSet) || w.Sees(words.SetHeading) {
			t.Error("the set is open before anybody agreed to it")
		}
		w.does(w.Press(words.OpenIt))
		w.sees(words.LastSet, true)
		w.has("the answer", "2 x TXT, 9 B each", "1 x PDF, 5 KB")
	})
}

// TestALastSetNobodyCanOpenIsTold starts with a set that is no recipe, and with one there was
// no room for. The window says so and is ready for another one.
func TestALastSetNobodyCanOpenIsTold(t *testing.T) {
	long := "version: 1\n#" + strings.Repeat("a long set ", ownfile.Longest/11) + "\n"
	for src, says := range map[string]string{
		"version: 1\ntargets:\n  - {id: a, format: txt, count: none, size: 9b}\n": words.LastSetUnopened,
		"no recipe": words.LastSetUnopened,
		long:        words.LastSetTooLong,
	} {
		file := holdsSet(t, src, 0)
		w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
		w.waits(says, func() bool { return strings.Contains(strings.Join(w.Heard(), "\n"), says) })
		if w.app.Surface().Asked() || !w.Sees(words.GalleryTitle) {
			t.Errorf("%.30q: the window is not ready for a set: %v", src, w.names())
		}
		w.picks(catalog.Of("txt"))
		w.app.Finish(nil)
		if now := keptIn(t, file); !strings.Contains(now.Set, "format: txt") || now.Opening != 0 {
			t.Errorf("%.30q: another set was begun, and the file holds %+v", src, now.Last)
		}
	}
}

// TestALongSetLeavesRoomForTheRest keeps sets of every length and with every character. What
// the window remembers beside them is written all the same.
func TestALongSetLeavesRoomForTheRest(t *testing.T) {
	path, turn := newFile(t).Path(), 0
	many := strings.Fields(strings.Repeat("a-format-of-later ", 200))
	for i := range many {
		many[i] += strconv.Itoa(i)
	}
	fits := func(set string) bool {
		turn++
		r := remember(t, path)
		r.Change(func(k *kept.Kept) {
			k.Start(true)
			k.Leave(set)
			k.Whole, k.Favorites = 50+turn, many
		})
		r.Finish()
		now, err := kept.Read(ownfile.At(path))
		return err == nil && len(r.told) == 0 && now.Whole == 50+turn && (now.Set == set || now.Set == kept.TooLong)
	}
	anyFits := func(piece string, times uint16) bool { return fits(strings.Repeat(piece+"\x01", int(times)/8)) }
	if err := quick.Check(anyFits, &quick.Config{MaxCount: 30}); err != nil {
		t.Error(err)
	}
	away := 0
	for n := 1000; n < ownfile.Longest+3000; n += 2000 {
		if !fits(strings.Repeat("a", n)) {
			t.Fatalf("with a set of %d characters nothing is remembered", n)
		}
		if keptIn(t, ownfile.At(path)).Set == kept.TooLong {
			away++
		}
	}
	// The canary: there are lengths that stay away, and others that do not.
	if all := (ownfile.Longest + 2000) / 2000; away == 0 || away > all*2/3 {
		t.Errorf("of about %d lengths %d stay away", all, away)
	}
}

// TestTurningItOffDeletesTheSet has two windows. One of them stops keeping the set, and the
// other one, which does not know of it, puts nothing back when it is closed.
func TestTurningItOffDeletesTheSet(t *testing.T) {
	file := holdsSet(t, aSetOfTwo, 0)
	other := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	other.sees(words.LastSet, true)
	other.does(other.Type(howMany, "7"))

	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.sees(words.LastSet, true)
	w.leftOff()
	w.app.Finish(nil)
	if now := keptIn(t, file).Last; now != (kept.Last{}) {
		t.Errorf("it is turned off, and the file holds %+v", now)
	}
	other.app.Finish(nil)
	if now := keptIn(t, file).Last; now != (kept.Last{}) {
		t.Errorf("another window put the set back: %+v", now)
	}
}

// TestANewSetPutsTheOldOneAway begins a new set from another screen. The way back stands over
// the formats and stays over the new set, and it is there for the last format somebody
// removes as well.
func TestANewSetPutsTheOldOneAway(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.hits(words.KeyNew)
	w.sees(words.GalleryTitle, true)
	if w.Sees(words.NewSetBegun) {
		t.Error("there was no set, and the window says that it was put away")
	}
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "7"))
	w.adds("pdf")
	w.does(w.Press(words.PlaceTools))
	w.hits(words.KeyNew)
	w.sees(words.NewSetBegun, true)
	w.sees(words.GalleryTitle, true)
	w.does(w.Press(words.Undo))
	w.has("Undo over the formats", "7 x TXT, 1 MB each", "1 x PDF, 1 MB")

	w.does(w.Press(words.NewSet))
	w.picks(catalog.Of("png"))
	w.has("a new set", "1 x PNG, 1 MB")
	if strings.Contains(strings.Join(w.names(), "\n"), "7 x TXT") {
		t.Errorf("the new set has the parts of the old one: %v", w.names())
	}
	w.does(w.Press(words.Undo))
	w.has("Undo over the new set", "7 x TXT, 1 MB each", "1 x PDF, 1 MB")

	w = newVisit(t, t.TempDir(), size{1080, 640, 1})
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "7"))
	w.does(w.Press(words.PartRemove))
	w.sees(words.Removed("7 x TXT"), true)
	w.does(w.Press(words.Undo))
	w.has("Undo of the last format", "7 x TXT, 1 MB each")

	// The canary for the names above: a set that nobody named is called by its files.
	if s := state.NewSet(""); s.Title(s.Add("png")) != "1 x PNG" {
		t.Errorf("a new part is called %q", s.Title(0))
	}
}

// TestAnotherFolderLosesNoLastSet chooses another folder as the last thing before the window is
// closed. The folder is one for every screen, and the set is still the one that comes back.
func TestAnotherFolderLosesNoLastSet(t *testing.T) {
	for name, before := range map[string]func(w *visit){
		"no preset was opened":   func(*visit) {},
		"a preset was looked at": func(w *visit) { w.opensPreset("upload-validation"); w.does(w.Press(words.PlaceCreate)) },
	} {
		t.Run(name, func(t *testing.T) {
			file, there := newFile(t), t.TempDir()
			w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
			w.leftOff()
			w.picks(catalog.Of("txt"))
			w.does(w.Type(howMany, "3"))
			w.sees(words.CreateMany(3), true)
			before(w)
			w.desk.folder = there
			w.does(w.Press("folder"))
			w.app.Finish(nil)

			now := keptIn(t, file)
			// The canary: the folder did change.
			if now.Folder != there {
				t.Fatalf("%s was chosen, and the file holds %q", there, now.Folder)
			}
			if !strings.Contains(now.Set, "txt") {
				t.Fatalf("another folder was chosen last, and the set that is kept is %q", now.Set)
			}
			w = visitWith(t, t.TempDir(), file, size{1360, 860, 1})
			w.sees(words.LastSet, true)
			w.has("the start", "3 x TXT, 1 MB each")
			w.sees(filepath.Base(there), true)
		})
	}
}

// TestTheLastSetWaitsForItsMark lets another program hold the file. A set that ends the program
// is asked about at the next start only when the file says that it was being opened, so nothing
// of it is read before that. The file goes on saying so until the window stands with the set,
// also when somebody makes the window larger in the meantime.
func TestTheLastSetWaitsForItsMark(t *testing.T) {
	file := holdsSet(t, aSetOfTwo, 0)
	letGo := keepsWaiting(t, file)
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.app.Surface().Rebuild()
	for range 100 {
		time.Sleep(20 * time.Millisecond)
		w.does(w.Settle())
	}
	if w.Sees(words.LastSet) {
		t.Error("the set is on the screen, and the file does not say yet that it is being opened")
	}
	letGo()
	w.sees(words.LastSet, true)
	// What the window has sent to the file by now is there, and it hears of nothing more.
	time.Sleep(500 * time.Millisecond)
	if keptIn(t, file).Opening == 0 {
		t.Error("the set came to the screen just now, and the file says already that the window stood with it")
	}
}

// TestASetThatIsNotWantedStaysAway answers no to a set that may have ended the program, and
// closes the window. The next one asks again and does not open it by itself, until there is
// another set in its place.
func TestASetThatIsNotWantedStaysAway(t *testing.T) {
	file := holdsSet(t, aSetOfTwo, time.Now().Add(-time.Minute).Unix())
	for range 2 {
		w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
		w.sees(words.LastSetAsk, true)
		w.does(w.Press(words.LastSetNo))
		w.sees(words.LastSetAsk, false)
		w.app.Finish(nil)
		if now := keptIn(t, file).Last; !strings.Contains(now.Set, "pdf") {
			t.Fatalf("somebody did not want the set now, and the file holds %+v", now)
		}
	}
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.sees(words.LastSetAsk, true)
	w.does(w.Press(words.LastSetNo))
	w.picks(catalog.Of("txt"))
	w.app.Finish(nil)
	w = visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.sees(words.LastSet, true)
	w.has("the start", "1 x TXT, 1 MB")
}

// TestTurningItOffStopsTheOpening turns the switch off while the set is still on its way to the
// screen. Somebody who does not want it back does not get it.
func TestTurningItOffStopsTheOpening(t *testing.T) {
	for _, off := range []bool{true, false} {
		file := holdsSet(t, aSetOfTwo, 0)
		letGo := keepsWaiting(t, file)
		w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
		if off {
			w.leftOff()
		}
		letGo()
		if !off {
			// The canary: the set was on its way.
			w.sees(words.LastSet, true)
			continue
		}
		w.waits("the switch in the file", func() bool { return !keptIn(t, file).Resume })
		for range 20 {
			time.Sleep(20 * time.Millisecond)
			w.does(w.Settle())
		}
		if w.Sees(words.LastSet) || !w.Sees(words.GalleryTitle) {
			t.Errorf("the switch is off, and the set is there: %v", w.names())
		}
	}
}
