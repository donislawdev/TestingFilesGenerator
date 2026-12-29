// Part of package cli. See cli.go.
package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/fromrecipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// generateOpts is every flag of the generate command in one place.
//
// A dozen separate pointers is what made this command the longest function in
// the tree, because every piece of it had to be handed all of them.
type generateOpts struct {
	presetID  string
	formatID  string
	sizeStr   string
	sizeRange string
	boundary  string
	count     int
	outDir    string
	name      string
	id        string
	seed      int64
	// notes is what the flags say about the files rather than how to make
	// them: the name to send them under, and the outcome with its reason.
	notes  engine.Notes
	clean  bool
	dryRun bool
	asJSON bool
	// earlier is what to do about a run that is in the folder already.
	earlier earlierRuns
	// The flags a person may write more than once, in one piece rather than
	// two fields. They are one thing on the screen and one thing in a recipe -
	// what was stated repeatedly - and grouping them is what moving state out
	// means when a type is at the crowding band.
	repeated repeatedFlags
}

// earlierRuns is --number-if-taken and --replace-last-run,
// engine.Options.NumberIfTaken and engine.Options.ReplaceLast.
type earlierRuns struct{ number, replace bool }

func generateFlagSet(out, errOut io.Writer, g *generateOpts) *opening {
	fs := open("generate", `tfg generate - produce files.

Usage:
  tfg generate <recipe.yaml> [flags]   settings come from the file
  tfg generate --format txt --size 1mb  settings come from the flags

Flags:
`, out, errOut)
	fs.StringVar(&g.presetID, "preset", "", "build the set a named test question calls for. Run \"tfg preset list\" to see them")
	fs.StringVar(&g.formatID, "format", "", "format of the files to produce, for example txt")
	fs.StringVar(&g.sizeStr, "size", "", "exact size of each file. Units count in 1024s, so 10mb is 10485760 bytes. Also accepts a plain byte count, or smallest for a picture with its width and height set")
	fs.StringVar(&g.sizeRange, "size-range", "", "a size drawn from a range for each file, as 1kb-8kb. The draw comes from the seed, so the same seed gives the same sizes")
	fs.StringVar(&g.boundary, "boundary", "", "three files around a limit: one byte under it, the limit itself, one byte over")
	fs.IntVar(&g.count, "count", 1, "how many files to produce")
	fs.StringVar(&g.outDir, "out", ".", "folder to write into")
	fs.BoolVar(&g.earlier.number, "number-if-taken", false, "when --out already holds names this run would write, an earlier run's manifest above all, "+
		"give every name of this run a number such as -2 rather than stopping. Nothing already there is changed. "+
		"Without it such a run stops with exit code 5")
	fs.BoolVar(&g.earlier.replace, "replace-last-run", false, "when --out already holds a run, delete the files of the newest one first and give their names to this one. "+
		"Only files that still hold what that run wrote are deleted. When one of them was changed or is open in another program, "+
		"nothing is deleted and the command stops with exit code 5")
	fs.StringVar(&g.name, "name", "", "name template, for example invoice_{index:04}.txt")
	fs.StringVar(&g.notes.SendAs, "send-as", "", "the name to give the file to your system under, when it is one no disk stores, for example ../climbed_out.jpg. "+
		"The file keeps its own name here and the manifest carries this one")
	fs.StringVar(&g.id, "id", "files", "id of the target. The content of its files follows from it and from the seed, so another id gives other files")
	fs.Int64Var(&g.seed, "seed", 0, "the number every byte of the run comes from. The same seed gives the same files")
	fs.StringVar(&g.notes.Expected, "expected", "", "declared expectation: accept, reject, sanitize or unspecified")
	fs.StringVar(&g.notes.ExpectedReason, "expected-reason", "",
		"why that outcome is expected, from the closed list. Run with an unknown value to see it")
	fs.BoolVar(&g.clean, "clean", false, "turn off the self describing label")
	fs.BoolVar(&g.dryRun, "dry-run", false, "count and show, write nothing at all")
	fs.BoolVar(&g.asJSON, "json", false, "write the manifest to standard output")

	// One repeatable flag rather than a separate flag per format property.
	// Twenty five formats with a dozen properties each would give a surface
	// nobody reads in --help, and this maps one to one onto the properties
	// block of a recipe, so both surfaces speak the same words.
	g.repeated.props = propertyFlag{}
	fs.Var(&g.repeated.props, "set", "format property, repeatable: --set width=1920 --set height=1080")

	// Repeatable like --set, and for the same reason, but a list rather than a
	// map: the order damages are applied in is part of what they mean.
	// The names come from the registry rather than being typed here. The first
	// version of this line ended "run tfg damage to see what there is" and
	// there was no such command - a sentence in shipped help promising
	// something that does not exist, which is the class this project calls
	// prose with an expiry date. Built from Names() it cannot say that again.
	//
	// The pointer is back on 2026-09-09 because the command now exists, and it
	// carries what this line cannot: what each damage does to the bytes, what
	// it takes and how small a file it can be given. The names stay beside it
	// rather than being replaced by it, so the common case is answered without
	// a second command.
	fs.Var(&g.repeated.damage, "damage", "break the files on purpose, repeatable and applied in order: "+
		"--damage zero-head, or --damage zero-head:bytes=16. This build has: "+
		strings.Join(damage.Names(), ", ")+". Run \"tfg damage\" for what each one does")
	return fs
}

