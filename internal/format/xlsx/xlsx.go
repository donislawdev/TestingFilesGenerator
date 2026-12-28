// Package xlsx generates Excel workbooks.
//
// One sheet, inline strings rather than a shared string table. A shared table
// is what a real writer uses because it saves space when text repeats, and it
// costs a second part plus a level of indirection that buys this generator
// nothing: the text here is filler, and the size is settled by the padding
// part anyway.
//
// The packaging and the measured padding limit live in internal/format/opc,
// shared with docx and pptx.
package xlsx

import (
	"context"
	"io"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/opc"
)

const (
	generatorVersion = "1"

	nsSheet = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	nsRel   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"

	ctWorkbook  = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	ctWorksheet = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"

	minRows = 1
	// The format itself stops at 1 048 576 rows. This ceiling is lower because
	// the sheet is built in memory before it is packaged, and a million rows of
	// inline text is about 80 MB of XML before compression.
	maxRows = 200_000

	minColumns = 1
	// maxColumns is deliberately ABOVE the width of a spreadsheet, and that is
	// the whole reason for the number. It is the same ceiling CSV carries, for
	// the same question asked of the same reader.
	//
	// It said 64 until 2026-09-08, with the reason "the width a person would
	// actually look at". That reason describes a document somebody reads, and
	// this tool writes fixtures somebody tests with - a ceiling belongs to the
	// reader under test, not to our own comfort. At 64 there was no way to
	// build a sheet that asks Excel about its own limit at all.
	//
	// Measured 2026-09-08 with LibreOffice Calc 26.2.5.2 headless, on
	// workbooks built outside this tool because this tool could not build
	// them: 16384 columns come back whole, and 16385 come back as 16384 with
	// the last column dropped, exit 0 and not one word on either stream. That
	// silent loss is the thing a tester needs a fixture for, and standing on
	// both sides of the line is what a boundary set is.
	maxColumns = 32768

	// The sheet is held in memory while the package is built, so the pair is
	// bounded as well as each side.
	maxCells = 2_000_000
)

func init() {
	format.Register(format.Descriptor{
		ID:          "xlsx",
		Name:        "Excel (Office Open XML)",
		Extension:   ".xlsx",
		MediaType:   "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", // IANA
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		MinBytes: format.WorkedOut(func() int64 { return opc.Smallest(func(lead opc.Lead) []opc.Part { return parts(1, 1, 0, lead) }) }),

		Padding: format.PaddingChannel{
			Name:     "an extra part inside the package, with the archive comment for the last few bytes",
			Where:    format.PlacementEnd,
			Capacity: 0,
		},
		Label:  format.LabelVisible,
		Oracle: "libreoffice",
		Properties: []format.Property{
			{
				Name: "rows", Kind: format.PropertyInt,
				Min: minRows, Max: maxRows, Unit: "rows",
				Default: "1",
				Detail:  "How many rows of cells the sheet holds. The rest of the size you asked for is filled by a part of the file that nobody sees.",
			},
			{
				Name: "columns", Kind: format.PropertyInt,
				Min: minColumns, Max: maxColumns, Unit: "columns",
				Default: "1",
				Detail:  "How many columns each row has. Above 16384 a spreadsheet may show only the first 16384 and drop the rest without a word.",
			},
		},
		JointLimits: []format.JointLimit{{
			Of: "rows", By: "columns", Max: maxCells,
			Unit: "million cells", Per: 1_000_000, Base: "cells",
			Why: "the sheet is built in memory before it is packaged",
		}},
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

func (generator) Plan(r format.Request) (format.Plan, error) {
	label := ""
	if r.Label {
		label = r.LabelText("xlsx")
	}

	rows, err := format.WholeNumber("xlsx", r.Properties, "rows", 1, minRows, maxRows)
	if err != nil {
		return format.Plan{}, err
	}
	columns, err := format.WholeNumber("xlsx", r.Properties, "columns", 1, minColumns, maxColumns)
	if err != nil {
		return format.Plan{}, err
	}
	if err := format.CheckJointLimits("xlsx", rows, columns); err != nil {
		return format.Plan{}, err
	}

	return opc.Document{
		ID:    "xlsx",
		Name:  "XLSX",
		Label: label,
		Parts: func(lead opc.Lead) []opc.Part { return parts(rows, columns, r.Seed, lead) },
		Properties: map[string]any{
			"rows":    rows,
			"columns": columns,
			"sheets":  1,
		},
		TooSmall: func(bare int64) (reason, hint core.Said) {
			return core.Says("format.ASheetOfByAlreadyPackages", "a sheet of %s by %s already packages to that much, and a workbook cannot leave out its content types or its relationships", core.A("Rows", core.SaysN("xlsx.Rows", "%d row", "%d rows", core.A("Count", rows))), core.A("Columns", core.SaysN("xlsx.Columns", "%d column", "%d columns", core.A("Count", columns)))),
				core.Says("format.AskForBOrMoreOr9", "Ask for %d B or more, or set fewer rows", core.A("Bare", bare))
		},
	}.Plan(r)
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	return opc.WritePlan(ctx, w, "xlsx", p)
}

func parts(rows, columns int, seed uint64, lead opc.Lead) []opc.Part {
	workbook := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<workbook xmlns="` + nsSheet + `" xmlns:r="` + nsRel + `">` +
		`<sheets><sheet name="tfg" sheetId="1" r:id="rId1"/></sheets></workbook>`

	return []opc.Part{
		{Name: "[Content_Types].xml", Body: opc.ContentTypes([][2]string{
			{"/xl/workbook.xml", ctWorkbook},
			{"/xl/worksheets/sheet1.xml", ctWorksheet},
		})},
		{Name: "_rels/.rels", Body: opc.Rels([][3]string{
			{"rId1", nsRel + "/officeDocument", "xl/workbook.xml"},
		})},
		{Name: "xl/workbook.xml", Body: []byte(workbook)},
		{Name: "xl/_rels/workbook.xml.rels", Body: opc.Rels([][3]string{
			{"rId1", nsRel + "/worksheet", "worksheets/sheet1.xml"},
		})},
		// Stored, so the length of the sheet is exactly its bytes and the floor
		// of this format is one number for every seed - see opc.LineWidth.
		{Name: "xl/worksheets/sheet1.xml", Body: sheet(rows, columns, seed, lead), Store: true},
	}
}

func sheet(rows, columns int, seed uint64, lead opc.Lead) []byte {
	rng := core.NewRand(seed)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<worksheet xmlns="` + nsSheet + `"><sheetData>`)
	for row := 1; row <= rows; row++ {
		b.WriteString(`<row r="` + strconv.Itoa(row) + `">`)
		for col := 1; col <= columns; col++ {
			text := opc.Line(rng, 2)
			// The label goes in the first cell, which is where a person looks
			// and where a spreadsheet reader shows it without scrolling.
			if row == 1 && col == 1 {
				text = lead.Over(text)
			}
			b.WriteString(`<c r="` + column(col) + strconv.Itoa(row) + `" t="inlineStr"><is><t xml:space="preserve">`)
			b.WriteString(text)
			b.WriteString(`</t></is></c>`)
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData></worksheet>`)
	return []byte(b.String())
}

// column turns 1 into A and 27 into AA, which is how a spreadsheet names them.
func column(n int) string {
	var out []byte
	for n > 0 {
		n--
		out = append([]byte{byte('A' + n%26)}, out...)
		n /= 26
	}
	return string(out)
}
