package geojson

import (
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/format/jsontokens"
)

// layout is what stands around the features: what opens the collection, what
// goes before and after each feature, and what closes it - after closes the
// features array and end the collection, with the collection's bbox between
// the two when there is one.
//
// The features themselves go through emitter, which knows only whether to
// indent. Unlike the json format, whose records are flat enough to be held as
// literals, a feature here nests to a depth that depends on its geometry - a
// polygon's numbers sit two arrays deeper than a point's - so the whitespace is
// worked out per token rather than written down per field.
type layout struct {
	name     string
	indent   bool
	prologue string
	start    string
	between  string
	after    string
	end      string
}

// featureDepth is how deep a feature sits: inside the collection and inside
// its features array. Indented, that is four spaces before its brace.
const featureDepth = 2

var layouts = map[string]layout{
	// One feature on each line, the shape a tester can split, count and diff
	// line by line.
	RecordPerLine: {
		name:     RecordPerLine,
		prologue: `{"type":"FeatureCollection","features":[` + "\n",
		between:  ",\n",
		after:    "\n]",
		end:      "}\n",
	},
	// No whitespace anywhere and no newline at the end, the same promise the
	// json format makes for the same word.
	Minified: {
		name:     Minified,
		prologue: `{"type":"FeatureCollection","features":[`,
		between:  ",",
		after:    "]",
		end:      "}",
	},
	// What JSON.stringify(x, null, 2) and json.dumps(x, indent=2) write: two
	// spaces a level and every value on its own line, every coordinate number
	// included. That is what makes it worth having - the same features are
	// several times larger, and a file a person opens in an editor often looks
	// exactly like this.
	Indented: {
		name:     Indented,
		indent:   true,
		prologue: "{\n  \"type\": \"FeatureCollection\",\n  \"features\": [\n",
		start:    "    ",
		between:  ",\n",
		after:    "\n  ]",
		end:      "\n}\n",
	},
}

// emitter is the tokens of a file, with the numbers and the boxes of this
// format on top.
type emitter struct{ jsontokens.Emitter }

// fixed writes v, a count of steps of 10^-places, as a decimal with exactly
// that many places, from whole numbers only.
//
// A coordinate is held as a count of grid steps rather than as a float, so
// what is written is the geometry itself rather than a rounding of it. A
// rounding can turn a simple outline into one that crosses itself, and a float
// formatted on one machine is not promised to match another (D11).
func (e *emitter) fixed(v int64, places int, scale int64) {
	if v < 0 {
		e.B = append(e.B, '-')
		v = -v
	}
	e.B = strconv.AppendInt(e.B, v/scale, 10)
	if places == 0 {
		return
	}
	e.B = append(e.B, '.')
	frac := v % scale
	// Leading zeros of the fraction: a value of 5 at three places is .005.
	for lead := scale / 10; lead > frac && lead > 1; lead /= 10 {
		e.B = append(e.B, '0')
	}
	e.B = strconv.AppendInt(e.B, frac, 10)
}
