package apitest

import (
	"bufio"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// kitRun is one kit on its way to the disk: what it sends, where it goes,
// and what the manifest has come to so far.
type kitRun struct {
	t        *target
	k        kit
	p        *planner
	manifest string
	out      string
	// names are the kit's files, the list first for JMeter.
	names []string
}

// runRequests reads a manifest and writes the kit that sends its files.
//
// The kit is written while the manifest is read, under a name of its own, and
// given its name only once the whole manifest has been read and found sound
// (core.WriteNewFrom) - so a manifest of a million files is never held, and a
// run stopped anywhere, or a manifest with a fault at its end, leaves no kit
// behind rather than half of one.
func runRequests(ctx context.Context, in tool.Request, progress tool.Progress) (tool.Result, error) {
	t, k, err := kitOf(in.Values)
	if err != nil {
		return tool.Result{}, err
	}
	manifestPath := in.Inputs[InputManifest]
	f, info, err := openInput(ctx, manifestPath, InputManifest)
	if err != nil {
		return tool.Result{}, err
	}
	defer func() { _ = f.Close() }()
	run, err := placeKit(t, k, manifestPath, in.Values[SettingOutput])
	if err != nil {
		return tool.Result{}, err
	}
	written, err := run.write(ctx, &counted{ctx: ctx, r: f, total: info.Size(), progress: progress})
	if err != nil {
		return tool.Result{}, err
	}
	return run.result(written), nil
}

// placeKit decides where the kit goes and what its files are called, and
// refuses a folder that already holds a file of one of those names.
func placeKit(t *target, k kit, manifestPath, output string) (*kitRun, error) {
	out, err := outputOf(output, manifestPath)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(manifestPath)
	from, err := wayBetween(out, dir)
	if err != nil {
		return nil, err
	}
	if t.folder != nil {
		// Read from inside the kit's own folder, which is one down from
		// the folder it is written into.
		from = path.Join("..", from)
	}
	names := kitNames(t, manifestPath)
	for _, name := range names {
		if _, err := os.Lstat(filepath.Join(out, name)); err == nil {
			return nil, &KitExistsError{Path: filepath.Join(out, name)}
		}
	}
	k.self = names[len(names)-1]
	k.manifest = filepath.ToSlash(filepath.Join(from, filepath.Base(manifestPath)))
	p := &planner{folder: core.NewBoundary(dir), from: from, target: t, post: k.post, media: format.KnownNameTypes()}
	return &kitRun{t: t, k: k, p: p, manifest: manifestPath, out: out, names: names}, nil
}

// write writes the kit, and for JMeter the plan beside the list. A plan that
// cannot be written takes the list with it, since a list alone is half a kit.
// A kit that is a folder, Bruno's, is written whole or not at all.
func (run *kitRun) write(ctx context.Context, r io.Reader) ([]string, error) {
	kitPath := filepath.Join(run.out, run.names[0])
	if run.t.folder != nil {
		err := core.WriteNewFolder(kitPath, func(f *core.Folder) error { return run.feed(ctx, r, run.t.folder(f, run.k)) })
		if err != nil {
			return nil, taken(err, kitPath)
		}
		return []string{kitPath}, nil
	}
	own, err := core.WriteNewFrom(kitPath, 0o644, func(w io.Writer) error { return run.stream(ctx, r, w) })
	if err != nil {
		return nil, taken(err, kitPath)
	}
	if run.t.plan == nil {
		return []string{kitPath}, nil
	}
	planPath := filepath.Join(run.out, run.names[1])
	k := run.k
	k.bodies = run.p.bodies > 0
	if _, err := core.WriteNew(planPath, run.t.plan(k, run.names[0]), 0o644); err != nil {
		err = taken(err, planPath)
		if core.RemoveOwn(kitPath, own) != nil {
			return nil, &LeftBehindError{Kept: kitPath, Cause: err}
		}
		return nil, err
	}
	return []string{kitPath, planPath}, nil
}

// taken is a name somebody took while the kit was being written, said as the
// refusal of a name already there, and any other error as it is.
func taken(err error, path string) error {
	if errors.Is(err, fs.ErrExist) {
		return &KitExistsError{Path: path}
	}
	return err
}

// stream writes a kit of one file through a buffer.
func (run *kitRun) stream(ctx context.Context, r io.Reader, w io.Writer) error {
	buf := bufio.NewWriterSize(w, 64<<10)
	err := run.feed(ctx, r, run.t.open(buf, run.k))
	if err == nil {
		err = buf.Flush()
	}
	return err
}

// feed reads the manifest and writes each request as its entry arrives.
func (run *kitRun) feed(ctx context.Context, r io.Reader, kw writer) error {
	if err := kw.begin(); err != nil {
		return err
	}
	// An entry arrives before the reader knows the document is sound, and
	// the first error of the kit stops the writing but not the reading - the
	// reader decides whether the document is one to refuse first. Nothing
	// of an entry is looked at on the disk after that.
	var failed error
	_, err := manifest.EachIn(ctx, r, run.manifest, func(e manifest.File) {
		if failed == nil {
			failed = run.p.inside(e)
		}
		if failed != nil {
			return
		}
		if req, ok := run.p.entry(e); ok {
			failed = kw.add(req)
		}
	})
	if err == nil {
		err = failed
	}
	if err == nil && run.p.requests == 0 {
		err = run.p.nothingToSend(run.manifest)
	}
	if err == nil {
		err = kw.end()
	}
	return err
}

// put writes pieces of a kit into the buffer stream made for it. A
// bufio.Writer keeps the first error it meets, writes nothing after it and
// returns it from Flush, which stream checks once the manifest is read, so a
// piece needs no check of its own.
func put(w *bufio.Writer, pieces ...string) {
	for _, p := range pieces {
		_, _ = w.WriteString(p)
	}
}

// leftOut is how many entries the planner left out, for every reason.
func (p *planner) leftOut() int {
	return len(p.notWritten) + len(p.missing) + len(p.cannotName) + len(p.cannotCarry) + len(p.noHeader)
}

// nothingToSend is the refusal of a manifest none of whose files could go
// into the kit. No kit is written, so its notes are never said, and the
// refusal names the reason most of the files had and the first of them.
func (p *planner) nothingToSend(manifestPath string) *NothingToSendError {
	e := &NothingToSendError{Manifest: manifestPath, LeftOut: p.leftOut()}
	for _, g := range []struct {
		reason string
		paths  []string
	}{{noteMissing, p.missing}, {noteNotWritten, p.notWritten}, {noteCannotName, p.cannotName}, {noteCannotCarry, p.cannotCarry},
		{noteNoHeader, p.noHeader}} {
		if len(g.paths) > e.Count {
			e.Reason, e.Count, e.First = g.reason, len(g.paths), g.paths[0]
		}
	}
	return e
}

// kitOf reads the settings into the target and what the kit shares.
func kitOf(values map[string]string) (*target, kit, error) {
	t, ok := targets[values[SettingTarget]]
	if !ok {
		// The declaration lists the targets as choices, so tool.Start has
		// refused any other already.
		return nil, kit{}, core.Defect(errors.New("a target the declaration does not list reached the tool"))
	}
	k := kit{
		url:    values[SettingURL],
		post:   values[SettingMethod] != methodPut,
		field:  values[SettingField],
		bearer: values[SettingAuth] == authBearer,
	}
	if err := checkURL(k.url, t.id == targetCurl && !k.post); err != nil {
		return nil, kit{}, err
	}
	if k.post && !plainField(k.field) {
		return nil, kit{}, &FieldError{Given: k.field}
	}
	var err error
	if k.accept, k.reject, err = codesOf(values); err != nil {
		return nil, kit{}, err
	}
	return t, k, nil
}

// judgeCommand is the command that checks the answers of a kit, for the head
// of a file whose comments end at the end of the line. The settings keep both
// their hyphens, which commentSafe would take, so that the line runs as it is.
func (k kit) judgeCommand() string {
	line := "tfg tool " + JudgeID + " " + commentSafe(quotedArg(k.manifest)) + " results.txt"
	if own := k.ownStatuses(); own != nil {
		line += " " + strings.Join(own, " ")
	}
	return line
}

// ownStatuses is the statuses of a kit as settings to give the judge, or
// nothing when they are the ones the judge takes by itself. The judge cannot
// read them from what the requests print - a line there could come from the
// server as well - so the person carries them over.
func (k kit) ownStatuses() []string {
	accept, _ := parseCodes(SettingAccept, defaultAccept)
	reject, _ := parseCodes(SettingReject, defaultReject)
	if slices.Equal(k.accept.ranges, accept.ranges) && slices.Equal(k.reject.ranges, reject.ranges) {
		return nil
	}
	return []string{"--" + SettingAccept + " " + quotedArg(k.accept.written), "--" + SettingReject + " " + quotedArg(k.reject.written)}
}

// codesOf reads the two settings of statuses, which may not share one.
func codesOf(values map[string]string) (codeSet, codeSet, error) {
	accept, err := parseCodes(SettingAccept, values[SettingAccept])
	if err != nil {
		return codeSet{}, codeSet{}, err
	}
	reject, err := parseCodes(SettingReject, values[SettingReject])
	if err != nil {
		return codeSet{}, codeSet{}, err
	}
	if code := overlap(accept, reject); code != 0 {
		return codeSet{}, codeSet{}, &OverlapError{Code: code}
	}
	return accept, reject, nil
}

// plainField says whether a form field name can be written into every kit
// as it is.
func plainField(s string) bool {
	return plain(s, 100, "_-.[]")
}

// outputOf is the folder a kit is written into: the one the person named,
// which has to be a folder already, or the manifest's.
func outputOf(named, manifestPath string) (string, error) {
	if named == "" {
		return filepath.Dir(manifestPath), nil
	}
	info, err := os.Stat(named)
	if err != nil {
		return "", &OutputError{Path: named, Missing: true}
	}
	if !info.IsDir() {
		return "", &OutputError{Path: named}
	}
	return named, nil
}

// wayBetween is the way from the kit's folder to the manifest's, slash
// separated, which is how every path in the kit starts.
func wayBetween(out, dir string) (string, error) {
	absOut, err := physical(out)
	if err != nil {
		return "", err
	}
	absDir, err := physical(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absOut, absDir)
	if err != nil {
		// Two drives on Windows: there is no way between them a kit could
		// write down.
		return "", &OutputError{Path: out, OtherDrive: true}
	}
	if rel == "." {
		return "", nil
	}
	return filepath.ToSlash(rel), nil
}

// physical is a folder from the root as the system walks a relative path
// from it.
//
// On Linux and macOS ".." leads to the parent of the folder a link points
// at, not of the link, so a way worked out between the names of two folders
// one of which is a link leads somewhere else - the links are followed first.
// Windows takes ".." off the path as written before following anything, so
// there the names are what the way is worked out from.
func physical(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil || runtime.GOOS == "windows" {
		return abs, err
	}
	if followed, err := filepath.EvalSymlinks(abs); err == nil {
		return followed, nil
	}
	return abs, nil
}

// kitNames is the name of each file of the kit: the stem of the manifest's
// name, -api, and the target's ending - the list first for JMeter.
func kitNames(t *target, manifestPath string) []string {
	base := filepath.Base(manifestPath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if stem == "" {
		stem = base
	}
	names := []string{stem + "-api" + t.suffix}
	if t.plan != nil {
		names = append(names, stem+"-api"+t.planSuffix)
	}
	return names
}
