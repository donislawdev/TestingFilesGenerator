// Package kept is what the window remembers from one start to the next, and the file it
// stands in.
//
// What a person chose to be remembered is there, and a count of how much they use the
// program, which is for asking them once whether they want to support it. It holds no list
// of what they made, and the set on the screen only for somebody who wants it back. It is a file of the person's own, so one that cannot be read is left
// as it is and said so, and never written over.
package kept

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// FileName is the file in the folder of the person.
const FileName = "window.json"

// schemaVersion is the shape of the file. One of any other was written by a newer
// program, which this one would only spoil.
const schemaVersion = 1

// ErrUnusable is a file that is there and cannot be read as ours.
var ErrUnusable = errors.New("the file cannot be read as the settings of this program")

// ErrUnopened is a file the system does not open now. What is in it may be sound.
var ErrUnopened = errors.New("the file cannot be opened now")

// Kept is what is remembered. The zero value of each thing stands for what the program
// does while nobody chose anything, and is not written into the file.
type Kept struct {
	// Favorites are the ids of formats, in the order they were chosen. One this
	// program does not have may be among them: a newer one has it, and it stays.
	Favorites []string
	Look
	// Collapsed says that the sidebar shows its pictures alone.
	Collapsed bool
	// Memory is how much a run may take, as core.ParseMemory reads it.
	Memory string
	// Folder is where the files go, as a whole path.
	Folder string
	Last
	Use
	// Unread are the members of the file this program could not make sense of. Each has
	// its usual value here, and stays in the file as it is until a person chooses anew.
	Unread []Unread
}

// Unread is a member of the file by its name, and what the file says there.
type Unread struct{ Name, Says string }

// UnreadError tells of those members. Everything else in the file is in use.
type UnreadError struct{ Members []Unread }

func (e *UnreadError) Error() string {
	names := make([]string, len(e.Members))
	for i, one := range e.Members {
		names[i] = one.Name
	}
	return "the file has members that cannot be read: " + strings.Join(names, ", ")
}

// Look is how a person wants the window to look.
type Look struct {
	// Theme is the id of a theme. One this version does not have is worn as the first.
	Theme string
	// Whole is the size of everything in percent, and Text of the letters alone, 0 while
	// it follows the system.
	Whole, Text int
	Window
}

// Known is the look in the sizes there are to choose from. One that this version does not
// have counts as the usual one.
func (l Look) Known(whole, text []int) Look {
	if !slices.Contains(whole, l.Whole) {
		l.Whole = usually
	}
	if !slices.Contains(text, l.Text) {
		l.Text = 0
	}
	return l
}

// SameAsSystem is the theme that follows the computer.
const SameAsSystem = "system"

// Sizes are what there is to choose from: sizes of everything that fit on the screen, sizes
// of the letters, and the one the system has for the letters, all in percent.
type Sizes struct {
	Whole, Text []int
	SystemText  int
}

// Window is how large the window was when it was closed, in points of the system. A
// window that filled the screen has the size it goes back to.
type Window struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised,omitzero"`
}

// Last is the set that was on the screen when the window was closed.
type Last struct {
	// Resume says that a person wants to start with it. Nothing of it is kept before that.
	Resume bool
	// Set is that set as a recipe, or TooLong.
	Set string
	// Opening is when a window began to open it, in seconds of the clock, and 0 once that
	// window stood with it.
	Opening int64
}

// atOnce is for how long a set that is being opened may be so in another window, which was
// started a moment before this one.
const atOnce = 5

// Ended says that a window began to open the set and ended before it stood with it. The next
// one would end there as well.
func (l Last) Ended(now time.Time) bool {
	since := now.Unix() - l.Opening
	return l.Opening != 0 && (since < 0 || since > atOnce)
}

// TooLong stands in place of a set there is no room for in the file.
const TooLong = "too long"

// longestSet is how much of the file a set may take. The rest has to fit there as well, and
// a set of a hundred formats takes less than this.
const longestSet = ownfile.Longest / 2

// Start says whether the window starts with the last set. Without that nothing of it stays.
func (k *Kept) Start(with bool) {
	k.Last = Last{Resume: with}
	k.chose(memberResume, memberSet, memberOpening)
}

// Leave takes in the set that is on the screen, for somebody who wants it back. Another
// window may have heard since that they do not. No window has opened this one yet, so what
// became of the one before says nothing about it.
func (k *Kept) Leave(set string) {
	if !k.Resume {
		return
	}
	if quoted, err := json.Marshal(set); err != nil || len(quoted) > longestSet {
		set = TooLong
	}
	k.Set, k.Opening = set, 0
	k.chose(memberSet, memberOpening)
}

// Use is how much the program was used until its person was asked for support. Nothing is
// counted after that.
type Use struct {
	// Days is on how many days the program did what somebody asked of it.
	Days uint
	// LastDay is the last of those days, such as 2026-12-29.
	LastDay string
	// SupportAsked says that they were asked, which happens once.
	SupportAsked bool
}

