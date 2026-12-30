package screens

import (
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// sidebar is the strip on the left, whole or collapsed to its pictures.
type sidebar struct {
	app  *App
	rail kit.Rail
}

// newSidebar has a mark for every screen. A new screen is a new mark here, and a key of its
// own in App.Keys.
func newSidebar(a *App) *sidebar {
	return &sidebar{a, kit.Rail{Here: func() string { return a.at }, Busy: a.busy,
		Upper: []kit.Place{
			{Icon: iconMake, Name: words.PlaceCreate, Tip: words.TipCreate, Keys: keyToCreate, Go: a.goTo(words.PlaceCreate)},
			{Icon: "grid", Name: words.PlacePresets, Tip: words.TipPresets, Keys: keyToPresets, Go: a.presets.open},
			{Icon: "build", Name: words.PlaceTools, Tip: words.TipTools, Keys: keyToTools, Go: a.tools.open},
			{Icon: "history", Name: words.PlaceResults, Tip: words.TipResults, Keys: keyToResults, Go: a.goTo(words.PlaceResults)},
		},
		Lower: []kit.Place{
			{Icon: "settings", Name: words.PlaceSettings, Tip: words.TipSettings, Keys: words.KeySettings, Go: a.settings.open},
			{Icon: "help", Name: words.PlaceHelp, Tip: words.TipHelp, Keys: words.KeyHelp, Go: a.help.open},
			{Icon: "heart", Name: words.PlaceDonate, Tip: text.DetailDonate(), Red: true, Away: true, Go: func() { a.sys.Open(text.SupportURL) }},
			{Icon: "github", Name: words.PlaceGitHub, Tip: text.DetailGitHub(), Away: true, Go: func() { a.sys.Open(text.RepositoryURL) }},
		},
	}}
}

// busy is how far the work of a place is.
func (a *App) busy(place string) float64 {
	switch place {
	case words.PlaceResults:
		return a.work.share()
	case words.PlaceTools:
		return a.tools.work.share()
	}
	return 0
}

// marks is the sidebar as it is now.
func (s *sidebar) marks() kit.Rail {
	r := s.rail
	r.Collapsed = s.app.keep.Now().Collapsed
	r.Collapse = kit.Press{Word: words.Collapse, Tip: words.TipCollapse, Keys: words.KeyCollapse, Do: s.collapse}
	if r.Collapsed {
		r.Collapse.Word, r.Collapse.Tip = words.Expand, words.TipExpand
	}
	if s.app.on.Low() {
		// Every screen keeps its place, and the pages in the browser give way. The help
		// leads to them as well.
		r.Lower = slices.DeleteFunc(slices.Clone(r.Lower), func(p kit.Place) bool { return p.Away })
	}
	return r
}

// collapse makes it a strip of pictures, or gives it its words back.
func (s *sidebar) collapse() {
	on := !s.app.keep.Now().Collapsed
	s.app.keep.Change(func(k *kept.Kept) { k.Collapse(on) })
	s.fit()
	s.app.on.Rebuild()
}

// fit tells the window how much room it takes.
func (s *sidebar) fit() {
	s.app.on.Rail(len(s.rail.Upper)+len(s.rail.Lower), s.app.keep.Now().Collapsed)
}
