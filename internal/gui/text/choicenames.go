package text

import "sort"

// EnglishChoice is the English ChoiceName falls back to: the value itself,
// except for the values named lists. Exported for the guard that writes the
// words of the registries out for a translator.
//
// A value is what a recipe, the command line and the manifest write. A list on
// the screen names it in the language of the window (the owner's decision of
// 2026-10-05, docs/OKNO-PO-POLSKU-2026-10-05.md section 0), and English is one
// of those languages: test beside placeholder does not say what a picture
// shows, and a menu of reasons a file is refused should not read size_zero.
func EnglishChoice(of, value string) string {
	if name, ok := named[of][value]; ok {
		return name
	}
	return value
}

// named are the values whose English name is not the value: a word that says
// too little on its own (test, sweep, both), and a value written the way a
// recipe writes a key, with its words joined by _ or -. Read off every list on
// 2026-11-17 (docs/SIZE-FIXES-2026-11-16.md section 6.3).
//
// A word that reads by itself - portrait, semicolon, none - stays as it is, and
// so does a token somebody looks up or types elsewhere: utf-8, a4, sha256, 644,
// quoted-printable.
//
// Keyed by the recipe key of the setting the list belongs to, as ChoiceKey is:
// every format declaring one key shares one name for each of its values.
var named = map[string]map[string]string{
	// The request kits: a token said as what it is, and two tools spelled
	// the way their makers spell them.
	"auth": {
		"bearer": "bearer token",
		"none":   "no token",
	},
	"assignment": {
		"colon":  "colon and a space",
		"equals": "equals sign",
		"spaced": "equals sign with spaces",
	},
	"body": {
		"alternative": "plain text and HTML",
		"any-value":   "every kind of value",
		"html":        "HTML",
		"plain":       "plain text",
	},
	"comments": {
		"hash": "hash sign",
	},
	"component": {
		"todo": "task",
	},
	"content": {
		"print-test": "print test",
		"sweep":      "rising tone",
		"test":       "test pattern",
		"tone":       "steady tone",
	},
	"currency": {
		"eur": "EUR",
		"jpy": "JPY",
		"kwd": "KWD",
		"pln": "PLN",
		"usd": "USD",
	},
	// mt940: what marks the parts of field 86, and what stands around a
	// statement.
	"details": {
		"code-words":    "code words",
		"less-than":     "less-than sign",
		"question-mark": "question mark",
		"text":          "plain text",
	},
	"envelope": {
		"control-characters": "control characters",
		"swift":              "SWIFT blocks",
	},
	// json-base64: a data URL is what RFC 2397 and every browser call it.
	"file_encoding": {
		"data-uri": "data URL",
	},
	"entry_format": {
		"apache-combined": "Apache combined",
		"apache-common":   "Apache common",
		"json-lines":      "JSON Lines",
	},
	"expected.reason": {
		"content_malformed":  "malformed content",
		"count_limit":        "file count limit",
		"dimensions_limit":   "dimensions limit",
		"encoding_invalid":   "invalid encoding",
		"extension_rule":     "extension rule",
		"filename_invalid":   "invalid file name",
		"filename_too_long":  "file name too long",
		"filename_traversal": "path outside the folder",
		"malware_signature":  "malware signature",
		"mime_mismatch":      "type does not match the content",
		"nesting_depth":      "nesting depth",
		"size_limit":         "size limit",
		"size_zero":          "empty file",
	},
	"formatting": {
		"record-per-line": "record per line",
	},
	"id_encoding": {
		"upper-hex": "upper-case hex",
	},
	"interaction": {
		"choice":    "an answer, yes or no",
		"enter":     "the Enter key",
		"none":      "nothing",
		"parameter": "a parameter",
		"text":      "a name to be typed",
	},
	"key_case": {
		"camel": "camelCase",
		"snake": "snake_case",
	},
	"layout": {
		"interleaved": "interleaved pairs",
		"single":      "single reads",
	},
	"methods": {
		"get":  "GET only",
		"read": "GET and HEAD",
	},
	"metric_kind": {
		"exponential-histogram": "exponential histogram",
	},
	"modality": {
		"ct":                "CT",
		"mr":                "MR",
		"secondary-capture": "picture of a screen",
		"xray":              "X-ray",
	},
	"orders": {
		"social-insurance": "social insurance (ZUS)",
		"split-payment":    "split payment",
		"transfer":         "ordinary transfer",
	},
	// multipart: where the type on each part's Content-Type line comes from,
	// and the one value that is the type itself, spelled out.
	"part_type": {
		"content":      "from the file format",
		"extension":    "from the file name",
		"octet-stream": "application/octet-stream",
	},
	"patient": {
		"made-up": "made up",
	},
	"permissions": {
		"no-copy":  "no copying",
		"no-edit":  "no editing",
		"no-print": "no printing",
	},
	// What a file holds that readers of its format disagree about or refuse.
	"pitfall": {
		"at-sign-quality":       "quality that starts with @",
		"bare-comma":            "comma not escaped",
		"bidi-comment":          "comment that reads backwards",
		"birth-after-study":     "born after the examination",
		"broken-signature":      "broken signature",
		"colon-line":            "title line that starts with a colon",
		"comma-in-amount":       "comma in an amount",
		"comment-after-value":   "comment after value",
		"continued-value":       "value on two lines",
		"dot-in-amount":         "dot in an amount",
		"dot-in-time":           "dot in the times",
		"duplicate-column":      "two columns with one name",
		"duplicate-key":         "same key twice",
		"duplicate-names":       "two reads with one name",
		"duplicate-section":     "same section twice",
		"empty-cue":             "subtitle without text",
		"empty-line":            "empty line inside a subtitle",
		"empty-read":            "read without bases",
		"end-before-start":      "end before the start",
		"escaped-line-break":    "line break written as \\n",
		"exe-preamble":          "starts like a Windows program",
		"far-date":              "date in the year 9999",
		"impossible-date":       "date that does not exist",
		"invalid-utf8":          "text that is not UTF-8",
		"key-before-section":    "key before section",
		"key-only":              "key without a value",
		"letter-case":           "names that differ only in case",
		"long-dash":             "long dash for a hyphen",
		"long-description":      "description over six lines",
		"long-line":             "line of 300 characters",
		"long-title":            "title too long",
		"lowercase-bases":       "bases in small letters",
		"many-lines":            "bases on two lines",
		"missing-statement":     "statement left out",
		"missing-uid":           "no UID",
		"mixed-versions":        "two versions in one file",
		"no-block-padding":      "no rows of nines at the end",
		"no-dtstamp":            "no DTSTAMP",
		"no-fn":                 "no FN",
		"no-n":                  "no N",
		"no-numbers":            "subtitles without numbers",
		"no-preamble":           "no DICM at the start",
		"no-transactions":       "statement without transactions",
		"no-uid":                "no UID",
		"nul-byte":              "NUL byte in a comment",
		"other-name-after-plus": "another name after the plus",
		"other-uid":             "two different UIDs",
		"overdrawn":             "balance below zero",
		"overlap":               "subtitles that overlap",
		"past-99-hours":         "times past 99 hours",
		"percent-sign":          "percent sign in a value",
		"private-tags":          "name in a private attribute",
		"quality-length":        "quality one character short",
		"quote-in-name":         "quotation mark in a name",
		"repeated-uid":          "two entries with one UID",
		"reversal":              "transaction taken back",
		"short-pixels":          "fewer pixels than stated",
		"spaces-around-equals":  "spaces around equals",
		"split-statement":       "one day in two statements",
		"text-as-bytes":         "text not marked as text",
		"throws":                "error halfway",
		"trimmed-record":        "spaces cut from line ends",
		"two-lines":             "value on two lines",
		"unclosed-brace":        "unclosed brace",
		"unknown-command":       "unknown command",
		"unknown-zone":          "unknown time zone",
		"unquoted-spaces":       "spaces without quotes",
		"variable":              "variable inside a value",
		"wrong-batch-number":    "wrong batch number",
		"wrong-check-digit":     "wrong check digit",
		"wrong-check-digits":    "wrong check digits",
		"wrong-closing-balance": "wrong closing balance",
		"wrong-hash":            "wrong entry hash",
		"wrong-row-count":       "wrong number of rows",
		"wrong-statistics":      "wrong lowest and highest value",
		"wrong-syntax":          "written another way than stated",
		"wrong-total":           "wrong total",
		"year-change":           "entry date in another year",
		"zero-amount":           "amount of zero",
	},
	"quality_scores": {
		"binned":  "four values",
		"full":    "2 to 41",
		"phred64": "Phred+64",
	},
	"read_names": {
		"illumina": "Illumina",
		"nanopore": "Nanopore",
		"sra":      "Sequence Read Archive",
	},
	"requires": {
		"administrator": "administrator rights",
		"newer-version": "PowerShell 99, which does not exist",
		"none":          "nothing",
		"powershell-7":  "PowerShell 7",
	},
	"rotate": {
		"0":   "0 degrees",
		"90":  "90 degrees",
		"180": "180 degrees",
		"270": "270 degrees",
	},
	"sec_code": {
		"ccd": "CCD",
		"ppd": "PPD",
		"web": "WEB",
	},
	"status_mix": {
		"client-errors": "client errors",
		"server-errors": "server errors",
	},
	"streams": {
		"all":    "every stream",
		"output": "output only",
	},
	"target": {
		"bruno":   "Bruno",
		"jmeter":  "JMeter",
		"postman": "Postman",
	},
	"tags": {
		"basic":    "styles and colour",
		"position": "position on the screen",
	},
	"text_encoding": {
		"both":     "unicode and code page",
		"codepage": "code page",
	},
	"times": {
		"date":     "whole days",
		"floating": "no time zone",
		"utc":      "UTC",
		"zone":     "Europe/Warsaw",
	},
	"timestamp_type": {
		"int96":  "INT96",
		"micros": "microseconds",
		"millis": "milliseconds",
		"nanos":  "nanoseconds",
	},
	"time_order": {
		"in-order":     "in order",
		"out-of-order": "out of order",
	},
	"transfer_syntax": {
		"explicit-big":    "explicit, big-endian",
		"explicit-little": "explicit, little-endian",
		"implicit-little": "implicit, little-endian",
		"jpeg-lossless":   "JPEG Lossless",
		"rle":             "RLE",
	},
}

// NamedChoice is one value named by hand, for the guards: Of is the recipe key
// of the setting whose list holds it.
type NamedChoice struct{ Of, Value string }

// NamedChoices are the values EnglishChoice does not say as themselves, sorted,
// for the guard that asks each of them to still be a value something declares
// - a name left behind by a renamed value changes nothing and says nothing.
func NamedChoices() []NamedChoice {
	var out []NamedChoice
	for of, values := range named {
		for value := range values {
			out = append(out, NamedChoice{of, value})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Of != out[j].Of {
			return out[i].Of < out[j].Of
		}
		return out[i].Value < out[j].Value
	})
	return out
}
