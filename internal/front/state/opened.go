package state

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// How much of a recipe a screen takes. Every part is judged again after each letter that is
// typed, and a row of files inside an archive costs about a sixth of a part.
const (
	MostParts  = 100
	MostInside = 200
)

// NotShownError is a recipe that no screen can show as a whole: what stands in it and has no
// box, in sentences for a person.
type NotShownError struct{ Says []string }

func (e *NotShownError) Error() string { return strings.Join(e.Says, "\n") }

// ReadymadeAlone says that a recipe is a preset with what was set in it, and nothing the
// screen of presets has no box for.
func ReadymadeAlone(doc recipe.Document) bool {
	return doc.Extends != "" && len(doc.Targets) == 0 && doc.Label == nil
}

// OpenSet is a recipe in the boxes of a set. A set that dropped some of it would make other
// files than the recipe does, so there is none, and the error names what has no box.
//
// The reader has taken the recipe already. It waits for the rules of every part, so it runs
// beside a screen.
func OpenSet(doc recipe.Document) (*Set, error) {
	inside := 0
	for _, t := range doc.Targets {
		inside += len(t.Contains)
	}
	switch {
	case len(doc.Targets) > MostParts:
		return nil, &NotShownError{[]string{words.TooManyParts(len(doc.Targets), MostParts)}}
	case inside > MostInside:
		return nil, &NotShownError{[]string{words.TooManyInside(inside, MostInside)}}
	}
	s := &Set{whole: opened(doc)}
	if doc.Extends != "" {
		s.Base = &Readymade{id: doc.Extends, given: asInBoxes(doc.Extends, doc.With)}
	}
	for _, t := range doc.Targets {
		s.Parts = append(s.Parts, partOf(t))
	}
	fields := page.Fields(append(s.Whole(Wrong{}), FormOfBase(s, Wrong{})...))
	for i := range s.Parts {
		fields = append(fields, page.Fields(s.Form(i, Wrong{}))...)
	}
	return s, holds(doc, s.Document(), fields)
}

// OpenReadymade is the same for a preset with what was set in it.
func OpenReadymade(doc recipe.Document) (*Readymade, error) {
	r := &Readymade{whole: opened(doc), id: doc.Extends, given: asInBoxes(doc.Extends, doc.With)}
	return r, holds(doc, r.Document(), page.Fields(r.Form(Wrong{})))
}

// Take puts a preset that was opened in place of the chosen one. What was set in other
// presets stays for when somebody comes back to them.
func (r *Readymade) Take(other *Readymade) {
	given := maps.Clone(r.given)
	maps.Copy(given, other.given)
	r.whole, r.id, r.given = other.whole, other.id, given
}

// opened is what holds for every file of a recipe. A folder it does not name is left for
// the screen to fill in.
func opened(doc recipe.Document) whole {
	w := whole{values{}}
	w.values.state(map[string]string{recipe.KeySeed: doc.Seed, recipe.KeyOutputDir: doc.OutDir, recipe.KeyOutputManifest: doc.Manifest})
	if doc.Label != nil {
		w.values[recipe.KeyDefaultsLabel] = strconv.FormatBool(*doc.Label)
	}
	return w
}

// state puts in every value that says something.
func (v values) state(said map[string]string) {
	for key, value := range said {
		if value != "" {
			v[key] = value
		}
	}
}

// partOf is one target of a recipe in the boxes of a part. A part starts from an answer for
// the system, and a recipe that gives none means that nobody said.
func partOf(t recipe.TargetDraft) *Part {
	p := &Part{ID: t.ID, Format: t.Format, rows: len(t.Contains), values: values{recipe.KeyExpected: t.Expected}}
	p.values.state(map[string]string{recipe.KeyCount: t.Count, recipe.KeyGroup: t.Group, recipe.KeyPurpose: t.Purpose,
		recipe.KeySendAs: t.SendAs, recipe.KeyExpectedReason: t.ExpectedReason})
	for name, value := range t.Properties {
		p.values[core.KeyProperties+"."+name] = value
	}
	for i, c := range t.Contains {
		p.values[insideKey(i+1, recipe.KeyFormat)] = c.Format
		p.values[insideKey(i+1, recipe.KeyCount)] = c.Count
		p.values[insideKey(i+1, recipe.KeySize)] = Written(c.Size)
	}
	if len(t.Damage) > 0 {
		p.values[core.KeyDamage] = t.Damage[0].Type
		for name, value := range t.Damage[0].Values {
			p.values[damagePrefix+name] = value
		}
	}
	switch least, most := ends(t.SizeRange); {
	case t.SizeRange != "":
		p.values[KeyWay], p.values[KeyLeast], p.values[KeyMost] = WayRange, Written(least), Written(most)
	case t.Boundary != "":
		p.values[KeyWay], p.values[recipe.KeyBoundary] = WayLimit, Written(t.Boundary)
	default:
		// The smallest size there is depends on the settings above.
		p.put(recipe.KeySize, Written(t.Size))
	}
	call(p, t.Name)
	return p
}

// ends are the two sizes of a range.
func ends(sizes string) (least, most string) {
	least, most, _ = strings.Cut(sizes, "-")
	return strings.TrimSpace(least), strings.TrimSpace(most)
}

// keyAsWritten says that the names of a part are kept as they were written in a recipe,
// where README is a whole name and not one that lacks an ending.
const keyAsWritten = "name-as-written"

// call gives the files the names a recipe has for them.
func call(p *Part, name string) {
	if name == "" {
		return
	}
	p.values[recipe.KeyName] = strings.ReplaceAll(name, indexToken, shortToken)
	if p.nameTemplate() != name {
		p.values[recipe.KeyName], p.values[keyAsWritten] = name, "true"
	}
}

// ---- nothing is lost

