package picture

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
)

// beside is what a file says beside its pixels, and everything here has to be
// asked for on its own: the decoders hand back pixels and nothing else.
//
// All of it is read from a file nobody vouches for, so every length is checked
// against what is there, and a part that does not add up is a part the file
// does not have rather than a reason not to read the photo.
type beside struct {
	// turned is how the photo has to be turned to stand upright, 1 to 8 as Exif
	// counts, and nought when nothing says.
	turned int
	// profile is the colour profile, whole.
	profile []byte
	// primaries and transfer are the colours by number (ITU-T H.273), for the
	// formats that say them so. Nought is not said.
	primaries, transfer int
	// space is the colours by what a PNG says of its lights, when it says them
	// neither by number nor by a profile.
	space *space
	// quality is that of a JPEG.
	quality int
	// several is a file of more than one picture: an animation, or pages.
	several bool
	// raw is a file of a camera's sensor, whose first picture is a stamp of a
	// hundred pixels to show in a list.
	raw bool
}

func besideOf(kind Kind, data []byte) beside {
	switch kind {
	case JPG:
		return besideJPEG(data)
	case PNG:
		return besidePNG(data)
	case GIF:
		return beside{several: gifMoves(data)}
	case WebP:
		return besideWebP(data)
	case TIFF:
		return besideTIFF(data)
	case AVIF:
		return beside{several: avifMoves(data)}
	default:
		return beside{}
	}
}

// avifMoves says whether an AVIF is one that holds a film beside its picture:
// one of the kinds its first part lists is avis (AVIF, section 6.2). The list
// follows the length and the name of the part, the main kind and its version.
func avifMoves(data []byte) bool {
	if len(data) < 16 {
		return false
	}
	for at := 8; at+4 <= min(int(binary.BigEndian.Uint32(data)), len(data)); at += 4 {
		if at != 12 && string(data[at:at+4]) == "avis" {
			return true
		}
	}
	return false
}

// exifName stands before the Exif part of a JPEG.
const exifName = "Exif\x00\x00"

func besideJPEG(data []byte) beside {
	var out beside
	var pieces [256][]byte
	marker, part, next := jpegPart(data, 2)
	for ; next > 0; marker, part, next = jpegPart(data, next) {
		switch {
		case marker == 0xE1 && out.turned == 0 && bytes.HasPrefix(part, []byte(exifName)):
			out.turned = turnedBy(part[len(exifName):])
		case marker == markerApp2 && bytes.HasPrefix(part, []byte(profileName)) && len(part) > len(profileName)+2:
			pieces[part[len(profileName)]] = part[len(profileName)+2:]
		case marker == markerTables && out.quality == 0:
			out.quality = qualityIn(part)
		}
	}
	for _, p := range pieces {
		out.profile = append(out.profile, p...)
	}
	return out
}

// jpegPart is the part of a JPEG that begins at a place, and where the next one
// does: nought where the photo itself begins or nothing can be read. A marker
// that stands alone has nothing in it.
func jpegPart(data []byte, at int) (marker byte, part []byte, next int) {
	if at+4 > len(data) || data[at] != 0xFF {
		return 0, nil, 0
	}
	marker = data[at+1]
	switch {
	case marker == 0xFF:
		return marker, nil, at + 1
	case marker == 0x01, marker >= 0xD0 && marker <= 0xD8:
		return marker, nil, at + 2
	}
	n := int(binary.BigEndian.Uint16(data[at+2:]))
	if marker == markerScan || marker == markerEnd || n < 2 || at+2+n > len(data) {
		return 0, nil, 0
	}
	return marker, data[at+4 : at+2+n], at + 2 + n
}

// qualityIn reads the quality off the first table of a segment, when that is the
// table for light.
func qualityIn(part []byte) int {
	if len(part) < 65 || part[0]&0x0F != 0 {
		return 0
	}
	var light [64]uint16
	wide := part[0]>>4 != 0
	if wide && len(part) < 129 {
		return 0
	}
	for i := range light {
		if wide {
			light[i] = binary.BigEndian.Uint16(part[1+2*i:])
		} else {
			light[i] = uint16(part[1+i])
		}
	}
	return QualityOf(light)
}

// mostProfile is the largest colour profile taken out of a PNG, where it is
// packed: a few hundred bytes can unpack to gigabytes. The largest in use, for
// printing presses, is about two megabytes.
const mostProfile = 4 << 20

func besidePNG(data []byte) beside {
	var out beside
	var gamma uint32
	var lights []byte
	screen := false
	for at := len(pngStart); at+12 <= len(data); {
		n := int64(binary.BigEndian.Uint32(data[at:]))
		if int64(at)+12+n > int64(len(data)) {
			break
		}
		name, part := string(data[at+4:at+8]), data[at+8:at+8+int(n)]
		at += 12 + int(n)
		switch name {
		case "iCCP":
			out.profile = profilePacked(part)
		case "cICP":
			out.primaries, out.transfer = coloursNumbered(part)
		case "sRGB":
			screen = true
		case "gAMA":
			gamma = gammaIn(part)
		case "cHRM":
			lights = part
		case "eXIf":
			out.turned = turnedBy(part)
		case "acTL":
			out.several = len(part) == 8 && binary.BigEndian.Uint32(part) > 1
		}
	}
	// The numbers stand above a profile, that above the word for an ordinary
	// screen, and the oldest two come last (PNG, third edition, 4.3, table 1).
	switch {
	case knownByNumber(out.primaries):
		out.profile = nil
	case out.profile == nil && !screen:
		out.space = spaceByGamma(gamma, lights)
	}
	return out
}

// gammaIn reads how bright a PNG says its numbers are.
func gammaIn(part []byte) uint32 {
	if len(part) != 4 {
		return 0
	}
	return binary.BigEndian.Uint32(part)
}

