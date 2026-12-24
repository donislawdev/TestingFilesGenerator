package duplicates

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"slices"
)

// Whole folders that are the same.
//
// A copy of a folder of holiday photos is two thousand files that each have a
// copy, and an answer of two thousand groups is one nobody reads. So a folder
// holding exactly what another one holds - the same names, the same content,
// all the way down - is one row, and the files the row accounts for are not
// listed again under it.

// group is one thing that is there more than once: a file or a whole folder.
type group struct {
	folder bool
	size   int64
	files  int
	sum    content
	// copies are where it is, the oldest first.
	copies []place
}

// place is one copy: the number of the file or the folder, and when it was
// changed - for a folder, the newest of the files in it.
type place struct {
	at      int32
	changed int64
	// deep is how many folders it is in, below the one given.
	deep int
	// frees is what removing it gives back, which is nothing for a file with
	// another name somewhere.
	frees int64
}

// oldestFirst puts the copies of a group in the order they are shown, and the
// first of them is the one counted as kept. Copying a file keeps its date on
// most systems, so of two with one date the one nearer the top comes first:
// photos rather than backup/old/photos.
func oldestFirst(copies []place) []place {
	slices.SortStableFunc(copies, func(a, b place) int {
		return cmp.Or(cmp.Compare(a.changed, b.changed), cmp.Compare(a.deep, b.deep))
	})
	return copies
}

func depth(folders []folder, of int32) int {
	deep := 0
	for at := folders[of].in; at >= 0; at = folders[at].in {
		deep++
	}
	return deep
}

// free is the room there is to win by removing every copy but the first.
func (g group) free() int64 {
	var sum int64
	for _, c := range g.copies[1:] {
		sum += c.frees
	}
	return sum
}

// tied is how many copies beside the first give back less than their size.
func (g group) tied() int {
	n := 0
	for _, c := range g.copies[1:] {
		if c.frees < g.size {
			n++
		}
	}
	return n
}

func (f file) frees() int64 {
	if f.tied {
		return 0
	}
	return f.size
}

// inside is what one folder holds, all the way down.
type inside struct {
	// same is false for a folder nobody can compare: something in it was left
	// out, or a file in it has no copy anywhere.
	same bool
	sum  content
	size int64
	// frees is the part of the size that removing the folder gives back.
	frees   int64
	files   int
	entries int
	changed int64
}

// answer is every group of at least so many bytes, the ones that take the most
// room first. Smaller ones are counted and dropped here rather than before the
// comparison: a file nobody compared would make a folder differ from its copy,
// and asking for less would then show more.
func (l *look) answer(least int64) []group {
	held := l.insides()
	out, spare := l.sameFolders(held)
	out = append(out, l.sameFiles(spare)...)
	out = slices.DeleteFunc(out, func(g group) bool {
		if g.size < least {
			l.left.small += len(g.copies)
		}
		return g.size < least
	})
	slices.SortStableFunc(out, func(a, b group) int {
		return cmp.Or(cmp.Compare(b.free(), a.free()), cmp.Compare(a.copies[0].at, b.copies[0].at))
	})
	return out
}

// insides works out what every folder holds. A folder is entered after the one
// it is in, so going backwards each folder is reached with everything in it
// already known.
func (l *look) insides() []inside {
	held := make([]inside, len(l.folders))
	for at := len(l.folders) - 1; at >= 0; at-- {
		held[at] = l.insideOf(l.folders[at], held)
	}
	return held
}

