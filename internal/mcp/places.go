package mcp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
)

// folders are the only places on the disk an assistant reads and writes in. The
// first is where a path that is not a full one starts.
type folders []string

// errNoFolder is every request about the disk while no folder is open.
var errNoFolder = errors.New("no folder is open to assistants, so nothing on the disk can be read or written. " +
	"Ask the person to open one with: tfg mcp allow read --folder <dir>, or with: tfg mcp allow act --folder <dir> to have files made in it as well. They can also do it in the window, under Preferences, AI assistants. " +
	"plan_files, list_catalog and describe work without a folder." + withUvx)

// place is where a path from an assistant is on the disk, or why it may not go
// there.
//
// The path may come from a page or a file the model read, so it is hostile until
// shown otherwise. Three questions, and the first is asked of the text alone,
// before anything touches the disk: opening a path of another computer on
// Windows already connects to it. Then whether it stays inside a folder as
// written, and last whether it still does once the links on the way are
// followed - core.Boundary, which refuses a junction it cannot follow. Resolving
// the path and comparing does not see a junction at all, measured on 2026-12-22
// (tools/probes/confine).
func (f folders) place(asked string) (string, error) {
	if len(f) == 0 {
		return "", errNoFolder
	}
	if assistants.IsNetworkPath(asked) {
		return "", f.outside(asked, "it is on another computer or names a device")
	}
	folder, inside := f[0], fromHome(asked)
	if filepath.IsAbs(inside) {
		var ok bool
		if folder, inside, ok = f.holding(inside); !ok {
			return "", f.outside(asked, "it is somewhere else on the disk")
		}
	}
	if inside == "" || filepath.Clean(inside) == "." {
		return folder, nil
	}
	if why := core.ContainmentProblem(inside); why != "" {
		return "", f.outside(asked, why)
	}
	if !filepath.IsLocal(inside) {
		return "", f.outside(asked, "the name in it stands for a device on this system")
	}
	full := filepath.Join(folder, inside)
	if core.NewBoundary(folder).Escapes(full) {
		return "", f.outside(asked, "a link on the way leads out of the folder, or cannot be followed to tell")
	}
	return full, nil
}

// fromHome is a path that starts at ~ written out. The home folder is shortened
// to that in every sentence the model reads (sentence), so it comes back that
// way.
func fromHome(path string) string {
	rest, ok := strings.CutPrefix(path, "~")
	if !ok || rest != "" && !os.IsPathSeparator(rest[0]) && rest[0] != '/' {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return home + rest
}

// holding is the open folder a full path is written inside of, and the rest of
// the path.
func (f folders) holding(full string) (folder, inside string, ok bool) {
	for _, folder := range f {
		inside, err := filepath.Rel(folder, full)
		if err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
			return folder, inside, true
		}
	}
	return "", "", false
}

func (f folders) outside(asked, why string) error {
	return fmt.Errorf("the path %s cannot be used, because %s. Assistants work only inside: %s. Give a path in there. "+
		"The person can open another folder with: tfg mcp allow read --folder <dir>",
		core.ShownExactly(protocol.Clean(asked, 200)), why, strings.Join(f, ", "))
}

// sentence is an error as the model reads it: this program's own English, with
// the home folder shortened, since the name of an account is in it and what the
// model reads goes to the company that runs the model.
func sentence(err error) string {
	text := describe.Error(err)
	if home, homeErr := os.UserHomeDir(); homeErr == nil && len(home) > 1 {
		text = strings.ReplaceAll(text, home, "~")
	}
	return text
}
