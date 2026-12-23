package mt940

import (
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// money is a currency and how many digits its smaller part has.
type money struct {
	code   string
	digits int
}

var currencies = map[string]money{
	"pln": {"PLN", 2}, "eur": {"EUR", 2}, "usd": {"USD", 2}, "jpy": {"JPY", 0}, "kwd": {"KWD", 3},
}

// append is an amount in the smallest unit as SWIFT writes it: with a comma
// that is there even where nothing follows it.
func (m money) append(dst []byte, amount int64, comma byte) []byte {
	dst = entryfile.Padded(dst, amount, m.digits+1)
	at := len(dst) - m.digits
	dst = append(dst, 0)
	copy(dst[at+1:], dst[at:])
	dst[at] = comma
	return dst
}

// The numbers drawn for a transaction.
const (
	drawBalance core.DrawKind = iota + 1
	drawParty
	drawAlone
	drawInvoice
)

// The balance after every transaction is between these, so it takes the same
// number of digits in every statement. The lower one leaves room for what a
// pitfall adds, or the smallest file would be a byte shorter for some seeds.
const (
	leastBalance = 1_100_000
	mostBalance  = 2_000_000
)

// tenYears is how many daily statements an account has before the file goes on
// with the next account. A date has two digits for its year here, and one long
// file would otherwise reach the next century.
const tenYears = 3652

var firstDay = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

// book is the account of one file: every balance, statement and transaction
// follows from its number.
type book struct {
	entryfile.Values
	seed  uint64
	codec textenc.Codec
	eol   string
	// opens and closes are what the envelope puts around a statement.
	opens, closes string
	money         money
	each          int64
	parties       []bankdata.Party
	trouble       trouble
	// title and detail are room for the text of one transaction, kept so that
	// a file of millions does not ask for memory with each.
	title, detail []byte
	// account is the number of the account the statements are of, and tenth
	// which ten years of them it is for.
	account string
	tenth   int64
}

func newBook(v entryfile.Values, seed uint64, codec textenc.Codec) *book {
	eol, around := v.EOL(), envelopes[v.Of(Envelope)]
	return &book{
		Values: v, seed: seed, codec: codec, eol: eol,
		opens: strings.ReplaceAll(around.open, "\n", eol), closes: strings.ReplaceAll(around.close, "\n", eol),
		money: currencies[v.Of(Currency)], each: int64(v.Number(StatementEntries)),
		parties: bankdata.Parties(), trouble: pitfalls[v.Of(entryfile.Pitfall)],
	}
}

// balance is what the account holds after transaction n. Two in a row are never
// the same, because one is even and the other odd.
func (b *book) balance(n int64) int64 {
	return leastBalance + 2*core.Drawn(b.seed, n, drawBalance, (mostBalance-leastBalance)/2) + n&1
}

// first is the number of the first transaction after those of the pitfall.
func (b *book) first() int64 { return b.trouble.taken() + 1 }

// statement is which statement of the file transaction n is in, from zero.
func (b *book) statement(n int64) int64 { return b.trouble.statements() + (n-b.first())/b.each }

// day is when a statement was made.
func day(statement int64) time.Time { return firstDay.AddDate(0, 0, int(statement%tenYears)) }

const date = "060102"

var envelopes = map[string]struct{ open, close string }{
	NoEnvelope:   {"", "-\n"},
	Swift:        {"{1:F01" + bankdata.BIC + "AXXX0000000000}{2:I940" + bankdata.BIC + "XXXXN}{4:\n", "-}\n"},
	ControlChars: {"\x01\n", "-\n\x03\n"},
}

// open is the lines before the transactions of a statement. part is which of
// its pages this is, from one, and kind is F for a balance that opens or closes
// a statement and M for one between two pages.
func (b *book) open(dst []byte, statement, part, balance int64, kind string) []byte {
	at := day(statement)
	if tenth := statement / tenYears; tenth != b.tenth || b.account == "" {
		b.tenth, b.account = tenth, bankdata.Account(b.seed, tenth)
	}
	dst = at.AppendFormat(append(append(dst, b.opens...), ":20:ST"...), date)
	dst = append(entryfile.Padded(append(dst, '/'), part, 5), b.eol...)
	dst = append(append(append(dst, ":25:PL"...), b.account...), b.eol...)
	dst = strconv.AppendInt(append(dst, ":28C:"...), int64(at.YearDay()), 10)
	dst = append(strconv.AppendInt(append(dst, '/'), part, 10), b.eol...)
	return b.held(append(append(dst, ":60"...), kind...), at, balance)
}

// closed is the lines after them.
func (b *book) closed(dst []byte, statement, balance int64, kind string) []byte {
	at := day(statement)
	dst = b.held(append(append(dst, ":62"...), kind...), at, balance)
	if kind == "F" {
		dst = b.held(append(dst, ":64"...), at, balance)
	}
	return append(dst, b.closes...)
}

// held is the end of a line with a balance: its sign, day, currency and amount.
func (b *book) held(dst []byte, at time.Time, balance int64) []byte {
	dst = append(dst, ':', sign(balance))
	dst = append(at.AppendFormat(dst, date), b.money.code...)
	return append(b.money.append(dst, max(balance, -balance), ','), b.eol...)
}

func sign(amount int64) byte {
	if amount < 0 {
		return 'D'
	}
	return 'C'
}

// head is everything before the first transaction that comes after the label.
func (b *book) head(label string) string {
	dst := b.spoiled(nil)
	first := b.first()
	dst = b.open(dst, b.statement(first), 1, b.balance(first-1), "F")
	if label != "" {
		// A label is never cut: damage.LabelLimit keeps it shorter than the
		// numbered parts of field 86 take together.
		dst = b.write(dst, b.usual(first, []byte(label)))
	}
	return string(dst)
}

// records is the transactions after the head, with the statements they are in.
func (b *book) records(label string) core.Record {
	first := b.first()
	if label != "" {
		first++
	}
	l := entryfile.Limited{
		Codec: b.codec, First: first, MostText: mostTitle, Slack: mostSlack,
		Append: b.next,
		Close: func(dst []byte, c entryfile.Closing) []byte {
			b.title = core.AppendFiller(b.title[:0], bankdata.Words, int64(c.Text), nil)
			t := b.alone(c.Number, b.title)
			t.day, t.longer = day(b.lastOpen(c.From)), c.Longer
			return b.write(dst, t)
		},
		End: func(dst []byte, from, last int64) []byte {
			return b.closed(dst, b.lastOpen(from), b.balance(last), "F")
		},
	}
	l.Fewest, l.Most = b.span()
	return l.Records()
}

// lastOpen is the statement the transactions from this one on close the file
// in. They stay in the one that is open, because the lines of a new one could
// take more than the file has left.
func (b *book) lastOpen(from int64) int64 { return b.statement(max(from-1, b.first())) }

// next adds transaction n, in a statement of its own where the one before is
// full.
func (b *book) next(dst []byte, n int64, rng *rand.Rand) []byte {
	if behind := n - b.first(); behind > 0 && behind%b.each == 0 {
		dst = b.closed(dst, b.statement(n-1), b.balance(n-1), "F")
		dst = b.open(dst, b.statement(n), 1, b.balance(n-1), "F")
	}
	b.title = core.AppendPhrase(b.title[:0], bankdata.Words, rng, 2+rng.IntN(5))
	return b.write(dst, b.usual(n, b.title))
}
