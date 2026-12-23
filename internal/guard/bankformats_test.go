package guard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

// polishText is every letter Polish has beside the English ones, upper case and
// lower, spelled by code point because the sources are plain ASCII.
const polishText = "A\u0104\u0106\u0118\u0141\u0143\u00d3\u015a\u0179\u017bz\u0105\u0107\u0119\u0142\u0144\u00f3\u015b\u017a\u017c 1"

// The character sets are written out by hand, so every letter of every one is
// compared with a library that has the whole tables.
func TestTheCodePagesWriteWhatTheirTablesSay(t *testing.T) {
	sets := map[string]encoding.Encoding{
		textenc.Latin2: charmap.ISO8859_2, textenc.CP852: charmap.CodePage852, textenc.Windows1250: charmap.Windows1250,
	}
	agree := func(page string, set encoding.Encoding) bool {
		want, err := set.NewEncoder().String(polishText)
		if err != nil {
			t.Fatal(err)
		}
		return textenc.InPage(page, polishText) == want
	}
	// The canary: two sets that differ in six letters have to be told apart.
	if agree(textenc.Latin2, charmap.Windows1250) {
		t.Fatal("iso-8859-2 and windows-1250 were taken for one another")
	}
	for page, set := range sets {
		if !agree(page, set) {
			t.Errorf("%s is written as %x", page, textenc.InPage(page, polishText))
		}
	}
	if got := textenc.InPage(textenc.ASCII, polishText); got != "AACELNOSZZzacelnoszz 1" {
		t.Errorf("ascii writes the letters as %q", got)
	}
}

// limitedFormats are the formats whose entries have a longest size, each with
// the settings that change what one entry costs.
var limitedFormats = map[string][]map[string]string{
	"mt940": {
		{}, {"details": "tilde"}, {"details": "less-than", "line_ending": "lf"}, {"details": "caret", "currency": "jpy"},
		{"details": "text", "currency": "kwd"}, {"details": "code-words", "envelope": "swift", "statement_entries": "1"},
	},
	"elixir0": {{}, {"orders": "mixed", "line_ending": "lf"}, {"orders": "tax", "code_page": "utf-8"}, {"pitfall": "long-title", "code_page": "cp852"}},
}

// An entry with a limit cannot take whatever a file is still owed, so the file
// closes with several, and the sizes no title can make are made by the
// reference beside it. Both show only at some sizes, so every one is asked for,
// from the smallest file to past where a third closing entry is needed.
func TestAFileOfLimitedEntriesIsMadeAtEverySize(t *testing.T) {
	const sizes = 700
	for id, cases := range limitedFormats {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			d, err := format.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			var asked []oracle.StrictRequest
			for i, props := range cases {
				least := smallestEntry(t, d, props)
				for k := range int64(sizes) {
					// Every size is made, and every seventh is read as well.
					body := entryFile(t, d, least+k, uint64(k)*4, props, k%2 == 1)
					if k%7 != int64(i) {
						continue
					}
					path := filepath.Join(dir, fmt.Sprintf("%d_%d", i, k))
					if err := os.WriteFile(path, body, 0o600); err != nil {
						t.Fatal(err)
					}
					asked = append(asked, oracle.StrictRequest{Format: id, Path: path, Settings: props})
				}
			}
			answers, available, err := oracle.StrictBatch(context.Background(), asked)
			if err != nil {
				t.Fatal(err)
			}
			if !available {
				t.Skip("the structural check needs python")
			}
			for i, a := range answers {
				if a.Verdict != oracle.StrictOK {
					t.Errorf("%s with %v: %s %s", filepath.Base(asked[i].Path), asked[i].Settings, a.Verdict, a.Reason)
				}
			}
			t.Logf("%d sizes made, %d files judged", len(cases)*sizes, len(answers))
		})
	}
}

// gridCases are the settings that move the grid of a NACHA file.
var gridCases = []map[string]string{
	{}, {"line_ending": "lf", "addenda": "true"}, {"line_ending": "none", "batch_entries": "1"},
	{"pitfall": "no-block-padding", "batch_entries": "3"}, {"pitfall": "trimmed-record", "line_ending": "lf"},
}

