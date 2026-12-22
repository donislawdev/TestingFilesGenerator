package mcp

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
)

// The model pays for every byte of an answer and an app may cut a long one, so
// a list is answered a page at a time.
const (
	// pageBytes is about how much of an answer its files take.
	pageBytes = 8 << 10
	// mostItems is how many lines of any other list an answer holds, and
	// listBytes about how much room they take.
	mostItems = 20
	listBytes = 4 << 10
	// longestText is the longest single text an answer holds, and longestLine
	// the longest line of such a list, which may be a command with two full
	// paths in it. Only a text written to be long meets either.
	longestText = 400
	longestLine = 1000
)

// File is one file of a run.
type File struct {
	Path     string            `json:"path"`
	SendAs   string            `json:"send_as,omitempty"`
	Bytes    int64             `json:"bytes"`
	Format   string            `json:"format"`
	Target   string            `json:"target"`
	Expected manifest.Expected `json:"expected"`
	Group    string            `json:"group,omitempty"`
	Purpose  string            `json:"purpose,omitempty"`
	Damage   []manifest.Damage `json:"damage,omitempty"`
	SHA256   string            `json:"sha256,omitempty"`
	Error    string            `json:"error,omitempty"`
}

func fileOf(f manifest.File) File {
	return File{
		Path: cut(f.Path), SendAs: cut(f.SendAs), Bytes: f.Bytes, Format: cut(f.Format), Target: cut(f.TargetID), Expected: manifest.Expected{
			Outcome: cut(f.Expected.Outcome), Reason: cut(f.Expected.Reason), Detail: cut(f.Expected.Detail),
			Confidence: cut(f.Expected.Confidence), PolicyOptions: short(f.Expected.PolicyOptions),
		},
		Group: cut(f.Group), Purpose: cut(f.Purpose), Damage: f.Damage[:min(len(f.Damage), mostItems)], SHA256: cut(f.Hashes.SHA256), Error: cut(f.Error),
	}
}

// Page is some of the files of a run, and where the rest start.
type Page struct {
	Files []File `json:"files"`
	// Next is the number to continue from, and absent on the last page.
	NextFrom int `json:"next_from,omitempty"`

	from, bytes int
}

// add puts one more file on the page and reports whether there was room. The
// first always fits, so a page is never empty while there are files.
func (p *Page) add(f File) bool {
	text, err := asJSON(f)
	if err != nil || len(p.Files) > 0 && p.bytes+len(text) > pageBytes {
		return false
	}
	p.Files, p.bytes = append(p.Files, f), p.bytes+len(text)
	return true
}

// end closes the page of a list that long.
func (p *Page) end(all int) {
	if p.Files == nil {
		p.Files = []File{}
	}
	if after := p.from + len(p.Files); after < all {
		p.NextFrom = after
	}
}

// cut is a text of at most longestText characters. Nothing else about it is
// changed: a name is a value to use, and a character nobody can see is written
// as an escape on its way out.
func cut(text string) string {
	if runes := []rune(text); len(runes) > longestText {
		return string(runes[:longestText]) + "..."
	}
	return text
}

// short is the first lines of a list, each cut, and how many more there are.
func short(list []string) []string {
	out, room := make([]string, 0, min(len(list), mostItems)+1), listBytes
	for i, line := range list {
		line = protocol.Clean(line, longestLine)
		room -= len(line)
		if i > 0 && (i == mostItems || room < 0) {
			return append(out, "and "+core.Count(len(list)-i, "more", "more"))
		}
		out = append(out, line)
	}
	return out
}
