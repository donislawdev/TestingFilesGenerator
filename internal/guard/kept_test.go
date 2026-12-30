package guard

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// remembering is a window without a screen: what it remembers and what a person was told.
type remembering struct {
	*kept.Keeper
	*loop
	told []error
}

func remember(t *testing.T, path string) *remembering {
	t.Helper()
	r := &remembering{loop: newLoop(t)}
	r.Keeper = kept.NewKeeper(ownfile.At(path), r.post, func(err error) { r.told = append(r.told, err) })
	return r
}

func (r *remembering) star(id string, on bool) {
	r.Change(func(k *kept.Kept) { k.Favorite(id, on) })
}

// TestAFileThatCannotBeReadIsNeverWrittenOver gives the window every kind of file that is
// not one of ours. Each stays as it is, to the byte, and the window goes on without it.
func TestAFileThatCannotBeReadIsNeverWrittenOver(t *testing.T) {
	const ours = `{"schema":1,"favorites":["pdf"]}`
	for name, content := range map[string]string{
		"empty": "", "cut short": ours[:20], "another shape": "[]", "nothing": "null", "a newer program": strings.Replace(ours, "1", "2", 1),
		"no version": `{"favorites":["pdf"]}`, "a member twice": strings.Replace(ours, "{", `{"schema":1,`, 1),
		"no text at all": "\x00\xff\xfe\x01", "far too long": ours + strings.Repeat(" ", ownfile.Longest),
	} {
		path := filepath.Join(t.TempDir(), kept.FileName)
		writeOrFail(t, path, []byte(content))
		r := remember(t, path)
		r.until(name+" to be told", func() bool { return len(r.told) > 0 })
		r.star("png", true)
		r.star("txt", true)
		r.Finish()
		if now := string(mustRead(t, path)); now != content {
			t.Errorf("%s: the file was written over with %q", name, now)
		}
		if !errors.Is(r.told[0], kept.ErrUnusable) || !slices.Equal(r.Now().Favorites, []string{"png", "txt"}) {
			t.Errorf("%s: a person was told %v, and the window has %v", name, r.told, r.Now().Favorites)
		}
	}
	// A folder where the file should be.
	path := filepath.Join(t.TempDir(), kept.FileName)
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if r := remember(t, path); len(r.Now().Favorites) != 0 {
		t.Errorf("a folder remembers %v", r.Now())
	}

	// A file another program has open for longer than a window waits. Nobody is told to
	// delete it, because it is sound.
	path = filepath.Join(t.TempDir(), kept.FileName)
	writeOrFail(t, path, []byte(ours))
	t.Run("held by another program", func(t *testing.T) {
		letGo := unopenable(t, path)
		r := remember(t, path)
		r.until("the file to be told", func() bool { return len(r.told) > 0 })
		letGo()
		if !errors.Is(r.told[0], kept.ErrUnopened) || errors.Is(r.told[0], kept.ErrUnusable) {
			t.Errorf("a person was told %v", r.told)
		}
	})

	// The canary: the same presses change a file that is ours.
	path = filepath.Join(t.TempDir(), kept.FileName)
	writeOrFail(t, path, []byte(ours))
	r := remember(t, path)
	r.star("png", true)
	r.Finish()
	if now, err := kept.Read(ownfile.At(path)); err != nil || !slices.Equal(now.Favorites, []string{"pdf", "png"}) {
		t.Errorf("a file of ours has %v after a star: %v", now, err)
	}
}

// TestTwoWindowsKeepEachOthersFavorites has two windows on one file. The second one read
// it before the first one wrote.
func TestTwoWindowsKeepEachOthersFavorites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings", kept.FileName)
	one, two := remember(t, path), remember(t, path)
	one.star("pdf", true)
	one.Finish()
	two.star("png", true)
	two.Finish()
	if known := two.Now().Favorites; !slices.Equal(known, []string{"png"}) {
		t.Fatalf("the second window knew of %v, so this shows nothing about what it did not know", known)
	}
	if now, err := kept.Read(ownfile.At(path)); err != nil || !slices.Equal(now.Favorites, []string{"pdf", "png"}) {
		t.Errorf("the file has %v, and each window put one format there: %v", now, err)
	}
	if left := filesIn(t, filepath.Dir(path)); len(left) != 1 {
		t.Errorf("beside the file are left: %v", left)
	}
}

