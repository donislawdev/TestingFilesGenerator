// Part of package cli. See cli.go.
package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// formatEntry is what "tfg formats --json" returns. It carries the three
// things a user cannot guess and that decide whether their request makes
// sense at all - how faithful the file will be, whether it repeats to the
// byte, and how small it can go.
type formatEntry struct {
	ID string `json:"id"`
	// Name is what the format is called, beside the identifier a recipe
	// uses. Added on 2026-09-24, which widens this output and changes the
	// meaning of no key already in it.
	Name        string `json:"name"`
	Extension   string `json:"extension"`
	Fidelity    string `json:"fidelity"`
	Determinism string `json:"determinism"`
	// MinBytes is the structural floor of the format: its skeleton, with no
	// label and every setting at its default. Kept under the name it has
	// always had, because a key in machine output is a public name.
	MinBytes int64 `json:"min_bytes"`
	// SmallestAccepted is the smallest --size this build will actually take
	// for an ordinary run, with the label on. For three formats out of twelve
	// that is not MinBytes, and asking for MinBytes was refused.
	SmallestAccepted int64           `json:"smallest_accepted"`
	Padding          string          `json:"padding_channel"`
	PaddingCap       int64           `json:"padding_capacity,omitempty"`
	Label            string          `json:"label_carrier"`
	Properties       []propertyEntry `json:"properties,omitempty"`
	// JointLimits are the rules binding two settings that neither can state on
	// its own, so a script or a window sees them without reading prose.
	JointLimits []jointLimitEntry `json:"joint_limits,omitempty"`
	// Requirements are values a setting has to hold while others hold theirs
	// - XML in UTF-16 opens with a byte order mark. Added on 2026-12-01.
	Requirements []requirementEntry `json:"requirements,omitempty"`
	Oracle       string             `json:"oracle"`
	Version      string             `json:"generator_version"`
}

// jointLimitEntry is a rule binding two settings, as a script sees it.
type jointLimitEntry struct {
	Of     string `json:"of"`
	By     string `json:"by"`
	Max    int64  `json:"max"`
	Unit   string `json:"unit,omitempty"`
	Detail string `json:"detail"`
}