// coloursNumbered reads the two numbers a PNG names its colours by.
func coloursNumbered(part []byte) (primaries, transfer int) {
	if len(part) != 4 {
		return 0, 0
	}
	return int(part[0]), int(part[1])
}

func profilePacked(part []byte) []byte {
	_, rest, ok := bytes.Cut(part, []byte{0})
	if !ok || len(rest) < 2 || rest[0] != 0 {
		return nil
	}
	r, err := zlib.NewReader(bytes.NewReader(rest[1:]))
	if err != nil {
		return nil
	}
	out, err := io.ReadAll(io.LimitReader(r, mostProfile+1))
	if err != nil || len(out) > mostProfile {
		return nil
	}
	return out
}

func besideWebP(data []byte) beside {
	var out beside
	for at := 12; at+8 <= len(data); {
		n := int64(binary.LittleEndian.Uint32(data[at+4:]))
		if int64(at)+8+n > int64(len(data)) {
			break
		}
		name, part := string(data[at:at+4]), data[at+8:at+8+int(n)]
		at += 8 + int(n+n%2)
		switch name {
		case "VP8X":
			out.several = len(part) > 0 && part[0]&0x02 != 0
		case "ICCP":
			out.profile = part
		case "EXIF":
			// Some programs keep the name a JPEG has before it.
			out.turned = turnedBy(bytes.TrimPrefix(part, []byte(exifName)))
		}
	}
	return out
}

// The tags of a TIFF asked for. Exif is a TIFF without a picture.
const (
	tagKindOfPage = 254
	tagTurned     = 274
	tagProfile    = 34675
)

func besideTIFF(data []byte) beside {
	first, ok := firstPage(data)
	if !ok {
		return beside{}
	}
	out := beside{turned: first.number(tagTurned), profile: first.bytes(tagProfile), raw: first.number(tagKindOfPage)&1 != 0}
	// A camera keeps a small preview as a second page and marks it so. A page
	// without the mark is one that would be lost.
	for page, more := first.next(); more && !out.several; page, more = page.next() {
		out.several = page.number(tagKindOfPage)&1 == 0
	}
	return out
}

// turnedBy reads how a photo is turned from its Exif.
func turnedBy(exif []byte) int {
	page, ok := firstPage(exif)
	if !ok {
		return 0
	}
	if n := page.number(tagTurned); n >= 1 && n <= 8 {
		return n
	}
	return 0
}

// page is one directory of a TIFF.
type page struct {
	data    []byte
	order   binary.ByteOrder
	at      int64
	entries int64
	// before is how many pages came before, so a ring of them ends.
	before int
}

func firstPage(data []byte) (page, bool) {
	if len(data) < 8 {
		return page{}, false
	}
	p := page{data: data}
	switch string(data[:2]) {
	case "II":
		p.order = binary.LittleEndian
	case "MM":
		p.order = binary.BigEndian
	default:
		return page{}, false
	}
	return p.open(int64(p.order.Uint32(data[4:])))
}

func (p page) open(at int64) (page, bool) {
	if at < 8 || at+2 > int64(len(p.data)) {
		return page{}, false
	}
	p.at, p.entries = at+2, int64(p.order.Uint16(p.data[at:]))
	return p, p.at+12*p.entries <= int64(len(p.data))
}

// mostPages is how many pages are looked at for one that would be lost.
const mostPages = 64

func (p page) next() (page, bool) {
	at := p.at + 12*p.entries
	if at+4 > int64(len(p.data)) || p.before >= mostPages {
		return page{}, false
	}
	p.before++
	return p.open(int64(p.order.Uint32(p.data[at:])))
}

// entry is the twelve bytes of a tag, or nothing.
func (p page) entry(tag uint16) []byte {
	for i := range p.entries {
		e := p.data[p.at+12*i:][:12]
		if p.order.Uint16(e) == tag {
			return e
		}
	}
	return nil
}

// number is a tag that holds one short number, or nought.
func (p page) number(tag uint16) int {
	e := p.entry(tag)
	if e == nil {
		return 0
	}
	if p.order.Uint16(e[2:]) == 3 {
		return int(p.order.Uint16(e[8:]))
	}
	return int(p.order.Uint32(e[8:]) & 0xFFFF)
}

// bytes is a tag that holds a run of bytes kept elsewhere in the file.
func (p page) bytes(tag uint16) []byte {
	e := p.entry(tag)
	if e == nil {
		return nil
	}
	n, at := int64(p.order.Uint32(e[4:])), int64(p.order.Uint32(e[8:]))
	if n <= 4 || at+n > int64(len(p.data)) {
		return nil
	}
	return p.data[at : at+n]
}

// gifMoves says whether a GIF holds a second picture.
func gifMoves(data []byte) bool {
	if len(data) < 13 {
		return false
	}
	first := gifPicture(data, 13+gifColours(data[10]))
	return first > 0 && gifPicture(data, gifSkip(data, first+10+gifColours(data[first+9])+1)) > 0
}

// gifPicture is where the next picture of a GIF begins, past what may stand
// before it, or nought when there is none.
func gifPicture(data []byte, at int) int {
	for at < len(data) && data[at] == 0x21 {
		at = gifSkip(data, at+2)
	}
	if at+10 > len(data) || data[at] != 0x2C {
		return 0
	}
	return at
}

func gifColours(flags byte) int {
	if flags&0x80 == 0 {
		return 0
	}
	return 3 << (flags&7 + 1)
}

// gifSkip goes past a run of blocks, each of which begins with its length.
func gifSkip(data []byte, at int) int {
	for at < len(data) && data[at] != 0 {
		at += int(data[at]) + 1
	}
	return at + 1
}
