package mcp

import (
	"errors"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// planInput is what to make, said in one of three ways. Whichever it is becomes
// a recipe, and from there on it is read, refused and run exactly as a recipe
// file is.
type planInput struct {
	Files  []fileSpec       `json:"files" says:"The files to make, as a list. Each entry is one target of a recipe, so one entry can stand for many files alike."`
	Preset string           `json:"preset" says:"The id of a preset, a ready set of files that answers one test question. Entries in files are added after its own."`
	With   map[string]loose `json:"with" says:"The parameters of the preset, by name, such as limit. describe lists them. Those left out take their defaults."`
	Seed   loose            `json:"seed" says:"A whole number every byte comes from. The same seed gives the same files. 0 when left out."`
	Label  *bool            `json:"label" says:"Whether files carry a short label saying which run made them. true when left out."`

	Recipe     string `json:"recipe" says:"A whole recipe as text, instead of the fields above."`
	RecipePath string `json:"recipe_path" says:"The path of a recipe file inside an open folder, instead of the fields above."`

	Folder string `json:"folder" says:"The folder to write into, such as upload-tests, made when it is not there. A path that is not a full one starts in the first open folder. Left out, the files go where the recipe says, or straight into the open folder."`
}

// fileSpec is one target, under the names a recipe has for its keys. Three say
// what they are in words of their own, because the reference sends its reader to
// a command or to a page, and an assistant has neither.
type fileSpec struct {
	ID         string           `json:"id" need:"" key:"targets.id"`
	Format     string           `json:"format" need:"" key:"targets.format" says:"The format of the files, by its id, such as pdf or png. list_catalog lists them."`
	Count      loose            `json:"count" key:"targets.count"`
	Size       loose            `json:"size" key:"targets.size"`
	SizeRange  loose            `json:"size-range" key:"targets.size-range"`
	Boundary   loose            `json:"boundary" key:"targets.boundary"`
	Name       string           `json:"name" key:"targets.name"`
	SendAs     string           `json:"send-as" key:"targets.send-as"`
	Properties map[string]loose `json:"properties" key:"targets.properties" says:"The settings of the format, by name, such as pages for a pdf or width and height for a picture. describe lists them."`
	Contains   []contentSpec    `json:"contains" key:"targets.contains"`
	Damage     []damageSpec     `json:"damage" key:"targets.damage" says:"Ways to break the files on purpose, applied in the order listed. Each one is a type with its settings, or its id alone. list_catalog lists them."`
	Expected   *expectedSpec    `json:"expected" key:"targets.expected"`
	Group      string           `json:"group" key:"targets.group"`
	Purpose    string           `json:"purpose" key:"targets.purpose"`
}

type contentSpec struct {
	Format string `json:"format" need:"" says:"The format of the files inside, by its id."`
	Count  loose  `json:"count" says:"How many of them. 1 when left out."`
	Size   loose  `json:"size" says:"The size of each, such as 20kb."`
}

type damageSpec struct {
	Type     string           `json:"type" need:"" says:"The id of a damage, such as zero-head."`
	Settings map[string]loose `json:"settings" says:"The settings of the damage, by name. describe lists them."`
}

func (d *damageSpec) short(word string) { d.Type = word }

type expectedSpec struct {
	Outcome string `json:"outcome" need:"" says:"accept, reject, sanitize or unspecified."`
	Reason  string `json:"reason" says:"Why, one of the reasons list_catalog gives."`
}

func (e *expectedSpec) short(word string) { e.Outcome = word }

// draft is the entry as the recipe package takes one from a screen: text, none
// of it judged yet.
func (f fileSpec) draft() recipe.TargetDraft {
	t := recipe.TargetDraft{
		ID: f.ID, Format: f.Format, Count: string(f.Count), Name: f.Name, Group: f.Group, Purpose: f.Purpose, SendAs: f.SendAs,
		Size: string(f.Size), SizeRange: string(f.SizeRange), Boundary: string(f.Boundary),
		Properties: texts(f.Properties),
	}
	if f.Expected != nil {
		t.Expected, t.ExpectedReason = f.Expected.Outcome, f.Expected.Reason
	}
	if f.Contains != nil {
		// Kept apart from nothing said: an empty list is an archive that holds
		// nothing.
		t.Contains = []recipe.ContentDraft{}
	}
	for _, c := range f.Contains {
		t.Contains = append(t.Contains, recipe.ContentDraft{Format: c.Format, Count: string(c.Count), Size: string(c.Size)})
	}
	for _, d := range f.Damage {
		t.Damage = append(t.Damage, recipe.DamageDraft{Type: d.Type, Values: texts(d.Settings)})
	}
	return t
}

func texts(in map[string]loose) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for name, value := range in {
		out[name] = string(value)
	}
	return out
}

// recipeOf is the recipe a request stands for, as a plan nobody has asked the
// disk about yet.
func (c *call) recipeOf(in planInput) (*plan, error) {
	described := len(in.Files) > 0 || in.Preset != ""
	given := 0
	for _, is := range []bool{described, in.Recipe != "", in.RecipePath != ""} {
		if is {
			given++
		}
	}
	switch {
	case given == 0:
		return nil, errors.New("nothing says what to make. Give files, preset, recipe or recipe_path. list_catalog names every format and preset")
	case given > 1:
		return nil, errors.New("files or preset, recipe and recipe_path each say what to make, so only one of the three can be given")
	case !described && (len(in.With) > 0 || in.Seed != "" || in.Label != nil):
		return nil, errors.New("with, seed and label belong to files and preset. A recipe holds its own, so change them there")
	case in.Preset == "" && len(in.With) > 0:
		return nil, errors.New("with holds the parameters of a preset and no preset was given. Give preset, or leave with out")
	case in.Recipe != "":
		return &plan{text: []byte(in.Recipe), name: "the recipe", folder: in.Folder, sent: true}, nil
	case in.RecipePath != "":
		path, err := c.place(in.RecipePath)
		if err != nil {
			return nil, err
		}
		text, err := recipe.ReadRegularFile(path)
		return &plan{text: text, name: in.RecipePath, folder: in.Folder}, err
	}
	text, err := c.compose(in)
	return &plan{text: text, name: "the request", folder: in.Folder, composed: true}, err
}

// compose writes the recipe of a request made of files and a preset.
//
// It names the folder from the open one it is in and with slashes, so the recipe
// says the same on another computer and carries no path of this one.
func (c *call) compose(in planInput) ([]byte, error) {
	d := recipe.Document{Seed: string(in.Seed), Label: in.Label, Extends: in.Preset, With: texts(in.With), OutDir: in.Folder}
	if in.Folder != "" && !c.nowhere() {
		full, err := c.place(in.Folder)
		if err != nil {
			return nil, err
		}
		_, inside, _ := folders(c.set.Folders).holding(full)
		d.OutDir = filepath.ToSlash(inside)
	}
	for _, f := range in.Files {
		d.Targets = append(d.Targets, f.draft())
	}
	return recipe.Compose(d)
}
