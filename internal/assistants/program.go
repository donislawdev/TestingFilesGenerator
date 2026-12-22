package assistants

import (
	"slices"
	"strings"
)

// Program is the command an assistant app starts this program with, when exe is
// the full path of the running tfg.
//
// The path itself, except where it is one of a runner that keeps the program in
// its cache for the moment: npx and uvx put it in a folder named after a hash
// and clean it away later, so the command there is the runner's own. Windows
// starts npx through cmd, because it is a batch file there and an app starts a
// program without a shell - and so is the tfg.cmd that npm puts on PATH.
func Program(exe, goos string) []string {
	folders := strings.FieldsFunc(exe, func(r rune) bool { return r == '/' || r == '\\' })
	switch {
	case slices.Contains(folders, "_npx"):
		npx := []string{"npx", "-y", ServerName}
		if goos == "windows" {
			return append([]string{"cmd", "/c"}, npx...)
		}
		return npx
	case slices.Contains(folders, "archive-v0"):
		return []string{"uvx", "--from", ServerName, "tfg"}
	case goos == "windows" && (strings.HasSuffix(strings.ToLower(exe), ".cmd") || strings.HasSuffix(strings.ToLower(exe), ".bat")):
		return []string{"cmd", "/c", exe}
	}
	return []string{exe}
}
