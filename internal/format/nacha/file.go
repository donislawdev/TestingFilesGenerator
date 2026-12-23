package nacha

import (
	"strconv"
	"strings"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// company is the number of the company that pays. It is a one and a tax number,
// and no tax number starts with 00, so nobody has it (the list of the IRS, read
// on 2026-12-23).
const company = "1000000001"

// The amounts are in cents. The most payments a file holds is just under ten
// million, so with every one of them under a thousand dollars the total fits in
// the twelve digits it has.
const (
	leastAmount = 1_000
	mostAmount  = 100_000
)

// The numbers drawn for a payment.
const (
	drawAmount core.DrawKind = iota + 1
	drawBank
	drawName
	drawAccount
	drawSavings
	drawDebit
	drawTitle
	drawInvoice
)

// kind is what a batch says about the payments in it.
type kind struct {
	// code is the name of the kind and about what the batch is for, by the
	// direction of the money.
	code  string
	about map[string]string
	names []string
	// mark is the two characters after a name. Payments agreed on the internet
	// say there whether they happen once.
	mark string
}

var kinds = map[string]kind{
	PPD: {code: "PPD", names: people, mark: "  ", about: map[string]string{Credits: "PAYROLL", Debits: "INSURANCE", Mixed: "PAYMENTS"}},
	CCD: {code: "CCD", names: companies, mark: "  ", about: map[string]string{Credits: "INVOICES", Debits: "COLLECTION", Mixed: "PAYMENTS"}},
	WEB: {code: "WEB", names: people, mark: "S ", about: map[string]string{Credits: "TRANSFER", Debits: "PURCHASE", Mixed: "PAYMENTS"}},
}

// classes are the numbers a batch says its direction with.
var classes = map[string]string{Mixed: "200", Credits: "220", Debits: "225"}

// totals is what the end of a batch and the end of the file add up.
type totals struct{ records, hash, debit, credit int64 }

func (t *totals) add(o totals) {
	t.records += o.records
	t.hash += o.hash
	t.debit += o.debit
	t.credit += o.credit
}

// file is what is known while one is written.
type file struct {
	grid
	seed           uint64
	eol            string
	day            time.Time
	label          string
	kind           kind
	class          string
	direction      string
	addenda        bool
	spoil          mistake
	banks          []string
	batched, whole totals
}

func newFile(v entryfile.Values, seed uint64, day time.Time, label string, g grid) *file {
	return &file{
		grid: g, seed: seed, eol: eol(v), day: day, label: label,
		kind: kinds[v.Of(Code)], class: classes[v.Of(Direction)], direction: v.Of(Direction), addenda: v.On(Addenda),
		spoil: pitfalls[v.Of(entryfile.Pitfall)], banks: banks(),
	}
}

// banks are the numbers of nine digits payments go to. The first one is the bank
// of the company.
//
// They start with 80, which is what traveler's checks had. The numbers may not
// be used for payments like these, so no bank has one (the routing number policy
// of the American Bankers Association, read on 2026-12-23).
func banks() []string {
	out := make([]string, 8)
	for i := range out {
		eight := strconv.Itoa(80_000_010 + i)
		sum := 0
		for j, weight := range []int{3, 7, 1, 3, 7, 1, 3, 7} {
			sum += int(eight[j]-'0') * weight
		}
		out[i] = eight + strconv.Itoa((10-sum%10)%10)
	}
	return out
}

// text is a field of letters: what it holds and spaces up to its width.
func text(dst []byte, s string, width int) []byte {
	return append(append(dst, s...), spaces[:width-len(s)]...)
}

var (
	spaces = strings.Repeat(" ", width)
	nines  = strings.Repeat("9", width)
)

// open is the record a file starts with.
func (f *file) open(dst []byte) []byte {
	dst = append(append(append(dst, "101 "...), f.banks[0]...), company...)
	// It is made on the day before the money moves.
	dst = append(f.day.AddDate(0, 0, -1).AppendFormat(dst, "060102"), "0900A094101"...)
	dst = text(text(dst, "SAMPLE BANK", 23), "SAMPLE COMPANY", 23)
	return append(append(dst, spaces[:8]...), f.eol...)
}

// payment is payment n with its title, and with the ends of the batches that are
// between it and the one before.
func (f *file) payment(dst []byte, n int64) []byte {
	if (n-1)%f.batch == 0 {
		if n > 1 {
			dst = f.closeBatch(dst, f.batches(n-1))
		}
		dst = f.openBatch(dst, f.batches(n))
	}
	bank := f.banks[1+core.Drawn(f.seed, n, drawBank, uint64(len(f.banks)-1))]
	amount := leastAmount + core.Drawn(f.seed, n, drawAmount, mostAmount-leastAmount)
	title, titled := f.title(n)
	dst = append(append(dst, '6'), f.code(n, amount)...)
	dst = append(append(dst, bank[:8]...), f.spoil.checkDigit(n, bank[8]))
	dst = text(entryfile.Padded(dst, core.Drawn(f.seed, n, drawAccount, 1_000_000_000), 9), "", 17-9)
	dst = entryfile.Padded(dst, amount, 10)
	dst = text(entryfile.Padded(append(dst, "ID"...), n, 13), f.kind.names[core.Drawn(f.seed, n, drawName, uint64(len(f.kind.names)))], 22)
	dst = append(append(append(dst, f.kind.mark...), '0'+titled), f.banks[0][:8]...)
	dst = append(entryfile.Padded(dst, n, 7), f.eol...)
	f.batched.add(totals{records: 1 + int64(titled), hash: hashed(bank)})
	if titled == 0 {
		return dst
	}
	dst = append(text(append(dst, "705"...), title, titleWidth), "0001"...)
	return append(entryfile.Padded(dst, n, 7), f.eol...)
}

func hashed(bank string) int64 {
	n, _ := strconv.ParseInt(bank[:8], 10, 64)
	return n
}

// code is the two digits that say which way payment n goes and to what account,
// and the amount is added to the totals of that way.
func (f *file) code(n, amount int64) string {
	debit := f.direction == Debits || f.direction == Mixed && core.Drawn(f.seed, n, drawDebit, 2) == 1
	savings := core.Drawn(f.seed, n, drawSavings, 4) == 0
	if debit {
		f.batched.debit += amount
	} else {
		f.batched.credit += amount
	}
	switch {
	case debit && savings:
		return "37"
	case debit:
		return "27"
	case savings:
		return "32"
	}
	return "22"
}

// title is what payment n is for, and whether it has a record for that. The
// first ones carry the label, in as many pieces as it takes.
func (f *file) title(n int64) (string, byte) {
	if from := int(n-1) * titleWidth; from < len(f.label) {
		return f.label[from:min(from+titleWidth, len(f.label))], 1
	}
	if !f.addenda {
		return "", 0
	}
	number := strconv.FormatInt(1_000_000+core.Drawn(f.seed, n, drawInvoice, 1_000_000), 10)[1:]
	return "INVOICE " + number + " " + goods[core.Drawn(f.seed, n, drawTitle, uint64(len(goods)))], 1
}

func (f *file) openBatch(dst []byte, number int64) []byte {
	dst = text(append(append(dst, '5'), f.class...), "SAMPLE COMPANY", 16)
	dst = append(append(append(dst, spaces[:20]...), company...), f.kind.code...)
	dst = text(dst, f.kind.about[f.direction], 10)
	dst = f.day.AppendFormat(f.day.AppendFormat(dst, "060102"), "060102")
	dst = append(append(append(dst, spaces[:3]...), '1'), f.banks[0][:8]...)
	return append(entryfile.Padded(dst, number, 7), f.eol...)
}

func (f *file) closeBatch(dst []byte, number int64) []byte {
	t := f.batched
	dst = entryfile.Padded(append(append(dst, '8'), f.class...), t.records, 6)
	dst = append(append(append(f.sums(dst, t), company...), spaces[:25]...), f.banks[0][:8]...)
	f.whole.add(t)
	f.batched = totals{}
	return append(entryfile.Padded(dst, f.spoil.batch(number), 7), f.eol...)
}

// sums is the hash of the banks and the two totals, the same in both ends. The
// hash keeps its last ten digits.
func (f *file) sums(dst []byte, t totals) []byte {
	dst = entryfile.Padded(dst, t.hash%10_000_000_000, 10)
	return entryfile.Padded(entryfile.Padded(dst, t.debit, 12), t.credit, 12)
}

// close is the end of a file of this size after its last payment.
func (f *file) close(dst []byte, size, payments int64) []byte {
	dst = f.closeBatch(dst, f.batches(payments))
	t := f.spoil.end(f.whole)
	dst = entryfile.Padded(append(dst, '9'), f.batches(payments), 6)
	dst = entryfile.Padded(entryfile.Padded(dst, blocks(f.records(payments)), 6), t.records, 8)
	dst = append(append(f.sums(dst, t), spaces[:blanks-f.missing]...), f.eol...)
	for range f.filled(payments) - f.records(payments) {
		dst = append(append(dst, nines...), f.eol...)
	}
	return empty(dst, size-f.size(payments), f.eol)
}

// empty is empty lines of n bytes together. An odd byte is a line feed alone.
func empty(dst []byte, n int64, eol string) []byte {
	for eol == "\r\n" && n > 1 {
		dst, n = append(dst, eol...), n-2
	}
	for range n {
		dst = append(dst, '\n')
	}
	return dst
}

var people = []string{
	"JANE SAMPLE", "JOHN TESTER", "MARY EXAMPLE", "ROBERT TRIAL", "LINDA PLACEHOLDER", "JAMES MOCKUP", "PATRICIA DUMMY", "MICHAEL FIXTURE",
}

var companies = []string{
	"SAMPLE BAKERY LLC", "EXAMPLE HARDWARE INC", "TEST PRINTING CO", "MOCK LOGISTICS LLC", "TRIAL GARDENS INC", "FIXTURE SUPPLIES CO",
}

var goods = []string{
	"OFFICE SUPPLIES", "MONTHLY RENT", "CLEANING", "CONSULTING", "EQUIPMENT REPAIR", "SHIPPING", "SUBSCRIPTION", "TRAINING",
}
