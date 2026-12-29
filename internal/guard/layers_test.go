package guard

import (
	"strings"
	"testing"
)

// Layers, straight from docs/ARCHITECTURE.md section 2. A package may import
// packages of a strictly lower layer and nothing else.
//
// Nothing points upwards. The engine must not learn about the command line,
// and the command line binary must not learn about the window.
//
// The tools sit on a layer of their own between the engine and the surfaces,
// since 2026-09-29: a tool is a facade over the engine and the audit, so it
// has to see both, and both surfaces show every tool, so both have to see it.
var layer = map[string]int{
	"internal/version": 0,
	"internal/core":    0,

	// The site renderer imports nothing of ours. It is on the bottom layer
	// because it has no reason to be anywhere else: the facts it needs are
	// handed to it by the guard that renders the site, which is external to
	// everything and already allowed to look anywhere. See internal/site.
	"internal/site": 0,

	// The licence registry imports nothing of ours either, and for the same
	// kind of reason: it is a list of facts about what we ship, read by the
	// guards, by the licence command and by whatever renders an SBOM. A list
	// that could reach into the engine would be a list that could disagree
	// with itself depending on who asked.
	"internal/legal": 0,

	// How a value is quoted on a line pasted into a terminal. It imports
	// nothing of ours, and both the window's Copy command (through
	// internal/commandline) and the run lines of the request kits (in
	// internal/tool/apitest, below the surfaces) need the same rule.
	"internal/shellquote": 0,

	// The messages of the Model Context Protocol. It imports nothing of ours, so
	// what it carries is handed to it and it can say nothing about a file.
	"internal/mcp/protocol": 0,

	// What the person allows AI assistants, and the text that adds this program
	// to one. The command line and the window write it and the server for
	// assistants reads it, so it stands below all three.
	"internal/assistants": 1,

	// The generator of the bill of materials. A main package, so nothing can
	// import it and it cannot reach a binary by accident. It sits with the
	// other commands because it imports the registry and the version, and
	// because it is a program somebody runs rather than a library.
	"internal/legal/cmd/sbom": 6,

	"internal/format":            1,
	"internal/format/all":        1,
	"internal/format/imagelabel": 1,
	"internal/format/imagedim":   1,
	// The test picture every picture format draws, and the planning the two
	// formats with an encoder of somebody else share.
	"internal/format/pixels": 1,
	// What several text formats share: the record JSON, YAML and TOML hold, and
	// the words of plain text and Markdown.
	"internal/format/customers":  1,
	"internal/format/jsontokens": 1,
	"internal/format/prose":      1,
	"internal/format/coded":      1,
	// The placeholder picture: the look, the outlines of its letters, the
	// rasteriser that draws them, and the builder of the outline file, which
	// only a guard and a probe run (docs/PLACEHOLDER-2026-11-14.md).
	"internal/format/placeholder":                1,
	"internal/format/placeholder/glyphs":         1,
	"internal/format/placeholder/glyphs/fromttf": 1,
	"internal/format/placeholder/raster":         1,
	"internal/format/textenc":                    1,
	"internal/format/archive":                    1,
	"internal/format/picture":                    1,
	"internal/format/txt":                        1,
	"internal/format/md":                         1,
	"internal/format/logfile":                    1,
	"internal/format/csvfile":                    1,
	"internal/format/jsonfile":                   1,
	"internal/format/geojson":                    1,
	"internal/format/otlp":                       1,
	"internal/format/eml":                        1,
	"internal/format/multipart":                  1,
	"internal/format/jsonbase64":                 1,
	"internal/format/rtf":                        1,
	"internal/format/yamlfile":                   1,
	"internal/format/tomlfile":                   1,
	// What the text files made of whole entries share, and those formats.
	"internal/format/entryfile": 1,
	"internal/format/envfile":   1,
	"internal/format/inifile":   1,
	"internal/format/ps1file":   1,
	"internal/format/srt":       1,
	"internal/format/ics":       1,
	"internal/format/vcf":       1,
	"internal/format/fastq":     1,
	"internal/format/bankdata":  1,
	"internal/format/mt940":     1,
	"internal/format/elixir0":   1,
	"internal/format/nacha":     1,
	"internal/format/parquet":   1,
	"internal/format/dicom":     1,
	"internal/format/xmlfile":   1,
	"internal/format/htmlfile":  1,
	"internal/format/svgfile":   1,
	"internal/format/bmp":       1,
	"internal/format/docx":      1,
	"internal/format/opc":       1,
	"internal/format/pptx":      1,
	"internal/format/xlsx":      1,
	"internal/format/gif":       1,
	"internal/format/ico":       1,
	"internal/format/jpg":       1,
	"internal/format/png":       1,
	"internal/format/pdf":       1,
	"internal/format/zip":       1,
	"internal/format/targz":     1,
	"internal/format/tiff":      1,
	"internal/format/webp":      1,
	"internal/format/avif":      1,
	"internal/format/jxl":       1,
	"internal/format/wav":       1,
	"internal/format/video":     1,
	"internal/format/webm":      1,
	"internal/format/mp4":       1,
	"internal/format/isobmff":   1,

	"internal/recipe":   2,
	"internal/preset":   2,
	"internal/manifest": 2,

	// What a file can be broken with. Layer 2 rather than 1, beside the other
	// pieces of the contract, because it imports internal/format cleanly
	// downwards for format.Property - exactly as internal/preset does, and for
	// the same reason: a damage parameter IS a format property, so it gets the
	// validation, the one voice of refusal and the window's field for free.
	//
	// Layer 1 beside the formats was the other candidate and was turned down:
	// damage transforms bytes, which makes it tempting, but it is not a
	// generator and down there it would need a sideways edge to
	// internal/format for the property type.
	"internal/damage": 2,

	"internal/engine": 3,
	"internal/audit":  3,

	// What turns a read recipe into a run, for every surface. It imports the
	// recipe, the preset, the engine and the manifest, so it stands above all
	// four, and nothing below a surface may ask it anything.
	"internal/fromrecipe": 4,

	// What a format, a preset, a damage and a tool are, as every --json of the
	// command line and the server for assistants answer. It reads all four
	// registries, so it stands above them and below the surfaces.
	"internal/describe": 4,

	"internal/tool":             4,
	"internal/tool/checksum":    4,
	"internal/tool/archivescan": 4,
	"internal/tool/apitest":     4,
	"internal/tool/duplicates":  4,
	"internal/tool/photofit":    4,
	"internal/tool/all":         4,

	// Reading and writing photos somebody has, which only a tool does. It knows
	// nothing of formats, plans or anything else of this program, and none of
	// them may ask it: a generated picture has to come out the same for years,
	// and a photo has to come out as good as this package gets.
	"internal/picture": 1,

	"internal/cli": 5,
	// The server for AI assistants, a surface like the two around it. The
	// command line starts it, and it writes commands as text the way the window
	// does. Both edges are in the list below.
	"internal/mcp":           5,
	"internal/gui":           5,
	"internal/gui/parts":     5,
	"internal/gui/icon":      5,
	"internal/gui/font":      5,
	"internal/gui/catalogue": 5,
	"internal/gui/chooser":   5,
	"internal/gui/text":      5,
	"internal/gui/window":    5,
	// What a surface with a screen shows, as data: the settings of a set, the
	// words, the runs and their results. It knows no toolkit, so the window and
	// the screen for a terminal show one thing and each draws it its own way
	// (docs/GUI-PROJEKT-2026-12-28.md section 4). On the surface layer because it
	// speaks the window's language, which internal/gui/text holds.
	"internal/front/page":    5,
	"internal/front/words":   5,
	"internal/front/catalog": 5,
	"internal/front/setting": 5,
	"internal/front/state":   5,
	"internal/front/jobs":    5,
	"internal/front/results": 5,
	"internal/front/command": 5,
	// Where Windows looks for a library. It has to run before everything that
	// loads one, so it imports nothing at all - onlysystem_test.go holds that.
	"internal/gui/onlysystem": 0,
	// The window itself, in the same design. kit holds every part a screen is
	// made of and is what draws them, host is the window of the system, screens
	// put parts together, and app starts it all. hand uses a window the way a
	// person does, for guards and probes.
	"internal/gui/kit":     5,
	"internal/gui/host":    5,
	"internal/gui/screens": 5,
	"internal/gui/app":     5,
	"internal/gui/hand":    5,
	// Writes the command a screen of the window stands for, in the spelling
	// of the command line - flags - which no package below the surfaces may
	// write (TestNoMessageBelowTheSurfacesIsWrittenInFlagSpelling). On the
	// surface layer because it is the edge between the two, and reached only
	// from the window and the server for assistants, by the edges named below.
	"internal/commandline": 5,

	"cmd/tfg":     6,
	"cmd/tfg-gui": 6,
}

