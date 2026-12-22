package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
)

// preferencesScreen is the Preferences screen of a window that was just opened.
func preferencesScreen(t *testing.T) (*fakeHost, fyne.CanvasObject) {
	t.Helper()
	host := newFakeHost(t)
	window.Open(host)
	return host, selectTab(t, host.content, text.TabPreferences())
}

// allowedNow is what a server started now would read, the file asked again once
// the window has written every press.
func allowedNow(t *testing.T, host *fakeHost) assistants.Settings {
	t.Helper()
	join(host)
	set, err := host.assistants.Load()
	if err != nil {
		t.Fatalf("the permission file cannot be used: %v", err)
	}
	return set
}

// TestTheWindowGivesAndTakesBackWhatAssistantsMayDo goes through the section the
// way a person would, and after every press reads the file a server reads.
// Opening the window must write nothing: a person who only looked has not
// allowed anything.
func TestTheWindowGivesAndTakesBackWhatAssistantsMayDo(t *testing.T) {
	host, prefs := preferencesScreen(t)
	read, act := checkNamed(prefs, text.FieldAssistantsRead()), checkNamed(prefs, text.FieldAssistantsAct())
	if read == nil || act == nil {
		t.Fatalf("the switches are not on the screen:\n%s", textIn(prefs))
	}
	says := func(what, sentence string, want assistants.Settings) {
		t.Helper()
		got := allowedNow(t, host)
		if got.Read != want.Read || got.Act != want.Act || !slices.Equal(got.Folders, want.Folders) {
			t.Errorf("%s: the file allows %+v and not %+v", what, got, want)
		}
		if read.Checked != want.Read || act.Checked != want.Act || act.Disabled() == want.Read {
			t.Errorf("%s: the switches say read %v, make %v (held %v) for %+v", what, read.Checked, act.Checked, act.Disabled(), want)
		}
		if on := textIn(prefs); !strings.Contains(on, sentence) {
			t.Errorf("%s: the screen does not say %q:\n%s", what, sentence, on)
		}
	}
	if _, err := os.Stat(host.assistants.Path()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("opening the window left a permission file: %v", err)
	}
	says("a new window", text.AssistantsOff(), assistants.Settings{})

	read.SetChecked(true)
	says("reading allowed", text.AssistantsNoFolder(), assistants.Settings{Read: true})
	folder := t.TempDir()
	host.picked = folder
	press(t, prefs, text.ButtonAddFolder())
	says("a folder added", text.AssistantsMayRead(), assistants.Settings{Read: true, Folders: []string{folder}})
	if on := textIn(prefs); !strings.Contains(on, folder) {
		t.Errorf("the folder is not on the screen:\n%s", on)
	}
	act.SetChecked(true)
	says("making files allowed", text.AssistantsMayAct(), assistants.Settings{Read: true, Act: true, Folders: []string{folder}})

	// Forget is about what the window keeps, and says beside itself that it
	// leaves this alone.
	host.Remembered().RememberDirectory(folder)
	host, prefs = reopened(t, host)
	read, act = checkNamed(prefs, text.FieldAssistantsRead()), checkNamed(prefs, text.FieldAssistantsAct())
	press(t, prefs, text.ButtonForget())
	says("Forget pressed", text.AssistantsMayAct(), assistants.Settings{Read: true, Act: true, Folders: []string{folder}})

	read.SetChecked(false)
	says("reading taken back", text.AssistantsOff(), assistants.Settings{Folders: []string{folder}})
	read.SetChecked(true)
	says("reading allowed again", text.AssistantsMayRead(), assistants.Settings{Read: true, Folders: []string{folder}})
	press(t, prefs, text.ButtonTakeOffList())
	says("the folder taken off the list", text.AssistantsNoFolder(), assistants.Settings{Read: true})
	if _, err := os.Stat(folder); err != nil {
		t.Errorf("taking a folder off the list did something to the folder: %v", err)
	}
}

// reopened is a second window over what the first one kept.
func reopened(t *testing.T, before *fakeHost) (*fakeHost, fyne.CanvasObject) {
	t.Helper()
	host := newFakeHost(t)
	host.kept, host.assistants = before.kept, before.assistants
	window.Open(host)
	return host, selectTab(t, host.content, text.TabPreferences())
}

