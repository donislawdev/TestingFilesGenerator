package gif

import (
	"bytes"
	"fmt"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// loopExtensionSize is the application extension the encoder writes after the
// colour table of a picture that moves: introducer, label, block size, the
// eleven bytes of NETSCAPE2.0, a three byte sub block with the loop count, and
// the terminator.
const loopExtensionSize = 3 + 11 + 4 + 1

// loopExtensionStart is how that extension opens.
var loopExtensionStart = []byte("\x21\xff\x0bNETSCAPE2.0")

// headBytes is how long the head the encoder writes in front of the first
// frame is: the signature and screen descriptor, the colour table, and the loop
// extension when the picture moves. The map counts it as structure - the colour
// table is a table the frames are read through, and the frames are what a
// reader hands back (docs/TRUNCATE-2026-11-11.md section 9.4).
func headBytes(m drawing) int64 {
	n := int64(screenHeader + 3*paletteSize(m.width, m.height))
	if m.frames > 1 {
		n += loopExtensionSize
	}
	return n
}

// checkHead is whether the head that went out before the comment is the head
// the encoder wrote: the screen descriptor, the colour table its packed field
// announces, of the size planning counted, and for a picture that moves the
// loop extension right after it - nothing more and nothing less. A head of
// another length puts the comment inside the colour table or a frame.
func checkHead(got []byte, m drawing) error {
	if len(got) < screenHeader {
		return core.Defect(fmt.Errorf("gif: %d B went out before the comment, less than the screen descriptor", len(got)))
	}
	table, packed := 0, got[10]
	if packed&0x80 != 0 {
		table = 3 << (packed&0x07 + 1)
	}
	if want := 3 * paletteSize(m.width, m.height); table != want {
		return core.Defect(fmt.Errorf("gif: the encoder's colour table is %d B where planning counted %d B", table, want))
	}
	head := screenHeader + table
	if m.frames > 1 {
		head += loopExtensionSize
	}
	if len(got) != head {
		return core.Defect(fmt.Errorf("gif: %d B went out before the comment where the encoder's head is %d B", len(got), head))
	}
	if m.frames > 1 {
		loop := got[screenHeader+table:]
		if !bytes.HasPrefix(loop, loopExtensionStart) || loop[len(loop)-1] != 0 {
			return core.Defect(fmt.Errorf("gif: the encoder did not write the loop extension right after the colour table"))
		}
	}
	return nil
}

// frontPadding is how much of the padding, as a comment, goes in front of the
// first frame, so that a cut after the first cutAt bytes of a whole file keeps
// frames*cutAt/whole bytes of the frames.
//
// A comment is nothing, three bytes or at least five, so both sides are
// rounded to that. Where they cannot land exactly, the front grows - at most
// four bytes - which moves the frames later and cuts more of them, the "at
// least" missing promises. The one way it can keep more is a padding too short
// for the frames the cut should take: there all of it goes in front, and the cut
// keeps at most one byte more than the share (docs/TRUNCATE-2026-11-11.md
// section 9.5). The manifest's cut reports what was kept either way.
func frontPadding(pad, frames, head, cutAt, whole int64) int64 {
	if pad == 0 || cutAt <= 0 || cutAt >= whole {
		return 0
	}
	front := format.PaddingInFront(head, frames, cutAt, whole)
	if front <= 0 {
		return 0
	}
	for ; front < pad; front++ {
		if isComment(front) && isComment(pad-front) {
			return front
		}
	}
	return pad
}

// isComment is whether n bytes can be spent as one comment extension, or as
// none at all.
func isComment(n int64) bool {
	return n == 0 || n == emptyComment || n >= smallestCarryingComment
}
