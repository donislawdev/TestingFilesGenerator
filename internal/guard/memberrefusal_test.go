package guard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	pictures "github.com/donislawdev/TestingFilesGenerator/internal/format/picture"
)

// What this defends. A file a container carries that its own format refuses
// to make is refused as that file: the refusal names it, the run ends with
// FORMAT, and nothing reads it as the container's own size.
//
// Why it matters to somebody using the tool. Measured on 2026-12-15 (O378): a
// PNG of 1 B attached to a message, a PDF, a page, an RTF document or put in a
// zip or a tar.gz of a stated size ended with "the size every one of 1 files
// accepts did not settle in 64 raises" and RUNTIME, the code of a fault in
// this program. The engine had read the PNG's refusal as the container's,
// through the %w that carried it, and raised the container's size 64 times.
//
// How. Every container in the registry and every format that shows pictures
// inside, asked through their own settings for one PNG of 1 B in a file of
// 64 kB: through the command line for the code and the words, and through the
// engine for the refusal itself and the parts a report lays out apart.
func TestAFileInsideThatItsFormatRefusesIsRefusedAsThatFile(t *testing.T) {
	for id := range lastFileFills {
		if d, err := format.Get(id); err != nil || d.Container == nil {
			t.Errorf("lastFileFills names %s, which is not a container, so it changes no case", id)
		}
	}
	cases := memberCases("1", "1")
	kinds := map[string]bool{}
	for _, c := range cases {
		kinds[c.kind] = true
	}
	if len(cases) < 7 || !kinds["carried"] || !kinds["pictures"] {
		t.Fatalf("found %d cases of kinds %v, and zip, targz, eml twice, pdf, html and rtf are seven of both kinds", len(cases), kinds)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			args := []string{"generate", "--dry-run", "--out", t.TempDir(), "--format", c.format, "--size", "64kb"}
			for _, k := range slices.Sorted(maps.Keys(c.set)) {
				args = append(args, "--set", k+"="+c.set[k])
			}
			var out, errOut bytes.Buffer
			code := cli.Run(context.Background(), args, &out, &errOut)
			_, err := engine.Plan([]engine.Target{{ID: "member", Format: c.format, Label: true, Properties: c.set,
				Sizes: engine.Uniform(1, 64*1024)}}, engine.Options{OutDir: t.TempDir(), Seed: 7, Command: "guard", DryRun: true})
			for _, p := range memberRefusalProblems(code, errOut.String(), err) {
				t.Error(p)
			}
		})
	}
	// What was said until 2026-12-15 fails every check: the engine's fault
	// after 64 raises, and the refusal the container wrapped with %w, which a
	// size sized from what it carries still saw whole.
	if got := memberRefusalProblems(cli.ExitRuntime, "tfg: zip: the size every one of 1 files accepts did not settle in 64 raises",
		core.Defect(errors.New("did not settle"))); len(got) != 4 {
		t.Errorf("canary: the engine's fault of before was seen %d times out of four: %q", len(got), got)
	}
	wrapped := core.Refuse(core.Says("guard.Old", "zip: the png file inside cannot be made: %w",
		core.A("Err", &format.BelowMinimumError{Format: "PNG", Requested: 1, Minimum: 74,
			Reason: core.Says("guard.Why", "a reason"), Hint: core.Says("guard.Fix", "Ask for 74 B or more.")})))
	if got := memberRefusalProblems(cli.ExitFormat, "tfg: zip: the png file inside cannot be made: Ask for 74 B or more", wrapped); len(got) != 2 {
		t.Errorf("canary: the wrapped refusal of before was seen %d times out of two: %q", len(got), got)
	}
}

type memberCase struct {
	name, kind, format string
	set                map[string]string
}

// memberCases is count PNGs of size bytes in every container, through the
// settings the container names its contents with, and in every format that
// shows pictures inside, through the settings of pictures.
//
// A container whose last file takes whatever room its size leaves carries one
// PNG more, so the count asked for keep the size asked for and the last one
// grows to fill the file.
func memberCases(count, size string) []memberCase {
	var out []memberCase
	for _, d := range format.All() {
		if m := d.Container; m != nil {
			carried := count
			if _, fills := lastFileFills[d.ID]; fills {
				n, _ := strconv.Atoi(count)
				carried = strconv.Itoa(n + 1)
			}
			out = append(out, memberCase{name: d.ID + " carrying", kind: "carried", format: d.ID,
				set: map[string]string{m.Count: carried, m.Format: "png", m.Size: size}})
		}
		if slices.ContainsFunc(d.Properties, func(p format.Property) bool { return p.Name == pictures.Format }) {
			out = append(out, memberCase{name: d.ID + " showing", kind: "pictures", format: d.ID,
				set: map[string]string{pictures.Count: count, pictures.Format: "png", pictures.Size: size}})
		}
	}
	return out
}

// lastFileFills is every container whose size is made up by its last file
// rather than by bytes of its own, so that file never keeps the size asked
// for when the container is given one.
var lastFileFills = map[string]string{
	"multipart": "nothing outside the files is free in a form body, so the last file takes the rest (docs/API-TESTING-2026-12-16.md section 11.18)",
}

// memberRefusalProblems is what is wrong with how a run refused a file
// inside: code and text from the command line, err from the engine.
func memberRefusalProblems(code int, text string, err error) []string {
	var problems []string
	if code != cli.ExitFormat {
		problems = append(problems, fmt.Sprintf("the run ended with %d, and a file no format can make is FORMAT, %d: %s", code, cli.ExitFormat, text))
	}
	if !strings.Contains(text, "png") || !strings.Contains(text, "cannot be made") || !strings.Contains(text, "Ask for 74 B") {
		problems = append(problems, fmt.Sprintf("the words do not name the PNG inside and what it needs: %s", text))
	}
	var below *format.BelowMinimumError
	if errors.As(err, &below) {
		problems = append(problems, fmt.Sprintf("the engine's refusal reads as a size refusal of %s, so the container's size gets raised for it: %v", below.Format, err))
	}
	if core.IsDefect(err) {
		problems = append(problems, fmt.Sprintf("the refusal is marked as a fault of the program: %v", err))
	}
	// The parts tfg validate --json reports: what names the file inside, and
	// why and what to do are the file's own.
	var parted interface {
		What() string
		Why() string
		Instead() string
	}
	if !errors.As(err, &parted) || !strings.Contains(parted.What(), "cannot be made") || !strings.Contains(parted.What(), "cannot be smaller than 74 B") ||
		parted.Why() == "" || !strings.HasPrefix(parted.Instead(), "Ask for 74 B") {
		problems = append(problems, fmt.Sprintf("the refusal in parts does not say it is the PNG inside and what it needs: %v", err))
	}
	return problems
}
