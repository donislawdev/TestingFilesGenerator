package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/hand"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// TestEveryThemeCanBeRead holds each colour a person reads to the ground it is
// written on, in every theme there is.
func TestEveryThemeCanBeRead(t *testing.T) {
	for _, theme := range kit.Themes() {
		pairs := theme.Readings()
		if len(pairs) < 40 {
			t.Fatalf("theme %s names only %d pairs of colours", theme.ID, len(pairs))
		}
		for _, said := range unreadable(pairs) {
			t.Errorf("theme %s: %s", theme.ID, said)
		}
		// The canary: one text of this theme in a grey a little lighter than what it
		// is written on.
		ground := pairs[0].Ground
		faint := color.NRGBA{R: ground.R ^ 16, G: ground.G ^ 16, B: ground.B ^ 16, A: 255}
		pairs = append(slices.Clone(pairs), kit.Reading{What: "a planted text", Words: faint, Ground: ground, Least: pairs[0].Least})
		if bad := unreadable(pairs); len(bad) != 1 || !strings.Contains(bad[0], "a planted text") {
			t.Fatalf("theme %s: a text nobody can read was planted, and %v is found", theme.ID, bad)
		}
	}
}

// unreadable is the pairs that are too close to each other.
func unreadable(pairs []kit.Reading) (bad []string) {
	for _, r := range pairs {
		if got := contrast(r.Words, r.Ground); got < r.Least {
			bad = append(bad, fmt.Sprintf("%s has a contrast of %.2f and needs %.1f", r.What, got, r.Least))
		}
	}
	return bad
}

// TestEveryKindOfFieldHasAControl asks the window for a control of each kind of
// field there is, so a new kind cannot come to a form that has nothing to draw.
func TestEveryKindOfFieldHasAControl(t *testing.T) {
	none := func(kinds []page.Kind) []page.Kind { return slices.DeleteFunc(slices.Clone(kinds), kit.HasControl) }
	for _, k := range none(page.Kinds()) {
		t.Errorf("a field of kind %d has no control in the window", k)
	}
	// The canary: a kind nobody made a control for, among the others.
	if got := none(append(page.Kinds(), page.Kind(99))); !slices.Equal(got, []page.Kind{99}) {
		t.Fatalf("kind 99 was planted, and %v is found to have no control", got)
	}
}

// layoutAlone are the parts that only put others in their place. They have no
// look of their own, so there is nothing of them to show.
var layoutAlone = map[string]string{
	"Beside":      "puts parts next to each other where there is room, and under each other where there is none",
	"Space":       "takes the room that is left",
	"Columns":     "puts two blocks next to each other in a large window",
	"BesideList":  "stands next to a list",
	"Workbench":   "a screen with a bar at its foot",
	"AboveBar":    "what stands over that bar",
	"SetColumn":   "the column of the set",
	"InSetColumn": "one thing in that column",
	"GroupInSet":  "the name of a group in that column",
	"Page":        "keeps what is read from being wider than a line is easy to follow",
	"Frame":       "the rail and the screen beside it, which is the whole window",
	"Pieces":      "is the catalogue",
}

// TestTheCatalogueShowsEveryPart reads the names of all the parts from the kit and
// looks for each in the catalogue.
func TestTheCatalogueShowsEveryPart(t *testing.T) {
	folder := filepath.Join(repoRoot(t), "internal", "gui", "kit")
	parts, shown := partsOf(t, folder)
	if len(parts) < 25 {
		t.Fatalf("only %d parts were found in the kit: %v", len(parts), parts)
	}
	for _, said := range catalogueLeaves(parts, shown, layoutAlone) {
		t.Error(said)
	}
	// The canaries: a part nobody shows, one that is shown and said to have no look,
	// and one that is spoken of and is gone.
	for name, planted := range map[string][]string{
		"nobody shows it": catalogueLeaves(append(slices.Clone(parts), "Planted"), shown, layoutAlone),
		"it is shown":     catalogueLeaves(parts, shown, with(layoutAlone, "Button")),
		"it is gone":      catalogueLeaves(parts, shown, with(layoutAlone, "Planted")),
	} {
		if len(planted) != 1 {
			t.Fatalf("a part was planted that is wrong because %s, and this is said: %v", name, planted)
		}
	}
}

func with(alone map[string]string, name string) map[string]string {
	alone = maps.Clone(alone)
	alone[name] = "planted"
	return alone
}

