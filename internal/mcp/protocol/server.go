package protocol

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"sync"
	"time"
)

// The limits on one connection.
const (
	// A burst of requests, and how many more a second after it. A model makes a
	// few a minute, so this is only met by a client stuck in a loop.
	burst     = 100
	perSecond = 20
	// answersWithin is how long the calls still running get to answer once the
	// client closed our input. Short, because a client that closes it to stop
	// us ends the process soon after - Claude Code on Windows after 300 ms -
	// and a run has to be stopped and recorded before that.
	answersWithin = 150 * time.Millisecond
	// stopsWithin is how long those calls then get to stop.
	stopsWithin = 5 * time.Second
)

// Tool is one tool as the client is told about it.
type Tool struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Input       any    `json:"inputSchema"`
	Hints       Hints  `json:"annotations"`
}

// Hints say what a tool does to the world, for a client that asks the person
// before some calls and not before others.
type Hints struct {
	Title       string `json:"title"`
	ReadOnly    bool   `json:"readOnlyHint"`
	Destructive bool   `json:"destructiveHint"`
	Idempotent  bool   `json:"idempotentHint"`
	OpenWorld   bool   `json:"openWorldHint"`
}

// Prompt is a conversation a person can start by name.
type Prompt struct {
	Name        string           `json:"name"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Arguments   []PromptArgument `json:"arguments"`
}

// PromptArgument is one blank in a prompt.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// Result is what a tool call came to.
type Result struct {
	// JSON is the answer, an object.
	JSON []byte
	// Refused is the sentence for a call that was not done. The model reads it
	// and can put its next call right, which an error of the protocol does not
	// let it do.
	Refused string
}

// Progress is told how far a call is.
type Progress func(done, total float64, note string)

// Host is what is served.
type Host struct {
	Name, Title, Version string
	// Instructions tell the model what this server is for.
	Instructions string
	Tools        []Tool
	Prompts      []Prompt

	// Call runs one tool, or refuses it because the person has not allowed it.
	// It is asked for tools of the list only, by several goroutines at once.
	Call func(ctx context.Context, name string, arguments jsontext.Value, progress Progress) Result
	// Say is a prompt with its blanks filled in.
	Say func(name string, arguments map[string]string) (string, error)
	// Ended is told that the client is gone, at the moment the calls still
	// running are stopped.
	Ended func()
}

// Server is one connection, from the first line to the end of the input.
type Server struct {
	host Host
	out  *writer
	log  *Log

	// Used by the reading goroutine alone.
	legacy    string
	client    string
	throttled bool
	tokens    float64
	last      time.Time

	mu      sync.Mutex
	calls   map[id]context.CancelFunc
	running sync.WaitGroup
}

// Serve answers what comes in on in until it ends or ctx does.
func Serve(ctx context.Context, host Host, in io.Reader, out io.Writer, log *Log) {
	s := &Server{host: host, out: &writer{out: out}, log: log, tokens: burst, last: time.Now(), calls: map[id]context.CancelFunc{}}
	calls, stop := context.WithCancel(context.WithoutCancel(ctx))
	defer stop()

	type read struct {
		line    []byte
		tooLong bool
	}
	incoming := make(chan read)
	go func() {
		// Left waiting on the input when ctx ends first. The process ends then,
		// and nothing else frees a read from standard input on every system.
		defer close(incoming)
		l := lines{in: bufio.NewReaderSize(in, 64<<10)}
		for {
			line, tooLong, err := l.next()
			if err != nil {
				return
			}
			select {
			case incoming <- read{line, tooLong}:
			case <-ctx.Done():
				return
			}
		}
	}()

	for open := true; open; {
		select {
		case <-ctx.Done():
			open = false
		case r, more := <-incoming:
			switch {
			case !more:
				open = false
			case r.tooLong:
				s.refuseLine("", errorf(codeInvalidRequest, "a message longer than %d bytes is not read", longestLine))
			case len(bytes.TrimSpace(r.line)) > 0:
				s.take(calls, r.line)
			}
		}
	}
	if ctx.Err() == nil {
		s.settle(answersWithin)
	}
	stop()
	host.Ended()
	s.settle(stopsWithin)
	log.Say("connection closed")
}

// settle waits for the calls still running, for at most the time given.
func (s *Server) settle(within time.Duration) {
	done := make(chan struct{})
	go func() { s.running.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(within):
	}
}

// take answers one line, or starts what will answer it.
func (s *Server) take(ctx context.Context, line []byte) {
	m, bad := decode(line)
	if bad != nil {
		s.refuseLine(m.id, bad)
		return
	}
	switch m.kind {
	case response:
		s.log.Say("ignored an answer to a request this server never sent")
	case notification:
		s.noted(m)
	case request:
		if !s.spend() {
			s.send(refusal(m.id, errorf(codeBusy, "too many requests: wait a moment and try again"), ""))
			return
		}
		if e := s.serve(ctx, m); e != nil {
			s.log.Say("%s: refused (%d) %s", Clean(m.method, 60), e.Code, Clean(e.Message, 160))
			s.send(refusal(m.id, e, ""))
		}
	}
}

func (s *Server) refuseLine(to id, e *Error) {
	if s.spend() {
		s.log.Say("refused a message: %s", Clean(e.Message, 160))
		s.send(refusal(to, e, s.legacy))
	}
}

func (s *Server) send(m object) {
	if !s.out.send(m) {
		s.log.Say("the assistant app stopped reading")
	}
}

// spend takes one request off the budget, and says so once when it runs out.
func (s *Server) spend() bool {
	now := time.Now()
	s.tokens = min(burst, s.tokens+now.Sub(s.last).Seconds()*perSecond)
	s.last = now
	if s.tokens >= 1 {
		s.tokens--
		s.throttled = false
		return true
	}
	if !s.throttled {
		s.throttled = true
		s.log.Say("too many requests: refusing until the client slows down")
	}
	return false
}

// noted acts on a notification. Only a cancel asks for anything.
func (s *Server) noted(m message) {
	if m.method != "notifications/cancelled" {
		return
	}
	s.mu.Lock()
	cancel := s.calls[readID(m.params["requestId"])]
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		s.log.Say("a call was cancelled by the assistant")
	}
}

// version is the one a request is served by.
func (s *Server) version(m message) (string, *Error) {
	if m.method == "initialize" {
		return legacyVersion(m.params)
	}
	if wantsModern(m.params) || s.legacy == "" {
		return modernVersion(m.params)
	}
	return s.legacy, nil
}

// serve answers a request, or gives why not.
func (s *Server) serve(ctx context.Context, m message) *Error {
	if s.inUse(m.id) {
		return errorf(codeInvalidRequest, "this id belongs to a request that has not been answered yet")
	}
	if m.method == "ping" && !wantsModern(m.params) {
		// Before the version is settled, because the legacy rules allow it before
		// initialize.
		s.send(answer(m.id, object{}))
		return nil
	}
	version, bad := s.version(m)
	if bad != nil {
		return bad
	}
	s.meet(m)
	if m.method == "ping" {
		s.send(answer(m.id, complete(object{}, version, s.info(), false)))
		return nil
	}
	if m.method == "tools/call" {
		return s.call(ctx, m, version)
	}
	result, keeps, bad := s.simple(m, version)
	if bad != nil {
		return bad
	}
	s.log.Say("%s: answered", m.method)
	s.send(answer(m.id, complete(result, version, s.info(), keeps)))
	return nil
}

// meet writes the name of the client into the log, once for each name.
func (s *Server) meet(m message) {
	info := m.params["clientInfo"]
	if meta, ok := m.params.meta(); ok && info == nil {
		info = meta[metaClient]
	}
	var client struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if info == nil || json.Unmarshal(info, &client) != nil {
		return
	}
	if name := Clean(client.Name+" "+client.Version, 80); name != s.client {
		s.client = name
		s.log.Say("client: %s", name)
	}
}
