package dicom

import (
	"fmt"
	"math/big"
	// The same bytes from the same seed is the promise here, and nothing made
	// from it is a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// kind is one value of modality: what makes such a picture and what its pixels
// are. The attributes each has to have are those its class asks for in PS3.3,
// checked with dciodvfy (docs/DICOM-2026-12-23.md section 3).
type kind struct {
	// class is what the file holds, and clip the same with many frames.
	class, clip string
	modality    string
	description string
	// part is the part of the body.
	part      string
	imageType []string
	// colour is three values of 8 bits a pixel, and stored how many bits a
	// value takes. Twelve of them stand in two bytes.
	colour bool
	stored int
	// inverted is gray where the lowest value is white.
	inverted bool
	// own puts in the attributes only this kind has.
	own func(d *dataset, e exam)
}

var kinds = map[string]kind{
	CT: {
		class: "1.2.840.10008.5.1.4.1.1.2", modality: "CT", description: "CT head", part: "HEAD", stored: 12,
		imageType: []string{"ORIGINAL", "PRIMARY", "AXIAL"},
		own: func(d *dataset, e exam) {
			e.slice(d)
			d.text(0x00180060, "DS", "120")
			d.text(0x00281052, "DS", "-1024")
			d.text(0x00281053, "DS", "1")
		},
	},
	MR: {
		class: "1.2.840.10008.5.1.4.1.1.4", modality: "MR", description: "MR knee", part: "KNEE", stored: 12,
		imageType: []string{"ORIGINAL", "PRIMARY", "OTHER"},
		own: func(d *dataset, e exam) {
			e.slice(d)
			d.text(0x00180020, "CS", "SE")
			d.text(0x00180021, "CS", "NONE")
			d.text(0x00180022, "CS")
			d.text(0x00180023, "CS", "2D")
			d.text(0x00180080, "DS", "500")
			d.text(0x00180081, "DS", "15")
			d.text(0x00180091, "IS", "1")
			d.text(laterality, "CS", "L")
		},
	},
	XRay: {
		class: "1.2.840.10008.5.1.4.1.1.1", modality: "CR", description: "X-ray of the chest", part: "CHEST", stored: 12, inverted: true,
		imageType: []string{"ORIGINAL", "PRIMARY"},
		own: func(d *dataset, _ exam) {
			d.text(0x00185101, "CS", "PA")
			d.text(0x00200020, "CS", "L", "F")
		},
	},
	Ultrasound: {
		class: "1.2.840.10008.5.1.4.1.1.6.1", clip: "1.2.840.10008.5.1.4.1.1.3.1",
		modality: "US", description: "Ultrasound of the abdomen", part: "ABDOMEN", stored: 8, colour: true,
		imageType: []string{"ORIGINAL", "PRIMARY", "ABDOMINAL", "0001"},
		own:       func(d *dataset, _ exam) { d.text(0x00200020, "CS") },
	},
	SecondaryCapture: {
		class: "1.2.840.10008.5.1.4.1.1.7", modality: "OT", description: "Picture of a screen", part: "CHEST", stored: 8,
		imageType: []string{"DERIVED", "SECONDARY"},
		own: func(d *dataset, _ exam) {
			d.text(0x00080064, "CS", "SYN")
			d.text(0x00200020, "CS")
		},
	},
}

// samples is how many values a pixel has, and width how many bytes each takes.
func (k kind) samples() int {
	if k.colour {
		return 3
	}
	return 1
}

func (k kind) width() int { return (k.stored + 7) / 8 }

// photometric is what the values of a pixel mean.
func (k kind) photometric() string {
	switch {
	case k.colour:
		return "RGB"
	case k.inverted:
		return "MONOCHROME1"
	default:
		return "MONOCHROME2"
	}
}

// exam is who was examined and when, and which picture of that this file is.
type exam struct {
	name, id, born, sex, day, time, doctor string
	study, series, position, instance      string
	number                                 int
}

// The lengths a number and a measure are filled up to, so that the size of a
// file does not follow the number of the file. Spaces after a value mean
// nothing.
const (
	numberDigits  = 8
	measureDigits = 12
	mostNumber    = 99_999_999
)

// examOf is the examination of a file. Files that name the same study get the
// same one, so everything but the picture is drawn from its name. A series is
// of one modality, so each modality of a study has its own.
func examOf(seed uint64, number int, study, modality, letters string) exam {
	rng := core.NewRand(seed)
	e := exam{instance: identifier(rng), number: 1 + max(number-1, 0)%mostNumber}
	if study != "" {
		rng = drawnFrom(study + "/" + modality)
	}
	e.series, e.position = identifier(rng), identifier(rng)
	if study != "" {
		rng = drawnFrom(study)
	}
	e.study = identifier(rng)
	people := entryfile.People(letters)
	e.name, e.doctor = person(people, rng), person(people, rng)
	e.id = fmt.Sprintf("TFG-%06d", rng.IntN(1_000_000))
	e.sex = []string{"F", "M", "O"}[rng.IntN(3)]
	e.born = date(1935+rng.IntN(70), rng)
	e.day = date(2020+rng.IntN(6), rng)
	e.time = fmt.Sprintf("%02d%02d%02d", 7+rng.IntN(12), rng.IntN(60), rng.IntN(60))
	return e
}

// drawnFrom is a source that gives the same for the same words.
func drawnFrom(words string) *rand.Rand {
	return core.NewRand(core.TargetSeed(0, words))
}

func date(year int, rng *rand.Rand) string {
	return fmt.Sprintf("%04d%02d%02d", year, 1+rng.IntN(12), 1+rng.IntN(28))
}

// person is one of these names the way the standard writes it, the family name
// first, and as long as the longest of them.
func person(people []string, rng *rand.Rand) string {
	given, family, _ := strings.Cut(people[rng.IntN(len(people))], " ")
	return filled(family+"^"+given, core.Longest(people))
}

func filled(s string, to int) string { return s + strings.Repeat(" ", max(0, to-len(s))) }

// identifier is a unique identifier made from a UUID (PS3.5 section B.2), whose
// first bits keep it at thirty nine digits.
func identifier(rng *rand.Rand) string {
	var b [16]byte
	core.FillRandomBE(b[:], rng)
	b[0] |= 0x60
	b[6] = b[6]&0x0F | 0x80 // version 8, one nobody else hands out
	b[8] = b[8]&0x3F | 0x80
	return "2.25." + new(big.Int).SetBytes(b[:]).String()
}

// slice is where in the patient a picture of a series lies: each file five
// millimetres above the one before it.
func (e exam) slice(d *dataset) {
	height := filled(strconv.Itoa(e.number*5), measureDigits)
	d.text(0x00180050, "DS", "5")
	d.text(0x00185100, "CS", "HFS")
	d.text(0x00200012, "IS", "1")
	d.text(0x00200032, "DS", "-100", "-100", height)
	d.text(0x00200037, "DS", "1", "0", "0", "0", "1", "0")
	d.text(0x00200052, "UI", e.position)
	d.text(0x00201040, "LO")
	d.text(0x00201041, "DS", height)
	d.text(0x00280030, "DS", "0.5", "0.5")
}

// describe puts in what every kind of file says about the examination.
func (e exam) describe(d *dataset, removed bool) {
	d.text(0x00080020, "DA", e.day)
	d.text(0x00080030, "TM", e.time)
	d.text(0x00080050, "SH")
	d.text(0x00080070, "LO", "Testing Files Generator")
	d.text(0x0020000D, "UI", e.study)
	d.text(0x0020000E, "UI", e.series)
	d.text(0x00200010, "SH", "1")
	d.text(0x00200011, "IS", "1")
	d.text(0x00200013, "IS", filled(strconv.Itoa(e.number), numberDigits))
	name, id, born, sex, doctor := e.name, e.id, e.born, e.sex, e.doctor
	if removed {
		name, id, born, sex, doctor = "", "", "", "", ""
		d.text(0x00120062, "CS", "YES")
		d.text(0x00120063, "LO", "Values left empty")
	}
	d.text(0x00080090, "PN", doctor)
	d.text(patientName, "PN", name)
	d.text(0x00100020, "LO", id)
	d.text(patientBirth, "DA", born)
	d.text(0x00100040, "CS", sex)
}
