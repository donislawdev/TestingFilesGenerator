package pdf

// The form on the first page: empty fields of the kinds form_fields asks for.
// Each field carries its own appearance, so every reader draws it the same
// before anybody clicks it.

import (
	"fmt"
	"strings"
)

const (
	formAll = "all"

	// formRow is how far one row of the form stands below the one above it.
	formRow = 24
	// fieldLeft is how far right of the margin a field starts, the room for
	// the words in front of it - Signature at 11 points is about 50 wide.
	fieldLeft = 80
	// fieldWidth and fieldHeight are the size of a field a person types in or
	// picks from. 72 + 80 + 180 leaves the right margin of the narrowest
	// paper, A5 standing, as wide as the left.
	fieldWidth  = 180
	fieldHeight = 18
	// boxSize is the side of a checkbox and of a radio button.
	boxSize = 12
	// radioGap is how far the second radio button stands right of the first.
	radioGap = 60

	// fieldFont is the appearance a reader gives the text a person types: the
	// font of the page under the name the form's resources give it.
	fieldFont = "/Helv 11 Tf 0 g"
)

// fieldKinds is every kind of field, in the order all puts them on the page.
var fieldKinds = []string{"text", "checkbox", "radio", "choice", "signature"}

// fieldKinds is the kinds of field the first page has, one row each.
func (o options) fieldKinds() []string {
	switch o.formFields {
	case none:
		return nil
	case formAll:
		return fieldKinds
	}
	return []string{o.formFields}
}

// fieldWords is what stands in front of each kind of field.
var fieldWords = map[string]string{
	"text": "Name", "checkbox": "I agree", "radio": "Option", "choice": "Choice", "signature": "Signature",
}

// form is the fields of the first page as objects numbered from its first,
// and what refers to them: the fields, which the catalog lists, and the
// widgets - what a person clicks - which the page lists.
type form struct {
	objects         []object
	fields, widgets []int
}

// formOf is the form of a document with options o on the first page, laid
// out by its sheet s and numbered from first.
func formOf(o options, s sheet, first int) form {
	var f form
	at := first
	for i, kind := range o.fieldKinds() {
		objects, widgets := fieldObjects(kind, s.form-i*formRow, at)
		f.objects = append(f.objects, objects...)
		f.fields = append(f.fields, at)
		f.widgets = append(f.widgets, widgets...)
		at += len(objects)
	}
	return f
}

// formSize is how many objects the form of a document with options o takes.
// Counted from formOf itself, so the numbers handed out and the objects
// written cannot disagree.
func formSize(o options) int {
	return len(formOf(o, sheet{}, 0).objects)
}

// acroForm is the entry of the catalog that makes the fields a form: the
// fields, and the font a reader types in with.
func acroForm(fields []int) string {
	refs := make([]string, len(fields))
	for i, n := range fields {
		refs[i] = ref(n)
	}
	return fmt.Sprintf("/AcroForm<</Fields[%s]/DA(/Helv 0 Tf 0 g)/DR<</Font<</Helv %s>>>>>>",
		strings.Join(refs, " "), ref(fontNumber))
}

// fieldObjects is one field of kind on the row whose baseline is y, its
// objects numbered from at - the field first - and its widgets.
func fieldObjects(kind string, y, at int) ([]object, []int) {
	switch kind {
	case "checkbox":
		return checkbox(y, at), []int{at}
	case "radio":
		return radio(y, at), []int{at + 1, at + 2}
	}
	return boxField(kind, y, at), []int{at}
}

// widget is what every field a person clicks says of itself: an annotation
// on the first page, at rect, printed with the page, with a grey border on
// white for a reader that draws its own appearance once a person types.
func widget(rect string) string {
	return fmt.Sprintf("/Type/Annot/Subtype/Widget/Rect[%s]/F 4/P %s/MK<</BC[0.5]/BG[1]>>", rect, ref(pageNumber(0)))
}

// boxField is a field drawn as a box: one to type in, one to pick from, or
// one to sign in. Field and widget are one object.
func boxField(kind string, y, at int) []object {
	x := margin + fieldLeft
	rect := fmt.Sprintf("%d %d %d %d", x, y-5, x+fieldWidth, y-5+fieldHeight)
	var entries, look string
	switch kind {
	case "text":
		entries, look = "/FT/Tx/T(name)/DA("+fieldFont+")", "/Tx BMC\nEMC\n"
	case "choice":
		// A list that drops down, with the mark at its right end that says so.
		entries = "/FT/Ch/Ff 131072/T(choice)/Opt[(First)(Second)(Third)]/DA(" + fieldFont + ")"
		look = fmt.Sprintf("0.5 g\n%d 12 m\n%d 12 l\n%d 6 l\nf\n/Tx BMC\nEMC\n", fieldWidth-14, fieldWidth-4, fieldWidth-9)
	case "signature":
		// Empty: a place to sign, with no signature in it.
		entries = "/FT/Sig/T(signature)"
	}
	return []object{
		plain(fmt.Sprintf("<<%s%s/AP<</N %s>>>>", entries, widget(rect), ref(at+1))),
		appearance(fieldWidth, fieldHeight, square(fieldWidth, fieldHeight)+look),
	}
}

