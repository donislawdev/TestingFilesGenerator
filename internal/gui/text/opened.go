package text

// Open recipe on the Several batches screen - docs/OPEN-RECIPE-2026-12-07.md.
// Apart from screens.go, which stood at the longest a file here may be.

// ButtonOpenRecipe reads a recipe file into the screen, in place of what the
// screen holds. The dots say a file is asked for first.
func ButtonOpenRecipe() string { return say("ButtonOpenRecipe", "Open recipe...") }

// RecipeOpened stands where the batches start, until the next change to the
// list, beside the Undo that puts back what the screen held before. The count
// is the file's own batches - a recipe that only builds on a preset brings
// none, and says only which file it was.
func RecipeOpened(name string, batches int) string {
	if batches == 0 {
		return sayf("RecipeOpenedPresetOnly", "Opened {{.Name}}", map[string]any{"Name": name})
	}
	return sayN("RecipeOpened", "Opened {{.Name}} - 1 batch", "Opened {{.Name}} - {{.Count}} batches", batches,
		map[string]any{"Name": name})
}

// RecipeNotOpened leads the list of what is wrong with a file that was not
// opened, so nobody reads the problems as problems with the form.
func RecipeNotOpened(name string) string {
	return sayf("RecipeNotOpened", "{{.Name}} was not opened, and nothing on the screen changed.", map[string]any{"Name": name})
}

// RecipeTooManyBatches is a recipe with more targets than the screen holds.
func RecipeTooManyBatches(count, most int) string {
	return sayN("RecipeTooManyBatches",
		"The recipe has 1 target, and this screen holds at most {{.Most}} batches. Run it with tfg generate, or split it into smaller recipes.",
		"The recipe has {{.Count}} targets, and this screen holds at most {{.Most}} batches, because every batch is a whole form. Run it with tfg generate, or split it into smaller recipes.",
		count, map[string]any{"Most": most})
}

// RecipeTooManyRowsInside is a recipe whose contains lists have more entries
// between them than the screen holds rows of files inside.
func RecipeTooManyRowsInside(count, most int) string {
	return sayN("RecipeTooManyRowsInside",
		"The recipe has 1 entry under contains, and this screen holds at most {{.Most}} rows of files inside. Run it with tfg generate, or split it into smaller recipes.",
		"The recipe has {{.Count}} entries under contains, and this screen holds at most {{.Most}} rows of files inside, one per entry. Give an entry a count rather than repeating it, run the recipe with tfg generate, or split it into smaller recipes.",
		count, map[string]any{"Most": most})
}

// RecipeDamagedSeveralWays is a target breaking its files more than one way.
func RecipeDamagedSeveralWays(target string, ways int) string {
	return sayN("RecipeDamagedSeveralWays",
		"Target {{.Target}} breaks its files in 1 way.",
		"Target {{.Target}} breaks its files in {{.Count}} ways, and a batch on this screen offers one damage. Keep one of them, or run the recipe with tfg generate.",
		ways, map[string]any{"Target": target})
}

// RecipeValueNotShown is a value the reader accepted and a box on this screen
// cannot hold, named by its place in the recipe. Said rather than replaced by
// something the box can hold.
func RecipeValueNotShown(at, value string) string {
	return sayf("RecipeValueNotShown",
		"{{.At}} is {{.Value}} in the recipe, which this screen cannot show. Run the recipe with tfg generate.",
		map[string]any{"At": at, "Value": value})
}
