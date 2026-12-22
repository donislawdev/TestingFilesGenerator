package apitest

import (
	"bufio"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// kit is what every request of one kit shares, checked and read from the
// settings.
type kit struct {
	url   string
	post  bool
	field string
	// accept and reject are the statuses that mean the server took a file
	// and turned one away. Everything else is a failure with a cause.
	accept, reject codeSet
	// bearer is a kit that sends a token, read from the environment when it
	// runs and never written into it.
	bearer bool
	// self is the name of the kit's file, and manifest the way from the
	// kit's folder to the manifest - both only for the lines that tell a
	// person how to run it.
	self, manifest string
	// bodies marks a kit holding at least one request body, known only once
	// every entry has been read - so only JMeter's plan, written after its
	// list, can take its sampler from it.
	bodies bool
}

// writer writes one kit as its requests arrive: the start, one request at a
// time in the order of the manifest, and the end.
type writer interface {
	begin() error
	add(r request) error
	end() error
}

// target is one tool a kit can be written for, and what that tool can and
// cannot send - measured, docs/API-TESTING-2026-12-16.md section 10.8.
type target struct {
	id string
	// suffix ends the name of the kit's file, after the stem of the
	// manifest's name and "-api".
	suffix string
	// plan is JMeter's second file: the kit is then the list of files, and
	// the plan beside it reads that list.
	plan func(k kit, list string) []byte
	// planSuffix ends the name of the plan.
	planSuffix string
	// anyName is a tool that sends a file under a name of its own choosing.
	// The others send the name on the disk, and a file whose recipe asked for
	// another name cannot be sent by them.
	anyName bool
	// carries says whether the kit's file can hold a path, when not every
	// path can be held.
	carries func(path string) bool
	// alters says whether the tool changes a name on its way to the server.
	alters func(name string) bool
	// byCodePage is a tool one common build of which opens a file through
	// the code page of the system, and so cannot open a path holding a
	// character outside it. The curl.exe Git Bash finds on Windows is one:
	// with code page 1252 it stops with error 26 at the first such path, as
	// a GitHub runner does, and the curl.exe of Windows does not (Git for
	// Windows 2.56.1, curl 8.23.0, measured 2026-12-16).
	byCodePage bool
	// judged is a kit whose run prints the lines tfg tool api-judge reads.
	judged bool
	open   func(w *bufio.Writer, k kit) writer
	// folder is a tool whose kit is a folder of files rather than one, and
	// which reads every path from inside that folder. open is not used then.
	folder func(f *core.Folder, k kit) writer
}

// The tools a kit is written for.
const (
	targetCurl    = "curl"
	targetPostman = "postman"
	targetBruno   = "bruno"
	targetK6      = "k6"
	targetJMeter  = "jmeter"
)

// targets is every tool a kit can be written for, by id.
var targets = map[string]*target{
	targetCurl: {
		id: targetCurl, suffix: ".curl", anyName: true, judged: true,
		// curl writes a quote, a carriage return and a line feed in a name
		// as %22, %0D and %0A, the way a browser does (7.88.1 to 8.24.0).
		alters:     holdsAny(`"` + "\r\n"),
		byCodePage: runtime.GOOS == "windows",
		open:       func(w *bufio.Writer, k kit) writer { return &curlWriter{w: w, k: k} },
	},
	targetPostman: {
		id: targetPostman, suffix: ".postman_collection.json",
		// Newman 6.1.3 puts a variable it knows in place of {{its name}} in
		// the path of a file, {{tfg_url}} and {{$guid}} among them, then
		// sends the request without the file it cannot find and counts it
		// as passed. A path holding {{ is left out rather than sent empty.
		carries: func(path string) bool { return !strings.Contains(path, "{{") },
		// It writes a quote in a name as it is, which ends the quoted name
		// early.
		alters: holdsAny(`"`),
		open:   func(w *bufio.Writer, k kit) writer { return &postmanWriter{w: w, k: k} },
	},
	targetBruno: {
		id: targetBruno, suffix: "-bruno",
		// Bruno CLI 4.4.0 puts a variable in place of {{its name}} in the
		// path of a file too, and then fails the request for a file it
		// cannot find. A path holding {{ is left out rather than sent to
		// fail (section 12.2).
		carries: func(path string) bool { return !strings.Contains(path, "{{") },
		// It writes a quote, a carriage return and a line feed in a name as
		// %22, %0D and %0A, as curl does.
		alters: holdsAny(`"` + "\r\n"),
		folder: func(f *core.Folder, k kit) writer { return &brunoWriter{f: f, k: k} },
	},
	targetK6: {
		id: targetK6, suffix: ".k6.js", anyName: true, judged: true,
		open: func(w *bufio.Writer, k kit) writer { return &k6Writer{w: w, k: k, at: map[string]int{}} },
	},
	targetJMeter: {
		id: targetJMeter, suffix: ".tsv", plan: jmeterPlan, planSuffix: ".jmx",
		// The list is read a line at a time, and whether JMeter takes a
		// line break inside a quoted field was not measured, so a path
		// holding one is left out rather than sent somewhere else.
		carries: func(path string) bool { return !strings.ContainsAny(path, "\r\n") },
		// JMeter 5.6.3 writes a quote as %22.
		alters: holdsAny(`"`),
		open:   func(w *bufio.Writer, k kit) writer { return &jmeterWriter{w: w, k: k} },
	},
}

// targetNames is the ids of the targets, sorted.
func targetNames() []string {
	return []string{targetBruno, targetCurl, targetJMeter, targetK6, targetPostman}
}

// holdsAny is a test for a name holding any of these characters.
func holdsAny(chars string) func(string) bool {
	return func(name string) bool { return strings.ContainsAny(name, chars) }
}

// outsideASCII says whether a path holds a character past ASCII. Every code
// page of Windows holds ASCII, so only such a character can be missing from
// the one a tool opens files through.
func outsideASCII(path string) bool {
	return strings.IndexFunc(path, func(r rune) bool { return r >= utf8.RuneSelf }) >= 0
}

// commentSafe is a text that goes into a comment of a kit, with everything a
// comment could end on or hide made a question mark: a line break ends a
// comment of curl and of JavaScript, two hyphens one of XML.
func commentSafe(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < 0x20, r == 0x7f, r == 0x2028, r == 0x2029:
			b.WriteByte('?')
		default:
			b.WriteRune(r)
		}
	}
	return strings.ReplaceAll(b.String(), "--", "-?")
}
