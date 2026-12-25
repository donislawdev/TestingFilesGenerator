package guard

// What the WinGet and Chocolatey packages say about the program.
//
// The texts stood unchanged from 0.4.0 to 0.7.0 while the program doubled its
// formats and learned to break files, send them to an API and talk to an
// assistant - nothing compared them with it. The counts are compared here. The
// limits are the feeds' own: the manifest schema of WinGet 1.28.0 and the rules
// of Chocolatey's package validator, both read on 2026-12-25. A text over one of
// them would be found by the moderation, days after the release.

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// packageText is what one feed shows about one package.
type packageText struct {
	short, long string
	tags        []string
	window      bool
}

// feedLimits are what a feed refuses. A zero is a limit the feed does not have.
type feedLimits struct {
	short, long, leastLong, tags, tag int
}

var (
	wingetLimits     = feedLimits{short: 256, long: 10000, leastLong: 3, tags: 16, tag: 40}
	chocolateyLimits = feedLimits{long: 4000, leastLong: 30}
)

// refusedTags are words Chocolatey refuses in a tag (CPMR0014, 0048, 0067).
var refusedTags = regexp.MustCompile(`(?i),|chocolatey|notsilent`)

func TestThePackageTextsAreTrueAndFitTheFeeds(t *testing.T) {
	files := renderedPackages(t)
	formats, languages := len(format.All()), len(text.Languages())
	for _, pkg := range []struct {
		file   string
		read   func(string) packageText
		limits feedLimits
		window bool
	}{
		{windowWinget + ".locale.en-US.yaml", wingetText, wingetLimits, true},
		{cliWinget + ".locale.en-US.yaml", wingetText, wingetLimits, false},
		{windowChoco + "testing-files-generator.nuspec", chocolateyText, chocolateyLimits, true},
		{cliChoco + "testing-files-generator-cli.nuspec", chocolateyText, chocolateyLimits, false},
	} {
		said := pkg.read(files[pkg.file])
		said.window = pkg.window
		for _, fault := range packageTextFaults(said, pkg.limits, formats, languages) {
			t.Errorf("%s: %s", pkg.file, fault)
		}
	}

	// The canary: every fault this looks for, in one package.
	wrong := packageText{
		short: "46000 formats" + strings.Repeat(" more", 60), long: "1 languages" + strings.Repeat(" more", 3000),
		tags: append(slices.Repeat([]string{"qa"}, 17), strings.Repeat("x", 41), "chocolatey"), window: true,
	}
	if got := packageTextFaults(wrong, wingetLimits, formats, languages); len(got) != 9 {
		t.Errorf("the check named %d faults of a package with nine: %q", len(got), got)
	}
}

// packageTextFaults is everything wrong with the text of one package.
func packageTextFaults(p packageText, limits feedLimits, formats, languages int) []string {
	var faults []string
	bad := func(wrong bool, say string, args ...any) {
		if wrong {
			faults = append(faults, fmt.Sprintf(say, args...))
		}
	}
	bad(!countsAgree(p.short, "formats", formats), "the short text does not say %d formats: %q", formats, p.short)
	bad(!countsAgree(p.long, "formats", formats), "the description does not say %d formats", formats)
	bad(p.window && !countsAgree(p.long, "languages", languages), "the description does not say %d languages", languages)
	bad(limits.short > 0 && utf8.RuneCountInString(p.short) > limits.short, "the short text is over %d characters", limits.short)
	size := utf8.RuneCountInString(p.long)
	bad(size < limits.leastLong || size > limits.long, "the description has %d characters, and the feed takes %d to %d", size, limits.leastLong, limits.long)
	bad(len(p.tags) == 0 || limits.tags > 0 && len(p.tags) > limits.tags, "%d tags, and the feed takes 1 to %d", len(p.tags), limits.tags)
	bad(len(slices.Compact(slices.Sorted(slices.Values(p.tags)))) != len(p.tags), "a tag stands twice: %q", p.tags)
	for _, tag := range p.tags {
		bad(limits.tag > 0 && len(tag) > limits.tag, "the tag %q is over %d characters", tag, limits.tag)
		bad(refusedTags.MatchString(tag), "the tag %q is one Chocolatey refuses", tag)
	}
	return faults
}

// countsAgree says whether text counts these things at least once, and never
// with another number.
func countsAgree(said, what string, want int) bool {
	counts := regexp.MustCompile(`\b(\d+) `+what+`\b`).FindAllStringSubmatch(said, -1)
	return len(counts) > 0 && !slices.ContainsFunc(counts, func(c []string) bool { return c[1] != strconv.Itoa(want) })
}

func wingetText(file string) packageText {
	return packageText{
		short: between(file, "\nShortDescription: ", "\n"),
		long:  strings.ReplaceAll(between(file, "\nDescription: |-\n", "\nMoniker: "), "\n  ", "\n"),
		tags:  strings.Fields(strings.ReplaceAll(between(file, "\nTags:\n", "\nReleaseNotesUrl: "), "- ", "")),
	}
}

func chocolateyText(file string) packageText {
	return packageText{
		short: between(file, "<summary>", "</summary>"),
		long:  between(file, "<description><![CDATA[\n", "\n]]></description>"),
		tags:  strings.Fields(between(file, "<tags>", "</tags>")),
	}
}

// between is the text after one mark and before the next, or nothing when either
// is missing.
func between(file, from, to string) string {
	_, rest, found := strings.Cut(file, from)
	inside, _, closed := strings.Cut(rest, to)
	if !found || !closed {
		return ""
	}
	return inside
}
