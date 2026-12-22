package describe

import (
	"context"
	"maps"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/fromrecipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Budget is what a preset would produce, counted by the planner.
//
// Not a declared number beside the code. The one that used to sit in
// docs/PRESETS.md was wrong by a factor of three and a half for three days,
// because the distances of a boundary set cancel in pairs and nobody had
// multiplied it out. PR3 gets a mechanism rather than a promise.
type Budget struct {
	Targets int      `json:"targets"`
	Files   int      `json:"files"`
	Bytes   int64    `json:"total_bytes"`
	Formats []string `json:"formats"`
}

// BudgetOf counts what a preset settled on its parameters would produce.
func BudgetOf(ctx context.Context, e *preset.Expansion, memory core.Memory) (Budget, error) {
	rec, err := recipe.Parse(e.Source, e.Preset.ID)
	if err != nil {
		return Budget{}, err
	}
	seen := map[string]bool{}
	for _, t := range rec.Targets {
		seen[t.Format] = true
	}
	planned, err := engine.PlanContext(ctx, fromrecipe.Targets(rec), engine.Options{OutDir: rec.Output.Dir, Seed: rec.Seed, Memory: memory})
	if err != nil {
		return Budget{}, err
	}

	// Read back from the expansion rather than from the parameters, because a
	// preset may settle a format nobody named and the budget is for the files
	// it would really write.
	formats := slices.Sorted(maps.Keys(seen))

	return Budget{
		Targets: len(rec.Targets), Files: len(planned),
		Bytes: engine.TotalBytes(planned), Formats: formats,
	}, nil
}

// Preset is one preset as a script sees it. Everything the declaration
// carries, the same as a format entry, so a window has something to build from.
type Preset struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Question   string     `json:"question"`
	Parameters []Property `json:"parameters,omitempty"`
	// Reads are global flags this preset gives a default to instead of
	// declaring a parameter of its own.
	Reads    []string `json:"reads,omitempty"`
	Requires []string `json:"requires,omitempty"`
	Catches  []string `json:"catches,omitempty"`
	// Budget is present in "preset show", where the parameters are settled.
	Budget *Budget `json:"budget,omitempty"`
	// Defaulted and Notes say which numbers are ours rather than the caller's.
	Defaulted []string `json:"defaulted,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

// PresetOf is one preset as a script sees it, without a budget.
func PresetOf(p preset.Preset) Preset {
	return Preset{
		ID: p.ID, Title: p.Title, Question: p.Question,
		Parameters: PropertiesOf(p.Parameters), Reads: p.Reads,
		Requires: p.Requires, Catches: p.Catches,
	}
}
