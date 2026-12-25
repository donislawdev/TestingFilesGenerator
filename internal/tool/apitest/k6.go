package apitest

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// mostK6Bytes is the most bytes of files a k6 script is written for.
//
// k6 reads every file whole before the first request - open() in its init
// stage is the stable way, and k6/experimental/fs, which reads as it sends, is
// experimental - and it needs about five times their size: four files of
// 256 MiB peaked at 4.7 GiB in k6 2.4.0 (docs/API-TESTING-2026-12-16.md
// section 10.8). 512 MiB of files is then about 2.4 GiB. A larger set goes to
// curl, which reads each file as it sends it.
const mostK6Bytes = 512 << 20

// k6Writer writes a k6 script: the requests as a list the one virtual user
// walks, a file opened once however many requests send it, and a line for the
// judge printed after each.
//
// One virtual user, so the files go one after another the way the other kits
// send them, and k6 holds each file once.
type k6Writer struct {
	w *bufio.Writer
	k kit
	n int
	// at is where each file is in the list of paths, and paths that list.
	at    map[string]int
	paths []string
	bytes int64
	// raw marks a script holding a request body, sent as it is rather than
	// in a form, so its end has the branch that sends one.
	raw bool
}

func (s *k6Writer) begin() error {
	fmt.Fprintf(s.w, "// Requests that send the files %s lists, written by tfg tool api-requests.\n", commentSafe(s.k.manifest))
	fmt.Fprintf(s.w, "// Run them in the folder this file is in, and keep the lines they print:\n")
	fmt.Fprintf(s.w, "//   k6 run --log-format raw --log-output file=results.txt %s\n", commentSafe(quotedArg(s.k.self)))
	// Measured on k6 2.4.0 (2026-12-16): a second run adds its lines to
	// the file, and the judge then finds every file twice.
	fmt.Fprintf(s.w, "// k6 adds to results.txt rather than starting it again, so remove it before running them again.\n")
	fmt.Fprintf(s.w, "// Then check the answers: tfg tool api-judge %s results.txt\n", commentSafe(quotedArg(s.k.manifest)))
	if own := s.k.ownStatuses(); own != nil {
		fmt.Fprintf(s.w, "// Add these statuses to that command too: %s.\n", commentSafe(strings.Join(own, ", ")))
	}
	if s.k.bearer {
		fmt.Fprintf(s.w, "// The token is read from the environment variable %s.\n", tokenVariable)
	}
	put(s.w, "import http from 'k6/http';\nimport { check } from 'k6';\nimport exec from 'k6/execution';\n\n")
	fmt.Fprintf(s.w, "const url = %s;\n", jsString(s.k.url))
	fmt.Fprintf(s.w, "const field = %s;\n", jsString(s.k.field))
	fmt.Fprintf(s.w, "const accept = %s;\n", jsRanges(s.k.accept))
	fmt.Fprintf(s.w, "const reject = %s;\n", jsRanges(s.k.reject))
	put(s.w, jsWhy(s.k.accept, s.k.reject))
	if s.k.bearer {
		fmt.Fprintf(s.w, "const token = __ENV.%s;\n", tokenVariable)
		fmt.Fprintf(s.w, "if (!token) throw new Error('Set the token in the environment variable %s first.');\n", tokenVariable)
		put(s.w, "const auth = { Authorization: 'Bearer ' + token };\n")
	} else {
		put(s.w, "const auth = {};\n")
	}
	put(s.w, "// The id, where the file is in paths, the name it is sent as, its type, and what is expected.\n")
	put(s.w, "const cases = [\n")
	return nil
}

func (s *k6Writer) add(r request) error {
	at, ok := s.at[r.path]
	if !ok {
		if s.bytes+r.bytes > mostK6Bytes {
			return &TooManyError{Target: targetK6, MostBytes: mostK6Bytes}
		}
		at = len(s.paths)
		s.at[r.path] = at
		s.paths = append(s.paths, r.path)
		s.bytes += r.bytes
	}
	want := judgedAs(r.outcome)
	if r.outcome == manifest.OutcomeUnspecified {
		want = manifest.OutcomeUnspecified
	}
	s.n++
	// A sixth element only on a request body: a case without one reads it
	// as undefined, so a script with no body is the script it always was.
	body := ""
	if r.raw && s.k.post {
		body, s.raw = ", 1", true
	}
	_, err := fmt.Fprintf(s.w, "[%s, %d, %s, %s, %s%s],\n", jsString(r.id), at, jsString(r.name), jsString(r.media), jsString(want), body)
	return err
}

func (s *k6Writer) end() error {
	put(s.w, "];\n\nconst paths = [\n")
	for _, p := range s.paths {
		put(s.w, jsString(p)+",\n")
	}
	put(s.w, "];\nconst files = paths.map((p) => open(p, 'b'));\n\n")
	put(s.w, "export const options = {\n")
	put(s.w, "  scenarios: { files: { executor: 'shared-iterations', vus: 1, iterations: cases.length, maxDuration: '24h' } },\n")
	put(s.w, "  thresholds: { checks: ['rate==1'] },\n")
	// k6 follows up to ten redirects by default, and the page one leads to
	// would then answer for the upload. Its own status is the answer.
	put(s.w, "  maxRedirects: 0,\n")
	put(s.w, "};\n\n")
	put(s.w, "export default function () {\n")
	put(s.w, "  const [id, at, name, media, want, body] = cases[exec.scenario.iterationInTest];\n")
	switch {
	case s.raw:
		// A request body as it is, under its own header - measured on k6
		// 2.4.0 (docs/API-TESTING-2026-12-16.md section 11.17).
		put(s.w, "  const res = body\n")
		put(s.w, "    ? http.post(url, files[at], { headers: Object.assign({ 'Content-Type': media }, auth), tags: { name: 'upload' } })\n")
		put(s.w, "    : http.post(url, { [field]: http.file(files[at], name, media) }, { headers: auth, tags: { name: 'upload' } });\n")
	case s.k.post:
		put(s.w, "  const res = http.post(url, { [field]: http.file(files[at], name, media) }, { headers: auth, tags: { name: 'upload' } });\n")
	default:
		put(s.w, "  const res = http.put(url, files[at], { headers: Object.assign({ 'Content-Type': media }, auth), tags: { name: 'upload' } });\n")
	}
	fmt.Fprintf(s.w, "  console.log(%s + id + '\\t' + res.status);\n", jsString(resultPrefix))
	put(s.w, "  if (want === 'unspecified') return;\n")
	put(s.w, "  const ok = tfgWithin(res.status, want === 'reject' ? reject : accept);\n")
	put(s.w, "  check(res, { [want === 'reject' ? 'is refused' : 'is accepted']: () => ok });\n")
	// The name as a JSON string, so a line break in it cannot start a line
	// of its own that reads like a result.
	put(s.w, "  if (!ok) console.error(id + ' ' + JSON.stringify(name) + ': ' + tfgWhy(res.status));\n")
	put(s.w, "}\n")
	return nil
}
