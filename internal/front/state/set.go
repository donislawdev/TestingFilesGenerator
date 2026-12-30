// Package state is what a person has on the screen and what it comes to.
//
// A set is parts, and a part is values, each kept under the address a refusal
// names it by. Nothing here draws, waits for a worker or writes a file, and all
// of it belongs to the one thread its surface has, so nothing is locked.
package state

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The settings a screen has and a recipe has not. How the size is given is
// which of three keys a recipe holds, a range is two boxes and one key, and what
// to do about an earlier run in the folder is two flags of the command line. That
// one deletes files, so no recipe can say it for somebody.
const (
	KeyWay     = "size-way"
	KeyLeast   = recipe.KeySizeRange
	KeyMost    = recipe.KeySizeRange + "-to"
	KeyEarlier = "earlier-run"
)

// What becomes of a run that is in the folder already: both are kept, the new one
// takes the place of the last, or nothing is made.
const (
	EarlierKeep    = "keep"
	EarlierReplace = "replace"
	EarlierStop    = "stop"
)

// The ways a size can be given.
const (
	WayExact    = "exact"
	WayRange    = "range"
	WayLimit    = "limit"
	WaySmallest = "smallest"
)

// What a part starts from. Every format makes a file of this size, and a guard
// asks each of them.
const (
	startingSize  = "1 MB"
	startingLeast = "100 KB"
	startingLimit = "10 MB"
	rowFormat     = "txt"
	rowCount      = "3"
	rowSize       = "10 KB"
)

// Set is what somebody is putting together: files of one or more formats, and
// the settings that hold for all of them.
type Set struct {
	Parts []*Part
	whole
	// Base is the ready-made set this one is built on, or nothing. Its files come before
	// those of the parts.
	Base *Readymade
	// Number is what the names of the files get because the folder already holds
	// some of them. Whoever looked says it, for the example beside the box of names.
	Number int
	// every is the form that changes all the parts at once, since it was opened.
	every *Every
}

// values is what somebody put into the boxes, by address.
type values map[string]string

// drop forgets every value whose address starts with one of these.
func (v values) drop(under ...string) {
	for key := range v {
		if slices.ContainsFunc(under, func(prefix string) bool { return strings.HasPrefix(key, prefix) }) {
			delete(v, key)
		}
	}
}

// Part is files of one format. Its ID stays the same for as long as the part is
// in the set, because the content of the files and their names follow from it.
type Part struct {
	ID, Format string
	// values holds what somebody changed, by the address after the part. A key
	// that is not there holds what the part starts from.
	values values
	// rows is how many entries the list of files inside an archive has.
	rows int
}

// NewSet is an empty set whose files go to folder.
func NewSet(folder string) *Set {
	return &Set{whole: wholeInto(folder)}
}

// Add puts files of a format into the set and says where they stand.
func (s *Set) Add(id string) int {
	s.Parts = append(s.Parts, &Part{ID: s.freeID(id), Format: id, values: values{}})
	return len(s.Parts) - 1
}

// Copy puts a part into the set once more, right after itself.
func (s *Set) Copy(at int) int {
	from := s.Parts[at]
	held := maps.Clone(from.values)
	// A name somebody wrote would be taken by the part it was copied from.
	delete(held, recipe.KeyName)
	delete(held, keyAsWritten)
	s.Insert(at+1, &Part{ID: s.freeID(from.Format), Format: from.Format, values: held, rows: from.rows})
	return at + 1
}

// Remove takes a part out and hands it back, so Insert can undo it.
func (s *Set) Remove(at int) *Part {
	gone := s.Parts[at]
	s.Parts = slices.Delete(s.Parts, at, at+1)
	return gone
}

// Insert puts a part at a place of the set. One that was taken out may find its
// id with another part by now, and two parts of one id cannot be made.
func (s *Set) Insert(at int, p *Part) {
	if slices.ContainsFunc(s.Parts, func(one *Part) bool { return one.ID == p.ID }) {
		p.ID = s.freeID(p.Format)
	}
	s.Parts = slices.Insert(s.Parts, min(at, len(s.Parts)), p)
}

