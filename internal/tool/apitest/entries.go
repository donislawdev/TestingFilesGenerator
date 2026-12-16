package apitest

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// request is one file of a manifest on its way into a kit.
type request struct {
	id string
	// path is where the file is, from the folder the kit is in, separated by
	// slashes on every system - the four tools all read it that way.
	path string
	// name is what the file is sent as: the name the recipe asked for when it
	// is not one a disk can hold, otherwise the name on the disk.
	name   string
	sendAs bool
	// media is the type the file is sent under (mediaFor).
	media   string
	outcome string
	bytes   int64
}

// outcomeOf is what the manifest expects of a file, as one of the four
// outcomes this build knows. One it does not know - written by a later build
// of the same schema - is judged as nothing rather than as a guess (MF5).
func outcomeOf(f manifest.File) string {
	switch o := f.Expected.Outcome; o {
	case manifest.OutcomeAccept, manifest.OutcomeReject, manifest.OutcomeSanitize:
		return o
	}
	return manifest.OutcomeUnspecified
}

// nameOf is the name a file is sent under.
func nameOf(f manifest.File) (string, bool) {
	if f.SendAs != "" {
		return f.SendAs, true
	}
	return f.Name, false
}

// plainID says whether an id can stand in a line of results and in every kit
// as it is: letters, digits and _ - . : only, which every id this tool writes
// is (f_0001, MF2). One with a tab or a line break in it would split a line of
// results, and a backslash or a percent sign is an escape in curl's
// write-out - so an entry somebody edited into one is left out and named.
func plainID(id string) bool {
	if id == "" || len(id) > 256 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '_', c == '-', c == '.', c == ':':
		default:
			return false
		}
	}
	return true
}

// written says whether an entry is a file the run put on the disk - one that
// failed was never written, and one not materialised was never meant to be
// (D10). Neither can be sent, and the judge expects no answer for either.
func written(f manifest.File) bool { return !f.Failed && f.Materialized }

// mediaTypes is every extension the format registry knows, longest first, and
// the type a file with it is sent under.
//
// Chosen by the name the file is sent as, the way a browser chooses, and from
// the registry rather than from the system, so a kit written on any machine
// says the same (docs/API-TESTING-2026-12-16.md section 10.9). The type of
// what the file really is would be the wrong answer here: the
// extension-content-mismatch group of upload-validation is a PDF named .jpg,
// which a browser sends as image/jpeg, and the test is whether the server
// believes it.
type mediaTypes []struct{ ext, media string }

// knownMediaTypes reads the registry. Two formats that share an extension and
// disagree about its type give the one of the format first by id, so the
// answer does not depend on the order formats were registered in.
func knownMediaTypes() mediaTypes {
	seen := map[string]bool{}
	var out mediaTypes
	for _, d := range format.All() {
		// Declared with its dot, ".jpg".
		ext := strings.ToLower(strings.TrimPrefix(d.Extension, "."))
		if ext == "" || d.MediaType == "" || seen[ext] {
			continue
		}
		seen[ext] = true
		out = append(out, struct{ ext, media string }{ext, d.MediaType})
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].ext) > len(out[j].ext) })
	return out
}

// octetStream is the type of a name whose extension no format has.
const octetStream = "application/octet-stream"

// of is the type a name is sent under.
func (m mediaTypes) of(name string) string {
	lower := strings.ToLower(name)
	for _, t := range m {
		if strings.HasSuffix(lower, "."+t.ext) {
			return t.media
		}
	}
	return octetStream
}

// planner turns the entries of a manifest into requests, one at a time, and
// counts what it leaves out and why.
type planner struct {
	// dir is the folder of the manifest, where its paths start, and from is
	// the way from the folder of the kit to it, slash separated.
	dir, from string
	target    *target
	// post is a kit that sends each file in a form, under a name. One that
	// PUTs the file as the whole body sends no name at all.
	post  bool
	media mediaTypes

	requests int

	notWritten, missing, cannotName, cannotCarry, renamed []string
	notJudged, sanitized                                  int
	// outsideASCII counts the paths a tool opening files through the code
	// page might not find (target.byCodePage).
	outsideASCII int
}

// entry is the request an entry becomes, or false when it is left out - and
// then it has been counted under the reason.
func (p *planner) entry(f manifest.File) (request, bool) {
	if !written(f) {
		p.notWritten = append(p.notWritten, f.Path)
		return request{}, false
	}
	full := filepath.Join(p.dir, filepath.FromSlash(f.Path))
	info, err := os.Stat(full)
	if err != nil || !info.Mode().IsRegular() {
		// curl stops the whole kit at the first file it cannot read
		// (measured, section 10.8), so one gone from the disk is left out
		// here and named, rather than ending every request after it.
		p.missing = append(p.missing, f.Path)
		return request{}, false
	}
	name, sendAs := nameOf(f)
	if p.post && sendAs && !p.target.anyName {
		p.cannotName = append(p.cannotName, f.Path)
		return request{}, false
	}
	// The path as the kit holds it, from the kit's folder: a folder on the
	// way may hold what the file's own name does not.
	inKit := path.Join(p.from, f.Path)
	if !plainID(f.ID) || (p.target.carries != nil && !p.target.carries(inKit)) {
		p.cannotCarry = append(p.cannotCarry, f.Path)
		return request{}, false
	}
	r := request{
		id:      f.ID,
		path:    inKit,
		name:    name,
		sendAs:  sendAs,
		media:   p.media.of(name),
		outcome: outcomeOf(f),
		bytes:   info.Size(),
	}
	p.count(r)
	return r, true
}

// count is what the notes of a kit say about a request it holds.
func (p *planner) count(r request) {
	if p.post && p.target.alters != nil && p.target.alters(r.name) {
		p.renamed = append(p.renamed, r.name)
	}
	if p.target.byCodePage && outsideASCII(r.path) {
		p.outsideASCII++
	}
	switch r.outcome {
	case manifest.OutcomeUnspecified:
		p.notJudged++
	case manifest.OutcomeSanitize:
		p.sanitized++
	}
	p.requests++
}
