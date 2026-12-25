package guard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/bmp"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/describe"
	photos "github.com/donislawdev/TestingFilesGenerator/internal/picture"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/photofit"
)

// The tool that makes photos small enough to send. Somebody hands it photos they
// have one copy of, so nothing it is given may change, and what it says about a
// file it made has to be true of the file.

// photosIn is a folder of photos: two of a camera, one with see-through parts, a
// drawing of few colours, a bitmap, and a file that is no photo.
func photosIn(t *testing.T) string {
	t.Helper()
	seen := image.NewNRGBA(image.Rect(0, 0, 160, 120))
	drawing := image.NewNRGBA(image.Rect(0, 0, 160, 120))
	scene := sceneOf(160, 120, 3, false)
	for y := range 120 {
		for x := range 160 {
			r, g, b, _ := scene.At(x, y).RGBA()
			seen.SetNRGBA(x, y, color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(min(x*2, 255))})
			drawing.SetNRGBA(x, y, color.NRGBA{uint8(x / 40 * 60), uint8(y / 30 * 60), 200, 255})
		}
	}
	through := func(write func(b *bytes.Buffer) error) string {
		var b bytes.Buffer
		if err := write(&b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	camera := func(seed int) string {
		return through(func(b *bytes.Buffer) error {
			return jpeg.Encode(b, sceneOf(320, 240, seed, false), &jpeg.Options{Quality: 97})
		})
	}
	return folderOf(t, map[string]string{
		"IMG_1.jpg":       camera(1),
		"day 2/IMG_1.jpg": camera(2),
		"seen.png":        through(func(b *bytes.Buffer) error { return png.Encode(b, seen) }),
		"drawing.png":     through(func(b *bytes.Buffer) error { return png.Encode(b, drawing) }),
		"old.bmp":         through(func(b *bytes.Buffer) error { return bmp.Encode(b, sceneOf(160, 120, 4, false)) }),
		"notes.txt":       "not a photo",
	})
}

// everyFile is every file under a folder by its path, with what is in it.
func everyFile(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, path := range filesUnder(t, dir) {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		out[path] = string(body)
	}
	return out
}

// fitted runs the tool the way a script does, asks for one exit code, and reads
// its JSON.
func fitted(t *testing.T, want int, args ...string) photofit.Fitted {
	t.Helper()
	code, out, errOut := runTool(t, append(append([]string{photofit.ID}, args...), "--json")...)
	if code != want {
		t.Fatalf("photo-fit %q ended with %d, not %d: %s", args, code, want, errOut)
	}
	var got photofit.Fitted
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("photo-fit did not print JSON: %v\n%s%s", err, out, errOut)
	}
	return got
}

// wrongWith is everything the tool said about a new file that is not true of it.
func wrongWith(t *testing.T, p photofit.Photo, limit int64) []string {
	t.Helper()
	var out []string
	say := func(form string, args ...any) { out = append(out, fmt.Sprintf(form, args...)) }
	file, err := os.ReadFile(p.NewPath)
	if err != nil {
		return []string{err.Error()}
	}
	if int64(len(file)) != p.BytesAfter {
		say("it is %d bytes and was said to be %d", len(file), p.BytesAfter)
	}
	if limit > 0 && int64(len(file)) > limit {
		say("it is %d bytes and the limit was %d", len(file), limit)
	}
	kind := photos.KindOf(file[:min(len(file), photos.SniffLen)])
	if string(kind) != p.Format || filepath.Ext(p.NewPath) != "."+p.Format {
		say("it holds a %s, was said to be a %s and is called %s", kind, p.Format, filepath.Base(p.NewPath))
	}
	copied, err := photos.Read(kind, file)
	if err != nil {
		return append(out, "it cannot be read: "+err.Error())
	}
	if got := copied.Image.Bounds().Size(); got != image.Pt(p.Width, p.Height) {
		say("it is %v pixels and was said to be %d x %d", got, p.Width, p.Height)
	}
	body, err := os.ReadFile(p.Path)
	if err != nil {
		t.Fatal(err)
	}
	original, err := photos.Read(photos.Kind(p.FormatBefore), body)
	if err != nil {
		t.Fatal(err)
	}
	if far := apart(original.Image, copied.Image); p.Width == p.WidthBefore && far > 12 {
		say("it is %.1f away from the photo it was made of", far)
	}
	return out
}

