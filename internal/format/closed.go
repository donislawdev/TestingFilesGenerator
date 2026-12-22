package format

import (
	"context"
	"fmt"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Unmeasured stands for the length of a picture planning did not encode,
// because the request is so far above the largest one that the answer cannot
// change which picture is drawn.
const Unmeasured int64 = -1

// Closed is a file an encoder writes from its first byte to its last, made the
// size asked for by padding in front of the piece that closes it - a GIF by a
// comment in front of the trailer, a PNG by a chunk in front of IEND.
//
// Only the closing piece is ever held back, and everything before it streams
// out as the encoder writes it. That matters because a picture can be very
// large.
type Closed struct {
	ID string
	// Head is how many bytes of structure the encoder writes in front of the
	// picture, and Closing how many bytes close the file.
	Head    int64
	Closing int
	// Encode writes the file with no padding in it.
	Encode func(w io.Writer) error
	// Closes is what is wrong with the last Closing bytes, nil when they are
	// the piece that closes this format. Both this and Opens answer with a
	// core.Defect, because only a fault in the program can produce either.
	Closes func(tail []byte) error
	// Opens is what is wrong with the head the encoder wrote, asked before
	// padding goes in right behind it. Left out by a format whose head has
	// one length whatever the picture.
	Opens func(head []byte) error
	// Takes is whether n bytes of padding can be written at all, and Pad
	// writes them. Pad is never asked for none.
	Takes func(n int64) bool
	Pad   func(ctx context.Context, w io.Writer, n int64) error
	// Front is how much of pad goes in front of a picture of that many bytes
	// for a cut after the first cutAt bytes of the whole file.
	Front func(pad, picture, cutAt, whole int64) int64
}

// Body is how many bytes the encoder writes before the closing piece. The
// bytes are counted and dropped, so nothing is held in memory.
func (c Closed) Body() (int64, error) {
	holder := &TailHolder{W: io.Discard, Keep: c.Closing}
	if err := c.Encode(holder); err != nil {
		return 0, err
	}
	return holder.Written, nil
}

// Write writes the file, whole bytes of it. body is what Body says, or
// Unmeasured, and then the padding is settled here, once the encoder is done.
//
// cutAt is where a damage will cut the file, zero when nothing does
// (Request.CutAt). With all of the padding behind the picture, as an uncut file
// has it, a large file cut at any share kept the whole picture and lost only
// padding. So for a cut the padding is split around the picture, and the cut
// keeps the share of the picture it keeps of the whole file. The picture still
// streams out, so the cut stops the encoder where it falls, and since the
// padding in front is sized from the picture's length, a picture planning did
// not measure is measured here first.
func (c Closed) Write(ctx context.Context, w io.Writer, whole, body, cutAt int64) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	cut := cutAt > 0 && cutAt < whole
	if cut && body == Unmeasured {
		measured, err := c.Body()
		if err != nil {
			return err
		}
		body = measured
	}
	if body == Unmeasured {
		return c.writeUnmeasured(ctx, w, whole)
	}

	// The map goes out before the bytes wherever the picture's length is
	// known, because a mark behind a cut never arrives.
	pad, err := c.padding(whole, body)
	if err != nil {
		return err
	}
	to, front := w, int64(0)
	if cut {
		front = c.Front(pad, body-c.Head, cutAt, whole)
		to = &AfterTheHead{W: w, Head: c.Head, Insert: c.inFront(ctx, front)}
	}
	MarkAround(w, c.Head, front, body-c.Head, pad-front, int64(c.Closing))

	holder, err := c.encoded(to, body)
	if err != nil {
		return err
	}
	return c.finish(ctx, w, pad-front, holder.Tail)
}

// writeUnmeasured writes a file whose picture planning did not encode, so what
// is left for padding is known only once the picture has gone out.
func (c Closed) writeUnmeasured(ctx context.Context, w io.Writer, whole int64) error {
	Mark(w, RoleStructure, 0, c.Head)
	Mark(w, RoleContent, c.Head, -1)
	holder, err := c.encoded(w, Unmeasured)
	if err != nil {
		return err
	}
	pad, err := c.padding(whole, holder.Written)
	if err != nil {
		return err
	}
	if pad > 0 {
		Mark(w, RolePadding, holder.Written, pad)
	}
	Mark(w, RoleEnd, whole-int64(c.Closing), int64(c.Closing))
	return c.finish(ctx, w, pad, holder.Tail)
}

// encoded sends the picture to w and holds back the piece that closes it,
// having checked that it is that piece and that the picture came to body bytes.
func (c Closed) encoded(w io.Writer, body int64) (*TailHolder, error) {
	holder := &TailHolder{W: w, Keep: c.Closing}
	if err := c.Encode(holder); err != nil {
		return nil, err
	}
	if body != Unmeasured && holder.Written != body {
		return nil, core.Defect(fmt.Errorf("%s: the picture encoded to %d B where planning said %d B", c.ID, holder.Written, body))
	}
	if err := c.Closes(holder.Tail); err != nil {
		return nil, err
	}
	return holder, nil
}

// finish writes the padding behind the picture and the piece that closes the
// file. The padding on both sides draws from the file's seed. Nobody reads it,
// and what is behind the picture lies past any cut.
func (c Closed) finish(ctx context.Context, w io.Writer, behind int64, tail []byte) error {
	if behind > 0 {
		if err := c.Pad(ctx, w, behind); err != nil {
			return err
		}
	}
	_, err := w.Write(tail)
	return err
}

// inFront is what goes in between the head and the picture: n bytes of
// padding, once the head has been looked at.
func (c Closed) inFront(ctx context.Context, n int64) func(io.Writer, []byte) error {
	return func(w io.Writer, head []byte) error {
		if c.Opens != nil {
			if err := c.Opens(head); err != nil {
				return err
			}
		}
		if n == 0 {
			return nil
		}
		return c.Pad(ctx, w, n)
	}
}

// padding is what is left of the file for padding beside a picture of body
// bytes. Planning refuses every size that leaves an amount no padding comes to,
// so one that arrives here means planning skipped the encoding when it should
// not have, and saying so beats writing a file of the wrong length.
func (c Closed) padding(whole, body int64) (int64, error) {
	pad := whole - body - int64(c.Closing)
	if pad != 0 && !c.Takes(pad) {
		return 0, core.Defect(fmt.Errorf("%s: the picture encodes to %d B, which leaves %d B of padding for a %d B file - ladderCeiling is wrong", c.ID, body, pad, whole))
	}
	return pad, nil
}