// DaysBeforeAsking is on how many days somebody uses the program before they are asked for
// support. Days and not runs: one afternoon with a script makes a hundred of those.
const DaysBeforeAsking = 14

// Worked counts a day on which the program did what somebody asked of it. When it is time to
// ask for support it answers on how many days that was, which it does once, and 0 at any
// other time.
func (u *Use) Worked(day string) uint {
	if u.SupportAsked {
		return 0
	}
	// A clock that was put back goes on from there, and that day is not a new one.
	if day > u.LastDay {
		u.Days++
	}
	u.LastDay = day
	if u.Days < DaysBeforeAsking {
		return 0
	}
	u.SupportAsked = true
	return u.Days
}

// Favorite puts a format after the other favorites, or takes it out.
func (k *Kept) Favorite(id string, on bool) {
	there := slices.Contains(k.Favorites, id)
	switch {
	case on && !there:
		k.Favorites = append(k.Favorites, id)
	case !on && there:
		k.Favorites = slices.DeleteFunc(slices.Clone(k.Favorites), func(one string) bool { return one == id })
	}
	k.chose(memberFavorites)
}

// usually is the size of everything while nobody chose one.
const usually = 100

// Choice is one thing a person chose about the look. What they did not choose stays as the
// file has it: another window may have changed it, or a newer program that knows more sizes.
type Choice struct {
	member string
	put    func(*Look)
}

// InTheme is a theme by its id, InSize the size of everything and WithText that of the
// letters, both in percent.
func InTheme(id string) Choice { return Choice{memberTheme, func(l *Look) { l.Theme = id }} }
func InSize(whole int) Choice {
	if whole == usually {
		whole = 0
	}
	return Choice{memberWhole, func(l *Look) { l.Whole = whole }}
}
func WithText(size int) Choice { return Choice{memberText, func(l *Look) { l.Text = size }} }

// With is the look after these choices.
func (l Look) With(choices ...Choice) Look {
	for _, c := range choices {
		c.put(&l)
	}
	return l
}

// Wear takes in what a person chose about the look.
func (k *Kept) Wear(choices ...Choice) {
	k.Look = k.With(choices...)
	for _, c := range choices {
		k.chose(c.member)
	}
}

// Stand takes in how large the window was.
func (k *Kept) Stand(w Window) {
	k.Window = w
	k.chose(memberWindow)
}

// Collapse makes the sidebar a strip of pictures, or gives it its words back.
func (k *Kept) Collapse(on bool) {
	k.Collapsed = on
	k.chose(memberCollapsed)
}

// Limit is how much memory a run may take. The usual way is no choice.
func (k *Kept) Limit(m core.Memory) {
	k.Memory = ""
	if !m.IsAuto() {
		k.Memory = m.String()
	}
	k.chose(memberMemory)
}

// MemoryLimit is that choice.
func (k Kept) MemoryLimit() core.Memory {
	m, err := core.ParseMemory(k.Memory)
	if err != nil {
		return core.Memory{}
	}
	return m
}

// Into is where the files go from now on. The file holds text alone, so a folder whose
// name is none, which Linux allows, is not remembered.
func (k *Kept) Into(folder string) {
	if !utf8.ValidString(folder) {
		folder = ""
	}
	k.Folder = folder
	k.chose(memberFolder)
}

// Forget is a program that was never used, except that somebody who was asked for support
// is not asked again.
func (k *Kept) Forget() { *k = Kept{Use: k.Use, Unread: k.unreadable(true)} }

// chose is a person who chose these members anew, so what the file said there counts no
// more.
func (k *Kept) chose(names ...string) {
	k.Unread = slices.DeleteFunc(slices.Clone(k.Unread), func(one Unread) bool { return slices.Contains(names, one.Name) })
}

// Read is what a file remembers. One that is not there remembers nothing, and that is
// no error. Members that cannot be read are no error either: see Kept.Unread.
func Read(file ownfile.File) (Kept, error) {
	k, _, err := read(file)
	return k, err
}

func read(file ownfile.File) (Kept, members, error) {
	content, err := file.Read()
	if errors.Is(err, fs.ErrNotExist) {
		return Kept{}, members{}, nil
	}
	if core.InUse(err) {
		return Kept{}, nil, errors.Join(ErrUnopened, err)
	}
	if err != nil {
		return Kept{}, nil, errors.Join(ErrUnusable, err)
	}
	return parse(content)
}

// change makes changes to what the file remembers at that moment, which may be more than
// this window knows of: another one may have written it since.
func change(file ownfile.File, changes []edit) error {
	return file.Change(func() ([]byte, error) {
		k, all, err := read(file)
		if err != nil {
			return nil, err
		}
		before := k
		for _, e := range changes {
			e.do(&k)
		}
		return written(before, k, all)
	})
}
