package mt940

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
)

// page is a statement written for a pitfall, or one page of it.
type page struct {
	entries []payment
	// goesOn is a page the next one belongs to.
	goesOn bool
	// off is what the closing balance is wrong by.
	off int64
}

// payment is a transaction of such a statement, in the smallest unit of the
// currency.
type payment struct {
	amount int64
	oddity
}

// trouble is the statements a pitfall puts at the start of the file.
type trouble struct {
	pages []page
	// lost is how many statements after them are missing from the file.
	lost int64
	// long asks for a title as long as the field takes.
	long bool
}

// one is a statement of one payment, which is all most pitfalls need.
func one(o oddity) []page { return []page{{entries: []payment{{12345, o}}}} }

// The pitfalls, by the value that asks for them. Each one was read by four
// readers nobody here wrote on 2026-12-23, and each makes at least one of them
// lose something or refuse the file, but for missing-statement: no reader looks
// whether a statement goes on from the one before, so that is left to whoever
// books them (docs/TEXT-FORMATS-2026-12-23.md section 10).
var pitfalls = map[string]trouble{
	"colon-line":        {pages: one(oddity{extra: "\n:nr 12/2026"})},
	"dot-in-amount":     {pages: one(oddity{dot: true})},
	"long-description":  {pages: one(oddity{}), long: true},
	"missing-statement": {pages: one(oddity{}), lost: 1},
	"no-transactions":   {pages: []page{{}}},
	"overdrawn": {pages: []page{
		{entries: []payment{{amount: -2 * mostBalance}}}, {entries: []payment{{amount: 2 * mostBalance}}},
	}},
	"reversal": {pages: []page{{entries: []payment{{amount: -12345}, {12345, oddity{reversed: true}}}}}},
	"split-statement": {pages: []page{
		{entries: []payment{{amount: 12345}}, goesOn: true}, {entries: []payment{{amount: -6789}}},
	}},
	"wrong-closing-balance": {pages: []page{{entries: []payment{{amount: 12345}}, off: 100}}},
	"year-change":           {pages: one(oddity{lastYear: true})},
}

// taken is how many transactions the statements hold, the lost ones included.
func (t trouble) taken() int64 {
	n := t.lost
	for _, p := range t.pages {
		n += int64(len(p.entries))
	}
	return n
}

// statements is how many days they take.
func (t trouble) statements() int64 {
	n := t.lost
	for _, p := range t.pages {
		if !p.goesOn {
			n++
		}
	}
	return n
}

// turnover is what they add to the balance.
func (t trouble) turnover() int64 {
	var sum int64
	for _, p := range t.pages {
		for _, e := range p.entries {
			sum += e.amount
		}
	}
	return sum
}

// spoiled adds them. Their balances run up to the one the first ordinary
// statement opens with, so the pitfall is the only thing wrong in the file.
func (b *book) spoiled(dst []byte) []byte {
	title := []byte("faktura za abonament")
	if b.trouble.long {
		title = core.AppendFiller(nil, bankdata.Words, int64(longest(b.Of(Details))), nil)
	}
	balance := b.balance(b.trouble.taken()-b.trouble.lost) - b.trouble.turnover()
	n, statement, part, opens := int64(0), int64(0), int64(1), "F"
	for _, p := range b.trouble.pages {
		dst = b.open(dst, statement, part, balance, opens)
		for _, e := range p.entries {
			n++
			t := transaction{number: n, day: day(statement), amount: e.amount, title: title, oddity: e.oddity}
			dst = b.write(dst, t.with(&b.parties[n]))
			balance += e.amount
		}
		if p.goesOn {
			dst, opens, part = b.closed(dst, statement, balance+p.off, "M"), "M", part+1
			continue
		}
		dst, opens, part = b.closed(dst, statement, balance+p.off, "F"), "F", 1
		statement++
	}
	return dst
}