// TestTheWindowShowsWhatTheCommandLineAllowed changes the file behind the window,
// the way tfg mcp allow does, and comes back to the screen. A switch that says
// off while an assistant can write is the worst thing this section could show,
// and one press must not undo what the command line opened.
func TestTheWindowShowsWhatTheCommandLineAllowed(t *testing.T) {
	host, prefs := preferencesScreen(t)
	first, second := t.TempDir(), t.TempDir()
	if err := host.assistants.Save(assistants.Settings{Read: true, Folders: []string{first}}); err != nil {
		t.Fatal(err)
	}
	selectTab(t, host.content, text.TabTools())
	selectTab(t, host.content, text.TabPreferences())
	read, act := checkNamed(prefs, text.FieldAssistantsRead()), checkNamed(prefs, text.FieldAssistantsAct())
	if on := textIn(prefs); !read.Checked || act.Checked || !strings.Contains(on, first) {
		t.Fatalf("back on the screen, reading is shown as %v and writing as %v:\n%s", read.Checked, act.Checked, on)
	}

	// Written again while the screen is in front, then a press on the screen.
	if err := host.assistants.Save(assistants.Settings{Read: true, Folders: []string{first, second}}); err != nil {
		t.Fatal(err)
	}
	act.SetChecked(true)
	if got := allowedNow(t, host); !got.Act || !slices.Equal(got.Folders, []string{first, second}) {
		t.Errorf("one press over a file the command line wrote left %+v", got)
	}

	// A file nobody can use allows nothing, says why, and one press mends it.
	writeSettings(t, host.assistants, `{"schema":1,"read":true,"act":true,`)
	_, why := host.assistants.Load()
	if why == nil {
		t.Fatal("the canary: a file cut in the middle is taken as whole")
	}
	selectTab(t, host.content, text.TabTools())
	selectTab(t, host.content, text.TabPreferences())
	if on := textIn(prefs); read.Checked || act.Checked || !strings.Contains(on, text.Refusal(why, "")) {
		t.Errorf("a file nobody can use shows reading %v, writing %v:\n%s", read.Checked, act.Checked, on)
	}
	read.SetChecked(true)
	if got := allowedNow(t, host); !got.Read || got.Act || len(got.Folders) > 0 {
		t.Errorf("a press over a file nobody can use left %+v", got)
	}
}

// TestAFolderNotToGiveIsRefusedInTheWindow picks folders the section must not
// open, one a person closed the picker on, and one nobody can write down.
func TestAFolderNotToGiveIsRefusedInTheWindow(t *testing.T) {
	host, prefs := preferencesScreen(t)
	if err := os.MkdirAll(filepath.Dir(host.assistants.Path()), 0o700); err != nil {
		t.Fatal(err)
	}
	refused := filepath.Dir(host.assistants.Path())
	_, why := host.assistants.Folder(refused)
	if why == nil {
		t.Fatal("the canary: the folder with the permission file is one to give")
	}
	host.picked = refused
	press(t, prefs, text.ButtonAddFolder())
	join(host)
	if on := textIn(prefs); !strings.Contains(on, text.Refusal(why, text.FieldAssistantsFolders())) {
		t.Errorf("the screen does not say why the folder was refused:\n%s", on)
	}
	if got := allowedNow(t, host); len(got.Folders) > 0 {
		t.Errorf("a refused folder was opened: %v", got.Folders)
	}
	host.picked = ""
	press(t, prefs, text.ButtonAddFolder())
	if got := allowedNow(t, host); len(got.Folders) > 0 {
		t.Errorf("a picker nobody answered opened %v", got.Folders)
	}
	host.picked = t.TempDir()
	press(t, prefs, text.ButtonAddFolder())
	if got := allowedNow(t, host); !slices.Equal(got.Folders, []string{host.picked}) {
		t.Errorf("the canary: an ordinary folder gave %v", got.Folders)
	}

	// The file cannot be written, because a file stands where its folder goes.
	blocked := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	host = newFakeHost(t)
	host.assistants = assistants.At(filepath.Join(blocked, "assistants.json"))
	window.Open(host)
	prefs = selectTab(t, host.content, text.TabPreferences())
	read := checkNamed(prefs, text.FieldAssistantsRead())
	read.SetChecked(true)
	join(host)
	_, why = host.assistants.Change(func(set assistants.Settings, _ error) (assistants.Settings, error) { return set, nil })
	if on := textIn(prefs); why == nil || read.Checked || !strings.Contains(on, text.Refusal(why, "")) {
		t.Errorf("a change that was not saved leaves the switch at %v, and the reason is %v:\n%s", read.Checked, why, on)
	}
}

