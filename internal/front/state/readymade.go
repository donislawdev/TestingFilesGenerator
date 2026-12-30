package state

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/fromrecipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// CardFit is the card with the settings of a ready-made set.
const CardFit = "fit"

// withPrefix stands before the name of a setting of a preset, as in a recipe.
const withPrefix = recipe.KeyWith + "."

// Readymade is one of the presets with what somebody set in it, as what files are made
// from. What was set in another preset stays for when they come back to it.
type Readymade struct {
	whole
	id    string
	given map[string]values
}

// NewReadymade is no preset yet, with a folder for the files.
func NewReadymade(folder string) *Readymade {
	return &Readymade{whole: wholeInto(folder), given: map[string]values{}}
}

// ID is the chosen preset, or nothing before one is chosen, and Choose takes another one.
func (r *Readymade) ID() string       { return r.id }
func (r *Readymade) Choose(id string) { r.id = id }

func (r *Readymade) preset() preset.Preset {
	p, err := preset.Get(r.id)
	if err != nil {
		return preset.Preset{ID: r.id}
	}
	return p
}

// declared are the settings of a preset, with the flags of the command line it reads.
func declared(p preset.Preset) []format.Property {
	return append(append([]format.Property{}, p.Parameters...), p.Globals()...)
}

// Value is what a setting holds.
func (r *Readymade) Value(at string) string {
	name, own := strings.CutPrefix(at, withPrefix)
	if !own {
		return r.value(at)
	}
	if v, stated := r.given[r.id][name]; stated {
		return v
	}
	p := r.preset()
	for _, one := range declared(p) {
		switch {
		case one.Name != name:
		case one.Kind == format.PropertyChoice:
			return one.Default
		case p.SaidWhenDefaulted[name] == "":
			return Written(one.Default)
		}
	}
	// A number of the system that is tested, which only its person knows. The box stays
	// empty and says what stands in for it.
	return ""
}

// Put gives a setting a value.
func (r *Readymade) Put(at, value string) {
	name, own := strings.CutPrefix(at, withPrefix)
	if !own {
		r.put(at, value)
		return
	}
	if r.given[r.id] == nil {
		r.given[r.id] = values{}
	}
	r.given[r.id][name] = value
}

// Document is a recipe that builds on the preset.
func (r *Readymade) Document() recipe.Document {
	doc := recipe.Document{Seed: r.value(recipe.KeySeed), OutDir: r.value(recipe.KeyOutputDir), Manifest: r.value(recipe.KeyOutputManifest), Extends: r.id}
	all := declared(r.preset())
	for name, value := range r.given[r.id] {
		if value == "" {
			// An emptied box is one nobody filled in, and the preset says what that means.
			continue
		}
		if doc.With == nil {
			doc.With = map[string]string{}
		}
		if slices.ContainsFunc(all, func(p format.Property) bool { return p.Name == name && p.Kind == format.PropertySize }) {
			value = asInARecipe(value)
		}
		doc.With[name] = value
	}
	return doc
}

// asInARecipe is a size as the register writes it: 8kb. A box says 8 KB, and a preset that
// puts its limit into the names of files takes no space there. What is no size stays as it
// was typed, for the refusal to name.
func asInARecipe(size string) string {
	if _, err := core.ParseSize(size); err != nil {
		return size
	}
	return strings.ToLower(strings.Join(strings.Fields(size), ""))
}

// Settling is slow: a preset can lay out many files before it knows its own settings.
func (r *Readymade) Settling(by Maker) (work func() (Settled, error), slow bool) {
	if r.id == "" {
		return nil, false
	}
	doc, held := r.Document(), whole{maps.Clone(r.values)}
	return func() (Settled, error) { return settleReadymade(doc, held, by) }, true
}

