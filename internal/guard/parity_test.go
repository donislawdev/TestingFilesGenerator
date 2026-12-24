package guard

import (
	"sort"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/tool/all"
)

// D1 says every capability of the engine is reachable from both surfaces, and
// until 2026-08-03 nothing watched it.
//
// The regression surface ran to forty eight rows and none of them asked
// whether the window can do what the command line can. The layer test watches
// the import graph, which is a different question - it proves cli and gui
// cannot reach into each other, not that they offer the same things.
// PRODUCT.md section 8 calls the drift between them the largest risk in the
// project, and the defence on record was a sentence.
//
// This guard is armed before the first widget on purpose. Started later it
// would begin with a full list of things already built and no way to tell what
// was missed on the way. Started now it begins with everything on the "not
// yet" list and it is green - the value is not that it catches something
// today, it is that from today the distance to parity is a number the test
// prints rather than something anybody has to remember.

// reachableFromTheWindow is what the desktop window can do.
//
// The bar for moving an entry here is deliberately narrow, because a capability
// listed as reachable that the window does not actually offer would make this
// guard agree with the thing it exists to catch. Two things are required, and
// the second is the one that is easy to skip: there is a control on the screen,
// AND a guard presses it and finds the value on the other side. Drawing a box
// that is dropped on the way to the engine looks exactly like drawing one that
// works.
//
// Filled on 2026-08-05 with the first generate window. It had been empty since
// the guard was armed on 2026-08-03, which was the point: the distance started
// as the whole list rather than as whatever was left after nobody was watching.
//
// This is where the section keys used to be ruled out, and the paragraph is
// replaced rather than deleted because it explained a real thing. It said
// recipe:targets and recipe:output name a part of a document rather than a
// setting, that no control corresponds to either, and that the window produced
// one target rather than a list - building an engine target directly and writing
// no recipe. It ended "they arrive with the screen that edits recipes", and on
// 2026-08-18 that screen arrived. It composes a document and the run is made
// from what comes back out of it, so the sections are produced rather than
// merely named.
var reachableFromTheWindow = []string{
	// A named question, its parameters drawn by the same code that draws a
	// format's settings - because a preset parameter IS a format.Property.
	// TestTheWindowOffersEveryPresetThereIs and the two beside it, one of which
	// runs the same preset from both surfaces and compares the bytes.
	"preset:size-boundaries",
	"preset:size-boundaries.limit",
	"preset:size-boundaries.spread",
	// The second preset and its one parameter. Pressed on the screen by
	// TestThePresetScreenBuildsTheMinimalSetTheCommandLineBuilds, which types
	// a list of formats into the box and compares the run with the one the
	// command line makes from the same list.
	"preset:empty-and-minimal",
	"preset:empty-and-minimal.formats",
	// The global flag this preset supplies a value for, drawn from
	// preset.Global and pressed by TestThePresetScreenCanBuildTheSetInAnyFormat,
	// which runs the set and reads the bytes back rather than looking at the
	// menu.
	"preset:size-boundaries.format",

	// The three presets of 2026-09-22, and every parameter of each. Drawn by
	// the same code as the two above, because a preset parameter IS a
	// format.Property - which is what made far-over, the first closed set any
	// preset has declared, arrive as a menu with no window code at all.
	"preset:text-encoding",
	"preset:text-encoding.sample",
	"preset:tabular-import",
	"preset:tabular-import.rows",
	"preset:tabular-import.columns",
	"preset:pdf-intake",
	"preset:pdf-intake.pages",
	"preset:upload-validation",
	"preset:upload-validation.limit",
	"preset:upload-validation.allow",
	"preset:upload-validation.deny",
	"preset:upload-validation.far-over",
	"preset:upload-validation.bulk",
	// The server set, 2026-12-16, drawn by the same code: a stack is a menu,
	// the limits are boxes, and the format it reads is the global flag the
	// Presets screen offers for every set that reads one.
	"preset:server-limits",
	"preset:server-limits.stack",
	"preset:server-limits.body-limit",
	"preset:server-limits.file-limit",
	"preset:server-limits.max-files",
	"preset:server-limits.format",

	// The preset of unusual file names, 2026-09-24, and the global flag it
	// gives txt to. Run from the screen by
	// TestThePresetScreenWritesTheNamesTheCommandLineWrites, and the menu's
	// first value asked by TestEveryFlagAPresetReadsDefaultsToOneValueOnBothSurfaces.
	"preset:filename-handling",
	"preset:filename-handling.format",

	// The preset of picture sizes, 2026-11-17, with every parameter and the
	// global flag it gives jpg to. Run from the screen with all three stated
	// by TestThePresetScreenBuildsThePictureSizesTheCommandLineBuilds, which
	// compares the pictures with the command line's byte for byte.
	"preset:picture-sizes",
	"preset:picture-sizes.groups",
	"preset:picture-sizes.content",
	"preset:picture-sizes.format",

	// A recipe that builds on a preset, since 2026-09-22: the switch and the
	// menu on the batch screen are the extends key, and the chosen preset's
	// parameters under it are the with section, drawn from the declaration
	// the way the preset screen draws them. Pressed rather than looked at:
	// TestARecipeBuiltOnAPresetFromTheWindowGivesTheBytesTheFileGives runs
	// the same recipe from the batch screen and from a file and compares
	// the manifests.
	"recipe:extends",
	"recipe:with",

	// What to break about the files, drawn from the damage registry rather
	// than listed in the window, with the parameters of whatever is chosen
	// drawn by the same call that draws a format's settings.
	//
	// Pressed rather than looked at: TestARunFromTheWindowIsReallyDamaged sets
	// the menu and a parameter, presses Generate and reads the BYTES back, so
	// a window that drew the control and dropped the choice on the way to the
	// engine would redden here rather than passing as a drawn box.
	"recipe:targets.damage",

	// Every format the registry holds, taken from the registry itself rather
	// than listed in the window. TestTheWindowOffersEveryFormatTheRegistryHas.
	"format:bmp",
	"format:docx",
	"format:csv",
	"format:gif",
	"format:html",
	"format:ico",
	"format:jpg",
	"format:pptx",
	"format:rtf",
	"format:json",
	"format:geojson",
	"format:otlp",
	"format:eml",
	"format:multipart",
	"format:json-base64",
	"format:log",
	"format:avif",
	"format:jxl",
	"format:md",
	"format:pdf",
	"format:png",
	"format:xlsx",
	"format:svg",
	"format:targz",
	"format:tiff",
	"format:webp",
	"format:txt",
	"format:wav",
	"format:webm",
	"format:mp4",
	"format:xml",
	"format:yaml",
	"format:toml",
	"format:env",
	"format:ini",
	"format:ps1",
	"format:srt",
	"format:ics",
	"format:vcf",
	"format:fastq",
	"format:mt940",
	"format:elixir0",
	"format:nacha",
	"format:dicom",
	"format:parquet",
	"format:zip",

	// Drawn from the declaration and nothing else, which is what declaring
	// properties rather than only naming them was for: the kind picks the
	// control, the range and the closed set become the sentence under it, and
	// the refusal comes from the registry in the registry's words. A format that
	// gains a property gains its field with no window code.
	// TestTheWindowDrawsAFieldForEveryDeclaredProperty.
	"property:bmp.height",
	"property:env.bom",
	"property:env.export",
	"property:env.letters",
	"property:env.line_ending",
	"property:env.pitfall",
	"property:env.quote_style",
	"property:ini.assignment",
	"property:ini.bom",
	"property:ini.comments",
	"property:ini.encoding",
	"property:ini.letters",
	"property:ini.line_ending",
	"property:ini.pitfall",
	"property:ps1.bom",
	"property:ps1.encoding",
	"property:ps1.exit_code",
	"property:ps1.interaction",
	"property:ps1.letters",
	"property:ps1.line_ending",
	"property:ps1.pitfall",
	"property:ps1.requires",
	"property:ps1.run_seconds",
	"property:ps1.streams",
	"property:srt.bom",
	"property:srt.cue_lines",
	"property:srt.encoding",
	"property:srt.letters",
	"property:srt.line_ending",
	"property:srt.pitfall",
	"property:srt.tags",
	"property:ics.alarm",
	"property:ics.attendees",
	"property:ics.component",
	"property:ics.letters",
	"property:ics.line_ending",
	"property:ics.pitfall",
	"property:ics.recurrence",
	"property:ics.times",
	"property:vcf.letters",
	"property:vcf.line_ending",
	"property:vcf.phones",
	"property:vcf.photo",
	"property:vcf.pitfall",
	"property:vcf.version",
	"property:fastq.layout",
	"property:fastq.line_ending",
	"property:fastq.pitfall",
	"property:fastq.quality_scores",
	"property:fastq.read_length",
	"property:fastq.read_names",
	"property:fastq.trimmed",
	"property:fastq.unknown_bases",
	"property:mt940.code_page",
	"property:mt940.currency",
	"property:mt940.details",
	"property:mt940.envelope",
	"property:mt940.line_ending",
	"property:mt940.pitfall",
	"property:mt940.statement_entries",
	"property:elixir0.code_page",
	"property:elixir0.line_ending",
	"property:elixir0.orders",
	"property:elixir0.payment_date",
	"property:elixir0.pitfall",
	"property:nacha.addenda",
	"property:nacha.batch_entries",
	"property:nacha.direction",
	"property:nacha.line_ending",
	"property:nacha.payment_date",
	"property:nacha.pitfall",
	"property:nacha.sec_code",
	"property:dicom.frames",
	"property:dicom.height",
	"property:dicom.letters",
	"property:dicom.modality",
	"property:dicom.patient",
	"property:dicom.pitfall",
	"property:dicom.study",
	"property:dicom.transfer_syntax",
	"property:dicom.width",
	"property:parquet.compression",
	"property:parquet.dictionary",
	"property:parquet.group_rows",
	"property:parquet.letters",
	"property:parquet.nulls",
	"property:parquet.pitfall",
	"property:parquet.timestamp_type",
	"property:csv.columns",
	"property:csv.delimiter",
	"property:csv.header",
	"property:csv.line_ending",
	"property:csv.quote_style",
	"property:docx.paragraphs",
	"property:eml.attachment_format",
	"property:eml.attachment_size",
	"property:eml.attachments",
	"property:eml.body",
	"property:eml.layout",
	"property:eml.charset",
	"property:eml.filename_style",
	"property:eml.headers",
	"property:eml.inline",
	"property:eml.inline_format",
	"property:eml.inline_size",
	"property:eml.line_endings",
	"property:eml.message_depth",
	"property:eml.recipients",
	"property:eml.text_encoding",
	"property:pptx.slides",
	"property:rtf.characters",
	"property:rtf.elements",
	"property:rtf.inline",
	"property:rtf.inline_format",
	"property:rtf.inline_size",
	"property:rtf.links",
	"property:rtf.nesting",
	"property:rtf.picture_data",
	"property:rtf.text_encoding",
	"property:xlsx.columns",
	"property:xlsx.rows",
	"property:bmp.width",
	"property:geojson.altitude",
	"property:geojson.antimeridian",
	"property:geojson.bbox",
	"property:geojson.formatting",
	"property:geojson.geometry",
	"property:geojson.holes",
	"property:geojson.ids",
	"property:geojson.precision",
	"property:geojson.unlocated",
	"property:geojson.vertices",
	"property:geojson.winding",
	"property:otlp.batch",
	"property:otlp.body",
	"property:otlp.bom",
	"property:otlp.depth",
	"property:otlp.empty_envelope",
	"property:otlp.end_before_start",
	"property:otlp.enum_encoding",
	"property:otlp.exemplars",
	"property:otlp.formatting",
	"property:otlp.id_encoding",
	"property:otlp.interval",
	"property:otlp.key_case",
	"property:otlp.large_numbers",
	"property:otlp.level_mix",
	"property:otlp.metric_kind",
	"property:otlp.non_finite",
	"property:otlp.rate",
	"property:otlp.signal",
	"property:otlp.start",
	"property:otlp.status_mix",
	"property:otlp.temporality",
	"property:otlp.time_order",
	"property:otlp.trace_context",
	"property:multipart.field",
	"property:multipart.file_format",
	"property:multipart.file_size",
	"property:multipart.filename_style",
	"property:multipart.files",
	"property:multipart.line_endings",
	"property:multipart.part_type",
	"property:json-base64.field",
	"property:json-base64.file_encoding",
	"property:json-base64.file_format",
	"property:json-base64.name_field",
	"property:json-base64.type_field",
	"property:gif.frames",
	"property:gif.height",
	"property:gif.width",
	"property:html.bom",
	"property:html.characters",
	"property:html.elements",
	"property:html.formatting",
	"property:html.inline",
	"property:html.inline_format",
	"property:html.inline_size",
	"property:html.links",
	"property:html.nesting",
	"property:html.structure",
	"property:html.styles",
	"property:ico.embed",
	"property:ico.height",
	"property:ico.width",
	"property:jpg.background",
	"property:jpg.content",
	"property:jpg.foreground",
	"property:jpg.guides",
	"property:jpg.height",
	"property:jpg.quality",
	"property:jpg.text",
	"property:jpg.width",
	"property:json.formatting",
	"property:log.entry_format",
	"property:log.ip_version",
	"property:log.level_mix",
	"property:log.line_ending",
	"property:log.methods",
	"property:log.rate",
	"property:log.status_mix",
	"property:log.timestamps",
	"property:md.bom",
	"property:md.encoding",
	"property:xml.bom",
	"property:xml.encoding",
	"property:pdf.page_size",
	"property:pdf.pages",
	// The settings of 2026-09-29, drawn by the same code - the eight that
	// describe the document under a heading of their own, from the Group
	// the declaration carries.
	"property:pdf.orientation",
	"property:pdf.rotate",
	"property:pdf.pdf_version",
	"property:pdf.compression",
	"property:pdf.title",
	"property:pdf.author",
	"property:pdf.subject",
	"property:pdf.keywords",
	"property:pdf.creator",
	"property:pdf.producer",
	"property:pdf.created",
	"property:pdf.modified",
	// The forms and links of 2026-12-15, under the heading their Group gives.
	"property:pdf.bookmarks",
	"property:pdf.links",
	"property:pdf.form_fields",
	"property:pdf.content",
	"property:pdf.blank_pages",
	"property:pdf.images",
	"property:pdf.attachments",
	"property:pdf.attachment_format",
	"property:pdf.attachment_size",
	// The lock of 2026-12-16, under the heading its Group gives, the two
	// passwords in boxes that hide what is typed, as the archive's does.
	"property:pdf.encryption",
	"property:pdf.password",
	"property:pdf.owner_password",
	"property:pdf.permissions",
	// The placeholder is one declaration shared by the picture formats that
	// draw one (placeholder.Properties), so the window draws its fields from
	// that declaration under the heading Placeholder, as it draws every other.
	"property:png.background",
	"property:png.content",
	"property:png.foreground",
	"property:png.guides",
	"property:png.height",
	"property:png.text",
	"property:png.width",
	// SVG names its dimensions the same way the nine picture formats do, on
	// purpose - the window draws all eleven with one piece of code, and a
	// person who has learnt "width" once has learnt it here too. What SVG does
	// not carry over is their joint megapixel ceiling, because it writes text
	// rather than holding a raster while it encodes.
	"property:svg.background",
	"property:svg.content",
	"property:svg.foreground",
	"property:svg.guides",
	"property:svg.height",
	"property:svg.text",
	"property:svg.width",
	"property:targz.compression",
	"property:targz.depth",
	"property:targz.directory_entries",
	"property:targz.entries",
	"property:targz.entry_mode",
	"property:targz.entry_owner",
	"property:targz.entry_format",
	"property:targz.entry_size",
	"property:tiff.height",
	"property:tiff.width",
	"property:txt.bom",
	"property:txt.encoding",
	"property:webp.height",
	"property:webp.width",
	"property:avif.height",
	"property:avif.quality",
	"property:avif.width",
	"property:jxl.height",
	"property:jxl.quality",
	"property:jxl.width",
	"property:wav.bit_depth",
	"property:wav.channels",
	"property:wav.content",
	"property:wav.sample_rate",
	"property:mp4.change_interval",
	"property:mp4.duration",
	"property:mp4.frame_rate",
	"property:mp4.height",
	"property:mp4.keyframe_interval",
	"property:mp4.quality",
	"property:mp4.width",
	"property:webm.change_interval",
	"property:webm.duration",
	"property:webm.frame_rate",
	"property:webm.height",
	"property:webm.keyframe_interval",
	"property:webm.quality",
	"property:webm.width",
	"property:zip.compression",
	"property:zip.depth",
	"property:zip.directory_entries",
	"property:zip.encryption",
	"property:zip.entries",
	"property:zip.entry_format",
	"property:zip.entry_size",
	"property:zip.password",

	// One target's worth of settings, each with a field and each found again in
	// the manifest of a run started from the window.
	// TestWhatIsTypedOnTheScreenIsWhatGetsWritten.
	"recipe:output.dir",
	"recipe:seed",
	"recipe:targets.count",
	"recipe:targets.format",
	"recipe:targets.id",
	"recipe:targets.label",
	"recipe:targets.name",
	"recipe:targets.properties",
	"recipe:targets.size",

	// The recipe screen, 2026-08-18. Several batches in one run, with the ways
	// of asking that one target's worth of form had no room for.
	//
	// Every one of these is pressed by TestWhatIsTypedOnTheRecipeScreenIsWhatGetsWritten,
	// which runs the screen and reads the manifest off the disk - the narrow bar
	// this list is meant to be held to, rather than "there is a box for it".
	//
	// The three section keys arrive here because the screen composes a document
	// with those sections in it and the run is made from what comes back out.
	// They were absent before for the reason written above: no control
	// corresponds to a section, and the screens that produced one target wrote
	// no recipe at all.
	"recipe:targets",
	"recipe:targets.group",
	// The box under the batch's manifest notes, since 2026-09-25.
	"recipe:targets.purpose",
	// The box beside it, since 2026-11-10: the name a file is handed to the
	// system under test under, when no disk stores it.
	"recipe:targets.send-as",
	"recipe:targets.boundary",
	"recipe:targets.contains",
	"recipe:targets.expected",
	"recipe:targets.size-range",
	"recipe:defaults",
	"recipe:defaults.label",
	"recipe:output",
	"recipe:output.manifest",

	// The tools. Every tool, what it works on and every setting it takes are
	// drawn from the declaration on the Tools tab - held by
	// TestTheToolsScreenOffersEveryToolWithEveryBox, which walks the registry
	// rather than this list, and by TestTheWindowRunsAToolAndSaysWhatTheCommandLineSays.
	"tool:checksum",
	"tool:checksum.algorithm",
	"tool:checksum.expected",
	"tool:checksum.file",
	// Held by TestTheToolsTabWritesAndChecksAFolder as well, which runs both
	// from the screen through the pickers.
	"tool:checksum-check",
	"tool:checksum-check.checksum_file",
	"tool:checksum-write",
	"tool:checksum-write.algorithm",
	"tool:checksum-write.folder",
	// Held by TestTheToolsTabLooksIntoAnArchive, which runs it from the
	// screen with the limit set and holds what it says to the command line.
	"tool:archive-scan",
	"tool:archive-scan.archive",
	"tool:archive-scan.unpacked_limit",
	// The two that take a list of paths and answer with a table, held by
	// TestAListOfPathsGrowsUntilARunHasReadIt and
	// TestALongTableIsShownShortAndCopiedWhole as well.
	"tool:duplicates",
	"tool:duplicates.at_least",
	"tool:duplicates.folders",
	"tool:duplicates.hidden",
	"tool:duplicates.kind",
	"tool:photo-fit",
	"tool:photo-fit.dimensions",
	"tool:photo-fit.limit",
	"tool:photo-fit.longest_side",
	"tool:photo-fit.photos",
	"tool:photo-fit.save_as",
	// The request kits and their judge, drawn from the declaration the same
	// way and held by the two guards above it.
	"tool:api-requests",
	"tool:api-requests.accept",
	"tool:api-requests.auth",
	"tool:api-requests.field",
	"tool:api-requests.manifest",
	"tool:api-requests.method",
	"tool:api-requests.output",
	"tool:api-requests.reject",
	"tool:api-requests.target",
	"tool:api-requests.url",
	"tool:api-judge",
	"tool:api-judge.accept",
	"tool:api-judge.manifest",
	"tool:api-judge.reject",
	"tool:api-judge.results",
}

