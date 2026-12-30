package kit

import (
	"strings"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
)

// The catalogue: every part of the window in every state it has, with very long
// words and with none. It is for whoever builds the window, and it opens with
// --catalogue. The parts are the ones the screens use, so a change of a part is
// seen here at once.

const tooLong = "A very long name that nobody planned for, in a language where every word is longer than it is in English"

// piece is one part, and shown is one of its states.
type piece struct {
	name, says string
	states     []shown
	// wide parts stand one under another.
	wide bool
}

type shown struct {
	name string
	part Element
}

var (
	over  = ui.ShownState{Hovered: true}
	held  = ui.ShownState{Hovered: true, Pressed: true}
	keyed = ui.ShownState{Focused: true}
)

// What a part is called in the states most of them have, and a file and an icon to show.
const (
	atRest       = "At rest"
	underMouse   = "Under the mouse"
	withKeyboard = "With the keyboard"
	someFile     = "document-1.pdf"
	someName     = "PDF document"
	copying      = "content-copy"
)

// The parts of the catalogue are there to be looked at, so using them does nothing.
func noPick(string)           { /* only shown */ }
func noRow(int)               { /* only shown */ }
func noChange(string, string) { /* only shown */ }
func noAnswer()               { /* only shown */ }

// as draws a control in a state it is not in.
func as(p Element, s ui.ShownState) Element {
	p.e.Widget.ShowAs = &s
	return p
}

func everyState(build func() Element) []shown {
	return []shown{{atRest, build()}, {underMouse, as(build(), over)}, {"Pressed", as(build(), held)},
		{withKeyboard, as(build(), keyed)}, {"Off", build().Off(true)}}
}

// Pieces is the screen of the catalogue. wear puts another theme on.
func Pieces(on *Surface, wear func(theme string)) Element {
	names := make([]Option, len(themes))
	for i, t := range themes {
		names[i] = Option{t.ID, t.ID}
	}
	parts := []Element{
		Heading("Parts of the window", "Every part in every state it has. The screens are built only from these."),
		Filters(th.ID, names, wear)}
	for _, group := range [][]piece{buttonPieces(), choicePieces(), rowPieces(), blockPieces(), barPieces(), overPieces(on), formPieces(on)} {
		for _, p := range group {
			parts = append(parts, p.card())
		}
	}
	return Screen(Scroll("pieces", Column(GapL, parts...)))
}

func (p piece) card() Element {
	in := make([]Element, len(p.states))
	for i, s := range p.states {
		in[i] = Column(GapS, Caption(s.name), s.part)
		if p.wide {
			in[i] = in[i].Wide()
		}
	}
	body := Element{ui.FlexRow(bare(in)...).Wrap().GapXY(float64(GapL), float64(GapXL)).Align(ui.AlignStart).Fluid()}
	if p.wide {
		body = Column(GapL, in...).Wide()
	}
	return Card(Row(GapM, Title(p.name), Hint(p.says)), body)
}

func buttonPieces() []piece {
	of := func(rank Rank, word string) []shown {
		return append(everyState(func() Element { return Button(Press{Word: word, Rank: rank}) }),
			shown{"Long", Button(Press{Word: tooLong[:44], Rank: rank})})
	}
	help := func() Element { return Question("Pages", "How many pages the document has.") }
	return []piece{
		{name: "Main button", says: "There is one on a screen at most.", states: of(Main, "Create 16 files")},
		{name: "Button", says: "Every other action.", states: of(Usually, "Preview")},
		{name: "Button with a picture", says: "An action whose picture everybody knows.",
			states: everyState(func() Element { return Button(Press{Word: "Copy command", Icon: copying}) })},
		{name: "Small button", says: "An action in a line of text or under a field.", states: of(Inline, "Change")},
		{name: "Button that deletes", says: "The answer to a question, never a button of a screen.", states: of(Deletes, "Delete 16 files")},
		{name: "Picture alone", says: "For a place with no room for words. Its tooltip always says what it does.",
			states: everyState(func() Element {
				return PictureButton(copying, Press{Word: "Make a copy", Tip: "Make a copy", Keys: "Ctrl+D"})
			})},
		{name: "Question mark", says: "Holds an explanation. Point at one, or reach it with Tab.", states: []shown{
			{atRest, help()}, {underMouse, as(help(), over)}, {withKeyboard, as(help(), keyed)},
			{"Long", Question("Compression", strings.Repeat("How hard the program tries to make the content smaller. ", 6))}}},
	}
}

