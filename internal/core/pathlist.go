package core

import "strings"

// Several paths as one value.
//
// What a tool works on is one string of a request and one string from an
// assistant, also where it takes many paths. They are written the way the file
// dialog of Windows writes several, and the way Copy as path in File Explorer
// hands them over: each in quotes, with a space or a line break between. A quote
// inside a name, which Linux and macOS allow, is written twice.
//
// A value that does not open with a quote is one path, whole. So a path with
// spaces in it, typed or pasted as it is, stays what it was before anything
// could take several.
//
// The box of the window has a line for each path instead (PathLines), because
// that is what somebody can read and take a path out of.

// JoinPaths writes paths as one value. SplitPaths of the answer is the paths.
func JoinPaths(paths []string) string {
	if len(paths) == 1 && standsAlone(paths[0]) {
		return paths[0]
	}
	quoted := make([]string, 0, len(paths))
	for _, p := range paths {
		quoted = append(quoted, inQuotes(p))
	}
	return strings.Join(quoted, " ")
}

func inQuotes(path string) string { return `"` + strings.ReplaceAll(path, `"`, `""`) + `"` }

// standsAlone says whether a path can be written without quotes and read back
// as itself.
func standsAlone(path string) bool {
	return !strings.HasPrefix(strings.TrimLeft(path, between), `"`)
}

// between is what may stand between two paths.
const between = " \t\r\n"

// SplitPaths reads the paths of one value, in the order they were written. A
// quote nobody closed runs to the end, so a path somebody is half way through
// typing is read as far as it goes. A path that is empty is not one.
func SplitPaths(value string) []string {
	if value == "" {
		return nil
	}
	if standsAlone(value) {
		return []string{value}
	}
	return pathsOf(value, between)
}

// PathLines writes paths one on a line, in quotes only where a path would not
// be read back as itself. ReadPathLines of the answer is the paths.
func PathLines(paths []string) string {
	lines := make([]string, 0, len(paths))
	for _, p := range paths {
		if !standsAlone(p) || strings.ContainsAny(p, "\r\n") || strings.Trim(p, between) != p {
			p = inQuotes(p)
		}
		lines = append(lines, p)
	}
	return strings.Join(lines, "\n")
}

// ReadPathLines reads the paths of a box with one on a line. Paths in quotes may
// share a line, so what Copy as path or a terminal hands over can be pasted.
func ReadPathLines(text string) []string { return pathsOf(text, "\r\n") }

// pathsOf reads paths, each in quotes or up to one of ends.
func pathsOf(text, ends string) []string {
	var out []string
	for rest := strings.TrimLeft(text, between); rest != ""; rest = strings.TrimLeft(rest, between) {
		var path string
		if rest[0] == '"' {
			path, rest = quotedPath(rest[1:])
		} else {
			path, rest = barePath(rest, ends)
		}
		if path != "" {
			out = append(out, path)
		}
	}
	return out
}

// quotedPath reads up to the quote that closes a path, and hands back what
// comes after it. Two quotes together are one of the name.
func quotedPath(s string) (path, rest string) {
	var b strings.Builder
	for {
		end := strings.IndexByte(s, '"')
		if end < 0 {
			b.WriteString(s)
			return b.String(), ""
		}
		b.WriteString(s[:end])
		s = s[end+1:]
		if !strings.HasPrefix(s, `"`) {
			return b.String(), s
		}
		b.WriteByte('"')
		s = s[1:]
	}
}

// barePath reads a path written without quotes, up to the first of ends.
func barePath(s, ends string) (path, rest string) {
	if end := strings.IndexAny(s, ends); end >= 0 {
		s, rest = s[:end], s[end:]
	}
	return strings.TrimRight(s, between), rest
}
