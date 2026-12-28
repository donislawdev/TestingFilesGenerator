// Package yamlfile generates YAML documents.
//
// The package is not called "yaml" so that it cannot be confused with the
// parser this module already links, the same reason jsonfile is not called
// json and logfile is not called log. The format id is "yaml".
package yamlfile

import (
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

func init() {
	d := document.Descriptor()
	d.Name, d.Extension = "YAML", ".yaml"
	d.MediaType = "application/yaml" // IANA, RFC 9512
	d.Oracle = "python-yaml"
	d.GeneratorVersion = generatorVersion
	// Record counts, flow style, multiple documents and encodings other than
	// UTF-8 come later. Declaring only what is here makes a recipe asking for
	// them fail loudly rather than quietly producing something else.
	//
	// UTF-16 is a measured possibility rather than an oversight: with a byte
	// order mark in front of it, all four readers took utf-16le and utf-16be,
	// and refused both without one. That is a joint rule between two settings,
	// so it arrives with them or not at all.
	format.Register(d)
}

// document is this format to the package that plans and writes it.
var document = customers.Document{
	ID: "yaml", Name: "YAML", Open: rootOpen,
	// The record as a sequence item under the root key.
	Spelling: customers.Spelling{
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
	},
	Words: words,
	Facts: map[string]any{"style": "block", "depth": 3},
	Holds: core.Says("format.ADocumentHoldsARootKey", "a document holds a root key and whole records, and one of each needs that much"),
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
