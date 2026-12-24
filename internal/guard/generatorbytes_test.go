package guard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
)

// Untouchable rule 3, D11: the bytes of a generated file do not change inside a
// major version. Somebody's CI asserts on a hash we produced, and a drift shows
// up there as a wall of red with nothing to explain it.
//
// Nothing was guarding that. The neighbouring file pins the STANDARD LIBRARY -
// flate, gzip, zip, png - which catches a Go upgrade moving the ground under
// us. It says nothing about our own code. And the determinism tests compare two
// runs of one binary, so they stay green when every byte of a format changes,
// because both runs changed together.
//
// So this is the guard for the half nobody was watching: a refactor of a
// generator that quietly produces different files. It is the same class as the
// canonical form of a recipe, and it takes the same remedy - a pinned value.
//
// If this goes red, that is a breaking change. It needs a major version bump,
// a changelog entry and a decision by the owner. Never edit the golden file to
// make it green. That single move turns a guard into decoration.

const generatorGoldenFile = "testdata/generator-golden.json"

// The cases are fixed on purpose: one per format, plus the switches that change
// bytes rather than just size. The seed is written here rather than defaulted,
// because a default that moved would move every hash below.
const goldenSeed = 7741

// placeholderEverySetting is a placeholder with each of its settings away from
// its default, a map of its own for every case that asks.
func placeholderEverySetting() map[string]string {
	return map[string]string{
		"content": "placeholder", "width": "320", "height": "180",
		"text": "Hero{index:04}_{width}x{height}", "background": "1e293b", "foreground": "e2e8f0", "guides": "true",
	}
}

