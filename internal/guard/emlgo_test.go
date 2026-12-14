package guard

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/eml"
)

// Go's standard library is the fourth reader of a mail message, and the one
// every service written in Go meets without a mail library: net/mail for the
// message, mime/multipart for the parts, Part.FileName for a name. Measured
// 2026-10-07 (docs/EML-2026-10-07.md section 5.1), it is the strictest of the
// four on structure - the only one that refused a message cut short, one with
// no closing boundary and one with a stray character in base64 - and the only
// one that disagrees about names: it reads none from Content-Type, and it hands
// back an RFC 2047 name inside quotes as the encoded text itself. The owner's
// decision of the same day put it in the guards, where it costs nothing to run.
//
// It runs in this process, so it needs no tool installed and runs everywhere.
// net/mail is linked into the guards only - the command line links no network
// package at all (D16), and a guard checks that.

// goPart is one leaf of a message as the standard library reads it.
type goPart struct {
	mediaType string
	name      string
	attached  bool
	data      []byte
	// transfer and cid are the Content-Transfer-Encoding and Content-ID
	// lines as they are written.
	transfer, cid string
}

// kind is what a leaf is to a test: an attached file, a message inside, a
// picture the text shows, or text.
func (p goPart) kind() string {
	switch {
	case p.mediaType == "message/rfc822":
		return "message"
	case p.attached:
		return "file"
	case strings.HasPrefix(p.mediaType, "image/"):
		return "picture"
	}
	return "text"
}

// goReadMail reads a message the way a Go service does and returns its leaves.
func goReadMail(b []byte) ([]goPart, *mail.Message, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(b))
	if err != nil {
		return nil, nil, fmt.Errorf("ReadMessage: %w", err)
	}
	var out []goPart
	err = goWalk(&out, msg.Header, "", msg.Body)
	return out, msg, err
}

// goHeader is the one method of a header goWalk asks, so a message and a part
// can be read alike.
type goHeader interface{ Get(string) string }

// goWalk reads one entity, going down into a multipart one - alternative and
// related inside mixed are the shapes eml writes. A message inside is a leaf,
// as it is to a service that reads the message it was handed.
func goWalk(out *[]goPart, h goHeader, name string, body io.Reader) error {
	contentType, transfer := h.Get("Content-Type"), h.Get("Content-Transfer-Encoding")
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return fmt.Errorf("ParseMediaType %q: %w", contentType, err)
	}
	if strings.HasPrefix(mediaType, "multipart/") {
		mr := multipart.NewReader(body, params["boundary"])
		for {
			p, err := mr.NextPart()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return fmt.Errorf("NextPart: %w", err)
			}
			if err := goWalk(out, p.Header, p.FileName(), p); err != nil {
				return err
			}
		}
	}
	// A part reading quoted-printable decodes it itself and drops the header,
	// so only base64 is left to undo here.
	if strings.EqualFold(transfer, "base64") {
		body = base64.NewDecoder(base64.StdEncoding, body)
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("reading a %s part: %w", mediaType, err)
	}
	*out = append(*out, goPart{mediaType: mediaType, name: name, data: data, transfer: transfer, cid: h.Get("Content-ID"),
		attached: mediaType != "message/rfc822" && strings.HasPrefix(h.Get("Content-Disposition"), "attachment")})
	return nil
}

// goNameFor is the name the standard library is measured to read for an
// attached file - the one each setting writes, but for the three places it was
// measured to read something else.
//
// The third since Go 1.27.5 (measured 2026-12-14): Part.FileName reads its
// parameters with internal/mediatype.ParseParams, which does not put RFC 2231
// pieces back together, so a name written as filename*0*, filename*1* reads
// as none. mime.ParseMediaType still reads it whole. Every name of this guard
// is long enough under encoded headers to be written in pieces.
func goNameFor(props map[string]string, written string) string {
	style := props[eml.FilenameStyle]
	switch {
	case style == eml.ContentType:
		return ""
	case style == eml.RFC2047 && props[eml.Headers] == eml.Encoded:
		return "=?UTF-8?B?"
	case (style == "" || style == eml.RFC2231 || style == eml.Both) && props[eml.Headers] == eml.Encoded:
		return ""
	}
	return written
}

