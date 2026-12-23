// Package vcf generates vCard files, the contacts address books exchange, in
// the three versions still met: 2.1, 3.0 (RFC 2426) and 4.0 (RFC 6350).
//
// The versions differ in more than the number. 2.1 has no UTF-8 of its own, so
// letters outside ASCII are written as quoted-printable, and each of the three
// writes the kind of a telephone number and a picture its own way.
package vcf

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "vcf"

// Setting names. Public names, so each is spelled once.
const (
	Version = "version"
	Phones  = "phones"
	Photo   = "photo"
)

// The values of version.
const (
	V21 = "2.1"
	V30 = "3.0"
	V40 = "4.0"
)

// maxPhones is far past what an address book shows, and still under a hundred
// kilobytes a contact.
const maxPhones = 1000

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "vCard contacts",
		Extension:  ".vcf",
		MediaType:  "text/vcard", // IANA, RFC 6350
		Padding:    format.PaddingChannel{Name: "the note of the last contact"},
		Label:      format.LabelInternal,
		Oracle:     "python-vobject",
		Properties: properties(),
		Unsupported: []format.UnsupportedSetting{{
			Name:    textenc.Setting,
			Why:     core.Says("vcf.IsUTF8", "a vCard is UTF-8, and version 2.1 writes other letters as quoted-printable"),
			Instead: core.Says("format.UseIniTxtOrXML", "Use ini, txt or xml for a file in another encoding."),
		}},
	}, layout)
}

func properties() []format.Property {
	return []format.Property{
		{
			Name: Version, Kind: format.PropertyChoice,
			Choices: []string{V21, V30, V40}, Default: V30,
			Detail: "Which version of vCard every contact is written in. Phones and mail programs export 3.0, old phones 2.1, " +
				"and many programs still refuse 4.0 or lose part of it.",
		},
		{
			Name: Phones, Kind: format.PropertyInt,
			Min: 0, Max: maxPhones, Default: "2",
			Detail: "How many phone numbers every contact has - a mobile, a work and a home one in turn. An address book with three fields for them has to do something with the fourth.",
		},
		{
			Name: Photo, Kind: format.PropertyBool, Default: "false",
			Detail: "Whether every contact has a small picture inside the file, a PNG of 16 by 16 pixels in base64.",
		},
		entryfile.LettersSetting("the names, the towns and the job titles"),
		entryfile.LineEndingSetting(entryfile.CRLF, "The standard says crlf. Most programs read lf as well."),
		entryfile.PitfallSetting(
			"One thing address books disagree about, in a contact of its own at the start of the file. "+
				"No FN and no N leave out a name the standard requires, "+
				"and with two versions in one file that contact is written in another version than the rest. "+
				"A comma not escaped comes with a semicolon written the same way, and a line of 300 characters is not folded.",
			pitfalls),
	}
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	s := styleOf(v, r.Seed)
	return entryfile.Layout{
		ID: id, Name: "VCF", Codec: textenc.Default(),
		Head:       func(string) string { return s.trouble() },
		Entry:      s.card,
		Why:        core.Says("vcf.HoldsWholeContacts", "a file holds whole contacts, and one of them with these settings needs that much"),
		Properties: v.Facts(),
	}, nil
}

// pitfalls is the contact of each pitfall, by the value that asks for it: its
// lines between VERSION and END.
var pitfalls = map[string]string{
	"bare-comma":     "N:Pitfall;Bare;;;\nFN:Pitfall, bare; comma\n",
	"long-line":      "N:Pitfall;Long;;;\nFN:Long Pitfall\nNOTE:" + strings.Repeat("0123456789", 30)[:295] + "\n",
	"mixed-versions": "N:Pitfall;Other;;;\nFN:Other Pitfall\n",
	"no-fn":          "N:Pitfall;Nameless;;;\n",
	"no-n":           "FN:Nameless Pitfall\n",
}

// trouble is the contact of the pitfall this file carries.
func (s style) trouble() string {
	body, ok := pitfalls[s.Of(entryfile.Pitfall)]
	if !ok {
		return ""
	}
	version := s.Of(Version)
	if s.Has("mixed-versions") {
		version = map[string]string{V21: V30, V30: V21, V40: V30}[version]
	}
	return strings.ReplaceAll("BEGIN:VCARD\nVERSION:"+version+"\n"+body+"END:VCARD\n", "\n", s.EOL())
}
