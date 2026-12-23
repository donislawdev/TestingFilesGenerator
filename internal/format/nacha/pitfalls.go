package nacha

// The pitfalls that change the size of a file, so the grid has to know them.
const (
	noPadding = "no-block-padding"
	trimmed   = "trimmed-record"
)

// mistake is what a pitfall writes otherwise.
type mistake struct {
	badCheckDigit bool
	badBatch      bool
	// hash and total are how much the end of the file adds to its sums.
	hash, total int64
}

// pitfalls are the mistakes, by the value that asks for them.
var pitfalls = map[string]mistake{
	// Files are filled up to whole blocks with records of nines, and this one
	// ends without them.
	noPadding: {},
	// A program that cuts the spaces at the end of a line leaves the last
	// record shorter than ninety four characters.
	trimmed:              {},
	"wrong-batch-number": {badBatch: true},
	"wrong-check-digit":  {badCheckDigit: true},
	"wrong-hash":         {hash: 1},
	"wrong-total":        {total: 1},
}

// checkDigit is the last digit of the bank payment n goes to.
func (m mistake) checkDigit(n int64, digit byte) byte {
	if m.badCheckDigit && n == 1 {
		return '0' + (digit-'0'+1)%10
	}
	return digit
}

// batch is the number the end of a batch states. The mistake is in the first.
func (m mistake) batch(number int64) int64 {
	if m.badBatch && number == 1 {
		return 2
	}
	return number
}

// end is the sums the end of the file states.
func (m mistake) end(t totals) totals {
	t.hash += m.hash
	if t.credit > 0 {
		t.credit += m.total
	} else {
		t.debit += m.total
	}
	return t
}
