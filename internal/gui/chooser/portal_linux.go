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

// The client is written here on godbus rather than taken from
// github.com/rymdport/portal, which carries a file chooser too. Read at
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
// The session bus is a socket of this computer, not a network
// (D16, docs/SYSTEM-CHOOSER-2026-12-14.md).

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
	saveFile         = "org.freedesktop.portal.FileChooser.SaveFile"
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
	// another part of the window is listening to.
	address := sessionBus()
	if address == "" {
		return notShown(asked)
	}
	bus, err := dbus.Dial(address)
	if err != nil {
		return notShown(asked)
	}
	defer func() { _ = bus.Close() }()
	responses := make(chan *dbus.Signal, signalRoom)
	if !setUp(asked, bus, question.Kind, responses) {
		return notShown(asked)
	}
	request, made := requestOf(asked, bus, question)
	if !made {
		return notShown(asked)
	}
	return awaited(asked, bus, request, responses)
}

// sessionBus is the address of the session bus, cut to the sockets of this
// computer.
//
// The address comes from the desktop, and a bus may also be reached over TCP,
// which would be a connection out of this program (D16), or by starting a
// program (unixexec), which this window does not do. So only the unix entries
// are kept, and an address with none is no bus. With no address the socket a
// desktop keeps in the user's runtime folder is tried, where godbus looks too,
// and a bus is never started.
func sessionBus() string {
	address := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
	if address == "" || address == "autolaunch:" {
		address = "unix:path=" + dbus.EscapeBusAddressValue(filepath.Join(runtimeFolder(), "bus"))
	}
	var sockets []string
	for _, entry := range strings.Split(address, ";") {
		if strings.HasPrefix(entry, "unix:") {
			sockets = append(sockets, entry)
		}
	}
	return strings.Join(sockets, ";")
}

// runtimeFolder is the user's runtime folder, where the desktop says it is,
// and where systemd keeps it otherwise.
func runtimeFolder() string {
	if folder := os.Getenv("XDG_RUNTIME_DIR"); folder != "" {
		return folder
	}
	return "/run/user/" + strconv.Itoa(os.Getuid())
}

// setUp says who the connection is, asks whether the portal's chooser can
// answer a question of kind, and starts listening for answers, before the
// question is put, so an answer cannot arrive in between and be missed.
//
// Only the version is asked with asked. So a person who stops choosing
// meanwhile closes the connection, which ends whichever call is waiting on a
// bus that stopped answering, and the cover does not stay. Once the question
// is put, stopping closes the chooser instead, which needs the connection.
func setUp(asked context.Context, bus *dbus.Conn, kind Kind, responses chan *dbus.Signal) bool {
	unwatch := context.AfterFunc(asked, func() { _ = bus.Close() })
	ready := bus.Auth(nil) == nil && bus.Hello() == nil && offers(asked, bus, kind) && listens(bus, responses)
	return unwatch() && ready
}

// offers says whether the portal's chooser can answer a question of kind. An
// older one than folderVersion would show files where a folder was asked for.
func offers(asked context.Context, bus *dbus.Conn, kind Kind) bool {
	var version dbus.Variant
	portal := bus.Object(portalName, portalPath)
	if portal.CallWithContext(asked, propertiesGet, 0, chooserInterface, "version").Store(&version) != nil {
		return false
	}
	number, _ := version.Value().(uint32)
	return kind != Folder || number >= folderVersion
}

// listens hands the answers to requests on the bus to responses.
func listens(bus *dbus.Conn, responses chan *dbus.Signal) bool {
	bus.Signal(responses)
	return bus.AddMatchSignal(dbus.WithMatchInterface(requestInterface), dbus.WithMatchMember(responseMember)) == nil
}

// requestOf puts the question and returns the request the portal made for it,
// or false when there is none to wait for.
//
// The question is put without waiting on it, because a person who stops
// choosing before the portal has said which request it made still has a
// chooser coming, and closing it needs that request.
func requestOf(asked context.Context, bus *dbus.Conn, question Question) (dbus.ObjectPath, bool) {
	portal := bus.Object(portalName, portalPath)
	method := openFile
	if question.Kind == NewFile {
		method = saveFile
	}
	call := portal.Go(method, 0, make(chan *dbus.Call, 1), x11Parent(question.Parent), question.Title, optionsOf(question))
	select {
	case <-call.Done:
		return madeBy(call)
	case <-asked.Done():
		withdraw(asked, bus, call)
		return "", false
	}
}

// madeBy is the request a call to put a question was answered with.
func madeBy(call *dbus.Call) (dbus.ObjectPath, bool) {
	var request dbus.ObjectPath
	if call.Err != nil || call.Store(&request) != nil {
		return "", false
	}
	return request, true
}

// withdraw closes the chooser of a question stopped before the portal said
// which request it made, once it says.
func withdraw(asked context.Context, bus *dbus.Conn, call *dbus.Call) {
	select {
	case <-call.Done:
		if request, made := madeBy(call); made {
			closeTheChooser(asked, bus, request)
		}
	case <-time.After(closeWait):
		// A portal this slow is still starting. The connection closes on the
		// way out, and a portal drops the requests of a caller that is gone
		// (measured with the GTK portal in QA Data Generator on 2026-12-02).
	}
}

// awaited is the answer to request, or nothing once asked ends.
func awaited(asked context.Context, bus *dbus.Conn, request dbus.ObjectPath, responses chan *dbus.Signal) Answer {
	for {
		if answer, ended := next(asked, bus, request, responses); ended {
			return answer
		}
	}
}

// next waits for one thing to happen to a question that stands, and says
// whether it ended it.
func next(asked context.Context, bus *dbus.Conn, request dbus.ObjectPath, responses chan *dbus.Signal) (Answer, bool) {
	select {
	case <-asked.Done():
		closeTheChooser(asked, bus, request)
		return Answer{}, true
	case signal, open := <-responses:
		if !open {
			return notShown(asked), true
		}
		if signal.Path != request || signal.Name != responseSignal {
			return Answer{}, false
		}
		return answerOf(signal.Body), true
	}
}

// notShown is what a question that failed before the chooser answered ends
// with: nothing, when the person stopped choosing meanwhile, so the window does
// not open a chooser of its own after Stop choosing, and Unanswered otherwise.
func notShown(asked context.Context) Answer {
	if asked.Err() != nil {
		return Answer{}
	}
	return Answer{Outcome: Unanswered}
}

// closeTheChooser closes the chooser of a request a person stopped. It takes
// what asked carries and not its end, which has come. Its complaint is not
// heard, because a request that cannot be closed has ended already and left
// nothing on the screen.
func closeTheChooser(asked context.Context, bus *dbus.Conn, request dbus.ObjectPath) {
	closing, done := context.WithTimeout(context.WithoutCancel(asked), closeWait)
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
	if question.Kind == NewFile && question.Name != "" {
		options["current_name"] = dbus.MakeVariant(question.Name)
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
