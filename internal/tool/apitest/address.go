package apitest

import (
	"strconv"
	"strings"
)

// The problems an address can have, each its own refusal.
const (
	urlMissing     = "missing"
	urlScheme      = "scheme"
	urlNoHost      = "no_host"
	urlCredentials = "credentials"
	urlCharacter   = "character"
	urlNoName      = "no_name"
	urlPort        = "port"
)

// checkURL refuses an address a kit could not send to as written.
//
// Read by hand rather than with net/url: nothing below the window imports a
// package of net (network_test.go), and the questions are few. The scheme is
// http or https, because every one of the four tools speaks those and nothing
// else is an upload. A name and a password in the address are refused,
// because a kit is text people commit. A character no address may hold - a
// space, a quote, anything outside ASCII - is refused rather than encoded,
// because encoding it here would send somewhere the person did not write.
//
// putByCurl is curl sending a file as the whole body with -T, which adds the
// name of the file to an address whose path is empty or ends in a slash
// (curl's manual, --upload-file) - so the file would go somewhere else.
func checkURL(raw string, putByCurl bool) error {
	if raw == "" {
		return &URLError{Problem: urlMissing}
	}
	if r, bad := badCharacter(raw); bad {
		return &URLError{Given: raw, Problem: urlCharacter, Char: r}
	}
	rest, ok := afterScheme(raw)
	if !ok {
		return &URLError{Given: raw, Problem: urlScheme}
	}
	authority, path := splitAuthority(rest)
	if problem := authorityProblem(authority); problem != "" {
		return &URLError{Given: raw, Problem: problem}
	}
	if putByCurl && (path == "" || strings.HasSuffix(path, "/")) {
		return &URLError{Given: raw, Problem: urlNoName}
	}
	return nil
}

// badCharacter is the first character of an address no address may hold as
// it is.
func badCharacter(raw string) (rune, bool) {
	for _, r := range raw {
		if r <= 0x20 || r == 0x7f || r >= 0x80 || strings.ContainsRune("\"<>\\^`{|}", r) {
			return r, true
		}
	}
	return 0, false
}

// afterScheme is the address after http:// or https://, whatever their case.
func afterScheme(raw string) (string, bool) {
	lower := strings.ToLower(raw)
	for _, scheme := range []string{"http://", "https://"} {
		if strings.HasPrefix(lower, scheme) {
			return raw[len(scheme):], true
		}
	}
	return "", false
}

// splitAuthority is the server and port of an address, and its path without
// the query and the fragment.
func splitAuthority(rest string) (string, string) {
	end := strings.IndexAny(rest, "/?#")
	if end < 0 {
		return rest, ""
	}
	path := rest[end:]
	if cut := strings.IndexAny(path, "?#"); cut >= 0 {
		path = path[:cut]
	}
	return rest[:end], path
}

// authorityProblem is what is wrong with the server and port of an address,
// or nothing.
func authorityProblem(authority string) string {
	if strings.Contains(authority, "@") {
		return urlCredentials
	}
	port := portOf(authority)
	if strings.TrimSuffix(authority, port) == "" {
		return urlNoHost
	}
	if port == "" {
		return ""
	}
	if n, err := strconv.Atoi(port[1:]); err != nil || n < 1 || n > 65535 || port[1] == '+' {
		return urlPort
	}
	return ""
}

// portOf is the ":port" at the end of an authority, or nothing. An address
// of IPv6 in brackets holds colons of its own, so only a colon after the
// closing bracket starts a port.
func portOf(authority string) string {
	at := strings.LastIndexByte(authority, ':')
	if at < 0 || at < strings.LastIndexByte(authority, ']') {
		return ""
	}
	return authority[at:]
}