// notYetReachable is everything the engine can do that the window cannot.
//
// This list may only shrink. It is long on purpose: it is the distance to
// parity, written down rather than estimated.
//
// Some entries are here for a second reason - the engine refuses them too, so
// neither surface has them. policy, engine, targets.fill, defaults.fill and
// output.split_threshold are all answered today with "not in this build yet".
//
// That is five. It was seven until 2026-09-22, when extends and with were
// built - engine, command line and the batch screen's base section in one
// change - and both left this list. It was eight until 2026-09-09:
// targets.mutations was refused with a message pointing at a module that
// will never exist, and it is now targets.damage, which both surfaces reach.
// Each left this list rather than moving down it, which is what this list is
// for - the distance to parity is only allowed to shrink.
//
// The sentence said seven once before, until 2026-08-18, and was wrong: it had
// left out output.split_threshold, which recipe.go has refused all along.
// Counted from the code that does the refusing rather than from this list,
// which is the only way it could have been found - a comment has no guard, and
// the number here looked as settled as the ones a test prints.
//
// They stay on this list because a key nobody has built is still a
// key the window cannot produce, and separating the two reasons would be a
// second list to keep in step for no gain.
var notYetReachable = []string{
	"recipe:allow_nondeterministic",
	"recipe:defaults.fill",
	"recipe:engine",
	"recipe:locale",
	"recipe:output.split_threshold",
	"recipe:policy",
	"recipe:targets.fill",
	"recipe:version",
}

