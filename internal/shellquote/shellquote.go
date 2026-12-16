// Package shellquote writes a value as one argument of a line a person pastes
// into a terminal. It is the one place this rule lives: the window's Copy
// command button reaches it through internal/commandline, and the request kits
// of tfg tool api-requests through their run lines, which sit below the
// surfaces and cannot reach that package.
package shellquote

import "strings"

// Shell is the syntax a line is written in.
type Shell int

const (
	// PowerShell is what Windows opens a terminal with, both Windows
	// PowerShell 5.1 and PowerShell 7.
	PowerShell Shell = iota + 1
	// POSIX is sh and the shells that read its quoting the same way: bash and
	// zsh, which is what macOS and Linux open a terminal with.
	POSIX
)

// For is the shell a terminal on this system opens with, by the name Go gives
// the system.
//
// One per system rather than a choice on the screen, the decision the owner
// made for the same button in QA Data Generator. cmd.exe is not one of them: it
// expands %NAME% even inside quotes, and a line pasted there has no way to keep
// a value from being read as a variable.
func For(goos string) Shell {
	if goos == "windows" {
		return PowerShell
	}
	return POSIX
}

// Quote writes a value so that the shell reads it as one argument and as
// nothing else.
//
// Every value outside a short list is quoted, not only one with a space. A value
// is often the name of a folder or a file, and a name may carry what a shell
// reads as code: in PowerShell a semicolon starts a second command and $( runs
// one inside double quotes. Single quotes in both shells take the text as it
// stands, and the one character that has to be written differently inside them
// is the single quote itself - so that is the only part that follows the system.
func Quote(value string, s Shell) string {
	if bare(value, s) {
		return value
	}
	if s == PowerShell {
		return "'" + powerShellQuotes.Replace(value) + "'"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// powerShellQuotes doubles every character PowerShell reads as a single quote:
// the plain one and four typographic forms of it. Measured with the parser of
// PowerShell 7 in QA Data Generator on 2026-10-26: each of the four, left single
// inside quotes, closed them and gave the line a second command. Written as
// numbers so that this file stays plain ASCII.
var powerShellQuotes = strings.NewReplacer(
	"'", "''",
	string(rune(0x2018)), strings.Repeat(string(rune(0x2018)), 2),
	string(rune(0x2019)), strings.Repeat(string(rune(0x2019)), 2),
	string(rune(0x201A)), strings.Repeat(string(rune(0x201A)), 2),
	string(rune(0x201B)), strings.Repeat(string(rune(0x201B)), 2),
)

// bare reports whether a value means only itself in the shell as it stands.
//
// ASCII letters and digits and eight marks, with the backslash as well in
// PowerShell, where it separates the parts of a path and means nothing else.
// Everything outside ASCII is quoted, because PowerShell reads some of those
// characters as quotes and dashes. The comma is quoted although sh would leave
// it alone, because PowerShell reads an unquoted comma as a list.
//
// Two first characters are quoted wherever they stand: a dash, which a shell
// may read as the start of a flag of its own, and an equals sign, which zsh
// expands into the path of the program named after it.
func bare(value string, s Shell) bool {
	if value == "" || value[0] == '-' || value[0] == '=' {
		return false
	}
	for _, c := range value {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.ContainsRune("_-./:=+%", c):
		case c == '\\' && s == PowerShell:
		default:
			return false
		}
	}
	return true
}
