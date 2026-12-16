package commandline

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/shellquote"
)

// Shell is the syntax a line is written in. The quoting rule lives in
// internal/shellquote, which the request kits below the surfaces use too.
type Shell = shellquote.Shell

// The shells a line is written for.
const (
	PowerShell = shellquote.PowerShell
	POSIX      = shellquote.POSIX
)

// ShellFor is the shell a terminal on this system opens with (shellquote.For).
func ShellFor(goos string) Shell { return shellquote.For(goos) }

// quote writes a value so that the shell reads it as one argument and as
// nothing else (shellquote.Quote).
func quote(value string, s Shell) string { return shellquote.Quote(value, s) }

// olderPowerShellDiffers reports whether Windows PowerShell 5.1 hands this value
// to a program differently from PowerShell 7.3 and later.
//
// Measured on 2026-11-25 on this project's own machine, 5.1.26100 against
// 7.7.0, with the same line given to a program that prints what it received.
// 5.1 does not escape a double quote when it builds the command line, so 'a"b'
// arrives as ab, and it wraps a value holding a space in quotes without
// doubling a backslash at its end, so 'C:\My Dir\' swallows the closing quote
// and the next argument with it. 7.7 gets both right, and no one line is right
// in both, so the window says which PowerShell the line needs instead. 7.3 is
// the first that builds the line this way by default - the documentation of
// $PSNativeCommandArgumentPassing - and 7.0 to 7.2 hand values over as 5.1 does.
func olderPowerShellDiffers(value string) bool {
	if strings.ContainsRune(value, '"') {
		return true
	}
	return strings.ContainsAny(value, " \t") && strings.HasSuffix(value, `\`)
}

// writable refuses a value no line can carry.
//
// A line break would end the command in the middle of a value, and a terminal
// pasting it would run the first half. Every other control character is refused
// with it, because it cannot be seen in the line it would be pasted as.
func writable(value, setting string) error {
	if !utf8.ValidString(value) {
		return &Unwritable{Setting: setting, Reason: NotText}
	}
	for _, c := range value {
		if unicode.IsControl(c) || c == 0x2028 || c == 0x2029 {
			return &Unwritable{Setting: setting, Reason: ControlCharacter}
		}
	}
	return nil
}

// Reason is why a value cannot be written on a command line.
type Reason int

const (
	// ControlCharacter is a line break, a tab or another character that
	// cannot be seen.
	ControlCharacter Reason = iota + 1
	// NotText is a value that is not valid UTF-8.
	NotText
	// CommaInDamage is a comma in a setting of a damage, which --damage uses
	// to separate its settings and has no way to escape.
	CommaInDamage
	// LeadingDash is an argument starting with a dash, which the command
	// would read as a flag.
	LeadingDash
	// EndsText is a line of a file a Script saves that the shell would read
	// as the end of the text - see Script.Write.
	EndsText
)

// Unwritable is a value the line cannot carry, and the setting it came from.
type Unwritable struct {
	Setting string
	Reason  Reason
}

func (u *Unwritable) Error() string {
	switch u.Reason {
	case ControlCharacter:
		return u.Setting + " holds a line break or another control character, which a command line cannot carry"
	case NotText:
		return u.Setting + " is not valid text"
	case CommaInDamage:
		return u.Setting + " holds a comma, and --damage separates its settings with commas"
	case LeadingDash:
		return u.Setting + " starts with a dash, which the command would read as a flag"
	case EndsText:
		return "a line of the file would end the text the shell saves before the file is whole"
	}
	return u.Setting + " cannot be written on a command line"
}
