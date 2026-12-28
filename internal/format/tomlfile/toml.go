// Package tomlfile generates TOML documents.
//
// The package is not called "toml" so that it cannot be confused with the
// parser the toolkit already pulls into this module, the same reason jsonfile
// is not called json. The format id is "toml".
package tomlfile

import (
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

func init() {
	d := document.Descriptor()
	d.Name, d.Extension = "TOML", ".toml"
	d.MediaType = "application/toml" // IANA
	d.Oracle = "python-toml"
	d.GeneratorVersion = generatorVersion
	// Record counts and table layouts come later. Declaring only what is here
	// makes a recipe asking for them fail loudly.
	//
	// Encoding is not a gap here, it is the format. TOML 1.0 says a document is
	// UTF-8, and measured on 2026-09-22 both readers refuse a byte order mark
	// even in front of UTF-8 - so there is nothing to offer rather than
	// something not built yet. Saying so with the reason beats the generic "no
	// such property", which reads as a hole in this build.
	d.Unsupported = []format.UnsupportedSetting{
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
	}
	format.Register(d)
}

// document is this format to the package that plans and writes it. There is
// nothing in front of the first record, because a TOML document is a table
// already: with no label it opens with the first of them.
var document = customers.Document{
	ID: "toml", Name: "TOML",
	// An array of tables rather than one inline array, because that is the
	// shape a person meets in a real TOML file. There is no root key: a TOML
	// document is a table already.
	Spelling: customers.Spelling{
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
	},
	Words: words,
	Holds: core.Says("format.ADocumentHoldsWholeRecordsAnd2", "a document holds whole records, and one table of them with every value type needs that much"),
	Facts: map[string]any{
		"style": "array-of-tables",
		// A TOML document has no null. The record here carries one value of every
		// type the format does have, and the absence is stated rather than left
		// for somebody to notice it is shorter than the JSON one.
		"null_supported": false,
	},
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