func goldenCases() map[string]engine.Target {
	cases := map[string]engine.Target{
		// Every format at a size comfortably above its minimum.
		"txt_4kib": {ID: "g", Format: "txt", Sizes: engine.Uniform(1, 4096), Label: true},
		"png_64kib": {ID: "g", Format: "png", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "64"}},
		"pdf_16kib": {ID: "g", Format: "pdf", Sizes: engine.Uniform(1, 16384), Label: true},
		// The PDF settings of 2026-09-29. The first case above pins all of
		// them at their defaults, which is the promise that they cost the
		// default document nothing. These pin what they write when set: text
		// in both of the ways a string is written, a date in a zone and a
		// date with no time, and pages of five sizes lying both ways, turned
		// and under the older header.
		"pdf_document_properties": {ID: "g", Format: "pdf", Sizes: engine.Uniform(1, 16384), Label: true,
			Properties: map[string]string{
				"title": "Zażółć (gęślą) jaźń", "author": "QA", "subject": "Invoices", "keywords": "a, b",
				"creator": "Microsoft Word", "producer": "Producer 1.0",
				"created": "2024-02-29T13:45:00+02:00", "modified": "1999-12-31",
			}},
		"pdf_mixed_pages": {ID: "g", Format: "pdf", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{
				"pages": "5", "page_size": "mixed", "orientation": "mixed", "rotate": "270", "pdf_version": "1.4",
			}},
		// The three Office packages, each at a size well above its floor. What
		// they pin is a whole OPC container: the parts, their order, the
		// compression of each one and the padding part that settles the size.
		"docx_32kib": {ID: "g", Format: "docx", Sizes: engine.Uniform(1, 32768), Label: true},
		"xlsx_32kib": {ID: "g", Format: "xlsx", Sizes: engine.Uniform(1, 32768), Label: true},
		"pptx_32kib": {ID: "g", Format: "pptx", Sizes: engine.Uniform(1, 32768), Label: true},

		// With content, because how many paragraphs, rows or slides there are
		// changes every byte of the package rather than only its length.
		"docx_32kib_many_paragraphs": {ID: "g", Format: "docx", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"paragraphs": "40"}},
		"xlsx_32kib_grid": {ID: "g", Format: "xlsx", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"rows": "25", "columns": "4"}},
		"pptx_32kib_five_slides": {ID: "g", Format: "pptx", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"slides": "5"}},

		"bmp_64kib": {ID: "g", Format: "bmp", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "64"}},

		// The two formats whose picture is grown to fill the request, so the
		// dimensions are arithmetic rather than a setting. Pinned without them,
		// because that arithmetic is what a refactor would move.
		//
		// It was one until 2026-08-29. TIFF stores its pixels uncompressed
		// too, so it is built the same way and needs the same pair of cases.
		"bmp_100kib_sized_to_fit": {ID: "g", Format: "bmp", Sizes: engine.Uniform(1, 102400), Label: true},
		"tiff_64kib": {ID: "g", Format: "tiff", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "64"}},
		"tiff_100kib_sized_to_fit": {ID: "g", Format: "tiff", Sizes: engine.Uniform(1, 102400), Label: true},

		// Naming one side and letting the other be worked out is its own
		// branch, and it had no case until 2026-08-29. The mutation that
		// removes that arithmetic came back NOT CAUGHT with the two cases
		// above in place: one names both sides and the other names neither,
		// so neither of them ever reached it. That was a hole in the evidence
		// rather than in the code, and this is what closes it.
		"tiff_64kib_width_only": {ID: "g", Format: "tiff", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "128"}},
		// An odd size. TIFF 6.0 starts a directory on a word boundary, and
		// last in a file of an odd size it would start on an odd byte, so
		// such a file puts it right behind the header (O342) - a layout the
		// three cases above, all of an even size, never reach.
		"tiff_odd_size": {ID: "g", Format: "tiff", Sizes: engine.Uniform(1, 65537), Label: true,
			Properties: map[string]string{"width": "64", "height": "64"}},
		// WebP, pinned from three sides. Its size is arithmetic rather than
		// whatever a compressor decides, so a drift here can be a wrong SIZE and
		// not only different bytes - the same shape as BMP and TIFF.
		"webp_64kib": {ID: "g", Format: "webp", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},

		// One side named, so the other is worked out from the bytes that are
		// left. TIFF found by measurement that a case naming both sides and a
		// case naming neither both miss that arithmetic entirely.
		"webp_64kib_width_only": {ID: "g", Format: "webp", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "100"}},

		// An odd size, which is the case the padding was rebuilt for. Every RIFF
		// chunk block costs an even number of bytes, so without the tail after
		// the payload this request could not be answered at all.
		"webp_odd_size": {ID: "g", Format: "webp", Sizes: engine.Uniform(1, 65537), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},

		// AVIF, and it is pinned for a reason the formats above do not have: the
		// pixels are coded by a library this project does not own. These hashes
		// are what would notice the codec being raised underneath us, which is
		// the whole reason it is pinned rather than followed.
		//
		// No width only case here. Every other picture format works the missing
		// side out from the bytes that are left, and AVIF cannot: what a picture
		// encodes to is whatever the coder decides, so there is no arithmetic to
		// run backwards and a named width simply keeps the default height.
		"avif_64kib": {ID: "g", Format: "avif", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},

		// Quality is the one setting that changes how many bytes the coder
		// emits, so it reaches code the case above never does.
		"avif_quality": {ID: "g", Format: "avif", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "48", "quality": "90"}},

		// An odd size. The free box takes any length at all, so this is the case
		// that would catch padding that could only step in twos.
		"avif_odd_size": {ID: "g", Format: "avif", Sizes: engine.Uniform(1, 65537), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},

		// JPEG XL, whose picture is coded by a borrowed encoder like AVIF's, so
		// these hashes pin that module's version as much as our own bytes.
		// The dimensions are named, which keeps the case away from the size
		// ladder and pointed at the container and the padding instead.
		"jxl_64kib": {ID: "g", Format: "jxl", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},

		// Quality is the one setting that changes how many bytes the coder
		// emits, so it reaches code the case above never does.
		"jxl_quality": {ID: "g", Format: "jxl", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "48", "quality": "70"}},

		// WebM, whose picture is coded by gav1d like AVIF's and whose stream
		// and container are ours. Three cases for three roads: the ladder at
		// the default settings, a picture named by hand in a film with several
		// key frames and so several clusters and cue points, and an odd size,
		// which the Void carries a byte at a time.
		"webm_64kib": {ID: "g", Format: "webm", Sizes: engine.Uniform(1, 65536), Label: true},
		"webm_named": {ID: "g", Format: "webm", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "48", "duration": "2s", "keyframe_interval": "1s", "frame_rate": "25"}},
		"webm_odd_size": {ID: "g", Format: "webm", Sizes: engine.Uniform(1, 65537), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},
		// The three above are films of one AV1 tile. This one is cut into
		// tiles - the clock's, the square's and the rest - so a change to how
		// a picture is cut or to which tile is coded again moves its bytes.
		"webm_tiles": {ID: "g", Format: "webm", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "640", "height": "360", "duration": "3s"}},
		// Wider than one tile can be: the rest of the width is cut in two
		// unequal columns, 32 and 33 superblocks, and a row of nine into four
		// and five for the area tile_info leaves a tile, the larger last.
		"webm_wide": {ID: "g", Format: "webm", Sizes: engine.Uniform(1, 524288), Label: true,
			Properties: map[string]string{"width": "4240", "height": "1000", "duration": "2s"}},

		// MP4, the same films in ISO base media boxes (docs/MP4-2026-10-07.md):
		// its stream is the WebM's, which TestAnMP4CarriesTheFramesOfTheWebMOfTheSameRequest
		// holds frame for frame, so what these pin is the container - the sample
		// tables of one key frame and of several, chunks of one tile and of
		// tiles, and a free box a byte longer.
		"mp4_64kib": {ID: "g", Format: "mp4", Sizes: engine.Uniform(1, 65536), Label: true},
		"mp4_named": {ID: "g", Format: "mp4", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "48", "duration": "2s", "keyframe_interval": "1s", "frame_rate": "25"}},
		"mp4_odd_size": {ID: "g", Format: "mp4", Sizes: engine.Uniform(1, 65537), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},
		"mp4_tiles": {ID: "g", Format: "mp4", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "640", "height": "360", "duration": "3s"}},
		"mp4_wide": {ID: "g", Format: "mp4", Sizes: engine.Uniform(1, 524288), Label: true,
			Properties: map[string]string{"width": "4240", "height": "1000", "duration": "2s"}},

		// An odd size. The free box takes any length at all, so this is the case
		// that would catch padding that could only step in twos.
		"jxl_odd_size": {ID: "g", Format: "jxl", Sizes: engine.Uniform(1, 65537), Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},

		"gif_64kib": {ID: "g", Format: "gif", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "64"}},

		// The still GIF, which is a different encoder rather than the same one
		// with a smaller number. frames: 1 takes the plain path and writes no
		// control block, no loop block and no second image descriptor, so the
		// case above never reaches any of that arithmetic and a change to it
		// would move nobody's bytes that anything here measures.
		//
		// It is also the way back to the bytes this package wrote before it
		// could animate, which is a promise the package comment makes. Pinning
		// it is what stops that sentence from being a sentence.
		"gif_64kib_one_frame": {ID: "g", Format: "gif", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "64", "frames": "1"}},

		// Enough frames that the marker lands somewhere different from either
		// end, so the arithmetic placing it is measured rather than assumed.
		// With three frames a wrong divisor still puts the square inside the
		// picture and nothing notices.
		"gif_64kib_eight_frames": {ID: "g", Format: "gif", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"width": "64", "height": "64", "frames": "8"}},
		"ico_32kib": {ID: "g", Format: "ico", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"width": "32", "height": "32"}},

		// What sits inside an icon changes every byte of it, so both answers
		// are pinned rather than only the one the default picks.
		"ico_32kib_png_inside": {ID: "g", Format: "ico", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"width": "32", "height": "32", "embed": "png"}},

		// The first lossy format. Its bytes are pinned like every other, and
		// what that pins is different: not that the picture survives a round
		// trip, which JPEG never promises, but that the same request encodes
		// to the same file. Quality is named rather than left to the default,
		// because the default is a number somebody may change and this case
		// has to keep measuring the same thing if they do.
		// A picture too narrow for the label, so the omitted label path is
		// pinned too. Without it, drawing a label the picture has no room for
		// changes nothing any case measures - checked by breaking it.
		"jpg_narrow_label_omitted": {ID: "g", Format: "jpg", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"width": "8", "height": "8", "quality": "90"}},
		"jpg_32kib": {ID: "g", Format: "jpg", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"width": "64", "height": "64", "quality": "90"}},

		// Padding past what one comment segment can carry, which is the shape
		// no other format has - PNG refuses beyond one chunk and this one
		// writes as many segments as the size needs.
		"jpg_192kib_many_segments": {ID: "g", Format: "jpg", Sizes: engine.Uniform(1, 196608), Label: true,
			Properties: map[string]string{"width": "64", "height": "64", "quality": "90"}},
		"wav_32kib": {ID: "g", Format: "wav", Sizes: engine.Uniform(1, 32768), Label: true},

		// WAV only pads when the audio does not land on the size exactly, and
		// the padding is audio modulo the frame size - two bytes here, never a
		// frame's worth. wav_32kib happens to be a size the audio fills
		// exactly, so it walks past the filler without touching it, and until
		// 2026-09-06 no case pinned that path at all.
		//
		// Found by measurement rather than by reading: making the filler emit a
		// constant moved 33 of the 54 cases and not one of them was a WAV.
		"wav_with_the_padding_chunk": {ID: "g", Format: "wav", Sizes: engine.Uniform(1, 102400), Label: true},

		// Both sides of the tone table of 2026-09-06, which works one cycle of
		// the sine out and then reads it back rather than asking again.
		//
		// Reading it back is not bit for bit what recomputing gives, but at
		// sixteen bits the difference lands far below the step between one
		// sample value and the next, so the file comes out identical. This case
		// is here to keep it that way, at a length where the tone has wrapped
		// many times over. Measured, not proved: forty combinations of seed,
		// size, rate and channel count, none of which moved a byte.
		"wav_past_one_cycle": {ID: "g", Format: "wav", Sizes: engine.Uniform(1, 1048576), Label: true},

		// At thirty two bits the step between sample values is small enough to
		// show the difference, so this file DID change and is the only pinned
		// witness to it. No golden case set bit_depth at all before this one.
		//
		// The size is two megabytes because smaller ones do not witness
		// anything, and the first version of this case picked one of those.
		// Measured at the pinned seed, where the cycle is 14700 frames:
		// 512 KiB differs in 0 bytes, 1 MiB in 38, 2 MiB in 250, 4 MiB in 1048.
		// A case sitting at 512 KiB would have been green whatever the tone
		// table did, and would have looked like coverage.
		"wav_32bit_past_one_cycle": {ID: "g", Format: "wav", Sizes: engine.Uniform(1, 2097152), Label: true,
			Properties: map[string]string{"bit_depth": "32"}},

		"zip_16kib": {ID: "g", Format: "zip", Sizes: engine.Uniform(1, 16384), Label: true},
		"md_8kib":   {ID: "g", Format: "md", Sizes: engine.Uniform(1, 8192), Label: true},
		"log_8kib":  {ID: "g", Format: "log", Sizes: engine.Uniform(1, 8192), Label: true},

		// The way back from the breaking change of 2026-08-31, and the reason
		// this case exists rather than a sentence promising the same thing:
		// timestamps=fixed has to reproduce the file this tool wrote before it
		// could advance the clock, to the byte. The hash below is the one
		// log_8kib carried until that day, moved here unchanged. Same shape as
		// frames=1 for the still GIF.
		"log_8kib_the_way_back": {ID: "g", Format: "log", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"timestamps": "fixed"}},

		// One case per shape that is not built out of the Apache line, because
		// each has its own stretchable field and its own arithmetic. JSON lines
		// is the one whose closing entry has to land inside a quoted string.
		"log_syslog": {ID: "g", Format: "log", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"entry_format": "syslog"}},
		"log_json_lines": {ID: "g", Format: "log", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"entry_format": "json-lines"}},

		// The axes that change the length of a line rather than its shape: a
		// longer address, and a terminator of two bytes instead of one.
		"log_nginx_v6_crlf": {ID: "g", Format: "log", Sizes: engine.Uniform(1, 8193), Label: true,
			Properties: map[string]string{"entry_format": "nginx", "ip_version": "v6", "line_ending": "crlf"}},
		"csv_8kib": {ID: "g", Format: "csv", Sizes: engine.Uniform(1, 8192), Label: true},

		// The two quote styles that are not the default. Each one is a
		// different file rather than the same file punctuated differently:
		// "all" wraps every field including the header, and "none" makes the
		// description stop carrying the separator, because an unquoted field
		// cannot hold one. Both change the floor as well as the bytes, which is
		// why neither is covered by the case above.
		"csv_8kib_quote_all": {ID: "g", Format: "csv", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"quote_style": "all"}},
		"csv_8kib_quote_none": {ID: "g", Format: "csv", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"quote_style": "none"}},

		// A width that is not the six this format started with. Every column
		// carries its own value and its own separator, so this pins the whole
		// row template rather than a count in a header - and it is the case
		// that would move if somebody reordered the columns while keeping their
		// number, which no size or count check would see.
		"csv_8kib_seventeen_columns": {ID: "g", Format: "csv", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"columns": "17"}},
		"json_8kib": {ID: "g", Format: "json", Sizes: engine.Uniform(1, 8192), Label: true},

		// The two layouts that are not the default. Whitespace is the whole of
		// what changes, and whitespace is exactly what a hash sees.
		"json_8kib_minified": {ID: "g", Format: "json", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"formatting": "minified"}},
		"json_8kib_indented": {ID: "g", Format: "json", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"formatting": "indented"}},
		"xml_8kib":  {ID: "g", Format: "xml", Sizes: engine.Uniform(1, 8192), Label: true},
		"html_8kib": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 8192), Label: true},
		"svg_8kib":  {ID: "g", Format: "svg", Sizes: engine.Uniform(1, 8192), Label: true},

		// XML is the only one of the three that carries the label in the file,
		// as a comment, so it is the only one where the switch moves bytes. For
		// CSV and JSON the label never reaches the content, and both positions
		// would pin the same file.
		"xml_8kib_no_label": {ID: "g", Format: "xml", Sizes: engine.Uniform(1, 8192), Label: false},

		// The two configuration formats. Both carry the label inside the file,
		// in a comment, so like XML the switch moves their bytes and both
		// positions are pinned. Unlike XML the comment sits in front of
		// everything, so what the second case pins is the whole document
		// shifting rather than a line coming out of the middle.
		"yaml_8kib":          {ID: "g", Format: "yaml", Sizes: engine.Uniform(1, 8192), Label: true},
		"yaml_8kib_no_label": {ID: "g", Format: "yaml", Sizes: engine.Uniform(1, 8192), Label: false},
		"toml_8kib":          {ID: "g", Format: "toml", Sizes: engine.Uniform(1, 8192), Label: true},
		"toml_8kib_no_label": {ID: "g", Format: "toml", Sizes: engine.Uniform(1, 8192), Label: false},

		// The label is a byte affecting switch, not a cosmetic one, so it is
		// pinned in both positions.
		"txt_4kib_no_label": {ID: "g", Format: "txt", Sizes: engine.Uniform(1, 4096), Label: false},

		// The encodings, one case per path rather than one per format: both
		// byte orders, a mark present and a mark absent, in both formats. The
		// default path is pinned by txt_4kib and md_8kib above, and it is the
		// pin that says the setting arrived without moving anybody's hashes.
		"txt_4kib_utf8_bom": {ID: "g", Format: "txt", Sizes: engine.Uniform(1, 4096), Label: true,
			Properties: map[string]string{"encoding": "utf-8", "bom": "true"}},
		"txt_4kib_utf16le_bom": {ID: "g", Format: "txt", Sizes: engine.Uniform(1, 4096), Label: true,
			Properties: map[string]string{"encoding": "utf-16le", "bom": "true"}},
		"txt_4kib_utf16be": {ID: "g", Format: "txt", Sizes: engine.Uniform(1, 4096), Label: true,
			Properties: map[string]string{"encoding": "utf-16be"}},
		"md_8kib_utf16le_bom": {ID: "g", Format: "md", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"encoding": "utf-16le", "bom": "true"}},
		"md_8kib_utf16be": {ID: "g", Format: "md", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"encoding": "utf-16be"}},

		// An archive holding real files of another format. This is the path
		// "contains" rewrites, and the one case where a refactor could change
		// the bytes of every archive anybody has generated.
		"zip_with_three_pdfs": {ID: "g", Format: "zip", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"entries": "3", "entry_format": "pdf", "entry_size": "8kb"}},

		// Padding above the archive comment limit moves into a stored entry.
		// That is the second stage of a padding channel with a ceiling, and it
		// has its own arithmetic to get wrong.
		"zip_past_the_comment_limit": {ID: "g", Format: "zip", Sizes: engine.Uniform(1, 262144), Label: true},

		// TAR.GZ, pinned from three sides for the same reasons as ZIP. Its size
		// does not come from measuring the structure the way ZIP's does - it
		// comes from arithmetic over the stored block framing of gzip - so a
		// drift here can be a wrong size rather than only different bytes.
		"targz_16kib": {ID: "g", Format: "targz", Sizes: engine.Uniform(1, 16384), Label: true},
		"targz_with_three_pdfs": {ID: "g", Format: "targz", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"entries": "3", "entry_format": "pdf", "entry_size": "8kb"}},

		// Above the comment limit the padding moves into a tar entry, and a tar
		// entry is aligned to 512 bytes. This is the case where the two stages
		// have to agree to the byte.
		"targz_past_the_comment_limit": {ID: "g", Format: "targz", Sizes: engine.Uniform(1, 262144), Label: true},
	}
	for _, more := range []map[string]engine.Target{mapGoldenCases(), mailGoldenCases(), bodyGoldenCases(), pageGoldenCases(), rtfGoldenCases(), cutLabelGoldenCases(), telemetryGoldenCases(), placeholderGoldenCases(), pdfGoldenCases(), entryGoldenCases()} {
		for name, target := range more {
			cases[name] = target
		}
	}
	return cases
}

