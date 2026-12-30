package guard

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/photofit"
)

const (
	formOfTool  = "scroll-tool"
	notesOfTool = "scroll-answer-notes"
	aDoubleTap  = 700 * time.Millisecond
	keyOfMake   = "Ctrl+Enter"
)

// opensTool goes to one of them the way a person does.
func (w *visit) opensTool(id string) tool.Descriptor {
	w.t.Helper()
	d, err := tool.Get(id)
	w.does(err)
	w.does(w.Press(words.PlaceTools))
	w.sees(words.PlaceTools, true)
	if w.Sees(words.BackToForm) {
		w.does(w.Press(words.BackToForm))
	}
	w.does(w.Roll("scroll-tools", -5000))
	w.does(w.Reach("scroll-tools", d.Title))
	w.does(w.Press(d.Title))
	w.sees(d.Question, true)
	return d
}

// fills types values into the boxes of the tool that is open. What is chosen from a list
// stays as it is.
func (w *visit) fills(d tool.Descriptor, boxes map[string]string) {
	w.t.Helper()
	for at, value := range boxes {
		if slices.ContainsFunc(d.Settings, func(p format.Property) bool { return p.Name == at && p.Kind == format.PropertyChoice }) {
			continue
		}
		w.does(w.Roll(formOfTool, -5000))
		w.does(w.Reach(formOfTool, kit.ControlOf(at)))
		w.does(w.Type(kit.ControlOf(at), value))
	}
}

// answers starts the tool that is open and waits for what it found.
func (w *visit) answers() {
	w.t.Helper()
	w.does(w.Press("make"))
	w.sees(words.BackToForm, true)
	// The buttons of an answer leave out the second press of a double click.
	time.Sleep(aDoubleTap)
}

// TestAToolIsUsedInTheWindow is a whole visit: a file chosen in the chooser of the system,
// the answer with all of it on the clipboard, the folder it is in, and another file, after
// which the answer says that it is about the one before.
func TestAToolIsUsedInTheWindow(t *testing.T) {
	in := t.TempDir()
	boxes := jobsOfTools["checksum-check"].put(t, in)
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	d := w.opensTool("checksum-check")
	w.sees(words.ChooseToStart(text.SettingLabel("checksum_file")), true)
	if act, err := w.Find("make"); err != nil || !act.Off {
		t.Fatalf("a tool without a file can be started: %+v (%v)", act, err)
	}
	w.desk.file = boxes["checksum_file"]
	w.does(w.Press(kit.ChooserOf("checksum_file", false)))
	w.sees(words.ToolReady, true)
	w.does(w.Press(text.ButtonCopyCommand()))
	w.waits("the command", func() bool { return len(w.desk.copied) == 1 })
	if line := w.desk.copied[0]; !strings.Contains(line, "tool "+d.ID) || !strings.Contains(line, "SHA256SUMS") {
		t.Errorf("the command that was copied is %s", line)
	}
	w.answers()
	if w.Sees("missing-24.txt") {
		t.Fatal("the screen shows the whole list, so the clipboard proves nothing")
	}
	w.does(w.Press(words.CopyAll))
	w.waits("the answer", func() bool { return len(w.desk.copied) == 2 })
	for _, wanted := range []string{"missing-00.txt", "missing-24.txt", text.ToolListDoesNotMatch("SHA256SUMS")} {
		if !strings.Contains(w.desk.copied[1], wanted) {
			t.Errorf("Copy all leaves out %q:\n%s", wanted, w.desk.copied[1])
		}
	}
	w.does(w.Press(words.OpenFolder))
	if !slices.Equal(w.desk.shown, []string{in}) {
		t.Errorf("Open folder leads to %q and not to %s", w.desk.shown, in)
	}
	w.does(w.Press(words.BackToForm))
	w.does(w.Type(kit.ControlOf("checksum_file"), filepath.Join(in, "another")))
	w.does(w.Press(words.SeeAnswer))
	w.sees(words.OlderAnswer, true)
}

