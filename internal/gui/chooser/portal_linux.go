//go:build linux && !android

package chooser

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// The client is written here on godbus rather than taken from the toolkit's
// own, github.com/rymdport/portal, which carries a file chooser too. Read at
// v0.4.2 in QA Data Generator (DEC-351 there), it does two things a chooser
// cannot afford: it decodes the address it is answered with as a query rather
// than a path, so a plus in the name of a file comes back as a space and
// names a file that is not there, and it takes the first signal the shared
// connection to the bus delivers as the answer, of any kind and from anybody,
// so the desktop changing its colours while the chooser is open ends the
// question with an error. So the question is asked on a connection of its
// own, listening for the one answer to the one request it made, and the
// address is read as the path it is.
//
// The session bus is a socket of this computer, not a network, and the
// toolkit talks to it already for the desktop's colours and for opening
// addresses (D16, docs/SYSTEM-CHOOSER-2026-12-14.md).

// x11Parent names an X11 window the way the portal reads it, and no window as
// nothing.
func x11Parent(window uintptr) string {
	if window == 0 {
		return ""
	}
	return "x11:" + strconv.FormatUint(uint64(window), 16)
}

// The names of the portal, its chooser and the request a question becomes,
// from the documentation of xdg-desktop-portal.
const (
	portalName       = "org.freedesktop.portal.Desktop"
	portalPath       = "/org/freedesktop/portal/desktop"
	propertiesGet    = "org.freedesktop.DBus.Properties.Get"
	chooserInterface = "org.freedesktop.portal.FileChooser"
	openFile         = "org.freedesktop.portal.FileChooser.OpenFile"
	requestInterface = "org.freedesktop.portal.Request"
	responseMember   = "Response"
	responseSignal   = "org.freedesktop.portal.Request.Response"
	requestClose     = "org.freedesktop.portal.Request.Close"
)

// folderVersion is the first version of the chooser that can choose a folder.
// An older one would show files where a folder was asked for.
const folderVersion = 3

// The answers a request ends with. Anything else is the portal ending it
// without a person.
const (
	responseChosen    = 0
	responseCancelled = 1
)

// globPattern is the kind of rule a pattern such as *.yaml is.
const globPattern = 0

// signalRoom is how many signals may wait for the loop reading them. The
// connection is this question's own, so few arrive, and one more than the loop
// takes in a turn waits in a goroutine of the bus rather than being lost.
const signalRoom = 8

// closeWait is how long closing the chooser of a question a person stopped may
// take, and how long a portal still starting is waited for to say which
// request it made. A portal slower than that has nothing on the screen worth
// waiting for.
const closeWait = 2 * time.Second

// Ask puts one question to the portal and waits for its answer, or for asked
// to end, which is the person stopping choosing in the window and closes the
// chooser.
//
// It blocks: starting a portal that is not running yet can take seconds, and
// the answer comes when a person gives it. So it is called off the thread
// that draws.
func Ask(asked context.Context, question Question) Answer {
	// A connection of its own, never the shared one, so the only signals on
	// it are the ones this question asked for and closing it ends nothing
	// the toolkit is listening to. Without autostart, because starting a bus
	// would start a program, which this window does not do.
	bus, err := dbus.SessionBusPrivateNoAutoStartup()
	if err != nil {
		return Answer{Outcome: Unanswered}
	}
	defer func() { _ = bus.Close() }()
	if bus.Auth(nil) != nil || bus.Hello() != nil {
		return Answer{Outcome: Unanswered}
	}
	portal := bus.Object(portalName, portalPath)
	var version dbus.Variant
	if err := portal.CallWithContext(asked, propertiesGet, 0, chooserInterface, "version").Store(&version); err != nil {
		return notShown(asked)
	}
	if number, _ := version.Value().(uint32); question.Kind == Folder && number < folderVersion {
		return Answer{Outcome: Unanswered}
	}
	// Listening starts before the question is put, so an answer cannot
	// arrive in between and be missed.
	responses := make(chan *dbus.Signal, signalRoom)
	bus.Signal(responses)
	if bus.AddMatchSignal(dbus.WithMatchInterface(requestInterface), dbus.WithMatchMember(responseMember)) != nil {
		return Answer{Outcome: Unanswered}
	}
	// The question is put without waiting on it, because a person who stops
	// choosing before the portal has said which request it made still has a
	// chooser coming, and closing it needs that request.
	call := portal.Go(openFile, 0, make(chan *dbus.Call, 1), x11Parent(question.Parent), question.Title, optionsOf(question))
	var request dbus.ObjectPath
	select {
	case <-call.Done:
		if call.Err != nil || call.Store(&request) != nil {
			return Answer{Outcome: Unanswered}
		}
	case <-asked.Done():
		select {
		case <-call.Done:
			if call.Err == nil && call.Store(&request) == nil {
				closeTheChooser(bus, request)
			}
		case <-time.After(closeWait):
			// A portal this slow is still starting. The connection closes
			// on the way out, and a portal drops the requests of a caller
			// that is gone (measured with the GTK portal in QA Data
			// Generator on 2026-12-02).
		}
		return Answer{}
	}
	for {
		select {
		case <-asked.Done():
			closeTheChooser(bus, request)
			return Answer{}
		case signal, open := <-responses:
			if !open {
				return Answer{Outcome: Unanswered}
			}
			if signal.Path == request && signal.Name == responseSignal {
				return answerOf(signal.Body)
			}
		}
	}
}