// placeholderGoldenCases are the golden cases of the placeholder, a table of
// its own for the reason mailGoldenCases gives.
//
// The placeholder of 2026-11-14 (docs/PLACEHOLDER-2026-11-14.md), in
// the three formats that draw one: every setting at once and padded,
// and the smallest file with the defaults. The test pattern of the same
// three is pinned in goldenCases and did not move, which is the promise that
// content: test costs them nothing. smallest is pinned on the test
// pattern too, because the walk to it is new and the pattern is not.
func placeholderGoldenCases() map[string]engine.Target {
	return map[string]engine.Target{
		"png_placeholder_64kib": {ID: "g", Format: "png", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: placeholderEverySetting()},
		"png_placeholder_smallest": {ID: "g", Format: "png", Sizes: engine.Uniform(1, 0), Smallest: true, Label: true,
			Properties: map[string]string{"content": "placeholder", "width": "200", "height": "100"}},
		"png_smallest_test_pattern": {ID: "g", Format: "png", Sizes: engine.Uniform(1, 0), Smallest: true, Label: true,
			Properties: map[string]string{"width": "64", "height": "48"}},
		"jpg_placeholder_32kib": {ID: "g", Format: "jpg", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: placeholderEverySetting()},
		"svg_placeholder_32kib": {ID: "g", Format: "svg", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: placeholderEverySetting()},
		"svg_placeholder_smallest": {ID: "g", Format: "svg", Sizes: engine.Uniform(1, 0), Smallest: true, Label: true,
			Properties: map[string]string{"content": "placeholder"}},
	}
}

