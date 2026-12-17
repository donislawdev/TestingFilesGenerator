// Part of package cli. See cli.go.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Expanding a preset lives in internal/preset, because the window expands them
// too and the two surfaces cannot import each other. What stays here is the one
// thing that is about output rather than about presets: turning an expansion
// into the manifest record.

// record is what goes into the manifest.
//
// A three field literal rather than a shared constructor, and deliberately so:
// putting it in internal/preset would make that package import the manifest,
// which is the output contract and no business of an input concept. The drift
// this invites is watched behaviourally instead - a guard runs the same preset
// from both surfaces and compares the records they produce.
//
// Nil in, nil out: a recipe file that stands alone has no preset to record,
// and the manifest field is absent rather than empty for it.
func record(e *preset.Expansion) *manifest.Preset {
	if e == nil {
		return nil
	}
	return &manifest.Preset{
		ID:         e.Preset.ID,
		Question:   e.Preset.Question,
		Parameters: map[string]string(e.Settled),
		Defaulted:  e.Defaulted,
	}
}

// sayNotes tells a person what a preset invented, on standard error, where
// a run's other asides go. One place for the three roads that say it, so
// the prefix cannot drift between them.
func sayNotes(notes []string, errOut io.Writer) {
	for _, note := range notes {
		fmt.Fprintf(errOut, "note: %s\n", note)
	}
}

// budget is what a preset would produce, counted by the planner.
//
// Not a declared number beside the code. The one that used to sit in
// docs/PRESETS.md was wrong by a factor of three and a half for three days,
// because the distances of a boundary set cancel in pairs and nobody had
// multiplied it out. PR3 gets a mechanism rather than a promise.
type budget struct {
	Targets int      `json:"targets"`
	Files   int      `json:"files"`
	Bytes   int64    `json:"total_bytes"`
	Formats []string `json:"formats"`
}

func budgetOf(ctx context.Context, e *preset.Expansion, memory core.Memory) (budget, error) {
	rec, err := recipe.Parse(e.Source, e.Preset.ID)
	if err != nil {
		return budget{}, err
	}
	targets := make([]engine.Target, 0, len(rec.Targets))
	seen := map[string]bool{}
	for _, t := range rec.Targets {
		targets = append(targets, engineTarget(t, t.Label))
		seen[t.Format] = true
	}
	planned, err := engine.PlanContext(ctx, targets, engine.Options{OutDir: rec.Output.Dir, Seed: rec.Seed, Memory: memory})
	if err != nil {
		return budget{}, err
	}

	// Read back from the expansion rather than from the parameters, because a
	// preset may settle a format nobody named and the budget is for the files
	// it would really write.
	formats := make([]string, 0, len(seen))
	for id := range seen {
		formats = append(formats, id)
	}
	sort.Strings(formats)

	return budget{
		Targets: len(rec.Targets), Files: len(planned),
		Bytes: engine.TotalBytes(planned), Formats: formats,
	}, nil
}

