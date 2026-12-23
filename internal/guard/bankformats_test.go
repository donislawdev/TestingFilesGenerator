package guard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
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
			// The canary, asked first: a file whose last byte is gone.
			asked := []oracle.StrictRequest{{Format: id, Path: filepath.Join(dir, "cut")}}
			whole := entryFile(t, d, smallestEntry(t, d, nil)+sizes, 0, nil, false)
			if err := os.WriteFile(asked[0].Path, whole[:len(whole)-1], 0o600); err != nil {
				t.Fatal(err)
			}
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
			if answers[0].Verdict != oracle.StrictFail {
				t.Fatalf("a %s file with its last byte gone was answered with %s %s", id, answers[0].Verdict, answers[0].Reason)
			}
			for i, a := range answers[1:] {
				if i++; a.Verdict != oracle.StrictOK {
					t.Errorf("%s with %v: %s %s", filepath.Base(asked[i].Path), asked[i].Settings, a.Verdict, a.Reason)
				}
			}
			t.Logf("%d sizes made, %d files judged", len(cases)*sizes, len(answers))
		})
	}
}

// gridCases are the settings that move the grid of a NACHA file.
var gridCases = []map[string]string{
	{}, {"line_ending": "lf", "addenda": "true"}, {"line_ending": "none", "batch_entries": "1"}, {"batch_entries": "3"},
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
	// Here the file is said to end with one byte more of them than it does.
	over := format.Request{Bytes: smallestEntry(t, d, nil) + 1}
	if why := emptyLinesAreNamed(t, d, over, 1); why != "" {
		t.Fatal(why)
	}
	if why := emptyLinesAreNamed(t, d, over, 2); why == "" {
		t.Fatal("a file with one byte of empty lines was taken for one with two")
	}
	for _, props := range gridCases {
		least := smallestEntry(t, d, props)
		for k := range int64(2100) {
			body := entryFile(t, d, least+k, uint64(k)*4, props, k%2 == 1)
			r := format.Request{Bytes: int64(len(body)), Seed: uint64(k) * 4, Label: k%2 == 1, Properties: props}
			if why := emptyLinesAreNamed(t, d, r, emptyLinesOf(body, props)); why != "" {
				t.Fatalf("with %v: %s", props, why)
			}
		}
		largestIsCounted(t, d, format.Request{Properties: props})
		largestIsCounted(t, d, format.Request{Properties: props, Label: true})
	}
}

// emptyLinesOf is how many bytes stand after the last record of a file, read
// off the file. The record keeps the line ending it has.
func emptyLinesOf(body []byte, props map[string]string) int64 {
	ending := map[string]int{"": 2, "crlf": 2, "lf": 1, "none": 0}[props["line_ending"]]
	return int64(len(body) - len(bytes.TrimRight(body, "\r\n")) - ending)
}

