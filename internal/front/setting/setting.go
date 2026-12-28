// Package setting is what a declared setting says about itself on a screen:
// what it takes, what it does while its box is empty, which settings are
// hidden and what would show them, and the repairs a refusal offers.
//
// Every screen asks here, so one setting cannot be described in two wordings.
package setting

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Detail is what a property takes and what it is for, in that order.
// What it takes comes first because that is what somebody looking at an empty
// box needs.
//
// Exported because two screens draw these fields now, and the sentence has to be
// composed one way. A screen assembling it itself would be D1 breaking in the
// place nobody compares: two surfaces describing one format in two wordings.
//
// The owner is whose declaration p is - see DeclaredFields.
func Detail(owner text.Owner, p format.Property) string {
	detail := allowedOnAScreen(p)
	if said := text.SettingDetail(owner, p.Name, p.Detail); said != "" {
		if detail != "" {
			detail += ". "
		}
		detail += said
	}
	return detail
}

// allowedOnAScreen is what a setting takes, for somebody who can see the
// control as well as the sentence.
//
// It is Property.Allowed everywhere except a closed set of values, and there it
// says nothing, because the menu above the sentence IS the list. The format
// setting spelled all twenty out in prose - two lines of a screen that is
// already taller than its window, duplicating the menu directly above them, and
// growing by one more name with every format this project adds (O105).
//
// The command line keeps the list, and that is the point of doing this here
// rather than in Allowed: in a terminal there is no menu to read it off, so the
// sentence is the only place the values exist.
// The default is not said here either, and that is not an omission: the menu's
// first entry says "not stated" and carries the default in its own words, so
// repeating it under the control would be the same duplication one line down.
//
// A switch is the same case: the switch IS its two values, so "true or false"
// says nothing it does not, in the recipe's words rather than the window's.
// What it started on is still said, as on or off, because once it is pressed
// the screen no longer shows it.
func allowedOnAScreen(p format.Property) string {
	switch {
	case p.Kind == format.PropertyChoice:
		return ""
	case p.Kind == format.PropertyBool && p.Default == "":
		return ""
	case p.Kind == format.PropertyBool:
		return text.AllowedDefault(text.SwitchState(p.Default == "true"))
	}
	return Allowed(p)
}

// Allowed is Property.Allowed in the window's language, put together from the
// same parts in the same order. A guard asks the English of the two to agree to
// the letter for every setting declared, so this cannot become a second opinion
// about what a setting takes (D1).
func Allowed(p format.Property) string {
	what := allowedKind(p)
	switch {
	case p.Default != "" && what == "":
		return text.AllowedDefault(core.Literal(p.Default))
	case p.Default != "":
		return text.AllowedWithDefault(what, core.Literal(p.Default))
	case p.DefaultBy.IsZero():
		return what
	}
	by := p.DefaultBy
	each := make([]string, 0, len(by.Defaults))
	for _, v := range by.Values() {
		if def, _ := by.For(v); def != "" {
			each = append(each, text.AllowedDefaultFor(core.Literal(def), core.Literal(v)))
		} else {
			each = append(each, text.AllowedNoLimitFor(core.Literal(v)))
		}
	}
	if what == "" {
		return text.AllowedDefaultBy(core.Literal(by.Setting), strings.Join(each, ", "))
	}
	return text.AllowedWithDefaultBy(what, core.Literal(by.Setting), strings.Join(each, ", "))
}

// allowedKind is the part of Allowed that the kind of the setting decides.
func allowedKind(p format.Property) string {
	switch p.Kind {
	case format.PropertyInt:
		return allowedNumber(p)
	case format.PropertyChoice:
		return text.AllowedOneOf(core.LiteralEach(p.Choices))
	case format.PropertyBool:
		return text.AllowedTrueOrFalse()
	case format.PropertySize:
		return text.AllowedSize()
	case format.PropertyDuration:
		// The bounds are written the way a recipe writes them, 1h or 33ms,
		// in every language, as a size's 2mb is.
		if p.Min == 0 && p.Max == 0 {
			return text.AllowedDuration()
		}
		return text.AllowedDurationRange(core.FormatDuration(p.Min), core.FormatDuration(p.Max))
	default:
		// A text setting describes itself with its shape or not at all - the
		// same default as Property.Allowed, so a kind added tomorrow reads the
		// same on both surfaces until somebody gives it words.
		return text.Shape(p.Shape)
	}
}

// allowedNumber is a whole number, with its range and what it counts when the
// declaration says.
func allowedNumber(p format.Property) string {
	ranged := p.Min != 0 || p.Max != 0
	switch {
	case p.Unit == "" && ranged:
		return text.AllowedRange(p.Min, p.Max)
	case p.Unit == "":
		return text.AllowedWholeNumber()
	case ranged:
		return text.AllowedRangeOf(text.Unit(p.Unit), p.Min, p.Max)
	}
	return text.AllowedWholeNumberOf(text.Unit(p.Unit))
}

// LeftAlone is what happens if this field is not touched. A number or a size
// with no default is worked out from the size the file was asked for.
//
// Free text with no default is not, and until 2026-09-29 its box said it was:
// the password of an archive read "worked out from the size". Nothing is
// worked out there - an empty password is no password - and the same would
// have been said of the author of a PDF. What leaving it empty gives is the
// format's to say, in the sentence beside the box.
//
// Nor is anything worked out for a tool, which makes no file of any size: the
// limit of archive-scan read "worked out from the size" on the day it arrived
// (2026-10-19), and an empty limit is no limit.
//
// Nor for a setting whose default a choice above it decides, the limits of a
// server: those boxes said "worked out from the size" until 2026-12-17 (O383).
// What they say depends on the choice, so the form says it once it has the
// choice's value, and again whenever it changes - see applying.sayDefaults.
func LeftAlone(p format.Property, ofATool bool) string {
	switch {
	case !p.DefaultBy.IsZero():
		return ""
	case p.Default != "" && len(p.Choices) > 0:
		// A value of a list is said the way the list says it.
		return text.PlaceholderLeftEmpty(text.ChoiceName(p.Name, p.Default))
	case p.Default != "":
		return text.PlaceholderLeftEmpty(p.Default)
	case p.Kind == format.PropertyText || ofATool:
		return text.PlaceholderNotSet()
	default:
		return text.PlaceholderWorkedOut()
	}
}

// LeftAloneBy is what the empty box of p says while the choice its default
// follows holds value: "default: 1mb", or "default: no limit" where that value
// has no such limit. Nothing for a value the choice does not offer, which the
// form never holds.
func LeftAloneBy(p format.Property, value string) string {
	def, ok := p.DefaultBy.For(value)
	switch {
	case !ok:
		return ""
	case def == "":
		return text.PlaceholderLeftEmpty(text.PlaceholderNoLimit())
	}
	return text.PlaceholderLeftEmpty(def)
}

// Joint is JointLimit.Describe in the window's language, with the two
// settings called by the labels of their boxes rather than by the keys a
// recipe writes, since the note stands under boxes named Width and Height. A
// guard asks the English of the two to agree to the letter once the keys are
// put back, for every limit declared.
func Joint(owner text.Owner, j format.JointLimit) string {
	return text.AllowedJointly(text.SettingLabel(j.Of), text.SettingLabel(j.By), j.Most(),
		text.Unit(j.Unit), text.JointReason(owner, j.Of, j.By, j.Why))
}
