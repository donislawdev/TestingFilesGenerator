package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// change is what was done to the settings of a screen last, as it is told over the form.
type change struct {
	tone        kit.Tone
	title, body string
	// back takes it back. Without one it is only told, and way may lead on from there.
	back func()
	way  *kit.Press
	// whole says that it put other settings in place of all there were. It can be taken
	// back after something was typed as well: that a file was the wrong one shows once
	// somebody looks at it.
	whole bool
}

// lately tells of the last change, until there is another one.
type lately struct {
	last *change
	slot *kit.Slot
}

func newLately(on *kit.Surface) *lately {
	l := &lately{}
	l.slot = on.Slot(l.element)
	return l
}

func (l *lately) element() kit.Element {
	if l.last == nil {
		return kit.Following()
	}
	var ways []kit.Element
	if l.last.back != nil {
		ways = append(ways, kit.Button(kit.Press{Word: words.Undo, Icon: "content-undo", Do: l.undo}))
	}
	if l.last.way != nil {
		ways = append(ways, kit.Button(*l.last.way))
	}
	return kit.Following(kit.Notice(l.last.tone, l.last.title, l.last.body, ways...))
}

// was tells of a change, or of none any more.
func (l *lately) was(what *change) {
	l.last = what
	l.slot.Fill()
}

// adds says one thing more about the last change.
func (l *lately) adds(body string) {
	l.last.body = body
	l.slot.Fill()
}

// typed hears that a setting got another value.
func (l *lately) typed() {
	if l.last != nil && (!l.last.whole || l.last.back == nil) {
		l.was(nil)
	}
}

// moved hears that the form is about something else now. A way back stays.
func (l *lately) moved() {
	if l.last != nil && l.last.back == nil {
		l.was(nil)
	}
}

func (l *lately) undo() {
	if last := l.last; last != nil && last.back != nil {
		l.was(nil)
		last.back()
	}
}
