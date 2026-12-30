package screens

import (
	"reflect"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// take puts another set in place of the one on the screen. file is where it was read from,
// and says stands beside the way back to the set that was here.
func (c *create) take(set *state.Set, says, file string) {
	was, at, from := *c.set, c.part, c.file
	*c.set = *filled(set, c.folder())
	c.stands(file)
	told := &change{tone: kit.Fine, title: says, body: goesTo(&was, c.set), whole: true}
	if len(was.Parts) > 0 || was.Base != nil {
		told.back = func() {
			*c.set = was
			c.stands(from)
			c.parts.left(at)
		}
	}
	c.outlook.clear()
	first := 0
	if c.set.Base != nil {
		first = basePart
	}
	c.parts.left(first)
	c.was(told)
	if c.app.at != words.PlaceCreate {
		c.app.Go(words.PlaceCreate)
	}
}

// goesTo says where the files go from now on, when that is another folder than before.
func goesTo(before, now interface{ Value(at string) string }) string {
	folder := now.Value(recipe.KeyOutputDir)
	if folder == before.Value(recipe.KeyOutputDir) {
		return ""
	}
	return words.GoesTo(shortPath(folder))
}

// mostOfPath is how much of a path stands in a sentence. A file may name one that fills the
// screen.
const mostOfPath = 120

func shortPath(path string) string {
	said := []rune(core.Shown(path))
	if len(said) <= mostOfPath {
		return string(said)
	}
	return string(said[:mostOfPath/2]) + "..." + string(said[len(said)-mostOfPath/2:])
}

// filled is settings that were read from somewhere, with a folder for the files when they
// name none.
func filled[S interface {
	Value(at string) string
	Put(at, value string)
}](settings S, folder string) S {
	if settings.Value(recipe.KeyOutputDir) == "" {
		settings.Put(recipe.KeyOutputDir, folder)
	}
	return settings
}

// headOfBase names the preset a set is built on and holds what can be done with it.
func (p *parts) headOfBase() kit.Element {
	base := p.c.set.Base
	return kit.Subject(kit.Spot(iconOfPreset(base.ID())), base.RunTitle(), kit.Hint(base.Question()),
		kit.Button(kit.Press{Word: words.EachFile, Icon: "document", Tip: words.TipEachFile, Do: p.eachFile}),
		kit.PictureButton("delete", kit.Press{Word: words.PresetRemove, Tip: words.TipPresetGone, Do: p.withoutBase}))
}

func (p *parts) withoutBase() {
	set, base := p.c.set, p.c.set.Base
	if base == nil {
		return
	}
	set.Base = nil
	p.c.was(&change{tone: kit.Fine, title: words.Removed(base.RunTitle()), back: func() {
		set.Base = base
		p.arranged(basePart)
	}})
	p.left(0)
}

// eachFile puts the files of the preset into the set one by one. The preset lays them out
// beside the window, and what somebody changed meanwhile counts.
func (p *parts) eachFile() {
	c := p.c
	if c.set.Base == nil || c.refused() {
		return
	}
	doc, name, turn := c.set.Document(), c.set.Base.RunTitle(), c.turn
	jobs.Beside(c.app.on.Post, func() {
		set, err := state.OneByOne(doc)
		c.app.on.Post(func() { p.apart(turn, doc, name, set, err) })
	})
}

// apart takes the files in, or says why they cannot stand there. of is the set they were
// asked for, and turn says which one that was.
func (p *parts) apart(turn int, of recipe.Document, name string, set *state.Set, err error) {
	c := p.c
	switch {
	case c.turn != turn:
		// Another set stands there by now, and nobody asked for the files of its preset.
	case !reflect.DeepEqual(c.set.Document(), of):
		p.eachFile()
	case err != nil:
		c.app.on.Tell(kit.Careful, words.NotEachFile, reasons(err)[0])
	default:
		// No recipe says what to do with the files of an earlier run.
		set.Put(state.KeyEarlier, c.set.Value(state.KeyEarlier))
		c.take(set, words.OneByOne(name), c.file)
	}
}