// entryGoldenCases is the text files made of whole entries, each at its
// defaults and with every setting that changes the shape of an entry moved at
// once.
func entryGoldenCases() map[string]engine.Target {
	return map[string]engine.Target{
		"env_8kib": {ID: "g", Format: "env", Sizes: engine.Uniform(1, 8192), Label: true},
		"env_8kib_settings": {ID: "g", Format: "env", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"quote_style": "single", "export": "true", "letters": "international", "line_ending": "crlf", "bom": "true", "pitfall": "variable"}},
		"ini_8kib": {ID: "g", Format: "ini", Sizes: engine.Uniform(1, 8192), Label: true},
		"ini_8kib_settings": {ID: "g", Format: "ini", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"assignment": "colon", "comments": "hash", "letters": "international", "line_ending": "crlf", "encoding": "utf-16le", "bom": "true", "pitfall": "percent-sign"}},
		"srt_8kib": {ID: "g", Format: "srt", Sizes: engine.Uniform(1, 8192), Label: true},
		"srt_8kib_settings": {ID: "g", Format: "srt", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"cue_lines": "3", "tags": "basic", "letters": "international", "line_ending": "lf", "encoding": "utf-16be", "bom": "true", "pitfall": "overlap"}},
		"ics_8kib": {ID: "g", Format: "ics", Sizes: engine.Uniform(1, 8192), Label: true},
		"ics_8kib_settings": {ID: "g", Format: "ics", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"times": "zone", "recurrence": "weekly", "attendees": "3", "alarm": "true", "letters": "international", "line_ending": "lf", "pitfall": "long-line"}},
		"vcf_8kib": {ID: "g", Format: "vcf", Sizes: engine.Uniform(1, 8192), Label: true},
		"vcf_8kib_settings": {ID: "g", Format: "vcf", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"version": "2.1", "phones": "3", "photo": "true", "letters": "international", "line_ending": "lf", "pitfall": "mixed-versions"}},
		"fastq_8kib": {ID: "g", Format: "fastq", Sizes: engine.Uniform(1, 8192), Label: true},
		"fastq_8kib_settings": {ID: "g", Format: "fastq", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"read_length": "75", "layout": "interleaved", "quality_scores": "phred64", "read_names": "nanopore", "trimmed": "true", "unknown_bases": "5", "line_ending": "crlf", "pitfall": "many-lines"}},
		"mt940_8kib": {ID: "g", Format: "mt940", Sizes: engine.Uniform(1, 8192), Label: true},
		"mt940_8kib_settings": {ID: "g", Format: "mt940", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"details": "code-words", "envelope": "swift", "currency": "kwd", "statement_entries": "7", "line_ending": "lf", "code_page": "windows-1250", "pitfall": "split-statement"}},
		"elixir0_8kib": {ID: "g", Format: "elixir0", Sizes: engine.Uniform(1, 8192), Label: true},
		"elixir0_8kib_settings": {ID: "g", Format: "elixir0", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"orders": "mixed", "payment_date": "2028-02-29", "line_ending": "lf", "code_page": "cp852", "pitfall": "quote-in-name"}},
		"nacha_8kib": {ID: "g", Format: "nacha", Sizes: engine.Uniform(1, 8192), Label: true},
		"nacha_8kib_settings": {ID: "g", Format: "nacha", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"sec_code": "web", "direction": "mixed", "addenda": "true", "batch_entries": "6", "payment_date": "2028-02-29", "line_ending": "lf", "pitfall": "trimmed-record"}},
		"parquet_8kib": {ID: "g", Format: "parquet", Sizes: engine.Uniform(1, 8192), Label: true},
		"parquet_8kib_settings": {ID: "g", Format: "parquet", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"compression": "zstd", "group_rows": "9", "nulls": "all", "timestamp_type": "int96", "dictionary": "false", "letters": "international", "pitfall": "letter-case"}},
		"ps1_8kib": {ID: "g", Format: "ps1", Sizes: engine.Uniform(1, 8192), Label: true},
		"ps1_8kib_settings": {ID: "g", Format: "ps1", Sizes: engine.Uniform(1, 8192), Label: false,
			Properties: map[string]string{"interaction": "choice", "exit_code": "7", "run_seconds": "2", "streams": "all", "requires": "powershell-7", "letters": "international", "line_ending": "lf", "encoding": "utf-16le", "bom": "true", "pitfall": "broken-signature"}},
		"dicom_16kib":     {ID: "g", Format: "dicom", Sizes: engine.Uniform(1, 16384), Label: true},
		"dicom_odd_size":  {ID: "g", Format: "dicom", Sizes: engine.Uniform(1, 16385), Label: false, Properties: map[string]string{"modality": "mr", "transfer_syntax": "explicit-big", "study": "knee 1"}},
		"dicom_rle_film":  {ID: "g", Format: "dicom", Sizes: engine.Uniform(1, 65536), Label: true, Properties: map[string]string{"modality": "ultrasound", "transfer_syntax": "rle", "frames": "3", "letters": "international"}},
		"dicom_lossless":  {ID: "g", Format: "dicom", Sizes: engine.Uniform(1, 65536), Label: true, Properties: map[string]string{"modality": "xray", "transfer_syntax": "jpeg-lossless", "patient": "removed", "pitfall": "private-tags"}},
		"dicom_a_picture": {ID: "g", Format: "dicom", Sizes: engine.Uniform(1, 65536), Label: true, Properties: map[string]string{"modality": "secondary-capture", "transfer_syntax": "implicit-little", "width": "201", "height": "77"}},
	}
}

