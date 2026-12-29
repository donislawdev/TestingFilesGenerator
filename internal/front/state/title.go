package state

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// aroundLimit is how many files a boundary set has: under the limit, on it and
// over it.
const aroundLimit = "3"

// countUnsaid is how many files a part has when its box is empty, as a recipe that
// says nothing of it means.
const countUnsaid = "1"

// Title is a part of the set in a few words: 10 x PDF.
func (s *Set) Title(at int) string {
	p := s.Parts[at]
	count := cmp.Or(strings.TrimSpace(p.Value(recipe.KeyCount)), countUnsaid)
	if p.Value(KeyWay) == WayLimit {
		count = aroundLimit
	}
	return words.Part(count, catalog.Of(p.Format).Upper())
}

// Note is how large its files are, under the title, and whether they are damaged:
// two parts of one format are often the same files, whole and broken.
func (s *Set) Note(at int) string {
	p := s.Parts[at]
	if p.Value(core.KeyDamage) != "" {
		return words.Damaged(sizesOf(p))
	}
	return sizesOf(p)
}

func sizesOf(p *Part) string {
	switch p.Value(KeyWay) {
	case WayRange:
		return words.FromTo(sizeSaid(p.Value(KeyLeast)), sizeSaid(p.Value(KeyMost)))
	case WayLimit:
		return words.AroundLimit(sizeSaid(p.Value(recipe.KeyBoundary)))
	case WaySmallest:
		return words.AsSmall
	}
	if size := p.Value(recipe.KeySize); size != "" {
		return words.Each(sizeSaid(size))
	}
	return words.FromContents
}

// sizeSaid is a size the way it was typed. A number alone is in bytes, and says
// so here, where the box that explains it is not beside it.
func sizeSaid(typed string) string {
	if n, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64); err == nil {
		return words.Grouped(n) + " B"
	}
	return typed
}
