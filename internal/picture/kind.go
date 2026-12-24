package picture

import (
	"bytes"
	"encoding/binary"
)

// Kind is what a picture file is, told by what is in it. Its name says nothing:
// a phone app that saves a WebP under .jpg is ordinary.
type Kind string

// The kinds this package knows by sight. HEIC is known so it can be refused by
// its name - nothing here reads it.
const (
	JPG  Kind = "jpg"
	PNG  Kind = "png"
	GIF  Kind = "gif"
	BMP  Kind = "bmp"
	TIFF Kind = "tiff"
	WebP Kind = "webp"
	AVIF Kind = "avif"
	JXL  Kind = "jxl"
	HEIC Kind = "heic"
)

// SniffLen is how much of the start of a file KindOf wants.
const SniffLen = 64

// KindOf tells a picture by the start of its file, and says nothing about a file
// that is not one.
func KindOf(head []byte) Kind {
	for _, mark := range marks {
		if bytes.HasPrefix(head, []byte(mark.start)) {
			return mark.kind
		}
	}
	switch {
	case len(head) >= 12 && string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP":
		return WebP
	case len(head) >= 12 && string(head[4:8]) == "ftyp":
		return brandOf(head)
	case isBitmap(head):
		return BMP
	}
	return ""
}

var marks = []struct {
	start string
	kind  Kind
}{
	{"\xFF\xD8\xFF", JPG},
	{pngStart, PNG},
	{"GIF87a", GIF},
	{"GIF89a", GIF},
	{"II*\x00", TIFF},
	{"MM\x00*", TIFF},
	{"\xFF\x0A", JXL},
	{"\x00\x00\x00\x0CJXL \x0D\x0A\x87\x0A", JXL},
}

const pngStart = "\x89PNG\r\n\x1a\n"

// brandOf reads the brands of an ISO media file: the one it is, and the ones it
// can be read as. An iPhone photo and an AVIF are both such files.
func brandOf(head []byte) Kind {
	size := min(int(binary.BigEndian.Uint32(head)), len(head))
	kind := Kind("")
	for at := 8; at+4 <= size; at += 4 {
		switch string(head[at : at+4]) {
		case "avif", "avis":
			return AVIF
		case "heic", "heix", "heim", "heis", "hevc", "hevx", "mif1", "msf1":
			kind = HEIC
		}
		if at == 8 {
			at += 4 // the version of the first brand stands between it and the rest
		}
	}
	return kind
}

// isBitmap asks more than the two letters a BMP begins with, because a text
// file may begin with them too: the four bytes nobody uses are nought and the
// length of the header after them is one of those there are.
func isBitmap(head []byte) bool {
	if len(head) < 18 || string(head[:2]) != "BM" || binary.LittleEndian.Uint32(head[6:]) != 0 {
		return false
	}
	switch binary.LittleEndian.Uint32(head[14:]) {
	case 12, 40, 52, 56, 64, 108, 124:
		return true
	}
	return false
}
