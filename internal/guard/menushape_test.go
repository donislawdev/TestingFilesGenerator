package guard

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// What this defends. A control you press to open a list is not drawn as a
// control you click into and type.
//
// Why it needed a guard. Measured off the stored trees on 2026-08-25, which is
// what named the defect: the format menu was 808x25 filled with
// inputBackground at #38383D, and the box for a size on the same screen was
// filled with inputBackground at #38383D. The same colour to the byte, the same
// corner radius, the same width. On the preset screen a box to type a spread
// into and a menu of file kinds sat one directly above the other, and the only
// thing telling them apart was a 20 px arrow at x=782 - 746 px from the value
// it belonged to.
//
// Why width and not colour. The surfaces of this window are page 11.3, panel
// 17.2, field 23.7 and open list 30.8 L*, four levels inside 19.6, and the
// button colour sits 1.84 L* off the panel it would be drawn on. That is under
// the 10 this project holds itself to, so a menu painted as a button would have
// disappeared instead. There is nowhere to put a fifth surface - counted on
// 2026-08-24 - which is why this is a question about shape.
//
// How it is asked. Against the boxes on the SAME screen rather than against a
// number written here, because the claim is a relationship: whatever the column
// is that day, a menu is not the width of it. A menu that goes back to taking
// the column is a menu as wide as the widest box beside it, and that is the
// state this refuses.
func TestAMenuIsNotDrawnAsWideAsABoxToTypeIn(t *testing.T) {
	ourTheme(t)
	content, _ := laidOutWindow(t)

	checked := 0
	for _, tab := range allTabs() {
		screen := selectTab(t, content, tab)
		menus, boxes := menusOn(screen), typingBoxesOn(screen)
		if len(menus) == 0 || besideNoBoxByDesign(t, tab, boxes) {
			continue
		}
		widest := float32(0)
		for _, box := range boxes {
			if w := box.Size().Width; w > widest {
				widest = w
			}
		}
		if widest == 0 {
			t.Fatalf("the %s screen has %d menus and no box to type in that was laid out,"+
				" so there is nothing to compare them against", tab, len(menus))
		}
		for _, menu := range menus {
			got := menu.Size().Width
			if got == 0 {
				t.Fatalf("a menu on the %s screen was never laid out, so its width says nothing", tab)
			}
			if got >= widest {
				t.Errorf("a menu of %v on the %s screen is %.0f px, and the widest box to type in"+
					" beside it is %.0f. At that width the two are one shape and the only thing"+
					" saying which is which is the arrow at the far end.\n"+
					"What to do: parts.Menu holds a menu to what its values need.",
					menu.Options, tab, got, widest)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no screen has a menu, so this guard checked nothing")
	}
	t.Logf("%d menus, none of them the width of the boxes beside them", checked)
}

// And the width it is held to still shows every value it has.
//
// This is the other half and it is not decoration: the first cut of the narrow
// menu on 2026-08-25 sized the box for a CLOSED menu, and the list it opens
// puts a tick column and a picture in front of the word. The format box came
// out at 119 px and handed the longest format id a slot of 55 px for 67 px of
// word - twelve pixels of the name cut off, in the list that exists to show it.
//
// Asked of the slot the row was actually given against the width the toolkit
// says each value needs, so it repeats neither parts.menuWidth nor
// parts.RowWidthFor. A guard that recomputed the production arithmetic would
// agree with a wrong answer.
func TestEveryValueInAMenuFitsInTheListItOpens(t *testing.T) {
	ourTheme(t)
	content, _ := laidOutWindow(t)

	checked := 0
	tightest, tightestIn := float32(0), float32(0)
	for _, tab := range allTabs() {
		screen := selectTab(t, content, tab)
		for _, menu := range menusOn(screen) {
			if len(menu.Options) == 0 {
				continue
			}
			menu.Tapped(&fyne.PointEvent{})
			list := menu.Opened()
			if list == nil {
				t.Fatalf("pressing a menu of %v on the %s screen opened no list", menu.Options, tab)
			}
			words := drawnValues(menu)
			slot := wordSlotOf(t, list, words)
			for _, option := range words {
				needs := fyne.MeasureText(option, theme.TextSize(), fyne.TextStyle{}).Width
				if needs > tightest {
					tightest, tightestIn = needs, slot
				}
				if needs > slot {
					t.Errorf("%q in the menu on the %s screen needs %.0f px and its row gives it %.0f,"+
						" so it is cut off in the list that exists to show it.\n"+
						"What to do: parts.menuWidth takes the wider of what the closed box needs"+
						" and what a row of the open list needs - see parts.RowWidthFor.",
						option, tab, needs, slot)
				}
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no menu opened a list, so this guard checked nothing")
	}
	t.Logf("%d menus opened, every value fits. The tightest is %.0f px of word in a %.0f px slot", checked, tightest, tightestIn)
}

// drawnValues is every value of a menu as its list draws it: a menu whose values
// are words of the command line (none, bearer) shows them in the window's own
// words (no token, bearer token), and those are what has to fit.
func drawnValues(menu *parts.Chooser) []string {
	if menu.ShownAs == nil {
		return menu.Options
	}
	out := make([]string, len(menu.Options))
	for i, v := range menu.Options {
		out[i] = menu.ShownAs(v)
	}
	return out
}

// wordSlotOf is the room a row of this list gives its words.
//
// Read off a row that is being drawn rather than worked out, because what a
// person sees is the size the layout gave the text. Every row of one list is
// laid out to the same width, so one is enough - and it has to be one the list
// is showing, since a list with a ceiling draws only the rows under it.
func wordSlotOf(t *testing.T, list *parts.OpenList, options []string) float32 {
	t.Helper()
	for _, option := range options {
		row := list.RowShowing(option)
		if row == nil {
			continue
		}
		for _, drawn := range test.WidgetRenderer(row).Objects() {
			words, is := drawn.(*canvas.Text)
			if !is || words.Text != option {
				continue
			}
			if words.Size().Width == 0 {
				t.Fatalf("the row for %q was never laid out, so the room it gives its words says nothing", option)
			}
			return words.Size().Width
		}
	}
	t.Fatalf("the open list is drawing no row for any of %v, so there is no slot to measure", options)
	return 0
}

// menusOn is every menu of a screen, and typingBoxesOn every box to type in.
//
// Both by walking the tree rather than by asking the screen, so a menu added
// tomorrow is held to the same rule without anybody remembering to add it.
func menusOn(screen fyne.CanvasObject) []*parts.Chooser {
	var found []*parts.Chooser
	walk(screen, func(o fyne.CanvasObject) {
		if menu, is := o.(*parts.Chooser); is {
			found = append(found, menu)
		}
	})
	return found
}

// besideNoBoxByDesign says whether a screen is the one whose menus stand beside
// no box to type in, so that a guard comparing a menu with the boxes beside it
// has nothing to compare on it. Preferences holds one menu, the language, and
// one box - the size of the memory setting, in a section of its own, on the
// screen only while Custom is chosen, and held to the width of a number rather
// than to the column. Neither guard's question is about that pair: the two are
// never in one section, the box is not the column a menu could grow to, and
// the language is not a setting drawn anywhere else at another width.
//
// Named rather than skipped whenever a screen comes back with no box: a screen
// that lost its boxes to a renamed part would otherwise pass these guards by
// not looking. Held both ways - the day the count of boxes on the named screen
// changes, the name stops being true out loud.
func besideNoBoxByDesign(t *testing.T, tab string, boxes []*parts.Entry) bool {
	t.Helper()
	if tab != text.TabPreferences() {
		return false
	}
	if len(boxes) != preferencesBoxes {
		t.Errorf("the %s screen holds %d box(es) to type in and is named as holding %d, the size of the memory setting",
			tab, len(boxes), preferencesBoxes)
	}
	return true
}

// preferencesBoxes is how many boxes to type in the Preferences screen holds:
// the size of the memory setting.
const preferencesBoxes = 1

func typingBoxesOn(screen fyne.CanvasObject) []*parts.Entry {
	var found []*parts.Entry
	walk(screen, func(o fyne.CanvasObject) {
		if box, is := o.(*parts.Entry); is {
			found = append(found, box)
		}
	})
	return found
}

// What this defends. A menu is at least as wide as the toolkit says it needs to
// show what it is showing.
//
// Why it needed a guard, and it is a defect somebody looked straight at.
// Reported by the owner on 2026-08-28 from the running window and then rendered:
// the format menu in a row of an archive's contents drew "(Select ..." - the
// placeholder cut off in the middle of the word it exists to show. Measured with
// tools/probes/menuwidth: that box was 97.75 px and the toolkit's own answer for
// what it needs was 119.91.
//
// How it is asked. Against MinSize, which is the widget's own claim about the
// room its text takes, rather than against arithmetic repeated here. That is
// deliberate for two reasons. A guard that recomputed parts.menuWidth would
// agree with a wrong answer. And the string being measured is one the toolkit
// puts in by itself - fyne v2.8.2 widget/select.go line 98 substitutes its
// default placeholder while the renderer is made - so the only party that knows
// what a menu will end up showing is the menu.
//
// Asked twice, and the second half is what the floor in parts.menuWidth is for.
// Laid out, a menu in the form's grid is as wide as the columns it takes rather
// than as wide as it asks, so the room it is given can cover the toolkit's
// words while the width it ASKS for does not - and the first layout that gives
// it exactly what it asks cuts them. Measured on 2026-10-19 with the floor taken
// out: the damage menu asked for 112.86 px against the toolkit's 124.23 and was
// still given 124.96, one column of the narrowest window, so the layout half
// stayed green by 0.73 px and the mutation run scored the floor a HOLE.
func TestAMenuIsWideEnoughForTheWordsTheToolkitPutsInIt(t *testing.T) {
	ourTheme(t)

	checked := 0
	tightest, tightestIn := float32(0), float32(0)
	asked := map[*parts.Chooser]bool{}
	inEveryMenuLayout(t, func(l menuLayout) {
		for _, menu := range l.menus {
			needs := menu.MinSize().Width
			if !asked[menu] {
				asked[menu] = true
				if wants := parts.Menu(menu).MinSize().Width; wants < needs {
					t.Errorf("a menu of %v on the %s screen asks for %.2f px and the toolkit says it needs"+
						" %.2f to show what is in it, so a layout that gives it what it asks cuts the words off.\n"+
						"What to do: parts.menuWidth is what decides this width.",
						menu.Options, l.tab, wants, needs)
				}
			}
			room, shown, err := widthShown(menu, l.buried)
			if err != nil {
				t.Errorf("a menu of %v on %s %v", menu.Options, l, err)
				continue
			}
			if !shown {
				continue
			}
			if room < needs {
				t.Errorf("a menu of %v on %s is %.2f px and the toolkit says it needs"+
					" %.2f to show what is in it, so the words are cut off in the box that"+
					" exists to show them.\n"+
					"What to do: parts.menuWidth is what decides this width.",
					menu.Options, l, room, needs)
			}
			if slack := room - needs; tightest == 0 || slack < tightest {
				tightest, tightestIn = slack, room
			}
			checked++
		}
	})
	if checked == 0 {
		t.Fatal("no menu was laid out, so this guard checked nothing")
	}
	t.Logf("%d menus laid out, all wide enough. The tightest has %.2f px to spare in %.2f", checked, tightest, tightestIn)
}

// And no menu is narrower than the boxes it stands beside.
//
// This is the owner's report of 2026-08-28 rather than a preference. The format
// menu on the preset screen sat between a limit and a seed, both 140 px, and was
// 97.75 - so the same setting was 140 px on the single batch screen and 98 on
// this one, because the width came from how long the words "targz" and "pdf"
// happen to be. Nothing was cut off. What was wrong is that a control this
// window never draws under 140 px was drawn at 98.
//
// Asked against the narrowest box laid out on the SAME screen, for the reason
// its sibling above is asked against the widest: the claim is a relationship
// between the controls a person sees together, not a number written down twice.
// Boxes with no width are left out. When this was written the two ways of
// stating a size that the switch hid were laid out at nought and minus three,
// and a floor taken from those would have been no floor at all. None is today
// - measured 2026-09-16, after the switch became segments - and the rule stays
// for the day a hidden box is laid out at nothing again.
//
// In the narrowest window too, which is the only width at which the floor of
// parts.menuWidth shows - see inEveryMenuLayout.
func TestNoMenuIsNarrowerThanTheBoxesItStandsBeside(t *testing.T) {
	ourTheme(t)

	checked := 0
	inEveryMenuLayout(t, func(l menuLayout) {
		boxes := typingBoxesOn(l.screen)
		if len(l.menus) == 0 || besideNoBoxByDesign(t, l.tab, boxes) {
			return
		}
		narrowest := float32(0)
		for _, box := range boxes {
			w := box.Size().Width
			if w <= 0 {
				continue
			}
			if narrowest == 0 || w < narrowest {
				narrowest = w
			}
		}
		if narrowest == 0 {
			t.Fatalf("%s has %d menus and no box to type in that was laid out,"+
				" so there is nothing to compare them against", l, len(l.menus))
		}
		for _, menu := range l.menus {
			got, shown, err := widthShown(menu, l.buried)
			if err != nil {
				t.Errorf("a menu of %v on %s %v", menu.Options, l, err)
				continue
			}
			if !shown {
				continue
			}
			if got < narrowest {
				t.Errorf("a menu of %v on %s is %.2f px and the narrowest box beside it"+
					" is %.2f, so one setting is drawn shorter here than the same setting is"+
					" elsewhere in this window.\n"+
					"What to do: parts.menuWidth holds a menu to parts.NumericWidth at the least.",
					menu.Options, l, got, narrowest)
			}
			checked++
		}
	})
	if checked == 0 {
		t.Fatal("no screen has a menu, so this guard checked nothing")
	}
	t.Logf("%d menus laid out, none of them narrower than the boxes beside them", checked)
}

// menuLayout is one screen laid out at one width, while it stands.
type menuLayout struct {
	tab    string
	width  float32
	screen fyne.CanvasObject
	menus  []*parts.Chooser
	buried map[fyne.CanvasObject]bool
}

func (l menuLayout) String() string {
	return fmt.Sprintf("the %s screen in a %.0f px window", l.tab, l.width)
}

// inEveryMenuLayout hands every screen of the window to ask with every section
// on it open, twice: at the width the window opens at and at the narrowest the
// window allows.
//
// Open, because a menu in a shut section is not shown and the guards above
// step over what is not shown: the batch screen's menus of compression,
// encryption, the expected outcome and its reason were measured by none of
// them until 2026-10-19.
//
// Narrowest, because a field in the form's grid is as wide as the columns it
// takes rather than as wide as it asks (parts.Grid), so at the opening width
// every menu is a column wide whatever it asks for and the floor of
// parts.menuWidth cannot show. The mutation run scored the floor's two entries
// HOLE on every Sunday from the first. Measured on 2026-10-19 with the floor
// taken out: at 1000 px every menu kept its 179 or 185 px, and in the
// narrowest window of the single batch screen (580 px) the damage menu fell
// from two columns, 265.91 px, to one, 124.96 - beside boxes of 253.91.
//
// The narrowest window is the window's, and opening a screen's sections can
// widen it for the screens after it, which is what a person who opened them
// gets too.
func inEveryMenuLayout(t *testing.T, ask func(menuLayout)) {
	t.Helper()
	content, canvas := laidOutWindow(t)
	sized, resizable := canvas.(software.WindowlessCanvas)
	if !resizable {
		t.Fatalf("the window's canvas is a %T, which cannot be resized, so the narrowest window cannot be asked", canvas)
	}
	opening := canvas.Size()
	// The window's own padding, which a window keeps round its content at
	// every width - so the narrowest window is the content's least width and
	// this much more.
	padding := opening.Width - content.Size().Width
	for _, tab := range allTabs() {
		screen := selectTab(t, content, tab)
		menusWithAnArchiveOpened(t, screen, tab, canvas)
		openEverySection(t, screen, tab)
		for _, width := range []float32{opening.Width - padding, content.MinSize().Width} {
			sized.Resize(fyne.NewSize(width+padding, opening.Height))
			content.Refresh()
			// In the state this is about, or it proves nothing: a resize the
			// window ignored would measure the wide layout twice.
			if got := content.Size().Width; got > width+1 || got < width-1 {
				t.Fatalf("the window was resized for content %.0f px wide and its content is %.0f px, so this would not measure the layout it names",
					width, got)
			}
			ask(menuLayout{tab: tab, width: width + padding, screen: screen, menus: menusOn(screen), buried: underSomethingHidden(screen)})
		}
		sized.Resize(opening)
	}
}

// openEverySection opens every shut section of a screen, the sections that
// only appear inside an opened one included, and refuses a head that stays
// shut when it is pressed - the state is asserted, not assumed.
func openEverySection(t *testing.T, screen fyne.CanvasObject, tab string) {
	t.Helper()
	for {
		opened := 0
		for _, row := range foldRows(screen) {
			if row.head.Open() {
				continue
			}
			row.head.Tapped(nil)
			if !row.head.Open() {
				t.Fatalf("pressing the head of the section %q on the %s screen left it shut", row.title, tab)
			}
			opened++
		}
		if opened == 0 {
			return
		}
	}
}

// menusWithAnArchiveOpened is every menu of a screen, including the ones that
// only exist once a batch says it holds files.
//
// Without this the row an archive's contents are typed into is invisible to
// these guards, and that row is where the defect they are about was seen. A
// screen is left exactly as it was found on every other tab.
func menusWithAnArchiveOpened(t *testing.T, screen fyne.CanvasObject, tab string, canvas fyne.Canvas) []*parts.Chooser {
	t.Helper()
	if tab != text.TabRecipe() {
		return menusOn(screen)
	}
	// An archive first, because since 2026-08-27 the offer to say what a batch
	// holds is only under a format that holds anything.
	chooseFormat(t, screen, "zip")
	pressNamed(t, screen, text.ButtonAddContents())
	if canvas != nil {
		canvas.Content().Resize(canvas.Size())
	}
	return menusOn(screen)
}

// And one setting is one menu width on every screen it stands on.
//
// The regression table has promised this sentence since 2026-08-28 under the
// guard above, and the guard above does not measure it: it compares a menu
// with the BOXES beside it, never with the same menu on another screen. So
// the format menu stood at 152 px on the single batch and batch screens and
// 140 px on the preset screen for nineteen days, measured on 2026-09-16 from
// the stored screens when parts.menuWidth stopped measuring the placeholder
// the toolkit puts into a menu that has been drawn once. A menu given its
// value before it was sized had the placeholder, and a menu sized cold did
// not - two widths for one list of twenty formats.
//
// Asked by the values a menu offers rather than by the field's name, because
// the values are what the width is computed from: two menus of the same
// values that come out different widths were measured at different moments,
// which is the defect.
func TestOneSettingIsOneMenuWidthOnEveryScreen(t *testing.T) {
	ourTheme(t)
	content, canvas := laidOutWindow(t)

	type seen struct {
		tab   string
		width float32
	}
	widths := map[string][]seen{}
	for _, tab := range allTabs() {
		screen := selectTab(t, content, tab)
		menus := menusWithAnArchiveOpened(t, screen, tab, canvas)
		buried := underSomethingHidden(screen)
		for _, menu := range menus {
			width, shown, err := widthShown(menu, buried)
			if err != nil {
				t.Errorf("a menu of %v on the %s screen %v", menu.Options, tab, err)
				continue
			}
			if !shown {
				continue
			}
			key := strings.Join(menu.Options, "\x00")
			widths[key] = append(widths[key], seen{tab, width})
		}
	}
	shared := 0
	for _, places := range widths {
		if len(places) < 2 {
			continue
		}
		shared++
		for _, p := range places[1:] {
			if p.width != places[0].width {
				t.Errorf("one menu is %.2f px on the %s screen and %.2f px on the %s screen - the same"+
					" values, two widths, so it was measured at two different moments.\n"+
					"What to do: parts.menuWidth must answer the same for a menu drawn once and a menu never drawn.",
					places[0].width, places[0].tab, p.width, p.tab)
			}
		}
	}
	if shared == 0 {
		t.Fatal("no menu stands on more than one screen, so this guard compared nothing")
	}
	t.Logf("%d menus stand on more than one screen, each one width everywhere", shared)
}