// rtfGoldenCases are the golden cases of the rtf format, a table of their own
// for the reason mailGoldenCases gives. One for each path the bytes take: the
// default, each of the four ways text_encoding writes the letters of the
// paragraphs in other scripts, the catalogue of every part, groups of nesting,
// a document with no label at an odd size, and everything at once
// (docs/RTF-2026-10-15.md).
// pdfGoldenCases pins what a PDF page can carry and show besides text
// (2026-12-14), each feature on its own so a drift names the one that moved,
// and compressed pages (2026-12-15): which variant a page shows and the
// deflate of it, for text and for a table, at two levels. The pictures and
// the compressed pages go through image/jpeg and compress/zlib, so a newer Go
// can move them the way it moves png and jpg (O169).
func pdfGoldenCases() map[string]engine.Target {
	pdf := func(bytes int64, props map[string]string) engine.Target {
		return engine.Target{ID: "g", Format: "pdf", Sizes: engine.Uniform(1, bytes), Label: true, Properties: props}
	}
	return map[string]engine.Target{
		"pdf_form_links_bookmarks": pdf(16384, map[string]string{"form_fields": "all", "links": "both", "bookmarks": "pages", "pages": "2"}),
		"pdf_table":                pdf(16384, map[string]string{"content": "table"}),
		"pdf_print_test":           pdf(16384, map[string]string{"content": "print-test"}),
		"pdf_jpg_picture":          pdf(32768, map[string]string{"images": "jpg"}),
		"pdf_png_picture":          pdf(32768, map[string]string{"images": "png"}),
		"pdf_attached_csv":         pdf(16384, map[string]string{"attachments": "1", "attachment_format": "csv", "attachment_size": "2kb"}),
		"pdf_compressed_text":      pdf(16384, map[string]string{"compression": "default", "pages": "3"}),
		"pdf_compressed_table":     pdf(16384, map[string]string{"compression": "best", "content": "table", "pages": "2"}),
		"pdf_scan":                 pdf(512*1024, map[string]string{"content": "scan"}),
		"pdf_scan_compressed":      pdf(65536, map[string]string{"content": "scan", "compression": "default", "pages": "2"}),
		"pdf_rc4_40":               pdf(65536, map[string]string{"encryption": "rc4-40", "password": "secret"}),
		"pdf_aes_256_compressed": pdf(65536, map[string]string{
			"encryption": "aes-256", "password": "secret", "owner_password": "boss", "permissions": "no-print",
			"compression": "default", "pages": "2", "attachments": "1", "attachment_format": "txt", "attachment_size": "1KB",
		}),
	}
}

func rtfGoldenCases() map[string]engine.Target {
	intl := func(encoding string) map[string]string {
		return map[string]string{"characters": "international", "text_encoding": encoding}
	}
	return map[string]engine.Target{
		"rtf_8kib":          {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 8192), Label: true},
		"rtf_8kib_unicode":  {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 8192), Label: true, Properties: intl("unicode")},
		"rtf_8kib_both":     {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 8192), Label: true, Properties: intl("both")},
		"rtf_8kib_codepage": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 8192), Label: true, Properties: intl("codepage")},
		"rtf_8kib_literal":  {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 8192), Label: true, Properties: intl("literal")},
		"rtf_16kib_every": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 16384), Label: true,
			Properties: map[string]string{"elements": "every"}},
		"rtf_8kib_nested": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"nesting": "100"}},
		"rtf_odd_clean": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 8193)},
		"rtf_32kib_everything": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"characters": "international", "text_encoding": "both", "elements": "every", "nesting": "50"}},
		// The pictures in hex and binary, the links, and all of it at once with
		// the settings of the first piece (docs/RTF-2-2026-10-15.md).
		"rtf_16kib_pictures": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 16384), Label: true,
			Properties: map[string]string{"inline": "2", "inline_size": "2kb"}},
		"rtf_16kib_binary_jpg": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 16384), Label: true,
			Properties: map[string]string{"inline": "1", "inline_format": "jpg", "inline_size": "2kb", "picture_data": "binary"}},
		"rtf_16kib_links": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 16384), Label: true,
			Properties: map[string]string{"links": "40"}},
		"rtf_64kib_all": {ID: "g", Format: "rtf", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"links": "18", "inline": "2", "inline_size": "4kb", "picture_data": "binary",
				"characters": "international", "elements": "every", "nesting": "50"}},
	}
}

