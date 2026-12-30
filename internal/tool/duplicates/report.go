package duplicates

import (
	"encoding/hex"
	"path/filepath"
	"strconv"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// Found is what --json prints.
type Found struct {
	Folders     []string `json:"folders"`
	LookedAt    int      `json:"looked_at"`
	ToFreeBytes int64    `json:"to_free_bytes"`
	Groups      []Group  `json:"groups"`
	LeftOut     LeftOut  `json:"left_out"`
}

// Group is one file, or one folder with everything in it, that is there more
// than once.
type Group struct {
	// Kind is file or folder.
	Kind string `json:"kind"`
	// Bytes is the size of one of them, and Files how many files it is.
	Bytes       int64  `json:"bytes"`
	Files       int    `json:"files"`
	ToFreeBytes int64  `json:"to_free_bytes"`
	SHA256      string `json:"sha256,omitempty"`
	Copies      []Copy `json:"copies"`
}

// Copy is one place the group is in.
type Copy struct {
	Path    string `json:"path"`
	Changed string `json:"changed"`
}

// LeftOut is what was not compared, by why.
type LeftOut struct {
	GivenTwice []string `json:"given_twice"`
	Small      int      `json:"small"`
	Empty      int      `json:"empty"`
	Hidden     int      `json:"hidden"`
	// SystemFiles is what a file manager leaves in a folder for itself.
	SystemFiles int            `json:"system_files"`
	Links       int            `json:"links"`
	OtherNames  int            `json:"other_names"`
	CloudOnly   int            `json:"cloud_only"`
	Unreadable  []tool.Problem `json:"unreadable"`
}

// shownDate is how the table writes when a file was changed: the same in every
// language, and the order of the text is the order of time.
const shownDate = "2006-01-02 15:04"

func resultOf(l *look, groups []group) tool.Result {
	data := &Found{Folders: []string{}, LookedAt: l.left.looked, Groups: []Group{}, LeftOut: leftOf(l.left)}
	for _, r := range l.roots {
		data.Folders = append(data.Folders, r.named)
	}
	var out tool.Result
	folders := 0
	for _, g := range groups {
		told := l.groupOf(g)
		data.Groups = append(data.Groups, told)
		data.ToFreeBytes += told.ToFreeBytes
		if g.folder {
			folders++
		}
		l.left.tied += g.tied()
		out.Rows = append(out.Rows, l.rowsOf(g)...)
	}
	out.Data = data
	out.Notes = notesOf(l.left, data.ToFreeBytes, len(groups), folders)
	out.Partial = len(l.left.unreadable) > 0
	if len(groups) == 0 {
		out.Concluded = l.left.nothingFound()
	}
	return out
}

// nothingFound is what an empty answer means. Copies smaller than the size
// asked for are still copies, a file nobody could read may be one, and a folder
// with nothing to compare in it says nothing about copies at all.
func (l leftOut) nothingFound() string {
	switch {
	case l.small > 0:
		return onlySmall
	case len(l.unreadable) > 0:
		return noneRead
	case l.looked == 0:
		return nothing
	}
	return none
}

func leftOf(left leftOut) LeftOut {
	out := LeftOut{GivenTwice: tool.OrEmpty(left.twice), Small: left.small, Empty: left.empty, Hidden: left.hidden, SystemFiles: left.system, Links: left.links,
		OtherNames: left.sameID, CloudOnly: left.cloud, Unreadable: []tool.Problem{}}
	out.Unreadable = append(out.Unreadable, left.unreadable...)
	return out
}

func (l *look) groupOf(g group) Group {
	out := Group{Kind: "file", Bytes: g.size, Files: g.files, ToFreeBytes: g.free(), Copies: make([]Copy, 0, len(g.copies))}
	if g.folder {
		out.Kind = "folder"
	} else {
		out.SHA256 = hex.EncodeToString(g.sum[:])
	}
	for _, c := range g.copies {
		out.Copies = append(out.Copies, Copy{Path: l.placeOf(g, c.at), Changed: time.Unix(0, c.changed).UTC().Format(time.RFC3339)})
	}
	return out
}

// rowsOf is a group as rows: one for each copy, with the numbers of the group
// on the first alone, so the eye finds where a group begins.
func (l *look) rowsOf(g group) [][]string {
	out := make([][]string, 0, len(g.copies))
	for i, c := range g.copies {
		row := []string{"", "", "", time.Unix(0, c.changed).Format(shownDate), l.placeOf(g, c.at)}
		if i == 0 {
			row[0], row[1], row[2] = tool.Size(g.size), strconv.Itoa(len(g.copies)), tool.Size(g.free())
		}
		out = append(out, row)
	}
	return out
}

// placeOf is where a copy is. A folder ends in a slash, which is what tells it
// from a file in one column.
func (l *look) placeOf(g group, at int32) string {
	if !g.folder {
		return l.filePath(at)
	}
	where := l.folderPath(at)
	if where != "" && !isSlash(where[len(where)-1]) {
		where += string(filepath.Separator)
	}
	return where
}

func isSlash(b byte) bool { return b == '/' || b == filepath.Separator }

func notesOf(left leftOut, free int64, groups, folders int) []tool.Noted {
	notes := []tool.Noted{{ID: noteLooked, Items: []string{strconv.Itoa(left.looked)}}}
	count := func(id string, n int) {
		if n > 0 {
			notes = append(notes, tool.Noted{ID: id, Items: []string{strconv.Itoa(n)}})
		}
	}
	count(noteGroups, groups)
	if free > 0 {
		notes = append(notes, tool.Noted{ID: noteFree, Items: []string{tool.Size(free)}})
	}
	count(noteFolders, folders)
	count(noteTied, left.tied)
	notes = tool.AppendNote(notes, noteTwice, left.twice)
	count(noteSmall, left.small)
	count(noteEmpty, left.empty)
	count(noteHidden, left.hidden)
	count(noteSystem, left.system)
	count(noteLinks, left.links)
	count(noteNames, left.sameID)
	count(noteCloud, left.cloud)
	if len(left.reasons) > 0 {
		items := make([]string, 0, len(left.unreadable))
		for _, p := range left.unreadable {
			items = append(items, p.String())
		}
		notes = append(notes, tool.Noted{ID: noteUnreadable, Items: items, Words: left.reasons})
	}
	return notes
}