// TestGosStandardLibraryReadsEveryEMLTheWayItWasMeasured reads a message of
// every setting with the standard library and asks for three things: every
// attached file comes back byte for byte the file its own format writes with
// the seed it was given (RC4), every name is the one the settings write - or
// exactly the other thing this reader was measured to read - and the text
// parts are the ones body orders.
//
// The name of each file is asked of a setting that makes it plain to read, so
// the guard asserts that the disagreement is still there rather than assuming
// it: a reader that started decoding rfc2047 would turn this red, and the
// sentence beside filename_style would then be wrong.
func TestGosStandardLibraryReadsEveryEMLTheWayItWasMeasured(t *testing.T) {
	d, err := format.Get("eml")
	if err != nil {
		t.Fatal(err)
	}
	disagreed := 0
	for i, props := range emlCases {
		props = withAttachments(props, "2", "pdf", "4kb")
		b, plan := writeEML(t, d, 60000+int64(i)*101, uint64(70+i), props)
		parts, msg, err := goReadMail(b)
		if err != nil {
			t.Fatalf("%v: the standard library refused the message: %v", props, err)
		}
		byKind := map[string][]goPart{}
		for _, p := range parts {
			byKind[p.kind()] = append(byKind[p.kind()], p)
		}
		files := byKind["file"]
		if want := textsFor(props[eml.Body]); strings.Join(mediaTypes(byKind["text"]), " ") != want {
			t.Errorf("%v: the text parts are %v, and body orders %s", props, mediaTypes(byKind["text"]), want)
		}
		if len(files) != 2 || len(byKind["picture"]) != atoi(props[eml.Inline]) || len(byKind["message"]) != forwardedBy(props) {
			t.Fatalf("%v: %d attached files, %d pictures and %d messages inside read", props,
				len(files), len(byKind["picture"]), len(byKind["message"]))
		}
		if to, err := mail.ParseAddressList(msg.Header.Get("To")); err != nil || len(to) != max(1, atoi(props[eml.Recipients])) {
			t.Errorf("%v: To reads as %d addresses (%v)", props, len(to), err)
		}
		for n, f := range files {
			if want := childBytes(t, "pdf", 4<<10, core.FileSeed(uint64(70+i), n)); !bytes.Equal(f.data, want) {
				t.Errorf("%v: attached file %d is not the pdf its seed makes (%d B against %d B)", props, n+1, len(f.data), len(want))
			}
			written := emlName(props, "pdf", n+1, ".pdf")
			want := goNameFor(props, written)
			if (want == "=?UTF-8?B?" && strings.HasPrefix(f.name, want)) || f.name == want {
				disagreed += boolInt(want != written)
				continue
			}
			t.Errorf("%v: the standard library read the name %q, and %q was measured", props, f.name, want)
		}
		if got := plan.Properties["mime_entities"]; got != len(parts)+entitiesAbove(props) {
			t.Errorf("%v: the manifest counts %v MIME entities and the reader found %d leaves", props, got, len(parts))
		}
	}
	if disagreed == 0 {
		t.Error("no case reached a name the standard library reads otherwise, so the measured disagreement was not asked about")
	}
}

// textsFor is the text parts body orders, as their media types in order.
func textsFor(body string) string {
	switch body {
	case eml.HTML:
		return "text/html"
	case eml.Alternative:
		return "text/plain text/html"
	}
	return "text/plain"
}

// entitiesAbove is how many entities hold the leaves: the message itself as
// multipart/mixed, multipart/alternative when body orders it, and
// multipart/related when an HTML shows pictures.
func entitiesAbove(props map[string]string) int {
	n := 1
	if props[eml.Body] == eml.Alternative {
		n++
	}
	if atoi(props[eml.Inline]) > 0 && props[eml.Body] != eml.Plain && props[eml.Body] != "" {
		n++
	}
	return n
}

// mediaTypes are the media types of leaves, in their order.
func mediaTypes(parts []goPart) []string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, p.mediaType)
	}
	return out
}

// forwardedBy is how many messages inside a case carries beside its files:
// the one depth forwards, or none.
func forwardedBy(props map[string]string) int {
	if atoi(props[eml.MessageDepth]) > 1 {
		return 1
	}
	return 0
}

// emlName is the name the generator gives an attached file, spelled here from
// the rule rather than read from the generator, so the two can disagree - and
// nothing where filename_style writes no name.
func emlName(props map[string]string, id string, n int, ext string) string {
	if props[eml.FilenameStyle] == eml.NoName {
		return ""
	}
	name := fmt.Sprintf("%s_%04d%s", id, n, ext)
	if props[eml.Headers] == eml.Encoded || props[eml.Headers] == eml.UTF8 {
		name = "Załącznik_日本語_" + name
	}
	return name
}

// childBytes is the file a format writes for a size and a seed, as the message
// is meant to carry it.
func childBytes(t *testing.T, id string, size int64, seed uint64) []byte {
	t.Helper()
	d, err := format.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	p, err := d.Generator.Plan(format.Request{Bytes: size, Seed: seed, Label: true})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := d.Generator.Write(context.Background(), &buf, p); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
