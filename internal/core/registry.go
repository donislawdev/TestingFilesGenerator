package core

import (
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Registry is everything a build knows of one kind - its formats, its damages,
// its presets, its tools - by the id a person types.
//
// Each of those adds its own at start up, from the file that declares it, so a
// new one is one declaration rather than an edit in every list of them. What a
// complete declaration is differs from kind to kind and stays with the kind.
// This holds what does not differ: one id is one thing, a list comes in an
// order, and an id nobody declared is refused with the ones that were.
//
// Written while the program starts and read by everything after, a run of the
// engine on several goroutines included, which is what the lock is for.
type Registry[T any] struct {
	of      string
	unknown func(id string, known []string) error

	mu    sync.RWMutex
	known map[string]T
}

// NewRegistry is an empty one. of is what the package calls itself in a panic,
// and unknown is the refusal of an id that nobody declared.
func NewRegistry[T any](of string, unknown func(id string, known []string) error) *Registry[T] {
	return &Registry[T]{of: of, unknown: unknown, known: map[string]T{}}
}

// Add puts one in under its id. It panics when there is no id or the id is
// taken, because both are mistakes in the code that a build should not
// survive, rather than conditions to handle while it runs.
func (r *Registry[T]) Add(id string, one T) {
	if id == "" {
		panic(r.of + ": one was registered with no id")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, taken := r.known[id]; taken {
		panic(fmt.Sprintf("%s: %q is registered twice", r.of, id))
	}
	r.known[id] = one
}

// Get is the one of this id, or the refusal that names the ids there are.
func (r *Registry[T]) Get(id string) (T, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	one, ok := r.known[id]
	if !ok {
		return one, r.unknown(id, r.ids())
	}
	return one, nil
}

// IDs is every id, sorted.
func (r *Registry[T]) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.ids()
}

// All is every one of them in the order of their ids, so that nothing shown or
// written depends on the order a map happens to have.
func (r *Registry[T]) All() []T {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]T, 0, len(r.known))
	for _, id := range r.ids() {
		out = append(out, r.known[id])
	}
	return out
}

// ids is the sorted ids. The caller holds the lock.
func (r *Registry[T]) ids() []string {
	return slices.Sorted(maps.Keys(r.known))
}
