package words

import "fmt"

// What the window says about the favorite formats and about what it remembers.

const (
	Favorites       = "Favorites"
	NoFavorites     = "No favorites yet"
	NoFavoritesBody = "Press the star on a format you use often. It will be here, and first on the list of all formats."
	ShowAllFormats  = "Show all formats"

	SettingsUnusable  = "Your saved favorites cannot be read"
	SettingsUnsaved   = "Your favorites were not saved"
	NoHomeForSettings = "This account has no home folder to save them in. They last until you close the window."
)

// FavoritesOf is the filter that shows the favorites alone, with how many there are.
func FavoritesOf(n int) string {
	if n == 0 {
		return Favorites
	}
	return fmt.Sprintf("%s (%d)", Favorites, n)
}

func FavoriteAdded(format string) string   { return format + " is a favorite" }
func FavoriteRemoved(format string) string { return format + " is no longer a favorite" }

// IsFavorite is a tile for a screen reader.
func IsFavorite(format string) string { return format + ", favorite" }

// FixSettings and CheckSettingsFolder say what to do with the file they are saved in.
func FixSettings(file string) string {
	return "The file " + file + " is damaged or cannot be opened, so it was left as it is. Delete it to start again. Until then favorites last until you close the window."
}

func CheckSettingsFolder(file string) string {
	return "The file " + file + " could not be written. Check that you can write to that folder. Until then favorites last until you close the window."
}