func choicePieces() []piece {
	paper := []Option{{"a4", "A4"}, {"a5", "A5"}, {"letter", "Letter"}}
	list := func() Element { return Pick("Paper", "a4", paper, noPick) }
	return []piece{
		{name: "Search", says: "Only over a list longer than a person sees at once.", wide: true, states: []shown{
			{"Empty", Search("piece-search", "Search formats", "", Searching{noPick, noAnswer, noAnswer})}, {"Filled", Search("piece-searched", "Search formats", "invoice", Searching{noPick, noAnswer, noAnswer})}}},
		{name: "Filters", says: "Narrow a list down. One of them is on.", states: []shown{{"One on", Filters("a5", paper, noPick)},
			{"Off", Filters("a5", paper, noPick).Off(true)}}},
		{name: "List to choose from", says: "For the heading of a screen.", states: append(everyState(list),
			shown{"Long", Pick("Long", "long", []Option{{"long", tooLong}}, noPick)})},
	}
}

// rowsAs are rows of a list in the states a row has.
func rowsAs(wide, high float64, draw func(*ui.Renderer, ui.Rect, ui.VirtualRowState, bool)) []shown {
	one := func(s ui.VirtualRowState, chosen bool) Element {
		return Element{paint(wide, high, func(r *ui.Renderer, b ui.Rect) { draw(r, b, s, chosen) })}
	}
	return []shown{{atRest, one(ui.VirtualRowState{}, false)}, {underMouse, one(ui.VirtualRowState{Hovered: true}, false)},
		{withKeyboard, one(ui.VirtualRowState{Focused: true}, false)}, {"Chosen", one(ui.VirtualRowState{}, true)}}
}

