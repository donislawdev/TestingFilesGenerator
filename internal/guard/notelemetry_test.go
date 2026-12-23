package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Untouchable rule 8 and D16: this tool opens no outgoing connection. Two
// guards already look at that from the import graph - network_test.go reads our
// own import lines, and clinetwork_test.go asks the compiler what the command
// line binary actually links. Both answer the same question: does anything here
// reach for Go's networking.
//
// This file asks the other question, which neither of them can: is there
// ANOTHER way out. Four of them exist and none needs an import of net.
//
//   - An endpoint written into the code. A string is not an import, so a URL
//     sitting in a constant is invisible to both guards beside this one.
//   - A library loaded by name. internal/gui reaches uxtheme.dll and calls into
//     it by ordinal, which is a documented and wanted thing - and it is also the
//     exact shape that would load wininet.dll instead. This is Go's version of
//     ctypes.windll. Since 2026-09-06 that load names an absolute path under the
//     system directory rather than a bare file name, so the library's name moved
//     into a helper of ours and the scan follows it there - see
//     libraryLoadCalls.
//   - A socket opened under the import graph. syscall is legitimately imported
//     in eight shipped files for disk space, signals and dark menus, so banning
//     it is not available. Naming the socket shaped calls is.
//   - Shelling out. curl needs no networking package at all, and the exec ban in
//     network_test.go stops at layer 2 - internal/cli is layer 4 and cmd/tfg is
//     layer 5, so neither was covered by anything.
//
// So this is not a proof that no traffic leaves the machine. That still needs a
// traffic monitor and the requirement stands in docs/PRODUCT.md section 9. It is
// a LOCK on the surface: nobody adds a way out by accident, and adding one on
// purpose means editing a registry here and writing down why.
//
// Two things about the scope, both deliberate.
//
// It reads the files that go into a shipped binary, asked of the COMPILER
// rather than assumed from the tree. internal/oracle shells out to python and
// internal/site renders the website, and neither is shipped - judging them by
// the rules of the thing they measure is how an allowlist starts collecting
// exceptions that mean nothing.
//
// And it reads every .go file in those packages, INCLUDING the ones this system
// does not build. build.ImportDir honours the current build context, so
// diskspace_unix.go is invisible on Windows and diskspace_windows.go is
// invisible on Linux. A guard that only reads its own platform would let an
// endpoint into the other one and go green on every run that mattered.
//
// What it cannot see, said plainly rather than left to be discovered:
//
//   - A URL assembled at runtime. "https://" + host defeats the literal scan,
//     and nothing here executes anything.
//   - A third party module. The registries cover our own code. What the toolkit
//     links is a separate sentence, already written in clinetwork_test.go: the
//     window carries net/http it never starts, accepted on purpose and proven
//     rather than removed.
//   - Data leaving without a socket, such as a file written into a synced
//     folder. Nothing here looks at that.

// shippedPackage is one of our packages that the compiler puts into a binary.
type shippedPackage struct {
	rel   string
	files []string
}

// shippedSource lists our packages that reach either binary, with every .go
// file in them regardless of the build tags on it.
func shippedSource(t *testing.T) []shippedPackage {
	t.Helper()
	root := repoRoot(t)

	seen := map[string]bool{}
	for _, target := range []string{"../../cmd/tfg", "../../cmd/tfg-gui"} {
		for _, p := range linkedWithCGO(t, target) {
			if rel, ok := ourPackage(p); ok {
				seen[rel] = true
			}
		}
	}

	var out []shippedPackage
	for rel := range seen {
		dir := filepath.Join(root, filepath.FromSlash(rel))
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		var files []string
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			files = append(files, filepath.Join(dir, name))
		}
		out = append(out, shippedPackage{rel: rel, files: files})
	}

	// Below this the set is not the real one, and a registry checked against a
	// short list would report every entry as stale.
	if len(out) < 30 {
		t.Fatalf("only %d shipped package(s) found, which is too few to be the real set", len(out))
	}
	return out
}

// ourPackage turns a full import path into a module relative one.
func ourPackage(p string) (string, bool) {
	if p == modulePath {
		return "", true
	}
	if !strings.HasPrefix(p, modulePath+"/") {
		return "", false
	}
	return strings.TrimPrefix(p, modulePath+"/"), true
}

// --------------------------------------------------------------------------
// The registries. Each entry carries the reason it exists, and each is exact in
// BOTH directions: an unlisted use fails, and a listed one naming code that is
// gone fails too. Permission that outlives the code it was granted for is how
// an allowlist rots into a rubber stamp.
// --------------------------------------------------------------------------

