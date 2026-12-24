package duplicates

import (
	"context"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// look is one run: the folders given, everything found under them, and what
// was left out on the way.
//
// A million files is an ordinary home folder, so a file is held as its name and
// the number of the folder it is in rather than as a whole path.
type look struct {
	want wanted
	tell tool.Progress

	roots   []root
	folders []folder
	files   []file
	left    leftOut

	sums sums
}

// root is one folder given: as it was named, and as it is once the links on
// the way to it are followed.
type root struct{ named, dir string }

// folder is one folder looked through, by the number of the one it is in,
// which is below nought for a folder given.
type folder struct {
	in   int32
	name string
	// partly is a folder in which something was left out or not read, so
	// nobody can say it holds exactly what another one does.
	partly  bool
	files   []int32
	folders []int32
}

// file is one file to compare.
type file struct {
	in int32
	// tied is a file with another name on the disk, which removing this one
	// leaves there with everything in it.
	tied    bool
	name    string
	size    int64
	changed int64
}

// leftOut is what a run did not compare, by why.
type leftOut struct {
	twice                                      []string
	unreadable                                 []tool.Problem
	reasons                                    []core.Said
	looked                                     int
	small, empty, hidden, links, cloud, sameID int
	system, tied                               int
}

func (l *leftOut) unread(where string, why error) {
	l.unreadable = append(l.unreadable, tool.ProblemOf(where, why))
	l.reasons = append(l.reasons, core.Says("duplicates.NotRead", "%s - %v", core.A("Path", where), core.A("Error", tool.Pathless(why))))
}

// start settles which folders are looked through.
func (l *look) start(named []string) error {
	places, twice, err := tool.Places(named)
	if err != nil {
		return err
	}
	l.left.twice = twice
	for _, p := range places {
		if !p.Info.IsDir() {
			return &NotAFolderError{Path: p.Named}
		}
		l.roots = append(l.roots, root{named: p.Named, dir: p.Path})
	}
	return nil
}

// through walks one of the folders given and takes in every file to compare.
func (l *look) through(ctx context.Context, at int) error {
	given := l.enter(-1, l.roots[at].named)
	known := map[string]int32{".": given}
	return audit.WalkEach(ctx, l.roots[at].dir, audit.Visitor{
		Each: func(rel string, d fs.DirEntry) bool {
			in := known[path.Dir(rel)]
			if l.passes(in, d) {
				return false
			}
			if d.IsDir() {
				known[rel] = l.enter(in, d.Name())
				return true
			}
			l.takeIn(in, d)
			return false
		},
		Unread: func(rel string, err error) {
			in, ok := known[rel]
			if !ok {
				in = known[path.Dir(rel)]
			}
			l.folders[in].partly = true
			l.left.unread(l.folderPath(in), err)
		},
	})
}

func (l *look) enter(in int32, name string) int32 {
	at := int32(len(l.folders))
	l.folders = append(l.folders, folder{in: in, name: name})
	if in >= 0 {
		l.folders[in].folders = append(l.folders[in].folders, at)
	}
	return at
}

// passes says whether a name is left out before anything is asked about it.
func (l *look) passes(in int32, d fs.DirEntry) bool {
	if keptBySystem[strings.ToLower(d.Name())] && !d.IsDir() {
		l.left.system++
		return true
	}
	if !l.want.hidden && core.Hidden(d) {
		l.left.hidden++
		l.folders[in].partly = true
		return true
	}
	return false
}

// takeIn sorts one name that is not a folder: a file to compare, or one left
// out and why. A file left out leaves its folder one nobody can call the same
// as another.
func (l *look) takeIn(in int32, d fs.DirEntry) {
	if !d.Type().IsRegular() {
		l.left.links++
		l.folders[in].partly = true
		return
	}
	if !l.want.takes(d.Name()) {
		l.folders[in].partly = true
		return
	}
	info, err := d.Info()
	if err != nil {
		l.folders[in].partly = true
		l.left.unread(filepath.Join(l.folderPath(in), d.Name()), err)
		return
	}
	if core.CloudOnly(info) {
		l.left.cloud++
		l.folders[in].partly = true
		return
	}
	if info.Size() == 0 {
		l.left.empty++
	} else {
		l.left.looked++
	}
	at := int32(len(l.files))
	l.files = append(l.files, file{in: in, name: d.Name(), size: info.Size(), changed: info.ModTime().UnixNano()})
	l.folders[in].files = append(l.folders[in].files, at)
	if len(l.files)%tellEvery == 0 {
		l.tell(int64(len(l.files)), 0)
	}
}

// tellEvery is how many files are found between two words about it.
const tellEvery = 1000

// folderPath is where a folder is, the way the person named the folder given.
func (l *look) folderPath(at int32) string {
	var names []string
	for ; at >= 0; at = l.folders[at].in {
		names = append(names, l.folders[at].name)
	}
	for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
		names[i], names[j] = names[j], names[i]
	}
	return filepath.Join(names...)
}

func (l *look) filePath(at int32) string {
	return filepath.Join(l.folderPath(l.files[at].in), l.files[at].name)
}
