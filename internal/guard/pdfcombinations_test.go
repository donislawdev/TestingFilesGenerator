package guard

import (
	"errors"
	"fmt"
	"maps"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
)

// The minimum of a PDF stands whatever the seed is with every part a setting
// adds on the page at once, on every paper and both ways up.
//
// TestTheMinimumStandsWhateverTheSeedIsUnderEveryDeclaredChoice sweeps each
// value on its own. A form, links, a picture and a table on A5 lying wide is a
// page none of those values reaches alone: the parts push each other down,
// and a part that has less room shows fewer rows or none. A length that
// depended on the seed only where the parts meet would pass every sweep of
// one value at a time. Planned in docs/PDF-PR1-2026-12-14.md section 9.
func TestTheMinimumOfAPdfStandsWhateverTheSeedIsWithEveryPartAtOnce(t *testing.T) {
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatalf("pdf is not registered: %v", err)
	}
	seeds := sweptSeeds()
	checked, squeezed, scanned := 0, 0, 0
	methods := map[string]int{}
	for _, props := range everyPartAtOnce() {
		name := fmt.Sprintf("%s %s %s %s %s %s", props["page_size"], props["orientation"], props["content"], props["images"], props["compression"], props["encryption"])
		r := format.Request{Label: true, Properties: props}
		floor := d.SmallestAccepted(r)
		plan := func(seed uint64, bytes int64) error {
			q := r
			q.Seed, q.Bytes = seed, bytes
			p, err := d.Generator.Plan(q)
			if err == nil {
				err = carriesEveryPart(p.Properties, props)
			}
			return err
		}
		if problem := floorWalks(seeds, func(seed uint64) error { return plan(seed, floor) }); problem != "" {
			t.Errorf("%s: %s", name, problem)
		}
		checked++
		if props["compression"] != "" {
			squeezed++
		}
		if props["content"] == "scan" {
			scanned++
		}
		if method := props["encryption"]; method != "" {
			methods[method]++
		}
	}
	if checked < 30 || squeezed < 18 || scanned < 18 || len(methods) < 4 {
		t.Fatalf("checked %d combinations, %d of them compressed and %d scanned, locked %v, so the papers, the parts or the methods were not all reached", checked, squeezed, scanned, methods)
	}

	// The check sees a floor that moves: the same plan asked one byte less
	// for every odd seed is what a length that grows with the seed looks like.
	props := everyPartAtOnce()[0]
	r := format.Request{Label: true, Properties: props}
	floor := d.SmallestAccepted(r)
	walking := func(seed uint64) error {
		q := r
		q.Seed, q.Bytes = seed, floor-int64(seed%2)
		_, err := d.Generator.Plan(q)
		return err
	}
	if floorWalks(seeds, walking) == "" {
		t.Error("canary: a floor one byte higher for every odd seed was not seen")
	}
}

// everyPartAtOnce is a document carrying every part a setting adds - the
// form, bookmarks, both links, an attached file, the document properties and a
// picture - under each kind of page content, on every paper both ways up.
//
// And the same with the pages compressed, where the length of a page comes
// from the longest of its variants and those differ with the height its
// content starts at - and for a scan with the width of its paper and the
// number of lines the page has room for. Only on A5, where the parts leave the least room, and on
// mixed paper, where the pages of one document start at different heights:
// the sweep without compression takes 22 s (2026-12-15), and all of it again
// compressed would about double that. The three levels take turns. On mixed
// paper the compressed pages are locked as well, the four methods in turn:
// AES grows a stream a block at a time, so the longest variant of a page has
// to stay the longest once it is encrypted.
func everyPartAtOnce() []map[string]string {
	var out []map[string]string
	levels := []string{"fast", "default", "best"}
	methods, lockedSoFar := []string{"aes-128", "aes-256", "rc4-40", "rc4-128"}, 0
	for _, paper := range []string{"a4", "a5", "a3", "letter", "legal", "mixed"} {
		for _, turn := range []string{"portrait", "landscape", "mixed"} {
			for _, look := range [][2]string{{"text", "jpg"}, {"table", "png"}, {"print-test", "jpg"}, {"scan", "png"}} {
				part := map[string]string{
					"pages": "3", "page_size": paper, "orientation": turn,
					"content": look[0], "images": look[1],
					"form_fields": "all", "bookmarks": "pages", "links": "both",
					"attachments": "1", "attachment_format": "txt", "attachment_size": "1kb",
					"title": "Every part", "author": "Accounts",
				}
				out = append(out, part)
				if paper == "a5" || paper == "mixed" {
					squeezed := maps.Clone(part)
					squeezed["compression"] = levels[len(out)%len(levels)]
					if paper == "mixed" {
						squeezed["encryption"], squeezed["password"] = methods[lockedSoFar%len(methods)], "secret"
						lockedSoFar++
					}
					out = append(out, squeezed)
				}
			}
		}
	}
	return out
}

// carriesEveryPart is an error when the plan does not describe the parts it
// was asked for - a combination refused or quietly cut down to fewer parts
// would sweep its seeds over a document nobody asked about.
func carriesEveryPart(described map[string]any, asked map[string]string) error {
	for _, key := range []string{"content", "images", "form_fields", "bookmarks", "links", "page_size", "orientation"} {
		want := asked[key]
		if key == "page_size" && want != "mixed" {
			continue
		}
		if got := fmt.Sprint(described[key]); got != want {
			return fmt.Errorf("the manifest says %s %q and %q was asked for", key, got, want)
		}
	}
	if got := fmt.Sprint(described["attachments"]); got != "1" {
		return fmt.Errorf("the manifest says %s attached files and one was asked for", got)
	}
	if level := asked["compression"]; level != "" && described["compressed"] != true {
		return fmt.Errorf("the manifest says compressed %v and compression %s was asked for", described["compressed"], level)
	}
	if method := asked["encryption"]; method != "" && described["encryption"] != method {
		return fmt.Errorf("the manifest says encryption %v and %s was asked for", described["encryption"], method)
	}
	return nil
}

// floorWalks is what is wrong when a plan at the floor is refused for one of
// the seeds, or nothing when every seed takes it.
func floorWalks(seeds []uint64, plan func(seed uint64) error) string {
	for _, seed := range seeds {
		err := plan(seed)
		if err == nil {
			continue
		}
		var below *format.BelowMinimumError
		if errors.As(err, &below) {
			return fmt.Sprintf("seed %d refuses the smallest size the first seed takes: %v", seed, err)
		}
		return fmt.Sprintf("seed %d is refused for a reason that is not its size, so the seeds were not swept: %v", seed, err)
	}
	return ""
}