// surfaceLayer is the layer of the command line and the window. Below it is a
// library both of them show, above it a binary. Three guards ask this - what
// may print, what may reach the network, where flag names are read - and each
// used to hold its own 4, so moving the surfaces up a layer was three edits
// with nothing saying they belonged together.
const surfaceLayer = 5

// Same layer edges that are intended. Everything else inside one layer is a
// violation, which is what keeps cli and gui apart.
var sameLayerAllowed = map[string][]string{
	// The registration package exists to pull every format in, so it is the
	// one place allowed to reach sideways across the whole layer.
	"internal/format/all": {
		"internal/format",
		"internal/format/txt",
		"internal/format/md",
		"internal/format/logfile",
		"internal/format/csvfile",
		"internal/format/jsonfile",
		"internal/format/geojson",
		"internal/format/otlp",
		"internal/format/yamlfile",
		"internal/format/tomlfile",
		"internal/format/envfile",
		"internal/format/inifile",
		"internal/format/ps1file",
		"internal/format/srt",
		"internal/format/ics",
		"internal/format/vcf",
		"internal/format/fastq",
		"internal/format/mt940",
		"internal/format/elixir0",
		"internal/format/nacha",
		"internal/format/parquet",
		"internal/format/dicom",
		"internal/format/xmlfile",
		"internal/format/htmlfile",
		"internal/format/svgfile",
		"internal/format/bmp",
		"internal/format/docx",
		"internal/format/pptx",
		"internal/format/xlsx",
		"internal/format/gif",
		"internal/format/ico",
		"internal/format/jpg",
		"internal/format/png",
		"internal/format/pdf",
		"internal/format/zip",
		"internal/format/targz",
		"internal/format/tiff",
		"internal/format/webp",
		"internal/format/avif",
		"internal/format/jxl",
		"internal/format/wav",
		"internal/format/webm",
		"internal/format/mp4",
		"internal/format/eml",
		"internal/format/rtf",
		"internal/format/multipart",
		"internal/format/jsonbase64",
	},
	"internal/format/imagelabel": {"internal/format"},
	"internal/format/imagedim":   {"internal/format"},
	"internal/format/customers":  {"internal/format"},
	"internal/format/jsontokens": {},
	"internal/format/prose":      {"internal/format", "internal/format/textenc"},
	"internal/format/pixels":     {"internal/format", "internal/format/imagelabel", "internal/format/imagedim"},
	"internal/format/coded":      {"internal/format", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/pixels"},
	"internal/format/placeholder": {"internal/format", "internal/format/imagelabel", "internal/format/pixels", "internal/format/placeholder/glyphs",
		"internal/format/placeholder/raster"},
	"internal/format/placeholder/glyphs/fromttf": {"internal/format/placeholder/glyphs"},
	"internal/format/textenc":                    {"internal/format"},
	"internal/format/archive":                    {"internal/format"},
	"internal/format/picture":                    {"internal/format", "internal/format/archive"},
	"internal/format/txt":                        {"internal/format", "internal/format/prose"},
	"internal/format/md":                         {"internal/format", "internal/format/prose"},
	"internal/format/logfile":                    {"internal/format"},
	"internal/format/csvfile":                    {"internal/format"},
	"internal/format/jsonfile":                   {"internal/format", "internal/format/customers"},
	"internal/format/geojson":                    {"internal/format", "internal/format/jsontokens"},
	"internal/format/otlp":                       {"internal/format", "internal/format/jsontokens", "internal/format/textenc"},
	"internal/format/yamlfile":                   {"internal/format", "internal/format/customers"},
	"internal/format/tomlfile":                   {"internal/format", "internal/format/customers", "internal/format/textenc"},
	"internal/format/entryfile":                  {"internal/format", "internal/format/textenc"},
	"internal/format/envfile":                    {"internal/format", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/inifile":                    {"internal/format", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/ps1file":                    {"internal/format", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/srt":                        {"internal/format", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/ics":                        {"internal/format", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/vcf":                        {"internal/format", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/fastq":                      {"internal/format", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/bankdata":                   {"internal/format"},
	"internal/format/mt940":                      {"internal/format", "internal/format/bankdata", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/elixir0":                    {"internal/format", "internal/format/bankdata", "internal/format/entryfile", "internal/format/textenc"},
	"internal/format/nacha":                      {"internal/format", "internal/format/bankdata", "internal/format/entryfile"},
	"internal/format/parquet":                    {"internal/format", "internal/format/entryfile"},
	"internal/format/dicom":                      {"internal/format", "internal/format/entryfile", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/pixels"},
	"internal/format/xmlfile":                    {"internal/format", "internal/format/textenc"},
	"internal/format/htmlfile":                   {"internal/format", "internal/format/picture", "internal/format/textenc"},
	"internal/format/svgfile": {"internal/format", "internal/format/imagedim", "internal/format/placeholder",
		"internal/format/placeholder/raster"},
	"internal/format/bmp":   {"internal/format", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/pixels"},
	"internal/format/opc":   {"internal/format", "internal/format/archive"},
	"internal/format/docx":  {"internal/format", "internal/format/opc"},
	"internal/format/xlsx":  {"internal/format", "internal/format/opc"},
	"internal/format/pptx":  {"internal/format", "internal/format/opc"},
	"internal/format/gif":   {"internal/format", "internal/format/imagelabel", "internal/format/imagedim"},
	"internal/format/ico":   {"internal/format", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/pixels"},
	"internal/format/jpg":   {"internal/format", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/placeholder"},
	"internal/format/png":   {"internal/format", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/placeholder"},
	"internal/format/pdf":   {"internal/format", "internal/format/archive", "internal/format/imagelabel", "internal/format/placeholder"},
	"internal/format/zip":   {"internal/format", "internal/format/imagelabel", "internal/format/archive"},
	"internal/format/targz": {"internal/format", "internal/format/archive"},
	"internal/format/eml":   {"internal/format", "internal/format/archive", "internal/format/picture", "internal/format/textenc"},
	"internal/format/rtf":   {"internal/format", "internal/format/picture"},
	// The two request bodies plan their files through archive's axes, and
	// import txt only so it registers first (see minimumBytes in each).
	"internal/format/multipart":  {"internal/format", "internal/format/archive", "internal/format/txt"},
	"internal/format/jsonbase64": {"internal/format", "internal/format/archive", "internal/format/txt"},
	"internal/format/tiff":       {"internal/format", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/pixels"},
	"internal/format/webp":       {"internal/format", "internal/format/imagelabel", "internal/format/imagedim", "internal/format/pixels"},
	"internal/format/avif":       {"internal/format", "internal/format/imagedim", "internal/format/coded", "internal/format/isobmff"},
	"internal/format/jxl":        {"internal/format", "internal/format/imagedim", "internal/format/coded", "internal/format/isobmff"},
	"internal/format/video":      {"internal/format", "internal/format/imagelabel", "internal/format/imagedim"},
	"internal/format/webm":       {"internal/format", "internal/format/video"},
	"internal/format/mp4":        {"internal/format", "internal/format/video", "internal/format/isobmff"},
	"internal/format/wav":        {"internal/format", "internal/format/imagelabel"},
	"internal/preset":            {"internal/recipe"},

	// A tool registers itself with the registry beside it, and the package that
	// pulls every tool in reaches each of them - the arrangement of the formats.
	"internal/tool/checksum":    {"internal/tool"},
	"internal/tool/archivescan": {"internal/tool"},
	"internal/tool/apitest":     {"internal/tool"},
	"internal/tool/duplicates":  {"internal/tool"},
	"internal/tool/photofit":    {"internal/tool"},
	"internal/tool/all": {"internal/tool/checksum", "internal/tool/archivescan", "internal/tool/apitest", "internal/tool/duplicates",
		"internal/tool/photofit"},

	"internal/describe": {"internal/fromrecipe", "internal/tool"},

	// tfg mcp is the server, and nothing else of the command line reaches it.
	"internal/cli": {"internal/mcp"},

	// A saved recipe is answered with the command that makes its files, for the
	// person to paste, written the way the window writes one.
	"internal/mcp": {"internal/commandline"},

	// A recipe checks the damages it names against the registry that holds
	// them, the same way it checks a format against the format registry. It
	// has to happen here rather than in the engine, because an invalid recipe
	// writes no files at all and comes back with every problem it has - a name
	// checked later would be a run that started before its recipe was known to
	// be good.
	"internal/recipe": {"internal/damage"},

	// The window is composed of parts and the parts know nothing about
	// windows. That direction is what lets a part be rendered on its own,
	// which is where the golden images sit - an image of a whole screen
	// changes with every layout change and stops being looked at.
	"internal/gui/window": {"internal/gui/parts", "internal/gui/text", "internal/commandline", "internal/front/setting", "internal/front/state", "internal/front/jobs", "internal/front/command"},
	// The sentences the window shows. It imports nothing of ours - a text
	// package that reached for the engine to word a message would put half a
	// message here and half where the engine says it, which is how two
	// wordings for one thing start.
	// And the typeface, since 2026-09-15: bytes of a font and nothing else,
	// which the theme in parts hands to the toolkit.
	"internal/gui/parts": {"internal/gui/text", "internal/gui/font", "internal/front/setting"},
	// What the settings say about themselves is shared with the window that
	// comes after this one, so the controls ask it rather than hold it.
	"internal/front/setting": {"internal/gui/text"},
	"internal/front/results": {"internal/front/catalog", "internal/front/jobs", "internal/front/state", "internal/front/words", "internal/gui/text"},
	"internal/front/state":   {"internal/front/catalog", "internal/front/page", "internal/front/setting", "internal/front/words", "internal/gui/text"},
	"internal/front/command": {"internal/commandline", "internal/front/state", "internal/gui/text"},
	// The new window. A part knows the fields and formats it draws and nothing
	// of what they are for, the window of the system knows only the surface it
	// shows, and a screen is the one place that knows both the state and the
	// parts.
	"internal/gui/kit":  {"internal/front/catalog", "internal/front/page", "internal/front/words"},
	"internal/gui/host": {"internal/front/words", "internal/gui/chooser", "internal/gui/kit"},
	"internal/gui/hand": {"internal/gui/font", "internal/gui/kit"},
	"internal/gui/screens": {"internal/front/catalog", "internal/front/command", "internal/front/jobs", "internal/front/page", "internal/front/results",
		"internal/front/state", "internal/front/words", "internal/gui/icon", "internal/gui/kit", "internal/gui/text"},
	"internal/gui/app": {"internal/front/state", "internal/gui/host", "internal/gui/icon", "internal/gui/kit", "internal/gui/screens", "internal/gui/text"},
	// And the package that opens a real window reaches all three. It is the
	// only one that touches the toolkit's app package, so it is the only one
	// that needs a C compiler.
	//
	// The text package joined that list on 2026-08-13, when the two sentences
	// this package says were moved into it: the title on the window itself, and
	// what the build without C support prints instead of opening one. They had
	// been literals here since there was a window, and no guard could see them
	// - the one that watches for words outside the text package worked from a
	// list of the calls that show text, and nobody had put the toolkit's
	// NewWindow on it. The rule is the other way round now.
	//
	// The chooser of the system joined it on 2026-12-14: the package that
	// opens the real window is the one that knows which window a chooser
	// stands over, and the chooser knows nothing of ours, so a guard can ask
	// it without a window (docs/SYSTEM-CHOOSER-2026-12-14.md).
	"internal/gui": {"internal/gui/window", "internal/gui/parts", "internal/gui/text", "internal/gui/icon", "internal/gui/catalogue", "internal/gui/chooser"},
	// The catalogue draws the parts and nothing else of ours: it is a screen
	// for whoever builds the window, and a screen that reached the engine
	// would be a fifth work screen.
	"internal/gui/catalogue": {"internal/gui/parts"},
}

// Edges that a plain layer number would allow but that must never exist.
var denied = map[string][]string{
	// Importing the window would pull in the graphics toolkit and with it
	// CGO, and the command line binary would stop cross compiling.
	"cmd/tfg": {"internal/gui"},
}

// testOnly packages sit outside the ladder. Only tests import them.
var testOnly = map[string]bool{
	"internal/guard":  true,
	"internal/oracle": true,
}

func TestLayeringHoldsForEveryPackage(t *testing.T) {
	pkgs := packages(t)

	// Every package is either placed on the ladder or explicitly test only.
	// A new package that is neither fails here rather than escaping the rule
	// by being forgotten.
	for _, p := range pkgs {
		if p.rel == "" {
			continue
		}
		if _, ok := layer[p.rel]; !ok && !testOnly[p.rel] {
			t.Errorf("package %s has no layer - add it to docs/ARCHITECTURE.md section 2 and to this map", p.rel)
		}
	}

	checked := 0
	for _, p := range pkgs {
		from, ok := layer[p.rel]
		if !ok {
			continue
		}
		for _, imp := range p.imports {
			to, ok := layer[imp]
			if !ok {
				if testOnly[imp] {
					t.Errorf("%s imports %s in non test code - that package is for tests only", p.rel, imp)
				}
				continue
			}
			checked++

			if isDenied(p.rel, imp) {
				t.Errorf("%s must never import %s", p.rel, imp)
				continue
			}
			if to < from {
				continue
			}
			if to == from && isSameLayerAllowed(p.rel, imp) {
				continue
			}
			if to == from {
				t.Errorf("%s imports %s - same layer %d and not an allowed edge", p.rel, imp, from)
				continue
			}
			t.Errorf("%s (layer %d) imports %s (layer %d) - nothing points upwards", p.rel, from, imp, to)
		}
	}

	if checked == 0 {
		t.Fatal("no internal import was examined - this guard would pass without checking anything")
	}
}

// TestOracleStaysOutOfProductionCode keeps the reference tool wrappers where
// they belong. They shell out to 7z and ffprobe, which has no business in a
// shipped binary.
func TestOracleStaysOutOfProductionCode(t *testing.T) {
	for _, p := range packages(t) {
		if p.rel == "internal/oracle" {
			continue
		}
		for _, imp := range p.imports {
			if imp == "internal/oracle" || strings.HasPrefix(imp, "internal/oracle/") {
				t.Errorf("%s imports %s outside of tests", p.rel, imp)
			}
		}
	}
}

func isSameLayerAllowed(from, to string) bool {
	for _, a := range sameLayerAllowed[from] {
		if a == to {
			return true
		}
	}
	return false
}

func isDenied(from, to string) bool {
	for _, d := range denied[from] {
		if d == to {
			return true
		}
	}
	return false
}
