package screens

import (
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// shelf is the list of things a person picks one of, in groups, on the left of a screen.
type shelf struct {
	name, title, says string
	groups            []catalog.Shelf
	// titled and noted are what a row says.
	titled, noted func(id string) string
	chosen        func() string
	pick          func(id string)
}

func (s shelf) element() kit.Element {
	parts := []kit.Element{kit.InSetColumn(kit.Saying(s.title, s.says))}
	for i, group := range s.groups {
		parts = append(parts, kit.GroupInSet(group.Title), s.rows(s.name+strconv.Itoa(i), group.Rows))
	}
	return kit.SetColumn(s.name, parts...)
}

func (s shelf) rows(name string, things []catalog.Shelved) kit.Element {
	rows := make([]kit.Item, len(things))
	for i, one := range things {
		rows[i] = kit.Item{Icon: one.Icon, Title: s.titled(one.ID), Note: s.noted(one.ID), Chosen: one.ID == s.chosen()}
	}
	return kit.Items(name, kit.Marks, len(rows), rows, func(i int) {
		if id := things[i].ID; id != s.chosen() {
			s.pick(id)
		}
	})
}
