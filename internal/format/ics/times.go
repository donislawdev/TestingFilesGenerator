package ics

import (
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// epoch is the day the calendar begins, the one the log format starts at.
var epoch = time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)

// stamped is when every event was written down.
const stamped = "DTSTAMP:20260801T120000Z"

const (
	// A day holds twelve events, from eight in the morning. No clock changes
	// between those hours, so a local time always exists.
	opens    = 8
	aDay     = 12
	theYears = 3652 // days in ten years, after which the calendar starts again
)

// when is the start of event number n, some hours later.
//
// It starts again after ten years rather than going on, because a large file
// would otherwise reach years no program expects, such as 2400 at one
// gigabyte.
func when(n int64, hours int) time.Time {
	day := (n - 1) / aDay % theYears
	return epoch.AddDate(0, 0, int(day)).Add(time.Duration(opens+int((n-1)%aDay)+hours) * time.Hour)
}

// warsaw is the rules of the zone the times name, as they have stood since
// 1996.
var warsaw = []string{
	"BEGIN:VTIMEZONE", "TZID:Europe/Warsaw",
	"BEGIN:DAYLIGHT", "TZOFFSETFROM:+0100", "TZOFFSETTO:+0200", "TZNAME:CEST", "DTSTART:19970330T020000", "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU", "END:DAYLIGHT",
	"BEGIN:STANDARD", "TZOFFSETFROM:+0200", "TZOFFSETTO:+0100", "TZNAME:CET", "DTSTART:19971026T030000", "RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU", "END:STANDARD",
	"END:VTIMEZONE",
}

// written is how a time stands behind the name of its property, by the value
// of times.
var written = map[string]string{
	"utc":      ":20060102T150405Z",
	"zone":     ";TZID=Europe/Warsaw:20060102T150405",
	"floating": ":20060102T150405",
	"date":     ";VALUE=DATE:20060102",
}

// moment is a line with the start of the event, or with its end one step
// later: an hour, or a day where the times are whole days, which is what the
// standard says about the end of a day.
func (s style) moment(property string, later int) entryfile.Piece {
	prefix, layout, _ := strings.Cut(written[s.Of(Times)], ":")
	prefix = property + prefix + ":"
	dates := s.Of(Times) == "date"
	return entryfile.Made(len(prefix)+len(layout), func(dst []byte, d *entryfile.Draw) []byte {
		at := when(d.Number, later)
		if dates {
			// Twelve events a day would make twelve on every date.
			at = epoch.AddDate(0, 0, int((d.Number-1)%theYears)+later)
		}
		return at.AppendFormat(append(dst, prefix...), layout)
	})
}

// pitfalls is the event of each pitfall, by the value that asks for it: the
// lines between its BEGIN and END. UID, START and END alone on a line stand for
// the usual ones, and END in front of a time for the name of the property.
var pitfalls = map[string][][]string{
	"bare-comma":       {{"UID", "START", "END", "SUMMARY:Lunch, coffee; and cake"}},
	"end-before-start": {{"UID", "DTSTART:20260801T080000Z", "END", "SUMMARY:This event ends before it starts"}},
	"long-line":        {{"UID", "START", "END", "SUMMARY:A long description", "DESCRIPTION:" + strings.Repeat("0123456789", 30)[:288]}},
	"no-dtstamp":       {{"UID", "START", "END", "SUMMARY:This event has no DTSTAMP"}},
	"no-uid":           {{"START", "END", "SUMMARY:This event has no UID"}},
	"repeated-uid":     {{"UID", "START", "END", "SUMMARY:First with this UID"}, {"UID", "START", "END", "SUMMARY:Second with this UID"}},
	"unknown-zone":     {{"UID", "DTSTART;TZID=Nowhere/Somewhere:20260731T070000", "END;TZID=Nowhere/Somewhere:20260731T080000", "SUMMARY:In a zone nobody defined"}},
}

// whole is a line of a pitfall with what stands for a usual one written out.
func (s style) whole(line string, usual map[string]string) string {
	if full, ok := usual[line]; ok {
		return full
	}
	if at, ok := strings.CutPrefix(line, "END;"); ok {
		return s.ends() + ";" + at
	}
	return line
}

// trouble is the lines of the pitfall this file carries. They stand the day
// before the first ordinary event, so a person finds them at the top.
func (s style) trouble() []string {
	usual := map[string]string{"UID": "UID:" + s.uid("pitfall"), "START": "DTSTART:20260731T070000Z", "END": s.ends() + ":20260731T080000Z"}
	var out []string
	for _, lines := range pitfalls[s.Of(entryfile.Pitfall)] {
		out = append(out, "BEGIN:"+s.block())
		if !s.Has("no-dtstamp") {
			out = append(out, stamped)
		}
		for _, line := range lines {
			out = append(out, s.whole(line, usual))
		}
		out = append(out, "END:"+s.block())
	}
	return out
}
