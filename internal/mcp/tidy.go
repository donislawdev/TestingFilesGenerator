package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
)

// ownRun is a run this connection made, and the only kind it may clean up
// after.
//
// A manifest is a list of files to delete to whoever cleans up with it, and one
// can arrive in somebody else's repository listing files of the person with the
// right checksums, beside a sentence asking the assistant to tidy up. A person
// typing tfg cleanup decided to trust the manifest. A model that read the
// sentence did not. So the manifest has to be one written here, and to be still
// what was written.
type ownRun struct {
	folder                 string
	manifest, instructions ownFile
	// code is what the second call has to give, once the first has said what
	// would go, and stays the files it said would not.
	code  string
	stays map[string]bool
}

// ownFile is a file a run wrote about itself, as it was when the run ended. The
// person may have written into it since, and then it is theirs.
type ownFile struct {
	path string
	sum  [sha256.Size]byte
}

type ownRuns struct {
	mu   sync.Mutex
	made []*ownRun
}

func (o *ownRuns) add(ctx context.Context, folder string, record engine.Record) error {
	run := &ownRun{folder: folder, manifest: ownFile{path: record.Manifest}, instructions: ownFile{path: record.Instructions}}
	for _, own := range []*ownFile{&run.manifest, &run.instructions} {
		var err error
		if own.path == "" {
			continue
		}
		if own.sum, err = sumOf(ctx, own.path); err != nil {
			return err
		}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.made = append(o.made, run)
	return nil
}

func (o *ownRuns) by(path string) *ownRun {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, r := range o.made {
		if r.manifest.path == path {
			return r
		}
	}
	return nil
}

func (o *ownRuns) forget(gone *ownRun) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.made = slices.DeleteFunc(o.made, func(r *ownRun) bool { return r == gone })
}

