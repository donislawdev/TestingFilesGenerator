package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/hand"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// usedALot is the file of somebody who is this many days away from being asked for support.
func usedALot(t *testing.T, days int, last string) ownfile.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings", kept.FileName)
	if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	writeOrFail(t, path, fmt.Appendf(nil, `{"schema":1,"favorites":["pdf"],"days":%d,"last_day":%q}`, kept.DaysBeforeAsking-days, last))
	return ownfile.At(path)
}

const longAgo = "2000-01-01"

// counts waits until the file says something, such as how much the program was used.
func (w *visit) counts(file ownfile.File, what string, holds func(kept.Kept) bool) {
	w.t.Helper()
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		now, err := kept.Read(file)
		if err == nil && holds(now) {
			break
		}
		if time.Now().After(end) {
			w.t.Fatalf("after 30 seconds the file does not say %s: %+v, %v", what, now, err)
		}
	}
	// What was written is told to the window right after.
	for range 50 {
		time.Sleep(2 * time.Millisecond)
		w.does(w.Settle())
	}
}

func asked(k kept.Kept) bool { return k.SupportAsked }

// notCounted waits until everything the window had to write is in the file, and wants the
// days there as they were. The sidebar collapses the same way after a count, so when the
// file says that it did, the count would be there as well.
func (w *visit) notCounted(file ownfile.File, why string, was kept.Use) {
	w.t.Helper()
	before, err := kept.Read(file)
	w.does(err)
	w.hits(words.KeyCollapse)
	w.counts(file, "that the sidebar was pressed", func(k kept.Kept) bool { return k.Collapsed != before.Collapsed })
	now, err := kept.Read(file)
	w.does(err)
	if now.Use != was || w.Sees(words.SupportAsk) {
		w.t.Errorf("%s: the file had %+v and has %+v, and the window asks for support: %v", why, was, now.Use, w.Sees(words.SupportAsk))
	}
}

// keepsWaiting is another program that changes the file, until letGo. What the window
// writes there waits for it, for ten seconds at most.
func keepsWaiting(t *testing.T, file ownfile.File) (letGo func()) {
	t.Helper()
	lock := file.Path() + ".lock"
	writeOrFail(t, lock, nil)
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for at := time.Now(); ; at = at.Add(time.Second) {
			select {
			case <-stop:
				_ = os.Remove(lock)
				return
			case <-time.After(200 * time.Millisecond):
				// One that is never touched counts as left behind by a program that is gone.
				_ = os.Chtimes(lock, at, at)
			}
		}
	}()
	letGo = sync.OnceFunc(func() {
		close(stop)
		<-stopped
	})
	t.Cleanup(letGo)
	return letGo
}

// makesMore makes files into a folder of their own, with the set that is open.
func (w *visit) makesMore(many int64) {
	w.t.Helper()
	w.desk.folder = w.t.TempDir()
	w.does(w.Press("folder"))
	w.changesTo(many)
	w.sees(words.CreateMany(many), true)
	w.does(w.Press("make"))
}

// changesTo makes the open set one of this many files, ready for the next press.
func (w *visit) changesTo(many int64) {
	w.t.Helper()
	w.does(w.Type(howMany, fmt.Sprint(many)))
	time.Sleep(700 * time.Millisecond) // Two presses closer together are one.
}

// TestSupportIsAskedForOnce makes a run on the day that is one of many, answers, makes
// another one, and comes back in a new window. A day earlier nobody is asked.
func TestSupportIsAskedForOnce(t *testing.T) {
	file := usedALot(t, 1, longAgo)
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.startsTwo()
	w.sees(words.SupportAsk, true)
	if body := words.SupportBody(kept.DaysBeforeAsking); !slices.ContainsFunc(w.Things(), func(one hand.Thing) bool { return one.Says == body }) {
		t.Errorf("the question does not say why it is asked: %+v", w.Things())
	}
	w.does(w.Press("ask-yes"))
	w.sees(words.SupportAsk, false)
	if want := []string{text.SupportURL}; !slices.Equal(w.desk.opened, want) {
		t.Errorf("the answer opens %v, and should open %v", w.desk.opened, want)
	}
	w.makesMore(3)
	w.sees(words.SeeResults, true)
	w.sees(words.SupportAsk, false)
	w.app.Finish(nil)

	again := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	again.makesTwo()
	again.counts(file, "that support was asked for", asked)
	again.sees(words.SupportAsk, false)
	if now, err := kept.Read(file); err != nil || !slices.Equal(now.Favorites, []string{"pdf"}) || now.Days != kept.DaysBeforeAsking {
		t.Errorf("the file has %+v after all of it, and counting ends with the question: %v", now, err)
	}

	today := time.Now().Format(time.DateOnly)
	for name, early := range map[string]ownfile.File{"a day short": usedALot(t, 2, longAgo), "a second run on one day": usedALot(t, 1, today)} {
		v := visitWith(t, t.TempDir(), early, size{1360, 860, 1})
		v.makesTwo()
		v.notCounted(early, name, kept.Use{Days: kept.DaysBeforeAsking - 1, LastDay: today})
	}
}

