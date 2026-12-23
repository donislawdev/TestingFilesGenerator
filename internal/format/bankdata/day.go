package bankdata

import (
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// PaymentDate is the day the orders of a file are to be paid.
const PaymentDate = "payment_date"

// firstPaymentDate is a Monday, because banks move an order off a weekend.
const firstPaymentDate = "2027-01-04"

// DateSetting is that day. It is asked for rather than taken from the clock,
// because the same recipe has to give the same file tomorrow.
func DateSetting() format.Property {
	return format.Property{
		Name: PaymentDate, Kind: format.PropertyText,
		Shape:   "a day such as `2027-01-04`",
		Default: firstPaymentDate,
		Detail:  "The day the bank is asked to pay on, from 2000-01-01 to 2099-12-31. Banks refuse a day that has passed, so set it to today or later when you import the file.",
	}
}

// Day reads that setting. The year has two digits in some of these files, so
// the century is this one.
func Day(formatID string, props map[string]string) (time.Time, error) {
	raw := props[PaymentDate]
	if raw == "" {
		raw = firstPaymentDate
	}
	day, err := time.Parse(time.DateOnly, raw)
	if err != nil || day.Year() < 2000 || day.Year() > 2099 {
		return time.Time{}, &format.PropertyValueError{
			Format: formatID, Key: PaymentDate, Value: raw,
			Reason: core.Says("bankdata.ItTakesADay", "it takes a day of the calendar from 2000-01-01 to 2099-12-31"),
			Remedy: core.Says("bankdata.WriteADay", "Write the year, the month and the day, such as 2027-01-04."),
		}
	}
	return day, nil
}
