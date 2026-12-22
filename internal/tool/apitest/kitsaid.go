package apitest

import (
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/shellquote"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// result is what a kit written comes to, as notes and as data.
func (run *kitRun) result(written []string) tool.Result {
	p := run.p
	data := &Kit{
		Manifest: run.manifest, Target: run.t.id, Files: written, Requests: p.requests,
		NotJudged: p.notJudged, Sanitized: p.sanitized, Renamed: orEmpty(p.renamed),
		LeftOut: KitLeftOut{
			NotWritten: orEmpty(p.notWritten), Missing: orEmpty(p.missing),
			CannotName: orEmpty(p.cannotName), CannotCarry: orEmpty(p.cannotCarry),
			NoHeader: orEmpty(p.noHeader),
		},
	}
	notes := []tool.Noted{
		{ID: noteWritten, Items: written},
		{ID: noteRequests, Items: []string{strconv.Itoa(p.requests)}},
		{ID: noteRun, Items: []string{runCommand(run.t, run.k)}},
	}
	if run.t.byCodePage {
		// The kit's own name is a path the tool opens too.
		n := run.p.outsideASCII
		if outsideASCII(run.k.self) {
			n++
		}
		notes = appendCount(notes, noteCodePage, n)
	}
	if run.t.judged {
		// Whole paths, because the line is run after a change into the
		// kit's folder, where a path relative to here leads nowhere.
		notes = append(notes, tool.Noted{ID: noteJudge, Items: []string{
			"tfg tool " + JudgeID + " " + quotedArg(absolute(run.manifest)) + " " + quotedArg(absolute(filepath.Join(run.out, "results.txt"))),
		}})
		notes = appendNote(notes, noteStatuses, run.k.ownStatuses())
	}
	if run.k.bearer {
		notes = append(notes, tool.Noted{ID: noteToken, Items: []string{tokenVariable}})
	}
	if sameFolder(run.out, filepath.Dir(run.manifest)) {
		notes = append(notes, tool.Noted{ID: noteBeside, Items: written})
	}
	notes = appendNote(notes, noteNotWritten, p.notWritten)
	notes = appendNote(notes, noteMissing, p.missing)
	notes = appendNote(notes, noteCannotName, p.cannotName)
	notes = appendNote(notes, noteCannotCarry, p.cannotCarry)
	notes = appendNote(notes, noteNoHeader, p.noHeader)
	notes = appendNote(notes, noteRenamed, p.renamed)
	notes = appendCount(notes, noteNotJudged, p.notJudged)
	notes = appendCount(notes, noteSanitized, p.sanitized)
	return tool.Result{Notes: notes, Data: data}
}

// runCommand is the line that runs a kit in its folder.
func runCommand(t *target, k kit) string {
	switch t.id {
	case targetPostman:
		// Newman looks for the files in the folder it runs in, so the note
		// says to run it there and the line needs no --working-dir.
		line := "newman run " + quotedArg(k.self)
		if k.bearer {
			line += " --env-var " + tokenVariable + "=<token>"
		}
		return line
	case targetBruno:
		return brunoRun(k)
	case targetK6:
		return "k6 run --log-format raw --log-output file=results.txt " + quotedArg(k.self)
	case targetJMeter:
		return "jmeter -n -t " + quotedArg(k.self) + " -l results.jtl"
	}
	curl := "curl"
	if runtime.GOOS == "windows" {
		// curl in Windows PowerShell 5.1 is another command.
		curl = "curl.exe"
	}
	return curl + " -K " + quotedArg(k.self) + " > results.txt"
}

// quotedArg is a path as one argument of a command a person copies into the
// terminal of this system, by the rule the window's Copy command uses: a name
// may hold $, a semicolon or a backtick, which a shell would read as code.
func quotedArg(s string) string {
	return shellquote.Quote(s, shellquote.For(runtime.GOOS))
}

// absolute is a path from the root, or the path as given when there is no
// working folder to start from.
func absolute(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// sameFolder says whether two paths name one folder.
func sameFolder(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	return errA == nil && errB == nil && absA == absB
}

// appendNote adds a note when it has something to say.
func appendNote(notes []tool.Noted, id string, items []string) []tool.Noted {
	if len(items) == 0 {
		return notes
	}
	return append(notes, tool.Noted{ID: id, Items: items})
}

// appendCount adds a note of a number when the number is not nought.
func appendCount(notes []tool.Noted, id string, n int) []tool.Noted {
	if n == 0 {
		return notes
	}
	return append(notes, tool.Noted{ID: id, Items: []string{strconv.Itoa(n)}})
}

// orEmpty is a list, never nil, so a script can count it without asking
// first whether it is there.
func orEmpty(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}
