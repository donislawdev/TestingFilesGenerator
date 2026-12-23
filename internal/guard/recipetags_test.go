package guard

import (
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// afterACrashOfTheDecoder is how the reader of a recipe answers when the YAML
// library crashed and the crash was caught. On Windows with some processors it
// cannot be caught and the whole program ends (golang/go#81238), so a recipe
// answered with these words is a recipe that kills the tool there.
const afterACrashOfTheDecoder = "could not be read as YAML"

// TestATagWhereAListStandsNeverReachesTheDecoder holds the reader to refusing,
// before the YAML library is asked, every shape known to crash it.
//
// Found as a CI job on Windows that died in the middle of the recipe tests, on
// 2026-12-16 and again on 2026-12-23, while every run on other processors was
// green. So the crash itself cannot be asked for here. What can be asked for is
// who answered: the words the reader says after a crash are its own.
func TestATagWhereAListStandsNeverReachesTheDecoder(t *testing.T) {
	places := map[string]string{
		"targets":  "version: 1\ntargets: %s\n",
		"contains": "version: 1\ntargets:\n  - id: a\n    format: zip\n    size: 1kb\n    contains: %s\n",
		"damage":   "version: 1\ntargets:\n  - id: a\n    format: txt\n    size: 1kb\n    damage: %s\n",
	}
	for key, place := range places {
		for _, value := range []string{
			"! ", "!", "!!str", "!!str a", "!!seq", "!!map {a: 1}", "!a b", "!a {a: 1}", "&x ! ", "&x !a b", "! &x [a]", "! ! ", "! # a comment",
		} {
			src := strings.Replace(place, "%s", value, 1)
			_, err := recipe.Parse([]byte(src), "tags.yaml")
			if err == nil {
				t.Errorf("%q was accepted, and there is no list in it", src)
				continue
			}
			said := err.Error()
			if strings.Contains(said, afterACrashOfTheDecoder) {
				t.Errorf("%q crashed the YAML library, which ends the program on some Windows computers", src)
				continue
			}
			for _, want := range []string{"line ", key + " holds a list", "take the tag out"} {
				if !strings.Contains(said, want) {
					t.Errorf("%q is refused without %q: %s", src, want, said)
				}
			}
		}
	}

	// Reached by a name instead of standing there.
	for _, src := range []string{
		"with:\n  a: &x !a b\ntargets: *x\n",
		"targets: *x\nwith:\n  a: &x !a b\n",
		"version: 1\n&k targets: ! \n",
		"version: 1\n? targets\n: ! \n",
	} {
		_, err := recipe.Parse([]byte(src), "tags.yaml")
		if err == nil || strings.Contains(err.Error(), afterACrashOfTheDecoder) {
			t.Errorf("%q was answered with %v", src, err)
		}
	}

	// A tag in front of a real list was accepted before the check and still is.
	for _, src := range []string{
		"version: 1\ntargets: !!seq\n  - id: a\n    format: txt\n    size: 1kb\n",
		"version: 1\ntargets: !mine\n  - id: a\n    format: txt\n    size: 1kb\n    damage: !!seq [truncate]\n",
	} {
		if _, err := recipe.Parse([]byte(src), "tags.yaml"); err != nil {
			t.Errorf("%q has its list after the tag and was refused: %v", src, err)
		}
	}
}
