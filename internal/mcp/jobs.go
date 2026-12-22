package mcp

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
)

const (
	// answerWithin is how long a call waits for its work. Assistant apps end a
	// call after about a minute, so work that takes longer goes on by itself and
	// the call says how to follow it.
	answerWithin = 20 * time.Second
	// lookEvery is how often a running job looks whether it is still allowed,
	// and how often a waiting call reports its progress.
	lookEvery = time.Second
	// keptJobs is how many ended jobs an assistant can still read.
	keptJobs = 5
)

// Why a job was stopped, other than by its own work.
var (
	errStopped   = errors.New("stopped by the assistant")
	errCancelled = errors.New("stopped, because the assistant cancelled the call")
	errForbidden = errors.New("stopped, because the person no longer allows it")
	errGone      = errors.New("stopped, because the assistant app closed the connection")
	errPanicked  = errors.New("the work failed inside this program. The log of the server says why")
)

// errClosed stands for what a job came to, once a folder it was about is no
// longer open.
var errClosed = errors.New("what this job came to is not shown, because the person closed a folder that was open when it started")

// work is what a job does.
type work func(ctx context.Context, tell protocol.Progress) (any, error)

// job is one piece of heavy work: a plan, a run, a check of a folder.
type job struct {
	id, tool string
	// level and given are what the person allowed when it started.
	level   level
	given   assistants.Settings
	started time.Time
	cancel  context.CancelCauseFunc
	done    chan struct{}

	mu       sync.Mutex
	at, of   float64
	progress string
	took     time.Duration
	result   any
	err      error
}

// JobAnswer is a job as a tool returns it.
type JobAnswer struct {
	Job       string `json:"job"`
	Tool      string `json:"tool"`
	State     string `json:"state"`
	Seconds   int    `json:"seconds"`
	Progress  string `json:"progress,omitempty"`
	Result    any    `json:"result,omitempty"`
	Refused   string `json:"refused,omitempty"`
	WhatsNext string `json:"next,omitempty"`
}

// tell records how far the work is.
func (j *job) tell(done, total float64, note string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.at, j.of, j.progress = done, total, note
}

// next waits for a tick and reports whether the job still runs.
func (j *job) next(tick <-chan time.Time) bool {
	select {
	case <-j.done:
		return false
	case <-tick:
		return true
	}
}

func (j *job) running() bool {
	select {
	case <-j.done:
		return false
	default:
		return true
	}
}

func (j *job) answer() JobAnswer {
	j.mu.Lock()
	defer j.mu.Unlock()
	a := JobAnswer{Job: j.id, Tool: j.tool, State: "done", Seconds: int(j.took.Seconds()), Result: j.result}
	switch {
	case j.running():
		a.State, a.Seconds, a.Progress = "running", int(time.Since(j.started).Seconds()), j.progress
		a.WhatsNext = fmt.Sprintf("It goes on by itself. Call job_status with job %q to read it, or stop_job to end it.", j.id)
	case j.err != nil:
		a.State, a.Refused = "failed", sentence(j.err)
	}
	return a
}

// jobs is the heavy work of one connection, one piece at a time.
//
// One, because the memory setting of the engine is the limit of the whole
// process: two plans beside each other would each count on all of it.
type jobs struct {
	log *protocol.Log
	// slot is held by the job that runs.
	slot chan struct{}

	mu    sync.Mutex
	count int
	all   []*job
	// over is set once the assistant app is gone, and nothing starts after it.
	over bool
	wait sync.WaitGroup
}

func newJobs(log *protocol.Log) *jobs {
	return &jobs{log: log, slot: make(chan struct{}, 1)}
}

// heavy runs work as a job and waits for it. Work done in time is the answer of
// the call itself. Otherwise the answer is the job, still running.
func (c *call) heavy(ctx context.Context, do work) (any, error) {
	limit := time.After(answerWithin)
	select {
	case c.jobs.slot <- struct{}{}:
	case <-limit:
		return nil, fmt.Errorf("another piece of work is still running (%s). Wait for it with job_status, or end it with stop_job", c.jobs.current())
	case <-ctx.Done():
		return nil, errCancelled
	}
	j, err := c.start(ctx, do)
	if err != nil {
		<-c.jobs.slot
		return nil, fmt.Errorf("%w. Nothing was done", err)
	}
	tick := time.NewTicker(lookEvery / 2)
	defer tick.Stop()
	for {
		select {
		case <-j.done:
			return j.result, j.err
		case <-limit:
			return j.answer(), nil
		case <-ctx.Done():
			j.cancel(errCancelled)
			<-j.done
			return nil, errCancelled
		case <-tick.C:
			j.mu.Lock()
			at, of, note := j.at, j.of, j.progress
			j.mu.Unlock()
			c.tell(at, of, note)
		}
	}
}

