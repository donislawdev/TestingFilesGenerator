package guard

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

// The refusals of the two request-body formats and of their structural
// checks, each beside a request just like it that has to be taken, so no case
// passes by refusing everything (docs/REVIEW-290-2026-12-16.md).

// bodyCase is one request to a body format: refused under key, or taken when
// key is empty.
type bodyCase struct {
	what   string
	props  map[string]string
	sendAs string
	key    string
}

// planBodyCases plans each case of one format and holds it to its answer.
func planBodyCases(t *testing.T, id string, cases []bodyCase) {
	t.Helper()
	d, err := format.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		_, err := d.Generator.Plan(format.Request{Bytes: 4096, Seed: 29, Label: true, Properties: c.props, SendAs: c.sendAs})
		var refused *format.PropertyValueError
		switch {
		case c.key == "" && err != nil:
			t.Errorf("%s %s: refused, and it has to be taken: %v", id, c.what, err)
		case c.key != "" && !errors.As(err, &refused):
			t.Errorf("%s %s: answered %v, and it has to be refused as a setting", id, c.what, err)
		case c.key != "" && refused.Key != c.key:
			t.Errorf("%s %s: refused under %s, and it has to name %s: %v", id, c.what, refused.Key, c.key, err)
		}
	}
}

// A JSON body refuses the keys it cannot keep apart and a name it has no key
// for: two settings naming one key would write an object with a key twice,
// which parsers read differently, and send-as with name_field none would be
// dropped without a word.
func TestAJSONBodyRefusesKeysItCannotKeepApart(t *testing.T) {
	long := strings.Repeat("k", 256)
	planBodyCases(t, "json-base64", []bodyCase{
		{what: "with three keys of their own", props: map[string]string{"field": "doc", "name_field": "title", "type_field": "kind"}},
		{what: "with name_field and type_field both none", props: map[string]string{"name_field": "none", "type_field": "none"}},
		{what: "with a key of 256 bytes", props: map[string]string{"field": long}},
		{what: "with send-as and a key for the name", sendAs: "../up.png"},
		{what: "with name_field the key of the file", props: map[string]string{"field": "doc", "name_field": "doc"}, key: "name_field"},
		{what: "with type_field the key of the name", props: map[string]string{"name_field": "n", "type_field": "n"}, key: "type_field"},
		{what: "with a key of 257 bytes", props: map[string]string{"field": long + "k"}, key: "field"},
		{what: "with send-as and name_field none", props: map[string]string{"name_field": "none"}, sendAs: "../up.png", key: "name_field"},
	})
}

// A form body refuses send-as where it would write no file name, and its one
// piece of advice for a body with no file is the one size that body has.
func TestAFormBodyRefusesASendAsItCannotWrite(t *testing.T) {
	planBodyCases(t, "multipart", []bodyCase{
		{what: "with send-as and a file to carry it", sendAs: "../up.png"},
		{what: "with filename_style none and no send-as", props: map[string]string{"filename_style": "none"}},
		{what: "with send-as and filename_style none", props: map[string]string{"filename_style": "none"}, sendAs: "../up.png", key: "filename_style"},
	})

	d, err := format.Get("multipart")
	if err != nil {
		t.Fatal(err)
	}
	none := map[string]string{"files": "0"}
	size := emptyFormSize(t, none)
	if _, err := d.Generator.Plan(format.Request{Bytes: size, Seed: 29, Properties: none}); err != nil {
		t.Fatalf("a body with no file was refused at its own size, %d B: %v", size, err)
	}
	var refused *format.PropertyValueError
	if _, err := d.Generator.Plan(format.Request{Bytes: size, Seed: 29, Properties: none, SendAs: "../up.png"}); !errors.As(err, &refused) || refused.Key != "files" {
		t.Errorf("send-as on a body with no file answered %v, and it has to be refused under files", err)
	}
	_, below := d.Generator.Plan(format.Request{Bytes: size - 1, Seed: 29, Properties: none})
	_, above := d.Generator.Plan(format.Request{Bytes: size + 1, Seed: 29, Properties: none})
	if below == nil || above == nil {
		t.Fatalf("a body with no file took %d B or %d B, and it has one size, %d B", size-1, size+1, size)
	}
	// The canary: advice of "or more" below a size refused above is the
	// mistake this asks about, so the question has to see it in such words.
	wrong := "Ask for " + strconv.FormatInt(size, 10) + " B or more."
	if !misleads(wrong, size) {
		t.Fatal("advice of a size or more reads as sound, so the check below cannot fail")
	}
	for _, err := range []error{below, above} {
		if misleads(err.Error(), size) {
			t.Errorf("a body with no file is refused with advice that names no size that fits: %v", err)
		}
	}
}

// misleads says whether advice for a body of one size fails to name that
// size alone.
func misleads(advice string, size int64) bool {
	return !strings.Contains(advice, "Ask for "+strconv.FormatInt(size, 10)+" B,") || strings.Contains(advice, "or more")
}

