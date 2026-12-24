package guard

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	photos "github.com/donislawdev/TestingFilesGenerator/internal/picture"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/photofit"
)

// What the numbers of a photo mean is written beside them in five ways, and a
// copy says none of them: it is in the colours of an ordinary screen. So each way
// has to be read, or the copy is a photo of other colours than the one somebody
// sent it for.

// iccPart is a part of a colour profile. One with no data lies on the bytes of
// the part before it, which is how a profile says one thing twice.
type iccPart struct{ name, data string }

// iccOf is a colour profile of these parts, made by a camera with a name and a
// date.
func iccOf(colours string, parts ...iccPart) []byte {
	head := make([]byte, 128)
	copy(head[12:], "mntr"+colours+"XYZ ")
	binary.BigEndian.PutUint16(head[24:], 2026)
	copy(head[36:], "acsp")
	copy(head[48:], "SHOPX100")
	copy(head[80:], "SHOP")
	table := binary.BigEndian.AppendUint32(nil, uint32(len(parts)))
	var data []byte
	from := 0
	for i, p := range parts {
		if p.data != "" {
			from = len(head) + 4 + 12*len(parts) + len(data)
			data = append(data, p.data...)
		} else {
			p.data = parts[i-1].data
		}
		table = append(table, p.name...)
		table = binary.BigEndian.AppendUint32(table, uint32(from))
		table = binary.BigEndian.AppendUint32(table, uint32(len(p.data)))
	}
	out := slices.Concat(head, table, data)
	binary.BigEndian.PutUint32(out, uint32(len(out)))
	return out
}

func iccChunk(profile []byte) []byte {
	var packed bytes.Buffer
	w := zlib.NewWriter(&packed)
	_, _ = w.Write(profile) // a buffer never refuses a write
	_ = w.Close()
	return chunkBytes("iCCP", append([]byte("p\x00\x00"), packed.Bytes()...))
}

