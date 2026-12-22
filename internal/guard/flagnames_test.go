package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Nothing below the two surfaces spells a setting the way only one of them
// takes it.
//
// O79, seen on a screenshot of the refused preset screen on 2026-08-11: the
// window said "Raise --limit above 1051991 B, narrow --spread", and the window
// labels those fields "limit" and "spread" and has no flags on it anywhere. It
// was not one sentence - twelve messages across six files were written in
// command line spelling, and every one of them can be shown in the window,
// because that is the point of writing them once in the engine.
//
// The command line is where flags live and is not scanned. Neither is the
// window, which quotes nothing of the sort. What is scanned is everything both
// of them show: the engine, the core, the formats, the presets and the recipe.
//
// The pattern is deliberately about the SYNTAX rather than about a list of
// flag names. A list would need a line adding every time a flag is, which is
// the kind of guard somebody forgets to extend - and the defect is the dashes,
// not which word follows them.
// packagesBelowTheSurfaces is every package the layer map puts under the
// command line and the window, as a path from this directory.
//
// Derived rather than written out, and that is the whole of O197. The list
// here used to name seven directories by hand, and internal/damage arrived on
// 2026-09-08 without joining it - a package on layer 2, under BOTH surfaces,
// whose refusals the window and the command line both show. Measured when the
// gap was found: zero flag spellings in it, so the hole was empty. It was still
// a hole, and the next package below the surfaces would have fallen in it too.
//
// The layer map is the right source rather than a walk of internal, because
// TestLayeringHoldsForEveryPackage already refuses a package that is neither on
// the ladder nor declared test only. So this covers a package added tomorrow
// with nothing to remember, and it leaves out the two test only packages on
// purpose: internal/oracle carries the flags of other people's programs in raw
// strings - inkscape and ffprobe are called with real command lines - and
// measured on 2026-09-09 it holds three of them. A walk of internal would
// redden on those, which is how a guard gets switched off inside a week.
func packagesBelowTheSurfaces(t *testing.T) []string {
	t.Helper()

	// Anything above the surfaces is a binary, anything below is what both of
	// them show.
	const surfaces = surfaceLayer

	var out []string
	for pkg, n := range layer {
		if n >= surfaces {
			continue
		}
		rest, inside := strings.CutPrefix(pkg, "internal/")
		if !inside {
			// Nothing below the surfaces lives outside internal today.
			// Saying so rather than silently skipping it, because a
			// package that did would go unscanned and look scanned.
			t.Errorf("%s sits below the surfaces and outside internal, so this guard does not know where to read it", pkg)
			continue
		}
		out = append(out, filepath.Join("..", rest))
	}
	if len(out) == 0 {
		t.Fatal("the layer map put no package below the surfaces, so this guard would read nothing")
	}
	sort.Strings(out)
	return out
}

// flagLike is a dash pair followed by a letter. "|---|---|" in generated
// markdown is three dashes and does not match, and neither does a range or an
// em dash written as two.
var flagLike = regexp.MustCompile(`--[a-z]`)

// spellsAFlag says whether a text holds a dash pair followed by a letter other
// than the "xn--" every international domain name opens a label with in ASCII
// (RFC 3490) - an html page links to one (docs/HTML-5-2026-10-14.md).
//
// Forgiven by where the two dashes stand, not by taking the prefix out of the
// text first: taken out, "xn---limit" became "-limit" and the flag in it was
// gone (review of #185). Two matches cannot overlap, because a match ends on a
// letter and the next one would have to start on a dash, so the matches found
// are every dash pair there is.
func spellsAFlag(value string) bool {
	for _, at := range flagLike.FindAllStringIndex(value, -1) {
		if !opensAnInternationalLabel(value, at[0]) {
			return true
		}
	}
	return false
}

// opensAnInternationalLabel says whether the dash pair at i is the one of an
// "xn--" starting a label - at the start of the text, or after a character
// that cannot be part of a name. "max-xn--limit" is a name with a flag in it.
func opensAnInternationalLabel(value string, i int) bool {
	if i < 2 || value[i-2:i] != "xn" {
		return false
	}
	if i == 2 {
		return true
	}
	c := value[i-3]
	inName := c == '-' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
	return !inName
}

