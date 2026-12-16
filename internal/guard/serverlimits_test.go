package guard

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

const serverLimits = "server-limits"

// A form of thousands of files is the size the server set works out, to the
// byte, in both directions.
//
// The set works the sizes of its larger forms out from a form of one file and
// one of two, rather than planning them whole, because planning a form plans
// every file in it (serverlimits.go, formCost). A body limit of exactly the
// largest count form, planned whole here, has to build the set, and a byte
// less has to be refused for max-files. A sum off by a byte either way turns
// one of the two around. Plain text, because a form of ten thousand of them
// plans in under a second, and the bytes around a file do not depend on what
// it holds.
func TestAFormOfManyFilesIsTheSizeTheServerSetWorksOut(t *testing.T) {
	p, err := preset.Get(serverLimits)
	if err != nil {
		t.Fatalf("this build has no %s preset: %v", serverLimits, err)
	}
	files := 0
	for _, param := range p.Parameters {
		if param.Name == "max-files" {
			files = int(param.Max)
		}
	}
	// The state this is about: the largest count the parameter takes, where
	// a sum that drifts by a byte a file has drifted the furthest.
	if files < 1000 {
		t.Fatalf("max-files takes at most %d, so the forms are too small for a drift to show", files)
	}
	form := formatNamed(t, "multipart")
	at := func(body int64) preset.Args {
		return preset.Args{"stack": "php", "max-files": strconv.Itoa(files), "body-limit": strconv.FormatInt(body, 10), "format": "txt"}
	}
	// The form as the set holds it, read from a set with room to spare, so
	// it is planned with the field and the files the set gives it.
	over := targetNamed(t, expandedTargets(t, serverLimits, at(1<<30)), "files_over_1")
	if len(over.Contains) != 1 || over.Contains[0].Count != files+1 {
		t.Fatalf("files_over_1 holds %+v, not %d files, so the form planned here is not the one the set holds", over.Contains, files+1)
	}
	whole, err := form.Plan(format.Request{
		Label: true, SizeFromContents: true, Properties: over.Properties,
		Contains: []format.Content{{Format: over.Contains[0].Format, Count: over.Contains[0].Count, Bytes: over.Contains[0].Bytes}},
	})
	if err != nil {
		t.Fatalf("a form of %d text files did not plan: %v", files+1, err)
	}

	again := targetNamed(t, expandedTargets(t, serverLimits, at(whole.Bytes)), "files_over_1")
	if again.Contains[0] != over.Contains[0] {
		t.Fatalf("files_over_1 holds %+v at its own size and %+v with room to spare", again.Contains, over.Contains)
	}
	_, err = preset.Expand(serverLimits, at(whole.Bytes-1))
	var impossible *preset.ImpossibleError
	if !errors.As(err, &impossible) || impossible.Setting != "max-files" {
		t.Fatalf("a body-limit a byte under the form of %d files, %d B, was not refused for max-files: %v - "+
			"the set works the form out smaller than it is", files+1, whole.Bytes, err)
	}
	t.Logf("a form of %d text files is %d B, and the set builds at that body-limit and not a byte under", files+1, whole.Bytes)
}

// Every file in a body of the request-size group stays below the file limit,
// and the body is exactly its size.
//
// A body over the limit is there to be turned away for its size. If one file
// in it were at the file limit, a server would turn it away for that file, and
// the set would say the body limit works when it was never reached. The last
// file of a body takes what the others leave, so it is the one that strays,
// and it strays furthest in the body a byte over the limit.
func TestEveryFileOfAServerBodyStaysBelowTheFileLimit(t *testing.T) {
	form := formatNamed(t, "multipart")

	// The canary: a body whose files are each the file limit has to be
	// found, or the comparison below passes against any body.
	canary, err := form.Plan(format.Request{Label: true, Bytes: 1 << 20, Properties: map[string]string{
		"files": "4", "file_size": "262144", "file_format": "txt",
	}})
	if err != nil {
		t.Fatalf("the canary did not plan: %v", err)
	}
	if strays(canary, 262144, 0) == "" {
		t.Fatal("canary: a body of files at the file limit passed - this guard would pass against any body")
	}

	cases := []preset.Args{
		{"stack": "php"},
		{"stack": "spring"},
		// Spread over more than a thousand files, which the set works out
		// rather than plans.
		{"stack": "nginx", "body-limit": "12mb", "file-limit": "8kb", "max-files": "0", "format": "txt"},
		// Three files are one more than max-files allows and two carry it
		// (review of #291).
		{"stack": "php", "body-limit": "8192", "file-limit": "4096", "max-files": "2", "format": "txt"},
		// Three files of the floor do not fit inside the form, and two do. The
		// share of three once rounded a negative budget towards nought and
		// built a body the format refused (review of #291).
		{"stack": "php", "body-limit": "464", "file-limit": "232", "max-files": "0", "format": "txt"},
	}
	checked := 0
	for _, args := range cases {
		checked += bodiesBelowTheFileLimit(t, form, args)
	}
	if checked < 3*len(cases) {
		t.Fatalf("%d bodies were checked, fewer than three for each of %d sets", checked, len(cases))
	}
}

