package mcp

import (
	"context"

	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/version"
)

type nothing struct{}

// Status is what the person allows and what this build is.
type Status struct {
	Version  string   `json:"version"`
	MayWrite bool     `json:"may_write_files"`
	Folders  []string `json:"open_folders"`
	Next     string   `json:"next"`
}

func getStatus(_ context.Context, c *call, _ nothing) (any, error) {
	out := Status{Version: version.Version, MayWrite: c.set.Act, Folders: c.set.Folders, Next: "Call list_catalog for what can be made, then plan_files."}
	switch {
	case len(c.set.Folders) == 0:
		out.Folders, out.Next = []string{}, errNoFolder.Error()+"."
	case !c.set.Act:
		out.Next = mayNotAct
	}
	return out, nil
}

type catalogInput struct {
	Kind string `json:"kind" one:"formats,presets,damages,tools,recipe_keys,outcomes" says:"Only this part of the catalog. Left out, every part but recipe_keys."`
}

// Catalog is everything this build can make, a line for each.
type Catalog struct {
	Presets    []Listed          `json:"presets,omitempty"`
	Formats    []Listed          `json:"formats,omitempty"`
	Damages    []Listed          `json:"damages,omitempty"`
	Tools      []Listed          `json:"tools,omitempty"`
	RecipeKeys map[string]string `json:"recipe_keys,omitempty"`
	Outcomes   []string          `json:"outcomes,omitempty"`
	Reasons    []string          `json:"reasons,omitempty"`
	Next       string            `json:"next"`
}

// Listed is one entry of the catalog.
type Listed struct {
	ID     string `json:"id"`
	About  string `json:"about"`
	Effect string `json:"effect,omitempty"`
	// Smallest is the smallest size a file of the format can have.
	Smallest int64 `json:"smallest_bytes,omitempty"`
	// Only are the formats a damage is for, when it is not for all.
	Only []string `json:"only_for,omitempty"`
}

func listCatalog(_ context.Context, _ *call, in catalogInput) (any, error) {
	out := Catalog{Next: "Call describe with the kind and the id for the settings of one entry."}
	wants := func(kind string) bool { return in.Kind == kind || in.Kind == "" && kind != "recipe_keys" }
	if wants("presets") {
		for _, p := range preset.All() {
			out.Presets = append(out.Presets, Listed{ID: p.ID, About: p.Question})
		}
	}
	if wants("formats") {
		for _, d := range format.All() {
			out.Formats = append(out.Formats, Listed{ID: d.ID, About: d.Name, Smallest: describe.SmallestAccepted(d)})
		}
	}
	if wants("damages") {
		for _, d := range damage.All() {
			out.Damages = append(out.Damages, Listed{ID: d.ID, About: d.Detail, Only: d.Formats()})
		}
	}
	if wants("tools") {
		for _, d := range tool.All() {
			out.Tools = append(out.Tools, Listed{ID: d.ID, About: d.Question, Effect: string(d.Effect)})
		}
	}
	if wants("recipe_keys") {
		out.RecipeKeys = describe.RecipeKeys()
	}
	if wants("outcomes") {
		out.Outcomes, out.Reasons = recipe.Outcomes(), recipe.Reasons()
	}
	return out, nil
}

type describeInput struct {
	Kind string `json:"kind" need:"" one:"format,preset,damage,tool" says:"What the id names."`
	ID   string `json:"id" need:"" says:"The id, from list_catalog."`
}

func describeOne(_ context.Context, _ *call, in describeInput) (any, error) {
	switch in.Kind {
	case "format":
		d, err := format.Get(in.ID)
		if err != nil {
			return nil, err
		}
		return describe.FormatOf(d), nil
	case "preset":
		p, err := preset.Get(in.ID)
		if err != nil {
			return nil, err
		}
		return describe.PresetOf(p), nil
	case "damage":
		d, err := damage.Get(in.ID)
		if err != nil {
			return nil, err
		}
		return describe.DamageOf(d), nil
	}
	d, err := tool.Get(in.ID)
	if err != nil {
		return nil, err
	}
	return describe.ToolOf(d), nil
}