func generate(ctx context.Context, args []string, out, errOut io.Writer) int {
	var g generateOpts
	fs := generateFlagSet(out, errOut, &g)
	// Beside the options rather than among them: it says nothing about the
	// files, only about the machine, and generateOpts is at the crowding band.
	var memory memoryValue
	memoryFlag(fs.FlagSet, &memory)
	if helpRequested(args) {
		fs.help(out)
		return ExitOK
	}

	// A recipe is named first, before any flag. Anywhere else and a value
	// such as "--seed 5" could not be told apart from a file name.
	recipePath, rest := splitLeadingPath(args)

	// Which flags exist depends on which preset was named, because the
	// parameters of a preset are flags. Read out of the arguments rather than
	// parsed, since parsing is the thing that needs the answer.
	if code := addPresetFlags(fs.FlagSet, rest, errOut); code != ExitOK {
		return code
	}

	// The flag package writes its complaint and then the entire flag list.
	// Held back rather than let through, because a preset parameter typed
	// without its preset deserves a sentence saying where the flag went, and
	// underneath twenty lines of flag list is where that sentence is not read.
	var complaint bytes.Buffer
	fs.SetOutput(inSight{&complaint})
	err := fs.Parse(rest)
	fs.SetOutput(inSight{errOut})
	if err != nil {
		if !explainUndefinedFlag(fs.FlagSet, rest, errOut) {
			_, _ = errOut.Write(complaint.Bytes())
		}
		return ExitUsage
	}

	// A flag that was never written must not beat the recipe. The tool sees
	// the default --count 1 and would otherwise wipe out count: 500 from the
	// file, which is the whole class of "my recipe stopped working after I
	// added a flag I did not touch".
	given := flagsGiven(fs.FlagSet)

	opt := engine.Options{
		OutDir:        g.outDir,
		Seed:          g.seed,
		DryRun:        g.dryRun,
		Command:       "tfg " + strings.Join(args2(args), " "),
		ManifestName:  defaultManifestName,
		Memory:        memory.Memory,
		NumberIfTaken: g.earlier.number,
		ReplaceLast:   g.earlier.replace,
	}

	var (
		targets []engine.Target
		code    int
	)
	switch {
	case recipePath != "" && g.presetID != "":
		// Two answers to one question. A preset is a recipe with a name, so
		// there is a way to have both, and it is to turn one into the other.
		fmt.Fprintf(errOut,
			"tfg: %s and --preset %s each say what to produce, so only one of them can be given. Run \"tfg preset eject %s\" to turn the preset into a recipe file you can edit and combine yourself.\n",
			core.Shown(recipePath), core.Shown(g.presetID), core.Shown(g.presetID))
		return ExitUsage
	case recipePath != "":
		targets, code = targetsFromRecipe(recipePath, &g, given, &opt, errOut)
	case g.presetID != "":
		targets, code = targetsFromPreset(fs.FlagSet, &g, given, &opt, errOut)
	default:
		targets, code = targetsFromFlags(&g, given, errOut)
	}
	if code != ExitOK {
		return code
	}

	return produce(ctx, targets, opt, &g, out, errOut)
}

// targetsFromRecipe reads the recipe and settles what the flags override.
func targetsFromRecipe(path string, g *generateOpts, given map[string]bool, opt *engine.Options, errOut io.Writer) ([]engine.Target, int) {
	if err := mustBeFile(path, "recipe.yaml", "generate"); err != nil {
		fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
		return nil, ExitUsage
	}
	read, hash, code := loadRecipe(path, errOut)
	if code != ExitOK {
		return nil, code
	}

	// Flags that describe one target have no target to describe when the
	// recipe names several. Saying so beats picking one silently.
	if bad := describingFlagsGiven(given); len(bad) > 0 {
		fmt.Fprintf(errOut,
			"tfg: %s describe a single target and this run comes from %s. Edit the recipe, or drop the recipe and pass the flags on their own.\n",
			strings.Join(bad, ", "), core.Shown(path))
		return nil, ExitUsage
	}

	// A file that builds on a preset is recorded and heard the way a --preset
	// run is. Nil for a file that stands alone, and the field stays absent.
	sayNotes(read.Notes(), errOut)
	opt.Preset = fromrecipe.Preset(read.Expansion)
	return targetsFromParsedRecipe(read.Recipe, hash, g, given, opt), ExitOK
}

