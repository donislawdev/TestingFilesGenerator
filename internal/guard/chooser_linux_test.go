//go:build linux && !android

package guard

import (
	"bufio"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// The chooser of a Linux desktop is asked over the session bus, of its file
// chooser portal (internal/gui/chooser/portal_linux.go). Here the whole
// question goes over a bus of the test's own, to a portal standing in for the
// desktop's: what it was asked and with what, the answer to it heard among
// answers to other requests, every shape an answer comes in, a person
// stopping, and every way of not being answered. Ported from QA Data
// Generator, where the same client was measured against the GTK portal.

// The names the portal is reached by, from the documentation of
// xdg-desktop-portal, written out here rather than read from the client, so
// a client that misspelled one asks a portal that is not there.
const (
	testPortalName    = "org.freedesktop.portal.Desktop"
	testPortalPath    = "/org/freedesktop/portal/desktop"
	testChooser       = "org.freedesktop.portal.FileChooser"
	testRequest       = "org.freedesktop.portal.Request"
	testResponse      = "org.freedesktop.portal.Request.Response"
	testFolderVersion = 3
)

// askThePortal puts a question with ten seconds to answer it. A client that waits for
// the wrong answer waits for ever, and a failure that takes the whole test's
// timeout to show is one nobody waits for (measured 2026-12-14: a client
// taking any request's answer hung here until the timeout).
func askThePortal(question chooser.Question) chooser.Answer {
	question.Everything = "All files"
	asked, done := context.WithTimeout(context.Background(), questionWait)
	defer done()
	return chooser.Ask(asked, question)
}

func TestAQuestionToThePortalOfTheDesktop(t *testing.T) {
	address := sessionBusForTest(t)
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)

	t.Run("no portal", func(t *testing.T) {
		if got := askThePortal(chooser.Question{Kind: chooser.File}); got.Outcome != chooser.Unanswered {
			t.Fatalf("with no portal on the bus the question ended %+v", got)
		}
	})

	portal := standInPortal(t, address)

	t.Run("chosen, among answers to other requests", func(t *testing.T) {
		portal.reply(uint32(0), uris("file:///tmp/a+b.yaml"))
		got := askThePortal(chooser.Question{Kind: chooser.File, Parent: 42, Title: "Choose a recipe"})
		asked := portal.question(t)
		if got != (chooser.Answer{Path: "/tmp/a+b.yaml"}) {
			t.Fatalf("the question ended %+v - a plus in a name has to stay a plus, and the answer to "+
				"another request is not this one's", got)
		}
		if asked.parent != "x11:2a" || asked.title != "Choose a recipe" {
			t.Fatalf("the portal was asked %+v - want the window x11:2a and the title given", asked)
		}
	})

	// Every shape an answer comes in, each asked once.
	answers := []struct {
		name string
		body []any
		want chooser.Answer
	}{
		{"escaped", []any{uint32(0), uris("file:///tmp/a%2Bb%20c.yaml")}, chooser.Answer{Path: "/tmp/a+b c.yaml"}},
		{"letters past ASCII", []any{uint32(0), uris("file:///tmp/%C5%BC%C3%B3%C5%82w.yaml")}, chooser.Answer{Path: "/tmp/żółw.yaml"}},
		{"this computer named", []any{uint32(0), uris("file://localhost/tmp/x.yaml")}, chooser.Answer{Path: "/tmp/x.yaml"}},
		{"the first of several", []any{uint32(0), uris("file:///tmp/a.yaml", "file:///tmp/b.yaml")}, chooser.Answer{Path: "/tmp/a.yaml"}},
		{"another computer", []any{uint32(0), uris("file://server/share/x.yaml")},
			chooser.Answer{Path: "file://server/share/x.yaml", Outcome: chooser.Elsewhere}},
		{"another scheme", []any{uint32(0), uris("sftp://server/x.yaml")},
			chooser.Answer{Path: "sftp://server/x.yaml", Outcome: chooser.Elsewhere}},
		{"no path", []any{uint32(0), uris("file:x.yaml")}, chooser.Answer{Path: "file:x.yaml", Outcome: chooser.Elsewhere}},
		{"chosen and nothing named", []any{uint32(0), map[string]dbus.Variant{}}, chooser.Answer{}},
		{"cancelled", []any{uint32(1), map[string]dbus.Variant{}}, chooser.Answer{}},
		{"ended without a person", []any{uint32(2), map[string]dbus.Variant{}}, chooser.Answer{Outcome: chooser.Unanswered}},
		{"too short", []any{uint32(0)}, chooser.Answer{Outcome: chooser.Unanswered}},
		{"wrong types", []any{"0", uris("file:///tmp/a.yaml")}, chooser.Answer{Outcome: chooser.Unanswered}},
	}
	for _, a := range answers {
		t.Run(a.name, func(t *testing.T) {
			portal.reply(a.body...)
			got := askThePortal(chooser.Question{Kind: chooser.File})
			if asked := portal.question(t); asked.parent != "" {
				t.Errorf("no window was named %q, where the portal reads nothing as none", asked.parent)
			}
			if got != a.want {
				t.Fatalf("answered %v, the question ended %+v, want %+v", a.body, got, a.want)
			}
		})
	}

	t.Run("a folder asks for folders and starts where it was told", func(t *testing.T) {
		here := t.TempDir()
		portal.reply(uint32(1), map[string]dbus.Variant{})
		askThePortal(chooser.Question{Kind: chooser.Folder, In: here,
			Sorts: []chooser.Sort{{Name: "Recipes", Patterns: []string{"*.yaml"}}}})
		options := portal.question(t).options
		if options["directory"].Value() != true {
			t.Errorf("a folder was asked without directory: %v", options)
		}
		if _, offered := options["filters"]; offered {
			t.Errorf("a folder was offered kinds of file, which the portal shows as files: %v", options)
		}
		if folder, _ := options["current_folder"].Value().([]byte); string(folder) != here+"\x00" {
			t.Errorf("the folder to start in went as %q, want %q ending in a zero", folder, here)
		}
	})

	t.Run("a folder that is not there is not given", func(t *testing.T) {
		portal.reply(uint32(1), map[string]dbus.Variant{})
		askThePortal(chooser.Question{Kind: chooser.File, In: filepath.Join(t.TempDir(), "gone")})
		options := portal.question(t).options
		if _, given := options["current_folder"]; given {
			t.Errorf("a folder that is not there was given to start in: %v", options)
		}
		if _, folder := options["directory"]; folder {
			t.Errorf("a file was asked as a folder: %v", options)
		}
		if _, offered := options["filters"]; offered {
			t.Errorf("a file asked with no kinds was offered some: %v", options)
		}
	})

	t.Run("kinds are offered in both cases, every file last and the first chosen", func(t *testing.T) {
		portal.reply(uint32(1), map[string]dbus.Variant{})
		askThePortal(chooser.Question{Kind: chooser.File, Sorts: []chooser.Sort{{Name: "Recipes", Patterns: []string{"*.yaml", "*.yml"}}}})
		options := portal.question(t).options
		// Read into the shape the portal reads, a(sa(us)). The signature
		// of a variant as received is not that: godbus hands a structure
		// over as a list of values and names it by them (aav, measured
		// 2026-12-14), so the shape is asked of the values themselves.
		var kinds []testFilter
		if err := dbus.Store([]any{options["filters"].Value()}, &kinds); err != nil {
			t.Fatalf("the kinds cannot be read back: %v", err)
		}
		want := []testFilter{
			{Name: "Recipes", Rules: []testRule{{0, "*.yaml"}, {0, "*.YAML"}, {0, "*.yml"}, {0, "*.YML"}}},
			{Name: "All files", Rules: []testRule{{0, "*"}}},
		}
		if !sameFilters(kinds, want) {
			t.Errorf("kinds offered %+v, want %+v", kinds, want)
		}
		var first testFilter
		if err := dbus.Store([]any{options["current_filter"].Value()}, &first); err != nil || first.Name != "Recipes" {
			t.Errorf("the kind chosen first is %+v (%v), want Recipes", first, err)
		}
	})

	t.Run("a file to write is asked for by its name, and one to read is not", func(t *testing.T) {
		portal.reply(uint32(0), uris("file:///tmp/mine.yaml"))
		got := askThePortal(chooser.Question{Kind: chooser.NewFile, Name: "pdf.yaml", Title: "Save this set"})
		asked := portal.question(t)
		if got.Path != "/tmp/mine.yaml" || !asked.save || asked.options["current_name"].Value() != "pdf.yaml" {
			t.Errorf("a file to write was asked for as %+v and answered %+v", asked, got)
		}
		portal.reply(uint32(1), map[string]dbus.Variant{})
		askThePortal(chooser.Question{Kind: chooser.File, Name: "pdf.yaml"})
		if asked := portal.question(t); asked.save || asked.options["current_name"].Value() != nil {
			t.Errorf("a file to read was asked for as %+v", asked)
		}
	})

	// Stopped while the chooser stands, and stopped in the moment between
	// the portal making its request and saying which one it made. Both close
	// the chooser, which in the second case is still coming.
	for _, early := range []bool{false, true} {
		name := "stopped while the chooser stands"
		if early {
			name = "stopped before the portal said which request it made"
		}
		t.Run(name, func(t *testing.T) {
			portal.silent(early)
			asked, stop := context.WithCancel(context.Background())
			ended := make(chan chooser.Answer, 1)
			go func() { ended <- chooser.Ask(asked, chooser.Question{Kind: chooser.File}) }()
			portal.question(t)
			if !early {
				// The request reaches the asker well within this, and a
				// machine slow enough to miss it takes the other path,
				// which closes the chooser as well.
				time.Sleep(200 * time.Millisecond)
			}
			stop()
			portal.release()
			select {
			case got := <-ended:
				if got != (chooser.Answer{}) {
					t.Fatalf("a question stopped here ended %+v", got)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("a question stopped here did not end")
			}
			select {
			case <-portal.closed:
			case <-time.After(10 * time.Second):
				t.Fatal("the chooser of a question stopped here was not closed")
			}
		})
	}

	t.Run("a folder asked of a portal too old for one", func(t *testing.T) {
		portal.setVersion(testFolderVersion - 1)
		defer portal.setVersion(testFolderVersion)
		if got := askThePortal(chooser.Question{Kind: chooser.Folder}); got.Outcome != chooser.Unanswered {
			t.Fatalf("a folder asked of an old portal ended %+v", got)
		}
	})

}

// The portal is asked only over a socket of this computer (D16). A bus named
// first over TCP is passed over for the socket after it, and an address with
// no socket is no bus, with nothing dialled either time. An address that may
// also name a program to start is the same case: only unix entries are read.
func TestThePortalIsAskedOnlyOverASocketOfThisComputer(t *testing.T) {
	address := sessionBusForTest(t)
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
	portal := standInPortal(t, address)

	t.Run("a bus over TCP is not dialled", func(t *testing.T) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		accepted := make(chan bool, 1)
		go func() {
			conn, err := listener.Accept()
			if err == nil {
				_ = conn.Close()
			}
			accepted <- err == nil
		}()
		tcp := "tcp:host=127.0.0.1,port=" + strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)

		portal.reply(uint32(1), map[string]dbus.Variant{})
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", tcp+";"+address)
		got := askThePortal(chooser.Question{Kind: chooser.File})
		portal.question(t)
		if got != (chooser.Answer{}) {
			t.Errorf("with the socket named after TCP the question ended %+v, and the portal's cancel was wanted", got)
		}
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", tcp)
		if got := askThePortal(chooser.Question{Kind: chooser.File}); got.Outcome != chooser.Unanswered {
			t.Errorf("with TCP alone the question ended %+v", got)
		}
		_ = listener.Close()
		if <-accepted {
			t.Fatal("the client dialled the bus over TCP")
		}
	})

	t.Run("no bus", func(t *testing.T) {
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(t.TempDir(), "none"))
		if got := askThePortal(chooser.Question{Kind: chooser.File}); got.Outcome != chooser.Unanswered {
			t.Fatalf("with no bus the question ended %+v", got)
		}
	})
}

