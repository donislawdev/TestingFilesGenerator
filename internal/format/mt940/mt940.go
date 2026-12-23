// Package mt940 generates bank statements in SWIFT MT940, the format a bank
// hands its customers so that accounting programs can read the day.
//
// The standard fixes the fields and leaves the description of a transaction to
// each bank, which is where the readers part. The layouts here are those of the
// format descriptions of mBank (2020), Bank Millennium (2017), PKO BP (2.00)
// and ING (6.0, 2023), read on 2026-12-23
// (docs/TEXT-FORMATS-2026-12-23.md section 10).
//
// The numbers agree: the opening balance, the transactions and the closing
// balance of every statement add up, and a statement opens with what the one
// before it closed with.
package mt940

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "mt940"

// Setting names. Public names, so each is spelled once.
const (
	Details          = "details"
	Envelope         = "envelope"
	Currency         = "currency"
	StatementEntries = "statement_entries"
)

// The values of details: how the description of a transaction is laid out.
const (
	Text         = "text"
	CodeWords    = "code-words"
	QuestionMark = "question-mark"
	Tilde        = "tilde"
	LessThan     = "less-than"
	Caret        = "caret"
)

// The values of envelope: what stands around a statement.
const (
	NoEnvelope   = "none"
	Swift        = "swift"
	ControlChars = "control-characters"
)

const mostEntries = 100_000

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "MT940 bank statement",
		Extension:  ".sta",
		MediaType:  "text/plain", // nothing is registered for it, and it is plain text
		Padding:    format.PaddingChannel{Name: "the title of the last transactions"},
		Label:      format.LabelInternal,
		Oracle:     "python-mt940",
		Properties: properties(),
		Unsupported: []format.UnsupportedSetting{{
			Name:    textenc.Setting,
			Why:     core.Says("mt940.BanksUseCodePages", "banks write statements in character sets of one byte a letter"),
			Instead: core.Says("format.UseCodePage", "Use the code_page setting."),
		}},
	}, layout)
}

func properties() []format.Property {
	return append([]format.Property{
		{
			Name: Details, Kind: format.PropertyChoice,
			Choices: []string{Caret, CodeWords, LessThan, QuestionMark, Text, Tilde}, Default: QuestionMark,
			Detail: "How field 86 lays out who paid, the account and the title. Every bank does it its own way: " +
				"numbered parts after a question mark, a tilde, a less-than sign or a caret, words such as /REMI/ between slashes, or plain text.",
		},
		{
			Name: Envelope, Kind: format.PropertyChoice,
			Choices: []string{ControlChars, NoEnvelope, Swift}, Default: NoEnvelope,
			Detail: "What stands around every statement. Most banks put nothing there. The SWIFT blocks in braces come with files taken " +
				"straight from the network, and control characters 1 and 3 with files made for a printer.",
		},
		{
			Name: Currency, Kind: format.PropertyChoice,
			Choices: []string{"eur", "jpy", "kwd", "pln", "usd"}, Default: "pln",
			Detail: "The currency of the account. A yen has no smaller part, so its amounts end with a bare comma, " +
				"and a Kuwaiti dinar has three digits after it.",
		},
		{
			Name: StatementEntries, Kind: format.PropertyInt,
			Min: 1, Max: mostEntries, Default: "20",
			Detail: "How many transactions one statement holds. There is one statement a day, so a large file covers years. The last statement of the file may hold a few more.",
		},
		entryfile.LineEndingSetting(entryfile.CRLF, "SWIFT writes crlf. Some banks send lf."),
	}, append(textenc.Axes(textenc.SettingPage), entryfile.PitfallSetting(
		"One thing programs that read statements stumble over, in statements of its own at the start of the file. "+
			"The rest of the file is what they all take the same way.",
		pitfalls))...)
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	codec, err := textenc.ParsePage(id, r.Properties)
	if err != nil {
		return entryfile.Layout{}, err
	}
	// A book for each, because it keeps room to build its lines in and one
	// plan may be written more than once.
	book := func() *book { return newBook(v, r.Seed, codec) }
	return entryfile.Layout{
		ID: id, Name: "MT940", Codec: codec,
		Head:       func(label string) string { return book().head(label) },
		Records:    func(label string) core.Record { return book().records(label) },
		Why:        core.Says("mt940.HoldsAWholeStatement", "a file holds a whole statement with a transaction in it, and that needs that much"),
		Properties: v.Facts(),
	}, nil
}
