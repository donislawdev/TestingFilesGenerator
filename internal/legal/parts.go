package legal

// A Part is code of somebody else that was copied into a module and kept the
// licence it came with.
//
// The fourth class of the registry, since 2026-12-28. A list of modules cannot
// name these: the library the window is drawn with holds a graphics engine, a
// text shaper and more, each copied in with a licence file beside it, and go
// list reports one module under one licence. So the folders are named here, and
// a guard walks from every package a binary links up to the module and asks that
// each licence file on the way is named by a part or by an embedded file.
type Part struct {
	// Name is what a person calls it.
	Name string

	// Module is the module it was copied into, and Dirs are its folders there,
	// each ending in a slash.
	Module string
	Dirs   []string

	// Terms are the files of the module that state its licence, spelled from the
	// root of the module. Empty where the module carries none, and then Note says
	// where the licence was read.
	Terms []string

	// SPDX, Copyright and Note carry the same meaning as on Module.
	SPDX      string
	Copyright string
	Note      string
}

// Parts returns the reviewed list of copied code.
func Parts() []Part { return parts }

// What several rows of the tables here and in assets.go say.
const (
	wails       = "github.com/wailsapp/wails/v3"
	wailsHolder = "(c) 2018-Present Lea Anthony"

	// engineNotice names what came with the graphics engine of the library, and
	// controls is where its controls are.
	engineNotice = "internal/fluidui/gpu/NOTICE.md"
	controls     = "pkg/fluidui/"

	apache = "Apache-2.0"
	bsd    = "BSD-3-Clause"

	// harfbuzzHolders is every line of its licence file, in the order they stand there.
	harfbuzzHolders = "(c) 2021 B. KUGLER, (c) 2010-2020 Google, Inc., (c) 2018-2020 Ebrahim Byagowi, " +
		"(c) 2019, 2020 Facebook, Inc., (c) 2012 Mozilla Foundation, (c) 2011 Codethink Limited, " +
		"(c) 2008, 2010 Nokia Corporation and/or its subsidiary(-ies), (c) 2009 Keith Stribley, " +
		"(c) 2009 Martin Hosken and SIL International, (c) 2007 Chris Wilson, (c) 2006 Behdad Esfahbod, " +
		"(c) 2005 David Turner, (c) 2004, 2007-2010 Red Hat, Inc., (c) 1998-2004 David Turner and Werner Lemberg"
)