// line is one thing a recipe says: the name of a setting, and its value. Of is the target it
// is about, or nothing for the whole recipe.
type line struct{ of, name, value string }

// holds wants the boxes to say everything the recipe says. fields are the boxes, and held is
// what they make of it.
func holds(doc, held recipe.Document, fields []page.Field) error {
	// What a screen writes down is stricter than what the reader takes, about a tab in a
	// name for one.
	if _, err := recipe.Compose(held); err != nil {
		return err
	}
	said, back := linesOf(doc), linesOf(held)
	lost := slices.DeleteFunc(slices.Clone(said), func(one line) bool { return slices.Contains(back, one) })
	if (len(lost) > 0 || len(said) != len(back)) && !sameRun(doc, held) {
		return &NotShownError{sentences(lost)}
	}
	for _, f := range fields {
		if !shows(f) {
			return &NotShownError{[]string{words.NoPlaceFor("", f.At, f.Value)}}
		}
	}
	return nil
}

func sentences(lost []line) []string {
	if len(lost) == 0 {
		return []string{words.NotTheSame}
	}
	var out []string
	for _, one := range lost {
		says := words.NoPlaceFor(one.of, one.name, one.value)
		if strings.HasPrefix(one.name, core.KeyDamage+"[") {
			// There is a box for the first one, so this is about another.
			says = words.SeveralDamages(one.of)
		}
		if !slices.Contains(out, says) {
			out = append(out, says)
		}
	}
	return out
}

// shows says that the control of a field has a way to show its value. A list that holds
// none of its own values shows another one, or nothing.
func shows(f page.Field) bool {
	switch {
	case f.Kind == page.Switch:
		return f.Value == "" || f.Value == "true" || f.Value == "false"
	case len(f.Options) == 0 || f.Kind == page.Several:
		return true
	}
	return slices.ContainsFunc(f.Options, func(o page.Option) bool { return o.Value == f.Value })
}

// linesOf is what a recipe says, line by line, and without what it says by leaving it out.
func linesOf(doc recipe.Document) []line {
	out := said("", map[string]string{recipe.KeySeed: doc.Seed, recipe.KeyOutputDir: doc.OutDir, recipe.KeyOutputManifest: doc.Manifest, recipe.KeyExtends: doc.Extends})
	if doc.Label != nil && !*doc.Label {
		out = append(out, line{name: recipe.KeyDefaultsLabel, value: "false"})
	}
	out = append(out, under("", withPrefix, doc.With)...)
	for _, t := range doc.Targets {
		out = append(out, linesOfTarget(t)...)
	}
	return out
}

// linesOfTarget is the same for one target. Its sizes are written the way a box writes them.
func linesOfTarget(t recipe.TargetDraft) []line {
	all := map[string]string{recipe.KeyID: t.ID, recipe.KeyFormat: t.Format, recipe.KeySize: Written(t.Size), recipe.KeyBoundary: Written(t.Boundary),
		recipe.KeyName: t.Name, recipe.KeyGroup: t.Group, recipe.KeyPurpose: t.Purpose, recipe.KeySendAs: t.SendAs,
		recipe.KeyExpected: t.Expected, recipe.KeyExpectedReason: t.ExpectedReason}
	if t.Count != countUnsaid {
		all[recipe.KeyCount] = t.Count
	}
	if least, most := ends(t.SizeRange); t.SizeRange != "" {
		all[recipe.KeySizeRange] = Written(least) + "-" + Written(most)
	}
	for i, c := range t.Contains {
		all[insideKey(i+1, recipe.KeyFormat)] = c.Format
		all[insideKey(i+1, recipe.KeyCount)] = c.Count
		all[insideKey(i+1, recipe.KeySize)] = Written(c.Size)
	}
	if t.Contains != nil && len(t.Contains) == 0 {
		all[core.KeyContains] = "[]"
	}
	out := under(t.ID, core.KeyProperties+".", t.Properties)
	for i, d := range t.Damage {
		out = append(append(out, line{t.ID, core.DamageAddress(i+1, recipe.KeyDamageType), d.Type}),
			under(t.ID, core.DamageAddress(i+1, ""), d.Values)...)
	}
	return append(said(t.ID, all), out...)
}

// under are the settings of one owner as lines. One that is there and empty counts: a
// format may tell it from one nobody gave.
func under(of, prefix string, all map[string]string) []line {
	out := make([]line, 0, len(all))
	for _, name := range slices.Sorted(maps.Keys(all)) {
		out = append(out, line{of, prefix + name, all[name]})
	}
	return out
}

// said are those values as lines in one order, without the empty ones.
func said(of string, all map[string]string) []line {
	var out []line
	for _, name := range slices.Sorted(maps.Keys(all)) {
		if all[name] != "" {
			out = append(out, line{of, name, all[name]})
		}
	}
	return out
}

// sameRun says that two recipes are read as one and the same.
func sameRun(a, b recipe.Document) bool {
	one, there := readAs(a)
	other, too := readAs(b)
	return there && too && reflect.DeepEqual(one, other)
}

// readAs is a recipe as the engine gets it. The words a size was written in are for a
// person, and two ways to write one size are the same size. So are no settings and an
// empty list of them.
func readAs(doc recipe.Document) (recipe.Recipe, bool) {
	src, err := recipe.Compose(doc)
	if err != nil {
		return recipe.Recipe{}, false
	}
	read, err := preset.ReadRecipe(src, words.PlaceCreate)
	if err != nil {
		return recipe.Recipe{}, false
	}
	out := *read.Recipe
	out.Targets = slices.Clone(out.Targets)
	for i := range out.Targets {
		out.Targets[i].Size = ""
		if len(out.Targets[i].Properties) == 0 {
			out.Targets[i].Properties = nil
		}
	}
	return out, true
}