// targetsFromParsedRecipe settles what the flags take away from a recipe that
// has already been read.
//
// One function for both sources on purpose. A preset expands into recipe
// source and is parsed by the same parser, so from here on there is nothing
// left that could tell the two apart - which means --clean, --out and --seed
// behave identically whether the recipe came from a file or from a name, and
// no second copy of this can drift away from the first.
func targetsFromParsedRecipe(rec *recipe.Recipe, hash string, g *generateOpts, given map[string]bool, opt *engine.Options) []engine.Target {
	opt.RecipeHash = hash
	opt.Overrides = map[string]manifest.Override{}
	opt.OutDir = rec.Output.Dir
	opt.ManifestName = rec.Output.Manifest
	opt.Seed = rec.Seed

	if given["out"] {
		opt.Overrides["out"] = manifest.Override{FromRecipe: rec.Output.Dir, FromFlag: g.outDir}
		opt.OutDir = g.outDir
	}
	if given["seed"] {
		opt.Overrides["seed"] = manifest.Override{FromRecipe: rec.Seed, FromFlag: g.seed}
		opt.Seed = g.seed
	}

	targets := fromrecipe.Targets(rec)
	if given["clean"] {
		for i := range targets {
			targets[i].Label = !g.clean
		}
		opt.Overrides["label"] = manifest.Override{FromRecipe: "per target", FromFlag: !g.clean}
	}
	if len(opt.Overrides) == 0 {
		opt.Overrides = nil
	}
	return targets
}

// targetsFromFlags builds the single target of a run with no recipe.
func targetsFromFlags(g *generateOpts, given map[string]bool, errOut io.Writer) ([]engine.Target, int) {
	// Three things can say what to produce and none of them was given. It used
	// to name two, because a preset was not yet one of them - and a message
	// listing the ways out has to list all of them or it sends somebody the
	// long way round.
	if g.formatID == "" {
		fmt.Fprintln(errOut, "tfg: nothing says what to produce. Give --format with a size, name a recipe file, or pick a preset with --preset. Run \"tfg formats\" for the formats and \"tfg preset list\" for the presets.")
		return nil, ExitUsage
	}
	// One of the three, and exactly one. Two of them together is two answers to
	// one question, and picking one silently is how a command stops meaning
	// what it says - the same rule the recipe applies to the same three keys.
	stated := 0
	for _, s := range []string{g.sizeStr, g.sizeRange, g.boundary} {
		if s != "" {
			stated++
		}
	}
	switch {
	case stated == 0:
		fmt.Fprintln(errOut, "tfg: one of --size, --size-range or --boundary is required. Every target needs its size, so that --dry-run can give exact numbers before anything is written.")
		return nil, ExitUsage
	case stated > 1:
		fmt.Fprintln(errOut, "tfg: --size, --size-range and --boundary each decide how big the files are, so only one of them can be given. Keep --size for identical files, --size-range for a different size each, or --boundary to test a limit.")
		return nil, ExitUsage
	}

	// Reported with the number the caller wrote. It used to fall through to the
	// planner, which builds an empty list from anything below one and then says
	// "asks for 0 files" - a sentence about a number nobody typed.
	if given["count"] && g.count < 1 {
		fmt.Fprintf(errOut,
			"tfg: --count %d asks for fewer than one file. A target that produces nothing is almost always a mistake rather than an intention. Ask for at least one, or leave the flag out to get a single file.\n",
			g.count)
		return nil, ExitRecipe
	}

	// Asked before the list is built, because building it is the failure. A
	// count past the ceiling used to reach make([]int64) and panic with a stack
	// trace under the exit code that means a mistyped flag.
	if int64(g.count) > core.MaxFilesPerRun {
		fmt.Fprintf(errOut, "tfg: --count %d cannot be planned - %s\n",
			g.count, core.ErrTooManyFiles)
		return nil, ExitRecipe
	}

	// A boundary set is exactly three files, so a count beside it is a number
	// that would be thrown away. Saying so beats producing three files for
	// somebody who asked for fifty.
	if g.boundary != "" && given["count"] {
		fmt.Fprintln(errOut, "tfg: --boundary and --count say different things about how many files to produce. A boundary set is exactly three: one byte under the limit, the limit itself, one byte over. Drop --count, or use --size with --count for identical files.")
		return nil, ExitUsage
	}

	sizes, rangeLow, rangeHigh, boundaryLimit, code := sizesFromFlags(g, errOut)
	if code != ExitOK {
		return nil, code
	}

	// An expectation nobody recognises is a typo, and a typo accepted in
	// silence becomes an expectation no test will ever check.
	switch g.notes.Expected {
	case "", manifest.OutcomeAccept, manifest.OutcomeReject,
		manifest.OutcomeSanitize, manifest.OutcomeUnspecified:
	default:
		fmt.Fprintf(errOut,
			"tfg: --expected %q is not a known outcome. Use accept, reject, sanitize or unspecified.\n", g.notes.Expected)
		return nil, ExitUsage
	}

	// The list is closed so that a report can group by reason, and a typo would
	// make a category of one. Same list the recipe uses rather than a second
	// copy, because two copies is how the two surfaces drift apart.
	if g.notes.ExpectedReason != "" && !recipe.KnownReason(g.notes.ExpectedReason) {
		fmt.Fprintf(errOut,
			"tfg: --expected-reason %q is not on the list. The list is closed so that a report can group by reason. Use one of: %s.\n",
			g.notes.ExpectedReason, strings.Join(recipe.Reasons(), ", "))
		return nil, ExitUsage
	}
	if g.notes.ExpectedReason != "" && g.notes.Expected == "" {
		fmt.Fprintln(errOut,
			"tfg: --expected-reason says why an outcome is expected and no outcome was given. Add --expected accept, reject, sanitize or unspecified, or drop the reason.")
		return nil, ExitUsage
	}

	return []engine.Target{{
		ID:            g.id,
		Format:        g.formatID,
		Sizes:         sizes,
		Smallest:      g.sizeStr == core.SizeSmallest,
		Range:         engine.SizeRange{Used: g.sizeRange != "", Min: rangeLow, Max: rangeHigh},
		BoundaryLimit: boundaryLimit,
		NameTmpl:      g.name,
		Label:         !g.clean,
		Notes:         g.notes,
		Properties:    g.repeated.props,
		Damage:        g.repeated.damage.chain,
	}}, ExitOK
}