func rowPieces() []piece {
	pdf := SheetOf(catalog.Of("pdf"))
	item := func(t Item, kind ItemsKind) []shown {
		return rowsAs(size.set, kind.height(), func(r *ui.Renderer, b ui.Rect, s ui.VirtualRowState, chosen bool) {
			t.Chosen = chosen
			t.draw(r, b, s, kind)
		})
	}
	few := func(name string, kind ItemsKind, t Item) shown {
		return shown{name, Element{Items("piece "+name, kind, 1, []Item{t}, noRow).e.Width(ui.Px(size.set))}}
	}
	aTile := func(title string, favorite bool) Tile {
		return Tile{ID: title, Sheet: pdf, Title: title, Note: func() string { return "from 3.3 KB" }, Favorite: func() bool { return favorite }}
	}
	taken := aTile(someName, false)
	taken.Next = func() bool { return true }
	tile := func(name string, favorite bool, s ui.GridItemState) shown {
		t := aTile(someName, favorite)
		return shown{name, Element{paint(size.tileWide, size.tile, func(r *ui.Renderer, b ui.Rect) { t.draw(r, b, s) })}}
	}
	// Every format, so that a new one is looked at beside the others.
	formats := catalog.Formats()
	sheets := make([]shown, 0, len(formats))
	for _, f := range formats {
		sheets = append(sheets, shown{f.ID, SheetOf(f).Picture(false)})
	}
	return []piece{
		{name: "Tile", says: "One format of the gallery. Its star makes it a favorite.", states: []shown{tile(atRest, false, ui.GridItemState{}), tile(underMouse, false, ui.GridItemState{Hovered: true}),
			tile(withKeyboard, false, ui.GridItemState{Focused: true}), tile("Favorite", true, ui.GridItemState{}), {"Taken by Enter", Element{paint(size.tileWide, size.tile, func(r *ui.Renderer, b ui.Rect) { taken.draw(r, b, ui.GridItemState{}) })}}, {"In a grid", Element{Tiles("piece tiles", []Tile{aTile(tooLong, true)}, noPick, noPick, noAnswer).e.
				Size(size.tileWide+lane, size.tile+float64(GapM))}}}},
		{name: "Look", says: "A theme of the window, with a small picture of it.", wide: true, states: []shown{
			{"One chosen", Looks([]LookTile{{ID: "piece-dark", Name: "Dark", Themes: []*Theme{ThemeNamed("dark")}, Chosen: true}, {ID: "piece-light", Name: "Light", Themes: []*Theme{ThemeNamed("light")}},
				{ID: "piece-both", Name: "Same as system", Themes: []*Theme{ThemeNamed("dark"), ThemeNamed("light")}}, {ID: "piece-long", Name: tooLong, Themes: []*Theme{ThemeNamed("plum")}, Chosen: true}}, noPick)}}},
		{name: "Part of a set", says: "A row that is chosen on the left and worked on beside it.", states: append(item(Item{Sheet: pdf, Title: "10 x PDF", Note: "1 MB each"}, Parts),
			few("Wrong", Parts, Item{Sheet: pdf, Title: "10 x PDF", Note: "Needs a change", Wrong: true}), few("Long", Parts, Item{Sheet: pdf, Title: tooLong, Note: tooLong}))},
		{name: "Row with a mark", says: "Opens something.", states: append(item(Item{Icon: "settings", Title: "Content and manifest", Note: "Seed, label, list of files", Opens: true}, Marks),
			few("Name alone", Marks, Item{Icon: "build", Title: "Scan an archive"}))},
		{name: "File", says: "One file that will be made.", states: []shown{few(atRest, Files, Item{Sheet: pdf, Title: someFile, End: "1 MB"}),
			few("Long file", Files, Item{Sheet: pdf, Title: tooLong, End: "1023 MB"}), few("No picture", Files, Item{Title: "and 996 more like this"})}},
		{name: "Kinds of files", says: "One colour for each kind, the same everywhere.", states: sheets},
		{name: "Lines", says: "A long list of paths or names, which scrolls after a few.", states: []shown{{"Rows", pieceLines()}}},
		{name: "Table", says: "Files with what is known about each.", wide: true, states: []shown{{"Rows", pieceTable()}}},
	}
}

func pieceLines() Element {
	lines := []string{someFile, "photo-1.jpg", tooLong, "the last one"}
	return Element{Lines("piece lines", len(lines)-1, len(lines), func(i int) string { return lines[i] }).e.Width(ui.Px(size.set))}
}

func pieceTable() Element {
	columns := []TableColumn{{Title: "File", Width: WidthName}, {Title: "Size (B)", Width: WidthBytes, AtEnd: true}, {Title: "Should be", Width: WidthMark}, {Title: "Why"}}
	rows := []TableRow{
		{Sheet: SheetOf(catalog.Of("pdf")), Cells: []string{someFile, "1 048 576", "", "A correct PDF"}, Mark: Mark{"Accept", Fine}},
		{Sheet: SheetOf(catalog.Of("jpg")), Cells: []string{"photo-1.jpg", "2 048", "", tooLong}, Mark: Mark{"Reject", Bad}, Chosen: true},
		{Sheet: SheetOf(catalog.Of("csv")), Cells: []string{tooLong, "0", "", "The rules of the application decide"}, Mark: Mark{"Your rules decide", Careful}, Begins: true},
	}
	for i := range rows {
		rows[i].MarkIn = 2
	}
	return Element{Table("piece table", columns, len(rows), func(i int) TableRow { return rows[i] }, noRow).e.Height(ui.Px(200)).Fluid()}
}

