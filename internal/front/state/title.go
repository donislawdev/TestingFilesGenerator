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

// countUnsaid is how many files a part starts with and has when its box is empty: as many
// as a recipe and the command line make when nobody says.
var countUnsaid = strconv.Itoa(recipe.DefaultCount)

// Title is a part of the set in a few words: 10 x PDF. One that has a name in a recipe is
// called that, because fifty parts of one text file each are all alike without it.
func (s *Set) Title(at int) string {
	p := s.Parts[at]
	if hasName(p) {
		return nameOf(p)
	}
	return filesOf(p)
}

// mostOfName is how much of the name of a part is on the screen. A recipe may give it one of
// any length, and the window draws every letter it is handed.
const mostOfName = 60

func nameOf(p *Part) string {
	if name := []rune(core.Shown(p.ID)); len(name) > mostOfName {
		return string(name[:mostOfName]) + "..."
	}
	return core.Shown(p.ID)
}

// hasName says that the id of a part is not the one it gets here, from its format.
func hasName(p *Part) bool {
	rest, ours := strings.CutPrefix(p.ID, p.Format)
	if ours && rest != "" {
		number, counted := strings.CutPrefix(rest, "-")
		n, err := strconv.Atoi(number)
		// Another spelling, such as pdf-007, is a name somebody gave.
		ours = counted && err == nil && n >= secondPart && strconv.Itoa(n) == number
	}
	return !ours
}

func filesOf(p *Part) string {
	count := countOf(p)
	if p.Value(KeyWay) == WayLimit {
		count = aroundLimit
	}
	return words.Part(count, catalog.Of(p.Format).Upper())
}

// countOf is how many files the box says, where an empty one is one file.
func countOf(p *Part) string {
	return cmp.Or(strings.TrimSpace(p.Value(recipe.KeyCount)), countUnsaid)
}

// Note is how large its files are, under the title, and whether they are damaged:
// two parts of one format are often the same files, whole and broken.
func (s *Set) Note(at int) string {
	p := s.Parts[at]
	says := sizesOf(p)
	if hasName(p) {
		says = words.NamedPart(filesOf(p), says)
	}
	if p.Value(core.KeyDamage) != "" {
		return words.Damaged(says)
	}
	return says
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
	size := p.Value(recipe.KeySize)
	switch {
	case size == "":
		return words.FromContents
	case countOf(p) == countUnsaid:
		return sizeSaid(size)
	}
	return words.Each(sizeSaid(size))
}

// sizeSaid is a size the way its box writes it. A number alone is in bytes, and says
// so here, where the box that explains it is not beside it.
func sizeSaid(typed string) string {
	if n, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64); err == nil {
		return words.Grouped(n) + " B"
	}
	return Written(typed)
}
