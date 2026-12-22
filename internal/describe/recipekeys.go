package describe

import "maps"

// RecipeKeys is what each key of a recipe does, in one or two sentences, with
// the words a reader would type between backticks. The keys are dotted, the
// way recipe.Keys gives them, and the map is the caller's own.
//
// The pages of the website and the server for AI assistants both say it from
// here, and a guard holds the list to recipe.Keys, so a key added to a recipe
// is described in both or the build is red.
func RecipeKeys() map[string]string { return maps.Clone(recipeKeys) }

var recipeKeys = map[string]string{
	"allow_nondeterministic": "Consent to formats whose bytes differ from run to run. Every format of this build repeats to the byte, so `true` is refused for now and the line can be left out.",
	"defaults":               "Settings every target takes unless it says otherwise.",
	"defaults.fill":          "How the content of the files is made. Not built yet: a recipe with this key is refused, and the content always comes from the seed.",
	"defaults.label":         "Whether each file carries a short label saying which run made it. `true` unless you say otherwise. The label is written so that the file stays valid.",
	"engine":                 "The version of tfg the recipe needs. Not built yet: a recipe with this key is refused, and the manifest records the version that ran.",
	"extends":                "A preset to build on, written as `preset:size-boundaries`. Its files come first, and the targets of the recipe are added after them.",
	"locale":                 "The language of the generated content. Only `en` is available, so any other value is refused, and the line can be left out.",
	"output":                 "Where the run writes.",
	"output.dir":             "The directory for the files and the manifest. A relative path is read from the directory you run in, not from the one the recipe is in. A folder given when the recipe is run replaces it.",
	"output.manifest":        "The file name of the manifest. `manifest.json` unless you say otherwise.",
	"output.split_threshold": "Splitting a large manifest into several files. Not built yet: a recipe with this key is refused, and the manifest is always one file.",
	"policy":                 "Rules for settling the expectations that depend on your system. Not built yet: a recipe with this key is refused. Write `expected` on each target instead.",
	"seed":                   "The number every byte of the run comes from. The same seed gives the same files on any machine. `0` unless you say otherwise.",
	"targets":                "The list of things to produce. Every target needs an `id`, a `format` and exactly one of `size`, `size-range`, `boundary` or `contains`.",
	"targets.boundary":       "Three files around a limit: one byte under it, the limit itself and one byte over it. Written as a size, such as `5mb`.",
	"targets.contains":       "For an archive: the files inside it, as a list of entries, each with a `format`, a `count` and a `size`.",
	"targets.count":          "How many files the target makes. `1` unless you say otherwise.",
	"targets.damage":         "Ways to break the files on purpose, applied in the order listed. Each one is a name, such as `zero-head`, or a `type` with its settings. `tfg damage` lists them.",
	"targets.expected":       "What your system should do with these files: `accept`, `reject`, `sanitize` or `unspecified`, alone or with a `reason`. The manifest carries it beside every file.",
	"targets.fill":           "How the content of these files is made. Not built yet: a recipe with this key is refused.",
	"targets.format":         "The format of the files, by its id, such as `pdf` or `png`. `tfg formats` lists them.",
	"targets.group":          "A name of your own for the kind of case these files are. The manifest carries it, so a report can group by it.",
	"targets.id":             "The name of the target. It is unique in the recipe, the seeds of its files come from it, and the manifest names it beside every file in `target_id`.",
	"targets.label":          "Whether these files carry the label. Overrides `defaults.label` for this target alone.",
	"targets.name":           "The template for the file names, such as `invoice_{index:04}.pdf`. `{index:04}` is the number of the file, four digits or more, and the only placeholder there is.",
	"targets.properties":     "The settings of the format, such as `pages` for a PDF or `width` and `height` for a picture. The page of format settings lists every one.",
	"targets.purpose":        "A sentence or two on what these files are and why they are in the set. The manifest carries it, and the instructions written beside the manifest are made from it.",
	"targets.send-as":        "The name to give these files to your system under, when it is one no disk stores, such as `../climbed_out.jpg`. The file keeps an ordinary name on disk, and the manifest carries this one in `send_as`.",
	"targets.size":           "The exact size of every file, such as `300kb`, `10mb` or a plain byte count. Units count in 1024s. `smallest` makes a picture as small as it can be at its `width` and `height`.",
	"targets.size-range":     "A size drawn for each file from a range, such as `1kb-8kb`. The draw comes from the seed, so the same seed gives the same sizes.",
	"version":                "The version of the recipe format. Required, and `1` in this build.",
	"with":                   "The settings of the preset named in `extends`, written the way its flags take them, such as `limit: 5mb`. A setting left out takes its default, and the manifest says so.",
}