// testFilter and testRule are a kind of file as the portal reads it, written
// out here so a client that put the fields in another order fails to be read.
type testFilter struct {
	Name  string
	Rules []testRule
}

type testRule struct {
	Kind    uint32
	Pattern string
}

func sameFilters(a, b []testFilter) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name || len(a[i].Rules) != len(b[i].Rules) {
			return false
		}
		for j := range a[i].Rules {
			if a[i].Rules[j] != b[i].Rules[j] {
				return false
			}
		}
	}
	return true
}

func uris(addresses ...string) map[string]dbus.Variant {
	return map[string]dbus.Variant{"uris": dbus.MakeVariant(addresses)}
}

// sessionBusForTest starts a bus of the test's own and answers with its
// address. A runner of GitHub without the bus is a fault of the job rather
// than a reason to skip, since a skip there would pass the question unasked.
func sessionBusForTest(t *testing.T) string {
	t.Helper()
	daemon, err := exec.LookPath("dbus-daemon")
	if err != nil {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatalf("dbus-daemon is not on this runner: %v", err)
		}
		t.Skipf("dbus-daemon is not here: %v", err)
	}
	dir := t.TempDir()
	config := filepath.Join(dir, "bus.conf")
	body := `<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:dir=` + dir + `</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
`
	if err := os.WriteFile(config, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	bus := exec.Command(daemon, "--config-file="+config, "--nofork", "--print-address")
	out, err := bus.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Start(); err != nil {
		t.Fatalf("cannot start a bus: %v", err)
	}
	t.Cleanup(func() { _ = bus.Process.Kill(); _ = bus.Wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("the bus gave no address: %v", err)
	}
	return strings.TrimSpace(line)
}

// portalStandIn answers on the bus as the desktop's portal does: the version
// of its chooser, a request for each question, and the answer it was told to
// give, sent after an answer to some other request. The bus calls it on a
// goroutine of its own, so what the test sets is held under a lock.
type portalStandIn struct {
	bus    *dbus.Conn
	asked  chan heard
	closed chan struct{}

	mu      sync.Mutex
	version uint32
	body    []any
	quiet   bool
	made    int
	// held, when set, keeps the portal from saying which request it made
	// until the test releases it.
	held chan struct{}
}

// heard is one question as the portal heard it.
type heard struct {
	parent, title string
	options       map[string]dbus.Variant
	// save says that it was asked where to write a file.
	save bool
}

func standInPortal(t *testing.T, address string) *portalStandIn {
	t.Helper()
	bus, err := dbus.Connect(address)
	if err != nil {
		t.Fatalf("the portal cannot reach the bus: %v", err)
	}
	t.Cleanup(func() { _ = bus.Close() })
	portal := &portalStandIn{bus: bus, version: testFolderVersion, asked: make(chan heard, 4), closed: make(chan struct{}, 4)}
	for name, object := range map[string]any{testChooser: fileChooser{portal}, "org.freedesktop.DBus.Properties": properties{portal}} {
		if err := bus.Export(object, testPortalPath, name); err != nil {
			t.Fatal(err)
		}
	}
	if reply, err := bus.RequestName(testPortalName, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("the portal cannot take its name: %v %v", reply, err)
	}
	return portal
}

// questionWait is how long one question is given, and how long the portal is
// waited for to say it heard one.
const questionWait = 10 * time.Second

// question is the question the portal heard last, read before anything is said
// about its answer: one left unread fills the room the portal tells of
// questions in, and the portal then stops answering any.
func (p *portalStandIn) question(t *testing.T) heard {
	t.Helper()
	select {
	case asked := <-p.asked:
		return asked
	case <-time.After(questionWait):
		t.Fatal("the portal heard no question")
		return heard{}
	}
}

// reply sets the body of the answer the next request ends with.
func (p *portalStandIn) reply(body ...any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.body, p.quiet = body, false
}

// silent makes the portal answer no request, and with hold also keep back
// which request it made until release.
func (p *portalStandIn) silent(hold bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.quiet, p.held = true, nil
	if hold {
		p.held = make(chan struct{})
	}
}

func (p *portalStandIn) release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.held != nil {
		close(p.held)
		p.held = nil
	}
}

