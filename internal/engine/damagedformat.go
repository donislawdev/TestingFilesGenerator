package engine

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// A target whose damage changes the length of its files plans them through
// this: a format that takes the size the file will have ON DISK, asks the real
// generator for the size the damage needs, and answers in the size on disk.
//
// A wrapper rather than a second size carried beside the plan, and that is a
// measurement: on 2026-11-10 six places in the engine and the command line
// read the plan's byte count as the size of the file - the manifest, the
// length check after writing, the progress bar, the run's total, the free
// space check and --dry-run - and a seventh added later would have been the
// one nobody updated. Here every one of them reads the size on disk without a
// line of theirs changing, and so do drawing a size from a range and
// SmallestAccepted, because the refusals they jump along come back in that
// size too (docs/DAMAGE-ETAP-2-2026-11-09.md section 12.5).
//
// A chain that keeps the length is never wrapped, so zero-head plans, writes
// and refuses exactly as it did before lengths could change.

// SmallestDamaged is the smallest file on disk a target of this format with
// this damage is given, for a request shaped like r.
//
// For a caller that has to know before planning - a guard measuring each pair
// at its smallest, or a list announcing the number. Asked of the same format a
// run plans through, so the number cannot be one the run refuses - with the
// damage in the request, because the label names it and a run's does.
func SmallestDamaged(d format.Descriptor, chain damage.Chain, r format.Request) int64 {
	r.Damage = chain.Label()
	chain = chain.After(format.BlankStart(d, r.Properties))
	floor, _, err := chain.Floor()
	if err != nil {
		return d.SmallestAccepted(r)
	}
	if chain.ChangesLength() {
		d = damagedFormat(d, chain)
	}
	return max(floor, d.SmallestAccepted(r))
}

// DamageFloor is the smallest file the damage d is given with its settings at
// their defaults, the number tfg damage and the site print.
//
// For a damage any file takes, its own floor: the bytes it needs, whatever
// the format needs on top - the list says a format can need more. For one
// aimed at a place in some formats' structure, the smallest damaged file of
// those formats, with the label both surfaces write by default. Its own floor
// is nothing there, and printed as 0 B it would read as an empty file someone
// could break, when the smallest it can be given is a whole PDF.
func DamageFloor(d damage.Descriptor) int64 {
	formats := d.Formats()
	if len(formats) == 0 {
		return d.Floor(d.Defaults())
	}
	smallest := int64(-1)
	for _, id := range formats {
		f, err := format.Get(id)
		if err != nil {
			continue
		}
		n := SmallestDamaged(f, damage.Chain{{ID: d.ID}}, format.Request{Label: true})
		if smallest < 0 || n < smallest {
			smallest = n
		}
	}
	return max(smallest, 0)
}

// damagedFormat is d, planning through chain.
func damagedFormat(d format.Descriptor, chain damage.Chain) format.Descriptor {
	d.Generator = &damagedGenerator{inner: d.Generator, format: d.ID, chain: chain}
	return d
}

type damagedGenerator struct {
	inner  format.Generator
	format string
	chain  damage.Chain
}

// damagedMemo carries the real generator's plan from planning to writing.
type damagedMemo struct {
	plan format.Plan
}

func (g *damagedGenerator) Plan(r format.Request) (format.Plan, error) {
	return g.PlanContext(context.Background(), r)
}

// PlanContext is Plan, stoppable, so a container wrapped here still stops
// between the files inside it.
func (g *damagedGenerator) PlanContext(ctx context.Context, r format.Request) (format.Plan, error) {
	size := r.Bytes
	want, err := g.chain.Before(size)
	var small *damage.TooSmallError
	if errors.As(err, &small) {
		return format.Plan{}, g.belowTheDamage(ctx, r, small)
	}
	if err != nil {
		return format.Plan{}, err
	}
	p, inner, err := g.whole(ctx, r, want, size)
	if err != nil {
		return format.Plan{}, g.inSizeOnDisk(ctx, inner, size, err)
	}
	return format.Plan{
		Bytes:       size,
		Exact:       p.Exact,
		Properties:  p.Properties,
		Determinism: p.Determinism,
		Notes:       p.Notes,
		Memo:        damagedMemo{plan: p},
		Work:        p.Work,
		Holds:       p.Holds,
	}, nil
}

// whole plans the file the damage starts from, want bytes long, for a file of
// size bytes on disk, and answers the request it asked with.
//
// The label inside it states the file on disk, which is size - not the size
// the generator writes, nor one stretch moves it to. Where a damage cuts the
// tail, the request says where, so a format can lay its content out for the
// cut. A size stretch moves up keeps the same cut, and so a smaller share of
// the content, which is the "at least" missing promises.
func (g *damagedGenerator) whole(ctx context.Context, r format.Request, want, size int64) (format.Plan, format.Request, error) {
	r.Bytes, r.OnDisk = want, size
	if _, kept, ok := g.chain.Cut(size); ok {
		r.CutAt = kept
	}
	p, err := g.plan(ctx, r)
	if err != nil && g.chain.Stretches() {
		p, err = g.stretch(ctx, r, err)
	}
	return p, r, err
}