func blockPieces() []piece {
	open := func() Element { return Button(Press{Word: "Open folder"}) }
	return []piece{
		{name: "Mark", says: "What a system should do with a file.", states: []shown{{"Accept", mark("Accept", Fine)}, {"Reject", mark("Reject", Bad)}, {"Decide", mark("Your rules decide", Careful)},
			{"All of them", Element{Answers(Mark{"Should accept 10", Fine}, Mark{"Should reject 2", Bad}).e.Width(ui.Px(size.label))}}}},
		{name: "Heading", says: "The first lines of a screen.", wide: true, states: []shown{
			{"Usual", Heading("Results", "Nothing here yet.", open())},
			{"With a folder", HeadingOver("Results", "All 75 files are ready", Path(tooLong+" in C:/Tests/tfg-out", tooLong), open())}}},
		{name: "Message", says: "Stays until it is dealt with.", wide: true, states: []shown{
			{"Good news", Notice(Fine, "All 75 files are ready", "None were skipped.", open())},
			{"To know", Notice(Plain, "Good to know", "The names of these files got a number, because the folder holds earlier ones.")},
			{"To be careful", Notice(Careful, "The run was stopped", "The 31 files that are ready are whole and stay.")},
			{"Something failed", Notice(Bad, "The folder cannot be written to", tooLong+". "+tooLong+".", Button(Press{Word: "Choose a folder"}))},
			{"One line", Notice(Fine, "10 x PDF was taken out", "", Button(Press{Word: "Undo"}))},
			{"Something runs", NoticeOf(Plain, Saying("Deleting file 3 of 75", ""), Button(Press{Word: "Stop"}))}}},
		{name: "Card on the right", says: "What the thing on the left comes to.", states: []shown{{"Facts", Element{SideCard(Title(someFile), Line(),
			Fact("Size", "1 MB (1 048 576 B)"), Fact("Folder", tooLong), Good("All should be accepted")).e.MaxHeight(ui.Px(360))}},
			{"Taller than the window", Element{Aside("piece aside", Title(someFile), Line(), Fact("Folder", tooLong), Fact("Why", tooLong), open()).e.Height(ui.Px(200))}}}},
		{name: "Group in a column", says: "Names the rows under it.", states: []shown{{"Usual", GroupInSet("Documents")}, {"Long", GroupInSet(tooLong)}}},
		{name: "Steps", says: "What to do, one thing after another.", wide: true, states: []shown{{"Short and long", Steps([]string{"Choose a format.", tooLong + ". " + tooLong + ". " + tooLong + "."})}}},
		{name: "Words with their meaning", says: "What stands on a screen, a key or a button, with a sentence beside it.", wide: true, states: []shown{
			{"All of them", Meanings(Meaning{Word("Seed"), "Decides what is inside the files."}, Meaning{Word(tooLong), tooLong + ". " + tooLong + ". " + tooLong + "."},
				Meaning{Keycap("Ctrl+Shift+C"), "Copies the command."}, Meaning{open(), "Opens it in the file manager."})},
			{"What was found out", Findings(Known{Name: "Entries", Value: "25"}, Known{Name: tooLong, Value: tooLong + ". " + tooLong + ". " + tooLong + ".", Buttons: []Element{PictureButton(copying, Press{Word: "Copy", Tip: "Copy"})}})},
			{"Bullets", Bullets([]string{"A limit that is off by one", tooLong + ". " + tooLong + ". " + tooLong + "."})},
			{"After something, and after nothing", Column(0, Hint("Something"), Following(Hint("What follows it")), Following())},
			{"A paragraph", Paragraph(tooLong + ". " + tooLong + ". " + tooLong + ". " + tooLong + ".")}}},
		{name: "Nothing to show", says: "Why a place is empty, and what to do.", wide: true, states: []shown{{"No files",
			Element{Nothing("history", "No files yet", "The files you create show up here.", Button(Press{Word: "Choose a format", Rank: Main})).e.Height(ui.Px(300))}}}},
		{name: "What a form is about", says: "Its picture, its name and what can be done with it.", wide: true, states: []shown{{"With buttons",
			Subject(SheetOf(catalog.Of("pdf")).Picture(true), "PDF", Hint(someName), Button(Press{Word: "Change format"}), PictureButton("delete", Press{Word: "Remove", Tip: "Remove"}))},
			{"No file", Subject(Spot("formats/upload"), "Upload validation", Hint(tooLong+" "+tooLong))}}},
	}
}

