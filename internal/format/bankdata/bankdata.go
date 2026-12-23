// Package bankdata is what the files of Polish banks are filled with: accounts,
// the people and companies that hold them, and the titles of transfers.
//
// The formats that use it write the same accounts and the same names, so a
// statement and the orders behind it can be tested together. Nobody here
// exists. The words say so where a name can, and no account leads anywhere -
// see Account.
package bankdata

import (
	"slices"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Bank is the number of a bank that does not exist, in the eight digits every
// Polish account carries after its check digits.
//
// Its last digit is the check digit the numbers of banks have, so a program
// that checks it takes it. No bank has a number that starts with 5: the
// register of the National Bank of Poland held 3148 numbers on 2026-12-23, and
// none started with 0, 3 or 5.
const Bank = "50000005"

// BIC is the code of the same bank in payments abroad.
const BIC = "EXAMPLP0"

// Account is a Polish account number of twenty six digits, the same one for the
// same n and seed. The first two are its check digits, so a program that checks
// them takes the account, and the bank in it does not exist, so no money sent
// there reaches anybody.
func Account(seed uint64, n int64) string {
	// The bank, sixteen digits of its own and what PL is where letters are
	// numbers, with two zeros in place of the check digits (ISO 13616). Built
	// in one piece, because a large file asks for many.
	number := append(make([]byte, 0, 40), Bank...)
	number = strconv.AppendInt(number, 1_0000_0000_0000_0000+core.Drawn(seed, n, account, 1_0000_0000_0000_0000), 10)
	number = append(slices.Delete(number, len(Bank), len(Bank)+1), "252100"...)
	left := int64(0)
	for _, c := range number {
		left = (left*10 + int64(c-'0')) % 97
	}
	whole := strconv.AppendInt(make([]byte, 0, 40), 100+98-left, 10)
	return string(append(whole[1:], number[:len(number)-6]...))
}

// Spoiled is an account whose check digits are wrong by one.
func Spoiled(account string) string {
	digits, _ := strconv.Atoi(account[:2])
	return strconv.Itoa(100 + (digits+1)%98)[1:] + account[2:]
}

// Party is who stands at the other end of a transfer. Its account goes with its
// name: one company has one account in every file.
type Party struct{ Name, Street, Town, Account string }

// Owner is whose account a file is about.
func Owner(seed uint64) Party {
	return Party{Name: "Przyk\u0142adowa Sp\u00f3\u0142ka", Street: "ul. Pr\u00f3bna 1", Town: "99-900 \u017b\u00f3\u0142win", Account: Account(seed, 0)}
}

// Parties is everybody there is on the other side, always in the same order.
// They are the same for every file, so they are made once and only read.
func Parties() []Party { return everybody }

var everybody = parties()

func parties() []Party {
	out := make([]Party, len(names))
	for i, name := range names {
		out[i] = Party{
			Name:    name,
			Street:  streets[i%len(streets)],
			Town:    "99-90" + strconv.Itoa(i%len(towns)) + " " + towns[i%len(towns)],
			Account: Account(0, int64(i)),
		}
	}
	return out
}

// account is the kind Account draws with, out of the way of those a format
// numbers from one.
const account core.DrawKind = 1 << 32

// names are short enough for the 35 characters a line of a transfer has. None
// holds a colon, a slash or a comma, because each means something in one of the
// formats.
var names = []string{
	"Piekarnia \u017bytnia",
	"Zak\u0142ad Stolarski D\u0105b",
	"Hurtownia \u015arubka",
	"Ksi\u0119garnia Pod \u0141ukiem",
	"Ogrodnictwo \u0179r\u00f3d\u0142o",
	"Biuro Rachunkowe Cyfra",
	"Kwiaciarnia R\u00f3\u017ca",
	"Serwis Rowerowy \u0141a\u0144cuch",
	"Anna Testowa",
	"Pawe\u0142 Pr\u00f3bny",
	"Zofia Przyk\u0142adna",
	"\u0141ukasz \u0106wiczebny",
}

var streets = []string{
	"ul. \u0141\u0105kowa 12",
	"ul. \u017babia 3",
	"ul. Wi\u015bniowa 7",
	"al. D\u0119bowa 21",
	"ul. \u0179r\u00f3dlana 5",
	"os. S\u0142oneczne 18",
	"ul. \u015awierkowa 40",
	"ul. G\u00f3rna 9",
}

// towns are here for their letters: every one has some no plain ASCII holds.
var towns = []string{
	"\u017b\u00f3\u0142win",
	"D\u0105br\u00f3wka Ma\u0142a",
	"\u0141\u0105ki G\u00f3rne",
	"\u015awi\u0119te",
	"\u0179d\u017ab\u0142owo",
	"\u0106miel\u00f3wek",
}

// Words is the vocabulary of the title of a transfer: Polish words that have no
// accents, because the title is what fills a file to the byte and a letter has
// to be one byte in every character set.
var Words = []string{
	"abonament",
	"czynsz",
	"dostawa",
	"faktura",
	"kwartal",
	"materialy",
	"miesiac",
	"nagroda",
	"naprawa",
	"oplata",
	"pakiet",
	"papier",
	"paragon",
	"prenumerata",
	"projekt",
	"rachunek",
	"rata",
	"rozliczenie",
	"serwis",
	"skladka",
	"sprzet",
	"szkolenie",
	"transport",
	"umowa",
	"usluga",
	"wynajem",
	"zakup",
	"zaliczka",
	"zamowienie",
	"zwrot",
}
