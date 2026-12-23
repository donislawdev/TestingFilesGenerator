package elixir0

import (
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// A name with an address and a title are four lines of thirty five characters
// each, with a bar between them. All three bars are there whatever the lines
// hold, the way ING writes them.
const (
	lineCount = 4
	lineWidth = 35
	titleRoom = lineCount * lineWidth
	// freeRoom is how much text an ordinary order takes: its title, and the
	// three lines under the name of who is paid.
	freeRoom = titleRoom + (lineCount-1)*lineWidth
)

type lines [lineCount][]byte

// The amounts are in grosze and stay between these, so an order has five or
// six digits in it.
const (
	leastAmount = 10_000
	mostAmount  = 1_000_000
)

// The numbers drawn for an order.
const (
	drawAmount core.DrawKind = iota + 1
	drawParty
	drawKind
	drawInvoice
)

// batch is the orders of one file.
type batch struct {
	entryfile.Values
	seed   uint64
	codec  textenc.Codec
	eol    string
	day    time.Time
	sender bankdata.Party
	from   lines
	others []bankdata.Party
	// to is the same people as the lines of an order.
	to []lines
	// text and words are room for one title, kept so that a file of millions
	// does not ask for memory with each.
	text, words []byte
}

func newBatch(v entryfile.Values, seed uint64, codec textenc.Codec, day time.Time) *batch {
	b := &batch{Values: v, seed: seed, codec: codec, eol: v.EOL(), day: day, sender: bankdata.Owner(seed), others: bankdata.Parties(), to: addresses}
	b.from = address(b.sender)
	return b
}

// addresses is the lines of everybody on the other side, made once like them.
var addresses = func() []lines {
	var out []lines
	for _, p := range bankdata.Parties() {
		out = append(out, address(p))
	}
	return out
}()

func address(p bankdata.Party) lines {
	return lines{[]byte(p.Name), nil, []byte(p.Street), []byte(p.Town)}
}

// order is one line of the file.
type order struct {
	number int64
	// kind is the type of the message and purpose the type of the document.
	kind, purpose string
	amount        int64
	account       string
	to, title     lines
	oddity
}

// ordinary is order n with no title yet.
func (b *batch) ordinary(n int64) order {
	who := core.Drawn(b.seed, n, drawParty, uint64(len(b.others)))
	return order{
		number: n, kind: "110", purpose: "51", account: b.others[who].Account, to: b.to[who],
		amount: leastAmount + core.Drawn(b.seed, n, drawAmount, mostAmount-leastAmount),
	}
}

// known is order n of the head. Nothing in it is drawn, because the smallest
// file is as large as its head and has to be the same for every seed.
func (b *batch) known(n int64) order {
	o := b.ordinary(n)
	o.amount, o.account, o.to = 123_400, b.others[n].Account, b.to[n]
	return o
}

// free is order n that carries this much text: the title first, and what does
// not fit there in the lines under the name.
func (b *batch) free(n int64, text []byte) order {
	o := b.ordinary(n)
	// Always the same name, because the size of the order follows from the
	// text alone.
	o.account, o.to = b.others[0].Account, lines{b.to[0][0]}
	o.title = cut(text[:min(len(text), titleRoom)])
	if len(text) > titleRoom {
		rest := cut(text[titleRoom:])
		copy(o.to[1:], rest[:lineCount-1])
	}
	return o
}

// cut is text in lines. They are full whether a word ends there or not, which
// is what the banks show in their own examples.
func cut(text []byte) lines {
	var out lines
	for i := range out {
		n := min(lineWidth, len(text))
		out[i], text = text[:n], text[n:]
	}
	return out
}

// kinds are the orders each value of the setting makes.
var kinds = map[string][]func(b *batch, o order) order{
	Transfer:        {(*batch).transfer},
	SplitPayment:    {(*batch).splitPayment},
	Tax:             {(*batch).tax},
	SocialInsurance: {(*batch).socialInsurance},
	Mixed:           {(*batch).transfer, (*batch).splitPayment, (*batch).tax, (*batch).socialInsurance},
}

func (b *batch) transfer(o order) order {
	o.title = cut(b.words)
	return o
}

// The numbers of the payer. Both are the examples everybody uses, both have
// right check digits, and nobody has them.
const (
	taxNumber   = "1111111111"
	statistical = "12345678512347"
)

// splitPayment states the VAT, the tax number of the seller and the invoice.
func (b *batch) splitPayment(o order) order {
	vat := o.amount * 23 / 123
	b.text = strconv.AppendInt(append(b.text[:0], "/VAT/"...), vat/100, 10)
	b.text = entryfile.Padded(append(b.text, ','), vat%100, 2)
	b.text = append(b.text, "/IDC/"+taxNumber+"/INV/FV/"...)
	b.text = entryfile.Padded(b.text, core.Drawn(b.seed, o.number, drawInvoice, 1_000_000), 6)
	b.text = append(append(b.text, "/TXT/"...), b.words...)
	o.purpose, o.title = "53", cut(b.text)
	return o
}

// tax is VAT for the month before the payment, in whole zlotys as taxes are.
func (b *batch) tax(o order) order {
	month := b.monthBefore()
	b.text = append(append(b.text[:0], "/TI/N"+taxNumber+"/OKR/"...), month.Format("06")...)
	b.text = append(append(append(b.text, 'M'), month.Format("01")...), "/SFP/VAT-7"...)
	// That is a whole line, so the text begins with the next one.
	b.text = append(append(b.text, "/TXT/"...), b.words...)
	o.purpose, o.amount, o.title = "71", o.amount/100*100, cut(b.text)
	o.to[0], o.to[1] = []byte("Urz\u0105d Skarbowy"), nil
	return o
}

// socialInsurance is the contribution for the month before the payment.
func (b *batch) socialInsurance(o order) order {
	o.kind, o.to = "120", lines{[]byte("ZUS")}
	b.text = append(b.monthBefore().AppendFormat(append(b.text[:0], 'S'), "200601"), "01"...)
	o.title = lines{[]byte(taxNumber), []byte("R" + statistical), b.text}
	return o
}

func (b *batch) monthBefore() time.Time { return b.day.AddDate(0, 0, -b.day.Day()) }

// write adds an order with its line ending.
func (b *batch) write(dst []byte, o order) []byte {
	dst = append(append(dst, o.kind...), ',')
	dst = append(o.date(dst, b.day), ',')
	dst = append(append(append(o.money(dst), ','), b.sender.Account[2:10]...), `,0,"`...)
	dst = append(append(append(append(dst, b.sender.Account...), `","`...), o.account...), `","`...)
	dst = append(append(barred(append(barred(dst, b.from), `","`...), o.to), `",0,`...), o.account[2:10]...)
	dst = append(append(append(barred(append(dst, `,"`...), o.title), `","","","`...), o.purpose...), `","ZL`...)
	return append(append(entryfile.Padded(dst, o.number, 10), '"'), b.eol...)
}

func barred(dst []byte, l lines) []byte {
	for i, line := range l {
		if i > 0 {
			dst = append(dst, '|')
		}
		dst = append(dst, line...)
	}
	return dst
}

// head is the orders that are there whatever the size: the one of the pitfall,
// one of every kind that was asked for by name, and the one with the label.
func (b *batch) head(label string) string {
	var dst []byte
	n := int64(0)
	if spoil := pitfalls[b.Of(entryfile.Pitfall)]; spoil != nil {
		n++
		b.words = append(b.words[:0], "faktura za abonament"...)
		dst = b.write(dst, spoil(b.transfer(b.known(n))))
	}
	for _, kind := range b.promised() {
		n++
		b.words = append(b.words[:0], "oplata"...)
		dst = b.write(dst, kind(b, b.known(n)))
	}
	if label != "" {
		// A label is never cut: damage.LabelLimit keeps it shorter than the
		// room an ordinary order has.
		dst = b.write(dst, b.free(n+1, []byte(label)))
	}
	return string(dst)
}

// promised is the kinds the smallest file has to hold too. An ordinary order
// is in every file, because it is what the file closes with.
func (b *batch) promised() []func(*batch, order) order {
	if b.Of(Orders) == Transfer {
		return nil
	}
	all := kinds[b.Of(Orders)]
	if b.Of(Orders) == Mixed {
		return all[1:]
	}
	return all
}

// records is the orders after the head.
func (b *batch) records(label string) core.Record {
	first := int64(len(b.promised())) + 1
	if b.Of(entryfile.Pitfall) != entryfile.NoPitfall {
		first++
	}
	if label != "" {
		first++
	}
	all := kinds[b.Of(Orders)]
	l := entryfile.Limited{
		Codec: b.codec, First: first, MostText: freeRoom,
		Append: func(dst []byte, n int64, rng *rand.Rand) []byte {
			b.words = core.AppendPhrase(b.words[:0], bankdata.Words, rng, 1+rng.IntN(2))
			return b.write(dst, all[core.Drawn(b.seed, n, drawKind, uint64(len(all)))](b, b.ordinary(n)))
		},
		Close: func(dst []byte, c entryfile.Closing) []byte {
			b.words = core.AppendFiller(b.words[:0], bankdata.Words, int64(c.Text), nil)
			return b.write(dst, b.free(c.Number, b.words))
		},
		End: func(dst []byte, _, _ int64) []byte { return dst },
	}
	l.Fewest, l.Most = b.size(1, mostAmount-1), b.size(freeRoom, leastAmount)
	return l.Records()
}

// size is what an order with this much text and this amount takes in the file.
func (b *batch) size(text, amount int64) int64 {
	o := b.free(1, core.AppendFiller(nil, bankdata.Words, text, nil))
	o.amount = amount
	return int64(len(b.codec.Append(nil, b.write(nil, o))))
}
