package mt940

import (
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

const (
	// mostTitle is the longest title of a transfer Polish banks take: four
	// lines of thirty five characters.
	mostTitle = 140
	// mostSlack is how much the reference of the bank grows from its eleven
	// digits. A character of the title that begins a new part on a new line
	// costs six bytes, and the field has sixteen characters.
	mostSlack = 5
	reference = 11
)

// kind is what sort of transaction this is: the number the bank gives it, the
// code of SWIFT and the name.
type kind struct{ number, swift, name string }

var (
	received = kind{"051", "NTRF", "PRZELEW PRZYCHODZACY"}
	sent     = kind{"020", "NTRF", "PRZELEW WYCHODZACY"}
	interest = kind{"814", "NINT", "ODSETKI"}
	fee      = kind{"808", "NCHG", "OPLATA BANKOWA"}
)

// transaction is one entry of a statement.
type transaction struct {
	number int64
	day    time.Time
	amount int64
	kind   kind
	title  []byte
	// party is nobody where the bank itself is the other side.
	party *bankdata.Party
	// longer is how many digits the reference of the bank has over its usual.
	longer int
	oddity
}

// oddity is what a pitfall writes otherwise in one transaction.
type oddity struct {
	// reversed is a payment that came back, and lastYear one that counts from
	// the last day of the year before.
	reversed, lastYear bool
	// dot is an amount with a dot in place of the comma.
	dot bool
	// extra is more lines at the end of field 86.
	extra string
}

// alone is transaction n with the bank itself on the other side.
func (b *book) alone(n int64, title []byte) transaction {
	t := transaction{number: n, day: day(b.statement(n)), title: title, amount: b.balance(n) - b.balance(n-1)}
	t.kind = interest
	if t.amount < 0 {
		t.kind = fee
	}
	return t
}

// usual is transaction n. Seven in eight have somebody on the other side.
func (b *book) usual(n int64, title []byte) transaction {
	t := b.alone(n, title)
	if core.Drawn(b.seed, n, drawAlone, 8) == 0 {
		return t
	}
	return t.with(&b.parties[core.Drawn(b.seed, n, drawParty, uint64(len(b.parties)))])
}

// with is the transaction with somebody on the other side.
func (t transaction) with(p *bankdata.Party) transaction {
	t.party, t.kind = p, received
	if t.amount < 0 {
		t.kind = sent
	}
	return t
}

// write adds the two fields of a transaction.
func (b *book) write(dst []byte, t transaction) []byte {
	value, comma := t.day, byte(',')
	if t.lastYear {
		value = time.Date(t.day.Year()-1, time.December, 31, 0, 0, 0, 0, time.UTC)
	}
	if t.dot {
		comma = '.'
	}
	dst = value.AppendFormat(append(dst, ":61:"...), date)
	dst = t.day.AppendFormat(dst, "0102")
	if t.reversed {
		// A returned payment carries the letter of what it takes back.
		dst = append(dst, 'R', sign(-t.amount))
	} else {
		dst = append(dst, sign(t.amount))
	}
	dst = append(b.money.append(dst, max(t.amount, -t.amount), comma), t.kind.swift...)
	if t.party == nil {
		dst = append(dst, "NONREF"...)
	} else {
		dst = invoice(dst, b.seed, t.number)
	}
	dst = append(entryfile.Padded(append(dst, "//"...), t.number, reference+t.longer), b.eol...)
	if b.Of(Details) == Text {
		dst = append(append(append(append(dst, t.kind.number...), '-'), t.kind.name...), b.eol...)
	}
	dst = b.details(append(dst, ":86:"...), t)
	if t.extra != "" {
		dst = append(dst, strings.ReplaceAll(t.extra, "\n", b.eol)...)
	}
	return append(dst, b.eol...)
}

// invoice is the reference the other side put on a transaction.
func invoice(dst []byte, seed uint64, number int64) []byte {
	return entryfile.Padded(append(dst, "FV"...), core.Drawn(seed, number, drawInvoice, 1_000_000), 6)
}

// widest is an amount with as many digits as any between two balances has.
const widest = mostBalance - leastBalance - 1

// span is the shortest and the longest size every closing transaction can
// have, whichever way its money goes and however many digits it has.
func (b *book) span() (fewest, most int64) {
	most = 1 << 62
	var written, coded []byte
	size := func(t transaction, title int) int64 {
		b.title = core.AppendFiller(b.title[:0], bankdata.Words, int64(title), nil)
		t.title = b.title
		written = b.write(written[:0], t)
		coded = b.codec.Append(coded[:0], written)
		return int64(len(coded))
	}
	for _, amount := range []int64{1, widest, -1, -widest} {
		t := transaction{number: b.first(), day: firstDay, amount: amount, kind: interest}
		if amount < 0 {
			t.kind = fee
		}
		fewest = max(fewest, size(t, 1))
		most = min(most, size(t, mostTitle))
	}
	return fewest, most
}