// TestClosingTheWindowWaitsForThePermissionToBeWritten switches reading off and
// closes the window while another program holds the permission file. A window
// that went at once would leave assistants allowed for a person who has just
// seen the switch go off. Three presses wait here - the first is in hand at once,
// so two would not show one lost in between - and all have to be written.
func TestClosingTheWindowWaitsForThePermissionToBeWritten(t *testing.T) {
	host := newFakeHost(t)
	kept, goes := t.TempDir(), t.TempDir()
	if err := host.assistants.Save(assistants.Settings{Read: true, Act: true, Folders: []string{kept, goes}}); err != nil {
		t.Fatal(err)
	}
	letGo := holdTheTurn(t, host.assistants)
	window.Open(host)
	prefs := selectTab(t, host.content, text.TabPreferences())
	press(t, prefs, text.ButtonTakeOffList())
	checkNamed(prefs, text.FieldAssistantsRead()).SetChecked(false)
	checkNamed(prefs, text.FieldAssistantsAct()).SetChecked(false)
	if on := textIn(prefs); !strings.Contains(on, text.AssistantsSaving()) {
		t.Errorf("while the change waits, the screen does not say it is being saved:\n%s", on)
	}
	if set, err := host.assistants.Load(); err != nil || !set.Read || len(set.Folders) != 2 {
		t.Fatalf("the canary: with the turn taken the file was changed all the same: %+v, %v", set, err)
	}
	host.letGo = make(chan struct{})
	host.intercept()
	select {
	case <-host.letGo:
		t.Error("the window closed before the change was written")
	case <-time.After(200 * time.Millisecond):
	}
	letGo()
	set := allowedNow(t, host)
	if host.closed != 1 {
		t.Errorf("once the change was written the window was closed %d time(s)", host.closed)
	}
	if set.Read || set.Act || !slices.Equal(set.Folders, []string{kept}) {
		t.Errorf("the window closed and the file allows %+v", set)
	}
}

// TestAChangeThatWasNotSavedKeepsTheWindowOpen switches reading off and leaves at
// once, by the close button and by Restart now, while the change cannot be
// written. A window that went all the same would leave assistants allowed for a
// person who has just seen the switch go off. It stays, says why where it can be
// seen, and the next close is taken.
func TestAChangeThatWasNotSavedKeepsTheWindowOpen(t *testing.T) {
	for _, restart := range []bool{false, true} {
		w := test.NewWindow(nil)
		t.Cleanup(w.Close)
		host := newFakeHost(t)
		host.canvas = w.Canvas()
		if err := host.assistants.Save(assistants.Settings{Read: true}); err != nil {
			t.Fatal(err)
		}
		// A folder stands where the new file is written before it takes the
		// place of the old one.
		if err := os.MkdirAll(filepath.Join(core.SiblingPath(host.assistants.Path(), core.WritingMarker), "kept"), 0o700); err != nil {
			t.Fatal(err)
		}
		letGo := holdTheTurn(t, host.assistants)
		window.Open(host)
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 500))
		if checkNamed(tabNamed(t, host.content, text.TabPreferences()), text.FieldAssistantsRead()).Checked {
			t.Error("the permission was read while the window was starting, so a home folder slow to answer holds the start up")
		}
		prefs := selectTab(t, host.content, text.TabPreferences())
		read := checkNamed(prefs, text.FieldAssistantsRead())
		read.SetChecked(false)
		if restart {
			chooserUnder(t, prefs, text.FieldLanguage()).SetSelected(polishName(t))
			press(t, prefs, text.ButtonRestart())
		} else {
			selectTab(t, host.content, text.TabTools())
			host.intercept()
		}
		letGo()
		if set := allowedNow(t, host); !set.Read {
			t.Fatal("the canary: the change was written, so nothing here was refused")
		}
		tabs := tabsIn(host.content)
		if host.closed != 0 || host.restarts != 0 || tabs == nil || tabs.Selected().Text != text.TabPreferences() {
			t.Fatalf("restart %v: the change was not saved and the window was closed %d time(s) and asked for %d new one(s), with these tabs on show: %v",
				restart, host.closed, host.restarts, tabNames(host.content))
		}
		_, why := host.assistants.Change(func(set assistants.Settings, _ error) (assistants.Settings, error) { return set, nil })
		on := textIn(prefs)
		for _, sentence := range []string{text.Refusal(why, ""), text.AssistantsKeptOpen(), text.AssistantsNoFolder()} {
			if !strings.Contains(on, sentence) {
				t.Errorf("restart %v: the window that stayed does not say %q:\n%s", restart, sentence, on)
			}
		}
		if at := prefs.(*parts.Scroll).Offset.Y; !read.Checked || at <= 0 {
			t.Errorf("restart %v: the switch says %v for a permission that still stands, and the screen was moved by %.0f px to it", restart, read.Checked, at)
		}
		host.intercept()
		join(host)
		if host.closed != 1 || host.restarts != 0 {
			t.Errorf("restart %v: closed again, the window was closed %d time(s) and asked for %d new one(s)", restart, host.closed, host.restarts)
		}
	}
}

