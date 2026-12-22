package mcp

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"time"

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
	errPanicked  = errors.New("the work failed inside this program. The log of the server says why")
)

// job is one piece of heavy work: a plan, a run, a check of a folder.
type job struct {
	id, tool string
	started  time.Time
	cancel   context.CancelCauseFunc
	done     chan struct{}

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
	wait  sync.WaitGroup
}

func newJobs(log *protocol.Log) *jobs {
	return &jobs{log: log, slot: make(chan struct{}, 1)}
}

// heavy runs work as a job and waits for it. Work done in time is the answer of
// the call itself. Otherwise the answer is the job, still running.
func (c *call) heavy(tool string, work func(ctx context.Context, tell protocol.Progress) (any, error)) (any, error) {
	limit := time.After(answerWithin)
	select {
	case c.jobs.slot <- struct{}{}:
	case <-limit:
		return nil, fmt.Errorf("another piece of work is still running (%s). Wait for it with job_status, or end it with stop_job", c.jobs.current())
	case <-c.ctx.Done():
		return nil, errCancelled
	}
	j := c.start(tool, work)
	tick := time.NewTicker(lookEvery / 2)
	defer tick.Stop()
	for {
		select {
		case <-j.done:
			return j.result, j.err
		case <-limit:
			return j.answer(), nil
		case <-c.ctx.Done():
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

// start puts work on a goroutine of its own, under the connection rather than
// under the call that asked for it, and watches that it stays allowed.
func (c *call) start(tool string, work func(context.Context, protocol.Progress) (any, error)) *job {
	ctx, cancel := context.WithCancelCause(c.life)
	j := &job{tool: tool, started: time.Now(), cancel: cancel, done: make(chan struct{})}
	c.jobs.add(j)
	level := c.tool.level
	allowed := c.set
	c.jobs.wait.Go(func() {
		result, err := guarded(ctx, c.log, tool, work, j.tell)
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
	go func() {
		tick := time.NewTicker(lookEvery)
		defer tick.Stop()
		for {
			select {
			case <-j.done:
				return
			case <-tick.C:
				if !c.still(level, allowed) {
					cancel(errForbidden)
				}
			}
		}
	}()
	return j
}

// guarded runs work so that a fault in it ends the job and not the server.
func guarded(ctx context.Context, log *protocol.Log, tool string, work func(context.Context, protocol.Progress) (any, error), tell protocol.Progress) (result any, err error) {
	defer func() {
		if fault := recover(); fault != nil {
			log.Say("%s: failed: %v\n%s", tool, fault, debug.Stack())
			result, err = nil, errPanicked
		}
	}()
	return work(ctx, tell)
}

func (js *jobs) add(j *job) {
	js.mu.Lock()
	defer js.mu.Unlock()
	js.count++
	j.id = fmt.Sprintf("j%d", js.count)
	js.all = append(js.all, j)
	if len(js.all) > keptJobs {
		// Only the newest can be running, so what goes has ended.
		js.all = js.all[1:]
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

func jobStatus(c *call, in jobInput) (any, error) {
	if in.Job != "" {
		j, err := c.jobs.find(in.Job)
		if err != nil {
			return nil, err
		}
		return j.answer(), nil
	}
	c.jobs.mu.Lock()
	defer c.jobs.mu.Unlock()
	out := Jobs{Jobs: []JobAnswer{}}
	for _, j := range c.jobs.all {
		a := j.answer()
		a.Result = nil
		out.Jobs = append(out.Jobs, a)
	}
	return out, nil
}

func stopJob(c *call, in stopInput) (any, error) {
	j, err := c.jobs.find(in.Job)
	if err != nil {
		return nil, err
	}
	j.cancel(errStopped)
	select {
	case <-j.done:
	case <-time.After(answerWithin):
	case <-c.ctx.Done():
	}
	return j.answer(), nil
}
