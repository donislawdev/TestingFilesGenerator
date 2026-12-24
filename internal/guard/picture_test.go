package guard

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"slices"
	"testing"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"

	photos "github.com/donislawdev/TestingFilesGenerator/internal/picture"
)

// The package that reads and writes photos somebody has. Its JPEGs are its own,
// so every one is opened here by a reader that is not.

// sceneOf is a picture the way a photo is one: light that changes slowly, an edge
// across it, and a little noise. seed makes another scene.
func sceneOf(w, h, seed int, grey bool) image.Image {
	wave := func(at, size, turns float64) float64 { return 0.5 + 0.5*math.Sin(at/size*turns+float64(seed)) }
	full, dull := image.NewNRGBA(image.Rect(0, 0, w, h)), image.NewGray(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			across, down := float64(x), float64(y)
			light := 60 + 120*wave(across, float64(w)+30, 5)*wave(down, float64(h)+30, 4)
			if x*h+y*w > w*h {
				light += 40
			}
			light += float64((x*7919+y*104729+seed)%7) - 3
			full.SetNRGBA(x, y, color.NRGBA{uint8(light), uint8(light * 0.8), uint8(255 - light), 255})
			dull.SetGray(x, y, color.Gray{Y: uint8(light)})
		}
	}
	if grey {
		return dull
	}
	return full
}

// apart is how far two pictures are from each other, as the mean difference of a
// colour from 0 to 255, and all of it when they are not of one size. What can be
// seen through is on white in both.
func apart(a, b image.Image) float64 {
	if a.Bounds().Size() != b.Bounds().Size() {
		return 255
	}
	w, h := a.Bounds().Dx(), a.Bounds().Dy()
	var sum float64
	on := func(m image.Image, x, y int) [3]float64 {
		r, g, bl, al := m.At(m.Bounds().Min.X+x, m.Bounds().Min.Y+y).RGBA()
		return [3]float64{float64(r+0xFFFF-al) / 257, float64(g+0xFFFF-al) / 257, float64(bl+0xFFFF-al) / 257}
	}
	for y := range h {
		for x := range w {
			p, q := on(a, x, y), on(b, x, y)
			for i := range p {
				sum += math.Abs(p[i] - q[i])
			}
		}
	}
	return sum / float64(3*w*h)
}

// TestAJPGThisProgramWritesOpensElsewhereAsThePhotoItWas writes pictures of
// awkward sizes at three qualities and opens them with the JPEG reader of Go.
// Each has to be of the same size and look the same, and be as large as was
// promised before it was written, which is what a limit is kept by. The canary
// is another scene, which has to look like another one.
func TestAJPGThisProgramWritesOpensElsewhereAsThePhotoItWas(t *testing.T) {
	// How far a colour may be on average: less at the qualities a photo is
	// written at, more at one where eight pixels share a colour and it shows.
	alike := map[int]float64{40: 14, 75: 9, 92: 9}
	if d := apart(sceneOf(200, 131, 1, false), sceneOf(200, 131, 9, false)); d < alike[40]*1.5 {
		t.Fatalf("two different scenes are %.1f apart, so looking the same means nothing here", d)
	}
	for _, size := range [][2]int{{1, 1}, {7, 5}, {8, 8}, {16, 16}, {17, 33}, {200, 131}, {1, 300}, {300, 1}} {
		for _, grey := range []bool{false, true} {
			for _, half := range []bool{false, true} {
				for _, quality := range []int{40, 75, 92} {
					name := fmt.Sprintf("%d x %d, grey %v, half %v, quality %d", size[0], size[1], grey, half, quality)
					m := sceneOf(size[0], size[1], 1, grey)
					coefs := photos.Apart(photos.PlanesOf(m, half))
					first := coefs.Try(photos.TablesFor(quality), nil)
					trial := coefs.Try(photos.TablesFor(quality), first)
					file := coefs.Encode(trial, nil)
					if off := int64(len(file)) - trial.Bytes; off < -64 || off > 64+trial.Bytes/100 {
						t.Errorf("%s: %d bytes were promised and %d written", name, trial.Bytes, len(file))
					}
					got, err := jpeg.Decode(bytes.NewReader(file))
					if err != nil {
						t.Errorf("%s: another reader refuses it: %v", name, err)
						continue
					}
					if d := apart(m, got); d > alike[quality] {
						t.Errorf("%s: it came out %.1f away from the photo", name, d)
					}
				}
			}
		}
	}
}

