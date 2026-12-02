package htmlfile

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/picture"
)

// Pictures inside the page: real files of a picture format, each in a data:
// URL (RFC 2397) in a paragraph of its own - on a line of its own too, unless
// the whole page is one line - the way a page saved as one file carries them.
// The settings are the ones a mail message has, with the same
// names and the same meaning (package picture).
//
// Measured on 2026-10-14 on pages from this program (docs/HTML-3-2026-10-14.md
// section 9), and this is what the details below say: Chromium shows every
// picture format but tiff, the Nu HTML Checker calls a line break inside src an
// error - so the base64 is one line - and lxml keeps no attribute past ten
// million characters unless told to read huge trees.

// picturesGroup is the block the picture settings sit in, on both surfaces.
const picturesGroup = "Pictures in the page"

// maxPage is the largest page this format plans with pictures in it. Far above
// anything a disk holds, and far enough below the int64 every size is counted
// in that adding the pictures up cannot wrap round - eml's maxMessage, for its
// reason.
const maxPage = int64(1) << 60

// pictureProperties are the settings of the pictures the page shows.
func pictureProperties() []format.Property {
	return picture.Properties(picturesGroup, picture.Details{
		Count: "How many pictures the page shows, each one a real file of its format written into the page as a data: URL, so opening the page fetches nothing. " +
			"They sit above the blocks, each in a paragraph of its own, and each says which it is in its alt text.",
		Format: "The format of the pictures. Any format whose files are pictures, such as `png`, `jpg` or `gif`. Chromium shows every one of them but tiff.",
		Size: "How big each picture is. Inside the page it is base64 on one line, about a third larger. " +
			"lxml, and BeautifulSoup on top of it, leave out a picture past about 7.1 MB unless told to read huge trees. " +
			"On Linux lxml took over 20 seconds over such a page, and with a 15 MB picture it lost the rest of the page as well.",
	})
}

// pictureLine is one picture, planned: the file, and the line it sits on up
// to where the base64 starts and after it ends. An indented page writes the
// depth of its content in front of the line, which the plan does not keep.
type pictureLine struct {
	desc        format.Descriptor
	plan        format.Plan
	open, close string
}

// bytes is what the line takes in the page, its indentation lead bytes long.
func (p pictureLine) bytes(lead int64) int64 {
	return lead + int64(len(p.open)) + base64Length(p.plan.Bytes) + int64(len(p.close))
}

// planPictures plans the pictures, each with the seed of its place (RC4), so
// asking for one more changes none of the others. The format is asked whether
// it is a picture even when none are asked for: a value the setting cannot
// take is a mistake either way, and eml refuses it the same way.
//
// A page too small for its pictures alone, the fixed bytes beside them, is
// refused before any picture is made (picture.BelowFloor).
func planPictures(ctx context.Context, r format.Request, page settings, fixed int64) ([]pictureLine, int64, error) {
	s, m := page.pictures, page.spelling()
	desc, ok, err := picture.Of(s.Format)
	if err != nil {
		return nil, 0, err
	}
	if !ok {
		return nil, 0, &format.PropertyValueError{
			Format: "html", Key: picture.Format, Value: s.Format,
			Reason: core.Says("html.APictureInThePageIs", "a picture in the page has to be a file of a picture format"),
			Remedy: core.Says("html.UseOneOfThePictureFormats", "Use one of: %s.", core.A("Formats", strings.Join(picture.Formats(), ", "))),
		}
	}
	lead := page.leadBytes()
	floor := s.Floor(fixed, func(n int64) int64 { return lead + base64Length(n) })
	if floor > maxPage {
		return nil, 0, pageTooLarge(floor)
	}
	if s.RefusedAtFloor() && r.Bytes < floor {
		return nil, 0, picture.AtFloor(belowMinimum(page, r.Bytes, floor))
	}
	out := make([]pictureLine, 0, s.Count)
	var sum int64
	for i := 0; i < s.Count; i++ {
		cp, err := format.PlanWith(ctx, desc.Generator, format.Request{Bytes: s.Size, Seed: core.FileSeed(r.Seed, i), Label: r.Label})
		if err != nil {
			return nil, 0, format.StopOr(ctx, core.Refuse(core.Says("html.ThePictureCannotBe", "html: the %s picture cannot be made: %w",
				core.A("Format", desc.ID), core.A("Err", err))))
		}
		if cp.Bytes > maxPage {
			return nil, 0, pageTooLarge(cp.Bytes)
		}
		line := pictureLine{desc: desc, plan: cp, open: pictureOpen(m, desc, i+1), close: m[pictureTail]}
		if sum += line.bytes(page.leadBytes()); sum > maxPage {
			return nil, 0, pageTooLarge(sum)
		}
		out = append(out, line)
	}
	return out, sum, nil
}

// pictureOpen is a picture's line up to its base64. The alt text is the name
// the picture has in a mail message, inline_0001.png, so a tester reading
// either finds the same picture by the same name.
func pictureOpen(m *markup, desc format.Descriptor, n int) string {
	name := fmt.Sprintf("inline_%04d%s", n, desc.Extension)
	return m[pictureLead] + name + `" src="data:` + desc.MediaType + `;base64,`
}

// pageTooLarge refuses pictures that add up past maxPage.
func pageTooLarge(asked int64) error {
	return &format.AboveMaximumError{
		Format:    "HTML",
		Requested: asked,
		Maximum:   maxPage,
		Reason:    core.Says("html.APageThisLargeCannotBe", "a page this large cannot be counted to the byte in this build"),
		Hint:      core.Says("html.AskForSmallerPictures", "Ask for fewer or smaller pictures."),
	}
}

// base64Length is how many characters n bytes take in base64 on one line.
func base64Length(n int64) int64 { return (n + 2) / 3 * 4 }

// describePictures adds the pictures to what reaches the manifest, in the words
// eml uses for its own.
func describePictures(props map[string]any, s picture.Settings, lines []pictureLine) {
	var raw, encoded int64
	for _, p := range lines {
		raw += p.plan.Bytes
		encoded += base64Length(p.plan.Bytes)
	}
	picture.Describe(props, s, len(lines), raw, encoded)
}

// writePictures writes every picture's line, each file made by its own
// generator as it is written, so a picture of a hundred megabytes never sits in
// memory.
func writePictures(ctx context.Context, w io.Writer, lines []pictureLine, lead string) error {
	for _, p := range lines {
		if err := core.WriteAll(w, []byte(lead)); err != nil {
			return err
		}
		if err := core.WriteAll(w, []byte(p.open)); err != nil {
			return err
		}
		c := counted{w: w}
		enc := base64.NewEncoder(base64.StdEncoding, &c)
		if err := p.desc.Generator.Write(ctx, enc, p.plan); err != nil {
			return err
		}
		if err := enc.Close(); err != nil {
			return err
		}
		// The size of the whole page rests on each picture coming out as its
		// plan says, so one that does not is a defect, not a page of the
		// wrong size.
		if want := base64Length(p.plan.Bytes); c.n != want {
			return core.Defect(fmt.Errorf("html: the %s picture came out as %d B of base64 where its plan gives %d B",
				p.desc.ID, c.n, want))
		}
		if err := core.WriteAll(w, []byte(p.close)); err != nil {
			return err
		}
	}
	return nil
}

// counted is a writer that keeps count.
type counted struct {
	w io.Writer
	n int64
}

func (c *counted) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