func settleReadymade(doc recipe.Document, held whole, by Maker) (Settled, error) {
	src, err := recipe.Compose(doc)
	if err != nil {
		return Settled{}, err
	}
	read, err := preset.ReadSettings(src, words.PlacePresets)
	if err != nil {
		return Settled{}, err
	}
	// The recipe the command of this screen makes the files from, so both write one manifest.
	from := src
	if doc.PresetAlone() {
		from = read.Expansion.Source
	}
	hash, err := recipe.Hash(from)
	if err != nil {
		return Settled{}, err
	}
	out := Settled{Targets: fromrecipe.Targets(read.Recipe), Source: src, Options: held.options(by, read.Recipe, hash)}
	out.Options.Preset = fromrecipe.Preset(read.Expansion)
	for _, n := range read.Expansion.Spoken() {
		out.Notes = append(out.Notes, Note{Says: noteOf(read.Expansion.Preset, n), Ours: n.About != ""})
	}
	return out, nil
}

// noteOf is what a preset says, with its settings called what their boxes are called. The
// names of the command line that are no plain words have a dash in them.
func noteOf(p preset.Preset, n preset.Note) string {
	said := text.Sentence(n.Said)
	if n.About != "" {
		said = text.PresetNote(p.ID, n.About, n.Said.String())
	}
	for _, one := range p.Parameters {
		if strings.Contains(one.Name, "-") {
			said = strings.ReplaceAll(said, one.Name, strconv.Quote(text.SettingLabel(one.Name)))
		}
	}
	return words.Sentence(core.ShownText(said))
}

// Place puts a refusal at the boxes it is about.
func (r *Readymade) Place(refused error) Wrong {
	w := Wrong{at: map[string]error{}}
	fields := page.Fields(r.Form(Wrong{}))
	boxes := boxesOf(fields)
	boxes[recipe.KeyOutputDir] = true
	for _, one := range Spread(refused) {
		at := core.SettingOf(one)
		switch {
		case boxes[withPrefix+at]:
			// The preset names its setting as it declares it.
			w.mark(withPrefix+at, withoutItsOwner(one))
		case boxes[at]:
			w.mark(at, one)
		default:
			w.Loose = append(w.Loose, one)
		}
	}
	w.order = ordered(w, fields)
	return w
}

// Forgive takes the box that was changed to be right until it is judged again. No box of a
// preset takes another one off the screen.
func (r *Readymade) Forgive(w Wrong, at string) Wrong { return w.Without(at) }

// RunTitle is what the preset is called, and so is what any box of it is a setting of.
func (r *Readymade) RunTitle() string      { return PresetTitle(r.id) }
func (r *Readymade) Named(_ string) string { return r.RunTitle() }

// PresetTitle is what a preset is called.
func PresetTitle(id string) string {
	p, err := preset.Get(id)
	if err != nil {
		return id
	}
	return text.PresetTitle(id, p.Title)
}

// Question is what the preset answers, and Finds what it often finds in a system.
func (r *Readymade) Question() string { return text.PresetQuestion(r.id, r.preset().Question) }
func (r *Readymade) Finds() []string {
	out := text.PresetCatches(r.id, r.preset().Catches)
	for i, line := range out {
		out[i] = words.Capital(line)
	}
	return out
}

// Form is the settings of the preset. What every set has comes last and closed: few people
// need it for files that are ready.
func (r *Readymade) Form(wrong Wrong) []page.Card {
	p := r.preset()
	own := register{owner: text.PresetOwner(r.id), all: declared(p), wrong: wrong,
		at:     func(name string) string { return withPrefix + name },
		stated: func(name string) string { return r.given[r.id][name] },
		holds:  func(name string) string { return r.Value(withPrefix + name) }}
	card := page.Card{ID: CardFit, Title: words.FitTitle}
	for _, list := range [][]format.Property{p.Parameters, p.Globals()} {
		if fields := own.fields(list); len(fields) > 0 {
			card.Groups = append(card.Groups, page.Group{Fields: fields})
		}
	}
	if len(card.Groups) == 0 {
		card.Says = words.FitNothing
	}
	card.Groups = append(card.Groups, page.Group{ID: CardSame, Title: words.WholeTitle, Note: words.WholeOfPreset,
		Fields: append([]page.Field{r.seed(wrong)}, r.record(wrong)...)})
	return []page.Card{card}
}

// FilesOf is how many files a preset makes when nothing in it is changed.
func FilesOf(id string) (int64, error) {
	r := NewReadymade("")
	r.Choose(id)
	settled, err := settleReadymade(r.Document(), r.whole, Maker{})
	if err != nil {
		return 0, err
	}
	return SumOf(settled.Targets).Files, nil
}
