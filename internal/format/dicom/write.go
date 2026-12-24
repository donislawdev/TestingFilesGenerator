package dicom

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagelabel"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/pixels"
)

// order is what a request asks for, read once: which file, of whom, and how it
// is written. It says how long each part of the file is and writes it.
type order struct {
	entryfile.Values
	kind   kind
	syntax syntax
	exam   exam
	frames int
	seed   uint64
	label  string
}

func orderOf(v entryfile.Values, r format.Request) order {
	o := order{Values: v, kind: kinds[v.Of(Modality)], syntax: syntaxes[v.Of(TransferSyntax)], frames: 1, seed: r.Seed}
	if v.Of(Modality) == Ultrasound {
		o.frames = v.Number(Frames)
	}
	o.exam = examOf(r.Seed, r.Number, v.Of(Study), v.Of(Modality), v.Of(entryfile.Letters))
	if r.Label {
		o.label = r.PictureLabel(id)
	}
	return o
}

// frame is picture number n of the file. Each is the one before it moved a
// little, so a viewer shows a film and not one picture.
func (o order) frame(n, columns, rows int) frame {
	return frameOf(o.kind, columns, rows, o.seed+uint64(n)*4, o.label)
}

// class is what kind of object the file is.
func (o order) class() string {
	if o.frames > 1 {
		return o.kind.clip
	}
	return o.kind.class
}

// attributes is everything the file says before its pixels.
func (o order) attributes(columns, rows int) []byte {
	d := &dataset{syntax: o.syntax}
	if o.Of(entryfile.Letters) == entryfile.International {
		d.text(0x00080005, "CS", "ISO_IR 192")
	}
	d.text(0x00080008, "CS", o.kind.imageType...)
	d.text(sopClass, "UI", o.class())
	d.text(sopInstance, "UI", o.exam.instance)
	d.text(0x00080060, "CS", o.kind.modality)
	d.text(0x00081030, "LO", o.kind.description)
	d.text(0x00180015, "CS", o.kind.part)
	o.exam.describe(d, o.Of(Patient) == removed)
	o.kind.own(d, o.exam)
	o.pixelModule(d, columns, rows)
	if change := pitfalls[o.Of(entryfile.Pitfall)]; change != nil {
		change(d, o.exam)
	}
	return d.bytes()
}

// pixelModule is what a reader needs to make a picture of the pixels.
func (o order) pixelModule(d *dataset, columns, rows int) {
	d.number(0x00280002, o.kind.samples())
	d.text(0x00280004, "CS", o.kind.photometric())
	if o.kind.colour {
		d.number(0x00280006, 0)
	}
	if o.frames > 1 {
		d.text(0x00280008, "IS", strconv.Itoa(o.frames))
		// The attribute that says how long a frame lasts, and that one.
		d.add(0x00280009, "AT", o.syntax.order.AppendUint16(o.syntax.order.AppendUint16(nil, 0x0018), 0x1063))
		d.text(0x00181063, "DS", "40")
	}
	stated := rows
	if o.Of(entryfile.Pitfall) == "short-pixels" {
		stated = 2 * rows
	}
	d.number(rowCount, stated)
	d.number(0x00280011, columns)
	d.number(0x00280100, 8*o.kind.width())
	d.number(0x00280101, o.kind.stored)
	d.number(0x00280102, o.kind.stored-1)
	d.number(0x00280103, 0)
	// As long as the other answer, so the size of the attributes does not follow
	// the size of the picture.
	burned := "NO  "
	if o.label != "" && imagelabel.Fits(columns, len(o.label)) {
		burned = "YES "
	}
	d.text(0x00280301, "CS", burned)
}

