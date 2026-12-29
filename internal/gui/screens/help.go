package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	guide "github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/legal"
)

// help is the screen that explains the others.
type help struct {
	quiet
	app *App
	at  guide.ID
	// from is the screen a person came from.
	from string
}

const (
	listTopics   = "topics"
	columnTopics = "all-topics"
	scrollHelp   = "help"
	listBuilt    = "built"
)

// open shows the topic of the screen a person is on.
func (h *help) open() {
	if h.app.at == words.PlaceHelp {
		return
	}
	h.from, h.at = h.app.at, h.app.open().topic()
	kit.ToTop(scrollHelp)
	h.app.Go(words.PlaceHelp)
}

// toggle is the key: it opens the help, and leads back out of it.
func (h *help) toggle() {
	if h.app.at == words.PlaceHelp {
		h.app.Go(h.from)
		return
	}
	h.open()
}

func (h *help) topic() guide.ID { return h.at }

func (h *help) show(at guide.ID) {
	h.at = at
	kit.ToTop(scrollHelp)
	h.app.again()
}

func (h *help) screen() kit.Element {
	topics := guide.Topics(h.keys())
	rows := make([]kit.Item, len(topics))
	open := topics[0]
	for i, t := range topics {
		rows[i] = kit.Item{Icon: pictures[t.ID], Title: t.Name, Note: t.Note, Chosen: t.ID == h.at}
		if t.ID == h.at {
			open = t
		}
	}
	more := kit.Button(kit.Press{Word: words.ReadMore, Icon: "open-in-new", Tip: words.TipReadMore(open.Page), Do: h.opens(open.Page)})
	return kit.Screen(kit.Heading(words.HelpTitle, words.HelpBody, more), kit.BesideList(
		kit.SetColumn(columnTopics, kit.Items(listTopics, kit.Marks, len(rows), rows, func(at int) { h.show(topics[at].ID) })).Narrow(), h.page(open)))
}

// pictures are the marks of the topics.
var pictures = map[guide.ID]string{
	guide.First: "formats/play", guide.Create: iconMake, guide.Presets: "grid", guide.Tools: "build", guide.Results: "history", guide.Tests: "formats/terminal",
	guide.Settings: "settings", guide.Keyboard: "keyboard", guide.About: "info", guide.Licences: "heart",
}

func (h *help) opens(address string) func() { return func() { h.app.sys.Open(address) } }

// keys are the keys of the window with what they do.
func (h *help) keys() []guide.Meaning {
	var all []guide.Meaning
	for _, k := range h.app.Keys() {
		all = append(all, guide.Meaning{Name: k.Keys, Says: k.Does})
	}
	return append(all, guide.Meaning{Name: words.KeyLarger, Says: words.DoesLarger},
		guide.Meaning{Name: words.SaysSmaller, Says: words.DoesSmaller}, guide.Meaning{Name: words.KeyUsual, Says: words.DoesUsual})
}

func (h *help) page(t guide.Topic) kit.Element {
	if t.ID == guide.Licences {
		return builtFrom(legal.CarriedHere())
	}
	cards := make([]kit.Element, len(t.Parts))
	for i, p := range t.Parts {
		cards[i] = kit.Card(h.part(p)...)
	}
	return kit.Page(scrollHelp, cards...)
}

func (h *help) part(p guide.Part) []kit.Element {
	in := []kit.Element{kit.Title(p.Title)}
	if len(p.Steps) > 0 {
		in = append(in, kit.Steps(p.Steps))
	}
	var beside []kit.Meaning
	for _, m := range p.Names {
		beside = append(beside, kit.Meaning{Of: kit.Word(m.Name), Says: m.Says})
	}
	for _, m := range p.Keys {
		beside = append(beside, kit.Meaning{Of: kit.Keycap(m.Name), Says: m.Says})
	}
	for _, l := range p.Links {
		beside = append(beside, kit.Meaning{Of: kit.Button(kit.Press{Word: l.Name, Name: "link-" + l.Name, Do: h.opens(l.Page)}), Says: l.Says})
	}
	if len(beside) > 0 {
		in = append(in, kit.Meanings(beside...))
	}
	for _, s := range p.Says {
		in = append(in, kit.Paragraph(s))
	}
	return in
}

// builtFrom lists what other people made and this program carries.
func builtFrom(items []legal.Item) kit.Element {
	columns := []kit.TableColumn{{Title: words.BuiltName, Width: kit.WidthName}, {Title: words.BuiltUnder, Width: kit.WidthTerms}, {Title: words.BuiltAuthor}}
	return kit.Column(kit.GapM, kit.Title(words.BuiltTitle), kit.Hint(words.BuiltBody),
		kit.Table(listBuilt, columns, len(items), func(i int) kit.TableRow {
			sheet := kit.Sheet{Symbol: "code", Kind: catalog.Data}
			if items[i].Embedded {
				sheet = kit.Sheet{Symbol: "text", Kind: catalog.Pictures}
			}
			return kit.TableRow{Sheet: sheet, Cells: []string{items[i].Title(), items[i].SPDX, items[i].Copyright}, MarkIn: -1}
		}, nil)).Fill()
}
