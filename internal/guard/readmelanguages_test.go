package guard

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// The README is written in English and translated by hand, and a translation
// goes stale in silence: a new flag, a new exit code or a new version lands in
// README.md, and the other files go on saying what was true before. Nobody
// reading one of them can tell.
//
// So everything a translation has to share with the English one is compared
// part by part, a part being a heading and what stands under it: the commands
// and examples to the byte, and the names in code marks, the links and the
// numbers of the prose. What cannot be compared, the sentences themselves, is
// held by the hash of each English part at the time it was translated.
//
// When this goes red for a changed part: put the change into every file listed
// in readmeLanguages, then write the hashes again with
//
//	TFG_WRITE_README_PARTS=1 go test -tags "$(cat .github/build-tags)" ./internal/guard/ -run ^TestTheTranslatedReadmesSayWhatTheEnglishOneSays$
const writeReadmeParts = "TFG_WRITE_README_PARTS"

// readmeLanguage is one README and how the row of languages at its top names it.
type readmeLanguage struct{ tag, file, name string }

// readmeLanguages are the READMEs in the order the row shows them, the English
// one first.
var readmeLanguages = []readmeLanguage{
	{"en", "README.md", "English"},
	{"zh-Hans", "README.zh-Hans.md", "简体中文"},
	{"pt-BR", "README.pt-BR.md", "Português (Brasil)"},
	{"es", "README.es.md", "Español"},
}

// quotedLabels are the names of the window the README quotes. A translation
// quotes them as the window shows them in that language.
var quotedLabels = []string{
	"TabOneTarget", "TabRecipe", "TabPresets", "TabTools", "TabPreferences", "SectionAssistants",
	"FieldNumberIfTaken", "ButtonCopyCommand", "ButtonOpenRecipe", "ButtonChoose", "ButtonDonate",
}

func TestTheTranslatedReadmesSayWhatTheEnglishOneSays(t *testing.T) {
	bodies := readmesByFile(t)
	english := bodies["README.md"]
	for _, fault := range slices.Concat(anchorFaults(english), rowFaults(english, readmeLanguages[0])) {
		t.Errorf("README.md: %s", fault)
	}
	for _, l := range readmeLanguages[1:] {
		for _, fault := range slices.Concat(readmeDrift(english, bodies[l.file]), anchorFaults(bodies[l.file]),
			rowFaults(bodies[l.file], l), readmeProseFaults(bodies[l.file], l.tag), labelFaults(t, english, bodies[l.file], l.tag)) {
			t.Errorf("%s: %s", l.file, fault)
		}
	}
	partsStillTranslated(t, english)

	// The canaries: a translation broken in each way this guard exists for has
	// to be found, or the silence above says nothing.
	whole := bodies["README.es.md"]
	for name, broken := range map[string][2]string{
		"an example that is out of date":   {"\ntfg verify ./logs/manifest.json\n", "\ntfg verify ./logs\n"},
		"a flag that is gone":              {"`--dry-run`", "`--dry`"},
		"a number that is out of date":     {"uno de sus 46 formatos", "uno de sus 45 formatos"},
		"a number that lost its point":     {"2,0 GB", "20 GB"},
		"a link to another place":          {"](CONTRIBUTING.md)", "](LICENSE)"},
		"a part that is missing":           {"\n### `tfg validate`\n", "\n"},
		"a part one level up":              {"\n### `tfg validate`\n", "\n## `tfg validate`\n"},
		"a link to a heading that is gone": {"](#tfg-damage)", "](#tfg-damages)"},
	} {
		planted := strings.ReplaceAll(whole, broken[0], broken[1])
		if planted == whole {
			t.Errorf("canary: README.es.md does not hold %q, so nothing was planted", broken[0])
		}
		if len(readmeDrift(english, planted)) == 0 && len(anchorFaults(planted)) == 0 {
			t.Errorf("canary: %s passed as a translation that is up to date", name)
		}
	}
	if len(readmeProseFaults("内容，**其他**不动，**完整。**下一句", "zh-Hans")) != 1 {
		t.Error("canary: bold text GitHub shows with its asterisks passed, or bold text it shows well did not")
	}
	if len(labelFaults(t, english, strings.ReplaceAll(whole, "Abrir receta", "Open recipe"), "es")) == 0 {
		t.Error("canary: a button quoted in English passed in the Spanish README")
	}
	if len(rowFaults(whole, readmeLanguages[0])) == 0 {
		t.Error("canary: a row that marks another language as the open one passed")
	}
}