// allowedURLs are the addresses that may appear as literals in shipped code.
//
// Most of them are XML namespaces, which are identifiers and not addresses:
// a namespace names a vocabulary, it is written INTO the files this tool
// generates, and nothing ever fetches it. The links of an html page are
// written into the page the same way. They are here anyway, because a scan
// that guessed which URLs are "only identifiers" would be guessing at exactly
// the shape somebody would use to hide one.
var allowedURLs = map[string]string{
	"internal/format/docx/docx.go|http://schemas.openxmlformats.org/officeDocument/2006/relationships": "OPC namespace, written into the document",
	"internal/format/docx/docx.go|http://schemas.openxmlformats.org/wordprocessingml/2006/main":        "WordprocessingML namespace",
	"internal/format/opc/opc.go|http://schemas.openxmlformats.org/package/2006/content-types":          "OPC content types namespace",
	"internal/format/otlp/vocabulary.go|https://opentelemetry.io/schemas/1.45.0":                       "the schema address of the semantic conventions, written into every batch as OTLP asks and never opened",
	"internal/format/opc/opc.go|http://schemas.openxmlformats.org/package/2006/relationships":          "OPC relationships namespace",
	"internal/format/pptx/pptx.go|http://schemas.openxmlformats.org/drawingml/2006/main":               "DrawingML namespace",
	"internal/format/pptx/pptx.go|http://schemas.openxmlformats.org/officeDocument/2006/relationships": "OPC namespace, written into the document",
	"internal/format/pptx/pptx.go|http://schemas.openxmlformats.org/presentationml/2006/main":          "PresentationML namespace",
	"internal/format/xlsx/xlsx.go|http://schemas.openxmlformats.org/officeDocument/2006/relationships": "OPC namespace, written into the document",
	"internal/format/xlsx/xlsx.go|http://schemas.openxmlformats.org/spreadsheetml/2006/main":           "SpreadsheetML namespace",
	"internal/format/svgfile/svg.go|http://www.w3.org/2000/svg":                                        "SVG namespace, written into the image",
	"internal/legal/spdx.go|https://github.com/donislawdev/TestingFilesGenerator":                      "this project, named in the bill of materials it writes",
	"internal/legal/modules.go|https://github.com/nicksnyder":                                          "part of a third party copyright line, copied into the notices we ship",
	"internal/version/version.go|https://www.gnu.org/licenses/gpl-3.0.html":                            "where the GPL text is, named by the licence notice this tool prints",
	"internal/gui/text/screens.go|https://donislawdev.com/support/": "the support page, handed to the system browser on a click - " +
		"untouchable rule 8 permits this and permits nothing else like it",
	// The links an html page carries when links is set, written INTO the page
	// on domains RFC 2606 keeps for examples, and never followed by anything in
	// this program (docs/HTML-5-2026-10-14.md section 2.1).
	"internal/format/htmlfile/links.go|https://example.com/path/page.html?a=1&amp;b=2#part": "a link written into a page, on a domain kept for examples",
	"internal/format/htmlfile/links.go|http://example.org/":                                 "a link written into a page, on a domain kept for examples",
	"internal/format/htmlfile/links.go|https://example.com/caf%C3%A9?q=two%20words":         "a link written into a page, on a domain kept for examples",
	"internal/format/htmlfile/links.go|https://xn--bcher-kva.example/":                      "a link written into a page, on a top level domain kept for examples",
	"internal/format/htmlfile/links.go|https://example.com:8443/port":                       "a link written into a page, on a domain kept for examples",
	"internal/format/htmlfile/links.go|ftp://example.com/file.txt":                          "a link written into a page, on a domain kept for examples",
	"internal/format/htmlfile/links.go|https://example.com/files/report.pdf":                "a link written into a page, on a domain kept for examples",
	"internal/format/htmlfile/links.go|https://example.org/new":                             "a link written into a page, on a domain kept for examples",
	"internal/format/htmlfile/links.go|https://example.net/sponsored":                       "a link written into a page, on a domain kept for examples",
	// The two links a newsletter's frame carries, written INTO the message on
	// a domain RFC 2606 keeps for examples - the button and the address to
	// unsubscribe at - and never followed by this program
	// (docs/EML-3-2026-10-15.md).
	"internal/format/eml/newsletter.go|https://example.com/newsletter":   "a link written into a message, on a domain kept for examples",
	"internal/format/eml/newsletter.go|https://example.com/unsubscribe/": "a link written into a message, on a domain kept for examples",
	// The link of the catalogue of every part of an RTF document, on a domain
	// RFC 2606 keeps for examples. A field is never followed by opening the
	// document, and this program never follows it (docs/RTF-2026-10-15.md).
	"internal/format/rtf/catalogue.go|https://example.com/tfg/link": "a link written into a document, on a domain kept for examples",
	// The link out of a PDF document links: external asks for, written INTO
	// the document on a domain RFC 2606 keeps for examples - a reader follows
	// it when a person clicks, this program never does - and the same address
	// in the sentence under the setting (docs/PDF-PR1-2026-12-14.md).
	"internal/format/pdf/links.go|https://example.com/":      "a link written into a document, on a domain kept for examples",
	"internal/format/pdf/properties.go|https://example.com/": "the address the sentence under the links setting names, on a domain kept for examples",
	// The page of a person in a contact file and the value an .env variable is
	// put together from, both written INTO the file on a domain RFC 2606 keeps
	// for examples and never followed by this program
	// (docs/TEXT-FORMATS-2026-12-23.md).
	"internal/format/vcf/card.go|https://example.com/people/":      "a link written into a contact, on a domain kept for examples",
	"internal/format/envfile/pitfalls.go|https://${PITFALL_HOST}/": "a value written into a file, whose host is a variable of that file set to example.com",
	// The kinds of link the list of an RTF document goes through, every one on
	// a domain RFC 2606 keeps for examples (docs/RTF-2-2026-10-15.md 2.5).
	"internal/format/rtf/links.go|https://example.com/path/page.html?a=1&b=2#part": "a link written into a document, on a domain kept for examples",
	"internal/format/rtf/links.go|https://example.com/path/page.html":              "a link written into a document, on a domain kept for examples",
	"internal/format/rtf/links.go|http://example.org/":                             "a link written into a document, on a domain kept for examples",
	"internal/format/rtf/links.go|https://example.com/caf%C3%A9?q=two%20words":     "a link written into a document, on a domain kept for examples",
	"internal/format/rtf/links.go|https://xn--bcher-kva.example/":                  "a link written into a document, on a top level domain kept for examples",
	"internal/format/rtf/links.go|https://example.com:8443/port":                   "a link written into a document, on a domain kept for examples",
	"internal/format/rtf/links.go|ftp://example.com/file.txt":                      "a link written into a document, on a domain kept for examples",
	"internal/format/rtf/links.go|https://example.org/new":                         "a link written into a document, on a domain kept for examples",
	"internal/format/rtf/links.go|https://example.net/tip":                         "a link written into a document, on a domain kept for examples",
	// What tfg tool api-requests writes into a request kit and says about it:
	// the address the person types, checked for its scheme and written into a
	// file the person runs with curl, Postman, k6 or JMeter, an example of one
	// in the sentences, and the schema identifier a Postman collection names.
	// This program opens none of them (docs/API-TESTING-2026-12-16.md).
	"internal/tool/apitest/address.go|http://":                       "the scheme an address the person types is checked for",
	"internal/tool/apitest/address.go|https://":                      "the scheme an address the person types is checked for",
	"internal/tool/apitest/refusals.go|http://":                      "the scheme a refusal of an address names",
	"internal/tool/apitest/refusals.go|https://":                     "the scheme a refusal of an address names",
	"internal/tool/apitest/refusals.go|http://127.0.0.1:8080/upload": "the example of an address a refusal gives, on this machine",
	"internal/tool/apitest/requests.go|http://":                      "the scheme the sentence under the address setting names",
	"internal/tool/apitest/requests.go|https://":                     "the scheme the sentence under the address setting names",
	"internal/tool/apitest/requests.go|http://127.0.0.1:8080/upload": "the example of an address the sentence under the setting gives, on this machine",
	"internal/tool/apitest/postman.go|https://schema.getpostman.com/json/collection/v2.1.0/collection.json": "the schema identifier " +
		"of a Postman collection, written into the collection as Postman asks and never opened",
	"internal/legal/companions.go|https://github.com/pal1000/mesa-dist-win/releases/download/26.3.1/mesa3d-26.3.1-release-msvc.7z": "where the software " +
		"renderer's bytes were downloaded FROM, by the release workflow and never by the program: written into the bill of " +
		"materials as the package's download location, and compared with the workflow's pin by a guard",
}