// plan asks the real generator, through the wrapper everything the engine asks
// of a generator goes through.
//
// The engine reaches this generator from under that wrapper already, so a
// crash in the real one never ended a run. What going through it again buys is
// the callers with no wrapper in hand - SmallestDamaged is asked by guards -
// and a rule with no exception to remember.
//
// One thing it changes, named rather than implied. A crash at a size this is
// only TRYING - the damage's floor, or the next size a refusal named - is read
// by the searches below as "not this size". The person is then told about the
// size they asked for, which was refused in words before anything crashed. A
// crash at the size they asked for is still reported as the crash it is.
func (g *damagedGenerator) plan(ctx context.Context, r format.Request) (format.Plan, error) {
	return planWithoutCrashing(ctx, format.Descriptor{ID: g.format, Generator: g.inner}, r)
}

// belowTheDamage is a size under the damage's own floor, refused in the shape a
// format refuses a size with, so that drawing a size from a range jumps past
// it instead of stopping. A fixed size of a chain that keeps the length never
// gets here: checkDamage refuses it first, in the damage's own words.
//
// The format may need more than the damage does - junk appended to a PNG
// needs the PNG under it as well - so the floor is asked in turn, and the
// larger answer is the one named.
func (g *damagedGenerator) belowTheDamage(ctx context.Context, r format.Request, small *damage.TooSmallError) error {
	size := r.Bytes
	r.Bytes = small.Floor
	_, deeper := g.PlanContext(ctx, r)
	var below *format.BelowMinimumError
	if errors.As(deeper, &below) && below.Minimum > small.Floor {
		below.Requested = size
		return below
	}
	return &format.BelowMinimumError{
		Format: g.format, Requested: size, Minimum: small.Floor,
		Reason: core.Says("engine.DamagedFloorWhy", "%s needs at least %s",
			core.A("Damage", small.Damage), core.A("Floor", core.ExactBytes(small.Floor))),
		Hint: g.askFor(small.Floor, true)}
}

// Write hands the real plan to the real generator. The damage itself is not
// applied here: the engine opens the chain around the writer it passes in, as
// it does for every damaged file.
func (g *damagedGenerator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	memo, ok := p.Memo.(damagedMemo)
	if !ok {
		return core.Defect(errors.New("a damaged file was written from a plan its damage did not make"))
	}
	return g.inner.Write(ctx, w, memo.plan)
}

// stretch moves a size the format cannot write exactly up to the first one it
// can, for a chain that cuts the file back to its size anyway.
//
// Only above the format's own floor. A size inside a band the format cannot
// reach - eleven byte counts above a PNG's picture, an odd count in UTF-16 -
// costs a few more bytes cut, which is what makes truncate's missing an "at
// least" (owner's call, 2026-11-10). A size under the floor would cost half
// the file and more, so it is refused instead, naming the smallest size that
// works.
func (g *damagedGenerator) stretch(ctx context.Context, r format.Request, first error) (format.Plan, error) {
	// Not from a floor either: finding the format's floor walks from nought
	// through it and makes every part (format.BelowMinimumError.AtLeast).
	var below *format.BelowMinimumError
	if !errors.As(first, &below) || below.Minimum <= r.Bytes || below.AtLeast {
		return format.Plan{}, first
	}
	want := r.Bytes
	floor, err := g.firstWritable(ctx, r, 0)
	if err != nil || want < floor {
		return format.Plan{}, first
	}
	r.Bytes, err = g.firstWritable(ctx, r, want)
	if err != nil {
		return format.Plan{}, first
	}
	return g.plan(ctx, r)
}

// firstWritable is the smallest size at or above from that the real generator
// takes, jumping along the sizes its refusals name, as drawSizes does.
//
// Not the function drawSizes jumps with, although the jump is the same one.
// That one stops at the top of a range, and there is no range here: what ends
// a format that keeps naming larger sizes is a count of rounds, sixty four for
// the reason SmallestAccepted gives.
func (g *damagedGenerator) firstWritable(ctx context.Context, r format.Request, from int64) (int64, error) {
	at := from
	for round := 0; round < 64; round++ {
		r.Bytes = at
		_, err := g.plan(ctx, r)
		if err == nil {
			return at, nil
		}
		var below *format.BelowMinimumError
		if !errors.As(err, &below) || below.Minimum <= at {
			return 0, err
		}
		at = below.Minimum
	}
	return 0, core.Defect(errors.New("a format kept naming larger sizes it could not write"))
}

