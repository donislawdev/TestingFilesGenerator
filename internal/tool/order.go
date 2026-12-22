package tool

import "sort"

// listed is every tool in the order a list shows them: by id,
// except that a tool following another (Descriptor.Follows) comes after it.
// api-judge reads what api-requests writes, and a list naming the judge first
// asks a person to start with the second step.
//
// Sorted by where each tool's chain of Follows starts, then by how far down
// that chain it is, then by id - so the followers of one tool come straight
// after it in the order of their ids, and a follower of a follower after them.
//
// A Follows naming no tool, or a ring of tools following each other, leaves
// a tool in its own place by id rather than failing a list nobody can fix
// from the screen. TestEveryToolThatReadsAnotherIsListedAfterIt reports it.
func listed(all []Descriptor) []Descriptor {
	type place struct {
		root  string
		depth int
	}
	reg := make(map[string]Descriptor, len(all))
	for _, d := range all {
		reg[d.ID] = d
	}
	at := make(map[string]place, len(all))
	for id := range reg {
		root, depth := chainOf(reg, id)
		at[id] = place{root, depth}
	}
	sort.Slice(all, func(i, j int) bool {
		a, b := at[all[i].ID], at[all[j].ID]
		if a.root != b.root {
			return a.root < b.root
		}
		if a.depth != b.depth {
			return a.depth < b.depth
		}
		return all[i].ID < all[j].ID
	})
	return all
}

// chainOf is the tool the chain of Follows above id starts at, and how many
// steps down from it id is. A chain that leaves the registry, or does not end
// within as many steps as there are tools, is a ring or a typo, and id starts
// its own.
func chainOf(reg map[string]Descriptor, id string) (string, int) {
	root, depth := id, 0
	for range len(reg) {
		next := reg[root].Follows
		if next == "" {
			return root, depth
		}
		if _, ok := reg[next]; !ok {
			return id, 0
		}
		root, depth = next, depth+1
	}
	return id, 0
}
