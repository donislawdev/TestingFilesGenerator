package setting

import (
	"errors"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Remedy is what one button under a refusal puts in the box, and the words on
// it.
type Remedy struct {
	Label string
	Value string
}

// Remedies is what the buttons under a refusal put in a box holding held, in
// the order they stand - or nothing. Apart from the widgets so a guard can ask
// the very function the buttons are made from, for every format, without
// building a window for each (picturefixes_test.go).
func Remedies(err error, held string) []Remedy {
	var below *format.BelowMinimumError
	// No button for a floor: the size it names may be refused in turn
	// (format.BelowMinimumError.AtLeast).
	if !errors.As(err, &below) || below.Minimum <= 0 || below.AtLeast || strings.Contains(held, "-") {
		return nil
	}
	if asked, parsed := core.ParseSize(held); parsed != nil || asked != below.Requested {
		return nil
	}
	remedies := []Remedy{{Label: text.UseSmallestSize(core.ExactBytes(below.Minimum)), Value: strconv.FormatInt(below.Minimum, 10)}}
	if engine.OffersSmallest(err) {
		remedies = append(remedies, Remedy{Label: text.UseSmallestForEach(), Value: core.SizeSmallest})
	}
	return remedies
}
