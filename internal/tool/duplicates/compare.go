package duplicates

import (
	"cmp"
	"context"
	"crypto/sha256"
	"io"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// content is what tells one content from another: the sha256 of every byte.
type content [sha256.Size]byte

// sums is the content of each file that has a copy of its size and its ends. A
// list and the place of each file in it, rather than a map: at a million files
// the map was twice the size of what it held.
type sums struct {
	// at is one more than the place of each file in known, and nought for a file
	// without a sum.
	at    []int32
	known []content
}

func (s *sums) put(file int32, sum content) {
	s.known = append(s.known, sum)
	s.at[file] = int32(len(s.known))
}

func (s *sums) of(file int32) (content, bool) {
	if s.at[file] == 0 {
		return content{}, false
	}
	return s.known[s.at[file]-1], true
}

// edge is how much is read off each end of a large file before the whole of
// it is. Two films of one size nearly always differ in the first kilobytes,
// and 128 KB instead of 4 GB is what makes looking through a folder of films
// take a minute rather than an hour.
const edge = 64 << 10

// ends is whether a file is first read at its ends alone.
func (f file) ends() bool { return f.size > 2*edge }

// reading is what one file came to when it was read.
type reading struct {
	at    int32
	sum   content
	id    core.FileID
	names uint64
	// changed is when the file was changed, as the open file says. A listing on
	// Windows may still have the date from before for a file of several names.
	changed int64
	err     error
}

// compare finds out which files have the same content. Only files of one size
// can, so nothing else is opened. Of those, a large one is read at both ends
// first and whole only when another agrees with it there.
func (l *look) compare(ctx context.Context) error {
	pass := &pass{look: l, readers: l.readers()}
	first := l.ofOneSize()
	for _, at := range first {
		pass.expect += min(l.files[at].size, 2*edge)
	}
	pass.tally = audit.NewTally(func(done int64) { l.tell(done, pass.expect) })
	read, err := pass.over(ctx, first, false)
	if err != nil {
		return err
	}
	l.sums = sums{at: make([]int32, len(l.files))}
	read = l.oneNameEach(read)
	again := agreeing(l.files, read)
	for _, r := range read {
		if r.err == nil && !l.files[r.at].ends() {
			l.sums.put(r.at, r.sum)
		}
	}
	for _, at := range again {
		pass.expect += l.files[at].size
	}
	whole, err := pass.over(ctx, again, true)
	if err != nil {
		return err
	}
	for _, r := range whole {
		if r.err == nil {
			l.sums.put(r.at, r.sum)
		}
	}
	return nil
}

// readers is how many files are read at once: as few as the slowest of the
// disks the folders are on can take.
func (l *look) readers() int {
	most := core.ReadersFor(l.roots[0].dir)
	for _, r := range l.roots[1:] {
		most = min(most, core.ReadersFor(r.dir))
	}
	return most
}

// ofOneSize is every file that shares its size with another, in the order the
// folders were walked - which is the order a disk with a moving head reads
// them fastest in.
func (l *look) ofOneSize() []int32 {
	sized := make([]int32, 0, len(l.files))
	for at, f := range l.files {
		if f.size > 0 {
			sized = append(sized, int32(at))
		}
	}
	slices.SortFunc(sized, func(a, b int32) int {
		return cmp.Or(cmp.Compare(l.files[a].size, l.files[b].size), cmp.Compare(a, b))
	})
	var out []int32
	for from := 0; from < len(sized); {
		to := from + 1
		for to < len(sized) && l.files[sized[to]].size == l.files[sized[from]].size {
			to++
		}
		if to-from > 1 {
			out = append(out, sized[from:to]...)
		}
		from = to
	}
	slices.Sort(out)
	return out
}

// agreeing is the large files whose ends another file of the same size shares.
func agreeing(files []file, read []reading) []int32 {
	type ends struct {
		size int64
		sum  content
	}
	shared := map[ends]int{}
	for _, r := range read {
		if r.err == nil && files[r.at].ends() {
			shared[ends{files[r.at].size, r.sum}]++
		}
	}
	var out []int32
	for _, r := range read {
		if r.err == nil && files[r.at].ends() && shared[ends{files[r.at].size, r.sum}] > 1 {
			out = append(out, r.at)
		}
	}
	return out
}

// oneNameEach leaves one name of a file that has several on the disk. The names
// share one content, so removing one of them frees nothing, calling them copies
// would promise room that is not there, and reading each would read one file
// over and over. The name left is marked, because the same goes for it: the
// others keep the content.
func (l *look) oneNameEach(read []reading) []reading {
	seen := map[core.FileID]bool{}
	return slices.DeleteFunc(read, func(r reading) bool {
		if r.err != nil {
			return false
		}
		f := &l.files[r.at]
		f.changed, f.tied = r.changed, r.names > 1
		again := f.tied && seen[r.id]
		if again {
			l.left.sameID++
		}
		seen[r.id] = f.tied
		return again
	})
}

// pass is a set of files being read, several at once, with the progress of it.
type pass struct {
	look    *look
	readers int
	expect  int64
	tally   *audit.Tally
}

// over reads each file, whole or at its ends, and names the ones it could not.
func (p *pass) over(ctx context.Context, files []int32, whole bool) ([]reading, error) {
	read, err := audit.InOrderBy(ctx, p.readers, len(files), func(i int, scratch []byte) reading {
		return p.one(ctx, files[i], whole, scratch)
	})
	if err != nil {
		return nil, err
	}
	for _, r := range read {
		if r.err != nil {
			p.look.left.unread(p.look.filePath(r.at), r.err)
		}
	}
	return read, nil
}

func (p *pass) one(ctx context.Context, at int32, whole bool, scratch []byte) reading {
	want := p.look.files[at]
	out := reading{at: at}
	f, info, err := core.OpenRegular(p.look.filePath(at))
	if err != nil {
		out.err = err
		return out
	}
	defer func() { _ = f.Close() }()
	if info.Size() != want.size {
		out.err = &changedError{}
		return out
	}
	out.changed = info.ModTime().UnixNano()
	if out.id, out.names, out.err = core.NamesOf(f); out.err != nil {
		return out
	}
	h := sha256.New()
	for _, part := range partsOf(want, whole) {
		read, err := audit.HashAtMost(ctx, io.NewSectionReader(f, part.from, part.size), part.size, tallied{h, p.tally}, scratch)
		if err == nil && read != part.size {
			err = &changedError{}
		}
		if err != nil {
			out.err = err
			return out
		}
	}
	after, err := f.Stat()
	switch {
	case err != nil:
		out.err = err
	case after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()):
		out.err = &changedError{}
	}
	h.Sum(out.sum[:0])
	return out
}

// part is a stretch of a file.
type part struct{ from, size int64 }

func partsOf(f file, whole bool) []part {
	if whole || !f.ends() {
		return []part{{0, f.size}}
	}
	return []part{{0, edge}, {f.size - edge, edge}}
}

// tallied is a hash that counts what goes into it.
type tallied struct {
	h     io.Writer
	tally *audit.Tally
}

func (t tallied) Write(b []byte) (int, error) {
	t.tally.Add(int64(len(b)))
	return t.h.Write(b)
}
