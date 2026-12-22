// Package fromrecipe turns what was read from a recipe into what the engine
// runs.
//
// It stands below the surfaces and above everything it joins, because every
// surface needs it and none may own it. While each had a copy, a copy lost a
// field twice: the one in validate dropped BoundaryLimit, and the one in the
// window dropped Damage, so files a person had asked to break came out whole
// with nothing said. A surface that turns a recipe into a run calls this.
package fromrecipe

import (
	"maps"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Targets is every target of a recipe as the engine takes it, in the order the
// recipe has them.
func Targets(rec *recipe.Recipe) []engine.Target {
	out := make([]engine.Target, 0, len(rec.Targets))
	for _, t := range rec.Targets {
		out = append(out, Target(t))
	}
	return out
}

// Target is one target of a recipe as the engine takes it.
//
// The recipe keeps types of its own, so that package stays a description of a
// recipe. The conversions here are Go's own where the two types have the same
// fields, which makes a field added to one of them a build that fails rather
// than a value that is lost. For the rest a guard fills in every field and asks
// that each arrives.
func Target(t recipe.Target) engine.Target {
	return engine.Target{
		ID:               t.ID,
		Format:           t.Format,
		Sizes:            t.Sizes,
		Contains:         contents(t.Contains),
		SizeFromContents: t.SizeFromContents,
		Smallest:         t.Smallest,
		Range:            engine.SizeRange(t.Range),
		BoundaryLimit:    t.BoundaryLimit,
		NameTmpl:         t.Name,
		Label:            t.Label,
		Notes:            engine.Notes(t.Notes),
		Properties:       t.Properties,
		Damage:           t.Damage,
	}
}

// contents keeps nil apart from empty: a container that was given nothing to
// hold and one asked to be empty are two requests.
func contents(in []recipe.Content) []format.Content {
	if in == nil {
		return nil
	}
	out := make([]format.Content, 0, len(in))
	for _, c := range in {
		out = append(out, format.Content(c))
	}
	return out
}

// Preset is how the manifest records the preset a recipe came from, and nil for
// a recipe that stands alone, so the field is absent rather than empty.
//
// It is here rather than in internal/preset because that package describes
// input, and the manifest is the contract of the output. The values are copies:
// the window keeps an expansion for the next reading of its form while this
// goes to a worker and into a file.
func Preset(e *preset.Expansion) *manifest.Preset {
	if e == nil {
		return nil
	}
	return &manifest.Preset{
		ID:         e.Preset.ID,
		Question:   e.Preset.Question,
		Parameters: maps.Clone(map[string]string(e.Settled)),
		Defaulted:  slices.Clone(e.Defaulted),
	}
}
