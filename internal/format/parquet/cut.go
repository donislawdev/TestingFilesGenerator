package parquet

import "github.com/donislawdev/TestingFilesGenerator/internal/format"

// fitForACut is fit for a table a damage will cut after its first cutAt bytes
// (format.Request.CutAt), and fit alone for one nothing cuts.
//
// The end of a table describes every group and stands last, so a cut takes it
// first and less than the share of the rows. Padding between the opening PAR1
// and the first page moves the rows towards the cut, and every offset in the end
// of the file counts from its first byte, so the pages may begin anywhere.
// Where the end alone is longer than what the cut takes, nothing reaches the
// share and the cut falls in the end.
//
// How long the end is follows how many rows there are, and they follow how much
// stands in front, so the answer is asked for a few times over.
func (t *table) fitForACut(size, cutAt int64) laid {
	made := t.fit(size, 0)
	if cutAt <= 0 || cutAt >= size || !made.fits {
		return made
	}
	mark := int64(len(magic))
	for range 4 {
		content := format.ContentForACut(mark, size-made.pages-made.gap, cutAt, size)
		if content <= 0 {
			break
		}
		next := t.fit(size, max(0, format.PaddingInFront(mark, content, cutAt, size)))
		if !next.fits {
			break
		}
		made = next
	}
	// The few bytes no text reaches go in front as well, where they are not
	// between the rows and what the cut takes.
	for range 8 {
		if made.gap == 0 {
			break
		}
		next := t.fit(size, made.start-mark+made.gap)
		if !next.fits {
			break
		}
		made = next
	}
	return made
}