// restOf is what the note about empty lines says of a file of this size: their
// bytes and the two sizes that need none. A file without the note is a whole one.
func restOf(t *testing.T, d format.Descriptor, r format.Request) ([]int64, bool) {
	t.Helper()
	p, err := d.Plan(r)
	if err != nil {
		t.Fatalf("%v refused %d B: %v", r.Properties, r.Bytes, err)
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

// emptyLinesAreNamed is what is wrong with the note about a file that ends with
// this many bytes of empty lines.
func emptyLinesAreNamed(t *testing.T, d format.Descriptor, r format.Request, empty int64) string {
	t.Helper()
	size := r.Bytes
	said, whole := restOf(t, d, r)
	if whole && empty == 0 {
		return ""
	}
	if len(said) != 3 || said[0] != empty || said[1]+said[0] != size || said[2] <= size {
		return fmt.Sprintf("a file of %d B with %d B of empty lines names %v", size, empty, said)
	}
	for _, named := range said[1:] {
		r.Bytes = named
		if _, whole := restOf(t, d, r); !whole {
			return fmt.Sprintf("a file of %d B says %d B needs no empty lines, and it does", size, named)
		}
	}
	return ""
}

// largestIsCounted asks for more than any file has, and then for the largest one
// the refusal names. Its counts have to fit the digits the format has for them
// and one of them has to be used up, or a larger file could be made. A little
// below it the note may not name a size over it.
func largestIsCounted(t *testing.T, d format.Descriptor, r format.Request) {
	t.Helper()
	props := r.Properties
	r.Bytes = 1 << 40
	_, err := d.Plan(r)
	var large *format.AboveMaximumError
	if !errors.As(err, &large) {
		t.Fatalf("a terabyte with %v was answered with %v", props, err)
	}
	r.Bytes = large.Maximum
	p, err := d.Plan(r)
	if err != nil {
		t.Fatalf("the refusal names %d B as the most and that is refused too: %v", large.Maximum, err)
	}
	// A record is 94 characters and its line ending, and the pitfall leaves a
	// block unfinished, so the blocks are counted up.
	record := int64(94) + map[string]int64{"": 2, "crlf": 2, "lf": 1, "none": 0}[props["line_ending"]]
	blocks := (large.Maximum + 10*record - 1) / (10 * record)
	payments, batches := p.Properties["entries"].(int64), p.Properties["batches"].(int64)
	if payments > 9_999_999 || batches > 999_999 || blocks > 999_999 || (batches < 999_999 && blocks < 999_999) {
		t.Errorf("the largest file with %v has %d payments in %d batches and %d blocks", props, payments, batches, blocks)
	}
	for below := int64(1); below < 3000; below += 97 {
		r.Bytes = large.Maximum - below
		if said, whole := restOf(t, d, r); !whole {
			if why := emptyLinesAreNamed(t, d, r, said[0]); why != "" {
				t.Errorf("with %v: %s", props, why)
			}
		}
	}
	r.Bytes = large.Maximum + 1
	if _, err := d.Plan(r); err == nil {
		t.Errorf("%d B is named as the most with %v, and one byte more is taken", large.Maximum, props)
	}
}

// A sample larger than the largest NACHA file is refused as too large, and the
// size the refusal names is one the whole set can have.
func TestAnEncodingSampleTooLargeForAFormatNamesTheMostItTakes(t *testing.T) {
	_, err := preset.Expand("text-encoding", preset.Args{"sample": "1gb"})
	var refused *preset.ImpossibleError
	if !errors.As(err, &refused) || refused.Detail.ID() != "preset.WrittenAsCannotBeLargerThan" {
		t.Fatalf("a sample of 1 GiB was answered with %v", err)
	}
	named := regexp.MustCompile(`(\d+) B`).FindStringSubmatch(refused.Hint.String())
	if named == nil {
		t.Fatalf("the refusal names no size: %v", refused.Hint)
	}
	if _, err := preset.Expand("text-encoding", preset.Args{"sample": named[1] + "b"}); err != nil {
		t.Errorf("the refusal asks for %s B or less, and that is refused too: %v", named[1], err)
	}
}

// brokenLines are the ways brokenFile breaks a file.
var brokenLines = []func(rng *rand.Rand, lines [][]byte, at int) [][]byte{
	func(_ *rand.Rand, l [][]byte, at int) [][]byte { return slices.Delete(l, at, at+1) },
	func(_ *rand.Rand, l [][]byte, at int) [][]byte { return slices.Insert(l, at, l[at]) },
	func(_ *rand.Rand, l [][]byte, at int) [][]byte { l[at] = l[at][max(len(l[at])-2, 0):]; return l },
	func(rng *rand.Rand, l [][]byte, at int) [][]byte {
		other := rng.IntN(len(l))
		l[at], l[other] = l[other], l[at]
		return l
	},
	func(rng *rand.Rand, l [][]byte, at int) [][]byte {
		l[at] = slices.Delete(slices.Clone(l[at]), 0, rng.IntN(len(l[at])+1))
		return l
	},
	func(rng *rand.Rand, l [][]byte, at int) [][]byte {
		return slices.Delete(l, at, at+1+rng.IntN(len(l)-at))
	},
}

// brokenFile is a file with a line gone, doubled, emptied, moved or shortened,
// or with a run of them gone.
func brokenFile(rng *rand.Rand, body []byte) []byte {
	lines := bytes.SplitAfter(slices.Clone(body), []byte("\n"))
	way := brokenLines[rng.IntN(len(brokenLines))]
	return bytes.Join(way(rng, lines, rng.IntN(len(lines))), nil)
}

// A checker that falls over a broken file has said nothing about it, and the
// guards that ask whether damage is noticed would count that as an answer.
func TestTheBankCheckersAnswerForABrokenFile(t *testing.T) {
	cases := map[string][]map[string]string{"nacha": gridCases}
	maps.Copy(cases, limitedFormats)
	for id, settings := range cases {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			d, err := format.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			dir, rng := t.TempDir(), rand.New(rand.NewPCG(306, 12))
			// The canary: settings the checker does not know make it fall over.
			asked := []oracle.StrictRequest{{Format: id, Path: filepath.Join(dir, "0"), Settings: map[string]string{"line_ending": "cr"}}}
			bodies := [][]byte{entryFile(t, d, smallestEntry(t, d, nil), 0, nil, false)}
			for _, props := range settings {
				whole := entryFile(t, d, smallestEntry(t, d, props)+1500, 0, props, true)
				for range 120 {
					asked = append(asked, oracle.StrictRequest{Format: id, Path: filepath.Join(dir, strconv.Itoa(len(asked))), Settings: props})
					bodies = append(bodies, brokenFile(rng, whole))
				}
			}
			for i, body := range bodies {
				if err := os.WriteFile(asked[i].Path, body, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			answers, available, err := oracle.StrictBatch(context.Background(), asked)
			if err != nil {
				t.Fatal(err)
			}
			if !available {
				t.Skip("the structural check needs python")
			}
			if answers[0].Verdict != oracle.StrictCrash {
				t.Fatalf("a setting nobody knows was answered with %s %s", answers[0].Verdict, answers[0].Reason)
			}
			for i, a := range answers[1:] {
				if a.Verdict == oracle.StrictCrash {
					t.Errorf("with %v: %s\n%s", asked[i+1].Settings, a.Reason, bodies[i+1])
				}
			}
		})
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
