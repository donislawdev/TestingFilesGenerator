package preset

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

const (
	serverLimitsID = "server-limits"

	stackParam     = "stack"
	bodyLimitParam = "body-limit"
	fileLimitParam = "file-limit"
	maxFilesParam  = "max-files"
	formatRead     = "format"

	defaultStack        = "nginx"
	defaultServerFormat = "jpg"

	// mostFiles keeps every form of the set to 9 999 files, so the files in
	// it are numbered in four digits and each costs the form the same bytes
	// around it - which formCost rests on. The count group writes max-files
	// and one more, hence one under that. A request-size body spreads over at
	// most mostFiles + 1 files for the same reason.
	mostFiles = 9998

	// countSample is how big each file of the count group is, or the format's
	// own floor where that is larger. The group is about how many files
	// arrive, so each is small.
	countSample = 1 << 10

	formBody = "multipart"
	jsonBody = "json-base64"

	// The settings of the two bodies this set uses, spelled here because the
	// preset package sits below the formats. A name spelled wrong is refused
	// by the format when the set is laid out, so it cannot reach a run.
	bodyFiles      = "files"
	bodyFileFormat = "file_format"
	bodyFileSize   = "file_size"
	bodyField      = "field"

	requestGroup  = "request-size"
	envelopeGroup = "envelope"
	base64Group   = "base64"
	fileGroup     = "file-size"
	countGroup    = "file-count"

	// serverLimitsQuestion is announced by the preset AND written into the
	// header of an ejected recipe. Named once rather than typed twice.
	serverLimitsQuestion = "Does my server refuse a request where its limit says, and does it count the form around the file?"
)

// serverStack is one server's limits as it ships. Every number was measured
// against the server itself rather than read from its documentation, in
// docs/API-TESTING-2026-12-16.md sections 3 and 11.17.
type serverStack struct {
	name string
	// body is the largest request the server takes, form and file together,
	// file the largest single file and files the most files in one request.
	// Nought is a limit the server does not have. The texts are how the
	// limits lead the file names, and a guard parses each back to its number.
	body, file         int64
	bodyText, fileText string
	files              int
	// json says the body limit is known to count a JSON body as well as a
	// form, so the set holds JSON bodies at it. Spring Boot's counts forms
	// only, and PHP's was not measured against one.
	json bool
	// dropsExtraFiles says files past the count are dropped without an error.
	// Whether the request is then refused is the application's policy, and
	// the manifest says so rather than guessing (MF5).
	dropsExtraFiles bool
	// manyField is the field a form of several files sends them in, where
	// the server keeps only the last of several files under one name -
	// measured with PHP on 2026-12-16, five files in file gave the code one
	// and five in file[] gave it five. A form of one file keeps the field
	// the form format names, the way a browser sends a single file input.
	manyField string
}

var serverStacks = map[string]serverStack{
	"nginx": {name: "nginx", body: 1 << 20, bodyText: "1mb", json: true},
	"php": {
		name: "PHP", body: 8 << 20, bodyText: "8mb", file: 2 << 20, fileText: "2mb", files: 20,
		dropsExtraFiles: true, manyField: "file[]",
	},
	"spring": {name: "Spring Boot", body: 10 << 20, bodyText: "10mb", file: 1 << 20, fileText: "1mb", files: 50},
	"aspnet": {name: "ASP.NET Core", body: 30000000, bodyText: "30000000", json: true},
}

// stackDefaults is the default of one limit for every stack, read off the
// table above, so the default a box shows and the one a run uses are one
// number. Nothing where the stack has no such limit.
func stackDefaults(of func(serverStack) string) format.DefaultBy {
	d := format.DefaultBy{Setting: stackParam, Defaults: make(map[string]string, len(serverStacks))}
	for id, s := range serverStacks {
		d.Defaults[id] = of(s)
	}
	return d
}

// filesText is the file count limit of s as --max-files writes it, or nothing
// where s has no such limit.
func filesText(s serverStack) string {
	if s.files == 0 {
		return ""
	}
	return strconv.Itoa(s.files)
}

