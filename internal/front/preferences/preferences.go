// Package preferences is the settings of the program as cards of a form, for every face of
// it that has a screen. What a setting does is said here once, and what draws it is the
// business of the screen.
package preferences

import (
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// The addresses of the settings.
const (
	KeyWhole      = "interface-size"
	KeyText       = "text-size"
	KeyMemory     = "memory"
	KeyMemorySize = "memory-size"
	KeyRead       = "assistants-read"
	KeyAct        = "assistants-act"
	KeyResume     = "start-with-last-set"
)

// The cards they stand on.
const (
	CardSizes      = "sizes"
	CardMemory     = "memory"
	CardAssistants = "assistants"
	CardRemembered = "remembered"
)

// Sizes is how large the window and its letters are. offered are the sizes that fit on the
// screen, and beyond says that there are larger ones that do not.
func Sizes(look kept.Look, offered []int, beyond bool, letters []int, system int) page.Card {
	most := offered[len(offered)-1]
	worn := strconv.Itoa(min(look.Whole, most))
	if !beyond {
		most = 0
	}
	whole := page.Field{At: KeyWhole, Name: words.InterfaceSize, Help: words.InterfaceSizeHelp(most), Kind: page.Choice, Value: worn}
	for _, n := range offered {
		whole.Options = append(whole.Options, page.Option{Value: strconv.Itoa(n), Label: words.Percent(n)})
	}
	text := page.Field{At: KeyText, Name: words.TextSize, Help: words.TextSizeHelp, Kind: page.Choice, Value: strconv.Itoa(look.Text),
		Options: []page.Option{{Value: "0", Label: words.AsSystem(system)}}}
	for _, n := range letters {
		text.Options = append(text.Options, page.Option{Value: strconv.Itoa(n), Label: words.Percent(n)})
	}
	return page.Card{ID: CardSizes, Title: words.SizeTitle, Groups: []page.Group{{Fields: []page.Field{whole, text}}}}
}

// Remembered is what the window keeps for its next start, with the choice to keep the set on
// the screen as well.
func Remembered(resume bool) page.Card {
	again := page.Field{At: KeyResume, Name: words.StartWithLast, Help: words.StartWithLastHelp, Kind: page.Switch, Value: onOff(resume)}
	says := words.RememberedBody
	if resume {
		says = words.RememberedSet
	}
	return page.Card{ID: CardRemembered, Title: text.SectionRemembered(), Says: says, Groups: []page.Group{{Fields: []page.Field{again}}}}
}

// The ways to say how much memory a run may take.
const (
	wayAuto = "auto"
	wayOwn  = "own"
	wayOff  = "off"
)

// Memory is the choice of how much memory a run may take, while a person makes it. A size
// that is half typed is held here, and the runs use Automatic until it is one.
type Memory struct {
	way, typed string
	// machine is what Automatic comes to on this computer.
	machine core.MemoryLimits
}

// NewMemory is that choice as it was made before. machine tells how much memory the
// computer has.
func NewMemory(chosen core.Memory, machine func() (int64, error)) *Memory {
	m := &Memory{way: wayAuto, machine: core.Memory{}.On(machine)}
	switch {
	case chosen.IsOff():
		m.way = wayOff
	case !chosen.IsAuto():
		m.way, m.typed = wayOwn, chosen.String()
	}
	return m
}

// Put takes in a new value of one of its fields.
func (m *Memory) Put(at, value string) {
	if at == KeyMemory {
		m.way = value
		return
	}
	m.typed = value
}

// Limit is what the runs may take.
func (m *Memory) Limit() core.Memory {
	switch m.way {
	case wayOff:
		return core.MemoryOff()
	case wayOwn:
		if size, err := core.ParseMemorySize(m.typed); err == nil {
			return size
		}
	}
	return core.Memory{}
}

// Card is the choice on the screen.
func (m *Memory) Card() page.Card {
	way := page.Field{At: KeyMemory, Name: text.FieldMemoryWay(), Help: text.PreferencesMemoryScope(), Kind: page.Few, Value: m.way, Shapes: true,
		Options: []page.Option{{Value: wayAuto, Label: text.MemoryWayAuto()}, {Value: wayOwn, Label: text.MemoryWayCustom()}, {Value: wayOff, Label: text.MemoryWayOff()}}}
	fields := []page.Field{way}
	if m.way == wayOwn {
		fields = append(fields, m.size())
	}
	return page.Card{ID: CardMemory, Title: text.SectionMemory(), Says: m.says(), Groups: []page.Group{{Fields: fields}}}
}

func (m *Memory) size() page.Field {
	f := page.Field{At: KeyMemorySize, Name: text.FieldMemorySize(), Help: words.MemorySizeHelp, Kind: page.Number, Value: m.typed, Empty: text.HintMemorySize()}
	size, err := core.ParseMemorySize(m.typed)
	switch {
	case m.typed == "":
	case err != nil:
		f.Problem = words.Sentence(core.ShownText(text.Refusal(err, text.FieldMemorySize())))
	default:
		// Somebody who writes 8 and means 8 GB sees here what it is taken for.
		f.Beside = text.HumanBytes(size.Bytes())
	}
	return f
}

func (m *Memory) says() string {
	switch {
	case m.way == wayOff:
		return text.MemoryOffIs()
	case m.way == wayOwn:
		return words.MemoryOwnSays
	case m.machine.Unknown != nil:
		return text.MemoryAutoUnknown(text.HumanBytes(m.machine.Run))
	}
	return text.MemoryAutoIs(text.HumanBytes(m.machine.Run))
}