// TestAFavoriteTheDiskRefusedIsSavedLater writes where nothing can be written, tells it
// once, and writes everything when it can.
func TestAFavoriteTheDiskRefusedIsSavedLater(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "settings")
	path := filepath.Join(folder, kept.FileName)
	r := remember(t, path)
	writeOrFail(t, folder, []byte("a file where the folder should be"))
	r.star("pdf", true)
	r.until("the refusal", func() bool { return len(r.told) > 0 })
	var disk *ownfile.UnwrittenError
	if !errors.As(r.told[0], &disk) {
		t.Errorf("the refusal of the disk is %v", r.told[0])
	}
	r.star("png", true)
	r.star("pdf", false)
	r.Finish()
	for len(r.said) > 0 {
		(<-r.said)()
	}
	if len(r.told) != 1 {
		t.Errorf("a person was told %d times: %v", len(r.told), r.told)
	}
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	r.star("txt", true)
	r.Finish()
	if now, err := kept.Read(ownfile.At(path)); err != nil || !slices.Equal(now.Favorites, []string{"png", "txt"}) {
		t.Errorf("the file has %v once it can be written: %v", now, err)
	}
}

// TestAFavoriteRefusedWhileTheWindowClosesIsSaved closes the window when the disk has
// refused a favorite and nobody has heard of it yet.
func TestAFavoriteRefusedWhileTheWindowClosesIsSaved(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "settings")
	path := filepath.Join(folder, kept.FileName)
	r := remember(t, path)
	writeOrFail(t, folder, []byte("a file where the folder should be"))
	r.star("pdf", true)
	for end := time.Now().Add(30 * time.Second); len(r.said) == 0; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("after 30 seconds the disk has not answered")
		}
	}
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	r.Finish()
	if now, err := kept.Read(ownfile.At(path)); err != nil || !slices.Equal(now.Favorites, []string{"pdf"}) {
		t.Errorf("the window is closed and the file has %v: %v", now, err)
	}
}

// TestAChangeWhoseTurnWasTakenIsMadeOnTopOfTheOther halts a program between reading the
// file and writing it for so long that another one takes its turn and changes the file.
func TestAChangeWhoseTurnWasTakenIsMadeOnTopOfTheOther(t *testing.T) {
	file := ownfile.At(filepath.Join(t.TempDir(), "settings", "words.txt"))
	add := func(word string, halted func()) error {
		return file.Change(func() ([]byte, error) {
			was, err := file.Read()
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
			if halt := halted; halt != nil {
				halted = nil
				halt()
			}
			return append(was, word...), nil
		})
	}
	err := add("one ", func() {
		if err := errors.Join(os.Remove(file.Path()+".lock"), add("two ", nil)); err != nil {
			t.Fatal(err)
		}
	})
	if now := string(mustRead(t, file.Path())); err != nil || now != "two one " {
		t.Errorf("each program added a word, and the file says %q: %v", now, err)
	}
	if left := filesIn(t, filepath.Dir(file.Path())); len(left) != 1 {
		t.Errorf("beside the file are left: %v", left)
	}
}

