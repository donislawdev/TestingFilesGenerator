package state

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/setting"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Wrong is what keeps a set from being made, each refusal at the box it is
// about.
type Wrong struct {
	at map[string]error
	// order is the addresses of those boxes the way a person comes to them: each
	// part from the top of its form, and what holds for the whole set after them.
	order []string
	// Loose is what no box on the screen stands for: a disk that is full, a
	// folder that cannot be written to, a run with too many files in all.
	Loose []error
	// Parts are the places in the set that hold something wrong, in order.
	Parts []int
}

// Any says that something is wrong.
func (w Wrong) Any() bool { return len(w.at) > 0 || len(w.Loose) > 0 }

// First is the address of the first wrong box as the set reads from the top, or
// nothing when no box is wrong.
func (w Wrong) First() string {
	if len(w.order) == 0 {
		return ""
	}
	return w.order[0]
}

// ordered is the wrong boxes in the order of the fields of a screen. One that no form
// shows, as the folder, comes last.
func ordered(w Wrong, fields []page.Field) []string {
	out := make([]string, 0, len(w.at))
	for _, f := range fields {
		if w.at[f.At] != nil {
			out = append(out, f.At)
		}
	}
	for _, at := range slices.Sorted(maps.Keys(w.at)) {
		if !slices.Contains(out, at) {
			out = append(out, at)
		}
	}
	return out
}

// At says whether the box at an address is wrong.
func (w Wrong) At(address string) bool { return w.at[address] != nil }

// InWhole says that something on the form of the whole set is wrong. The folder is
// not on it: it is chosen in the bar.
func (w Wrong) InWhole() bool {
	for at := range w.at {
		if i, _ := Position(at); i < 0 && at != recipe.KeyOutputDir && !InBase(at) {
			return true
		}
	}
	return false
}

// Without is the same with one box taken to be right again, because somebody is
// typing in it. What is wrong with no box stays, because typing in one box says
// nothing about it.
func (w Wrong) Without(at string) Wrong {
	out := Wrong{at: maps.Clone(w.at), Loose: slices.Clone(w.Loose)}
	delete(out.at, at)
	out.order = slices.DeleteFunc(slices.Clone(w.order), func(one string) bool { return one == at })
	for left := range out.at {
		if i, _ := Position(left); i >= 0 && !slices.Contains(out.Parts, i) {
			out.Parts = append(out.Parts, i)
		}
	}
	slices.Sort(out.Parts)
	return out
}

// OfBoxes is the same without what is wrong with no box. A tool is looked at only when it
// starts, so once somebody has changed anything, nobody knows whether that is still so.
func (w Wrong) OfBoxes() Wrong {
	w.Loose = nil
	return w
}

// boxesOf is the addresses of all the boxes of a form.
func boxesOf(fields []page.Field) map[string]bool {
	out := map[string]bool{}
	for _, f := range fields {
		out[f.At] = true
	}
	return out
}

// Says is what is wrong with no box to stand under, and what is wrong with the
// first box when there is one.
func (w Wrong) Says() string {
	if len(w.Loose) > 0 {
		return words.Sentence(core.ShownText(text.Refusal(w.Loose[0], "")))
	}
	if at := w.First(); at != "" {
		return words.Sentence(core.ShownText(text.Refusal(w.at[at], "")))
	}
	return ""
}

// Place puts every refusal err carries at the box of the set it is about.
func (s *Set) Place(err error) Wrong {
	w := Wrong{at: map[string]error{}}
	for _, one := range Spread(err) {
		boxes := s.boxesOf(one)
		if len(boxes) == 0 {
			w.Loose = append(w.Loose, one)
		}
		for _, at := range boxes {
			w.mark(at, one)
		}
	}
	slices.Sort(w.Parts)
	fields := page.Fields(FormOfBase(s, Wrong{}))
	for _, at := range w.Parts {
		fields = append(fields, page.Fields(s.Form(at, Wrong{}))...)
	}
	w.order = ordered(w, append(fields, page.Fields(s.Whole(Wrong{}))...))
	return w
}

// mark puts a refusal at a box. The first one a box gets is the one it shows. The boxes of
// a preset stand under its name, so a refusal there does not say it again.
func (w *Wrong) mark(at string, err error) {
	if InBase(at) {
		err = withoutItsOwner(err)
	}
	if w.at[at] == nil {
		w.at[at] = err
	}
	if i, _ := Position(at); i >= 0 && !slices.Contains(w.Parts, i) {
		w.Parts = append(w.Parts, i)
	}
}

