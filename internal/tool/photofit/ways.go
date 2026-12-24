package photofit

import (
	"image"

	"github.com/donislawdev/TestingFilesGenerator/internal/picture"
)

// A way is one kind of file a photo can be written as. What a quality is differs
// with the kind - a number from 1 to 100, or how many colours - so each has its
// own levels, from the coarsest to the finest, and the search knows nothing else
// about it.
type way struct {
	kind picture.Kind
	// coarsest is as bad as it gets, and used only when the width and the height
	// have to stay. floor is the coarsest that still looks like the photo: under
	// it a photo of fewer pixels looks better.
	coarsest, floor int
	// top is the finest worth writing.
	top int
	// was is the quality the photo was written at before, or nought.
	was int
	// at is the photo at a size, ready to be written at any level.
	at func(w, h int) sheet
}

// sheet is a photo at one size.
type sheet interface {
	// bytes is how large the file would be at a level, or nearly.
	bytes(level int) (int64, error)
	// file is the file.
	file(level int) ([]byte, error)
	// clean is the coarsest level nobody would tell from the photo, was being
	// the quality it was written at before.
	clean(was int) (int, error)
}

// wayOf is how a photo is written as a kind of file. threads is how many of them
// one photo may use.
func wayOf(p *picture.Photo, kind picture.Kind, threads int) way {
	switch kind {
	case picture.PNG:
		return pngWay(p)
	case picture.AVIF, picture.JXL:
		return codecWay(p, kind, threads)
	default:
		return jpgWay(p)
	}
}

// The levels of a JPG are its quality. Looked at on 2026-12-24 at three times
// their size: at 75 a difference has to be searched for, at 65 reflections on
// water fall into squares of colour. Past 92 a file grows by a third for what
// nobody sees.
const (
	jpgFloor = 70
	jpgClean = 75
	jpgBest  = 85
	jpgTop   = 92
	// cleanWorst is how alike the worst twentieth of a photo has to be for
	// jpgClean to be enough.
	cleanWorst = 0.90
)

func jpgWay(p *picture.Photo) way {
	planes := picture.PlanesOf(p.Image, true)
	return way{
		kind: picture.JPG, coarsest: 1, floor: jpgFloor, top: jpgTop, was: p.Quality,
		at: func(w, h int) sheet {
			return &jpgSheet{coefs: picture.Apart(planes.Shrunk(w, h)), profile: p.Profile, tried: map[int]*picture.Trial{}}
		},
	}
}

type jpgSheet struct {
	coefs   *picture.Coefs
	profile []byte
	tried   map[int]*picture.Trial
	last    *picture.Trial
}

func (s *jpgSheet) try(level int) *picture.Trial {
	if t, ok := s.tried[level]; ok {
		return t
	}
	t := s.coefs.Try(picture.TablesFor(level), s.last)
	s.tried[level], s.last = t, t
	return t
}

func (s *jpgSheet) bytes(level int) (int64, error) {
	return s.try(level).Bytes + int64(len(s.profile)), nil
}

func (s *jpgSheet) file(level int) ([]byte, error) {
	return s.coefs.Encode(s.try(level), s.profile), nil
}

// clean never goes finer than the photo was written before, which would spend
// bytes on the marks of the first time. Nor under jpgClean for a photo that was
// written coarser than that: it would lose as much again as it did then. Such a
// copy comes out no smaller, and the photo is left alone.
func (s *jpgSheet) clean(was int) (int, error) {
	low, high := jpgClean, jpgBest
	if was > 0 {
		high = min(max(was, low), high)
	}
	for low < high {
		middle := (low + high) / 2
		if s.try(middle).Worst >= cleanWorst {
			high = middle
		} else {
			low = middle + 1
		}
	}
	return low, nil
}

// The levels of a PNG are how many colours it has, and the last is all of them.
var pngColours = []int{0, 16, 32, 64, 128, 256}

const pngWhole = 6

