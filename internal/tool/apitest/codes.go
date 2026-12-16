package apitest

import (
	"fmt"
	"strconv"
	"strings"
)

// Which answers of a server mean what.
//
// Strict on purpose, the owner's decision of 2026-12-16
// (docs/API-TESTING-2026-12-16.md section 7.3). If "refused" were any 4xx,
// a server that turned every request away for a missing token would pass
// every test of a file it should refuse - the whole set green on a server
// that never looked at a file. So a refusal is 400, 413, 415 or 422 unless
// the person says otherwise, and every other answer is a failure with its
// cause named: 401 and 403 are about who sends, 404 and 405 about where,
// 429 about how often, and a 5xx is a server that broke rather than one that
// said no.

// codeRange is one status or one class of them, both ends included.
type codeRange struct{ from, to int }

// codeSet is the statuses one setting names, as it was written and as ranges.
type codeSet struct {
	written string
	ranges  []codeRange
}

// has says whether a status is one the set names.
func (s codeSet) has(code int) bool {
	for _, r := range s.ranges {
		if code >= r.from && code <= r.to {
			return true
		}
	}
	return false
}

// parseCodes reads a setting of statuses: three digit codes and classes such
// as 2xx, separated by commas.
//
// Spelled exactly, the way a closed set of names is (O168): 2XX is refused
// with the shape rather than understood, so a kit committed to a repository
// means one thing in every build that reads it.
func parseCodes(setting, raw string) (codeSet, error) {
	set := codeSet{written: raw}
	for _, word := range strings.Split(raw, ",") {
		word = strings.TrimSpace(word)
		if word == "" {
			continue
		}
		r, ok := codeOf(word)
		if !ok {
			return codeSet{}, &CodesError{Setting: setting, Given: word}
		}
		set.ranges = append(set.ranges, r)
	}
	if len(set.ranges) == 0 {
		return codeSet{}, &CodesError{Setting: setting, Given: raw}
	}
	return set, nil
}

// codeOf is one word of a setting of statuses as a range.
func codeOf(word string) (codeRange, bool) {
	if len(word) != 3 {
		return codeRange{}, false
	}
	if word[1:] == "xx" && word[0] >= '1' && word[0] <= '5' {
		from := int(word[0]-'0') * 100
		return codeRange{from: from, to: from + 99}, true
	}
	code, err := strconv.Atoi(word)
	if err != nil || code < 100 || code > 599 || word[0] == '+' || word[0] == '-' {
		return codeRange{}, false
	}
	return codeRange{from: code, to: code}, true
}

// overlap is a status both sets name, or nought when there is none. A status
// that means both accepted and refused would pass whichever the manifest
// expects, so the two are refused together rather than one winning.
func overlap(accept, reject codeSet) int {
	for code := 100; code <= 599; code++ {
		if accept.has(code) && reject.has(code) {
			return code
		}
	}
	return 0
}

// The causes of an answer that is neither an acceptance nor a refusal. Data,
// so the judge, the Postman collection and the k6 script name the same cause
// in the same words - the scripts carry these sentences in English, the way
// the command line does (D9).
const (
	causeNoAnswer = "no_answer"
	causeRedirect = "redirect"
	causeWho      = "who"
	causeWhere    = "where"
	causeHowOften = "how_often"
	causeBroke    = "broke"
	causeOther    = "other"
)

// causes is which statuses have which cause, first match first, and what the
// scripts say about one. A status no row names is causeOther. One table for
// the judge and for both scripts, so they cannot name a cause differently.
var causes = []struct {
	id       string
	from, to int
	says     string
}{
	{causeNoAnswer, 0, 0, "no answer came back, so the server was not reached or the connection broke"},
	{causeRedirect, 300, 399, "a redirect, which these requests do not follow"},
	{causeWho, 401, 401, "an answer about who may send, not about the file"},
	{causeWho, 403, 403, "an answer about who may send, not about the file"},
	{causeWho, 407, 407, "an answer about who may send, not about the file"},
	{causeWhere, 404, 405, "an answer saying the address or the method is wrong, not about the file"},
	{causeHowOften, 429, 429, "too many requests, so the server never looked at the file"},
	{causeBroke, 500, 599, "a server error, which is not a refusal of the file"},
}

// otherSays is what the scripts say about a status no row of causes names.
const otherSays = "an answer that is neither an acceptance nor a refusal in the settings"

// cause is why a status that is neither in the accept set nor in the reject
// set says nothing about the file.
func cause(code int) string {
	for _, c := range causes {
		if code >= c.from && code <= c.to {
			return c.id
		}
	}
	return causeOther
}

// jsRanges is a set as a JavaScript array of pairs.
func jsRanges(s codeSet) string {
	parts := make([]string, 0, len(s.ranges))
	for _, r := range s.ranges {
		parts = append(parts, fmt.Sprintf("[%d, %d]", r.from, r.to))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// jsWhy is a JavaScript function, said once in a script, that puts an answer
// into words when a check of it fails - the causes the judge names, from the
// same table.
func jsWhy(accept, reject codeSet) string {
	var b strings.Builder
	b.WriteString("const tfgCauses = [\n")
	for _, c := range causes {
		fmt.Fprintf(&b, "  [%d, %d, %s],\n", c.from, c.to, strconv.Quote(c.says))
	}
	b.WriteString("];\n")
	b.WriteString("function tfgWithin(code, ranges) {\n  return ranges.some((r) => code >= r[0] && code <= r[1]);\n}\n")
	b.WriteString("function tfgWhy(code) {\n")
	fmt.Fprintf(&b, "  if (tfgWithin(code, %s)) return 'got ' + code + ', an answer that accepts the file';\n", jsRanges(accept))
	fmt.Fprintf(&b, "  if (tfgWithin(code, %s)) return 'got ' + code + ', an answer that refuses the file';\n", jsRanges(reject))
	b.WriteString("  const found = tfgCauses.find((c) => code >= c[0] && code <= c[1]);\n")
	fmt.Fprintf(&b, "  return 'got ' + code + ', ' + (found ? found[2] : %s);\n", strconv.Quote(otherSays))
	b.WriteString("}\n")
	return b.String()
}

// regex is a set as the pattern a JMeter response assertion matches the
// whole status against.
func regex(s codeSet) string {
	parts := make([]string, 0, len(s.ranges))
	for _, r := range s.ranges {
		if r.to == r.from {
			parts = append(parts, strconv.Itoa(r.from))
			continue
		}
		parts = append(parts, strconv.Itoa(r.from/100)+`\d\d`)
	}
	return "(" + strings.Join(parts, "|") + ")"
}
