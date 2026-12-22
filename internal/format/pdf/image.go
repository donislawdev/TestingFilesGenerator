package pdf

// The picture a page can show: the same one on every page of every file,
// made once for the whole program.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/placeholder"
)

const (
	imagesNone = "none"
	imagesJPG  = "jpg"
	imagesPNG  = "png"

	// pictureWidth and pictureHeight are the picture's size in pixels, three
	// to two like a photograph.
	pictureWidth  = 360
	pictureHeight = 240
	// imageMost is the tallest a picture is drawn, in points - 180 wide, so
	// it fits across the narrowest paper inside the margins.
	imageMost = 120
	// imageAbove is how far above the baseline of the line it stands in for
	// a picture's top edge is: the height of a capital of the body text, so
	// the space above it is the space between two lines of text.
	imageAbove = 8
	// imageName is what a page's content calls the picture.
	imageName = "Im1"
)

// pictureLook is what the picture shows: its size, on the grey of a picture
// nobody has filled in yet, with the guides that tell its edges from the page.
var pictureLook = placeholder.Look{
	Text:       fmt.Sprintf("%d \xc3\x97 %d", pictureWidth, pictureHeight),
	Background: color.RGBA{0xcc, 0xcc, 0xcc, 0xff},
	Foreground: color.RGBA{0x55, 0x55, 0x55, 0xff},
	Guides:     true,
}

// encodedPicture is the picture as a PDF image takes it: the entries of its
// dictionary after the size, and its stream.
type encodedPicture struct {
	entries string
	data    []byte
}

// pictures is the picture in both forms, made the first time a document
// asks for one.
//
// Not a package variable, as jpg's declaredMinimumBytes and targz's framing
// are: made at startup it cost every run of the program 4 to 5 ms - tfg
// version took 47.6 to 48.0 ms without it and 4.2 to 5.3 ms more with it, the
// median of 21 runs each, interleaved, four rounds on 2026-12-15 - a window,
// a recipe check and a run without a PDF in it alike, for a picture only a
// document asking for one shows. Leaving the words out of it saved under a
// millisecond. Documents are planned beside each other, so the first two can
// ask at once, and the once is what hands both the same picture.
var pictures = sync.OnceValues(encodePictures)

// encodePictures draws the picture and encodes it as a JPEG and as the
// compressed rows of a PNG.
func encodePictures() (map[string]encodedPicture, error) {
	img := image.NewRGBA(image.Rect(0, 0, pictureWidth, pictureHeight))
	placeholder.Draw(img, pictureLook)

	var j bytes.Buffer
	if err := jpeg.Encode(&j, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	var p bytes.Buffer
	if err := png.Encode(&p, img); err != nil {
		return nil, err
	}
	rows, err := pngRows(p.Bytes())
	if err != nil {
		return nil, err
	}
	size := fmt.Sprintf("/Width %d/Height %d/ColorSpace/DeviceRGB/BitsPerComponent 8", pictureWidth, pictureHeight)
	return map[string]encodedPicture{
		imagesJPG: {size + "/Filter/DCTDecode", j.Bytes()},
		// The rows as the PNG stores them, each behind the filter it was
		// written with, which the predictor tells the reader to undo.
		imagesPNG: {size + fmt.Sprintf("/Filter/FlateDecode/DecodeParms<</Predictor 15/Colors 3/BitsPerComponent 8/Columns %d>>", pictureWidth), rows},
	}, nil
}

// pictureOf is the picture the pages of a document with these settings
// show, nil for none. The picture is this package's own, so a picture that
// cannot be made is a fault and not a refusal.
func pictureOf(o options) (*encodedPicture, error) {
	if o.images == imagesNone {
		return nil, nil
	}
	all, err := pictures()
	if err != nil {
		return nil, core.Defect(err)
	}
	p := all[o.images]
	return &p, nil
}

// pngRows is the compressed picture data of a PNG of eight bit RGB without
// interlacing - its IDAT chunks joined - and an error for any other PNG.
func pngRows(file []byte) ([]byte, error) {
	const signature = "\x89PNG\r\n\x1a\n"
	if !bytes.HasPrefix(file, []byte(signature)) {
		return nil, core.Defect(errors.New("pdf: the picture is not a PNG"))
	}
	var rows []byte
	for at := len(signature); at+8 <= len(file); {
		kind, data, err := pngChunk(file, at)
		if err != nil {
			return nil, err
		}
		// Bit depth 8, colour type 2 (RGB), interlace 0.
		if kind == "IHDR" && (len(data) != 13 || data[8] != 8 || data[9] != 2 || data[12] != 0) {
			return nil, core.Defect(fmt.Errorf("pdf: the PNG of the picture is not 8 bit RGB without interlacing: % x", data))
		}
		if kind == "IDAT" {
			rows = append(rows, data...)
		}
		at += 12 + len(data)
	}
	if len(rows) == 0 {
		return nil, core.Defect(errors.New("pdf: the PNG of the picture has no data"))
	}
	return rows, nil
}

// pngChunk is the kind and the data of the chunk of a PNG that starts at.
func pngChunk(file []byte, at int) (string, []byte, error) {
	n := int(binary.BigEndian.Uint32(file[at:]))
	if at+12+n > len(file) {
		return "", nil, core.Defect(errors.New("pdf: the PNG of the picture ends inside a chunk"))
	}
	return string(file[at+4 : at+8]), file[at+8 : at+8+n], nil
}

// pictureObject is the image object of the picture p.
func pictureObject(p encodedPicture) object {
	return object{value: "/Type/XObject/Subtype/Image" + p.entries, stream: p.data, isStream: true, binary: true}
}

// drawnPictures is what page i adds to its resources for the pictures it draws:
// the scan of it and the picture, by name, and nothing for a page without -
// which keeps the bytes it always had. A blank page draws no picture, and its
// scan only when the pages are scans.
func drawnPictures(n numbers, i int, blank bool) string {
	var names string
	if n.scans > 0 {
		names += fmt.Sprintf("/%s %s", scanName, ref(n.scans+i))
	}
	if n.picture > 0 && !blank {
		names += fmt.Sprintf("/%s %s", imageName, ref(n.picture))
	}
	if names == "" {
		return ""
	}
	return "/XObject<<" + names + ">>"
}

// drawPicture is the content that draws the picture with its top left corner
// at x, top and h points tall.
func drawPicture(x, top, h int) string {
	w := h * pictureWidth / pictureHeight
	return fmt.Sprintf("q\n%d 0 0 %d %d %d cm\n/%s Do\nQ\n", w, h, x, top-h, imageName)
}
