package guard

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The official MCP Registry is where assistant apps look for servers, and an
// entry sent there cannot be changed afterwards. server.json is that entry,
// python/testing-files-generator/release/registry.py puts the version of the
// release in it and refuses what would be wrong, and pypi.yml sends it.

const registryScript = pyPackage + "/release/registry.py"

// registryEntry runs the script on server.json as the edits leave it, inside a
// copy of the package, and gives back what it wrote and what it complained of.
func registryEntry(t *testing.T, version string, edits map[string][2]string) (string, string, error) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"server.json", registryScript, pyPackage + "/release/assemble.py", pyPackage + "/pyproject.toml", pyPackage + "/README.md"} {
		body := npmFile(t, name)
		if e, asked := edits[name]; asked {
			if !strings.Contains(body, e[0]) {
				t.Fatalf("%s holds no %q, so the case that changes it asks nothing", name, e[0])
			}
			body = strings.ReplaceAll(body, e[0], e[1])
		}
		at := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// assemble.py reads the systems from the code of the package.
	src := filepath.FromSlash(pyPackage + "/src")
	if err := os.CopyFS(filepath.Join(dir, src), os.DirFS(filepath.Join(repoRoot(t), src))); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "entry.json")
	cmd := exec.Command(pythonForGate(t), "-B", filepath.FromSlash(registryScript), version, "server.json", out)
	cmd.Dir = dir
	said, err := cmd.CombinedOutput()
	written, readErr := os.ReadFile(out)
	if err == nil && readErr != nil {
		t.Fatalf("registry.py passed and wrote no entry: %v\n%s", readErr, said)
	}
	return string(written), string(said), err
}

// TestTheRegistryEntryStartsTheServerOfThisRelease reads the entry the way an
// app does: the command it makes of it has to be one the package has, with the
// argument that starts the server.
func TestTheRegistryEntryStartsTheServerOfThisRelease(t *testing.T) {
	written, said, err := registryEntry(t, "1.2.3", nil)
	if err != nil {
		t.Fatalf("registry.py refuses the server.json of this repository: %v\n%s", err, said)
	}
	var entry struct {
		Name, Version string
		Packages      []struct {
			RegistryType, Identifier, Version, RuntimeHint string
			PackageArguments                               []struct{ Type, Value string }
		}
	}
	if err := json.Unmarshal([]byte(written), &entry); err != nil {
		t.Fatalf("the entry is not JSON: %v\n%s", err, written)
	}
	if entry.Version != "1.2.3" || len(entry.Packages) != 1 || entry.Packages[0].Version != "1.2.3" {
		t.Fatalf("the entry of release 1.2.3 does not say so in both places:\n%s", written)
	}
	p := entry.Packages[0]
	if p.RegistryType != "pypi" || p.RuntimeHint != "uvx" || len(p.PackageArguments) != 1 || p.PackageArguments[0].Type != "positional" || p.PackageArguments[0].Value != "mcp" {
		t.Errorf("an app makes its command of the entry, and it has to come out as uvx testing-files-generator mcp:\n%s", written)
	}

	refused := []struct {
		why, version string
		edits        map[string][2]string
		names        string
	}{
		{"a release candidate", "1.2.3-rc.1", nil, "not a stable version"},
		{"a version written by hand", "1.2.3", map[string][2]string{"server.json": {`"version": "0.0.0-development",` + "\n      \"runtimeHint\"", `"version": "0.7.0",` + "\n      \"runtimeHint\""}}, "holds the versions"},
		{"a README that names another server", "1.2.3", map[string][2]string{pyPackage + "/README.md": {"mcp-name: io.github.donislawdev/", "mcp-name: io.github.somebody/"}}, "exactly once"},
		{"a README with no name", "1.2.3", map[string][2]string{pyPackage + "/README.md": {"mcp-name:", "name:"}}, "exactly once"},
		{"a package of somebody else", "1.2.3", map[string][2]string{"server.json": {`"identifier": "testing-files-generator"`, `"identifier": "another"`}}, "one package"},
		{"a command the package does not have", "1.2.3", map[string][2]string{pyPackage + "/pyproject.toml": {"\ntesting-files-generator = ", "\nanother = "}}, "has no command"},
		{"a description the registry cuts off", "1.2.3", map[string][2]string{"server.json": {"A standalone program", strings.Repeat("A standalone program ", 5)}}, "characters long"},
	}
	for _, c := range refused {
		written, said, err := registryEntry(t, c.version, c.edits)
		if err == nil || written != "" || !strings.Contains(said, c.names) {
			t.Errorf("%s: registry.py has to refuse it, say %q and write nothing. It ended with %v, wrote %d bytes and said:\n%s", c.why, c.names, err, len(written), said)
		}
	}
}

// TestTheRegistryIsToldOnlyAfterPyPI holds the job to its place: after the
// packages the owner approved, never on a rehearsal, with a publisher checked
// before it runs.
func TestTheRegistryIsToldOnlyAfterPyPI(t *testing.T) {
	workflow := npmFile(t, ".github/workflows/pypi.yml")
	if faults := registryJobFaults(workflow); len(faults) != 0 {
		t.Errorf("the registry job of pypi.yml:\n  %s", strings.Join(faults, "\n  "))
	}
	for why, change := range map[string][2]string{
		"beside the upload":        {"needs: [which, publish]", "needs: [which]"},
		"on a rehearsal":           {"if: needs.which.outputs.index == 'pypi'\n    runs-on", "if: needs.which.outputs.index != 'none'\n    runs-on"},
		"an unchecked publisher":   {"sha256sum -c -", "cat"},
		"with no entry of its own": {"release/registry.py", "release/other.py"},
	} {
		changed := strings.Replace(workflow, change[0], change[1], 1)
		if changed == workflow || len(registryJobFaults(changed)) == 0 {
			t.Errorf("a registry job %s passes for a good one, so this guard asks nothing", why)
		}
	}
}

func registryJobFaults(workflow string) []string {
	job := regexp.MustCompile(`(?ms)^  registry:\n(.*?)(?:^  [a-z][a-z-]*:\n|\z)`).FindStringSubmatch(workflow)
	if job == nil {
		return []string{"there is none"}
	}
	var faults []string
	for _, line := range []string{
		"    needs: [which, publish]",
		"    if: needs.which.outputs.index == 'pypi'",
		"      id-token: write",
	} {
		if !slices.Contains(strings.Split(job[1], "\n"), line) {
			faults = append(faults, "it does not say "+strings.TrimSpace(line))
		}
	}
	order := []string{"release/registry.py", "sha256sum -c -", "tar -xzf", "mcp-publisher\" publish"}
	at := -1
	for _, step := range order {
		next := strings.Index(job[1], step)
		if next <= at {
			faults = append(faults, step+" is missing or out of its place")
		}
		at = next
	}
	return faults
}