// TestARefusalTakesThePlaceOfAnAnswer asks for the command of a form that is wrong while
// the answer to the one before stands on the screen.
func TestARefusalTakesThePlaceOfAnAnswer(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	d := w.opensTool("photo-fit")
	w.fills(d, jobsOfTools["photo-fit"].put(t, t.TempDir()))
	w.answers()
	w.does(w.Press(words.BackToForm))
	limit := kit.ControlOf("limit")
	w.does(w.Type(limit, "abc"))
	w.does(w.Press(words.SeeAnswer))
	w.sees(words.OlderAnswer, true)
	w.hits("Ctrl+Shift+C")
	w.sees(words.ShowIt, true)
	if at, err := w.Find(limit); err != nil || !at.Wrong || w.Focused() != at.ID {
		t.Fatalf("the box is %+v (%v), and the keyboard is at %q", at, err, w.Focused())
	}
}

// TestAnAnswerWritesNothingTwice presses the key that starts a tool under the answer of one
// that writes. There is no button for it there, and a second set of files would come.
func TestAnAnswerWritesNothingTwice(t *testing.T) {
	in := t.TempDir()
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	d := w.opensTool("photo-fit")
	w.fills(d, jobsOfTools["photo-fit"].put(t, in))
	w.answers()
	once := len(filesUnder(t, in))
	w.hits("Ctrl+Enter")
	w.idle()
	w.sees(words.BackToForm, true)
	if now := len(filesUnder(t, in)); now != once {
		t.Errorf("the key writes %d files more", now-once)
	}
	w.does(w.Press(words.BackToForm))
	time.Sleep(aDoubleTap)
	w.answers()
	if len(filesUnder(t, in)) == once {
		t.Error("the button writes nothing either, so the key proves nothing")
	}
}

// TestARowOfAnAnswerOpens presses a row of a table. Everything about it stands beside the
// table then, and closing that brings back what holds for all of them.
func TestARowOfAnAnswerOpens(t *testing.T) {
	in := t.TempDir()
	boxes := jobsOfTools["duplicates"].put(t, in)
	writeInto(t, in, "b/only here.txt", "nothing like it")
	for _, s := range []size{{1080, 640, 1}, {1360, 860, 1}} {
		w := newVisit(t, t.TempDir(), s)
		w.opensTool("duplicates")
		w.does(w.Type(kit.ControlOf("folders"), boxes["folders"]))
		w.answers()
		w.sees(words.SummaryTitle, true)
		file := filepath.Join("a", "report 059.txt")
		w.does(w.Press(file))
		w.does(w.Press(words.ShowInFolder))
		if !slices.Equal(w.desk.shown, []string{filepath.Join(in, file)}) {
			t.Errorf("in a window of %v the row leads to %q", s, w.desk.shown)
		}
		w.does(w.Press(words.CloseDetail))
		w.sees(words.SummaryTitle, true)
		w.does(w.Press(words.CloseDetail))
		if w.Sees(words.CloseDetail) {
			t.Errorf("in a window of %v the summary stays when it is closed", s)
		}
		w.does(w.Press(words.SummaryTitle))
		w.sees(words.CloseDetail, true)
	}
}

// TestARefusedToolLeadsToTheBox starts one on a file that is not there.
func TestARefusedToolLeadsToTheBox(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensTool("checksum")
	box := kit.ControlOf("file")
	w.does(w.Type(box, filepath.Join(t.TempDir(), "not here")))
	w.does(w.Press("make"))
	w.sees(words.ShowIt, true)
	if at, err := w.Find(box); err != nil || !at.Wrong || w.Focused() != at.ID {
		t.Fatalf("the box is %+v (%v), and the keyboard is at %q", at, err, w.Focused())
	}
	here := filepath.Join(t.TempDir(), "here")
	writeOrFail(t, here, []byte("abc"))
	w.does(w.Type(box, here))
	w.sees(words.ToolReady, true)
	time.Sleep(aDoubleTap)
	w.answers()
	w.sees(abcSHA256, true)
}

