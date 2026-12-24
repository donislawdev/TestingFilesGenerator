package picture

import (
	"encoding/binary"
	"image"
	"math"
	"slices"
	"strings"
)

// Colours meant for another screen.
//
// A phone writes its photos in Display P3 and says so in a profile beside them.
// The numbers are worked out for sRGB here and the profile is left behind: the
// photo then looks right in a program that never heard of profiles, and the
// three kilobytes of the profile do not come out of a limit of twenty.

// space is a way of writing colours: what each stored number means as light, and
// what each of the three lights is in sRGB's own.
type space struct {
	curve [3][256]float32
	mix   [3][3]float64
}

// The parts of a profile read (ICC.1:2022, sections 7 to 10).
const (
	profileHead   = 128
	mostTags      = 200
	spaceRGB      = "RGB "
	spaceGrey     = "GRAY"
	profileSignAt = 36
)

// isProfile says whether bytes are a colour profile at all.
func isProfile(b []byte) bool {
	return len(b) >= profileHead+4 && string(b[profileSignAt:profileSignAt+4]) == "acsp"
}

// spaceOf reads a profile that is three lights and a curve for each. known is
// false for a profile of another make - a table of colours, mostly from a
// scanner - which is then kept beside the photo as it is.
func spaceOf(profile []byte) (s *space, known bool) {
	tags := tagsOf(profile)
	switch colourOf(profile) {
	case spaceRGB:
	case spaceGrey:
		at, ok := curveOf(tags["kTRC"])
		if !ok {
			return nil, true
		}
		return spaceOn(screenCorners, at), true
	default:
		// Inks. The decoder has turned them into red, green and blue already, and
		// the profile would be about numbers that are no longer there.
		return nil, true
	}
	out := &space{}
	var lights [3][3]float64
	for i, c := range []string{"r", "g", "b"} {
		light, curve := tags[c+"XYZ"], tags[c+"TRC"]
		if len(light) < 20 {
			return nil, false
		}
		for j := range 3 {
			lights[j][i] = fixed(light[8+4*j:])
		}
		at, ok := curveOf(curve)
		if !ok {
			return nil, false
		}
		for v := range 256 {
			out.curve[i][v] = float32(at(float64(v) / 255))
		}
	}
	out.mix = times(toScreen, lights)
	if out.isScreen() {
		return nil, true
	}
	return out, true
}

// colourOf is what the numbers of a photo with this profile are of.
func colourOf(profile []byte) string { return string(profile[16:20]) }

// The parts of a profile a program works colours out with. The others name the
// screen or the camera it was made for, and who made it.
var workedWith = func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields("A2B0 A2B1 A2B2 B2A0 B2A1 B2A2 D2B0 D2B1 D2B2 D2B3 B2D0 B2D1 B2D2 B2D3 " +
		"gamt wtpt bkpt chad cicp rXYZ gXYZ bXYZ rTRC gTRC bTRC kTRC") {
		out[name] = true
	}
	return out
}()

// nameless is a profile without the words in it: no camera, no maker and no
// date, for a file that says it carries none. Every part stays where it is and
// as long as it is, so the numbers of the colours are not touched.
func nameless(profile []byte) []byte {
	out := slices.Clone(profile)
	had, tags := tagsOf(profile), tagsOf(out)
	for name, tag := range tags {
		if workedWith[name] || len(tag) < 16 {
			continue
		}
		clear(tag[8:])
		// A text of nothing, in the two ways a profile writes one: its length with
		// the nought it ends in, and no languages of twelve bytes each.
		switch string(had[name][:4]) {
		case "desc":
			tag[11] = 1
		case "mluc":
			tag[15] = 12
		}
	}
	// Two parts may lie on the same bytes, so what is worked with is put back.
	for name := range workedWith {
		copy(tags[name], had[name])
	}
	copy(out, profile[:min(profileHead+4+12*len(had), len(profile))])
	// The date, the maker and the model of the device, who made the profile, and
	// the number worked out from all of it (ICC.1:2022, table 17).
	for _, part := range [][2]int{{24, 36}, {48, 56}, {80, 100}} {
		clear(out[part[0]:part[1]])
	}
	return out
}

