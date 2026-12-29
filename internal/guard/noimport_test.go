package guard

import (
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The window asks Windows for no library but the kernel's before its first line.
//
// A library in the executable's import table is loaded before any code of ours
// runs, and Windows looks for most of them beside the program first. A download
// folder is where the program often stands, so a file somebody planted there
// under the right name would run with it. internal/gui/onlysystem sends Windows
// to its own folder for every library asked for later, and an import in the
// table is asked for earlier than that. kernel32.dll is one Windows never takes
// from anywhere else.
//
// Measured on 2026-12-29: the finished window asks for kernel32.dll and nothing
// more. The window before it asked for fifteen, because it was linked with C.
//
// Asked of a built binary and not of the source, because only the linker knows
// what ends up in the table. The table is read through debug/pe's
// ImportedSymbols: ImportedLibraries answers with an empty list for every
// binary (2026-09-17). Each symbol names the library it comes from.
//
// The build runs in a CI job of its own and the test matrix skips it through
// the variable below. A guard holds the workflow to both halves.
const importTableJobVariable = "TFG_IMPORT_TABLE_JOB"

func TestTheWindowBinaryAsksForNoLibraryButTheKernel(t *testing.T) {
	if os.Getenv(importTableJobVariable) != "" {
		t.Skipf("skipped here on purpose: %s is set, so the import table is read by the CI job of its own - see ci.yml", importTableJobVariable)
	}
	if runtime.GOOS != "windows" {
		t.Skipf("the program this is compared with is one of Windows, and this is %s", runtime.GOOS)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("no Go toolchain here, so no binary can be built to read an import table from: %v", err)
	}

	built := filepath.Join(t.TempDir(), "tfg-gui.exe")
	// The shipped build: the tags and the linker flags the repository declares,
	// and no C compiler, because the table belongs to the binary people download.
	build := exec.Command("go", "build", "-tags", buildTags(), "-ldflags="+windowLinkerFlags(t), "-o", built, "./cmd/tfg-gui")
	build.Dir = filepath.Join("..", "..")
	build.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building ./cmd/tfg-gui: %v\n%s", err, out)
	}

	if early := besidesTheKernel(importedLibraries(t, built)); len(early) > 0 {
		t.Errorf("the window asks Windows for %s before its first line runs.\n"+
			"Reason: Windows looks for a library beside the program first, and the rule of\n"+
			"internal/gui/onlysystem that stops it is not there yet at that moment.\n"+
			"What to do: something is linked in C now, or imports a library by name. Load it from\n"+
			"code instead, after that rule.", strings.Join(early, ", "))
	}

	// The canary: a program of Windows itself, linked in C, which asks for more.
	ordinary := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	if len(besidesTheKernel(importedLibraries(t, ordinary))) == 0 {
		t.Fatalf("%s seems to ask for no library but the kernel's either, so this cannot tell the two apart", ordinary)
	}
}

// besidesTheKernel is the libraries that are not kernel32.dll, in order.
func besidesTheKernel(libraries map[string]bool) []string {
	var others []string
	for _, name := range sortedKeys(libraries) {
		if name != "kernel32.dll" {
			others = append(others, name)
		}
	}
	return others
}

// importedLibraries is the set of libraries a Windows binary imports at load
// time, lower cased, derived from the symbols its import table names.
func importedLibraries(t *testing.T, path string) map[string]bool {
	t.Helper()
	f, err := pe.Open(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	defer f.Close()
	symbols, err := f.ImportedSymbols()
	if err != nil {
		t.Fatalf("reading the import table of %s: %v", path, err)
	}
	libraries := map[string]bool{}
	for _, symbol := range symbols {
		// "ChoosePixelFormat:GDI32.dll" - the library after the last colon.
		if i := strings.LastIndex(symbol, ":"); i >= 0 {
			libraries[strings.ToLower(symbol[i+1:])] = true
		}
	}
	if len(libraries) == 0 {
		t.Fatalf("%s names no imported library at all, so nothing here was read", path)
	}
	return libraries
}
