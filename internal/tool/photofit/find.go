package photofit

import (
	"context"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// Finding the photos, and deciding where each new one goes.
//
// A photo named on its own gets its copy beside it, IMG_1-smaller.jpg. The
// photos of a folder get a folder inside it, smaller, with the same names in the
// same folders. Inside rather than beside, because an assistant is let into the
// folder it was given and nowhere else, and because it is the first thing
// somebody sees who opens that folder.

const (
	suffix     = "-smaller"
	madeFolder = "smaller"
	// mostNames is how many numbered names are tried before giving up.
	mostNames = 10000
)

// madeEarlier is the name of a folder this tool makes.
var madeEarlier = regexp.MustCompile(`^` + madeFolder + `(-\d+)?$`)

// job is one photo to make smaller.
type job struct {
	path string
	size int64
	// to is where the copy goes, without its ending: in the folder made for it,
	// or whole for a photo named on its own, which has no such folder.
	to     string
	folder *made
}

// place is what a refusal to write is about: the folder looked through, or the
// one a photo named on its own is in.
func (j job) place() string {
	if j.folder != nil {
		return j.folder.in
	}
	return filepath.Dir(j.path)
}

// find is what the paths given lead to.
type find struct {
	tell tool.Progress

	jobs []job
	// first is the folder of the first thing given, to show when nothing was
	// made.
	first string
	// left out, by why.
	twice, madeBefore    []string
	hidden, links, cloud int
	failed               []failure
	looked               int
}

// failure is a photo no copy was made of, and why.
type failure struct {
	path string
	why  error
}

// photoEndings are the endings a photo in a folder is known by. A file named on
// its own is read whatever it is called.
var photoEndings = func() map[string]bool {
	out := map[string]bool{}
	for _, e := range strings.Fields("jpg jpeg jpe jfif png gif bmp tif tiff webp avif jxl heic heif") {
		out[e] = true
	}
	return out
}()

func endingOf(name string) string { return strings.ToLower(strings.TrimPrefix(path.Ext(name), ".")) }

func (f *find) all(ctx context.Context, named []string) error {
	places, twice, err := tool.Places(named)
	if err != nil {
		return err
	}
	f.twice = twice
	if len(places) > 0 {
		f.first = folderOf(places[0])
	}
	for _, p := range places {
		if !p.Info.IsDir() {
			f.jobs = append(f.jobs, job{path: p.Named, size: p.Info.Size()})
			continue
		}
		if err := f.through(ctx, p); err != nil {
			return err
		}
	}
	f.name()
	return nil
}

// folderOf is the folder somebody named, or the one the file they named is in.
func folderOf(p tool.Place) string {
	if p.Info.IsDir() {
		return p.Named
	}
	return filepath.Dir(p.Named)
}

// through takes in the photos of a folder.
func (f *find) through(ctx context.Context, p tool.Place) error {
	folder := &made{in: p.Named}
	return audit.WalkEach(ctx, p.Path, audit.Visitor{
		Each: func(rel string, d fs.DirEntry) bool {
			if f.passes(p, rel, d) {
				return false
			}
			if d.IsDir() {
				return true
			}
			f.takeIn(p, folder, rel, d)
			return false
		},
		Unread: func(rel string, err error) {
			f.failed = append(f.failed, failure{filepath.Join(p.Named, filepath.FromSlash(rel)), err})
		},
	})
}

// passes says whether a name is left out before anything is asked about it.
func (f *find) passes(p tool.Place, rel string, d fs.DirEntry) bool {
	if d.IsDir() && madeEarlier.MatchString(path.Base(rel)) {
		f.madeBefore = append(f.madeBefore, filepath.Join(p.Named, rel))
		return true
	}
	if !d.IsDir() && !photoEndings[endingOf(rel)] {
		return true
	}
	if core.Hidden(d) {
		f.hidden++
		return true
	}
	return false
}

func (f *find) takeIn(p tool.Place, folder *made, rel string, d fs.DirEntry) {
	where := filepath.Join(p.Named, filepath.FromSlash(rel))
	if !d.Type().IsRegular() {
		f.links++
		return
	}
	info, err := d.Info()
	if err != nil {
		f.failed = append(f.failed, failure{where, err})
		return
	}
	if core.CloudOnly(info) {
		f.cloud++
		return
	}
	f.jobs = append(f.jobs, job{path: where, size: info.Size(), to: filepath.FromSlash(rel), folder: folder})
	if f.looked++; f.looked%tellEvery == 0 {
		f.tell(int64(f.looked), 0)
	}
}

// tellEvery is how many photos are found between two words about it.
const tellEvery = 100

// name settles what every copy is called. Two photos that differ in their ending
// alone, IMG_1.jpg and IMG_1.png, may both become a JPG, so both keep the ending
// they had as part of the name. So does IMG_1.png beside a folder somebody called
// IMG_1.jpg, which is made anew under that name.
func (f *find) name() {
	shared := map[string]int{}
	for i := range f.jobs {
		j := &f.jobs[i]
		if j.folder == nil {
			j.to = j.path
		}
		for _, in := range j.foldersLikePhotos() {
			shared[j.folded(stemOf(in))]++
		}
		j.to = stemOf(j.to)
		shared[j.folded(j.to)]++
	}
	taken := map[string]bool{}
	for i := range f.jobs {
		j := &f.jobs[i]
		name := j.to
		if shared[j.folded(name)] > 1 {
			name += "-" + endingOf(j.path)
		}
		if j.folder == nil {
			name += suffix
		}
		// A photo called IMG_1-jpg may be there as well.
		n := 1
		for j.to = name; taken[j.folded(j.to)]; j.to = numbered(name, n) {
			n++
		}
		taken[j.folded(j.to)] = true
	}
}

// foldersLikePhotos is the folders a copy goes into whose names end like a
// photo.
func (j job) foldersLikePhotos() []string {
	var out []string
	if j.folder == nil {
		return nil
	}
	for in := filepath.Dir(j.to); in != "."; in = filepath.Dir(in) {
		if written[endingOf(in)] {
			out = append(out, in)
		}
	}
	return out
}

// folded is a name in the folder it goes to, the way a disk compares names that
// takes capitals for the same.
func (j job) folded(name string) string { return strings.ToLower(filepath.Join(j.place(), name)) }

// stemOf is a path without its ending. A name that begins with its only dot has
// none.
func stemOf(name string) string {
	if ending := filepath.Ext(name); filepath.Base(name) != ending {
		return strings.TrimSuffix(name, ending)
	}
	return name
}

// numbered is a name, and from the second on the name with a number.
func numbered(name string, n int) string {
	if n < 2 {
		return name
	}
	return name + "-" + strconv.Itoa(n)
}
