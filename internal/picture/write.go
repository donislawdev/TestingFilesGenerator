package picture

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"

	"github.com/gen2brain/gav1d/avif"
	"github.com/gen2brain/jxl"
)

// WritePNG is a picture as a PNG, packed as tightly as it goes. A colour profile
// goes with it when there is one. quick is for a try, whose size alone is wanted:
// ten times as fast and a sixteenth larger (nine million pixels, 2026-12-24).
func WritePNG(m image.Image, profile []byte, quick bool) ([]byte, error) {
	level := png.BestCompression
	if quick {
		level = png.DefaultCompression
	}
	var out bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: level}).Encode(&out, m); err != nil {
		return nil, err
	}
	if len(profile) == 0 {
		return out.Bytes(), nil
	}
	return withProfile(out.Bytes(), profile)
}

// pngHead is how long the start of a PNG is, up to the end of its first part,
// after which a profile stands.
const pngHead = len(pngStart) + 12 + 13

func withProfile(file, profile []byte) ([]byte, error) {
	part := bytes.NewBufferString("iCCPICC profile\x00\x00")
	z := zlib.NewWriter(part)
	if _, err := z.Write(profile); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	out := append([]byte{}, file[:pngHead]...)
	out = binary.BigEndian.AppendUint32(out, uint32(part.Len()-4))
	out = append(out, part.Bytes()...)
	out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(part.Bytes()))
	return append(out, file[pngHead:]...), nil
}

// The two newer kinds are written by the libraries this program makes such files
// with. A quality costs a whole file there, so the settings are the ones that
// take a second and not ten for a photo of a phone (measured on 2026-12-24,
// docs/TOOLS-PHOTO-DUPLICATES-2026-12-24.md, section 2).
const (
	avifSpeed = 8  // of the file, and
	avifQuick = 10 // of the tries, four times as fast and up to a tenth larger
	jxlEffort = 2
)

// WriteAVIF is a picture as an AVIF of a quality from 1 to 100. quick is for a
// try, whose size alone is wanted. The bytes do not depend on the threads.
func WriteAVIF(m image.Image, quality, threads int, quick bool) ([]byte, error) {
	speed := avifSpeed
	if quick {
		speed = avifQuick
	}
	var out bytes.Buffer
	err := avif.Encode(&out, m, avif.EncodeOptions{Quality: quality, QualityAlpha: quality, Speed: speed, Threads: threads})
	return out.Bytes(), err
}

// WriteJXL is a picture as a JPEG XL of a quality from 1 to 100. The bytes do
// not depend on the threads.
func WriteJXL(m image.Image, quality, threads int) ([]byte, error) {
	var out bytes.Buffer
	err := jxl.Encode(&out, m, jxl.EncodeOptions{Quality: quality, Effort: jxlEffort, Threads: threads})
	return out.Bytes(), err
}
