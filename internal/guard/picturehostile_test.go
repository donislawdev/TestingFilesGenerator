package guard

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"io"
	"slices"
	"testing"

	photos "github.com/donislawdev/TestingFilesGenerator/internal/picture"
)

// Files that say one thing about themselves and hold another. A photo is
// whatever somebody was sent, and the room it may take is worked out from what
// it says.

// TestAPhotoLargerThanItSaysIsRefused gives an AVIF of three million pixels a
// note that it is eight by eight. The room is set aside for sixty four, so the
// file has to be refused and not unpacked. The canary is the file as it was.
func TestAPhotoLargerThanItSaysIsRefused(t *testing.T) {
	const w, h = 2048, 1536
	file, err := photos.WriteAVIF(image.NewNRGBA(image.Rect(0, 0, w, h)), 40, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	if photo, err := photos.Read(photos.AVIF, file); err != nil || photo.Image.Bounds().Dx() != w {
		t.Fatalf("the file as it was cannot be read: %v", err)
	}
	size := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, w), h)
	small := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, 8), 8)
	lying := bytes.ReplaceAll(file, size, small)
	if saidW, saidH, err := photos.SizeOf(photos.AVIF, bytes.NewReader(lying)); err != nil || saidW != 8 || saidH != 8 {
		t.Fatalf("the file was to say 8 x 8 and says %d x %d (%v)", saidW, saidH, err)
	}
	if photo, err := photos.Read(photos.AVIF, lying); err == nil {
		t.Errorf("a photo said to be 8 x 8 was unpacked to %v", photo.Image.Bounds().Size())
	}
}

// TestAnAVIFWithAFilmIsKnownByItsWholeList puts the word for a film at the end of
// a long list of what the file is, past where a quick look reaches. A copy would
// hold one picture of it. The canary is the same list without the word.
func TestAnAVIFWithAFilmIsKnownByItsWholeList(t *testing.T) {
	file, err := photos.WriteAVIF(sceneOf(32, 32, 1, false), 70, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	rest := file[binary.BigEndian.Uint32(file):]
	with := func(last string) error {
		list := slices.Concat([]byte("ftypavif\x00\x00\x00\x00avifmif1miafMA1Btmapmsf1iso8mif2"), []byte(last))
		_, err := photos.Read(photos.AVIF, slices.Concat(binary.BigEndian.AppendUint32(nil, uint32(4+len(list))), list, rest))
		return err
	}
	if err := with("avis"); !errors.Is(err, photos.ErrSeveral) {
		t.Errorf("a file that lists a film last is told as %v", err)
	}
	if err := with("mif3"); errors.Is(err, photos.ErrSeveral) {
		t.Error("the same file without the word is taken for a film, so this sees no list")
	}
}

// countedZeros is a file without an end, and how much of it was asked for.
type countedZeros struct{ read int64 }

func (z *countedZeros) Read(b []byte) (int, error) {
	clear(b)
	z.read += int64(len(b))
	return len(b), nil
}

// TestADamagedPhotoIsNotReadWholeToLearnItsSize asks how large a JPEG XL is whose
// size never comes, over a file without an end. The answer has to be a refusal,
// and to come. The canary is that much of it was read, or this met a file refused
// at its first bytes.
func TestADamagedPhotoIsNotReadWholeToLearnItsSize(t *testing.T) {
	endless := &countedZeros{}
	// The box a JPEG XL begins with, and then one of notes as long as can be said.
	start := "\x00\x00\x00\x0CJXL \x0D\x0A\x87\x0A\x00\x00\x00\x14ftypjxl \x00\x00\x00\x00jxl \x7F\xFF\xFF\xFFExif"
	_, _, err := photos.SizeOf(photos.JXL, io.MultiReader(bytes.NewReader([]byte(start)), io.LimitReader(endless, 256<<20)))
	if err == nil {
		t.Error("a file that never says its size has one")
	}
	if endless.read < 1<<20 || endless.read > 64<<20 {
		t.Errorf("%d bytes were read to learn that there is no size", endless.read)
	}
}

// TestEveryPixelOfAPictureCountsInItsPalette holds the two sums over all pixels
// to pictures they are easy to get wrong for: one plain colour over four million
// pixels, more than a small number holds, and pictures an odd number of pixels
// wide, down to one. The canary is each of them beside itself, which is no way
// apart.
func TestEveryPixelOfAPictureCountsInItsPalette(t *testing.T) {
	plain := func(w, h int, c color.NRGBA) *image.NRGBA {
		m := image.NewNRGBA(image.Rect(0, 0, w, h))
		draw.Draw(m, m.Rect, image.NewUniform(c), image.Point{}, draw.Src)
		return m
	}
	sky := color.NRGBA{200, 201, 202, 255}
	if got := photos.Count(plain(2048, 2048, sky)).In(8).At(1000, 1000); got != sky {
		t.Errorf("four million pixels of %v came out as %v", sky, got)
	}
	for _, size := range []image.Point{{1, 9}, {9, 1}, {5, 5}, {1, 1}} {
		dark, light := color.NRGBA{10, 10, 10, 255}, color.NRGBA{250, 250, 250, 255}
		m := plain(size.X, size.Y, dark)
		in := image.NewPaletted(m.Rect, color.Palette{dark, light})
		if far := photos.Apartness(m, in); far != 0 {
			t.Errorf("%v: a picture lies %.1f from itself", size, far)
		}
		// The last pixel alone, on the edge that has no other beside it.
		in.Pix[len(in.Pix)-1] = 1
		if far := photos.Apartness(m, in); far <= 0 {
			t.Errorf("%v: the last pixel is of another colour and nobody saw", size)
		}
	}
}
