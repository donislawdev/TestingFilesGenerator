package multipart

import (
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
)

// Setting names. Public names under rule 10, approved on 2026-12-16
// (docs/API-TESTING-2026-12-16.md section 11.16), so each is spelled once.
const (
	Files         = "files"
	FileFormat    = "file_format"
	FileSize      = "file_size"
	Field         = "field"
	FilenameStyle = "filename_style"
	PartType      = "part_type"
	LineEndings   = "line_endings"
)

// The values of filename_style.
const (
	Browser = "browser"
	Raw     = "raw"
	RFC5987 = "rfc5987"
	Both    = "both"
	NoName  = "none"
)

// The values of part_type.
const (
	FromExtension = "extension"
	FromContent   = "content"
	OctetStream   = "octet-stream"
	NoType        = "none"
)

// The values of line_endings.
const (
	CRLF = "crlf"
	LF   = "lf"
)

const (
	// filesGroup is the block the settings of the files sit in, on both
	// surfaces.
	filesGroup = "Files in the body"
	// defaultFiles is one: a form with a file in it is what an upload is.
	defaultFiles = 1
	// defaultField is the name most upload forms and APIs read a file by.
	defaultField = "file"
	// maxField is the longest field name, in bytes of UTF-8. Far past any
	// name a form uses, and short enough that a header line stays a line.
	maxField = 256
)

// anyText is the shape of the field name, in the words pdf gives its own free
// text, so the site and the window say it in every language they have.
const anyText = "any text"

// door is how this format names its contents, for archive.GroupsThrough.
var door = archive.Door{
	Members:      members,
	DefaultCount: defaultFiles,
	Fewer:        core.Says("multipart.AskForFilesOrFewer", "Ask for %d files or fewer.", core.A("Max", archive.MaxMembers)),
}

var members = format.Members{Count: Files, Format: FileFormat, Size: FileSize}

// settings is every choice a body is made with, read once in Plan.
type settings struct {
	field   string
	names   string
	types   string
	endings string
	// eol is what ends every line of the body, and its length is what the
	// arithmetic counts.
	eol string
}

// parse reads the settings a request carries. The three file settings are
// read by archive.GroupsThrough, beside contains.
//
// A value outside the declaration has already been refused by the registry.
// The check stays here for the reason eml gives: a guard calls Plan directly.
func parse(props map[string]string) (settings, error) {
	values := map[string]string{}
	for _, p := range ownProperties() {
		v, err := valueOf(props, p)
		if err != nil {
			return settings{}, err
		}
		values[p.Name] = v
	}
	s := settings{
		field:   values[Field],
		names:   values[FilenameStyle],
		types:   values[PartType],
		endings: values[LineEndings],
		eol:     "\r\n",
	}
	if s.endings == LF {
		s.eol = "\n"
	}
	if !utf8.ValidString(s.field) || len(s.field) > maxField {
		return settings{}, &format.PropertyValueError{Format: ID, Key: Field, Value: s.field,
			Reason: core.Says("multipart.FieldNameShape", "a field name is text in UTF-8 of up to %d bytes", core.A("Most", maxField)),
			Remedy: core.Says("multipart.FieldNameFix", "Use a shorter name, such as file or file[]")}
	}
	return s, nil
}

// valueOf is one setting's value, or its default, refused in the
// declaration's own words when the declaration does not allow it.
func valueOf(props map[string]string, p format.Property) (string, error) {
	v, ok := props[p.Name]
	if !ok || v == "" {
		return p.Default, nil
	}
	if bad := p.Allows(v); !bad.IsZero() {
		return "", &format.PropertyValueError{Format: ID, Key: p.Name, Value: v, Reason: bad, Remedy: p.Instead()}
	}
	return v, nil
}

// properties is the declaration, in the order a person meets it: how the
// lines end, which belongs to no block, then what the body carries and how
// each part is written. A setting with no block comes first, because both
// surfaces draw a heading where a block starts.
func properties() []format.Property {
	out := append([]format.Property{lineEndings()}, fileProperties()...)
	return append(out, partProperties()...)
}