func (p *portalStandIn) setVersion(version uint32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.version = version
}

func (p *portalStandIn) request(question heard) (dbus.ObjectPath, *dbus.Error) {
	p.mu.Lock()
	p.made++
	path := dbus.ObjectPath(testPortalPath + "/request/test/q" + string(rune('a'+p.made)))
	body, quiet, held := p.body, p.quiet, p.held
	p.mu.Unlock()
	if err := p.bus.Export(closer{p}, path, testRequest); err != nil {
		return "", dbus.MakeFailedError(err)
	}
	p.asked <- question
	if held != nil {
		<-held
	}
	if !quiet {
		go func() {
			time.Sleep(50 * time.Millisecond)
			other := dbus.ObjectPath(testPortalPath + "/request/test/other")
			_ = p.bus.Emit(other, testResponse, uint32(0), uris("file:///wrong"))
			_ = p.bus.Emit(path, testResponse, body...)
		}()
	}
	return path, nil
}

type fileChooser struct{ p *portalStandIn }

func (c fileChooser) OpenFile(parent, title string, options map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	return c.p.request(heard{parent: parent, title: title, options: options})
}

func (c fileChooser) SaveFile(parent, title string, options map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	return c.p.request(heard{parent: parent, title: title, options: options, save: true})
}

type properties struct{ p *portalStandIn }

// Get answers the one property the portal is asked for and refuses any other,
// as a portal does, so a client asking under a misspelled name is not answered.
func (s properties) Get(iface, property string) (dbus.Variant, *dbus.Error) {
	if iface != testChooser || property != "version" {
		return dbus.Variant{}, dbus.MakeFailedError(errors.New("no such property: " + iface + " " + property))
	}
	s.p.mu.Lock()
	defer s.p.mu.Unlock()
	return dbus.MakeVariant(s.p.version), nil
}

type closer struct{ p *portalStandIn }

func (c closer) Close() *dbus.Error {
	c.p.closed <- struct{}{}
	return nil
}
