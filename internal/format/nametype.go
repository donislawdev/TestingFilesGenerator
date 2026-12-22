package format

import (
	"sort"
	"strings"
	"sync"
)

// OctetStream is the type of a name whose extension no format has.
const OctetStream = "application/octet-stream"

// NameTypes is every extension the format registry knows, longest first, and
// the type a file with it is sent under.
//
// Chosen by the name the file is sent as, the way a browser chooses, and from
// the registry rather than from the system, so a kit or a form body made on
// any machine says the same (docs/API-TESTING-2026-12-16.md section 10.9). The
// type of what the file really is would be the wrong answer here: the
// extension-content-mismatch group of upload-validation is a PDF named .jpg,
// which a browser sends as image/jpeg, and the test is whether the server
// believes it.
//
// One rule for the request kits and for the multipart format, so a file sent
// by a kit and the same file inside a form body go under the same type.
type NameTypes []nameType

type nameType struct{ ext, media string }

// nameTypes is KnownNameTypes worked out once, and nil again whenever a
// format registers - a guard registers formats of its own while tests run.
var (
	nameTypesMu sync.RWMutex
	nameTypes   NameTypes
)

// keepNameTypes puts away what was worked out, or nil to have it worked out
// again.
func keepNameTypes(m NameTypes) {
	nameTypesMu.Lock()
	defer nameTypesMu.Unlock()
	nameTypes = m
}

// KnownNameTypes reads the registry. Two formats that share an extension and
// disagree about its type give the one of the format first by id, so the
// answer does not depend on the order formats were registered in.
//
// Worked out once and kept: a form body asks for every file it makes, and a
// run can be a million of them.
func KnownNameTypes() NameTypes {
	nameTypesMu.RLock()
	kept := nameTypes
	nameTypesMu.RUnlock()
	if kept != nil {
		return kept
	}
	seen := map[string]bool{}
	out := NameTypes{}
	for _, d := range All() {
		// Declared with its dot, ".jpg".
		ext := strings.ToLower(strings.TrimPrefix(d.Extension, "."))
		if ext == "" || d.MediaType == "" || seen[ext] {
			continue
		}
		seen[ext] = true
		out = append(out, nameType{ext, d.MediaType})
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].ext) > len(out[j].ext) })
	keepNameTypes(out)
	return out
}

// Of is the type a name is sent under.
func (m NameTypes) Of(name string) string {
	lower := strings.ToLower(name)
	for _, t := range m {
		if strings.HasSuffix(lower, "."+t.ext) {
			return t.media
		}
	}
	return OctetStream
}
