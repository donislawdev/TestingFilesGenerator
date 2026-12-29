// Part of package cli. See cli.go.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// toolCmd answers "tfg tool": what the tools are, what one takes, or the run
// of one.
//
// list and show are words of their own rather than "tfg tool" alone and "tfg
// tool <id>", which is how tfg damage answers - because here the id RUNS the
// tool, the way a verb does. tool.Register refuses a tool called list or show
// for the same reason.
func toolCmd(ctx context.Context, args []string, out, errOut io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "list":
			return toolList(args[1:], out, errOut)
		case "show":
			return toolShow(args[1:], out, errOut)
		}
		if !strings.HasPrefix(args[0], "-") {
			return toolRun(ctx, args[0], args[1:], out, errOut)
		}
	}
	if helpRequested(args) {
		fmt.Fprint(out, toolUsage)
		return ExitOK
	}
	fmt.Fprintln(errOut, "tfg: tool takes one operation: list, show or the id of a tool. Example: tfg tool list")
	fmt.Fprint(errOut, toolUsage)
	return ExitUsage
}

const toolUsage = `tfg tool - small things to do with files you already have.

Usage:
  tfg tool list                    the tools this build has
  tfg tool show <id>               what one tool works on and takes
  tfg tool <id> <path> [flags]     run it

Every tool is also on the Tools tab of the window, with the same settings.
`

func toolList(args []string, out, errOut io.Writer) int {
	fs := open("tool list", toolUsage, out, errOut)
	asJSON := fs.Bool("json", false, "write the list as JSON to standard output")
	if code, ended := fs.read(args); ended {
		return code
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(errOut, "tfg: tool list takes no names and %q came after it. Run \"tfg tool show %s\" for one tool.\n",
			fs.Arg(0), core.Shown(fs.Arg(0)))
		return ExitUsage
	}
	all := tool.All()
	if *asJSON {
		entries := make([]describe.Tool, 0, len(all))
		for _, d := range all {
			entries = append(entries, describe.ToolOf(d))
		}
		return renderJSON(entries, out, errOut)
	}
	fmt.Fprintf(out, "%-12s %s\n", "TOOL", "QUESTION")
	for _, d := range all {
		fmt.Fprintf(out, "%-12s %s\n", d.ID, d.Question)
		fmt.Fprintf(out, "    %s\n", d.Detail)
	}
	fmt.Fprint(out, "\nRun \"tfg tool show <id>\" for what one tool takes.\n")
	return ExitOK
}

func toolShow(args []string, out, errOut io.Writer) int {
	fs := open("tool show", toolUsage, out, errOut)
	asJSON := fs.Bool("json", false, "write the description as JSON to standard output")
	wanted, code, ok := fs.atMostOneName(args)
	if !ok {
		return code
	}
	if wanted == "" {
		fmt.Fprintln(errOut, "tfg: tool show takes the id of one tool. Run \"tfg tool list\" to see them.")
		return ExitUsage
	}
	d, err := tool.Get(wanted)
	if err != nil {
		return refused(errOut, err)
	}
	if *asJSON {
		return renderJSON(describe.ToolOf(d), out, errOut)
	}
	describeOneTool(d, out)
	return ExitOK
}

// describeOneTool prints everything one tool declares, in the order somebody
// about to run it needs: what it answers, what to type, what each part means.
func describeOneTool(d tool.Descriptor, out io.Writer) {
	fmt.Fprintf(out, "%s - %s\n", d.ID, d.Question)
	fmt.Fprintf(out, "  %s\n\n", d.Detail)
	fmt.Fprintf(out, "Usage:\n  %s\n", toolExample(d))
	for _, in := range d.Inputs {
		fmt.Fprintf(out, "  %-12s %s\n", inputShown(in), in.Detail)
	}
	fmt.Fprint(out, "\nWhat it shows:\n")
	for _, s := range d.Shows {
		fmt.Fprintf(out, "  - %s\n", s)
	}
	if len(d.Settings) == 0 {
		return
	}
	fmt.Fprint(out, "\nSettings:\n")
	width := 12
	for _, p := range d.Settings {
		width = max(width, len("--"+p.Name))
	}
	for _, p := range d.Settings {
		fmt.Fprintf(out, "  %-*s %s\n", width, "--"+p.Name, p.Allowed())
		if p.Detail != "" {
			fmt.Fprintf(out, "  %-*s %s\n", width, "", p.Detail)
		}
	}
}

