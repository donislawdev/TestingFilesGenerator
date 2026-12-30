package guard

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/hand"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/screens"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// desk is the computer the window runs on, as far as a test needs one. It writes
// down what it was asked for and opens nothing.
type desk struct {
	opened, shown, copied []string
	folder, file          string
	asked                 []screens.Wanted
	busy, closed          bool
	// slow keeps the answer of a person until answer gives it.
	slow   bool
	answer func()
	app    *screens.App
	look   kept.Look
}

func (d *desk) Open(url string)                 { d.opened = append(d.opened, url) }
func (d *desk) Show(path string, _ bool)        { d.shown = append(d.shown, path) }
func (d *desk) Copy(text string, copied func()) { d.copied = append(d.copied, text); copied() }
func (d *desk) Busy(on bool)                    { d.busy = on }
func (d *desk) Close()                          { d.closed = true }
func (d *desk) Chosen() kept.Look               { return d.look }
func (d *desk) Offered() kept.Sizes {
	return kept.Sizes{Whole: kit.WholeSizes[:6], Text: kit.TextSizes, SystemText: 100}
}

func (d *desk) Choose(choices ...kept.Choice) {
	d.look = d.look.With(choices...).Known(kit.WholeSizes, kit.TextSizes)
	d.app.Looked(choices...)
	d.app.Surface().Rebuild()
}

// Ask answers as somebody would who has made up their mind already.
func (d *desk) AskFor(w screens.Wanted, chosen func(string)) {
	d.asked = append(d.asked, w)
	path := d.file
	if w.As == screens.AFolder {
		path = d.folder
	}
	switch {
	case d.slow:
		d.answer = func() { chosen(path) }
	case path != "":
		chosen(path)
	}
}

// visit is a person at the whole program, in a window that is on no screen.
type visit struct {
	*hand.Hand
	t    *testing.T
	app  *screens.App
	desk *desk
}

// size is a window a person can have: how large it is, and how large its letters.
type size struct{ width, height, text float64 }

func (s size) String() string { return fmt.Sprintf("%vx%v at %v%%", s.width, s.height, s.text*100) }

func newVisit(t *testing.T, folder string, s size) *visit {
	t.Helper()
	return visitWith(t, folder, ownfile.At(filepath.Join(t.TempDir(), kept.FileName)), s)
}

// visitWith is a visit of somebody whose window remembers something already.
func visitWith(t *testing.T, folder string, remembered ownfile.File, s size) *visit {
	t.Helper()
	wear(t, "", s.text)
	w := &visit{t: t, app: screens.New(folder, remembered), desk: &desk{}}
	w.desk.app, w.desk.look = w.app, w.app.Look().Known(kit.WholeSizes, kit.TextSizes)
	w.app.Use(w.desk)
	// Never the permissions of the person who runs the test.
	store := assistants.At(filepath.Join(t.TempDir(), "assistants.json"))
	w.app.Assistants = &store
	// What it remembers may still be on its way to the disk.
	t.Cleanup(func() { w.app.Finish(nil) })
	w.app.Surface().Failed = func(err error) { t.Errorf("at %v: %v", s, err) }
	h, err := hand.Without(w.app.Surface(), s.width, s.height, s.text)
	if err != nil {
		t.Fatal(err)
	}
	w.Hand = h
	return w
}

// does stops the test at the first step that cannot be taken.
func (w *visit) does(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
}

// sees waits for a text to be on the screen, or to be gone from it.
func (w *visit) sees(text string, there bool) {
	w.t.Helper()
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(2 * time.Millisecond) {
		w.does(w.Settle())
		if w.Sees(text) == there {
			return
		}
		if time.Now().After(end) {
			w.t.Fatalf("after 30 seconds %q is on the screen: %v. There is: %s", text, !there, strings.Join(w.names(), " | "))
		}
	}
}

func (w *visit) names() []string {
	var out []string
	for _, thing := range w.Things() {
		if thing.Name != "" {
			out = append(out, thing.Name)
		}
	}
	return out
}

// picks chooses a format in the gallery by its name.
func (w *visit) picks(f catalog.Format) {
	w.t.Helper()
	w.does(w.Type(words.SearchHint, f.ID))
	w.does(w.Press(f.Title))
	w.sees(words.SetHeading, true)
}

// rolls looks at a form from its top to its bottom.
func (w *visit) rolls(look func()) { w.rollsDown(formOfSettings, look) }

func (w *visit) rollsDown(place string, look func()) {
	w.t.Helper()
	for was := -1.0; ; {
		look()
		form, there := w.Tree().Lookup(place)
		if !there || form.ScrollY == was {
			return
		}
		was = form.ScrollY
		w.does(w.Roll(place, 300))
	}
}

