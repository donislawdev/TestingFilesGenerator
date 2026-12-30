package state

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// Of is a set as what files are made from.
func Of(s *Set) Source { return ofSet{s} }

type ofSet struct{ *Set }

func (s ofSet) Settling(by Maker) (work func() (Settled, error), slow bool) {
	if len(s.Parts) == 0 {
		return nil, false
	}
	return func() (Settled, error) { return s.Settle(by) }, false
}

// RunTitle is the first parts of the set, and how many more there are.
func (s ofSet) RunTitle() string {
	titles := make([]string, len(s.Parts))
	for i := range titles {
		titles[i] = s.Title(i)
	}
	return words.Joined(titles, 2)
}

// Named is the part the box belongs to, or what holds for all of them.
func (s ofSet) Named(at string) string {
	if part, _ := Position(at); part >= 0 && part < len(s.Parts) {
		return s.Title(part)
	}
	return words.WholeTitle
}

// behind is the boxes of the parts that a box of the form of all of them stands for.
func (s ofSet) behind(at string) []string {
	if s.every == nil {
		return nil
	}
	return s.every.behind(at)
}

// Forgive takes the box that was changed to be right until it is judged again, and so it
// takes every box the change took off the screen: nobody could be led to it.
func (s ofSet) Forgive(w Wrong, at string) Wrong {
	out := w.Without(at)
	for _, one := range s.behind(at) {
		out = out.Without(one)
	}
	// A form is made once for each part. An archive can hold a hundred wrong rows,
	// and this runs with every letter that is typed.
	forms := map[int]map[string]bool{}
	for left := range w.at {
		part, _ := Position(left)
		if part < 0 {
			continue
		}
		if forms[part] == nil {
			forms[part] = boxesOf(page.Fields(s.Form(part, Wrong{})))
		}
		if !forms[part][left] {
			out = out.Without(left)
		}
	}
	return out
}