// catalogueLeaves is what is wrong with the catalogue: the parts it does not show, and
// what alone says about parts that is not so.
func catalogueLeaves(parts []string, shown map[string]bool, alone map[string]string) (said []string) {
	for _, name := range parts {
		_, only := alone[name]
		switch {
		case only && shown[name]:
			said = append(said, name+" is said to have no look of its own and the catalogue shows it")
		case !only && !shown[name]:
			said = append(said, "the catalogue does not show "+name+".\nAdd it to internal/gui/kit/pieces.go in every state it has, "+
				"or say in layoutAlone why there is nothing to show.")
		}
	}
	for name := range alone {
		if !slices.Contains(parts, name) {
			said = append(said, "layoutAlone speaks of "+name+" and the kit has no such part")
		}
	}
	return said
}

// partsOf is the parts a screen can use, and which of them the catalogue uses.
func partsOf(t *testing.T, folder string) (parts []string, shown map[string]bool) {
	t.Helper()
	shown = map[string]bool{}
	files, err := filepath.Glob(filepath.Join(folder, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		tree, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range tree.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && isPart(f) {
				parts = append(parts, f.Name.Name)
			}
		}
		if filepath.Base(path) != "pieces.go" {
			continue
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if name, ok := call.Fun.(*ast.Ident); ok {
					shown[name.Name] = true
				}
			}
			return true
		})
	}
	return parts, shown
}

func isPart(f *ast.FuncDecl) bool {
	if f.Recv != nil || !f.Name.IsExported() || f.Type.Results == nil || len(f.Type.Results.List) != 1 {
		return false
	}
	name, ok := f.Type.Results.List[0].Type.(*ast.Ident)
	return ok && name.Name == "Element"
}

// wear dresses the window for one test and takes it back after it. The look
// belongs to the whole program, so tests that change it do not run side by side.
func wear(t *testing.T, theme string, text float64) {
	t.Helper()
	kit.Wear(kit.ThemeNamed(theme), text)
	t.Cleanup(func() { kit.Wear(kit.ThemeNamed(""), 1) })
}

// TestTheCatalogueOpensInEveryTheme builds every part in every state, in each
// theme, in a small window with large text and in a large one, and presses what
// comes over the window.
func TestTheCatalogueOpensInEveryTheme(t *testing.T) {
	for _, theme := range kit.Themes() {
		for _, w := range []struct{ width, height, text float64 }{{1080, 640, 1.5}, {1920, 1040, 1}} {
			wear(t, theme.ID, w.text)
			var on *kit.Surface
			on = kit.NewSurface(func() kit.Element { return kit.Pieces(on, func(string) {}) })
			on.Failed = func(err error) { t.Errorf("theme %s at %vx%v: %v", theme.ID, w.width, w.height, err) }
			h, err := hand.Without(on, w.width, w.height, w.text)
			if err != nil {
				t.Fatalf("theme %s at %vx%v: %v", theme.ID, w.width, w.height, err)
			}
			if said := walkedThrough(h); said != "" {
				t.Errorf("theme %s at %vx%v: %s", theme.ID, w.width, w.height, said)
			}
		}
	}
	// The canary: a tree the library refuses, one part standing in it twice.
	twice := kit.Title("one")
	if _, err := hand.Without(kit.NewSurface(func() kit.Element { return kit.Column(kit.GapS, twice, twice) }), 1080, 640, 1); err == nil {
		t.Fatal("a part that stands in the window twice was taken")
	}
}

// walkedThrough goes down the catalogue, brings up what comes over a window and
// says what did not go as it should.
func walkedThrough(h *hand.Hand) string {
	if !h.Sees("Parts of the window") {
		return "its heading is not on the screen"
	}
	for _, over := range []struct{ press, shows, gone string }{
		{"Show it, With more to say", "Dismiss", ""},
		{"Ask it, Before deleting", "Delete 16 files", "Only the files this run made."},
		{"Ask it, Too long", "Cancel", "Cancel"},
	} {
		if err := h.Reach("scroll-pieces", over.press); err != nil {
			return err.Error()
		}
		if err := h.Press(over.press); err != nil {
			return err.Error()
		}
		if !h.Sees(over.shows) {
			return "after a press of " + over.press + " there is no " + over.shows
		}
		if over.gone == "" {
			continue
		}
		if err := h.Key(ui.KeyEscape, false); err != nil {
			return err.Error()
		}
		if h.Sees(over.gone) {
			return "Escape left the question on the screen: " + over.gone
		}
	}
	if !slices.Contains(h.Heard(), "The folder did not open. It may have been moved or deleted since.") {
		return "a message in the corner is only for the eye"
	}
	// The form stands last, and its last field is the end of the page.
	if err := h.Reach("scroll-pieces", "A group with less in it"); err != nil {
		return err.Error()
	}
	return ""
}