func stackIDs() []string {
	out := make([]string, 0, len(serverStacks))
	for id := range serverStacks {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func init() {
	Register(Preset{
		ID:       serverLimitsID,
		Title:    "Server limits",
		Question: serverLimitsQuestion,

		Parameters: []format.Property{
			{
				Name: stackParam, Kind: format.PropertyChoice,
				Choices: stackIDs(),
				Default: defaultStack,
				Detail: "The server your API runs on. The set starts from the limits that server has " +
					"when nobody changed them, and the three settings below replace any of them.",
			},
			{
				Name: bodyLimitParam, Kind: format.PropertySize,
				DefaultBy: stackDefaults(func(s serverStack) string { return s.bodyText }),
				Detail: "The largest request your server takes, the form and its files together. " +
					"Leave it empty for the default of the stack.",
			},
			{
				Name: fileLimitParam, Kind: format.PropertySize,
				DefaultBy: stackDefaults(func(s serverStack) string { return s.fileText }),
				Detail: "The largest single file your server takes. Leave it empty for the default of the stack, " +
					"or for no such limit where the stack has none.",
			},
			{
				Name: maxFilesParam, Kind: format.PropertyInt,
				Min: 0, Max: mostFiles, Unit: "files",
				DefaultBy: stackDefaults(filesText),
				Detail: "How many files your server takes in one request. Leave it empty for the default of the stack. " +
					"0 means no such limit, and leaves those files out of the set.",
			},
		},
		Reads:        []string{formatRead},
		ReadDefaults: map[string]string{formatRead: defaultServerFormat},
		ReadDetails: map[string]string{
			formatRead: "The kind of file inside the requests. The requests are forms, and for nginx and ASP.NET also JSON bodies.",
		},

		SaidWhenDefaulted: map[string]string{
			stackParam: "no stack was given, so this set is built for nginx - that is our placeholder and not your server. " +
				"Give the stack your API runs on, or the limits in the set are nginx's.",
		},

		Requires: []string{"MVP"},
		Catches: []string{
			"off by one errors at each limit",
			"a limit that counts the file and not the whole request, so a form just over the limit gets through",
			"a request over the limit passed on with its form emptied, and kept as an upload with no file",
			"a file over the file limit passed on with an error beside it that the code never checks",
			"a limit checked against the decoded file, so a JSON body with the file in base64 gets through over the limit",
			"files past the count limit dropped without a word, so fewer files are kept than were sent",
		},

		Says:   saidAboutTheServerSet,
		Expand: expandServerLimits,
	})
}

// serverSet is the limits the set is built around, settled from the stack and
// whatever replaced its values.
type serverSet struct {
	stack     serverStack
	desc      format.Descriptor
	form      format.Descriptor
	json      format.Descriptor
	body      int64
	file      int64
	files     int
	bodyText  string
	fileText  string
	filesText string
	// fromStack names the limits nobody gave, in the order of the parameters,
	// so the run can say which numbers are the stack's and not the server's.
	fromStack []string
	// noCount says max-files was given as 0, rather than left to a stack that
	// has no such limit, and noFile the same of file-limit. The two are said
	// differently.
	noCount, noFile bool
}

// settleServer reads the parameters. The declarations have already judged
// every value, so a parse failing here is a fault of this program.
func settleServer(args Args) (serverSet, error) {
	stack, ok := serverStacks[args[stackParam]]
	if !ok {
		return serverSet{}, core.Defect(fmt.Errorf("no stack called %q", args[stackParam]))
	}
	formatID := defaultServerFormat
	if v := args[formatRead]; v != "" {
		formatID = v
	}
	desc, err := format.Get(formatID)
	if err != nil {
		return serverSet{}, err
	}
	form, err := format.Get(formBody)
	if err != nil {
		return serverSet{}, core.Defect(err)
	}
	json, err := format.Get(jsonBody)
	if err != nil {
		return serverSet{}, core.Defect(err)
	}
	s := serverSet{
		stack: stack, desc: desc, form: form, json: json,
		body: stack.body, bodyText: stack.bodyText,
		file: stack.file, fileText: stack.fileText,
		files: stack.files,
	}

	if s.body, s.bodyText, err = givenSize(args, bodyLimitParam, s.body, s.bodyText); err != nil {
		return serverSet{}, err
	}
	if args[bodyLimitParam] == "" {
		s.fromStack = append(s.fromStack, bodyLimitParam)
	}
	if s.file, s.fileText, err = givenSize(args, fileLimitParam, s.file, s.fileText); err != nil {
		return serverSet{}, err
	}
	if args[fileLimitParam] == "" && stack.file > 0 {
		s.fromStack = append(s.fromStack, fileLimitParam)
	}
	s.noFile = args[fileLimitParam] != "" && s.file == 0
	if raw := strings.TrimSpace(args[maxFilesParam]); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return serverSet{}, core.Defect(err)
		}
		s.files, s.noCount = n, n == 0
	} else if stack.files > 0 {
		s.fromStack = append(s.fromStack, maxFilesParam)
	}
	// The count as a number writes it, rather than as it was typed: 020 and
	// +20 are whole numbers the parameter takes.
	s.filesText = strconv.Itoa(s.files)
	return s, nil
}

// givenSize is a size parameter's value, or the stack's when it was left
// empty, with the text the file names carry.
func givenSize(args Args, param string, stack int64, stackText string) (int64, string, error) {
	raw := strings.TrimSpace(args[param])
	if raw == "" {
		return stack, stackText, nil
	}
	n, err := core.ParseSize(raw)
	if err != nil {
		return 0, "", paramCause(param, err)
	}
	// The text leads file names, for the reason a limit's does in limitSet.
	if bad := firstUnusable(raw); bad != "" {
		return 0, "", limitUnusable(param, bad)
	}
	return n, raw, nil
}

