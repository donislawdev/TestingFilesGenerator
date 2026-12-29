package state

import (
	"math"
	"sort"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// What a form comes to, worked out from the targets it settles into and from
// nothing else - no disk, no planning.
//
// Planning is the wrong tool for a number that changes on every keystroke:
// planning a picture encodes it, and two thousand PNGs cost 16 to 23 seconds
// of it. The arithmetic here costs what adding a few numbers
// costs, so it can be redone every time a box changes. What it cannot know
// it says it cannot know, rather than guessing: a size drawn from a range is
// drawn when the run is planned, and a container sized by its contents is
// sized when it is built.
//
// A type that knows nothing about what draws it, on purpose - GUI rule 15 of
// CLAUDE.md. It can be asked without a window, and the guard that asks it
// does exactly that.

// Sum is what a set of targets adds up to.
type Sum struct {
	// Files is how many files the targets ask for, across every batch.
	Files int64
	// Least and Most bound the bytes the run will occupy. Equal when every
	// target states its sizes, apart when one draws them from a range.
	Least, Most int64
	// certainty says how far the two bounds can be trusted.
	certainty certainty
	// Formats is every format the targets name, each once, sorted: the order
	// targets were typed in is not something to show as if it meant anything.
	Formats []string
}

// certainty is how much a summary can say about its total.
type certainty int

const (
	// stated: every size is on the form, so the total is exact.
	stated certainty = iota
	// drawn: at least one target draws its sizes from a range, so the total
	// is between two numbers until the run is planned.
	drawn
	// smallest: at least one target asks for the smallest file its format
	// makes, which planning works out and nothing before it knows.
	smallest
	// fromContents: at least one container is sized by what it holds, which
	// nothing knows before it is built.
	fromContents
	// beyondCounting: the sizes add up to more than a number can hold. The
	// run will be refused for it (core.AddSizes) - the strip does not invent
	// a smaller number in the meantime.
	beyondCounting
)

// SumOf adds the targets up.
func SumOf(targets []engine.Target) Sum {
	s := Sum{certainty: stated}
	seen := map[string]bool{}
	for _, t := range targets {
		s.Files += int64(len(t.Sizes))
		if t.Format != "" && !seen[t.Format] {
			seen[t.Format] = true
			s.Formats = append(s.Formats, t.Format)
		}
		s.add(t)
	}
	sort.Strings(s.Formats)
	return s
}

// add folds one target's sizes into the bounds.
func (s *Sum) add(t engine.Target) {
	switch {
	case t.SizeFromContents:
		s.lower(fromContents)
	case t.Smallest:
		s.lower(smallest)
	case t.Range.Used:
		s.lower(drawn)
		n := int64(len(t.Sizes))
		s.Least = s.grow(s.Least, times(n, t.Range.Min))
		s.Most = s.grow(s.Most, times(n, t.Range.Max))
	default:
		for _, bytes := range t.Sizes {
			s.Least = s.grow(s.Least, bytes)
			s.Most = s.grow(s.Most, bytes)
		}
	}
}

// grow adds to a running total, and marks the summary when the sum has left
// the range a number can hold. The same arithmetic the engine refuses with,
// so the strip and the refusal agree about where counting stops.
func (s *Sum) grow(total, bytes int64) int64 {
	if bytes < 0 {
		s.lower(beyondCounting)
		return total
	}
	sum, err := core.AddSizes(total, bytes)
	if err != nil {
		s.lower(beyondCounting)
		return total
	}
	return sum
}

// times is n files of one size, or a number too large to hold, which grow
// then refuses. Written out because n*bytes wraps silently.
func times(n, bytes int64) int64 {
	if n <= 0 || bytes <= 0 {
		return 0
	}
	if bytes > math.MaxInt64/n {
		return -1
	}
	return n * bytes
}

// lower moves the certainty down, never up - a form with one range and one
// stated size is a form with a range.
func (s *Sum) lower(to certainty) {
	if to > s.certainty {
		s.certainty = to
	}
}

// Counted says that the total is a number, or lies between two.
func (s Sum) Counted() bool { return s.certainty == stated || s.certainty == drawn }

// exactly is the sum once every file has been planned, which leaves nothing to guess.
func (s Sum) exactly(rows []LookRow) Sum {
	if int64(len(rows)) != s.Files || s.certainty == stated {
		return s
	}
	s.Least, s.certainty = 0, stated
	for _, f := range rows {
		s.Least = s.grow(s.Least, f.Bytes)
	}
	s.Most = s.Least
	return s
}

// Total is the total as the strip says it.
//
// Empty when the total cannot be counted. Nothing is invented in its place:
// the run is refused for exactly this, and that refusal has the four parts a
// message here would not have room for.
func (s Sum) Total() string {
	if s.certainty == stated || s.certainty == drawn && s.Least == s.Most {
		return text.SizeAndBytes(text.HumanBytes(s.Least), core.ExactBytes(s.Least))
	}
	return s.Rounded()
}

// Rounded is the total without the exact bytes, for a place too narrow for both.
func (s Sum) Rounded() string {
	switch s.certainty {
	case fromContents:
		return text.SizeFromContents()
	case smallest:
		return text.SizeSmallest()
	case beyondCounting:
		return ""
	case drawn:
		if s.Least != s.Most {
			return text.SizeBetween(text.HumanBytes(s.Least), text.HumanBytes(s.Most))
		}
	case stated:
		// Every size is on the form, so the total below is the answer.
	}
	return text.HumanBytes(s.Least)
}