// telemetryGoldenCases are the golden cases of the otlp format, a table of
// their own for the reason mailGoldenCases gives.
func telemetryGoldenCases() map[string]engine.Target {
	sized := func(size int64, props map[string]string) engine.Target {
		return engine.Target{ID: "g", Format: "otlp", Sizes: engine.Uniform(1, size), Label: true, Properties: props}
	}
	one := func(props map[string]string) engine.Target { return sized(8192, props) }
	metrics := func(props map[string]string) map[string]string {
		props["signal"] = "metrics"
		return props
	}
	return map[string]engine.Target{
		// One case for each path the bytes take rather than one for each
		// setting. Spans in the three layouts, where what opens and ends a
		// batch is written by different code each time. Batches of three, so
		// a line ends and the next one opens inside the file. Traces of one
		// span, which never write a parent, and traces seven deep on a faster
		// clock from another year with every request failing, which write the
		// error attribute and the status code. The label never reaches the
		// content, so it is pinned in one position.
		"otlp_8kib":               one(nil),
		"otlp_8kib_minified":      one(map[string]string{"formatting": "minified"}),
		"otlp_8kib_indented":      one(map[string]string{"formatting": "indented"}),
		"otlp_8kib_batches":       one(map[string]string{"batch": "3"}),
		"otlp_8kib_single_spans":  one(map[string]string{"depth": "1"}),
		"otlp_8kib_deep_failures": one(map[string]string{"depth": "7", "status_mix": "server-errors", "rate": "1000", "start": "2030-01-01T00:00:00Z"}),

		// Log records the same way: the default, batches of two on the
		// fastest clock, and indented with no trace named and a mix that draws
		// the longest severity number.
		"otlp_8kib_logs":                   one(map[string]string{"signal": "logs"}),
		"otlp_8kib_logs_batches":           one(map[string]string{"signal": "logs", "batch": "2", "rate": "1000000"}),
		"otlp_8kib_logs_indented_no_trace": one(map[string]string{"signal": "logs", "formatting": "indented", "trace_context": "false", "level_mix": "errors"}),

		// Metrics: every kind in one collection cut short, so every name and
		// every closing is written once. Gauges and sums over many lines on
		// two clocks and both temporalities, where a line ends a collection.
		// Request durations with exemplars counted by the collection, the one
		// case of an exemplar and of a bucket kept by its last measurement.
		// Exponential buckets over lines, where the first bucket written
		// moves. The summary indented, where its quantiles nest deepest.
		"otlp_8kib_metrics":                      one(metrics(map[string]string{})),
		"otlp_8kib_metrics_gauge":                one(metrics(map[string]string{"metric_kind": "gauge", "interval": "1"})),
		"otlp_8kib_metrics_sum_delta":            one(metrics(map[string]string{"metric_kind": "sum", "temporality": "delta", "interval": "86400"})),
		"otlp_40kib_metrics_histogram_exemplars": sized(40960, metrics(map[string]string{"metric_kind": "histogram", "temporality": "delta", "exemplars": "true"})),
		"otlp_8kib_metrics_exponential":          one(metrics(map[string]string{"metric_kind": "exponential-histogram", "start": "2002-01-01T00:00:00Z"})),
		"otlp_20kib_metrics_summary_indented":    sized(20480, metrics(map[string]string{"metric_kind": "summary", "formatting": "indented"})),

		// The pitfalls, every one in at least one case and as many as fit
		// together in each: what each spells and dates differently is a path
		// of its own through the bytes.
		"otlp_8kib_pitfalls_spans": one(map[string]string{"batch": "3", "id_encoding": "base64", "enum_encoding": "name", "key_case": "snake",
			"large_numbers": "number", "bom": "true", "time_order": "out-of-order", "end_before_start": "true", "empty_envelope": "true"}),
		"otlp_8kib_pitfalls_logs": one(map[string]string{"signal": "logs", "batch": "2", "id_encoding": "upper-hex", "body": "any-value",
			"large_numbers": "number", "time_order": "out-of-order"}),
		"otlp_40kib_pitfalls_metrics": sized(40960, metrics(map[string]string{"exemplars": "true", "id_encoding": "upper-hex", "enum_encoding": "name",
			"non_finite": "true", "key_case": "snake"})),
	}
}

// mapGoldenCases are the golden cases of the geojson format, a table of their
// own for the reason mailGoldenCases gives.
func mapGoldenCases() map[string]engine.Target {
	return map[string]engine.Target{
		// GeoJSON, one case for each path the bytes take rather than one for
		// each setting: the three layouts, whole degrees (no decimal point at
		// all), every pitfall at once with fifteen places - the wrap across the
		// antimeridian, the reversed outline and the height whose span passes
		// an int64 - and a note capped at a mebibyte with spaces after it. The
		// label never reaches the content, so it is pinned in one position.
		"geojson_8kib":               {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true},
		"geojson_8kib_minified":      {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true, Properties: map[string]string{"formatting": "minified"}},
		"geojson_8kib_indented":      {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true, Properties: map[string]string{"formatting": "indented"}},
		"geojson_8kib_whole_degrees": {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true, Properties: map[string]string{"precision": "0"}},
		"geojson_8kib_every_pitfall": {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"antimeridian": "true", "winding": "reversed", "altitude": "true", "precision": "15"}},
		"geojson_capped_note": {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 3900000), Label: true,
			Properties: map[string]string{"geometry": "polygon", "vertices": "100000"}},

		// The second set of settings, one case for each new path: outlines
		// with holes, a box on every feature and on the collection across the
		// antimeridian with a height and indented, features with no place and
		// ids of both types, and a collection box that goes all the way round -
		// each read by the structural checker when its value was recorded, the
		// last two reporting a crossing box and a box round the globe.
		"geojson_8kib_holes": {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"holes": "2"}},
		"geojson_8kib_boxes_across": {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"bbox": "true", "antimeridian": "true", "altitude": "true", "formatting": "indented"}},
		"geojson_8kib_unlocated_mixed_ids": {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"unlocated": "some", "ids": "mixed"}},
		"geojson_box_round_the_globe": {ID: "g", Format: "geojson", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"bbox": "true", "antimeridian": "true", "precision": "0", "vertices": "300",
				"geometry": "linestring", "formatting": "minified", "ids": "string"}},
	}
}