// opening is the start of the file: 128 bytes no DICOM program reads, the
// letters DICM, and the attributes that say how the rest is written. Those are
// always explicit and in little-endian order.
func (o order) opening() []byte {
	uid, instance := o.syntax.uid, o.exam.instance
	pitfall := o.Of(entryfile.Pitfall)
	if pitfall == "wrong-syntax" {
		uid = syntaxes[claimed[o.Of(TransferSyntax)]].uid
	}
	if pitfall == "other-uid" {
		instance = o.exam.series
	}
	meta := &dataset{syntax: syntaxes[ExplicitLittle]}
	meta.add(0x00020001, "OB", []byte{0, 1})
	meta.text(0x00020002, "UI", o.class())
	meta.text(0x00020003, "UI", instance)
	meta.text(0x00020010, "UI", uid)
	meta.text(0x00020012, "UI", "2.25.152181362168415716772812332359108393043")
	meta.text(0x00020013, "SH", "TFG")
	rest := meta.bytes()

	var out []byte
	if pitfall != "no-preamble" {
		out = make([]byte, preamble, 1024)
		if pitfall == "exe-preamble" {
			copy(out, "MZ")
		}
		out = append(out, "DICM"...)
	}
	out = meta.header(out, 0x00020000, "UL", 4)
	return append(binary.LittleEndian.AppendUint32(out, uint32(len(rest))), rest...)
}

// head is everything before the attribute of the pixels.
func (o order) head(columns, rows int) []byte {
	return append(o.opening(), o.attributes(columns, rows)...)
}

// pixelHead is what stands in front of the first byte of the pixels, whose
// length is stated when they are not compressed.
func (o order) pixelHead(columns, rows int) []byte {
	switch {
	case o.syntax.compress != nil:
		// The list of where every frame begins may be left empty.
		return o.syntax.header(o.syntax.header(nil, pixelData, "OB", unknownLength), item, "", 0)
	case o.kind.width() == 1:
		return o.syntax.header(nil, pixelData, "OB", uint32(o.plain(columns, rows)))
	default:
		return o.syntax.header(nil, pixelData, "OW", uint32(o.plain(columns, rows)))
	}
}

// around is how many bytes of the file are neither pixels nor padding.
func (o order) around(columns, rows int) int64 {
	return int64(len(o.head(columns, rows))+len(o.pixelHead(columns, rows))) + o.syntax.tail()
}

// tail is what stands in front of the padding at the end of the file.
func (s syntax) tail() int64 { return int64(len(s.header(nil, trailingPadding, "OB", 0))) }

// plain is how many bytes the pixels take as they are, an even number of them.
func (o order) plain(columns, rows int) int64 {
	n := int64(columns) * int64(rows) * int64(o.frames) * int64(o.kind.samples()*o.kind.width())
	return n + n%2
}

// packedFrames is how long each frame is once compressed.
func (o order) packedFrames(ctx context.Context, columns, rows int) ([]int64, error) {
	sizes := make([]int64, o.frames)
	for n := range sizes {
		var err error
		if sizes[n], err = packed(ctx, o.syntax, o.frame(n, columns, rows)); err != nil {
			return nil, err
		}
	}
	return sizes, nil
}

// inFile is how many bytes these frames take in the file: a header in front of
// each and one that closes them, every one of an even length.
func (s syntax) inFile(sizes []int64) int64 {
	header := int64(len(s.header(nil, item, "", 0)))
	total := header
	for _, n := range sizes {
		total += header + n + n%2
	}
	return total
}

type generator struct{ settings []format.Property }

// preamble is how many bytes a file starts with that a DICOM program does not
// look at.
const preamble = 128

// BlankStart is those bytes, all of them zero but for the two letters a pitfall
// puts there, and none in a file that has none.
func (generator) BlankStart(settings map[string]string) int64 {
	if settings[entryfile.Pitfall] == "no-preamble" {
		return 0
	}
	return preamble
}

// memo is what writing needs to lay the same file out again.
type memo struct {
	seed          uint64
	number        int
	settings      map[string]string
	label         string
	columns, rows int
	// sizes is how long each frame is, for a file that is compressed.
	sizes []int64
	// rest is how many bytes stand in the padding attribute at the end, and
	// front how many bytes of padding stand before the pixels, in a file a damage
	// will cut (splitForACut). Such a file may have no attribute at the end.
	rest, front int64
	noTail      bool
}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	return g.PlanContext(context.Background(), r)
}

