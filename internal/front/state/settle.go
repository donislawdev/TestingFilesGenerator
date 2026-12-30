package state

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/fromrecipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Settled is a set turned into what the engine makes files from.
type Settled struct {
	Targets []engine.Target
	Options engine.Options
	// Source is the recipe of the set, which is what was judged.
	Source []byte
	// Notes is what a person has to know about the settings before the files are made.
	Notes []Note
	// ofBase is how many of the targets come from the preset, and they are the first ones.
	ofBase int
}

// Note is one such thing. Ours says that a value nobody gave stands in for one of the
// system that is tested, so what the files say about that system may be wrong.
type Note struct {
	Says string
	Ours bool
}

// Said is those things in two lists: about values that are ours, and the rest.
func (s Settled) Said() (ours, about []string) {
	for _, n := range s.Notes {
		if n.Ours {
			ours = append(ours, n.Says)
		} else {
			about = append(about, n.Says)
		}
	}
	return ours, about
}

// Maker is who makes the files: the name of the program for the manifest, and how
// much memory the person lets it take.
//
// Asked for at one place, because the limit belongs to the whole process. A list
// before a run and the run itself with two limits would change it under each other.
type Maker struct {
	Program string
	Memory  core.Memory
}

// Settle turns the set into a run, or into every refusal it earns.
//
// Through a recipe, because the reader of recipes holds every rule about sizes,
// counts and names. A screen that decided any of them itself would be a second
// opinion the engine never agreed to.
func (s *Set) Settle(by Maker) (Settled, error) { return settle(s.Document(), s.whole, by) }

// settle does that for the settings of any screen. held is what the screen knows and no
// recipe says.
func settle(doc recipe.Document, held whole, by Maker) (Settled, error) {
	src, err := recipe.Compose(doc)
	if err != nil {
		return Settled{}, err
	}
	read, err := preset.ReadSettings(src, words.PlaceCreate)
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
	out.ofBase = len(out.Targets) - len(doc.Targets)
	if read.Expansion != nil {
		for _, n := range read.Expansion.Spoken() {
			out.Notes = append(out.Notes, Note{Says: noteOf(read.Expansion.Preset, n), Ours: n.About != ""})
		}
	}
	return out, nil
}

// Document is the set as a recipe holds it, every value as somebody typed it.
func (s *Set) Document() recipe.Document {
	label := s.Value(recipe.KeyDefaultsLabel) == "true"
	doc := recipe.Document{
		Seed:     s.Value(recipe.KeySeed),
		OutDir:   s.Value(recipe.KeyOutputDir),
		Manifest: s.Value(recipe.KeyOutputManifest),
		Label:    &label,
	}
	if s.Base != nil {
		of := s.Base.Document()
		doc.Extends, doc.With = of.Extends, of.With
	}
	for _, p := range s.Parts {
		doc.Targets = append(doc.Targets, p.draft())
	}
	return doc
}

func (p *Part) draft() recipe.TargetDraft {
	d := recipe.TargetDraft{
		ID:         p.ID,
		Format:     p.Format,
		Count:      p.Value(recipe.KeyCount),
		Name:       p.nameTemplate(),
		Group:      p.Value(recipe.KeyGroup),
		Purpose:    p.Value(recipe.KeyPurpose),
		SendAs:     p.Value(recipe.KeySendAs),
		Expected:   p.Value(recipe.KeyExpected),
		Properties: p.properties(),
		Contains:   p.contents(),
		Damage:     p.breaks(),
	}
	if p.takesReason() {
		d.ExpectedReason = p.Value(recipe.KeyExpectedReason)
	}
	switch p.Value(KeyWay) {
	case WayRange:
		d.SizeRange = strings.TrimSpace(p.Value(KeyLeast)) + "-" + strings.TrimSpace(p.Value(KeyMost))
	case WayLimit:
		// A limit is three files, so there is no number to give.
		d.Boundary, d.Count = p.Value(recipe.KeyBoundary), ""
	case WaySmallest:
		d.Size = core.SizeSmallest
	default:
		d.Size = p.Value(recipe.KeySize)
	}
	return d
}

// property is what somebody put into a setting of the format, or nothing.
func (p *Part) property(name string) string { return p.values[core.KeyProperties+"."+name] }

// properties are the settings of the format somebody stated and that change
// something now. An empty box says nothing, so the format works its own answer
// out, and so does a setting that is not on the screen.
func (p *Part) properties() map[string]string {
	return given(p.offered(), p.descriptor().Properties, p.property)
}