// TestSupportIsAskedForAfterATool opens the window of somebody who used it long enough. It
// says nothing at the start and nothing when a tool finds something wrong, which a person
// reads then. It asks after a tool that found all in order.
func TestSupportIsAskedForAfterATool(t *testing.T) {
	file := usedALot(t, 0, longAgo)
	was, err := kept.Read(file)
	if err != nil {
		t.Fatal(err)
	}
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.picks(catalog.Of("txt"))
	w.notCounted(file, "a window that was only opened", was.Use)
	w.fills(w.opensTool("checksum-check"), jobsOfTools["checksum-check"].put(t, t.TempDir()))
	w.answers()
	w.notCounted(file, "a check that found something", was.Use)
	w.fills(w.opensTool("checksum"), jobsOfTools["checksum"].put(t, t.TempDir()))
	w.does(w.Press("make"))
	w.sees(words.SupportAsk, true)
	w.does(w.Press("ask-no"))
	w.sees(words.BackToForm, true)
}

// TestNobodyIsAskedWhenTheFileCannotSaySo takes the file away from the window. A question
// that nothing remembers would come back after every run, so there is none, and no word of
// favorites nobody chose.
func TestNobodyIsAskedWhenTheFileCannotSaySo(t *testing.T) {
	file := usedALot(t, 1, longAgo)
	folder, content := filepath.Dir(file.Path()), mustRead(t, file.Path())
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	writeOrFail(t, folder, []byte("a file where the folder should be"))
	w.makesTwo()
	for range 100 {
		time.Sleep(2 * time.Millisecond)
		w.does(w.Settle())
	}
	if w.Sees(words.SupportAsk) || w.heard(words.SettingsUnsaved) != 0 {
		t.Errorf("the count could not be saved, and a person hears of it: %v", w.Heard())
	}

	// The canary: the same window asks once the file is there again.
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	writeOrFail(t, file.Path(), content)
	w.makesMore(3)
	w.sees(words.SupportAsk, true)
}

// TestSupportIsNotAskedForDuringWork ends a run on the day that is one of many while a longer one
// begins behind it. The question comes after the next run that made every file, and not
// after one that was stopped.
func TestSupportIsNotAskedForDuringWork(t *testing.T) {
	file := usedALot(t, 1, longAgo)
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.makesForLong(1, 0)
	for behind, many := range []int64{2, longRun} {
		w.changesTo(many)
		w.sees(words.CreateNext(many), true)
		w.does(w.Press("make"))
		w.sees(words.WaitingToo(int64(behind)+1), true)
	}
	if now, err := kept.Read(file); err != nil || now.SupportAsked {
		t.Fatalf("no run has ended yet, and the file has %+v: %v", now, err)
	}
	w.hits("Escape")
	w.counts(file, "that support was asked for", asked)
	if !w.desk.busy {
		t.Fatal("no run is going, so this shows nothing about one that is")
	}
	if w.Sees(words.SupportAsk) {
		t.Fatal("a person is asked for support while files are made")
	}
	w.hits("Escape")
	w.idle()
	if w.Sees(words.SupportAsk) {
		t.Error("a person is asked for support after a run they stopped")
	}
	w.makesMore(3)
	w.sees(words.SupportAsk, true)
}

// TestSupportWaitsForAnotherQuestion ends a run on the day that is one of many while another
// question is open. That one stays, and support is asked for after the next run.
func TestSupportWaitsForAnotherQuestion(t *testing.T) {
	file := usedALot(t, 1, longAgo)
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	letGo := keepsWaiting(t, file)
	w.makesTwo()
	w.app.Surface().Ask(kit.Ask{Title: "Another question", Yes: "Yes", No: "No", Do: func() { /* nothing to do */ }})
	w.does(w.Settle())
	letGo()
	w.counts(file, "that support was asked for", asked)
	if w.Sees(words.SupportAsk) || !w.Sees("Another question") {
		t.Errorf("another question was open, and now there is: %v", w.names())
	}
	w.does(w.Press("ask-no"))
	w.sees("Another question", false)
	w.makesMore(4)
	w.sees(words.SupportAsk, true)
	w.does(w.Press("ask-no"))
	w.sees(words.SupportAsk, false)
	if len(w.desk.opened) != 0 {
		t.Errorf("Close opens %v", w.desk.opened)
	}
}