// drawingLibrary is what the window is drawn with, and knowsIt the packages that
// may name it. Everything else would have to change with it.
const drawingLibrary = "github.com/wailsapp/wails"

var knowsIt = map[string]string{
	"internal/gui/kit":  "every part of the window is made there",
	"internal/gui/host": "the window as the system knows it",
	"internal/gui/hand": "uses the window the way a person does, for guards and probes",
}

// neverUsed are the parts of that library that can reach a network by themselves.
var neverUsed = []string{"/pkg/fluidui/maps", "/pkg/fluidui/automation", "/pkg/updater"}

// fetching are its widgets and settings that load what an address names.
var fetching = []string{"NewMap", "NewMarkdownView", "NewSystemWebView", "ImageSource", "Source"}

// TestOnlyThePackagesThatDrawKnowTheDrawingLibrary reads the imports of the whole
// program, on every system.
func TestOnlyThePackagesThatDrawKnowTheDrawingLibrary(t *testing.T) {
	uses := map[string]int{}
	for _, p := range shippedSource(t) {
		for _, file := range p.files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, said := range drawsBeside(p.rel, string(raw)) {
				if said == "" {
					uses[p.rel]++
					continue
				}
				t.Errorf("%s/%s %s", p.rel, filepath.Base(file), said)
			}
		}
	}
	for rel := range knowsIt {
		if uses[rel] == 0 && rel != "internal/gui/hand" {
			t.Errorf("%s is said to know the drawing library and does not use it", rel)
		}
	}
	// The canaries: a screen that draws, and the kit showing a map.
	screen := "package screens\nimport ui \"github.com/wailsapp/wails/v3/pkg/fluidui\"\nvar _ = ui.NewUI"
	world := "package kit\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui/maps\"\nvar _ = maps.New"
	page := "package kit\nimport ui \"github.com/wailsapp/wails/v3/pkg/fluidui\"\nvar _ = ui.NewMarkdownView"
	picture := "package kit\nimport ui \"github.com/wailsapp/wails/v3/pkg/fluidui\"\nvar _ = ui.NewImage(ui.ImageProps{Source: address})"
	for src, rel := range map[string]string{screen: "internal/gui/screens", world: "internal/gui/kit", page: "internal/gui/kit", picture: "internal/gui/kit"} {
		if firstSaid(drawsBeside(rel, src)) == "" {
			t.Fatalf("this was not noticed in %s:\n%s", rel, src)
		}
	}
	// What the library brings along without being asked: a font of 16 MB that is
	// fetched, and a way to drive the window from outside.
	for _, linked := range linkedPackages(t, "../../cmd/tfg-gui") {
		if strings.HasPrefix(linked, drawingLibrary) && (strings.HasSuffix(linked, "/assets/cjk") || strings.HasSuffix(linked, "/automation")) {
			t.Errorf("the window carries %s, which it did not on 2026-12-29", linked)
		}
	}
}

// firstSaid is the first thing that is wrong, or nothing.
func firstSaid(all []string) string {
	i := slices.IndexFunc(all, func(s string) bool { return s != "" })
	if i < 0 {
		return ""
	}
	return all[i]
}

// drawsBeside is what is wrong with the way a file uses the drawing library, with
// an empty line for a use that is in order.
func drawsBeside(rel, src string) (said []string) {
	tree, err := parser.ParseFile(token.NewFileSet(), rel, src, 0)
	if err != nil {
		return []string{"cannot be read: " + err.Error()}
	}
	names := map[string]bool{}
	for _, im := range tree.Imports {
		path, _ := strconv.Unquote(im.Path.Value)
		if !strings.HasPrefix(path, drawingLibrary) {
			continue
		}
		if _, may := knowsIt[rel]; !may {
			said = append(said, "imports "+path+".\nA screen is made of parts from internal/gui/kit, so the library can be changed in one place.")
			continue
		}
		if slices.ContainsFunc(neverUsed, func(part string) bool { return strings.Contains(path, part) }) {
			said = append(said, "imports "+path+", which can reach a network by itself. This program connects to nothing.")
			continue
		}
		said = append(said, "")
		name := filepath.Base(path)
		if im.Name != nil {
			name = im.Name.Name
		}
		names[name] = true
	}
	of := func(e ast.Expr) string {
		if s, ok := e.(*ast.SelectorExpr); ok {
			if from, ok := s.X.(*ast.Ident); ok && names[from.Name] {
				return s.Sel.Name
			}
		}
		return ""
	}
	use := func(name string) {
		if slices.Contains(fetching, name) {
			said = append(said, "uses "+name+", which loads what an address names. This program connects to nothing.")
		}
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			use(of(n))
		case *ast.CompositeLit:
			for _, e := range n.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok && of(n.Type) != "" {
					if key, ok := kv.Key.(*ast.Ident); ok {
						use(key.Name)
					}
				}
			}
		}
		return true
	})
	return said
}

