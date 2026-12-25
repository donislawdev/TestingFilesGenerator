package parts

import (
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
)

// roomForWords is the width words need, worked out without loading a font of
// the system for the letters this program carries none for.
//
// The list of languages names each language in its own letters, so measuring
// the four names in Chinese, Japanese and Korean made the toolkit find, read
// and keep a system font for each of them - when the window opened, for
// everybody, whether or not anybody ever looked at the list. The live heap
// after the start was 104 MB with them, 79 MB of it those fonts (tools/probes/
// guilag, 2026-12-25). Opening the list still loads them, because then they
// are drawn.
//
// These letters are drawn on a square: one is as wide as the text is high in
// every font made for them, or a little narrower. So the answer is never too
// small for them, and it is exact for the rest.
func roomForWords(words string, size float32, style fyne.TextStyle) float32 {
	var ours strings.Builder
	squares := 0
	for _, r := range words {
		if drawnOnASquare(r) {
			squares++
			continue
		}
		ours.WriteRune(r)
	}
	room := float32(squares) * size
	if ours.Len() > 0 {
		room += fyne.MeasureText(ours.String(), size, style).Width
	}
	return room
}

// drawnOnASquare is whether a letter belongs to the Chinese, Japanese or
// Korean script.
func drawnOnASquare(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}