// secondPart is the number that the second part of a format has in its id. The first has none.
const secondPart = 2

// freeID is the first of pdf, pdf-2, pdf-3 that no part has.
func (s *Set) freeID(id string) string {
	taken := make(map[string]bool, len(s.Parts))
	for _, p := range s.Parts {
		taken[p.ID] = true
	}
	if !taken[id] {
		return id
	}
	for n := secondPart; ; n++ {
		if next := id + "-" + strconv.Itoa(n); !taken[next] {
			return next
		}
	}
}

// Value is what the setting at an address holds.
func (s *Set) Value(at string) string {
	part, key := s.split(at)
	if part != nil {
		return part.Value(key)
	}
	if s.Base != nil && InBase(at) {
		return s.Base.Value(at)
	}
	return s.value(key)
}

// Put gives the setting at an address a value. An address of nothing is left
// alone, since the part it names may have just been taken out.
func (s *Set) Put(at, value string) {
	part, key := s.split(at)
	switch {
	case part != nil:
		part.put(key, value)
	case strings.HasPrefix(at, everyPrefix):
		if s.every != nil {
			s.every.put(at, value)
		}
	case InBase(at):
		if s.Base != nil {
			s.Base.Put(at, value)
		}
	case !core.AddressNamesATarget(at):
		s.put(key, value)
	}
}

// split is the part an address names and the rest of the address, or no part
// and the address as it is.
func (s *Set) split(at string) (*Part, string) {
	index, key := Position(at)
	if index < 0 || index >= len(s.Parts) {
		return nil, at
	}
	return s.Parts[index], key
}

// Position is the place in the set an address names, counted from nought, and
// the setting it names there. The place is -1 for an address of the whole set.
func Position(at string) (int, string) {
	rest, named := strings.CutPrefix(at, core.KeyTargets+"[")
	if !named {
		return -1, at
	}
	number, key, _ := strings.Cut(rest, "]")
	n, err := strconv.Atoi(number)
	if err != nil {
		return -1, at
	}
	return n - 1, strings.TrimPrefix(key, ".")
}

// Value is what a setting of the part holds: what somebody put there, or what
// the part starts from.
func (p *Part) Value(key string) string {
	if v, stated := p.values[key]; stated {
		return v
	}
	if name, own := strings.CutPrefix(key, core.KeyProperties+"."); own {
		return defaultOf(p.descriptor().Properties, name)
	}
	if name, own := strings.CutPrefix(key, damagePrefix); own {
		if d, err := damage.Get(p.values[core.KeyDamage]); err == nil {
			return defaultOf(d.Parameters, name)
		}
		return ""
	}
	return p.starting(key)
}

// damagePrefix stands before the settings of the damage a part has. The screen
// offers one damage, so it is always the first of the list.
var damagePrefix = core.DamageAddress(1, "")

// starting is what a setting of the part itself holds before anybody changes it.
func (p *Part) starting(key string) string {
	switch key {
	case KeyWay:
		return WayExact
	case recipe.KeySize, KeyMost:
		return startingSize
	case recipe.KeyCount:
		return countUnsaid
	case KeyLeast:
		return startingLeast
	case recipe.KeyBoundary:
		return startingLimit
	case recipe.KeyExpected:
		if p.plainlyCorrect() {
			return manifest.OutcomeAccept
		}
	}
	return ""
}

// judged says that the engine gives the answer for these files. It knows what a
// damage breaks, and of the three files around a limit one is meant to be refused.
func (p *Part) judged() bool {
	return p.values[core.KeyDamage] != "" || p.Value(KeyWay) == WayLimit
}

// plainlyCorrect says that a system should take these files unless somebody says
// otherwise. A name of another format, a name to send them under and a setting that
// is there to cause trouble all leave the answer to that system.
func (p *Part) plainlyCorrect() bool {
	name := p.nameTemplate()
	return !p.judged() && (name == "" || catalog.EndsLike(p.Format, name)) &&
		strings.TrimSpace(p.values[recipe.KeySendAs]) == "" && !catalog.Doubtful(p.Format, p.properties())
}

