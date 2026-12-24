package photofit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/picture"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// work is one run over the photos found.
type work struct {
	want  asked
	found *find
	tell  tool.Progress

	room    *room
	workers int
	threads int
	written atomic.Int64
}

// outcome is what became of one photo.
type outcome struct {
	photo   string
	newFile string
	// into is the folder to show for it: the one made for the photos of a
	// folder, or the one a photo named on its own is in.
	into          string
	before, after int64
	// had is how large the photo is, and now the copy.
	had, now  pixels
	kind, was picture.Kind
	level     int
	// left is the note a photo is counted under that was left as it is.
	left          string
	shrunk, white bool
	asJPG         bool
	why           error
	// ends is a failure every other photo would meet as well.
	ends bool
}

func newWork(want asked, found *find, tell tool.Progress) *work {
	w := &work{want: want, found: found, tell: tell, workers: max(min(runtime.GOMAXPROCS(0), len(found.jobs)), 1)}
	w.threads = max(runtime.GOMAXPROCS(0)/w.workers, 1)
	w.room = newRoom(core.Memory{}.On(core.MachineMemory).Run)
	return w
}

// through makes a copy of every photo, several at once.
func (w *work) through(ctx context.Context) ([]outcome, error) {
	jobs := w.found.jobs
	var total int64
	for _, j := range jobs {
		total += j.size
	}
	tally := audit.NewTally(func(done int64) { w.tell(done, total) })
	stop, end := context.WithCancelCause(ctx)
	defer end(nil)
	done, err := audit.InOrderBy(stop, w.workers, len(jobs), func(i int, _ []byte) outcome {
		out := w.one(stop, jobs[i])
		out.photo, out.before, out.into = jobs[i].path, jobs[i].size, filepath.Dir(jobs[i].path)
		if made := jobs[i].folder; made != nil {
			out.into = made.path
		}
		if out.ends {
			end(out.why)
		}
		tally.Add(jobs[i].size)
		return out
	})
	if err == nil {
		return done, nil
	}
	if err := ctx.Err(); err != nil {
		if n := w.written.Load(); n > 0 {
			return nil, &StoppedError{Written: n, Err: err}
		}
		return nil, err
	}
	return nil, &CannotWriteError{Written: w.written.Load(), Err: context.Cause(stop)}
}

func (w *work) one(ctx context.Context, j job) outcome {
	f, info, err := core.OpenRegular(j.path)
	if err != nil {
		return outcome{why: err}
	}
	defer func() { _ = f.Close() }()
	if core.CloudOnly(info) {
		return outcome{left: noteCloud}
	}
	kind, large, err := lookAt(f)
	if err != nil {
		return outcome{why: err}
	}
	need := info.Size() + large.count()*w.perPixel(kind)
	if !w.room.take(ctx, need) {
		if ctx.Err() != nil {
			return outcome{why: ctx.Err()}
		}
		return outcome{why: &TooManyPixelsError{W: large.w, H: large.h, Need: need, Room: w.room.all}}
	}
	defer w.room.give(need)
	data, err := wholeOf(f, info.Size())
	if err != nil {
		return outcome{why: err}
	}
	photo, err := picture.Read(kind, data)
	if err != nil {
		return outcome{why: unreadable(kind, err)}
	}
	size := photo.Image.Bounds()
	out := outcome{was: kind, had: pixels{size.Dx(), size.Dy()}}
	w.shrink(ctx, j, photo, int64(len(data)), &out)
	return out
}

// pixels is how large a photo is.
type pixels struct{ w, h int }

func (p pixels) count() int64 { return int64(p.w) * int64(p.h) }

func (p pixels) String() string { return fmt.Sprintf("%d x %d", p.w, p.h) }

// mostSide is the longest side a JPG can have, and most of the others stop
// there or soon after.
const mostSide = 65535

// lookAt says what a file is and how large, from its start alone.
func lookAt(f *os.File) (picture.Kind, pixels, error) {
	head := make([]byte, picture.SniffLen)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", pixels{}, err
	}
	kind := picture.KindOf(head[:n])
	if kind == "" {
		return "", pixels{}, &NotAPhotoError{Empty: n == 0}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", pixels{}, err
	}
	w, h, err := picture.SizeOf(kind, f)
	if err != nil {
		return "", pixels{}, unreadable(kind, err)
	}
	return kind, pixels{w, h}, nil
}

// wholeOf reads a file from its start, and refuses one that grew or shrank since
// it was opened.
func wholeOf(f *os.File, size int64) ([]byte, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(f, data); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil, &ChangedError{}
		}
		return nil, err
	}
	return data, nil
}

