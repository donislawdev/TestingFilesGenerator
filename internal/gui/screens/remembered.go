package screens

import (
	"errors"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// memo is what the window remembers from one start to the next, and what becomes of it.
type memo struct {
	*kept.Keeper
	on *kit.Surface
	// forgotten says that the person cleared it, and that nothing is noted any more.
	forgotten bool
}

func newMemo(on *kit.Surface, file ownfile.File) *memo {
	m := &memo{on: on}
	m.Keeper = kept.NewKeeper(file, on.Post, m.unkept)
	return m
}

// maker is this program as the one that makes the files.
func (m *memo) maker() state.Maker {
	return state.Maker{Program: "tfg-gui", Memory: m.Now().MemoryLimit()}
}

// forget clears what is remembered, and done hears that the file is cleared. What the window
// would only note while it closes is not written any more either, or it would come back.
func (m *memo) forget(done func()) {
	m.forgotten = true
	m.Promise((*kept.Kept).Forget, done)
}

// finish ends what still goes on once the window is gone. stood is how large the person
// left it, or nothing when they never changed that.
func (m *memo) finish(stood *kept.Window) {
	if stood != nil && !m.forgotten && *stood != m.Now().Window {
		m.Change(func(k *kept.Kept) { k.Stand(*stood) })
	}
	m.Finish()
}

// unkept tells that what the window remembers could not be read or written.
func (m *memo) unkept(err error) {
	path := core.Shown(m.Path())
	var unread *kept.UnreadError
	switch {
	case errors.As(err, &unread):
		m.on.Tell(kit.Careful, words.SettingsUnread, words.SettingsUnreadBody(path, unreadSaid(unread.Members)))
	case errors.Is(err, kept.ErrUnusable):
		m.on.Tell(kit.Careful, words.SettingsUnusable, words.FixSettings(path))
	case errors.Is(err, kept.ErrUnopened):
		m.on.Tell(kit.Careful, words.SettingsUnusable, words.OpenSettings(path))
	case errors.Is(err, ownfile.ErrNoHome):
		m.on.Tell(kit.Careful, words.SettingsUnsaved, words.NoHomeForSettings)
	default:
		m.on.Tell(kit.Careful, words.SettingsUnsaved, words.CheckSettingsFolder(path))
	}
}

// mostSaid is how much of a value nobody can read is shown.
const mostSaid = 40

// unreadSaid is what the file says that cannot be read, each as it stands there.
func unreadSaid(members []kept.Unread) string {
	said := make([]string, len(members))
	for i, one := range members {
		value := []rune(one.Says)
		if len(value) > mostSaid {
			value = append(value[:mostSaid], []rune("...")...)
		}
		said[i] = words.UnreadMember(one.Name, core.Shown(string(value)))
	}
	return strings.Join(said, ", ")
}
