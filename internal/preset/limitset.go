package preset

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The set a declared limit produces: the limit itself, and one file either
// side of it for every distance asked for.
//
// It lives on its own because two presets lay it out. size-boundaries is a
// microscope on this one axis and reaches as far either side as it is told.
// upload-validation is a survey across many axes, of which size is one, and
// takes a single step either side plus one file well past the limit - the
// verdict of PRESET-FEASIBILITY-2026-09-08.md section 5, where the alternative
// was two presets doing literally the same thing.
//
// The sentence "under the limit is accepted, over it is refused for size_limit"
// then exists once. Writing it twice is what the same document calls an
// invitation for the two to drift, and the drift would be invisible: both sets
// would still run, still verify, and disagree about what a limit means.
//
// D11 gate on the extraction, measured 2026-09-22: eject size-boundaries at its
// defaults gives 1298 B and the same sha256 recorded on 2026-09-08, because the
// bytes of an ejected recipe reach other people's manifests as a recipe_hash.

// offset is one step either side of the limit, with the text it was written as
// so the files can name themselves after it.
type offset struct {
	text  string
	bytes int64
}

// step is one file of the set: how big, what it is called, and what a
// reasonably built system should do with it.
type step struct {
	id     string
	size   int64
	accept bool
}

// expectation is what a reasonably built system does with a file at this
// step: takes it at and under the limit, and turns it away over it for
// size_limit. An accepted file states no reason. Every set laid out around a
// limit asks this, so the sentence exists once.
func (one step) expectation() (expected, reason string) {
	if one.accept {
		return "accept", ""
	}
	return "reject", "size_limit"
}

// limitSet is a declared limit and everything needed to lay files out around it.
type limitSet struct {
	// preset and setting name what a refusal is about: which preset could not
	// build the set, and which of its parameters a window should mark.
	preset, setting string
	// group is what the files call themselves collectively in the manifest, so
	// a test can assert on the whole class at once.
	group string
	desc  format.Descriptor
	limit int64
	// limitText is the limit as it was typed. It leads every file name, so two
	// sets built around different limits cannot be told apart only by opening
	// the files - reported from use on 2026-08-11, where a directory holding
	// two runs was a directory of guesses.
	limitText string
	spread    []offset
}

// steps lays the set out, largest distance below the limit first, then the
// limit, then upward. The order is the order somebody reads a table in.
func (s limitSet) steps() []step {
	out := make([]step, 0, 2*len(s.spread)+1)
	for i := len(s.spread) - 1; i >= 0; i-- {
		out = append(out, step{
			id: "under_" + s.spread[i].text, size: s.limit - s.spread[i].bytes, accept: true,
		})
	}
	out = append(out, step{id: "at_limit", size: s.limit, accept: true})
	for _, o := range s.spread {
		out = append(out, step{id: "over_" + o.text, size: s.limit + o.bytes, accept: false})
	}
	return out
}