// capabilities is everything the engine can be asked for, gathered from the
// code that defines it rather than from a list somebody typed.
//
// Four sources, because four different things can drift apart: the keys a
// recipe accepts, the formats this build registered, the settings each format
// declares, and the presets. A window has to reach all four to be at parity.
//
// The presets arrived last and they arrived late, which is the whole lesson of
// O59 in docs/OBSERVATIONS.md. This guard was armed before the first widget so
// that it would never start from a full list of things already built - and then
// size-boundaries was registered and it stayed green, because a preset is not a
// recipe key and not a format and nothing here looked for one. Measured on
// 2026-08-04: adding the preset did not redden this, while adding the recipe key
// group reddened it at once.
//
// Reads is counted, and it was not until 2026-08-12. The reasoning for leaving
// it out was that a preset supplying a default for --format adds no capability,
// because the format is already on this list - which is true of the format and
// false of the thing that went missing. "size-boundaries in a format somebody
// chose" is its own capability and it belongs to a SCREEN: the command line had
// it from the day the preset was registered, the window could only ever produce
// PDFs, and this guard was green throughout. Reported by the owner from the
// screen rather than caught here.
//
// So the unit is the pair. A preset reading a flag no surface draws a control
// for is now a capability nobody has classified, which is what this guard does
// something about.
func capabilities() []string {
	var out []string
	for _, k := range recipe.Keys() {
		out = append(out, "recipe:"+k)
	}
	for _, d := range format.All() {
		out = append(out, "format:"+d.ID)
		for _, p := range d.Properties {
			out = append(out, "property:"+d.ID+"."+p.Name)
		}
	}
	for _, p := range preset.All() {
		out = append(out, "preset:"+p.ID)
		for _, param := range p.Parameters {
			out = append(out, "preset:"+p.ID+"."+param.Name)
		}
		// A name here cannot collide with a parameter above it: CLI.md section
		// 6 calls that a mistake in the definition of the preset, and there is
		// a guard that refuses to let one ship.
		for _, name := range p.Reads {
			out = append(out, "preset:"+p.ID+"."+name)
		}
	}
	// A tool is a capability as well, and so is everything it works on and
	// takes: a tool the command line runs and the window cannot is D1 broken
	// the day it is registered.
	for _, d := range tool.All() {
		out = append(out, "tool:"+d.ID)
		for _, in := range d.Inputs {
			out = append(out, "tool:"+d.ID+"."+in.Name)
		}
		for _, p := range d.Settings {
			out = append(out, "tool:"+d.ID+"."+p.Name)
		}
	}
	sort.Strings(out)
	return out
}