// sizesFromFlags turns whichever of the three size flags was given into the
// list of sizes, and for a range into the ends the engine draws between.
//
// The maths for both a range and a boundary lives in core, so this and the
// recipe reader cannot drift into disagreeing about what 1kb-8kb or a limit
// means. A range leaves the list carrying only the count, exactly as the
// recipe does, because the draw needs the seed of the run.
func sizesFromFlags(g *generateOpts, errOut io.Writer) (sizes []int64, low, high, boundaryLimit int64, code int) {
	switch {
	case g.sizeRange != "":
		lo, hi, err := core.ParseSizeRange(g.sizeRange)
		if err != nil {
			fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
			return nil, 0, 0, 0, ExitUsage
		}
		return make([]int64, max(g.count, 0)), lo, hi, 0, ExitOK

	case g.boundary != "":
		limit, err := core.ParseBoundary(g.boundary)
		if err != nil {
			fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
			return nil, 0, 0, 0, ExitUsage
		}
		sizes, err := core.BoundarySizes(limit)
		if errors.Is(err, core.ErrBoundaryTooSmall) {
			// A number somebody typed, so this is USAGE rather than a problem
			// with a document. The end above it keeps the code it had.
			// Ungrouped, unlike every other count this program prints, and the
			// exception is deliberate: this echoes back the number somebody
			// typed after --boundary. A message that quotes your input and
			// respells it on the way is a message you have to translate before
			// you can compare it with what you wrote.
			fmt.Fprintf(errOut, "tfg: --boundary %d B is too small - %s\n", limit, err)
			return nil, 0, 0, 0, ExitUsage
		}
		if err != nil {
			// Ungrouped for the same reason as the line above it.
			fmt.Fprintf(errOut, "tfg: --boundary %d B is too large - %s\n", limit, err)
			return nil, 0, 0, 0, ExitRecipe
		}
		return sizes, 0, 0, limit, ExitOK

	case g.sizeStr == core.SizeSmallest:
		// The count alone, as for a range. The engine plans each file at the
		// smallest its format makes (engine.Target.Smallest).
		return engine.Uniform(g.count, 0), 0, 0, 0, ExitOK

	default:
		bytesWanted, err := core.ParseSize(g.sizeStr)
		if err != nil {
			fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
			return nil, 0, 0, 0, ExitUsage
		}
		return engine.Uniform(g.count, bytesWanted), 0, 0, 0, ExitOK
	}
}

