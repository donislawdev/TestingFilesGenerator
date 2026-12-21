package guard

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	pic "github.com/donislawdev/TestingFilesGenerator/internal/format/picture"
)

// A format that holds other files stops planning them when the run is stopped.
//
// The engine asks for a stop between one file and the next, and a container
// plans every file inside it from inside its own Plan - ten thousand small
// pngs in a page took 72 s on 2026-10-14, and as long again in a mail message,
// a zip and a tar.gz, with Ctrl+C waiting for the last of them (review of
// #178, docs/HTML-3-2026-10-14.md section 11).

// countdown is a context that is live for a number of questions and stopped
// from then on, so a stop lands part of the way through planning without a
// clock: a container that asks between its files sees it, and one that asks
// only before it starts does not.
type countdown struct {
	context.Context
	mu   sync.Mutex
	left int
	done chan struct{}
}

func newCountdown(left int) *countdown {
	return &countdown{Context: context.Background(), left: left, done: make(chan struct{})}
}

func (c *countdown) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.left > 0 {
		c.left--
		return nil
	}
	select {
	case <-c.done:
	default:
		close(c.done)
	}
	return context.Canceled
}

func (c *countdown) Done() <-chan struct{} { return c.done }

// containerRequests are the formats that plan files inside them, each asked for
// forty, which a live context plans in well under a second. The archives by
// name, since what they hold is a request of its own. Every format that
// carries pictures from the registry, by the setting it declares: until
// 2026-10-15 the list named html and eml by hand, and rtf, the third to carry
// pictures, would have passed it unasked (docs/RTF-2-2026-10-15.md 2.4).
func containerRequests() map[string]format.Request {
	forty := []format.Content{{Format: "txt", Count: 40, Bytes: 1024}}
	pictures := map[string]string{"inline": "40", "inline_size": "1kb"}
	out := map[string]format.Request{
		"zip":   {Bytes: 1 << 20, Seed: 7741, Label: true, Contains: forty},
		"targz": {Bytes: 1 << 20, Seed: 7741, Label: true, Contains: forty},
	}
	for _, d := range format.All() {
		for _, p := range d.Properties {
			if p.Name == pic.Count {
				out[d.ID] = format.Request{Bytes: 1 << 20, Seed: 7741, Label: true, Properties: pictures}
			}
		}
	}
	return out
}

// TestEveryFormatThatCarriesPicturesIsAskedToStop holds the list above to what
// it says: the three formats known to carry pictures are among those asked, so
// a registry that stopped declaring the setting cannot shrink the guard to the
// archives in silence.
func TestEveryFormatThatCarriesPicturesIsAskedToStop(t *testing.T) {
	asked := containerRequests()
	for _, id := range []string{"html", "eml", "rtf"} {
		if _, ok := asked[id]; !ok {
			t.Errorf("%s carries pictures and is not among the containers asked to stop", id)
		}
	}
}

// TestAContainerStopsBetweenTheFilesItPlans asks each container twice. With a
// live context it has to plan - otherwise the stop below could be a refusal of
// something else and pass for the thing guarded. With a context that stops
// after three questions it has to end with the stop itself, and NOT as a
// refusal: a window marks the box a refusal is about, and a stop is the answer
// to what was asked for rather than a fault in any box.
func TestAContainerStopsBetweenTheFilesItPlans(t *testing.T) {
	for id, r := range containerRequests() {
		d, err := format.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := d.Generator.(format.ContextPlanner); !ok {
			t.Errorf("%s plans files inside it and cannot be stopped while it does", id)
			continue
		}
		if _, err := format.PlanWith(context.Background(), d.Generator, r); err != nil {
			t.Errorf("%s: forty files inside are not planned with a live context, so the stop is not asked: %v", id, err)
			continue
		}
		_, err = format.PlanWith(newCountdown(3), d.Generator, r)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("%s: stopped after three questions and planning ended with %v, not the stop", id, err)
		}
		var refusal *core.Refusal
		if errors.As(err, &refusal) {
			t.Errorf("%s: a stop came back as a refusal, %q, so a window would mark a box for it", id, err)
		}
	}
}

// TestTheEngineHandsTheStopToAContainerItIsPlanning is the other half: the
// containers listen, and the engine has to be the one talking to them. The same
// countdown, long enough for every question the engine asks itself, so it runs
// out only among the forty pictures of the page - and only if the page was
// given it. No clock: an engine that keeps the stop to itself still notices it,
// once the last picture is planned, so how long that took says nothing.
func TestTheEngineHandsTheStopToAContainerItIsPlanning(t *testing.T) {
	plan := func(pictures string) error {
		_, err := engine.PlanContext(newCountdown(20), []engine.Target{{
			ID: "g", Format: "html", Sizes: engine.Uniform(1, 1<<20), Label: true,
			Properties: map[string]string{"inline": pictures, "inline_size": "1kb"},
		}}, engine.Options{OutDir: t.TempDir(), Seed: 7741})
		return err
	}
	if err := plan("0"); err != nil {
		t.Fatalf("a page with no pictures in it already ends with %v, so the stop below would not be the page's", err)
	}
	if err := plan("40"); !errors.Is(err, context.Canceled) {
		t.Errorf("a page of forty pictures, stopped after twenty questions, ended with %v, not the stop", err)
	}
}