// The structural checks of the two formats refuse what their settings forbid,
// and refuse it rather than crash: a part of a form with no file that carries
// bytes or a name in any style, a value of the JSON body that is not text, and
// base64 with a line break after it, which a pattern ending in $ lets through.
func TestTheBodyChecksRefuseWhatTheSettingsForbid(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, body []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	type check struct {
		what     string
		format   string
		body     []byte
		settings map[string]string
		because  string
	}
	var good, broken []check
	for _, style := range []string{"browser", "rfc5987", "both"} {
		settings := map[string]string{"files": "0", "filename_style": style}
		body := emptyFormBody(t, settings)
		good = append(good, check{what: "a body with no file, " + style, format: "multipart", body: body, settings: settings})
		named := map[string]string{"browser": `filename=""`, "rfc5987": "UTF-8''\r\n", "both": `filename=""`}[style]
		into := map[string]string{"browser": `filename="x"`, "rfc5987": "UTF-8''x\r\n", "both": `filename="x"`}[style]
		broken = append(broken, check{what: "a body with no file that names one, " + style, format: "multipart",
			body: replaceOnce(t, body, named, into), settings: settings, because: "names a file"})
	}
	browser := map[string]string{"files": "0"}
	broken = append(broken, check{what: "a body with no file holding a byte", format: "multipart",
		body: replaceOnce(t, emptyFormBody(t, browser), "\r\n\r\n\r\n--", "\r\n\r\nX\r\n--"), settings: browser, because: "holds 1 B"})

	jsonOf := func(media, file string) []byte {
		return []byte(`{"filename":"x","content_type":` + media + `,"file":"` + file + `"}`)
	}
	for _, c := range []struct{ encoding, file string }{{"base64", "YQ=="}, {"base64url", "YQ"}, {"data-uri", "data:text/plain;base64,YQ=="}} {
		settings := map[string]string{"file_encoding": c.encoding}
		good = append(good, check{what: "one byte in " + c.encoding, format: "json-base64", body: jsonOf(`"text/plain"`, c.file), settings: settings})
	}
	broken = append(broken,
		check{what: "base64 with a line break after it", format: "json-base64", body: jsonOf(`"text/plain"`, `YQ==\n`),
			settings: map[string]string{"file_encoding": "base64"}, because: "standard alphabet"},
		check{what: "base64url with a line break after it", format: "json-base64", body: jsonOf(`"text/plain"`, `YQ\n`),
			settings: map[string]string{"file_encoding": "base64url"}, because: "base64url"},
		check{what: "a type that is a number", format: "json-base64", body: jsonOf("1", "data:text/plain;base64,YQ=="),
			settings: map[string]string{"file_encoding": "data-uri"}, because: "content_type carries int"},
	)

	all := append(append([]check{}, good...), broken...)
	reqs := make([]oracle.StrictRequest, len(all))
	for i, c := range all {
		reqs[i] = oracle.StrictRequest{Format: c.format, Path: write(strconv.Itoa(i)+".body", c.body), Settings: c.settings}
	}
	got, available, err := oracle.StrictBatch(t.Context(), reqs)
	if !available {
		t.Skip("the structural check needs python")
	}
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range good {
		if got[i].Verdict != oracle.StrictOK {
			t.Fatalf("%s is itself refused, so no refusal below says anything: %s %s", c.what, got[i].Verdict, got[i].Reason)
		}
	}
	for i, c := range broken {
		j := got[len(good)+i]
		switch {
		case j.Verdict != oracle.StrictFail:
			t.Errorf("%s: the check answered %s (%s), and it has to refuse", c.what, j.Verdict, j.Reason)
		case !strings.Contains(j.Reason, c.because):
			t.Errorf("%s: refused, but for another reason - %q, where it has to say %q", c.what, j.Reason, c.because)
		}
	}
}

// emptyFormBody writes the body of a form with no file chosen.
func emptyFormBody(t *testing.T, settings map[string]string) []byte {
	t.Helper()
	d, err := format.Get("multipart")
	if err != nil {
		t.Fatal(err)
	}
	p, err := d.Generator.Plan(format.Request{Bytes: emptyFormSize(t, settings), Seed: 29, Properties: settings})
	if err != nil {
		t.Fatalf("planning a body with no file under %v: %v", settings, err)
	}
	var buf bytes.Buffer
	if err := d.Generator.Write(context.Background(), &buf, p); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// emptyFormSize is the one size a body with no file has, read from the
// refusal of a body of 1 B: its size cannot be left to contents it has none of.
func emptyFormSize(t *testing.T, settings map[string]string) int64 {
	t.Helper()
	d, err := format.Get("multipart")
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Generator.Plan(format.Request{Bytes: 1, Seed: 29, Properties: settings})
	var below *format.BelowMinimumError
	if !errors.As(err, &below) {
		t.Fatalf("a body of 1 B with no file under %v answered %v, where it has to name its size", settings, err)
	}
	return below.Minimum
}

// replaceOnce changes the one place old stands in body, and fails the guard
// when it stands nowhere or twice, so a case never breaks nothing.
func replaceOnce(t *testing.T, body []byte, old, into string) []byte {
	t.Helper()
	if n := bytes.Count(body, []byte(old)); n != 1 {
		t.Fatalf("%q stands %d times in the body, where the case breaks one place: %q", old, n, body)
	}
	return bytes.Replace(body, []byte(old), []byte(into), 1)
}
