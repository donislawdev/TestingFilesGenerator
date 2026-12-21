package preset

import (
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

const (
	pdfIntakeID = "pdf-intake"

	longPagesParam   = "pages"
	defaultLongPages = "500"

	// pdfPagesMax is the most pages a PDF takes, written here for the reason
	// sheetRowsMax is: a preset is registered at init, before the format
	// registry has necessarily filled. TestThePdfPresetTakesThePagesThePdfDeclares
	// asks the registry, so the copy cannot drift green.
	pdfPagesMax = 5000
	// longPagesMin is two rather than the one a PDF takes. One page is
	// one_page.pdf already, and the long document is named by its pages.
	longPagesMin = 2

	everydayGroup = "everyday"
	longGroup     = "long"
	attachedGroup = "attached"
	lockedGroup   = "locked"
	damagedGroup  = "damaged"

	// damagedSample is how big every broken file is, rather than the smallest
	// file it can be. The smallest damaged file is the engine's to work out
	// (engine.SmallestDamaged), and this package sits below the engine. Nothing
	// is lost by the padding: the PDF keeps it between its trailer and
	// startxref, so each damage aimed at a place hits what it hits at the
	// floor, and a cut takes the same share of the content as of the file
	// (measured 2026-12-16, docs/PDF-PR2-2026-12-15.md section 14.2). The
	// broken files do not depend on the parameter, so one run at the defaults
	// shows the size is enough - 5.6 times the largest floor, 1427 B.
	damagedSample = 8 << 10

	// The PDF settings this set uses, spelled here because no package owns
	// them the way textenc owns the encoding. A name spelled wrong is refused
	// by the format in refused(), so it cannot reach a run.
	pdfPages            = "pages"
	pdfCompression      = "compression"
	pdfContent          = "content"
	pdfBlankPages       = "blank_pages"
	pdfImages           = "images"
	pdfPageSize         = "page_size"
	pdfOrientation      = "orientation"
	pdfRotate           = "rotate"
	pdfBookmarks        = "bookmarks"
	pdfLinks            = "links"
	pdfFormFields       = "form_fields"
	pdfTitle            = "title"
	pdfAttachments      = "attachments"
	pdfAttachmentFormat = "attachment_format"
	pdfEncryption       = "encryption"
	pdfPassword         = "password"
	pdfOwnerPassword    = "owner_password"
	pdfPermissions      = "permissions"

	// openWith and ownerWith are what the locked documents open with. They
	// are written into the manifest beside the file, as every PDF password
	// is, so a test reads them there rather than here.
	openWith  = "test"
	ownerWith = "owner"

	// pdfIntakeQuestion is announced by the preset AND written into the header
	// of an ejected recipe. Named once rather than typed twice.
	pdfIntakeQuestion = "Does my system handle the PDFs people actually send?"
)

func init() {
	Register(Preset{
		ID:       pdfIntakeID,
		Title:    "PDF intake",
		Question: pdfIntakeQuestion,

		Parameters: []format.Property{
			{
				Name: longPagesParam, Kind: format.PropertyInt,
				Min: longPagesMin, Max: pdfPagesMax, Unit: "pages",
				Default: defaultLongPages,
				Detail: "How many pages the long document has. Its file name carries the number, " +
					"and the budget above moves with it.",
			},
		},

		Requires: []string{"MVP"},
		Catches: []string{
			"a scan with no text to select, stored as an empty document or refused as unreadable",
			"a page the document asks to turn shown upright, or a landscape page cut to the width of an upright one",
			"a locked document that breaks the text extraction rather than being refused with a reason",
			"an upload cut short by a dropped connection, stored as if it were whole",
			"a long document that times out the preview, or is kept with its first pages and the rest dropped",
		},

		Expand: expandPdfIntake,
	})
}

// pdfBase is the document every file of the set starts from: the PDF at its
// defaults with its pages compressed, the way word processors, browsers and
// printers to PDF write them. Each file changes one thing about it, so a file
// that fails names its own cause.
func pdfBase() map[string]string {
	return map[string]string{pdfCompression: "default"}
}

// pdfWith is the base with some settings changed, a new map each time.
func pdfWith(pairs ...string) map[string]string {
	props := pdfBase()
	for i := 0; i+1 < len(pairs); i += 2 {
		props[pairs[i]] = pairs[i+1]
	}
	return props
}

// everydayFiles is what a system that takes PDFs takes whatever its policy:
// each is a document people send every day, and refusing one is a fault.
func everydayFiles(pdf format.Descriptor) []setFile {
	file := func(id, name string, props map[string]string, purpose string) setFile {
		return setFile{
			id: "everyday_" + id, name: name, group: everydayGroup,
			desc: pdf, props: props, atFloor: true, expected: "accept", purpose: purpose,
		}
	}
	return []setFile{
		file("one_page", "one_page.pdf", pdfBase(),
			"One page of text, compressed the way most PDF writers do. Every other file of this set changes one thing about it, so if this one is refused the fault is not in what the others change."),
		file("table", "table.pdf", pdfWith(pdfContent, "table"),
			"One page holding a table of items, quantities, prices and a total, the shape of an invoice or a statement. Check that the text your system reads keeps the numbers in their rows."),
		file("picture", "picture.pdf", pdfWith(pdfImages, "jpg"),
			"One page with a JPEG picture above its text, the way a photo or a logo is placed. Your system should take it and show the picture."),
		file("mixed_page_sizes", "mixed_page_sizes.pdf", pdfWith(pdfPages, "5", pdfPageSize, "mixed", pdfOrientation, "mixed"),
			"Five pages of five paper sizes, upright and lying wide in turn. A preview or a thumbnail that takes the size of the first page for every page cuts or stretches the rest."),
		file("rotated", "rotated.pdf", pdfWith(pdfRotate, "90"),
			"One page the document asks the reader to turn a quarter clockwise, the way a scanner marks a page fed sideways. The page itself stands upright, so a system that ignores the request shows it unturned."),
		file("bookmarks_and_links", "bookmarks_and_links.pdf", pdfWith(pdfPages, "3", pdfBookmarks, "pages", pdfLinks, "internal"),
			"Three pages with a bookmark for each and a Next page link on each. Both lead somewhere inside the document, so nothing in it reaches the network."),
		file("form", "form.pdf", pdfWith(pdfFormFields, "all"),
			"One page with an empty form: a text field, a checkbox, a radio choice, a list and a signature field. The signature field holds no signature. Check that the fields are still there when your system hands the file back."),
		file("scan", "scan.pdf", pdfWith(pdfContent, "scan"),
			"One page that is a black and white picture of a printed page, with no text a reader can select. The manifest lists the words as ocr_text, so a test can compare them with what your OCR reads."),
		file("duplex_scan_backs", "duplex_scan_backs.pdf", pdfWith(pdfPages, "4", pdfContent, "scan", pdfBlankPages, "even"),
			"Four scanned pages where every second one is the blank back of a sheet, the way a two-sided scan of one-sided paper comes out. The manifest lists the blank pages as blank_page_numbers, so a test can check which pages your system drops or keeps."),
		file("unicode_title", "unicode_title.pdf", pdfWith(pdfTitle, "Zażółć gęślą jaźń - 報告書"),
			"One page whose title is in Polish and Japanese. A system that shows the title from the document properties should show those letters, not question marks or boxes."),
	}
}

// longFile is the document of many pages. Whether a system takes one this
// long is its own limit, so the manifest says so rather than guessing (MF5).
func longFile(pdf format.Descriptor, pages string) setFile {
	return setFile{
		id: "long_document", name: pages + "_pages.pdf", group: longGroup,
		desc: pdf, props: pdfWith(pdfPages, pages), atFloor: true,
		expected: "unspecified", reason: "none",
		purpose: "A document of " + pages + " pages of text. Whether your system takes a document this long is its own limit - check that it keeps every page or refuses the file with a message naming the limit, and never keeps the first pages without a word.",
	}
}

// attachedFile carries a file inside, which some systems refuse or strip
// because a file inside can hide what a scan of the document misses.
func attachedFile(pdf format.Descriptor) setFile {
	return setFile{
		id: "attached_xml", name: "attached_xml.pdf", group: attachedGroup,
		desc: pdf, props: pdfWith(pdfAttachments, "1", pdfAttachmentFormat, "xml"), atFloor: true,
		expected: "unspecified", reason: "none",
		purpose: "One page carrying one attached XML file, the way some electronic invoices carry their data. Whether your system takes a document with a file inside is its own policy - check that it keeps the file, removes it or refuses the document, and says which.",
	}
}

// lockedFiles are the two locks people meet: a password to open, and a
// document that opens without one but forbids what can be done with it.
// Whether a system takes a document it may not be able to read is its own
// policy.
func lockedFiles(pdf format.Descriptor) []setFile {
	return []setFile{
		{
			id: "locked_password", name: "password.pdf", group: lockedGroup,
			desc: pdf, props: pdfWith(pdfEncryption, "aes-256", pdfPassword, openWith), atFloor: true,
			expected: "unspecified", reason: "none",
			purpose: "One page locked with AES-256, opened with the password " + openWith + ", which the manifest lists beside the file. Whether your system takes a document it cannot read without a password is its own policy - check that it asks for the password or refuses the file with a reason, and never stores it as empty.",
		},
		{
			id: "locked_restricted", name: "restricted.pdf", group: lockedGroup,
			desc: pdf, props: pdfWith(pdfEncryption, "rc4-128", pdfOwnerPassword, ownerWith, pdfPermissions, "none"), atFloor: true,
			expected: "unspecified", reason: "none",
			purpose: "One page that opens without a password but forbids printing, copying and editing, the way bank statements often come. Some readers honour that and some do not - check that your system does what you decided, such as reading the text anyway or refusing to.",
		},
	}
}

// damagedFiles is the base broken one way each: an upload cut short, bytes
// after the end, and each part of the structure the PDF damages aim at. No
// expected is written for them, so the engine judges each from what the
// damage declares - a policy written again here would go stale the first
// time readers are measured again. For the same reason a purpose says what
// is broken and leaves how readers take it to the manifest's detail.
func damagedFiles(pdf format.Descriptor) []setFile {
	broken := func(name, damage, purpose string) setFile {
		return setFile{
			id: "damaged_" + name, name: name + ".pdf", group: damagedGroup,
			desc: pdf, props: pdfBase(), size: damagedSample, damage: damage, purpose: purpose,
		}
	}
	return []setFile{
		broken("cut_short", "truncate",
			"The base document with its second half missing, the way an interrupted upload leaves it. It should never be stored as if it were whole."),
		broken("junk_after_end", "append-junk",
			"The base document with random bytes after its end."),
		broken("broken_xref_offsets", "pdf-xref-offsets",
			"The base document with every offset in its cross reference table one byte out."),
		broken("broken_startxref", "pdf-startxref",
			"The base document whose startxref points at the start of the file, where there is no table."),
		broken("broken_eof_marker", "pdf-eof-marker",
			"The base document with its closing %%EOF changed."),
		broken("broken_stream_length", "pdf-stream-length",
			"The base document whose first stream says it is longer than it is."),
		broken("broken_page_tree", "pdf-missing-pages",
			"The base document whose catalog points at a page tree it does not have."),
	}
}

func expandPdfIntake(args Args) ([]byte, error) {
	pdf, err := format.Get("pdf")
	if err != nil {
		return nil, err
	}

	// The count as a number writes it, rather than as it was typed: 0500 and
	// +7 are whole numbers the parameter takes, and the file name and the
	// purpose would carry them as they stand.
	pages, err := strconv.Atoi(args[longPagesParam])
	if err != nil {
		// The parameter's declaration has already judged the value, so only a
		// fault of this program reaches here.
		return nil, core.Defect(err)
	}

	files := everydayFiles(pdf)
	files = append(files, longFile(pdf, strconv.Itoa(pages)), attachedFile(pdf))
	files = append(files, lockedFiles(pdf)...)
	files = append(files, damagedFiles(pdf)...)

	for _, f := range files {
		if err := refusedPdf(f); err != nil {
			return nil, err
		}
	}
	return plan{preset: pdfIntakeID, question: pdfIntakeQuestion, targets: draftsOf(files)}.source()
}

// refusedPdf is a refusal of one file of the set, as a refusal of the set
// (PR7), standing beside the parameter where the file was built from one.
// The range of that parameter is the PDF's own, so only a change to the
// format reaches here - and then the format's sentence says what it needs.
func refusedPdf(f setFile) error {
	err := f.refused()
	if err == nil {
		return nil
	}
	setting := ""
	if f.group == longGroup {
		setting = longPagesParam
	}
	return &ImpossibleError{Preset: pdfIntakeID, Setting: setting, Detail: withoutFormat(err, f.desc.ID)}
}
