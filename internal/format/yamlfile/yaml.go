// Package yamlfile generates YAML documents.
//
// The package is not called "yaml" so that it cannot be confused with the
// parser this module already links, the same reason jsonfile is not called
// json and logfile is not called log. The format id is "yaml".
package yamlfile

import (
	"context"
	"fmt"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/customers"
)

// Measured on 2026-09-22 across twelve candidate channels and four readers -
// PyYAML 6.0.3, ruamel.yaml 0.19.1, goccy/go-yaml 1.19.2 and gopkg.in/yaml.v3
// 3.0.1. Comments, quoted scalars, block scalars and blank lines all hold to
// 10 MB, and odd sizes are reachable everywhere. Written up in
// docs/YAML-TOML-2026-09-22.md.
//
// A comment wins that measurement and loses the design, which is the second
// half of the lesson rather than a footnote. A parser throws comments away, so
// a five megabyte document built as two kilobytes of records and five
// megabytes of comment is the right size and a useless fixture - the system
// under test gets two kilobytes of work. It is the same trap JSON turned down
// with whitespace.
//
// So the filler goes where the reader has to carry it: the note value of the
// last record. The comment carries the label instead, and that is worth
// something on its own - a comment is not data, so YAML is the first record
// format here whose label rides inside the file without changing the structure
// under test. CSV and JSON label from the outside for exactly that reason.
const (
	generatorVersion = "1"

	// The document is a block mapping holding a block sequence, rather than
	// the flow style that would also be legal. YAML is a superset of JSON, so
	// a flow document would BE a JSON document with a different extension -
	// which is the one thing this format must not produce if it is to be worth
	// having beside jsonfile.
	rootOpen = "records:\n"
)

// spelling is the record as a sequence item under the root key.
var spelling = customers.Spelling{
	ID:      "  - id: ",
	Name:    "\n    name: ",
	Mail:    "\n    email: ",
	Amount:  "\n    amount: ",
	Active:  "\n    active: ",
	Tags:    "\n    tags:\n      - ",
	NextTag: "\n      - ",
	City:    "\n    address:\n      city: ",
	Zip:     "\n      zip: ",
	// The note is quoted where every other scalar is plain, and the reason is
	// the smallest file rather than taste. The filler in a closing record can
	// come to nought bytes, and a plain scalar with nothing after the colon is
	// null - so the type of this value would depend on the size asked for,
	// which is a defect no size guard could see. Quoted, it is the empty
	// string at every size.
	Note: "\n    note: \"",
	More: "\"\n", Last: "\"\n",
}

func init() {
	format.Register(format.Descriptor{
		ID:          "yaml",
		Name:        "YAML",
		Extension:   ".yaml",
		MediaType:   "application/yaml", // IANA, RFC 9512
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// An empty file is legal YAML - measured, all four readers take it and
		// return a null document. It is still not what a byte count orders:
		// that is a shape request, and it arrives with a record count property
		// this build does not have yet. The minimum here is the root and one
		// whole record, the same answer JSON gives to the same question about
		// an empty array.
		MinBytes: format.WorkedOut(minimumBytes),

		Padding: format.PaddingChannel{
			Name:  "the note value of the last record",
			Where: format.PlacementEnd,
			// No ceiling found to 10 MB, which is where the measurement
			// stopped. Above that is not knowledge this project has.
			Capacity: 0,
		},

		Label:  format.LabelInternal,
		Oracle: "python-yaml",
		// Record counts, flow style, multiple documents and encodings other
		// than UTF-8 come later. Declaring only what is here makes a recipe
		// asking for them fail loudly rather than quietly producing something
		// else.
		//
		// UTF-16 is a measured possibility rather than an oversight: with a
		// byte order mark in front of it, all four readers took utf-16le and
		// utf-16be, and refused both without one. That is a joint rule between
		// two settings, so it arrives with them or not at all.
		Properties:       nil,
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
			Format:    "YAML",
			Requested: r.Bytes,
			Minimum:   least,
			Reason:    core.Says("format.ADocumentHoldsARootKey", "a document holds a root key and whole records, and one of each needs that much"),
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
			"style":       "block",
			"depth":       3,
		},
	}

	// A comment carries the label without touching the content, in front of the
	// document where a person opening the file reads it first. Nothing in the
	// label needs escaping, and it has to leave room for a whole record.
	line := ""
	if r.Label {
		line = "# " + r.LabelText("yaml") + "\n"
	}
	m := memo{seed: r.Seed, comment: format.LabelComment(&p, line, int64(len(line)), r.Bytes-least)}
	p.Memo = m
	return p, nil
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("yaml: the plan was not produced by this generator"))
	}

	head := m.comment + rootOpen
	if err := core.WriteAll(w, []byte(head)); err != nil {
		return err
	}

	rng := core.NewRand(m.seed)
	return core.FillRecords(ctx, w, rng, p.Bytes-int64(len(head)), customers.New(spelling, words))
}

// minimumBytes is the root key and one shortest whole record, with no label.
func minimumBytes() int64 {
	return int64(len(rootOpen)) + customers.New(spelling, words).Shortest()
}

// words is the vocabulary for names, tags, cities and notes. Its own copy
// rather than a shared one, like every other format here: D11 freezes these
// bytes per format, so one shared list would move twenty four files at once
// the day a word changed.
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
