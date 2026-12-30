package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/screens"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/legal"
)

// hits is a press of a key the whole window listens to.
func (w *visit) hits(keys string) {
	w.t.Helper()
	w.presses(keys)
	w.does(w.Settle())
}

// presses is the same before the window took in anything that was done beside it.
func (w *visit) presses(keys string) {
	w.t.Helper()
	all := w.app.Keys()
	at := slices.IndexFunc(all, func(k screens.Key) bool { return k.Keys == keys })
	if at < 0 {
		w.t.Fatalf("the window does not listen to %s", keys)
	}
	all[at].Do()
}

// TestHelpIsAboutTheScreenSomebodyIsOn presses F1 where a person can be, and once more
// to get back to what they were doing.
func TestHelpIsAboutTheScreenSomebodyIsOn(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 860, 1})
	// begins is the first sentence of a topic.
	begins := func(id help.ID) string {
		topics := help.Topics(nil)
		first := topics[slices.IndexFunc(topics, func(t help.Topic) bool { return t.ID == id })].Parts[0]
		if len(first.Steps) > 0 {
			return first.Steps[0]
		}
		return first.Names[0].Says
	}
	about := func(id help.ID) {
		t.Helper()
		w.sees(words.HelpBody, true)
		for _, other := range []help.ID{help.First, help.Create, help.Results} {
			w.sees(begins(other), other == id)
		}
	}
	w.hits(words.KeyHelp)
	about(help.First)
	w.hits(words.KeyHelp)
	w.sees(words.GalleryTitle, true)

	w.picks(catalog.Of("txt"))
	w.does(w.Type(howMany, "37"))
	w.hits(words.KeyHelp)
	about(help.Create)
	w.hits(words.KeyHelp)
	w.sees("37", true)

	w.does(w.Press(words.PlaceResults))
	w.does(w.Press(words.PlaceHelp))
	about(help.Results)
	// Another topic is a page of the same screen, so the way back is the same.
	w.does(w.Press("Keyboard"))
	w.does(w.Reach("scroll-help", "Moving around"))
	w.hits(words.KeyHelp)
	w.sees(words.NoFilesYet, true)
}

// TestTheHelpSaysWhatItPromises reads the topics a person may look for one day: each key
// of the window, whose the generated files are, and what others made.
func TestTheHelpSaysWhatItPromises(t *testing.T) {
	w := newVisit(t, t.TempDir(), size{1360, 1700, 1})
	w.hits(words.KeyHelp)
	w.does(w.Press("Keyboard"))
	for _, k := range w.app.Keys() {
		if k.Does == "" {
			t.Errorf("the key %s has no sentence in the help", k.Keys)
		}
		w.sees(k.Keys, true)
		w.sees(k.Does, true)
	}
	w.does(w.Press("This program"))
	w.sees("The files you generate are yours.", true)
	w.does(w.Press("link-" + words.PlaceGitHub))
	w.does(w.Press("link-" + words.PlaceDonate))
	if want := []string{text.RepositoryURL, text.SupportURL}; !slices.Equal(w.desk.opened, want) {
		t.Errorf("the buttons of the project open %v, and should open %v", w.desk.opened, want)
	}
	w.does(w.Press("Work of others"))
	items := legal.CarriedHere()
	if len(items) == 0 {
		t.Fatal("this build says it is made of nothing")
	}
	w.sees(items[0].Title()+", "+items[0].SPDX, true)
}

// TestEveryPageTheHelpOpensExists holds the addresses in the help to the pages of the
// site and the files of the project, because a renamed page would leave somebody who asks
// for help before an error.
func TestEveryPageTheHelpOpensExists(t *testing.T) {
	var pages []string
	for _, topic := range help.Topics(nil) {
		pages = append(pages, topic.Page)
		for _, p := range topic.Parts {
			for _, l := range p.Links {
				pages = append(pages, l.Page)
			}
		}
	}
	for _, page := range leadNowhere(t, pages) {
		t.Errorf("the help opens %s, and there is no such page", page)
	}
	// The canaries: a page the site does not have, a file the project does not have, and
	// a topic that was left without an address.
	planted := []string{help.Website + "/docs/no-such-page/", text.RepositoryURL + "/blob/main/NO-SUCH-FILE.md", ""}
	if got := leadNowhere(t, planted); len(got) != len(planted) {
		t.Fatalf("of three addresses that lead nowhere only %v are found", got)
	}
}

func leadNowhere(t *testing.T, pages []string) (lost []string) {
	t.Helper()
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "web", "content", "en", "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	var site struct {
		Pages []struct {
			Slug string `json:"slug"`
		} `json:"pages"`
	}
	if err := json.Unmarshal(raw, &site); err != nil || len(site.Pages) == 0 {
		t.Fatalf("the pages of the site cannot be read: %v", err)
	}
	there := []string{text.SupportURL, text.RepositoryURL}
	for _, p := range site.Pages {
		there = append(there, siteOrigin+"/"+p.Slug+"/")
	}
	for _, page := range pages {
		if file, ours := strings.CutPrefix(page, text.RepositoryURL+"/blob/main/"); ours {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); err != nil {
				lost = append(lost, page)
			}
			continue
		}
		if !slices.Contains(there, page) {
			lost = append(lost, page)
		}
	}
	return lost
}

// TestEveryTopicFitsTheWindow opens each topic in the smallest window, in the usual one
// and with large letters, and looks for what is cut off or lies on something else.
func TestEveryTopicFitsTheWindow(t *testing.T) {
	topics := help.Topics(nil)
	for _, s := range []size{{1080, 640, 1}, {1360, 860, 1}, {1080, 640, 1.5}} {
		w := newVisit(t, t.TempDir(), s)
		w.hits(words.KeyHelp)
		for _, topic := range topics {
			w.does(w.Reach("scroll-all-topics", topic.Name+", "+topic.Note))
			w.does(w.Press(topic.Name + ", " + topic.Note))
			for _, said := range outOfPlace(w.Tree(), s) {
				t.Errorf("%s, window of %v: %s", topic.ID, s, said)
			}
		}
	}
	theLookNoticesWhatIsOutOfPlace(t)
}