// bodiesBelowTheFileLimit plans every request-size body of one set whole and
// says which strays, and how many it planned.
func bodiesBelowTheFileLimit(t *testing.T, form format.Descriptor, args preset.Args) int {
	t.Helper()
	file := fileLimitOf(t, args)
	floor := format.SmallestRemembered(formatNamed(t, formatOf(args)), format.Request{Label: true})
	checked := 0
	for _, target := range expandedTargets(t, serverLimits, args) {
		if !strings.HasPrefix(target.ID, "body_") {
			continue
		}
		got, err := form.Plan(format.Request{Label: true, Bytes: target.Sizes[0], Properties: target.Properties})
		if err != nil {
			t.Errorf("%v %s did not plan: %v", args, target.ID, err)
			continue
		}
		if got.Bytes != target.Sizes[0] {
			t.Errorf("%v %s is %d B and was asked for %d B", args, target.ID, got.Bytes, target.Sizes[0])
		}
		if problem := strays(got, file, floor); problem != "" {
			t.Errorf("%v %s: %s", args, target.ID, problem)
		}
		checked++
	}
	return checked
}

// strays says which file of a planned form is at or over the file limit or
// under the floor, or nothing when every file keeps between them.
func strays(plan format.Plan, file, floor int64) string {
	groups, _ := plan.Properties["contains"].([]map[string]any)
	if len(groups) == 0 {
		return "the plan says nothing about the files inside, so nothing was compared"
	}
	for _, g := range groups {
		bytes, _ := g["bytes"].(int64)
		switch {
		case bytes >= file:
			return fmt.Sprintf("%v files of %d B, at or over the file limit of %d B", g["count"], bytes, file)
		case bytes < floor:
			return fmt.Sprintf("%v files of %d B, under the smallest the format makes, %d B", g["count"], bytes, floor)
		}
	}
	return ""
}

// The file limits a refusal offers all build the set.
//
// A refusal of a file limit too small to spread the body under names a range
// to choose from, and a range is a claim about every number in it. The first
// n - 1 files of a body are one size, so the totals step by n - 1 and the
// last file can fall between two steps - measured on 2026-12-16 with a
// refusal that offered "742 B or more", where 743 B did not build. Plain
// text with a file limit near the floor is where the steps are widest.
func TestEveryFileLimitTheServerSetOffersWorks(t *testing.T) {
	cases := []preset.Args{
		{"stack": "nginx", "file-limit": "300", "format": "txt"},
		{"stack": "php", "max-files": "0", "file-limit": "100", "format": "txt"},
		{"stack": "nginx", "body-limit": "64kb", "file-limit": "40", "format": "txt"},
	}
	for _, args := range cases {
		_, err := preset.Expand(serverLimits, args)
		var impossible *preset.ImpossibleError
		if !errors.As(err, &impossible) || impossible.Setting != "file-limit" {
			t.Errorf("%v was not refused for its file-limit, so it offers nothing to check: %v", args, err)
			continue
		}
		least, most := argNamed(impossible.Hint, "Least"), argNamed(impossible.Hint, "Most")
		if least <= 0 || most < least {
			t.Errorf("%v offers file limits from %d to %d, which is not a range: %s", args, least, most, impossible.Hint)
			continue
		}
		// The canary: the number under the range has to be refused, or the
		// range was not the least and the walk below proves nothing about
		// where it starts.
		if _, err := preset.Expand(serverLimits, withFileLimit(args, least-1)); err == nil {
			t.Errorf("%v offers file limits from %d B, and %d B builds the set as well", args, least, least-1)
		}
		refused := refusedAmong(args, offered(least, most))
		if len(refused) > 0 {
			t.Errorf("%v offers file limits from %d B to %d B, and refuses %v", args, least, most, refused)
		}
		t.Logf("%v: %d file limits from %d B to %d B tried", args, len(offered(least, most)), least, most)
	}
}

// refusedAmong is the file limits of these that do not build the set.
func refusedAmong(args preset.Args, limits []int64) []int64 {
	var out []int64
	for _, f := range limits {
		if _, err := preset.Expand(serverLimits, withFileLimit(args, f)); err != nil {
			out = append(out, f)
		}
	}
	return out
}

// offered is the start of a range closely, where the steps are widest, and
// then a stride across the rest of it to the end.
func offered(least, most int64) []int64 {
	var out []int64
	for f := least; f <= most && f < least+64; f++ {
		out = append(out, f)
	}
	for f := least + 64; f < most; f += max((most-least)/24, 1) {
		out = append(out, f)
	}
	return append(out, most)
}

