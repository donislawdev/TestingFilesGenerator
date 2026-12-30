package state

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

const (
	// everyPrefix begins the address of a box that stands for the same box of many
	// parts, such as every.size for targets[1].size and targets[2].size.
	everyPrefix = "every."
	// EveryParts is which parts those are, by their places in the set with a space between
	// them. An id may hold a space itself.
	EveryParts = everyPrefix + "parts"
	// CardEvery is the card those boxes stand on.
	CardEvery = "every"
	// unlike is what a control holds while its parts hold different things. No setting
	// has such a value, and putting it changes nothing.
	unlike = "different in each"
	// leastToChoose is how many parts there are when it helps to leave some of them out.
	// Out of two, the other one has a form of its own.
	leastToChoose = 3
)

// Every is a form for all the parts of a set at once: the settings they have in common, and
// a change goes to each of them.
//
// It keeps no value of its own, so nothing has to say which one counts, a common one or the
// one of a part.
type Every struct {
	set *Set
	// off are the parts a change leaves as they are.
	off map[*Part]bool
	// was is what the parts held when the form was opened, for Undo.
	was map[*Part]values
}

// EveryPart opens the form of all the parts of a set. From now on the set takes the
// addresses of its boxes.
func EveryPart(s *Set) *Every {
	e := &Every{set: s, off: map[*Part]bool{}, was: map[*Part]values{}}
	for _, p := range s.Parts {
		e.was[p] = maps.Clone(p.values)
	}
	s.every = e
	return e
}

// Changed says that some part does not hold what it held when the form was opened.
func (e *Every) Changed() bool {
	return slices.ContainsFunc(e.set.Parts, func(p *Part) bool {
		was, there := e.was[p]
		return there && !maps.Equal(was, p.values)
	})
}

// Undo gives every part back what it held then.
func (e *Every) Undo() {
	for _, p := range e.set.Parts {
		if was, there := e.was[p]; there {
			p.values = maps.Clone(was)
		}
	}
}

// parts are the places in the set of the parts a change goes to.
func (e *Every) parts() []int {
	var out []int
	for i, p := range e.set.Parts {
		if !e.off[p] {
			out = append(out, i)
		}
	}
	return out
}

func (e *Every) put(at, value string) {
	switch {
	case at == EveryParts:
		e.choose(strings.Fields(value))
	case value != unlike:
		for _, one := range e.behind(at) {
			e.set.Put(one, value)
		}
	}
}

// choose leaves out every part but these. Without any there would be nothing to change.
func (e *Every) choose(places []string) {
	off := map[*Part]bool{}
	for i, p := range e.set.Parts {
		if !slices.Contains(places, strconv.Itoa(i)) {
			off[p] = true
		}
	}
	if len(off) < len(e.set.Parts) {
		e.off = off
	}
}

// behind are the boxes of the parts that a box of this form stands for.
func (e *Every) behind(at string) []string {
	key, ours := strings.CutPrefix(at, everyPrefix)
	if !ours || at == EveryParts {
		return nil
	}
	parts := e.parts()
	out := make([]string, len(parts))
	for i, part := range parts {
		out[i] = core.TargetAddress(part+1, key)
	}
	return out
}

// Box is the box of this form that stands for a box of a part, or nothing when it has none.
func (e *Every) Box(at string) string {
	part, key := Position(at)
	box := everyPrefix + key
	if !slices.Contains(e.parts(), part) || !boxesOf(page.Fields(e.Form(Wrong{})))[box] {
		return ""
	}
	return box
}

// SizeBox is the box all of them are given their size in, or nothing while they are given
// it in different ways.
func (e *Every) SizeBox() string {
	boxes := boxesOf(page.Fields(e.Form(Wrong{})))
	for _, key := range []string{recipe.KeySize, KeyLeast, recipe.KeyBoundary} {
		if boxes[everyPrefix+key] {
			return everyPrefix + key
		}
	}
	return ""
}

// Form is the boxes that every one of the parts has, as a card. Of no parts there is none.
func (e *Every) Form(wrong Wrong) []page.Card {
	var cards []page.Card
	for _, part := range e.parts() {
		cards = append(cards, formOf(e.set, part, wrong).basics())
	}
	if len(cards) == 0 {
		return nil
	}
	out := page.Card{ID: CardEvery, Title: words.CardSize}
	if len(e.set.Parts) >= leastToChoose {
		out.Groups = append(out.Groups, page.Group{ID: EveryParts, Fields: []page.Field{e.which()}})
	}
	for g, group := range cards[0].Groups {
		each := make([][]page.Field, len(cards))
		for i, c := range cards {
			each[i] = c.Groups[g].Fields
		}
		group.Fields = inCommon(each)
		out.Groups = append(out.Groups, group)
	}
	return []page.Card{out}
}

