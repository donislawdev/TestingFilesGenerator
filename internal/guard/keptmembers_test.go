package guard

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/quick"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// everythingKept is a file with every thing the window remembers. rows are its members, so
// one of them can be made unreadable.
func everythingKept(t *testing.T, change map[string]string) (ownfile.File, map[string]string) {
	t.Helper()
	folder, err := filepath.Abs(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]string{
		"favorites": `["pdf","png"]`, "theme": `"plum"`, "interface_size": "125", "text_size": "110", "collapsed_sidebar": "true",
		"window": `{"width":1500,"height":900,"maximised":true}`, "memory": `"4gb"`, "folder": quoted(folder),
		"start_with_last_set": "true", "last_set": `"version: 1"`, "last_set_opening": "0",
		"days": "7", "last_day": `"2026-12-01"`, "something_newer": `{"a":[1,null]}`,
	}
	for name, value := range change {
		rows[name] = value
	}
	text := []string{`"schema":1`}
	for name, value := range rows {
		text = append(text, `"`+name+`":`+value)
	}
	path := filepath.Join(t.TempDir(), kept.FileName)
	writeOrFail(t, path, []byte("{"+strings.Join(text, ",")+"}"))
	return ownfile.At(path), rows
}

func quoted(path string) string { return `"` + strings.ReplaceAll(path, `\`, `\\`) + `"` }

// TestOneBadValueLosesNothingElse makes one member of the file unreadable at a time. The
// rest is in use, a person hears of the one that is not, and it stays in the file until they
// choose something in its place.
func TestOneBadValueLosesNothingElse(t *testing.T) {
	whole, _ := everythingKept(t, nil)
	sound, err := kept.Read(whole)
	if err != nil || len(sound.Unread) != 0 || !sound.Maximised || sound.MemoryLimit().Bytes() != 4<<30 || sound.Days != 7 {
		t.Fatalf("a sound file is read as %+v: %v", sound, err)
	}
	// usual takes out of what the sound file has the one thing that cannot be read.
	for name, row := range map[string]struct {
		bad   []string
		usual func(*kept.Kept)
		// again chooses the thing anew.
		again func(*kept.Kept)
	}{
		"favorites":      {[]string{`"pdf"`, `["pdf",7]`}, func(k *kept.Kept) { k.Favorites = nil }, func(k *kept.Kept) { k.Favorite("txt", true) }},
		"theme":          {[]string{"7", "[]"}, func(k *kept.Kept) { k.Theme = "" }, func(k *kept.Kept) { k.Wear(kept.InTheme("")) }},
		"interface_size": {[]string{`"100"`, "-5", "0", "1e9", "1.5"}, func(k *kept.Kept) { k.Whole = 0 }, func(k *kept.Kept) { k.Wear(kept.InSize(100)) }},
		"text_size":      {[]string{`"100"`, "-5"}, func(k *kept.Kept) { k.Text = 0 }, func(k *kept.Kept) { k.Wear(kept.WithText(0)) }},
		"window": {[]string{`{"width":0,"height":0}`, `{"width":1500}`, "[]", `{"width":1500,"height":99999999}`}, func(k *kept.Kept) { k.Window = kept.Window{} },
			func(k *kept.Kept) { k.Stand(kept.Window{Width: 1200, Height: 700}) }},
		"collapsed_sidebar": {[]string{`"yes"`, "1"}, func(k *kept.Kept) { k.Collapsed = false }, func(k *kept.Kept) { k.Collapse(false) }},
		"memory":            {[]string{`"lots"`, `""`, "8", `"0"`}, func(k *kept.Kept) { k.Memory = "" }, func(k *kept.Kept) { k.Limit(core.Memory{}) }},
		// Without the switch nothing of the set stays, and a time nobody can read is none.
		"start_with_last_set": {[]string{`"yes"`, "1"}, func(k *kept.Kept) { k.Resume = false }, func(k *kept.Kept) { k.Start(true) }},
		"last_set":            {[]string{"7", "[]"}, func(k *kept.Kept) { k.Set = "" }, func(k *kept.Kept) { k.Leave("version: 1") }},
		"last_set_opening":    {[]string{`"now"`, "true", "1.5"}, func(k *kept.Kept) { k.Opening = 0 }, func(k *kept.Kept) { k.Start(true) }},
		"folder":              {[]string{`"tfg-out"`, `""`, "[]"}, func(k *kept.Kept) { k.Folder = "" }, func(k *kept.Kept) { k.Into("") }},
	} {
		for _, bad := range row.bad {
			file, _ := everythingKept(t, map[string]string{name: bad})
			r := remember(t, file.Path())
			r.until(name+" to be told", func() bool { return len(r.told) > 0 })
			var unread *kept.UnreadError
			if !errors.As(r.told[0], &unread) || !slices.Equal(unread.Members, []kept.Unread{{Name: name, Says: bad}}) {
				t.Errorf("%s of %s: a person was told %v", name, bad, r.told)
			}
			want := sound
			want.Favorites = slices.Clone(sound.Favorites)
			want.Folder = r.Now().Folder
			row.usual(&want)
			now := r.Now()
			now.Unread = nil
			if !reflect.DeepEqual(now, want) || name != "folder" && now.Folder == "" {
				t.Errorf("%s of %s: the window has %+v, not %+v", name, bad, now, want)
			}
			// Another thing is changed, and the bad value is still there.
			r.Change(func(k *kept.Kept) { k.Days = 8 })
			r.Finish()
			if after, err := kept.Read(file); err != nil || !slices.Equal(after.Unread, []kept.Unread{{Name: name, Says: bad}}) || after.Days != 8 {
				t.Errorf("%s of %s: a change of something else left %+v: %v", name, bad, after, err)
			}
			// Chosen anew, it is gone.
			r = remember(t, file.Path())
			r.Change(row.again)
			r.Finish()
			if after, err := kept.Read(file); err != nil || len(after.Unread) != 0 || after.Days != 8 {
				t.Errorf("%s of %s: chosen anew, the file has %+v: %v", name, bad, after, err)
			}
			if !strings.Contains(string(mustRead(t, file.Path())), "something_newer") {
				t.Errorf("%s of %s: what a newer program wrote is gone", name, bad)
			}
		}
	}
}

// TestACountThatCannotBeReadIsNotBegunAnew has a file whose counts are damaged. Nobody is
// told, because nobody chose them, and nobody is asked for support a second time.
func TestACountThatCannotBeReadIsNotBegunAnew(t *testing.T) {
	for name, bad := range map[string]string{"days": `"7"`, "last_day": "20261229", "support_asked": `"yes"`} {
		file, _ := everythingKept(t, map[string]string{name: bad})
		// The canary: the same file with that count in order still counts.
		sound, _ := everythingKept(t, nil)
		if now, err := kept.Read(sound); err != nil || now.SupportAsked {
			t.Fatalf("a sound file says that support was asked for: %+v, %v", now, err)
		}
		for range 2 {
			r := remember(t, file.Path())
			if len(r.said) > 0 {
				t.Errorf("%s of %s: a person is told something", name, bad)
			}
			if !r.Now().SupportAsked {
				t.Errorf("%s of %s: support would be asked for", name, bad)
			}
			r.Change((*kept.Kept).Forget)
			r.Finish()
			// Forgetting leaves the count as it is, or the next window would begin anew.
		}
	}
}

// TestForgettingKeepsOnlyTheAnswer clears a file with everything in it.
func TestForgettingKeepsOnlyTheAnswer(t *testing.T) {
	file, _ := everythingKept(t, map[string]string{"support_asked": "true", "theme": "7"})
	r := remember(t, file.Path())
	r.Change((*kept.Kept).Forget)
	r.Finish()
	now, err := kept.Read(file)
	if want := (kept.Kept{Use: kept.Use{Days: 7, LastDay: "2026-12-01", SupportAsked: true}}); err != nil || !reflect.DeepEqual(now, want) {
		t.Errorf("after everything is forgotten the file has %+v: %v", now, err)
	}
}

// TestAWindowIsRememberedOnlyWhenAPersonChangedIt gives the follower of the window sizes in
// any order, zeros and a filled screen among them.
func TestAWindowIsRememberedOnlyWhenAPersonChangedIt(t *testing.T) {
	type seen struct {
		Width, Height int8
		Maximised     bool
	}
	began := kept.Window{Width: 1360, Height: 860}
	right := func(all []seen) bool {
		var s kept.Standing
		var first, last *kept.Window
		for _, one := range all {
			// Small numbers, so that the same size comes back often.
			w := kept.Window{Width: int(one.Width) % 4, Height: int(one.Height) % 4, Maximised: one.Maximised}
			s.See(w.Width, w.Height, w.Maximised)
			if w.Width <= 0 || w.Height <= 0 {
				continue
			}
			if w.Maximised {
				w.Width, w.Height = 0, 0
				if last != nil {
					w.Width, w.Height = last.Width, last.Height
				}
			}
			if last = &w; first == nil {
				first = &w
			}
		}
		left := s.Left(began)
		if last == nil || *last == *first {
			return left == nil
		}
		want := *last
		if want.Width == 0 {
			want.Width, want.Height = began.Width, began.Height
		}
		return left != nil && *left == want
	}
	if err := quick.Check(right, &quick.Config{MaxCount: 3000}); err != nil {
		t.Error(err)
	}
	// By hand: a window that was opened, filled the screen and was closed goes back to its
	// size, and one that was only looked at leaves nothing to write.
	var s kept.Standing
	s.See(1360, 860, false)
	if s.Left(began) != nil {
		t.Error("a window nobody changed is remembered")
	}
	s.See(3840, 2100, true)
	if left := s.Left(began); left == nil || *left != (kept.Window{Width: 1360, Height: 860, Maximised: true}) {
		t.Errorf("a window that filled the screen is remembered as %+v", left)
	}
	s.See(0, 0, false)
	if left := s.Left(began); left == nil || left.Width != 1360 {
		t.Errorf("a window with no size is remembered as %+v", left)
	}
}
