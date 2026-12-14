package guard

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// C written in this tree lives only in the files named here, each with why.
//
// The window is built with C because the toolkit draws through it, and that
// C is the toolkit's and the OpenGL binding's (third_party, gogl_test.go).
// Our own C is the place a memory error can come from that no Go guard sees,
// so writing any is a decision rather than a habit, the way concurrency is
// (concurrency_test.go). The first file, on 2026-12-14, asks the open panel
// of macOS, which AppKit offers in Objective-C alone. The dialog of Windows
// is asked through syscall without any (docs/SYSTEM-CHOOSER-2026-12-14.md).
var mayWriteC = map[string]string{
	"internal/gui/chooser/panel_darwin.go": "the open panel of macOS is offered in Objective-C alone",
}

// notOurs is every folder of the root that holds C or Go somebody else wrote,
// or that is no part of what is built, with why it is not read.
var notOurs = map[string]string{
	"third_party": "the OpenGL binding the toolkit draws through, a copy held to its module by gogl_test.go",
	"tools":       "probes and scripts of a repository of their own, never built into a program people get",
	"docs":        "documents of a repository of their own",
}

// Every file of ours that holds C is named, and every file named holds some.
// Read from the files themselves, whatever system they are built for, since a
// file for macOS is left out of every build on this machine.
func TestCIsWrittenOnlyWhereItWasPutOnPurpose(t *testing.T) {
	root := repoRoot(t)
	found, err := filesWritingC(root, notOurs)
	if err != nil {
		t.Fatal(err)
	}
	unnamed, idle := againstTheList(found, mayWriteC)
	for _, rel := range unnamed {
		t.Errorf("%s writes C, and no file of ours may unless it is named in mayWriteC with the reason. "+
			"C is where a memory error comes from that no Go guard sees - ask the owner before naming it.", rel)
	}
	for _, rel := range idle {
		t.Errorf("%s is named as writing C and writes none. Take it off the list, or the next C put there "+
			"arrives already allowed.", rel)
	}
	// The walk reached the files it holds to: a list whose files were never
	// read would pass with every one of them idle, which the check above
	// already reports, so this asks for the folder it walks from.
	if _, err := os.Stat(filepath.Join(root, "internal", "gui", "chooser")); err != nil {
		t.Fatalf("the folder of the one file allowed to write C is not under %s: %v", root, err)
	}

	// The canary: a tree with one file allowed and writing C, one writing C
	// unnamed, a file of C source beside them unnamed, one named writing none,
	// Go assembly, and one in a folder not ours. The scan has to name the
	// second, third and fourth and pass over the rest.
	planted := t.TempDir()
	plant(t, planted, "a/allowed.go", "package a\n\n// #include <stdio.h>\nimport \"C\"\n")
	plant(t, planted, "a/unnamed.go", "package a\n\nimport (\n\t\"fmt\"\n\t\"C\"\n)\n\nvar _ = fmt.Sprint\n")
	plant(t, planted, "a/extra.c", "int extra(void) { return 1; }\n")
	plant(t, planted, "a/quiet.go", "package a\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n")
	plant(t, planted, "a/fast_amd64.s", "TEXT ·fast(SB),4,$0\n\tRET\n")
	plant(t, planted, "theirs/c.go", "package theirs\n\nimport \"C\"\n")
	seen, err := filesWritingC(planted, map[string]string{"theirs": "planted"})
	if err != nil {
		t.Fatal(err)
	}
	gotUnnamed, gotIdle := againstTheList(seen, map[string]string{"a/allowed.go": "planted", "a/quiet.go": "planted"})
	if strings.Join(gotUnnamed, ",") != "a/extra.c,a/unnamed.go" || strings.Join(gotIdle, ",") != "a/quiet.go" {
		t.Errorf("on a planted tree the scan named %v as unnamed and %v as idle - want a/extra.c, a/unnamed.go and a/quiet.go",
			gotUnnamed, gotIdle)
	}
}

// nativeSources are the endings of the files cgo compiles beside a Go file
// that imports C, from the documentation of cgo. Assembly for Go itself (.s)
// and objects linked as they are (.syso, the icons of the programs) are not C.
var nativeSources = map[string]bool{
	".c": true, ".h": true, ".m": true, ".mm": true, ".cc": true, ".cpp": true, ".cxx": true,
	".hh": true, ".hpp": true, ".hxx": true, ".S": true, ".sx": true,
}

// filesWritingC is every Go file under root, outside the folders skipped,
// that imports C, and every file of C source there, as a path from root with
// forward slashes.
func filesWritingC(root string, skipped map[string]string) (map[string]bool, error) {
	found := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if _, skip := skipped[rel]; skip || (rel != "." && strings.HasPrefix(entry.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if nativeSources[filepath.Ext(rel)] {
			found[rel] = true
			return nil
		}
		if !strings.HasSuffix(rel, ".go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			if spec.Path.Value == `"C"` {
				found[rel] = true
			}
		}
		return nil
	})
	return found, err
}

// againstTheList is the files writing C that the list does not name, and the
// files it names that write none, each sorted.
func againstTheList(found map[string]bool, allowed map[string]string) (unnamed, idle []string) {
	for rel := range found {
		if _, ok := allowed[rel]; !ok {
			unnamed = append(unnamed, rel)
		}
	}
	for rel := range allowed {
		if !found[rel] {
			idle = append(idle, rel)
		}
	}
	sort.Strings(unnamed)
	sort.Strings(idle)
	return unnamed, idle
}

// plant writes a file under root, making its folders.
func plant(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