// inSizeOnDisk is a refusal of the real generator, said in the size the
// person asked for rather than the one the damage needed.
//
// Without it a person asking for a 30 B png cut in half would read "png
// cannot be smaller than 74 B. Requested: 60 B" - a number they never wrote,
// and a way out that does not work.
//
// The size a format's refusal names is the next one worth trying, not always
// one it writes - measured 2026-11-10, wav refuses 0 B naming 96 and then 96
// naming 98 - so the way out is walked to a size it really writes first.
// Translated after one step, the refusal named a size that was refused in
// turn.
//
// A floor (format.BelowMinimumError.AtLeast) is not walked: walking from it
// makes every part the format said it could not afford to make, so it is said
// on disk as the smallest size whose damage needs that much, still a floor.
func (g *damagedGenerator) inSizeOnDisk(ctx context.Context, r format.Request, size int64, err error) error {
	var below *format.BelowMinimumError
	if errors.As(err, &below) && below.AtLeast {
		least := g.smallestReaching(below.Minimum)
		return &format.BelowMinimumError{
			Format: g.format, Requested: size, Minimum: least, AtLeast: true,
			Reason: g.startsFrom(below.Minimum),
			Hint:   core.Says("engine.DamagedSizeMoreThan", "Ask for more than %s.", core.A("Size", core.ExactBytes(least)))}
	}
	if errors.As(err, &below) {
		first, least := g.floorOnDisk(ctx, r, below.Minimum)
		return &format.BelowMinimumError{
			Format: g.format, Requested: size, Minimum: least,
			Reason: g.startsFrom(first),
			Hint:   g.askFor(least, true)}
	}
	var above *format.AboveMaximumError
	if errors.As(err, &above) {
		most := g.largestWithin(above.Maximum)
		return &format.AboveMaximumError{
			Format: g.format, Requested: size, Maximum: most,
			Reason: core.Says("engine.DamagedAboveWhy", "%s has to start from a %s file of at most %s",
				core.A("Damage", g.names()), core.A("Format", g.format), core.A("Maximum", core.ExactBytes(above.Maximum))),
			Hint: g.askFor(most, false)}
	}
	return err
}

// floorOnDisk is the smallest file the damage can start from and the smallest
// size on disk that reaches it, from the size a refusal of r named.
//
// Walked to a size the generator writes first, for the reason inSizeOnDisk
// gives. Then asked again at the size on disk it comes to, because the label
// of a damaged file states its size on disk: where that label is longer than
// the room a format keeps for one, the floor moves with the number of digits.
// A refusal of 428 B measured a label one byte shorter than the one the 1284 B
// it named carries, and 1284 B was refused in turn (docx with append-junk,
// measured 2026-11-12). A few rounds settle it, because the floor only grows
// with the digits and the digits stop changing.
func (g *damagedGenerator) floorOnDisk(ctx context.Context, r format.Request, named int64) (first, least int64) {
	first = named
	for round := 0; round < 4; round++ {
		if writable, err := g.firstWritable(ctx, r, first); err == nil {
			first = writable
		}
		least = g.smallestReaching(first)
		want, err := g.chain.Before(least)
		if err != nil {
			return first, least
		}
		_, inner, err := g.whole(ctx, r, want, least)
		var below *format.BelowMinimumError
		if err == nil || !errors.As(err, &below) || below.Minimum <= first {
			return first, least
		}
		r, first = inner, below.Minimum
	}
	return first, least
}

// smallestReaching is the smallest size on disk whose damage needs at least
// written bytes from the generator. What the damage needs grows with the size
// asked for, so this is found by halving.
func (g *damagedGenerator) smallestReaching(written int64) int64 {
	needs := func(size int64) bool {
		w, err := g.chain.Before(size)
		return err == nil && w >= written
	}
	lo, hi := int64(0), int64(1)
	for !needs(hi) && hi < lengthLimit {
		lo, hi = hi, hi*2
	}
	for hi-lo > 1 {
		mid := lo + (hi-lo)/2
		if needs(mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}

// largestWithin is the largest size on disk whose damage needs no more than
// written bytes from the generator.
func (g *damagedGenerator) largestWithin(written int64) int64 {
	return g.smallestReaching(written+1) - 1
}

// lengthLimit is where the search above stops - far past any size a run
// accepts, and far enough below the top of an int64 that doubling cannot wrap.
const lengthLimit = int64(1) << 60

// names is the chain as a person writes it on the command line.
//
// The format's own reason is NOT carried into the refusal. It speaks about the
// size it refused - "a 1x1 picture already encodes to that much" - and beside
// a size the person did not write, "that much" points at the wrong number.
func (g *damagedGenerator) names() string {
	names := make([]string, 0, len(g.chain))
	for _, s := range g.chain {
		names = append(names, s.String())
	}
	return strings.Join(names, ", ")
}

// startsFrom is why a damaged file has a floor: the file its damage starts
// from cannot be smaller than first.
func (g *damagedGenerator) startsFrom(first int64) core.Said {
	return core.Says("engine.DamagedBelowWhy", "%s has to start from a %s file of at least %s",
		core.A("Damage", g.names()), core.A("Format", g.format), core.A("Minimum", core.ExactBytes(first)))
}

// askFor is the way out, in the size on disk.
func (g *damagedGenerator) askFor(size int64, atLeast bool) core.Said {
	if atLeast {
		return core.Says("engine.DamagedSizeAtLeast", "Ask for %s or more.", core.A("Size", core.ExactBytes(size)))
	}
	return core.Says("engine.DamagedSizeAtMost", "Ask for %s or less.", core.A("Size", core.ExactBytes(size)))
}
