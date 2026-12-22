// Part of package cli. See cli.go.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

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

// describeOne prints everything one format declares.
//
// "tfg formats pdf" is documented in docs/CLI.md and used to print the whole
// list and ignore the argument, ending with 0 - so there was no way to ask what
// a format accepts, and the silence looked like an answer.
func describeOne(d format.Descriptor, out io.Writer) {
	fmt.Fprintf(out, "%s - %s fidelity, %s deterministic, minimum %s\n",
		d.ID, d.Fidelity, d.Determinism, core.ExactBytes(describe.SmallestAccepted(d)))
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
	fs := open("formats", `tfg formats - list the formats this build supports.

Says three things a request depends on and that nobody can guess: how faithful
the file will be, whether it repeats to the byte, and how small it can go.

Usage:
  tfg formats
  tfg formats --json

Flags:
`, out, errOut)
	asJSON := fs.Bool("json", false, "write the list as JSON to standard output")
	wanted, code, ok := fs.atMostOneName(args)
	if !ok {
		return code
	}

	if wanted != "" {
		d, err := format.Get(wanted)
		if err != nil {
			// The registry already names the formats it does know, so the
			// message stays where it is rather than being written twice.
			return refused(errOut, err)
		}
		if *asJSON {
			return renderJSON([]describe.Format{describe.FormatOf(d)}, out, errOut)
		}
		describeOne(d, out)
		return ExitOK
	}

	if *asJSON {
		list := make([]describe.Format, 0, len(format.All()))
		for _, d := range format.All() {
			list = append(list, describe.FormatOf(d))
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
			id, d.ID, named, d.Name, d.Fidelity, d.Determinism, describe.SmallestAccepted(d), d.Padding.Name)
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