// toolExample is the command that runs a tool, built from what it declares
// rather than written out, so it cannot name an input that is gone.
func toolExample(d tool.Descriptor) string {
	parts := []string{"tfg tool", d.ID}
	for _, in := range d.Inputs {
		parts = append(parts, inputShown(in))
	}
	if len(d.Settings) > 0 {
		parts = append(parts, "[settings]")
	}
	return strings.Join(parts, " ") + " [--json]"
}

// inputShown is an input in a command somebody is shown, with dots after one
// that takes several paths, the way every command line writes it.
func inputShown(in tool.Input) string {
	if in.Many {
		return "<" + in.Name + ">..."
	}
	return "<" + in.Name + ">"
}

// toolRun runs one tool with what the command line gave it.
func toolRun(ctx context.Context, id string, args []string, out, errOut io.Writer) int {
	d, err := tool.Get(id)
	if err != nil {
		return refused(errOut, err)
	}
	fs := open("tool "+id, "", out, errOut)
	fs.help = func(w io.Writer) { describeOneTool(d, w) }
	asJSON := fs.Bool("json", false, "write the result as JSON")
	// Before the settings go on, because a tool that declares one this command
	// has already is a fault that --help has no reason to report.
	if helpRequested(args) {
		fs.help(out)
		return ExitOK
	}
	for _, p := range d.Settings {
		if fs.Lookup(p.Name) != nil {
			fmt.Fprintf(errOut, "tfg: the tool %s declares a setting called %q and that is already a flag of this command. "+
				"This is a fault in the build rather than in what you typed.\n", d.ID, p.Name)
			return ExitRuntime
		}
		fs.String(p.Name, "", parameterUsage(p))
	}
	given, err := parseAround(fs, args)
	if err != nil {
		return ExitUsage
	}
	inputs, err := toolInputs(d, given)
	if err != nil {
		fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
		return ExitUsage
	}
	req := tool.Request{Inputs: inputs, Values: map[string]string{}}
	fs.Visit(func(f *flag.Flag) {
		if f.Name != "json" {
			req.Values[f.Name] = f.Value.String()
		}
	})

	result, err := d.Start(ctx, req, nil)
	if err != nil {
		return refused(errOut, err)
	}
	return renderToolResult(d, result, *asJSON, out, errOut)
}

// toolInputs is what the paths of a command line come to: one for each input,
// and every one that is left for an input that takes many.
func toolInputs(d tool.Descriptor, given []string) (map[string]string, error) {
	out := map[string]string{}
	for i, in := range d.Inputs {
		switch {
		case i >= len(given):
			return out, nil
		case in.Many:
			paths, err := patternsRead(given[i:])
			out[in.Name] = core.JoinPaths(paths)
			return out, err
		}
		if err := patternGiven(given[i], d.ID, "works on "+inputCount(d), toolInstead(in.Kind)+toolExample(d)); err != nil {
			return nil, err
		}
		out[in.Name] = given[i]
	}
	if len(given) > len(d.Inputs) {
		return nil, fmt.Errorf("%s works on %s and was given %d. Run it once for each, for example: %s",
			d.ID, inputCount(d), len(given), toolExample(d))
	}
	return out, nil
}

// patternsRead is a list of paths with every pattern in it turned into the
// names it stands for, in order. PowerShell and cmd hand a * or ? on as typed,
// so for a tool that takes several files the names are looked up here - the one
// thing somebody writing *.jpg can mean. A name that is there and holds one of
// these characters is that name, on the systems that allow it.
func patternsRead(given []string) ([]string, error) {
	var out []string
	for _, path := range given {
		if patternGiven(path, "", "", "") == nil {
			out = append(out, path)
			continue
		}
		names, err := filepath.Glob(path)
		if err != nil || len(names) == 0 {
			return nil, fmt.Errorf("%s matches no file, so there is nothing to work on. Check the folder and the ending, or name the folder itself", core.Shown(path))
		}
		out = append(out, names...)
	}
	return out, nil
}

// inputCount is how many things a tool works on, in words.
func inputCount(d tool.Descriptor) string {
	if len(d.Inputs) == 1 {
		return "one " + string(d.Inputs[0].Kind)
	}
	return fmt.Sprintf("%d inputs", len(d.Inputs))
}

// toolInstead is what to do in place of naming files by a pattern, by what the
// tool works on: a run for each file, or the folder that holds them.
func toolInstead(kind tool.InputKind) string {
	if kind == tool.Folder {
		return "Name the folder the files are in, for example: "
	}
	return "Run it once for each file, for example: "
}

