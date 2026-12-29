// Package kept is what the window remembers from one start to the next, and the file it
// stands in.
//
// Only what a person chose to be remembered is there. It is a file of the person's own,
// so one that cannot be read is left as it is and said so, and never written over.
package kept

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"slices"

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
)

// ErrUnusable is a file that is there and cannot be read as ours.
var ErrUnusable = errors.New("the file cannot be read as the settings of this program")

// Kept is what is remembered.
type Kept struct {
	// Favorites are the ids of formats, in the order they were chosen. One this
	// program does not have may be among them: a newer one has it, and it stays.
	Favorites []string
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
	if raw, there := all[memberFavorites]; there {
		var ids []string
		if err := json.Unmarshal(raw, &ids); err != nil {
			return Kept{}, nil, errors.Join(ErrUnusable, err)
		}
		// Each once, whatever somebody wrote there by hand.
		for _, id := range ids {
			read.Favorite(id, true)
		}
	}
	return read, all, nil
}

// written is the file with what is remembered in it, and the rest as it was.
func written(k Kept, all members) ([]byte, error) {
	for name, value := range map[string]any{memberSchema: schemaVersion, memberFavorites: k.Favorites} {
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
func change(file ownfile.File, changes []func(*Kept)) error {
	return file.Change(func() ([]byte, error) {
		k, all, err := read(file)
		if err != nil {
			return nil, err
		}
		for _, do := range changes {
			do(&k)
		}
		return written(k, all)
	})
}