// tagsOf is the parts of a profile by their names.
func tagsOf(profile []byte) map[string][]byte {
	out := map[string][]byte{}
	n := min(int(binary.BigEndian.Uint32(profile[profileHead:])), mostTags)
	for i := range n {
		at := profileHead + 4 + 12*i
		if at+12 > len(profile) {
			break
		}
		from := int64(binary.BigEndian.Uint32(profile[at+4:]))
		size := int64(binary.BigEndian.Uint32(profile[at+8:]))
		if from+size <= int64(len(profile)) {
			out[string(profile[at:at+4])] = profile[from : from+size]
		}
	}
	return out
}

func fixed(b []byte) float64 { return float64(int32(binary.BigEndian.Uint32(b))) / 65536 }

// curveOf is a curve of a profile: what share of full light a stored value is.
func curveOf(tag []byte) (func(float64) float64, bool) {
	if len(tag) < 12 {
		return nil, false
	}
	switch string(tag[:4]) {
	case "curv":
		n := int64(binary.BigEndian.Uint32(tag[8:]))
		if 12+2*n > int64(len(tag)) {
			return nil, false
		}
		return pointsCurve(tag[12 : 12+2*n]), true
	case "para":
		return formulaCurve(int(binary.BigEndian.Uint16(tag[8:])), tag[12:])
	}
	return nil, false
}

// pointsCurve is a straight line, a power, or points with straight lines
// between, by how many numbers there are.
func pointsCurve(points []byte) func(float64) float64 {
	switch n := len(points) / 2; n {
	case 0:
		return func(v float64) float64 { return v }
	case 1:
		power := float64(binary.BigEndian.Uint16(points)) / 256
		return func(v float64) float64 { return math.Pow(v, power) }
	default:
		at := func(i int) float64 { return float64(binary.BigEndian.Uint16(points[2*i:])) / 65535 }
		return func(v float64) float64 {
			place := v * float64(n-1)
			i := min(int(place), n-2)
			return at(i) + (place-float64(i))*(at(i+1)-at(i))
		}
	}
}

// formulaNumbers is how many numbers each formula of a parametric curve takes.
var formulaNumbers = map[int]int{0: 1, 1: 3, 2: 4, 3: 5, 4: 7}

// formulaCurve is one of the five formulas of a parametric curve (ICC.1:2022,
// table 68): a power above d and a straight line under it, with what is not
// given left at nought.
func formulaCurve(kind int, numbers []byte) (func(float64) float64, bool) {
	count, known := formulaNumbers[kind]
	if !known || len(numbers) < 4*count {
		return nil, false
	}
	var p [7]float64
	for i := range min(count, len(p)) {
		p[i] = fixed(numbers[4*i:])
	}
	g, a, b, c, d, e, f := p[0], p[1], p[2], p[3], p[4], p[5], p[6]
	switch kind {
	case 0:
		a, b, c, d = 1, 0, 0, 0
	case 1, 2:
		if a == 0 {
			return nil, false
		}
		// The third is not a slope here but what is added on both sides of d.
		c, d, e, f = 0, -b/a, p[3], p[3]
	}
	return func(v float64) float64 {
		if v >= d {
			return math.Pow(max(a*v+b, 0), g) + e
		}
		return c*v + f
	}, true
}

// knownByNumber says whether a number names lights this program knows. The
// first is those of an ordinary screen, which nothing has to be done about.
func knownByNumber(primaries int) bool { return primaries == 1 || primaries == 9 || primaries == 12 }