// which is the field that says what formats a change goes to.
func (e *Every) which() page.Field {
	out := page.Field{At: EveryParts, Name: words.EveryWhich, Help: words.EveryWhichHelp, Kind: page.Several, Long: true, Shapes: true}
	var on []string
	for i, p := range e.set.Parts {
		// The second part of PDF files is PDF-2, as its files are called pdf-2.
		label := catalog.Of(p.Format).Upper() + strings.ToUpper(strings.TrimPrefix(p.ID, p.Format))
		if hasName(p) {
			label = nameOf(p)
		}
		place := strconv.Itoa(i)
		out.Options = append(out.Options, page.Option{Value: place, Label: label})
		if !e.off[p] {
			on = append(on, place)
		}
	}
	out.Value = strings.Join(on, " ")
	return out
}

// inCommon is the fields that every one of these lists has, each once. The names of the
// files are not among them: two parts whose files have one name cannot be made.
func inCommon(lists [][]page.Field) []page.Field {
	var out []page.Field
	for _, first := range lists[0] {
		_, key := Position(first.At)
		if same := inEach(lists, key); same != nil && key != recipe.KeyName {
			out = append(out, asOne(everyPrefix+key, same))
		}
	}
	return out
}

// inEach is the field of a setting in each of the lists, or nothing when one has none.
func inEach(lists [][]page.Field, key string) []page.Field {
	out := make([]page.Field, len(lists))
	for i, fields := range lists {
		at := slices.IndexFunc(fields, func(f page.Field) bool { _, own := Position(f.At); return own == key })
		if at < 0 {
			return nil
		}
		out[i] = fields[at]
	}
	return out
}

// asOne is one field for the same field of many parts.
func asOne(at string, same []page.Field) page.Field {
	one := same[0]
	one.At = at
	for _, f := range same[1:] {
		if len(f.Options) < len(one.Options) {
			// The help tells of every choice, so it is the one that tells of fewest.
			one.Help = f.Help
		}
		one.Options = inBoth(one.Options, f.Options)
		one.Shapes = one.Shapes || f.Shapes
		if worse(f, one) {
			one.Problem, one.Fixes = f.Problem, f.Fixes
		}
	}
	if slices.ContainsFunc(same[1:], func(f page.Field) bool { return !alike(same[0], f) }) {
		return unalike(one)
	}
	return one
}

// inBoth is the values that both of two choices have.
func inBoth(a, b []page.Option) []page.Option {
	return slices.DeleteFunc(slices.Clone(a), func(o page.Option) bool {
		return !slices.ContainsFunc(b, func(p page.Option) bool { return p.Value == o.Value })
	})
}

// alike says that two boxes hold one thing. An empty one holds what it says while it is
// empty, and a size is the same however it is written.
func alike(a, b page.Field) bool {
	if a.Value == b.Value && a.Empty == b.Empty {
		return true
	}
	if a.Kind != page.Number {
		return a.Value == b.Value
	}
	one, two := held(a), held(b)
	first, bad := core.ParseSize(one)
	second, worse := core.ParseSize(two)
	return one == two || bad == nil && worse == nil && first == second
}

func held(f page.Field) string {
	if f.Value == "" {
		return f.Empty
	}
	return f.Value
}

// unalike is a field whose parts hold different things: it holds none of them, and says so.
func unalike(f page.Field) page.Field {
	f.Value = ""
	switch f.Kind {
	case page.Number:
		f.Empty, f.Beside = words.Different, words.DifferentWhere
	case page.Few:
		f.Value, f.Beside = unlike, words.DifferentEach
	case page.Choice:
		f.Value = unlike
		f.Options = slices.Insert(slices.Clone(f.Options), 0, page.Option{Value: unlike, Label: words.DifferentEach})
	default:
		f.Empty = words.DifferentEach
	}
	return f
}

// worse says that what is wrong with one box is to be told in place of what is wrong with
// the other. The smallest size of the one that needs most is right for both.
func worse(a, b page.Field) bool {
	if a.Problem == "" || b.Problem == "" {
		return a.Problem != "" && b.Problem == ""
	}
	return largest(a.Fixes) > largest(b.Fixes)
}

func largest(fixes []page.Fix) int64 {
	var most int64
	for _, f := range fixes {
		if n, err := core.ParseSize(f.Value); err == nil {
			most = max(most, n)
		}
	}
	return most
}
