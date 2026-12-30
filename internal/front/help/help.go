// Package help is what the program says about itself. A topic is data, so the window
// and any other face of the program show the same ones, each in its own way.
//
// It names the things on the screen by the constants that put them there, so a button
// with another name has that name here as well.
package help

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/legal"
	"github.com/donislawdev/TestingFilesGenerator/internal/version"
)

// Topic is one thing to read about.
type Topic struct {
	ID         ID
	Name, Note string
	Parts      []Part
	// Page is the address of the page that says more about it.
	Page string
}

// Part is a block of a topic: a title, and one of the ways to say what is under it.
type Part struct {
	Title string
	// Says are paragraphs, and Steps what to do, one thing after another.
	Says, Steps []string
	// Names are words from the screen with what they mean, and Keys are keys with
	// what they do.
	Names, Keys []Meaning
	// Links are pages that open in the browser.
	Links []Link
}

// Link is a page, and why somebody would open it.
type Link struct{ Name, Says, Page string }

// Meaning is a word or a key, and what a person has to know about it.
type Meaning struct{ Name, Says string }

// ID names a topic.
type ID string

// The topics, in the order of the list.
const (
	First    ID = "first"
	Create   ID = "create"
	Presets  ID = "presets"
	Tools    ID = "tools"
	Results  ID = "results"
	Tests    ID = "tests"
	Settings ID = "settings"
	Keyboard ID = "keyboard"
	About    ID = "about"
	Licences ID = "licences"
)

// Website is where the guide stands. Nothing here connects to it: the address goes to
// the browser when a person asks for it.
const Website = "https://testingfilesgenerator.donislawdev.com"

// guide is the page about this window.
const guide = Website + "/docs/desktop-app/"

// Notices is the page with every licence in full.
const Notices = legal.Repository + "/blob/main/THIRD-PARTY-NOTICES.md"

// Topics is all of them. keys are the keys this face of the program listens to.
func Topics(keys []Meaning) []Topic {
	return []Topic{
		{ID: First, Name: "First steps", Note: "From a format to a test", Page: guide, Parts: firstSteps()},
		{ID: Create, Name: "Creating files", Note: "Sizes, damage, sets", Page: Website + "/docs/format-settings/", Parts: creating()},
		{ID: Presets, Name: words.PlacePresets, Note: "Sets that are ready", Page: Website + "/presets/", Parts: readymade()},
		{ID: Tools, Name: words.PlaceTools, Note: "Files you already have", Page: Website + "/tools/", Parts: working()},
		{ID: Results, Name: words.PlaceResults, Note: "What each answer means", Page: Website + "/docs/manifest/", Parts: reading()},
		{ID: Tests, Name: "Files in your tests", Note: "Commands, pytest, npm", Page: Website + "/docs/test-frameworks/", Parts: testing()},
		{ID: Settings, Name: words.PlaceSettings, Note: "Look, memory, assistants", Page: guide, Parts: settling()},
		{ID: Keyboard, Name: "Keyboard", Note: "What each key does", Page: guide, Parts: []Part{{Title: "Keys that work everywhere", Keys: keys}, moving()}},
		{ID: About, Name: "This program", Note: "Version and licence", Page: Website + "/docs/", Parts: about()},
		{ID: Licences, Name: "Work of others", Note: "Libraries, fonts, icons", Page: Notices},
	}
}

func firstSteps() []Part {
	return []Part{
		{Title: "Make your first files", Steps: []string{
			"Open " + words.PlaceCreate + " and choose a format, or type its name and press Enter. Set the size and how many files you need. The question mark beside a setting says what it does.",
			"Look at the bar at the bottom. It says how many files you will get, how large they are and which folder they go to. Press the button at its end to create them.",
			"Open " + words.PlaceResults + ". For every file it says what your system should do: accept it, reject it or clean it first. Give the files to your system and see whether it does.",
		}},
		{Title: "Words you will meet", Names: []Meaning{
			{"Manifest", "A list saved beside the files, called manifest.json. It holds the size, the checksum and the expected answer of every file, so a test can read it. A second run in the same folder saves a list of its own, called manifest-2.json."},
			{"Seed", "A number that decides what is inside the files. The same settings with the same seed always make the same files."},
			{"Set", "All the files you create at once. It can hold several formats, and they share one manifest."},
		}},
	}
}

