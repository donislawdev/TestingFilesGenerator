package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// windowLanguages is how many languages the desktop window speaks.
func windowLanguages() int { return len(text.Languages()) }

// The home page and the top of the README are the two places people and search
// engines read first, and both say what the program does. They are two copies
// of one list, so they are compared: a feature added to one and forgotten in
// the other is a program that does less than it does, on the page somebody
// happened to open.
//
// The home page is read as published, from the list it hands to search engines.
// Its numbers are counted from the program (site.Facts), so this holds the
// numbers of the README list to the program as well. A translated README is
// held to the home page in its own language.
func TestTheReadmeAndTheHomePageListTheSameFeatures(t *testing.T) {
	readmes := readmesByFile(t)
	var published []string
	for _, l := range readmeLanguages {
		folder := strings.ToLower(l.tag)
		if l.tag == "en" {
			folder = ""
		}
		page, err := os.ReadFile(filepath.Join(webRoot(t), "public", folder, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		published = featuresOfTheHomePage(t, string(page))
		if len(published) < 10 {
			t.Fatalf("the home page in %s lists %d features, so this guard is not reading the list", l.name, len(published))
		}
		if fault := listsDiffer(published, featuresOfTheReadme(readmes[l.file])); fault != "" {
			t.Errorf("%s: %s", l.file, fault)
		}
	}

	// The canaries: a list with one feature gone, one moved and one reworded
	// each has to be called different, or the comparison above says nothing.
	gone := slices.Delete(slices.Clone(published), 3, 4)
	moved := slices.Clone(published)
	moved[0], moved[1] = moved[1], moved[0]
	reworded := slices.Clone(published)
	reworded[2] += " And more."
	for name, broken := range map[string][]string{"gone": gone, "moved": moved, "reworded": reworded} {
		if listsDiffer(published, broken) == "" {
			t.Errorf("a list with one feature %s passed as the same list", name)
		}
	}
}

// featuresOfTheHomePage reads featureList out of the structured data.
func featuresOfTheHomePage(t *testing.T, page string) []string {
	t.Helper()
	var out []string
	blocks := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	for _, block := range blocks.FindAllStringSubmatch(page, -1) {
		var said struct {
			Features []string `json:"featureList"`
		}
		if err := json.Unmarshal([]byte(block[1]), &said); err != nil {
			t.Fatalf("the structured data of the home page does not parse: %v", err)
		}
		for _, line := range said.Features {
			title, says, _ := strings.Cut(line, " - ")
			out = append(out, feature(title, says))
		}
	}
	return out
}

// featuresOfTheReadme reads the bullets under the heading, without the marks
// only the README has: bold titles, links, code marks and wrapped lines. The
// lightning stands before that heading in every language, and in Chinese a
// colon stands where the others have a hyphen.
func featuresOfTheReadme(readme string) []string {
	_, section, _ := strings.Cut(readme, "\n## ⚡ ")
	section, _, _ = strings.Cut(section, "\n![")
	section = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`).ReplaceAllString(section, "$1")
	var out []string
	for _, bullet := range strings.Split(section, "\n- **")[1:] {
		plain := strings.ReplaceAll(strings.Join(strings.Fields(bullet), " "), "`", "")
		title, says, _ := strings.Cut(strings.Replace(plain, "**：", "** - ", 1), "** - ")
		out = append(out, feature(title, says))
	}
	return out
}

// feature is one line of either list. The text after the title starts with a
// capital letter on a card and with a small one after a hyphen, so the first
// letter is made small in both.
func feature(title, says string) string {
	first, size := utf8.DecodeRuneInString(says)
	return title + " - " + string(unicode.ToLower(first)) + says[size:]
}

// listsDiffer names the first place two lists part, or says nothing.
func listsDiffer(published, listed []string) string {
	for i := range max(len(published), len(listed)) {
		one, other := "nothing", "nothing"
		if i < len(published) {
			one = published[i]
		}
		if i < len(listed) {
			other = listed[i]
		}
		if one != other {
			return "the home page and the README list different features.\nhome page: " + one + "\nREADME:    " + other
		}
	}
	return ""
}
