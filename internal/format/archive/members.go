package archive

import (
	"context"
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// Member is one file inside an archive, planned.
type Member struct {
	Name string
	Desc format.Descriptor
	Plan format.Plan
}

// PlanOf is the plan of a member, as format.OneAtATime asks for it.
func PlanOf(m Member) format.Plan { return m.Plan }

// NameAndPlan is a member as format.NotesInside asks for it.
func NameAndPlan(_ int, m Member) (string, format.Plan) { return m.Name, m.Plan }

// Members plans every file an archive will hold, stoppable between one and the
// next. Each is a real file of its format, valid on its own. refused is the
// archive's own sentence about a file inside that cannot be made.
//
// Members are numbered across the whole archive rather than per group, so the
// seed of a member does not move when a group above it changes count. That is
// untouchable rule 2 applied one level down.
func Members(ctx context.Context, r format.Request, groups []format.Content, layout Layout, refused func(kind string, err error) core.Said) ([]Member, error) {
	// The directory chain depends only on the depth, so it is built once here
	// rather than once per entry.
	prefix := layout.Prefix()

	// Sized up front, because the total is known before the walk starts.
	// Growing by append instead reallocates and copies the whole slice fourteen
	// times on the way to ten thousand entries.
	total := 0
	for _, g := range groups {
		total += g.Count
	}
	out := make([]Member, 0, total)
	// The names are numbered per format rather than per group, so two groups of
	// one format do not both start at 0001 and collide inside the archive.
	numbered := map[string]int{}
	for _, g := range groups {
		desc, err := format.Get(g.Format)
		if err != nil {
			return nil, err
		}
		for range g.Count {
			plan, err := format.PlanWith(ctx, desc.Generator, format.Request{
				Bytes: g.Bytes,
				Seed:  core.FileSeed(r.Seed, len(out)),
				Label: r.Label,
			})
			if err != nil {
				return nil, format.MemberRefused(ctx, refused(g.Format, err), err)
			}
			numbered[g.Format]++
			out = append(out, Member{
				Name: prefix + fmt.Sprintf("%s_%04d%s", g.Format, numbered[g.Format], desc.Extension),
				Desc: desc,
				Plan: plan,
			})
		}
	}
	return out, nil
}

// SizeFromMembers settles the size of an archive whose size comes from what it
// holds, and the label that states it. measure is how long the archive is with
// that label.
//
// The two settle against each other: a longer number makes a longer file. It
// converges rather than oscillating, because the size only ever grows and a
// longer number never shortens the label. Bounded anyway, and an error rather
// than a guess if it somehow does not settle - a label stating the wrong size
// is worse than the work of finding out.
func SizeFromMembers(id string, r format.Request, measure func(label string) (int64, error)) (size int64, label string, err error) {
	size, err = measure("")
	if err != nil || !r.Label {
		return size, "", err
	}
	for range 4 {
		label = r.LabelSized(id, size)
		measured, err := measure(label)
		if err != nil {
			return 0, "", err
		}
		if measured == size {
			return size, label, nil
		}
		size = measured
	}
	return 0, "", core.Defect(fmt.Errorf(
		"%s: the size of this archive and the size written in its label do not settle. Give an explicit size", id))
}

// Describe is the plan of an archive, with what the manifest says of every one.
// Each key is written every time rather than only when it is not the default,
// so a harness never has to read a missing one as flat or as stored.
func Describe(target int64, labelled bool, entries int, groups []format.Content, layout Layout, squeeze Squeeze) format.Plan {
	p := format.Plan{
		Bytes:       target,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			"entries":                    entries,
			"contains":                   ContentSummary(groups),
			Depth:                        layout.Depth,
			DirectoryEntries:             layout.DirEntries,
			Compression:                  squeeze.Name,
			format.PropertyLabelEmbedded: labelled,
		},
	}
	// The single format shape keeps the keys it always had, so a test asserting
	// on entry_format does not break the day contains arrives.
	if len(groups) == 1 {
		p.Properties["entry_format"] = groups[0].Format
		p.Properties["entry_size"] = groups[0].Bytes
	}
	return p
}

// Holding is what an archive holds, for a person reading an error.
func Holding(groups []format.Content) core.Said {
	parts := make(core.Conjoined, 0, len(groups))
	for _, g := range groups {
		parts = append(parts, core.SaysN("format.GroupOf", "%d %s file of %d B", "%d %s files of %d B",
			core.A("Count", g.Count), core.A("Kind", strings.ToUpper(g.Format)), core.A("Bytes", g.Bytes)))
	}
	return core.Says("format.Groups", "%s", core.A("Groups", parts))
}
