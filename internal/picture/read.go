package picture

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"

	"github.com/gen2brain/gav1d/avif"
	"github.com/gen2brain/jxl"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

// Photo is a picture the way it is meant to be seen: upright, and in the
// colours of an ordinary screen.
type Photo struct {
	Kind  Kind
	Image image.Image
	// Profile is a colour profile this package cannot work through, which then
	// has to go with the picture. Nearly always nothing.
	Profile []byte
	// Quality is that of the JPEG the photo was, or nought.
	Quality int

	flat *image.NRGBA
}

// Flat is the photo as rows of red, green, blue and how solid each pixel is,
// worked out once. Whoever asks reads it and changes nothing in it.
func (p *Photo) Flat() *image.NRGBA {
	if p.flat == nil {
		p.flat = Flat(p.Image)
	}
	return p.flat
}

// SeenThrough says whether any part of the photo lets something through.
func (p *Photo) SeenThrough() bool {
	switch p.Image.(type) {
	case *image.YCbCr, *image.Gray, *image.Gray16, *image.CMYK:
		return false
	}
	return SeenThrough(p.Flat())
}

// Why a picture is not read, besides being damaged.
var (
	// ErrSeveral is an animation or a file of pages. Reading the first and
	// leaving out the rest would lose the rest.
	ErrSeveral = errors.New("more than one picture in the file")
	// ErrBrighter is a picture in light a screen has no numbers for.
	ErrBrighter = errors.New("a picture in high dynamic range")
	// ErrUnread is a kind known by sight alone.
	ErrUnread = errors.New("a kind of picture that is not read")
)

// decoder is how one kind is read: how large it is, and its pixels.
type decoder struct {
	size func(io.Reader) (image.Config, error)
	// read may add to what is known beside the pixels.
	read func([]byte, *beside) (image.Image, error)
}

func plain(read func(io.Reader) (image.Image, error)) func([]byte, *beside) (image.Image, error) {
	return func(data []byte, _ *beside) (image.Image, error) { return read(bytes.NewReader(data)) }
}

var decoders = map[Kind]decoder{
	JPG:  {jpeg.DecodeConfig, plain(jpeg.Decode)},
	PNG:  {png.DecodeConfig, plain(png.Decode)},
	GIF:  {gif.DecodeConfig, readGIF},
	BMP:  {bmp.DecodeConfig, plain(bmp.Decode)},
	TIFF: {tiff.DecodeConfig, plain(tiff.Decode)},
	WebP: {webp.DecodeConfig, readWebP},
	AVIF: {avif.DecodeConfig, readAVIF},
	JXL:  {sizeOfJXL, readJXL},
}

// mostHead is how much of a JPEG XL is read to learn how large it is. Its
// decoder takes four times as much on every try until it has an answer, which
// for a damaged file is all of it. What may stand before the size is a profile
// and notes about the photo, a few megabytes at the very most.
const mostHead = 16 << 20

func sizeOfJXL(r io.Reader) (image.Config, error) {
	return jxl.DecodeConfig(io.LimitReader(r, mostHead))
}

// SizeOf is how large a picture is, from its first bytes and before anything is
// set aside for its pixels.
func SizeOf(kind Kind, r io.Reader) (w, h int, err error) {
	defer damaged(&err)
	d, ok := decoders[kind]
	if !ok {
		return 0, 0, ErrUnread
	}
	c, err := d.size(r)
	if err != nil {
		return 0, 0, err
	}
	if c.Width < 1 || c.Height < 1 {
		return 0, 0, errors.New("a picture without a single pixel")
	}
	return c.Width, c.Height, nil
}

// damaged turns a decoder that fell over into a photo that cannot be read. Five
// of the eight are other people's, the file is whatever somebody was sent, and
// one bad photo among a thousand must not end the run.
func damaged(err *error) {
	if why := recover(); why != nil {
		*err = fmt.Errorf("the file is damaged (%v)", why)
	}
}

// Read reads a photo. The caller has asked SizeOf and has room for it.
func Read(kind Kind, data []byte) (photo *Photo, err error) {
	defer damaged(&err)
	d, ok := decoders[kind]
	if !ok {
		return nil, ErrUnread
	}
	about := besideOf(kind, data)
	if about.several {
		return nil, ErrSeveral
	}
	if about.raw {
		return nil, ErrUnread
	}
	img, err := d.read(data, &about)
	if err != nil {
		return nil, err
	}
	if farBrighter(about.transfer) {
		return nil, ErrBrighter
	}
	out := &Photo{Kind: kind, Image: upright(img, about.turned), Quality: about.quality}
	out.recolour(about)
	return out, nil
}

