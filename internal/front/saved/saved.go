// Package saved is a set in a file of its own, which the command line reads as well: how one
// is written, how one is read back, and what it is called until somebody names it.
package saved

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// Ending is what the name of such a file ends with.
const Ending = ".yaml"

// Patterns are the names of files that may hold a set.
var Patterns = []string{"*" + Ending, "*.yml"}

// about says to whoever finds the file what it is for.
const about = `# A set of test files, made with Testing Files Generator.
# In its window: Open a saved set.
# In a terminal: tfg generate FILE --out FOLDER

`

// Keep writes the settings of a screen into a file, whole or not at all, in place of one that
// is there. They make a run: what makes none could not be opened again.
//
// The folder for the files is written only when it stands in the folder of the file, and from
// there. Any other is a path of this computer, which nobody else has. inside says whether the
// file holds it.
//
// It waits for the disk, so it runs beside a screen.
func Keep(path string, doc recipe.Document) (inside bool, err error) {
	doc.OutDir, inside = under(filepath.Dir(path), doc.OutDir)
	src, err := recipe.Compose(doc)
	if err != nil {
		return false, err
	}
	return inside, core.ReplaceFile(path, append([]byte(about), src...))
}

// under is a folder as somebody in another one would write it, or nothing when it does not
// stand in there.
func under(folder, out string) (string, bool) {
	whole, err := filepath.Abs(out)
	if err != nil || out == "" {
		return "", false
	}
	from, err := filepath.Rel(folder, whole)
	if err != nil || !filepath.IsLocal(from) {
		return "", false
	}
	if from == "." {
		return from, true
	}
	return "./" + filepath.ToSlash(from), true
}

// Text is a set as text that opens again. Settings that make no recipe have none, such as a
// number that is half typed. It asks the rules of a preset, which take a moment.
func Text(doc recipe.Document) (string, error) {
	src, err := recipe.Compose(doc)
	if err != nil {
		return "", err
	}
	_, err = OpenText(string(src))
	return string(src), err
}

// Opened is what such a file holds: a preset with what was set in it, or a set.
type Opened struct {
	Readymade *state.Readymade
	Set       *state.Set
}

// Open reads such a file, or any other recipe, into the boxes of a screen. A folder that is
// written from somewhere is taken from where the file is: a window stands in no folder that
// anybody chose.
//
// It waits for the disk and for the rules of a preset, so it runs beside a screen.
func Open(path string) (Opened, error) {
	src, err := recipe.ReadRegularFile(path)
	if err != nil {
		return Opened{}, err
	}
	return opened(src, filepath.Base(path), func(folder string) string { return filepath.Join(filepath.Dir(path), folder) })
}

// OpenText is the same for a set this program keeps as text. Such text stands in no folder,
// so one that is written from somewhere is none.
func OpenText(src string) (Opened, error) {
	return opened([]byte(src), "The set", func(string) string { return "" })
}

// opened reads a recipe into the boxes of a screen. name is what its mistakes are told
// under, and whole makes a whole path of a folder that is written from somewhere.
func opened(src []byte, name string, whole func(folder string) string) (Opened, error) {
	doc, err := preset.OpenRecipe(src, name)
	if err != nil {
		return Opened{}, err
	}
	if doc.OutDir != "" && !filepath.IsAbs(doc.OutDir) {
		doc.OutDir = whole(doc.OutDir)
	}
	out := Opened{}
	if state.ReadymadeAlone(doc) {
		out.Readymade, err = state.OpenReadymade(doc)
	} else {
		out.Set, err = state.OpenSet(doc)
	}
	return out, err
}

// mostNamed is how many formats the name of a file holds before it says nothing.
const mostNamed = 3

// Name is what the file of a set is called until somebody gives it another name: after the
// preset, or after its formats. Windows shows a name without its ending, where pdf alone
// would look like a PDF.
func Name(doc recipe.Document) string {
	if doc.Extends != "" {
		return doc.Extends + Ending
	}
	var formats []string
	for _, t := range doc.Targets {
		if !slices.Contains(formats, t.Format) {
			formats = append(formats, t.Format)
		}
	}
	if len(formats) == 0 || len(formats) > mostNamed {
		return "test-files" + Ending
	}
	return strings.Join(formats, "-") + "-set" + Ending
}
