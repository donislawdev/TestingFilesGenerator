package pdf

// The settings this format declares - what the window draws, what tfg formats
// prints and what the registry checks a value against before the generator
// ever sees it.

import (
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
)

// documentProperties is the block of settings describing the document rather
// than its pages. The window draws the name above them and tfg formats prints
// it, see format.Property.Group.
const documentProperties = "Document properties"

// formsAndLinks is the block of settings for what a person can click and fill
// in, and what a reader lists beside the pages. Folded like the document
// properties, because most runs leave every one of them off.
const formsAndLinks = "Forms and links"

// pageContentGroup is the block of settings for what the pages show.
const pageContentGroup = "Page content"

// lockGroup is the block of settings for the password and what a reader lets
// a person do. Folded, because most runs leave the document open.
const lockGroup = "Password and permissions"

// The methods that lock a document, which the password and the permissions
// say something about.
var lockMethods = []string{archive.AES128, archive.AES256, rc4Bits128, rc4Bits40}

// whileLocked is when the password and the permissions say anything: a menu
// opens on its default and sends it, so a password with the encryption left at
// none is somebody who did not choose how to lock with it, refused for the
// reason the archives give (archive.whileLocked).
var whileLocked = format.When(archive.Encryption, lockMethods...).
	For(core.Says("pdf.APasswordLocks", "a password locks the document"))

// aesNeedsVersion is the rule AES has: PDF 1.7. AES-128 came in 1.6 and
// AES-256 as an extension of 1.7, so a document saying 1.4 and locked with
// either would claim a version that cannot have it, and raising the version
// unasked would write a file the recipe did not describe.
var aesNeedsVersion = format.Requirement{
	When:    format.When(archive.Encryption, archive.AES128, archive.AES256),
	Must:    format.Is{Setting: "pdf_version", Values: []string{defaultVersion}},
	Because: core.Says("pdf.AesNeedsVersion", "AES encryption needs PDF 1.7"),
}

// permissionsNeedAnOwner is the rule permissions have: an owner password. An
// empty one is the password, and a reader opening the document with the
// owner password allows everything, so without one the permissions would
// hold against nobody.
var permissionsNeedAnOwner = format.Requirement{
	When:    format.When(permissionsKey, noCopy, noEdit, noPrint, none),
	Must:    format.Is{Setting: ownerPasswordKey, Given: true},
	Because: core.Says("pdf.PermissionsNeedAnOwner", "permissions hold only against a reader without the owner password"),
}

// passwordShape is what a password accepts - words for a person, no password.
const passwordShape = "printable ASCII, up to 32 characters, or 127 with aes-256" //nolint:gosec // G101: words about a password, not one

// nextPageNeedsTwo is the rule a link to the next page has: two pages or more.
// On a single page the link would lead to the page it is on, and a test of how
// an application follows a link inside a document would follow nothing.
var nextPageNeedsTwo = format.Requirement{
	When:    format.When("links", linksInternal, linksBoth),
	Must:    format.Is{Setting: "pages", AtLeast: 2},
	Because: core.Says("pdf.NextPageNeedsTwo", "a link to the next page needs at least two pages"),
}

// anyText is what a setting written as free text accepts, said once for the
// six of them.
const anyText = "any text"

// dateText is what a date accepts. The three ways a date may be written are
// the ones dateShape reads, and none leaves the date out.
const dateText = "a date such as `2024-02-29` or `2024-02-29T13:45:00+02:00`, or `none`"

// twoPagesForMixed is the rule a document of mixed pages has: two pages or
// more, or the file would be a single page of one size and one way up with a
// manifest saying it is mixed. Somebody testing how a reader copes with pages
// that differ would get a pass from a document where nothing differs.
// Declared since 2026-12-01, so a window marks the page count before Generate.
func twoPagesForMixed(setting string) format.Requirement {
	return format.Requirement{
		When:    format.When(setting, mixed),
		Must:    format.Is{Setting: "pages", AtLeast: 2},
		Because: core.Says("pdf.MixedPagesNeedTwo", "mixed pages need at least two pages"),
	}
}

