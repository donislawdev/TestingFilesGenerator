// This file holds the list of what the program does, as the home page shows it.
//
// The list exists twice, on the home page and at the top of the README, because
// those are the two pages people and search engines open first. The words live
// in the language files, the README is compared with the English ones by a
// guard, and the structured data of the home page (featureList) is written from
// the same entries. So a feature is added in one place and the other two turn
// red until they say it too.

package site

import "fmt"

// Feature is one line of the list. The order in the file is the order on the
// page: what a stranger would come for first stands first.
type Feature struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// featurePages is the page that says more about a feature. Only pages that
// exist in every language are here, so no card leads out of the language it is
// read in. A feature without one is a card without a link.
var featurePages = map[string]string{
	"exact-size": "exact-size",
	"formats":    "formats",
	"settings":   "formats",
	"damage":     "damage",
	"presets":    "presets",
	"assistants": "mcp",
	"api":        "tools",
	"limits":     "upload-tests",
	"outcome":    "docs",
	"names":      "presets",
	"recipe":     "docs",
	"ci":         "ci",
	"photos":     "tools",
	"own-files":  "tools",
}

// FeatureCard is a feature with the address of its page, or without one.
type FeatureCard struct {
	Feature
	URL string
}

// Features is the list in the language of the page.
func (v view) Features() ([]FeatureCard, error) {
	out := make([]FeatureCard, 0, len(v.Lang.Features))
	for _, f := range v.Lang.Features {
		url, err := featureURL(v.Lang, f.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, FeatureCard{Feature: f, URL: url})
	}
	return out, nil
}

// featureURL is the page of a feature, or nothing for a feature without one.
func featureURL(l Language, id string) (string, error) {
	key, ok := featurePages[id]
	if !ok {
		return "", nil
	}
	page, found := find(l, key)
	if !found {
		return "", fmt.Errorf("the feature %q leads to the page %q, and %s has no such page", id, key, l.Code)
	}
	return pageURL(l, page), nil
}

// expandedFeatures is the list with its numbers filled in.
func expandedFeatures(in []Feature, through func(string) string) []Feature {
	out := make([]Feature, len(in))
	for i, f := range in {
		out[i] = Feature{ID: f.ID, Title: through(f.Title), Text: through(f.Text)}
	}
	return out
}

// checkFeatures refuses a language that lists other features than the first
// one, or lists them in another order, or leaves one without words. A list one
// line short reads as a program that does less.
func checkFeatures(langs []Language) error {
	if len(langs) == 0 {
		return nil
	}
	for _, l := range langs {
		if err := sameFeatures(langs[0], l); err != nil {
			return err
		}
	}
	return nil
}

// sameFeatures compares the list of one language with the list of the first.
func sameFeatures(first, l Language) error {
	if len(l.Features) != len(first.Features) {
		return fmt.Errorf("%s lists %d features and %s lists %d", l.Code, len(l.Features), first.Code, len(first.Features))
	}
	for i, f := range l.Features {
		if f.ID != first.Features[i].ID {
			return fmt.Errorf("feature %d is %q in %s and %q in %s", i+1, f.ID, l.Code, first.Features[i].ID, first.Code)
		}
		if f.Title == "" || f.Text == "" {
			return fmt.Errorf("the feature %q has no title or no text in %s", f.ID, l.Code)
		}
	}
	return nil
}
