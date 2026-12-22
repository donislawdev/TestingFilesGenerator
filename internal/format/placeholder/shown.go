package placeholder

import (
	"image"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagelabel"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/pixels"
)

// Shown is what one file of a format with a content setting shows: the test
// picture or a placeholder, at one size, from one seed.
type Shown struct {
	Width, Height int
	Seed          uint64
	// Label is empty when the request asked for none.
	Label string
	// Look is what the picture shows, and Text the words of a placeholder with
	// this file's numbers in them. A test picture has neither.
	Look Settings
	Text string
}

// Show is what file number shows at this size.
func (s Settings) Show(r format.Request, label string, width, height int) Shown {
	return Shown{Width: width, Height: height, Seed: r.Seed, Label: label, Look: s, Text: s.Expand(r.Number, width, height)}
}

// Picture is the picture itself. It comes from the seed alone, and it codes to
// little next to any realistic size, so the padding carries the difference.
func (s Shown) Picture() *image.RGBA {
	if !s.Look.Placeholder() {
		return pixels.Picture(s.Width, s.Height, s.Seed, s.Label)
	}
	img := image.NewRGBA(image.Rect(0, 0, s.Width, s.Height))
	Draw(img, s.Look.Look(s.Text, s.Label))
	return img
}

// Tell puts in the plan whether the picture carries its label, and for a
// placeholder what it shows.
func (s Shown) Tell(p *format.Plan) {
	if !s.Look.Placeholder() {
		imagelabel.Tell(p, s.Label, s.Width, s.Height)
		s.Look.Describe(p.Properties, "", Drawn{})
		return
	}
	drawn := Measure(s.Width, s.Height, s.Look.Look(s.Text, s.Label))
	p.Properties[format.PropertyLabelEmbedded], p.Notes = Claim(drawn, s.Label, s.Width, s.Height, p.Notes)
	s.Look.Describe(p.Properties, s.Text, drawn)
}
