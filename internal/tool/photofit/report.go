package photofit

import (
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/picture"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// Fitted is what --json prints.
type Fitted struct {
	LimitBytes int64 `json:"limit_bytes,omitempty"`
	// SavedBytes is what all the new files take less than their originals. Under
	// nought when they take more.
	SavedBytes int64   `json:"saved_bytes"`
	Photos     []Photo `json:"photos"`
	LeftOut    LeftOut `json:"left_out"`
}

// Photo is one photo a smaller copy was made of.
type Photo struct {
	Path         string `json:"path"`
	NewPath      string `json:"new_path"`
	BytesBefore  int64  `json:"bytes_before"`
	BytesAfter   int64  `json:"bytes_after"`
	WidthBefore  int    `json:"width_before"`
	HeightBefore int    `json:"height_before"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	FormatBefore string `json:"format_before"`
	Format       string `json:"format"`
	// Quality is from 1 to 100, and Colors how many a PNG was brought down to.
	// Each is there for the formats that have it.
	Quality int `json:"quality,omitempty"`
	Colors  int `json:"colors,omitempty"`
}

// LeftOut is the photos no copy was made of, by why.
type LeftOut struct {
	UnderLimit   []string  `json:"under_limit"`
	AlreadySmall []string  `json:"already_small"`
	GivenTwice   []string  `json:"given_twice"`
	Hidden       int       `json:"hidden"`
	Links        int       `json:"links"`
	CloudOnly    int       `json:"cloud_only"`
	Failed       []Problem `json:"failed"`
}

// Problem is one photo that could not be made smaller.
type Problem struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// tallied is the outcomes sorted by what is said about them.
type tallied struct {
	fits, small, shrunk, larger, white, asJPG []string
	failed                                    []failure
	cloud                                     int
	first                                     error
}

func resultOf(w *work, done []outcome) (tool.Result, error) {
	data := &Fitted{LimitBytes: w.want.limit, Photos: []Photo{}}
	var out tool.Result
	t := tallied{failed: w.found.failed, cloud: w.found.cloud}
	for _, o := range done {
		t.add(o)
		if o.newFile == "" {
			continue
		}
		if out.Folder == "" {
			out.Folder = o.into
		}
		data.Photos = append(data.Photos, photoOf(o))
		data.SavedBytes += o.before - o.after
		out.Rows = append(out.Rows, rowOf(o))
	}
	if len(done) == 1 && w.found.jobs[0].numbered && t.first != nil {
		// One photo was asked about, so why it was not done is the answer rather
		// than a remark under an empty table.
		return tool.Result{}, t.first
	}
	out.Partial = len(t.failed) > 0
	data.LeftOut = leftOf(w.found, t)
	out.Data = data
	out.Notes = notesOf(w.found, t, data)
	if out.Folder == "" {
		out.Folder = w.found.first
	}
	if len(data.Photos) == 0 && len(t.failed) == 0 {
		out.Concluded = noPhotos
		if len(t.fits)+len(t.small) > 0 {
			out.Concluded = allFine
		}
	}
	return out, nil
}

func (t *tallied) add(o outcome) {
	note := func(list *[]string, is bool) {
		if is {
			*list = append(*list, o.photo)
		}
	}
	note(&t.fits, o.left == noteFits)
	note(&t.small, o.left == noteSmall)
	note(&t.shrunk, o.shrunk && o.newFile != "")
	note(&t.white, o.white && o.newFile != "")
	note(&t.asJPG, o.asJPG)
	note(&t.larger, o.after > o.before && o.newFile != "")
	if o.left == noteCloud {
		t.cloud++
	}
	if o.why != nil {
		t.failed = append(t.failed, failure{o.photo, plainly(o.why)})
		if t.first == nil {
			t.first = o.why
		}
	}
}

func photoOf(o outcome) Photo {
	p := Photo{
		Path: o.photo, NewPath: o.newFile, BytesBefore: o.before, BytesAfter: o.after,
		WidthBefore: o.had.w, HeightBefore: o.had.h, Width: o.now.w, Height: o.now.h, FormatBefore: string(o.was), Format: string(o.kind),
	}
	if o.kind != picture.PNG {
		p.Quality = o.level
	} else if o.level < pngWhole {
		p.Colors = pngColours[o.level]
	}
	return p
}

func rowOf(o outcome) []string {
	size := o.now.String()
	if o.now != o.had {
		size = o.had.String() + " > " + size
	}
	return []string{o.photo, tool.Size(o.before), tool.Size(o.after), share(o.before, o.after), size, o.newFile}
}

// share is how much less a copy takes, in whole percent and never rounded up to
// all of it. Under nought is a copy that takes more, which a JPG written as a
// PNG does.
func share(before, after int64) string {
	if before <= 0 {
		return "0%"
	}
	return strconv.FormatInt((before-after)*100/before, 10) + "%"
}

func leftOf(f *find, t tallied) LeftOut {
	out := LeftOut{
		UnderLimit: tool.OrEmpty(t.fits), AlreadySmall: tool.OrEmpty(t.small), GivenTwice: tool.OrEmpty(f.twice),
		Hidden: f.hidden, Links: f.links, CloudOnly: t.cloud, Failed: []Problem{},
	}
	for _, p := range t.failed {
		out.Failed = append(out.Failed, Problem{Path: p.path, Error: p.why.String()})
	}
	return out
}

func notesOf(f *find, t tallied, data *Fitted) []tool.Noted {
	var notes []tool.Noted
	if data.SavedBytes > 0 && len(data.Photos) > 1 {
		notes = append(notes, tool.Noted{ID: noteSaved, Items: []string{tool.Size(data.SavedBytes)}})
	}
	count := func(id string, n int) {
		if n > 0 {
			notes = append(notes, tool.Noted{ID: id, Items: []string{strconv.Itoa(n)}})
		}
	}
	notes = tool.AppendNote(notes, noteFits, t.fits)
	notes = tool.AppendNote(notes, noteSmall, t.small)
	count(noteShrunk, len(t.shrunk))
	notes = tool.AppendNote(notes, noteLarger, t.larger)
	notes = tool.AppendNote(notes, noteWhite, t.white)
	notes = tool.AppendNote(notes, noteAsJPG, t.asJPG)
	notes = tool.AppendNote(notes, noteTwice, f.twice)
	notes = tool.AppendNote(notes, noteMade, f.madeBefore)
	count(noteHidden, f.hidden)
	count(noteLinks, f.links)
	count(noteCloud, t.cloud)
	if len(t.failed) > 0 {
		var words []core.Said
		var items []string
		for _, p := range t.failed {
			said := core.Says("photofit.NotDone", "%s - %s", core.A("Path", p.path), core.A("Why", p.why))
			words, items = append(words, said), append(items, said.String())
		}
		notes = append(notes, tool.Noted{ID: noteFailed, Items: items, Words: words})
	}
	if len(data.Photos) > 0 {
		notes = append(notes, tool.Noted{ID: noteDetails})
	}
	return notes
}
