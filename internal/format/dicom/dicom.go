// Package dicom generates DICOM files, the format hospitals keep the pictures of
// examinations in.
//
// Written by hand from the standard (PS3.3, PS3.5 and PS3.10), because the
// bytes of a file may not follow a library that changes. The picture is the test
// picture every format here draws and the patient is nobody. What readers make
// of each setting was measured on 2026-12-23 with pydicom, GDCM, dcmtk and the
// validator dciodvfy (docs/DICOM-2026-12-23.md).
package dicom

import (
	"fmt"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
)

const (
	id   = "dicom"
	name = "DICOM"
)

// Setting names. Public names, so each is spelled once.
const (
	Modality       = "modality"
	TransferSyntax = "transfer_syntax"
	Frames         = "frames"
	Patient        = "patient"
	Study          = "study"
)

// The values of modality.
const (
	CT               = "ct"
	MR               = "mr"
	XRay             = "xray"
	Ultrasound       = "ultrasound"
	SecondaryCapture = "secondary-capture"
)

// The values of transfer_syntax.
const (
	ExplicitLittle = "explicit-little"
	ImplicitLittle = "implicit-little"
	ExplicitBig    = "explicit-big"
	RLE            = "rle"
	JPEGLossless   = "jpeg-lossless"
)

// The values of patient.
const (
	madeUp  = "made-up"
	removed = "removed"
)

const (
	mostFrames = 1000
	// mostSide is the longest side of a picture here, as in the other formats
	// that keep their pixels. The format itself goes to 65535.
	mostSide = 20000
	// packedSide is the longest side nobody asked for of a compressed picture.
	// Its pixels do not fill the file, so a larger one would only take longer.
	packedSide = 1024
	// packedPixels is how many pixels such pictures of one file have together. A
	// film of a thousand frames is made in seconds with it, and in minutes
	// without.
	packedPixels = 16 << 20
	// mostBytes is the longest a file can be. Its pixels and the bytes after
	// them each state their length in four bytes, and a file of this size has
	// more than enough in front of them to leave the last of those lengths,
	// which means a length that is not known, alone.
	mostBytes = 1 << 32
)

func init() {
	settings := properties()
	g := generator{settings: settings}
	v, err := entryfile.Read(id, nil, settings)
	if err != nil {
		panic(fmt.Sprintf("%s: the defaults make no file: %v", id, err))
	}
	smallest := orderOf(v, format.Request{})
	format.Register(format.Descriptor{
		ID:               id,
		Name:             "DICOM medical image",
		Extension:        ".dcm",
		MediaType:        "application/dicom", // IANA, RFC 3240
		MinBytes:         smallest.around(imagedim.Smallest, imagedim.Smallest) + smallest.plain(imagedim.Smallest, imagedim.Smallest),
		Fidelity:         format.FidelityFull,
		Determinism:      format.DeterminismByte,
		Padding:          format.PaddingChannel{Name: "the trailing padding attribute", Where: format.PlacementEnd, Capacity: mostBytes},
		Label:            format.LabelVisible,
		Oracle:           "python-dicom",
		GeneratorVersion: "1",
		Properties:       settings,
		Generator:        g,
	})
}

func properties() []format.Property {
	manyFrames := format.When(Modality, Ultrasound)
	manyFrames.Because = core.Says("dicom.OnlyUltrasoundMoves", "only an ultrasound file holds more than one frame")
	return []format.Property{
		{
			Name: Modality, Kind: format.PropertyChoice,
			Choices: []string{CT, MR, XRay, Ultrasound, SecondaryCapture}, Default: CT,
			Detail: "What kind of examination the picture comes from. ct and mr are slices in 12-bit gray, xray is 12-bit gray where the lowest value is white, " +
				"ultrasound is in colour and can hold many frames, and secondary-capture is an 8-bit gray picture of a screen.",
		},
		{
			Name: TransferSyntax, Kind: format.PropertyChoice,
			Choices: []string{ExplicitLittle, ImplicitLittle, ExplicitBig, RLE, JPEGLossless}, Default: ExplicitLittle,
			Detail: "How the file is written. Most programs write explicit-little. implicit-little leaves out the type of every value, and explicit-big turns the bytes around, " +
				"was retired in 2006 and is refused by many programs. rle and jpeg-lossless compress the picture without changing it, and padding makes up the size you asked for.",
		},
		imagedim.Width(imagedim.Side{Largest: mostSide,
			Detail: "How wide the picture is. Left out, the picture is sized to fill the bytes you asked for, and a compressed one is at most 1024 pixels wide."}),
		imagedim.Height(imagedim.Side{Largest: mostSide,
			Detail: "How tall the picture is. Left out, the picture is sized to fill the bytes you asked for, and a compressed one is at most 1024 pixels tall."}),
		{
			Name: Frames, Kind: format.PropertyInt, Min: 1, Max: mostFrames, Default: "1",
			Detail:   "How many pictures the file holds, one after another, as a film. A viewer plays them 25 a second.",
			OnlyWhen: manyFrames,
		},
		{
			Name: Study, Kind: format.PropertyText, Shape: "any text",
			Detail: "Files with the same text here belong to one examination of one patient, and each file is its next slice. Left empty, every file is an examination of its own.",
		},
		{
			Name: Patient, Kind: format.PropertyChoice,
			Choices: []string{madeUp, removed}, Default: madeUp,
			Detail: "Whether the file says who the patient is. made-up gives a name, a number, a birth date and a sex that belong to nobody. " +
				"removed leaves them empty and marks the file as cleaned of personal data.",
		},
		entryfile.LettersSetting("the names of the patient and the doctor"),
		entryfile.PitfallSetting("One thing that is wrong with the file or that a program may trip over. "+
			"no-preamble starts the file without the 128 bytes and the letters DICM that programs look for, and exe-preamble starts it with the two letters of a Windows program, with nothing in it that runs. "+
			"short-pixels says the picture has twice as many rows as it has, and wrong-syntax says the file is written another way than it is. "+
			"missing-uid leaves out the number archives know the picture by, other-uid gives two different ones, and birth-after-study gives a patient born after the examination. "+
			"private-tags keeps the name of the patient in a private attribute, where cleaning the file of personal data often leaves it.", pitfalls),
	}
}

// pitfalls is what each of them does to the attributes of a file. Those with
// nothing here are read where the part they change is written.
var pitfalls = map[string]func(d *dataset, e exam){
	"birth-after-study": func(d *dataset, _ exam) { d.text(patientBirth, "DA", "20991231") },
	"exe-preamble":      nil,
	"missing-uid":       func(d *dataset, _ exam) { d.drop(sopInstance) },
	"no-preamble":       nil,
	"other-uid":         nil,
	"private-tags": func(d *dataset, e exam) {
		d.text(0x00090010, "LO", "TFG PRIVATE")
		d.text(0x00091001, "LO", e.name)
	},
	"short-pixels": nil,
	"wrong-syntax": nil,
}

// claimed is the transfer syntax a file with wrong-syntax names, by the one it
// is written in.
var claimed = map[string]string{
	ExplicitLittle: ImplicitLittle, ImplicitLittle: ExplicitLittle, ExplicitBig: ExplicitLittle, RLE: JPEGLossless, JPEGLossless: RLE,
}
