package guard

import (
	"errors"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
)

// The Copy command button promises one thing: pasted into a terminal, the line
// makes what the screen would have made. These guards hold that promise rather
// than the presence of flags - each one pastes the copied line into the command
// line and compares the files with the files the window writes from the same
// form. A flag the command line no longer takes, a default that moved, a value
// written so the command line reads it differently: each makes different files
// or none, and turns these red. See docs, the analysis of 2026-11-25.

// withoutProgram drops the word that starts tfg: the name, a path, or the
// call operator of PowerShell and the path after it.
func withoutProgram(words []string) []string {
	if len(words) > 1 && words[0] == "&" {
		return words[2:]
	}
	if len(words) > 0 {
		return words[1:]
	}
	return nil
}

// readLine splits a line the way the shell would, for the quoting this
// project writes: single quotes in both, a doubled quote inside them in
// PowerShell, and in sh a quote closed, a backslashed quote and a quote opened
// again. Anything outside that is refused rather than
// guessed at, so a line written in some other way fails here.
//
// A model of the shell, which is why it is not the only reader: the guard in
// copyquoting_test.go hands lines to the real shells.
func readLine(line string, s commandline.Shell) ([]string, error) {
	var words []string
	var word strings.Builder
	inWord, quoted := false, false
	runes := []rune(line)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch {
		case quoted && isSingleQuote(c, s) && s == commandline.PowerShell && i+1 < len(runes) && runes[i+1] == c:
			word.WriteRune(c)
			i++
		case quoted && isSingleQuote(c, s):
			quoted = false
		case quoted:
			word.WriteRune(c)
		case c == '\'' || (s == commandline.PowerShell && isSingleQuote(c, s)):
			quoted, inWord = true, true
		case c == '\\' && s == commandline.POSIX && i+1 < len(runes):
			word.WriteRune(runes[i+1])
			inWord = true
			i++
		case c == ' ':
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(c)
			inWord = true
		}
	}
	if quoted {
		return nil, errUnclosedQuote
	}
	if inWord {
		words = append(words, word.String())
	}
	return words, nil
}

// isSingleQuote is a character the shell reads as a single quote: the plain
// one, and in PowerShell four typographic ones as well.
func isSingleQuote(c rune, s commandline.Shell) bool {
	if c == '\'' {
		return true
	}
	return s == commandline.PowerShell && (c == 0x2018 || c == 0x2019 || c == 0x201A || c == 0x201B)
}

var errUnclosedQuote = errors.New("a quote is opened and never closed")
