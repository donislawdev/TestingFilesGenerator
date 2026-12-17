package text

import (
	"strings"
)

// What a setting takes, in the window's language - format.Property.Allowed put
// together from these rather than read whole, because that sentence is English
// and the command line prints it (D9). The values in it - true, 2mb, the
// default, the numbers - are what a recipe writes, and stay as they are. The
// ones a person types stand between backticks, as in Property.Allowed: the
// examples here, the choices and the default in what the caller hands in.
//
// A guard puts every declared setting through both and asks for the same
// English to the letter, so the window and tfg formats cannot come to describe
// one setting in two ways (D1).
func AllowedWholeNumber() string { return say("AllowedWholeNumber", "whole number") }
func AllowedWholeNumberOf(unit string) string {
	return sayf("AllowedWholeNumberOf", "whole number of {{.Unit}}", map[string]any{"Unit": unit})
}
func AllowedRange(least, most int64) string {
	return sayf("AllowedRange", "whole number from {{.Min}} to {{.Max}}",
		map[string]any{"Min": least, "Max": most})
}
func AllowedRangeOf(unit string, least, most int64) string {
	return sayf("AllowedRangeOf", "whole number of {{.Unit}} from {{.Min}} to {{.Max}}",
		map[string]any{"Unit": unit, "Min": least, "Max": most})
}
func AllowedOneOf(values []string) string {
	return sayf("AllowedOneOf", "one of: {{.Values}}", map[string]any{"Values": strings.Join(values, ", ")})
}
func AllowedTrueOrFalse() string { return say("AllowedTrueOrFalse", "`true` or `false`") }

// SwitchState is the state of a switch in words, for the places the window
// says it rather than draws it: the line a folded section shows, and the
// state a switch starts in. A recipe writes true and false, and a switch on
// the screen is neither.
func SwitchState(on bool) string {
	if on {
		return say("SwitchOn", "on")
	}
	return say("SwitchOff", "off")
}
func AllowedSize() string {
	return say("AllowedSize", "a size such as `2mb`, or a plain byte count")
}
func AllowedDuration() string {
	return say("AllowedDuration", "a length of time such as `10s`, `1m30s` or `500ms`")
}
func AllowedDurationRange(least, most string) string {
	return sayf("AllowedDurationRange", "a length of time from {{.Min}} to {{.Max}}, such as `10s`, `1m30s` or `500ms`",
		map[string]any{"Min": least, "Max": most})
}
func AllowedDefault(value string) string {
	return sayf("AllowedDefault", "default {{.Default}}", map[string]any{"Default": value})
}
func AllowedWithDefault(what, value string) string {
	return sayf("AllowedWithDefault", "{{.What}}, default {{.Default}}",
		map[string]any{"What": what, "Default": value})
}

// AllowedDefaultBy and AllowedWithDefaultBy are format.DefaultBy.Describe in
// the window's language: the default of a setting a choice above it decides.
// Setting is the key of the choice as a recipe writes it and Each the
// defaults, one AllowedDefaultFor or AllowedNoLimitFor each, joined by commas.
func AllowedDefaultBy(setting, each string) string {
	return sayf("AllowedDefaultBy", "default by {{.Setting}}: {{.Each}}",
		map[string]any{"Setting": setting, "Each": each})
}
func AllowedWithDefaultBy(what, setting, each string) string {
	return sayf("AllowedWithDefaultBy", "{{.What}}, default by {{.Setting}}: {{.Each}}",
		map[string]any{"What": what, "Setting": setting, "Each": each})
}

// AllowedDefaultFor is one default of AllowedDefaultBy - "`1mb` for `nginx`" - and
// AllowedNoLimitFor one where that value of the choice has no such limit.
func AllowedDefaultFor(value, choice string) string {
	return sayf("AllowedDefaultFor", "{{.Default}} for {{.Choice}}", map[string]any{"Default": value, "Choice": choice})
}
func AllowedNoLimitFor(choice string) string {
	return sayf("AllowedNoLimitFor", "no limit for {{.Choice}}", map[string]any{"Choice": choice})
}

// AllowedJointly is format.JointLimit.Describe in the window's language. Of and
// By are the labels of the two settings, as the boxes above the note say them.
func AllowedJointly(of, by string, most int64, unit, why string) string {
	return sayf("AllowedJointly", "{{.Of}} times {{.By}} cannot pass {{.Max}} {{.Unit}}, because {{.Why}}",
		map[string]any{"Of": of, "By": by, "Max": most, "Unit": unit, "Why": why})
}