// checkbox is a box a person ticks, off until they do.
func checkbox(y, at int) []object {
	x := margin + fieldLeft
	rect := fmt.Sprintf("%d %d %d %d", x, y-3, x+boxSize, y-3+boxSize)
	return []object{
		plain(fmt.Sprintf("<</FT/Btn/T(agree)/V/Off/AS/Off%s/AP<</N<</Yes %s/Off %s>>>>>>",
			widget(rect), ref(at+1), ref(at+2))),
		appearance(boxSize, boxSize, square(boxSize, boxSize)+"0 G\n1.5 w\n2.5 6 m\n5 3 l\n9.5 9.5 l\nS\n"),
		appearance(boxSize, boxSize, square(boxSize, boxSize)),
	}
}

// radio is two buttons of which a person picks one, A or B, neither picked
// until they do. The field holds the two widgets, which share the drawing of
// a picked and of an empty button.
func radio(y, at int) []object {
	x := margin + fieldLeft
	button := func(left int, state string, n int) object {
		rect := fmt.Sprintf("%d %d %d %d", left, y-3, left+boxSize, y-3+boxSize)
		return plain(fmt.Sprintf("<<%s/Parent %s/AS/Off/AP<</N<</%s %s/Off %s>>>>>>",
			widget(rect), ref(at), state, ref(at+3), ref(at+4)))
	}
	// Radio, and no way back to none once one is picked (ISO 32000-1 table 227).
	return []object{
		plain(fmt.Sprintf("<</FT/Btn/Ff 49152/T(option)/V/Off/Kids[%s %s]>>", ref(at+1), ref(at+2))),
		button(x, "A", at),
		button(x+radioGap, "B", at),
		appearance(boxSize, boxSize, circle(6, 6, 5.5, "1 g\n", "f\n")+circle(6, 6, 5.5, "0.5 G\n", "S\n")+circle(6, 6, 2.5, "0 g\n", "f\n")),
		appearance(boxSize, boxSize, circle(6, 6, 5.5, "1 g\n", "f\n")+circle(6, 6, 5.5, "0.5 G\n", "S\n")),
	}
}

// appearance is a drawing of w by h points a reader shows for a field.
func appearance(w, h int, drawing string) object {
	return streamed(fmt.Sprintf("/Type/XObject/Subtype/Form/BBox[0 0 %d %d]", w, h), []byte(drawing))
}

// square is a white box of w by h points with a grey border inside its edge.
func square(w, h int) string {
	return fmt.Sprintf("1 g\n0 0 %d %d re\nf\n0.5 G\n0.5 0.5 %d %d re\nS\n", w, h, w-1, h-1)
}

// circle is a circle around cx, cy of radius r, after the colour set by
// colour and painted by paint - four curves, each a quarter, the usual way a
// PDF draws one.
func circle(cx, cy, r float64, colour, paint string) string {
	k := r * 0.5523
	var b strings.Builder
	b.WriteString(colour)
	fmt.Fprintf(&b, "%.2f %.2f m\n", cx+r, cy)
	fmt.Fprintf(&b, "%.2f %.2f %.2f %.2f %.2f %.2f c\n", cx+r, cy+k, cx+k, cy+r, cx, cy+r)
	fmt.Fprintf(&b, "%.2f %.2f %.2f %.2f %.2f %.2f c\n", cx-k, cy+r, cx-r, cy+k, cx-r, cy)
	fmt.Fprintf(&b, "%.2f %.2f %.2f %.2f %.2f %.2f c\n", cx-r, cy-k, cx-k, cy-r, cx, cy-r)
	fmt.Fprintf(&b, "%.2f %.2f %.2f %.2f %.2f %.2f c\n", cx+k, cy-r, cx+r, cy-k, cx+r, cy)
	b.WriteString(paint)
	return b.String()
}

// formWords is what the first page says of its form: the words in front of
// each field, and A and B beside the radio buttons.
func formWords(o options, s sheet) string {
	var b strings.Builder
	for i, kind := range o.fieldKinds() {
		y := s.form - i*formRow
		fmt.Fprintf(&b, "1 0 0 1 %d %d Tm\n(%s) Tj\n", margin, y, fieldWords[kind])
		if kind == "radio" {
			x := margin + fieldLeft + boxSize + 4
			fmt.Fprintf(&b, "1 0 0 1 %d %d Tm\n(A) Tj\n1 0 0 1 %d %d Tm\n(B) Tj\n", x, y, x+radioGap, y)
		}
	}
	return b.String()
}