// recolour works the colours through into those of an ordinary screen, or keeps
// the profile it could not work through.
func (p *Photo) recolour(about beside) {
	grey, isGrey := p.Image.(*image.Gray)
	s := about.space
	if s == nil {
		s = spaceByNumber(about.primaries, about.transfer)
	}
	if isProfile(about.profile) {
		if isGrey && colourOf(about.profile) != spaceGrey {
			return // about colours the photo does not have
		}
		var known bool
		if s, known = spaceOf(about.profile); !known {
			p.Profile = nameless(about.profile)
			return
		}
	}
	switch {
	case s == nil:
		return
	case isGrey:
		s.applyGrey(grey)
		return
	}
	m := Flat(p.Image)
	s.apply(m)
	p.Image = m
}

// readGIF puts the one picture of a GIF where it belongs on the page, which it
// may be smaller than.
func readGIF(data []byte, _ *beside) (image.Image, error) {
	c, err := gif.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	img, err := gif.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	sheet := image.Rect(0, 0, c.Width, c.Height)
	if img.Bounds() == sheet {
		return img, nil
	}
	out := image.NewNRGBA(sheet)
	draw.Draw(out, img.Bounds(), img, img.Bounds().Min, draw.Src)
	return out, nil
}

// readWebP reads a WebP, whose decoder hands the planes over as the file has
// them: light from 16 to 235 and colour from 16 to 240, the way of television
// (RFC 6386, section 9.2). The type it hands them over in means nought to 255
// everywhere else, so without this every photo comes out grey - seen on
// 2026-12-24 beside what Pillow makes of the same file.
func readWebP(data []byte, _ *beside) (image.Image, error) {
	img, err := webp.Decode(bytes.NewReader(data))
	switch m := img.(type) {
	case *image.YCbCr:
		stretch(m)
	case *image.NYCbCrA:
		stretch(&m.YCbCr)
	}
	return img, err
}

func stretch(m *image.YCbCr) {
	var light, colour [256]uint8
	for v := range 256 {
		light[v] = inByte(int32(math.Round(float64(v-16) * 255 / 219)))
		colour[v] = inByte(int32(math.Round(float64(v-128)*255/224 + 128)))
	}
	for i, v := range m.Y {
		m.Y[i] = light[v]
	}
	for _, plane := range [2][]uint8{m.Cb, m.Cr} {
		for i, v := range plane {
			plane[i] = colour[v]
		}
	}
}

// mostFrame is how many pixels one frame inside a photo of a newer kind may have.
// The caller has room for the size the file gives as its own, and a frame is
// written with a size of its own that a damaged file can make anything. Twice as
// many are let through, and a million more, because a photo may be put together
// from tiles that reach past its edges.
func mostFrame(size func(io.Reader) (image.Config, error), data []byte) (int, error) {
	c, err := size(bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	return int(min(2*int64(c.Width)*int64(c.Height)+1<<20, math.MaxInt)), nil
}

// mostLayers is how many frames of a JPEG XL are read. A still picture may be
// put together from a few, and an animation past this is refused before all of
// it is unpacked.
const mostLayers = 16

func readAVIF(data []byte, about *beside) (image.Image, error) {
	most, err := mostFrame(avif.DecodeConfig, data)
	if err != nil {
		return nil, err
	}
	img, c, err := avif.DecodeColor(bytes.NewReader(data), avif.Options{AutoRotate: true, FrameSizeLimit: most})
	if err != nil {
		return nil, err
	}
	about.primaries, about.transfer, about.profile = int(c.Primaries), int(c.Transfer), c.ICCP
	return img, nil
}

func readJXL(data []byte, about *beside) (image.Image, error) {
	most, err := mostFrame(sizeOfJXL, data)
	if err != nil {
		return nil, err
	}
	all, err := jxl.DecodeAll(bytes.NewReader(data), jxl.Options{FrameSizeLimit: most, MaxFrames: mostLayers, Threads: 1})
	if err != nil {
		return nil, err
	}
	if len(all.Image) != 1 {
		return nil, ErrSeveral
	}
	about.primaries, about.transfer, about.profile = int(all.Color.Primaries), int(all.Color.Transfer), all.Color.ICCP
	return all.Image[0], nil
}