func mark(says string, tone Tone) Element {
	return Element{Mark{says, tone}.Element().e.Width(ui.Px(size.label))}
}

func barPieces() []piece {
	rail := func(name string, s ui.ShownState, state railState) shown {
		p := Place{Icon: "history", Name: "Results"}
		return shown{name, Element{paint(railWidth(state.alone)-2*edgeS, placeHeight(state.alone), func(r *ui.Renderer, b ui.Rect) {
			p.draw(r, b, ui.ControlState{State: ui.State{Hovered: s.Hovered, Focused: s.Focused}}, state)
		})}}
	}
	turn := func(name string, s ui.ShownState, out bool) shown {
		return shown{name, Element{paint(railWidth(out)-2*edgeS, size.turn, func(r *ui.Renderer, b ui.Rect) {
			drawTurn(r, b, ui.ControlState{State: ui.State{Hovered: s.Hovered, Focused: s.Focused}}, out)
		})}}
	}
	folder := func() Element {
		return Row(GapS, Path("to C:/Tests/tfg-out", "C:/Tests/tfg-out"), Button(Press{Word: "Change", Rank: Inline}))
	}
	return []piece{
		{name: "Mark of the rail", says: "Where a person is in the window.", states: []shown{rail(atRest, ui.ShownState{}, railState{}), rail(underMouse, over, railState{}),
			rail(withKeyboard, keyed, railState{}), rail("Here", ui.ShownState{}, railState{here: true}), rail("Something runs", ui.ShownState{}, railState{part: 0.41}),
			rail("Collapsed", ui.ShownState{}, railState{alone: true}), rail("Collapsed, here", ui.ShownState{}, railState{alone: true, here: true, part: 0.41})}},
		{name: "Top of the rail", says: "Takes the words of the rail away, and brings them back.", states: []shown{turn(atRest, ui.ShownState{}, false),
			turn(underMouse, over, false), turn(withKeyboard, keyed, false), turn("Collapsed", ui.ShownState{}, true)}},
		{name: "Bar", says: "What will happen or what is happening, and the one main action.", wide: true, states: []shown{
			{"Ready", Bar(Told("16 files, 17.2 MB", folder()), Button(Press{Word: "Create 16 files", Rank: Main}))},
			{"Running", Bar(ToldWith("Creating file 6 of 16", "7.1 MB of 17.2 MB", 0.41).Share(), Button(Press{Word: "Stop"}))},
			{"Wrong", Bar(Bad.Picture(), Told("10 x PDF needs a change", folder()), Button(Press{Word: "Create", Rank: Main}).Off(true))},
			{"Long", Bar(Told(tooLong+". "+tooLong, Path(tooLong+". "+tooLong, tooLong)), Button(Press{Word: "Create 1 000 000 files", Rank: Main}))}}},
	}
}