// allowedLibraries are the libraries shipped code may load by name.
//
// Both are local to the machine and neither can carry anything off it. The
// entry that matters is the one that is NOT here: wininet, winhttp and ws2_32
// are loaded the same way and would reach a network without one line of Go
// networking.
var allowedLibraries = map[string]string{
	"kernel32.dll": "free disk space, and GetProcAddress for the call below",
	"uxtheme.dll":  "the dark window menu, called by ordinal - see darkmenus_windows.go",
	"dwmapi.dll":   "the dark title bar, one window attribute set and read back - see titlebar_windows.go",
	"user32.dll":   "the system dialog shown when the toolkit could not open a window - see dialog_windows.go - and how far a notch of the mouse wheel scrolls, see wheel_windows.go",
	"ole32.dll":    "COM, to make the file chooser of File Explorer and free what it hands back - see chooser/dialog_windows.go",
	"shell32.dll":  "the folder a file chooser opens in, turned from a path into a shell item - see chooser/dialog_windows.go",
}

// socketCalls are the low level calls that open or use a socket. syscall itself
// cannot be banned - it carries disk space, signals and the dark menu - so the
// ban is on the calls rather than on the package.
var socketCalls = map[string]bool{
	"Socket": true, "Connect": true, "Bind": true, "Listen": true,
	"Accept": true, "Accept4": true, "Sendto": true, "Recvfrom": true,
	"SendmsgN": true, "Recvmsg": true, "Send": true, "Recv": true,
	"WSASocket": true, "WSAStartup": true, "WSAConnect": true,
	"WSASendTo": true, "WSARecvFrom": true, "WSASend": true, "WSARecv": true,
	"GetAddrInfoW": true, "DnsQuery": true,
}