// presetEntry is one preset as a script sees it. Everything the declaration
// carries, the same as a format entry, so a window has something to build from.
type presetEntry struct {
	ID         string          `json:"id"`
	Title      string          `json:"title"`
	Question   string          `json:"question"`
	Parameters []propertyEntry `json:"parameters,omitempty"`
	// Reads are global flags this preset gives a default to instead of
	// declaring a parameter of its own.
	Reads    []string `json:"reads,omitempty"`
	Requires []string `json:"requires,omitempty"`
	Catches  []string `json:"catches,omitempty"`
	// Budget is present in "preset show", where the parameters are settled.
	Budget *budget `json:"budget,omitempty"`
	// Defaulted and Notes say which numbers are ours rather than the caller's.
	Defaulted []string `json:"defaulted,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

func presetEntryFor(p preset.Preset) presetEntry {
	params := make([]propertyEntry, 0, len(p.Parameters))
	for _, param := range p.Parameters {
		params = append(params, propertyEntry{
			Name: param.Name, Kind: string(param.Kind),
			Min: param.Min, Max: param.Max, Unit: param.Unit,
			Choices: param.Choices, Default: param.Default, Detail: param.Detail,
			DefaultBy: defaultByOf(param),
		})
	}
	return presetEntry{
		ID: p.ID, Title: p.Title, Question: p.Question,
		Parameters: params, Reads: p.Reads,
		Requires: p.Requires, Catches: p.Catches,
	}
}

// registerPresetFlags puts a preset's parameters on the flag set.
//
// They cannot be registered before the preset is known, which is why every
// command taking one reads the id out of the arguments before it parses.
// docs/CLI.md section 6 puts them in one namespace with the global flags on
// purpose: --limit reads as a limit whoever declared it.
//
// Registered with an empty default rather than the declared one. Telling "not
// given" from "given the value of the default" is the whole of the precedence
// rule, and Settle is what fills the defaults in afterwards.
func registerPresetFlags(fs *flag.FlagSet, p preset.Preset) {
	for _, param := range p.Parameters {
		fs.String(param.Name, "", parameterUsage(param))
	}
	for _, name := range p.Reads {
		// generate already has the global flag and its own wording for it.
		if fs.Lookup(name) != nil {
			continue
		}
		fs.String(name, "", "the global --"+name+" flag, which this preset gives a default for")
	}
}

func parameterUsage(param format.Property) string {
	usage := param.Allowed()
	if param.Detail != "" {
		usage += ". " + param.Detail
	}
	return usage
}

// clashingParameter reports a parameter colliding with a flag already there.
//
// docs/CLI.md section 6 calls this a mistake in the definition of the preset,
// caught at startup rather than in the middle of a run. It has to be caught,
// not merely documented: the flag package answers a name registered twice with
// a panic, and a panic reaches somebody as a stack trace under the exit code
// that means they mistyped something. A guard refuses to let one ship, and this
// is what happens if one ever does.
func clashingParameter(fs *flag.FlagSet, p preset.Preset) string {
	for _, param := range p.Parameters {
		if fs.Lookup(param.Name) != nil {
			return param.Name
		}
	}
	return ""
}

// givenPresetArgs is the parameters the caller actually wrote.
//
// Read from the flag set rather than from the values, for the same reason
// flagsGiven exists: a parameter given the same text as its default is not the
// same as one left out, and only one of the two gets said out loud.
func givenPresetArgs(fs *flag.FlagSet, p preset.Preset) preset.Args {
	names := map[string]bool{}
	for _, param := range p.Parameters {
		names[param.Name] = true
	}
	for _, r := range p.Reads {
		names[r] = true
	}

	given := preset.Args{}
	fs.Visit(func(f *flag.Flag) {
		if names[f.Name] && f.Value.String() != "" {
			given[f.Name] = f.Value.String()
		}
	})
	return given
}

// presetNamed finds the preset in the arguments before they are parsed.
//
// Only to decide which flags exist. What actually runs is the parsed value, so
// a wrong guess here costs nothing: flags nobody used were registered, and any
// parameter given without its preset is still refused as undefined.
//
// Scanning stops at "--", after which nothing is a flag any more.
func presetNamed(args []string) string {
	for i, a := range args {
		if a == "--" {
			return ""
		}
		name, value, hasValue := strings.Cut(a, "=")
		if name != "--preset" && name != "-preset" {
			continue
		}
		if hasValue {
			return value
		}
		if i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// parameterWithoutItsPreset names a preset parameter typed on its own.
//
// Only consulted after parsing has already failed, so it cannot mistake a value
// for a flag - a parse that succeeded means every name was defined. Names the
// command does define are skipped for the same reason: with --preset given,
// --limit is defined, and the failure was about something else entirely.
func parameterWithoutItsPreset(fs *flag.FlagSet, args []string) (name string, owners []string) {
	for _, a := range args {
		if a == "--" {
			return "", nil
		}
		candidate, declared := presetParameterIn(fs, a)
		if len(declared) > 0 {
			return candidate, declared
		}
	}
	return "", nil
}

// presetParameterIn is the preset parameter one argument names, and every
// preset that declares it.
func presetParameterIn(fs *flag.FlagSet, arg string) (string, []string) {
	if !strings.HasPrefix(arg, "-") {
		return "", nil
	}
	candidate, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
	if fs.Lookup(candidate) != nil {
		return "", nil
	}
	return candidate, preset.Declaring(candidate)
}

// addPresetFlags puts the parameters of the named preset on the generate flag
// set, before anything is parsed.
func addPresetFlags(fs *flag.FlagSet, args []string, errOut io.Writer) int {
	id := presetNamed(args)
	if id == "" {
		return ExitOK
	}
	p, err := preset.Get(id)
	if err != nil {
		// Left alone here. The dispatch below reports it once, with the id the
		// caller actually wrote rather than the one this scan guessed at.
		return ExitOK
	}
	if clash := clashingParameter(fs, p); clash != "" {
		fmt.Fprintf(errOut, "tfg: the preset %s declares a parameter called %q and that is already a flag of generate. This is a fault in the build rather than in what you typed, and there is nothing you can do about it from here.\n", p.ID, clash)
		return ExitRuntime
	}
	registerPresetFlags(fs, p)
	return ExitOK
}

// explainUndefinedFlag answers the mistake the shared namespace invites.
//
// Parameters of a preset are flags, so --limit exists in one invocation and not
// in the next. Left to the flag package that arrives as "flag provided but not
// defined", which says nothing about where the flag went or how to get it back.
// It reports whether it answered, so the caller knows whether the complaint it
// held back still has to be let through.
func explainUndefinedFlag(fs *flag.FlagSet, args []string, errOut io.Writer) bool {
	name, owners := parameterWithoutItsPreset(fs, args)
	if name == "" {
		return false
	}
	// The second sentence names both roads, because since 2026-09-22 a
	// recipe file can build on the preset too - and beside a file the flag
	// does not exist either, the file's with section is where the value goes.
	//
	// Every owner is named, because since 2026-09-22 two presets ask for the
	// limit a system declares and both call it that. Naming one of them sent
	// the reader who meant the other to add the wrong preset, in a sentence
	// that read as certain.
	fmt.Fprintf(errOut,
		"tfg: --%s is a parameter of %s, so it only exists beside %s. Add %s, put %s under with: in a recipe that extends %s, or drop --%s.\n",
		name, presetsNamed(owners), oneOfThem(owners), presetFlagsFor(owners),
		name, oneOfThem(owners), name)
	return true
}

// presetsNamed, oneOfThem and presetFlagsFor word one sentence for one owner
// and for several, so it reads as English either way rather than as a list with
// a noun beside it that does not agree.
func presetsNamed(owners []string) string {
	return core.Noun(len(owners), "the preset ", "the presets ") + joinWithOr(owners)
}

func oneOfThem(owners []string) string {
	return core.Noun(len(owners), "it", "one of them")
}

func presetFlagsFor(owners []string) string {
	flags := make([]string, 0, len(owners))
	for _, id := range owners {
		flags = append(flags, "--preset "+id)
	}
	return joinWithOr(flags)
}

// joinWithOr writes a list the way a sentence takes one. A comma between every
// pair reads as an enumeration and this sentence is prose.
func joinWithOr(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
}

// describingFlagsBeside is describingFlagsGiven minus what this preset reads.
//
// A preset lays out a whole set, so a flag describing one target has no target
// to describe - the same rule as beside a recipe. The exception is a flag the
// preset itself reads: --format is a global flag that size-boundaries supplies
// a default for, and refusing it would refuse the documented way to use it.
func describingFlagsBeside(p preset.Preset, given map[string]bool) []string {
	reads := map[string]bool{}
	for _, r := range p.Reads {
		reads[r] = true
	}
	var bad []string
	for _, name := range describingFlagsGiven(given) {
		if !reads[strings.TrimPrefix(name, "--")] {
			bad = append(bad, name)
		}
	}
	return bad
}

// targetsFromPreset expands a preset and hands the result to the recipe path.
//
// It becomes an ordinary recipe here and stays one, which is what makes the
// record honest: the manifest carries a recipe hash that "tfg preset eject"
// reproduces exactly, because both sides are the same bytes through the same
// canonical form.
func targetsFromPreset(fs *flag.FlagSet, g *generateOpts, given map[string]bool, opt *engine.Options, errOut io.Writer) ([]engine.Target, int) {
	p, err := preset.Get(g.presetID)
	if err != nil {
		fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
		return nil, classify(err)
	}
	if bad := describingFlagsBeside(p, given); len(bad) > 0 {
		fmt.Fprintf(errOut,
			"tfg: %s describe a single target and the preset %s lays out a whole set, where the sizes are the statement it makes. Run \"tfg preset eject %s\" to get the recipe and edit it.\n",
			strings.Join(bad, ", "), p.ID, p.ID)
		return nil, ExitUsage
	}

	expanded, err := preset.Expand(g.presetID, givenPresetArgs(fs, p))
	if err != nil {
		fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
		return nil, classify(err)
	}
	rec, err := recipe.Parse(expanded.Source, g.presetID)
	if err != nil {
		fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
		return nil, classify(err)
	}
	hash, err := recipe.Hash(expanded.Source)
	if err != nil {
		fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
		return nil, classify(err)
	}

	sayNotes(expanded.Notes(), errOut)
	opt.Preset = record(expanded)
	return targetsFromParsedRecipe(rec, hash, g, given, opt), ExitOK
}

// saidAll is sentences as the command line prints them.
func saidAll(said []core.Said) []string {
	out := make([]string, 0, len(said))
	for _, s := range said {
		out = append(out, s.String())
	}
	return out
}