// TestAToolKeepsToTheMemoryOfTheSettings shrinks a photo with less memory allowed than the
// photo needs, and with the usual amount. Beside a run of files a tool takes half.
func TestAToolKeepsToTheMemoryOfTheSettings(t *testing.T) {
	var large bytes.Buffer
	if err := jpeg.Encode(&large, image.NewGray(image.Rect(0, 0, 4000, 3000)), nil); err != nil {
		t.Fatal(err)
	}
	boxes := map[string]string{"photos": aFileOf(t, large.String()), "limit": "1 MB"}
	box := filled("photo-fit", boxes)
	asked := box.Request()
	asked.Memory = core.MemoryOf(1)
	var tooLarge *photofit.TooManyPixelsError
	if _, err := box.Tool().Start(t.Context(), asked, nil); !errors.As(err, &tooLarge) {
		t.Fatalf("a photo fits in one byte: %v", err)
	}
	enough := core.MemoryOf(tooLarge.Need).String()
	for _, one := range []struct {
		limit           string
		beside, refused bool
	}{{"100kb", false, true}, {enough, false, false}, {enough, true, true}} {
		file, _ := everythingKept(t, map[string]string{"memory": quoted(one.limit)})
		w := visitWith(t, t.TempDir(), file, settingsWindow)
		if one.beside {
			w.makesForLong(1, 0)
		}
		d := w.opensTool("photo-fit")
		w.fills(d, boxes)
		w.does(w.Press("make"))
		w.sees(words.ShowIt, one.refused)
		w.sees(words.BackToForm, !one.refused)
		if one.beside {
			w.does(w.Press(words.PlaceCreate))
			w.hits("Escape")
			w.idle()
		}
	}
	four, err := core.ParseMemory("4gb")
	if err != nil {
		t.Fatal(err)
	}
	alone, beside := tool.Request{Memory: four}, tool.Request{Memory: four, Shared: true}
	if alone.Room() != 4<<30 || beside.Room() != 2<<30 || (tool.Request{Memory: core.MemoryOff(), Shared: true}).Room() != 0 {
		t.Errorf("four gigabytes come to %d alone and to %d beside a run of files", alone.Room(), beside.Room())
	}
	for _, least := range []int64{1, 2, 3} {
		if room := (tool.Request{Memory: core.MemoryOf(least), Shared: true}).Room(); room != 1 {
			t.Errorf("%d bytes come to %d beside a run of files, and nought would be no limit", least, room)
		}
	}
}

// TestARefusalGoesWithItsCause starts a tool on a file it cannot use. Once another is
// chosen, nothing says any more that it cannot start. The same file can be tried again as
// well, because it may have been put right where it lies.
func TestARefusalGoesWithItsCause(t *testing.T) {
	in := t.TempDir()
	good := jobsOfTools["photo-fit"].put(t, in)["photos"]
	bad := filepath.Join(t.TempDir(), "no photo.jpg")
	writeOrFail(t, bad, []byte("this is no photo"))
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.opensTool("photo-fit")
	box := kit.ControlOf("photos")
	w.does(w.Type(box, bad))
	w.does(w.Press("make"))
	w.sees(words.ShowIt, true)
	if at, err := w.Find(box); err != nil || !at.Wrong {
		t.Fatalf("the box with the file is %+v (%v)", at, err)
	}
	w.does(w.Type(box, good))
	w.sees(words.ShowIt, false)
	w.sees(words.ToolReady, true)

	w.does(w.Type(box, bad))
	time.Sleep(aDoubleTap)
	w.does(w.Press("make"))
	w.sees(words.ShowIt, true)
	writeOrFail(t, bad, mustRead(t, filepath.Join(good, "IMG_1.jpg")))
	time.Sleep(aDoubleTap)
	w.answers()
	// What is wrong with a box itself is no better the second time.
	w.does(w.Press(words.BackToForm))
	w.does(w.Type(kit.ControlOf("limit"), "many"))
	w.hits(keyOfMake)
	w.sees(words.ShowIt, true)
	if act, err := w.Find("make"); err != nil || !act.Off {
		t.Errorf("a tool with a wrong setting can be started: %+v (%v)", act, err)
	}
}

