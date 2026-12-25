// Part of package cli. See cli.go.
package cli

import (
	"flag"
	"fmt"
	"regexp"
	"strings"
)

// What the flag package says about a flag it cannot read, in the words of this
// tool.
//
// The package answers "invalid value "1,5" for flag -count: parse error". That
// names the flag with one dash where the help writes two, and "parse error" says
// nothing about what would have been accepted. Every other refusal starts with
// "tfg:" and says what to type instead, so these do too.
//
// The complaint is read as text because the package offers nothing else: its two
// reasons are errors it does not export. A wording it changes one day comes
// through as it is, and TestAFlagThatCannotBeReadIsRefusedInPlainWords is red
// then.
var (
	quoted     = `("(?:[^"\\]|\\.)*")`
	wrongValue = regexp.MustCompile(`(?s)^invalid value ` + quoted + ` for flag -([^ :]+): (.*)$`)
	wrongYes   = regexp.MustCompile(`(?s)^invalid boolean value ` + quoted + ` for -([^ :]+): `)
)

// plainly is one complaint of the flag package as this tool says it.
func plainly(complaint string) string {
	if m := wrongValue.FindStringSubmatch(complaint); m != nil {
		return wrongValueOf(m[2], m[1], m[3])
	}
	if m := wrongYes.FindStringSubmatch(complaint); m != nil {
		return fmt.Sprintf("--%s takes true or false, and was given %s. Write --%s on its own to turn it on, or leave it out", m[2], m[1], m[2])
	}
	if name, ok := strings.CutPrefix(complaint, "flag provided but not defined: -"); ok {
		return "there is no flag --" + name
	}
	if name, ok := strings.CutPrefix(complaint, "flag needs an argument: -"); ok {
		return fmt.Sprintf("--%s needs a value after it", name)
	}
	if typed, ok := strings.CutPrefix(complaint, "bad flag syntax: "); ok {
		return "a flag is two dashes and a name, and this is neither a flag nor a file: " + typed
	}
	return complaint
}

// wrongValueOf is a value a flag does not take. The flags that hold a number are
// all whole numbers, so the two reasons the package has are about those. Any
// other reason is a sentence of ours, from the flag's own Set.
func wrongValueOf(name, value, reason string) string {
	switch reason {
	case "parse error":
		return fmt.Sprintf("--%s takes a whole number, for example --%s 5, and was given %s", name, name, value)
	case "value out of range":
		return fmt.Sprintf("--%s was given %s, which has more digits than this tool can count with. Give a shorter number", name, value)
	}
	return fmt.Sprintf("--%s was not understood: %s", name, reason)
}

// Parse reads the flags in args, and refuses one that was given an empty value.
//
// An empty value is what a script passes when the variable behind it was never
// set. Until 2026-12-25 it was read as the flag not being there: "--expected="
// made the files with no expectation, and "cleanup --against=" went on to the
// folder of the manifest instead of the one the script meant.
func (o *opening) Parse(args []string) error {
	if err := o.FlagSet.Parse(args); err != nil {
		return err
	}
	name := givenNothing(o.FlagSet)
	if name == "" {
		return nil
	}
	err := fmt.Errorf("--%s was given an empty value. Give it one or leave the flag out. In a script, check that the variable behind it is set", name)
	_, _ = fmt.Fprintln(o.Output(), err)
	return err
}

// givenNothing is the first flag of text that was written with nothing in it, or
// "" when there is none.
func givenNothing(fs *flag.FlagSet) string {
	found := ""
	fs.Visit(func(f *flag.Flag) {
		if held, ok := f.Value.(flag.Getter); ok && found == "" && held.Get() == "" {
			found = f.Name
		}
	})
	return found
}
