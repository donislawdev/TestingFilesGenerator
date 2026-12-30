package guard

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/preferences"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// allowedIn is somebody at the settings who let assistants read, make files, and work in a
// folder.
func allowedIn(t *testing.T) (w *visit, open string) {
	t.Helper()
	open = t.TempDir()
	w = newVisit(t, t.TempDir(), settingsWindow)
	if err := w.app.Assistants.Save(assistants.Settings{Read: true, Act: true, Folders: []string{open}}); err != nil {
		t.Fatal(err)
	}
	w.does(w.Press(words.PlaceSettings))
	w.sees(text.AssistantsMayAct(), true)
	return w, open
}

// TestARefusedFolderKeepsNoPermissionAlive presses three things while the first one is still
// on its way to the disk: a folder that is taken, one that is refused, and reading off. The
// last one counts, and the reason of the refusal is there all the same.
func TestARefusedFolderKeepsNoPermissionAlive(t *testing.T) {
	w, _ := allowedIn(t)
	letGo := w.holdsPermissions()
	for _, folder := range []string{t.TempDir(), filepath.Dir(w.app.Assistants.Path())} {
		w.desk.folder = folder
		w.does(w.Press(text.ButtonAddFolder()))
	}
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	if set, err := w.app.Assistants.Load(); err != nil || !set.Read {
		t.Fatalf("the file was changed before it was let go of: %+v, %v", set, err)
	}
	letGo()
	w.idle()
	set, err := w.app.Assistants.Load()
	if err != nil || set.Read || set.Act || len(set.Folders) != 2 {
		t.Errorf("reading was taken away, and the file says %+v: %v", set, err)
	}
	w.sees(words.PermissionNotSaved, true)
	w.sees("it holds the file with these permissions", true)
}

func (w *visit) holdsPermissions() (letGo func()) {
	return keepsWaiting(w.t, ownfile.At(w.app.Assistants.Path()))
}

// TestALostPermissionIsToldAnywhere takes a folder away and goes to another screen, while
// something damages the file. The file stays as it is, and the person hears of it there.
func TestALostPermissionIsToldAnywhere(t *testing.T) {
	const damaged = "{ somebody was here"
	for _, sound := range []bool{true, false} {
		w, open := allowedIn(t)
		letGo := w.holdsPermissions()
		w.does(w.Press("close " + open))
		w.does(w.Press(words.PlaceCreate))
		if !sound {
			writeOrFail(t, w.app.Assistants.Path(), []byte(damaged))
		}
		letGo()
		w.idle()
		if told := w.heard(words.PermissionNotSaved); (told == 0) != sound {
			t.Errorf("a sound file: %v, and the person was told %d times: %v", sound, told, w.Heard())
		}
		if sound {
			if set, err := w.app.Assistants.Load(); err != nil || len(set.Folders) != 0 || !set.Act {
				t.Errorf("the folder was taken away, and the file says %+v: %v", set, err)
			}
			continue
		}
		if got := string(mustRead(t, w.app.Assistants.Path())); got != damaged {
			t.Errorf("a file nobody can read was written over with %s", got)
		}
		// Back at the settings it still stands there, after the file was read once more.
		w.does(w.Press(words.PlaceSettings))
		w.sees(words.PermissionNotSaved, true)
	}
}

// TestADamagedPermissionIsNotCalledUnsaved opens the settings of somebody who changed
// nothing.
func TestADamagedPermissionIsNotCalledUnsaved(t *testing.T) {
	w := newVisit(t, t.TempDir(), settingsWindow)
	writeOrFail(t, w.app.Assistants.Path(), []byte("{"))
	w.does(w.Press(words.PlaceSettings))
	w.sees(words.PermissionUnread, true)
	w.sees(words.PermissionNotSaved, false)
	// Given again, it counts, and nothing is wrong any more.
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	w.sees(text.AssistantsNoFolder(), true)
	w.sees(words.PermissionUnread, false)
}

// TestOneChoiceLeavesTheRestOfTheLook has a size of a newer program in the file, and two
// windows that are open at once.
func TestOneChoiceLeavesTheRestOfTheLook(t *testing.T) {
	file, _ := everythingKept(t, map[string]string{"interface_size": "133"})
	first, second := inSettings(t, t.TempDir(), file, settingsWindow), inSettings(t, t.TempDir(), file, settingsWindow)
	first.does(first.Press("look-midnight"))
	first.app.Finish(nil)
	second.desk.Choose(kept.WithText(150))
	second.app.Finish(nil)
	now, err := kept.Read(file)
	if err != nil || now.Theme != "midnight" || now.Whole != 133 || now.Text != 150 {
		t.Errorf("a theme and a text size were chosen, and the file has %+v: %v", now.Look, err)
	}
	// The canary: the size is chosen as well, and then the one of the newer program goes.
	second.desk.Choose(kept.InSize(100))
	second.app.Finish(nil)
	if now, err = kept.Read(file); err != nil || now.Whole != 0 || now.Theme != "midnight" {
		t.Errorf("the usual size was chosen, and the file has %+v: %v", now.Look, err)
	}
}