// The size a file name leads with is the size the file is built around.
//
// Each stack's limits are written twice in its row, as a number and as the
// text the file names lead with, so a directory of two runs can be told
// apart. Nothing else compares the two, and a typo in one would name a file
// after a limit it is not at.
func TestTheServerSetNamesEachFileAfterTheLimitItIsBuiltAround(t *testing.T) {
	// The canary: a name and a size that disagree have to be found.
	if namesOtherLimit("1mb_body_at_limit.multipart", 1<<20+1) == "" {
		t.Fatal("canary: a file named 1mb built around 1048577 B passed - this guard would pass against any name")
	}
	stacks := stacksOffered(t)
	if len(stacks) < 2 {
		t.Fatalf("the stack parameter offers %v, so there is nothing to compare", stacks)
	}
	named := 0
	for _, stack := range stacks {
		for _, target := range expandedTargets(t, serverLimits, preset.Args{"stack": stack}) {
			limit, sits := limitAt(target)
			if !sits {
				continue
			}
			if problem := namesOtherLimit(target.Name, limit); problem != "" {
				t.Errorf("%s: %s", stack, problem)
			}
			named++
		}
	}
	if named < len(stacks) {
		t.Fatalf("%d files sit at a limit across %d stacks, fewer than one a stack", named, len(stacks))
	}
}

func stacksOffered(t *testing.T) []string {
	t.Helper()
	p, err := preset.Get(serverLimits)
	if err != nil {
		t.Fatalf("this build has no %s preset: %v", serverLimits, err)
	}
	for _, param := range p.Parameters {
		if param.Name == "stack" {
			return param.Choices
		}
	}
	return nil
}

// limitAt is the limit a file of the set sits exactly at, and whether it sits
// at one.
func limitAt(target recipe.Target) (int64, bool) {
	switch target.ID {
	case "body_at_limit":
		return target.Sizes[0], true
	case "file_at_limit":
		return target.Contains[0].Bytes, true
	}
	return 0, false
}

// namesOtherLimit says how a file's name disagrees with the limit it sits at.
func namesOtherLimit(name string, limit int64) string {
	text, _, found := strings.Cut(name, "_")
	if !found {
		return fmt.Sprintf("%s does not lead with a limit", name)
	}
	n, err := core.ParseSize(text)
	if err != nil || n != limit {
		return fmt.Sprintf("%s leads with %q and is built around %d B", name, text, limit)
	}
	return ""
}

// A server set of thousands of files is worked out, not planned file by file.
//
// The window expands a preset on its own thread whenever a value changes, and
// planning the two count forms at the largest max-files took 67 s with JPEGs
// on 2026-12-16 - a minute's freeze for each key typed. Measured the same day
// with the sums from formCost: about 4 MB a time, least of five. Planning the
// forms whole allocates the pictures of twenty thousand files. The state is
// asserted first: without forms of thousands of files the line says nothing.
func TestAServerSetOfManyFilesIsWorkedOutRatherThanPlanned(t *testing.T) {
	const ceiling = 64 << 20
	args := func(i int) preset.Args {
		return preset.Args{"stack": "php", "max-files": "9998", "body-limit": fmt.Sprintf("%dmb", 12+i)}
	}
	over := targetNamed(t, expandedTargets(t, serverLimits, args(0)), "files_over_1")
	if len(over.Contains) != 1 || over.Contains[0].Count < 9999 || over.Contains[0].Format != "jpg" {
		t.Fatalf("files_over_1 holds %+v, not thousands of pictures, so this guard measures nothing", over.Contains)
	}
	if least := leastAllocatedByAnExpansion(t, serverLimits, args); least > ceiling {
		t.Errorf("expanding %s with forms of %d pictures allocated %d bytes, over %d - the forms are being planned file by file",
			serverLimits, over.Contains[0].Count, least, ceiling)
	}
}

func formatNamed(t *testing.T, id string) format.Descriptor {
	t.Helper()
	desc, err := format.Get(id)
	if err != nil {
		t.Fatalf("this build has no %s: %v", id, err)
	}
	return desc
}

func targetNamed(t *testing.T, targets []recipe.Target, id string) recipe.Target {
	t.Helper()
	for _, target := range targets {
		if target.ID == id {
			return target
		}
	}
	t.Fatalf("the set holds no %s", id)
	return recipe.Target{}
}

// fileLimitOf is the file limit a set is built around, read back from the
// set: the file a byte under it, plus one.
func fileLimitOf(t *testing.T, args preset.Args) int64 {
	t.Helper()
	under := targetNamed(t, expandedTargets(t, serverLimits, args), "file_under_1b")
	if len(under.Contains) != 1 {
		t.Fatalf("%v file_under_1b holds %+v, not one file", args, under.Contains)
	}
	return under.Contains[0].Bytes + 1
}

func formatOf(args preset.Args) string {
	if id := args["format"]; id != "" {
		return id
	}
	return "jpg"
}

func withFileLimit(args preset.Args, f int64) preset.Args {
	return withArgs(args, "file-limit", f)
}

// argNamed is a number a sentence carries under this name, or nought.
func argNamed(s core.Said, name string) int64 {
	for _, a := range s.Args() {
		if a.Name == name {
			if n, ok := a.Value.(int64); ok {
				return n
			}
		}
	}
	return 0
}