// pageGoldenCases are the golden cases of the html settings that came on
// 2026-10-14, a table of their own for the reason mailGoldenCases gives.
func pageGoldenCases() map[string]engine.Target {
	return map[string]engine.Target{
		// One case for each path the bytes take: levels of nesting with the
		// paragraphs in other scripts, the catalogue of every element alone, a
		// fragment with a mark and levels at an odd size - where nothing closes
		// the body after the levels - and everything at once past the depth
		// Chromium flattens. Each read by the structural checker, told every
		// setting, when its value was recorded.
		"html_8kib_nested_international": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"nesting": "3", "characters": "international"}},
		"html_16kib_every": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 16384), Label: true,
			Properties: map[string]string{"elements": "every"}},
		"html_odd_fragment_bom_nested": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 8193), Label: true,
			Properties: map[string]string{"structure": "fragment", "bom": "true", "nesting": "2"}},
		"html_64kib_everything": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"nesting": "600", "characters": "international", "elements": "every", "bom": "true"}},
		// The two pages no label fills the title of, which carry the
		// placeholder: the smallest document, where the label has no room, and
		// a page under --clean. No case held either until 2026-10-15, when the
		// placeholder went from empty to Page and moved bytes nothing pinned
		// (O277, docs/HTML-6-2026-10-15.md).
		"html_smallest_page": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 122), Label: true},
		"html_4kib_clean":    {ID: "g", Format: "html", Sizes: engine.Uniform(1, 4096), Label: false},
		// Pictures inside the page: the default format, and an odd size in a
		// fragment inside levels, with a format whose own bytes are text. Each
		// picture is the file its format writes alone, so these also pin the
		// seeds the pictures are given (RC4).
		"html_32kib_pictures": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 32768), Label: true,
			Properties: map[string]string{"inline": "3", "inline_size": "2kb"}},
		"html_odd_fragment_pictures_svg": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 16385), Label: true,
			Properties: map[string]string{"structure": "fragment", "nesting": "2", "inline": "2", "inline_format": "svg", "inline_size": "1kb"}},
		// A page on one line and a page with styles: the sheet beside the
		// catalogue's own on one line, the short attributes, and the
		// attributes on everything a fragment writes - the label, the
		// paragraphs in other scripts, a picture's paragraph and the blocks.
		"html_16kib_minified_every_embedded": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 16384), Label: true,
			Properties: map[string]string{"formatting": "minified", "elements": "every", "styles": "embedded"}},
		"html_8kib_minified_inline": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"formatting": "minified", "styles": "inline"}},
		// Levels of nesting on one line, in a page and in a fragment: what
		// closes the levels and the document is the end of the file, and these
		// hold it to the bytes it had while it sat in the last block. Measured
		// with the binary of main before that moved (docs/HTML-5-2026-10-14.md).
		"html_odd_minified_nested_embedded_international": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 8193), Label: true,
			Properties: map[string]string{"formatting": "minified", "nesting": "40", "styles": "embedded", "characters": "international"}},
		"html_8kib_fragment_minified_nested": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"structure": "fragment", "formatting": "minified", "nesting": "3"}},
		"html_odd_fragment_inline_international_pictures": {ID: "g", Format: "html", Sizes: engine.Uniform(1, 8193), Label: true,
			Properties: map[string]string{"structure": "fragment", "styles": "inline", "characters": "international",
				"nesting": "2", "inline": "1", "inline_size": "1kb"}},
	}
}

// mailGoldenCases are the golden cases of the eml format, a table of their own
// so goldenCases stays a length a person can read.
func mailGoldenCases() map[string]engine.Target {
	return map[string]engine.Target{
		// One case for each path the bytes take: the plain default, HTML in
		// quoted-printable, alternative at a size that leaves an odd byte (the
		// space the HTML takes for what the two parts cannot split) with raw UTF-8 headers and
		// LF, and attached files under every style of name - encoded words, the
		// RFC 2231 form continued over lines, and the name in Content-Type only.
		"eml_8kib":                         {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8192), Label: true},
		"eml_8kib_html_quoted":             {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8192), Label: true, Properties: map[string]string{"body": "html", "text_encoding": "quoted-printable"}},
		"eml_8kib_alternative_odd_utf8_lf": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8192), Label: true, Properties: map[string]string{"body": "alternative", "text_encoding": "8bit", "headers": "utf8", "line_endings": "lf"}},
		"eml_64kib_attached_both": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"attachments": "2", "attachment_format": "txt", "attachment_size": "8kb", "headers": "encoded", "filename_style": "both"}},
		"eml_64kib_attached_rfc2047": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"attachments": "1", "attachment_format": "pdf", "attachment_size": "8kb", "headers": "encoded", "filename_style": "rfc2047"}},
		"eml_64kib_attached_content_type": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"attachments": "3", "attachment_format": "png", "attachment_size": "4kb", "filename_style": "content-type"}},

		// The second set (docs/EML-2-2026-10-13.md), one case for each new
		// path: a text in base64 at an odd size, which takes the long
		// Message-ID, and in alternative with lf and Windows-1250, a single
		// byte character set in quoted-printable, fifty recipients with the
		// first named in encoded words, pictures shown by alternative with no
		// names and beside a plain text with lf, three messages deep, and two
		// messages attached as they are - each read by the structural checker
		// in the state its name gives when its value was recorded.
		"eml_odd_base64_long_id": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8193), Label: true,
			Properties: map[string]string{"text_encoding": "base64"}},
		"eml_8kib_base64_lf_alternative_1250": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"text_encoding": "base64", "line_endings": "lf", "body": "alternative", "charset": "windows-1250"}},
		"eml_8kib_latin2_quoted": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"text_encoding": "quoted-printable", "charset": "iso-8859-2"}},
		"eml_8kib_recipients_encoded": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"recipients": "50", "headers": "encoded"}},
		"eml_64kib_pictures_alternative_no_names": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"inline": "2", "inline_size": "4kb", "body": "alternative", "filename_style": "none",
				"attachments": "1", "attachment_format": "pdf", "attachment_size": "8kb"}},
		"eml_64kib_pictures_beside_plain_lf": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"inline": "2", "inline_format": "gif", "inline_size": "2kb", "line_endings": "lf"}},
		"eml_64kib_forwarded_three_deep": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"message_depth": "3"}},
		"eml_64kib_attached_messages_lf": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"attachments": "2", "attachment_format": "eml", "attachment_size": "2kb", "line_endings": "lf"}},
		"eml_8kib_newsletter_alternative_quoted": {ID: "m", Format: "eml", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"layout": "newsletter", "body": "alternative", "text_encoding": "quoted-printable"}},
	}
}

