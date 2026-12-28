package jobs

import "time"

// Interval is how often a screen may be told how far a job is. The engine says
// so once per write inside a file, which is thousands of times a second.
const Interval = 100 * time.Millisecond

// Pace passes the first report through and then at most one per Interval.
//
// The first one matters. A pace that started with "now" would hold back
// everything until the interval has passed, so a run shorter than that would
// show nothing at all.
type Pace struct {
	last time.Time
}

// Allow says whether the report that came now may go through.
func (p *Pace) Allow(now time.Time) bool {
	if !p.last.IsZero() && now.Sub(p.last) < Interval {
		return false
	}
	p.last = now
	return true
}
