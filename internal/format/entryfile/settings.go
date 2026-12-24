package entryfile

import (
	"maps"
	"slices"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// Settings several of these formats take. Public names, so each is spelled
// once, and one name means the same thing in every format that has it.
const (
	Letters    = "letters"
	LineEnding = "line_ending"
	Pitfall    = "pitfall"
)

// The values of those settings.
const (
	ASCII         = "ascii"
	International = "international"

	LF   = "lf"
	CRLF = "crlf"

	// NoPitfall is a file every reader takes the same way.
	NoPitfall = "none"
)

// LettersSetting is which letters a person reads in the file. where names what
// holds them, such as "the names and titles".
func LettersSetting(where string) format.Property {
	return format.Property{
		Name: Letters, Kind: format.PropertyChoice,
		Choices: []string{ASCII, International}, Default: ASCII,
		Detail: "Which letters " + where + " are written in. `ascii` is plain English letters. " +
			"`international` adds Polish, German, Greek, Russian and Japanese ones and emoji, " +
			"so a program that reads the file in the wrong encoding shows it at once.",
	}
}

// LineEndingSetting is how every line of the file ends. why says what a
// person gains by the other one.
func LineEndingSetting(fallback, why string) format.Property {
	return format.Property{
		Name: LineEnding, Kind: format.PropertyChoice,
		Choices: []string{LF, CRLF}, Default: fallback,
		Detail: "How each line ends. " + why,
	}
}

// PitfallSetting is the one thing in the file readers disagree about, out of
// those a format knows how to write. The first value is the file without one.
func PitfallSetting[V any](detail string, known map[string]V) format.Property {
	return format.Property{
		Name: Pitfall, Kind: format.PropertyChoice,
		Choices: append([]string{NoPitfall}, slices.Sorted(maps.Keys(known))...), Default: NoPitfall,
		Detail: detail,
	}
}

// OneEncoding is a format that is written in UTF-8 or ASCII and nothing else.
// why is where that comes from.
func OneEncoding(why core.Said) []format.UnsupportedSetting {
	return []format.UnsupportedSetting{{
		Name:    textenc.Setting,
		Why:     why,
		Instead: core.Says("format.UseIniTxtOrXML", "Use ini, txt or xml for a file in another encoding."),
	}}
}

// Values is the settings a file is made with, the ones nobody stated at their
// defaults.
type Values struct {
	declared []format.Property
	stated   map[string]string
}

// Read reads the settings of a request.
//
// A value outside the declaration has already been refused by the registry.
// The check stays here because a guard calls Plan directly, and a generator
// that trusts its input is one registry change away from writing a file nobody
// ordered.
func Read(id string, props map[string]string, declared []format.Property) (Values, error) {
	v := Values{declared: declared, stated: make(map[string]string, len(declared))}
	for _, p := range declared {
		value, err := format.ValueOf(id, props, p)
		if err != nil {
			return Values{}, err
		}
		v.stated[p.Name] = value
	}
	return v, nil
}

// Of is the value of a setting.
func (v Values) Of(name string) string { return v.stated[name] }

// On is whether a switch is on.
func (v Values) On(name string) bool { return v.stated[name] == "true" }

// Number is a setting that is a whole number. Its range was checked by Read.
func (v Values) Number(name string) int {
	n, _ := strconv.Atoi(v.stated[name])
	return n
}

// Has is whether the file carries this pitfall.
func (v Values) Has(pitfall string) bool { return v.stated[Pitfall] == pitfall }

// EOL is what ends every line.
func (v Values) EOL() string {
	if v.stated[LineEnding] == CRLF {
		return "\r\n"
	}
	return "\n"
}

// Facts is what the manifest says about the file: every setting with the value
// it was made with, as the type a test suite expects.
func (v Values) Facts() map[string]any {
	facts := make(map[string]any, len(v.declared)+1)
	facts["encoding"] = "utf-8"
	if page := v.Of(textenc.SettingPage); page != "" {
		facts["encoding"] = page
	}
	for _, p := range v.declared {
		switch p.Kind {
		case format.PropertyInt:
			facts[p.Name] = v.Number(p.Name)
		case format.PropertyBool:
			facts[p.Name] = v.On(p.Name)
		default:
			facts[p.Name] = v.Of(p.Name)
		}
	}
	return facts
}

// NoEncoding is the refusal of the encoding setting by a format that takes
// code_page instead, for this reason.
func NoEncoding(why core.Said) []format.UnsupportedSetting {
	return []format.UnsupportedSetting{{
		Name: textenc.Setting, Why: why, Instead: core.Says("format.UseCodePage", "Use the code_page setting."),
	}}
}