// ownProperties are the settings this package reads itself - all but the
// three file settings archive.GroupsThrough reads.
func ownProperties() []format.Property {
	return append([]format.Property{lineEndings()}, partProperties()...)
}

// partProperties are the settings of how each part is written.
func partProperties() []format.Property {
	return []format.Property{
		{
			Name: Field, Kind: format.PropertyText,
			Shape:   anyText,
			Default: defaultField,
			Detail: "The name of the form field the files are sent in, which is the name the server reads them by. " +
				"PHP keeps only the last of several files in one field unless its name ends in [].",
			Group: filesGroup,
		},
		{
			Name: FilenameStyle, Kind: format.PropertyChoice,
			Choices: []string{Both, Browser, NoName, Raw, RFC5987},
			Default: Browser,
			Detail: "How the name of each file is written in its part. " +
				"browser writes it the way browsers do - a quote as %22, a line break as %0D or %0A and letters outside ASCII as they are. " +
				"multer and Flask turn %22 back into a quote and the other servers tested keep it, and multer reads letters outside ASCII as Latin-1. " +
				"raw writes the name exactly as it is, so a quote ends it early and a line break starts a new header line. " +
				"rfc5987 writes only filename*, which RFC 7578 forbids, and PHP and Starlette then see a form field instead of a file. " +
				"both writes filename with letters outside ASCII as _ and filename* with the whole name, so the name that arrives shows which one the server read. " +
				"none writes no name, and every server tested then sees a form field instead of a file.",
			Group: filesGroup,
		},
		{
			Name: PartType, Kind: format.PropertyChoice,
			Choices: []string{FromContent, FromExtension, NoType, OctetStream},
			Default: FromExtension,
			Detail: "The Content-Type line of each file's part. " +
				"From the file name takes the type from the end of the name, the way a browser does, so a PDF sent as photo.jpg goes as image/jpeg. " +
				"From the file format gives the type of what the file really is. application/octet-stream gives that type to every file. " +
				"none leaves the line out, and RFC 7578 then reads the part as text/plain.",
			Group: filesGroup,
		},
	}
}

// lineEndings is how every line of the body ends.
func lineEndings() format.Property {
	return format.Property{
		Name: LineEndings, Kind: format.PropertyChoice,
		Choices: []string{CRLF, LF},
		Default: CRLF,
		Detail: "How the boundary and header lines of the body end. The files inside keep their own bytes. The standard is crlf. " +
			"With lf PHP, Go and Flask still read the file, Spring Boot answers 413, and multer, Starlette and ASP.NET Core answer 400. " +
			"Django answers 400 too, except for a body under 1 KB, where it reads no file and answers 200.",
	}
}

// fileProperties are the settings of what the body carries.
func fileProperties() []format.Property {
	return []format.Property{
		{
			Name: Files, Kind: format.PropertyInt,
			Min: 0, Max: archive.MaxMembers,
			Default: "1",
			Detail: "How many files the body carries, each in a part of its own. " +
				"0 sends what a browser sends for a form with no file chosen - one part with an empty name and no bytes. " +
				"By default PHP keeps 20 files and drops the rest without an error, and Spring Boot answers 413 past 50 parts. " +
				"When the files are not all alike, describe each kind on its own instead - with Add files inside on Several batches, or contains in a recipe.",
			Group: filesGroup,
		},
		{
			Name: FileFormat, Kind: format.PropertyText,
			Shape:   archive.FormatShape,
			Default: archive.DefaultFormat,
			Detail:  "The format of the files in the body.",
			Group:   filesGroup,
		},
		{
			Name: FileSize, Kind: format.PropertySize,
			Default: archive.DefaultSizeText,
			Detail: "How big each file but the last is. The last file takes whatever room the body's size leaves, " +
				"so with one file this changes nothing, and the manifest says so when it was set.",
			Group: filesGroup,
		},
	}
}
