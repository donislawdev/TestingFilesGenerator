package core

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// How a number is put in front of a person, for the two surfaces that both have
// to do it.
//
// These sat in the command line's progress bar until the window needed a
// progress bar of its own. Two surfaces cannot import each other, so leaving
// them there meant copying them - and a copy of "how big is that in words"
// drifts quietly: the bar in one surface would start rounding differently from
// the bar in the other, and nobody compares two progress bars.

// HumanBytes counts in 1024s, the same as every size this tool accepts and the
// same as what Explorer and ls show. See docs/RECIPE.md section 9.
func HumanBytes(n int64) string { return HumanBytesIn(n, ".") }

// HumanBytesIn is HumanBytes with the mark a language writes between the whole
// part and the tenths - 10.0 MB in English, 10,0 MB in Polish. The command line
// is English and never asks for another (D9). The window asks its catalogue,
// so one piece of arithmetic serves both and only the mark differs.
func HumanBytesIn(n int64, decimalMark string) string {
	const unit = 1024
	if n < unit {
		// Through ExactBytes rather than its own %d, so the two never spell one
		// number two ways. Below 1024 there is nothing to group, which is
		// exactly why this is easy to get wrong and leave wrong.
		return ExactBytes(n)
	}
	in, exp := float64(n)/unit, 0
	// 1023.95 and more would be written as 1024.0, which is one of the next unit.
	for in >= unit-0.05 && exp < 3 {
		in /= unit
		exp++
	}
	return strings.Replace(fmt.Sprintf("%.1f %cB", in, "KMGT"[exp]), ".", decimalMark, 1)
}

// ExactBytes writes a count out in full, grouped in threes, with its unit.
//
// The exact number is the point of this tool and it can never be replaced by a
// rounded one - but eleven digits in a row is a number nobody reads, and both
// surfaces printed it that way. "2516582400 B" was measured on the window's run
// panel and on four lines of the command line, and the owner's report of it was
// that the bytes are welcome and unreadable, which are both true at once.
//
// Grouped with a space rather than a comma, and that is the one choice here
// worth writing down. A comma is the thousands mark in English and the decimal
// mark for most of Europe, so "2,516" is either two and a half thousand or two
// and a half depending on who is reading - and the people who read this run it
// in every country. A space means the same thing everywhere.
//
// Machine output is untouched on purpose. Nothing in a manifest or under --json
// goes through here, because a number there is a number and not a sentence.
func ExactBytes(n int64) string {
	return Exactly(n) + " B"
}

// Exactly is a whole number with a space every three digits, for a count that
// has to be read precisely rather than approximately.
//
// ExactBytes above it is this with a unit after it. Split out on 2026-09-22,
// when a refusal about a joint limit had to print two counts that the rounded
// form had put on one number: a picture of 20000x2001 comes to 40 020 000
// pixels against a limit of 40 000 000, and the sentence read "they come to 40
// megapixels and the limit is 40" - two identical numbers and a refusal nobody
// could answer. See format.JointLimit and O232.
func Exactly(n int64) string {
	return groupedInThrees(strconv.FormatInt(n, 10))
}

// groupedInThrees puts a space every three digits, counting from the right.
//
// Written out rather than reached for in a library because the one in the
// standard library is about money: golang.org/x/text/message formats to a
// LOCALE, and a locale is exactly what this must not have - the window and the
// command line have to say the same thing on a Polish desktop and an American
// one, and docs/UX.md has the surfaces agreeing as a rule rather than a hope.
func groupedInThrees(digits string) string {
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	if len(digits) <= 3 {
		return sign + digits
	}
	lead := len(digits) % 3
	if lead == 0 {
		lead = 3
	}
	var out strings.Builder
	out.Grow(len(digits) + (len(digits)-1)/3)
	out.WriteString(digits[:lead])
	for i := lead; i < len(digits); i += 3 {
		out.WriteByte(' ')
		out.WriteString(digits[i : i+3])
	}
	return sign + out.String()
}

// Percent divides before multiplying where it has to, so a very large run does
// not wrap on the way to a number between nought and a hundred.
//
// done*100 leaves the range of an int64 above about 92 PB. No disk holds that
// today, and the arithmetic that produces it is free to be right anyway.
func Percent(done, total int64) int {
	switch {
	case total <= 0:
		return 100
	case done >= total:
		return 100
	case done > math.MaxInt64/100:
		return int(done / (total / 100))
	}
	return int(done * 100 / total)
}

// Count puts a number in front of a person with its noun in the right number:
// "1 file", "7 files".
//
// Every message on the command line wrote "%d file(s)" until 2026-08-13. That
// is an English dodge around the plural, and the window had stopped using it a
// day earlier - so the same run was described two ways, and the surface a
// person meets first described it worse.
//
// The caller hands over both words instead of a rule that adds an "s". A rule
// gets "difference" right and "box" wrong, and it would be wrong quietly, in a
// line nobody reads twice.
//
// A sentence built on this must not put a verb after the count. "1 file were
// removed" is worse than the dodge it replaces, so write the sentence with
// nothing in it that agrees with the number - a participle ("1 file removed"),
// a modal ("1 file would be removed") or a noun phrase ("the only record of 1
// file") all read the same at every count. Two messages in cleanup were
// reshaped for exactly this reason.
func Count(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Noun is the word alone in the right number, for a line that NAMES the things
// instead of counting them: "format pdf", "formats jpg, png".
//
// Count above it would say the number twice - "24 formats avif, bmp, ..." - and
// a word written flat says it wrongly. "tfg preset show" printed "format avif,
// bmp, csv, ..." on 2026-09-22, the day the first preset covering more than one
// format arrived, because the line had only ever seen a single value.
//
// The same warning as Count: nothing in the sentence may agree with the number,
// because this has no number in it to agree with.
func Noun(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// Roughly keeps an estimate at the precision it deserves. Seconds on a two
// minute estimate are noise that changes every redraw.
func Roughly(d time.Duration) string {
	r := Rough(d)
	switch r.Unit {
	case 's':
		return fmt.Sprintf("%ds", r.Seconds)
	case 'm':
		return fmt.Sprintf("%dm", r.Minutes)
	default:
		return fmt.Sprintf("%dh%dm", r.Hours, r.Minutes)
	}
}

// RoughTime is Roughly in parts, for a window that writes the units in its own
// language: Unit is 's' for seconds alone, 'm' for minutes alone and 'h' for
// hours with minutes. One arithmetic, so the two surfaces round alike.
type RoughTime struct {
	Unit                    rune
	Hours, Minutes, Seconds int
}

// Rough is an estimate at the precision Roughly gives it, in parts.
func Rough(d time.Duration) RoughTime {
	switch {
	case d < time.Minute:
		return RoughTime{Unit: 's', Seconds: int(d.Seconds()) + 1}
	case d < time.Hour:
		return RoughTime{Unit: 'm', Minutes: int(d.Minutes()) + 1}
	default:
		return RoughTime{Unit: 'h', Hours: int(d.Hours()), Minutes: int(d.Minutes()) % 60}
	}
}