// TestPhotosComeOutUnderTheLimitAndTheirOriginalsStay makes smaller copies of a
// folder as every kind of file, with a limit and without. Every new file is
// opened again and held to what was said about it, there is no file nobody was
// told of, and the photos are what they were. The canary is a new file said to be
// one byte larger than it is, over a limit of one byte.
func TestPhotosComeOutUnderTheLimitAndTheirOriginalsStay(t *testing.T) {
	const limit = 9 << 10
	for _, as := range []string{"same", "jpg", "png", "avif", "jxl"} {
		for _, asked := range [][]string{nil, {"--limit", "9kb"}} {
			dir := photosIn(t)
			before := everyFile(t, dir)
			got := fitted(t, cli.ExitOK, append([]string{dir, "--save_as", as}, asked...)...)
			name := fmt.Sprintf("save_as %s, %v", as, asked)
			most := int64(limit)
			if asked == nil {
				most = 0
			}
			told := maps.Clone(before)
			for _, p := range got.Photos {
				for _, wrong := range wrongWith(t, p, most) {
					t.Errorf("%s, %s: %s", name, filepath.Base(p.Path), wrong)
				}
				if as != "same" && p.Format != as {
					t.Errorf("%s: %s became a %s", name, filepath.Base(p.Path), p.Format)
				}
				told[p.NewPath] = ""
			}
			if len(got.Photos) == 0 {
				t.Fatalf("%s: no copy was made, so this asked about nothing: %+v", name, got.LeftOut)
			}
			lied := got.Photos[0]
			lied.BytesAfter++
			if len(wrongWith(t, lied, 1)) != 2 {
				t.Fatal("a file said to be larger than it is, and over the limit, passes for a right one")
			}
			after := everyFile(t, dir)
			for path := range after {
				if _, ok := told[path]; !ok {
					t.Errorf("%s: %s is there and nobody was told", name, path)
				}
			}
			for path, body := range before {
				if after[path] != body {
					t.Errorf("%s: %s is not what it was", name, path)
				}
			}
		}
	}
}

