package apitest

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// mostBruno is the most requests a Bruno collection is written with.
//
// The Bruno CLI keeps every request of a run in memory, about 38 KB each past
// a start of about 250 MB: 1 000 requests held 267-289 MB at the most and
// 10 000 held 612-631 MB, measured with Bruno CLI 4.4.0
// (docs/API-TESTING-2026-12-16.md section 12.2). The ceiling of Postman, for
// the same reason.
const mostBruno = 10000

// brunoCollection is the file that makes a folder a Bruno collection.
const brunoCollection = "opencollection.yml"

// The collection variables holding the statuses each request is checked
// against, as patterns.
const (
	acceptVariable = "tfg_accept"
	rejectVariable = "tfg_reject"
)

// brunoWriter writes a Bruno collection in its YAML format: a folder holding
// opencollection.yml and one file a request, which is the only shape the
// Bruno CLI runs - a collection with every request inside opencollection.yml
// sent none.
//
// Each request checks its status itself, with an assertion it declares
// against a pattern the collection keeps, and with no script at all: 300
// requests took 4 s that way and 52 s with the scripts of the Postman
// collection (section 12.2). A request the manifest does not judge declares
// none (MF5).
type brunoWriter struct {
	f *core.Folder
	k kit
	n int
}

func (b *brunoWriter) begin() error {
	var s strings.Builder
	s.WriteString("opencollection: 1.0.0\n\ninfo:\n  name: " + yamlString("tfg "+b.k.manifest) + "\n  version: \"1\"\n\n")
	s.WriteString("request:\n")
	if b.k.bearer {
		s.WriteString("  auth:\n    type: bearer\n    token: " + yamlString("{{"+tokenVariable+"}}") + "\n")
	}
	s.WriteString("  variables:\n")
	for _, v := range [][2]string{
		{urlVariable, b.k.url},
		{acceptVariable, "^" + regex(b.k.accept) + "$"},
		{rejectVariable, "^" + regex(b.k.reject) + "$"},
	} {
		s.WriteString("    - name: " + v[0] + "\n      value: " + yamlString(v[1]) + "\n")
	}
	about := "Requests that send the files " + b.k.manifest + " lists, written by tfg tool api-requests. " +
		"Each one checks the answer against what the manifest expects: " + acceptVariable + " holds the statuses that accept a file and " +
		rejectVariable + " the ones that refuse it. A file the manifest expects nothing of is sent without a check. " +
		"Run them in this folder: " + brunoRun(b.k) + "."
	s.WriteString("\ndocs:\n  content: " + yamlString(about) + "\n  type: text/markdown\n\nbundled: false\n")
	return b.f.Write(brunoCollection, []byte(s.String()))
}

func (b *brunoWriter) add(r request) error {
	if b.n == mostBruno {
		return &TooManyError{Target: targetBruno, Most: mostBruno}
	}
	b.n++
	var s strings.Builder
	s.WriteString("info:\n  name: " + yamlString(r.id+" "+r.name) + "\n  type: http\n  seq: " + strconv.Itoa(b.n) + "\n\n")
	method := methodPut
	if b.k.post {
		method = methodPost
	}
	s.WriteString("http:\n  method: " + method + "\n  url: " + yamlString("{{"+urlVariable+"}}") + "\n  body:\n")
	if b.k.post && !r.raw {
		s.WriteString("    type: multipart-form\n    data:\n      - name: " + yamlString(b.k.field) +
			"\n        type: file\n        value:\n          - " + yamlString(r.path) +
			"\n        contentType: " + yamlString(r.media) + "\n")
	} else {
		// The file as the whole body, under the type named here - measured
		// for PUT and for a multipart body under POST (section 12.2).
		s.WriteString("    type: file\n    data:\n      - filePath: " + yamlString(r.path) +
			"\n        contentType: " + yamlString(r.media) + "\n        selected: true\n")
	}
	s.WriteString("  auth: inherit\n")
	if r.outcome != manifest.OutcomeUnspecified {
		want := acceptVariable
		if judgedAs(r.outcome) == manifest.OutcomeReject {
			want = rejectVariable
		}
		s.WriteString("\nruntime:\n  assertions:\n    - expression: res.status\n      operator: matches\n      value: " +
			yamlString("{{"+want+"}}") + "\n")
	}
	// A redirect is the answer, not the way to one. And the address goes
	// as it was given: with encodeUrl on, Bruno wrote a slash in the query
	// as %2F.
	s.WriteString("\nsettings:\n  encodeUrl: false\n  timeout: 0\n  followRedirects: false\n  maxRedirects: 0\n")
	return b.f.Write(brunoFileName(b.n, r.id), []byte(s.String()))
}

func (b *brunoWriter) end() error { return nil }

// brunoFileName is the file of the nth request. A run of the Bruno CLI names
// each request by its file, so the id is in the name, after a number that
// keeps the order and keeps two ids apart that differ only in case on a disk
// that does not tell them apart. A colon, which an id may hold and Windows
// stores in no name, becomes an underscore, and a long id is cut.
func brunoFileName(n int, id string) string {
	const longest = 64
	id = strings.ReplaceAll(id, ":", "_")
	if len(id) > longest {
		id = id[:longest]
	}
	return fmt.Sprintf("%05d %s.yml", n, id)
}

// brunoRun is the line that runs a collection in its folder.
func brunoRun(k kit) string {
	if k.bearer {
		return "bru run --env-var " + tokenVariable + "=<token>"
	}
	return "bru run"
}

// yamlString is text as a YAML string in double quotes, which is a JSON
// string as well: UTF-8 as it is, and an escape for the quote, the backslash
// and every character YAML does not take in a stream as it is - C0, DEL, C1,
// U+FEFF, U+FFFE and U+FFFF - and for the two line separators of JavaScript.
// Every one of them in a name reached the server as it was, measured with
// Bruno CLI 4.4.0 (section 12.2).
func yamlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"', r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20, r == 0x7f, r >= 0x80 && r <= 0x9f, r == 0x2028, r == 0x2029, r == 0xfeff, r == 0xfffe, r == 0xffff:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
