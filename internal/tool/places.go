package tool

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Place is one file or folder an input named, for a tool that takes several.
type Place struct {
	// Named is the path as the person wrote it, and Path the same with the
	// links on the way to it followed.
	Named, Path string
	Info        os.FileInfo
}

// Problem is a file a tool could not work on, as --json has it.
type Problem struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// ProblemOf is a file and why it was not worked on, in English whatever
// language the system answers in.
func ProblemOf(path string, err error) Problem {
	return Problem{Path: path, Error: core.InEnglish(Pathless(err))}
}

func (p Problem) String() string { return p.Path + " - " + p.Error }

// Pathless is an error without the path it names, for a line that says the path
// before it.
func Pathless(err error) error {
	var named *os.PathError
	if errors.As(err, &named) {
		return named.Err
	}
	return err
}

// Places settles what several paths lead to. One given twice, or lying in a
// folder that is given as well, is worked on once and handed back in twice:
// otherwise the same photo would be made smaller two times over, and every file
// would be a copy of itself.
func Places(named []string) (places []Place, twice []string, err error) {
	all := make([]Place, len(named))
	for i, name := range named {
		info, err := os.Stat(name)
		if err != nil {
			return nil, nil, err
		}
		all[i] = Place{Named: name, Path: followed(name), Info: info}
	}
	for i := range all {
		if insideAnother(i, all) {
			twice = append(twice, named[i])
			continue
		}
		places = append(places, all[i])
	}
	return places, twice, nil
}

// followed is a path with the links on the way to it followed, whole, so the
// folders above it can be asked what they are.
func followed(name string) string {
	if resolved, err := filepath.EvalSymlinks(name); err == nil {
		name = resolved
	}
	if whole, err := filepath.Abs(name); err == nil {
		name = whole
	}
	return name
}

// insideAnother says whether a place is one of the others, or lies in one.
// Asked of the disk rather than of the names, because one folder has many
// spellings: another case on Windows and macOS, a short name, a mapped drive.
func insideAnother(at int, all []Place) bool {
	if among(all[at].Info, all[:at]) {
		return true
	}
	below := all[at].Path
	for above := filepath.Dir(below); above != below; below, above = above, filepath.Dir(above) {
		info, err := os.Stat(above)
		if err != nil {
			return false
		}
		if among(info, all[:at]) || among(info, all[at+1:]) {
			return true
		}
	}
	return false // the top of a disk lies in nothing, itself included
}

func among(info os.FileInfo, places []Place) bool {
	return slices.ContainsFunc(places, func(p Place) bool { return os.SameFile(info, p.Info) })
}