// notShown is what a question that failed before the chooser appeared ends
// with: nothing, when the person stopped choosing meanwhile, and Unanswered
// otherwise.
func notShown(asked context.Context) Answer {
	if asked.Err() != nil {
		return Answer{}
	}
	return Answer{Outcome: Unanswered}
}

// closeTheChooser closes the chooser of a request a person stopped. Its
// complaint is not heard, because a request that cannot be closed has ended
// already and left nothing on the screen.
func closeTheChooser(bus *dbus.Conn, request dbus.ObjectPath) {
	closing, done := context.WithTimeout(context.Background(), closeWait)
	defer done()
	_ = bus.Object(portalName, request).CallWithContext(closing, requestClose, 0).Err
}

// optionsOf is the options a question is put with.
//
// A folder is offered no kinds, since the portal shows only folders then.
// The folder to start in is given only when it is there, because a chooser
// told to start in a folder that is not there starts nowhere sensible.
func optionsOf(question Question) map[string]dbus.Variant {
	options := map[string]dbus.Variant{"modal": dbus.MakeVariant(true)}
	if info, err := os.Stat(question.In); err == nil && info.IsDir() {
		// The portal takes the folder as bytes ending in a zero, since a
		// name on Linux need not be text.
		options["current_folder"] = dbus.MakeVariant(append([]byte(question.In), 0))
	}
	if question.Kind == Folder {
		options["directory"] = dbus.MakeVariant(true)
		return options
	}
	if kinds := filtersOf(question.Sorts, question.Everything); len(kinds) > 0 {
		options["filters"] = dbus.MakeVariant(kinds)
		options["current_filter"] = dbus.MakeVariant(kinds[0])
	}
	return options
}

// filter is one kind of file the way the portal reads it: a name and the rules
// a file matches by. The order of the fields is the order on the bus.
type filter struct {
	Name  string
	Rules []rule
}

type rule struct {
	Kind    uint32
	Pattern string
}

// filtersOf is the kinds of file offered, and every file after them.
//
// The portal matches a pattern by case, where a name ending in .YAML is as
// much a recipe as one ending in .yaml, so each pattern is offered in both. A
// name mixing the two is reached under every file.
func filtersOf(sorts []Sort, everything string) []filter {
	if len(sorts) == 0 {
		return nil
	}
	kinds := make([]filter, 0, len(sorts)+1)
	for _, sort := range sorts {
		rules := make([]rule, 0, 2*len(sort.Patterns))
		for _, pattern := range sort.Patterns {
			rules = append(rules, rule{Kind: globPattern, Pattern: strings.ToLower(pattern)},
				rule{Kind: globPattern, Pattern: strings.ToUpper(pattern)})
		}
		kinds = append(kinds, filter{Name: sort.Name, Rules: rules})
	}
	return append(kinds, filter{Name: everything, Rules: []rule{{Kind: globPattern, Pattern: "*"}}})
}

// answerOf reads the answer a request ended with: its status and what was
// chosen. A body of any other shape is the portal not answering as documented.
func answerOf(body []any) Answer {
	if len(body) != 2 {
		return Answer{Outcome: Unanswered}
	}
	status, isStatus := body[0].(uint32)
	results, isResults := body[1].(map[string]dbus.Variant)
	if !isStatus || !isResults {
		return Answer{Outcome: Unanswered}
	}
	switch status {
	case responseChosen:
		addresses, _ := results["uris"].Value().([]string)
		if len(addresses) == 0 {
			return Answer{}
		}
		if path, onDisk := pathOf(addresses[0]); onDisk {
			return Answer{Path: path}
		}
		return Answer{Path: addresses[0], Outcome: Elsewhere}
	case responseCancelled:
		return Answer{}
	default:
		return Answer{Outcome: Unanswered}
	}
}

// pathOf is the path a file address names on this computer, and whether it
// names one.
//
// The address is read as an address, so %2B is a plus and a plus stays one,
// where reading it as a query would turn a plus into a space. An address with
// a host other than this computer, or another scheme, is a place the portal
// could not hand over as a file.
func pathOf(address string) (string, bool) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "file" || (parsed.Host != "" && parsed.Host != "localhost") ||
		!filepath.IsAbs(parsed.Path) {
		return "", false
	}
	return filepath.Clean(parsed.Path), true
}