func (l *look) insideOf(f folder, held []inside) inside {
	out := inside{same: !f.partly, entries: len(f.files) + len(f.folders)}
	h := sha256.New()
	add := func(kind, name string, sum content) {
		_, _ = h.Write([]byte(kind + name + "\x00")) // a hash never refuses a write
		_, _ = h.Write(sum[:])
	}
	for _, at := range f.files {
		sum, copied := l.sums.of(at)
		out.same = out.same && (copied || l.files[at].size == 0)
		out.size += l.files[at].size
		out.frees += l.files[at].frees()
		out.files++
		out.changed = max(out.changed, l.files[at].changed)
		add("f", l.files[at].name, sum)
	}
	for _, at := range f.folders {
		in := held[at]
		out.same = out.same && in.same
		out.size += in.size
		out.frees += in.frees
		out.files += in.files
		out.entries += in.entries
		out.changed = max(out.changed, in.changed)
		add("d", l.folders[at].name, in.sum)
	}
	h.Sum(out.sum[:0])
	return out
}

// sameFolders is a group for each folder that is there more than once, and
// which folders are the copies: everything under one of those is accounted for
// by its row.
//
// The larger folders are taken first, because a folder holds more than any
// folder in it. So by the time a folder is reached, whether it lies in a copy
// is settled, and only the topmost of two equal trees gets a row.
func (l *look) sameFolders(held []inside) ([]group, []bool) {
	alike := map[content][]int32{}
	for at, h := range held {
		if h.same && h.size > 0 {
			alike[h.sum] = append(alike[h.sum], int32(at))
		}
	}
	var sets [][]int32
	for _, set := range alike {
		if len(set) > 1 {
			sets = append(sets, set)
		}
	}
	slices.SortFunc(sets, func(a, b []int32) int {
		return cmp.Or(cmp.Compare(held[b[0]].entries, held[a[0]].entries), cmp.Compare(a[0], b[0]))
	})
	spare := make([]bool, len(l.folders))
	var out []group
	for _, set := range sets {
		set = slices.DeleteFunc(set, func(at int32) bool { return lies(l.folders, at, spare) })
		if len(set) < 2 {
			continue
		}
		copies := make([]place, 0, len(set))
		for _, at := range set {
			copies = append(copies, place{at, held[at].changed, depth(l.folders, at), held[at].frees})
		}
		copies = oldestFirst(copies)
		for _, c := range copies[1:] {
			spare[c.at] = true
		}
		h := held[set[0]]
		out = append(out, group{folder: true, size: h.size, files: h.files, sum: h.sum, copies: copies})
	}
	return out, spare
}

// lies says whether a folder is one of the copies or lies in one.
func lies(folders []folder, at int32, spare []bool) bool {
	for ; at >= 0; at = folders[at].in {
		if spare[at] {
			return true
		}
	}
	return false
}

// sameFiles is a group for each file that is there more than once, without the
// files a row of a folder already accounts for. One of each always stays: a
// copied folder has its first one, and the same files are in that.
func (l *look) sameFiles(spare []bool) []group {
	all := make([]summed, 0, len(l.sums.known))
	for at := range l.files {
		if sum, ok := l.sums.of(int32(at)); ok && !lies(l.folders, l.files[at].in, spare) {
			all = append(all, summed{int32(at), sum})
		}
	}
	// Two files of one content have one size, so the content alone settles it.
	slices.SortFunc(all, func(a, b summed) int {
		return cmp.Or(bytes.Compare(a.sum[:], b.sum[:]), cmp.Compare(a.at, b.at))
	})
	var out []group
	for from := 0; from < len(all); {
		to := from + 1
		for to < len(all) && all[to].sum == all[from].sum {
			to++
		}
		if to-from > 1 {
			out = append(out, l.copiesOf(all[from:to]))
		}
		from = to
	}
	return out
}

// summed is a file and what its content came to.
type summed struct {
	at  int32
	sum content
}

// copiesOf is the group files of one content make.
func (l *look) copiesOf(files []summed) group {
	copies := make([]place, 0, len(files))
	for _, s := range files {
		f := l.files[s.at]
		copies = append(copies, place{s.at, f.changed, depth(l.folders, f.in), f.frees()})
	}
	return group{size: l.files[files[0].at].size, files: 1, sum: files[0].sum, copies: oldestFirst(copies)}
}
