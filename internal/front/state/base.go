package state

import (
	"maps"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// A set can be built on a preset: the preset lays out the first files by rules of its own,
// and the parts of the set are more files beside them. Its settings keep the addresses they
// have in a recipe, so a refusal of them comes to the same box on both screens.

// InBase says that an address is a setting of the preset a set is built on.
func InBase(at string) bool { return strings.HasPrefix(at, withPrefix) }

// FormOfBase is what that preset can be set to, and nothing for a set without one.
func FormOfBase(s *Set, wrong Wrong) []page.Card {
	if s.Base == nil {
		return nil
	}
	return []page.Card{s.Base.fit(wrong)}
}

// InBase says that a setting of that preset is wrong.
func (w Wrong) InBase() bool {
	for at := range w.at {
		if InBase(at) {
			return true
		}
	}
	return false
}

// BuildOn is a set built on a preset the way it is set now, and no files besides.
func BuildOn(r *Readymade) *Set {
	doc := r.Document()
	return &Set{whole: whole{maps.Clone(r.whole.values)}, Base: &Readymade{id: doc.Extends, given: asInBoxes(doc.Extends, doc.With)}}
}

// boxOfBase is the box of the preset a refusal names. The preset calls its settings what
// they are called where it declares them.
func boxOfBase(s *Set, at string) []string {
	boxes := boxesOf(page.Fields(FormOfBase(s, Wrong{})))
	for _, box := range []string{at, withPrefix + at} {
		if boxes[box] {
			return []string{box}
		}
	}
	return nil
}

// ofAPart is a refusal of the engine about a part of the set. The engine counts the files of
// the preset too, and they stand before the parts.
type ofAPart struct {
	error
	at string
}

func (r ofAPart) AboutSetting() string { return r.at }
func (r ofAPart) Unwrap() error        { return r.error }

// inTheSet is a refusal of the engine with the place its part has in the set. One about a
// file of the preset is about no box: which setting it follows from, nobody knows.
func (s Settled) inTheSet(refused error) error {
	part, key := Position(core.SettingOf(refused))
	switch {
	case part < 0 || s.ofBase == 0:
		return refused
	case part < s.ofBase:
		return ofAPart{refused, recipe.KeyExtends}
	}
	return ofAPart{refused, core.TargetAddress(part-s.ofBase+1, key)}
}

// OfBase is how many files the preset of a set makes.
func (s Settled) OfBase() int64 { return SumOf(s.Targets[:s.ofBase]).Files }

// OneByOne is a set with the files of its preset written out, each as a part that can be
// changed on its own. The preset is not in it any more. It waits for the preset to lay its
// files out, so it runs beside a screen.
func OneByOne(doc recipe.Document) (*Set, error) {
	apart, err := unfolded(doc)
	if err != nil {
		return nil, err
	}
	return OpenSet(apart)
}

func unfolded(doc recipe.Document) (recipe.Document, error) {
	src, err := recipe.Compose(doc)
	if err != nil {
		return recipe.Document{}, err
	}
	read, err := preset.ReadSettings(src, words.PlaceCreate)
	if err != nil {
		return recipe.Document{}, err
	}
	if read.Expansion == nil {
		return doc, nil
	}
	of, err := recipe.Decompose(read.Expansion.Source, words.PlaceCreate)
	if err != nil {
		return recipe.Document{}, err
	}
	doc.Extends, doc.With = "", nil
	doc.Targets = slices.Concat(of.Targets, doc.Targets)
	return doc, nil
}
