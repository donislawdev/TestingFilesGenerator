// Package eml generates mail messages (RFC 5322 with MIME): a text, in plain
// text, HTML or both, alone or in the frame of a newsletter, and real files of
// other formats attached to it in base64.
//
// What makes this format worth its place is what a system that takes mail in
// does with it - a helpdesk turning messages into tickets, a gateway scanning
// attachments, an archive keeping them. The size a limit is checked against
// is the message, a third larger than the files it carries. The names of the
// files can be written four ways, and readers do not agree on two of them.
// docs/EML-2026-10-07.md has the measurement this is built on.
package eml

import (
	"context"
	"fmt"
	"io"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/picture"
)

const generatorVersion = "1"

func init() {
	format.Register(format.Descriptor{
		ID:          "eml",
		Name:        "Email message",
		Extension:   ".eml",
		MediaType:   "message/rfc822", // IANA, RFC 2046
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// The header lines and an empty text, for the default settings. Every
		// other combination answers for itself through the same refusal, the
		// way json and geojson declare their default layout's minimum.
		MinBytes: minimumBytes(),

		Padding: format.PaddingChannel{
			Name: "the words of the text, in every text part",
			// Before the attached files when there are any, at the end when
			// there are none - so inside, where the format decides.
			Where:    format.PlacementInside,
			Capacity: 0,
		},
		Label:            format.LabelVisible,
		Oracle:           "python-email",
		Properties:       properties(),
		Container:        &members,
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

// minimumBytes is the smallest message the default settings make, measured by
// the code that writes it.
func minimumBytes() int64 {
	s, err := parse(nil)
	if err != nil {
		panic(fmt.Sprintf("eml: the default settings do not parse: %v", err))
	}
	return newMessage(s, 0, nil, nil).size()
}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	return g.PlanContext(context.Background(), r)
}

// PlanContext is Plan, stoppable between one file the message carries and the
// next.
func (generator) PlanContext(ctx context.Context, r format.Request) (format.Plan, error) {
	if !r.SizeFromContents && r.Bytes > maxMessage {
		return format.Plan{}, aboveLargest(r.Bytes)
	}
	s, err := parse(r.Properties)
	if err != nil {
		return format.Plan{}, err
	}
	groups, err := archive.GroupsThrough("eml", r, door)
	if err != nil {
		return format.Plan{}, err
	}
	children, pics, err := planChildren(ctx, r, groups, s)
	if err != nil {
		return format.Plan{}, err
	}
	m := newMessage(s, r.Seed, children, pics)

	var notes []format.Note
	target := r.Bytes
	if r.SizeFromContents {
		target = settle(m, r)
	} else if notes, err = fit(m, r); err != nil {
		return format.Plan{}, err
	}
	share(m, target)
	if got := m.size(); got != target {
		return format.Plan{}, core.Defect(fmt.Errorf("eml: the message comes to %d B and %d B were planned", got, target))
	}
	p := describe(m, groups, target)
	p.Notes = append(notes, p.Notes...)
	return p, nil
}

// aboveLargest refuses a message asked for above the largest this format
// counts in - before the files it carries are planned, so the answer is about
// the size asked and comes at once whatever is attached.
//
// Until 2026-10-27 only the attachments were held to the ceiling, and a text
// in base64 of 9223372036854775807B or one byte less never came back: near the
// top of int64 the length of the encoded words wraps round, the search in
// shareBase64 is handed a size that does not grow with them, and what it
// leaves goes to empty lines, billions of them, one at a time
// (docs/STABILITY-REVIEW-2026-10-26.md, R15). The search itself is left as it
// is, because below this ceiling nothing in it can wrap. A message sized from
// what it carries is not asked: its attachments have the ceiling already.
func aboveLargest(asked int64) error {
	return &format.AboveMaximumError{
		Format:    "EML",
		Requested: asked,
		Maximum:   maxMessage,
		Reason:    core.Says("eml.AMessageThisLargeCannotBe", "a message this large cannot be counted to the byte in this build"),
		Hint:      core.Says("eml.AskForBOrLess", "Ask for %d B or less.", core.A("Most", maxMessage)),
	}
}

// carriedInBase64 is why a message that carries files is as large as it is,
// for the refusal of a size below it and of one below its pictures' floor.
func carriedInBase64() core.Said {
	return core.Says("eml.AMessageHoldsItsHeaderLines", "a message holds its header lines, its parts and every file it carries in base64, "+
		"which is about a third larger than the file itself")
}

// fit makes room for the label in a message of the size asked for, or says
// why the size is too small. A label that does not fit is left out with a
// note, as txt leaves it out - the minimum is the message without it.
func fit(m *message, r format.Request) ([]format.Note, error) {
	bare := m.size()
	if r.Bytes < bare {
		// The reason a tester needs is the base64, when there is anything
		// attached - and a sentence about attached files is wrong for a
		// message that has none.
		reason := core.Says("eml.AMessageHoldsItsHeaderLinesAndText", "a message holds its header lines and the lines that open its text")
		if m.s.layout == Newsletter {
			reason = core.Says("eml.ANewsletterHoldsItsHeaderLinesAndFrame", "a newsletter holds its header lines and the frame around its text")
		}
		if len(m.children)+len(m.pictures) > 0 {
			reason = carriedInBase64()
		}
		return nil, &format.BelowMinimumError{
			Format:    "EML",
			Requested: r.Bytes,
			Minimum:   bare,
			Reason:    reason,
			Hint:      core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", bare)),
		}
	}
	if !r.Label {
		return nil, nil
	}
	m.label = r.LabelText("eml")
	if m.size() <= r.Bytes {
		return nil, nil
	}
	cost := m.size() - bare
	m.label = ""
	// Silence is banned - a file the user believes carries a label has to say
	// that it does not.
	return []format.Note{{
		Code: "label_omitted",
		Detail: core.Says("format.TheLabelNeedsBAndThe", "The label needs %d B and the file is %d B, so this file carries no label. Its name and the manifest still identify it.",
			core.A("Length", cost), core.A("Bytes", r.Bytes)),
	}}, nil
}

// settle is the size of a message whose size comes from what it carries: no
// words beyond the label, and the label states the size. A longer number makes
// a longer label, so the two are settled against each other - the size only
// grows, so it settles in a few rounds.
func settle(m *message, r format.Request) int64 {
	size := m.size()
	for round := 0; r.Label && round < 8; round++ {
		m.label = r.LabelSized("eml", size)
		next := m.size()
		if next == size {
			break
		}
		size = next
	}
	return size
}

// share hands the bytes still owed to the words of the text, so the message
// comes to target. alternative has the same words in both parts, so it takes
// them two at a time, and an odd one becomes the space parity puts in the HTML.
func share(m *message, target int64) {
	if m.s.encoding == Base64 {
		shareBase64(m, target)
		return
	}
	rest := target - m.size()
	if m.s.body != Alternative {
		m.text = rest
		return
	}
	m.parity = rest%2 == 1
	m.text = rest / 2
}

// shareBase64 is share for a text in base64, where the words grow the message
// four characters at a time and a line break at a time. The most words that
// fit are found by halving - the size only grows with them - and what is left,
// less than a step, goes to empty lines after the text and, for the odd byte
// crlf leaves, to one more digit in the Message-ID.
func shareBase64(m *message, target int64) {
	lo, hi := int64(0), target
	for lo < hi {
		m.text = lo + (hi-lo+1)/2
		if m.size() <= target {
			lo = m.text
		} else {
			hi = m.text - 1
		}
	}
	m.text = lo
	left := target - m.size()
	eol := int64(len(m.s.eol))
	m.blanks, m.longID = int(left/eol), left%eol == 1
}

// describe is the plan and what reaches the manifest - public names under
// rule 10, approved on 2026-10-07 (docs/EML-2026-10-07.md section 10.5).
func describe(m *message, groups []format.Content, target int64) format.Plan {
	var raw, encoded int64
	attached := m.children[:len(m.children)-forwarded(m)]
	for _, c := range attached {
		raw += c.plan.Bytes
		encoded += c.encoded
	}
	p := format.Plan{
		Bytes:       target,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			Body:                         m.s.body,
			Layout:                       m.s.layout,
			TextEncoding:                 m.s.encoding,
			Charset:                      m.s.declared(),
			Headers:                      m.s.headers,
			Recipients:                   m.s.recipients,
			LineEndings:                  m.s.endings,
			FilenameStyle:                m.s.names,
			Attachments:                  len(attached),
			MessageDepth:                 m.s.depth,
			"contains":                   archive.ContentSummary(groups),
			"attachment_bytes":           raw,
			"attachment_encoded_bytes":   encoded,
			"mime_entities":              m.entities(),
			"subject":                    m.id.subject,
			"message_id":                 m.messageID(),
			format.PropertyLabelEmbedded: m.label != "",
		},
		Memo: m,
	}
	// The one format shape keeps the keys the archives give it, so a test
	// written against one container reads the other the same way.
	if len(groups) == 1 {
		p.Properties[AttachmentFormat] = groups[0].Format
		p.Properties[AttachmentSize] = groups[0].Bytes
	}
	// Only a newsletter has an address to unsubscribe at, and a key that is
	// there for every message would name one that does not exist.
	if m.s.layout == Newsletter {
		p.Properties[UnsubscribeURL] = m.id.unsubscribe
	}
	describePictures(p.Properties, m)
	// The attached files and the pictures the text shows are two lists, and
	// the message writes every one of them after the one before.
	plan := func(c child) format.Plan { return c.plan }
	p.Holds = max(format.OneAtATime(m.children, plan), format.OneAtATime(m.pictures, plan))
	p.Notes = format.NotesInside(slices.Concat(m.children, m.pictures), func(_ int, c child) (string, format.Plan) { return c.name, c.plan })
	return p
}

// forwarded is how many of the children are the message depth asks for
// rather than files somebody attached: one or none.
func forwarded(m *message) int {
	if m.s.depth > 1 {
		return 1
	}
	return 0
}

// describePictures adds the pictures to what reaches the manifest, in the
// words html uses for its own.
func describePictures(props map[string]any, m *message) {
	var raw, encoded int64
	for _, c := range m.pictures {
		raw += c.plan.Bytes
		encoded += c.encoded
	}
	picture.Describe(props, m.s.pictures, len(m.pictures), raw, encoded)
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(*message)
	if !ok {
		return core.Defect(fmt.Errorf("eml: the plan was not produced by this generator"))
	}
	o := out{w: w, ctx: ctx, eol: m.s.eol, scratch: make([]byte, 0, chunkSize+64)}
	m.emit(&o)
	return o.err
}
