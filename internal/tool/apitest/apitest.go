// Package apitest is the two tools that take a set of files to an API.
//
// api-requests writes the requests that send every file a manifest lists -
// a config for curl, a collection for Postman, a script for k6 or a plan for
// JMeter - and api-judge reads what the server answered and says, file by
// file, whether it is what the manifest expects. Nothing here connects to
// anything (D16): the address only goes into a file, and the person runs it
// with a tool of their own.
//
// The kits are what MANIFEST.md section 8 planned as exports, made tools so
// both surfaces have them from one declaration (D1). What each of the four
// tools sends, and what it cannot, was measured before a line was written
// (docs/API-TESTING-2026-12-16.md sections 10.8 and 10.9).
package apitest

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// The names of the two tools, after "tfg tool".
const (
	RequestsID = "api-requests"
	JudgeID    = "api-judge"
)

// The names of what the two tools declare.
const (
	InputManifest = "manifest"
	InputResults  = "results"

	SettingTarget = "target"
	SettingURL    = "url"
	SettingMethod = "method"
	SettingField  = "field"
	SettingAccept = "accept"
	SettingReject = "reject"
	SettingAuth   = "auth"
	SettingOutput = "output"
)

// tokenVariable is the environment variable a kit reads its token from when
// it runs. Named in every kit and in the help, never given a value here.
const tokenVariable = "TFG_API_TOKEN" //nolint:gosec // G101: the name of an environment variable, not a token

// resultPrefix starts every line of results a kit prints and the judge
// reads, so the judge can find them among everything else a run prints.
const resultPrefix = "tfg\t"

// The defaults of the two code settings, shared by both tools so a kit and
// its judge mean the same thing unless told otherwise.
const (
	defaultAccept = "2xx"
	defaultReject = "400,413,415,422"
)

// counted hands progress the bytes read through it, for a bar that says how
// much of the manifest and the results is read, and stops reading once the
// run is stopped - a file of results has no end the reader can wait for.
type counted struct {
	ctx      context.Context
	r        io.Reader
	done     int64
	total    int64
	progress tool.Progress
}

func (c *counted) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := c.r.Read(p)
	c.done += int64(n)
	c.progress(c.done, c.total)
	return n, err
}

// openInput opens a file a tool was given and reads nothing yet: a pipe or a
// folder is refused before anything waits on it.
func openInput(ctx context.Context, path, input string) (*os.File, os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	f, info, err := core.OpenRegular(path)
	var notRegular *core.NotRegularError
	if errors.As(err, &notRegular) {
		return nil, nil, &NotAFileError{Path: path, Directory: notRegular.Directory, Input: input}
	}
	return f, info, err
}