// PlanContext compresses the pictures of a compressed file to learn how long
// they are, so a run that is stopped stops here as well.
func (g generator) PlanContext(ctx context.Context, r format.Request) (format.Plan, error) {
	v, err := entryfile.Read(id, r.Properties, g.settings)
	if err != nil {
		return format.Plan{}, err
	}
	o := orderOf(v, r)
	m := memo{seed: r.Seed, number: r.Number, settings: r.Properties, label: o.label}
	bare, err := o.settle(ctx, r, &m)
	if err != nil {
		return format.Plan{}, err
	}
	if err := o.refuse(r.Bytes, bare, m); err != nil {
		return format.Plan{}, err
	}
	m.rest = r.Bytes - bare
	o.splitForACut(r, bare, &m)
	p := format.Plan{Bytes: r.Bytes, Exact: true, Determinism: format.DeterminismByte, Properties: o.facts(m)}
	if m.rest%2 == 1 {
		p.Notes = append(p.Notes, format.Note{Code: "odd_size", Detail: core.Says("dicom.OddSize",
			"Every value in a DICOM file has an even length, so in a file of an odd size the padding at its end has an odd one. Readers open the file, and some of them warn about it.")})
	}
	imagelabel.Tell(&p, o.label, m.columns, m.rows)
	p.Memo = m
	return p, nil
}

// settle chooses the picture and answers how many bytes the file takes without
// any padding.
func (o order) settle(ctx context.Context, r format.Request, m *memo) (bare int64, err error) {
	pixel := o.kind.samples() * o.kind.width()
	around := o.around(imagedim.Smallest, imagedim.Smallest)
	stored := pixels.Stored{
		ID: id, Around: around, Pixel: pixel, Longest: mostSide,
		Row: func(width int) int64 { return int64(width * pixel) },
	}
	one, most := r, o.mostForACut(r, around)
	// A picture of an odd number of bytes takes one more, hence the byte less.
	one.Bytes = around + (most-around-1)/int64(o.frames)
	if m.columns, m.rows, err = stored.Choose(one); err != nil {
		return 0, err
	}
	if o.syntax.compress == nil {
		return around + o.plain(m.columns, m.rows), nil
	}
	return o.compressed(ctx, r, m, around, most)
}

// compressed is settle for a file whose pictures are compressed and are to take
// no more than most bytes of it.
func (o order) compressed(ctx context.Context, r format.Request, m *memo, around, most int64) (bare int64, err error) {
	// smaller is a side nobody named made this much smaller, and a named one.
	smaller := func(setting string, side, to int) int {
		if r.Properties[setting] != "" {
			return side
		}
		return max(min(side, to), imagedim.Smallest)
	}
	longest := min(packedSide, int(core.Isqrt(uint64(packedPixels/o.frames))))
	columns, rows := smaller(imagedim.SettingWidth, m.columns, longest), smaller(imagedim.SettingHeight, m.rows, longest)
	if smaller(imagedim.SettingWidth, columns, 0)*smaller(imagedim.SettingHeight, rows, 0) == 1 {
		one := make([]int64, o.frames)
		for n := range one {
			one[n] = o.syntax.onePixel(o.frame(n, imagedim.Smallest, imagedim.Smallest))
		}
		if least := around + o.syntax.inFile(one); r.Bytes < least {
			m.columns, m.rows = imagedim.Smallest, imagedim.Smallest
			return least, nil
		}
	}
	if unpacked := around + o.plain(columns, rows); unpacked > mostBytes {
		// Refused before an hour is spent on packing it.
		m.columns, m.rows = columns, rows
		return unpacked, nil
	}
	for {
		m.columns, m.rows = columns, rows
		if m.sizes, err = o.packedFrames(ctx, columns, rows); err != nil {
			return 0, err
		}
		bare = around + o.syntax.inFile(m.sizes)
		// A picture of a few pixels can take more compressed than it does as it
		// is, so one nobody asked for by its size is made smaller until it fits.
		columns, rows = smaller(imagedim.SettingWidth, columns, columns*3/4), smaller(imagedim.SettingHeight, rows, rows*3/4)
		if bare <= most || (columns == m.columns && rows == m.rows) {
			return bare, nil
		}
	}
}

