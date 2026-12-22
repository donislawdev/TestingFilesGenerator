package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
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
	folder, manifest, instructions string
	sum                            [sha256.Size]byte
	// code is what the second call has to give, once the first has said what
	// would go.
	code string
}

type ownRuns struct {
	mu   sync.Mutex
	made []*ownRun
}

func (o *ownRuns) add(folder string, record engine.Record) error {
	sum, err := sumOf(record.Manifest)
	if err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.made = append(o.made, &ownRun{folder: folder, manifest: record.Manifest, instructions: record.Instructions, sum: sum})
	return nil
}

func (o *ownRuns) by(path string) *ownRun {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, r := range o.made {
		if r.manifest == path {
			return r
		}
	}
	return nil
}

func (o *ownRuns) forget(gone *ownRun) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for i, r := range o.made {
		if r == gone {
			o.made = append(o.made[:i:i], o.made[i+1:]...)
			return
		}
	}
}

func sumOf(path string) (sum [sha256.Size]byte, err error) {
	f, _, err := core.OpenRegular(path)
	if err != nil {
		return sum, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return sum, err
	}
	return [sha256.Size]byte(h.Sum(nil)), nil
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
	Confirm     string   `json:"confirm,omitempty"`
	Next        string   `json:"next,omitempty"`
}

func cleanUpFiles(c *call, in cleanInput) (any, error) {
	path, err := c.place(in.Manifest)
	if err != nil {
		return nil, err
	}
	run := c.runs.by(path)
	if run == nil {
		return nil, errors.New("this manifest was not written by generate_files in this conversation, so its files are not removed here. " +
			"The person can look at it and remove them with: tfg cleanup <manifest>")
	}
	return c.heavy(c.tool.Name, func(ctx context.Context, _ protocol.Progress) (any, error) {
		// Asked in here, where one piece of work runs at a time, so two calls
		// cannot both spend one code.
		if in.Confirm != "" && (run.code == "" || in.Confirm != run.code) {
			return nil, errors.New("confirm is not the code of the last preview. Call clean_up_files without confirm, show the person what would go, then call it with the code from that answer")
		}
		sum, err := sumOf(path)
		if err != nil {
			return nil, err
		}
		if sum != run.sum {
			return nil, errors.New("the manifest changed since the run wrote it, so what it lists may not be what the run made and nothing was removed. " +
				"The person can look at it and remove the files with: tfg cleanup <manifest>")
		}
		claims, err := claimsOf(ctx, path)
		if err != nil {
			return nil, err
		}
		found, err := audit.Inspect(ctx, run.folder, claims)
		if err != nil {
			return nil, err
		}
		if in.Confirm == "" {
			run.code = rand.Text()[:8]
			return previewOf(found, run), nil
		}
		run.code = ""
		return c.remove(ctx, found, run)
	})
}

// previewOf is what cleaning up would do.
func previewOf(found []audit.Candidate, run *ownRun) Cleaned {
	out := Cleaned{Confirm: run.code, Next: "Nothing was removed. Show the person this list. When they agree, call clean_up_files again with confirm."}
	var going, staying []string
	for _, f := range found {
		if f.Removable(false) {
			going = append(going, f.Path)
		} else {
			staying = append(staying, f.Path+" - "+string(f.Disposition))
		}
	}
	out.WouldRemove, out.Files, out.Kept = len(going), short(going), short(staying)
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
		out.Kept = short(kept)
		out.Next = "The manifest was kept, because it is the only record of the files that stayed."
		return out, nil
	}
	for _, own := range []string{run.instructions, run.manifest} {
		if own == "" {
			continue
		}
		if err := os.Remove(own); err != nil && !errors.Is(err, os.ErrNotExist) {
			kept = append(kept, filepath.Base(own)+" - "+sentence(err))
		}
	}
	out.Kept = short(kept)
	c.runs.forget(run)
	return out, nil
}