// TestSupportIsNotAskedForAfterARefusedRun has the disk answer about the day that is one of
// many when the next run was refused already. A person reads why then, and support is
// asked for after the next run that made every file.
func TestSupportIsNotAskedForAfterARefusedRun(t *testing.T) {
	file, folder := usedALot(t, 1, longAgo), t.TempDir()
	w := visitWith(t, folder, file, size{1360, 860, 1})
	letGo := keepsWaiting(t, file)
	w.makesTwo()
	writeOrFail(t, filepath.Join(folder, "txt_0002.txt"), []byte("my own words"))
	w.sees(words.ReplaceLast, true)
	w.does(w.Press(words.ReplaceLast))
	w.sees(words.ReplaceWith(2), true)
	time.Sleep(700 * time.Millisecond) // Two presses closer together are one.
	w.does(w.Press("make"))
	w.sees(words.SeeWhy, true)
	if now, err := kept.Read(file); err != nil || now.SupportAsked {
		t.Fatalf("the file was to wait until the second run is over, and it has %+v: %v", now, err)
	}
	letGo()
	w.counts(file, "that support was asked for", asked)
	if w.Sees(words.SupportAsk) {
		t.Error("a person is asked for support right after a run that was refused")
	}
	w.makesMore(3)
	w.sees(words.SupportAsk, true)
}

// TestAStoppedRunIsNotCounted stops a run and lets another one end.
func TestAStoppedRunIsNotCounted(t *testing.T) {
	file := usedALot(t, 3, longAgo)
	was, err := kept.Read(file)
	if err != nil {
		t.Fatal(err)
	}
	w := visitWith(t, t.TempDir(), file, size{1360, 860, 1})
	w.makesForLong(1, 0)
	w.hits("Escape")
	w.idle()
	w.notCounted(file, "a run that was stopped", was.Use)
	w.makesMore(2)
	w.counts(file, "that a run was made today", func(k kept.Kept) bool { return k.Days == was.Days+1 && k.LastDay != longAgo })
}

// TestTwoWindowsAskForSupportOnce ends a run in each of two windows at one moment. Both read
// the file before either of them wrote.
func TestTwoWindowsAskForSupportOnce(t *testing.T) {
	file := usedALot(t, 1, longAgo)
	one, two := remember(t, file.Path()), remember(t, file.Path())
	var questions []uint
	for _, window := range []*remembering{one, two} {
		window.Worked("2026-12-29", func(days uint) { questions = append(questions, days) })
	}
	for star, window := range map[string]*remembering{"png": one, "csv": two} {
		// A star of its own after it: when that is in the file, the count before it was
		// heard of as well.
		window.star(star, true)
		window.until("the end of both writes", func() bool {
			now, err := kept.Read(file)
			return err == nil && slices.Contains(now.Favorites, star) && len(window.said) == 0
		})
		window.Finish()
		for len(window.said) > 0 {
			(<-window.said)()
		}
	}
	if !slices.Equal(questions, []uint{kept.DaysBeforeAsking}) {
		t.Errorf("two windows asked %d times, on the days %v", len(questions), questions)
	}
}

// FuzzCountOfDays uses the program on any days, forwards and backwards, from any count. A
// person is asked once at most, never before the limit, and always once it is reached.
func FuzzCountOfDays(f *testing.F) {
	f.Add(uint(0), "", []byte{1, 1, 1})
	f.Add(uint(kept.DaysBeforeAsking-1), longAgo, []byte{0, 0, 1, 200, 1, 0})
	f.Add(uint(40), "9999-99-99", []byte{255, 1, 128, 2})
	f.Add(uint(1), "not a day", []byte{1})
	f.Fuzz(func(t *testing.T, days uint, last string, moves []byte) {
		if days > 1<<40 {
			return
		}
		use := kept.Use{Days: days, LastDay: last}
		day, questions := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC), 0
		ran := func() {
			before := use
			answer := use.Worked(day.Format(time.DateOnly))
			if answer == 0 {
				return
			}
			questions++
			if use.Days < kept.DaysBeforeAsking || answer != use.Days {
				t.Fatalf("a person is asked with %+v, after %+v, and told of %d days", use, before, answer)
			}
		}
		for _, move := range moves[:min(len(moves), 2000)] {
			day = day.AddDate(0, 0, int(int8(move)))
			ran()
			if use.Days > days+uint(len(moves)) {
				t.Fatalf("%d answers came to %d more days", len(moves), use.Days-days)
			}
		}
		for range kept.DaysBeforeAsking + 1 {
			day = day.AddDate(0, 0, 1)
			ran()
		}
		if questions != 1 {
			t.Fatalf("asked %d times, and it ends with %+v", questions, use)
		}
	})
}
