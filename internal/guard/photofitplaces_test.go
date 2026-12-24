package guard

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/photofit"
)

// Where the smaller photos go and what they are called.

// aPhotoAs is a photo that comes out smaller, as a JPG or as a PNG.
func aPhotoAs(t *testing.T, name string, seed int) string {
	t.Helper()
	var b bytes.Buffer
	err := png.Encode(&b, sceneOf(120, 90, seed, false))
	if strings.HasSuffix(name, ".jpg") {
		b.Reset()
		err = jpeg.Encode(&b, sceneOf(120, 90, seed, false), &jpeg.Options{Quality: 98})
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// TestNoTwoPhotosGetOneNewName makes JPG files of photos whose names meet once
// their endings are gone, in every way they can. Each has to get a file of its
// own, and a photo beside an ordinary folder of its name keeps the name it had.
// A folder of copies from an earlier run is left alone however deep it lies.
func TestNoTwoPhotosGetOneNewName(t *testing.T) {
	files := map[string]string{}
	names := []string{"IMG_1.jpg", "IMG_1.png", "IMG_1-jpg.jpg", "img_1-PNG.jpg", "x.jpg/in.jpg", "x.png", "trip/one.jpg", "trip.jpg"}
	for i, name := range names {
		files[name] = aPhotoAs(t, name, i)
	}
	files["album/smaller/old.jpg"] = aPhotoAs(t, "old.jpg", 20)
	dir := folderOf(t, files)
	got := fitted(t, cli.ExitOK, dir, "--save_as", "jpg")
	made := map[string]string{}
	for _, p := range got.Photos {
		at, err := filepath.Rel(filepath.Join(dir, "smaller"), p.NewPath)
		if err != nil {
			t.Fatal(err)
		}
		folded := strings.ToLower(filepath.ToSlash(at))
		if of, taken := made[folded]; taken {
			t.Errorf("%s and %s both became %s", of, p.Path, at)
		}
		made[folded] = p.Path
		if _, err := os.Stat(p.NewPath); err != nil {
			t.Errorf("%s was to become %s: %v", p.Path, at, err)
		}
	}
	if len(got.Photos) != len(names) {
		t.Errorf("%d photos came of %d, and the copies made earlier are none of them: %+v", len(got.Photos), len(names), got.LeftOut)
	}
	for _, kept := range []string{"trip.jpg", "trip/one.jpg", "x.jpg/in.jpg"} {
		if _, ok := made[kept]; !ok {
			t.Errorf("nothing shares a name with %s, and its copy is called something else: %v", kept, made)
		}
	}
	for _, both := range []string{"img_1.jpg", "x.jpg"} {
		if _, ok := made[both]; ok {
			t.Errorf("%s says nothing of which photo it came from", both)
		}
	}
}

// TestAPhotoWhoseCopyCannotBeWrittenStopsNoOtherPlace gives the tool a photo no
// copy can be called after and, where a folder can be closed, a photo in one that
// is. The photo that can be written is, and the others are named. The canary is
// the closed folder on its own, which has nothing to show and ends as a refusal.
func TestAPhotoWhoseCopyCannotBeWrittenStopsNoOtherPlace(t *testing.T) {
	long := strings.Repeat("a", 248) + ".jpg" // a name has room for 255 characters
	dir := folderOf(t, map[string]string{long: aPhotoAs(t, long, 1), "b.jpg": aPhotoAs(t, "b.jpg", 2), "closed/c.jpg": aPhotoAs(t, "c.jpg", 3)})
	asked := []string{filepath.Join(dir, long), filepath.Join(dir, "b.jpg")}
	failed := 1
	closed := filepath.Join(dir, "closed")
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		if err := os.Chmod(closed, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(closed, 0o755) })
		asked = append(asked, closed)
		failed++
		code, out, errOut := runTool(t, photofit.ID, closed)
		if code == cli.ExitOK || code == cli.ExitPartial || out != "" || !strings.Contains(errOut, "could not be written") {
			t.Errorf("a folder nothing can be written to ended with %d and said %q%q", code, out, errOut)
		}
	} else {
		t.Log("NOT DONE here: a folder closed to its owner, which CI asks on Linux and macOS")
	}
	got := fitted(t, cli.ExitPartial, asked...)
	if len(got.Photos) != 1 || filepath.Base(got.Photos[0].Path) != "b.jpg" {
		t.Errorf("one of the photos could be written, and the tool made %+v", got.Photos)
	}
	if len(got.LeftOut.Failed) != failed {
		t.Errorf("%d photos could not be written and these were named: %+v", failed, got.LeftOut.Failed)
	}
	for _, p := range got.LeftOut.Failed {
		if !strings.Contains(p.Error, "could not be written") {
			t.Errorf("%s was not written, and the reason given is %q", filepath.Base(p.Path), p.Error)
		}
	}
}

// TestAFolderGivenTwiceIsWorkedOnOnce asks for the top of the disk twice, which is
// in no other folder and in itself, and for two folders of which one is in the
// other. Each time one place is left to work on. The canary is two folders beside
// each other, which stay two.
func TestAFolderGivenTwiceIsWorkedOnOnce(t *testing.T) {
	dir := folderOf(t, map[string]string{"in/a": "a", "beside/b": "b"})
	top := filepath.VolumeName(dir) + string(filepath.Separator)
	in, beside := filepath.Join(dir, "in"), filepath.Join(dir, "beside")
	for _, c := range []struct {
		given []string
		left  int
	}{{[]string{top, top}, 1}, {[]string{in, dir}, 1}, {[]string{top, in, in}, 1}, {[]string{in, beside}, 2}} {
		places, twice, err := tool.Places(c.given)
		if err != nil {
			t.Fatal(err)
		}
		if len(places) != c.left || len(places)+len(twice) != len(c.given) {
			t.Errorf("%q leaves %d places and %q given twice, not %d places", c.given, len(places), twice, c.left)
		}
	}
}
