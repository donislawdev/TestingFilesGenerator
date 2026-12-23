package srt

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

const (
	second = int64(1000)
	hour   = 3600 * second

	// lastHour is where a time stops having two digits for its hours. One of
	// four readers measured on 2026-12-23 takes 100:00:01 for another time.
	lastHour = 99 * hour

	// leastCue is fewer bytes than any cue takes, which makes a file of any
	// size hold fewer cues than its size divided by this: a number, two times
	// with an arrow and a line of text.
	leastCue = 50
)

// clock says when each cue is shown. A cue's time follows from its number, so
// there is nothing to put back when one is thrown away.
type clock struct {
	// opened is how many cues stand at the start of the file with times of
	// their own, and start is when the cue after them is shown.
	opened, start, slot int64
	// most is the most bytes the two times of a cue take in this file.
	most int
	// late is whether the last cues may be shown past the ninety ninth hour,
	// ordered or not.
	late bool
}

// newClock is the clock of a file of this many bytes. Four seconds a cue until
// the last of them would pass the ninety ninth hour, and as long as fits in a
// larger file, so its times are read the same way. A cue takes a millisecond at
// least, so past some seventeen gigabytes the last of them are late all the same.
func newClock(bytes, opened int64, late bool) clock {
	cues := bytes/leastCue + 1
	c := clock{opened: opened, start: opened * slot, late: late}
	fits := (lastHour - c.start) / cues
	c.slot = max(1, min(slot, fits))
	if late {
		c.start = 100 * hour
	}
	c.late = late || fits < 1
	c.most = len(c.span(nil, c.start+cues*c.slot, c.start+(cues+1)*c.slot, ","))
	return c
}

// piece is the line of times of a cue.
func (c clock) piece() entryfile.Piece {
	return entryfile.Made(c.most, func(dst []byte, d *entryfile.Draw) []byte {
		from := c.start + (d.Number-1-c.opened)*c.slot
		return c.span(dst, from, from+max(1, c.slot*3/4), ",")
	})
}

func (c clock) span(dst []byte, from, to int64, comma string) []byte {
	return stamp(append(stamp(dst, from, comma), " --> "...), to, comma)
}

// stamp is a time as subtitles write it, 00:00:04,000.
func stamp(dst []byte, ms int64, comma string) []byte {
	dst = append(entryfile.Padded(dst, ms/hour, 2), ':')
	dst = append(entryfile.Padded(dst, ms/(60*second)%60, 2), ':')
	dst = append(entryfile.Padded(dst, ms/second%60, 2), comma...)
	return entryfile.Padded(dst, ms%second, 3)
}