// parts was read on 2026-12-28 from the files of the pinned module: its own list
// (internal/fluidui/THIRD_PARTY.md), every licence file on the way to a package
// the window links, and the copyright lines in the sources.
var parts = []Part{
	{Name: "Ebitengine", Module: wails, Dirs: []string{"internal/fluidui/gpu/"},
		Terms: []string{"internal/fluidui/gpu/LICENSE", engineNotice},
		SPDX:  apache, Copyright: "2013 The Ebitengine Authors",
		Note: "Draws on the graphics card. Changed by the Wails project, which says so beside it. The next five came with it."},
	{Name: "GLFW", Module: wails, Dirs: []string{"internal/fluidui/gpu/internal/glfw/"},
		Terms: []string{engineNotice},
		SPDX:  "Zlib", Copyright: "(c) 2002-2006 Marcus Geelnard, (c) 2006-2019 Camilla Loewy",
		Note: "Written again in Go from the C library, so it is an altered version and not the original. The second name is spelled with an o umlaut in the source."},
	{Name: "go-gl/glfw", Module: wails, Dirs: []string{"internal/fluidui/gpu/internal/glfw/"},
		Terms: []string{engineNotice},
		SPDX:  bsd, Copyright: "(c) 2012 The glfw3-go Authors. All rights reserved."},
	{Name: "go-gl/gl", Module: wails, Dirs: []string{"internal/fluidui/gpu/internal/graphicsdriver/opengl/gl/"},
		Terms: []string{engineNotice},
		SPDX:  "MIT", Copyright: "(c) 2014 Eric Woroshow"},
	{Name: "oksvg", Module: wails, Dirs: []string{"internal/fluidui/gpu/text/internal/oksvg/"},
		Terms: []string{engineNotice},
		SPDX:  bsd, Copyright: "(c) 2018, Steven R Wiley"},
	{Name: "Go sources in Ebitengine", Module: wails, Dirs: []string{"internal/fluidui/gpu/"},
		Terms: []string{engineNotice},
		SPDX:  bsd, Copyright: "(c) 2009 The Go Authors. All rights reserved."},
	{Name: "go-text/typesetting", Module: wails, Dirs: []string{"internal/fluidui/typesetting/"},
		Terms: []string{"internal/fluidui/typesetting/LICENSE"},
		SPDX:  "Unlicense OR BSD-3-Clause", Copyright: "2021 The go-text authors",
		Note: "Lays out text. Either licence may be chosen, and the notices carry the second."},
	{Name: "HarfBuzz", Module: wails, Dirs: []string{"internal/fluidui/typesetting/harfbuzz/"},
		Terms: []string{"internal/fluidui/typesetting/harfbuzz/LICENSE"},
		SPDX:  "MIT", Copyright: harfbuzzHolders,
		Note: "Written again in Go from the C++ library."},
	{Name: "JBIG2 decoder", Module: wails, Dirs: []string{"internal/fluidui/pdf/jbig2/"},
		Terms: []string{"internal/fluidui/pdf/jbig2/LICENSE", "internal/fluidui/pdf/jbig2/NOTICE"},
		SPDX:  apache, Copyright: "",
		Note: "Derived in part from gobig2, as the notice beside it says. Neither that notice nor the sources carry a copyright line."},
	{Name: "JPEG 2000 decoder", Module: wails, Dirs: []string{"internal/fluidui/pdf/jpx/"},
		Terms: []string{"internal/fluidui/pdf/jpx/LICENSE", "internal/fluidui/pdf/jpx/NOTICE"},
		SPDX:  apache, Copyright: "2025 go-jpeg2000 Authors"},
	{Name: "Skia", Module: wails, Dirs: []string{"internal/fluidui/gpudraw/"},
		Terms: []string{"internal/fluidui/gpudraw/SKIA-LICENSE"},
		SPDX:  bsd, Copyright: "(c) 2011 Google Inc. All rights reserved."},
	{Name: "go-webview2", Module: wails, Dirs: []string{"internal/webview2/"},
		Terms: []string{"internal/webview2/webviewloader/LICENSE"},
		SPDX:  "ISC", Copyright: "(c) 2020 John Chadwick, (c) 2022 Wails Project Developers",
		Note: "Shows a web page inside a window. This program shows none, and the code is linked all the same because the library's window can."},
	{Name: "w32 and winc", Module: wails, Dirs: []string{"pkg/w32/"},
		SPDX: "BSD-3-Clause AND MIT", Copyright: "(c) 2010-2012 The w32 Authors, (c) 2019 winc Authors",
		Note: "Calls to Windows. The sources name both projects and carry neither licence file, so the two were read on 2026-12-28 in the repositories AllenDang/w32 and tadvi/winc."},
	{Name: "go-common-file-dialog", Module: wails, Dirs: []string{"internal/go-common-file-dialog/"},
		SPDX: "MIT", Copyright: "(c) 2019 Harry Phillips",
		Note: "The file dialogs of Windows. The copy carries no licence file, so it was read on 2026-12-28 in the repository it came from, harryjph/go-common-file-dialog."},
	{Name: "Lucide icons", Module: wails, Dirs: []string{"pkg/fluidui/lucide/"},
		Terms: []string{"pkg/fluidui/lucide/LICENSE"},
		SPDX:  "ISC AND MIT", Copyright: "(c) 2026 Lucide Icons and Contributors, (c) 2013-present Cole Bemis",
		Note: "The library's own icons. This program draws others, listed under embedded files."},
	{Name: "shadcn/ui", Module: wails, Dirs: []string{controls},
		Terms: []string{"internal/fluidui/assets/shadcn-LICENSE.txt"},
		SPDX:  "MIT", Copyright: "(c) 2023 shadcn",
		Note: "Sizes and colours of the controls."},
	{Name: "Embla Carousel", Module: wails, Dirs: []string{controls},
		Terms: []string{"internal/fluidui/assets/embla-LICENSE.txt"},
		SPDX:  "MIT", Copyright: "(c) David Jerleke."},
	{Name: "tweakcn themes", Module: wails, Dirs: []string{controls},
		Terms: []string{"internal/fluidui/assets/tweakcn-LICENSE.txt"},
		SPDX:  apache, Copyright: "",
		Note: "Colours of the library's own themes. The licence file is the unmodified Apache text, with no line of its own."},
	{Name: "Unicode data", Module: wails, Dirs: []string{"internal/fluidui/typesetting/"},
		Terms: []string{"internal/fluidui/assets/Unicode-LICENSE.txt"},
		SPDX:  "Unicode-3.0", Copyright: "(c) 1991-2026 Unicode, Inc.",
		Note: "What kind of character each one is, and where a line may break."},
}

// partItems are the parts of the modules a build links.
func partItems(linked map[string]bool) []Item {
	var items []Item
	for _, p := range parts {
		if linked[p.Module] {
			items = append(items, Item{Name: p.Name, SPDX: p.SPDX, Copyright: p.Copyright})
		}
	}
	return items
}
