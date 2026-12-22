package mcp

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

type runInput struct {
	Plan string `json:"plan" need:"" says:"The plan to make, such as p1, from the answer of plan_files."`
}

type saveInput struct {
	Plan string `json:"plan" need:"" says:"The plan to write down, such as p1, from the answer of plan_files."`
	Path string `json:"path" need:"" says:"The file to write the recipe to, such as recipes/upload.yaml. A file that is already there is never written over."`
}

// Made is what a plan or a run comes to.
type Made struct {
	// Plan names a plan. Absent once the files are there.
	Plan         string         `json:"plan,omitempty"`
	Folder       string         `json:"folder,omitempty"`
	Manifest     string         `json:"manifest,omitempty"`
	Instructions string         `json:"instructions,omitempty"`
	FileCount    int            `json:"file_count"`
	TotalBytes   int64          `json:"total_bytes"`
	FreeBytes    int64          `json:"free_bytes,omitempty"`
	Failed       int            `json:"files_not_made,omitempty"`
	ByExpected   map[string]int `json:"by_expected"`
	ByFormat     map[string]int `json:"by_format"`
	Page
	Notes  []string `json:"notes,omitempty"`
	Recipe string   `json:"recipe,omitempty"`
	Next   string   `json:"next,omitempty"`
}

func generateFiles(c *call, in runInput) (any, error) {
	_, o, err := c.planned(in.Plan)
	if err != nil {
		return nil, err
	}
	return c.heavy(c.tool.Name, func(ctx context.Context, tell protocol.Progress) (any, error) {
		planned, err := engine.PlanContext(ctx, o.targets, o.options)
		if err != nil {
			return nil, err
		}
		o.options.OnProgress = func(p engine.Progress) {
			tell(float64(p.WorkDone), float64(p.WorkTotal), fmt.Sprintf("%d of %s written", p.FilesDone, core.Count(p.FilesTotal, "file", "files")))
		}
		res, runErr := engine.Run(ctx, planned, o.options)
		if runErr != nil && !res.Started {
			return nil, runErr
		}
		record, err := engine.SaveRecord(res, o.options)
		if err != nil {
			return nil, fmt.Errorf("%s written into %s and the manifest could not be saved, so clean_up_files cannot remove them and the person has to: %w",
				core.Count(len(res.Manifest.Files), "file", "files"), o.options.OutDir, err)
		}
		if err := c.runs.add(o.options.OutDir, record); err != nil {
			return nil, err
		}
		if runErr != nil {
			return nil, &cutShort{err: runErr, left: fmt.Sprintf("%s written before that and the manifest %s lists exactly those. clean_up_files can remove them",
				core.Count(len(res.Manifest.Files), "file", "files"), record.Manifest)}
		}
		made := o.made(res)
		made.Manifest, made.Instructions, made.Failed = record.Manifest, record.Instructions, res.Failures
		made.Next = "Each file has the reaction a correct system should have in expected. read_manifest gives the rest of them, verify_files checks that nothing changed, clean_up_files removes them."
		return made, nil
	})
}

// cutShort is a run that ended early and left something behind.
type cutShort struct {
	err  error
	left string
}

func (e *cutShort) Error() string { return e.err.Error() + ". " + e.left }
func (e *cutShort) Unwrap() error { return e.err }

// whatStays is what a stopped piece of work left on the disk.
func whatStays(err error) string {
	var short *cutShort
	if errors.As(err, &short) {
		return short.left
	}
	return "nothing was left behind"
}

// made is the part of the answer a plan and a run share.
func (o *order) made(res *engine.Result) Made {
	m := res.Manifest
	made := Made{
		Folder: o.options.OutDir, FileCount: len(m.Files), TotalBytes: m.Summary.TotalBytes,
		ByExpected: m.Summary.ByExpected, ByFormat: m.Summary.ByFormat, Notes: o.read.Notes(),
	}
	for _, f := range m.Files {
		if !made.add(fileOf(f)) {
			break
		}
	}
	made.end(len(m.Files))
	for _, note := range res.RunNotes {
		made.Notes = append(made.Notes, note.String())
	}
	made.Notes = short(append(made.Notes, m.Notes()...))
	return made
}

// Saved is a recipe written down.
type Saved struct {
	Path       string `json:"path"`
	RecipeHash string `json:"recipe_hash"`
	Next       string `json:"next"`
}

// saveRecipe writes the recipe of a plan down. It was planned, so it is a recipe
// that runs.
func saveRecipe(c *call, in saveInput) (any, error) {
	path, err := c.place(in.Path)
	if err != nil {
		return nil, err
	}
	switch filepath.Ext(path) {
	case ".yaml", ".yml", ".json":
	default:
		return nil, fmt.Errorf("path is %q and a recipe file ends in .yaml, .yml or .json", in.Path)
	}
	p, err := c.plans.find(in.Plan)
	if err != nil {
		return nil, err
	}
	hash, err := recipe.Hash(p.text)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if _, err := core.WriteNew(path, p.text, 0o644); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil, fmt.Errorf("there is a file at %s already and it stays as it is, so the recipe was not saved. Give another path", in.Path)
		}
		return nil, err
	}
	again := "tfg generate " + filepath.Base(path)
	if p.folder != "" && !p.composed {
		// The recipe was given whole, so it still says its own folder.
		again += " --out " + p.folder
	}
	return Saved{Path: path, RecipeHash: hash, Next: "The same recipe makes the same files on any computer: " + again}, nil
}
