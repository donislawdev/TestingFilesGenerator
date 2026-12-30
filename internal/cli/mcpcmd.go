// Part of package cli. See cli.go.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp"
)

const mcpUsage = `tfg mcp - let an AI assistant on this computer plan and make test files.

Everything is off until you allow it here or in the window, under Preferences,
AI assistants. Nothing listens on the network: the assistant app starts tfg on
this computer and talks to it directly. What tfg answers goes on to the company
that runs the assistant, so open a folder made for test files.

Usage:
  tfg mcp allow read [--folder <dir>]   let assistants ask what can be made, plan
                                        it, and read files in the folder
  tfg mcp allow act [--folder <dir>]    let them make files in the folder as well
  tfg mcp config <app>                  the text that adds tfg to an assistant app
  tfg mcp status [--json]               what is allowed now
  tfg mcp deny [act] [--folder <dir>]   stop allowing it: everything, only making
                                        files, or one folder
  tfg mcp                               the server, which the assistant app starts

A change works from the next thing an assistant asks for. An assistant can
remove only files it made itself, and never writes over a file.
`

// mcpCmd answers "tfg mcp": what assistants may do, how to add this program to
// one, and the server itself.
//
// The server is the command without a word after it, because that is the line in
// the settings of every assistant app and it stays short there. A person who
// types it to see what happens gets the help instead of a program that waits.
func mcpCmd(ctx context.Context, args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		return mcpServe(ctx, out, errOut)
	}
	if helpRequested(args) {
		fmt.Fprint(out, mcpUsage)
		return ExitOK
	}
	store, err := assistants.Open()
	if err != nil {
		return refused(errOut, err)
	}
	switch args[0] {
	case "allow":
		return mcpAllow(store, args[1:], out, errOut)
	case "deny":
		return mcpDeny(store, args[1:], out, errOut)
	case "status":
		return mcpStatus(store, args[1:], out, errOut)
	case "config":
		return mcpConfig(args[1:], out, errOut)
	}
	fmt.Fprintf(errOut, "tfg: mcp has no operation %q. It takes allow, deny, status or config, and nothing after it to start the server.\n\n", args[0])
	fmt.Fprint(errOut, mcpUsage)
	return ExitUsage
}

// mcpServe is the server, on the two pipes the assistant app holds.
func mcpServe(ctx context.Context, out, errOut io.Writer) int {
	if info, err := os.Stdin.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
		fmt.Fprint(errOut, "tfg: this is the server an assistant app starts, and here nobody is on the other end. To set one up, run: tfg mcp config <app>\n\n")
		fmt.Fprint(errOut, mcpUsage)
		return ExitUsage
	}
	store, err := assistants.Open()
	if err != nil {
		return refused(errOut, err)
	}
	// Every byte on standard output is read as a message, so anything else that
	// prints there - a library, a line left in by mistake - goes to the log.
	was := os.Stdout
	os.Stdout = os.Stderr
	defer func() { os.Stdout = was }()
	mcp.Serve(ctx, mcp.Connection{Store: store, In: os.Stdin, Out: out, Log: errOut})
	if ctx.Err() != nil {
		return ExitInterrupted
	}
	return ExitOK
}

// mcpAllow turns a permission on. It only ever adds: the way to take one back is
// deny, so reading a line says which way it goes.
func mcpAllow(store assistants.Store, args []string, out, errOut io.Writer) int {
	what, rest := splitLeadingPath(args)
	fs := open("mcp allow", mcpUsage, out, errOut)
	folder := fs.String("folder", "", "a folder assistants may use")
	if code, ended := fs.read(rest); ended {
		return code
	}
	if what != "read" && what != "act" || fs.NArg() > 0 {
		fmt.Fprintln(errOut, "tfg: mcp allow takes read or act. Example: tfg mcp allow act --folder ./test-files")
		return ExitUsage
	}
	full := ""
	if *folder != "" {
		var err error
		if full, err = store.Folder(*folder); err != nil {
			fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
			return ExitUsage
		}
	}
	return mcpChange(store, func(set assistants.Settings, _ error) (assistants.Settings, error) {
		// A file that cannot be used counts as nothing allowed, and giving the
		// permission again is what its own message says to do.
		set.Read, set.Act = true, set.Act || what == "act"
		return set.With(full), nil
	}, out, errOut)
}

// mcpDeny takes a permission back. With nothing after it, all of them.
func mcpDeny(store assistants.Store, args []string, out, errOut io.Writer) int {
	what, rest := splitLeadingPath(args)
	fs := open("mcp deny", mcpUsage, out, errOut)
	folder := fs.String("folder", "", "a folder assistants may no longer use")
	if code, ended := fs.read(rest); ended {
		return code
	}
	if what != "" && what != "act" || fs.NArg() > 0 {
		fmt.Fprintln(errOut, "tfg: mcp deny takes act, --folder, or nothing to stop allowing everything. Example: tfg mcp deny act")
		return ExitUsage
	}
	if what == "" && *folder == "" {
		return mcpChange(store, func(assistants.Settings, error) (assistants.Settings, error) { return assistants.Settings{}, nil }, out, errOut)
	}
	return mcpChange(store, assistants.Partly(func(set assistants.Settings) (assistants.Settings, error) {
		set.Act = set.Act && what != "act"
		if *folder == "" {
			return set, nil
		}
		left, was, err := set.Closed(*folder)
		if err == nil && !was {
			err = &notOpenError{folder: *folder, open: set.Folders}
		}
		return left, err
	}), out, errOut)
}