func TestEveryEngineCapabilityIsClassifiedForBothSurfaces(t *testing.T) {
	reachable := map[string]bool{}
	for _, c := range reachableFromTheWindow {
		reachable[c] = true
	}
	pending := map[string]bool{}
	for _, c := range notYetReachable {
		pending[c] = true
	}

	all := capabilities()
	known := map[string]bool{}
	var unclassified []string
	for _, c := range all {
		known[c] = true
		switch {
		case reachable[c] && pending[c]:
			t.Errorf("%s is on both lists, so nobody can tell whether the window has it", c)
		case reachable[c] || pending[c]:
		default:
			unclassified = append(unclassified, c)
		}
	}

	if len(unclassified) > 0 {
		t.Errorf("the engine gained %d capabilit%s nobody has said anything about:\n  %s\n"+
			"Put each on reachableFromTheWindow if the window offers it, or on "+
			"notYetReachable to say out loud that it does not. Adding to the engine "+
			"without answering this is exactly the drift D1 forbids.",
			len(unclassified), plural(len(unclassified)), strings.Join(unclassified, "\n  "))
	}

	// A list that outlived what it described would quietly overstate how close
	// the two surfaces are.
	for _, c := range append(append([]string{}, reachableFromTheWindow...), notYetReachable...) {
		if !known[c] {
			t.Errorf("%s is classified and the engine no longer has it - remove the entry", c)
		}
	}

	t.Logf("D1 parity: %d of %d capabilities reachable from the window, %d still to go",
		len(reachableFromTheWindow), len(all), len(notYetReachable))
}

func plural(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}