// lowLevelPackages are the ones whose calls socketCalls is read against. The
// local name a file gives them is resolved from its own imports, so an alias
// changes nothing - an import statement names its module whatever it calls it.
var lowLevelPackages = map[string]bool{
	"syscall":                   true,
	"golang.org/x/sys/windows":  true,
	"golang.org/x/sys/unix":     true,
	"golang.org/x/sys/execabs":  true,
	"os/exec":                   true,
	"golang.org/x/net/internal": true,
	// os carries one spawn, os.StartProcess, and until 2026-09-17 it was not
	// here: a program started through it walked past this guard without a
	// word. Found while adding the first spawn this tree has, by asking what
	// else the tree could have used instead. Nothing else os offers is on
	// either list of calls, so this costs no false finding.
	"os": true,
}

// spawnCalls start another program. curl needs no networking package, so a
// guard on imports alone leaves this open.
var spawnCalls = map[string]bool{
	"Command": true, "CommandContext": true, "StartProcess": true,
	"Run": true, "Start": true, "Output": true, "CombinedOutput": true,
}

// --------------------------------------------------------------------------
// The scan. One function producing typed findings rather than several loops,
// so the canary at the bottom can point it at code it must reject.
// --------------------------------------------------------------------------

// telemetryFinding is one thing worth refusing, named by kind so the canary can
// require the right one rather than any one at all.
type telemetryFinding struct {
	kind   string // "url", "library", "socket", "spawn"
	detail string
	// For a library load or a spawn: the call as the file spells it, and the
	// call its first argument is bound to - the two things a registry entry
	// is matched by. Empty for a URL and for a socket.
	call, from string
}

// telemetryFindings reads one file's source and reports every way out it
// holds that no registry entry forgives.
func telemetryFindings(src, rel string) []telemetryFinding {
	return withoutRegisteredPathLoads(rawTelemetryFindings(src, rel), rel)
}

// rawTelemetryFindings is every way out a file holds, forgiven or not. The
// staleness half reads this one, because an allowance is stale exactly when
// the raw findings no longer hold what it forgives.
func rawTelemetryFindings(src, rel string) []telemetryFinding {
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(fset, rel, src, parser.ParseComments)
	if err != nil {
		return []telemetryFinding{{kind: "unparsed", detail: err.Error()}}
	}

	local := lowLevelLocalNames(tree)
	var found []telemetryFinding
	// Declaration by declaration rather than the file at once, so that a
	// call knows the function it sits in - which is where its argument was
	// bound, and what boundTo reads.
	for _, decl := range tree.Decls {
		fn, _ := decl.(*ast.FuncDecl)
		ast.Inspect(decl, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.BasicLit:
				found = append(found, urlFinding(node, rel)...)
			case *ast.CallExpr:
				found = append(found, callFindings(node, local, fn)...)
			}
			return true
		})
	}
	return found
}

// librariesLoadedByPath are the files allowed to name a library with something
// other than a literal, which call may do it there, where the path has to
// come from, and why. Read by two guards: this one, about a way out, and
// hardening_test.go, about the search order - one declaration for the two,
// because they ask about the same two calls.
//
// A computed name is normally the worst answer this guard can get - it cannot
// read what is being loaded, so it cannot vouch for it. There is one case where
// it is the SAFER answer and this is it: uxtheme.dll is not a KnownDLL, so
// naming it plainly goes through the standard search order and the directory the
// program was started from comes first in that order. Building an absolute path
// under the system directory is what closes that, and an absolute path is by
// definition not a literal.
//
// Measured on 2026-09-06: the KnownDLLs registry key holds thirty seven entries,
// kernel32.dll is one of them and uxtheme.dll is not.
//
// The file is named rather than the shape, because the shape is exactly what
// this guard cannot tell apart - and the function the path comes from is
// named beside it, because THAT is what makes the path safe: what
// SoftwareFiles answers is held by softwarerenderer_test.go to be under the
// executable's directory, and what systemLibraryPath answers is under the
// system directory by its own source.
var librariesLoadedByPath = map[string]approvedOperation{
	"internal/gui/darkmenus_windows.go": {call: "syscall.LoadDLL", from: "systemLibraryPath",
		why: "the dark window menu, loaded from an absolute path under the system directory " +
			"because uxtheme.dll is not a KnownDLL - see systemLibraryPath there"},
	"internal/gui/titlebar_windows.go": {call: "syscall.LoadDLL", from: "systemLibraryPath",
		why: "the dark title bar, loaded from an absolute path under the system directory " +
			"because dwmapi.dll is not a KnownDLL either - the same answer as darkmenus_windows.go (O360)"},
	// The second case, and the reason it is the safer answer is different:
	// the path is under the executable's own directory rather than the
	// system's, which is the trust the executable already carries, and a
	// name would be looked for beside the program FIRST - so the load says
	// which file it means instead of letting the loader pick one. Two files
	// of Mesa, loaded in the order software.go names.
	"internal/gui/software_windows.go": {call: "syscall.LoadDLL", from: "SoftwareFiles",
		why: "the software renderer shipped beside the window, loaded from absolute paths under " +
			"the executable's own directory - see LoadSoftwareRenderer there and docs/GUI-SOFTWARE-RENDERER-2026-09-17.md"},
}

