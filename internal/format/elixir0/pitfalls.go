package elixir0

import (
	"strconv"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// oddity is what a pitfall writes otherwise in its order.
type oddity struct {
	noSuchDay bool
	comma     bool
}

// date is the day of payment. The pitfall has the thirtieth of February.
func (o oddity) date(dst []byte, day time.Time) []byte {
	if o.noSuchDay {
		return append(day.AppendFormat(dst, "2006"), "0230"...)
	}
	return day.AppendFormat(dst, "20060102")
}

// money is the amount in grosze. The pitfall has zlotys and a comma, which is
// also what separates the fields.
func (o order) money(dst []byte) []byte {
	if o.comma {
		dst = append(strconv.AppendInt(dst, o.amount/100, 10), ',')
		return entryfile.Padded(dst, o.amount%100, 2)
	}
	return strconv.AppendInt(dst, o.amount, 10)
}

// The pitfalls, by the value that asks for them, each as what it does to an
// ordinary order.
var pitfalls = map[string]func(order) order{
	"comma-in-amount": func(o order) order { o.comma = true; return o },
	"impossible-date": func(o order) order { o.noSuchDay = true; return o },
	"long-title": func(o order) order {
		o.title = lines{core.AppendFiller(nil, bankdata.Words, titleRoom+lineWidth, nil)}
		return o
	},
	"quote-in-name": func(o order) order {
		o.to[0] = []byte(`Hurtownia "Srubka"`)
		return o
	},
	"wrong-check-digits": func(o order) order { o.account = bankdata.Spoiled(o.account); return o },
	"zero-amount":        func(o order) order { o.amount = 0; return o },
}