// boxesOf is the addresses of the boxes a refusal is about. Two settings refused
// together are two boxes, both marked.
func (s *Set) boxesOf(err error) []string {
	at := core.SettingOf(err)
	if at == "" {
		return nil
	}
	part, key := s.split(at)
	if part == nil {
		if isWhole(at) {
			return []string{at}
		}
		return boxOfBase(s, at)
	}
	index, _ := Position(at)
	keys := []string{key}
	var several interface{ AboutSettings() []string }
	if errors.As(err, &several) && len(several.AboutSettings()) > 1 {
		keys = several.AboutSettings()
	}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, core.TargetAddress(index+1, part.boxOf(k)))
	}
	return out
}

// ofItsSetting is a refusal without the name of its format, preset or tool in front: it
// stands under the box, on the screen of the thing itself.
type ofItsSetting struct{ value *format.PropertyValueError }

func (r ofItsSetting) Error() string        { return r.value.Bare().String() }
func (r ofItsSetting) Said() core.Said      { return r.value.Bare() }
func (r ofItsSetting) AboutSetting() string { return r.value.AboutSetting() }

// Reworded is the same in the words of a surface, see core.Said.Reworded.
func (r ofItsSetting) Reworded(name string, w core.Wording) string {
	return core.InTheWordsOf(r.Said().Reworded("", w), cmp.Or(name, r.AboutSetting()))
}

func withoutItsOwner(err error) error {
	var value *format.PropertyValueError
	if errors.As(err, &value) {
		return ofItsSetting{value}
	}
	return err
}

// isWhole says that a setting of the whole set has a box.
func isWhole(key string) bool {
	return slices.Contains([]string{recipe.KeySeed, recipe.KeyOutputDir, recipe.KeyOutputManifest, recipe.KeyDefaultsLabel}, key)
}

// boxOf is the box on the screen for a setting as the engine names it. The
// engine knows one size, and the screen shows the box of the way it is given.
// It names a setting of the format bare, and a damage by its place in a list.
func (p *Part) boxOf(key string) string {
	switch key {
	case recipe.KeySize, recipe.KeySizeRange, recipe.KeyBoundary:
		return p.sizeBox()
	case "":
		return KeyWay
	case recipe.KeyFormat, recipe.KeyID:
		return recipe.KeyName
	case damagePrefix + recipe.KeyDamageType:
		return core.KeyDamage
	}
	if !strings.Contains(key, ".") && slices.ContainsFunc(p.offered(), func(q format.Property) bool { return q.Name == key }) {
		return core.KeyProperties + "." + key
	}
	return key
}

// SizeBox is the address of the box a part is given its size in.
func (s *Set) SizeBox(at int) string { return core.TargetAddress(at+1, s.Parts[at].sizeBox()) }

func (p *Part) sizeBox() string {
	switch p.Value(KeyWay) {
	case WayRange:
		_, least := core.ParseSize(p.Value(KeyLeast))
		_, most := core.ParseSize(p.Value(KeyMost))
		if least == nil && most != nil {
			return KeyMost
		}
		return KeyLeast
	case WayLimit:
		return recipe.KeyBoundary
	case WaySmallest:
		return KeyWay
	}
	return recipe.KeySize
}

// on puts what is wrong with a box into its field, and the presses that would
// put it right.
func (w Wrong) on(f page.Field) page.Field {
	err := w.at[f.At]
	if err == nil {
		return f
	}
	f.Problem = words.Sentence(core.ShownText(text.Refusal(err, f.Name)))
	for _, r := range setting.Remedies(err, f.Value) {
		f.Fixes = append(f.Fixes, page.Fix{Label: r.Label, Value: r.Value})
	}
	return f
}

// Spread opens a refusal that carries several into the ones it carries.
//
// A form with five wrong boxes has to mark five, because fixing it one press at
// a time is the cheapest way to make somebody stop using the program. A join
// under one wrapper is still a join, so the layer under an error is looked at
// too: without that a single wrapper anywhere on the way would turn five marked
// boxes back into one paragraph.
func Spread(err error) []error {
	if err == nil {
		return nil
	}
	if joined, several := err.(interface{ Unwrap() []error }); several {
		var out []error
		for _, one := range joined.Unwrap() {
			out = append(out, Spread(one)...)
		}
		return out
	}
	if inner := errors.Unwrap(err); inner != nil {
		if _, several := inner.(interface{ Unwrap() []error }); several {
			return Spread(inner)
		}
	}
	return []error{err}
}