// outOfPlace is what a person would see cut off at a side, or under another
// control.
func outOfPlace(tree *ui.UI, s size) (said []string) {
	var controls []ui.AccessibilityNode
	for _, n := range tree.AccessibilityTree() {
		if n.Offscreen || n.VisibleBounds.W < 1 || n.VisibleBounds.H < 1 {
			continue
		}
		if n.Bounds.X < -1 || n.Bounds.X+n.Bounds.W > s.width+1 || n.VisibleBounds.W < n.Bounds.W-1 {
			said = append(said, fmt.Sprintf("%s %q is cut off at a side: %.0f of %.0f", n.Role, n.Name, n.VisibleBounds.W, n.Bounds.W))
		}
		if slices.Contains(pressedOrTyped, n.Role) {
			controls = append(controls, n)
		}
	}
	for i, a := range controls {
		for _, b := range controls[i+1:] {
			if over := overlap(a.VisibleBounds, b.VisibleBounds); over > 1 && !around(a.Bounds, b.Bounds) && !around(b.Bounds, a.Bounds) {
				said = append(said, fmt.Sprintf("%s %q lies on %s %q by %.0f", a.Role, a.Name, b.Role, b.Name, over))
			}
		}
	}
	return said
}

// overlap is how far two places lie on each other, on the side where it is less.
func overlap(a, b ui.Rect) float64 {
	wide := math.Min(a.X+a.W, b.X+b.W) - math.Max(a.X, b.X)
	high := math.Min(a.Y+a.H, b.Y+b.H) - math.Max(a.Y, b.Y)
	return math.Min(wide, high)
}

func around(a, b ui.Rect) bool {
	return a.X <= b.X+1 && a.Y <= b.Y+1 && a.X+a.W >= b.X+b.W-1 && a.Y+a.H >= b.Y+b.H-1
}

// theLookNoticesWhatIsOutOfPlace is the canary: a row of buttons wider than its
// window, two controls in one place, and nothing said about a row that fits.
func theLookNoticesWhatIsOutOfPlace(t *testing.T) {
	t.Helper()
	for buttons, wrong := range map[int]bool{2: false, 12: true} {
		row := make([]kit.Element, buttons)
		for i := range row {
			row[i] = kit.Button(kit.Press{Word: fmt.Sprintf("Button %d", i)})
		}
		h, err := hand.Without(kit.NewSurface(func() kit.Element { return kit.Row(kit.GapS, row...) }), 400, 300, 1)
		if err != nil {
			t.Fatal(err)
		}
		if said := outOfPlace(h.Tree(), size{400, 300, 1}); (len(said) > 0) != wrong {
			t.Fatalf("a row of %d buttons in a window of 400: %v, and there is %+v", buttons, said, h.Things())
		}
	}
	one, half := ui.Rect{X: 10, Y: 10, W: 100, H: 30}, ui.Rect{X: 60, Y: 20, W: 100, H: 30}
	if overlap(one, half) != 20 || around(one, half) || overlap(one, ui.Rect{X: 110, Y: 10, W: 50, H: 30}) > 0 {
		t.Fatal("two controls half on each other pass for two beside each other")
	}
}

// reachesAll goes round the screen with the Tab key. It has to come to every control, and
// to this many places at least. The question mark of a setting is reached from the setting,
// and the Tab key leads back from there.
func (w *visit) reachesAll(least int) {
	w.t.Helper()
	var been []string
	for range 200 {
		w.does(w.Key(ui.KeyTab, false))
		at := w.Focused()
		if slices.Contains(been, at) {
			break
		}
		been = append(been, at)
		if at != "" && !w.shows(at) {
			w.t.Errorf("the keyboard is at %q, which is not on the screen", at)
		}
		// The help may stand over the box and out of view, and the key leads there too.
		help := helpBeside(at)
		if _, there := w.Tree().Lookup(help); there && help != at {
			w.hits(words.KeyExplain)
			if w.Focused() != help {
				w.t.Errorf("%s leads from %q to %q", words.KeyExplain, at, w.Focused())
			}
			w.does(w.Key(ui.KeyTab, false))
			if w.Focused() != at {
				w.t.Errorf("the Tab key leads from the help of %q to %q", at, w.Focused())
			}
			been = append(been, help)
		}
	}
	for _, n := range w.Tree().AccessibilityTree() {
		if slices.Contains(pressedOrTyped, n.Role) && !n.Disabled && !slices.ContainsFunc(been, sameStop(n.WidgetID)) {
			w.t.Errorf("the keyboard never comes to %s %q (%s)", n.Role, n.Name, n.WidgetID)
		}
	}
	if len(been) < least {
		w.t.Fatalf("the keyboard came to %d places only: %v", len(been), been)
	}
}

// helpBeside is the question mark of the setting whose control this is, or the same again
// for a control of no setting.
func helpBeside(control string) string {
	at, _, _ := strings.Cut(control, "::")
	if at, found := strings.CutPrefix(at, kit.ControlOf("")); found {
		return kit.HelpOf(at)
	}
	return control
}

// sameStop says that two controls are one stop of the Tab key: the values of a
// row are, and the arrows go between them.
func sameStop(as string) func(string) bool {
	row, _, _ := strings.Cut(as, "::=")
	return func(id string) bool { one, _, _ := strings.Cut(id, "::="); return one == row }
}

// tabs goes on with the Tab key until something has the keyboard.
func (w *visit) tabs(to string) {
	w.t.Helper()
	for range 200 {
		if n, there := w.Tree().Lookup(w.Focused()); there && (n.ID == to || strings.Contains(n.ID, to)) {
			return
		}
		w.does(w.Key(ui.KeyTab, false))
	}
	w.t.Fatalf("200 presses of Tab did not come to %q", to)
}

func (w *visit) shows(id string) bool {
	return slices.ContainsFunc(w.Things(), func(thing hand.Thing) bool { return thing.ID == id })
}
