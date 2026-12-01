//go:build !windows

// Part of package cli. See cli.go.
package cli

// nameNotAllowed is never true off Windows, where a name may hold * and ?. The
// number Windows uses for that refusal is a different error here - ENOMEDIUM
// on Linux - so it is not asked at all.
func nameNotAllowed(error) bool {
	return false
}
