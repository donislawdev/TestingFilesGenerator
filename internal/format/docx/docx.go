// Package docx generates Word documents.
//
// The first of the three Office formats, and the first container whose parts
// are fixed by a specification rather than chosen by the caller. A ZIP holds
// user files. A DOCX holds a document, a table of content types and a set of
// relationships, and none of those is optional.
//
// The packaging, the measured padding limit and the size arithmetic live in
// internal/format/opc, shared with xlsx and pptx.
package docx

import (
	"context"
	"io"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/opc"
)

const (
	generatorVersion = "1"

	nsWord = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	nsRel  = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"

	ctDocument = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"

	minParagraphs = 1
	// A paragraph costs about a hundred bytes of XML, so the ceiling is about
	// what a document of a few megabytes of prose would hold. Past that the
	// padding part carries the size, which is cheaper for everyone.
	maxParagraphs = 50_000

	// wordsPerParagraph keeps a paragraph the length of a sentence rather than
	// a word, so a document opened by a person reads as a document.
	wordsPerParagraph = 12
)

func init() {
	format.Register(format.Descriptor{
		ID:          "docx",
		Name:        "Word (Office Open XML)",
		Extension:   ".docx",
		MediaType:   "application/vnd.openxmlformats-officedocument.wordprocessingml.document", // IANA
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		MinBytes: format.WorkedOut(func() int64 { return opc.Smallest(func(lead opc.Lead) []opc.Part { return parts(1, 0, lead.Label) }) }),

		Padding: format.PaddingChannel{
			// Measured 2026-08-19 against LibreOffice, the only reader of
			// these packages on the machine this was written on. The archive
			// comment - which the format document named as the channel, at
			// 64 KB - stops working at 513 B. The padding part has no ceiling
			// that anything found.
			Name:     "an extra part inside the package, with the archive comment for the last few bytes",
			Where:    format.PlacementEnd,
			Capacity: 0,
		},
		Label:  format.LabelVisible,
		Oracle: "libreoffice",
		Properties: []format.Property{
			{
				Name: "paragraphs", Kind: format.PropertyInt,
				Min: minParagraphs, Max: maxParagraphs, Unit: "paragraphs",
				Default: "1",
				Detail:  "How many paragraphs of text the document holds. The rest of the size you asked for is filled by a part of the file that nobody sees.",
			},
		},
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

func (generator) Plan(r format.Request) (format.Plan, error) {
	label := ""
	if r.Label {
		label = r.LabelText("docx")
	}

	paragraphs, err := format.WholeNumber("docx", r.Properties, "paragraphs", 1, minParagraphs, maxParagraphs)
	if err != nil {
		return format.Plan{}, err
	}

	return opc.Document{
		ID:    "docx",
		Name:  "DOCX",
		Label: label,
		Parts: func(lead opc.Lead) []opc.Part { return parts(paragraphs, r.Seed, lead.Label) },
		Properties: map[string]any{
			"paragraphs": paragraphs,
		},
		TooSmall: func(bare int64) (reason, hint core.Said) {
			return core.Says("format.ADocumentOfAlreadyPackagesTo", "a document of %s already packages to that much, and a Word file cannot leave out its content types or its relationships", core.A("Count", core.SaysN("docx.Paragraphs", "%d paragraph", "%d paragraphs", core.A("Count", paragraphs)))),
				core.Says("format.AskForBOrMoreOr3", "Ask for %d B or more, or set fewer paragraphs", core.A("Bare", bare))
		},
	}.Plan(r)
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	return opc.WritePlan(ctx, w, "docx", p)
}

// parts is the smallest set a Word document can have: the table of content
// types, the relationship pointing at the document, and the document.
func parts(paragraphs int, seed uint64, label string) []opc.Part {
	return []opc.Part{
		{Name: "[Content_Types].xml", Body: opc.ContentTypes([][2]string{
			{"/word/document.xml", ctDocument},
		})},
		{Name: "_rels/.rels", Body: opc.Rels([][3]string{
			{"rId1", nsRel + "/officeDocument", "word/document.xml"},
		})},
		// Stored rather than compressed, and it is the one part that is. Its
		// length is then exactly its bytes, so the floor of this format is one
		// number for every seed and every requested size - see opc.LineWidth.
		{Name: "word/document.xml", Body: document(paragraphs, seed, label), Store: true},
	}
}

func document(paragraphs int, seed uint64, label string) []byte {
	rng := core.NewRand(seed)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<w:document xmlns:w="` + nsWord + `"><w:body>`)
	if label != "" {
		b.WriteString(paragraph(opc.Text(opc.FixedLabel(label))))
	}
	for i := 0; i < paragraphs; i++ {
		b.WriteString(paragraph(opc.Line(rng, wordsPerParagraph)))
	}
	b.WriteString(`<w:sectPr/></w:body></w:document>`)
	return []byte(b.String())
}

func paragraph(text string) string {
	return `<w:p><w:r><w:t xml:space="preserve">` + text + `</w:t></w:r></w:p>`
}
