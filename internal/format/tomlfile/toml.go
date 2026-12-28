// Package tomlfile generates TOML documents.
//
// The package is not called "toml" so that it cannot be confused with the
// parser the toolkit already pulls into this module, the same reason jsonfile
// is not called json. The format id is "toml".
package tomlfile

import (
	"context"
	"fmt"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/customers"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// Measured on 2026-09-22 across five candidate channels and three readers -
// Python's tomllib, tomlkit 0.15.1 and BurntSushi/toml 1.6.0. Comments, basic
// strings and multi line strings all hold to 10 MB, and odd sizes are
// reachable. Written up in docs/YAML-TOML-2026-09-22.md.
//
// tomllib and tomli are the same code vendored twice, so they count as one
// reader rather than two. The second one is tomlkit.
//
// A comment wins that measurement and loses the design. A parser throws
// comments away, so a document padded with one has the right size and gives
// the system under test nothing to do. The filler goes into the note value of
// the last record, where the reader has to carry it, and the comment takes the
// label instead.
const (
	generatorVersion = "1"
)

// An array of tables rather than one inline array, because that is the
// shape a person meets in a real TOML file. There is no root key: a TOML
// document is a table already.
var spelling = customers.Spelling{
	ID:      "[[records]]\nid = ",
	Name:    "\nname = \"",
	Mail:    "\"\nemail = \"",
	Amount:  "\"\namount = ",
	Active:  "\nactive = ",
	Tags:    "\ntags = [\"",
	NextTag: "\", \"",
	City:    "\"]\naddress = { city = \"",
	Zip:     "\", zip = ",
	Note:    " }\nnote = \"",
	More:    "\"\n", Last: "\"\n",
}

func init() {
	format.Register(format.Descriptor{
		ID:          "toml",
		Name:        "TOML",
		Extension:   ".toml",
		MediaType:   "application/toml", // IANA
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// An empty file is legal TOML - measured, it reads back as an empty
		// table. It is still not what a byte count orders, the same answer
		// JSON gives about an empty array. The minimum is one whole record.
		MinBytes: format.WorkedOut(minimumBytes),

		Padding: format.PaddingChannel{
			Name:  "the note value of the last record",
			Where: format.PlacementEnd,
			// No ceiling found to 10 MB, which is where the measurement
			// stopped.
			Capacity: 0,
		},

		Label:  format.LabelInternal,
		Oracle: "python-toml",
		// Record counts and table layouts come later. Declaring only what is
		// here makes a recipe asking for them fail loudly.
		Properties: nil,

		// Encoding is not a gap here, it is the format. TOML 1.0 says a
		// document is UTF-8, and measured on 2026-09-22 both readers refuse a
		// byte order mark even in front of UTF-8 - so there is nothing to
		// offer rather than something not built yet. Saying so with the reason
		// beats the generic "no such property", which reads as a hole in this
		// build.
		Unsupported: []format.UnsupportedSetting{
			{
				Name: textenc.Setting,
				Why: core.Says("format.TOMLIsUTF8ByIts", "TOML is UTF-8 by its own specification, so there is no other "+
					"encoding for a document to be in"),
				Instead: core.Says("format.UseYamlXmlTxtOrMd", "Use yaml, xml, txt or md for a file in another encoding."),
			},
			{
				Name:    textenc.SettingBOM,
				Why:     core.Says("format.BothReadersOnThisMachineRefuse", "some TOML readers, the one built into Python among them, refuse a file that opens with a byte order mark, even in UTF-8"),
				Instead: core.Says("format.UseTxtOrMdForA", "Use txt or md for a file that opens with a byte order mark."),
			},
		},
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

type memo struct {
	seed    uint64
	comment string
}

func (generator) Plan(r format.Request) (format.Plan, error) {
	least := minimumBytes()
	if r.Bytes < least {
		return format.Plan{}, &format.BelowMinimumError{
			Format:    "TOML",
			Requested: r.Bytes,
			Minimum:   least,
			Reason:    core.Says("format.ADocumentHoldsWholeRecordsAnd2", "a document holds whole records, and one table of them with every value type needs that much"),
			Hint:      core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", least)),
		}
	}

	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			"encoding":    "utf-8",
			"line_ending": "lf",
			"root":        "records",
			"style":       "array-of-tables",
			// A TOML document has no null. The record here carries one value
			// of every type the format does have, and the absence is stated
			// rather than left for somebody to notice it is shorter than the
			// JSON one.
			"null_supported": false,
		},
	}

	// A comment carries the label without touching the content, in front of the
	// document where a person opening the file reads it first. Nothing in the
	// label needs escaping, and it has to leave room for a whole record.
	line := ""
	if r.Label {
		line = "# " + r.LabelText("toml") + "\n"
	}
	m := memo{seed: r.Seed, comment: format.LabelComment(&p, line, int64(len(line)), r.Bytes-least)}
	p.Memo = m
	return p, nil
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("toml: the plan was not produced by this generator"))
	}

	// The comment is the whole of the prologue, so with no label there is
	// nothing in front of the first table and the document opens with it.
	if err := core.WriteAll(w, []byte(m.comment)); err != nil {
		return err
	}

	rng := core.NewRand(m.seed)
	return core.FillRecords(ctx, w, rng, p.Bytes-int64(len(m.comment)), customers.New(spelling, words))
}

// minimumBytes is one shortest whole record, with no label.
func minimumBytes() int64 {
	return customers.New(spelling, words).Shortest()
}

// words is the vocabulary for names, tags, cities and notes. Its own copy
// rather than a shared one, like every other format here: D11 freezes these
// bytes per format, so one shared list would move every file at once the day a
// word changed.
var words = []string{
	"account", "amount", "balance", "branch", "broker", "budget", "buyer",
	"carrier", "charge", "client", "column", "contact", "contract", "credit",
	"customer", "delivery", "deposit", "discount", "dispatch", "district",
	"invoice", "ledger", "manager", "market", "member", "monthly", "order",
	"partner", "payment", "pending", "product", "profile", "project", "quarter",
	"receipt", "record", "refund", "region", "report", "reseller", "revenue",
	"sample", "seller", "service", "shipment", "status", "storage", "summary",
	"supplier", "support", "tariff", "ticket", "transfer", "vendor", "voucher",
	"warehouse", "weekly", "wholesale",
}
