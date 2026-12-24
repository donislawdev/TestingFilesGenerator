package guard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

// entryFormats are the text files made of whole entries, which share one
// mechanism (internal/format/entryfile) and so share these guards.
var entryFormats = []string{"env", "ini", "srt", "ics", "vcf", "fastq", "mt940", "elixir0", "nacha", "ps1"}

// everyValue is one map for every value of every setting a format declares,
// read from the registry, so a setting added tomorrow is asked about without a
// line changing here. A number is asked at both ends of its range.
func everyValue(d format.Descriptor) []map[string]string {
	out := []map[string]string{{}}
	for _, p := range d.Properties {
		for _, v := range settingValues(p) {
			props := map[string]string{p.Name: v}
			// A setting that changes something only beside another value is
			// asked about beside that one.
			for _, needs := range p.OnlyWhen.Any {
				props[needs[0].Setting] = needs[0].Values[0]
				break
			}
			out = append(out, props)
		}
	}
	return out
}

func settingValues(p format.Property) []string {
	switch p.Kind {
	case format.PropertyBool:
		return []string{"false", "true"}
	case format.PropertyInt:
		return []string{strconv.FormatInt(p.Min, 10), strconv.FormatInt(p.Max, 10)}
	case format.PropertyText:
		// The one text these formats take is a day. The last one is a leap day.
		return []string{"2000-01-01", "2099-12-31", "2028-02-29"}
	default:
		return p.Choices
	}
}

// drawnTogether is settings drawn at random, all of them at once, because two
// that are right alone can be wrong side by side. A number is drawn from the
// low end of its range: the far end is asked about alone, and a file of it is
// megabytes for the checker to read.
func drawnTogether(d format.Descriptor, rng *rand.Rand) map[string]string {
	props := map[string]string{}
	for _, p := range d.Properties {
		if p.Kind == format.PropertyInt {
			props[p.Name] = strconv.FormatInt(p.Min+rng.Int64N(min(p.Max-p.Min, 200)+1), 10)
			continue
		}
		values := settingValues(p)
		props[p.Name] = values[rng.IntN(len(values))]
	}
	return props
}

func entryFile(t *testing.T, d format.Descriptor, size int64, seed uint64, props map[string]string, label bool) []byte {
	t.Helper()
	r := format.Request{Bytes: size, Seed: seed, Label: label, Properties: props}
	if label && seed%4 == 3 {
		// The longest label there is, longer than a line of two of these formats.
		r.Damage = "zero-head:bytes=64+append-junk:bytes=16+truncate:percent=25"
	}
	p, err := d.Plan(r)
	if err != nil {
		t.Fatalf("%s with %v refused %d B: %v", d.ID, props, size, err)
	}
	var out bytes.Buffer
	if err := d.Generator.Write(context.Background(), &out, p); err != nil {
		t.Fatalf("%s with %v at %d B: %v", d.ID, props, size, err)
	}
	if int64(out.Len()) != size {
		t.Fatalf("%s with %v made %d B, and %d B were ordered", d.ID, props, out.Len(), size)
	}
	return out.Bytes()
}

