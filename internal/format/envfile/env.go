// Package envfile generates .env files, the variables a program or a container
// is started with.
//
// There is no standard for them, only readers, and the readers disagree.
// Measured on 2026-12-23 with tools/probes/text-formats-readers.py against
// python-dotenv, Node.js, a POSIX shell and Docker: a file of bare values
// without spaces is the only one all four read the same way, because Docker
// keeps the quotes as part of the value.
package envfile

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "env"

// Setting names. Public names, so each is spelled once.
const (
	QuoteStyle = "quote_style"
	Export     = "export"
)

// The values of quote_style.
const (
	Minimal = "minimal"
	None    = "none"
	Double  = "double"
	Single  = "single"
)

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "Environment variables",
		Extension:  ".env",
		MediaType:  "text/plain", // nothing is registered for it, and it is plain text
		Padding:    format.PaddingChannel{Name: "the value of the last NOTE variable"},
		Label:      format.LabelInternal,
		Oracle:     "python-dotenv",
		Properties: properties(),
		Unsupported: []format.UnsupportedSetting{{
			Name:    textenc.Setting,
			Why:     core.Says("envfile.ReadersTakeUTF8", "the programs that read an .env file read it as UTF-8 and ask for no other encoding"),
			Instead: core.Says("envfile.UseIniOrTxt", "Use ini or txt for a file in another encoding."),
		}},
	}, layout)
}

func properties() []format.Property {
	return append([]format.Property{
		{
			Name: QuoteStyle, Kind: format.PropertyChoice,
			Choices: []string{Minimal, None, Double, Single}, Default: Minimal,
			Detail: "Which values stand in quotes. With minimal only a value with a space in it does. " +
				"With none the words are joined by hyphens and nothing is quoted, the only style docker run reads like the others, " +
				"because it keeps the quotes as part of the value.",
		},
		{
			Name: Export, Kind: format.PropertyBool, Default: "false",
			Detail: "Whether every line starts with export, so a shell passes the variables on. docker run refuses such a file.",
		},
		entryfile.LettersSetting("the names of the owners"),
		entryfile.LineEndingSetting(entryfile.LF, "Choose crlf for a file saved on Windows. A shell then keeps a carriage return at the end of every value."),
	}, append(textenc.Axes(textenc.SettingBOM), pitfall())...)
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	codec, err := textenc.Parse(id, r.Properties)
	if err != nil {
		return entryfile.Layout{}, err
	}
	s := style{Values: v, open: "export "}
	if !v.On(Export) {
		s.open = ""
	}
	return entryfile.Layout{
		ID: id, Name: "ENV", Codec: codec,
		Head: func(label string) string {
			if label != "" {
				label = "# " + label + v.EOL()
			}
			return label + s.trouble()
		},
		Entry: func(string) entryfile.Entry { return s.service() },
		Why: core.Says("envfile.HoldsWholeServices",
			"a file holds the variables of whole services, and those of one service need that much"),
		Properties: v.Facts(),
	}, nil
}

// style is how this file writes a variable.
type style struct {
	entryfile.Values
	open string
}

var services = []string{"BILLING", "CATALOG", "GATEWAY", "MAILER", "ORDERS", "REPORTS", "SEARCH", "STORAGE"}

// service is the block of variables one service is configured with.
func (s style) service() entryfile.Entry {
	name := entryfile.Again(strings.ToUpper, services...)
	lower := entryfile.Again(strings.ToLower, services...)
	eol := entryfile.Text(s.EOL())
	before := []entryfile.Piece{
		entryfile.NotFirst(eol),
		entryfile.Text("# "), entryfile.Kept(services...), entryfile.Text(" "), entryfile.Number(), eol,
	}
	open := func(key string) {
		before = append(before, entryfile.Text(s.open), name, entryfile.Text("_"), entryfile.Number(), entryfile.Text("_"+key+"="))
	}
	variable := func(key, quote string, value ...entryfile.Piece) {
		open(key)
		before = append(append(append(before, entryfile.Text(quote)), value...), entryfile.Text(quote), eol)
	}
	plain, spaced := s.quotes()
	variable("HOST", plain, lower, entryfile.Text("-"), entryfile.Number(), entryfile.Text(".example.com"))
	variable("PORT", plain, entryfile.Between(1024, 65535))
	variable("USER", plain, lower)
	// Placeholders that say so, because a file under test ends up in places a
	// secret scanner reads.
	variable("PASSWORD", plain, entryfile.Text("change-me"))
	variable("DEBUG", plain, entryfile.OneOf("true", "false"))
	variable("TIMEOUT_MS", plain, entryfile.Between(100, 30000))
	variable("OWNER", spaced, entryfile.OneOf(s.owners()...))
	open("NOTE")
	before = append(before, entryfile.Text(spaced))
	return entryfile.Entry{Before: before, After: []entryfile.Piece{entryfile.Text(spaced), eol}, Spacer: s.spacer()[0]}
}

// quotes is what stands around a value without a space and around one that may
// have one.
func (s style) quotes() (plain, spaced string) {
	switch s.Of(QuoteStyle) {
	case Double:
		return `"`, `"`
	case Single:
		return "'", "'"
	case None:
		return "", ""
	default:
		return "", `"`
	}
}

// spacer joins the words of a value that has no quotes to hold a space in.
func (s style) spacer() string {
	if s.Of(QuoteStyle) == None {
		return "-"
	}
	return " "
}

func (s style) owners() []string {
	var out []string
	for _, who := range entryfile.People(s.Of(entryfile.Letters)) {
		out = append(out, strings.ReplaceAll(who, " ", s.spacer()))
	}
	return out
}
