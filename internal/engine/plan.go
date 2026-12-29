package engine

import (
	"context"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// PlannedFile is one file worked out before anything is written.
//
// Properties inside Plan is the map the target was given, not a copy of it, and
// it reaches the manifest by the same reference. Nothing copies it because no
// generator keeps that map or touches it while writing - they read it in Plan
// and answer with sizes. A copy would defend against a generator that does not
// exist, and this tree has removed several defences of that shape. A generator
// that ever does keep it has to copy at that end, where the guard for it can
// be written.
type PlannedFile struct {
	ID     string
	Target *Target
	Index  int
	Name   string
	Seed   uint64
	Desc   format.Descriptor
	Plan   format.Plan
}

// Damaged says whether this file is broken on purpose.
func (f PlannedFile) Damaged() bool {
	return f.Target != nil && len(f.Target.Damage) > 0
}

// settleTarget checks everything that has to be true about one target before
// any of its files are planned, and settles the sizes of a range.
//
// Split out of Plan when that function crossed the shape ceiling. The line is
// what a part does rather than how long it is: this answers "is this target
// askable at all", and the loop it was taken out of answers "what files does it
// come to". seen carries across targets because a duplicate id is a fact about
// the run rather than about one entry, and run is what the memory setting lets
// the run hold, which the draw of a range is kept inside (planstretch.go).
func settleTarget(ctx context.Context, t *Target, opt Options, seen map[string]bool, run int64) (format.Descriptor, error) {
	if err := MissingID(t.ID); err != nil {
		return format.Descriptor{}, err
	}
	if seen[t.ID] {
		return format.Descriptor{}, &RecipeError{Setting: SettingID,
			Detail:  core.Says("engine.IDTwice", "target id %q is used twice", core.A("ID", t.ID)),
			Because: core.Says("engine.IDTwiceWhy", "ids identify targets, so a duplicate is an error rather than a silent overwrite")}
	}
	seen[t.ID] = true

	if len(t.Sizes) == 0 {
		return format.Descriptor{}, &RecipeError{Setting: SettingCount,
			Detail: core.Says("engine.NoFiles", "target %q asks for 0 files", core.A("Target", t.ID)),
			Remedy: core.Says("engine.NoFilesFix", "Ask for at least one")}
	}

	desc, err := format.Get(t.Format)
	if err != nil {
		return format.Descriptor{}, err
	}

	if err := desc.CheckProperties(t.Properties); err != nil {
		return format.Descriptor{}, err
	}

	if err := checkSendAs(t); err != nil {
		return format.Descriptor{}, err
	}

	// A format that holds nothing cannot be asked what it holds. Silently
	// ignoring contains would give an archive with none of the files somebody
	// listed, reported as a success - the file looks right and the test suite
	// believes it.
	if len(t.Contains) > 0 && desc.Container == nil {
		return format.Descriptor{}, &format.NotAContainerError{Format: t.Format, Containers: format.Containers()}
	}
	if err := checkSmallest(t, desc); err != nil {
		return format.Descriptor{}, err
	}

	desc, err = prepareDamage(t, desc)
	if err != nil {
		return format.Descriptor{}, err
	}

	// A size below the minimum is refused by the generator itself, on the first
	// size that cannot be delivered, and planning writes nothing - so every size
	// of a boundary set is judged before any file exists.
	//
	// There used to be a loop here checking the same thing against the declared
	// minimum first. Mutation showed no test could tell whether it ran, because
	// every generator already refuses and a guard walks sizes below the minimum
	// for every registered format. It was removed rather than kept as defence
	// nobody can verify.
	if t.Range.Used {
		if err := drawSizes(ctx, t, desc, core.TargetSeed(opt.Seed, t.ID), run); err != nil {
			return format.Descriptor{}, err
		}
	}

	// After the draw, because a range arrives here carrying only a count and a
	// damage floor has to be judged against the sizes that will really be
	// written.
	if err := checkDamage(t, desc); err != nil {
		return format.Descriptor{}, err
	}
	return desc, nil
}

// Plan works out every file of every target without touching the disk.
//
// Everything is planned before anything is written. A size a format cannot
// deliver is refused here, which is what makes the promise of "zero files on
// disk" true rather than nearly true.
//
// It changes the targets it was given, which the signature does not show. A
// range target arrives carrying only a count and leaves carrying a size per
// file, because the draw needs the seed the run will actually use and this is
// the first place that knows it. Every planned file also keeps a pointer into
// the caller's slice rather than a copy of the target.
//
// Both of those are depended on rather than merely tolerated, so a later
// tidying that copies the slice has to change the caller in the same breath:
// echoBoundaries finds the files of a boundary set by comparing that pointer
// against the address of its own target, and a copy would leave it matching
// nothing and printing a heading with no files under it. The guard on that
// output asks only about the heading, deliberately, so the suite would stay
// green while the three lines that name the limit disappeared.
//
// This is the version without a context, for callers that have none. It is
// the one the guards use and the one a caller reaches for first, and it cannot
// disagree with PlanContext because it is PlanContext.
//
// Two names for one thing rather than one name with a context argument,
// because the argument would have to be threaded through thirty four call
// sites to say "no context" thirty of those times. The standard library takes
// the same shape wherever it grew a context late - exec.Command beside
// exec.CommandContext, sql.Query beside QueryContext.
func Plan(targets []Target, opt Options) ([]PlannedFile, error) {
	return PlanContext(context.Background(), targets, opt)
}

// PlanContext is Plan, stoppable.
//
// Planning was assumed to be fast, and the comment in the window that said so
// carried a measurement: "15.7 ms for ten thousand files". That number was
// taken on txt. Measured on 2026-08-26 across formats, two thousand files by
// --dry-run: txt 380-416 ms, pdf 474-581 ms, docx 835-1052 ms, gif about 5.3 s,
// jpg 9.9-14.6 s and png 16.5-22.8 s - because png, jpg and gif ENCODE the
// picture while planning, and walk a ladder of sizes doing it when no size is
// given. Ten thousand PNGs is a minute and a half before a byte is written.
//
// So planning is work somebody may want to stop, which is the whole reason
// this exists.
func PlanContext(ctx context.Context, targets []Target, opt Options) ([]PlannedFile, error) {
	seen := map[string]bool{}
	pl := &planning{names: map[string]nameOwner{}, said: func(int) { /* nobody asked to hear of it */ }}
	if opt.OnPlanned != nil {
		total := int(filesIn(targets))
		pl.said = func(done int) { opt.OnPlanned(done, total) }
	}

	// The running total of the whole run, kept here rather than worked out
	// afterwards. Both of these used to be settled too late to help: the file
	// count was only bounded by whatever a caller had already allocated, and
	// the byte total was summed after planning by a function that could not
	// report a wrap - so a total that had left the range was handed to the free
	// space check as a negative requirement and satisfied it.
	var totalFiles int

	// Watches what the plan costs while it is being built. Constructed here
	// rather than at the first file because constructing it is what takes the
	// reference point, and that has to happen before any of the plan exists.
	limits := opt.memoryLimits()
	pl.budget, pl.run = newPlanMemory(opt.Memory, limits), limits.Run
	HandToRuntime(limits)

	// The manifest lands beside the files, so its name is a name too. A path
	// here would leave a manifest outside the directory the run was pointed
	// at, describing files that are not next to it.
	if opt.ManifestName != "" {
		if err := checkFileName(SettingOutputManifest, core.Says("engine.TheManifest", "the manifest"), opt.ManifestName); err != nil {
			return nil, err
		}
	}
	// The manifest holds its name before any target can take it, because a file
	// landing on that name is the worst ending this tool has. Measured on
	// 2026-08-25: the run wrote every file, renamed the last one over the
	// manifest's claim, and then refused to save the manifest because the name
	// was no longer empty - exit 5, files on the disk, and nothing that could
	// remove them. validate and --dry-run both called it fine, which is the
	// same shape preflight was written to end.
	//
	// Seeded from manifestNameOf rather than opt.ManifestName, because a run
	// that never names one still writes manifest.json and a target can be
	// pointed straight at it.
	pl.names[collisionKey(manifestNameOf(opt))] = nameOwner{
		name: manifestNameOf(opt), manifest: true}
	// The instructions beside the manifest hold their name the same way, in a
	// run that will write them. Their name is the manifest's with a longer
	// ending, so a manifest named as long as a system allows gives
	// instructions it does not - refused here, on the manifest's box, before
	// anything is written rather than after every file.
	if explained(targets) {
		name := instructionsNameOf(opt)
		if err := checkFileName(SettingOutputManifest, core.Says("engine.TheInstructions", "the instructions beside the manifest"), name); err != nil {
			return nil, err
		}
		pl.names[collisionKey(name)] = nameOwner{name: name, instructions: true}
	}

	if opt.OutDir == "" {
		return nil, NoOutDir()
	}

	// Worked out after the budget took its reference point, so the reserved
	// list is weighed as part of the plan - which is what it is. Taken at the
	// first file that passes its checks (plantarget.go), not here.
	pl.reserve = planCapacity(targets, pl.budget)

	for i := range targets {
		t := &targets[i]

		// Everything refused from here down is refused about one target, so it
		// carries which one. See atTarget for what that is worth and what it
		// deliberately leaves alone.
		desc, err := settleTarget(ctx, t, opt, seen, pl.run)
		if err != nil {
			return nil, atTarget(i+1, t, err)
		}
		targetSeed := core.TargetSeed(opt.Seed, t.ID)

		// Counted across every target, not per target. A ceiling on one target
		// alone is one somebody reaches by writing the number out in pieces.
		totalFiles += len(t.Sizes)
		if totalFiles > core.MaxFilesPerRun {
			// Addressed to the target that took the total past the ceiling,
			// which is the one somebody can shrink. The ceiling is a fact
			// about the run rather than about one entry, so the sentence says
			// so - but a refusal a window cannot place is a refusal at the
			// foot of a form with twenty batches above it and nothing marked.
			//
			// No surface reaches this any more. The recipe reader counts the
			// same total since O302 and refuses first, in the same words, so
			// a recipe never arrives here past the ceiling - and the flag
			// path and the Generate screen are one target, bounded on its
			// own. It stays because Plan is
			// handed targets by whoever calls it, and planCapacity reserves
			// nothing past the ceiling on the word of this refusal. Its
			// position counts the merged list, which for a recipe built on a
			// preset is not the file's (measured on 2026-11-04) - the
			// reader's is.
			return nil, &RecipeError{
				Setting: core.TargetAddress(i+1, SettingCount),
				Detail:  core.TooManyFilesInRun(filesIn(targets), len(targets)),
				Because: core.TooManyFilesWhy,
				Remedy:  core.TooManyFilesFix}
		}

		if err := pl.files(ctx, t, desc, targetSeed, i+1); err != nil {
			return nil, err
		}
	}
	return pl.out, nil
}

// filesIn is every file the targets ask for, which is what a refusal of the
// run's ceiling says - rather than the running total at the target that
// crossed it, which is where the refusal is made.
func filesIn(targets []Target) int64 {
	var n int64
	for i := range targets {
		n += int64(len(targets[i].Sizes))
	}
	return n
}