// How many bytes a pixel takes on its way through. The most a run was seen to
// hold over a photo of nine million pixels was 14 from JPG to JPG, 21 from PNG and
// to PNG or AVIF, and 47 to JPEG XL (tools/probes/photo/memory.py, 2026-12-24). A
// PNG of 16 bits a colour takes eight more while it is read.
const (
	holdsJPG   = 18
	holdsOther = 32
	holdsJXL   = 60
)

func (w *work) perPixel(kind picture.Kind) int64 {
	to := w.want.saveAs
	if to == saveSame {
		to = string(kind)
	}
	switch {
	case to == string(picture.JXL):
		return holdsJXL
	case kind == picture.JPG && to == string(picture.JPG):
		return holdsJPG
	}
	return holdsOther
}

// kindFor is the kind of file a photo is written as.
func (w *work) kindFor(p *picture.Photo) picture.Kind {
	if w.want.saveAs != saveSame {
		return picture.Kind(w.want.saveAs)
	}
	switch p.Kind {
	case picture.JPG, picture.PNG, picture.AVIF, picture.JXL:
		return p.Kind
	default:
		if p.SeenThrough() || picture.Few(p.Flat(), 256) != nil {
			return picture.PNG
		}
		return picture.JPG
	}
}

// smallEnough is how much of the photo a copy may take and still be worth
// having, when nothing but its size was asked about.
const smallEnough = 0.95

func (w *work) shrink(ctx context.Context, j job, p *picture.Photo, size int64, out *outcome) {
	out.kind = w.kindFor(p)
	nw, nh := within(out.had.w, out.had.h, w.want.longest)
	resized := out.had != pixels{nw, nh}
	// A photo of a kind that is not kept becomes another whatever was asked, so
	// that alone is no reason for a copy which is no smaller.
	changed := resized || w.want.saveAs != saveSame && out.kind != p.Kind
	if w.want.limit > 0 && size <= w.want.limit && !changed {
		out.left = noteFits
		return
	}
	if max(nw, nh) > mostSide {
		if w.want.keep {
			out.why = &TooLongError{Side: max(nw, nh)}
			return
		}
		nw, nh = within(nw, nh, mostSide)
	}
	s := &search{ctx: ctx, way: wayOf(p, out.kind, w.threads), want: w.want, w: nw, h: nh, began: resized, size: size}
	made, err := s.best()
	if err != nil {
		out.why = err
		return
	}
	out.asJPG = out.kind == picture.PNG && !p.SeenThrough() && w.betterAsJPG(p, nw, nh, made)
	if w.want.limit == 0 && !changed && float64(len(made.file)) > smallEnough*float64(size) {
		out.left = noteSmall
		return
	}
	out.now, out.level, out.shrunk = pixels{made.w, made.h}, made.level, made.shrunk
	out.after = int64(len(made.file))
	out.white = out.kind == picture.JPG && p.SeenThrough()
	out.newFile, out.why = w.write(j, out.kind, made.file)
	out.ends = out.why != nil
}

// betterAsJPG says whether a photo that went into a PNG would have done better
// as a JPG: kept its width and height under the limit, or taken less than half
// with nobody able to tell. It is tried and not guessed, since a drawing does
// better as it is.
func (w *work) betterAsJPG(p *picture.Photo, width, height int, made *copyOf) bool {
	level, most := jpgFloor, w.want.limit
	switch {
	case w.want.limit == 0 && made.level == pngWhole:
		level, most = jpgBest, int64(len(made.file))/2
	case !made.shrunk:
		return false
	}
	n, err := jpgWay(p).at(width, height).bytes(level)
	return err == nil && n <= most
}

// endings are how a photo of each kind may already be called.
var endings = map[picture.Kind]map[string]bool{
	picture.JPG: {"jpg": true, "jpeg": true, "jpe": true, "jfif": true},
	picture.PNG: {"png": true}, picture.AVIF: {"avif": true}, picture.JXL: {"jxl": true},
}

// write puts a copy on the disk under the first name that is free. The ending is
// the one the photo had when it fits the kind, so IMG_1.JPG stays a JPG in
// capitals.
func (w *work) write(j job, kind picture.Kind, file []byte) (string, error) {
	ending := "." + string(kind)
	if had := filepath.Ext(j.path); endings[kind][endingOf(j.path)] {
		ending = had
	}
	if j.folder != nil {
		if err := os.MkdirAll(filepath.Dir(j.to), 0o777); err != nil {
			return "", err
		}
	}
	for n := 1; n <= mostNames; n++ {
		name := numbered(j.to, n) + ending
		_, err := core.WriteNewFrom(name, 0o666, func(to io.Writer) error {
			_, err := io.Copy(to, bytes.NewReader(file))
			return err
		})
		if j.numbered && errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		w.written.Add(1)
		return name, nil
	}
	return "", &NoNameError{Path: j.to + ending}
}
