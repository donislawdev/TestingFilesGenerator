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
	keep  *kept.Keeper
	say   func(text string)
	// title, body and back say what the pick is for.
	title, body string
	back        func()
	pick        func(id string)
	filters     *kit.Slot
	list        *kit.Slot
	// sizes is the smallest file of each format, by its id. A tile says nothing of
	// it until they are worked out.
	sizes map[string]string
	// again builds the whole screen once more, which empties the search box.
	again func()
}

func newGallery(on *kit.Surface, keep *kept.Keeper) *gallery {
	g := &gallery{keep: keep, say: on.Say}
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
	var side []kit.Element
	if g.back != nil {
		side = append(side, kit.Button(kit.Press{Word: words.BackToTheSet, Icon: "arrow-back", Do: g.back}))
	}
	return kit.Screen(
		kit.Heading(g.title, g.body, side...),
		kit.Column(kit.GapL,
			kit.Search(words.SearchHint, g.find, func(typed string) { g.narrow(typed, g.among) }),
			g.filters.Element(),
		).Wide(),
		g.list.Tall(),
	)
}

// kinds are the filters. The one of the favorites says how many there are, which is where
// a person sees that a star did something.
func (g *gallery) kinds() kit.Element {
	mine := catalog.Among(catalog.Find("", catalog.Every), g.keep.Now().Favorites)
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

// formats are the ones the search and the filter let through, the favorites first.
func (g *gallery) formats() []catalog.Format {
	if g.among == words.Favorites {
		return catalog.Among(catalog.Find(g.find, catalog.Every), g.first)
	}
	return catalog.Ahead(catalog.Find(g.find, kindNamed(g.among)), g.first)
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
		tiles[i] = kit.Tile{ID: f.ID, Sheet: sheetOf(f), Title: f.Title, Note: func() string { return g.note(f.ID) },
			Favorite: func() bool { return g.favorite(f.ID) }}
	}
	return kit.Tiles(words.Formats, tiles, g.pick, g.star)
}

func (g *gallery) favorite(id string) bool { return slices.Contains(g.keep.Now().Favorites, id) }

// star makes a format a favorite, or one like any other. The tile stays where it is.
func (g *gallery) star(id string) {
	on, title := !g.favorite(id), catalog.Of(id).Title
	g.keep.Change(func(k *kept.Kept) { k.Favorite(id, on) })
	g.filters.Fill()
	if on {
		g.say(words.FavoriteAdded(title))
	} else {
		g.say(words.FavoriteRemoved(title))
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
}

func kindNamed(name string) catalog.Kind {
	for _, k := range catalog.Kinds() {
		if k.Name() == name {
			return k
		}
	}
	return catalog.Every
}

func sheetOf(f catalog.Format) kit.Sheet { return kit.Sheet{Ending: f.Sheet, Kind: f.Kind} }

// sheetNamed is the picture of a file by its name, which is what a person reads
// off a list. What is inside may be something else, and the reason says so.
func sheetNamed(name string) kit.Sheet { return sheetOf(catalog.BySheet(endingOf(name))) }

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