// propertyEntry is one setting as a script sees it. Everything a window would
// need to draw a field is here, which is the point of describing properties
// rather than only naming them.
type propertyEntry struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Min     int64    `json:"min,omitempty"`
	Max     int64    `json:"max,omitempty"`
	Unit    string   `json:"unit,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Default string   `json:"default,omitempty"`
	Detail  string   `json:"detail,omitempty"`
	Group   string   `json:"group,omitempty"`
	// Extensions are the values of this setting that change what a file's
	// name ends in, each with its ending, so a script knows the name before
	// the file is made. Absent for every setting that changes no name, which
	// is every one a preset, a damage or a tool takes. Added on 2026-11-11,
	// which widens this output and changes the meaning of no key in it.
	Extensions map[string]string `json:"extensions,omitempty"`
	// OnlyWhen is the setting, and its values, under which this one changes
	// anything - a placeholder's colours while content is placeholder. Absent
	// for a setting that always does. Added on 2026-11-17, widening this
	// output the way extensions did.
	//
	// It keeps the meaning it had then: one setting, which itself always
	// applies, and its values. A condition of any other shape leaves it out
	// rather than putting a part of itself here, because a script reading
	// only_when as it was written would take the part for the whole.
	OnlyWhen *conditionEntry `json:"only_when,omitempty"`
	// AppliesWhen is the whole condition: any of the lists, each list
	// holding when every test in it does, a test of a setting that itself
	// changes nothing never holding. Present for every setting with a
	// condition, the simple ones too, so a script needs to read one key.
	// Added on 2026-12-01 (docs/USTAWIENIA-WARUNKOWE-2026-12-01.md).
	AppliesWhen [][]conditionEntry `json:"applies_when,omitempty"`
	// DefaultBy is the default of a setting whose default a choice decides:
	// the choice, and the default for each of its values, with an empty
	// string for a value that gives no limit at all. Absent for every setting
	// with one default or none, and only a preset's parameters have it.
	// Added on 2026-12-17 (O383).
	DefaultBy *defaultByEntry `json:"default_by,omitempty"`
}

// defaultByEntry is a format.DefaultBy as --json writes it.
type defaultByEntry struct {
	Setting  string            `json:"setting"`
	Defaults map[string]string `json:"defaults"`
}

// defaultByOf is p's DefaultBy for --json, or nothing when it has none.
func defaultByOf(p format.Property) *defaultByEntry {
	if p.DefaultBy.IsZero() {
		return nil
	}
	return &defaultByEntry{Setting: p.DefaultBy.Setting, Defaults: p.DefaultBy.Defaults}
}

// conditionEntry is one test of a format.Condition as --json writes it: the
// values of a choice or a switch, the floor of a number, or that a text is
// given - exactly one of the three.
type conditionEntry struct {
	Setting string   `json:"setting"`
	Values  []string `json:"values,omitempty"`
	AtLeast int64    `json:"at_least,omitempty"`
	Given   bool     `json:"given,omitempty"`
}

// requirementEntry is a format.Requirement as --json writes it.
type requirementEntry struct {
	When [][]conditionEntry `json:"when"`
	Must conditionEntry     `json:"must"`
}

// entryOf is one test for --json.
func entryOf(is format.Is) conditionEntry {
	return conditionEntry{Setting: is.Setting, Values: is.Values, AtLeast: is.AtLeast, Given: is.Given}
}

// conditionOf is a condition for only_when, or nothing - for a setting that
// has none, and for a condition only_when cannot say without saying less than
// it is. See OnlyWhen.
func conditionOf(p format.Property, declared []format.Property) *conditionEntry {
	is, single := p.OnlyWhen.Single()
	if !single || len(is.Values) == 0 {
		return nil
	}
	for _, q := range declared {
		if q.Name == is.Setting && !q.OnlyWhen.IsZero() {
			return nil
		}
	}
	return &conditionEntry{Setting: is.Setting, Values: is.Values}
}

// alternativesOf is a condition as applies_when writes it, or nothing for a
// setting that has none, so the key is absent rather than empty.
func alternativesOf(c format.Condition) [][]conditionEntry {
	if c.IsZero() {
		return nil
	}
	out := make([][]conditionEntry, len(c.Any))
	for i, all := range c.Any {
		for _, is := range all {
			out[i] = append(out[i], entryOf(is))
		}
	}
	return out
}

// requirementsOf is what a format requires, for --json.
func requirementsOf(d format.Descriptor) []requirementEntry {
	reqs := d.Requirements()
	if len(reqs) == 0 {
		return nil
	}
	out := make([]requirementEntry, len(reqs))
	for i, r := range reqs {
		out[i] = requirementEntry{When: alternativesOf(r.When), Must: entryOf(r.Must)}
	}
	return out
}

// allowedWithCondition is what a setting takes, and after it when it changes
// anything, for a setting that does not always: "true or false, default
// false, only when content is placeholder". On the setting's own line rather
// than once over its block, so a line read alone - grep for background - still
// says it.
func allowedWithCondition(p format.Property) string {
	if p.OnlyWhen.IsZero() {
		return p.Allowed()
	}
	return p.Allowed() + ", " + p.OnlyWhen.Describe()
}

// smallestAccepted is the number this command prints as the minimum.
//
// It is what an ordinary run will take, so the label is on and every property
// is at its default - which is what somebody reading that column is about to
// type. The registry's own MinBytes is the structural floor with no label, and
// for pdf, wav and zip the two are not the same number: asking for the floor
// was refused, measured on 2026-08-03.
func smallestAccepted(d format.Descriptor) int64 {
	return d.SmallestAccepted(format.Request{Label: true})
}

func jointsOf(d format.Descriptor) []jointLimitEntry {
	if len(d.JointLimits) == 0 {
		return nil
	}
	out := make([]jointLimitEntry, 0, len(d.JointLimits))
	for _, j := range d.JointLimits {
		out = append(out, jointLimitEntry{
			Of: j.Of, By: j.By, Max: j.Max, Unit: j.Unit, Detail: j.Describe(),
		})
	}
	return out
}

func entryFor(d format.Descriptor) formatEntry {
	props := make([]propertyEntry, 0, len(d.Properties))
	for _, p := range d.Properties {
		props = append(props, propertyEntry{
			Name: p.Name, Kind: string(p.Kind), Min: p.Min, Max: p.Max, Extensions: p.Extensions,
			Unit: p.Unit, Choices: p.Choices, Default: p.Default, Detail: p.Detail,
			Group: p.Group, OnlyWhen: conditionOf(p, d.Properties), AppliesWhen: alternativesOf(p.OnlyWhen),
		})
	}
	return formatEntry{
		ID: d.ID, Extension: d.Extension,
		Name:     d.Name,
		Fidelity: string(d.Fidelity), Determinism: string(d.Determinism),
		MinBytes: d.MinBytes, SmallestAccepted: smallestAccepted(d),
		Padding: d.Padding.Name, PaddingCap: d.Padding.Capacity,
		Label: string(d.Label), Properties: props, JointLimits: jointsOf(d), Requirements: requirementsOf(d),
		Oracle: d.Oracle, Version: d.GeneratorVersion,
	}
}

// describeOne prints everything one format declares.
//
// "tfg formats pdf" is documented in docs/CLI.md and used to print the whole
// list and ignore the argument, ending with 0 - so there was no way to ask what
// a format accepts, and the silence looked like an answer.
func describeOne(d format.Descriptor, out io.Writer) {
	fmt.Fprintf(out, "%s - %s fidelity, %s deterministic, minimum %s\n",
		d.ID, d.Fidelity, d.Determinism, core.ExactBytes(smallestAccepted(d)))
	fmt.Fprintf(out, "  name       %s\n", d.Name)
	fmt.Fprintf(out, "  extension  %s\n", endings(d))
	fmt.Fprintf(out, "  padding    %s\n", d.Padding.Name)
	fmt.Fprintf(out, "  label      %s\n", d.Label)
	fmt.Fprintf(out, "  oracle     %s\n", d.Oracle)

	if len(d.Properties) == 0 {
		fmt.Fprint(out, "\nThis format takes no properties.\n")
		return
	}
	fmt.Fprint(out, "\nproperties, set with --set name=value:\n")
	for i, p := range d.Properties {
		// A block of settings opens with its name, the way the window draws
		// it. Register has already refused a block declared in two places.
		if p.Group != "" && (i == 0 || d.Properties[i-1].Group != p.Group) {
			fmt.Fprintf(out, "\n  %s:\n", p.Group)
		}
		fmt.Fprintf(out, "  %-14s %s\n", p.Name, allowedWithCondition(p))
		if p.Detail != "" {
			fmt.Fprintf(out, "  %-14s %s\n", "", p.Detail)
		}
	}

	// A rule binding two settings gets its own line. Folded into the
	// description of each one it reads as decoration, and it was invisible
	// altogether before the registry could carry it - so this command offered
	// twenty thousand by twenty thousand and the run refused the pair.
	for _, j := range d.JointLimits {
		fmt.Fprintf(out, "\n  and together:  %s\n", j.Describe())
	}
	// A value one setting has to hold beside others, on a line of its own for
	// the same reason.
	for _, r := range d.Requirements() {
		fmt.Fprintf(out, "\n  and required:  %s %s\n", r.Must.Describe(), strings.Replace(r.When.Describe(), "only when", "when", 1))
	}
}

// endings is the extension a file of d gets, and after it each one a setting
// gives instead with the values that give it: ".jsonl, .json with formatting
// indented or minified". Somebody choosing a layout learns the name before
// the file is made, which is the point of declaring it.
func endings(d format.Descriptor) string {
	line := d.Extension
	for _, p := range d.Properties {
		giving := map[string][]string{}
		for value, ext := range p.Extensions {
			giving[ext] = append(giving[ext], value)
		}
		for _, ext := range slices.Sorted(maps.Keys(giving)) {
			slices.Sort(giving[ext])
			line += fmt.Sprintf(", %s with %s %s", ext, p.Name, strings.Join(giving[ext], " or "))
		}
	}
	return line
}

// What a property accepts is asked of the declaration itself, through
// Property.Allowed. It used to be worked out here, which put the sentence one
// import away from the window - and the window draws its field from the same
// declaration, so the two would have described one format in two ways.

func formats(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("formats", flag.ContinueOnError)
	fs.SetOutput(errOut)
	asJSON := fs.Bool("json", false, "write the list as JSON to standard output")
	usage := func(w io.Writer) {
		fmt.Fprint(w, `tfg formats - list the formats this build supports.

