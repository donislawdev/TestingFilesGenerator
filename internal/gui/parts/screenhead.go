package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// The head of a screen: its title, the sentence under it, and a button for
// the whole screen beside the title where a screen has one.

// Title is the one line that says what a screen is for.
//
// Bigger than a field's name rather than the same size in the same weight,
// which is what it was until 2026-08-11: the title of the screen and the label
// of every field were one style, so nothing led the eye and the first point of
// the UX section 7 checklist - squint, and see what stands out - had no answer.
func Title(text string) fyne.CanvasObject {
	return oneLine(text, theme.SizeNameSubHeadingText)
}

// Subtitle is the one quiet sentence under a screen's title, saying what the
// screen is for.
//
// It exists because every work screen had two names until 2026-09-15: the word
// on its tab and a title that said something else - "Single batch" over a
// screen headed "Generate files". One vocabulary now: the tab's word is the
// title, and what the title used to say is this sentence, in the colour of a
// hint rather than of a value, so it reads as an explanation of the word above
// it and not as a second heading competing with it.
//
// Wrapping words rather than canvas words, because a sentence wraps and a
// name does not - the same split words and Prose make. Its colour is the
// hint's, the same step the words on the strip stand at when they are not
// chosen, so the head of a screen has one quiet colour and not two. QuietText,
// because the toolkit draws a low importance label in the DISABLED colour, and
// this palette keeps that a step brighter than a hint on purpose - see
// ColorNameDisabled in theme.go.
func Subtitle(sentence string) fyne.CanvasObject {
	subtitle := NewQuietText(sentence)
	subtitle.Wrapping = fyne.TextWrapWord
	return subtitle
}

// Titled is what stands above a screen's sections: its name, and under it the
// sentence saying what it is for. The two are one step apart, the step a
// field's name keeps from its box, because they are one thing read together.
func Titled(name, sentence string) fyne.CanvasObject {
	return Column(GapLabel, Title(name), Subtitle(sentence))
}

// TitledWith is Titled with a button at the right end of the title's line, for
// a press that acts on the whole screen rather than on one section of it -
// Open recipe on Several batches. There by the owner's choice of 2026-12-07:
// in the bar at the foot the button pushed Preview and Generate onto a second
// line at every width, because the bar is as wide as the form, not the window.
func TitledWith(name, sentence string, action fyne.CanvasObject) fyne.CanvasObject {
	return Column(GapLabel, container.New(titleLine{}, Title(name), action), Subtitle(sentence))
}

// titleLine is a title and one thing at the right end of its line, centred on
// it. The line is as tall as the title, and the thing stands out of it above
// and below by half of what it is taller - so the title and the sentence under
// it stand where they stand on a screen without one, and nothing moves when
// the tab changes. Measured on 2026-12-07: a button is 28.9 px against a title
// line of 24.2 px, under the GapLabel of 8 px above the sentence. A guard
// measures the rendered head rather than trusting these numbers.
//
// The title gets what the thing leaves, and ends in an ellipsis before it
// rather than running under it (oneLine). A hidden thing leaves it the line.
type titleLine struct{}

func (titleLine) MinSize(objects []fyne.CanvasObject) fyne.Size {
	title, end := objects[0].MinSize(), objects[1].MinSize()
	return fyne.NewSize(title.Width+GapColumns+end.Width, title.Height)
}

func (titleLine) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	title, end := objects[0], objects[1]
	left := size.Width
	if end.Visible() {
		at := end.MinSize()
		end.Resize(at)
		end.Move(fyne.NewPos(size.Width-at.Width, (size.Height-at.Height)/2))
		left = fyne.Max(size.Width-at.Width-GapColumns, 0)
	}
	title.Resize(fyne.NewSize(left, size.Height))
	title.Move(fyne.NewPos(0, 0))
}
