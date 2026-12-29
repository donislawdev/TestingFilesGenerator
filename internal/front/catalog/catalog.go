// Package catalog puts what the registries hold in the order a person looks
// for it: the kind of a format, the short name on its tile, the letters on its
// picture, which formats come first, and the order of a setting's values.
//
// A new format is one row of formats. A guard asks for the row, so a format
// cannot reach a screen without a place on it.
package catalog

import (
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// Kind is a family of formats. A screen filters by it and gives it a colour.
type Kind int

const (
	Documents Kind = iota
	Pictures
	Data
	Text
	Payments
	Archives
	Media
	Messages
	kinds
)

// Kinds is every kind, in the order a filter shows them.
func Kinds() []Kind {
	out := make([]Kind, 0, kinds)
	for k := Kind(0); k < kinds; k++ {
		out = append(out, k)
	}
	return out
}

// Name is the kind in words.
func (k Kind) Name() string {
	return [kinds]string{"Documents", "Pictures", "Data", "Text and config", "Payments", "Archives", "Audio and video", "Messages"}[k]
}

// Format is one format as a list shows it.
type Format struct {
	ID   string
	Kind Kind
	// Title is short enough for a tile. The registry keeps the full name.
	Title string
	// Sheet is the letters on the picture of the format, at most five.
	Sheet string
	// Symbol is the drawing on that picture, which says what such a file holds. Formats
	// can share one, so a new format needs no artwork.
	Symbol string
}

// plain is the symbol of a file nobody here knows.
const plain = "lines"

// formats is every format, by kind, the ones people ask for most first in
// each.
var formats = []Format{
	{"pdf", Documents, "PDF document", "pdf", "document"},
	{"docx", Documents, "Word document", "docx", "lines"},
	{"xlsx", Documents, "Excel workbook", "xlsx", "grid"},
	{"pptx", Documents, "PowerPoint slides", "pptx", "pie"},
	{"rtf", Documents, "Rich text", "rtf", "text"},

	{"png", Pictures, "PNG picture", "png", "photo"},
	{"jpg", Pictures, "JPEG photo", "jpg", "camera"},
	{"gif", Pictures, "GIF picture", "gif", "burst"},
	{"webp", Pictures, "WebP picture", "webp", "photo"},
	{"svg", Pictures, "SVG drawing", "svg", "gesture"},
	{"tiff", Pictures, "TIFF picture", "tiff", "photos"},
	{"bmp", Pictures, "BMP picture", "bmp", "apps"},
	{"ico", Pictures, "Windows icon", "ico", "widgets"},
	{"avif", Pictures, "AVIF picture", "avif", "photo"},
	{"jxl", Pictures, "JPEG XL picture", "jxl", "landscape"},
	{"dicom", Pictures, "DICOM medical image", "dcm", "medical"},

	{"csv", Data, "CSV table", "csv", "columns"},
	{"json", Data, "JSON data", "json", "braces"},
	{"xml", Data, "XML data", "xml", "code"},
	{"yaml", Data, "YAML data", "yaml", "bulleted"},
	{"parquet", Data, "Parquet table", "pqt", "table"},
	{"geojson", Data, "GeoJSON map data", "geo", "map"},
	{"otlp", Data, "OpenTelemetry (OTLP)", "otlp", "timeline"},
	{"fastq", Data, "FASTQ sequencing reads", "fastq", "science"},
	{"ics", Data, "Calendar (iCalendar)", "ics", "calendar"},
	{"vcf", Data, "Contacts (vCard)", "vcf", "contact"},

	{"txt", Text, "Plain text", "txt", "strikes"},
	{"md", Text, "Markdown text", "md", "title"},
	{"html", Text, "HTML page", "html", "web"},
	{"log", Text, "Server log", "log", "history"},
	{"toml", Text, "TOML settings", "toml", "sliders"},
	{"ini", Text, "INI settings", "ini", "gear"},
	{"env", Text, "Environment variables", "env", "key"},
	{"srt", Text, "SubRip subtitles", "srt", "subtitles"},
	{"ps1", Text, "PowerShell script", "ps1", "terminal"},

	{"mt940", Payments, "MT940 bank statement", "mt940", "bank"},
	{"elixir0", Payments, "Elixir-0 payments", "elx", "swap"},
	{"nacha", Payments, "NACHA payments", "ach", "card"},

	{"zip", Archives, "ZIP archive", "zip", "archive"},
	{"targz", Archives, "TAR.GZ archive", "tgz", "archive"},

	{"mp4", Media, "MP4 video", "mp4", "movie"},
	{"webm", Media, "WebM video", "webm", "play"},
	{"wav", Media, "WAV sound", "wav", "equalizer"},

	{"eml", Messages, "Email message", "eml", "mail"},
	{"multipart", Messages, "Form upload body", "form", "upload"},
	{"json-base64", Messages, "JSON with a file inside", "b64", "attach"},
}

// also are the endings a format is known by besides those the registry gives it.
var also = map[string][]string{
	"jpg": {"jpeg"}, "tiff": {"tif"}, "html": {"htm"}, "yaml": {"yml"}, "md": {"markdown"}, "mp4": {"m4v"}, "targz": {"tgz", "gz"},
}

// endings is every ending a file of the format is known by, each with its dot and
// in small letters. The longest comes first: tar.gz is one ending, not a gz after
// a tar.
func endings(id string) []string {
	d, err := format.Get(id)
	if err != nil {
		return nil
	}
	out := d.Extensions()
	for i := range out {
		out[i] = strings.ToLower(out[i])
	}
	for _, ending := range also[id] {
		out = append(out, "."+ending)
	}
	slices.SortStableFunc(out, func(a, b string) int { return len(b) - len(a) })
	return out
}

// WithoutEnding is a name with the ending of a format taken off, or the name as
// it is when it has none.
func WithoutEnding(id, name string) string {
	for _, ending := range endings(id) {
		if cut := len(name) - len(ending); cut >= 0 && strings.EqualFold(name[cut:], ending) {
			return name[:cut]
		}
	}
	return name
}

// EndsLike says that a file with this name is taken for one of the format. It is
// true of a format this program does not have, about which it can say nothing.
func EndsLike(id, name string) bool {
	_, err := format.Get(id)
	return err != nil || WithoutEnding(id, name) != name
}

// common is what the list opens with, before a person has typed anything.
var common = strings.Fields("pdf png jpg docx xlsx csv json zip")

// Formats is every format in the order a list shows them.
func Formats() []Format { return slices.Clone(formats) }

// Among is those of the formats that are named, in the order of the names. A name of
// none of them is a format this program does not have.
func Among(formats []Format, ids []string) []Format {
	var out []Format
	for _, id := range ids {
		if i := slices.IndexFunc(formats, func(f Format) bool { return f.ID == id }); i >= 0 {
			out = append(out, formats[i])
		}
	}
	return out
}

// Ahead is all of the formats, with the named ones before the others.
func Ahead(formats []Format, ids []string) []Format {
	rest := slices.DeleteFunc(slices.Clone(formats), func(f Format) bool { return slices.Contains(ids, f.ID) })
	return append(Among(formats, ids), rest...)
}

// Of is one format of the list, or a plain one for an id that is not on it.
func Of(id string) Format {
	if i := slices.IndexFunc(formats, func(f Format) bool { return f.ID == id }); i >= 0 {
		return formats[i]
	}
	return Format{ID: id, Kind: Text, Title: id, Sheet: id, Symbol: plain}
}

// Upper is how the format is named in a sentence: PDF, TAR.GZ.
func (f Format) Upper() string {
	switch f.ID {
	case "targz":
		return "TAR.GZ"
	case "json-base64":
		return "JSON with a file"
	case "multipart":
		return "form body"
	}
	return strings.ToUpper(f.ID)
}

// BySheet is the kind of a file by the ending of its name, which is what a
// person reads off a list. A name that ends in nothing known is text.
func BySheet(ending string) Format {
	ending = strings.ToLower(ending)
	for _, f := range formats {
		if f.ID == ending || f.Sheet == ending || slices.Contains(also[f.ID], ending) {
			return f.with(ending)
		}
	}
	// An ending that a setting of a format gives comes second, because most of them
	// are the usual ending of another format, as json is.
	for _, f := range formats {
		if slices.Contains(endings(f.ID), "."+ending) {
			return f.with(ending)
		}
	}
	if ending == "" {
		ending = "?"
	}
	if len(ending) > 5 {
		ending = ending[:5]
	}
	return Format{ID: ending, Kind: Text, Title: ending, Sheet: ending, Symbol: plain}
}

// with is the format with another ending on its sheet.
func (f Format) with(ending string) Format {
	f.Sheet = ending
	return f
}

// Find is the formats of a kind that hold every word somebody typed: in the
// id, the name on the tile, the full name, an ending or the kind. Of every
// kind when kind is negative, and the most wanted first.
func Find(words string, kind Kind) []Format {
	wanted := strings.Fields(strings.ToLower(words))
	var out []Format
	for _, f := range formats {
		if kind >= 0 && f.Kind != kind {
			continue
		}
		if holdsAll(f.searched(), wanted) {
			out = append(out, f)
		}
	}
	slices.SortStableFunc(out, func(a, b Format) int { return place(a) - place(b) })
	return out
}

// Every is the kind that stands for all of them in Find.
const Every Kind = -1

func (f Format) searched() string {
	all := f.ID + " " + f.Title + " " + f.Sheet + " " + f.Kind.Name()
	if d, err := format.Get(f.ID); err == nil {
		all += " " + d.Name + " " + strings.Join(endings(f.ID), " ")
	}
	return strings.ToLower(all)
}

func holdsAll(in string, words []string) bool {
	for _, w := range words {
		if !strings.Contains(in, w) {
			return false
		}
	}
	return true
}

func place(f Format) int {
	if i := slices.Index(common, f.ID); i >= 0 {
		return i
	}
	return len(common)
}

// Ordered is the values of a setting in the order a person expects. The
// registry has them by the alphabet, where Default stands before None.
func Ordered(p format.Property) []string {
	switch p.Name {
	case "orientation":
		return known(p.Choices, "portrait", "landscape", "mixed")
	case "compression":
		return known(p.Choices, "none", "fast", "default", "best")
	}
	// Off is the least, so it stands before 2x and 10x.
	if slices.Index(p.Choices, "off") > 0 {
		out := slices.Clone(p.Choices)
		slices.Reverse(out)
		return known(out, "off")
	}
	// Without it comes first, so the usual answer has one place everywhere.
	return known(p.Choices, "none")
}

// known puts the values it names first, in its order, and leaves the others
// as they were. A value that is not among the choices is not added.
func known(choices []string, first ...string) []string {
	out := make([]string, 0, len(choices))
	for _, v := range first {
		if slices.Contains(choices, v) {
			out = append(out, v)
		}
	}
	for _, v := range choices {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