func given(offered, declared []format.Property, value func(name string) string) map[string]string {
	out := map[string]string{}
	for _, q := range offered {
		if v := value(q.Name); v != "" && q.Applies(declared, value) {
			out[q.Name] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// offered is the settings of the format this part shows. An archive that lists
// the files inside it one by one has no use for the three settings that say the
// same for all of them, and the engine refuses both at once.
func (p *Part) offered() []format.Property {
	d := p.descriptor()
	if d.Container == nil || p.rows == 0 {
		return d.Properties
	}
	listed := []string{d.Container.Count, d.Container.Format, d.Container.Size}
	return slices.DeleteFunc(slices.Clone(d.Properties), func(q format.Property) bool { return slices.Contains(listed, q.Name) })
}

func (p *Part) contents() []recipe.ContentDraft {
	var out []recipe.ContentDraft
	for row := 1; row <= p.rows; row++ {
		out = append(out, recipe.ContentDraft{
			Count:  p.values[insideKey(row, recipe.KeyCount)],
			Format: p.values[insideKey(row, recipe.KeyFormat)],
			Size:   p.values[insideKey(row, recipe.KeySize)],
		})
	}
	return out
}

func (p *Part) breaks() []recipe.DamageDraft {
	d, err := damage.Get(p.Value(core.KeyDamage))
	if err != nil {
		return nil
	}
	value := func(name string) string { return p.values[damagePrefix+name] }
	return []recipe.DamageDraft{{Type: d.ID, Values: given(d.Parameters, d.Parameters, value)}}
}

// ---- names

// indexToken is the number of a file the way a recipe writes it, and shortToken
// the way the screen offers it.
const (
	indexToken = "{index:04}"
	shortToken = "{n}"
)

// nameTemplate is the names somebody wrote, as a recipe takes them: with the
// token of a recipe, and with the ending of the format where none was written.
func (p *Part) nameTemplate() string {
	if p.values[keyAsWritten] != "" {
		return p.values[recipe.KeyName]
	}
	name := strings.TrimSpace(p.Value(recipe.KeyName))
	if name == "" {
		return ""
	}
	name = strings.ReplaceAll(name, shortToken, indexToken)
	if !hasEnding(name) {
		name = strings.TrimSuffix(name, ".") + p.ending()
	}
	return name
}

// hasEnding says that a name carries an ending somebody gave it. What comes after
// the dot of a version or a date is none: report v1.2 still needs one.
func hasEnding(name string) bool {
	ending := strings.TrimPrefix(filepath.Ext(name), ".")
	return !strings.ContainsAny(ending, "{ ") && strings.Trim(ending, "0123456789") != ""
}

func (p *Part) ending() string { return p.descriptor().ExtensionFor(p.properties()) }

// firstName is what the first file will be called, in a run whose names carry that
// number.
func (p *Part) firstName(number int) string {
	name, batch := p.nameTemplate(), p.ID
	switch {
	case name != "":
		batch = ""
	case p.Value(KeyWay) == WayLimit:
		name = p.ID + "_under_1b" + p.ending()
	default:
		name = p.ID + "_" + indexToken + p.ending()
	}
	return engine.NumberedName(strings.ReplaceAll(name, indexToken, "0001"), batch, p.ending(), number)
}

// ---- a part made into another format

// fitted drops what the new format of a part cannot hold and names it.
func (p *Part) fitted(old format.Descriptor) []string {
	d := p.descriptor()
	gone := p.leftBehind(old, d)
	if broken, err := damage.Get(p.Value(core.KeyDamage)); err == nil && !broken.Fits(d) {
		gone = append(gone, words.Damage)
		p.put(core.KeyDamage, "")
	}
	if p.rows > 0 && d.Container == nil {
		gone = append(gone, words.CardInside)
		p.values.drop(core.KeyContains + "[")
		p.rows = 0
	}
	if p.Value(KeyWay) == WaySmallest && !engine.SmallestAnswered(d, p.properties()) {
		gone = append(gone, text.SizeWaySmallest())
		delete(p.values, KeyWay)
	}
	if name, written := p.values[recipe.KeyName]; written {
		bare := catalog.WithoutEnding(old.ID, name)
		if p.values[recipe.KeyName] = bare; bare != name {
			delete(p.values, keyAsWritten)
		}
	}
	return gone
}

// leftBehind drops the settings of one format another one has no place for, and
// names those somebody had changed.
func (p *Part) leftBehind(old, d format.Descriptor) (gone []string) {
	for _, q := range old.Properties {
		key := core.KeyProperties + "." + q.Name
		value, had := p.values[key]
		if !had || takes(d.Properties, q, value) {
			continue
		}
		delete(p.values, key)
		if value != "" && value != Written(q.Default) {
			gone = append(gone, text.SettingLabel(q.Name))
		}
	}
	return gone
}

// takes says that a setting of one format, with the value it has, can be given
// to a format that declares these.
func takes(declared []format.Property, was format.Property, value string) bool {
	at := slices.IndexFunc(declared, func(q format.Property) bool { return q.Name == was.Name && q.Kind == was.Kind })
	if at < 0 {
		return false
	}
	return was.Kind != format.PropertyChoice || value == "" || slices.Contains(declared[at].Choices, value)
}
