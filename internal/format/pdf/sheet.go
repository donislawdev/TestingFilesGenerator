package pdf

// Where things go on a page, worked out from its paper.

const (
	// margin is the space left of everything on a page and above its heading.
	margin = 72
	// lineHeight is the distance from one line of 11 point text to the next.
	lineHeight = 16
	// bottom is as low as a line of body text stands. The footer, where the
	// label is, is below it.
	bottom = 108
	// bodyLines is the most lines of body text a page has, however tall its
	// paper.
	bodyLines = 24
)

// sheet is where things go on one page, top down: the heading, the links
// under it, and the body text in what is left down to bottom. Each is the
// baseline of a line, and 0 for a line the page does not have.
//
// Worked out from the page's own paper, because a page lying wide is shorter
// and a mixed document has pages of five heights. A page with less room has
// fewer lines of body text, down to none, and never a line under another.
type sheet struct {
	heading, next, address, body int
}

func sheetOf(m memo, i int) sheet {
	top := m.opts.geometry(i).height - margin
	s := sheet{heading: top}
	y := top - 36
	if m.opts.linksWithin() {
		s.next, y = y, y-lineHeight
	}
	if m.opts.linksOut() && i == 0 {
		s.address, y = y, y-lineHeight
	}
	s.body = y
	return s
}