// TestForgottenIsSaidOnceItIsSo clears a sound file and a damaged one.
func TestForgottenIsSaidOnceItIsSo(t *testing.T) {
	for _, sound := range []bool{true, false} {
		file, _ := everythingKept(t, nil)
		if !sound {
			writeOrFail(t, file.Path(), []byte("{"))
		}
		w := inSettings(t, t.TempDir(), file, settingsWindow)
		told := w.heard(words.SettingsUnusable)
		if (told == 0) != sound {
			t.Fatalf("a sound file: %v, and at the start the person heard %v", sound, w.Heard())
		}
		w.does(w.Press(words.ForgetAll))
		w.does(w.Press(words.ForgetYes))
		if sound {
			w.waits("word that it is forgotten", func() bool { return w.heard(words.ForgottenBody) == 1 })
			continue
		}
		w.waits("word that it is not", func() bool { return w.heard(words.SettingsUnusable) == told+1 })
		if w.heard(words.ForgottenBody) != 0 || string(mustRead(t, file.Path())) != "{" {
			t.Errorf("the file is as it was, and the person heard %v", w.Heard())
		}
	}
}

// TestForgettingTakesTheMemoryLimitOff sets files up under a limit, and copies their command
// before and after everything is forgotten.
func TestForgettingTakesTheMemoryLimitOff(t *testing.T) {
	file, _ := everythingKept(t, nil)
	w := visitWith(t, t.TempDir(), file, settingsWindow)
	w.picks(catalog.Of("txt"))
	w.sees(words.CreateMany(10), true)
	limited := func() bool {
		had := len(w.desk.copied)
		w.does(w.Press(text.ButtonCopyCommand()))
		w.waits("the command", func() bool { return len(w.desk.copied) > had })
		return strings.Contains(w.desk.copied[had], "--memory")
	}
	if !limited() {
		t.Fatalf("the limit of the settings is not in %v", w.desk.copied)
	}
	w.does(w.Press(words.PlaceSettings))
	w.does(w.Press(words.ForgetAll))
	w.does(w.Press(words.ForgetYes))
	w.does(w.Press(words.PlaceCreate))
	if limited() {
		t.Errorf("the limit is forgotten, and the command is %s", w.desk.copied[len(w.desk.copied)-1])
	}
}

// TestFilesAskedForAreMadeWhateverScreenIsOpen presses the button of a preset before it is
// known what its settings come to, and goes away at once: to look at the results, or to
// change the memory, which works everything out anew. A change of the preset ends the wait.
func TestFilesAskedForAreMadeWhateverScreenIsOpen(t *testing.T) {
	for name, row := range map[string]struct {
		then func(*visit)
		made int
	}{
		"to the results":       {func(w *visit) { w.does(w.Press(words.PlaceResults)) }, 3},
		"to change the memory": {func(w *visit) { w.does(w.Press(words.PlaceSettings)); w.does(w.Press(text.MemoryWayOff())) }, 3},
		"another limit":        {func(w *visit) { w.does(w.Type(limitOfIt, "50 KB")); w.does(w.Press(words.PlaceResults)) }, 0},
	} {
		synctest.Test(t, func(t *testing.T) {
			folder := t.TempDir()
			w := newVisit(t, folder, settingsWindow)
			w.opensPreset("size-boundaries")
			w.does(w.Type(spreadOfIt, "1B"))
			w.does(w.Type(limitOfIt, "40 KB"))
			w.does(w.Press("make"))
			row.then(w)
			if w.desk.busy {
				t.Fatalf("%s: the files were begun before anybody left", name)
			}
			// Long enough for the settings to be worked out, and for a run to begin.
			for range 1000 {
				w.does(w.Settle())
				synctest.Wait()
				if w.desk.busy {
					break
				}
				time.Sleep(2 * time.Millisecond)
			}
			w.idle()
			made := 0
			for _, file := range filesIn(t, folder) {
				if filepath.Ext(file) == ".pdf" {
					made++
				}
			}
			if made != row.made {
				t.Errorf("%s: %d files were made, not %d", name, made, row.made)
			}
		})
	}
}

// TestAnExampleIsConfirmedByPressingIt presses the server that is on already, because it is
// the one the person has.
func TestAnExampleIsConfirmedByPressingIt(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensPreset("server-limits")
	w.sees(words.OursTitle, true)
	if on, err := w.Find("nginx"); err != nil || !on.On {
		t.Fatalf("the example is not chosen: %+v, %v", on, err)
	}
	w.does(w.Press("nginx"))
	w.sees(words.OursTitle, false)
	if on, err := w.Find("nginx"); err != nil || !on.On {
		t.Errorf("the example was confirmed, and is not chosen any more: %+v, %v", on, err)
	}
}
