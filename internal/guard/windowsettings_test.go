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

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/preferences"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

const scrollOfSettings = "scroll-settings"

// settingsWindow is high enough for the whole screen of settings.
var settingsWindow = size{1360, 2400, 1}

// inSettings is somebody who opened the settings and waits until the permissions are read.
func inSettings(t *testing.T, folder string, file ownfile.File, s size) *visit {
	t.Helper()
	w := visitWith(t, folder, file, s)
	w.does(w.Press(words.PlaceSettings))
	w.waits("the permissions", func() bool { return !w.Sees(words.PermissionReading) })
	return w
}

// waits lets the window work until something holds.
func (w *visit) waits(what string, holds func() bool) {
	w.t.Helper()
	for end := time.Now().Add(30 * time.Second); !holds(); time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		if time.Now().After(end) {
			w.t.Fatalf("after 30 seconds there is still no %s. Heard: %v", what, w.Heard())
		}
	}
}

func newFile(t *testing.T) ownfile.File {
	t.Helper()
	return ownfile.At(filepath.Join(t.TempDir(), "settings", kept.FileName))
}

// TestTheSettingsFitTheWindow rolls down the settings in each size of the window, with
// everything open that can be, and goes round them with the keyboard.
func TestTheSettingsFitTheWindow(t *testing.T) {
	open := t.TempDir()
	for _, s := range []size{{1080, 640, 1}, {1216, 700, 1}, {1360, 860, 1}, {1920, 1040, 1}, {1080, 640, 1.5}} {
		w := inSettings(t, t.TempDir(), newFile(t), s)
		if err := w.app.Assistants.Save(assistants.Settings{Read: true, Act: true, Folders: []string{open}}); err != nil {
			t.Fatal(err)
		}
		// Somebody comes back to the screen, and the terminal has changed the file.
		w.does(w.Press(words.PlaceCreate))
		w.does(w.Press(words.PlaceSettings))
		w.waits("folder in the list", func() bool { _, there := w.Tree().Lookup("close " + open); return there })
		w.does(w.Reach(scrollOfSettings, text.MemoryWayCustom()))
		w.does(w.Press(text.MemoryWayCustom()))
		w.does(w.Roll(scrollOfSettings, -1e6))
		looked := 0
		w.rollsDown(scrollOfSettings, func() {
			looked++
			for _, said := range outOfPlace(w.Tree(), s) {
				t.Errorf("window of %v: %s", s, said)
			}
		})
		if looked < 2 {
			t.Fatalf("window of %v: the settings were not rolled down, so their end was not looked at", s)
		}
		// From the end of the page the keyboard would come to a box from under it, and the
		// name over the box, with its help, stays out of view then.
		w.does(w.Roll(scrollOfSettings, -1e6))
		w.reachesAll(20)
	}
	theLookNoticesWhatIsOutOfPlace(t)
}

// TestOpeningTheSettingsWritesNothing looks at the settings and closes the window.
func TestOpeningTheSettingsWritesNothing(t *testing.T) {
	file := newFile(t)
	w := inSettings(t, t.TempDir(), file, settingsWindow)
	w.app.Finish(nil)
	for _, path := range []string{file.Path(), w.app.Assistants.Path()} {
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s was written: %v", filepath.Base(path), err)
		}
	}
	// The canary: one press writes the file.
	w = inSettings(t, t.TempDir(), file, settingsWindow)
	w.does(w.Press("look-midnight"))
	w.app.Finish(nil)
	if _, err := os.Stat(file.Path()); err != nil {
		t.Errorf("a theme was chosen, and there is no file: %v", err)
	}
}

// TestWhatIsChosenIsThereNextTime chooses a theme, sizes, the memory and a folder, and
// comes back in another window.
func TestWhatIsChosenIsThereNextTime(t *testing.T) {
	file, folder := newFile(t), filepath.Join(t.TempDir(), "chosen by hand")
	w := inSettings(t, t.TempDir(), file, settingsWindow)
	w.does(w.Press("look-midnight"))
	w.app.Looked(kept.InSize(125), kept.WithText(110))
	w.does(w.Press(text.MemoryWayCustom()))
	w.does(w.Type(kit.ControlOf(preferences.KeyMemorySize), "3 GB"))
	w.does(w.Press(words.PlaceCreate))
	w.picks(catalog.Of("txt"))
	w.sees(words.CreateMany(1), true)
	w.desk.folder = folder
	w.does(w.Press("folder"))
	stood := kept.Window{Width: 1500, Height: 950, Maximised: true}
	w.app.Finish(&stood)

	next := inSettings(t, t.TempDir(), file, settingsWindow)
	// A size somebody wrote by hand, which there is none of, counts as the usual one.
	if odd := (kept.Look{Whole: 95, Text: 115}).Known(kit.WholeSizes, kit.TextSizes); odd != (kept.Look{Whole: 100}) {
		t.Errorf("sizes there are none of count as %+v", odd)
	}
	want := kept.Look{Theme: "midnight", Whole: 125, Text: 110, Window: stood}
	if now := next.app.Look(); now != want {
		t.Errorf("the next window looks like %+v, not like %+v", now, want)
	}
	if box, err := next.Find(kit.ControlOf(preferences.KeyMemorySize)); err != nil || box.Value != "3gb" {
		t.Errorf("the memory is %q (%v), and 3 GB was chosen", box.Value, err)
	}
	next.does(next.Press(words.PlaceCreate))
	next.picks(catalog.Of("txt"))
	next.sees(filepath.Base(folder), true)
	next.app.Finish(nil)
	if now, err := kept.Read(file); err != nil || now.Look != want {
		t.Errorf("a window that was only looked at left %+v: %v", now, err)
	}
}