func creating() []Part {
	return []Part{
		{Title: "Sizes", Names: []Meaning{
			{text.SizeWayExact(), "Every file has exactly this many bytes. A size that a format cannot have is refused, with the smallest one that works. It is never rounded."},
			{text.SizeWayRange(), "Every file gets a size between two values. The same seed gives the same sizes."},
			{text.SizeWayBoundary(), "Three files: one byte under a limit, exactly at it, and one byte over it. Use it to check the largest file your system allows."},
		}},
		{Title: "What else you can set", Names: []Meaning{
			{words.Damage, words.DamageHelp},
			{words.GroupExpected, "Say yourself what your system should do with these files, and why. It is saved in the manifest."},
			{words.AddFormat, "Puts more formats into one set. They are created together and go to the same folder."},
			{words.EveryTitle, "Gives all the formats of a set the same size, number of files or damage in one step. It is there once a set has two formats."},
		}},
		{Title: "When the folder already holds a run", Names: []Meaning{
			{words.KeepBoth, "The new files get a number in their names. Nothing that is there changes."},
			{words.ReplaceLast, "The files of the last run are deleted first, and the new ones take their place. If one of them was changed since, nothing is deleted or created."},
		}},
		{Title: "Keep a set for later", Names: []Meaning{
			{words.SaveSet, "Writes the settings on the screen to a file. The files you made are not in it, and it makes the same ones again. The command line reads it as a recipe, so your build can use it too."},
			{words.OpenSet, "Puts a saved set in place of the one on the screen, and " + words.Undo + " brings yours back. It opens recipes you wrote yourself as well. Comments in them are not kept when you save over them."},
			{words.StartWithLast, "Turn this on in " + words.PlaceSettings + ", and the window opens with the set you had when you closed it."},
		}},
		{Title: words.Favorites, Says: []string{"Press the star on a format to add it to " + words.Favorites + ". They stay there after you close the window."}},
	}
}

func readymade() []Part {
	return []Part{
		{Title: "What a preset is", Says: []string{
			"A set of files somebody has already thought through, for one question about your system, such as whether an upload form keeps to its limit.",
			"Each file comes with the answer your system should give, the same as for files you put together yourself.",
		}},
		{Title: "Use one", Steps: []string{
			"Open " + words.PlacePresets + " and pick a set. The question under its name says what it checks.",
			"Under " + words.FitTitle + " put in the limits of your own system. A box you leave alone keeps an example value, and the window tells you when that matters.",
			"Press the button at the bottom, then give the files to your system and compare what it does with " + words.PlaceResults + ".",
		}},
		{Title: "Make it your own", Names: []Meaning{
			{words.ToCreate, "Starts a set with this preset in " + words.PlaceCreate + ". Add files of other formats beside it there."},
			{words.EachFile, "Is on that screen. It puts the files of the preset into your set, so you can change or remove them. Files that are all alike stay together as one part."},
		}},
	}
}

func working() []Part {
	return []Part{
		{Title: "What a tool is", Says: []string{
			"A job on files you already have, such as checking whether an archive is safe to unpack. A tool never changes the files you give it. One that writes adds new files, and the line at the bottom says where before you start it.",
		}},
		{Title: "Use one", Steps: []string{
			"Open " + words.PlaceTools + " and pick one. The column beside it says what it shows you.",
			"Choose the file or the folder, or paste its path. A box for several paths takes one on each line.",
			"Press the button at the bottom. The answer takes the place of the form, and " + words.BackToForm + " leads back to it.",
		}},
		{Title: "While it works", Says: []string{
			"A tool runs beside everything else, so you can create files meanwhile. One tool works at a time.",
			"The answer stays until you start the same tool again or close the window. " + words.CopyAll + " takes the whole of it, with every path in full.",
		}},
	}
}