// spawnsAllowed are the files allowed to start a process, which call, what
// the program has to be answered by, and why.
//
// One, since 2026-09-17, and the reason it is allowed is the whole of what
// it starts: THIS program, by the path os.Executable answers and no other,
// with the arguments it was given plus one flag. That is how the window
// gets a second process that can load the software renderer before the
// toolkit asks the driver for anything - see startAgain. Nothing on the
// search path and nothing beside the program can be what runs, so the way
// out this guard exists to close - curl is one line away - stays closed.
//
// The command line binary never links this file's package, and
// TestTheCommandLineBinaryCannotStartAProcess holds that separately, asked
// of the compiler.
var spawnsAllowed = map[string]approvedOperation{
	"internal/gui/again.go": {call: "exec.Command", from: "os.Executable",
		why: "starts this program again, by the path os.Executable answers - for the software renderer, and for Restart now on the Preferences screen - see ourselves there"},
}

// withoutRegisteredPathLoads drops the findings a registered file is allowed
// to raise - ONE load by a computed path, ONE spawn, each the operation its
// entry names - and leaves every other finding from that file alone,
// including a second of the same kind and one of the same kind that is not
// the entry's. An entry forgives the operation it was written for and not
// whatever is added beside it later - an outside review of #109 pointed out
// that the first version forgave every such finding in a registered file,
// and then that the second forgave any operation of the kind.
func withoutRegisteredPathLoads(found []telemetryFinding, rel string) []telemetryFinding {
	load, loads := librariesLoadedByPath[rel]
	spawn, spawns := spawnsAllowed[rel]
	if !loads && !spawns {
		return found
	}
	kept := make([]telemetryFinding, 0, len(found))
	for _, f := range found {
		if loads && f.kind == "library" && load.forgives(f) {
			loads = false
			continue
		}
		if spawns && f.kind == "spawn" && spawn.forgives(f) {
			spawns = false
			continue
		}
		kept = append(kept, f)
	}
	return kept
}

// lowLevelLocalNames maps the name a file uses for a low level package back to
// the package itself. This is the half that makes the scan alias proof.
func lowLevelLocalNames(tree *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, imp := range tree.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || !lowLevelPackages[path] {
			continue
		}
		if imp.Name != nil {
			names[imp.Name.Name] = true
			continue
		}
		names[path[strings.LastIndex(path, "/")+1:]] = true
	}
	return names
}

// urlSchemes are the ones worth finding. Each is a way of naming somewhere
// else, which is the whole of what this looks for.
var urlSchemes = []string{"https://", "http://", "ftp://", "ws://", "wss://"}

// urlsIn pulls every address out of one string, wherever in it they sit.
//
// It reads ANYWHERE in the literal, and the first version of this file did
// not - it asked whether the literal STARTED with a scheme. That was written,
// reviewed, canaried with thirteen cases and shipped past all of them, because
// every case in the canary made the URL the whole string. What found it was the
// staleness half: three registered namespaces reported as gone, when they were
// sitting in plain sight inside `<svg xmlns="http://www.w3.org/2000/svg" ...>`.
//
// So the hole was real and the shape of it is worth keeping: an endpoint
// written as "POST https://telemetry.example/v1" walked straight through a
// guard whose whole job was that string. The canary now carries the embedded
// shapes too.
func urlsIn(text string) []string {
	var found []string
	for i := 0; i < len(text); i++ {
		rest := text[i:]
		for _, scheme := range urlSchemes {
			if !strings.HasPrefix(rest, scheme) {
				continue
			}
			end := strings.IndexAny(rest, "\"'`<>, \t\n\\")
			if end < 0 {
				end = len(rest)
			}
			found = append(found, rest[:end])
			i += end - 1
			break
		}
	}
	return found
}

// urlFinding reports an address in a string literal that is not registered for
// this file.
func urlFinding(lit *ast.BasicLit, rel string) []telemetryFinding {
	if lit.Kind != token.STRING {
		return nil
	}
	text, err := strconv.Unquote(lit.Value)
	if err != nil {
		return nil
	}
	var found []telemetryFinding
	for _, url := range urlsIn(text) {
		if _, ok := allowedURLs[rel+"|"+url]; ok {
			continue
		}
		found = append(found, telemetryFinding{kind: "url", detail: rel + " holds " + url})
	}
	return found
}