// spaceByNumber is a way of writing colours said by number (ITU-T H.273), which
// is how AVIF, JPEG XL and some PNG say it. Nothing for an ordinary screen's, and
// for lights this program does not know.
func spaceByNumber(primaries, transfer int) *space {
	var corners [3][2]float64
	switch primaries {
	case 1, 2: // an ordinary screen, and lights left unsaid
		corners = screenCorners
	case 9: // of wide television
		corners = [3][2]float64{{0.708, 0.292}, {0.170, 0.797}, {0.131, 0.046}}
	case 12: // Display P3
		corners = [3][2]float64{{0.680, 0.320}, {0.265, 0.690}, {0.150, 0.060}}
	default:
		return nil
	}
	switch transfer {
	case 4:
		return spaceOn(corners, powerOf(2.2))
	case 8:
		return spaceOn(corners, powerOf(1))
	}
	return spaceOn(corners, toLight)
}

func powerOf(power float64) func(float64) float64 {
	return func(v float64) float64 { return math.Pow(v, power) }
}

// usualGamma is what a PNG in the colours of an ordinary screen says, for
// programs from before there was a word for those (PNG, third edition,
// 11.3.2.5).
const usualGamma = 45455

// spaceByGamma is a way of writing colours said by the two oldest parts of a
// PNG: how bright a stored number is, in parts of 100000, and which three lights
// it is of. Chrome 156 shows such a picture the same way, with the lights or
// without them (looked at on 2026-12-24).
func spaceByGamma(gamma uint32, lights []byte) *space {
	corners, said := cornersIn(lights)
	if gamma == 0 || !said && gamma > usualGamma-500 && gamma < usualGamma+500 {
		return nil
	}
	return spaceOn(corners, powerOf(100000/float64(gamma)))
}

// cornersIn reads the three lights of a PNG, and says whether they are others
// than those of an ordinary screen.
func cornersIn(part []byte) (corners [3][2]float64, others bool) {
	if len(part) != 32 {
		return screenCorners, false
	}
	for i := range 6 {
		v := float64(binary.BigEndian.Uint32(part[8+4*i:])) / 100000
		corners[i/2][i%2] = v
		others = others || math.Abs(v-screenCorners[i/2][i%2]) > 0.002
	}
	return corners, others
}

// spaceOn is a space of three lights with one curve for all of them, or nothing
// when that is what an ordinary screen shows anyway, or when no colour comes out
// of those lights.
func spaceOn(corners [3][2]float64, curve func(float64) float64) *space {
	out := &space{mix: times(inverse(lightsOf(screenCorners)), lightsOf(corners))}
	for i := range 9 {
		if v := out.mix[i/3][i%3]; math.IsNaN(v) || math.IsInf(v, 0) {
			return nil
		}
	}
	for v := range 256 {
		light := float32(curve(float64(v) / 255))
		out.curve[0][v], out.curve[1][v], out.curve[2][v] = light, light, light
	}
	if out.isScreen() {
		return nil
	}
	return out
}

// farBrighter says whether the numbers mean light brighter than a screen's
// white (ITU-R BT.2100), which cannot be written for one by a change of colours.
func farBrighter(transfer int) bool { return transfer == 16 || transfer == 18 }

var screenCorners = [3][2]float64{{0.640, 0.330}, {0.300, 0.600}, {0.150, 0.060}}

// lightsOf is what each of the three lights is as X, Y and Z, when together they
// make the white of daylight (D65).
func lightsOf(corners [3][2]float64) [3][3]float64 {
	var m [3][3]float64
	for i, c := range corners {
		m[0][i], m[1][i], m[2][i] = c[0]/c[1], 1, (1-c[0]-c[1])/c[1]
	}
	const x, y = 0.3127, 0.3290
	white := [3]float64{x / y, 1, (1 - x - y) / y}
	inv := inverse(m)
	for i := range 3 {
		share := inv[i][0]*white[0] + inv[i][1]*white[1] + inv[i][2]*white[2]
		for j := range 3 {
			m[j][i] *= share
		}
	}
	return m
}

