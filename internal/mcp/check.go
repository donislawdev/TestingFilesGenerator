package mcp

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

type manifestInput struct {
	Manifest string `json:"manifest" need:"" says:"The path of the manifest a run wrote, such as upload-tests/manifest.json."`
	Target   string `json:"target" says:"Only the files of this target."`
	Outcome  string `json:"outcome" one:"accept,reject,sanitize,unspecified" says:"Only the files with this expected outcome."`
	From     int    `json:"from" most:"1000000" says:"Where to start in the list, next_from of the answer before. 0 when left out."`
}

// Recorded is what a manifest says.
type Recorded struct {
	Manifest   string           `json:"manifest"`
	MadeBy     string           `json:"made_by"`
	Seed       int64            `json:"seed"`
	Preset     *manifest.Preset `json:"preset,omitempty"`
	Complete   bool             `json:"complete"`
	FileCount  int              `json:"file_count"`
	Matching   int              `json:"matching"`
	TotalBytes int64            `json:"total_bytes"`
	ByExpected map[string]int   `json:"by_expected"`
	Page
}

// readManifest reads a page of a manifest. It keeps nothing but the page, so a
// manifest of a million files costs what one of ten does.
func readManifest(ctx context.Context, c *call, in manifestInput) (any, error) {
	path, err := c.place(in.Manifest)
	if err != nil {
		return nil, err
	}
	opened, _, err := core.OpenRegular(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = opened.Close() }()
	out := Recorded{Manifest: path, Page: Page{from: in.From}}
	full := false
	m, err := manifest.EachIn(ctx, opened, path, func(f manifest.File) {
		if in.Target != "" && f.TargetID != in.Target || in.Outcome != "" && f.Expected.Outcome != in.Outcome {
			return
		}
		if out.Matching >= in.From && !full {
			full = !out.add(fileOf(f))
		}
		out.Matching++
	})
	if err != nil {
		return nil, err
	}
	out.end(out.Matching)
	out.MadeBy, out.Seed, out.Complete = protocol.Clean(m.Tool.Name+" "+m.Tool.Version, 80), m.Run.Seed, m.Run.Complete
	out.FileCount, out.TotalBytes, out.ByExpected = m.Summary.FileCount, m.Summary.TotalBytes, m.Summary.ByExpected
	if p := m.Run.Preset; p != nil {
		out.Preset = &manifest.Preset{ID: cut(p.ID), Question: cut(p.Question)}
	}
	return out, nil
}

type verifyInput struct {
	Manifest string `json:"manifest" need:"" says:"The path of the manifest a run wrote."`
	Folder   string `json:"folder" says:"The folder to compare with it. Left out, the folder the manifest is in."`
}

// Compared is a folder held against a manifest.
type Compared struct {
	Matches     bool           `json:"matches"`
	Checked     int            `json:"files_checked"`
	ByKind      map[string]int `json:"by_kind,omitempty"`
	Differences []string       `json:"differences"`
}

func verifyFiles(ctx context.Context, c *call, in verifyInput) (any, error) {
	path, err := c.place(in.Manifest)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	if in.Folder != "" {
		if dir, err = c.place(in.Folder); err != nil {
			return nil, err
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("there is no folder at %s, so nothing was compared. Give the folder the files are in, or leave folder out for the one the manifest is in", core.Shown(dir))
		}
	}
	return c.heavy(ctx, func(ctx context.Context, _ protocol.Progress) (any, error) {
		opened, _, err := core.OpenRegular(path)
		if err != nil {
			return nil, err
		}
		defer func() { _ = opened.Close() }()
		claims, err := claimsIn(ctx, opened, path)
		if err != nil {
			return nil, err
		}
		diffs, err := audit.Verify(ctx, dir, claims, filepath.Base(path))
		if err != nil {
			return nil, err
		}
		out := Compared{Matches: true, Checked: len(claims.Files), ByKind: map[string]int{}}
		said := make([]string, 0, len(diffs))
		for _, d := range diffs {
			out.ByKind[string(d.Kind)]++
			// A file of another run is worth naming and is no disagreement with
			// this manifest, the same as in tfg verify.
			out.Matches = out.Matches && d.Kind == audit.AnotherRun
			said = append(said, d.String())
		}
		out.Differences = short(said)
		return out, nil
	})
}

// claimsIn reads what an open manifest claims, under the memory setting of a run.
// Whoever opens it takes core.OpenRegular, here and wherever an assistant names
// a file: a pipe in the folder would keep the call waiting for good, and a model
// does not press Ctrl+C.
func claimsIn(ctx context.Context, opened io.Reader, path string) (manifest.Claims, error) {
	limits := core.Memory{}.On(core.MachineMemory)
	engine.HandToRuntime(limits)
	return manifest.ReadClaimsIn(ctx, opened, path, limits.Run)
}

type toolInput struct {
	Tool     string            `json:"tool" need:"" says:"The id of a tool, from list_catalog."`
	Inputs   map[string]string `json:"inputs" need:"" says:"What the tool works on, by name: the paths of files or folders inside an open folder. describe names them, and one it marks as many takes several paths in one text, each in double quotes with a space between."`
	Settings map[string]loose  `json:"settings" says:"The settings of the tool, by name. describe lists them. Those left out take their defaults."`
}

