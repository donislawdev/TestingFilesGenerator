package kit

import (
	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	wording "github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// Tile is one format of the gallery.
type Tile struct {
	ID    string
	Sheet Sheet
	Title string
	// Note and whether it is a favorite are asked for when the tile comes into view.
	Note     func() string
	Favorite func() bool
	// Next says that Enter picks this tile, though the keyboard is still in the search
	// box. It is asked for on the tiles that have it.
	Next func() bool
}

// spoken is the tile for a screen reader, which does not see its star.
func (t Tile) spoken() string {
	if t.Favorite() {
		return wording.IsFavorite(t.Title)
	}
	return t.Title
}

// Tiles is a grid that makes as many columns as there is room for. A press on a tile
// picks it, and a press on its star, or Ctrl+D as in a browser, is for star. typed hears
// of a letter before the text it stands for: the grid would take it for an arrow.
func Tiles(name string, tiles []Tile, pick, star func(id string), typed func()) Element {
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
			switch {
			case isLetter(key, with):
				typed()
			case id != "" && key == ui.KeyD && (with.Control || with.Meta) && !with.Alt && !with.Shift:
				star(id)
			default:
				return false
			}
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
	next := t.Next != nil && t.Next()
	s.Focused = s.Focused || next
	under := tileBack(r, b, s)
	t.Sheet.draw(r, sheetTile.at(b.X+tileSheet, b.Y, tileSheet), under)
	t.drawStar(r, b, s)
	x := b.X + tileWords
	w := starOf(b).X - x
	write(r, x, b.Y+down(tileTitle), w, t.Title, words{textBody, weightStrong, th.ink})
	if next {
		w = drawKey(r, x+w, b.Y+down(tileNote), wording.KeyEnter) - x
	}
	write(r, x, b.Y+down(tileNote), w, t.Note(), words{textCaption, weightText, th.faint})
}

// drawKey is a Keycap that ends at x in something that is painted. It hands back where it
// begins.
func drawKey(r *ui.Renderer, x, y float64, key string) float64 {
	as := words{textCaption, weightStrong, th.ink}
	w, _ := r.Measure(key, as.size, as.weight)
	frame := ui.Rect{X: x - w - 2*keyEdgeX, Y: y - keyEdgeY, W: w + 2*keyEdgeX, H: down(textCaption*paintedLine) + 2*keyEdgeY}
	fill, edge := th.outlined()
	r.Fill(frame, corner(cornerSmall), fill)
	r.Border(frame, corner(cornerSmall), 1, edge)
	writeEnd(r, x-keyEdgeX, y, key, as)
	return frame.X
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
