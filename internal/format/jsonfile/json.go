// Package jsonfile generates JSON documents.
//
// The package is not called "json" so that it cannot be confused with the
// standard library package of that name at a glance, the same reason logfile is
// not called log. The format id is "json".
package jsonfile

import (
	"context"
	"fmt"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/customers"
)

// Measured on 2026-08-01, three padding channels all hold to 1 MiB: whitespace
// after the closing token, whitespace between tokens, and text inside a string
// value. That says where the format tolerates arbitrary bytes. It does not say
// where the filling should go, and those are different questions.
//
// Whitespace is the wrong answer here. A five megabyte document built as two
// kilobytes of structure and five megabytes of spaces is the right size and
// useless as a fixture - a parser skips whitespace, so it would be tested on
// almost nothing. The filling goes through whole records instead, and only the
// remainder to the exact byte lands in the text of the last one, where it stays
// smaller than a single record.
//
// Same shape as LOG and CSV: padding goes where the format has room for a long
// value, never into a truncated record.

const generatorVersion = "1"

// The literal parts of a record live on the style, because there are three
// layouts of them and the arithmetic has to measure whichever one is in use.
// See style.go.

func init() {
	format.Register(format.Descriptor{
		ID:          "json",
		Name:        "JavaScript Object Notation",
		Extension:   ".json",
		MediaType:   "application/json", // IANA, RFC 8259
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// An empty array is legal JSON, and it is not something anybody orders
		// by naming a byte count - that is a shape request, and it arrives with
		// the record count property. The minimum here is the array and one whole
		// record.
		//
		// The DEFAULT layout's minimum, the way CSV declares its default
		// dialect's. Every other layout answers for itself, through the same
		// refusal, and SmallestAccepted asks the generator rather than reading
		// this number.
		MinBytes: format.WorkedOut(func() int64 { return minimumBytes(defaultStyle()) }),

		Padding: format.PaddingChannel{
			Name:     "the note value of the last record",
			Where:    format.PlacementEnd,
			Capacity: 0,
		},

		// The label never reaches the content. An extra field changes the very
		// structure under test. The file name and the manifest carry it instead.
		Label:  format.LabelExternalOnly,
		Oracle: "node-json",
		// Nesting depth, key counts, value types and NDJSON come later.
		// Declaring only what is here makes a recipe asking for them fail
		// loudly rather than quietly producing something else.
		Properties:       properties(),
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

type memo struct {
	seed uint64
	s    style
}

func (generator) Plan(r format.Request) (format.Plan, error) {
	s, err := parseStyle(r.Properties)
	if err != nil {
		return format.Plan{}, err
	}

	least := minimumBytes(s)
	if r.Bytes < least {
		return format.Plan{}, &format.BelowMinimumError{
			Format:    "JSON",
			Requested: r.Bytes,
			Minimum:   least,
			Reason:    core.Says("format.ADocumentHoldsWholeRecordsAnd", "a document holds whole records, and one %s record with every value type needs that much", core.A("Name", s.name)),
			Hint:      core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", least)),
		}
	}

	return format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			"encoding": "utf-8",
			Formatting: s.name,
			"root":     "array",
			"depth":    3,
			// Stated even though it is always false here, so a test can assert
			// on it without knowing which formats carry a label internally.
			format.PropertyLabelEmbedded: false,
		},
		Memo: memo{seed: r.Seed, s: s},
	}, nil
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("json: the plan was not produced by this generator"))
	}

	if err := core.WriteAll(w, []byte(m.s.prologue)); err != nil {
		return err
	}

	rng := core.NewRand(m.seed)
	return core.FillRecords(ctx, w, rng, p.Bytes-int64(len(m.s.prologue)), customers.New(m.s.Spelling, words))
}

// minimumBytes is the opening bracket and one whole record, computed rather
// than written down so it cannot drift away from the template the way a number
// in a document would.
func minimumBytes(s style) int64 {
	return int64(len(s.prologue)) + customers.New(s.Spelling, words).Shortest()
}

// words is the vocabulary for names, tags, cities and notes. English by
// default, like the rest of the text group.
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
