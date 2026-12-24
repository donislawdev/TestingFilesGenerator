package guard

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

func parquetFormat(t *testing.T) format.Descriptor {
	t.Helper()
	d, err := format.Get("parquet")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Every setting makes the table it says it makes. The checker decodes every page
// from the specification and compares it with the end of the file, which no
// reader does, and the canaries are in judgeEntryFiles.
func TestEveryParquetTableIsMadeTheWayItWasOrdered(t *testing.T) {
	d := parquetFormat(t)
	rng := rand.New(rand.NewPCG(24, 12))
	cases := everyValue(d)
	for range 60 {
		cases = append(cases, drawnTogether(d, rng))
	}
	judgeEntryFiles(t, d, cases)
}

// Two faults a checker can miss: a group too short to hold eight rows, whose
// empty values were ordered otherwise, and a frame of zstd whose last block does
// not say it is the last, which a loop over blocks never leaves. The canary is
// each of these files as it was made, which the checker takes.
func TestTheParquetCheckerRefusesWhatALooseOneTakes(t *testing.T) {
	d, dir := parquetFormat(t), t.TempDir()
	made := func(props map[string]string) []byte {
		return entryFile(t, d, smallestEntry(t, d, props)+300, 5, props, false)
	}
	short := map[string]string{"group_rows": "3", "nulls": "all"}
	packed := map[string]string{"compression": "zstd"}
	endless := made(packed)
	// The magic of a frame, how it states its size, the size, and the first byte
	// of the head of its only block.
	frame := bytes.Index(endless, []byte{0x28, 0xb5, 0x2f, 0xfd, 0xa0})
	if frame < 0 || endless[frame+9]&1 != 1 {
		t.Fatal("no frame of zstd with one block was found, so there is nothing to spoil")
	}
	endless[frame+9] &^= 1
	cases := []struct {
		body    []byte
		told    map[string]string
		verdict string
		says    string
	}{
		{made(short), short, oracle.StrictOK, "rows"},
		{made(short), map[string]string{"group_rows": "3", "nulls": "some"}, oracle.StrictFail, "the first row of the file has no city"},
		{made(short), map[string]string{"group_rows": "3", "nulls": "none"}, oracle.StrictFail, "nulls is none"},
		{made(packed), packed, oracle.StrictOK, "rows"},
		{endless, packed, oracle.StrictFail, "ends before its last block"},
	}
	asked := make([]oracle.StrictRequest, len(cases))
	for i, c := range cases {
		asked[i] = oracle.StrictRequest{Format: d.ID, Path: filepath.Join(dir, fmt.Sprint(i)), Settings: c.told}
		if err := os.WriteFile(asked[i].Path, c.body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	answers, available, err := oracle.StrictBatch(t.Context(), asked)
	if err != nil {
		t.Fatal(err)
	}
	if !available {
		t.Skip("the structural check needs python")
	}
	for i, a := range answers {
		if a.Verdict != cases[i].verdict || !strings.Contains(a.Reason, cases[i].says) {
			t.Errorf("file %d told to be %v: %s %s", i, cases[i].told, a.Verdict, a.Reason)
		}
	}
}

// parquetSizes are the settings that move the sizes of the parts of a table:
// groups of a few rows, so that most sizes begin a new one, and the longest and
// the shortest rows.
var parquetSizes = []map[string]string{
	{}, {"group_rows": "3", "compression": "none"}, {"group_rows": "1", "compression": "gzip", "dictionary": "false"},
	{"nulls": "all", "compression": "zstd", "letters": "international"}, {"timestamp_type": "int96", "pitfall": "letter-case", "group_rows": "9"},
}

// The lengths in a table take more bytes when they grow, so a longer text does
// not reach every size, and the bytes that are left stand before the end of the
// file. Both change from one size to the next, so all of them are asked for.
func TestAParquetTableIsMadeAtEverySize(t *testing.T) {
	const sizes = 2500
	d := parquetFormat(t)
	for i, props := range parquetSizes {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			judgeEverySize(t, d, props, sizes)
			least, before := smallestEntry(t, d, props), int64(0)
			for k := range int64(sizes) {
				rows := rowsAt(t, d, least+k, props)
				if rows < before {
					t.Fatalf("%d B holds %d rows and one byte less holds %d", least+k, rows, before)
				}
				before = rows
			}
			t.Logf("%d rows in the largest", before)
		})
	}
}

func rowsAt(t *testing.T, d format.Descriptor, size int64, props map[string]string) int64 {
	t.Helper()
	p, err := d.Plan(format.Request{Bytes: size, Properties: props})
	if err != nil {
		t.Fatalf("%v refused %d B: %v", props, size, err)
	}
	return p.Properties["rows"].(int64)
}

// notTheLargestTable is why size is not the size of the largest table of these
// settings, or nothing when it is.
func notTheLargestTable(d format.Descriptor, size int64, props map[string]string) string {
	p, err := d.Plan(format.Request{Bytes: size, Properties: props})
	if err != nil {
		return fmt.Sprintf("it is refused: %v", err)
	}
	if groups := p.Properties["row_groups"].(int64); groups != 1<<15-1 {
		return fmt.Sprintf("it has %d groups", groups)
	}
	if _, err := d.Plan(format.Request{Bytes: size + 1, Properties: props}); err == nil {
		return "one byte more is taken"
	}
	return ""
}

// The number of a row group has two bytes, so small groups end the largest table
// early. The refusal names a size that is taken, and with larger groups the
// first size is taken as well.
func TestATableOfTooManyRowGroupsNamesTheLargestOne(t *testing.T) {
	d := parquetFormat(t)
	small := map[string]string{"group_rows": "1"}
	_, err := d.Plan(format.Request{Bytes: 1 << 30, Properties: small})
	var large *format.AboveMaximumError
	if !errors.As(err, &large) {
		t.Fatalf("a gigabyte in groups of one row was answered with %v", err)
	}
	// The canaries are the two sizes beside it.
	for size, isLargest := range map[int64]bool{large.Maximum: true, large.Maximum - 1: false, large.Maximum + 1: false} {
		if why := notTheLargestTable(d, size, small); (why == "") != isLargest {
			t.Errorf("the refusal names %d B as the most, and of %d B this was found: %q", large.Maximum, size, why)
		}
	}
	if _, err := d.Plan(format.Request{Bytes: 1 << 30}); err != nil {
		t.Errorf("a gigabyte in groups of the usual size is refused: %v", err)
	}
}