// produce plans the run, writes it and reports what happened.
func produce(ctx context.Context, targets []engine.Target, opt engine.Options, g *generateOpts, out, errOut io.Writer) int {
	// PlanContext rather than Plan, because planning is where the time goes for
	// anything that encodes a picture and it is work somebody may want to stop.
	// Measured 2026-09-02: about 8.5 ms a png, so ten thousand of them is about
	// a minute and a half before a byte is written. preflight would notice the
	// signal on the way to writing, which is late enough that Ctrl+C looks
	// ignored and SIGTERM in CI runs out its grace period.
	planned, err := engine.PlanContext(ctx, targets, opt)
	if err != nil {
		return refused(errOut, err)
	}

	// Echo the exact byte count. The exact number is the point of this tool,
	// and it is what any other tool will show when the user goes to check the
	// file.
	fmt.Fprintf(errOut, "%s in %s, %s total\n",
		core.Count(len(planned), "file", "files"), core.Count(len(targets), "target", "targets"),
		core.ExactBytes(engine.TotalBytes(planned)))

	echoBoundaries(targets, planned, errOut)
	echoHold(planned, opt, errOut)

	if g.dryRun {
		fmt.Fprintln(errOut, "dry run - nothing was written.")
	}

	// Nil when the error channel is not a terminal, and then the engine is
	// told nothing is listening rather than being handed a callback that
	// throws its work away.
	bar := newProgressBar(errOut)
	if bar != nil {
		opt.OnReplacing = bar.replacing
		if !g.dryRun {
			opt.OnProgress = bar.report
		}
	}

	res, runErr := engine.Run(ctx, planned, opt)

	// Taken back before anything else is written, or the summary lands on top
	// of a half drawn bar.
	if bar != nil {
		bar.clear()
	}

	// What the run says about the memory it ran in comes first: it is about
	// the run rather than about any one file, and it is said once.
	sayNotes(append(saidAll(res.RunNotes), res.Manifest.Notes()...), errOut)

	if runErr != nil {
		fmt.Fprintf(errOut, "tfg: %s%s\n", describeError(runErr), whatSurvived(runErr, res))
		// A run that was refused before it wrote anything gets no manifest.
		// Writing one would replace the record of whatever was already in the
		// directory, and that record is the only thing cleanup can work from.
		if !g.dryRun && res.Started {
			saveManifest(res, opt, errOut)
		}
		return classify(runErr)
	}

	if !g.dryRun {
		if code := saveManifest(res, opt, errOut); code != ExitOK {
			return code
		}
	}

	// Data goes to standard output and only on success.
	if g.asJSON {
		if code := sendManifest(res, g.dryRun, out, errOut); code != ExitOK {
			return code
		}
	}

	if res.Failures > 0 {
		fmt.Fprintf(errOut, "tfg: %s could not be produced. The manifest says which ones.\n", core.Count(res.Failures, "file", "files"))
		return ExitPartial
	}
	return ExitOK
}

// defaultManifestName is where the manifest lands when nothing says otherwise.

// echoBoundaries spells out a boundary set, because a boundary set exists to
// sit either side of a limit that belongs to somebody else, and the exact
// numbers are the whole of it.
//
// Reported by hand: a set built for a 15 MB limit had all three files refused
// by the service it was aimed at. Nothing was broken. Sizes here count in
// 1024s, so the set sat around 15728640, and that service meant 15000000 - so
// every file was over the limit and the set tested nothing at all.
//
// That case is the rare one and the owner said so on 2026-08-18: a limit
// written "15 MB" is worked out in 1024s in almost every system. Which is why
// the spelling is no longer refused - and why these lines carry more weight
// than they did. They are the only place the rare reader sees the number this
// run actually used, in time to change it.

func echoBoundaries(targets []engine.Target, planned []engine.PlannedFile, errOut io.Writer) {
	for i := range targets {
		t := &targets[i]
		if t.BoundaryLimit <= 0 {
			continue
		}
		fmt.Fprintf(errOut, "boundary %q around %s:\n", t.ID, core.ExactBytes(t.BoundaryLimit))
		for _, f := range planned {
			if f.Target == t {
				fmt.Fprintf(errOut, "  %-26s %s\n", core.Shown(f.Name), core.ExactBytes(f.Plan.Bytes))
			}
		}

	}
}
