package words

import "unicode"

// The screen of presets.
const (
	PlacePresets = "Presets"
	TipPresets   = "Ready-made sets of files, each for one question about your system."
	DoesPresets  = "Goes to Presets."
	PresetsBody  = "Ready-made sets of files"

	FitTitle      = "Set it to your system"
	FitNothing    = "There is nothing to set. The files are the same for every system."
	FindsTitle    = "What it often finds"
	WholeOfPreset = "Seed, list of files"
	OursTitle     = "This set uses example values"
	OursYours     = "If an example is right for your system, choose it or type it in, and this note goes away."
	AboutThisSet  = "About this set"
	QueueThem     = "Queue these files"
	TotalLater    = "the total size is known once they are created"
	Default       = "default"
)

// Capital is a text that begins a line.
func Capital(s string) string { return first(s, unicode.ToUpper) }
