package guard

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// startFontsChild marks the process of its own this guard measures in.
const startFontsChild = "TFG_START_FONTS_CHILD"

// Building the settings screen loads no font of the system for the names of the
// languages.
//
// Each language stands in the list under its own name, and measuring the
// Chinese, Japanese and Korean ones made the toolkit read and keep a font for
// each - 79 MB of live heap from the first second, for everybody, found by the
// release ritual on 2026-12-25 and by nothing in CI.
//
// In a process of its own, because the toolkit keeps a font it has loaded and
// any guard before this one may have loaded them. The canary is in the test:
// the same names, measured by the toolkit, have to cost more than the menu was
// allowed to. Where they do not, this system has no such fonts and there is
// nothing here to see.
func TestTheListOfLanguagesLoadsNoFontUntilItIsOpened(t *testing.T) {
	const name = "TestTheListOfLanguagesLoadsNoFontUntilItIsOpened"
	if os.Getenv(startFontsChild) != "1" {
		run := exec.Command(os.Args[0], "-test.run=^"+name+"$", "-test.v")
		run.Env = append(os.Environ(), startFontsChild+"=1")
		out, err := run.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "--- PASS: "+name) {
			t.Fatalf("%s did not pass in its own process (%v):\n%s", name, err, out)
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, "startfonts_test.go") {
				t.Log(strings.TrimSpace(line))
			}
		}
		return
	}

	const allowed = 4 << 20
	newTestApp().Settings().SetTheme(parts.Theme())
	var names, asian []string
	for _, language := range text.Languages() {
		names = append(names, language.Name)
		if strings.IndexFunc(language.Name, func(r rune) bool {
			return unicode.In(r, unicode.Han, unicode.Hangul)
		}) >= 0 {
			asian = append(asian, language.Name)
		}
	}
	if len(asian) < 4 {
		t.Fatalf("only %d names of languages are in Asian letters (%v), so this measured nothing", len(asian), asian)
	}

	// Whatever a first measurement builds once is not the menu's to answer for.
	size := theme.TextSize()
	fyne.MeasureText("Polski", size, fyne.TextStyle{})
	before := liveHeap()
	menu := parts.Menu(parts.NewChooser(names, nil))
	room := menu.MinSize().Width
	cost := int64(liveHeap()) - int64(before)

	before = liveHeap()
	widest := float32(0)
	for _, word := range asian {
		widest = fyne.Max(widest, fyne.MeasureText(word, size, fyne.TextStyle{}).Width)
	}
	fonts := int64(liveHeap()) - int64(before)
	t.Logf("the menu took %d KB, and its Asian names measured by the toolkit take %d KB", cost>>10, fonts>>10)

	if cost > allowed {
		t.Errorf("a menu of the languages took %d MB before anybody opened it, and %d is allowed - "+
			"something measures the names in Asian letters with a font of the system", cost>>20, int64(allowed)>>20)
	}
	if room < widest {
		t.Errorf("the menu is %.1f wide and a name in it needs %.1f, so that name is drawn cut off", room, widest)
	}
	if fonts <= allowed && cost <= allowed {
		t.Logf("this system loads %d KB for the names, so it has no fonts big enough to tell the two apart", fonts>>10)
	}
}
