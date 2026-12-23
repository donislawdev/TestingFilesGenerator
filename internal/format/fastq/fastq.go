// Package fastq generates FASTQ files, the reads a DNA sequencer writes: a
// name, the bases, a plus sign and how sure the machine was of each base.
//
// The bases are drawn at random, so nothing here comes from any living thing.
// Measured on 2026-12-23 with tools/probes/text-formats-readers.py against
// Biopython and seqkit, which read the default file the same way.
package fastq

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "fastq"

// Setting names. Public names, so each is spelled once.
const (
	ReadLength = "read_length"
	Layout     = "layout"
	Scores     = "quality_scores"
	ReadNames  = "read_names"
	Trimmed    = "trimmed"
	Unknown    = "unknown_bases"
)

// The values of layout, quality_scores and read_names.
const (
	single      = "single"
	interleaved = "interleaved"

	binned  = "binned"
	full    = "full"
	phred64 = "phred64"

	illumina = "illumina"
	sra      = "sra"
	nanopore = "nanopore"
)

// maxReadLength is a read of a million bases, the longest a nanopore gives on
// a good day. One read is then two megabytes, held in memory whole.
const maxReadLength = 1_000_000

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "FASTQ sequencing reads",
		Extension:  ".fastq",
		MediaType:  "text/plain", // nothing is registered for it, and it is plain ASCII
		Padding:    format.PaddingChannel{Name: "the description of the last read"},
		Label:      format.LabelInternal,
		Oracle:     "python-biopython",
		Properties: properties(),
		Unsupported: []format.UnsupportedSetting{{
			Name:    textenc.Setting,
			Why:     core.Says("fastq.IsASCII", "a FASTQ file is plain ASCII, because one character stands for one base"),
			Instead: core.Says("format.UseIniTxtOrXML", "Use ini, txt or xml for a file in another encoding."),
		}},
	}, layout)
}

func properties() []format.Property {
	return []format.Property{
		{
			Name: ReadLength, Kind: format.PropertyInt,
			Min: 1, Max: maxReadLength, Default: "150",
			Detail: "How many bases every read has. Illumina machines give 50 to 300, and long reads of 10000 or more come from nanopores. One read has to fit in the file, so a long one needs a large file.",
		},
		{
			Name: Layout, Kind: format.PropertyChoice,
			Choices: []string{single, interleaved}, Default: single,
			Detail: "Whether the reads stand alone or in pairs. Interleaved pairs are the two ends of one fragment, " +
				"written one after the other in the same file.",
		},
		{
			Name: Scores, Kind: format.PropertyChoice,
			Choices: []string{binned, full, phred64}, Default: binned,
			Detail: "How the quality of every base is written. The four values are what new Illumina machines write, " +
				"and 2 to 41 uses every value between the two. Phred+64 is the scale of machines before 2011, " +
				"and a program that takes it for the usual one reads every base as nearly perfect.",
		},
		{
			Name: ReadNames, Kind: format.PropertyChoice,
			Choices: []string{illumina, sra, nanopore}, Default: illumina,
			Detail: "How the reads are named - as an Illumina machine names them, as the Sequence Read Archive does, or as a nanopore does.",
		},
		{
			Name: Trimmed, Kind: format.PropertyBool, Default: "false",
			Detail: "Whether the reads have different lengths, from half of read_length up to all of it, as after cutting off poor ends.",
		},
		{
			Name: Unknown, Kind: format.PropertyInt,
			Min: 0, Max: 100, Default: "0",
			Detail: "How many bases in a hundred the machine could not name. They are written as N with the lowest quality.",
		},
		entryfile.LineEndingSetting(entryfile.LF, "Every sequencer writes lf. Choose crlf for a file that went through a Windows editor, which some programs read with a stray character after every read."),
		entryfile.PitfallSetting(
			"One thing readers of FASTQ disagree about, in the first reads of the file. "+
				"Every reader refuses a quality one too short, and Biopython also refuses another name after the plus. "+
				"A quality that starts with @ opens with the sign a name starts with, bases on two lines break a read in the middle, "+
				"and bases in small letters are acgt instead of ACGT.",
			pitfalls),
	}
}

// pitfalls is the reads of each pitfall, by the value that asks for it.
var pitfalls = map[string][]string{
	"at-sign-quality":       {"@PITFALL:1\nACGTACGT\n+\n@FFFFFFF\n"},
	"duplicate-names":       {"@PITFALL:1\nACGTACGT\n+\nFFFFFFFF\n", "@PITFALL:1\nTTGGCCAA\n+\nFFFFFFFF\n"},
	"empty-read":            {"@PITFALL:1\n\n+\n\n"},
	"lowercase-bases":       {"@PITFALL:1\nacgtACGT\n+\nFFFFFFFF\n"},
	"many-lines":            {"@PITFALL:1\nACGTACGT\nTTGGCCAA\n+\nFFFFFFFF\nFFFFFFFF\n"},
	"other-name-after-plus": {"@PITFALL:1\nACGTACGT\n+PITFALL:2\nFFFFFFFF\n"},
	"quality-length":        {"@PITFALL:1\nACGTACGT\n+\nFFFFFFF\n"},
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	s := style{Values: v, seed: r.Seed}
	first := pitfalls[v.Of(entryfile.Pitfall)]
	return entryfile.Layout{
		ID: id, Name: "FASTQ", Codec: textenc.Default(),
		Head:  func(string) string { return s.head(first) },
		Taken: int64(len(first)),
		Entry: s.reads,
		Why: core.Says("fastq.HoldsWholeReads",
			"a file holds whole reads, and with read_length %d one of them needs that much", core.A("Length", v.Number(ReadLength))),
		Properties: v.Facts(),
	}, nil
}
