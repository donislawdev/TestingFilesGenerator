package catalog

import (
	"maps"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// doubts are the settings that make a file a system may well refuse, although it
// is written exactly as asked: a mistake put in on purpose, a password, a way of
// writing the standard of the format asks not to use. Each has the values that do
// it, or none where every value but the usual one does.
//
// A file with one of them is not said to be one that has to be taken. What the
// right answer is depends on the system, and only the person knows that.
var doubts = map[string][]string{
	"pitfall":          nil,
	"encryption":       nil,
	"bom":              nil,
	"non_finite":       nil,
	"end_before_start": nil,
	"empty_envelope":   nil,
	"antimeridian":     nil,
	"winding":          {"reversed"},
	"quality_scores":   {"phred64"},
	"line_endings":     {"lf"},
	"id_encoding":      {"base64"},
	"enum_encoding":    {"name"},
	"key_case":         {"snake"},
}

// Doubts is a copy of them, for the guard that holds them to the registry.
func Doubts() map[string][]string { return maps.Clone(doubts) }

// Doubtful says that one of the settings somebody stated, by name, makes files a
// system may well refuse.
func Doubtful(id string, stated map[string]string) bool {
	d, err := format.Get(id)
	return err == nil && slices.ContainsFunc(d.Properties, func(p format.Property) bool {
		values, listed := doubts[p.Name]
		value := stated[p.Name]
		return listed && value != "" && value != p.Default && (values == nil || slices.Contains(values, value))
	})
}
