package screens

import (
	"slices"
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// gallery is every format there is, as tiles to pick one from.
type gallery struct {
	find string
	// among is the filter that is on: a kind of format, the favorites, or all of them
	// when it is empty.
	among string
	// first are the favorites as they were when the tiles were last put in order. A
	// star that is pressed now moves nothing under the mouse.
	first []string
	on    *kit.Surface
	keep  *kept.Keeper
	// title, body and back say what the pick is for.
	title, body string
	back        func()
	pick        func(id string)
	filters     *kit.Slot
	list        *kit.Slot
	// sizes is the smallest file of each format, by its id. A tile says nothing of
	// it until they are worked out.
	sizes map[string]string
	// again builds the whole screen once more, with what the search box holds now.
	again func()
	// opens is the way to a set that was saved, and lately the way back to the one that was
	// here, for somebody who has none on the screen.
	opens  func()
	lately *kit.Slot
}

func newGallery(on *kit.Surface, keep *kept.Keeper) *gallery {
	g := &gallery{on: on, keep: keep}
	g.filters, g.list = on.Slot(g.kinds), on.Slot(g.found)
	jobs.Beside(on.Post, func() {
		sizes := smallest()
		on.Post(func() { g.sizes = sizes })
	})
	return g
}

// ask opens the gallery for a question. A search somebody typed for the last one
// is gone.
func (g *gallery) ask(title, body string, back func(), pick func(id string)) {
	g.title, g.body, g.back, g.pick = title, body, back, pick
	g.look("", "")
}

// look is a search and a filter put to use, and the tiles in their order again.
func (g *gallery) look(find, among string) {
	g.find, g.among, g.first = find, among, g.keep.Now().Favorites
	kit.ToTop(words.Formats)
}

func (g *gallery) screen() kit.Element {
	head := kit.Heading(g.title, g.body, kit.Button(kit.Press{Word: words.BackToTheSet, Icon: "arrow-back", Do: g.back}))
	if g.back == nil {
		opens := kit.Button(kit.Press{Word: words.OpenSet, Icon: "folder-open", Tip: words.TipOpenSet, Keys: words.KeyOpen, Do: g.opens})
		head = kit.Column(0, kit.Heading(g.title, g.body, opens), g.lately.Element()).Wide()
	}
	return kit.Screen(
		head,
		kit.Column(kit.GapL,
			kit.Search(kit.SearchBox, words.SearchHint, g.find, kit.Searching{Type: g.typed, Take: g.take, Down: g.down}),
			g.filters.Element(),
		).Wide(),
		g.list.Tall(),
	)
}

// kinds are the filters. The one of the favorites says how many there are, which is where
// a person sees that a star did something.
func (g *gallery) kinds() kit.Element {
	mine := catalog.Among(catalog.Formats(), g.keep.Now().Favorites)
	kinds := []kit.Option{{Value: "", Label: words.Everything}, {Value: words.Favorites, Label: words.FavoritesOf(len(mine))}}
	for _, k := range catalog.Kinds() {
		kinds = append(kinds, kit.Option{Value: k.Name(), Label: k.Name()})
	}
	return kit.Filters(g.among, kinds, func(name string) { g.narrow(g.find, name) })
}

func (g *gallery) narrow(find, among string) {
	g.look(find, among)
	g.list.Fill()
}

// ---- the keyboard

// search puts the keyboard in the search box, which is how the gallery is used without a
// mouse.
func (g *gallery) search() { g.on.Go(kit.SearchBox) }

// typed hears of every change of the search. The mark on the tile that Enter picks is
// only seen, so a screen reader is told.
func (g *gallery) typed(find string) {
	g.narrow(find, g.among)
	if formats := g.formats(); len(formats) > 0 && find != "" {
		g.on.Say(words.SearchFound(len(formats), formats[0].Title))
	} else if find != "" {
		g.on.Say(words.SearchNothing(find))
	}
}

// take picks the first format that was found. With nothing typed there is none somebody
// asked for, and a second press of Enter on the button that opened the gallery would
// pick one.
func (g *gallery) take() {
	if formats := g.formats(); g.find != "" && len(formats) > 0 {
		g.pick(formats[0].ID)
	}
}

func (g *gallery) down() {
	if len(g.formats()) > 0 {
		g.on.Go(kit.ListOf(words.Formats))
	}
}

// close takes back the last thing somebody did here: the search, and then the opening
// of the gallery. It says whether there was one.
func (g *gallery) close() bool {
	switch {
	case g.find != "":
		g.look("", g.among)
		g.again()
		g.search()
	case g.back != nil:
		g.back()
	default:
		return false
	}
	return true
}

// formats are the ones the search and the filter let through. Between two that are as
// close to what was typed, a favorite comes first.
func (g *gallery) formats() []catalog.Format {
	all := catalog.Find(g.find, kindNamed(g.among), g.first...)
	if g.among == words.Favorites {
		return catalog.Among(all, g.first)
	}
	return all
}

func (g *gallery) found() kit.Element {
	formats := g.formats()
	if len(formats) == 0 && g.among == words.Favorites && g.find == "" {
		return kit.Nothing("star", words.NoFavorites, words.NoFavoritesBody,
			kit.Button(kit.Press{Word: words.ShowAllFormats, Icon: "grid", Do: g.clear}))
	}
	if len(formats) == 0 {
		return kit.Nothing("search", words.SearchNothing(g.find), words.NothingLike,
			kit.Button(kit.Press{Word: words.ClearSearch, Icon: "close", Do: g.clear}))
	}
	tiles := make([]kit.Tile, len(formats))
	for i, f := range formats {
		tiles[i] = kit.Tile{ID: f.ID, Sheet: kit.SheetOf(f), Title: f.Title, Note: func() string { return g.note(f.ID) },
			Favorite: func() bool { return g.favorite(f.ID) }}
	}
	if g.find != "" {
		tiles[0].Next = func() bool { return g.on.Keyboard.At(kit.SearchBox) }
	}
	return kit.Tiles(words.Formats, tiles, g.pick, g.star, g.on.Keyboard.Search)
}

func (g *gallery) favorite(id string) bool { return slices.Contains(g.keep.Now().Favorites, id) }

// star makes a format a favorite, or one like any other. The tile stays where it is.
func (g *gallery) star(id string) {
	on, title := !g.favorite(id), catalog.Of(id).Title
	g.keep.Change(func(k *kept.Kept) { k.Favorite(id, on) })
	g.filters.Fill()
	if on {
		g.on.Say(words.FavoriteAdded(title))
	} else {
		g.on.Say(words.FavoriteRemoved(title))
	}
}

func (g *gallery) note(id string) string {
	if size := g.sizes[id]; size != "" {
		return words.SmallestIs(size)
	}
	return ""
}

func (g *gallery) clear() {
	g.look("", "")
	g.again()
	g.search()
}

func kindNamed(name string) catalog.Kind {
	for _, k := range catalog.Kinds() {
		if k.Name() == name {
			return k
		}
	}
	return catalog.Every
}

// sheetNamed is the picture of a file by its name, which is what a person reads
// off a list. What is inside may be something else, and the reason says so.
func sheetNamed(name string) kit.Sheet { return kit.SheetOf(catalog.BySheet(endingOf(name))) }

// smallest asks every format for its smallest file. A format makes trial files to
// know it, which took 38 ms for all of them (2026-12-29), so this never runs while
// the window is being drawn.
var smallest = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	for _, f := range catalog.Formats() {
		if d, err := format.Get(f.ID); err == nil {
			out[f.ID] = text.HumanBytes(describe.SmallestAccepted(d))
		}
	}
	return out
})