func expandServerLimits(args Args) ([]byte, error) {
	s, err := settleServer(args)
	if err != nil {
		return nil, err
	}
	files, err := s.layout()
	if err != nil {
		return nil, err
	}
	out := make([]setFile, 0, len(files))
	for _, f := range files {
		out = append(out, f.setFile)
	}
	return plan{preset: serverLimitsID, question: serverLimitsQuestion, targets: draftsOf(out)}.source()
}

// layout is the whole set in the order of its groups, every file asked of its
// format before anything is written (PR7). A new group goes at the end, so
// the ids of the groups before it keep their place.
func (s serverSet) layout() ([]serverFile, error) {
	floor := format.SmallestRemembered(s.desc, format.Request{Label: true})
	cost, many, err := s.costs(floor)
	if err != nil {
		// The one setting that decides whether a form holds these files.
		return nil, &ImpossibleError{Preset: serverLimitsID, Setting: formatRead, Detail: withoutFormat(err, formBody)}
	}
	bodies := []format.Descriptor{s.form}
	if s.stack.json {
		bodies = append(bodies, s.json)
	}
	for _, d := range bodies {
		if err := s.roomAbove(d); err != nil {
			return nil, err
		}
	}
	n, each, even := int64(1), int64(0), floor
	if s.file > 0 {
		if err := s.fileFits(cost); err != nil {
			return nil, err
		}
		even = everySizeFrom(s.desc, floor)
		if n, each, err = s.spread(many, even); err != nil {
			return nil, err
		}
	}

	var files []serverFile
	files = append(files, s.requestFiles(n, each)...)
	if s.file == 0 {
		files = append(files, s.envelopeFile())
	}
	if s.stack.json {
		files = append(files, s.base64Files()...)
	}
	if s.file > 0 {
		files = append(files, s.fileFiles()...)
	}
	if s.files > 0 {
		count, err := s.countFiles(many, floor, even)
		if err != nil {
			return nil, err
		}
		files = append(files, count...)
	}
	for i := range files {
		size, err := files[i].sizeOf()
		if err != nil {
			return nil, files[i].refusal(err)
		}
		files[i].purpose = s.purposeOf(files[i], size)
	}
	return files, nil
}

// saidAboutTheServerSet names which limits are the stack's rather than the
// server's, and every group the set left out and why (untouchable rule 6). A
// group missing for a reason looks exactly like a group that was forgotten.
func saidAboutTheServerSet(args Args) []core.Said {
	s, err := settleServer(args)
	if err != nil {
		// Expand is about to refuse these same values with a message that
		// names the one that is wrong. A sentence here would be a second opinion.
		return nil
	}
	var out []core.Said
	if limits := s.defaultedLimits(); len(limits) > 0 {
		out = append(out, core.SaysN("preset.StackDefaults",
			"%s is what %s takes when nobody changed it. If your server sets its own, give it, or the set tests the default and not your server.",
			"%s are what %s takes when nobody changed them. If your server sets its own, give them, or the set tests the defaults and not your server.",
			core.A("Limits", limits), core.A("Stack", s.stack.name), core.A("Count", len(limits))))
	}
	switch {
	case s.file > 0:
		out = append(out, core.Says("preset.NoEnvelope",
			"this set holds no single file of the whole body-limit, because the file-limit would turn it away before the body-limit counted the form around it. A file-limit of 0 holds one in place of the files at the file-limit."))
	case s.noFile:
		out = append(out, core.Says("preset.FileLimitNought",
			"file-limit is 0, so this set holds no file at a limit on one file. Give the file-limit your server sets to add them."))
	default:
		out = append(out, core.Says("preset.NoFileLimit",
			"%s has no limit on one file, so this set holds no file at one. Give file-limit if your API sets one.", core.A("Stack", s.stack.name)))
	}
	if !s.stack.json {
		out = append(out, core.Says("preset.NoJSONBody",
			"%s is not known to count a JSON body against its body-limit, so this set holds none.", core.A("Stack", s.stack.name)))
	}
	switch {
	case s.noCount:
		out = append(out, core.Says("preset.MaxFilesNought",
			"max-files is 0, so this set holds no form at a limit on the number of files. Give the max-files your server sets to add them."))
	case s.files == 0:
		out = append(out, core.Says("preset.NoCountLimit",
			"%s has no limit on how many files one request carries, so this set holds no form at one. Give max-files if your API sets one.", core.A("Stack", s.stack.name)))
	}
	return out
}

// defaultedLimits is each limit the stack gave, each a sentence of its own
// so a window says the list in its language rather than in this one.
func (s serverSet) defaultedLimits() core.Conjoined {
	var limits core.Conjoined
	for _, param := range s.fromStack {
		switch param {
		case bodyLimitParam:
			limits = append(limits, core.Says("preset.TheBodyLimitOf", "the body-limit of %s", core.A("Bytes", core.ExactBytes(s.body))))
		case fileLimitParam:
			limits = append(limits, core.Says("preset.TheFileLimitOf", "the file-limit of %s", core.A("Bytes", core.ExactBytes(s.file))))
		case maxFilesParam:
			limits = append(limits, core.Says("preset.MaxFilesOf", "max-files of %d", core.A("Files", s.files)))
		}
	}
	return limits
}
