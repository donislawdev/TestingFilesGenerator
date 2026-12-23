package guard

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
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
			dir := t.TempDir()
			least, before := smallestEntry(t, d, props), int64(0)
			var asked []oracle.StrictRequest
			for k := range int64(sizes) {
				body := entryFile(t, d, least+k, uint64(k)*4, props, k%2 == 1)
				rows := rowsAt(t, d, least+k, props)
				if rows < before {
					t.Fatalf("%d B holds %d rows and one byte less holds %d", least+k, rows, before)
				}
				if before = rows; k%11 != 0 {
					continue
				}
				path := filepath.Join(dir, fmt.Sprint(k))
				if err := os.WriteFile(path, body, 0o600); err != nil {
					t.Fatal(err)
				}
				asked = append(asked, oracle.StrictRequest{Format: d.ID, Path: path, Settings: props})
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
					t.Errorf("%s with %v: %s %s", filepath.Base(asked[i].Path), props, a.Verdict, a.Reason)
				}
			}
			t.Logf("%d sizes made, %d files judged, %d rows in the largest", sizes, len(answers), before)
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
	p, err := d.Plan(format.Request{Bytes: large.Maximum, Properties: small})
	if err != nil {
		t.Fatalf("the refusal names %d B as the most and that is refused too: %v", large.Maximum, err)
	}
	if groups := p.Properties["row_groups"].(int64); groups != 1<<15-1 {
		t.Errorf("the largest table has %d groups", groups)
	}
	if _, err := d.Plan(format.Request{Bytes: large.Maximum + 1, Properties: small}); err == nil {
		t.Errorf("%d B is named as the most, and one byte more is taken", large.Maximum)
	}
	if _, err := d.Plan(format.Request{Bytes: 1 << 30}); err != nil {
		t.Errorf("a gigabyte in groups of the usual size is refused: %v", err)
	}
}