// TestWhatIsSaidBeforeThereIsAWindowIsKept posts to a surface before a window has it.
// The size of the screen is asked for on another thread as soon as the window shows,
// and an answer that came too early used to be dropped without a word.
func TestWhatIsSaidBeforeThereIsAWindowIsKept(t *testing.T) {
	on := kit.NewSurface(func() kit.Element { return kit.Space() })
	var heard []int
	on.Post(func() { heard = append(heard, 1) })
	on.Post(func() { heard = append(heard, 2) })
	if len(heard) > 0 {
		t.Fatal("it ran with no window to run on")
	}
	h, err := hand.Without(on, 400, 300, 1)
	if err != nil {
		t.Fatal(err)
	}
	on.Post(func() { heard = append(heard, 3) })
	if err := h.Settle(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(heard, []int{1, 2, 3}) {
		t.Errorf("the window heard %v", heard)
	}
}

// A person can have several monitors and drag the window from a large one to a small one.
// The window is never larger there than the monitor, what the person chose comes back on
// the large one, and the keys for larger and smaller work on both.
func TestTheWindowFitsTheMonitorItIsOn(t *testing.T) {
	// offTheEdge says how a rule for the size leaves the window larger than a monitor.
	offTheEdge := func(wears func(on kit.Monitor, chosen int) int) string {
		for _, on := range monitors() {
			for _, chosen := range kit.WholeSizes {
				got := wears(on, chosen)
				tooWide, tooHigh := kit.LeastWidth*got > on.Width*100, kit.LeastHeight*got > on.Height*100
				if (tooWide || tooHigh) && got != kit.WholeSizes[0] {
					return fmt.Sprintf("%d%% chosen, %d%% worn on %dx%d", chosen, got, on.Width, on.Height)
				}
			}
		}
		return ""
	}
	if offTheEdge(kit.Monitor.Wears) != "" {
		t.Errorf("the window is larger than the monitor: %s", offTheEdge(kit.Monitor.Wears))
	}
	if offTheEdge(func(_ kit.Monitor, chosen int) int { return chosen }) == "" {
		t.Error("a window that never looks at the monitor was planted and not found")
	}

	large := kit.Monitor{Width: 3840, Height: 2112}
	for _, chosen := range kit.WholeSizes {
		if got := large.Wears(chosen); got != chosen {
			t.Errorf("%d%% was chosen, and a monitor with room for it has %d%%", chosen, got)
		}
		if got := (kit.Monitor{}).Wears(chosen); got != chosen {
			t.Errorf("%d%% was chosen, and it is %d%% before the monitor is measured", chosen, got)
		}
	}
	for _, on := range monitors() {
		stepsWork(t, on)
	}
}

// stepsWork goes from every size to the next one up and down, also from one the monitor
// has no room for.
func stepsWork(t *testing.T, on kit.Monitor) {
	t.Helper()
	offers := on.Offers()
	for _, chosen := range kit.WholeSizes {
		worn := on.Wears(chosen)
		at := slices.Index(offers, worn)
		if at < 0 {
			t.Fatalf("%dx%d: %d%% is worn and not among %v", on.Width, on.Height, worn, offers)
		}
		if up, want := on.Next(chosen, 1), offers[min(at+1, len(offers)-1)]; up != want {
			t.Errorf("%dx%d: larger than %d%% is %d%%, not %d%%", on.Width, on.Height, worn, up, want)
		}
		if less, want := on.Next(chosen, -1), offers[max(at-1, 0)]; less != want {
			t.Errorf("%dx%d: smaller than %d%% is %d%%, not %d%%", on.Width, on.Height, worn, less, want)
		}
	}
}

// monitors are the common ones at the scales people have, without a bar of the system 48
// points high, and one on its side.
func monitors() []kit.Monitor {
	var all []kit.Monitor
	for _, size := range [][2]int{{1920, 1080}, {1920, 1200}, {2560, 1440}, {3440, 1440}, {3840, 2160}, {1080, 1920}, {1366, 768}} {
		for _, scale := range []int{100, 125, 150, 175, 200, 225, 300} {
			all = append(all, kit.Monitor{Width: size[0] * 100 / scale, Height: size[1]*100/scale - 48})
		}
	}
	return all
}
