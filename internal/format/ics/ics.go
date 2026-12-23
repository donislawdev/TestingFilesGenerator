// Package ics generates iCalendar files, the events and tasks calendars
// exchange (RFC 5545).
//
// No line is longer than 75 octets: a longer one is folded, the last one built
// to the byte included. Every event has a UID made of the seed and its number,
// so two files imported into one calendar do not overwrite each other.
package ics

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "ics"

// Setting names. Public names, so each is spelled once.
const (
	Component  = "component"
	Times      = "times"
	Recurrence = "recurrence"
	Attendees  = "attendees"
	Alarm      = "alarm"
)

const (
	event = "event"
	todo  = "todo"
	never = "none"

	// maxAttendees is a guest list of about fifty kilobytes in every event.
	maxAttendees = 1000
)

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "iCalendar",
		Extension:  ".ics",
		MediaType:  "text/calendar", // IANA, RFC 5545
		Padding:    format.PaddingChannel{Name: "the description of the last event"},
		Label:      format.LabelVisible,
		Oracle:     "python-icalendar",
		Properties: properties(),
		Unsupported: []format.UnsupportedSetting{{
			Name:    textenc.Setting,
			Why:     core.Says("ics.IsUTF8ByIts", "a calendar is UTF-8 by its own specification, RFC 5545"),
			Instead: core.Says("format.UseIniTxtOrXML", "Use ini, txt or xml for a file in another encoding."),
		}},
	}, layout)
}

func properties() []format.Property {
	return []format.Property{
		{
			Name: Component, Kind: format.PropertyChoice,
			Choices: []string{event, todo}, Default: event,
			Detail: "What the calendar holds. An event is a meeting with a start and an end, and a task has a due time. " +
				"Google Calendar imports events and leaves tasks out.",
		},
		{
			Name: Times, Kind: format.PropertyChoice,
			Choices: []string{"utc", "zone", "floating", "date"}, Default: "utc",
			Detail: "How the times are written. Europe/Warsaw carries its rules for summer and winter, no time zone is the same hour everywhere, " +
				"and whole days have no hour at all. A program that ignores the difference shows the event at another hour.",
		},
		{
			Name: Recurrence, Kind: format.PropertyChoice,
			Choices: []string{never, "daily", "weekly", "monthly", "yearly"}, Default: never,
			Detail: "Whether every event repeats, ten times in all, and how often. The file holds the rule once and a calendar shows ten events.",
		},
		{
			Name: Attendees, Kind: format.PropertyInt,
			Min: 0, Max: maxAttendees, Default: "0",
			Detail: "How many people are invited to every event. With one or more the event names an organizer as well, and some calendars then show it as an invitation. The addresses are at example.com.",
		},
		{
			Name: Alarm, Kind: format.PropertyBool, Default: "false",
			Detail: "Whether every event has a reminder 15 minutes before it.",
		},
		entryfile.LettersSetting("the titles and the places"),
		entryfile.LineEndingSetting(entryfile.CRLF, "The standard says crlf. Many programs read lf as well, and a strict one refuses it."),
		entryfile.PitfallSetting(
			"One thing calendars disagree about, in an event of its own at the start of the file. "+
				"No UID and no DTSTAMP leave out a line the standard requires, two entries with one UID share an identifier, "+
				"and an unknown time zone is one nobody defined. A comma not escaped comes with a semicolon written the same way, "+
				"and a line of 300 characters is not folded.",
			pitfalls),
	}
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	s := style{Values: v, seed: r.Seed}
	return entryfile.Layout{
		ID: id, Name: "ICS", Codec: textenc.Default(),
		Head:       s.head,
		Tail:       "END:VCALENDAR" + v.EOL(),
		Entry:      func(string) entryfile.Entry { return s.entry() },
		Why:        core.Says("ics.HoldsWholeEvents", "a calendar holds whole events, and one of them with these settings needs that much"),
		Properties: v.Facts(),
	}, nil
}

// style is how this file writes an event.
type style struct {
	entryfile.Values
	seed uint64
}

// block is what the standard calls the component.
func (s style) block() string { return "V" + strings.ToUpper(s.Of(Component)) }

// fold is RFC 5545 section 3.1: 75 octets a line, and a space opens the next.
func (s style) fold() entryfile.Fold {
	return entryfile.Fold{Join: s.EOL() + " ", Width: entryfile.FoldedLine}
}

// uid is what tells one event from every other in the world.
func (s style) uid(name string) string { return fmt.Sprintf("%s-%016x@example.com", name, s.seed) }

func (s style) head(label string) string {
	lines := []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//donislawdev//Testing Files Generator//EN", "CALSCALE:GREGORIAN"}
	if label != "" {
		// The name a calendar program shows, which is where a person sees it.
		lines = append(lines, s.fold().Line("X-WR-CALNAME:"+entryfile.Escaped(label)))
	}
	if s.Of(Times) == "zone" {
		lines = append(lines, warsaw...)
	}
	return strings.Join(append(append(lines, s.trouble()...), ""), s.EOL())
}

func (s style) entry() entryfile.Entry {
	eol := s.EOL()
	letters := s.Of(entryfile.Letters)
	before := []entryfile.Piece{
		entryfile.Text("BEGIN:" + s.block() + eol + "UID:" + s.Of(Component) + "-"), entryfile.Number(), entryfile.Text(s.uid("") + eol + stamped + eol),
		s.moment("DTSTART", 0), entryfile.Text(eol),
		s.moment(s.ends(), 1), entryfile.Text(eol),
		entryfile.Text("SUMMARY:"), entryfile.OneOf(entryfile.Titles(letters)...), entryfile.Text(eol),
		entryfile.Text("LOCATION:"), entryfile.OneOf(entryfile.Towns(letters)...), entryfile.Text(eol),
		entryfile.Text(s.repeats() + s.invited() + "DESCRIPTION:"),
	}
	after := eol
	if s.On(Alarm) {
		after += strings.Join([]string{"BEGIN:VALARM", "ACTION:DISPLAY", "DESCRIPTION:Reminder", "TRIGGER:-PT15M", "END:VALARM", ""}, eol)
	}
	return entryfile.Entry{Before: before, After: []entryfile.Piece{entryfile.Text(after + "END:" + s.block() + eol)}, Fold: s.fold()}
}

// ends is what the end of an event is called, and a task has a due time.
func (s style) ends() string {
	if s.Of(Component) == todo {
		return "DUE"
	}
	return "DTEND"
}

func (s style) repeats() string {
	if s.Of(Recurrence) == never {
		return ""
	}
	return "RRULE:FREQ=" + strings.ToUpper(s.Of(Recurrence)) + ";COUNT=10" + s.EOL()
}

func (s style) invited() string {
	guests := s.Number(Attendees)
	if guests == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("ORGANIZER;CN=Organizer:mailto:organizer@example.com" + s.EOL())
	for i := range guests {
		n := strconv.Itoa(i + 1)
		b.WriteString("ATTENDEE;CN=Guest " + n + ":mailto:guest" + n + "@example.com" + s.EOL())
	}
	return b.String()
}