Says three things a request depends on and that nobody can guess: how faithful
the file will be, whether it repeats to the byte, and how small it can go.

Usage:
  tfg formats
  tfg formats --json

Flags:
`)
		fs.SetOutput(w)
		printFlags(fs)
		fs.SetOutput(errOut)
	}
	fs.Usage = func() { usage(errOut) }
	if helpRequested(args) {
		usage(out)
		return ExitOK
	}
	leading, rest := splitLeadingPath(args)
	if err := fs.Parse(rest); err != nil {
		return ExitUsage
	}
	// Two names used to describe the first and say nothing about the second,
	// ending with zero: measured 2026-09-09, "tfg formats png svg" printed the
	// card for png and ignored svg, so a script asking about the wrong thing
	// got a confident answer about something else. O196.
	wanted, ok := atMostOneName(leading, fs, errOut)
	if !ok {
		return ExitUsage
	}

	if wanted != "" {
		d, err := format.Get(wanted)
		if err != nil {
			// The registry already names the formats it does know, so the
			// message stays where it is rather than being written twice.
			fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
			return classify(err)
		}
		if *asJSON {
			return renderJSON([]formatEntry{entryFor(d)}, out, errOut)
		}
		describeOne(d, out)
		return ExitOK
	}

	if *asJSON {
		list := make([]formatEntry, 0, len(format.All()))
		for _, d := range format.All() {
			list = append(list, entryFor(d))
		}
		return renderJSON(list, out, errOut)
	}
	printTable(out)
	return ExitOK
}

// printTable is the list a person reads: one row a format.
//
// The id and name columns are as wide as the longest id and name rather than
// a number written here, so the next longer one keeps every column after it in
// line. Counted in bytes, which is characters: an id and a name are ASCII,
// held by TestEveryFormatDeclaresTheFullSet.
func printTable(out io.Writer) {
	id, named := len("FORMAT"), len("NAME")
	for _, d := range format.All() {
		id = max(id, len(d.ID))
		named = max(named, len(d.Name))
	}
	fmt.Fprintf(out, "%-*s %-*s %-10s %-12s %-10s %s\n", id, "FORMAT", named, "NAME", "FIDELITY", "DETERMINISM", "MINIMUM", "PADDING CHANNEL")
	for _, d := range format.All() {
		fmt.Fprintf(out, "%-*s %-*s %-10s %-12s %-10d %s\n",
			id, d.ID, named, d.Name, d.Fidelity, d.Determinism, smallestAccepted(d), d.Padding.Name)
	}
	fmt.Fprint(out, "\nRun \"tfg formats <id>\" for what one format accepts.\n")
}

func renderJSON(v any, out, errOut io.Writer) int {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(errOut, "tfg: cannot render the list: %s\n", describeError(err))
		return ExitRuntime
	}
	return ExitOK
}
