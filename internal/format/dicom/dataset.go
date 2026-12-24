package dicom

import (
	"cmp"
	"encoding/binary"
	"slices"
	"strings"
)

// syntax is a transfer syntax: how the attributes and the pixels are written.
type syntax struct {
	uid   string
	order binary.AppendByteOrder
	// implicit leaves the type of a value out.
	implicit bool
	// compress writes one frame of the picture, nil where its pixels stand as
	// they are, and onePixel is the most a frame of one pixel takes then.
	compress compressor
	onePixel func(f frame) int64
}

// syntaxes is every transfer syntax by the value of its setting. The two that
// compress write their attributes the way explicit-little does.
var syntaxes = map[string]syntax{
	ExplicitLittle: {uid: "1.2.840.10008.1.2.1", order: binary.LittleEndian},
	ImplicitLittle: {uid: "1.2.840.10008.1.2", order: binary.LittleEndian, implicit: true},
	ExplicitBig:    {uid: "1.2.840.10008.1.2.2", order: binary.BigEndian},
	RLE:            {uid: "1.2.840.10008.1.2.5", order: binary.LittleEndian, compress: writeRLE, onePixel: mostRLE},
	JPEGLossless:   {uid: "1.2.840.10008.1.2.4.70", order: binary.LittleEndian, compress: writeLosslessJPEG, onePixel: mostLosslessJPEG},
}

// tag is the name of an attribute, its group in the upper half.
type tag uint32

// unknownLength is what stands for the length of compressed pixels, which end
// with a mark instead.
const unknownLength = 1<<32 - 1

// The attributes the rest of the package names more than once.
const (
	sopClass     tag = 0x00080016
	sopInstance  tag = 0x00080018
	patientName  tag = 0x00100010
	patientBirth tag = 0x00100030
	laterality   tag = 0x00200060
	rowCount     tag = 0x00280010
	pixelData    tag = 0x7FE00010
	// privateOwner says whose the private attributes of a group are, and
	// frontPadding is ours, the last ones there can be before the pixels.
	privateOwner tag = 0x7FDF0010
	frontPadding tag = 0x7FDF1001
	// trailingPadding is the attribute the standard sets aside for bytes that
	// mean nothing (PS3.10 section 7.2), and the last one a file can have.
	trailingPadding tag = 0xFFFCFFFC
	item            tag = 0xFFFEE000
	sequenceEnd     tag = 0xFFFEE0DD
)

// element is one attribute with its value as the file holds it.
type element struct {
	tag   tag
	vr    string
	value []byte
}

// dataset is the attributes of a file, put in whatever order a person reads
// them in and written in the order of their tags.
type dataset struct {
	syntax
	elements []element
}

// add puts an attribute in, in place of the one that has its tag already.
func (d *dataset) add(t tag, vr string, value []byte) {
	d.drop(t)
	d.elements = append(d.elements, element{t, vr, value})
}

func (d *dataset) drop(t tag) {
	d.elements = slices.DeleteFunc(d.elements, func(e element) bool { return e.tag == t })
}

// text is an attribute of one text or of several. Every value of a file has an
// even length, so a text of an odd one ends with a space, and an identifier
// with a zero byte.
func (d *dataset) text(t tag, vr string, values ...string) {
	value := []byte(strings.Join(values, `\`))
	if len(value)%2 == 1 {
		if vr == "UI" {
			value = append(value, 0)
		} else {
			value = append(value, ' ')
		}
	}
	d.add(t, vr, value)
}

// number is an attribute of one number of two bytes.
func (d *dataset) number(t tag, n int) { d.add(t, "US", d.order.AppendUint16(nil, uint16(n))) }

// bytes is every attribute as the file holds it.
func (d *dataset) bytes() []byte {
	slices.SortFunc(d.elements, func(a, b element) int { return cmp.Compare(a.tag, b.tag) })
	var out []byte
	for _, e := range d.elements {
		out = append(d.header(out, e.tag, e.vr, uint32(len(e.value))), e.value...)
	}
	return out
}

// header is what stands in front of a value: the tag, the type and the length.
// The types that can be long have two empty bytes and a length of four.
func (s syntax) header(dst []byte, t tag, vr string, length uint32) []byte {
	dst = s.order.AppendUint16(s.order.AppendUint16(dst, uint16(t>>16)), uint16(t))
	switch {
	case s.implicit || vr == "":
		return s.order.AppendUint32(dst, length)
	case vr == "OB" || vr == "OW":
		return s.order.AppendUint32(append(append(dst, vr...), 0, 0), length)
	default:
		return s.order.AppendUint16(append(dst, vr...), uint16(length))
	}
}
