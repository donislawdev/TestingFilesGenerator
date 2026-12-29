package screens

import (
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// gallery is every format there is, as tiles to pick one from.
type gallery struct {
	find string
	kind catalog.Kind
	// title, body and back say what the pick is for.
	title, body string
	back        func()
	pick        func(id string)
	list        *kit.Slot
	// sizes is the smallest file of each format, by its id. A tile says nothing of
	// it until they are worked out.
	sizes map[string]string
	// again builds the whole screen once more, which empties the search box.
	again func()
}

func newGallery(on *kit.Surface) *gallery {
	g := &gallery{kind: catalog.Every}
	g.list = on.Slot(g.found)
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
	g.find, g.kind = "", catalog.Every
	kit.ToTop(words.Formats)
}

func (g *gallery) screen() kit.Element {
	var side []kit.Element
	if g.back != nil {
		side = append(side, kit.Button(kit.Press{Word: words.BackToTheSet, Do: g.back}))
	}
	kinds := []kit.Option{{Value: "", Label: words.Everything}}
	for _, k := range catalog.Kinds() {
		kinds = append(kinds, kit.Option{Value: k.Name(), Label: k.Name()})
	}
	return kit.Screen(
		kit.Heading(g.title, g.body, side...),
		kit.Column(kit.GapL,
			kit.Search(words.SearchHint, g.find, func(typed string) { g.narrow(typed, g.kind) }),
			kit.Filters(nameOf(g.kind), kinds, func(name string) { g.narrow(g.find, kindNamed(name)) }),
		).Wide(),
		g.list.Tall(),
	)
}

func (g *gallery) narrow(find string, kind catalog.Kind) {
	g.find, g.kind = find, kind
	kit.ToTop(words.Formats)
	g.list.Fill()
}

func (g *gallery) found() kit.Element {
	formats := catalog.Find(g.find, g.kind)
	if len(formats) == 0 {
		return kit.Nothing("search", words.SearchNothing(g.find), words.NothingLike,
			kit.Button(kit.Press{Word: words.ClearSearch, Do: g.clear}))
	}
	tiles := make([]kit.Tile, len(formats))
	for i, f := range formats {
		tiles[i] = kit.Tile{ID: f.ID, Sheet: sheetOf(f), Title: f.Title, Note: func() string { return g.note(f.ID) }}
	}
	return kit.Tiles(words.Formats, tiles, g.pick)
}

func (g *gallery) note(id string) string {
	if size := g.sizes[id]; size != "" {
		return words.SmallestIs(size)
	}
	return ""
}

func (g *gallery) clear() {
	g.find, g.kind = "", catalog.Every
	g.again()
}

func nameOf(k catalog.Kind) string {
	if k == catalog.Every {
		return ""
	}
	return k.Name()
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
