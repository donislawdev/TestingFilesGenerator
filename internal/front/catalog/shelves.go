package catalog

import "slices"

// Shelf is a group of things a person picks from a list, such as presets.
type Shelf struct {
	Title string
	Rows  []Shelved
}

// Shelved is one of them by its id, with its mark in the list. Several can share a mark.
type Shelved struct{ ID, Icon string }

// presets is every preset, by what a person tests with it, the ones most people need first.
// A guard asks for the row of a new one.
var presets = []Shelf{
	{"Uploads and limits", []Shelved{
		{"upload-validation", "formats/upload"}, {"server-limits", "storage"}, {"size-boundaries", "ruler"}, {"empty-and-minimal", "blank"},
	}},
	{"Documents and pictures", []Shelved{{"pdf-intake", "formats/document"}, {"picture-sizes", "formats/photo"}}},
	{"Names and text", []Shelved{{"filename-handling", "formats/title"}, {"text-encoding", "translate"}}},
	{"Data import", []Shelved{{"tabular-import", "formats/table"}}},
}

// tools is every tool, by what a person has in front of them. A guard asks for the row of a
// new one.
var tools = []Shelf{
	{"Checking files", []Shelved{
		{"archive-scan", "scan"}, {"duplicates", "content-copy"}, {"checksum", "fingerprint"}, {"checksum-write", "document-save"}, {"checksum-check", "verified"},
	}},
	{"API testing", []Shelved{{"api-requests", "send"}, {"api-judge", "judged"}}},
	{"Pictures", []Shelved{{"photo-fit", "photo-size"}}},
}

// Presets is the shelves of presets, and Tools the shelves of tools.
func Presets() []Shelf { return slices.Clone(presets) }
func Tools() []Shelf   { return slices.Clone(tools) }

// IconIn is the mark of a thing on these shelves.
func IconIn(shelves []Shelf, id string) string {
	for _, one := range OnShelves(shelves) {
		if one.ID == id {
			return one.Icon
		}
	}
	return ""
}

// OnShelves is everything on them, one after another.
func OnShelves(shelves []Shelf) []Shelved {
	var out []Shelved
	for _, s := range shelves {
		out = append(out, s.Rows...)
	}
	return out
}