// bodyGoldenCases are the golden cases of the two request bodies, one for each
// path their bytes take (docs/API-TESTING-2026-12-16.md section 11.16).
func bodyGoldenCases() map[string]engine.Target {
	return map[string]engine.Target{
		// A form body: the default, three pictures with raw names, LF and the
		// type of what each file is, a name in filename* alone with no type
		// line and a PHP field, an ASCII name beside filename* under a name
		// with a letter outside ASCII and a quote, and the form with no file
		// chosen at the one size it has.
		"multipart_8kib": {ID: "b", Format: "multipart", Sizes: engine.Uniform(1, 8192), Label: true},
		"multipart_64kib_three_png_raw_lf_content": {ID: "b", Format: "multipart", Sizes: engine.Uniform(1, 65536), Label: true,
			Properties: map[string]string{"files": "3", "file_format": "png", "file_size": "4kb", "filename_style": "raw",
				"line_endings": "lf", "part_type": "content"}},
		"multipart_8kib_rfc5987_untyped": {ID: "b", Format: "multipart", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"filename_style": "rfc5987", "part_type": "none", "field": "upload[]"}},
		"multipart_8kib_both_octet_sent_as": {ID: "b", Format: "multipart", Sizes: engine.Uniform(1, 8192), Label: true,
			SendAs: "zdj\u0119cie \"1\".jpg", Properties: map[string]string{"filename_style": "both", "part_type": "octet-stream"}},
		"multipart_no_file": {ID: "b", Format: "multipart", Sizes: engine.Uniform(1, 182), Label: true,
			Properties: map[string]string{"files": "0"}},

		// A JSON body: the default, base64url with a picture, a data URL
		// with no name key, MIME lines at an odd size with no type key under
		// a key of its own, and a name sent as with a quote and a backslash.
		"json_base64_8kib": {ID: "j", Format: "json-base64", Sizes: engine.Uniform(1, 8192), Label: true},
		"json_base64_8kib_url_png": {ID: "j", Format: "json-base64", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"file_encoding": "base64url", "file_format": "png"}},
		"json_base64_8kib_data_url_unnamed": {ID: "j", Format: "json-base64", Sizes: engine.Uniform(1, 8192), Label: true,
			Properties: map[string]string{"file_encoding": "data-uri", "name_field": "none", "file_format": "pdf"}},
		"json_base64_odd_mime_untyped": {ID: "j", Format: "json-base64", Sizes: engine.Uniform(1, 8193), Label: true,
			Properties: map[string]string{"file_encoding": "mime", "type_field": "none", "field": "document"}},
		"json_base64_8kib_sent_as": {ID: "j", Format: "json-base64", Sizes: engine.Uniform(1, 8192), Label: true,
			SendAs: "a\"b\\c.jpg", Properties: map[string]string{"file_format": "jpg"}},
	}
}

// TestEveryFormatHasAGoldenValue asks whether the pinning below covers what
// this build actually registers.
//
// The check inside that test compares two counts - how many cases this file
// lists against how many the golden file records - and catches one of the pair
// being changed alone. It says nothing about whether a format appears at all,
// because the cases are a hand written map and nothing walks the registry.
//
// So a format could be added, pass every guard in this package, and ship with
// its bytes pinned nowhere at all. D11 says those bytes do not move inside a
// major version, and for that format the promise would quietly be empty.
//
// Found on 2026-08-04 while adding the thirteenth format: its three cases went
// in because the pattern says to add them, not because anything asked. That is
// the same shape this project keeps finding - a guard that checks the rule was
// followed where it was followed, and is silent where it was not.
func TestEveryFormatHasAGoldenValue(t *testing.T) {
	descriptors := format.All()
	if len(descriptors) == 0 {
		t.Fatal("no format is registered - this guard would pass without checking anything")
	}

	covered := map[string]bool{}
	for _, target := range goldenCases() {
		covered[target.Format] = true
	}

	for _, d := range descriptors {
		if !covered[d.ID] {
			t.Errorf("%s is registered and no golden case produces one, so its bytes are pinned "+
				"nowhere and D11 does not reach it. Add a case to goldenCases and record what it measures",
				d.ID)
		}
	}

	// The other direction, so a case naming a format this build does not have
	// is a mistake rather than a line nobody reads.
	for id := range covered {
		if _, err := format.Get(id); err != nil {
			t.Errorf("a golden case names the format %q and nothing registers it", id)
		}
	}
}

func TestOurOwnGeneratorsHaveNotDrifted(t *testing.T) {
	want := loadGeneratorGolden(t)
	cases := goldenCases()

	// A case added without a golden value, or a value left behind after a case
	// was dropped, both mean the pair stopped describing each other.
	if len(want.Files) != len(cases) {
		t.Fatalf("the golden file describes %d cases and the test produces %d - one of them was changed alone",
			len(want.Files), len(cases))
	}

	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		target := cases[name]
		bytesOut := generateOne(t, target)

		expected, ok := want.Files[name]
		if !ok {
			t.Errorf("case %q has no golden value", name)
			continue
		}
		sum := sha256.Sum256(bytesOut)
		actual := hex.EncodeToString(sum[:])
		if actual != expected.SHA256 || len(bytesOut) != expected.Bytes {
			t.Errorf("%s drifted\n  want %d bytes, sha256 %s\n  got  %d bytes, sha256 %s\n"+
				"  this is a breaking change - bump the major version, write the changelog entry,\n"+
				"  and do not edit the golden file to make this green",
				name, expected.Bytes, expected.SHA256, len(bytesOut), actual)
		}
	}
}

// generateOne runs the real path - plan then write - and returns the bytes that
// landed on the disk.
//
// Going through the engine rather than calling a generator directly is the
// point. The label, the padding and the naming are all part of what somebody's
// hash covers, and a shortcut past them would pin something no user receives.
func generateOne(t *testing.T, target engine.Target) []byte {
	t.Helper()
	dir := t.TempDir()

	opt := engine.Options{OutDir: dir, Seed: goldenSeed, Command: "test"}
	planned, err := engine.Plan([]engine.Target{target}, opt)
	if err != nil {
		t.Fatalf("planning %s: %v", target.Format, err)
	}
	if _, err := engine.Run(context.Background(), planned, opt); err != nil {
		t.Fatalf("running %s: %v", target.Format, err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading the output directory: %v", err)
	}
	var produced []string
	for _, e := range entries {
		// The run's manifest reservation stays behind, because this run is
		// never saved - see manifest.Reservation.
		if !e.IsDir() && e.Name() != "manifest.json" && !core.IsWritingName(e.Name()) {
			produced = append(produced, e.Name())
		}
	}
	if len(produced) != 1 {
		t.Fatalf("expected exactly one file for %s, got %d - the case is not pinning what it claims to",
			target.Format, len(produced))
	}
	b, err := os.ReadFile(filepath.Join(dir, produced[0]))
	if err != nil {
		t.Fatalf("reading %s: %v", produced[0], err)
	}
	return b
}

type generatorGolden struct {
	Note       string                 `json:"note"`
	MeasuredOn string                 `json:"measured_on"`
	Seed       int64                  `json:"seed"`
	Files      map[string]goldenEntry `json:"files"`
}

func loadGeneratorGolden(t *testing.T) generatorGolden {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(generatorGoldenFile))
	if err != nil {
		t.Fatalf("reading %s: %v\nthe golden values are part of the repository - see .gitignore", generatorGoldenFile, err)
	}
	var g generatorGolden
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatalf("parsing %s: %v", generatorGoldenFile, err)
	}
	if len(g.Files) == 0 {
		t.Fatalf("%s describes no files - this guard would pass without checking anything", generatorGoldenFile)
	}
	if g.Seed != goldenSeed {
		t.Fatalf("the golden file was measured with seed %d and the test uses %d - every value below would be wrong",
			g.Seed, goldenSeed)
	}
	return g
}
