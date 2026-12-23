// Package elixir0 generates payment orders in Elixir-0, the text format Polish
// banks import transfers from. It is also called Multicash PLI.
//
// One order is one line of sixteen fields. The layout is the one mBank, PKO BP,
// ING and Nest Bank describe, read on 2026-12-23, and where they differ the
// file keeps to what all four take (docs/TEXT-FORMATS-2026-12-23.md section 5).
//
// Every account is in a bank that does not exist (package bankdata), so a file
// sent by mistake pays nobody.
package elixir0

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "elixir0"

// Orders is what kind of payments the file holds.
const Orders = "orders"

// The values of orders.
const (
	Transfer        = "transfer"
	SplitPayment    = "split-payment"
	Tax             = "tax"
	SocialInsurance = "social-insurance"
	Mixed           = "mixed"
)

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "Elixir-0 payment orders",
		Extension:  ".pli",
		MediaType:  "text/plain", // nothing is registered for it, and it is plain text
		Padding:    format.PaddingChannel{Name: "the title and the address of the last orders"},
		Label:      format.LabelInternal,
		Oracle:     "python-stdnum",
		Properties: properties(),
		Unsupported: []format.UnsupportedSetting{{
			Name:    textenc.Setting,
			Why:     core.Says("elixir0.BanksUseCodePages", "banks read payment orders in character sets of one byte a letter"),
			Instead: core.Says("format.UseCodePage", "Use the code_page setting."),
		}},
	}, layout)
}

func properties() []format.Property {
	return append([]format.Property{
		{
			Name: Orders, Kind: format.PropertyChoice,
			Choices: []string{Mixed, SocialInsurance, SplitPayment, Tax, Transfer}, Default: Transfer,
			Detail: "What the orders pay. An ordinary transfer is a plain payment, a split payment has its VAT stated apart, tax goes to a tax office " +
				"and social insurance (ZUS) to the Polish social insurance office, and mixed has all four. The last orders of the file are ordinary whatever you pick, because their titles fill the file to its size.",
		},
		bankdata.DateSetting(),
		entryfile.LineEndingSetting(entryfile.CRLF, "The banks ask for crlf. lf shows whether an import takes a file saved on Linux or macOS."),
	}, append(textenc.Axes(textenc.SettingPage), entryfile.PitfallSetting(
		"One order no bank should pay, at the start of the file. Everything after it is right.",
		pitfalls))...)
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	codec, err := textenc.ParsePage(id, r.Properties)
	if err != nil {
		return entryfile.Layout{}, err
	}
	day, err := bankdata.Day(id, r.Properties)
	if err != nil {
		return entryfile.Layout{}, err
	}
	// A batch for each, because it keeps room to build its lines in and one
	// plan may be written more than once.
	batch := func() *batch { return newBatch(v, r.Seed, codec, day) }
	return entryfile.Layout{
		ID: id, Name: "Elixir-0", Codec: codec,
		Head:       func(label string) string { return batch().head(label) },
		Records:    func(label string) core.Record { return batch().records(label) },
		Why:        core.Says("elixir0.HoldsWholeOrders", "a file holds whole orders, and the smallest one needs that much"),
		Properties: v.Facts(),
	}, nil
}
