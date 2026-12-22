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
// Written by a goroutine of its own. The specification lets a client never read
// that stream, and once the pipe is full - a few hundred lines - every write to
// it waits. Written where the requests are read, that wait would stop the
// server from answering anything, a cancel included. A line that finds the
// queue full is counted, and the count is written once there is room.
type Log struct {
	queue   chan entry
	dropped atomic.Int64
}

// entry is a line, or somebody waiting for every line before it to be written.
type entry struct {
	line    string
	written chan struct{}
}

// NewLog starts a log on w.
func NewLog(w io.Writer) *Log {
	l := &Log{queue: make(chan entry, waitingLines)}
	go func() {
		for e := range l.queue {
			if e.written != nil {
				close(e.written)
				continue
			}
			if n := l.dropped.Swap(0); n > 0 {
				_, _ = fmt.Fprint(w, stamped(fmt.Sprintf("%d log lines were dropped, because the assistant app was not reading this log", n)))
			}
			// A client that closed the stream loses its log and nothing else.
			_, _ = io.WriteString(w, e.line)
		}
	}()
	return l
}

// Say writes one line.
func (l *Log) Say(format string, args ...any) {
	select {
	case l.queue <- entry{line: stamped(fmt.Sprintf(format, args...))}:
	default:
		l.dropped.Add(1)
	}
}

// Flush waits until every line said so far is written, for at most the time
// given. A call that did not stop in time may still say something afterwards,
// which is why the log has no end that could be written past.
func (l *Log) Flush(within time.Duration) {
	limit := time.After(within)
	written := make(chan struct{})
	select {
	case l.queue <- entry{written: written}:
	case <-limit:
		return
	}
	select {
	case <-written:
	case <-limit:
	}
}

func stamped(line string) string {
	return time.Now().Format("15:04:05") + " tfg mcp: " + line + "\n"
}