// TestForgettingClearsWhatTheWindowRemembers presses the button, says no, says yes, and
// closes the window. Nothing comes back with the next one, the size of the window among it.
func TestForgettingClearsWhatTheWindowRemembers(t *testing.T) {
	file, _ := everythingKept(t, nil)
	w := inSettings(t, t.TempDir(), file, settingsWindow)
	w.does(w.Press(words.ForgetAll))
	w.does(w.Press(words.ForgetNo))
	w.sees(words.ForgetAsk, false)
	if now, err := kept.Read(file); err != nil || now.Theme != "plum" {
		t.Fatalf("the answer that keeps it left %+v: %v", now, err)
	}
	w.does(w.Press(words.ForgetAll))
	w.does(w.Press(words.ForgetYes))
	w.sees(words.ForgetAsk, false)
	if now := w.desk.Chosen(); now.Theme != "" || now.Whole != 100 || now.Text != 0 {
		t.Errorf("the window still looks like %+v", now)
	}
	if limit, err := w.Find(text.MemoryWayAuto()); err != nil || !limit.On {
		t.Errorf("the memory is not Automatic again: %+v, %v", limit, err)
	}
	w.app.Finish(&kept.Window{Width: 1000, Height: 700})
	now, err := kept.Read(file)
	if err != nil || now.Look != (kept.Look{}) || len(now.Favorites) != 0 || now.Folder != "" || now.Memory != "" {
		t.Errorf("the next window remembers %+v: %v", now, err)
	}
	if now.Days != 7 {
		t.Errorf("the count of days is %d, so support could be asked for twice", now.Days)
	}
}

// TestAnUnreadableSettingIsNamedAndStays opens a file with a memory nobody can read.
func TestAnUnreadableSettingIsNamedAndStays(t *testing.T) {
	file, _ := everythingKept(t, map[string]string{"memory": `"lots"`})
	w := inSettings(t, t.TempDir(), file, settingsWindow)
	if w.heard(words.UnreadMember("memory", `"lots"`)) != 1 {
		t.Errorf("nobody is told what cannot be read: %v", w.Heard())
	}
	w.sees(words.SettingsUnread, true)
	w.does(w.Press("look-dark"))
	w.sees(words.SettingsUnread, true)
	// Gone at once: nothing else on the screen is touched in between.
	w.does(w.Press(text.MemoryWayOff()))
	w.sees(words.SettingsUnread, false)
	w.app.Finish(nil)
	if now, err := kept.Read(file); err != nil || now.Memory != "off" || len(now.Unread) != 0 {
		t.Errorf("chosen anew, the file has %+v: %v", now, err)
	}
}

