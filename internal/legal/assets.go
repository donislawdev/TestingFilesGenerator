// The files that arrive inside somebody else's module, or that a package of ours
// took from somebody else, and end up in a binary here. Every one of them was
// found by asking the compiler, not by reading source: `go list -deps -f
// '{{.EmbedFiles}}'` answers for a whole package, and the first version of this
// work read one file instead and missed a font.
//
// The command line binary embeds one file made from somebody else's work: the
// outlines a placeholder picture's letters are drawn with.

package legal

// The packages that carry several of them.
const (
	fluidAssets = wails + "/internal/fluidui/assets"
	ourKit      = ourModule + "/internal/gui/kit"
)

// The copyright lines below are read from the font files themselves - the name
// table, records 0 and 13 - and not from memory or from the module. Where the
// font and the module disagree, both are recorded.
//
// They are written with "(c)" where the file writes the sign. Every
// byte this project prints to a terminal is ASCII, and a guard says so.
var assets = []Asset{
	{
		Name:      "Inter",
		Package:   fluidAssets,
		Module:    wails,
		Files:     []string{"Inter.ttf"},
		Terms:     []string{"internal/fluidui/assets/OFL.txt"},
		SPDX:      "OFL-1.1",
		Copyright: "Copyright 2016 The Inter Project Authors",
		Note:      "The text of the window, in one file for every weight. The licence file beside it says 2020 where the font says 2016. No Reserved Font Name is declared.",
	},
	{
		Name:      "Ioskeley Mono",
		Package:   fluidAssets,
		Module:    wails,
		Files:     []string{"IoskeleyMonoTerm-Regular.ttf", "IoskeleyMonoTerm-SemiBold.ttf"},
		Terms:     []string{"internal/fluidui/assets/IoskeleyMono-OFL.txt"},
		SPDX:      "OFL-1.1",
		Copyright: "Copyright 2015-2026, Renzhi Li, and Copyright (c) 2025, Ahmed Hatem",
		Note:      "The text of the window in the theme named Terminal. The first name is in the font, which is made from Iosevka, and the second in the licence file beside it. No Reserved Font Name is declared.",
	},
	{
		Name:      "Manrope",
		Package:   fluidAssets,
		Module:    wails,
		Files:     []string{"Manrope.ttf", "Manrope-OFL.txt"},
		Terms:     []string{"internal/fluidui/assets/Manrope-OFL.txt"},
		SPDX:      "OFL-1.1",
		Copyright: "Copyright 2019 The Manrope Project Authors",
		Note:      "A second face the library brings along. Nothing in this window is written in it. The licence file beside it says 2018 where the font says 2019. No Reserved Font Name is declared.",
	},
	{
		Name:      "FluidUI pictures",
		Package:   fluidAssets,
		Module:    wails,
		Files:     []string{"media/", "constructor-blueprint.svg", "wails-logo-animated-v5.svg", "wails-logo-white-text.svg", "wails-logo-particles.bin"},
		SPDX:      "MIT",
		Copyright: wailsHolder,
		Note:      "The library's logo and the sample pictures of its own gallery. Nothing in this window shows them.",
	},
	{
		Name:    "Wails window scripts",
		Package: wails + "/pkg/application",
		Module:  wails,
		Files: []string{"assets/", "inline_event_shim.js", "request_keepalive_windows.js", "worker_forwarding_windows.js",
			"linux_blob_body_fetch_shim.js", "linux_child_frame_guard.js", "darwin_body_fetch_shim.js"},
		SPDX:      "MIT",
		Copyright: wailsHolder,
		Note:      "For windows that show a web page. This program shows none.",
	},
	{
		Name:      "Wails page runtime",
		Package:   wails + "/internal/assetserver/bundledassets",
		Module:    wails,
		Files:     []string{"runtime.js", "runtime.debug.js"},
		SPDX:      "MIT",
		Copyright: wailsHolder,
		Note:      "For windows that show a web page. This program shows none.",
	},
	{
		Name:    "Wails icons",
		Package: wails + "/pkg/icons",
		Module:  wails,
		Files: []string{"ApplicationDarkMode-256.png", "ApplicationLightMode-256.png", "DefaultMacTemplateIcon.png", "WailsLogoBlack.png",
			"WailsLogoBlackTransparent.png", "WailsLogoWhite.png", "WailsLogoWhiteTransparent.png", "icon.ico", "systray-dark.png", "systray-light.png"},
		SPDX:      "MIT",
		Copyright: wailsHolder,
		Note:      "What the library shows for a program that brings no icon. This one brings its own.",
	},
	{
		Name:      "Wails update page",
		Package:   wails + "/pkg/updater",
		Module:    wails,
		Files:     []string{"assets/window.html"},
		SPDX:      "MIT",
		Copyright: wailsHolder,
		Note:      "The page of the library's updater. This program does not update itself and never opens it.",
	},
	{
		Name:      "Ebitengine shaders",
		Package:   wails + "/internal/fluidui/gpu/internal/graphicsdriver/directx",
		Module:    wails,
		Files:     []string{"shaders/"},
		SPDX:      apache,
		Copyright: "2013 The Ebitengine Authors",
		Note:      "The programs that draw every rectangle and letter on Windows.",
	},
	{
		Name:      "Fyne icon set",
		Package:   ourKit,
		Module:    ourModule,
		Files:     []string{"icons/arrow-back.svg", "icons/check.svg", "icons/close.svg", "icons/content-add.svg", "icons/content-copy.svg", "icons/content-undo.svg", "icons/delete.svg", "icons/document-create.svg", "icons/document-save.svg", "icons/document.svg", "icons/folder-open.svg", "icons/folder.svg", "icons/grid.svg", "icons/help.svg", "icons/history.svg", "icons/info.svg", "icons/media-stop.svg", "icons/search.svg", "icons/settings.svg", "icons/view-refresh.svg", "icons/visibility.svg", "icons/warning.svg"},
		SPDX:      bsd,
		Copyright: "(C) 2018 Fyne.io developers (see AUTHORS)",
		Note:      "Twenty-two icons of the window, from fyne.io/fyne/v2 v2.8.4, theme/icons. close.svg is cancel.svg there, and the shapes of info.svg and warning.svg are written as paths. That module says nothing about where its icons came from. Some match the Material Design set, which is Apache-2.0 - either answer is a licence this project already accepts.",
	},
	{
		Name:      "Material Design icons of the window",
		Package:   ourKit,
		Module:    ourModule,
		Files:     []string{"icons/blank.svg", "icons/build.svg", "icons/fingerprint.svg", "icons/judged.svg", "icons/keyboard.svg", "icons/note-add.svg", "icons/open-in-new.svg", "icons/photo-size.svg", "icons/ruler.svg", "icons/scan.svg", "icons/send.svg", "icons/storage.svg", "icons/translate.svg", "icons/verified.svg"},
		SPDX:      apache,
		Copyright: "",
		Note:      "The mark of the tools, from github.com/google/material-design-icons, src/action/build, and hardware/keyboard, action/note_add, action/open_in_new, action/translate, device/storage, action/fingerprint, content/send, action/assignment_turned_in (judged.svg), action/verified_user (verified.svg), action/find_in_page (scan.svg), image/photo_size_select_large (photo-size.svg), editor/insert_drive_file (blank.svg) and image/straighten (ruler.svg) of the same set by way of golang.org/x/exp/shiny. Both licence files are the Apache text without a line of their own.",
	},
	{
		Name:      "Material Design icons of formats",
		Package:   ourKit,
		Module:    ourModule,
		Files:     []string{"icons/formats/"},
		SPDX:      apache,
		Copyright: "",
		Note:      "The drawings on the pictures of formats, from the Material Design icon set by Google. braces.svg and terminal.svg are data_object and terminal of github.com/google/material-design-icons, src/editor and src/action. The others come from golang.org/x/exp/shiny v0.0.0-20250408133849-7e4ce0ab07d0, materialdesign/icons, which holds the same set in another format, and are written here as SVG paths. Both licence files are the Apache text without a line of their own.",
	},
	{
		Name:      "GitHub mark",
		Package:   ourKit,
		Module:    ourModule,
		Files:     []string{"icons/github.svg"},
		SPDX:      "MIT",
		Copyright: "(c) 2026 GitHub Inc.",
		Note:      "mark-github-16 of github.com/primer/octicons. The licence covers the drawing. The mark itself is a trademark of GitHub, shown here only on the button that opens this project's page there.",
	},
	{
		Name:        "Inter Bold outlines",
		Package:     ourModule + "/internal/format/placeholder/glyphs",
		Module:      ourModule,
		Files:       []string{"inter.outlines"},
		CommandLine: true,
		SPDX:        "OFL-1.1",
		Copyright:   "Copyright 2016 The Inter Project Authors",
		Note:        "The letters of a placeholder picture, in both binaries: 548 characters of the static Inter Bold from the v4.1 release of github.com/rsms/inter, written as whole numbers by internal/format/placeholder/glyphs/fromttf, and held equal to that file by a guard. A Modified Version in the licence's own terms - a subset in another format, each shape the font's own point for point - so it travels under the same licence and copyright line. The only file from somebody else in the command line binary.",
	},
}