// judgeEverySize makes a file of every size from the smallest one up, which
// entryFile holds to its length, and has the structural check read one in eleven
// of them. The canary is the first of those with its last byte gone.
func judgeEverySize(t *testing.T, d format.Descriptor, props map[string]string, sizes int64) {
	t.Helper()
	dir, least := t.TempDir(), smallestEntry(t, d, props)
	var asked []oracle.StrictRequest
	keep := func(name string, body []byte) {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
		asked = append(asked, oracle.StrictRequest{Format: d.ID, Path: path, Settings: props})
	}
	for k := range sizes {
		body := entryFile(t, d, least+k, uint64(k)*4, props, k%2 == 1)
		if k == 0 {
			keep("canary", body[:len(body)-1])
		}
		if k%11 == 0 {
			keep(fmt.Sprint(least+k), body)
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
		if (a.Verdict == oracle.StrictOK) != (i > 0) {
			t.Errorf("%s of %s B with %v: %s %s", d.ID, filepath.Base(asked[i].Path), props, a.Verdict, a.Reason)
		}
	}
	t.Logf("%d sizes made, %d files judged", sizes, len(answers)-1)
}

// smallestEntry is the smallest file a format makes with these settings, taken
// from its own refusal of one byte less than anything.
func smallestEntry(t *testing.T, d format.Descriptor, props map[string]string) int64 {
	t.Helper()
	least := int64(0)
	// The size a refusal names is the one the next run is given, so it has to
	// be the same whatever the file is filled with.
	for seed := range uint64(60) {
		_, err := d.Plan(format.Request{Bytes: 4, Seed: seed, Properties: props})
		var small *format.BelowMinimumError
		if !errors.As(err, &small) {
			t.Fatalf("%s with %v answered 4 B with %v rather than with its smallest size", d.ID, props, err)
		}
		if seed > 0 && small.Minimum != least {
			t.Fatalf("%s with %v needs %d B with one seed and %d B with another", d.ID, props, least, small.Minimum)
		}
		least = small.Minimum
	}
	return least
}

// Every setting makes the file it says it makes, at the smallest size, just
// above it and with many entries, with a label and without one. The structural
// checker is told the settings and reads the file on its own.
func TestEveryTextFileOfWholeEntriesIsMadeTheWayItWasOrdered(t *testing.T) {
	for _, id := range entryFormats {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			d, err := format.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			rng := rand.New(rand.NewPCG(23, 12))
			cases := everyValue(d)
			for range 60 {
				cases = append(cases, drawnTogether(d, rng))
			}
			judgeEntryFiles(t, d, cases)
		})
	}
}

func judgeEntryFiles(t *testing.T, d format.Descriptor, cases []map[string]string) {
	t.Helper()
	judgeFiles(t, d, cases, func(i int, props map[string]string) [][]byte {
		var out [][]byte
		least := smallestEntry(t, d, props)
		// Two apart, because UTF-16 has no file of an odd size.
		for j, size := range []int64{least, least + 2, least + 94, least + 20000} {
			out = append(out, entryFile(t, d, size, uint64(i*10+j), props, j%2 == 1))
		}
		return out
	})
}