// TestTheMemoryLimitWorksFromTheNextRun gives runs far too little memory, sees one refused,
// and sees the same one begin once the choice is Automatic again.
func TestTheMemoryLimitWorksFromTheNextRun(t *testing.T) {
	folder, file := t.TempDir(), newFile(t)
	w := inSettings(t, folder, file, size{1360, 1300, 1})
	inTheFile := func(what string, holds func(core.Memory) bool) {
		w.waits(what, func() bool {
			now, err := kept.Read(file)
			return err == nil && holds(now.MemoryLimit())
		})
	}
	w.does(w.Press(text.MemoryWayCustom()))
	box := kit.ControlOf(preferences.KeyMemorySize)
	w.does(w.Type(box, "3 GB"))
	inTheFile("3 GB in the file", func(m core.Memory) bool { return m.Bytes() == 3<<30 })
	w.does(w.Type(box, "lots"))
	if now, err := w.Find(box); err != nil || !now.Wrong {
		t.Errorf("a size nobody can read is taken: %+v, %v", now, err)
	}
	// The card says that runs use Automatic without a size, so that is what they use.
	w.sees(words.MemoryOwnSays, true)
	inTheFile("Automatic in the file", core.Memory.IsAuto)
	w.does(w.Type(box, "1 KB"))
	w.does(w.Press(words.PlaceCreate))
	// The plan is weighed for certain after 4096 files, and once more after as many again.
	// They are few and quick ones, because this shares a machine with the other guards on
	// CI: 20 000 AVIF files took 31 s there under the race detector, and then 38 s
	// (2026-12-30).
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "10000"))
	w.does(w.Type(howLarge, "20 KB"))
	w.sees(words.CreateMany(10000), true)
	w.does(w.Press("make"))
	w.sees(words.SeeWhy, true)
	w.does(w.Press(words.SeeWhy))
	w.sees("the memory setting of this run gives it 1.0 KB", true)
	if made := filesIn(t, folder); len(made) != 0 {
		t.Errorf("a refused run made %v", made)
	}
	w.does(w.Press(words.PlaceSettings))
	w.does(w.Press(text.MemoryWayAuto()))
	w.does(w.Press(words.PlaceCreate))
	w.sees(words.CreateMany(10000), true)
	time.Sleep(700 * time.Millisecond) // Two presses closer together are one.
	w.does(w.Press("make"))
	w.sees("Creating file ", true)
	// Texts may all be there before the button is found.
	w.hits("Escape")
	w.idle()
}

// TestPermissionsAreWhatTheFileSays turns assistants on, opens a folder to them and takes
// it back. After each press the screen and the file say the same.
func TestPermissionsAreWhatTheFileSays(t *testing.T) {
	w := inSettings(t, t.TempDir(), newFile(t), settingsWindow)
	allowed := func() assistants.Settings {
		t.Helper()
		w.waits("end of the writing", func() bool { return !w.desk.busy })
		set, err := w.app.Assistants.Load()
		if err != nil {
			t.Fatal(err)
		}
		return set
	}
	if _, there := w.Tree().Lookup(kit.ControlOf(preferences.KeyAct)); there {
		t.Error("assistants can be let to make files before they may read any")
	}
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	if now := allowed(); !now.Read || now.Act {
		t.Fatalf("reading was allowed, and the file says %+v", now)
	}
	w.sees(text.AssistantsNoFolder(), true)
	w.does(w.Press(kit.ControlOf(preferences.KeyAct)))
	if now := allowed(); !now.Act {
		t.Errorf("making files was allowed, and the file says %+v", now)
	}

	w.desk.folder = filepath.Dir(w.app.Assistants.Path())
	w.does(w.Press(text.ButtonAddFolder()))
	if now := allowed(); len(now.Folders) != 0 {
		t.Errorf("the folder with the permissions is open: %+v", now)
	}
	w.sees("it holds the file with these permissions", true)
	w.desk.folder = t.TempDir()
	w.does(w.Press(text.ButtonAddFolder()))
	if now := allowed(); len(now.Folders) != 1 {
		t.Errorf("a folder was opened, and the file says %+v", now)
	}
	w.sees(text.AssistantsMayAct(), true)
	w.sees("it holds the file with these permissions", false)
	w.does(w.Press(text.ButtonTakeOffList()))
	if now := allowed(); len(now.Folders) != 0 || !now.Act {
		t.Errorf("the folder was taken back, and the file says %+v", now)
	}
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	if now := allowed(); now.Read || now.Act {
		t.Errorf("everything was taken back, and the file says %+v", now)
	}
}

