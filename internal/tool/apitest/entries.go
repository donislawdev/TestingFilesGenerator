package apitest

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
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
	// media is the type the file is sent under: the one its name gives, or
	// for a request body the Content-Type its entry names (bodyOf).
	media string
	// raw marks a request body, sent as it is with either method rather than
	// inside a form of the kit's own.
	raw     bool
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

// bodyOf is the header a request body is sent under, whether the entry is
// one, and whether it can be sent at all.
//
// A file of a format that is the whole body of a request (format.RequestBody)
// goes as it is, under the Content-Type its entry names - a form body's
// carries the boundary its bytes are cut with, so no other header would do.
// An entry naming none, or something a header line cannot hold, is not sent:
// under a header made up here the server would read a body other than the
// one the manifest describes. A format this build does not know is sent the
// way any other file is.
func bodyOf(f manifest.File) (media string, raw, sound bool) {
	d, err := format.Get(f.Format)
	if err != nil {
		return "", false, true
	}
	if _, body := d.Generator.(format.RequestBody); !body {
		return "", false, true
	}
	v, _ := f.Properties[format.PropertyContentType].(string)
	return v, true, headerValue(v)
}

// headerValue says whether text can stand as the value of a header line as
// it is: printable ASCII with something besides spaces, so no line break in it
// can start a header of its own and a server has a type to read.
func headerValue(v string) bool {
	if strings.Trim(v, " ") == "" {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < ' ' || v[i] > '~' {
			return false
		}
	}
	return true
}

// plainID says whether an id can stand in a line of results and in every kit
// as it is: letters, digits and _ - . : only, which every id this tool writes
// is (f_0001, MF2). One with a tab or a line break in it would split a line of
// results, and a backslash or a percent sign is an escape in curl's
// write-out - so an entry somebody edited into one is left out and named.
func plainID(id string) bool {
	return plain(id, 256, "_-.:")
}

// plain says whether text is letters, digits and the marks given, at least one
// and at most longest of them.
func plain(text string, longest int, marks string) bool {
	if text == "" || len(text) > longest {
		return false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte(marks, c) >= 0:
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

// planner turns the entries of a manifest into requests, one at a time, and
// counts what it leaves out and why.
type planner struct {
	// folder is the one of the manifest, where its paths start, and from is
	// the way from the folder of the kit to it, slash separated.
	folder core.Boundary
	from   string
	target *target
	// post is a kit that sends each file in a form, under a name. One that
	// PUTs the file as the whole body sends no name at all.
	post  bool
	media format.NameTypes

	requests int
	// bodies counts the requests that send a request body as it is.
	bodies int

	notWritten, missing, cannotName, cannotCarry, noHeader, renamed []string
	notJudged, sanitized                                            int
	// outsideASCII counts the paths a tool opening files through the code
	// page might not find (target.byCodePage).
	outsideASCII int
}

// inside refuses an entry that leaves the folder of the manifest through a link,
// in the words of verify and cleanup, which will not act on such a manifest
// either. Asked before anything else about the file, because even whether it is
// there is an answer about a place nobody named.
func (p *planner) inside(f manifest.File) error {
	if written(f) && p.folder.Escapes(filepath.Join(p.folder.Dir(), filepath.FromSlash(f.Path))) {
		return &audit.EscapeError{Dir: p.folder.Dir(), Path: f.Path}
	}
	return nil
}

// entry is the request an entry becomes, or false when it is left out - and
// then it has been counted under the reason.
func (p *planner) entry(f manifest.File) (request, bool) {
	if !written(f) {
		p.notWritten = append(p.notWritten, f.Path)
		return request{}, false
	}
	full := filepath.Join(p.folder.Dir(), filepath.FromSlash(f.Path))
	info, err := os.Stat(full)
	if err != nil || !info.Mode().IsRegular() {
		// curl stops the whole kit at the first file it cannot read
		// (measured, section 10.8), so one gone from the disk is left out
		// here and named, rather than ending every request after it.
		p.missing = append(p.missing, f.Path)
		return request{}, false
	}
	name, sendAs := nameOf(f)
	media, raw, sound := bodyOf(f)
	if !sound {
		p.noHeader = append(p.noHeader, f.Path)
		return request{}, false
	}
	// A request body goes as it is, so the name it is sent as is in its
	// bytes, and no kit is asked to send a name.
	if p.post && sendAs && !raw && !p.target.anyName {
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
	if !raw {
		media = p.media.Of(name)
	}
	r := request{
		id:      f.ID,
		path:    inKit,
		name:    name,
		sendAs:  sendAs,
		media:   media,
		raw:     raw,
		outcome: outcomeOf(f),
		bytes:   info.Size(),
	}
	p.count(r)
	return r, true
}

// count is what the notes of a kit say about a request it holds.
func (p *planner) count(r request) {
	if p.post && !r.raw && p.target.alters != nil && p.target.alters(r.name) {
		p.renamed = append(p.renamed, r.name)
	}
	if p.target.byCodePage && outsideASCII(r.path) {
		p.outsideASCII++
	}
	if r.raw {
		p.bodies++
	}
	switch r.outcome {
	case manifest.OutcomeUnspecified:
		p.notJudged++
	case manifest.OutcomeSanitize:
		p.sanitized++
	}
	p.requests++
}
