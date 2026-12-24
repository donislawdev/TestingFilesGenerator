package text

import (
	"maps"
	"slices"
	"strings"
)

// SettingLabel is what the name above a declared setting reads.
//
// A format declares its settings under the key a recipe writes - width,
// bit_depth, entry_size - and until 2026-08-20 the window put that key on the
// screen as the label. Two naming systems in one visual style: the names this
// window writes are capitalised and spaced, and the ones coming out of the
// registry were not, so half the labels on the screen looked written and half
// looked leaked.
//
// It changes only what is drawn. The key is what a refusal is matched against
// and what goes into a recipe, and neither of those goes through here - see
// SettingKey for where the key stays visible.
//
// Looked up by the key since 2026-09-29, because another language cannot be
// spelled out of an English key. The English is still spelled out of it - the
// registry declares no label - except for the few keys respelled lists.
func SettingLabel(key string) string { return lookup(LabelKey(key), EnglishLabel(key)) }

// EnglishLabel is the English SettingLabel falls back to, spelled out of the
// key - bit_depth reads "Bit depth". Exported for the guard that writes the
// words of the registries out for a translator.
func EnglishLabel(key string) string {
	if label, ok := respelled[key]; ok {
		return label
	}
	if key == "" {
		return key
	}
	spaced := strings.ReplaceAll(key, "_", " ")
	return strings.ToUpper(spaced[:1]) + spaced[1:]
}

// respelled are the keys whose spelling out is a word somebody meeting the
// window for the first time does not know. Inline is what MIME calls a picture
// the text shows (the owner's decision of 2026-10-14,
// docs/EML-2-2026-10-13.md section 8). The key is still one hover away. bom is
// an abbreviation, and spelled out of the key it read "Bom" (O278). id is one
// too, and non_finite read "Non finite", which names the values it writes in
// no words a reader of OTLP knows.
//
// The rest came out of reading every text of the window on 2026-11-17
// (docs/SIZE-FIXES-2026-11-16.md section 6.3): an abbreviation spelled as a
// word (Pdf, Ip, Bbox, Ids), a verb over a box that holds a list or a number
// (Allow, Deny, Rotate, Missing), and a word that means something else on the
// screen - a batch is a batch of files everywhere else in this window, and a
// sample of the text-encoding preset is the size of each file. The limits of
// the server-limits preset spelled out of their keys read "Body-limit" and
// "Max-files", a flag with a capital rather than words.
//
// Keyed by the recipe key rather than declared on a format's setting, because
// a label belongs to the key: every format, preset and tool declaring one key
// shares one Label entry in the catalogue.
var respelled = map[string]string{
	"accept":            "Statuses that accept",
	"addenda":           "Title with each payment",
	"alarm":             "Reminder",
	"allow":             "Allowed types",
	"assignment":        "Between key and value",
	"at_least":          "Smallest size",
	"attendees":         "Invited people",
	"auth":              "Token",
	"batch":             "Records per line",
	"batch_entries":     "Payments per batch",
	"bbox":              "Bounding box",
	"body-limit":        "Request size limit",
	"bom":               "BOM",
	"bulk":              "Mass upload",
	"code_page":         "Character set",
	"component":         "Kind of entry",
	"cue_lines":         "Lines per subtitle",
	"deny":              "Denied extensions",
	"details":           "Layout of the details",
	"dictionary":        "Write repeated values once",
	"direction":         "Direction of payments",
	"directory_entries": "Folder entries",
	"embed":             "Picture inside",
	"entries":           "Files inside",
	"entry_mode":        "File permissions",
	"entry_owner":       "File owner",
	"entry_size":        "Size of files inside",
	"envelope":          "Around each statement",
	"expected":          "Expected checksum",
	"export":            "Start lines with export",
	"far-over":          "Far over the limit",
	"field":             "Form field",
	"file-limit":        "File size limit",
	"group_rows":        "Rows per row group",
	"hidden":            "Hidden files",
	"id_encoding":       "ID encoding",
	"ids":               "Feature IDs",
	"inline":            "Pictures",
	"inline_format":     "Picture format",
	"inline_size":       "Picture size",
	"interaction":       "Waits for",
	"ip_version":        "IP version",
	"kind":              "Kind of files",
	"level_mix":         "Log levels",
	"max-files":         "Files per request",
	"missing":           "Part cut off",
	"modality":          "Kind of examination",
	"non_finite":        "NaN and Infinity",
	"nulls":             "Empty cells",
	"orders":            "Kind of payment",
	"output":            "Folder for the requests",
	"pdf_version":       "PDF version",
	"phones":            "Phone numbers",
	"read_length":       "Bases per read",
	"recurrence":        "Repeats",
	"reject":            "Statuses that refuse",
	"rotate":            "Rotation",
	"run_seconds":       "Running time",
	"sample":            "File size",
	"sec_code":          "Payment class (SEC)",
	"spread":            "Distances from the limit",
	"stack":             "Server",
	"statement_entries": "Transactions per statement",
	"status_mix":        "Response codes",
	"streams":           "Writes to",
	"study":             "Examination",
	"tags":              "Styling",
	"target":            "Send with",
	"times":             "Dates and times",
	"timestamp_type":    "Date and time stored as",
	"trimmed":           "Uneven read lengths",
	"unknown_bases":     "Unknown bases in 100",
	"unlocated":         "Features without a place",
	"unpacked_limit":    "Limit after unpacking",
	"url":               "Address",
}

// RespelledKeys are the keys EnglishLabel does not spell out of themselves,
// for the guard that asks each of them to still be a declared setting - an
// entry for a key nothing declares any more changes nothing and says nothing.
func RespelledKeys() []string {
	return slices.Sorted(maps.Keys(respelled))
}