// notOpenError is closing a folder that is not open.
type notOpenError struct {
	folder string
	open   []string
}

func (e *notOpenError) Error() string {
	open := "none"
	if len(e.open) > 0 {
		open = strings.Join(core.ShownEach(e.open), ", ")
	}
	return fmt.Sprintf("%s is not open to assistants. Open now: %s", core.Shown(e.folder), open)
}

// mcpChange changes the permission and says what it came to, so a person never
// has to ask separately whether it took.
func mcpChange(store assistants.Store, edit func(assistants.Settings, error) (assistants.Settings, error), out, errOut io.Writer) int {
	set, err := store.Change(edit)
	var notOpen *notOpenError
	if errors.As(err, &notOpen) {
		fmt.Fprintf(errOut, "tfg: %s\n", notOpen)
		return ExitUsage
	}
	if errors.Is(err, assistants.ErrFull) {
		err = fmt.Errorf("%w, with: tfg mcp deny --folder <dir>", err)
	}
	if err != nil {
		return refused(errOut, err)
	}
	fmt.Fprint(out, allowedNow(set))
	return ExitOK
}

// mcpAllowed is what is allowed, for a script.
type mcpAllowed struct {
	Read    bool     `json:"read"`
	Act     bool     `json:"act"`
	Folders []string `json:"folders"`
	File    string   `json:"file"`
}

func mcpStatus(store assistants.Store, args []string, out, errOut io.Writer) int {
	fs := open("mcp status", mcpUsage, out, errOut)
	asJSON := fs.Bool("json", false, "write it as JSON to standard output")
	if code, ended := fs.read(args); ended {
		return code
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(errOut, "tfg: mcp status takes nothing but --json, and got %q\n", fs.Arg(0))
		return ExitUsage
	}
	set, err := store.Load()
	if err != nil {
		return refused(errOut, err)
	}
	if *asJSON {
		folders := set.Folders
		if folders == nil {
			folders = []string{}
		}
		return renderJSON(mcpAllowed{Read: set.Read, Act: set.Act, Folders: folders, File: store.Path()}, out, errOut)
	}
	fmt.Fprint(out, allowedNow(set))
	return ExitOK
}

// allowedNow is what is allowed, as a person reads it.
func allowedNow(set assistants.Settings) string {
	if !set.Read {
		return "AI assistants are not allowed to use tfg.\nTo let them ask and read: tfg mcp allow read --folder <dir>\nTo let them make files as well: tfg mcp allow act --folder <dir>\n"
	}
	var b strings.Builder
	b.WriteString("AI assistants may ask what can be made, plan it, and read files in the open folders.\n")
	if set.Act {
		b.WriteString("They may make files there as well, and remove the ones they made.\n")
	} else {
		b.WriteString("They may not make files. To allow it: tfg mcp allow act\n")
	}
	if len(set.Folders) == 0 {
		b.WriteString("No folder is open, so for now they can only ask and plan. To open one: tfg mcp allow read --folder <dir>\n")
		return b.String()
	}
	b.WriteString("Open folders:\n")
	for _, f := range set.Folders {
		fmt.Fprintf(&b, "  %s\n", core.Shown(f))
	}
	return b.String()
}

// mcpConfig prints what adds this program to an assistant app. The text goes to
// standard output and what to do with it to standard error, so it can be piped
// into a file as it is.
func mcpConfig(args []string, out, errOut io.Writer) int {
	fs := open("mcp config", mcpUsage, out, errOut)
	id, code, ok := fs.atMostOneName(args)
	if !ok {
		return code
	}
	app, known := assistants.AppByID(id)
	if !known {
		var ids []string
		for _, a := range assistants.Apps() {
			ids = append(ids, a.ID)
		}
		what := "takes the app to set up"
		if id != "" {
			what = fmt.Sprintf("has no text for %q", id)
		}
		fmt.Fprintf(errOut, "tfg: mcp config %s. Give one of: %s\n", what, strings.Join(ids, ", "))
		return ExitUsage
	}
	exe, err := os.Executable()
	if err != nil {
		return refused(errOut, errors.New("this program cannot tell where it is installed, so there is nothing to give the assistant app. Start tfg by its full path and run the command again"))
	}
	fmt.Fprintf(errOut, "%s\n\n", app.HowTo())
	fmt.Fprintln(out, app.Setup(assistants.Program(exe, runtime.GOOS), runtime.GOOS))
	return ExitOK
}