func times(a, b [3][3]float64) (out [3][3]float64) {
	for i := range 3 {
		for j := range 3 {
			out[i][j] = a[i][0]*b[0][j] + a[i][1]*b[1][j] + a[i][2]*b[2][j]
		}
	}
	return out
}

func inverse(m [3][3]float64) (out [3][3]float64) {
	minor := func(i, j int) float64 {
		a, b, c, d := (i+1)%3, (i+2)%3, (j+1)%3, (j+2)%3
		return m[a][c]*m[b][d] - m[a][d]*m[b][c]
	}
	whole := m[0][0]*minor(0, 0) + m[0][1]*minor(0, 1) + m[0][2]*minor(0, 2)
	for i := range 3 {
		for j := range 3 {
			out[j][i] = minor(i, j) / whole
		}
	}
	return out
}

// toScreen takes the X, Y and Z of a profile, which are those under the light of
// a print (D50), to the three lights of sRGB. It is the other way round from the
// lights the sRGB profile itself holds.
var toScreen = inverse([3][3]float64{
	{0.43607, 0.38515, 0.14307},
	{0.22249, 0.71687, 0.06061},
	{0.01392, 0.09708, 0.71410},
})

// toLight and fromLight are the curve of sRGB (IEC 61966-2-1).
func toLight(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func fromLight(v float64) float64 {
	if v <= 0.0031308 {
		return v * 12.92
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

// isScreen says whether a space is sRGB within what a stored number can say, so
// that a photo already in it is not worked through for nothing.
func (s *space) isScreen() bool {
	for at := range 9 {
		want := 0.0
		if at/3 == at%3 {
			want = 1
		}
		if math.Abs(s.mix[at/3][at%3]-want) > 0.005 {
			return false
		}
	}
	for i := range s.curve {
		if !isScreenCurve(&s.curve[i]) {
			return false
		}
	}
	return true
}

func isScreenCurve(curve *[256]float32) bool {
	for v, light := range curve {
		if math.Abs(fromLight(float64(light))-float64(v)/255) > 1.0/255 {
			return false
		}
	}
	return true
}

// lightSteps is how finely light is cut up on the way back to a stored number.
// Near black one step of the number is one part in 3295 of the light.
const lightSteps = 16384

var stored = func() (out [lightSteps + 1]uint8) {
	for i := range out {
		out[i] = uint8(math.Round(fromLight(float64(i)/lightSteps) * 255))
	}
	return out
}()

// applyGrey is apply for a picture of greys alone, which every light shows the
// same.
func (s *space) applyGrey(m *image.Gray) {
	for i, v := range m.Pix {
		m.Pix[i] = stored[int(min(max(s.curve[0][v], 0), 1)*lightSteps+0.5)]
	}
}

// apply writes the colours of a picture for sRGB, in place. What such a screen
// cannot show becomes the nearest it can.
func (s *space) apply(m *image.NRGBA) {
	var mix [3][3]float32
	for i := range 3 {
		for j := range 3 {
			mix[i][j] = float32(s.mix[i][j] * lightSteps)
		}
	}
	out := func(row *[3]float32, r, g, b float32) uint8 {
		v := row[0]*r + row[1]*g + row[2]*b
		return stored[int(min(max(v, 0), lightSteps)+0.5)]
	}
	var last, made [3]uint8
	made = [3]uint8{out(&mix[0], s.curve[0][0], s.curve[1][0], s.curve[2][0]), out(&mix[1], s.curve[0][0], s.curve[1][0], s.curve[2][0]), out(&mix[2], s.curve[0][0], s.curve[1][0], s.curve[2][0])}
	for i := 0; i+4 <= len(m.Pix); i += 4 {
		c := [3]uint8(m.Pix[i : i+3])
		if c != last {
			r, g, b := s.curve[0][c[0]], s.curve[1][c[1]], s.curve[2][c[2]]
			last, made = c, [3]uint8{out(&mix[0], r, g, b), out(&mix[1], r, g, b), out(&mix[2], r, g, b)}
		}
		copy(m.Pix[i:i+3], made[:])
	}
}