// TestPhotosAreNeverWrittenOverAndABadOneStopsNobody runs the tool twice over a
// folder with damaged photos in it. The good ones are made each time, into a new
// folder, the bad ones are named, and the code says that not all of it was done.
// A bad photo asked about on its own is an error with nothing made.
func TestPhotosAreNeverWrittenOverAndABadOneStopsNobody(t *testing.T) {
	dir := photosIn(t)
	whole, err := os.ReadFile(filepath.Join(dir, "IMG_1.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	bad := map[string]string{"cut.jpg": string(whole[:len(whole)/2]), "empty.jpg": "", "text.png": "this is a text", "heic.heic": "\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic"}
	for name, body := range bad {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	first := fitted(t, cli.ExitPartial, dir)
	var failed []string
	for _, p := range first.LeftOut.Failed {
		failed = append(failed, filepath.Base(p.Path))
	}
	slices.Sort(failed)
	if want := slices.Sorted(maps.Keys(bad)); !slices.Equal(failed, want) {
		t.Errorf("%v could not be read and %v were named", want, failed)
	}
	held := everyFile(t, dir)
	second := fitted(t, cli.ExitPartial, dir)
	if len(second.Photos) != len(first.Photos) || len(first.Photos) < 4 {
		t.Errorf("%d copies the first time and %d the second", len(first.Photos), len(second.Photos))
	}
	after := everyFile(t, dir)
	for path, body := range held {
		if after[path] != body {
			t.Errorf("%s was there before the second run and is not what it was", path)
		}
	}
	for name := range bad {
		before := len(everyFile(t, dir))
		code, out, errOut := runTool(t, photofit.ID, filepath.Join(dir, name))
		if code == cli.ExitOK || code == cli.ExitPartial || out != "" || !strings.Contains(errOut, " - ") {
			t.Errorf("%s on its own ended with %d and said %q%q", name, code, out, errOut)
		}
		if name == "cut.jpg" && !strings.Contains(errOut, "the jpg in this file cannot be read - the file is cut short") {
			t.Errorf("a photo cut in half is refused with %q", errOut)
		}
		if len(everyFile(t, dir)) != before {
			t.Errorf("%s was refused and a file was made", name)
		}
	}
}

// TestTheSizeARefusalOffersIsOneThePhotoFits asks for photos of one byte, takes
// the size the refusal says is the least, and asks again for that. Advice that
// fails is worse than none.
func TestTheSizeARefusalOffersIsOneThePhotoFits(t *testing.T) {
	dir := photosIn(t)
	photo := filepath.Join(dir, "IMG_1.jpg")
	offered := regexp.MustCompile(`Ask for (\d+) B or more`)
	for _, as := range []string{"jpg", "png", "avif", "jxl"} {
		for _, dimensions := range []string{"shrink", "keep"} {
			args := []string{photo, "--save_as", as, "--dimensions", dimensions}
			code, _, errOut := runTool(t, append([]string{photofit.ID, "--limit", "1b"}, args...)...)
			least := offered.FindStringSubmatch(errOut)
			if code != cli.ExitUsage || least == nil {
				t.Errorf("%s, %s: one byte ended with %d and %q, which offers no size", as, dimensions, code, errOut)
				continue
			}
			got := fitted(t, cli.ExitOK, append([]string{"--limit", least[1] + "b"}, args...)...)
			if len(got.Photos) != 1 || got.Photos[0].BytesAfter > got.LimitBytes || fmt.Sprint(got.LimitBytes) != least[1] {
				t.Errorf("%s, %s: %s B was offered, and asked for gave %+v", as, dimensions, least[1], got)
			}
		}
	}
}

// TestAStoppedPhotoRunLeavesWholeFilesOnly stops the tool before it has begun,
// and again after the first photo. What is there afterwards opens, nothing of a
// photo half written stays, and the originals are what they were.
func TestAStoppedPhotoRunLeavesWholeFilesOnly(t *testing.T) {
	d, err := tool.Get(photofit.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, after := range []int64{0, 1} {
		dir := photosIn(t)
		before := everyFile(t, dir)
		ctx, cancel := context.WithCancel(context.Background())
		if after == 0 {
			cancel()
		}
		_, err := d.Start(ctx, tool.Request{Inputs: map[string]string{photofit.InputPhotos: core.JoinPaths([]string{dir})}}, func(done, total int64) {
			if total > 0 && done >= after {
				cancel()
			}
		})
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Errorf("stopped after %d and the tool answered %v rather than that it was stopped", after, err)
		}
		made := 0
		for path, body := range everyFile(t, dir) {
			if was, ok := before[path]; ok {
				if was != body {
					t.Errorf("%s is not what it was", path)
				}
				continue
			}
			made++
			if _, err := photos.Read(photos.KindOf([]byte(body)), []byte(body)); err != nil {
				t.Errorf("stopped after %d and %s is there, not whole: %v", after, path, err)
			}
		}
		var stopped *photofit.StoppedError
		if says := errors.As(err, &stopped); says != (made > 0) || says && int(stopped.Written) != made {
			t.Errorf("stopped after %d with %d files made, and the tool said %v", after, made, err)
		}
		if after == 0 && made > 0 {
			t.Errorf("stopped before it began and %d files were made", made)
		}
		says := describe.Error(err)
		if made > 0 != strings.Contains(says, fmt.Sprintf("%d new file", made)) || strings.Contains(says, "context") {
			t.Errorf("stopped with %d files made, and the command line says %q", made, says)
		}
	}
}