// pngNear is how far, in steps out of 255, the pixels of a picture in 256
// colours may lie from the photo on the average and still pass for it. Looked at
// on 2026-12-24 at three times their size: at 0.9 the grain in a sky is not to be
// seen, and at 1.25 coloured dots show in whatever is smooth. Drawings and
// windows of programs come to between 0.2 and 0.6.
const pngNear = 1.0

func pngWay(p *picture.Photo) way {
	flat := p.Flat()
	return way{
		kind: picture.PNG, coarsest: 1, floor: 3, top: pngWhole,
		at: func(w, h int) sheet {
			return &pngSheet{m: picture.Shrunk(flat, w, h), profile: p.Profile, made: map[int]image.Image{}, tried: map[int]int64{}}
		},
	}
}

type pngSheet struct {
	m       *image.NRGBA
	profile []byte
	colours *picture.Colours
	made    map[int]image.Image
	tried   map[int]int64
	// far is how far the picture in 256 colours lies from the photo.
	far float64
}

func (s *pngSheet) file(level int) ([]byte, error) {
	return picture.WritePNG(s.in(level), s.profile, false)
}

func (s *pngSheet) bytes(level int) (int64, error) {
	if n, ok := s.tried[level]; ok {
		return n, nil
	}
	b, err := picture.WritePNG(s.in(level), s.profile, true)
	if err != nil {
		return 0, err
	}
	s.tried[level] = int64(len(b))
	return s.tried[level], nil
}

func (s *pngSheet) in(level int) image.Image {
	if s.made[level] == nil {
		s.made[level] = s.make(level)
	}
	return s.made[level]
}

// make is the picture in the colours of a level.
func (s *pngSheet) make(level int) image.Image {
	if level == pngWhole {
		if few := picture.Few(s.m, 256); few != nil {
			return few
		}
		return s.m
	}
	if few := picture.Few(s.m, pngColours[level]); few != nil {
		return few
	}
	if s.colours == nil {
		s.colours = picture.Count(s.m)
	}
	m := s.colours.In(pngColours[level])
	if level == pngWhole-1 {
		s.far = picture.Apartness(s.m, m)
	}
	return m
}

func (s *pngSheet) clean(int) (int, error) {
	if s.in(pngWhole - 1); s.far > pngNear {
		return pngWhole, nil
	}
	return pngWhole - 1, nil
}

// The levels of the two newer kinds are their quality, each put where its worst
// twentieth is as like the photo as that of a JPG: floor beside jpgFloor, and
// clean between jpgClean and jpgBest (tools/probes/photo -levels, four photos and
// two drawings, 2026-12-24). The numbers mean something else for each.
var codecs = map[picture.Kind]struct{ floor, clean, top int }{
	picture.AVIF: {floor: 55, clean: 70, top: 90},
	picture.JXL:  {floor: 70, clean: 85, top: 95},
}

func codecWay(p *picture.Photo, kind picture.Kind, threads int) way {
	flat := p.Flat()
	c := codecs[kind]
	return way{
		kind: kind, coarsest: 1, floor: c.floor, top: c.top,
		at: func(w, h int) sheet {
			return &codecSheet{m: picture.Shrunk(flat, w, h), kind: kind, threads: threads, tried: map[int]int64{}}
		},
	}
}

type codecSheet struct {
	m       *image.NRGBA
	kind    picture.Kind
	threads int
	tried   map[int]int64
}

func (s *codecSheet) bytes(level int) (int64, error) {
	if n, ok := s.tried[level]; ok {
		return n, nil
	}
	b, err := s.write(level, true)
	if err != nil {
		return 0, err
	}
	s.tried[level] = int64(len(b))
	return s.tried[level], nil
}

func (s *codecSheet) file(level int) ([]byte, error) { return s.write(level, false) }

func (s *codecSheet) write(level int, quick bool) ([]byte, error) {
	if s.kind == picture.AVIF {
		return picture.WriteAVIF(s.m, level, s.threads, quick)
	}
	return picture.WriteJXL(s.m, level, s.threads)
}

func (s *codecSheet) clean(int) (int, error) { return codecs[s.kind].clean, nil }
