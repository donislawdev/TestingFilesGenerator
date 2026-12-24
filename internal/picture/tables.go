package picture

// Tables is how coarsely a JPEG keeps each wave: the light first, then the
// colour, each in the order the numbers of a block are written.
type Tables struct {
	Light, Colour [64]uint16
}

// The steps at quality 50, by how fast a wave is each way: finer than those of
// the standard for the slow waves, which are what is seen from a distance, and
// smooth where hers were read off the eyes of a few people in front of a screen
// of the eighties. Measured on 2026-12-24 (tools/probes/photo/rate.py): with
// these a photo judged as good as one of libjpeg takes 88 percent of its bytes,
// with those of the standard 94. Steeper and flatter ones, and ones of another
// base, were worse on one of the three things judged.
func lightStep(across, down int) int  { return 12 + across*across + down*down }
func colourStep(across, down int) int { return 17 + 2*(across*across+down*down) }

// sampleLight is the sample table for light of the standard (ITU-T T.81, table
// K.1), row by row. Nearly every program that writes a JPEG scales it, which is
// what makes the quality of a photo readable off its tables.
var sampleLight = [64]uint16{
	16, 11, 10, 16, 24, 40, 51, 61,
	12, 12, 14, 19, 26, 58, 60, 55,
	14, 13, 16, 24, 40, 57, 69, 56,
	14, 17, 22, 29, 51, 87, 80, 62,
	18, 22, 37, 56, 68, 109, 103, 77,
	24, 35, 55, 64, 81, 104, 113, 92,
	49, 64, 78, 87, 103, 121, 120, 101,
	72, 92, 95, 98, 112, 100, 103, 99,
}

// TablesFor is the tables of a quality from 1 to 100, on the scale the library
// of the Independent JPEG Group made everybody's.
func TablesFor(quality int) Tables {
	scale := scaleOf(quality)
	var t Tables
	for i, z := range zigzag {
		t.Light[i] = scaled(lightStep(int(z%8), int(z/8)), scale)
		t.Colour[i] = scaled(colourStep(int(z%8), int(z/8)), scale)
	}
	return t
}

// scaleOf is the percentage a quality takes the steps at.
func scaleOf(quality int) int {
	quality = min(max(quality, 1), 100)
	if quality < 50 {
		return 5000 / quality
	}
	return 200 - 2*quality
}

func scaled(step, scale int) uint16 {
	return uint16(min(max((step*scale+50)/100, 1), 255))
}

// QualityOf is the quality whose tables are nearest to these. A program with
// tables of its own - a camera, mostly - gets the one that keeps about as much.
func QualityOf(light [64]uint16) int {
	want := 0
	for _, v := range light {
		want += int(v)
	}
	best, nearest := 100, 1<<30
	for q := 100; q >= 1; q-- {
		sum := 0
		for _, v := range sampleLight {
			sum += int(scaled(int(v), scaleOf(q)))
		}
		if off := abs(sum - want); off < nearest {
			best, nearest = q, off
		}
	}
	return best
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
