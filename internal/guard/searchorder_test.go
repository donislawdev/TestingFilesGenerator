package guard

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
)

// TestWhatAFormatIsCalledFindsItFirst types every name of every format. Enter picks the
// first one of the list, so the format has to be there: before the ones that only mention
// the word, however wanted they are, and before every favorite.
func TestWhatAFormatIsCalledFindsItFirst(t *testing.T) {
	// An ending two formats share belongs to the one it is the usual ending of.
	usual := map[string]string{"json": "json"}
	others := func(id string) []string {
		var out []string
		for _, f := range catalog.Formats() {
			if f.ID != id {
				out = append(out, f.ID)
			}
		}
		return out
	}
	behind := 0
	for _, f := range catalog.Formats() {
		d, err := format.Get(f.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, typed := range append([]string{f.ID, strings.ToUpper(f.ID), f.Sheet, f.Title}, d.Extensions()...) {
			want := f.ID
			if owner := usual[strings.TrimPrefix(typed, ".")]; owner != "" {
				want = owner
			}
			for _, ahead := range [][]string{nil, others(want)} {
				found := catalog.Find(typed, catalog.Every, ahead...)
				if len(found) == 0 || found[0].ID != want {
					t.Errorf("Enter after %q picks %v with %d favorites, and not %s", typed, found, len(ahead), want)
				}
				if len(ahead) > 0 && len(found) > 1 {
					behind++
				}
			}
		}
	}
	// The canary: there are names other formats mention too, or the order would not matter.
	if behind == 0 {
		t.Fatal("no name finds two formats, so this asked for nothing")
	}
	// Between two that are as close, the favorite goes first, and so it does with nothing typed.
	for _, typed := range []string{"", "picture"} {
		if found := catalog.Find(typed, catalog.Every, "bmp"); found[0].ID != "bmp" {
			t.Errorf("a favorite is not the first one after %q: %s is", typed, found[0].ID)
		}
	}
}

// TestTheWordsPeopleUseFindTheRightFormat types what somebody looks for who does not know
// what the format is called. Enter picks the first one, so it has to be the likely one.
func TestTheWordsPeopleUseFindTheRightFormat(t *testing.T) {
	for typed, want := range map[string]string{
		"text": "txt", "image": "png", "picture": "png", "photo": "jpg", "word": "docx", "excel": "xlsx", "spreadsheet": "xlsx",
		"presentation": "pptx", "document": "pdf", "video": "mp4", "movie": "mp4", "audio": "wav", "music": "wav", "archive": "zip",
		"compressed": "zip", "email": "eml", "calendar": "ics", "meeting": "ics", "contacts": "vcf", "config": "yaml", "logs": "log",
		"website": "html", "icon": "ico", "vector": "svg", "xray": "dicom", "dna": "fastq", "bank": "mt940", "form": "multipart",
		"js": "json", "doc": "docx", "jp": "jpg", "medical image": "dicom", "json file": "json-base64",
	} {
		found := catalog.Find(typed, catalog.Every)
		if len(found) == 0 || found[0].ID != want {
			t.Errorf("Enter after %q picks the first of %v, and not %s", typed, found, want)
		}
	}
	// The canary: a word nobody has for a file finds none.
	if found := catalog.Find("nosuchthing", catalog.Every); len(found) != 0 {
		t.Fatalf("a word that means nothing finds %v", found)
	}
}

// FuzzSearchForAFormat types anything. What is found is part of the list, each format once,
// and which formats are favorites changes the order alone.
func FuzzSearchForAFormat(f *testing.F) {
	for _, typed := range []string{"", " ", ".", "pdf", ".tar.gz", "json file", "JPEG photo", "\x00", "\xff\xfe", "ż", strings.Repeat("a ", 200)} {
		f.Add(typed, "geojson")
	}
	f.Fuzz(func(t *testing.T, typed, favorite string) {
		ids := func(found []catalog.Format) []string {
			out := make([]string, len(found))
			for i, one := range found {
				out[i] = one.ID
			}
			slices.Sort(out)
			return out
		}
		plain := ids(catalog.Find(typed, catalog.Every))
		if len(slices.Compact(slices.Clone(plain))) != len(plain) {
			t.Fatalf("%q finds a format twice: %v", typed, plain)
		}
		if liked := ids(catalog.Find(typed, catalog.Every, favorite, "pdf")); !slices.Equal(liked, plain) {
			t.Fatalf("%q finds %v, and %v with favorites", typed, plain, liked)
		}
		if strings.TrimSpace(typed) == "" && len(plain) != len(catalog.Formats()) {
			t.Fatalf("%q, which is nothing, finds only %d formats", typed, len(plain))
		}
	})
}
