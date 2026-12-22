// Part of package cli. See cli.go.
package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
)

// policyFormats is the formats where a damage leaves the outcome to the
// reader, as a person reads them in a list: a format narrowed to some of its
// settings says which.
func policyFormats(d damage.Descriptor) string {
	names := make([]string, 0, len(d.Policy))
	for _, c := range d.Policy {
		names = append(names, c.Format+settingsNarrowing(c.When))
	}
	return strings.Join(names, ", ")
}

// settingsNarrowing is " (encoding utf-16be or utf-16le)" for a case narrowed
// to some values of a setting, and nothing for one that covers the format.
func settingsNarrowing(when map[string][]string) string {
	if len(when) == 0 {
		return ""
	}
	names := make([]string, 0, len(when))
	for name := range when {
		names = append(names, name)
	}
	slices.Sort(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, name+" "+strings.Join(when[name], " or "))
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

// damageExample is the flag a person would type to use this damage, with its
// first setting at the declared default.
//
// Built from the declaration rather than written out, because the colon and
// comma syntax is the one thing about this flag nobody guesses, and an example
// naming a setting that no longer exists teaches the wrong thing twice.
func damageExample(d damage.Descriptor) string {
	out := "--damage " + d.ID
	if len(d.Parameters) > 0 {
		p := d.Parameters[0]
		value := p.Default
		if value == "" {
			value = "<value>"
		}
		out += ":" + p.Name + "=" + value
	}
	return out
}

// describeOneDamage prints everything one damage declares.
//
// The sentence comes first and the settings after it, which is the other way
// round from a format: a format id says what the file will be and a damage id
// does not, so the sentence is the answer rather than the footnote.
func describeOneDamage(d damage.Descriptor, out io.Writer) {
	fmt.Fprintf(out, "%s - smallest file %s with the settings below\n",
		d.ID, core.ExactBytes(engine.DamageFloor(d)))
	fmt.Fprintf(out, "  %s\n", d.Detail)
	if only := d.Formats(); len(only) > 0 {
		fmt.Fprintf(out, "  Only for: %s\n", strings.Join(only, ", "))
	}

	describeDamageSettings(d, out)

	if len(d.Policy) == 0 {
		fmt.Fprint(out, "\nIn every format the manifest expects the damaged file to be rejected.\n")
		return
	}
	fmt.Fprint(out, "\nThe manifest expects the damaged file to be rejected, except in these formats,\nwhere it says the outcome depends on your system:\n")
	for _, c := range d.Policy {
		fmt.Fprintf(out, "  %s\n      %s\n", c.Format+settingsNarrowing(c.When), c.Why)
	}
}

// describeDamageSettings prints what one damage takes, with the flag a person
// would type.
func describeDamageSettings(d damage.Descriptor, out io.Writer) {
	if len(d.Parameters) == 0 {
		fmt.Fprint(out, "\nThis damage takes no settings.\n")
		return
	}
	fmt.Fprintf(out, "\nsettings, written after a colon: %s\n", damageExample(d))
	for _, p := range d.Parameters {
		fmt.Fprintf(out, "  %-14s %s\n", p.Name, p.Allowed())
		if p.Detail != "" {
			fmt.Fprintf(out, "  %-14s %s\n", "", p.Detail)
		}
	}
}

// settingsColumn is the names of what a damage takes, for the list.
//
// A word rather than an empty cell when there are none, because a blank column
// reads as "not filled in yet" and this is an answer.
func settingsColumn(d damage.Descriptor) string {
	names := d.ParameterNames()
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

func listDamages(out io.Writer) {
	all := damage.All()
	// As wide as the longest id, so a new damage with a longer name never
	// pushes its own row out of line.
	width := len("DAMAGE")
	for _, d := range all {
		width = max(width, len(d.ID))
	}
	fmt.Fprintf(out, "%-*s %-14s %s\n", width, "DAMAGE", "SMALLEST FILE", "SETTINGS")
	for _, d := range all {
		fmt.Fprintf(out, "%-*s %-14s %s\n",
			width, d.ID, core.ExactBytes(engine.DamageFloor(d)), settingsColumn(d))
		// The sentence under the row rather than in a column of its own. A
		// damage id is not self describing the way a format id is - nobody
		// reads "zero-head" and knows what comes out - so a list of names
		// would say no more than the --damage flag help already says.
		fmt.Fprintf(out, "    %s\n", d.Detail)
		if only := d.Formats(); len(only) > 0 {
			fmt.Fprintf(out, "    Only for: %s\n", strings.Join(only, ", "))
		}
		if len(d.Policy) > 0 {
			fmt.Fprintf(out, "    Depends on your system in: %s\n", policyFormats(d))
		}
	}
	fmt.Fprint(out, "\nRun \"tfg damage <id>\" for what one damage takes and why the outcome depends on your system where it does.\n")
	fmt.Fprint(out, "The smallest file is what the default settings need. A format can need more, because some damages start from a larger file.\n")
	fmt.Fprint(out, "A damage with an \"Only for\" line breaks one part of the structure of those formats, and any other format is refused.\n")
}

// everyDamageEntry is the whole registry as a script sees it.
func everyDamageEntry() []describe.Damage {
	all := damage.All()
	list := make([]describe.Damage, 0, len(all))
	for _, d := range all {
		list = append(list, describe.DamageOf(d))
	}
	return list
}

// damageCmd answers what this build can break and what each one takes.
//
// It exists because the window drew the settings of a chosen damage from the
// declaration and the command line named the damages and stopped there: to
// learn that zero-head takes bytes, and that bytes runs from 4 to 4096, the
// only way was to type a wrong value and read the refusal. The parity guard
// does not see that gap, because it counts recipe keys, formats and presets and
// a damage parameter is none of the three. Written up in
// docs/CORRUPTION-ARCHITECTURE-2026-09-08.md section 14.5.
func damageCmd(args []string, out, errOut io.Writer) int {
	fs := open("damage", `tfg damage - list the ways this build can break a file on purpose.

A damaged file comes out exactly the size you asked for. Where the damage
breaks the rules of the format, the manifest expects the file to be rejected.
Where readers differ - a text cut short is still text - it says the outcome
depends on your system, and why. Use them with "tfg generate --damage <id>"
or with the damage key of a recipe.

Usage:
  tfg damage
  tfg damage --json
  tfg damage <id>

Flags:
`, out, errOut)
	asJSON := fs.Bool("json", false, "write the list as JSON to standard output")
	wanted, code, ok := fs.atMostOneName(args)
	if !ok {
		return code
	}

	if wanted == "" {
		if *asJSON {
			return renderJSON(everyDamageEntry(), out, errOut)
		}
		listDamages(out)
		return ExitOK
	}

	d, err := damage.Get(wanted)
	if err != nil {
		// The registry already names the damages it knows, so the message is
		// written once rather than here as well.
		return refused(errOut, err)
	}
	if *asJSON {
		return renderJSON([]describe.Damage{describe.DamageOf(d)}, out, errOut)
	}
	describeOneDamage(d, out)
	return ExitOK
}
