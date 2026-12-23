package envfile

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// The lines readers of .env files disagree about, by the value of pitfall that
// asks for them. Every variable here starts with PITFALL, so a person looking
// at what their program read sees which ones to compare.
//
// Measured on 2026-12-23 with tools/probes/text-formats-readers.py, and the
// sentence of the setting says what came out.
var pitfalls = map[string]string{
	"comment-after-value":  "PITFALL_BARE=blue#sky\nPITFALL_SPACED=blue # sky\n",
	"duplicate-key":        "PITFALL_KEY=first\nPITFALL_KEY=second\n",
	"escaped-line-break":   "PITFALL_TEXT=\"first\\nsecond\"\n",
	"key-only":             "PITFALL_EMPTY=\nPITFALL_KEY\n",
	"spaces-around-equals": "PITFALL_KEY = value\n",
	"two-lines":            "PITFALL_TEXT=\"first\nsecond\"\n",
	"unquoted-spaces":      "PITFALL_TEXT=two words\n",
	"variable":             "PITFALL_HOST=example.com\nPITFALL_DOUBLE=\"https://${PITFALL_HOST}/\"\nPITFALL_SINGLE='https://${PITFALL_HOST}/'\n",
}

func pitfall() format.Property {
	return entryfile.PitfallSetting(
		"One thing readers of .env files disagree about, in variables named PITFALL at the start of the file. "+
			"A shell refuses spaces without quotes and spaces around equals. docker run refuses spaces around equals "+
			"and keeps only the first line of a value on two lines. Node.js cuts a bare value at # "+
			"and leaves the ${...} of a variable inside a value as it is.",
		pitfalls)
}

// trouble is the lines of the pitfall this file carries, in its own spelling.
func (s style) trouble() string {
	lines := pitfalls[s.Of(entryfile.Pitfall)]
	if s.open != "" {
		lines = strings.ReplaceAll("\n"+lines, "\nPITFALL_", "\n"+s.open+"PITFALL_")[1:]
	}
	return strings.ReplaceAll(lines, "\n", s.EOL())
}
