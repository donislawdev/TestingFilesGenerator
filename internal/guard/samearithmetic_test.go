package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The compiler may join a multiplication and the addition after it into one
// instruction that rounds once instead of twice. It does that for arm64 and
// not for amd64, so the last bit of a number depends on the processor. In the
// JPEG XL encoder that bit now and then picks another way to write a block:
// on 2026-12-25, 13 files of 900 had other bytes on an Apple M2 than on
// Windows, while the promise is one recipe, one seed, the same bytes.
//
// The flags in this file turn the joining off, in our code and in the
// libraries. The 900 files and 5034 more, every setting of every format on six
// seeds, are then the same on both (tools/probes/samebytes.py), and the speed
// is the same as well. On amd64 they change nothing, because nothing is joined
// there: the compiler names no place in the whole program.
//
// What they do not reach is the assembly of the standard library. math.Exp has
// its own on arm64, and math.Pow goes through it.
const buildGcflagsFileName = ".github/build-gcflags"

func buildGcflags(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", buildGcflagsFileName))
	if err != nil {
		t.Fatalf("reading %s: %v", buildGcflagsFileName, err)
	}
	return strings.TrimSpace(string(raw))
}

// Every program somebody downloads is built with those flags. -trimpath marks
// such a build: only what is published, or measured as published, carries it.
func TestEveryProgramWePublishIsBuiltWithTheSameArithmetic(t *testing.T) {
	workflows := []string{"release.yml", "dev-build.yml", "ci.yml"}
	for _, name := range workflows {
		body, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", name))
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		published, bare := buildsWithoutTheSameArithmetic(string(body))
		if published == 0 {
			t.Errorf("%s: no build of a published program was recognised, so nothing was checked", name)
		}
		for _, line := range bare {
			t.Errorf("%s builds a published program without the flags of %s:\n  %s\n"+
				"Why it matters: on ARM computers some files would differ from the same files made elsewhere.\n"+
				"What to do: add -gcflags=\"$(cat %s)\" to it.", name, buildGcflagsFileName, line, buildGcflagsFileName)
		}
	}

	canary := "go build -trimpath -o a ./cmd/tfg\n" +
		"go build -gcflags=all=-d=fmahash=qn -trimpath -o b ./cmd/tfg\n" +
		"go build -gcflags=\"$(cat .github/build-gcflags)\" -trimpath -o c ./cmd/tfg\n" +
		"# go build -trimpath in a comment\n"
	if published, bare := buildsWithoutTheSameArithmetic(canary); published != 3 || len(bare) != 2 {
		t.Errorf("canary: of three builds, one of them right, this saw %d and named %d", published, len(bare))
	}
}

// buildsWithoutTheSameArithmetic counts the builds of published programs in a
// workflow and names the ones that do not read the flags from their file.
func buildsWithoutTheSameArithmetic(body string) (published int, bare []string) {
	for line := range strings.Lines(body) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || !strings.Contains(line, "go build") || !strings.Contains(line, "-trimpath") {
			continue
		}
		published++
		if !strings.Contains(line, `-gcflags="$(cat `+buildGcflagsFileName+`)"`) {
			bare = append(bare, line)
		}
	}
	return published, bare
}

// The flag is one the compiler keeps for finding faults of this kind, not one
// it promises to keep, so a new toolchain is asked whether it still works.
func TestTheCompilerFlagsStopFusedArithmetic(t *testing.T) {
	if !fusesOnArm64(t, "all=") {
		t.Fatal("canary: without the flags the compiler joined nothing for arm64, so this test sees no difference.\n" +
			"What to do: look at how this toolchain writes such code. The flags may not be needed any more.")
	}
	if fusesOnArm64(t, buildGcflags(t)) {
		t.Errorf("with the flags of %s the compiler still joins a multiplication and an addition for arm64.\n"+
			"Why it matters: some JPEG XL files would differ between ARM computers and the rest.\n"+
			"What to do: find how this toolchain turns it off, in cmd/compile/internal/base/debug.go (Fmahash).", buildGcflagsFileName)
	}
}

// fusesOnArm64 says whether x*y+z becomes one instruction on arm64 when built
// with these flags. The package imports nothing, so nothing else is compiled.
func fusesOnArm64(t *testing.T, gcflags string) bool {
	t.Helper()
	dir := t.TempDir()
	writeScript(t, filepath.Join(dir, "go.mod"), "module fused\n\ngo 1.27\n")
	writeScript(t, filepath.Join(dir, "fused.go"),
		"package fused\n\nfunc Fused(x, y, z float64) float64 { return x*y + z }\n")
	build := exec.Command("go", "build", "-gcflags="+gcflags+" -S", ".")
	build.Dir = dir
	build.Env = append(os.Environ(), "GOOS=darwin", "GOARCH=arm64", "CGO_ENABLED=0", "GOFLAGS=")
	out, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("building a function for arm64 with %q: %v\n%s", gcflags, err, out)
	}
	if !strings.Contains(string(out), "FMUL") && !strings.Contains(string(out), "FMADD") {
		t.Fatalf("the compiler printed neither way of writing the function:\n%s", out)
	}
	return strings.Contains(string(out), "FMADD")
}
