// Package legal is the reviewed list of what a built binary of this project
// carries that somebody else wrote: the modules it links, and the files those
// modules compile into it.
//
// Why a written list at all, when a scanner can read the binary. Measured on
// 2026-08-27 with syft 1.51.0: a scan of the window binary names all thirty
// artefacts with exact versions and attaches a licence to one of them. The
// inventory half is free, because Go records it in the binary itself. The
// licence half is the half no scanner can infer, and this list is that half.
//
// It also carries what no module list can carry: the files a module embeds.
// Three fonts reach the window binary from inside the library it is drawn
// with, under licences of their own, and a question asked about
// modules cannot see them. Nothing here noticed for as long as the window
// existed - see docs/OBSERVATIONS.md, O150.
//
// Nothing in this package is a version. A version is a fact about a build, so
// it is read from the build: by go list when a document is generated, and by
// debug.ReadBuildInfo when a binary is asked about itself. A written copy would
// be a third thing to keep true, and the one already written here drifted -
// see O151.
package legal

import "strings"

// ourModule is this project, spelled as go list spells it. It is here because
// the registry took its first entry for bytes that a package of OUR OWN embeds
// on 2026-09-15 (the Inter font under internal/gui/font), and such an entry is
// answered differently from the rest: whether a build carries it cannot be
// read off the build's list of modules, because both binaries are this one
// module. A guard checks the spelling against go list -m.
const ourModule = "github.com/donislawdev/TestingFilesGenerator"

// carrying is the set of our own packages that embed somebody else's bytes and
// are linked into the running binary.
//
// Filled by those packages themselves, from an init - so the answer comes from
// the build, the way debug.ReadBuildInfo answers for modules: a package's init
// runs exactly when the package is linked, and neither binary has to be told
// which of them it holds. Written only during initialisation, by one goroutine,
// and read afterwards, which is why there is no lock on it.
var carrying = map[string]bool{}

// Carrying is how a package of ours that embeds somebody else's bytes says it
// is in this binary. Called from that package's init and from nowhere else. A
// guard asks that every such package in the registry does call it, because a
// package that forgot would ship its bytes and drop off the licence command
// without a word.
func Carrying(pkg string) { carrying[pkg] = true }

// LinkedHere reports whether one of our own packages announced itself in the
// running binary. For a guard: the product reads carrying directly.
func LinkedHere(pkg string) bool { return carrying[pkg] }

// A Module is one module that a binary of this project links.
type Module struct {
	// Path is the module path as go list reports it. The Go runtime and
	// standard library are carried as "std", which is not a module and which
	// every binary here contains.
	Path string

	// SPDX is the licence identifier, taken from the published SPDX list and
	// read out of the module's own licence file rather than from a package
	// index. Checked against the list on 2026-08-28.
	SPDX string

	// Copyright is the line that licence file carries, quoted rather than
	// summarised. Empty only when the file carries none, and then Note says so
	// - a blank that reads like an oversight is worse than a sentence.
	Copyright string

	// Note is the sentence an entry needs when the fields above do not speak
	// for themselves: what the module does here, which system it appears on,
	// or why a field is empty.
	Note string
}

// An Asset is bytes that are not code: a file that some package compiles into
// a binary of this project through a go:embed directive.
//
// These are the entries a module list cannot hold. A font is not a dependency,
// it is a file inside one, and its licence is not the module's licence.
type Asset struct {
	// Name is what a person calls it, not what the file is called.
	Name string

	// Package is the import path that embeds the files, as go list reports it.
	Package string

	// Module is the module that package belongs to. Written rather than cut
	// out of the import path, because a module path is not a prefix anybody
	// can guess - and a binary asked what it carries answers from its list of
	// modules, which is where this has to match. A guard compares it with what
	// go list says the package's module is.
	Module string

	// Files are the embedded paths this entry accounts for, spelled as go list
	// spells them. A path ending in a slash accounts for everything embedded
	// beneath it, which is how a folder of shaders takes one entry.
	Files []string

	// CommandLine says the command line binary carries these bytes too, not
	// only the window. A decision written down rather than a measurement:
	// guards hold it to the packages the compiler links into tfg, to what
	// tfg license prints and to what the SBOM attaches to tfg, so a package
	// that starts or stops reaching the command line is a red guard, not a
	// sentence in the notices quietly going wrong.
	CommandLine bool

	// Terms are the files of the module that state the licence, spelled from its
	// root, where the module holds one for this file alone.
	Terms []string

	// SPDX, Copyright and Note carry the same meaning as on Module. Note is
	// where a disagreement goes: one font here says one thing in the module
	// and another in its own metadata, and both belong in the notices.
	SPDX      string
	Copyright string
	Note      string
}

// Modules returns the reviewed list of modules.
//
// The slice is shared rather than copied, and callers read it. That is the
// same contract the format registry states about its own tables: this list
// exists to be rendered and compared, and every caller in this tree does one
// of those two things.
func Modules() []Module { return modules }

// Assets returns the reviewed list of embedded files.
func Assets() []Asset { return assets }

// Ours reports whether the bytes are embedded by a package of this project
// rather than by somebody else's module. Such an entry is answered by package
// rather than by module wherever a build is asked what it carries - see
// embeddedItems - and a guard holds the command line binary to linking only
// the entries marked CommandLine.
func (a Asset) Ours() bool { return a.Module == ourModule }

// OurModule is this project's module path as the registry spells it, for the
// guard that checks the spelling against go list.
func OurModule() string { return ourModule }

// Covers reports whether this entry accounts for an embedded path, spelled the
// way go list spells it.
func (a Asset) Covers(embedded string) bool {
	for _, file := range a.Files {
		if covers(file, embedded) {
			return true
		}
	}
	return false
}

// covers answers for one declared path. A trailing slash means a directory and
// everything embedded beneath it.
func covers(declared, embedded string) bool {
	if strings.HasSuffix(declared, "/") {
		return strings.HasPrefix(embedded, declared)
	}
	return embedded == declared
}