// start puts work on a goroutine of its own, which ends with the connection
// rather than with the call that asked for it, and watches that it stays
// allowed. It asks once more before it begins: the wait for the slot may have
// been long, and the person may have said no meanwhile.
func (c *call) start(ctx context.Context, do work) (*job, error) {
	if !c.still(c.tool.level, c.set) {
		return nil, errForbidden
	}
	ctx, cancel := context.WithCancelCause(context.WithoutCancel(ctx))
	j := &job{tool: c.tool.Name, level: c.tool.level, given: c.set, started: time.Now(), cancel: cancel, done: make(chan struct{})}
	began := c.jobs.begin(j, func() {
		result, err := guarded(ctx, c.log, j.tool, do, j.tell)
		if why := context.Cause(ctx); err != nil && why != nil {
			err = fmt.Errorf("%w. %s", why, whatStays(err))
		}
		j.mu.Lock()
		j.result, j.err, j.took = result, err, time.Since(j.started)
		j.mu.Unlock()
		close(j.done)
		cancel(nil)
		// Heavy work leaves a heap behind that the next question does not need,
		// and the server stays for as long as the app is open.
		debug.FreeOSMemory()
		<-c.jobs.slot
	})
	if !began {
		cancel(nil)
		return nil, errGone
	}
	go c.watch(j)
	return j, nil
}

// watch stops a job the person no longer allows.
func (c *call) watch(j *job) {
	tick := time.NewTicker(lookEvery)
	defer tick.Stop()
	for j.next(tick.C) {
		if !c.still(j.level, j.given) {
			j.cancel(errForbidden)
			return
		}
	}
}

// guarded runs work so that a fault in it ends the job and not the server.
func guarded(ctx context.Context, log *protocol.Log, tool string, do work, tell protocol.Progress) (result any, err error) {
	defer func() {
		if fault := recover(); fault != nil {
			log.Say("%s: failed: %v\n%s", tool, fault, debug.Stack())
			result, err = nil, errPanicked
		}
	}()
	return do(ctx, tell)
}

// begin runs a job, unless the assistant app is gone.
func (js *jobs) begin(j *job, run func()) bool {
	js.mu.Lock()
	defer js.mu.Unlock()
	if js.over {
		return false
	}
	js.count++
	j.id = fmt.Sprintf("j%d", js.count)
	js.all = append(js.all, j)
	if len(js.all) > keptJobs {
		// Only the newest can be running, so what goes has ended.
		js.all = js.all[1:]
	}
	js.wait.Go(run)
	return true
}

// end stops every job, because the assistant app is gone.
func (js *jobs) end() {
	js.mu.Lock()
	defer js.mu.Unlock()
	js.over = true
	for _, j := range js.all {
		j.cancel(errGone)
	}
}

func (js *jobs) current() string {
	js.mu.Lock()
	defer js.mu.Unlock()
	if len(js.all) == 0 {
		return "none"
	}
	last := js.all[len(js.all)-1]
	return last.id + ", " + last.tool
}

func (js *jobs) find(id string) (*job, error) {
	js.mu.Lock()
	defer js.mu.Unlock()
	known := "none"
	for i, j := range js.all {
		if j.id == id {
			return j, nil
		}
		if i == 0 {
			known = j.id
			continue
		}
		known += ", " + j.id
	}
	return nil, fmt.Errorf("there is no job %q. The jobs of this connection: %s", protocol.Clean(id, 20), known)
}

type jobInput struct {
	Job string `json:"job" says:"The id of the job, such as j1. Left out, every job of this connection is listed."`
}

type stopInput struct {
	Job string `json:"job" need:"" says:"The id of the job to stop, such as j1."`
}

// Jobs is every job of a connection.
type Jobs struct {
	Jobs []JobAnswer `json:"jobs"`
}

// shown is a job as this call may read it. What it came to names files of the
// folders that were open when it started, and a folder closed since is closed
// for that too.
func (c *call) shown(j *job) JobAnswer {
	a := j.answer()
	if a.State != "running" && !c.still(reads, j.given) {
		a.Result, a.Refused = nil, errClosed.Error()
	}
	return a
}

func jobStatus(_ context.Context, c *call, in jobInput) (any, error) {
	if in.Job != "" {
		j, err := c.jobs.find(in.Job)
		if err != nil {
			return nil, err
		}
		return c.shown(j), nil
	}
	c.jobs.mu.Lock()
	all := slices.Clone(c.jobs.all)
	c.jobs.mu.Unlock()
	out := Jobs{Jobs: []JobAnswer{}}
	for _, j := range all {
		a := c.shown(j)
		a.Result = nil
		out.Jobs = append(out.Jobs, a)
	}
	return out, nil
}

func stopJob(ctx context.Context, c *call, in stopInput) (any, error) {
	j, err := c.jobs.find(in.Job)
	if err != nil {
		return nil, err
	}
	j.cancel(errStopped)
	select {
	case <-j.done:
	case <-time.After(answerWithin):
	case <-ctx.Done():
	}
	return c.shown(j), nil
}