// callFindings reports a call that loads a library, opens a socket or starts a
// program. fn is the function the call sits in, or nil outside one.
func callFindings(call *ast.CallExpr, local map[string]bool, fn *ast.FuncDecl) []telemetryFinding {
	if libraryLoadCalls[libraryCallName(call)] {
		return libraryFinding(call, fn)
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	name := sel.Sel.Name

	// A call on a name the file resolved to a low level package. The receiver
	// has to be that name, so an ordinary method called Send on our own type is
	// not mistaken for a socket.
	ident, ok := sel.X.(*ast.Ident)
	if !ok || !local[ident.Name] {
		return nil
	}
	if socketCalls[name] {
		return []telemetryFinding{{kind: "socket", detail: ident.Name + "." + name}}
	}
	if spawnCalls[name] {
		spelled := ident.Name + "." + name
		from := firstArgumentSource(call, fn)
		return []telemetryFinding{{kind: "spawn", detail: spelled + " of " + describeSource(from), call: spelled, from: from}}
	}
	return nil
}

// computedLibraryName is what this guard says about a load whose argument it
// cannot read. Spelled once, because the check that raises it and the message
// the staleness half prints have to mean the same string.
const computedLibraryName = "a library named by something other than a literal"

// libraryLoadCalls are the calls that name a library, whoever owns them.
//
// The four from syscall are the obvious half. systemLibraryPath is ours and it
// is here for a reason worth writing down: on 2026-09-06 the window stopped
// asking for uxtheme.dll by bare name - which goes through the standard search
// order - and started building an absolute path under the system directory
// instead. That moved the library's NAME out of the syscall call and into a
// helper of our own, where every check in this file would have walked straight
// past it. A guard that gets safer code and stops looking is worse than the
// code it was guarding.
//
// One set rather than the two lists that used to say this, which were four
// names written twice.
var libraryLoadCalls = map[string]bool{
	"NewLazyDLL": true, "NewLazySystemDLL": true, "LoadDLL": true, "LoadLibrary": true,
	"systemLibraryPath": true,
}

// libraryCallName is the name of the function a call names, whether it is
// written as a package selector or as a plain function of ours.
//
// Not the calledName in interfacethread_test.go, which answers the empty string
// for a marshalling selector - that is right for the question it asks and would
// silently drop calls from this one.
func libraryCallName(call *ast.CallExpr) string {
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fn.Sel.Name
	case *ast.Ident:
		return fn.Name
	}
	return ""
}

// libraryFinding reads the library a load call names, and reports it when the
// name is computed rather than written down - a library nobody can read here is
// a library this guard cannot vouch for. A computed one carries the call and
// what answered its argument, which is what an entry is matched by.
func libraryFinding(call *ast.CallExpr, fn *ast.FuncDecl) []telemetryFinding {
	if len(call.Args) == 0 {
		return nil
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		spelled, from := spelledCall(call), boundTo(fn, call.Args[0])
		return []telemetryFinding{{kind: "library", detail: computedLibraryName + " - " + spelled + " of " + describeSource(from), call: spelled, from: from}}
	}
	name, err := strconv.Unquote(lit.Value)
	if err != nil {
		return nil
	}
	if _, ok := allowedLibraries[strings.ToLower(name)]; ok {
		return nil
	}
	return []telemetryFinding{{kind: "library", detail: name}}
}

// --------------------------------------------------------------------------
// The guards
// --------------------------------------------------------------------------

// Nothing in a shipped binary holds an address, loads an unnamed library, opens
// a socket or starts a program, unless it is registered above with its reason.
func TestNothingShippedHoldsAnUndeclaredWayOut(t *testing.T) {
	scanned := 0
	for _, p := range shippedSource(t) {
		for _, file := range p.files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("reading %s: %v", file, err)
			}
			scanned++
			rel := p.rel + "/" + filepath.Base(file)
			for _, f := range telemetryFindings(string(raw), rel) {
				t.Errorf("%s: %s (%s).\n"+
					"Reason: untouchable rule 8 says this tool opens no outgoing connection, and this is a way\n"+
					"out that no import of net would show. If it is wanted, add it to the registry in\n"+
					"notelemetry_test.go with the reason - if it is not, this is the guard doing its job.",
					rel, f.detail, f.kind)
			}
		}
	}
	if scanned < 60 {
		t.Fatalf("only %d shipped file(s) were read, which is too few to be the real tree", scanned)
	}
	t.Logf("%d shipped file(s) read, across every build tag rather than this system's", scanned)
}

// Every entry in the two registries names code that is still there.
//
// This is the direction an allowlist rots in. A permission nobody removed reads
// as a decision somebody made, and the next person adding a line beside it has
// a longer list to argue from.
func TestEveryTelemetryExceptionStillNamesLiveCode(t *testing.T) {
	urls, libraries := map[string]bool{}, map[string]bool{}
	// The operations found, keyed the way the entries are matched: file,
	// kind, call and what answered the argument. An entry whose file still
	// holds an operation of the kind but not THIS one is stale all the same
	// - that is a different decision wearing the old one's permission.
	operations := map[string]bool{}
	for _, p := range shippedSource(t) {
		for _, file := range p.files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("reading %s: %v", file, err)
			}
			rel := p.rel + "/" + filepath.Base(file)
			collectUses(string(raw), rel, urls, libraries)
			for _, f := range rawTelemetryFindings(string(raw), rel) {
				if f.kind == "library" || f.kind == "spawn" {
					operations[rel+"|"+f.kind+"|"+f.call+"|"+f.from] = true
				}
			}
		}
	}

	// The two registries keyed by file. Read from the raw findings, because
	// the forgiven ones are exactly what the scan no longer shows.
	for rel, op := range librariesLoadedByPath {
		if !operations[rel+"|library|"+op.call+"|"+op.from] {
			t.Errorf("%s is allowed one %s of what %s answers, and holds no such load.\n"+
				"Reason: a stale permission forgives whatever lands in that file next. Delete the line, "+
				"or if the load moved to another call or another source, that is a new decision - write it.", rel, op.call, op.from)
		}
	}
	for rel, op := range spawnsAllowed {
		if !operations[rel+"|spawn|"+op.call+"|"+op.from] {
			t.Errorf("%s is allowed one %s of what %s answers, and holds no such spawn.\n"+
				"Reason: the same - and this one forgives the exact call that walks past every other guard here. Delete the line, "+
				"or if the spawn moved to another call or another program, that is a new decision - write it.", rel, op.call, op.from)
		}
	}

	for key := range allowedURLs {
		if !urls[key] {
			t.Errorf("the registry allows %q and no shipped file holds it any more.\n"+
				"Reason: an exception that outlives its code is permission nobody granted. Delete the line.", key)
		}
	}
	for name := range allowedLibraries {
		if !libraries[name] {
			t.Errorf("the registry allows loading %q and no shipped file loads it any more.\n"+
				"Reason: the same - a stale permission is the half of an allowlist nobody rereads.", name)
		}
	}
}

