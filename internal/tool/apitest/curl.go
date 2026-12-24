package apitest

import (
	"bufio"
	"fmt"
	"strings"
)

// curlWriter writes a config file for curl -K: one request a file, separated
// by "next", each printing one line for the judge.
//
// The answer of each request is not thrown away. -o /dev/null writes a real
// file C:\dev\null on Windows and --out-null is newer than the curl of most
// systems (measured, docs/API-TESTING-2026-12-16.md section 10.8), so the
// answers go where the lines go, and each line starts on a line of its own.
// The file of results then shows what the server said beside each status.
type curlWriter struct {
	w *bufio.Writer
	k kit
	n int
}

func (c *curlWriter) begin() error {
	fmt.Fprintf(c.w, "# Requests that send the files %s lists, written by tfg tool api-requests.\n", commentSafe(c.k.manifest))
	fmt.Fprintf(c.w, "# Run them in the folder this file is in, and keep what they print:\n")
	fmt.Fprintf(c.w, "#   curl -K %s > results.txt\n", commentSafe(quotedArg(c.k.self)))
	fmt.Fprintf(c.w, "# On Windows PowerShell 5.1 curl is another command: type curl.exe.\n")
	fmt.Fprintf(c.w, "# Then check the answers: tfg tool api-judge %s results.txt\n", commentSafe(quotedArg(c.k.manifest)))
	if own := c.k.ownStatuses(); own != nil {
		fmt.Fprintf(c.w, "# Add these statuses to that command too: %s.\n", commentSafe(strings.Join(own, ", ")))
	}
	fmt.Fprintf(c.w, "# curl stops at the first file it cannot read, and the judge names every file after it.\n")
	if c.k.bearer {
		fmt.Fprintf(c.w, "# The token is read from the environment variable %s when this runs, which takes curl 8.3 or newer.\n", tokenVariable)
		fmt.Fprintf(c.w, "variable = %%%s\n", tokenVariable)
	}
	return nil
}

func (c *curlWriter) add(r request) error {
	if c.n > 0 {
		put(c.w, "next\n")
	}
	c.n++
	fmt.Fprintf(c.w, "url = %s\n", curlQuoted(c.k.url))
	// The address is not a pattern: [ and { in it are sent as they are.
	put(c.w, "globoff\n")
	if c.k.post && !r.raw {
		form := c.k.field + "=@" + formQuoted(r.path) + ";filename=" + formQuoted(r.name) + ";type=" + r.media
		fmt.Fprintf(c.w, "form = %s\n", curlQuoted(form))
	} else {
		fmt.Fprintf(c.w, "upload-file = %s\n", curlQuoted(r.path))
		c.postIfAsked()
		fmt.Fprintf(c.w, "header = %s\n", curlQuoted("Content-Type: "+r.media))
	}
	if c.k.bearer {
		fmt.Fprintf(c.w, "expand-header = %s\n", curlQuoted("Authorization: Bearer {{"+tokenVariable+"}}"))
	}
	put(c.w, "silent\nshow-error\n")
	// The id is one plainID allows, so nothing in it is an escape of
	// write-out's own.
	fmt.Fprintf(c.w, "write-out = %s\n", curlQuoted("\n"+resultPrefix+r.id+"\t%{http_code}\n"))
	return nil
}

func (c *curlWriter) end() error { return nil }

// postIfAsked makes a file sent as the whole body go with POST in a kit that
// posts. upload-file sends with PUT unless told otherwise, and with request
// set it sends the file byte for byte under the header of its block -
// measured on curl 8.23.0 (docs/API-TESTING-2026-12-16.md section 11.17).
func (c *curlWriter) postIfAsked() {
	if c.k.post {
		put(c.w, "request = \"POST\"\n")
	}
}

// curlQuoted is a value of a curl config file in double quotes. The config
// reader knows five escapes and takes every other character as it is
// (measured on 7.88.1 to 8.24.0 with a tab, a carriage return and a line
// feed inside a name).
func curlQuoted(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\v':
			b.WriteString(`\v`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// formQuoted is a word of curl's -F in double quotes, so a semicolon or a
// comma in a path or a name is part of it rather than the start of the next.
func formQuoted(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
