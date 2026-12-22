package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// installCommand is an installer where a command begins - at the start of a
// line of a run block, after run:, or after something that ends the command
// before it. A sentence that only names one, inside an echo, is not a command.
var installCommand = regexp.MustCompile(
	`(?:^\s*(?:- )?|\brun:\s+|[;&|(]\s*)((?:python3?\s+-m\s+)?pip3?\s+install|npm\s+(?:ci|install|i)|npx)\s([^;&|)]*)`)

// ownFile is a package given as a path, which is a file this repository built.
var ownFile = regexp.MustCompile(`^"?\.{1,2}/`)

// installs are the installers a workflow line starts, each with what follows
// it up to the end of that command.
func installs(line string) [][2]string {
	var found [][2]string
	for _, m := range installCommand.FindAllStringSubmatch(line, -1) {
		found = append(found, [2]string{strings.Join(strings.Fields(m[1]), " "), m[2]})
	}
	return found
}

// installProblem is what an installer started with these arguments would take
// from outside without a check, or nothing.
func installProblem(installer, args string) string {
	switch {
	case strings.HasSuffix(installer, "install") && !strings.HasPrefix(installer, "npm"):
		if !strings.Contains(args, "--require-hashes") {
			return "takes whatever the index serves under that version. Install from a list in .github compiled with --generate-hashes, and pass --require-hashes"
		}
		if !strings.Contains(args, "--only-binary :all:") {
			return "may run the build script of a source package. Pass --only-binary :all:"
		}
	case installer == "npx":
		if !strings.Contains(args, "--no-install") {
			return "downloads the package and runs it when the lockfile did not bring it. Pass --no-install"
		}
	default:
		if !strings.Contains(args, "--ignore-scripts") && !onlyOwnFiles(args) {
			return "runs the install scripts of every package it brings. Pass --ignore-scripts"
		}
	}
	return ""
}

// onlyOwnFiles is whether every package an npm install names is a file.
func onlyOwnFiles(args string) bool {
	files := 0
	for _, word := range strings.Fields(args) {
		if strings.HasPrefix(word, "-") {
			continue
		}
		if !ownFile.MatchString(word) {
			return false
		}
		files++
	}
	return files > 0
}

// What a workflow installs is held to what was looked at.
//
// A version alone names what an index serves today, and a package can run code
// of its own while it is installed. So pip installs from a list with a sum for
// every file and never builds one, npm runs no script of a package, and npx
// starts only what the lockfile brought. A package this repository built and
// installs from a file is what is being tested, scripts included.
func TestWhatAWorkflowInstallsIsHeldToWhatWasLookedAt(t *testing.T) {
	// The canaries: a line of each kind that takes more than was looked at,
	// and the same command held.
	for _, c := range []struct {
		line string
		want int
	}{
		{"        run: pip install -r .github/requirements-semgrep.txt", 1},
		{"          python -m pip install --require-hashes -r list.txt", 1},
		{"          set -e && python3 -m pip install --only-binary :all: shapely", 1},
		{"          pip install --require-hashes --only-binary :all: -r list.txt", 0},
		{"          npm ci --no-audit", 1},
		{"          npm install --prefix out mailparser@3.15.1", 1},
		{"          npm ci --no-audit --ignore-scripts", 0},
		{`          npm install --no-audit "../tarballs/$platform" "../tarballs/$main"`, 0},
		{`          npm install "../tarballs/$main" mailparser`, 1},
		{"          npx tsc --noEmit", 1},
		{`          said="$(npx tfg version)"`, 1},
		{`          said="$(npx --no-install tfg version)"`, 0},
		{`          echo "staging it would make npm install give people an older tfg"`, 0},
	} {
		got := 0
		for _, i := range installs(c.line) {
			if installProblem(i[0], i[1]) != "" {
				got++
			}
		}
		if got != c.want {
			t.Fatalf("%q has %d problems by this guard, and it has %d", c.line, got, c.want)
		}
	}

	root := repoRoot(t)
	dir := filepath.Join(root, ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, file := range append(yamlFilesIn(entries, dir), actionFiles(t, filepath.Join(root, ".github", "actions"))...) {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		// A command carried over to the next line is one command.
		text := strings.ReplaceAll(withoutYamlComments(string(body)), "\\\n", " ")
		for _, line := range strings.Split(text, "\n") {
			for _, i := range installs(line) {
				seen[strings.Fields(strings.TrimPrefix(i[0], "python -m "))[0]]++
				if why := installProblem(i[0], i[1]); why != "" {
					t.Errorf("%s: %s\n  %s", filepath.Base(file), strings.TrimSpace(line), i[0]+" there "+why)
				}
			}
		}
	}
	// The state this guard is about: the workflows do install with all three.
	for _, installer := range []string{"pip", "npm", "npx"} {
		if seen[installer] == 0 {
			t.Errorf("no workflow line starts %s by this guard, so it asked nothing about it - teach it the new way they are written", installer)
		}
	}
}
