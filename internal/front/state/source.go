package state

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Source is what files are made from. What a screen shows beside a form and under it asks
// for nothing more, so it is the same for everything there is a form for.
type Source interface {
	// Value and Put are the setting at an address.
	Value(at string) string
	Put(at, value string)
	// Document is the settings as a recipe holds them.
	Document() recipe.Document
	// Settling is the work that turns the settings, as they are now, into a run, or nil
	// when there is nothing to make. Work that is slow is done beside the screen, and
	// touches nothing a person can change meanwhile.
	Settling(by Maker) (work func() (Settled, error), slow bool)
	// Place puts a refusal at the boxes it is about, and Forgive is what is still wrong
	// once somebody has changed the box at an address.
	Place(refused error) Wrong
	Forgive(wrong Wrong, at string) Wrong
	// RunTitle is what a run of it is called, and Named what the box at an address is a
	// setting of.
	RunTitle() string
	Named(at string) string
}

// whole is the settings that hold for every file of a run.
type whole struct{ values values }

func wholeInto(folder string) whole { return whole{values{recipe.KeyOutputDir: folder}} }

// Value is what one of them holds.
func (w whole) value(key string) string {
	if v, stated := w.values[key]; stated {
		return v
	}
	switch key {
	case recipe.KeyDefaultsLabel:
		return "true"
	case KeyEarlier:
		return EarlierKeep
	}
	return ""
}

func (w whole) put(key, value string) {
	if key == recipe.KeyOutputDir && value != w.values[key] && w.value(KeyEarlier) == EarlierReplace {
		// Somebody agreed to lose what was in the folder they saw, not in this one.
		delete(w.values, KeyEarlier)
	}
	w.values[key] = value
}

// options is what the engine is told beside the files, and rec what the recipe made of it.
func (w whole) options(by Maker, rec *recipe.Recipe, hash string) engine.Options {
	out := engine.Options{
		Seed:         rec.Seed,
		Command:      by.Program,
		Memory:       by.Memory,
		ManifestName: rec.Output.Manifest,
		// Files of somebody's own in the way get the new ones a number, also when
		// there is no run to replace.
		NumberIfTaken: w.value(KeyEarlier) != EarlierStop,
		ReplaceLast:   w.value(KeyEarlier) == EarlierReplace,
		RecipeHash:    hash,
	}
	if out.ManifestName == "" {
		out.ManifestName = engine.DefaultManifestName
	}
	// An emptied box is refused by the engine. The recipe would put the folder
	// the program was started from in its place, which nobody can see.
	if w.value(recipe.KeyOutputDir) != "" {
		out.OutDir = rec.Output.Dir
	}
	return out
}

func (w whole) field(wrong Wrong, key, name, help string, kind page.Kind) page.Field {
	return wrong.on(page.Field{At: key, Name: name, Help: help, Kind: kind, Value: w.value(key)})
}

func (w whole) seed(wrong Wrong) page.Field {
	seed := w.field(wrong, recipe.KeySeed, text.FieldSeed(), text.HintSeed()+" "+text.DetailSeed(), page.Number)
	seed.Empty = "0"
	return seed
}

func (w whole) label(wrong Wrong) page.Field {
	return w.field(wrong, recipe.KeyDefaultsLabel, text.FieldLabel(), text.DetailLabel(), page.Switch)
}

// record is the name of the manifest, and what becomes of the run before this one.
func (w whole) record(wrong Wrong) []page.Field {
	record := w.field(wrong, recipe.KeyOutputManifest, text.FieldManifest(), text.HintManifest()+" "+text.DetailManifest(), page.Text)
	record.Empty = engine.DefaultManifestName
	earlier := w.field(wrong, KeyEarlier, words.Earlier, words.EarlierHelp, page.Few)
	earlier.Options = []page.Option{{Value: EarlierKeep, Label: words.KeepBoth}, {Value: EarlierReplace, Label: words.ReplaceLast},
		{Value: EarlierStop, Label: words.MakeNothing}}
	return []page.Field{record, earlier}
}
