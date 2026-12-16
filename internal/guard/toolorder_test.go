package guard

import (
	"sort"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// misplacedFollowers is what is wrong with the order of a list of tools: a
// tool following one the list does not hold, or one it is listed before.
func misplacedFollowers(all []tool.Descriptor) []string {
	at := map[string]int{}
	for i, d := range all {
		at[d.ID] = i
	}
	var out []string
	for i, d := range all {
		if d.Follows == "" {
			continue
		}
		lead, ok := at[d.Follows]
		switch {
		case !ok:
			out = append(out, d.ID+" follows "+d.Follows+", which is not a tool of this build")
		case lead >= i:
			out = append(out, d.ID+" follows "+d.Follows+" and is listed before it, or is it")
		}
	}
	return out
}

// TestEveryToolThatReadsAnotherIsListedAfterIt holds the order the window
// offers the tools in and tfg tool list prints them in: a tool that reads
// another's output after that one, the rest by id. The window opens on the
// first tool, and by id alone that was api-judge, the second step of a pair
// (the owner's decision of 2026-12-16).
func TestEveryToolThatReadsAnotherIsListedAfterIt(t *testing.T) {
	// The canaries: a follower listed first, one following no tool, and a
	// list in the right order, which must pass.
	if len(misplacedFollowers([]tool.Descriptor{{ID: "b", Follows: "a"}, {ID: "a"}})) != 1 ||
		len(misplacedFollowers([]tool.Descriptor{{ID: "b", Follows: "gone"}})) != 1 ||
		len(misplacedFollowers([]tool.Descriptor{{ID: "a"}, {ID: "b", Follows: "a"}})) != 0 {
		t.Fatal("misplacedFollowers reads a list of tools wrongly, so this guard proves nothing about the real one")
	}

	all := tool.All()
	var leaders []string
	followers := 0
	for _, d := range all {
		if d.Follows != "" {
			followers++
			continue
		}
		leaders = append(leaders, d.ID)
	}
	// Asked rather than assumed: with no tool following another, the order
	// below is never asked for, and this guard would be green about nothing.
	if followers == 0 {
		t.Fatal("no tool follows another, so the order this guard holds is not asked for by any tool")
	}
	for _, problem := range misplacedFollowers(all) {
		t.Error(problem)
	}
	if !sort.StringsAreSorted(leaders) {
		t.Errorf("the tools that follow none are not in the order of their ids: %v", leaders)
	}
	t.Logf("%d tool(s), %d of them listed after the tool they follow", len(all), followers)
}