// TestTheSetupCopiedInTheWindowStartsTheTfgOfThisComputer presses Copy setup for
// every app on a computer with a tfg on PATH, and then on one with none.
func TestTheSetupCopiedInTheWindowStartsTheTfgOfThisComputer(t *testing.T) {
	bin := t.TempDir()
	name := "tfg"
	if runtime.GOOS == "windows" {
		name = "tfg.exe"
	}
	exe := filepath.Join(bin, name)
	if err := os.WriteFile(exe, []byte("not run"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	host, prefs := preferencesScreen(t)
	list := menuUnder(t, prefs, text.FieldAssistantApp())
	apps := assistants.Apps()
	if len(list.Options) != len(apps) {
		t.Fatalf("the list offers %v for %d apps", list.Options, len(apps))
	}
	for i, app := range apps {
		list.SetSelected(list.Options[i])
		how := text.Sentence(app.HowTo())
		if on := textIn(prefs); !strings.Contains(on, how) {
			t.Errorf("%s: before the press the screen does not say %q", app.ID, how)
		}
		press(t, prefs, text.ButtonCopySetup())
		join(host)
		want := app.Setup([]string{exe}, runtime.GOOS)
		if host.copied != want || !strings.Contains(want, "mcp") {
			t.Errorf("%s: the clipboard has\n%s\nand not\n%s", app.ID, host.copied, want)
		}
		if on := textIn(prefs); !strings.Contains(on, text.AssistantCopied(how)) {
			t.Errorf("%s: the screen does not say the text was copied:\n%s", app.ID, on)
		}
	}

	t.Setenv("PATH", t.TempDir())
	host.copied = ""
	press(t, prefs, text.ButtonCopySetup())
	join(host)
	if on := textIn(prefs); host.copied != "" || !strings.Contains(on, text.AssistantWithoutTfg()) {
		t.Errorf("with no tfg on this computer the clipboard has %q and the screen says:\n%s", host.copied, on)
	}
	if allowed := allowedNow(t, host); allowed.Read {
		t.Error("copying a setup allowed something")
	}
}

// holdTheTurn stands for another program in the middle of changing the
// permission. The file that says so is touched again and again, because one left
// alone for three seconds is taken for the file of a program that was killed,
// and a busy computer needs that long for a few lines of a test.
func holdTheTurn(t *testing.T, store assistants.Store) (letGo func()) {
	t.Helper()
	turn := store.Path() + ".lock"
	if err := os.WriteFile(turn, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	enough, over := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(over)
		for {
			select {
			case <-enough:
				return
			case now := <-time.After(100 * time.Millisecond):
				_ = os.Chtimes(turn, now, now)
			}
		}
	}()
	return func() {
		close(enough)
		<-over
		if err := os.Remove(turn); err != nil {
			t.Fatal(err)
		}
	}
}