// TestTheSetupOfAnAssistantCanBeCopied presses the button for the first assistant on a
// computer that has tfg. On one without it there is nothing to connect, and a person is
// told so.
func TestTheSetupOfAnAssistantCanBeCopied(t *testing.T) {
	has := t.TempDir()
	program := filepath.Join(has, commandline.Name)
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	writeOrFail(t, program, []byte("only its place is asked for"))
	if err := os.Chmod(program, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", has)
	w := inSettings(t, t.TempDir(), newFile(t), settingsWindow)
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	w.waits("setup", func() bool { return w.Sees(words.SetUpTitle) })
	w.does(w.Press(text.ButtonCopySetup()))
	setup, found := preferences.Setup(preferences.Setups()[0].Value)
	if !found {
		t.Fatalf("tfg is in %s, and is not found there", has)
	}
	w.waits("copy", func() bool { return len(w.desk.copied) > 0 })
	if !slices.Equal(w.desk.copied, []string{setup}) || !strings.Contains(setup, assistants.Command) {
		t.Errorf("%v was copied, not %q", w.desk.copied, setup)
	}
	t.Setenv("PATH", t.TempDir())
	w.does(w.Press(text.ButtonCopySetup()))
	w.waits("word about tfg", func() bool { return w.heard(text.AssistantWithoutTfg()) == 1 })
	if len(w.desk.copied) != 1 {
		t.Errorf("without tfg there is still copied %q", w.desk.copied)
	}
}

// inTheWayOfPermissions keeps a permission from being saved: a folder that is not empty
// stands where the file should be.
func (w *visit) inTheWayOfPermissions() {
	w.t.Helper()
	path := w.app.Assistants.Path()
	if err := os.Mkdir(path, 0o700); err != nil {
		w.t.Fatal(err)
	}
	writeOrFail(w.t, filepath.Join(path, "somebody's"), nil)
}

// staysToSayIt waits for the window that was asked to close to say why it did not.
func (w *visit) staysToSayIt() {
	w.t.Helper()
	w.waits("word about the permission", func() bool { return w.heard(words.PermissionKeptOpen) == 1 })
	if w.desk.closed {
		w.t.Error("the window closed although the permission was not saved")
	}
}

// TestClosingWaitsForAPermission closes the window while another program holds the file, and
// once more where a permission cannot be saved at all. That one keeps the window open once,
// because somebody who took a permission away has to know that it is still given.
func TestClosingWaitsForAPermission(t *testing.T) {
	w := inSettings(t, t.TempDir(), newFile(t), settingsWindow)
	letGo := keepsWaiting(t, ownfile.At(w.app.Assistants.Path()))
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	w.app.AskToClose()
	for range 50 {
		w.does(w.Settle())
		time.Sleep(2 * time.Millisecond)
	}
	if w.desk.closed || !w.desk.busy {
		t.Fatal("the window closed before the permission was written")
	}
	letGo()
	w.waits("closed window", func() bool { return w.desk.closed })
	if set, err := w.app.Assistants.Load(); err != nil || !set.Read {
		t.Errorf("the window is closed and the file says %+v: %v", set, err)
	}

	// The file is held until the window was asked to close. Refused before that, the
	// permission would be told of on the screen, and the window would rightly go.
	w = inSettings(t, t.TempDir(), newFile(t), settingsWindow)
	letGo = keepsWaiting(t, ownfile.At(w.app.Assistants.Path()))
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	w.app.AskToClose()
	w.inTheWayOfPermissions()
	letGo()
	w.staysToSayIt()
	w.app.AskToClose()
	w.waits("closed window", func() bool { return w.desk.closed })

	// Files somebody starts in that moment are asked about before the window goes.
	w = inSettings(t, t.TempDir(), newFile(t), settingsWindow)
	letGo = keepsWaiting(t, ownfile.At(w.app.Assistants.Path()))
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	w.app.AskToClose()
	w.does(w.Press(words.PlaceCreate))
	w.makesForLong(1, 0)
	letGo()
	w.sees(words.CloseAsk, true)
	if w.desk.closed {
		t.Error("the window closed over a run")
	}
	w.does(w.Press(words.CloseYes))
	w.waits("closed window", func() bool { return w.desk.closed })
}

// TestStoppingARunIsNoAnswerAboutAPermission says yes to stopping the run while a
// permission is on its way to the disk, which then cannot be saved. The window stays to say
// so, and tools answer and files are made again as if nobody had closed it.
func TestStoppingARunIsNoAnswerAboutAPermission(t *testing.T) {
	w := inSettings(t, t.TempDir(), newFile(t), settingsWindow)
	d := w.opensTool("checksum")
	w.fills(d, map[string]string{"file": aFileOf(t, "abc")})
	w.answers()
	w.does(w.Press(words.PlaceCreate))
	w.makesForLong(1, 0)
	w.does(w.Press(words.PlaceSettings))
	letGo := keepsWaiting(t, ownfile.At(w.app.Assistants.Path()))
	w.does(w.Press(kit.ControlOf(preferences.KeyRead)))
	w.app.AskToClose()
	w.sees(words.CloseAsk, true)
	w.does(w.Press(words.CloseYes))
	// A tool would not run any more, so what it answered before is not let go of for it.
	w.opensTool(d.ID)
	w.hits(keyOfMake)
	w.sees(words.SeeAnswer, true)
	w.inTheWayOfPermissions()
	letGo()
	w.staysToSayIt()

	w.opensTool(d.ID)
	w.answers()
	w.sees(abcSHA256, true)
	w.does(w.Press(words.PlaceCreate))
	w.does(w.Press("make"))
	w.sees("Creating file ", true)
	w.app.AskToClose()
	w.sees(words.CloseAsk, true)
	w.does(w.Press(words.CloseYes))
	w.waits("closed window", func() bool { return w.desk.closed })
}