func (p *Part) put(key, value string) {
	if key == core.KeyDamage && value != p.values[key] {
		// The settings of the damage before this one mean nothing to it, and an
		// expectation somebody chose for whole files may not hold for broken ones.
		p.values.drop(damagePrefix, recipe.KeyExpected)
	}
	switch {
	case key == recipe.KeyName:
		delete(p.values, keyAsWritten)
	case key == recipe.KeyExpected && value == manifest.OutcomeAccept:
		// The reason was for another answer.
		delete(p.values, recipe.KeyExpectedReason)
	}
	if value == core.SizeSmallest && slices.Contains([]string{recipe.KeySize, KeyLeast, KeyMost}, key) && engine.SmallestAnswered(p.descriptor(), p.properties()) {
		// Said in the box of a size, by a press under it or by hand, it is one of
		// the ways to give a size, and those have a control of their own.
		key, value = KeyWay, WaySmallest
	}
	p.values[key] = value
}

func (p *Part) descriptor() format.Descriptor {
	d, err := format.Get(p.Format)
	if err != nil {
		return format.Descriptor{ID: p.Format}
	}
	return d
}

func defaultOf(declared []format.Property, name string) string {
	at := slices.IndexFunc(declared, func(q format.Property) bool { return q.Name == name })
	if at < 0 {
		return ""
	}
	return Written(declared[at].Default)
}

// Change makes the files of a part files of another format. The size, the number
// and the notes stay, and so does every setting the new format has as well. What
// had to go is named, in the words of the screen.
func (s *Set) Change(at int, id string) (gone []string) {
	p := s.Parts[at]
	old := p.descriptor()
	p.Format, p.ID = id, ""
	p.ID = s.freeID(id)
	return p.fitted(old)
}

// ---- the files inside an archive

// ContainsAt is the address of the list of files inside the part at a place.
func ContainsAt(at int) string { return core.TargetAddress(at+1, core.KeyContains) }

// AddInside adds a row to the list of files inside an archive.
func (s *Set) AddInside(at string) {
	if p, key := s.split(at); p != nil && key == core.KeyContains {
		p.rows++
		p.values[insideKey(p.rows, recipe.KeyFormat)] = rowFormat
		p.values[insideKey(p.rows, recipe.KeyCount)] = rowCount
		p.values[insideKey(p.rows, recipe.KeySize)] = rowSize
	}
}

// DropInside takes the row at an address out, and those below it move up.
func (s *Set) DropInside(at string) {
	p, key := s.split(at)
	if p == nil {
		return
	}
	number, inside := strings.CutPrefix(key, core.KeyContains+"[")
	row, err := strconv.Atoi(strings.TrimSuffix(number, "]"))
	if !inside || err != nil || row < 1 || row > p.rows {
		return
	}
	for ; row < p.rows; row++ {
		for _, k := range insideKeys {
			p.values[insideKey(row, k)] = p.values[insideKey(row+1, k)]
		}
	}
	for _, k := range insideKeys {
		delete(p.values, insideKey(p.rows, k))
	}
	p.rows--
}

// insideKeys are the boxes of one row, in the order they stand.
var insideKeys = []string{recipe.KeyCount, recipe.KeyFormat, recipe.KeySize}

// insideKey is one box of a row, by the address after the part.
func insideKey(row int, key string) string {
	return strings.TrimPrefix(core.ContentAddress(1, row, key), core.TargetPrefix(1)+".")
}

// plainSize is a size as the register holds it: 8kb.
var plainSize = regexp.MustCompile("^([0-9]+)([kmg]?[bB])$")

// Written is a default of the register as a screen writes it: 8 KB.
func Written(value string) string {
	if m := plainSize.FindStringSubmatch(value); m != nil {
		return m[1] + " " + strings.ToUpper(m[2])
	}
	return value
}
