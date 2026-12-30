package kit

import (
	"math"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	wording "github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// still is every place that scrolls. It stops at its end: the library would pull
// the list further and let it spring back.
func still(e ui.Element) ui.Element {
	if e.Widget.ScrollArea == nil {
		e.Widget.ScrollArea = &ui.ScrollAreaOptions{}
	}
	e.Widget.ScrollArea.HorizontalElasticity = ui.ScrollElasticNone
	e.Widget.ScrollArea.VerticalElasticity = ui.ScrollElasticNone
	return e
}

// scroller is a tall block that scrolls, under the name its place is kept by.
func scroller(name string, e ui.Element) ui.Element { return kept(name, still(ui.ScrollArea(e))) }

// scrolled is how far down each list was, by its name, when it was last built
// again. A list that comes back stands where it stood.
var scrolled = map[string]float64{}

const (
	scrollOf = "scroll-"
	// toTop is a place no list can be at: the next time it begins at the top.
	toTop = -1
)

func kept(name string, e ui.Element) ui.Element {
	if _, known := scrolled[name]; !known {
		scrolled[name] = 0
	}
	return e.ID(scrollOf + name)
}

// ToTop sends a list to its beginning the next time it is built, because it is
// going to show something else.
func ToTop(name string) {
	scrolled[name] = toTop
	delete(stood, name)
}

// stood is the row the keyboard was on in each list, by its name.
var stood = map[string]int{}

func ends(e ui.Element) ui.Element { return col(0, e).Padding(0, lane, 0, 0).Fluid().NoShrink() }

// painted is a list whose rows are painted, so a million rows cost what the ones
// in view do. The library makes the rows and tiles of its lists larger with the
// text by itself, so painted and Tiles hand it their sizes as they are at 100%.
func painted(name string, count int, height float64, spoken func(int) string, draw func(*ui.Renderer, int, ui.Rect, ui.VirtualRowState), pick func(int)) ui.Element {
	o := ui.VirtualListOptions{RowHeight: height / textScale, Count: count, AccessibleLabel: spoken, Paint: draw}
	if pick != nil {
		picks(&o, name, pick)
	}
	var list *ui.VirtualList
	e := ui.NewVirtualList(o).Into(&list)
	if at, known := stood[name]; known && list != nil {
		list.Select(at)
	}
	return ringless(kept(name, still(e)))
}

// picks lets a person pick a row of a list with the mouse or the keyboard.
func picks(o *ui.VirtualListOptions, name string, pick func(int)) {
	picked := func(i int) {
		// A screen reader can let go of a row, and then there is none.
		if i >= 0 {
			stood[name] = i
			pick(i)
		}
	}
	o.OnSelect, o.OnActivate = picked, picked
	// The library is silent about a press on the row it stands on already, and
	// here that row may have been closed since.
	o.OnPress = func(i int, _, _ float64) bool {
		if at, known := stood[name]; known && at == i {
			pick(i)
		}
		return false
	}
}

// ringless cuts off the thick frame the library draws around a list that has the
// keyboard. The row the keyboard is on has a thin one.
func ringless(list ui.Element) ui.Element {
	return col(0, list.Fluid().Grow(1).Basis(ui.Px(0))).Radius(th.control + 2).ClipContent().Fluid()
}

// ---- tiles

// Tile is one format of the gallery.
type Tile struct {
	ID    string
	Sheet Sheet
	Title string
	// Note and whether it is a favorite are asked for when the tile comes into view.
	Note     func() string
	Favorite func() bool
}

// spoken is the tile for a screen reader, which does not see its star.
func (t Tile) spoken() string {
	if t.Favorite() {
		return wording.IsFavorite(t.Title)
	}
	return t.Title
}

// Tiles is a grid that makes as many columns as there is room for. A press on a tile
// picks it, and a press on its star, or Ctrl+D as in a browser, is for star.
func Tiles(name string, tiles []Tile, pick, star func(id string)) Element {
	items := make([]ui.GridItem, len(tiles))
	for i, t := range tiles {
		items[i] = ui.GridItem{ID: t.ID, Data: t}
	}
	var grid *ui.VirtualGrid
	return Element{ringless(kept(name, still(ui.NewVirtualGrid(ui.VirtualGridOptions{Items: items, MinItemWidth: size.tileWide / textScale, ItemHeight: size.tile / textScale, Gap: float64(GapM),
		// The arrows only walk over the tiles, so nothing hears of a selection.
		Label: name, OnActivate: pick,
		OnPress: func(id string, x, y float64) bool {
			// A press is counted from the corner of its tile.
			tile := grid.ItemBounds(id)
			if holds(starOf(ui.Rect{W: tile.W, H: tile.H}), x, y) {
				star(id)
			} else {
				pick(id)
			}
			return true
		},
		OnKey: func(id string, key ui.Key, with ui.Modifiers) bool {
			if id == "" || key != ui.KeyD || !with.Control && !with.Meta || with.Alt || with.Shift {
				return false
			}
			star(id)
			return true
		},
		AccessibleLabel: func(it ui.GridItem, _ int) string { return it.Data.(Tile).spoken() },
		Paint: func(r *ui.Renderer, it ui.GridItem, _ int, b ui.Rect, s ui.GridItemState) {
			it.Data.(Tile).draw(r, b, s)
		}}).Into(&grid)))).Fill()}
}

// OnStar is where a hand presses the star of a tile.
func OnStar(tile ui.Rect) (x, y float64) {
	star := starOf(tile)
	return star.X + star.W/2, star.Y + star.H/2
}

// starOf is the place of the star in a tile: what is pressed. The picture in the middle
// of it is smaller.
func starOf(b ui.Rect) ui.Rect {
	side := down(sizeStar)
	return ui.Rect{X: b.X + b.W - side - edgeS/2, Y: b.Y + (b.H-side)/2, W: side, H: side}
}

func holds(b ui.Rect, x, y float64) bool { return x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H }

// drawStar shows whether the format is a favorite. An empty star is seen at rest too, or
// nobody would know it is there.
func (t Tile) drawStar(r *ui.Renderer, b ui.Rect, s ui.GridItemState) {
	at := inside(starOf(b), down(sizeIcon))
	switch {
	case t.Favorite():
		icon(r, at, "star", th.accent)
	case s.Hovered || s.Focused:
		icon(r, at, "star-empty", th.ink)
	default:
		icon(r, at, "star-empty", th.atRest())
	}
}

func (t Tile) draw(r *ui.Renderer, b ui.Rect, s ui.GridItemState) {
	under := tileBack(r, b, s)
	t.Sheet.draw(r, sheetTile.at(b.X+tileSheet, b.Y, tileSheet), under)
	t.drawStar(r, b, s)
	x := b.X + tileWords
	w := starOf(b).X - x
	write(r, x, b.Y+down(tileTitle), w, t.Title, words{textBody, weightStrong, th.ink})
	write(r, x, b.Y+down(tileNote), w, t.Note(), words{textCaption, weightText, th.faint})
}

func tileBack(r *ui.Renderer, b ui.Rect, s ui.GridItemState) ink {
	// The accent is for the keyboard and for what is chosen. Under the mouse a
	// tile only lights up, or it would look chosen already.
	fill, line, width := th.card, th.edge(), 1.0
	if s.Hovered {
		fill, line = th.raised, th.line
	}
	if s.Focused {
		fill, line, width = th.raised, th.accent, th.ring()
	}
	r.Fill(b, th.corner, fill)
	r.Border(b, th.corner, width, line)
	return fill
}

// ---- rows

// Item is one row of a list: a picture, a name and what is known about it.
type Item struct {
	Sheet Sheet
	// Icon is shown in place of the sheet when it is named.
	Icon        string
	Title, Note string
	// End is a short text at the right edge, such as a size.
	End           string
	Chosen, Wrong bool
	// Opens says that the row leads somewhere.
	Opens bool
}

// ItemsKind is how tall the rows of a list are and what they are for.
type ItemsKind int

const (
	// Parts are the parts of a set, with a note under the name.
	Parts ItemsKind = iota
	// Marks are rows with an icon that open something.
	Marks
	// Files are names of files with their size.
	Files
)

func (k ItemsKind) height() float64 {
	switch k {
	case Marks:
		return size.mark
	case Files:
		return size.file
	case Parts:
	}
	return size.part
}

// Items is a list of rows. most is how many it shows before it scrolls, and 0
// lets it take the room it has.
//
// It takes the rows and not a way to ask for them. A list is painted until it is
// built again, and by then there may be fewer of what the rows were made from.
func Items(name string, kind ItemsKind, most int, rows []Item, pick func(int)) Element {
	list := painted(name, len(rows), kind.height(), func(i int) string { return rows[i].spoken() },
		func(r *ui.Renderer, i int, b ui.Rect, s ui.VirtualRowState) { rows[i].draw(r, b, s, kind) }, pick)
	if most > 0 {
		return upTo(most, list, len(rows), kind.height())
	}
	// The lane of its scroll bar stands in the edge of the card, so the rows end
	// where the rest of the card does.
	return Element{list.Height(ui.Px(float64(len(rows))*kind.height())).MinHeight(ui.Px(kind.height())).Margin(0, -lane, 0, 0)}
}

// upTo is a list that shows so many rows and scrolls when it has more.
func upTo(most int, list ui.Element, count int, height float64) Element {
	return Element{list.Height(ui.Px(float64(min(count, most)) * height)).NoShrink()}
}

// Lines is a list of single lines, such as paths. It asks for the ones in view, so a list
// of a million is there as soon as a short one. What at answers from may not change.
func Lines(name string, most, count int, at func(int) string) Element {
	return upTo(most, painted(name, count, size.file, at, func(r *ui.Renderer, i int, b ui.Rect, _ ui.VirtualRowState) {
		Item{Title: at(i)}.drawFile(r, b)
	}, nil), count, size.file)
}

// spoken is what a screen reader says for a row.
func (t Item) spoken() string {
	s := t.Title
	for _, more := range []string{t.Note, t.End} {
		if more != "" {
			s += ", " + more
		}
	}
	return s
}

func (t Item) draw(r *ui.Renderer, b ui.Rect, s ui.VirtualRowState, kind ItemsKind) {
	switch kind {
	case Marks:
		t.drawMark(r, b, s)
	case Files:
		t.drawFile(r, b)
	default:
		t.drawPart(r, b, s)
	}
}

func (t Item) drawPart(r *ui.Renderer, b ui.Rect, s ui.VirtualRowState) {
	under := rowBack(r, b, s, t.Chosen)
	t.Sheet.draw(r, sheetPart.at(b.X+14, b.Y, 12), under)
	write(r, b.X+54, b.Y+down(12), b.W-62, t.Title, words{textBody, weightStrong, th.ink})
	note := words{textCaption, weightText, th.soft}
	if t.Wrong {
		note.ink = th.bad
		icon(r, ui.Rect{X: b.X + b.W - 28, Y: b.Y + (b.H-sizeIcon)/2, W: sizeIcon, H: sizeIcon}, "warning", th.bad)
	}
	write(r, b.X+54, b.Y+down(32), b.W-86, t.Note, note)
}

func (t Item) drawMark(r *ui.Renderer, b ui.Rect, s ui.VirtualRowState) {
	rowBack(r, b, s, t.Chosen)
	icon(r, ui.Rect{X: b.X + 12, Y: b.Y + mid(17, sizeIcon), W: sizeIcon, H: sizeIcon}, t.Icon, th.soft)
	title := down(8)
	if t.Note == "" {
		title = down(17)
	}
	write(r, b.X+42, b.Y+title, b.W-66, t.Title, words{textBody, weightLabel, th.ink})
	write(r, b.X+42, b.Y+down(27), b.W-66, t.Note, words{textCaption, weightText, th.soft})
	if t.Opens {
		opens(r, b)
	}
}

func (t Item) drawFile(r *ui.Renderer, b ui.Rect) {
	end := b.X + b.W - lane
	if t.End != "" {
		end = writeEnd(r, end, b.Y+down(10), t.End, words{textCaption, weightText, th.faint}) - 8
	}
	if t.Sheet.Ending == "" {
		// A row without a file says something about the others.
		write(r, b.X, b.Y+down(10), end-b.X, t.Title, words{textCaption, weightText, th.soft})
		return
	}
	t.Sheet.draw(r, sheetFile.at(b.X, b.Y, 4), th.card)
	write(r, b.X+34, b.Y+down(9), end-b.X-34, t.Title, words{textBody, weightText, th.ink})
}

func rowBack(r *ui.Renderer, b ui.Rect, s ui.VirtualRowState, chosen bool) (under ink) {
	in := ui.Rect{X: b.X, Y: b.Y + 2, W: b.W, H: b.H - 4}
	under = th.window
	switch {
	case chosen:
		under = th.accentWash
		r.Fill(in, th.control, under)
		if th.strong {
			r.Border(in, th.control, 2, th.accent)
		}
		r.Fill(ui.Rect{X: b.X, Y: b.Y + 11, W: 3, H: b.H - 22}, 1.5, th.accent)
	case s.Hovered:
		under = th.raised
		r.Fill(in, th.control, under)
	}
	if s.Focused {
		r.Border(in, th.control, th.ring(), th.accent)
	}
	return under
}

// ---- a table

// TableColumn is one column. Its width is a part of the table that stays between
// two sizes, and the last column takes what is left.
type TableColumn struct {
	Title string
	Width ColumnWidth
	// AtEnd is for numbers: they end at one line, so the eye can compare them.
	AtEnd bool
}

// TableRow is one row: a file, what stands in each column, and a mark in one of
// them.
type TableRow struct {
	Sheet Sheet
	Cells []string
	// Mark stands in column MarkIn in place of its words.
	Mark   Mark
	MarkIn int
	Chosen bool
	// Begins draws a line over the row: something new begins there, in a table where
	// several rows belong together.
	Begins bool
}

const (
	tableLeft = 54
	// tableRight is for the arrow of a row that opens.
	tableRight = 34
	// leastColumn is the narrowest a column still says anything in. A row that
	// opens says the rest beside the table.
	leastColumn = 72
)

// places is where each column begins and ends. One there is no room for is as wide as
// nothing, and so is every column after it. The first takes the room they leave.
func places(columns []TableColumn, b ui.Rect) [][2]float64 {
	out := make([][2]float64, len(columns))
	at, end, last := b.X+tableLeft, b.X+b.W-tableRight, 0
	for i, c := range columns {
		w := math.Round(down(math.Max(c.Width.Least, math.Min(c.Width.Most, b.W/textScale*c.Width.Part))))
		if i == len(columns)-1 {
			w = end - at
		}
		if i > 0 && (w < leastColumn || at+w > end) {
			break
		}
		out[i], last = [2]float64{at, at + w}, i
		at += w + gapOfColumns
	}
	left := end - out[last][1]
	out[0][1] += left
	for i := 1; i <= last; i++ {
		out[i][0] += left
		out[i][1] += left
	}
	return out
}

// Table lists files with what is known about each. Only the rows in view are
// painted.
//
// There can be a million, so it asks for a row when it paints one, and goes on
// asking until it is built again. at therefore reads what it was given when the
// table was made, and nothing that changes under it.
func Table(name string, columns []TableColumn, count int, at func(int) TableRow, pick func(int)) Element {
	head := paint(100, size.tab, func(r *ui.Renderer, b ui.Rect) { drawHead(r, b, columns) }).Fluid()
	list := painted(name, count, size.row, func(i int) string { return at(i).spoken() },
		func(r *ui.Renderer, i int, b ui.Rect, s ui.VirtualRowState) {
			at(i).draw(r, b, s, columns)
			if pick != nil {
				opens(r, b)
			}
		}, pick).Grow(1)
	return Element{col(0, head, list).Background(ui.Solid(ui.ColorCard)).Border(1, ui.Solid(th.edge())).Radius(th.corner).Padding(edgeTable).Grow(1).Fill()}
}

func drawHead(r *ui.Renderer, b ui.Rect, columns []TableColumn) {
	as := words{textCaption, weightStrong, th.faint}
	// The rows end before the lane of the scroll bar, and a column is a part of a row.
	row := b
	row.W -= lane
	for i, p := range places(columns, row) {
		if p[1]-p[0] < leastColumn {
			continue
		}
		if columns[i].AtEnd {
			writeEnd(r, p[1], b.Y+down(9), columns[i].Title, as)
			continue
		}
		write(r, p[0], b.Y+down(9), p[1]-p[0], columns[i].Title, as)
	}
	r.Fill(ui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, th.edge())
}

func (t TableRow) spoken() string {
	s := ""
	for i, c := range t.Cells {
		if i == t.MarkIn && t.Mark.Says != "" {
			c = t.Mark.Says
		}
		if i > 0 {
			s += ", "
		}
		s += c
	}
	return s
}

func (t TableRow) draw(r *ui.Renderer, b ui.Rect, s ui.VirtualRowState, columns []TableColumn) {
	under := th.card
	if t.Chosen || s.Hovered {
		under = th.raised
		if t.Chosen {
			under = th.accentWash
		}
		r.Fill(b, th.control, under)
	}
	if t.Begins {
		r.Fill(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, th.edge())
	}
	if s.Focused {
		r.Border(b, th.control, th.ring(), th.accent)
	}
	t.Sheet.draw(r, ui.Rect{X: b.X + 16, Y: b.Y + mid(6, 28), W: 22, H: 28}, under)
	for i, p := range places(columns, b) {
		as := words{textBody, weightText, th.soft}
		if i == 0 {
			as = words{textBody, weightLabel, th.ink}
		}
		switch {
		case p[1]-p[0] < leastColumn:
		case i == t.MarkIn && t.Mark.Says != "":
			t.Mark.draw(r, p[0], b.Y+down(9), under)
		case columns[i].AtEnd:
			writeEnd(r, p[1], b.Y+down(11), t.Cells[i], as)
		default:
			write(r, p[0], b.Y+down(11), p[1]-p[0], t.Cells[i], as)
		}
	}
}