// refuse is the refusal of a file no DICOM file can be.
func (o order) refuse(asked, bare int64, m memo) error {
	switch {
	case bare > mostBytes:
		key := imagedim.SettingHeight
		if o.frames > 1 {
			key = Frames
		}
		return &format.PropertyValueError{Format: id, Key: key, Value: o.Of(key),
			Reason: core.Says("dicom.PixelsPastTheLimit", "%d frames of %dx%d pixels take %d B, and a DICOM file can say the length of up to %d B",
				core.A("Frames", o.frames), core.A("W", m.columns), core.A("H", m.rows), core.A("PixelBytes", bare), core.A("Maximum", int64(mostBytes)))}
	case asked < bare:
		return &format.BelowMinimumError{Format: name, Requested: asked, Minimum: bare,
			Reason: core.Says("dicom.HoldsThePicture", "a picture of %dx%d pixels and everything a DICOM file says about it take that much",
				core.A("W", m.columns), core.A("H", m.rows)),
			Hint: core.Says("format.AskForBOrMoreOr2", "Ask for %d B or more, or set a smaller width and height", core.A("Bare", bare))}
	case asked > mostBytes:
		return &format.AboveMaximumError{Format: name, Requested: asked, Maximum: mostBytes,
			Reason: core.Says("dicom.LengthsOfFourBytes", "a DICOM file states the length of its picture and of its padding in four bytes"),
			Hint:   core.Says("dicom.AskFor4GiBOrLess", "Ask for 4 GiB or less, or for more files.")}
	}
	return nil
}

// facts is what the manifest says: the settings, the picture that came of them
// and the identifiers an archive files it under.
func (o order) facts(m memo) map[string]any {
	facts := o.Facts()
	delete(facts, "encoding")
	maps.Copy(facts, map[string]any{
		"width": m.columns, "height": m.rows, Frames: o.frames, "bit_depth": o.kind.stored, "photometric": o.kind.photometric(),
		"sop_class_uid": o.class(), "sop_instance_uid": o.exam.instance, "study_instance_uid": o.exam.study, "series_instance_uid": o.exam.series,
	})
	return facts
}

func (g generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", id))
	}
	v, err := entryfile.Read(id, m.settings, g.settings)
	if err != nil {
		return err
	}
	o := orderOf(v, format.Request{Seed: m.seed, Number: m.number})
	o.label = m.label

	head, pixelHead, body := o.head(m.columns, m.rows), o.pixelHead(m.columns, m.rows), o.plain(m.columns, m.rows)
	if m.sizes != nil {
		body = o.syntax.inFile(m.sizes)
	}
	before := int64(len(head))
	at := before + m.front + int64(len(pixelHead))
	format.Mark(w, format.RoleStructure, 0, before)
	if m.front > 0 {
		format.Mark(w, format.RolePadding, before, m.front)
	}
	format.Mark(w, format.RoleStructure, before+m.front, int64(len(pixelHead)))
	format.Mark(w, format.RoleContent, at, body)
	format.Mark(w, format.RolePadding, at+body, p.Bytes-at-body)
	if err := core.WriteAll(w, head); err != nil {
		return err
	}
	if err := o.syntax.writeFront(ctx, w, m); err != nil {
		return err
	}
	if err := core.WriteAll(w, pixelHead); err != nil {
		return err
	}
	if err := o.writePixels(ctx, w, m); err != nil || m.noTail {
		return err
	}
	// The one byte of an odd size belongs here: after the last attribute dcmtk
	// refuses the file (docs/DICOM-2026-12-23.md section 3).
	if err := core.WriteAll(w, o.syntax.header(nil, trailingPadding, "OB", uint32(m.rest))); err != nil {
		return err
	}
	return core.WriteRandomBE(ctx, w, m.seed, m.rest)
}

// writePixels writes every frame, one after another.
func (o order) writePixels(ctx context.Context, w io.Writer, m memo) error {
	if m.sizes != nil {
		return o.writePacked(ctx, w, m)
	}
	for n := range o.frames {
		if err := o.frame(n, m.columns, m.rows).writePlain(ctx, w, o.syntax); err != nil {
			return err
		}
	}
	return core.WriteAll(w, make([]byte, o.plain(m.columns, m.rows)-int64(o.frames)*int64(m.rows)*int64(m.columns*o.kind.samples()*o.kind.width())))
}

// writePacked writes every frame compressed, each under a header of its own.
func (o order) writePacked(ctx context.Context, w io.Writer, m memo) error {
	for n, size := range m.sizes {
		if err := core.WriteAll(w, o.syntax.header(nil, item, "", uint32(size+size%2))); err != nil {
			return err
		}
		if err := o.syntax.compress(ctx, w, o.frame(n, m.columns, m.rows)); err != nil {
			return err
		}
		if err := core.WriteAll(w, make([]byte, size%2)); err != nil {
			return err
		}
	}
	return core.WriteAll(w, o.syntax.header(nil, sequenceEnd, "", 0))
}
