// Part of package cli. See cli.go.
package cli

import (
	"flag"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// opening is what a command does before it does anything of its own: it
// declares its flags, answers --help and reads what was typed after its name.
// One of them for every command, so --help lands on standard output and a wrong
// flag ends with the usage code whichever command it was.
type opening struct {
	*flag.FlagSet
	out, errOut io.Writer
	// help prints what the command is and takes.
	help func(w io.Writer)
}

// open starts the command called name, whose help is text. A text that ends
// with the heading "Flags:" gets the flags listed under it, as they stand when
// the help is printed.
func open(name, text string, out, errOut io.Writer) *opening {
	o := &opening{FlagSet: flag.NewFlagSet(name, flag.ContinueOnError), out: out, errOut: errOut}
	o.SetOutput(inSight{errOut})
	o.help = func(w io.Writer) {
		fmt.Fprint(w, text)
		if !strings.HasSuffix(text, "\nFlags:\n") {
			return
		}
		was := o.Output()
		o.SetOutput(w)
		printFlags(o.FlagSet)
		o.SetOutput(was)
	}
	// Pointed at wherever the set is writing at that moment rather than at
	// errOut, so a caller that holds the complaint back to answer it better
	// gets the whole of it, the help included.
	o.Usage = func() {
		to := o.Output()
		if complaint, ok := to.(inSight); ok {
			// The help is laid out in lines, and it is ours.
			to = complaint.to
		}
		o.help(to)
	}
	return o
}

// inSight writes what the flag package says in the words of this tool, with every
// character shown.
//
// That package repeats a flag it does not know as it was typed. A flag copied
// from a page can hold a character of no width, and then the answer was that
// -yes is not defined, under a help text listing -yes. Found by FuzzCommandLine
// on 2026-12-22. Each complaint is one line and one write, so a tab and a line
// break inside it belong to what was typed and are shown as well.
type inSight struct{ to io.Writer }

func (s inSight) Write(p []byte) (int, error) {
	if _, err := fmt.Fprintln(s.to, "tfg: "+core.Shown(plainly(strings.TrimSuffix(string(p), "\n")))); err != nil {
		return 0, err
	}
	return len(p), nil
}

// read reads the flags in args. When ended is true the command is over with
// code and has said why: help was asked for, or a flag was wrong.
func (o *opening) read(args []string) (code int, ended bool) {
	if helpRequested(args) {
		o.help(o.out)
		return ExitOK, true
	}
	if err := o.Parse(args); err != nil {
		return ExitUsage, true
	}
	return ExitOK, false
}

// oneFile reads the arguments of a command that works on one file. kind is what
// sort of file and example a name for one. When ok is false the command is over
// with code and has said why.
func (o *opening) oneFile(args []string, kind, example string) (file string, code int, ok bool) {
	leading, rest := splitLeadingPath(args)
	if code, ended := o.read(rest); ended {
		return "", code, false
	}
	file, ok = o.onePath(leading)
	if !ok {
		fmt.Fprintf(o.errOut, "tfg: %s takes one %s file. Example: tfg %s %s\n", o.Name(), kind, o.Name(), example)
		return "", ExitUsage, false
	}
	if err := mustBeFile(file, path.Base(example), o.Name()); err != nil {
		fmt.Fprintf(o.errOut, "tfg: %s\n", describeError(err))
		return "", ExitUsage, false
	}
	return file, ExitOK, true
}

// onePath resolves the single file a command works on, accepting it either
// before or after the flags.
//
// Both forms are in circulation. docs/CLI.md writes "tfg verify manifest.json
// --against dir" and a person who has just typed "tfg recipe fmt --check f"
// expects the other order to work too. Turning one of them into a usage error
// is a papercut with nothing on the other side of it.
//
// Anything else - no path, or two - is a real mistake and says so.
func (o *opening) onePath(leading string) (string, bool) {
	switch {
	case leading != "" && o.NArg() == 0:
		return leading, true
	case leading == "" && o.NArg() == 1:
		return o.Arg(0), true
	}
	return "", false
}

// atMostOneName reads the arguments of a command that lists things, or
// describes the one it was asked about. name is empty for the whole list. When
// ok is false the command is over with code and has said why.
//
// Two names are refused rather than answered about the first. Silence about an
// argument somebody typed is the shape untouchable rule 6 forbids: measured on
// 2026-09-09, "tfg formats png svg" described png, ignored svg and ended with
// zero, so a script asking about the wrong thing got a confident answer about
// something else (O196).
func (o *opening) atMostOneName(args []string) (name string, code int, ok bool) {
	leading, rest := splitLeadingPath(args)
	if code, ended := o.read(rest); ended {
		return "", code, false
	}
	names := o.Args()
	if leading != "" {
		names = append([]string{leading}, names...)
	}
	switch len(names) {
	case 0:
		return "", ExitOK, true
	case 1:
		return names[0], ExitOK, true
	}
	fmt.Fprintf(o.errOut, "tfg: asked about %s at once, and this describes one at a time. "+
		"Run it again with a single name, or with none for the whole list.\n", strings.Join(core.ShownEach(names), ", "))
	return "", ExitUsage, false
}

// helpRequested reports whether these arguments explicitly ask for help.
//
// The question has to be settled before the flag package parses. By the time
// it hands back ErrHelp it has already printed the text to the stream the set
// was pointed at, and it reports the parse as a failure - so an answer arrives
// on the channel meant for complaints, with the ending that means the caller
// typed something wrong.
//
// Scanning stops at "--", after which nothing is a flag any more. A value that
// happens to read as "--help" is therefore taken as a request for help, which
// is the harmless way to be wrong about it.
func helpRequested(args []string) bool {
	for _, a := range args {
		switch a {
		case "--":
			return false
		case "-h", "-help", "--help":
			return true
		}
	}
	return false
}

// splitLeadingPath takes the file a command works on off the front of the
// arguments, leaving the rest for flag parsing.
//
// It has to be first. A path recognised anywhere in the list could not be told
// apart from the value of a flag, so "--seed 5" would turn 5 into a file name.
//
// Every command that takes a file uses this, so "tfg verify m.json --against
// x" and "tfg generate r.yaml --seed 9" read the same way round. The flag
// package on its own stops at the first non flag argument, which turns the
// documented form of a command into a usage error.
func splitLeadingPath(args []string) (string, []string) {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	return "", args
}
