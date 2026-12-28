package video

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagelabel"
)

// Descriptor is what every video format declares alike. What is left to each is
// its names, what its padding is called, its generator and the version of it.
// need is the one its Plan is given.
func Descriptor(id string, need func(Stream) int64) format.Descriptor {
	return format.Descriptor{
		ID:          id,
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,
		MinBytes:    format.WorkedOut(func() int64 { return Smallest(id, need) }),
		Padding:     format.PaddingChannel{Where: format.PlacementEnd},
		Label:       format.LabelVisible,
		Oracle:      "libaom",
		Properties:  Properties(),
		JointLimits: JointLimits(),
	}
}

// Film is what planning settles for a film and writing makes it from: the
// picture and the settings. Both containers keep it as their plan's memo.
type Film struct {
	Choice   Choice
	Settings Settings
	// CutAt is where a damage will cut the file, zero when nothing does
	// (format.Request.CutAt). Each container splits its padding around the
	// pictures for it.
	CutAt int64
}

// Stream is the stream the film is written in, the one planning sized it by.
func (f Film) Stream() Stream {
	return NewStream(f.Settings.Timeline, f.Choice.Ceiling, f.Choice.Width, f.Choice.Height, f.Choice.Label)
}

// Plan settles a film for a request the way every container plans one, which
// differs between them only in what a stream costs and in the words of the
// refusal.
//
// need is the bytes a film of the stream takes in the container when every
// picture takes its whole reserve, with the smallest padding the container
// always writes - no film of that stream comes to more. refuse is the
// container's refusal when the smallest film it can make is larger than the
// request, naming what D6 asks for.
func Plan(formatID string, r format.Request, need func(Stream) int64, refuse func(requested, need int64, c Choice, s Settings) error) (format.Plan, error) {
	label := ""
	if r.Label {
		label = r.PictureLabel(formatID)
	}
	s, err := Read(formatID, r.Properties)
	if err != nil {
		return format.Plan{}, err
	}
	fits := func(st Stream) bool { return need(st) <= r.Bytes }
	c, st, err := Choose(formatID, r, s, label, fits)
	if err != nil {
		return format.Plan{}, err
	}
	if n := need(st); n > r.Bytes {
		return format.Plan{}, refuse(r.Bytes, n, c, s)
	}

	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties:  Facts(c, s),
		Memo:        Film{Choice: c, Settings: s, CutAt: r.CutAt},
		Work:        st.Work(),
		Holds:       Holds(c.Width, c.Height),
	}
	if r.Label && !Labelled(c.Width, c.Label) {
		p.Notes = append(p.Notes, imagelabel.TooNarrow(c.Width))
	}
	// The answer is c.Labelled, which Facts has already put in the plan. This
	// is the note a label drawn and cut off at the foot of the picture owes.
	_, p.Notes = imagelabel.Claim(r.Label && Labelled(c.Width, c.Label), c.Width, c.Height, len(c.Label), p.Notes)
	if c.squareOverLabel(s.Timeline) {
		p.Notes = append(p.Notes, format.Note{
			Code: "label_omitted",
			Detail: core.Says("video.TheSquareCoversTheLabel", "The picture is %dx%d and the square that steps across it covers part of the label in every picture, so this file has no readable label. Its name and the manifest still identify it.",
				core.A("Width", c.Width), core.A("Height", c.Height)),
		})
	}
	if !c.ClockShown(s.Timeline) {
		p.Notes = append(p.Notes, format.Note{
			Code: "clock_omitted",
			Detail: core.Says("video.NoClock", "The picture is %dx%d and the clock needs more room, so this film shows no clock. The square still steps across it where it has room to move.",
				core.A("Width", c.Width), core.A("Height", c.Height)),
		})
	}
	return p, nil
}

// Holds is what writing a film of a picture this size holds at once, for the
// memory setting (format.Plan.Holds).
//
// Measured on 2026-10-27 with tools/probes/peakmem: eight films of one second
// written by eight writers against the same eight by one, two rounds, the
// difference shared out over the seven extra writers. 5.0 and 8.0 MiB a writer
// at 1920x1080, 14.1 and 14.9 at 3840x2160 - so a part that does not grow with
// the picture and a part that does, and the pool of helpers in ahead.go is the
// process's rather than any writer's, so it is in neither. Four mebibytes and
// two bytes a pixel comes to 8.1 and 20.6 MiB at those two sizes, over every
// reading. Measured at one second: a longer film is written a picture at a
// time, and NOT measured to hold no more.
func Holds(width, height int) int64 {
	return 4<<20 + 2*int64(width)*int64(height)
}

// Hint is what a refusal below a film's minimum offers. A smaller picture only
// when the request named one: a picture chosen to fit is already the smallest
// that would, so offering a smaller one would send somebody to a setting that
// changes nothing. Every other knob is a setting, so each is named.
func Hint(need int64, c Choice) core.Said {
	if c.Named {
		return core.Says("video.AskForBOrMorePictures",
			"Ask for %d B or more, or a shorter film, fewer frames a second, key frames further apart, a new picture less often or a smaller picture",
			core.A("Floor", need))
	}
	return core.Says("video.AskForBOrMoreFilmPictures",
		"Ask for %d B or more, or a shorter film, fewer frames a second, key frames further apart or a new picture less often",
		core.A("Floor", need))
}

// Smallest is the size of the smallest film at the default settings - the
// smallest rung's bound, ten seconds at thirty frames, one key frame, a new
// picture every second. Worked out by the need planning uses rather than
// written down, so the two cannot disagree.
func Smallest(formatID string, need func(Stream) int64) int64 {
	t, err := NewTimeline(formatID, 10_000, 60_000, 1_000, 30)
	if err != nil {
		panic(err)
	}
	smallest := Ladder[len(Ladder)-1]
	return need(NewStream(t, smallest.Ceiling, smallest.Width, smallest.Height, ""))
}
