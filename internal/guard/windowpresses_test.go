package guard

import (
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/hand"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// worker does a job in the window and counts what it takes: every press, and every box that
// is gone into to type something. What is chosen in the chooser of the system is not
// counted, because that is another program.
type worker struct {
	*visit
	presses int
}

func (w *worker) press(name string) {
	w.t.Helper()
	w.presses++
	w.does(w.Press(name))
	w.does(w.Settle())
}

// typed puts a text into a box. The box that has the keyboard already takes no press.
func (w *worker) typed(at, value string) {
	w.t.Helper()
	if !slices.ContainsFunc(w.Things(), func(box hand.Thing) bool { return box.ID == w.Focused() && (box.ID == at || box.Name == at) }) {
		w.presses++
	}
	w.does(w.Type(at, value))
	w.does(w.Settle())
}

// format picks a format in the gallery.
func (w *worker) format(id string) { w.press(catalog.Of(id).Title) }

// creates presses the main button once it says how many files it makes.
func (w *worker) creates(files int) {
	w.t.Helper()
	w.sees(words.CreateMany(int64(files)), true)
	w.press("make")
}

// apart leaves out the time in which two presses would be one double click.
func (w *worker) apart() {
	w.idle()
	time.Sleep(aDoubleTap)
}

// usualJob is something people do every day. before is what stands on the screen already
// when it begins.
type usualJob struct {
	name       string
	most       int
	before, do func(w *worker)
}

// usualJobs are in a window as large as a screen of 1920 by 1080, where all the formats and
// every form are seen without scrolling. The numbers of the window of release 1.0.0 were
// 4, 3, 5, 15, 5, 5, 2, 1 and 3, counted on 2026-12-30. The last two are the price of a
// form that shows one part at a time.
var usualJobs = []usualJob{
	{name: "one PDF of 5 MB", most: 2, do: onePDF},
	{name: "the same as a DOCX", most: 3, before: func(w *worker) { onePDF(w); w.apart() }, do: func(w *worker) {
		w.press(words.PartChange)
		w.format("docx")
		if size, err := w.Find(howLarge); err != nil || size.Value != "5 MB" {
			w.t.Errorf("another format forgets the size: %+v (%v)", size, err)
		}
		w.creates(1)
	}},
	{name: "a PDF with 50 pages", most: 3, do: func(w *worker) {
		w.format("pdf")
		w.typed(kit.ControlOf("targets[1].properties.pages"), "50")
		w.creates(1)
	}},
	{name: "three formats, each with a size of its own", most: 6, do: func(w *worker) {
		w.format("pdf")
		w.typed(aSize, "2 MB")
		for _, id := range []string{"jpg", "docx"} {
			w.press(words.AddFormat)
			w.format(id)
			w.typed(aSize, "3 MB")
		}
		w.creates(3)
	}},
	{name: "a preset with a limit of your own", most: 4, do: func(w *worker) {
		w.press(words.PlacePresets)
		w.press("Size boundaries")
		w.typed(limitOfIt, "2 MB")
		w.creates(7)
	}},
	{name: "the checksum of a file", most: 4, do: oneChecksum},
	{name: "and of the next one", most: 2, before: func(w *worker) { oneChecksum(w); w.apart() }, do: func(w *worker) {
		w.desk.file = aFileOf(w.t, "other")
		w.press(words.AnotherFile)
		w.press("make")
		w.sees(words.BackToForm, true)
		w.sees(abcSHA256, false)
	}},
	{name: "a seed of your own", most: 2, before: func(w *worker) { w.format("pdf") }, do: func(w *worker) {
		w.press(words.WholeTitle)
		w.typed(kit.ControlOf(recipe.KeySeed), "7")
	}},
	{name: "another size in all three parts", most: 4, before: func(w *worker) {
		w.format("pdf")
		for _, id := range []string{"jpg", "docx"} {
			w.press(words.AddFormat)
			w.format(id)
		}
	}, do: func(w *worker) {
		w.typed(aSize, "3 MB")
		for _, row := range []string{"1 x PDF, 1 MB", "1 x JPG, 1 MB"} {
			w.press(row)
			w.typed(aSize, "3 MB")
		}
	}},
}

// aSize is the box for the size, in whichever part it stands.
const aSize = "Exact size"

func onePDF(w *worker) {
	w.format("pdf")
	w.typed(howLarge, "5 MB")
	w.creates(1)
}

func oneChecksum(w *worker) {
	w.press(words.PlaceTools)
	w.press("Verify one file")
	w.typed(kit.ControlOf("file"), aFileOf(w.t, "abc"))
	w.press("make")
	w.sees(abcSHA256, true)
}

func aFileOf(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a file.txt")
	writeOrFail(t, path, []byte(content))
	return path
}

// pressesOf is what a job takes in a window that has just been opened.
func pressesOf(t *testing.T, j usualJob) int {
	t.Helper()
	w := &worker{visit: newVisit(t, t.TempDir(), size{1920, 1040, 1})}
	if j.before != nil {
		j.before(w)
	}
	w.presses = 0
	j.do(w)
	w.idle()
	return w.presses
}

// TestTheUsualJobsTakeFewPresses does what people come for, one press after another. A
// screen that gets another step on the way to it is noticed here, and not after years of
// such steps.
func TestTheUsualJobsTakeFewPresses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, j := range usualJobs {
			switch n := pressesOf(t, j); {
			case n > j.most:
				t.Errorf("%s takes %d presses, and %d were enough", j.name, n, j.most)
			case n < j.most:
				t.Errorf("%s takes only %d presses now, so write that down in place of %d", j.name, n, j.most)
			}
		}
		// The canary: a step more is counted.
		longer := usualJob{do: func(w *worker) { onePDF(w); w.apart(); w.press(words.PlaceHelp) }}
		if n := pressesOf(t, longer); n != usualJobs[0].most+1 {
			t.Fatalf("a job with one press more takes %d", n)
		}
	})
}