// pageRules are the rules other settings put on the number of pages. The
// settings declare them, and a refusal of a size reads them for the fewest
// pages it may suggest, so the two cannot come apart.
var pageRules = []format.Requirement{twoPagesForMixed("page_size"), twoPagesForMixed("orientation"), nextPageNeedsTwo, blankNeedsTwo}

// fewestPages is the fewest pages the settings in props allow.
func fewestPages(props map[string]string) int64 {
	fewest := int64(1)
	value := func(name string) string { return props[name] }
	for _, r := range pageRules {
		if r.Must.Setting == "pages" && r.Holds(properties, value) {
			fewest = max(fewest, r.Must.AtLeast)
		}
	}
	return fewest
}

var properties = []format.Property{
	{
		Name: "pages", Kind: format.PropertyInt,
		Min: 1, Max: maxPages,
		Default: strconv.Itoa(defaultPages),
		Detail:  "How many pages the document has.",
	},
	{
		Name: "page_size", Kind: format.PropertyChoice,
		// Written out rather than read from the map, so one build cannot
		// offer a different set from the next. The ORDER is not decided here:
		// registration sorts every closed set, so the menu in the window,
		// "tfg formats pdf" and the wording of a refusal all list them the
		// same way round.
		Choices: []string{"a4", "a3", "a5", "letter", "legal", mixed},
		Default: "a4",
		Detail: "The paper size every page uses. Mixed goes through a4, letter, legal, a3 and a5 " +
			"in turn, one a page, and needs at least two pages.",
	},
	{
		Name: "orientation", Kind: format.PropertyChoice,
		Choices: []string{orientPortrait, orientLandscape, mixed},
		Default: orientPortrait,
		Detail: "Whether pages stand upright or lie wide. Mixed alternates the two, starting upright, " +
			"and needs at least two pages.",
	},
	{
		Name: "rotate", Kind: format.PropertyChoice,
		Choices: []string{"0", "90", "180", "270"},
		Default: "0",
		Detail: "Asks the reader to turn every page clockwise by this many degrees when it shows it. " +
			"The page itself stays upright, so a reader that ignores the request shows it unturned.",
	},
	{
		Name: "pdf_version", Kind: format.PropertyChoice,
		Choices:  []string{"1.4", defaultVersion},
		Default:  defaultVersion,
		Requires: []format.Requirement{aesNeedsVersion},
		Detail: "The version written at the start of the file. AES encryption needs 1.7. " +
			"Otherwise nothing else changes, because the rest of the document uses nothing newer than 1.4.",
	},
	{
		// The same words as the archives, so a person choosing how hard to
		// squeeze chooses the same way in every format that offers it.
		Name: archive.Compression, Kind: format.PropertyChoice,
		Choices: []string{archive.CompressBest, archive.CompressDefault, archive.CompressFast, archive.CompressNone},
		Default: archive.CompressNone,
		Detail: "Compresses what the pages show, the way most PDF writers do. " +
			"A page of text takes about a third of its size with none, and a scanned page of A4 about 20 KB instead of 484 KB. " +
			"Attached files and pictures stay as they are. " +
			"Fast leaves pages a few percent larger than default, and best is almost the same as default. " +
			"The smallest size you can ask for allows for the longest page any seed can draw, " +
			"so it is 20 to 40 bytes a page above what one particular file needs.",
	},
	{
		Name: "content", Kind: format.PropertyChoice, Group: pageContentGroup,
		Choices: []string{contentText, contentTable, contentPrintTest, contentScan},
		Default: contentText,
		Detail: "What every page shows under its heading. Text is lines of words. " +
			"Table is items with a quantity, a unit price and an amount, and the total of the page under them. " +
			"Print test is patches of the four printer inks and of red, green and blue, a ramp of greys, " +
			"lines from 2 pt down to 0.1 pt and text from 6 pt to 12 pt, with a mark at each corner of the page. " +
			"Scan is a black and white picture of a printed page at 200 dpi, with its heading, lines of words and label, " +
			"and no text a reader can select. The manifest lists the words as ocr_text, so a test can check what OCR reads. " +
			"Links, form fields and pictures are drawn over the scan, so their words can still be selected. " +
			"A scanned page of A4 is 484 KB with compression none and about 20 KB compressed. " +
			"A page with little room shows fewer rows or parts, down to none.",
	},
	{
		// Declared before the picture, the links and the form, because each of
		// them changes the file only while some page is not blank.
		Name: blankPagesKey, Kind: format.PropertyChoice, Group: pageContentGroup,
		Choices: []string{none, blankAll, blankEven, blankLast},
		Default: none,
		Detail: "Pages that show nothing - no heading, no text and no label. " +
			"All leaves every page blank. Even leaves every second page blank, starting with page 2, " +
			"the way one-sided sheets come out of a two-sided scan. Last leaves the final page blank. " +
			"A blank page keeps its paper size and orientation, and with content scan it is the picture of an empty sheet. " +
			"The manifest lists the blank pages as blank_page_numbers. Even and last need at least two pages.",
	},
	{
		Name: "images", Kind: format.PropertyChoice, Group: pageContentGroup,
		Choices:  []string{imagesNone, imagesJPG, imagesPNG},
		Default:  imagesNone,
		OnlyWhen: whileAPageShows,
		Detail: "A picture on every page that is not blank, between the heading and what the page shows. " +
			"Jpg stores it as a JPEG and png as the compressed rows of a PNG. " +
			"It is the same picture of 360 by 240 pixels in every file, drawn up to 120 pt tall " +
			"and smaller on a page with little room.",
	},
	{
		Name: "form_fields", Kind: format.PropertyChoice, Group: formsAndLinks,
		Choices:  append(append([]string{none}, fieldKinds...), formAll),
		Default:  none,
		OnlyWhen: whileAPageShows,
		Detail: "Empty form fields on the first page, for a person or a test to fill in. " +
			"Each kind gives one field: text to type in, checkbox to tick, radio to pick A or B, " +
			"choice to pick from a list, signature to sign in. All gives one of each. " +
			"The signature field is empty and holds no signature.",
	},
	{
		Name: "bookmarks", Kind: format.PropertyChoice, Group: formsAndLinks,
		Choices: []string{none, bookmarksPages},
		Default: none,
		Detail: "Bookmarks a reader lists beside the pages. Pages gives one bookmark a page, " +
			"named Page 1, Page 2 and so on, and asks the reader to open with the list showing.",
	},
	{
		Name: "links", Kind: format.PropertyChoice, Group: formsAndLinks,
		Choices:  []string{none, linksInternal, linksExternal, linksBoth},
		Default:  none,
		OnlyWhen: whileAPageShows,
		Detail: "Links a person can click. Internal puts a Next page link under the heading of every page that is not blank, " +
			"and needs at least two pages. On the last page it leads back to the first, unless that page is blank. " +
			"External puts a link to https://example.com/ on the first page, which a reader may ask about before " +
			"it opens a browser. Both does the two.",
	},
	{
		Name: attachmentsKey, Kind: format.PropertyInt, Group: attachedFiles,
		Min: 0, Max: archive.MaxMembers,
		Default: "0",
		Detail: "How many files the document carries, listed in the attachments panel of a reader. " +
			"When the files are not all alike, describe each kind on its own instead - " +
			"with Add files inside on Several batches, or contains in a recipe.",
	},
	{
		Name: attachmentFormatKey, Kind: format.PropertyText, Group: attachedFiles,
		// Not a choice, for the reason the archives give: the allowed values
		// are whatever this build registered.
		Shape:   archive.FormatShape,
		Default: archive.DefaultFormat,
		Detail:  "The format of the attached files. A pdf carries a pdf too, which carries nothing itself.",
	},
	{
		Name: attachmentSizeKey, Kind: format.PropertySize, Group: attachedFiles,
		Default: archive.DefaultSizeText,
		Detail: "How big each attached file is. The document grows by the files as they are, " +
			"with nothing compressed.",
	},
	{
		Name: "title", Kind: format.PropertyText, Shape: anyText, Group: documentProperties,
		Detail: "The title a reader shows in its title bar and in the document properties. " +
			"Left empty, the title is the self describing label, or the name of this tool without one.",
	},
	{
		Name: "author", Kind: format.PropertyText, Shape: anyText, Group: documentProperties,
		Detail: "The author in the document properties. Left empty, the document names none.",
	},
	{
		Name: "subject", Kind: format.PropertyText, Shape: anyText, Group: documentProperties,
		Detail: "The subject in the document properties. Left empty, the document has none.",
	},
	{
		Name: "keywords", Kind: format.PropertyText, Shape: anyText, Group: documentProperties,
		Detail: "The keywords in the document properties, as one line of text. Left empty, the document has none.",
	},
	{
		Name: "creator", Kind: format.PropertyText, Shape: anyText, Group: documentProperties,
		Detail: "The program the document says it was written in, such as Microsoft Word. " +
			"Left empty, the document names none.",
	},
	{
		Name: "producer", Kind: format.PropertyText, Shape: anyText, Group: documentProperties,
		Default: defaultProducer,
		Detail:  "The program the document says turned it into a PDF.",
	},
	{
		Name: "created", Kind: format.PropertyText, Shape: dateText, Group: documentProperties,
		Default: defaultCreated,
		Detail: "When the document says it was created. A time written without a zone is kept without one, " +
			"and `none` leaves the date out.",
	},
	{
		Name: "modified", Kind: format.PropertyText, Shape: dateText, Group: documentProperties,
		Detail: "When the document says it was last changed, written the same way as created. " +
			"Left empty, the document has no such date.",
	},
	{
		// The same word and the AES words of the archives, so a person
		// locking a file locks it the same way in every format that offers it.
		Name: archive.Encryption, Kind: format.PropertyChoice, Group: lockGroup,
		Choices: append([]string{archive.NoEncryption}, lockMethods...),
		Default: archive.NoEncryption,
		Detail: "Locks the document the way PDF writers do. A reader asks for the password before it shows anything, " +
			"unless the password is left empty. RC4 is the old method every reader opens, and AES needs PDF 1.7. " +
			"A locked document from this tool is a fixture rather than protection - the key comes from the run seed, " +
			"so the same recipe gives the same document on any machine, and the passwords are written into the manifest beside it.",
	},
	{
		Name: archive.Password, Kind: format.PropertyText, Group: lockGroup,
		Text:     format.TextSecret,
		OnlyWhen: whileLocked,
		Shape:    passwordShape,
		Detail: "The password a reader asks for before it opens the document. Left empty, the document opens " +
			"without asking and only the permissions hold. It is written into the manifest as you typed it.",
	},
	{
		Name: ownerPasswordKey, Kind: format.PropertyText, Group: lockGroup,
		Text:     format.TextSecret,
		OnlyWhen: whileLocked,
		Requires: []format.Requirement{permissionsNeedAnOwner},
		Shape:    passwordShape,
		Detail: "The password that opens the document with every permission, the one its author would use. " +
			"Left empty, it is the same as the password. It is written into the manifest as you typed it.",
	},
	{
		Name: permissionsKey, Kind: format.PropertyChoice, Group: lockGroup,
		OnlyWhen: whileLocked,
		Choices:  []string{permitAll, noCopy, noEdit, noPrint, none},
		Default:  permitAll,
		Detail: "What a reader lets a person do once the document is open. No printing stops printing, " +
			"no copying stops copying text and pictures out, no editing stops changes to pages, notes and form fields, " +
			"and none stops all three. They need an owner password. A reader decides itself whether to honour them, " +
			"and some do not.",
	},
}
