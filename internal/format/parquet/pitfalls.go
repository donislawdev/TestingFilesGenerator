package parquet

import "encoding/binary"

// bareBytes is the pitfall of text that does not say it is text.
const bareBytes = "text-as-bytes"

// twins are the names of the second column of numbers, by the pitfall that adds
// one.
var twins = map[string]string{"duplicate-column": "id", "letter-case": "ID"}

// mistake is what a pitfall writes otherwise.
type mistake struct {
	// rows is how many more rows the end of the file states than there are.
	rows int64
	// noRange is a first group that says it holds only the number nought.
	noRange bool
	farDay  bool
	notText bool
}

var pitfalls = map[string]mistake{
	bareBytes:          {},
	"duplicate-column": {},
	"letter-case":      {},
	"far-date":         {farDay: true},
	"invalid-utf8":     {notText: true},
	"wrong-row-count":  {rows: 1},
	"wrong-statistics": {noRange: true},
}

// numbers is the least and the most number a group says it holds.
func (m mistake) numbers(group, least, most int64) (int64, int64) {
	if m.noRange && group == 0 {
		return 0, 0
	}
	return least, most
}

// value is the last value of dst, which is of row n of the file counted from
// nought. The first person joined on the last day there is.
func (m mistake) value(c *column, n int64, dst []byte) []byte {
	if m.farDay && n == 0 && c.name == "joined" {
		binary.LittleEndian.PutUint32(dst[len(dst)-4:], farDay)
	}
	return dst
}

// note is the text of row n. The first one starts with two bytes that are no
// letter in UTF-8.
func (m mistake) note(n int64, text []byte) {
	if m.notText && n == 1 {
		text[0], text[1] = 0xc3, '('
	}
}