// lying is a JPEG with a note in it of how the camera was held, the way a phone
// writes one.
func lying(t *testing.T, m image.Image, way uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	exif := []byte("Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00")
	exif = binary.LittleEndian.AppendUint16(exif, way)
	exif = append(exif, 0, 0, 0, 0, 0, 0)
	part := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(exif)+2))
	return append(append(append([]byte{0xFF, 0xD8}, part...), exif...), b.Bytes()[2:]...)
}

// TestAPhotoIsTurnedTheWayItWasTaken reads a photo lying each of the eight ways
// there are and holds every pixel to the place Exif gives it. A copy carries no
// such note, so a photo not turned would arrive on its side. The canary is the
// photo as it lies, which only the first way is right for.
func TestAPhotoIsTurnedTheWayItWasTaken(t *testing.T) {
	for _, size := range [][2]int{{48, 32}, {49, 33}} {
		m := sceneOf(size[0], size[1], 1, false)
		w, h := size[0], size[1]
		seen := map[int]func(x, y int) (int, int){
			1: func(x, y int) (int, int) { return x, y },
			2: func(x, y int) (int, int) { return w - 1 - x, y },
			3: func(x, y int) (int, int) { return w - 1 - x, h - 1 - y },
			4: func(x, y int) (int, int) { return x, h - 1 - y },
			5: func(x, y int) (int, int) { return y, x },
			6: func(x, y int) (int, int) { return h - 1 - y, x },
			7: func(x, y int) (int, int) { return h - 1 - y, w - 1 - x },
			8: func(x, y int) (int, int) { return y, w - 1 - x },
		}
		for way, to := range seen {
			got, err := photos.Read(photos.JPG, lying(t, m, uint16(way)))
			if err != nil {
				t.Fatal(err)
			}
			want := image.NewNRGBA(image.Rect(0, 0, w, h))
			if way > 4 {
				want = image.NewNRGBA(image.Rect(0, 0, h, w))
			}
			for y := range h {
				for x := range w {
					at, down := to(x, y)
					want.Set(at, down, m.At(x, y))
				}
			}
			const alike = 8
			if d := apart(want, got.Image); d > alike {
				t.Errorf("%d x %d lying way %d came out %.1f away from what was in front of the camera", w, h, way, d)
			}
			if way > 1 && apart(m, got.Image) <= alike {
				t.Errorf("%d x %d lying way %d looks the same as it lies, so this sees no turning", w, h, way)
			}
		}
	}
}

// TestAPhotoIsReadByTheWordThatCounts gives a photo two notes on one thing. A
// JPEG says first how the camera was held and then, in a second part, nothing
// about it. A PNG names its colours by number and carries a profile as well, once
// one that is no profile and once one of greys, and the numbers stand above it
// (PNG, third edition, 4.3). The canaries are the same files with one note, and
// without any.
func TestAPhotoIsReadByTheWordThatCounts(t *testing.T) {
	m := sceneOf(48, 32, 1, false)
	read := func(kind photos.Kind, file []byte) image.Image {
		got, err := photos.Read(kind, file)
		if err != nil {
			t.Fatal(err)
		}
		return got.Image
	}
	held := lying(t, m, 6)
	silent := lying(t, m, 0)
	at := 4 + int(binary.BigEndian.Uint16(held[4:]))
	twice := slices.Concat(held[:at], silent[2:])
	if got := read(photos.JPG, twice).Bounds(); got != read(photos.JPG, held).Bounds() || got == read(photos.JPG, silent).Bounds() {
		t.Errorf("a second note without a word on how the camera was held made the photo %v", got)
	}

	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	plain := b.Bytes()
	const header = 8 + 25
	with := func(chunks ...[]byte) image.Image {
		return read(photos.PNG, slices.Concat(plain[:header], slices.Concat(chunks...), plain[header:]))
	}
	numbers := chunkBytes("cICP", []byte{12, 13, 0, 1})
	wide := with(numbers)
	if apart(m, wide) == 0 {
		t.Fatal("numbers for Display P3 change nothing, so this sees no colours")
	}
	greys := make([]byte, 132)
	copy(greys[16:], "GRAY")
	copy(greys[36:], "acsp")
	for name, profile := range map[string][]byte{"no profile": []byte("nothing of the kind"), "greys": greys} {
		var packed bytes.Buffer
		w := zlib.NewWriter(&packed)
		_, _ = w.Write(profile) // a buffer never refuses a write
		_ = w.Close()
		if d := apart(wide, with(numbers, chunkBytes("iCCP", append([]byte("p\x00\x00"), packed.Bytes()...)))); d != 0 {
			t.Errorf("%s beside the numbers moved the colours by %.1f", name, d)
		}
	}
}