// readmesByFile reads every README, and refuses one that is not on the list.
func readmesByFile(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, l := range readmeLanguages {
		body, err := os.ReadFile(filepath.Join(repoRoot(t), l.file))
		if err != nil {
			t.Fatal(err)
		}
		out[l.file] = strings.ReplaceAll(string(body), "\r\n", "\n")
	}
	found, err := filepath.Glob(filepath.Join(repoRoot(t), "README*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range found {
		if out[filepath.Base(path)] == "" {
			t.Errorf("%s is not in readmeLanguages, so nothing holds it to README.md", filepath.Base(path))
		}
	}
	return out
}

// readmePart is a heading and what stands under it, up to the next heading.
type readmePart struct {
	level  int
	title  string
	prose  string
	blocks []string
}

// readmeParts cuts a README at its headings. The first part is what stands
// above the first one.
func readmeParts(body string) []readmePart {
	parts := []readmePart{{}}
	block := ""
	for line := range strings.Lines(body) {
		now := &parts[len(parts)-1]
		fence := strings.HasPrefix(line, "```")
		level := len(line) - len(strings.TrimLeft(line, "#"))
		switch {
		case fence && block != "":
			now.blocks = append(now.blocks, block+line)
			block = ""
		case fence || block != "":
			block += line
		case level > 0:
			parts = append(parts, readmePart{level: level, title: strings.TrimSpace(line[level:])})
		default:
			now.prose += line
		}
	}
	return parts
}

var (
	linkTarget  = regexp.MustCompile(`\]\(([^)]+)\)|(?:src|srcset|href)="([^"]+)"`)
	plainNumber = regexp.MustCompile(`[0-9]+(?:[.,][0-9]+)*`)
	boldText    = regexp.MustCompile(`\*\*[^*]+\*\*`)
	// closesNothing is the end of bold text with a full width stop before the
	// mark and a letter after it. Markdown does not read that mark as a closing
	// one, so the page shows the asterisks.
	closesNothing = regexp.MustCompile(`^[。，：？！]\*\*[^\s\p{P}]`)
)

// sharedWithEnglish is what a part of a translation has to have in common with
// the English one, by kind.
func sharedWithEnglish(p readmePart) map[string]map[string]bool {
	shared := map[string]map[string]bool{"code": {}, "link": {}, "number": {}}
	text := strings.Join(strings.Fields(p.title+"\n"+p.prose), " ")
	for _, span := range codeSpan.FindAllString(text, -1) {
		shared["code"][span] = true
	}
	text = codeSpan.ReplaceAllString(text, " ")
	for _, m := range linkTarget.FindAllStringSubmatch(text, -1) {
		// A heading has another address in every language, and the row of
		// languages has a check of its own.
		if to := m[1] + m[2]; !strings.HasPrefix(to, "#") && !strings.HasPrefix(to, "README.") {
			shared["link"][to] = true
		}
	}
	text = htmlTag.ReplaceAllString(linkTarget.ReplaceAllString(text, "] "), " ")
	for _, n := range plainNumber.FindAllString(text, -1) {
		shared["number"][plainValue(n)] = true
	}
	return shared
}

// plainValue is a number written one way in every language: 10,000 in English
// is 10.000 in Spanish, and 0.9 is 0,9. Three digits after a mark are thousands,
// and any other count of them is what stands after the point.
func plainValue(n string) string {
	groups := strings.FieldsFunc(n, func(r rune) bool { return r == ',' || r == '.' })
	out := groups[0]
	for _, group := range groups[1:] {
		if len(group) != 3 {
			out += "."
		}
		out += group
	}
	return out
}

// readmeDrift names every place a translation parts from the English README.
func readmeDrift(english, translated string) []string {
	want, got := readmeParts(english), readmeParts(translated)
	if len(want) != len(got) {
		return []string{fmt.Sprintf("it has %d parts and README.md has %d", len(got), len(want))}
	}
	var out []string
	for i := range want {
		where := fmt.Sprintf("under %q, which is %q in README.md, ", got[i].title, want[i].title)
		if want[i].level != got[i].level {
			out = append(out, where+"the heading is of another level")
		}
		if !slices.Equal(want[i].blocks, got[i].blocks) {
			out = append(out, where+"an example is not the one of README.md, byte for byte")
		}
		mine, theirs := sharedWithEnglish(got[i]), sharedWithEnglish(want[i])
		for _, kind := range slices.Sorted(maps.Keys(theirs)) {
			for _, missing := range keysOnlyIn(theirs[kind], mine[kind]) {
				out = append(out, where+"the "+kind+" "+missing+" is missing")
			}
			for _, extra := range keysOnlyIn(mine[kind], theirs[kind]) {
				out = append(out, where+"the "+kind+" "+extra+" is not in README.md")
			}
		}
	}
	return out
}

// keysOnlyIn are the keys of one set the other does not hold, in order.
func keysOnlyIn(one, other map[string]bool) []string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(one)) {
		if !other[k] {
			out = append(out, k)
		}
	}
	return out
}

// anchorFaults names every link to a heading the same README does not have. A
// heading is turned into its anchor the way GitHub does it: small letters, the
// marks dropped, a hyphen for a space.
func anchorFaults(body string) []string {
	have := map[string]bool{}
	for _, p := range readmeParts(body) {
		have[strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-' || r == '_' || unicode.In(r, unicode.L, unicode.M, unicode.Nd):
				return unicode.ToLower(r)
			}
			return -1
		}, p.title)] = true
	}
	var out []string
	for _, m := range regexp.MustCompile(`\]\(#([^)]+)\)`).FindAllStringSubmatch(body, -1) {
		if !have[m[1]] {
			out = append(out, "a link leads to #"+m[1]+", and no heading here has that address")
		}
	}
	return out
}

