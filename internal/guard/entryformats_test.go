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
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

// entryFormats are the text files made of whole entries, which share one
// mechanism (internal/format/entryfile) and so share these guards.
var entryFormats = []string{"env", "ini", "srt", "ics", "vcf", "fastq", "mt940", "elixir0", "nacha"}

// everyValue is one map for every value of every setting a format declares,
// read from the registry, so a setting added tomorrow is asked about without a
// line changing here. A number is asked at both ends of its range.
func everyValue(d format.Descriptor) []map[string]string {
	out := []map[string]string{{}}
	for _, p := range d.Properties {
		for _, v := range settingValues(p) {
			out = append(out, map[string]string{p.Name: v})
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
		least := smallestEntry(t, d, props)
		// Two apart, because UTF-16 has no file of an odd size.
		for j, size := range []int64{least, least + 2, least + 94, least + 20000} {
			path := filepath.Join(dir, fmt.Sprintf("%d_%d", i, j))
			body := entryFile(t, d, size, uint64(i*10+j), props, j%2 == 1)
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

// otherThanMade is a line ending this format does not write by itself.
func otherThanMade(t *testing.T, d format.Descriptor) map[string]string {
	t.Helper()
	for _, p := range d.Properties {
		if p.Name == "line_ending" {
			return map[string]string{p.Name: p.Choices[(slices.Index(p.Choices, p.Default)+1)%len(p.Choices)]}
		}
	}
	t.Fatalf("%s has no line_ending", d.ID)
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
// readers installed. Anywhere else it skips, and says so.
func TestEveryTextFileOfWholeEntriesSurvivesItsReferenceTool(t *testing.T) {
	dir := t.TempDir()
	type job struct {
		id    string
		tool  oracle.Checker
		props map[string]string
		path  string
	}
	var jobs []job
	for _, id := range entryFormats {
		d, err := format.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		tool := mustOracle(t, d)
		for i, props := range everyValue(d) {
			path := filepath.Join(dir, id+strconv.Itoa(i))
			body := entryFile(t, d, smallestEntry(t, d, props)+4000, uint64(i), props, true)
			if err := os.WriteFile(path, body, 0o600); err != nil {
				t.Fatal(err)
			}
			jobs = append(jobs, job{id, tool, props, path})
		}
	}
	spoiledEnvIsRefused(t, dir)
	var wait sync.WaitGroup
	gate := make(chan struct{}, 6)
	read := make([]oracle.Result, len(jobs))
	for i, j := range jobs {
		wait.Go(func() {
			gate <- struct{}{}
			read[i] = j.tool.Check(j.path)
			<-gate
		})
	}
	wait.Wait()
	refused := map[string][]string{}
	for i, j := range jobs {
		if !read[i].Available {
			t.Skipf("%s is not installed, so nothing read a %s - a skip, not a pass", read[i].Tool, j.id)
		}
		pitfall := j.props["pitfall"]
		switch expected := slices.Contains(refusedBy[j.id], pitfall); {
		case read[i].Err != nil && !expected:
			t.Errorf("%s with %v: %v", j.id, j.props, read[i].Err)
		case read[i].Err != nil:
			refused[j.id] = append(refused[j.id], pitfall)
		}
	}
	for id, want := range refusedBy {
		if !slices.Equal(refused[id], want) {
			t.Errorf("the reader of %s refuses the pitfalls %v and is known to refuse %v", id, refused[id], want)
		}
	}
	t.Logf("%d files read, pitfalls refused: %v", len(jobs), slices.Sorted(maps.Keys(refused)))
}