// reachable refuses the whole set when any one file of it is out of reach.
//
// PR7, and the untouchable rule about silence. A set missing three of its seven
// files still looks like a set, and the three that are missing are the ones the
// run was about - the ones nearest the limit.
func (s limitSet) reachable(set []step) error {
	// The top of the range before the bottom of it, because the wrap happens
	// on the way up and the refusal that followed was about the way down.
	//
	// Measured on 2026-08-26: "--preset size-boundaries --limit
	// 9223372036854775807b" said "over_1b would be -9223372036854775808 B, and
	// a file cannot be smaller than nothing. Raise the limit above 1051991 B" -
	// an answer about the bottom of the range to a question about the top,
	// with advice pointing the wrong way. The check then went into that preset
	// alone, and upload-validation, which lays out the same set, still gave
	// that answer on 2026-10-27 (docs/STABILITY-REVIEW-2026-10-26.md, R13).
	// Here it is asked of every set, as the refusal --boundary gives to
	// errors.Is, in words of its own: a spread wider than a byte leaves numbers
	// above the limit and still no room for the farthest step, and "there is no
	// number above this one" would be false. The farthest step decides, so the
	// limit the hint names fits the whole set.
	var far offset
	for _, o := range s.spread {
		if o.bytes > far.bytes {
			far = o
		}
	}
	if s.limit > math.MaxInt64-far.bytes {
		return &ImpossibleError{
			Preset: s.preset, Setting: s.setting,
			Detail: core.Says("preset.StepPastTheLargest", "%s would be %d B over the limit of %d B, more than the largest size there is, %d B",
				core.A("Step", "over_"+far.text), core.A("Over", far.bytes), core.A("Limit", s.limit), core.A("Largest", int64(math.MaxInt64))),
			Hint:  core.Says("preset.UseASettingOfAtMost", "Use a {setting} of %d B or less.", core.A("Most", math.MaxInt64-far.bytes)),
			Cause: core.ErrBoundaryTooLarge,
		}
	}
	floor := format.SmallestRemembered(s.desc, format.Request{Seed: 1, Label: true})
	for _, one := range set {
		if one.size >= floor {
			continue
		}
		what := core.Says("preset.StepBelowFloor", "%s would be %d B and the smallest %s this build makes is %d B",
			core.A("Step", one.id), core.A("Size", one.size), core.A("Format", strings.ToUpper(s.desc.ID)), core.A("Floor", floor))
		if one.size <= 0 {
			what = core.Says("preset.StepBelowZero", "%s would be %d B, and a file cannot be smaller than nothing", core.A("Step", one.id), core.A("Size", one.size))
		}
		return &ImpossibleError{
			Preset: s.preset,
			// The limit rather than the spread, although the sentence offers
			// both ways out. The limit is the one number the set is measured
			// from, so it is where somebody types first - and a message can
			// only stand beside one box.
			Setting: s.setting,
			Detail:  what,
			Hint:    core.Says("preset.RaiseTheSettingAboveBNarrow", "Raise the {setting} above %d B, narrow the spread, or choose a format with a smaller minimum. The {setting} asked for was %d B.", core.A("Floor", floor+deepest(set, s.limit)), core.A("Limit", s.limit)),
		}
	}
	return nil
}

// deepest is how far below the limit the set reaches, so the hint can name a
// limit that would work rather than only the one that did not.
func deepest(set []step, limit int64) int64 {
	var found int64
	for _, one := range set {
		if d := limit - one.size; d > found {
			found = d
		}
	}
	return found
}

// drafts is the set as targets, ready for the composer.
//
// This used to print the document itself, line by line, with a comment saying
// that was safe because every value was one the package built itself. The
// comment was wrong until 2026-08-05: the id carries the caller's own text, so
// "1\rB" reached the document raw and broke it, because the size parser trims
// the ends and that carriage return sat in the middle. Found by fuzzing rather
// than by reading.
//
// parseSpread refuses that character now, and this no longer writes YAML at
// all - plan.source hands the values to the marshaller, which does the quoting
// and owns the shape of the document. Two defences rather than one, and the
// second one cannot be forgotten by the next preset.
func (s limitSet) drafts(set []step) []recipe.TargetDraft {
	out := make([]recipe.TargetDraft, 0, len(set))
	for _, one := range set {
		draft := recipe.TargetDraft{
			ID:     one.id,
			Format: s.desc.ID,
			Count:  "1",
			Size:   strconv.FormatInt(one.size, 10),
			// The id stays as it was. It derives the seed, so putting the limit
			// in it would move the bytes of every file in this set for a change
			// that is about telling two directories apart.
			Name:    s.limitText + "_" + one.id + s.desc.Extension,
			Group:   s.group,
			Purpose: s.purpose(one),
		}
		draft.Expected, draft.ExpectedReason = one.expectation()
		out = append(out, draft)
	}
	return out
}

// purpose is what the instructions say about one file of the set.
func (s limitSet) purpose(one step) string {
	name := s.desc.Name
	switch {
	case one.size == s.limit:
		return fmt.Sprintf("A %s file of exactly %s, the limit itself. Your system should take it. "+
			"A refusal here usually means the comparison is off by one, or your system counts a kilobyte as 1000 bytes where this set counts 1024.", name, s.limitText)
	case one.accept:
		return fmt.Sprintf("A %s file %s under the limit of %s. Your system should take it - "+
			"a refusal means the limit is enforced lower than it is declared.", name, core.ExactBytes(s.limit-one.size), s.limitText)
	default:
		return fmt.Sprintf("A %s file %s over the limit of %s. Your system should turn it away - "+
			"taking it means the limit is not enforced, or enforced only in the browser.", name, core.ExactBytes(one.size-s.limit), s.limitText)
	}
}
