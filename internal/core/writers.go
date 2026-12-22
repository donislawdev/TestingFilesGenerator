package core

import (
	"context"
	"encoding/binary"
	"io"
)

// Counter is a writer that counts what it is given and keeps none of it. It is
// how a format learns how long something comes to before a file is there to put
// it in.
type Counter struct{ N int64 }

func (c *Counter) Write(p []byte) (int, error) {
	c.N += int64(len(p))
	return len(p), nil
}

// chunkSize is how much Chunks gathers before it writes, and so how often a
// run that was stopped is noticed.
const chunkSize = 32 * 1024

// Chunks builds what a format repeats - a million links, a hundred thousand
// levels of nesting - and writes it a chunk at a time, asking before each write
// whether the run was stopped. After the first error it builds nothing more,
// and Close says what the error was.
type Chunks struct {
	ctx context.Context
	w   io.Writer
	buf []byte
	err error
}

// NewChunks writes to w for as long as ctx is not cancelled.
func NewChunks(ctx context.Context, w io.Writer) *Chunks {
	return &Chunks{ctx: ctx, w: w, buf: make([]byte, 0, chunkSize+1024)}
}

// Add puts pieces on the end, one after the other.
func (c *Chunks) Add(pieces ...string) {
	if c.err != nil {
		return
	}
	for _, p := range pieces {
		c.buf = append(c.buf, p...)
	}
	c.writeFull()
}

// Build hands over what is gathered so far to something that appends to it.
func (c *Chunks) Build(appending func(dst []byte) []byte) {
	if c.err != nil {
		return
	}
	c.buf = appending(c.buf)
	c.writeFull()
}

// Err is what stopped the writing, or nil while it goes on. A long loop asks
// it, so that it ends soon after the run does.
func (c *Chunks) Err() error { return c.err }

// Close writes what is left, or says why nothing more was written.
func (c *Chunks) Close() error {
	if c.err != nil {
		return c.err
	}
	return WriteAll(c.w, c.buf)
}

// writeFull writes what was gathered once it is a whole chunk.
func (c *Chunks) writeFull() {
	if len(c.buf) < chunkSize {
		return
	}
	if c.err = c.ctx.Err(); c.err == nil {
		c.err = WriteAll(c.w, c.buf)
	}
	c.buf = c.buf[:0]
}

// WriteUint32LE writes one number in four bytes, the smallest first, the way
// the headers of a RIFF file hold them.
func WriteUint32LE(w io.Writer, v uint32) error {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	return WriteAll(w, b[:])
}
