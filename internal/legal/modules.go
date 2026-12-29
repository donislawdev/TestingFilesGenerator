// The reviewed list of modules, one entry for each module a binary of this
// project links. Seeded from THIRD-PARTY-NOTICES.md on 2026-08-28 and held to
// it by a guard from that day on, so the two cannot drift apart.
//
// There are no versions here, and that is the point. A version is a fact about
// the build, so it is read from the build - by `go list` when a document is
// generated, and by debug.ReadBuildInfo when a binary is asked about itself. A
// third written copy would be a third thing to keep true.

package legal

// modules is the list. Copyright is the line the module's own licence file
// carries. When it carries none, Note says so rather than leaving a blank that
// reads like an oversight.
var modules = []Module{
	{Path: "github.com/goccy/go-yaml", SPDX: "MIT", Copyright: "(c) 2019 Masaaki Goshima",
		Note: "Reads the recipe file. Linked into the command line binary."},
	{Path: "github.com/gen2brain/gav1d", SPDX: "BSD-2-Clause", Copyright: "(c) 2018-2025 VideoLAN and dav1d authors, (c) 2016 Alliance for Open Media",
		Note: "Codes and reads AV1, which is what an AVIF picture is made of. Pure Go with no module of its own behind it, so it brings nothing else along. It also ships an AOM Patent License 1.0, which travels with the notices. Linked into the command line binary."},
	{Path: "github.com/gen2brain/jxl", SPDX: "BSD-3-Clause", Copyright: "(c) the JPEG XL Project Authors",
		Note: "Codes JPEG XL. Pure Go with no module of its own behind it, so it brings nothing else along. It also ships a patent grant from Google covering this implementation of JPEG XL, which travels with the notices. Linked into the command line binary."},
	{Path: "golang.org/x/text", SPDX: "BSD-3-Clause", Copyright: "Copyright 2009 The Go Authors",
		Note: "Unicode normalisation, used to decide whether two file names are one name spelled two ways. Linked into the command line binary."},
	{Path: "std", SPDX: "BSD-3-Clause", Copyright: "Copyright 2009 The Go Authors",
		Note: "The Go runtime and standard library, linked into every binary here. Not a module, so `go list -deps` never names it - the one entry this list carries that no build can report."},
	{Path: "github.com/wailsapp/wails/v3", SPDX: "MIT", Copyright: "(c) 2018-Present Lea Anthony",
		Note: "Makes the window and, with its part named FluidUI, draws everything in it. Built from our own copy of the version named here, github.com/donislawdev/wails/v3, which go.mod names beside it: three changes and the unused parts left out. It carries code of other projects under their own licences, listed as parts."},
	{Path: "github.com/charmbracelet/x/ansi", SPDX: "MIT", Copyright: "(c) 2023 Charmbracelet, Inc."},
	{Path: "github.com/clipperhouse/displaywidth", SPDX: "MIT", Copyright: "(c) 2025 Matt Sherman"},
	{Path: "github.com/clipperhouse/stringish", SPDX: "MIT", Copyright: "(c) 2025 Matt Sherman"},
	{Path: "github.com/clipperhouse/uax29/v2", SPDX: "MIT", Copyright: "(c) 2020 Matt Sherman"},
	{Path: "github.com/ebitengine/hideconsole", SPDX: "Apache-2.0", Copyright: "",
		Note: "The licence file is the unmodified Apache template with the copyright placeholder left in, so there is no line to quote. Published by the Ebitengine project, and linked on Windows only."},
	{Path: "github.com/ebitengine/purego", SPDX: "Apache-2.0", Copyright: "",
		Note: "The licence file is the unmodified Apache template with the copyright placeholder left in, so there is no line to quote. Published by the Ebitengine project. It calls the libraries of the system without a C compiler."},
	{Path: "github.com/go-ole/go-ole", SPDX: "MIT", Copyright: "(c) 2013-2017 Yasuhiro Matsumoto"},
	{Path: "github.com/lucasb-eyer/go-colorful", SPDX: "MIT", Copyright: "(c) 2013 Lucas Beyer"},
	{Path: "github.com/godbus/dbus/v5", SPDX: "BSD-2-Clause", Copyright: "(c) 2013, Georg Reinke (<guelfey at gmail dot com>), Google"},
	{Path: "github.com/mattn/go-runewidth", SPDX: "MIT", Copyright: "(c) 2016 Yasuhiro Matsumoto"},
	{Path: "github.com/nicksnyder/go-i18n/v2", SPDX: "MIT", Copyright: "(c) 2014 Nick Snyder https://github.com/nicksnyder"},
	{Path: "github.com/srwiley/rasterx", SPDX: "BSD-3-Clause", Copyright: "(c) 2018, Steven R Wiley"},
	{Path: "golang.org/x/image", SPDX: "BSD-3-Clause", Copyright: "2009 The Go Authors.",
		Note: "Linked into the command line binary since 2026-12-16 for one package, font/basicfont: the 7 by 13 bitmap font a scanned PDF page draws its words in. The font is derived from the public domain X11 misc-fixed files, so it brings no licence of its own. The window links more of the module."},
	{Path: "golang.org/x/sync", SPDX: "BSD-3-Clause", Copyright: "2009 The Go Authors."},
	{Path: "golang.org/x/term", SPDX: "BSD-3-Clause", Copyright: "2009 The Go Authors."},
	{Path: "golang.org/x/sys", SPDX: "BSD-3-Clause", Copyright: "2009 The Go Authors.",
		Note: "Linked into the command line binary on Linux and macOS since 2026-09-29, for the one call that gives a finished file its name without replacing anything already there (renameat2 and renamex_np). The Windows build makes the same call through the standard library, because golang.org/x/sys/windows brings in the network package."},
}
