// Package mcp lets an AI assistant app on this computer use the program through
// the Model Context Protocol: ask what it can make, plan a run, make the files
// and read what a run left.
//
// It is a surface like the command line and the window, and like them it holds
// no rule of its own about files. What it can make comes from the registries,
// what it is asked for becomes a recipe and goes through the reader every recipe
// goes through (docs/MCP-2026-12-22.md).
//
// What is its own is who may do what. Nothing is allowed until the person says
// so (internal/assistants), that is read again at every request, and every path
// an assistant gives is held to the folders the person opened (places.go).
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"io"
	"slices"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
	"github.com/donislawdev/TestingFilesGenerator/internal/version"
)

// Connection is what one server is started with.
type Connection struct {
	// Store says what the person allows.
	Store assistants.Store
	// In and Out are the assistant app's end, Log is where a person looks to see
	// what was asked for.
	In       io.Reader
	Out, Log io.Writer
}

// settlesWithin is how long work still running gets to stop and record what it
// wrote, once the assistant app is gone.
const settlesWithin = 10 * time.Second

// Serve answers one assistant app until it closes its end or ctx ends.
func Serve(ctx context.Context, con Connection) {
	log := protocol.NewLog(con.Log)
	life, end := context.WithCancel(context.WithoutCancel(ctx))
	defer end()
	s := &session{store: con.Store, log: log, life: life, jobs: newJobs(log)}
	log.Say("started, version %s", version.Version)
	protocol.Serve(ctx, s.host(end), con.In, con.Out, log)
	end()
	settled := make(chan struct{})
	go func() { s.jobs.wait.Wait(); close(settled) }()
	select {
	case <-settled:
	case <-time.After(settlesWithin):
	}
	log.Flush(time.Second)
}

// session is one connection to one assistant app.
type session struct {
	store assistants.Store
	log   *protocol.Log
	// life ends when the app is gone, and stops every job with it.
	life context.Context
	jobs *jobs
	// plans and runs are what this connection planned and made.
	plans plans
	runs  ownRuns
}

// host is the session as the protocol serves it.
func (s *session) host(ended func()) protocol.Host {
	offered := tools()
	host := protocol.Host{
		Name: assistants.ServerName, Title: "Testing Files Generator", Version: version.Version,
		Instructions: instructions, Prompts: prompts(), Say: say, Ended: ended,
		Call: func(ctx context.Context, name string, arguments jsontext.Value, tell protocol.Progress) protocol.Result {
			i := slices.IndexFunc(offered, func(t offer) bool { return t.Name == name })
			return s.answer(&call{session: s, ctx: ctx, tool: offered[i], tell: tell}, arguments)
		},
	}
	for _, t := range offered {
		host.Tools = append(host.Tools, t.Tool)
	}
	return host
}

// level is what the person has to have allowed for a tool to run.
type level int

const (
	reads level = iota + 1
	acts
)

// has reports whether the settings allow this level.
func (l level) has(set assistants.Settings) bool {
	return set.Read && (l == reads || set.Act)
}

// allowed is what the person allows right now. A file that cannot be read is
// asked again before it counts as a no: another program - a scanner, a backup -
// may be holding it for a moment, and a run would be stopped for that.
func (s *session) allowed() (assistants.Settings, error) {
	set, err := s.store.Load()
	for range 2 {
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
		set, err = s.store.Load()
	}
	return set, err
}

// still reports whether work started under these settings is still allowed:
// the same level, and every folder it was given.
func (s *session) still(l level, given assistants.Settings) bool {
	set, err := s.allowed()
	if err != nil || !l.has(set) {
		return false
	}
	for _, folder := range given.Folders {
		if !slices.Contains(set.Folders, folder) {
			return false
		}
	}
	return true
}

// call is one call of a tool.
type call struct {
	*session
	ctx  context.Context
	tool offer
	set  assistants.Settings
	tell protocol.Progress
}

// place is folders.place for the folders open at this call.
func (c *call) place(asked string) (string, error) { return folders(c.set.Folders).place(asked) }

// answer runs one call and turns what it came to into what the protocol sends.
// It is the one place every call goes through, so what the person allows is
// asked here and nowhere else.
func (s *session) answer(c *call, arguments jsontext.Value) protocol.Result {
	set, err := s.allowed()
	switch {
	case err != nil:
		return protocol.Result{Refused: turnedOff + " " + sentence(err) + "."}
	case !set.Read:
		return protocol.Result{Refused: turnedOff}
	case !c.tool.level.has(set):
		return protocol.Result{Refused: mayNotAct}
	}
	c.set = set
	data, err := c.tool.run(c, arguments)
	if err != nil {
		return protocol.Result{Refused: sentence(err)}
	}
	text, err := asJSON(data)
	if err != nil {
		return protocol.Result{Refused: sentence(err)}
	}
	return protocol.Result{JSON: text}
}

// asJSON is an answer as JSON, written the way every --json of the command line
// is, since the two share the types they describe the registries with.
func asJSON(data any) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(data); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(out.Bytes()), nil
}
