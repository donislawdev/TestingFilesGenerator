package protocol

import (
	"fmt"
	"io"
	"sync/atomic"
	"time"
)

// waitingLines is how many log lines may wait for a client that reads its log
// slowly.
const waitingLines = 1000

// Log is the record of what an assistant asked for, a line a request. Clients
// keep the standard error of a server in a file of their own, and that file is
// where a person looks to see what was done in their name.
//
// The specification lets a client never read that stream, so a line that finds
// no room is counted, and the count is written once there is some.
type Log struct {
	out     *outbox
	dropped atomic.Int64
}

// NewLog starts a log on w. A client that closed the stream loses its log and
// nothing else.
func NewLog(w io.Writer) *Log { return &Log{out: newOutbox(w, waitingLines)} }

// Say writes one line.
func (l *Log) Say(format string, args ...any) {
	if n := l.dropped.Swap(0); n > 0 && !l.out.put(stamped("%d log lines were dropped, because the assistant app was not reading this log", n)) {
		l.dropped.Add(n)
	}
	if !l.out.put(stamped(format, args...)) {
		l.dropped.Add(1)
	}
}

// End writes what was said so far, for at most the time given, and lets the log
// go. A call that did not stop in time may still say something afterwards, and
// that is dropped.
func (l *Log) End(within time.Duration) { l.out.end(within) }

func stamped(format string, args ...any) []byte {
	return fmt.Appendf(nil, "%s tfg mcp: %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, args...))
}
