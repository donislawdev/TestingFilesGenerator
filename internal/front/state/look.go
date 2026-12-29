package state

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// How much a look plans. A screen shows the first files of each part, and the
// least of them is two so that numbered names can be seen counting.
const (
	lookRows    = 60
	lookPerPart = 12
	lookLeast   = 2
	// lookWhole is the longest part whose smallest size is worked out for every
	// file while somebody types, and lookPatience how long that may take: a
	// thousand pictures are drawn for it. Past either, the size offered is the one
	// the first files need, and the run has the last word.
	lookWhole    = 10_000
	lookPatience = time.Second
)

// Look is the first files a set would make, as a list beside the form shows
// them.
type Look struct {
	// Of is the set these files are of. Whoever shows them reads both from here:
	// by then the set on the screen may be another one, with fewer parts or with
	// none the engine takes.
	Of   Settled
	Rows []LookRow
	Sum  Sum
	// Number is what the names carry because the folder already holds some of
	// them, or one when they are written as asked.
	Number int
	// Last is the newest run the folder holds, or one without a number when it
	// holds none.
	Last engine.LastRun
	// seen is the folder that run was found in.
	seen engine.Seen
}

// LookRow is one file that would be made.
type LookRow struct {
	// Part is the place of its part in the set, counted from nought.
	Part  int
	Name  string
	Bytes int64
	// Outcome and Reason are what a system should do with it, as the manifest
	// will say.
	Outcome, Reason string
}

// PartOf is the part of the set a row is a file of.
func (l Look) PartOf(row int) engine.Target { return l.Of.Targets[l.Rows[row].Part] }

// Outcomes is how many files of the whole set have each outcome. The files of a part
// the look does not hold are like the last one it does.
func (l Look) Outcomes() map[string]int64 {
	out := map[string]int64{}
	shown := int64(0)
	for i, f := range l.Rows {
		shown++
		out[f.Outcome]++
		if i+1 == len(l.Rows) || l.Rows[i+1].Part != f.Part {
			out[f.Outcome] += int64(len(l.PartOf(i).Sizes)) - shown
			shown = 0
		}
	}
	return out
}

// Look plans the first files of each part. It writes nothing and touches no
// setting of the screen, so it can run beside it, and it stops when ctx does.
//
// The first files alone, because planning a picture draws it, and a thousand of
// them take seconds somebody typing would wait for. Each file follows from the
// seed and its own number, so the first of twelve is the first of a thousand.
func (s Settled) Look(ctx context.Context) (Look, error) { return s.LookAfter(ctx, Look{}) }

// LookAfter is Look for a screen that has one already, of the same set before a change
// of it. What that one knows of the folder is not asked again.
func (s Settled) LookAfter(ctx context.Context, before Look) (Look, error) {
	out := Look{Of: s, Sum: SumOf(s.Targets), seen: before.seen}
	planned, err := engine.PlanContext(ctx, s.shortened(nil), s.Options)
	if refused := belowTheLeast(err); len(refused) > 0 {
		// The size offered in its place has to suit every file of the part.
		err = s.leastOfAll(ctx, refused, err)
	}
	if err != nil {
		return out, err
	}
	out.seen = engine.LookAgain(ctx, s.Options, before.seen)
	out.Last = out.seen.Last
	if out.Number, err = engine.NumberAhead(ctx, planned, s.Targets, s.Options, out.Last); err != nil {
		return out, err
	}
	place := make(map[string]int, len(s.Targets))
	for i, t := range s.Targets {
		place[t.ID] = i
	}
	for _, f := range planned {
		expected := f.Expected()
		out.Rows = append(out.Rows, LookRow{
			Part: place[f.Target.ID], Name: f.Name, Bytes: f.Plan.Bytes, Outcome: expected.Outcome, Reason: expected.Reason,
		})
	}
	out.Sum = out.Sum.exactly(out.Rows)
	return out, nil
}

// leastOfAll is the refusal of the whole parts at these places, or the one there
// was when working it out takes too long.
func (s Settled) leastOfAll(ctx context.Context, refused []int, was error) error {
	soon, cancel := context.WithTimeout(ctx, lookPatience)
	defer cancel()
	_, err := engine.PlanContext(soon, s.shortened(refused), s.Options)
	if soon.Err() != nil && ctx.Err() == nil {
		return was
	}
	return err
}

// Copies is the targets for one plan. Planning settles a target in place, and
// what was settled here may be planned again.
func (s Settled) Copies() []engine.Target {
	out := slices.Clone(s.Targets)
	for i := range out {
		out[i].Sizes = slices.Clone(out[i].Sizes)
	}
	return out
}

// shortened is the targets with as many files as a look shows, and all of them
// for the parts at the places named.
func (s Settled) shortened(whole []int) []engine.Target {
	most := max(lookLeast, min(lookPerPart, lookRows/max(len(s.Targets), 1)))
	out := slices.Clone(s.Targets)
	for i := range out {
		n := len(out[i].Sizes)
		// The three files around a limit are one answer and are never cut.
		if out[i].BoundaryLimit == 0 && (n > lookWhole || !slices.Contains(whole, i)) {
			n = min(n, most)
		}
		out[i].Sizes = slices.Clone(out[i].Sizes[:n])
	}
	return out
}

// placeOf is the place in the set of the part a refusal is about, or -1.
func placeOf(err error) int {
	setting := core.SettingOf(err)
	if setting == "" {
		return -1
	}
	at, _ := Position(setting)
	return at
}

// belowTheLeast is the places of the parts refused for a size smaller than their
// format makes.
func belowTheLeast(err error) []int {
	var out []int
	for _, one := range Spread(err) {
		var below *format.BelowMinimumError
		if at := placeOf(one); at >= 0 && errors.As(one, &below) {
			out = append(out, at)
		}
	}
	return out
}
