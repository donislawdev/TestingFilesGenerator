// Package kept is what the window remembers from one start to the next, and the file it
// stands in.
//
// What a person chose to be remembered is there, and a count of how much they use the
// program, which is for asking them once whether they want to support it. It holds no list
// of what they made. It is a file of the person's own, so one that cannot be read is left
// as it is and said so, and never written over.
package kept

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// FileName is the file in the folder of the person.
const FileName = "window.json"

// schemaVersion is the shape of the file. One of any other was written by a newer
// program, which this one would only spoil.
const schemaVersion = 1

// The members of the file. A new thing to remember is a new member.
const (
	memberSchema    = "schema"
	memberFavorites = "favorites"
	memberRuns      = "runs"
	memberDays      = "days"
	memberLastDay   = "last_day"
	memberAsked     = "support_asked"
)

// ErrUnusable is a file that is there and cannot be read as ours.
var ErrUnusable = errors.New("the file cannot be read as the settings of this program")

// ErrUnopened is a file the system does not open now. What is in it may be sound.
var ErrUnopened = errors.New("the file cannot be opened now")

// Kept is what is remembered.
type Kept struct {
	// Favorites are the ids of formats, in the order they were chosen. One this
	// program does not have may be among them: a newer one has it, and it stays.
	Favorites []string
	Use
}

// Use is how much the program was used until its person was asked for support. Nothing is
// counted after that.
type Use struct {
	// Runs are the ones that made every file, and Days on how many days they were made.
	Runs, Days uint
	// LastDay is the last of those days, such as 2026-12-29.
	LastDay string
	// SupportAsked says that they were asked, which happens once.
	SupportAsked bool
}

// Somebody is asked for support when they have made this many runs on this many days, both
// at once. One afternoon with a script makes a hundred runs, and somebody who looks in now
// and then does not live off this program.
const (
	RunsBeforeAsking = 100
	DaysBeforeAsking = 20
)

// Ran counts a run that made every file, on the day it was made. When it is time to ask for
// support it answers on how many days the program was used, which it does once, and 0 at any
// other time.
func (u *Use) Ran(day string) uint {
	if u.SupportAsked {
		return 0
	}
	u.Runs++
	// A clock that was put back goes on from there, and that day is not a new one.
	if day > u.LastDay {
		u.Days++
	}
	u.LastDay = day
	if u.Runs < RunsBeforeAsking || u.Days < DaysBeforeAsking {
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
}

// members is the file as it is: each member by its name, with those this program does
// not know among them. They are written back as they were.
type members map[string]jsontext.Value

// Read is what a file remembers. One that is not there remembers nothing, and that is
// no error.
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

func parse(content []byte) (Kept, members, error) {
	var all members
	if err := json.Unmarshal(content, &all); err != nil {
		return Kept{}, nil, errors.Join(ErrUnusable, err)
	}
	schema := 0
	if err := json.Unmarshal(all[memberSchema], &schema); err != nil || schema != schemaVersion {
		return Kept{}, nil, errors.Join(ErrUnusable, err)
	}
	var read Kept
	var ids []string
	for name, into := range map[string]any{memberFavorites: &ids, memberRuns: &read.Runs, memberDays: &read.Days,
		memberLastDay: &read.LastDay, memberAsked: &read.SupportAsked} {
		raw, there := all[name]
		if !there {
			continue
		}
		if err := json.Unmarshal(raw, into); err != nil {
			return Kept{}, nil, errors.Join(ErrUnusable, err)
		}
	}
	// Each once, whatever somebody wrote there by hand.
	there := make(map[string]bool, len(ids))
	read.Favorites = slices.DeleteFunc(ids, func(id string) bool {
		twice := there[id]
		there[id] = true
		return twice
	})
	return read, all, nil
}

// written is the file with what is remembered in it, and the rest as it was.
func written(k Kept, all members) ([]byte, error) {
	known := map[string]any{memberSchema: schemaVersion, memberFavorites: k.Favorites}
	if k.Runs > 0 {
		known[memberRuns], known[memberDays], known[memberLastDay], known[memberAsked] = k.Runs, k.Days, k.LastDay, k.SupportAsked
	}
	for name, value := range known {
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		all[name] = raw
	}
	content, err := json.Marshal(all, json.Deterministic(true), jsontext.Multiline(true))
	if err != nil {
		return nil, err
	}
	if content = append(content, '\n'); len(content) > ownfile.Longest {
		return nil, ownfile.ErrTooLong
	}
	return content, nil
}

// change makes changes to what the file remembers at that moment, which may be more than
// this window knows of: another one may have written it since.
func change(file ownfile.File, changes []edit) error {
	return file.Change(func() ([]byte, error) {
		k, all, err := read(file)
		if err != nil {
			return nil, err
		}
		for _, e := range changes {
			e.do(&k)
		}
		return written(k, all)
	})
}
