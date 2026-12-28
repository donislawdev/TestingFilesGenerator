package guard

import (
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Everything a package builds while the program loads is paid by every command and by
// the window, also for a format nobody opens. Every format used to make a trial file to
// know its smallest size there, 13 MB together on 2026-12-28, and nothing said so. What a
// format has to work out belongs in format.WorkedOut or a sync.OnceValue.
const (
	// The whole of ours was 0.6 MB on 2026-12-28. The room is for registrations, which
	// grow with every format and tool and cannot wait.
	mostOursAllocateAtStart = 2 << 20
	// The largest single package was 157 KB that day.
	mostOneAllocatesAtStart = 512 << 10
)

// loadLine is one package in what GODEBUG=inittrace=1 prints:
// "init internal/bytealg @0.008 ms, 0 ms clock, 0 bytes, 0 allocs".
var loadLine = regexp.MustCompile(`(?m)^init (\S+) @.*, (\d+) bytes, \d+ allocs`)

// tooDearAtStart names what breaks the two ceilings, and how many of our packages it saw.
func tooDearAtStart(trace string) (faults []string, seen int) {
	var together int64
	for _, m := range loadLine.FindAllStringSubmatch(trace, -1) {
		if !strings.Contains(m[1], "donislawdev/TestingFilesGenerator") {
			continue
		}
		seen++
		size, _ := strconv.ParseInt(m[2], 10, 64)
		together += size
		if size > mostOneAllocatesAtStart {
			faults = append(faults, m[1]+" allocates "+m[2]+" B")
		}
	}
	if together > mostOursAllocateAtStart {
		faults = append(faults, "our packages together allocate "+strconv.FormatInt(together, 10)+" B")
	}
	return faults, seen
}

func TestLoadingTheProgramBuildsNoFiles(t *testing.T) {
	planted := "init runtime @0.01 ms, 0 ms clock, 9000000 bytes, 1 allocs\n" +
		"init github.com/donislawdev/TestingFilesGenerator/internal/format/pptx @7.1 ms, 1.0 ms clock, 2210000 bytes, 357 allocs\n"
	if faults, seen := tooDearAtStart(planted); len(faults) != 2 || seen != 1 {
		t.Fatalf("a package of 2.2 MB was planted and the guard says %q about %d of our packages", faults, seen)
	}

	command := exec.Command(buildCommandLine(t), "version")
	command.Env = append(os.Environ(), "GODEBUG=inittrace=1")
	var trace strings.Builder
	command.Stderr = &trace
	if err := command.Run(); err != nil {
		t.Fatalf("running the version command: %v", err)
	}
	faults, seen := tooDearAtStart(trace.String())
	if seen < 50 {
		t.Fatalf("the trace names %d of our packages, too few to be the whole program:\n%s", seen, trace.String())
	}
	for _, fault := range faults {
		t.Errorf("before main, %s. Every command pays for it, so make it wait for the first question: "+
			"format.WorkedOut for a smallest size, sync.OnceValue for a table.", fault)
	}
}
