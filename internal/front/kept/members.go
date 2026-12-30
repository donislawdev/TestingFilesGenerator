package kept

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// The members of the file. A new thing to remember is a new member, with a row in the
// table under this.
const (
	memberSchema    = "schema"
	memberFavorites = "favorites"
	memberTheme     = "theme"
	memberWhole     = "interface_size"
	memberText      = "text_size"
	memberWindow    = "window"
	memberCollapsed = "collapsed_sidebar"
	memberMemory    = "memory"
	memberFolder    = "folder"
	memberResume    = "start_with_last_set"
	memberSet       = "last_set"
	memberOpening   = "last_set_opening"
	memberDays      = "days"
	memberLastDay   = "last_day"
	memberAsked     = "support_asked"
)

// members is the file as it is: each member by its name, with those this program does
// not know among them. They are written back as they were.
type members map[string]jsontext.Value

// member is one thing the file remembers: where it is kept, and whether a value somebody
// wrote there by hand can be used.
type member struct {
	name  string
	of    func(*Kept) any
	sound func(*Kept) bool
	// counted is a note of the program itself, which no person chose.
	counted bool
}

func anything(*Kept) bool { return true }

// widest is far more than any screen has, and less than what a system refuses.
const widest = 1 << 15

func isLength(n int) bool { return n > 0 && n < widest }

var table = []member{
	{name: memberFavorites, of: func(k *Kept) any { return &k.Favorites }, sound: eachOnce},
	{name: memberTheme, of: func(k *Kept) any { return &k.Theme }, sound: anything},
	{name: memberWhole, of: func(k *Kept) any { return &k.Whole }, sound: func(k *Kept) bool { return isLength(k.Whole) }},
	{name: memberText, of: func(k *Kept) any { return &k.Text }, sound: func(k *Kept) bool { return k.Text == 0 || isLength(k.Text) }},
	{name: memberWindow, of: func(k *Kept) any { return &k.Window }, sound: func(k *Kept) bool { return isLength(k.Width) && isLength(k.Height) }},
	{name: memberCollapsed, of: func(k *Kept) any { return &k.Collapsed }, sound: anything},
	{name: memberMemory, of: func(k *Kept) any { return &k.Memory }, sound: func(k *Kept) bool { _, err := core.ParseMemory(k.Memory); return err == nil }},
	{name: memberFolder, of: func(k *Kept) any { return &k.Folder }, sound: func(k *Kept) bool { return filepath.IsAbs(k.Folder) }},
	{name: memberResume, of: func(k *Kept) any { return &k.Resume }, sound: anything},
	{name: memberSet, of: func(k *Kept) any { return &k.Set }, sound: anything},
	{name: memberOpening, of: func(k *Kept) any { return &k.Opening }, sound: anything},
	{name: memberDays, of: func(k *Kept) any { return &k.Days }, sound: anything, counted: true},
	{name: memberLastDay, of: func(k *Kept) any { return &k.LastDay }, sound: anything, counted: true},
	{name: memberAsked, of: func(k *Kept) any { return &k.SupportAsked }, sound: anything, counted: true},
}

// eachOnce leaves each favorite there once, whatever somebody wrote by hand.
func eachOnce(k *Kept) bool {
	there := make(map[string]bool, len(k.Favorites))
	k.Favorites = slices.DeleteFunc(k.Favorites, func(id string) bool {
		twice := there[id]
		there[id] = true
		return twice
	})
	return true
}

// UnreadChoices are the members a person chose something in that cannot be read.
func (k Kept) UnreadChoices() []Unread { return k.unreadable(false) }

// unreadable are the members that cannot be read: the ones the program counts in, or the
// ones a person chose something in.
func (k *Kept) unreadable(counted bool) []Unread {
	return slices.DeleteFunc(slices.Clone(k.Unread), func(one Unread) bool {
		return table[slices.IndexFunc(table, func(m member) bool { return m.name == one.Name })].counted != counted
	})
}

func parse(content []byte) (Kept, members, error) {
	var all members
	if err := json.Unmarshal(content, &all); err != nil {
		return Kept{}, nil, errors.Join(ErrUnusable, err)
	}
	schema := 0
	if err := json.Unmarshal(all[memberSchema], &schema); err != nil || schema != schemaVersion {
		return Kept{}, nil, errors.Join(ErrUnusable, err)
	}
	var k Kept
	var unread []Unread
	uncounted := false
	for _, m := range table {
		raw, there := all[m.name]
		if !there {
			continue
		}
		// Into a copy: a value that breaks off half way would leave the half behind.
		next := k
		if err := json.Unmarshal(raw, m.of(&next)); err != nil || !m.sound(&next) {
			unread = append(unread, Unread{m.name, inOneLine(raw)})
			uncounted = uncounted || m.counted
			continue
		}
		k = next
	}
	// A count that cannot be read must not begin anew, or a person would be asked for
	// support a second time.
	k.Unread, k.SupportAsked = unread, k.SupportAsked || uncounted
	return k, all, nil
}

func inOneLine(raw jsontext.Value) string {
	raw = raw.Clone()
	if err := raw.Compact(); err != nil {
		return ""
	}
	return string(raw)
}

// written is the file with what changed in it, and the rest as it was.
func written(before, now Kept, all members) ([]byte, error) {
	var none Kept
	for _, m := range table {
		was, errWas := json.Marshal(m.of(&before))
		is, errIs := json.Marshal(m.of(&now))
		usual, errUsual := json.Marshal(m.of(&none))
		if err := errors.Join(errWas, errIs, errUsual); err != nil {
			return nil, err
		}
		switch {
		case bytes.Equal(was, is) && before.unread(m.name) == now.unread(m.name):
		case bytes.Equal(is, usual):
			delete(all, m.name)
		default:
			all[m.name] = is
		}
	}
	all[memberSchema] = jsontext.Value(strconv.Itoa(schemaVersion))
	content, err := json.Marshal(all, json.Deterministic(true), jsontext.Multiline(true))
	if err != nil {
		return nil, err
	}
	if content = append(content, '\n'); len(content) > ownfile.Longest {
		return nil, ownfile.ErrTooLong
	}
	return content, nil
}

func (k *Kept) unread(name string) bool {
	return slices.ContainsFunc(k.Unread, func(one Unread) bool { return one.Name == name })
}