// othersFlags are the literals below the surfaces that spell a flag of ANOTHER
// program: a command line a person copies into that program, which has no other
// spelling and no field of this window to point at. The request kits print how
// to run them (docs/API-TESTING-2026-12-16.md section 10), and k6 writes the
// lines the judge reads only with these two flags.
//
// Keyed file|literal and exact in both directions, as the address registry of
// notelemetry_test.go is: a flag spelled and not listed fails, and an entry no
// file holds any more fails too. Keyed by the file, so a flag of tfg written
// in another file is never forgiven by the words of an entry here.
var othersFlags = map[string]string{
	"internal/tool/apitest/kitsaid.go| --env-var ":                                                "Newman takes a variable of a collection only on its command line",
	"internal/tool/apitest/postman.go| Give the token with --env-var ":                            "the same, in the description of the collection",
	"internal/tool/apitest/bruno.go|bru run --env-var ":                                           "the Bruno CLI takes a variable of a collection only on its command line too",
	"internal/tool/apitest/kitsaid.go|k6 run --log-format raw --log-output file=results.txt ":     "k6 writes the lines the judge reads only with these flags",
	"internal/tool/apitest/k6.go|//   k6 run --log-format raw --log-output file=results.txt %s\n": "the same, at the head of the script",
	"internal/assistants/apps.go|claude mcp add --transport stdio --scope user ":                  "Claude Code takes a server for every folder only on its command line",
	"internal/assistants/program.go|--from":                                                       "uvx runs a command whose name is not the one of its package only with this flag",
	// Not a flag at all, and not a message: the boundary of a form body, which
	// is bytes of the file. A boundary line opens with two dashes (RFC 2046),
	// and browsers put four more in front of the boundary they make.
	"internal/format/multipart/part.go|----tfgFormBoundary%016x": "the boundary written into a form body, the way browsers spell theirs",
}

// forgivenAsOthers says whether the literal at rel (a path from the root of
// the repository) is listed in othersFlags, and marks the entry as used.
func forgivenAsOthers(rel, value string, used map[string]bool) bool {
	key := rel + "|" + value
	if _, ok := othersFlags[key]; !ok {
		return false
	}
	used[key] = true
	return true
}

func TestNoMessageBelowTheSurfacesIsWrittenInFlagSpelling(t *testing.T) {
	// The canary of the registry: an entry forgives its own file only.
	if forgivenAsOthers("internal/core/says.go", " --env-var ", map[string]bool{}) ||
		!forgivenAsOthers("internal/tool/apitest/kitsaid.go", " --env-var ", map[string]bool{}) {
		t.Fatal("othersFlags forgives a literal by its words alone or not at all, so this guard reads the registry wrongly")
	}
	// The canary: what the reading must find and what it must leave alone, so
	// a change to what is forgiven shows here rather than as a quiet pass.
	for value, flag := range map[string]bool{
		"Raise --limit above it":                    true,
		"https://xn--bcher-kva.example/":            false,
		"xn---limit":                                true,
		"max-xn--limit":                             true,
		"https://xn--bcher-kva.example/ or --limit": true,
	} {
		if spellsAFlag(value) != flag {
			t.Fatalf("%q was read as a flag: %v. It is %v, so this guard reads text wrongly", value, !flag, flag)
		}
	}

	dirs := packagesBelowTheSurfaces(t)
	scanned, found := 0, 0
	used := map[string]bool{}
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(matches) == 0 {
			t.Errorf("%s is on the ladder and holds no Go file, so the layer map names a package that is not there", dir)
		}
		for _, path := range matches {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			scanned++
			rel := "internal/" + filepath.ToSlash(strings.TrimPrefix(path, ".."+string(filepath.Separator)))
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			// Literals only. A comment may say --limit while explaining why the
			// message does not, and that comment is the record of the decision.
			ast.Inspect(file, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					return true
				}
				if spellsAFlag(value) && !forgivenAsOthers(rel, value, used) {
					found++
					t.Errorf("%s writes a setting in command line spelling:\n  %q\n"+
						"This text is shown by the window too, and there are no flags on it.",
						path, value)
				}
				return true
			})
		}
	}
	if scanned == 0 {
		t.Fatal("no files were read, so this guard proved nothing")
	}
	for key := range othersFlags {
		if !used[key] {
			t.Errorf("othersFlags forgives %q, and no file below the surfaces writes it any more. "+
				"Remove the entry, because a permission nothing uses is one the next flag hides behind", key)
		}
	}
	t.Logf("read %d files below the surfaces, %d wrote a flag, %d flag(s) of other programs forgiven", scanned, found, len(used))
}