// middleOf reads a PNG of one grey, 128, with these parts in it, and says which
// grey came out.
func middleOf(t *testing.T, grey bool, chunks ...[]byte) uint8 {
	t.Helper()
	var m draw.Image = image.NewNRGBA(image.Rect(0, 0, 8, 8))
	if grey {
		m = image.NewGray(m.Bounds())
	}
	draw.Draw(m, m.Bounds(), image.NewUniform(color.Gray{Y: 128}), image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	const header = 8 + 25
	file := slices.Concat(b.Bytes()[:header], slices.Concat(chunks...), b.Bytes()[header:])
	got, err := photos.Read(photos.PNG, file)
	if err != nil {
		t.Fatal(err)
	}
	r, g, blue, _ := got.Image.At(4, 4).RGBA()
	if r != g || g != blue {
		t.Errorf("a grey came out as %d, %d, %d", r>>8, g>>8, blue>>8)
	}
	return uint8(r >> 8)
}

// TestAPhotoComesOutInTheColoursAScreenShows reads one grey with every note a PNG
// can have on how bright it is. The answers for a picture in colours are what
// Chrome 156 drew of the same files on 2026-12-24. The canaries are the notes that
// change nothing, one of them standing above a note that would.
func TestAPhotoComesOutInTheColoursAScreenShows(t *testing.T) {
	gamma := func(v uint32) []byte { return chunkBytes("gAMA", binary.BigEndian.AppendUint32(nil, v)) }
	var corners []byte
	for _, v := range []uint32{31270, 32900, 64000, 33000, 30000, 60000, 15000, 6000} {
		corners = binary.BigEndian.AppendUint32(corners, v)
	}
	lights := chunkBytes("cHRM", corners)
	straight := iccChunk(iccOf("GRAY", iccPart{"kTRC", "curv\x00\x00\x00\x00\x00\x00\x00\x00"}))
	for name, c := range map[string]struct {
		grey   bool
		chunks [][]byte
		want   uint8
	}{
		"nothing said":                           {false, nil, 128},
		"as bright as an ordinary screen":        {false, [][]byte{gamma(45455), lights}, 128},
		"the word for a screen above the number": {false, [][]byte{gamma(100000), lights, chunkBytes("sRGB", []byte{0})}, 128},
		"numbers that are light itself":          {false, [][]byte{gamma(100000)}, 188},
		"the same with the lights said":          {false, [][]byte{gamma(100000), lights}, 188},
		"the same said by number":                {false, [][]byte{chunkBytes("cICP", []byte{1, 8, 0, 1})}, 188},
		"greys that are light itself":            {true, [][]byte{gamma(100000)}, 188},
		"greys with a profile":                   {true, [][]byte{straight}, 188},
		"greys with nothing said":                {true, nil, 128},
	} {
		if got := middleOf(t, c.grey, c.chunks...); got < c.want-1 || got > c.want+1 {
			t.Errorf("%s: 128 came out as %d, and a screen shows %d", name, got, c.want)
		}
	}
}

// TestAProfileKeptBesideAPhotoNamesNobody makes a copy of a photo whose colours
// this program cannot work through, so its profile goes into the copy. The copy
// is said to hold no camera and no date, and a profile has both. The colours in
// it stay to the byte, also where another part lies on them. A kind of file that
// cannot hold a profile is refused rather than written in wrong colours. The
// canary is the photo itself, which has every one of those words in it.
func TestAProfileKeptBesideAPhotoNamesNobody(t *testing.T) {
	const table = "mft2\x00\x00\x00\x00the numbers every colour is worked out with"
	words := []string{"SHOPX100", "Camera of Alex", "Copyright Alex", "\x07\xEA\x00"}
	profile := iccOf("RGB ",
		iccPart{"A2B0", table}, iccPart{"dmdd", ""},
		iccPart{"desc", "desc\x00\x00\x00\x00\x00\x00\x00\x0FCamera of Alex\x00"},
		iccPart{"cprt", "mluc\x00\x00\x00\x00\x00\x00\x00\x01\x00\x00\x00\x0CenUS\x00\x00\x00\x0E\x00\x00\x00\x1CCopyright Alex"})
	segment := slices.Concat([]byte("ICC_PROFILE\x00\x01\x01"), profile)
	head := binary.BigEndian.AppendUint16([]byte{0xFF, 0xD8, 0xFF, 0xE2}, uint16(len(segment)+2))
	var b bytes.Buffer
	if err := jpeg.Encode(&b, sceneOf(160, 120, 1, false), &jpeg.Options{Quality: 97}); err != nil {
		t.Fatal(err)
	}
	photo := string(slices.Concat(head, segment, b.Bytes()[2:]))
	dir := folderOf(t, map[string]string{"photo.jpg": photo})
	for _, word := range words {
		if !strings.Contains(photo, word) {
			t.Fatalf("the photo itself does not hold %q, so its copy proves nothing", word)
		}
	}
	got := fitted(t, cli.ExitOK, filepath.Join(dir, "photo.jpg"))
	if len(got.Photos) != 1 {
		t.Fatalf("no copy was made: %+v", got.LeftOut)
	}
	made := everyFile(t, dir)[got.Photos[0].NewPath]
	for _, word := range words {
		if strings.Contains(made, word) {
			t.Errorf("the copy still holds %q", word)
		}
	}
	if !strings.Contains(made, table) {
		t.Error("the numbers the colours are worked out with are not in the copy")
	}
	for _, as := range []string{"avif", "jxl"} {
		before := len(everyFile(t, dir))
		code, _, errOut := runTool(t, photofit.ID, filepath.Join(dir, "photo.jpg"), "--save_as", as)
		if code != cli.ExitUsage || !strings.Contains(errOut, "Set save_as to jpg or png") || len(everyFile(t, dir)) != before {
			t.Errorf("a photo that needs its profile was asked for as %s, and that ended with %d and %q", as, code, errOut)
		}
	}
}
