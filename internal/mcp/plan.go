package mcp

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/fromrecipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// plan is a request that was looked at and shown. Files are made and recipes
// saved from a plan and from nothing else, so what the person saw is what they
// get, and a model that has to say it all again cannot say it differently.
type plan struct {
	id string
	// text is the recipe and name what to call it in a refusal. composed says it
	// was put together here from the fields of a call, and sent that the
	// assistant wrote it itself, so an answer does not repeat it.
	text           []byte
	name           string
	composed, sent bool
	// folder is what the call named, or nothing, and dir where that is on the
	// disk. dir is empty for a plan made while no folder was open.
	folder, dir string
}

// keptPlans is how many plans of a connection can still be used.
const keptPlans = 20

type plans struct {
	mu    sync.Mutex
	count int
	all   []*plan
}

func (ps *plans) keep(p *plan) string {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	ps.count++
	p.id = fmt.Sprintf("p%d", ps.count)
	ps.all = append(ps.all, p)
	if len(ps.all) > keptPlans {
		ps.all = ps.all[1:]
	}
	return p.id
}

func (ps *plans) find(id string) (*plan, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	known := make([]string, 0, len(ps.all))
	for _, p := range ps.all {
		if p.id == id {
			return p, nil
		}
		known = append(known, p.id)
	}
	if len(known) == 0 {
		return nil, errors.New("nothing has been planned in this conversation yet. Call plan_files, show the person what it answers, and give the plan it names")
	}
	return nil, fmt.Errorf("there is no plan %q. The plans that can still be used: %s. Call plan_files for a new one", protocol.Clean(id, 20), strings.Join(known, ", "))
}

// order is a plan ready to run.
type order struct {
	read    *preset.Read
	targets []engine.Target
	options engine.Options
}

// order reads the recipe of a plan and settles where it goes, as the folders are
// open now.
func (c *call) order(p *plan) (*order, error) {
	read, err := preset.ReadRecipe(p.text, p.name)
	if err != nil {
		return nil, err
	}
	hash, err := recipe.Hash(p.text)
	if err != nil {
		return nil, err
	}
	rec := read.Recipe
	o := &order{read: read, targets: fromrecipe.Targets(rec), options: engine.Options{
		Seed: rec.Seed, Command: "tfg mcp", RecipeHash: hash, Preset: fromrecipe.Preset(read.Expansion),
		ManifestName: rec.Output.Manifest, NumberIfTaken: true,
	}}
	wanted := rec.Output.Dir
	if p.folder != "" {
		wanted = p.folder
		if !p.composed {
			o.options.Overrides = map[string]manifest.Override{"out": {FromRecipe: rec.Output.Dir, FromFlag: p.folder}}
		}
	}
	if c.nowhere() {
		// A folder that is not there, so no name in it is taken and no run is
		// going in it. The one this process was started in is no answer: an app
		// starts it anywhere, and nobody opened that folder to assistants.
		o.options.OutDir = filepath.Join(os.TempDir(), "tfg-no-folder-"+rand.Text())
		o.options.AvailableBytes = func(string) (int64, error) { return 0, errNoFolder }
		return o, nil
	}
	o.options.OutDir, err = c.place(wanted)
	return o, err
}

// nowhere is a plan with no open folder: it gives every number and looks at no
// folder of the person.
func (c *call) nowhere() bool { return len(c.set.Folders) == 0 && c.tool.level == reads }

// longestRecipe is the longest recipe an answer repeats, about eighty targets.
// The person may want the recipe and not the files, and with writing off the
// answer is the only way they can get it.
const longestRecipe = 8 << 10

func planFiles(ctx context.Context, c *call, in planInput) (any, error) {
	p, err := c.recipeOf(in)
	if err != nil {
		return nil, err
	}
	o, err := c.order(p)
	if err != nil {
		return nil, err
	}
	return c.heavy(ctx, func(ctx context.Context, _ protocol.Progress) (any, error) {
		return c.look(ctx, p, o)
	})
}

// look works a plan out, writes nothing and keeps it for later calls.
func (c *call) look(ctx context.Context, p *plan, o *order) (any, error) {
	o.options.DryRun = true
	planned, err := engine.PlanContext(ctx, o.targets, o.options)
	if err != nil {
		return nil, err
	}
	res, err := engine.Run(ctx, planned, o.options)
	if err != nil {
		return nil, err
	}
	if !c.nowhere() {
		p.dir = o.options.OutDir
	}
	made := o.made(res)
	made.Plan, made.Folder, made.TotalBytes = c.plans.keep(p), p.dir, engine.TotalBytes(planned)
	if len(p.text) > longestRecipe {
		made.Notes = append(made.Notes, fmt.Sprintf("the recipe is %d bytes, too long to repeat here. save_recipe writes it to a file", len(p.text)))
	} else if !p.sent {
		made.Recipe = string(p.text)
	}
	made.Next = fmt.Sprintf("Nothing was written. Show the person what this makes. Then generate_files with plan %s makes it, and save_recipe with plan %s writes the recipe down.", p.id, p.id)
	if c.nowhere() {
		made.Notes = append(made.Notes, "no folder is open to assistants, so the free space and the names already taken were not looked at")
		made.Next = "Nothing was written. The recipe is whole, so the person can save it as a .yaml file and make the files with: tfg generate <file>. " +
			"To have them made from here, they open a folder with: tfg mcp allow act --folder <dir>. Then call plan_files again."
	} else if free, err := core.AvailableBytes(p.dir); err == nil {
		made.FreeBytes = free
	}
	return made, nil
}

// planned is the plan a call names, ready to run where it said it would.
func (c *call) planned(id string) (*plan, *order, error) {
	p, err := c.plans.find(id)
	if err != nil {
		return nil, nil, err
	}
	o, err := c.order(p)
	if err != nil {
		return nil, nil, err
	}
	if o.options.OutDir != p.dir {
		return nil, nil, fmt.Errorf("the folders open to assistants changed after plan %s was made, so its files would go somewhere else than it said. Call plan_files again", p.id)
	}
	return p, o, nil
}
