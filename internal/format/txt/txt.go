// Package txt generates plain text files.
//
// TXT is the baseline of the whole tool. No compression, no container, no
// encoder - if the exact size promise does not hold here it holds nowhere.
package txt

import (
	"context"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/prose"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// The padding channel is the content itself, and it has no limit. A text file
// takes as many bytes as you give it, which is why this format is the first
// one built - it isolates the size arithmetic from every other difficulty.

const generatorVersion = "1"

func init() {
	format.Register(format.Descriptor{
		ID:          "txt",
		Name:        "Plain text",
		Extension:   ".txt",
		MediaType:   "text/plain", // IANA, RFC 2046
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// An empty text file is a valid text file. TXT is one of the two
		// formats in Tier 1 that can legitimately be zero bytes.
		MinBytes: format.Fixed(0),

		Padding: format.PaddingChannel{
			Name:     "file content",
			Where:    format.PlacementEnd,
			Capacity: 0,
		},
		Label: format.LabelVisible,
		// No reference tool: a reader is handed a path and nothing else, so it
		// would have to GUESS which encoding the file claims - and a checker
		// that guesses agrees with a file written in the wrong one. The layer
		// that can be TOLD is the structural check, and that is where this
		// format's encoding is verified.
		Oracle: format.OracleNone,
		// Line endings and line length come later. Until they do, declaring
		// only what is here is what makes a recipe asking for them fail loudly
		// instead of quietly producing something else.
		Properties:       textenc.Axes(textenc.Setting, textenc.SettingBOM),
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

// text is this format to the package that plans and writes it.
var text = prose.Kind{ID: "txt", Name: "TXT", AfterLabel: "\n"}

func (generator) Plan(r format.Request) (format.Plan, error) {
	return text.Plan(r, map[string]any{"content": "english"})
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	t, err := text.Begin(w, p)
	if err != nil {
		return err
	}
	return t.Fill(ctx, words)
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
