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
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

func dicomFormat(t *testing.T) format.Descriptor {
	t.Helper()
	d, err := format.Get("dicom")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// dicomCases is every value of every setting, films written every way, and
// settings drawn together. The sides and the frames drawn are few, because the
// checker decodes every pixel in Python.
func dicomCases(d format.Descriptor) []map[string]string {
	cases := everyValue(d)
	for _, syntax := range syntaxesOf(d) {
		cases = append(cases, map[string]string{"modality": "ultrasound", "frames": "3", "transfer_syntax": syntax})
	}
	rng := rand.New(rand.NewPCG(24, 12))
	for range 60 {
		props := drawnTogether(d, rng)
		if props["frames"] = strconv.Itoa(1 + rng.IntN(4)); props["modality"] != "ultrasound" {
			delete(props, "frames")
		}
		for _, side := range []string{"width", "height"} {
			if props[side] = strconv.Itoa(1 + rng.IntN(60)); rng.IntN(3) == 0 {
				delete(props, side)
			}
		}
		cases = append(cases, props)
	}
	return cases
}

func syntaxesOf(d format.Descriptor) []string {
	i := slices.IndexFunc(d.Properties, func(p format.Property) bool { return p.Name == "transfer_syntax" })
	return d.Properties[i].Choices
}

// smallestDicom is the smallest file of this seed. A compressed picture whose
// sides are named takes as much as it packs to, so there the seed matters.
func smallestDicom(t *testing.T, d format.Descriptor, seed uint64, props map[string]string, label bool) int64 {
	t.Helper()
	_, err := d.Plan(format.Request{Bytes: 4, Seed: seed, Label: label, Properties: props})
	var small *format.BelowMinimumError
	if !errors.As(err, &small) {
		t.Fatalf("4 B with %v was answered with %v rather than with the smallest size", props, err)
	}
	return small.Minimum
}

// Every setting makes the file it says it makes. The checker is written from the
// standard: it reads every attribute, decodes the picture and compares both with
// what was ordered. The canaries are in judgeFiles.
func TestEveryDicomFileIsMadeTheWayItWasOrdered(t *testing.T) {
	d := dicomFormat(t)
	judgeFiles(t, d, dicomCases(d), func(i int, props map[string]string) [][]byte {
		var out [][]byte
		for j, more := range []int64{0, 1, 95, 20000} {
			seed, label := uint64(i*10+j), j%2 == 1
			out = append(out, entryFile(t, d, smallestDicom(t, d, seed, props, label)+more, seed, props, label))
		}
		return out
	})
}

// The attributes of a file have an even length and the size asked for may be an
// odd one, and a picture nobody named the sides of grows with the size. So every
// size is asked for, one after another.
func TestADicomFileIsMadeAtEverySize(t *testing.T) {
	d := dicomFormat(t)
	for i, props := range []map[string]string{
		{}, {"transfer_syntax": "jpeg-lossless"}, {"transfer_syntax": "rle", "modality": "ultrasound", "frames": "2"},
		{"modality": "secondary-capture", "width": "13"}, {"pitfall": "no-preamble", "transfer_syntax": "implicit-little"},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			least := smallestEntry(t, d, props)
			for k := range int64(1500) {
				entryFile(t, d, least+k, uint64(k)*4, props, k%2 == 1)
			}
		})
	}
}

// How a picture is written may not change the picture. The checker answers with
// a digest of the pixels it decoded, so the five ways of writing one picture
// have to answer the same, and another picture something else.
func TestADicomPictureIsTheSameHoweverItIsWritten(t *testing.T) {
	d, dir := dicomFormat(t), t.TempDir()
	var asked []oracle.StrictRequest
	order := func(seed uint64, props map[string]string) {
		path := filepath.Join(dir, strconv.Itoa(len(asked)))
		if err := os.WriteFile(path, entryFile(t, d, 200_000, seed, props, true), 0o600); err != nil {
			t.Fatal(err)
		}
		asked = append(asked, oracle.StrictRequest{Format: d.ID, Path: path, Settings: props})
	}
	pictures := []map[string]string{
		{"modality": "ct"}, {"modality": "mr"}, {"modality": "xray"}, {"modality": "secondary-capture"},
		{"modality": "ultrasound"}, {"modality": "ultrasound", "frames": "3"},
	}
	syntaxes := syntaxesOf(d)
	for i, picture := range pictures {
		for _, syntax := range syntaxes {
			props := maps.Clone(picture)
			props["transfer_syntax"], props["width"], props["height"] = syntax, "137", "41"
			order(uint64(i), props)
		}
	}
	order(99, asked[0].Settings)
	answers, available, err := oracle.StrictBatch(context.Background(), asked)
	if err != nil {
		t.Fatal(err)
	}
	if !available {
		t.Skip("the structural check needs python")
	}
	for i, a := range answers {
		if a.Verdict != oracle.StrictOK {
			t.Fatalf("%v: %s %s", asked[i].Settings, a.Verdict, a.Reason)
		}
	}
	for i := range pictures {
		same := answers[i*len(syntaxes) : (i+1)*len(syntaxes)]
		for j, a := range same {
			if a.Reason != same[0].Reason {
				t.Errorf("%v written as %s is %s, and as %s it is %s", pictures[i], syntaxes[j], a.Reason, syntaxes[0], same[0].Reason)
			}
		}
	}
	if answers[len(answers)-1].Reason == answers[0].Reason {
		t.Error("two different pictures have one digest, so nothing here was compared")
	}
}

// Two programs that share no code decode every file to the same picture, and
// refuse the pitfalls that are there to be refused.
func TestEveryDicomFileSurvivesItsReferenceTool(t *testing.T) {
	d := dicomFormat(t)
	if testing.Short() {
		t.Skip("reference tools are external programs")
	}
	readBackByItsTool(t, d, make(chan struct{}, 6))
}

// Files that name one study are slices of one examination, and without a name
// every file is an examination of its own. An archive sorts what it is sent by
// these identifiers alone.
func TestDicomFilesOfOneStudyBelongTogether(t *testing.T) {
	d := dicomFormat(t)
	facts := func(number int, props map[string]string) map[string]any {
		t.Helper()
		r := format.Request{Bytes: 4000, Seed: uint64(number) * 7, Number: number, Properties: props}
		p, err := d.Plan(r)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := d.Generator.Write(context.Background(), &out, p); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"study_instance_uid", "series_instance_uid", "sop_instance_uid"} {
			if !bytes.Contains(out.Bytes(), []byte(p.Properties[key].(string))) {
				t.Errorf("the plan states the %s %v and the file does not hold it", key, p.Properties[key])
			}
		}
		return p.Properties
	}
	named := map[string]string{"study": "knee 1"}
	first := facts(1, named)
	for _, c := range []struct {
		what                    string
		number                  int
		props                   map[string]string
		study, series, instance bool
	}{
		{"the next file of the study", 2, named, true, true, false},
		{"another modality of the study", 3, map[string]string{"study": "knee 1", "modality": "mr"}, true, false, false},
		{"another study", 4, map[string]string{"study": "knee 2"}, false, false, false},
		{"a file of no study", 5, nil, false, false, false},
	} {
		next := facts(c.number, c.props)
		for key, want := range map[string]bool{"study_instance_uid": c.study, "series_instance_uid": c.series, "sop_instance_uid": c.instance} {
			if got := next[key] == first[key]; got != want {
				t.Errorf("%s: the same %s is %v, and should be %v", c.what, key, got, want)
			}
		}
	}
}