// FuzzRememberedFile starts from any file, presses stars and makes runs in any order.
//
// A file that is not ours is left alone. One that is ends with exactly the favorites a
// person sees, each once, with every run counted, and keeps what a newer program put
// beside them.
func FuzzRememberedFile(f *testing.F) {
	for _, content := range []string{
		`{"schema":1,"favorites":["pdf"]}`, `{"schema":1}`, `{"schema":1,"favorites":[],"theme":"dark","deep":{"a":[1,2.50,null]}}`,
		`{"schema":1,"favorites":["pdf","pdf","","a format of tomorrow"]}`, `{"schema":"1"}`, `{"schema":1e0,"favorites":null}`, "{", "",
		`{"schema":1,"favorites":"pdf","days":-1,"theme":7,"memory":"lots","folder":"tfg-out","window":{"width":0},"interface_size":"100"}`,
		`{"schema":1,"runs":99,"days":13,"last_day":"2000-01-01"}`, `{"schema":1,"days":14,"last_day":"2026-12-28","support_asked":true}`,
	} {
		f.Add(content, []byte{0, 1, 2, 5, 0, 3, 4, 1, 5})
	}
	ids := []string{"pdf", "png", "txt", "a format of tomorrow", ""}
	f.Fuzz(func(t *testing.T, content string, presses []byte) {
		path := filepath.Join(t.TempDir(), kept.FileName)
		writeOrFail(t, path, []byte(content))
		began, unusable := kept.Read(ownfile.At(path))
		r := remember(t, path)
		want, used, starred := slices.Clone(began.Favorites), began.Use, false
		for _, press := range presses[:min(len(presses), 20)] {
			at := int(press) % (len(ids) + 1)
			if at == len(ids) {
				used.Worked("2026-12-29")
				r.Worked("2026-12-29", func(uint) { /* what comes of it is the business of the window */ })
				continue
			}
			id := ids[at]
			starred = true
			on := !slices.Contains(want, id)
			r.star(id, on)
			if on {
				want = append(want, id)
			} else {
				want = slices.DeleteFunc(want, func(one string) bool { return one == id })
			}
		}
		r.Finish()
		if !slices.Equal(r.Now().Favorites, want) {
			t.Fatalf("the window has %q and a person chose %q", r.Now().Favorites, want)
		}
		if unusable != nil || len(presses) == 0 {
			if now := string(mustRead(t, path)); now != content {
				t.Fatalf("the file was %q and is %q", content, now)
			}
			return
		}
		now, err := kept.Read(ownfile.At(path))
		if err != nil || !slices.Equal(now.Favorites, want) {
			t.Fatalf("the file has %q and a person chose %q: %v", now.Favorites, want, err)
		}
		left := began.UnreadChoices()
		if starred {
			left = slices.DeleteFunc(left, func(one kept.Unread) bool { return one.Name == "favorites" })
		}
		if !slices.Equal(now.UnreadChoices(), left) {
			t.Fatalf("the file had %v that cannot be read, and has %v", began.Unread, now.Unread)
		}
		if now.Look != began.Look || now.Memory != began.Memory || now.Folder != began.Folder {
			t.Fatalf("the settings were %+v and are %+v", began, now)
		}
		if now.Use != used {
			t.Fatalf("the file counts %+v, and it should be %+v", now.Use, used)
		}
		var before, after map[string]any
		if err := errors.Join(json.Unmarshal([]byte(content), &before), json.Unmarshal(mustRead(t, path), &after)); err != nil {
			t.Fatal(err)
		}
		for _, all := range []map[string]any{before, after} {
			for _, ours := range []string{"favorites", "days", "last_day", "support_asked"} {
				delete(all, ours)
			}
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("beside what is ours was %v and is %v", before, after)
		}
	})
}

// TestAWaitForTheFileEndsWhenTheDiskRefuses waits for a change that came while another one was
// being written, and the disk refuses that one. Nothing else is changed after it, so nobody
// but the keeper itself can end the wait.
func TestAWaitForTheFileEndsWhenTheDiskRefuses(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "settings")
	r := remember(t, filepath.Join(folder, kept.FileName))
	writeOrFail(t, folder, []byte("a file where the folder should be"))
	r.star("pdf", true)
	tried := r.Before(func(k *kept.Kept) { k.Opening = 1 })
	r.until("the end of the wait", func() bool {
		select {
		case <-tried:
			return true
		default:
			return false
		}
	})
	if len(r.told) != 1 {
		t.Errorf("a person was told %d times: %v", len(r.told), r.told)
	}
}

// TestADiskThatRefusesKeepsOneSet leaves a set after each of many runs, while the disk takes
// none of them. A set may be long, so only the last one waits for the disk.
func TestADiskThatRefusesKeepsOneSet(t *testing.T) {
	const runs = 50
	waited := func(leave func(r *remembering, do func(*kept.Kept))) int32 {
		folder := filepath.Join(t.TempDir(), "settings")
		r := remember(t, filepath.Join(folder, kept.FileName))
		writeOrFail(t, folder, []byte("a file where the folder should be"))
		var made atomic.Int32
		do := func(k *kept.Kept) {
			made.Add(1)
			k.Leave("a set")
		}
		for range runs {
			leave(r, do)
			(<-r.said)()
		}
		if err := os.Remove(folder); err != nil {
			t.Fatal(err)
		}
		made.Store(0)
		leave(r, do)
		r.Finish()
		return made.Load()
	}
	if n := waited(func(r *remembering, do func(*kept.Kept)) { r.Latest("set", do) }); n > 3 {
		t.Errorf("after %d runs without the disk the next one makes %d changes", runs, n)
	}
	// The canary: changes that are not about the same thing all wait.
	if n := waited(func(r *remembering, do func(*kept.Kept)) { r.Change(do) }); n <= runs {
		t.Fatalf("%d changes waited, and only %d were made", runs, n)
	}
}
