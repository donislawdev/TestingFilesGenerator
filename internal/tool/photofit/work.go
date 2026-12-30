package photofit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sync"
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
	// into is where the first of them went.
	into atomic.Pointer[string]
	// refused is why a copy could not be written, by the place it was to go. The
	// next photo for that place would meet the same, and is not worked on.
	refused sync.Map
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
}

func newWork(want asked, found *find, room int64, tell tool.Progress) *work {
	w := &work{want: want, found: found, tell: tell, workers: max(min(runtime.GOMAXPROCS(0), len(found.jobs)), 1)}
	w.threads = max(runtime.GOMAXPROCS(0)/w.workers, 1)
	w.room = newRoom(room)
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
	done, err := audit.InOrderBy(ctx, w.workers, len(jobs), func(i int, _ []byte) outcome {
		out := w.one(ctx, jobs[i])
		out.photo, out.into = jobs[i].path, jobs[i].place()
		if made := jobs[i].folder; made != nil && out.newFile != "" {
			out.into = made.path
		}
		tally.Add(jobs[i].size)
		return out
	})
	if err != nil {
		if n := w.written.Load(); n > 0 {
			return nil, &StoppedError{Written: n, Into: w.madeIn(), Err: err}
		}
		return nil, err
	}
	return done, w.nowhere(done)
}

// nowhere is the refusal of a run whose copies could not be written to any of the
// places they were for. With another place that took them, or had nothing to
// take, it is a remark about each photo instead.
func (w *work) nowhere(done []outcome) error {
	var first *NotWrittenError
	for i, j := range w.found.jobs {
		if _, no := w.refused.Load(j.place()); !no {
			return nil
		}
		if first == nil {
			errors.As(done[i].why, &first)
		}
	}
	if first == nil {
		return nil
	}
	return &CannotWriteError{Written: w.written.Load(), Into: w.madeIn(), Err: first.Err}
}

// madeIn is the folder to look for the new files in, or nothing before there is one.
func (w *work) madeIn() string {
	if into := w.into.Load(); into != nil {
		return *into
	}
	return ""
}

func (w *work) one(ctx context.Context, j job) outcome {
	if why, no := w.refused.Load(j.place()); no {
		return outcome{why: why.(error)}
	}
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
	need := info.Size() + w.takes(kind, large)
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
	out := outcome{was: kind, had: pixels{size.Dx(), size.Dy()}, before: int64(len(data))}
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

// watched is a file that remembers what stopped the reading of it. Half of the
// decoders answer a disk that failed, or a program holding the file, with words of
// their own about a damaged picture, and nothing is wrong with the picture.
type watched struct {
	f      *os.File
	failed error
}

func (w *watched) Read(p []byte) (int, error) { return w.saw(w.f.Read(p)) }

// ReadAt spares a TIFF, whose size stands anywhere in the file, being held whole.
func (w *watched) ReadAt(p []byte, at int64) (int, error) { return w.saw(w.f.ReadAt(p, at)) }

func (w *watched) saw(n int, err error) (int, error) {
	if err != nil && !errors.Is(err, io.EOF) && w.failed == nil {
		w.failed = err
	}
	return n, err
}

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
	from := &watched{f: f}
	w, h, err := picture.SizeOf(kind, from)
	if err != nil && from.failed != nil {
		return "", pixels{}, from.failed
	}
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
	// holdsColours is what counting the colours of a photo takes however small it
	// is: twenty megabytes of tables for the count and eight for the nearest of a
	// palette.
	holdsColours = 28 << 20
)

// takes is how much memory a photo is counted with beside its file.
func (w *work) takes(kind picture.Kind, large pixels) int64 {
	to := w.want.saveAs
	if to == saveSame {
		to = string(kind)
	}
	switch {
	case to == string(picture.JXL):
		return large.count() * holdsJXL
	case kind == picture.JPG && to == string(picture.JPG):
		return large.count() * holdsJPG
	}
	return large.count()*holdsOther + holdsColours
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
	if out.why = w.cannotBe(out.kind, p, max(nw, nh)); out.why != nil {
		return
	}
	nw, nh = within(nw, nh, mostSide)
	s := &search{way: wayOf(p, out.kind, w.threads), want: w.want, w: nw, h: nh, began: resized, size: size}
	made, err := s.best(ctx)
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
	if out.newFile, err = w.write(j, out.kind, made.file); err != nil {
		out.why = w.notWritten(j, err)
	}
}

// cannotBe is why a photo cannot be written as a kind of file whatever is tried.
func (w *work) cannotBe(kind picture.Kind, p *picture.Photo, side int) error {
	if len(p.Profile) > 0 && (kind == picture.AVIF || kind == picture.JXL) {
		return &KeepsNoProfileError{Kind: kind}
	}
	if side > mostSide && w.want.keep {
		return &TooLongError{Side: side}
	}
	return nil
}

// notWritten is what is said about a copy the disk did not take. The photos after
// it for the same place are left alone, unless it was the name of this one.
func (w *work) notWritten(j job, err error) error {
	why := &NotWrittenError{Err: err}
	if !core.NameRefused(err) {
		w.refused.Store(j.place(), why)
	}
	return why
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

// made is the folder a run makes in another for the photos of it, once there is
// something to put there.
type made struct {
	in   string
	once sync.Once
	path string
	err  error
}

// ready is the folder, made the first time it is asked for.
func (m *made) ready() (string, error) {
	m.once.Do(func() { m.path, m.err = newFolder(m.in) })
	return m.path, m.err
}

// newFolder makes a folder under the first of its names that is free. Made
// rather than found: a folder that was there before may hold something else, or
// be a link to somewhere else.
func newFolder(in string) (string, error) {
	for n := 1; n <= mostNames; n++ {
		at := filepath.Join(in, numbered(madeFolder, n))
		if err := os.Mkdir(at, 0o777); !errors.Is(err, fs.ErrExist) {
			return at, err
		}
	}
	return "", &NoNameError{Path: filepath.Join(in, madeFolder)}
}

// endings are how a photo of each kind may already be called.
var endings = map[picture.Kind]map[string]bool{
	picture.JPG: {"jpg": true, "jpeg": true, "jpe": true, "jfif": true},
	picture.PNG: {"png": true}, picture.AVIF: {"avif": true}, picture.JXL: {"jxl": true},
}

// written is every ending a copy may get.
var written = func() map[string]bool {
	out := map[string]bool{}
	for _, of := range endings {
		maps.Copy(out, of)
	}
	return out
}()

// write puts a copy on the disk under the first name that is free. The ending is
// the one the photo had when it fits the kind, so IMG_1.JPG stays a JPG in
// capitals.
func (w *work) write(j job, kind picture.Kind, file []byte) (string, error) {
	ending := "." + string(kind)
	if had := filepath.Ext(j.path); endings[kind][endingOf(j.path)] {
		ending = had
	}
	to, place := j.to, filepath.Dir(j.path)
	if j.folder != nil {
		in, err := j.folder.ready()
		if err != nil {
			return "", err
		}
		to, place = filepath.Join(in, j.to), in
		if err := os.MkdirAll(filepath.Dir(to), 0o777); err != nil {
			return "", err
		}
	}
	for n := 1; n <= mostNames; n++ {
		name := numbered(to, n) + ending
		_, err := core.WriteNewFrom(name, 0o666, func(to io.Writer) error {
			_, err := io.Copy(to, bytes.NewReader(file))
			return err
		})
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		w.into.CompareAndSwap(nil, &place)
		w.written.Add(1)
		return name, nil
	}
	return "", &NoNameError{Path: to + ending}
}