// oneOfEach is a small picture as every kind of file photos come in.
func oneOfEach(t testing.TB) map[photos.Kind][]byte {
	t.Helper()
	m := sceneOf(64, 48, 1, false)
	out := map[photos.Kind][]byte{}
	put := func(kind photos.Kind, file []byte, err error) {
		if err != nil {
			t.Fatal(err)
		}
		out[kind] = file
	}
	through := func(write func(b *bytes.Buffer) error) ([]byte, error) {
		var b bytes.Buffer
		err := write(&b)
		return b.Bytes(), err
	}
	file, err := through(func(b *bytes.Buffer) error { return jpeg.Encode(b, m, nil) })
	put(photos.JPG, file, err)
	file, err = through(func(b *bytes.Buffer) error { return png.Encode(b, m) })
	put(photos.PNG, file, err)
	file, err = through(func(b *bytes.Buffer) error { return gif.Encode(b, m, nil) })
	put(photos.GIF, file, err)
	file, err = through(func(b *bytes.Buffer) error { return bmp.Encode(b, m) })
	put(photos.BMP, file, err)
	file, err = through(func(b *bytes.Buffer) error { return tiff.Encode(b, m, nil) })
	put(photos.TIFF, file, err)
	file, err = photos.WriteAVIF(m, 70, 1, true)
	put(photos.AVIF, file, err)
	file, err = photos.WriteJXL(m, 85, 1)
	put(photos.JXL, file, err)
	return out
}

// TestAPhotoCutShortIsNeverTakenForAWhole reads every kind of photo whole, and
// then with its end missing, as a download that broke off leaves it. A copy of
// half a photo, made in silence, would be found out after the original is gone.
func TestAPhotoCutShortIsNeverTakenForAWhole(t *testing.T) {
	files := oneOfEach(t)
	files[photos.WebP] = generateBytes(t, "webp", 20<<10)
	for kind, file := range files {
		if got := photos.KindOf(file[:min(len(file), photos.SniffLen)]); got != kind {
			t.Errorf("a %s file is taken for %q", kind, got)
		}
		if _, err := photos.Read(kind, file); err != nil {
			t.Errorf("a whole %s file is refused: %v", kind, err)
			continue
		}
		for _, part := range []int{4, 2} {
			if _, err := photos.Read(kind, file[:len(file)/part]); err == nil {
				t.Errorf("1/%d of a %s file is read as if it were all of it", part, kind)
			}
		}
	}
}

// FuzzPhoto hands arbitrary bytes to everything that reads a photo. The file is
// whatever somebody was sent. Nothing may fall over, and a picture that is read
// has to be of the size its first bytes said, because the memory it may take was
// worked out from that.
func FuzzPhoto(f *testing.F) {
	for _, file := range oneOfEach(f) {
		f.Add(file)
		f.Add(file[:len(file)/2])
	}
	f.Add([]byte("\xFF\xD8\xFF\xE1\xFF\xFFExif\x00\x00II*\x00\xFF\xFF\xFF\xFF"))
	f.Fuzz(func(t *testing.T, data []byte) {
		kind := photos.KindOf(data[:min(len(data), photos.SniffLen)])
		w, h, err := photos.SizeOf(kind, bytes.NewReader(data))
		if err != nil || int64(w)*int64(h) > 1<<18 {
			return
		}
		photo, err := photos.Read(kind, data)
		if err != nil {
			return
		}
		got := photo.Image.Bounds().Size()
		if got != image.Pt(w, h) && got != image.Pt(h, w) {
			t.Fatalf("a %s said to be %d x %d came out %v", kind, w, h, got)
		}
		if flat := photo.Flat().Bounds().Size(); flat != got {
			t.Fatalf("a %s of %v pixels is %v once it is flat", kind, got, flat)
		}
	})
}