func reading() []Part {
	return []Part{
		{Title: "What your system should do", Names: []Meaning{
			{words.Accept, "The file is correct, so your system should take it."},
			{words.Reject, "The file is damaged, or you marked it as one to turn away. Your system should refuse it with a clear message, and not with a server error."},
			{words.Sanitize, "Your system may take the file, but should first remove or neutralize what is unsafe in it."},
			{words.Decides, "The right answer depends on what your system allows. Choose it yourself under " + words.GroupExpected + " before you create the files."},
		}},
		{Title: "The files on your disk", Says: []string{
			"This list holds the runs since you opened the window. The files themselves stay in their folders, with the manifest beside them, until you delete them.",
			"Deleting removes only the files a run created. A file you changed after the run stays.",
			"Replacing a run is stricter, because the new files need its names. If you changed one of its files, nothing is deleted or created.",
		}},
	}
}

func testing() []Part {
	return []Part{
		{Title: "The same files without this window", Steps: []string{
			"Set up the files in " + words.PlaceCreate + " and press " + text.ButtonCopyCommand() + ".",
			"Paste the command into a terminal, a script or CI. It creates the same files.",
		}, Says: []string{"The command belongs to tfg, the command line program of this project. It is a separate download."}},
		{Title: "Ready for test frameworks", Names: []Meaning{
			{"pytest", "pip install testing-files-generator"},
			{"Playwright, Vitest", "npm install --save-dev testing-files-generator"},
		}, Says: []string{"Both packages bring tfg with them and give your test every file with the answer it should get."}},
	}
}

func settling() []Part {
	return []Part{
		{Title: "How the window looks", Names: []Meaning{
			{words.ThemeTitle, "The colors of this window. " + words.SameAsSystem + " changes them when your computer goes from light to dark."},
			{words.InterfaceSize, "Everything in this window becomes larger or smaller: text, buttons and pictures."},
			{words.TextSize, "Only the text becomes larger, and the rows that hold it."},
		}},
		{Title: text.SectionMemory(), Says: []string{text.PreferencesMemoryScope()}},
		{Title: text.SectionAssistants(), Says: []string{text.AssistantsScope(), text.AssistantsPrivacy()}, Steps: []string{
			"Turn on what you want to allow, and add a folder made for test files.",
			"Choose your assistant under " + words.SetUpTitle + " and press " + text.ButtonCopySetup() + ".",
			"Do what the sentence under the button says, then ask your assistant for test files.",
		}},
		{Title: text.SectionRemembered(), Says: []string{words.RememberedBody, words.ForgetBody}},
	}
}

func moving() Part {
	return Part{Title: "Moving around", Keys: []Meaning{
		{"Tab", "Goes to the next button or field. Shift+Tab goes back."},
		{"Space, Enter", "Presses the button you are on."},
		{"A letter, a digit", "Goes to the search box, on a screen that has one. Enter then picks the format with " + words.KeyEnter + " on it."},
		{"Arrows", "Move through a list, a group of buttons and the formats."},
		{words.KeyFavorite, "Adds the format you are on to " + words.Favorites + ", or takes it out."},
	}}
}

func about() []Part {
	notice := text.LicenceParagraphs(text.Licence(version.LicenceNotice))
	return []Part{
		{Title: text.HeadingAbout(version.Version), Says: []string{text.AboutTagline(), "It works on this computer alone. It sends nothing anywhere, and a page of the website opens in your browser only when you press a button that says so.",
			"It counts the days you use it on, to ask you for support once. The count stays in a file on this computer."}},
		{Title: "The project", Links: []Link{
			{words.PlaceGitHub, text.DetailGitHub(), text.RepositoryURL},
			{words.PlaceDonate, text.DetailDonate(), text.SupportURL},
		}},
		{Title: text.SectionLicence(), Says: flowing(notice)},
	}
}

// flowing is a text for a terminal as paragraphs that break where the screen ends.
func flowing(paragraphs []string) []string {
	out := make([]string, 0, len(paragraphs))
	for i, p := range paragraphs {
		if i == 0 {
			// The first is the name and the copyright line, and the name is said already.
			_, p, _ = strings.Cut(p, "\n")
		}
		out = append(out, strings.Join(strings.Fields(p), " "))
	}
	return out
}
