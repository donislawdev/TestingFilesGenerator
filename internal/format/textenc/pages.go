package textenc

import (
	"fmt"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// SettingPage is the character set of a file whose text is Polish.
//
// Not a value of encoding, because that setting says UTF-8 or UTF-16 in every
// format that has it, and a preset speaks of its values as two bytes for every
// character.
const SettingPage = "code_page"

// The character sets of one byte a character, beside UTF8.
const (
	ASCII       = "ascii"
	Latin2      = "iso-8859-2"
	CP852       = "cp852"
	Windows1250 = "windows-1250"
)

// polishLetters are the letters the character sets write differently, and pages
// is the byte each of them has in a set, in the same order. ascii has none of
// them, so it takes the letter without its accent, which is what a bank does.
//
// Written out here rather than taken from golang.org/x/text, because eighteen
// letters are all these files hold. TestTheCodePagesWriteWhatTheirTablesSay
// compares every one with that library.
const polishLetters = "\u0104\u0105\u0106\u0107\u0118\u0119\u0141\u0142\u0143\u0144\u00d3\u00f3\u015a\u015b\u0179\u017a\u017b\u017c"

var pages = map[string]string{
	ASCII:       "AaCcEeLlNnOoSsZzZz",
	Latin2:      "\xa1\xb1\xc6\xe6\xca\xea\xa3\xb3\xd1\xf1\xd3\xf3\xa6\xb6\xac\xbc\xaf\xbf",
	CP852:       "\xa4\xa5\x8f\x86\xa8\xa9\x9d\x88\xe3\xe4\xe0\xa2\x97\x98\x8d\xab\xbd\xbe",
	Windows1250: "\xa5\xb9\xc6\xe6\xca\xea\xa3\xb3\xd1\xf1\xd3\xf3\x8c\x9c\x8f\x9f\xaf\xbf",
}

// InPage is Polish text in one of these character sets.
//
// It panics on a character the set does not hold, because the text is ours and
// a file with a hole in it would be a mistake nobody hears about.
func InPage(page, text string) string {
	return string(appendPage(nil, pages[page], []byte(text)))
}

// HasPage is whether this is a character set of one byte a character.
func HasPage(name string) bool { return pages[name] != "" }

func appendPage(dst []byte, page string, text []byte) []byte {
	for {
		plain := 0
		for plain < len(text) && text[plain] < 0x80 {
			plain++
		}
		dst, text = append(dst, text[:plain]...), text[plain:]
		if len(text) == 0 {
			return dst
		}
		// Every letter of the table takes two bytes in UTF-8.
		at := -1
		if len(text) > 1 {
			at = strings.Index(polishLetters, string(text[:2]))
		}
		if at < 0 {
			panic(fmt.Sprintf("textenc: %q has a character this character set does not hold", text))
		}
		dst, text = append(dst, page[at/2]), text[2:]
	}
}

// ParsePage reads the character set of a file of Polish text. A value outside
// the declaration has been refused by the registry, and is refused here for the
// reason Parse gives.
func ParsePage(formatID string, props map[string]string) (Codec, error) {
	name := props[SettingPage]
	switch {
	case name == "":
		name = axes[SettingPage].Default
	case !slices.Contains(axes[SettingPage].Choices, name):
		return Codec{}, &format.PropertyValueError{
			Format: formatID, Key: SettingPage, Value: name,
			Reason: core.Says("textenc.HasToBeCodePage", "it has to be one of the character sets the setting lists"),
		}
	}
	return Codec{name: name, page: pages[name]}, nil
}
