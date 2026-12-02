package guard

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
	pic "github.com/donislawdev/TestingFilesGenerator/internal/format/picture"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
)

// TestADamagedFileTooSmallForItsPicturesIsRefusedAtTheirFloor is the floor
// through a damage that changes the length, which says it in the size on
// disk: truncate, which also moves a size the format cannot write up to one
// it can. Both walked from the floor and made every picture until a review of
// #276 found it. Forty pictures, so a walk costs seconds rather than hours
// when it comes back.
func TestADamagedFileTooSmallForItsPicturesIsRefusedAtTheirFloor(t *testing.T) {
	chain := damage.Chain{{ID: damage.Truncate, Values: damage.Values{damage.SettingMissing: "50"}}}
	for _, id := range []string{"rtf", "eml", "html"} {
		target := engine.Target{ID: "broken", Format: id, Sizes: engine.Uniform(1, 64<<10),
			Properties: map[string]string{pic.Count: "40"}, Damage: chain}
		_, err := engine.Plan([]engine.Target{target}, engine.Options{OutDir: t.TempDir(), Seed: 7, Command: "test",
			ManifestName: engine.DefaultManifestName})
		var below *format.BelowMinimumError
		if !errors.As(err, &below) || !below.AtLeast || below.Requested != 64<<10 {
			t.Errorf("%s cut in half at 64 KiB with 40 pictures: wanted a floor on disk and got %v", id, err)
		}
	}
}

// TestAFileTooSmallForItsPicturesIsRefusedBeforeAnyIsMade asks every format
// that carries pictures (O376) two things about a size too small for them.
//
// That the refusal comes before the pictures are made: as many pictures as the
// setting takes, under a deadline far longer than the check needs and far
// shorter than making them - planning made each one, and a thousand took 38 s
// to end in the same refusal. Without the check the deadline stops the plan,
// and what comes back is the deadline rather than a refusal.
//
// And that the floor it names is honest: below the smallest size the format
// accepts, so a size the file can have is never refused for being under a
// floor. No button offers it either, since the size it names may be refused
// in turn.
//
// Up to picture.ExactUpTo pictures the refusal stays the exact one, whose
// minimum is accepted and offered as a button - asked at the edge.
func TestAFileTooSmallForItsPicturesIsRefusedBeforeAnyIsMade(t *testing.T) {
	carriers := 0
	for _, d := range format.All() {
		if !slices.ContainsFunc(d.Properties, func(p format.Property) bool { return p.Name == pic.Count }) {
			continue
		}
		carriers++
		t.Run(d.ID, func(t *testing.T) {
			many := map[string]string{pic.Count: strconv.Itoa(archive.MaxMembers)}
			if floor := floorRefusal(t, d, many, 64<<10); floor == nil {
				t.Fatal("the plan did not refuse in time")
			}
			edge := map[string]string{pic.Count: strconv.Itoa(pic.ExactUpTo)}
			_, err := format.PlanWith(context.Background(), d.Generator, format.Request{Seed: 7, Properties: edge})
			var exact *format.BelowMinimumError
			if !errors.As(err, &exact) || exact.AtLeast {
				t.Errorf("%v at 0 B: wanted the exact refusal and got %v", edge, err)
			}
			above := strconv.Itoa(pic.ExactUpTo + 1)
			for _, few := range []map[string]string{
				{pic.Count: above},
				{pic.Count: above, pic.Size: "1kb"},
				{pic.Count: "40", pic.Size: "3000"},
			} {
				floor := floorRefusal(t, d, few, 0)
				if floor == nil {
					continue
				}
				exactAbove(t, d, few, floor.Minimum)
				if fixes := parts.Remedies(floor, "0"); len(fixes) > 0 {
					t.Errorf("%v: the floor is offered as a size to put in the box: %v", few, fixes)
				}
			}
		})
	}
	if carriers < 3 {
		t.Fatalf("%d formats carry pictures, and rtf, eml and html all do", carriers)
	}
}

// exactAbove asks that a file of exactly the floor is refused by the plan
// that makes the pictures, with a minimum above the floor. Every picture
// stands in lines of its own on top of its data, so the smallest file is
// always above the floor - and a floor at or above it would be accepted here.
//
// Asked at the floor rather than through SmallestAccepted, which walks from
// nought through the floor itself: a floor twice too high led the walk to a
// size that is accepted, and the comparison passed (broken by hand, 2026-12-02).
func exactAbove(t *testing.T, d format.Descriptor, props map[string]string, floor int64) {
	t.Helper()
	_, err := format.PlanWith(context.Background(), d.Generator, format.Request{Bytes: floor, Seed: 7, Properties: props})
	var below *format.BelowMinimumError
	if !errors.As(err, &below) || below.AtLeast || below.Minimum <= floor {
		t.Errorf("%v: a file of the floor, %d B, has to be refused with the exact smallest above it, and the plan said %v", props, floor, err)
	}
}

// floorRefusal plans d at bytes under a deadline and hands back the floor it
// was refused with, failing the test for anything else.
func floorRefusal(t *testing.T, d format.Descriptor, props map[string]string, bytes int64) *format.BelowMinimumError {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := format.PlanWith(ctx, d.Generator, format.Request{Bytes: bytes, Seed: 7, Properties: props})
	var below *format.BelowMinimumError
	if !errors.As(err, &below) || !below.AtLeast {
		t.Errorf("%v at %d B: wanted a floor and got %v", props, bytes, err)
		return nil
	}
	return below
}