// judgeFiles has the structural check read the files made of each of these
// settings, beside two it has to refuse.
func judgeFiles(t *testing.T, d format.Descriptor, cases []map[string]string, made func(i int, props map[string]string) [][]byte) {
	t.Helper()
	dir := t.TempDir()
	// The canaries, read before anything else: a file with its last byte gone,
	// and a whole one the checker is told was ordered otherwise.
	whole := entryFile(t, d, smallestEntry(t, d, nil)+2000, 1, nil, true)
	asked := []oracle.StrictRequest{
		{Format: d.ID, Path: filepath.Join(dir, "cut")},
		{Format: d.ID, Path: filepath.Join(dir, "other"), Settings: otherThanMade(t, d)},
	}
	for i, body := range [][]byte{whole[:len(whole)-1], whole} {
		if err := os.WriteFile(asked[i].Path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for i, props := range cases {
		for j, body := range made(i, props) {
			path := filepath.Join(dir, fmt.Sprintf("%d_%d", i, j))
			if err := os.WriteFile(path, body, 0o600); err != nil {
				t.Fatal(err)
			}
			asked = append(asked, oracle.StrictRequest{Format: d.ID, Path: path, Settings: props})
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
		want := oracle.StrictOK
		if i < 2 {
			want = oracle.StrictFail
		}
		if a.Verdict != want {
			t.Errorf("%s in %s with %v: %s %s", d.ID, filepath.Base(asked[i].Path), asked[i].Settings, a.Verdict, a.Reason)
		}
	}
	t.Logf("%d files judged", len(answers))
}

// otherThanMade is a line ending this format does not write by itself, or a
// compression for the one that has no lines.
func otherThanMade(t *testing.T, d format.Descriptor) map[string]string {
	t.Helper()
	for _, p := range d.Properties {
		if p.Name == "line_ending" || p.Name == "compression" || p.Name == "modality" {
			return map[string]string{p.Name: p.Choices[(slices.Index(p.Choices, p.Default)+1)%len(p.Choices)]}
		}
	}
	t.Fatalf("%s has no line_ending, no compression and no modality", d.ID)
	return nil
}

// refusedBy is the pitfalls the reference tool of a format refuses. They are
// what the setting is for, so a pitfall that stops being refused is one that
// stopped being written.
var refusedBy = map[string][]string{
	"ini":   {"duplicate-key", "duplicate-section", "key-before-section", "key-only", "letter-case", "percent-sign"},
	"srt":   {"empty-cue", "end-before-start"},
	"ics":   {"end-before-start", "no-dtstamp", "no-uid", "repeated-uid"},
	"vcf":   {"no-fn"},
	"fastq": {"empty-read", "other-name-after-plus", "quality-length"},
	"mt940": {"dot-in-amount", "missing-statement"},
	// Every one of them, because no bank should pay any.
	"parquet": {"duplicate-column", "invalid-utf8", "text-as-bytes", "wrong-row-count", "wrong-statistics"},
	"ps1":     {"throws", "unclosed-brace", "unknown-command"},
	"dicom":   {"no-preamble", "short-pixels", "wrong-syntax"},
	"nacha":   {"wrong-batch-number", "wrong-check-digit", "wrong-hash", "wrong-total"},
	"elixir0": {"comma-in-amount", "impossible-date", "long-title", "quote-in-name", "wrong-check-digits", "zero-amount"},
}

// spoiledEnvIsRefused is the canary of the one format whose reader refuses no
// pitfall: a value changed after the file was made has to be noticed.
func spoiledEnvIsRefused(t *testing.T, dir string) {
	t.Helper()
	d, err := format.Get("env")
	if err != nil {
		t.Fatal(err)
	}
	body := entryFile(t, d, smallestEntry(t, d, nil)+2000, 1, nil, true)
	spoiled := bytes.Replace(body, []byte(".example.com"), []byte(".example.org"), 1)
	path := filepath.Join(dir, "spoiled")
	if err := os.WriteFile(path, spoiled, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := mustOracle(t, d).Check(path); got.Available && got.Err == nil {
		t.Fatal("the reader of env accepted a file whose first host was changed by hand")
	}
}

// A reader nobody here wrote reads every value of every setting, and refuses
// the pitfalls it is known to refuse.
//
// Named to match ReferenceTool, because that is the one job in CI with these
// readers installed. Anywhere else a format whose reader is missing skips, and
// says so.
func TestEveryTextFileOfWholeEntriesSurvivesItsReferenceTool(t *testing.T) {
	spoiledEnvIsRefused(t, t.TempDir())
	// Shared by all formats, because each reader is a program to start.
	gate := make(chan struct{}, 6)
	for _, id := range append(slices.Clone(entryFormats), "parquet") {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			d, err := format.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			readBackByItsTool(t, d, gate)
		})
	}
}

func readBackByItsTool(t *testing.T, d format.Descriptor, gate chan struct{}) {
	t.Helper()
	dir, tool, cases := t.TempDir(), mustOracle(t, d), everyValue(d)
	read := make([]oracle.Result, len(cases))
	var wait sync.WaitGroup
	for i, props := range cases {
		path := filepath.Join(dir, d.ID+strconv.Itoa(i)+d.Extension)
		body := entryFile(t, d, smallestEntry(t, d, props)+4000, uint64(i), props, true)
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
		wait.Go(func() {
			gate <- struct{}{}
			read[i] = tool.Check(path)
			<-gate
		})
	}
	wait.Wait()
	var refused []string
	for i, props := range cases {
		if !read[i].Available {
			t.Skipf("%s is not installed, so nothing read a %s - a skip, not a pass", read[i].Tool, d.ID)
		}
		pitfall := props["pitfall"]
		switch expected := slices.Contains(refusedBy[d.ID], pitfall); {
		case read[i].Err != nil && !expected:
			t.Errorf("%s with %v: %v", d.ID, props, read[i].Err)
		case read[i].Err != nil:
			refused = append(refused, pitfall)
		}
	}
	if !slices.Equal(refused, refusedBy[d.ID]) {
		t.Errorf("the reader of %s refuses the pitfalls %v and is known to refuse %v", d.ID, refused, refusedBy[d.ID])
	}
	t.Logf("%d files read, pitfalls refused: %v", len(cases), refused)
}
