// Package txt generates plain text files.
//
// TXT is the baseline of the whole tool. No compression, no container, no
// encoder - if the exact size promise does not hold here it holds nowhere.
package txt

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/prose"
)

// The padding channel is the content itself, and it has no limit. A text file
// takes as many bytes as you give it, which is why this format is the first
// one built - it isolates the size arithmetic from every other difficulty.

const generatorVersion = "1"

func init() {
	d := text.Descriptor()
	d.Name, d.Extension = "Plain text", ".txt"
	d.MediaType = "text/plain" // IANA, RFC 2046
	d.Padding.Name = "file content"
	// Line endings and line length come later. Until they do, declaring only
	// what is here is what makes a recipe asking for them fail loudly instead
	// of quietly producing something else.
	d.GeneratorVersion = generatorVersion
	format.Register(d)
}

// text is this format to the package that plans and writes it.
var text = prose.Kind{
	ID: "txt", Name: "TXT", AfterLabel: "\n",
	Facts: map[string]any{"content": "english"}, Words: words,
}

// words is the filler vocabulary. English by default, because a generated
// file is English unless the user asks for another locale.
var words = []string{
	"account", "after", "again", "amount", "answer", "before", "between",
	"branch", "buffer", "build", "cache", "change", "client", "column",
	"config", "content", "create", "default", "delete", "detail", "device",
	"differ", "domain", "during", "effect", "either", "engine", "entry",
	"error", "export", "field", "filter", "folder", "format", "handle",
	"header", "import", "index", "input", "insert", "invoice", "layer",
	"length", "level", "limit", "loader", "market", "matter", "member",
	"method", "module", "notice", "number", "object", "office", "option",
	"output", "packet", "parent", "parser", "period", "policy", "prefix",
	"process", "public", "query", "reason", "record", "region", "report",
	"result", "return", "sample", "schema", "script", "search", "sender",
	"server", "signal", "single", "source", "status", "stream", "string",
	"switch", "system", "target", "thread", "ticket", "toggle", "token",
	"update", "upload", "vendor", "verify", "version", "volume", "window",
	"worker", "wrapper", "writer",
}
