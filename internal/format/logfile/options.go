// The settings, and the combinations this format refuses.
//
// Most of these only mean something for some shapes: a request method has no
// place in a syslog line, and a rate has none while the clock is held still.
// Accepting them there and quietly doing nothing is the failure rule 6 exists
// against - the recipe would say one thing, the file would be another, and
// nothing would say so. They are refused instead, by a message naming both
// settings, which is how a pair of settings that disagree is already reported
// when contains sits beside an archive's own properties.
package logfile

import (
	"fmt"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

const (
	defaultShape = "apache-combined"

	minRate = 1
	maxRate = 1_000_000
	// One a second, so the clock moves on EVERY line rather than every
	// tenth. The defect this default exists to fix was noticed by looking
	// at a file, so a default that only advances after ten entries would
	// leave a small log looking exactly as wrong as it did before.
	defaultRate = 1
)

// options is every setting for one target, already checked and turned into
// what the shapes actually use.
type options struct {
	shape *shape

	lineEnding string
	eol        string

	timestamps string
	advancing  bool
	rate       int

	methodMix string
	methods   []string

	statusMix string
	statuses  []int

	levelMix string
	levels   []string

	ipVersion string
	ipv6      bool
	ipMixed   bool
}

func defaultOptions() options {
	o := options{
		shape:      shapes[defaultShape],
		lineEnding: "lf",
		eol:        "\n",
		timestamps: "advancing",
		advancing:  true,
		rate:       defaultRate,
		methodMix:  "get",
		methods:    methodSets["get"],
		statusMix:  "realistic",
		statuses:   statusSets["realistic"],
		levelMix:   "realistic",
		levels:     levelSets["realistic"],
		ipVersion:  "v4",
	}
	return o
}

var methodSets = map[string][]string{
	"get":   {"GET"},
	"read":  {"GET", "HEAD"},
	"mixed": {"GET", "GET", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"},
}

var statusSets = map[string][]int{
	// realistic is the mix this format has always written: mostly success,
	// with a tail of the codes a real service actually returns.
	"realistic":     statuses,
	"success":       {200, 200, 201, 204, 206},
	"client-errors": {400, 401, 403, 404, 409, 410, 422, 429},
	"server-errors": {500, 500, 502, 503, 504},
}

// parseOptions reads the settings and refuses the pairs that disagree.
//
// One reader per setting, run in order, because the order matters: the shape
// and the clock have to be settled before anything can be asked whether it
// disagrees with them. It was one function until the code shape gates called
// it at 32 decision points against a ceiling of 22 - and those ceilings only
// ever go down, so the branches came out rather than the number going up.
func parseOptions(props map[string]string) (options, error) {
	o := defaultOptions()
	for _, read := range []func(map[string]string, *options) error{
		readShape, readLineEnding, readTimestamps, readRate,
		readMethods, readStatusMix, readLevelMix, readIPVersion,
	} {
		if err := read(props, &o); err != nil {
			return options{}, err
		}
	}
	return o, nil
}

// readFrom reads a setting whose values are a table: into is what the chosen one
// stands for, and stated the word itself. Neither moves when it was not stated.
func readFrom[T any](props map[string]string, key string, table map[string]T, refused core.Said, stated *string, into *T) error {
	v, ok := value(props, key)
	if !ok {
		return nil
	}
	chosen, known := table[v]
	if !known {
		return badValue(key, v, refused)
	}
	*stated, *into = v, chosen
	return nil
}

func readShape(props map[string]string, o *options) error {
	var word string
	return readFrom(props, "entry_format", shapes, core.Says("format.ItIsNotOneOfThe", "it is not one of the shapes this format writes"), &word, &o.shape)
}

func readMethods(props map[string]string, o *options) error {
	return readFrom(props, "methods", methodSets, core.Says("format.ItHasToBeGetRead", "it has to be get, read or mixed"), &o.methodMix, &o.methods)
}

func readStatusMix(props map[string]string, o *options) error {
	return readFrom(props, "status_mix", statusSets, core.Says("format.ItHasToBeRealisticSuccess", "it has to be realistic, success, client-errors or server-errors"), &o.statusMix, &o.statuses)
}

// readLevelMix reads the severity mix, which only two shapes carry.
//
// Unlike status_mix, the set chosen here can move the MINIMUM: the shortest
// entry a shape can write has to leave room for the longest level it might
// draw, and quiet draws only INFO. That is why the set is settled here and
// read back out of options by longestLevel, rather than either of them
// reaching for the vocabulary directly.
func readLevelMix(props map[string]string, o *options) error {
	return readFrom(props, "level_mix", levelSets, core.Says("format.ItHasToBeRealisticQuiet", "it has to be realistic, quiet, errors or debug"), &o.levelMix, &o.levels)
}

func readLineEnding(props map[string]string, o *options) error {
	v, ok := value(props, "line_ending")
	if !ok {
		return nil
	}
	switch v {
	case "lf":
		o.eol = "\n"
	case "crlf":
		o.eol = "\r\n"
	default:
		return badValue("line_ending", v, core.Says("format.ItHasToBeLfOr", "it has to be lf or crlf"))
	}
	o.lineEnding = v
	return nil
}

func readTimestamps(props map[string]string, o *options) error {
	v, ok := value(props, "timestamps")
	if !ok {
		return nil
	}
	if v != "advancing" && v != "fixed" {
		return badValue("timestamps", v, core.Says("format.ItHasToBeAdvancingOr", "it has to be advancing or fixed"))
	}
	o.timestamps = v
	o.advancing = v == "advancing"
	return nil
}

func readRate(props map[string]string, o *options) error {
	v, ok := value(props, "rate")
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return core.Defect(fmt.Errorf("log: rate must be a whole number of entries per second, got %q", v))
	}
	if n < minRate || n > maxRate {
		return core.Defect(fmt.Errorf("log: rate must be between %d and %d entries per second, got %d", minRate, maxRate, n))
	}
	o.rate = n
	return nil
}

func readIPVersion(props map[string]string, o *options) error {
	v, ok := value(props, "ip_version")
	if !ok {
		return nil
	}
	switch v {
	case "v4":
	case "v6":
		o.ipv6 = true
	case "mixed":
		o.ipMixed = true
	default:
		return badValue("ip_version", v, core.Says("format.ItHasToBeV4V6", "it has to be v4, v6 or mixed"))
	}
	o.ipVersion = v
	return nil
}

func value(props map[string]string, key string) (string, bool) {
	v, ok := props[key]
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

func badValue(key, val string, why core.Said) error {
	return &format.PropertyValueError{Format: "log", Key: key, Value: val, Reason: why}
}