// parseAround reads flags wherever they stand among the paths.
//
// The flag package stops at the first word that is not a flag, so "tfg tool
// checksum file --expected X" would leave the flag unread and take it for a
// second file. Both orders are in circulation - onePath says the same about
// the other commands - so this parses again after each run of paths. A "--"
// ends the flags for good, which is how a file whose name starts with a dash
// is reached.
//
// A lone "-" is a path like any other - the flag package leaves it where it
// is, since it is not a flag - and it is taken as one, the same as onePath
// takes it for the other commands. Until 2026-09-30 it was handed back to the
// flag package, which left it again, for ever: "tfg tool checksum -" never
// returned (a review of #157 found it).
func parseAround(fs *opening, args []string) ([]string, error) {
	var paths []string
	for {
		for len(args) > 0 && (args[0] == "-" || !strings.HasPrefix(args[0], "-")) {
			paths = append(paths, args[0])
			args = args[1:]
		}
		if len(args) == 0 {
			return paths, nil
		}
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		used := len(args) - fs.NArg()
		if used > 0 && args[used-1] == "--" {
			return append(paths, fs.Args()...), nil
		}
		args = fs.Args()
	}
}

// renderToolResult prints what a tool found.
//
// A mismatch, or a conclusion the tool declares failing, is a failure with its
// own code, and a failed run writes nothing to standard output - the same as
// verify - so the whole answer goes to the error channel, JSON included.
func renderToolResult(d tool.Descriptor, r tool.Result, asJSON bool, out, errOut io.Writer) int {
	failed := d.Failed(r)
	w := out
	if failed {
		w = errOut
	}
	if asJSON {
		if code := renderJSON(r.Data, w, errOut); code != ExitOK {
			return code
		}
	} else {
		if len(r.Rows) > 0 {
			printToolTable(d, r.Rows, w)
		}
		printNotes(d, r.Notes, w)
		if said := r.Verdict.Said(); said != "" {
			fmt.Fprintf(w, "\n%s\n", said)
		}
		if c, ok := d.Conclusion(r.Concluded); ok {
			fmt.Fprintf(w, "\n%s\n", c.Says)
		}
	}
	switch {
	case failed:
		return ExitVerify
	case r.Partial:
		return ExitPartial
	}
	return ExitOK
}

// printNotes prints what a run noted, each as the sentence its tool declared
// and its items: one item on the same line, several on lines of their own.
//
// Every item goes through core.Shown, because an item is usually a file name
// and a name may hold a line break or an escape sequence - printed as it is, a
// name could end the list early or rewrite the lines above it in a terminal.
// The same reason verify shows its paths that way.
func printNotes(d tool.Descriptor, notes []tool.Noted, w io.Writer) {
	for _, n := range notes {
		says, items := d.NoteSays(n.ID), d.Items(n, core.HumanBytes)
		if len(items) == 1 {
			fmt.Fprintf(w, "%s %s\n", says, core.Shown(items[0]))
			continue
		}
		fmt.Fprintln(w, says)
		for _, item := range items {
			fmt.Fprintf(w, "  %s\n", core.Shown(item))
		}
	}
}

// printToolTable prints a result as columns under their headings, each as wide
// as its longest cell. A cell may be the name of a file, so it is shown the way
// an item of a note is.
func printToolTable(d tool.Descriptor, rows [][]string, w io.Writer) {
	headings := d.Headings()
	widths := make([]int, len(headings))
	for i := range headings {
		headings[i] = strings.ToUpper(headings[i])
		widths[i] = utf8.RuneCountInString(headings[i])
	}
	shown := make([][]string, 0, len(rows))
	for _, row := range rows {
		cells := d.Cells(row, core.HumanBytes)
		for i := 0; i < len(cells) && i < len(widths); i++ {
			cells[i] = core.Shown(cells[i])
			widths[i] = max(widths[i], utf8.RuneCountInString(cells[i]))
		}
		shown = append(shown, cells)
	}
	printToolRow(headings, widths, w)
	for _, cells := range shown {
		printToolRow(cells, widths, w)
	}
}

// printToolRow prints one row of a table, every cell but the last padded to
// the width of its column. The last is left as it is, so a line ends where
// its words do.
func printToolRow(cells []string, widths []int, w io.Writer) {
	padded := make([]string, len(cells))
	for i, cell := range cells {
		padded[i] = cell
		if i < len(cells)-1 {
			padded[i] += strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell))
		}
	}
	fmt.Fprintln(w, strings.Join(padded, "  "))
}
