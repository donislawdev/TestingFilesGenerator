package guard

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/hand"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/screens"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// typed is what somebody types into a box: what belongs there, what is close to it
// and what has nothing to do with it. No value is large and right at once, because
// a list of the files is worked out after every one of them.
var typed = []string{"3", "", "0", "-1", "9000", "5 bananas", "1kb", "99999999999999999999", "{n}", "a/b", "1kb-", "\u017b\u00f3\u0142\u0107 %s"}

// walks is how many ways through the window an ordinary run of the tests takes, and
// walkSteps how many things are done on each. With the mistakes named below in the
// window, 5 of the 30 found one (2026-12-29).
const (
	walks     = 30
	walkSteps = 40
)

// TestAnyUseOfTheWindowKeepsItWorking uses the window in any order: it presses
// whatever can be pressed, types into any box, uses the keys of the program and now
// and then waits for the list of files. Nothing somebody does may close the window,
// and the window always shows something and never fails to do what it was asked.
//
// Every other guard of the window goes a way that was thought of. On 2026-12-29 two
// ordinary ones were found on the screen that nobody had: a number of pages too
// large, and taking one format of two out of the set, each closed the program.
//
// The button that makes files is left alone, because a value from the list above may
// ask for gigabytes. The clock is one that does not wait, so a pause costs nothing.
//
// The canary is a window with one button that falls over. And between them the ways
// have to see what a window can show: ways that turn back at the first screen would
// find nothing wrong, honestly.
func TestAnyUseOfTheWindowKeepsItWorking(t *testing.T) {
	broken := kit.NewSurface(func() kit.Element {
		return kit.Button(kit.Press{Word: "planted", Do: func() { panic("planted") }})
	})
	h, err := hand.Without(broken, 1360, 860, 1)
	if err != nil {
		t.Fatal(err)
	}
	if said := (&anyWay{hand: h, seen: map[string]bool{}}).does([]byte{0, 0}); !strings.Contains(said, "planted") {
		t.Fatalf("a button that falls over is not noticed, so this cannot tell: %q", said)
	}

	seen := map[string]bool{}
	for n := range walks {
		names, said := useAny(t, aWalk(n))
		if said != "" {
			t.Errorf("way %d: %s", n, said)
		}
		maps.Copy(seen, names)
	}
	for _, name := range []string{words.GalleryTitle, words.AddingTitle, words.SetHeading, words.YouWillGet, words.ShowIt, words.WholeTitle,
		words.PartRemove, words.Undo, words.BackToForm, words.DeleteFiles(2), words.SeeResults} {
		if !seen[name] {
			t.Errorf("none of the %d ways through the window sees %q", walks, name)
		}
	}
}

// FuzzUseOfTheWindow looks for more such ways, for as long as it is given. Two bytes
// are one thing somebody does. The first byte of all says how large the window is,
// and whether files have been made in it already.
func FuzzUseOfTheWindow(f *testing.F) {
	f.Add(aWalk(walks))
	f.Add(aWalk(walks + 1))
	f.Fuzz(func(t *testing.T, moves []byte) {
		if len(moves) == 0 {
			return
		}
		if _, said := useAny(t, moves); said != "" {
			t.Error(said)
		}
	})
}

// TestTheListOfFilesOutlivesItsSet changes a set while the files of the one before
// are still listed beside it: to one that is refused, and to one with a part less.
// The list is of the old set until the new one is worked out, and reading the two
// together closed the program (2026-12-29).
//
// Each time it waits for the heading that comes only with the list. The name of the
// first file is no sign of it, because the form shows that one as an example.
func TestTheListOfFilesOutlivesItsSet(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	w.picks(catalog.Of("pdf"))
	w.does(w.Type(howMany, "2"))
	w.sees(words.WillGet(2), true)
	const pages = "at-targets[1].properties.pages"
	w.does(w.Type(pages, "9000"))
	w.sees(words.ShowIt, true)

	w.does(w.Type(pages, "2"))
	w.does(w.Press(words.AddFormat))
	w.picks(catalog.Of("png"))
	w.does(w.Type("at-targets[2].count", "1"))
	w.sees(words.WillGet(3), true)
	w.does(w.Press(words.PartRemove))
	w.sees(words.WillGet(2), true)
}

// aWalk is one way through the window, the same one every time.
func aWalk(n int) []byte {
	from := rand.New(rand.NewPCG(uint64(n), 322))
	out := make([]byte, 1+2*walkSteps)
	for i := range out {
		out[i] = byte(from.UintN(256))
	}
	return out
}

