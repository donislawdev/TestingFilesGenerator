package guard

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// A table and a medical image that will be cut have padding in front of their
// content too, so the cut takes its share of it. What the damage is given is
// still a whole file, and the only one of its layout, so the structural check
// reads every page and every attribute of it. The canaries are in judgeFiles.
func TestAnEntryFileLaidOutForACutIsWhole(t *testing.T) {
	for id, settings := range map[string][]map[string]string{
		"parquet": parquetSizes,
		"dicom": {
			{}, {"width": "80", "height": "60"}, {"transfer_syntax": "implicit-little", "pitfall": "no-preamble"},
			{"transfer_syntax": "explicit-big", "width": "80", "height": "60"}, {"transfer_syntax": "rle", "width": "31"},
			{"transfer_syntax": "jpeg-lossless", "modality": "ultrasound", "frames": "2"},
		},
	} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			d, err := format.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			front := 0
			judgeFiles(t, d, settings, func(i int, props map[string]string) [][]byte {
				// A compressed picture whose sides are named takes as much as it
				// packs to, so the smallest file of one seed can be too small for
				// another. A few bytes more are enough for all of them.
				least := smallestDicom(t, d, uint64(i), props, true) + 64
				var out [][]byte
				// Even and odd, where the padding is short and where it is long.
				for j, size := range []int64{least, least + 7, least + 40, least + 1501, least + 20000} {
					for _, share := range []int64{1, 10, 50, 90, 99} {
						body, regions := laidOutForACut(t, d, format.Request{Bytes: size, Seed: uint64(i*10 + j), CutAt: size * share / 100, Label: j%2 == 0, Properties: props})
						if paddingInFront(regions) {
							front++
						}
						out = append(out, body)
					}
				}
				return out
			})
			if front == 0 {
				t.Error("no file had padding in front of its content, so nothing laid out for a cut was read")
			}
			t.Logf("%d files with padding in front", front)
		})
	}
}

// Readers nobody here wrote take the padding in front for what it is. Its canary
// is the same file with the padding in front taken out, whose places in the file
// no longer hold.
func TestReadersTakeAnEntryFileLaidOutForACut(t *testing.T) {
	if testing.Short() {
		t.Skip("reference tools are external programs")
	}
	for id, settings := range map[string][]map[string]string{
		"parquet": {{}, {"group_rows": "3", "timestamp_type": "nanos"}},
		"dicom":   {{"width": "80", "height": "60"}, {"transfer_syntax": "jpeg-lossless", "width": "40", "height": "30"}},
	} {
		d, err := format.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		dir, tool := t.TempDir(), mustOracle(t, d)
		read := func(name string, body []byte) error {
			path := filepath.Join(dir, name+d.Extension)
			if err := os.WriteFile(path, body, 0o600); err != nil {
				t.Fatal(err)
			}
			answer := tool.Check(path)
			if !answer.Available {
				t.Skipf("%s is not installed, so nothing read a %s - a skip, not a pass", answer.Tool, id)
			}
			return answer.Err
		}
		for i, props := range settings {
			body, regions := laidOutForACut(t, d, format.Request{Bytes: 20000, Seed: uint64(i), CutAt: 10000, Label: true, Properties: props})
			front := slices.IndexFunc(regions, func(r format.Region) bool { return r.Role == format.RolePadding })
			if !paddingInFront(regions) || regions[front].Length == 0 {
				t.Fatalf("%s with %v has no padding in front of its content", id, props)
			}
			if err := read(fmt.Sprint(i), body); err != nil {
				t.Errorf("%s with %v: %v", id, props, err)
			}
			at, n := regions[front].At, regions[front].Length
			if id == "parquet" && read(fmt.Sprint("canary", i), slices.Concat(body[:at], body[at+n:])) == nil {
				t.Errorf("canary: a %s with %v whose pages moved was read as if they had not", id, props)
			}
		}
	}
}

// laidOutForACut is the whole file a cut is made of, and its map.
func laidOutForACut(t *testing.T, d format.Descriptor, r format.Request) ([]byte, []format.Region) {
	t.Helper()
	p, err := d.Plan(r)
	if err != nil {
		t.Fatalf("%s with %v refused %d B cut after %d: %v", d.ID, r.Properties, r.Bytes, r.CutAt, err)
	}
	var out bytes.Buffer
	rec := &format.MapRecorder{W: &out}
	if err := d.Generator.Write(context.Background(), rec, p); err != nil {
		t.Fatal(err)
	}
	if int64(out.Len()) != r.Bytes {
		t.Fatalf("%s with %v made %d B, and %d B were ordered", d.ID, r.Properties, out.Len(), r.Bytes)
	}
	return out.Bytes(), rec.Map(r.Bytes, true)
}
