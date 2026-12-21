package pdf

// Bookmarks and links: what a reader lists in its side panel, and what a
// person can click on a page.

import (
	"fmt"
	"strings"
)

const (
	none = "none"

	bookmarksPages = "pages"

	linksInternal = "internal"
	linksExternal = "external"
	linksBoth     = "both"

	// exampleAddress is where the external link leads: a name kept for
	// examples (RFC 2606), so a click reaches nobody's real site. This tool
	// never opens it (D16) - a reader does, when a person clicks.
	exampleAddress = "https://example.com/"

	nextPageText = "Next page"

	// linkWidth is how wide the area a person can click is. Wider than the
	// words under it, because this package has no widths of the font's
	// characters (O257) - Next page at 11 points is about 50 wide and the
	// address about 102. A reader takes the words under the area as the link.
	linkWidth = 160
)

// linksWithin says every page links to the next, and linksOut that the first
// page links out of the document.
func (o options) linksWithin() bool { return o.links == linksInternal || o.links == linksBoth }
func (o options) linksOut() bool    { return o.links == linksExternal || o.links == linksBoth }

// outline is the bookmarks: their root, numbered root, and one bookmark a page
// after it, each leading to its page.
func outline(root, pages int) []object {
	objects := make([]object, 0, pages+1)
	objects = append(objects, plain(fmt.Sprintf("<</Type/Outlines/First %s/Last %s/Count %d>>",
		ref(root+1), ref(root+pages), pages)))
	for i := 0; i < pages; i++ {
		n := root + 1 + i
		var b strings.Builder
		fmt.Fprintf(&b, "<</Title%s/Parent %s", pdfString(fmt.Sprintf("Page %d", i+1)), ref(root))
		if i > 0 {
			fmt.Fprintf(&b, "/Prev %s", ref(n-1))
		}
		if i < pages-1 {
			fmt.Fprintf(&b, "/Next %s", ref(n+1))
		}
		fmt.Fprintf(&b, "/Dest[%s/Fit]>>", ref(pageNumber(i)))
		objects = append(objects, plain(b.String()))
	}
	return objects
}

// linkCount is how many links the document has: one on every page that is
// not blank to the next, and one on the first page out of the document.
func linkCount(o options) int {
	k := 0
	if o.linksWithin() {
		k += o.shownBefore(o.pages)
	}
	if o.linksOut() {
		k++
	}
	return k
}

// linkObjects is every link, numbered from n.links in the order linkCount
// counts them: the link to the next page of every page, then the one out of
// the document. Each area sits over the words the sheet puts there.
//
// Each is an object of its own because a page lists what can be clicked on
// it by reference (ISO 32000-1, the Annots entry of a page): written inside
// the list, the links were refused by pdfcpu checking strictly on 2026-12-15,
// while every reader opened them.
func linkObjects(m memo) []object {
	objects := make([]object, 0, linkCount(m.opts))
	if m.opts.linksWithin() {
		objects = nextLinks(m, objects)
	}
	if m.opts.linksOut() {
		objects = append(objects, plain(fmt.Sprintf("<</Type/Annot/Subtype/Link/Rect[%s]/Border[0 0 0]/A<</S/URI/URI(%s)>>>>",
			linkArea(sheetOf(m, 0).address), escapeString(exampleAddress))))
	}
	return objects
}

// nextLinks is objects with the link to the next page of every page that is
// not blank.
func nextLinks(m memo, objects []object) []object {
	for i := 0; i < m.opts.pages; i++ {
		if m.opts.blankPage(i) {
			continue
		}
		// The last page leads back to the first, so every page has a next.
		// A next page that is blank is led to all the same.
		to := pageNumber((i + 1) % m.opts.pages)
		objects = append(objects, plain(fmt.Sprintf("<</Type/Annot/Subtype/Link/Rect[%s]/Border[0 0 0]/Dest[%s/Fit]>>",
			linkArea(sheetOf(m, i).next), ref(to))))
	}
	return objects
}

// annotations is what a person can click on page i, as the entry of its page
// object listing them by reference, and nothing for a page with nothing to
// click: its link to the next page, on the first page the link out of the
// document, and the widgets of the form.
func annotations(o options, n numbers, i int, widgets []int) string {
	if o.blankPage(i) {
		return ""
	}
	var refs []string
	if o.linksWithin() {
		refs = append(refs, ref(n.links+o.shownBefore(i)))
	}
	if i == 0 && o.linksOut() {
		refs = append(refs, ref(n.links+linkCount(o)-1))
	}
	if i == 0 {
		for _, w := range widgets {
			refs = append(refs, ref(w))
		}
	}
	if len(refs) == 0 {
		return ""
	}
	return "/Annots[" + strings.Join(refs, " ") + "]"
}

// linkArea is the area over a line of link text standing at baseline y: from
// a little left of the margin, from below the baseline to above the letters.
func linkArea(y int) string {
	return fmt.Sprintf("%d %d %d %d", margin-2, y-4, margin-2+linkWidth, y+12)
}