// The size of a NACHA file falls between two blocks more often than not. Every
// size is made all the same, the note names the sizes that need no empty lines,
// and those two really need none.
func TestANACHAFileIsMadeAtEverySizeAndNamesTheWholeOnes(t *testing.T) {
	d, err := format.Get("nacha")
	if err != nil {
		t.Fatal(err)
	}
	// The canary: a note about a file that does end with empty lines is asked
	// for as one of the whole sizes.
	least := smallestEntry(t, d, nil)
	if why := emptyLinesAreNamed(t, d, nil, least+1); why != "" {
		t.Fatal(why)
	}
	if _, whole := restOf(t, d, nil, least+1); whole {
		t.Fatal("a file one byte over a block says nothing about its empty line")
	}
	for _, props := range gridCases {
		least := smallestEntry(t, d, props)
		for k := range int64(2100) {
			body := entryFile(t, d, least+k, uint64(k)*4, props, k%2 == 1)
			if why := emptyLinesAreNamed(t, d, props, int64(len(body))); why != "" {
				t.Fatalf("with %v: %s", props, why)
			}
		}
		largestIsCounted(t, d, props)
	}
}

// restOf is what the note about empty lines says of a file of this size: their
// bytes and the two sizes that need none. A file without the note is a whole one.
func restOf(t *testing.T, d format.Descriptor, props map[string]string, size int64) ([]int64, bool) {
	t.Helper()
	p, err := d.Plan(format.Request{Bytes: size, Properties: props})
	if err != nil {
		t.Fatalf("%v refused %d B: %v", props, size, err)
	}
	for _, n := range p.Notes {
		if n.Code == "empty_lines_at_the_end" {
			var out []int64
			for _, number := range regexp.MustCompile(`(\d+) B`).FindAllStringSubmatch(n.Detail.String(), -1) {
				v, _ := strconv.ParseInt(number[1], 10, 64)
				out = append(out, v)
			}
			return out, false
		}
	}
	return nil, true
}

func emptyLinesAreNamed(t *testing.T, d format.Descriptor, props map[string]string, size int64) string {
	t.Helper()
	said, whole := restOf(t, d, props, size)
	if whole {
		return ""
	}
	if len(said) != 3 || said[1]+said[0] != size || said[2] <= size {
		return fmt.Sprintf("a file of %d B names %v", size, said)
	}
	for _, named := range said[1:] {
		if _, whole := restOf(t, d, props, named); !whole {
			return fmt.Sprintf("a file of %d B says %d B needs no empty lines, and it does", size, named)
		}
	}
	return ""
}

// largestIsCounted asks for more than any file has, and then for the largest one
// the refusal names. Its counts have to fit the digits the format has for them.
func largestIsCounted(t *testing.T, d format.Descriptor, props map[string]string) {
	t.Helper()
	_, err := d.Plan(format.Request{Bytes: 1 << 40, Properties: props})
	var large *format.AboveMaximumError
	if !errors.As(err, &large) {
		t.Fatalf("a terabyte with %v was answered with %v", props, err)
	}
	p, err := d.Plan(format.Request{Bytes: large.Maximum, Properties: props})
	if err != nil {
		t.Fatalf("the refusal names %d B as the most and that is refused too: %v", large.Maximum, err)
	}
	if payments, batches := p.Properties["entries"].(int64), p.Properties["batches"].(int64); payments > 9_999_999 || batches > 999_999 {
		t.Errorf("the largest file with %v has %d payments in %d batches", props, payments, batches)
	}
	if _, err := d.Plan(format.Request{Bytes: large.Maximum + 1, Properties: props}); err == nil {
		t.Errorf("%d B is named as the most with %v, and one byte more is taken", large.Maximum, props)
	}
}

// FuzzPaymentDate gives the day of payment anything at all. It is typed by a
// person and written into every payment of the file, so it is either refused
// before anything is made or stands in the file as the day it names.
func FuzzPaymentDate(f *testing.F) {
	for _, day := range []string{"2027-01-04", "2028-02-29", "2027-02-29", "2027-1-4", "1999-12-31", "2100-01-01", "", " 2027-01-04", "2027-01-04\n", "20270104", "0000-00-00"} {
		f.Add(day)
	}
	d, err := format.Get("elixir0")
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, day string) {
		props := map[string]string{"payment_date": day}
		want := day
		if day == "" {
			want = "2027-01-04"
		}
		read, wrong := time.Parse(time.DateOnly, want)
		legal := wrong == nil && read.Year() >= 2000 && read.Year() <= 2099
		p, err := d.Plan(format.Request{Bytes: 400, Properties: props})
		if legal != (err == nil) {
			t.Fatalf("the day %q was answered with %v", day, err)
		}
		if err != nil {
			var bad *format.PropertyValueError
			if !errors.As(err, &bad) {
				t.Fatalf("the day %q was refused with %v, which does not name the setting", day, err)
			}
			return
		}
		var out bytes.Buffer
		if err := d.Generator.Write(context.Background(), &out, p); err != nil {
			t.Fatal(err)
		}
		if stamp := "," + read.Format("20060102") + ","; !strings.Contains(out.String(), stamp) {
			t.Fatalf("%q was asked for, and no order is paid on %s:\n%s", day, stamp, out.String())
		}
	})
}
