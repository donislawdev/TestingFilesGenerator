package screens

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	guide "github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

const (
	shelfPresets = "presets"
	scrollPreset = "preset"
)

// presets is the screen of ready-made sets: the list of them on the left, what the chosen
// one can be set to, what it will give, and the bar that makes the files.
type presets struct {
	*making
	set   *state.Readymade
	shelf shelf
	left  *kit.Slot
	form  *kit.Form
	// notes is what the chosen one says about the values it was given.
	notes *kit.Slot
	// files is how many each of them makes, once that has been counted.
	files map[string]int64
}

func newPresets(a *App, set *state.Readymade) *presets {
	p := &presets{set: set}
	p.making = newMaking(a, set, p)
	p.form = kit.NewForm(a.on, p.put, func(string) { /* no row can be added here */ })
	p.notes = a.on.Slot(p.said)
	p.shelf = shelf{name: shelfPresets, title: words.PlacePresets, says: words.PresetsBody, groups: catalog.Presets(),
		titled: state.PresetTitle, noted: p.makes, chosen: set.ID, pick: p.choose}
	p.left = a.on.Slot(p.shelf.element)
	return p
}

func (p *presets) name() string    { return words.PlacePresets }
func (p *presets) ready() bool     { return p.set.ID() != "" }
func (p *presets) topic() guide.ID { return guide.Presets }

// open is the way to the screen. Nothing about presets is worked out before somebody comes
// here for the first time.
func (p *presets) open() {
	if p.set.ID() == "" {
		p.set.Choose(preset.Landing())
		p.count()
	}
	p.app.Go(words.PlacePresets)
}

// count finds out how many files each of them makes, beside the window: laying all of them
// out takes most of a second.
func (p *presets) count() {
	jobs.Beside(p.app.on.Post, func() {
		files := filesOfEach()
		p.app.on.Post(func() {
			p.files = files
			p.left.Fill()
		})
	})
}

// filesOfEach is that number by the preset. One that cannot be laid out has none, and says
// why once somebody chooses it.
func filesOfEach() map[string]int64 {
	files := map[string]int64{}
	for _, one := range catalog.OnShelves(catalog.Presets()) {
		if n, err := state.FilesOf(one.ID); err == nil {
			files[one.ID] = n
		}
	}
	return files
}

func (p *presets) makes(id string) string {
	if n, counted := p.files[id]; counted {
		return words.Files(n)
	}
	return ""
}

// choose shows another preset. What was set in this one stays for when they come back.
func (p *presets) choose(id string) {
	p.set.Choose(id)
	p.listing, p.wrong = false, state.Wrong{}
	kit.ToTop(scrollPreset)
	p.outlook.clear()
	p.changed()
	p.app.again()
}

func (p *presets) screen() kit.Element {
	if p.listing {
		return p.outlook.table()
	}
	head := kit.Subject(kit.Spot(catalog.IconIn(p.shelf.groups, p.set.ID())), p.set.RunTitle(), kit.Hint(p.set.Question()))
	fit := kit.Column(0, p.form.Cards(p.set.Form(p.wrong))[0], p.notes.Element())
	finds := kit.Card(kit.Title(words.FindsTitle), kit.Bullets(p.set.Finds()))
	cards := kit.Column(kit.GapL, fit.Wide(), finds)
	if p.app.on.Room() == kit.Large {
		cards = kit.Columns(1, fit, finds)
	}
	return p.beside(p.left, kit.Scroll(scrollPreset, kit.Column(kit.GapL, head, cards.Wide()).Wide()))
}

// said is what a person should know about the values before they make the files.
func (p *presets) said() kit.Element {
	var ours, about []string
	if p.outlook.current && p.outlook.refused == nil {
		ours, about = p.outlook.settled.Said()
	}
	var out []kit.Element
	if len(ours) > 0 {
		out = append(out, kit.Notice(kit.Careful, words.OursTitle, strings.Join(append(ours, words.OursYours), " ")))
	}
	if len(about) > 0 {
		out = append(out, kit.Card(kit.Title(words.AboutThisSet), kit.Bullets(about)))
	}
	return kit.Following(out...)
}

// ---- a change

func (p *presets) touched() { /* nothing is said here about the change before this one */ }

func (p *presets) looked(state.Look) { /* the names are the preset's, and no box shows them */ }

func (p *presets) show() {
	if p.app.at != words.PlacePresets {
		return
	}
	if p.listing || !p.form.Show(p.set.Form(p.wrong)) {
		p.app.again()
		return
	}
	p.notes.Fill()
	p.fill()
}

func (p *presets) lead(at string) {
	if p.listing {
		p.listing = false
		p.app.again()
	}
	p.app.on.Go(kit.ControlOf(at))
}