// overPieces are the two that come over a window, so here they wait for a press.
func overPieces(on *Surface) []piece {
	tell := func(word string, tone Tone, title, body string) shown {
		return shown{word, Button(Press{Word: "Show it", Name: "Show it, " + word, Do: func() { on.Tell(tone, title, body) }})}
	}
	ask := func(word string, q Ask) shown {
		return shown{word, Button(Press{Word: "Ask it", Name: "Ask it, " + word, Do: func() { on.Ask(q) }})}
	}
	return []piece{
		{name: "Message in the corner", says: "Goes away by itself, so it never asks for anything.", states: []shown{
			tell("Short", Fine, "Path copied", ""), tell("With more to say", Careful, "The folder did not open", "It may have been moved or deleted since."),
			tell("Too long", Careful, tooLong, tooLong+". "+tooLong+".")}},
		{name: "Question over the window", says: "Before something that cannot be undone. Escape is the same as the safe answer.", states: []shown{
			ask("With two answers", Ask{Title: "Stop and close?", Body: "Files are being made.", Yes: "Stop and close", No: "Keep going", Do: noAnswer}),
			ask("Before deleting", Ask{Title: "Delete 16 files?", Body: "Only the files this run made.", About: []Element{Fact("Folder", tooLong)}, Yes: "Delete 16 files", No: "Cancel", Deletes: true, Do: noAnswer}),
			ask("Too long", Ask{Title: tooLong, Body: tooLong + ". " + tooLong + ".", Yes: tooLong[:44], No: "Cancel", Do: noAnswer})}},
	}
}

// formPieces is a form with every kind of field, with every state a field has.
func formPieces(on *Surface) []piece {
	few := []page.Option{{Value: "none", Label: "None"}, {Value: "fast", Label: "Fast"}, {Value: "best", Label: "Best"}}
	field := func(at, name string, kind page.Kind, value string) page.Field {
		return page.Field{At: "piece-" + at, Name: name, Help: "What this does, in one sentence.", Kind: kind, Value: value}
	}
	number, empty, long := field("number", "Pages", page.Number, "10"), field("empty", "Label", page.Text, ""), field("long", tooLong[:40], page.Text, tooLong)
	number.Beside, empty.Empty = "1 to 5 000", "automatic"
	list, row, wrong := field("choice", "Paper", page.Choice, "fast"), field("few", "Compression", page.Few, "fast"), field("wrong", "Size", page.Number, "2 KB")
	list.Options, row.Options = few, few
	apart, none := field("several", "Change in", page.Several, "none best"), field("none", "None chosen", page.Few, "different")
	apart.Options, none.Options, none.Beside = few, few, "Different in each format"
	wrong.Problem, wrong.Fixes = "A PDF with these settings takes at least 3.3 KB.", []page.Fix{{Label: "Use 3.3 KB", Value: "3.3 KB"}}
	inRow := page.Group{ID: "piece-row", InRow: true, Drop: "piece-drop", Note: "Take this row out", Fields: []page.Field{field("cell-1", "Format", page.Text, "pdf"), field("cell-2", "How many", page.Number, "3")}}
	path, paths := field("path", "Archive", page.Path, "C:/Tests/"+someFile), field("paths", "Photos", page.Paths, "")
	path.Files, path.Long, paths.Files, paths.Folders, paths.Long, paths.Empty = true, true, true, true, true, "One path on each line"
	form := NewForm(on, noChange, noPick)
	cards := []page.Card{{ID: "piece", Title: "A card of a form", Says: "A name, its help and its control on one line.", More: "Add a row", MoreAt: "piece-more",
		Groups: []page.Group{{Fields: []page.Field{number, empty, list, row, apart, none, field("switch", "Bookmarks", page.Switch, "true"), wrong, long, path, paths}}, inRow,
			{ID: "piece-closed", Title: "A group that opens", Note: "What is inside, in a few words", Fields: []page.Field{field("inside", "Inside", page.Text, "")}},
			{ID: "piece-hidden", Title: "A group with less in it", Note: tooLong, Hidden: "2 more settings show when Compression is on.", Fields: []page.Field{field("inside-2", "Inside", page.Text, "")}}}}}
	return []piece{{name: "Form", says: "Every kind of field.", wide: true, states: []shown{{"In a card", form.Element(cards)}}}}
}