// Found is what a tool came to.
type Found struct {
	Tool string `json:"tool"`
	// Passed is false for a check that found something.
	Passed     bool       `json:"passed"`
	Verdict    string     `json:"verdict,omitempty"`
	Conclusion string     `json:"conclusion,omitempty"`
	Columns    []string   `json:"columns,omitempty"`
	Rows       [][]string `json:"rows,omitempty"`
	Notes      []Said     `json:"notes,omitempty"`
}

// Said is one note of a tool: the sentence and what it is about.
type Said struct {
	Says  string   `json:"says"`
	Items []string `json:"items"`
}

func inspectFiles(ctx context.Context, c *call, in toolInput) (any, error) {
	return c.useTool(ctx, in, tool.Reads)
}

func runWritingTool(ctx context.Context, c *call, in toolInput) (any, error) {
	return c.useTool(ctx, in, tool.Writes)
}

// useTool runs a tool of the registry that has the effect this call may have.
func (c *call) useTool(ctx context.Context, in toolInput, effect tool.Effect) (any, error) {
	d, err := tool.Get(in.Tool)
	if err != nil {
		return nil, err
	}
	if d.Effect != effect {
		if effect == tool.Reads {
			return nil, fmt.Errorf("%s writes files, so it runs with run_writing_tool", d.ID)
		}
		return nil, fmt.Errorf("%s only reads, so it runs with inspect_files", d.ID)
	}
	req := tool.Request{Inputs: map[string]string{}, Values: texts(in.Settings)}
	if err := c.placeInputs(d, in, req); err != nil {
		return nil, err
	}
	return c.heavy(ctx, func(ctx context.Context, tell protocol.Progress) (any, error) {
		result, err := d.Start(ctx, req, func(done, total int64) { told(tell, done, total) })
		if err != nil {
			return nil, err
		}
		return foundOf(d, result), nil
	})
}

// told passes on how far a tool has come. While it looks for files it counts
// them and there is no total. The protocol lets the number only grow, and bytes
// are counted from nought after that, so the count goes into the words and the
// number stays under one.
func told(tell protocol.Progress, done, total int64) {
	if total == 0 {
		tell(float64(done)/float64(done+1), 0, fmt.Sprintf("looking for files, %d so far", done))
		return
	}
	tell(float64(done), float64(total), "reading")
}

// placeInputs holds every path a tool is given to the open folders: all it works
// on, and each setting that names a folder.
func (c *call) placeInputs(d tool.Descriptor, in toolInput, req tool.Request) error {
	names := make([]string, 0, len(d.Inputs))
	for _, i := range d.Inputs {
		names = append(names, i.Name)
	}
	for _, name := range slices.Sorted(maps.Keys(in.Inputs)) {
		at := slices.Index(names, name)
		if at < 0 {
			return fmt.Errorf("%s has no input %q. It works on: %s", d.ID, protocol.Clean(name, 64), strings.Join(names, ", "))
		}
		value, err := c.placeInput(d.Inputs[at], in.Inputs[name])
		if err != nil {
			return err
		}
		req.Inputs[name] = value
	}
	for _, p := range d.Settings {
		if p.Text != format.TextFolder || req.Values[p.Name] == "" {
			continue
		}
		full, err := c.place(req.Values[p.Name])
		if err != nil {
			return err
		}
		req.Values[p.Name] = full
	}
	return nil
}

// mostPaths is how many paths one input of one call holds. Every one is looked
// up on the disk before the tool starts, and a folder names any number of files
// in one path.
const mostPaths = 200

// placeInput is one input held to the open folders. An input that takes many is
// one value with several paths in it, and each of them is asked about on its
// own: a list judged as one name would carry a path out of the folder past the
// question.
func (c *call) placeInput(in tool.Input, value string) (string, error) {
	if !in.Many {
		return c.place(value)
	}
	given := core.SplitPaths(value)
	if len(given) > mostPaths {
		return "", fmt.Errorf("%s holds %d paths and one call takes %d. Name the folder they are in, or make several calls", in.Name, len(given), mostPaths)
	}
	placed := make([]string, 0, len(given))
	for _, path := range given {
		full, err := c.place(path)
		if err != nil {
			return "", err
		}
		placed = append(placed, full)
	}
	return core.JoinPaths(placed), nil
}

func foundOf(d tool.Descriptor, r tool.Result) Found {
	out := Found{Tool: d.ID, Passed: !d.Failed(r), Verdict: cut(r.Verdict.Said())}
	if len(r.Rows) > 0 {
		out.Columns = d.Headings()
	}
	for _, row := range r.Rows[:min(len(r.Rows), mostItems)] {
		out.Rows = append(out.Rows, short(d.Cells(row, core.HumanBytes)))
	}
	if more := len(r.Rows) - len(out.Rows); more > 0 {
		out.Notes = append(out.Notes, Said{Says: "Rows not shown:", Items: []string{fmt.Sprint(more)}})
	}
	for _, n := range r.Notes {
		out.Notes = append(out.Notes, Said{Says: d.NoteSays(n.ID), Items: short(d.Items(n, core.HumanBytes))})
	}
	if c, ok := d.Conclusion(r.Concluded); ok {
		out.Conclusion = c.Says
	}
	return out
}