// rowFaults says whether the README opens with the row of languages, its own
// one in bold and every other a link.
func rowFaults(body string, own readmeLanguage) []string {
	var names []string
	for _, l := range readmeLanguages {
		if l == own {
			names = append(names, "<b>"+l.name+"</b>")
			continue
		}
		names = append(names, `<a href="`+l.file+`">`+l.name+"</a>")
	}
	row := "<p align=\"center\">\n  " + strings.Join(names, " | ") + "\n</p>\n"
	if strings.HasPrefix(body, row) {
		return nil
	}
	return []string{"it does not open with the row of languages:\n" + row}
}

// readmeProseFaults holds a translation to the punctuation of the English one,
// and to bold text that GitHub shows as bold.
func readmeProseFaults(body, tag string) []string {
	var out []string
	for n, line := range markdownProse(body) {
		line = htmlTag.ReplaceAllString(line, "")
		if tag == "zh-Hans" {
			// Chinese is written with these marks and typed with them.
			line = strings.NewReplacer("“", "", "”", "").Replace(line)
		}
		for _, fault := range proseFaults(strings.ReplaceAll(line, "；", ";"), true) {
			out = append(out, fmt.Sprintf("line %d holds %s", n+1, fault))
		}
		for _, at := range boldText.FindAllStringIndex(line, -1) {
			_, last := utf8.DecodeLastRuneInString(line[:at[1]-len("**")])
			if closesNothing.MatchString(line[at[1]-len("**")-last:]) {
				out = append(out, fmt.Sprintf("line %d closes bold text after a full stop, and GitHub shows the asterisks - "+
					"put the stop outside", n+1))
			}
		}
	}
	return out
}

// labelFaults names every label of the window a translation does not quote the
// way the window shows it.
func labelFaults(t *testing.T, english, translated, tag string) []string {
	t.Helper()
	labels := map[string]map[string]string{}
	for _, l := range []string{"en", tag} {
		raw, err := os.ReadFile(filepath.Join(repoRoot(t), "internal", "gui", "text", "locale", l+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var said map[string]struct{ Other string }
		if err := json.Unmarshal(raw, &said); err != nil {
			t.Fatalf("%s.json does not parse: %v", l, err)
		}
		labels[l] = map[string]string{}
		for _, key := range quotedLabels {
			labels[l][key] = strings.TrimSuffix(said[key].Other, "...")
		}
	}
	english, translated = strings.Join(strings.Fields(english), " "), strings.Join(strings.Fields(translated), " ")
	var out []string
	for _, key := range quotedLabels {
		if labels["en"][key] == "" || !strings.Contains(english, labels["en"][key]) {
			t.Fatalf("README.md does not quote %s (%q) any more, so take it off quotedLabels", key, labels["en"][key])
		}
		if labels[tag][key] == "" {
			t.Fatalf("%s.json has no words for %s, so there is nothing to look for in the README", tag, key)
		}
		if !strings.Contains(translated, labels[tag][key]) {
			out = append(out, fmt.Sprintf("the window shows %q as %q in this language, and the README does not",
				labels["en"][key], labels[tag][key]))
		}
	}
	return out
}

// partsStillTranslated compares every English part with its hash at the time
// it was translated, and writes the hashes instead when it is asked to.
func partsStillTranslated(t *testing.T, english string) {
	t.Helper()
	now := partHashes(english)
	if parts := len(readmeParts(english)); len(now) != parts {
		t.Fatalf("README.md has %d parts and %d names for them, so two of them cannot be told apart", parts, len(now))
	}
	path := filepath.Join("testdata", "readme-parts.json")
	if os.Getenv(writeReadmeParts) == "1" {
		raw, err := json.MarshalIndent(now, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var translated map[string]string
	if err := json.Unmarshal(raw, &translated); err != nil {
		t.Fatalf("%s does not parse: %v", path, err)
	}
	for _, title := range partsChanged(now, translated) {
		t.Errorf("README.md says something else under %q than when it was translated.\nWhat to do: put the change into "+
			"every other README, then run this guard once with %s=1.", title, writeReadmeParts)
	}
	if len(partsChanged(partHashes(strings.Replace(english, "costs nothing", "costs a little", 1)), translated)) == 0 {
		t.Error("canary: a sentence changed in README.md alone passed as translated")
	}
}

// partHashes is a hash of the words of every part, by its heading.
func partHashes(english string) map[string]string {
	out := map[string]string{}
	for _, p := range readmeParts(english) {
		sum := sha256.Sum256([]byte(strings.Join(strings.Fields(p.prose), " ")))
		out[p.title] = hex.EncodeToString(sum[:6])
	}
	return out
}

// partsChanged are the headings whose part is not the one that was translated,
// the ones that came or went included.
func partsChanged(now, translated map[string]string) []string {
	var out []string
	for _, title := range slices.Sorted(maps.Keys(now)) {
		if now[title] != translated[title] {
			out = append(out, title)
		}
	}
	for _, title := range slices.Sorted(maps.Keys(translated)) {
		if now[title] == "" {
			out = append(out, title)
		}
	}
	return out
}
