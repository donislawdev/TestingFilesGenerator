package jsonbase64

import (
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
)

// Setting names. Public names under rule 10, approved on 2026-12-16
// (docs/API-TESTING-2026-12-16.md section 11.16), so each is spelled once.
const (
	FileFormat = "file_format"
	Field      = "field"
	NameField  = "name_field"
	TypeField  = "type_field"
	// FileEncoding rather than encoding, because a text format's encoding is
	// the encoding of its characters, and one key means one thing.
	FileEncoding = "file_encoding"
)

// The values of file_encoding.
const (
	Base64    = "base64"
	Base64URL = "base64url"
	DataURI   = "data-uri"
	MIME      = "mime"
)

// NoKey is the value of name_field and type_field that leaves the key out.
// A word rather than an empty value, because a window sends an empty field as
// the default and could never ask for no key at all.
const NoKey = "none"

const (
	// filesGroup is the block the settings of the file and its keys sit in,
	// on both surfaces.
	filesGroup = "File in the body"
	// maxKey is the longest key, in bytes of UTF-8.
	maxKey = 256
	// anyText is the shape of a key, in the words pdf gives its own free
	// text, so the site and the window say it in every language they have.
	anyText = "any text"
)

// settings is every choice a body is made with, read once in Plan.
type settings struct {
	format   string
	field    string
	name     string
	kind     string
	encoding string
}

// parse reads the settings a request carries, and refuses keys that would
// collide or a name with no key to carry it.
func parse(r format.Request) (settings, error) {
	values := map[string]string{}
	for _, p := range properties() {
		v, err := valueOf(r.Properties, p)
		if err != nil {
			return settings{}, err
		}
		values[p.Name] = v
	}
	s := settings{format: values[FileFormat], field: values[Field], name: values[NameField], kind: values[TypeField], encoding: values[FileEncoding]}
	for _, k := range [][2]string{{Field, s.field}, {NameField, s.name}, {TypeField, s.kind}} {
		if !utf8.ValidString(k[1]) || len(k[1]) > maxKey {
			return settings{}, &format.PropertyValueError{Format: ID, Key: k[0], Value: k[1],
				Reason: core.Says("jsonbase64.KeyShape", "a key is text in UTF-8 of up to %d bytes", core.A("Most", maxKey)),
				Remedy: core.Says("jsonbase64.KeyShapeFix", "Use a shorter key")}
		}
	}
	if err := distinct(s); err != nil {
		return settings{}, err
	}
	if r.SendAs != "" && s.name == NoKey {
		return settings{}, &format.PropertyValueError{Format: ID, Key: NameField, Value: NoKey,
			Reason: core.Says("jsonbase64.NoKeyForTheName", "send-as gives the file a name, and with name_field none the body has no key to carry it"),
			Remedy: core.Says("jsonbase64.NoKeyForTheNameFix", "Name a key in name_field, or drop send-as")}
	}
	return s, nil
}

// distinct refuses two settings naming one key: a JSON object with a key
// twice is read differently by different parsers, which is a test of its
// own and not one this format writes by accident.
func distinct(s settings) error {
	named := map[string]string{}
	for _, k := range [][2]string{{Field, s.field}, {NameField, s.name}, {TypeField, s.kind}} {
		other, twice := named[k[1]]
		if twice && k[1] != NoKey {
			return &format.PropertyValueError{Format: ID, Key: k[0], Value: k[1],
				Reason: core.Says("jsonbase64.KeyTwice", "%s names the same key", core.A("Other", other)),
				Remedy: core.Says("jsonbase64.KeyTwiceFix", "Give each of field, name_field and type_field a key of its own")}
		}
		named[k[1]] = k[0]
	}
	return nil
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
// file is written, which belongs to no block, then the file and its keys.
func properties() []format.Property {
	return []format.Property{
		{
			Name: FileEncoding, Kind: format.PropertyChoice,
			Choices: []string{Base64, Base64URL, DataURI, MIME},
			Default: Base64,
			Detail: "How the file is written into the JSON. base64 is the standard alphabet with = at the end (RFC 4648). " +
				"base64url uses - and _ and leaves the = out, the way JWT does. " +
				"data URL writes it with data:, the file's type and base64 in front of it (RFC 2397). " +
				"mime breaks the base64 into lines of 76 characters with \\r\\n written into the text, the way Java's MIME encoder does. " +
				"Python's b64decode, Java's MIME decoder and PHP's base64_decode can read base64url as other bytes without an error, " +
				"and Node, Java's MIME decoder and PHP can do the same with a data URL. Whether a decoder errs or misreads depends on the file.",
		},
		{
			Name: FileFormat, Kind: format.PropertyText,
			Shape:   archive.FormatShape,
			Default: archive.DefaultFormat,
			Detail: "The format of the file in the body. The size is the size of the whole body, " +
				"and the file takes what the keys leave - about three quarters of it, because base64 is a third larger than the file.",
			Group: filesGroup,
		},
		{
			Name: Field, Kind: format.PropertyText,
			Shape:   anyText,
			Default: "file",
			Detail:  "The key that carries the file.",
			Group:   filesGroup,
		},
		{
			Name: NameField, Kind: format.PropertyText,
			Shape:   anyText,
			Default: "filename",
			Detail:  "The key that carries the file's name, or none to leave the name out. Send as puts its name here.",
			Group:   filesGroup,
		},
		{
			Name: TypeField, Kind: format.PropertyText,
			Shape:   anyText,
			Default: "content_type",
			Detail: "The key that carries the file's type, taken from the end of its name the way a browser takes it, " +
				"or none to leave the type out.",
			Group: filesGroup,
		},
	}
}
