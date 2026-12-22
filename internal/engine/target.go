package engine

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// Target is one group of files to produce.
type Target struct {
	ID     string
	Format string
	// Sizes is the exact size of every file in the group, one entry per file,
	// so the number of files is the length of this list.
	//
	// A single size repeated is the common case and Uniform builds it. The
	// list is the general form because files in one group do not have to be
	// the same size - a boundary set is three consecutive sizes under one id,
	// and a range will be a different size per file. Carrying a count and one
	// size would have needed a second way of saying it the moment the first of
	// those arrived.
	Sizes []int64
	// Contains is what a container holds. Only a format that declares itself a
	// container may have it, and asking it of any other is refused before
	// planning starts rather than ignored.
	Contains []format.Content
	// SizeFromContents says no size was named and the container works it out
	// from Contains. The entries in Sizes then only carry the count, and their
	// value is not read.
	SizeFromContents bool
	// Smallest says no size was named and each file is the smallest its
	// format makes at its settings (core.SizeSmallest). Sizes then only carry
	// the count, as for SizeFromContents, and the size comes from planning -
	// so a dry run still reports it to the byte (AR10).
	//
	// Apart from SizeFromContents rather than a second spelling of it, because
	// a container with an empty list of contents is a legal archive with
	// nothing in it, and the two must not read as one.
	Smallest bool
	// Range says the sizes are drawn rather than stated, and Sizes then arrives
	// carrying only the count.
	//
	// One field rather than three, because the type stood at the crowding band
	// and the answer to that is to move state out rather than raise a number.
	// They were one statement to begin with: a minimum without the flag beside
	// it says nothing, and neither does a maximum.
	//
	// The draw happens here rather than in the recipe package because this is
	// the first place that knows the seed the run will actually use - the
	// --seed flag overrides the recipe, and a size drawn before that would
	// belong to a different run than the manifest describes. It still happens
	// during planning, so AR10 holds and a dry run reports exact numbers.
	Range SizeRange
	// SizeMoved marks the files whose drawn size was not one the format can
	// write, so the nearest writable one was used instead. Empty for a target
	// that is not a range.
	//
	// Kept so the move can be REPORTED rather than done quietly. Silence is
	// banned, and a person who asked for a spread and got one size back should
	// not have to find that out by reading a manifest they had no reason to
	// open.
	SizeMoved []bool
	// BoundaryLimit is the limit a boundary set was built around, zero when
	// this target is not one. The three files name themselves from it.
	//
	// Reported by hand: three files called files_0001, files_0002 and
	// files_0003 do not say which is the limit and which is a byte either
	// side, and somebody dropping one into an upload form has no way to tell.
	BoundaryLimit int64
	NameTmpl      string
	Label         bool
	// Notes is what the manifest says about these files and nothing writes
	// into them. See Notes.
	Notes
	Properties map[string]string
	// Damage is what to break about these files, in the order to break it.
	//
	// Empty for every target that does not ask, and that emptiness is what
	// keeps D11 whole: a run with no damage goes down the same write path it
	// always did, byte for byte.
	Damage damage.Chain
}

// SizeRange is a size drawn per file rather than stated.
//
// Used is what says a range was asked for at all. Min and Max mean nothing
// without it, which is why they travel together.
type SizeRange struct {
	Used     bool
	Min, Max int64
}

// Uniform is n files of the same size, which is what most targets ask for. It
// is core's, under the name the engine's callers reach for.
func Uniform(n int, bytes int64) []int64 { return core.Uniform(n, bytes) }