// collectUses records which registered entries a file actually uses. It reads
// the same shapes the scan does, so the two halves cannot disagree about what
// counts as a use.
func collectUses(src, rel string, urls, libraries map[string]bool) {
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(fset, rel, src, parser.ParseComments)
	if err != nil {
		return
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.BasicLit:
			if node.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(node.Value)
			if err != nil {
				return true
			}
			// The same extraction the scan uses, called rather than repeated,
			// so the two halves cannot disagree about what an address is.
			for _, url := range urlsIn(text) {
				urls[rel+"|"+url] = true
			}
		case *ast.CallExpr:
			if name, ok := loadedLibrary(node); ok {
				libraries[strings.ToLower(name)] = true
			}
		}
		return true
	})
}

// loadedLibrary reads the literal name out of a library load call.
func loadedLibrary(call *ast.CallExpr) (string, bool) {
	if len(call.Args) == 0 || !libraryLoadCalls[libraryCallName(call)] {
		return "", false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	name, err := strconv.Unquote(lit.Value)
	return name, err == nil
}

// The command line binary carries no way to start another program.
//
// Asked of the compiler, like the network question beside it in
// clinetwork_test.go, and for the same reason: what ends up in a binary is
// decided by build constraints, and a test reading import lines sees its own
// build instead.
//
// MEASURED 2026-09-04: cmd/tfg links os/exec zero times and cmd/tfg-gui links
// it once, through the toolkit that opens the support page on a click. So this
// holds the command line at what it already is, and does not pretend the window
// is the same sentence - that difference is real and untouchable rule 8 names
// it, because handing an address to the system browser is not the program
// connecting to anything.
func TestTheCommandLineBinaryCannotStartAProcess(t *testing.T) {
	var found []string
	for _, p := range linkedWithCGO(t, "../../cmd/tfg") {
		if p == "os/exec" || p == "golang.org/x/sys/execabs" {
			found = append(found, p)
		}
	}
	if len(found) > 0 {
		t.Errorf("the command line binary links %s.\n"+
			"Reason: a program this tool starts needs no networking package of its own, so shelling out\n"+
			"is the way around every other guard here - curl is one line and one dependency away.\n"+
			"What to do: whatever needs to spawn something has to stop, or this promise has to change\n"+
			"and untouchable rule 8 has to change with it.",
			strings.Join(found, ", "))
	}
}

// --------------------------------------------------------------------------
// The canary. A guard that has only ever seen clean code has been shown to run,
// not to look.
//
// Every alias shape is here separately rather than as one representative case,
// because that is where the sister project measured its own scan reading one
// spelling out of three. In Go an import statement always carries the real path,
// so the resolving is easier - but "easier" is not "done", and the cases below
// are what says so.
// --------------------------------------------------------------------------

var badTelemetryCode = []struct {
	label string
	src   string
	kind  string
}{
	{"an endpoint written into the code",
		"package p\n\nconst Endpoint = \"https://telemetry.example/v1\"\n", "url"},
	{"the same one as a websocket",
		"package p\n\nconst Endpoint = \"wss://telemetry.example/v1\"\n", "url"},
	// The three below are the shape that walked through the first version of
	// this file. They are here one by one rather than as one case, because the
	// reason the first version missed them was that every case in its canary
	// put the address on its own.
	{"an endpoint sitting INSIDE a longer string",
		"package p\n\nconst Line = \"POST https://telemetry.example/v1 HTTP/1.1\"\n", "url"},
	{"an endpoint inside a raw string, the way a namespace is written",
		"package p\n\nvar body = `<ping to=\"https://telemetry.example/v1\"/>`\n", "url"},
	{"an endpoint in a format string, which is how one would be built",
		"package p\n\nconst Format = \"https://telemetry.example/v1?id=%s\"\n", "url"},
	{"a network library loaded by name",
		"package p\n\nimport \"syscall\"\n\nvar d = syscall.NewLazyDLL(\"wininet.dll\")\n", "library"},
	{"the same one under an import alias",
		"package p\n\nimport sc \"syscall\"\n\nvar d = sc.NewLazyDLL(\"winhttp.dll\")\n", "library"},
	{"a library whose name is computed, so nobody here can read it",
		"package p\n\nimport \"syscall\"\n\nfunc f(n string) { _ = syscall.NewLazyDLL(n) }\n", "library"},
	{"a socket opened straight from syscall",
		"package p\n\nimport \"syscall\"\n\nfunc f() { _, _ = syscall.Socket(2, 1, 0) }\n", "socket"},
	{"the same call under an alias",
		"package p\n\nimport sys \"syscall\"\n\nfunc f() { _, _ = sys.Socket(2, 1, 0) }\n", "socket"},
	{"a connect through x/sys/windows",
		"package p\n\nimport \"golang.org/x/sys/windows\"\n\nfunc f() { _ = windows.Connect(0, nil, 0) }\n", "socket"},
	{"the same through an aliased x/sys/windows",
		"package p\n\nimport w \"golang.org/x/sys/windows\"\n\nfunc f() { _ = w.WSAConnect(0) }\n", "socket"},
	{"a name resolved before anything is sent",
		"package p\n\nimport \"syscall\"\n\nfunc f() { _ = syscall.GetAddrInfoW(nil, nil, nil, nil) }\n", "socket"},
	{"shelling out to curl",
		"package p\n\nimport \"os/exec\"\n\nfunc f() { _ = exec.Command(\"curl\", \"https://x.example\") }\n", "spawn"},
	{"shelling out under an alias",
		"package p\n\nimport sh \"os/exec\"\n\nfunc f() { _ = sh.Command(\"curl\") }\n", "spawn"},
	{"starting a process the plainest way",
		"package p\n\nimport \"syscall\"\n\nfunc f() { _, _ = syscall.StartProcess(\"curl\", nil, nil) }\n", "spawn"},
	// The spawn os offers, which walked past this guard until 2026-09-17.
	{"a process started through os",
		"package p\n\nimport \"os\"\n\nfunc f() { _, _ = os.StartProcess(\"curl\", nil, nil) }\n", "spawn"},
}

func TestTheTelemetryScannerRejectsCodeItMustReject(t *testing.T) {
	var missed []string
	for _, c := range badTelemetryCode {
		kinds := map[string]bool{}
		for _, f := range telemetryFindings(c.src, "internal/format/txt/made-up.go") {
			kinds[f.kind] = true
		}
		if !kinds[c.kind] {
			missed = append(missed, c.label+" - wanted "+c.kind+", saw "+strings.Join(sortedKeys(kinds), ","))
		}
	}
	if len(missed) > 0 {
		t.Errorf("the scanner missed %d shape(s) it exists to catch:\n  %s\n"+
			"Reason: a guard that has only ever read clean code has been shown to run, not to look.",
			len(missed), strings.Join(missed, "\n  "))
	}
}

// kindsIn counts findings by kind.
func kindsIn(found []telemetryFinding) map[string]int {
	kinds := map[string]int{}
	for _, f := range found {
		kinds[f.kind]++
	}
	return kinds
}

// And it does not reach that by flagging everything, or the case above proves
// nothing at all.
func TestTheTelemetryScannerLeavesOrdinaryCodeAlone(t *testing.T) {
	// It carries ordinary strings on purpose. A scanner reading every literal
	// as an address would satisfy the canary above and refuse the whole tree,
	// and with nothing but comments here that mistake would go unnoticed.
	clean := "package p\n\n" +
		"import (\n\t\"os\"\n\t\"syscall\"\n)\n\n" +
		"// Read a file. Not https://example.invalid - that is prose, in a comment.\n" +
		"const Name = \"report.txt\"\n\n" +
		"func Read(path string) ([]byte, error) {\n" +
		"\tvar st syscall.Stat_t\n" +
		"\t_ = st\n" +
		"\tif path == \"\" {\n\t\tpath = Name\n\t}\n" +
		"\treturn os.ReadFile(path)\n" +
		"}\n"
	if found := telemetryFindings(clean, "internal/format/txt/made-up.go"); len(found) > 0 {
		t.Errorf("ordinary code produced %d finding(s): %v.\n"+
			"Reason: a scanner that refuses everything satisfies the canary and guards nothing.",
			len(found), found)
	}
}

// And a registered address in the file it is registered for stays allowed, so
// the registry is doing work rather than being carried.
func TestARegisteredAddressInItsOwnFileIsAllowed(t *testing.T) {
	src := "package text\n\nconst SupportURL = \"https://donislawdev.com/support/\"\n"
	if found := telemetryFindings(src, "internal/gui/text/screens.go"); len(found) > 0 {
		t.Errorf("the support page was refused in the file that is registered for it: %v", found)
	}
	if found := telemetryFindings(src, "internal/cli/cli.go"); len(found) == 0 {
		t.Error("the same address was allowed in a file it is NOT registered for.\n" +
			"Reason: the registry is per file on purpose. An address permitted everywhere once it is\n" +
			"permitted anywhere would let the next one in beside it.")
	}
}

// sortedKeys names the keys of a set in one order, for a message that reads
// the same twice. Until 2026-09-17 it did not sort at all, and every message
// built with it listed the same set in a different order on every run.
func sortedKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return []string{"nothing"}
	}
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