// aLongList is a list of checksums that is checked for as long as a test wants: it names one
// large file thousands of times, and letGo makes that file empty.
func aLongList(t *testing.T) (list string, letGo func()) {
	t.Helper()
	in := t.TempDir()
	large := filepath.Join(in, "large")
	resize := func(bytes int64) {
		t.Helper()
		if err := os.Truncate(large, bytes); err != nil {
			t.Fatal(err)
		}
	}
	writeOrFail(t, large, nil)
	resize(64 << 20)
	writeOrFail(t, filepath.Join(in, "SHA256SUMS"), []byte(strings.Repeat(abcSHA256+"  large\n", 8000)))
	return filepath.Join(in, "SHA256SUMS"), func() { resize(0) }
}

// TestAToolWorksBesideTheRest starts a long one. Another cannot start meanwhile, closing the
// window asks, and it ends in the end that belongs to where the person is: stopped with the
// key they stop things with, or in a message when they went elsewhere.
func TestAToolWorksBesideTheRest(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	d := w.opensTool("checksum-check")
	list, letGo := aLongList(t)
	w.does(w.Type(kit.ControlOf("checksum_file"), list))
	w.does(w.Press("make"))
	w.sees(words.Stop, true)
	if act, err := w.Find("make"); err != nil || !act.Off || !w.desk.busy {
		t.Fatalf("a second tool can be started: %+v (%v), and closing asks: %v", act, err, w.desk.busy)
	}
	w.app.AskToClose()
	w.sees(words.CloseTool, true)
	w.does(w.Press("ask-no"))
	w.hits("Escape")
	w.sees(text.ToolStopped(), true)
	w.idle()
	if w.Sees(words.SeeAnswer) || w.desk.closed {
		t.Error("a stopped tool has an answer, or the window is gone")
	}
	time.Sleep(aDoubleTap)
	w.does(w.Press("make"))
	w.sees(words.Stop, true)
	w.does(w.Press(words.PlaceCreate))
	if !w.desk.busy {
		t.Fatal("the tool has ended before anybody went elsewhere")
	}
	letGo()
	w.idle()
	if w.heard(d.Title) == 0 {
		t.Errorf("nobody hears that the tool has ended: %q", w.Heard())
	}
	w.does(w.Press(words.PlaceTools))
	w.does(w.Press(words.SeeAnswer))
	w.sees(words.BackToForm, true)
}

// TestEveryToolFitsTheWindow looks at the form and at the answer of each of them in windows
// of every kind, for what is cut off or lies on something else.
func TestEveryToolFitsTheWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		theLookNoticesWhatIsOutOfPlace(t)
		looked := 0
		for _, s := range []size{{1080, 640, 1}, {1360, 860, 1}, {1920, 1040, 1}, {1080, 640, 1.5}} {
			w := newVisit(t, t.TempDir(), s)
			look := func(what string) func() {
				return func() {
					looked++
					for _, said := range outOfPlace(w.Tree(), s) {
						t.Errorf("%s, window of %v: %s", what, s, said)
					}
				}
			}
			for _, id := range tool.Names() {
				d := w.opensTool(id)
				w.rollsDown(formOfTool, look(id))
				w.fills(d, jobsOfTools[id].put(t, t.TempDir()))
				w.answers()
				w.rollsDown(notesOfTool, look("the answer of "+id))
			}
		}
		if looked < 8*len(tool.Names()) {
			t.Fatalf("only %d screens were looked at", looked)
		}
	})
}
