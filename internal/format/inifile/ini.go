// Package inifile generates .ini files, sections of keys and values.
//
// Nobody wrote the format down, so what a file means depends on what reads it.
// Measured on 2026-12-23 with tools/probes/text-formats-readers.py against
// Python's configparser and configobj, the profile functions of Windows and
// parse_ini_file of PHP. The default file is one all four read the same way,
// but for configobj, which takes no comment that starts with a semicolon.
package inifile

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "ini"

// Setting names. Public names, so each is spelled once.
const (
	Assignment = "assignment"
	Comments   = "comments"
)

// signs is what stands between a key and its value, by the value of assignment.
var signs = map[string]string{"equals": "=", "spaced": " = ", "colon": ": "}

// marks is what a comment starts with, by the value of comments.
var marks = map[string]string{"semicolon": ";", "hash": "#"}

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "INI configuration",
		Extension:  ".ini",
		MediaType:  "text/plain", // nothing is registered for it, and it is plain text
		Padding:    format.PaddingChannel{Name: "the note value of the last section"},
		Label:      format.LabelInternal,
		Oracle:     "python-configparser",
		Properties: properties(),
	}, layout)
}

func properties() []format.Property {
	return append([]format.Property{
		{
			Name: Assignment, Kind: format.PropertyChoice,
			Choices: []string{"equals", "spaced", "colon"}, Default: "equals",
			Detail: "What stands between a key and its value. An equals sign with spaces has one on both sides. " +
				"Python reads a colon and a space as well, and Windows and PHP find no value on such a line.",
		},
		{
			Name: Comments, Kind: format.PropertyChoice,
			Choices: []string{"semicolon", "hash"}, Default: "semicolon",
			Detail: "What the comment above every section starts with. Windows programs write a semicolon and Unix ones often a hash sign.",
		},
		entryfile.LettersSetting("the names of the owners"),
		entryfile.LineEndingSetting(entryfile.LF, "Choose crlf for a file saved by a Windows program."),
	}, append(textenc.Axes(textenc.Setting, textenc.SettingBOM), entryfile.PitfallSetting(
		"One thing readers of .ini files disagree about, in a section named pitfall at the start of the file. "+
			"Of a duplicate key Windows takes the first and PHP the last, and Python refuses the file. "+
			"Python also refuses a key before section, and fails on a percent sign in a value when it reads it. "+
			"Names apart by case only are two keys that Windows and Python take for one.",
		pitfalls))...)
}

// The lines readers disagree about, by the value of pitfall that asks for
// them, with an equals sign wherever the file has its own.
var pitfalls = map[string]string{
	"comment-after-value": "[pitfall]\ncolor=blue ; a comment\nsize=large # a comment\n",
	"continued-value":     "[pitfall]\ntext=first line\n  second line\n",
	"duplicate-key":       "[pitfall]\nkey=first\nkey=second\n",
	"duplicate-section":   "[pitfall]\nfirst=1\n[pitfall]\nsecond=2\n",
	"key-before-section":  "key=value\n[pitfall]\nother=value\n",
	"key-only":            "[pitfall]\nkey\nother=value\n",
	"letter-case":         "[pitfall]\nName=first\nname=second\n",
	"percent-sign":        "[pitfall]\nshare=50%\nfolder=%(home)s/data\n",
}

// style is how this file writes its lines.
type style struct {
	entryfile.Values
	sign, mark string
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	codec, err := textenc.Parse(id, r.Properties)
	if err != nil {
		return entryfile.Layout{}, err
	}
	s := style{Values: v, sign: signs[v.Of(Assignment)], mark: marks[v.Of(Comments)]}
	return entryfile.Layout{
		ID: id, Name: "INI", Codec: codec,
		Head: func(label string) string {
			if label != "" {
				label = s.mark + " " + label + v.EOL()
			}
			return label + s.trouble()
		},
		Entry:      func(string) entryfile.Entry { return s.section() },
		Why:        core.Says("inifile.HoldsWholeSections", "a file holds whole sections, and one of them needs that much"),
		Properties: v.Facts(),
	}, nil
}

// trouble is the lines of the pitfall this file carries, in its own spelling.
func (s style) trouble() string {
	return strings.NewReplacer("=", s.sign, "\n", s.EOL()).Replace(pitfalls[s.Of(entryfile.Pitfall)])
}

var services = []string{"billing", "catalog", "gateway", "mailer", "orders", "reports", "search", "storage"}

// section is the settings of one service.
func (s style) section() entryfile.Entry {
	name := entryfile.Again(strings.ToLower, services...)
	eol := entryfile.Text(s.EOL())
	before := []entryfile.Piece{
		entryfile.NotFirst(eol),
		entryfile.Text(s.mark + " settings of the "), entryfile.Kept(services...), entryfile.Text(" service"), eol,
		entryfile.Text("["), name, entryfile.Text("_"), entryfile.Number(), entryfile.Text("]"), eol,
	}
	add := func(key string, value ...entryfile.Piece) {
		before = append(append(append(before, entryfile.Text(key+s.sign)), value...), eol)
	}
	add("host", name, entryfile.Text("-"), entryfile.Number(), entryfile.Text(".example.com"))
	add("port", entryfile.Between(1024, 65535))
	add("enabled", entryfile.OneOf("true", "false"))
	add("timeout", entryfile.Between(1, 60), entryfile.Text(".5"))
	add("folder", entryfile.Text(`C:\Data\`), name)
	add("owner", entryfile.OneOf(entryfile.People(s.Of(entryfile.Letters))...))
	return entryfile.Entry{Before: append(before, entryfile.Text("note"+s.sign)), After: []entryfile.Piece{eol}}
}