// useAny opens a window and does what the bytes say. It hands back every name that
// was on the screen, and what went wrong.
func useAny(t *testing.T, moves []byte) (seen map[string]bool, wrong string) {
	synctest.Test(t, func(t *testing.T) {
		sizes := []size{{1360, 860, 1}, {1080, 640, 1}, {1920, 1040, 1}, {1080, 640, 1.5}}
		w := newVisit(t, t.TempDir(), sizes[int(moves[0]>>1)%len(sizes)])
		if moves[0]%2 == 1 {
			w.makesTwo()
		}
		way := &anyWay{hand: w.Hand, keys: w.app.Keys(), seen: map[string]bool{}}
		w.app.Surface().Failed = func(err error) { way.failed = err }
		wrong = way.does(moves[1:])
		seen = way.seen
	})
	return seen, wrong
}

// makesTwo makes two small files, as the beginning of something else.
func (w *visit) makesTwo() {
	w.t.Helper()
	w.startsTwo()
	w.sees(words.SeeResults, true)
}

// startsTwo is makesTwo for a run whose end brings up a question, which hides the rest of
// the window from everybody but the eye.
func (w *visit) startsTwo() {
	w.t.Helper()
	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "2"))
	w.does(w.Type(howLarge, "1kb"))
	w.sees(words.CreateMany(2), true)
	w.does(w.Press("make"))
}

// longRun is how many pictures makesForLong begins to make, and longSize how large.
const (
	longRun  = 2000
	longSize = 20 << 10
)

// makesForLong begins a run that is still going when the window has done what a test
// asks of it. AVIF takes the processor and not the disk, so it gets slower together
// with the window. 20 000 small texts were all made before Stop could be pressed, where
// the race detector watched (2026-12-29). As many pictures took more than ten seconds
// there before the first one, and these take 26 s on a fast machine (2026-12-30).
//
// It is the part of the set with this number, and beside is how many files the rest make.
func (w *visit) makesForLong(part int, beside int64) {
	w.t.Helper()
	w.picks(catalog.Of("avif"))
	w.does(w.Type(kit.ControlOf(core.TargetAddress(part, recipe.KeyCount)), strconv.Itoa(longRun)))
	w.does(w.Type(kit.ControlOf(core.TargetAddress(part, recipe.KeySize)), "20 KB"))
	w.sees(words.CreateMany(longRun+beside), true)
	w.does(w.Press("make"))
	// Not while sizes and names are worked out: then there is no file to be whole.
	w.sees("Creating file ", true)
}

// anyWay is somebody who uses a window without a plan.
type anyWay struct {
	hand *hand.Hand
	keys []screens.Key
	// done is what was done so far, and seen every name that was on the screen.
	done []string
	seen map[string]bool
	// failed is what the window said it could not do.
	failed error
}

// does what the bytes say, and hands back what went wrong with the way there, or
// nothing.
func (w *anyWay) does(moves []byte) (wrong string) {
	after := func(what string) string { return what + " after:\n" + strings.Join(w.done, "\n") }
	defer func() {
		if fell := recover(); fell != nil {
			wrong = after(fmt.Sprintf("the window falls over with %v", fell)) + "\n" + string(debug.Stack())
		}
	}()
	for ; len(moves) >= 2; moves = moves[2:] {
		things := w.hand.Things()
		if len(things) == 0 {
			return after("the window is empty")
		}
		for _, t := range things {
			w.seen[t.Name] = true
		}
		if err := errors.Join(w.step(moves[0], int(moves[1])), w.failed); err != nil {
			return after(err.Error())
		}
	}
	return ""
}

// step does one thing, and writes it down before it is done.
func (w *anyWay) step(what byte, which int) error {
	h := w.hand
	switch what % 8 {
	case 0, 1, 2:
		if things := h.Pressable(); len(things) > 0 {
			t := things[which%len(things)]
			if t.ID == "make" {
				return nil
			}
			press, how := h.At, "pressing"
			if what/8%4 == 0 {
				press, how = h.Twice, "quickly pressing twice"
			}
			w.done = append(w.done, fmt.Sprintf("%s the %s %q", how, t.Role, t.Name))
			return press(t.At.X+t.At.W/2, t.At.Y+t.At.H/2)
		}
	case 3, 4, 5:
		if boxes := h.Fields(); len(boxes) > 0 {
			box, text := boxes[which%len(boxes)], typed[int(what/8)%len(typed)]
			w.done = append(w.done, fmt.Sprintf("typing %q into %q", text, box.Name))
			return h.Type(box.ID, text)
		}
	case 6:
		if key := w.keys[which%len(w.keys)]; key.Keys != "Ctrl+Enter" {
			w.done = append(w.done, "the key "+key.Keys)
			key.Do()
			return h.Settle()
		}
	default:
		w.done = append(w.done, "waiting")
		time.Sleep(time.Second)
		return h.Settle()
	}
	return nil
}