func sumOf(ctx context.Context, path string) (sum [sha256.Size]byte, err error) {
	f, _, err := core.OpenRegular(path)
	if err != nil {
		return sum, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if err := hashRest(ctx, f, h); err != nil {
		return sum, err
	}
	return [sha256.Size]byte(h.Sum(nil)), nil
}

// hashRest feeds what is left of a file to h, and stops when the call does.
func hashRest(ctx context.Context, f io.Reader, h hash.Hash) error {
	_, err := audit.HashAtMost(ctx, f, math.MaxInt64, h, make([]byte, 256<<10))
	return err
}

// claims is what the manifest of the run lists. It is read and held against what
// the run wrote in one go, so nothing can change it between the two.
func (r *ownRun) claims(ctx context.Context) (manifest.Claims, error) {
	opened, _, err := core.OpenRegular(r.manifest.path)
	if err != nil {
		return manifest.Claims{}, err
	}
	defer func() { _ = opened.Close() }()
	h := sha256.New()
	claims, readErr := claimsIn(ctx, io.TeeReader(opened, h), r.manifest.path)
	// Reading stops at the end of the document or at a fault in it, and the rest
	// of the file counts as well.
	if err := hashRest(ctx, opened, h); err != nil {
		return manifest.Claims{}, err
	}
	if [sha256.Size]byte(h.Sum(nil)) != r.manifest.sum {
		return manifest.Claims{}, errors.New("the manifest changed since the run wrote it, so what it lists may not be what the run made and nothing was removed. " +
			"The person can look at it and remove the files with: tfg cleanup <manifest>")
	}
	return claims, readErr
}

// errEdited is a file the run wrote about itself that holds something else now.
var errEdited = errors.New("it changed since the run wrote it, so it was left as it is")

// remove takes the file away if it still is what the run wrote. One that is gone
// already is no failure.
func (f ownFile) remove(ctx context.Context) error {
	if f.path == "" {
		return nil
	}
	sum, err := sumOf(ctx, f.path)
	if err == nil && sum != f.sum {
		return errEdited
	}
	if err == nil {
		err = os.Remove(f.path)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

type cleanInput struct {
	Manifest string `json:"manifest" need:"" says:"The manifest of a run generate_files made in this conversation."`
	Confirm  string `json:"confirm" says:"The code the first call answered with. Left out, nothing is removed and the answer says what would be."`
}

// Cleaned is what cleaning up removes, or would.
type Cleaned struct {
	Removed     int      `json:"removed"`
	WouldRemove int      `json:"would_remove,omitempty"`
	Kept        []string `json:"kept,omitempty"`
	Files       []string `json:"files,omitempty"`
	// Record is what the run wrote about itself. It goes last, once nothing it
	// lists is left, and is in none of the counts.
	Record  []string `json:"record,omitempty"`
	Confirm string   `json:"confirm,omitempty"`
	Next    string   `json:"next,omitempty"`
}

func cleanUpFiles(ctx context.Context, c *call, in cleanInput) (any, error) {
	path, err := c.place(in.Manifest)
	if err != nil {
		return nil, err
	}
	run := c.runs.by(path)
	if run == nil {
		return nil, errors.New("this manifest was not written by generate_files in this conversation, so its files are not removed here. " +
			"The person can look at it and remove them with: tfg cleanup <manifest>")
	}
	return c.heavy(ctx, func(ctx context.Context, _ protocol.Progress) (any, error) {
		// Asked in here, where one piece of work runs at a time, so two calls
		// cannot both spend one code.
		if in.Confirm != "" && (run.code == "" || in.Confirm != run.code) {
			return nil, errors.New("confirm is not the code of the last preview. Call clean_up_files without confirm, show the person what would go, then call it with the code from that answer")
		}
		claims, err := run.claims(ctx)
		if err != nil {
			return nil, err
		}
		found, err := audit.Inspect(ctx, run.folder, claims)
		if err != nil {
			return nil, err
		}
		if in.Confirm == "" {
			return run.preview(found), nil
		}
		run.code = ""
		if back := slices.IndexFunc(found, func(f audit.Candidate) bool { return f.Removable(false) && run.stays[f.Path] }); back >= 0 {
			return nil, fmt.Errorf("nothing was removed, because %s would go now and was not on the list the person agreed to. "+
				"Call clean_up_files without confirm and show them the new list", core.Shown(found[back].Path))
		}
		return c.remove(ctx, found, run)
	})
}

// preview is what cleaning up would do, and the code that says somebody saw it.
func (r *ownRun) preview(found []audit.Candidate) Cleaned {
	r.code, r.stays = rand.Text()[:8], map[string]bool{}
	out := Cleaned{Confirm: r.code, Next: "Nothing was removed. Show the person this list. When they agree, call clean_up_files again with confirm."}
	var going, staying []string
	blocked := false
	for _, f := range found {
		if f.Removable(false) {
			going = append(going, f.Path)
			continue
		}
		r.stays[f.Path] = true
		staying = append(staying, f.Path+" - "+string(f.Disposition))
		blocked = blocked || f.Disposition != audit.Absent
	}
	if blocked {
		out.Next += " " + recordStays
	} else {
		out.Record = r.record()
	}
	out.WouldRemove, out.Files, out.Kept = len(going), short(going), short(staying)
	return out
}

// recordStays is why the manifest is not removed with the files.
const recordStays = "The manifest stays, because it is the only record of the files that stay."

// record is the names of what the run wrote about itself.
func (r *ownRun) record() []string {
	var out []string
	for _, own := range []ownFile{r.manifest, r.instructions} {
		if own.path != "" {
			out = append(out, filepath.Base(own.path))
		}
	}
	return out
}

// remove takes the files away, and then what the run wrote about itself - once
// nothing it lists is left, since until then it is the only record of it.
func (c *call) remove(ctx context.Context, found []audit.Candidate, run *ownRun) (any, error) {
	outcomes, err := audit.Remove(ctx, run.folder, found, false)
	out, blocked := Cleaned{}, 0
	var kept []string
	for _, o := range outcomes {
		if o.Removed {
			out.Removed++
			continue
		}
		kept = append(kept, o.Path+" - "+o.Reason)
		if o.Blocked {
			blocked++
		}
	}
	if err != nil {
		return nil, &cutShort{err: err, left: fmt.Sprintf("%s removed before that, and the rest is still there", core.Count(out.Removed, "file", "files"))}
	}
	if blocked > 0 {
		out.Kept, out.Next = short(kept), recordStays
		return out, nil
	}
	stayed := c.removeRecord(ctx, run)
	out.Kept = short(append(kept, stayed...))
	out.Record = slices.DeleteFunc(run.record(), func(name string) bool {
		return slices.ContainsFunc(stayed, func(s string) bool { return strings.HasPrefix(s, name+" - ") })
	})
	return out, nil
}

// removeRecord takes away what the run wrote about itself and gives what stayed
// and why. The manifest goes last and the run is forgotten with it, so while
// anything is in the way the call can be made again.
func (c *call) removeRecord(ctx context.Context, run *ownRun) (stayed []string) {
	name := func(f ownFile) string { return filepath.Base(f.path) + " - " }
	err := run.instructions.remove(ctx)
	if err != nil {
		stayed = append(stayed, name(run.instructions)+sentence(err))
	}
	if err != nil && !errors.Is(err, errEdited) {
		return append(stayed, name(run.manifest)+"it stays while the instructions do. Call clean_up_files again once they can be removed")
	}
	if err := run.manifest.remove(ctx); err != nil {
		return append(stayed, name(run.manifest)+sentence(err))
	}
	c.runs.forget(run)
	return stayed
}
