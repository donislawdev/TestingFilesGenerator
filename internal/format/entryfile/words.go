package entryfile

// words is the vocabulary of the text that fills an entry. One list for every
// format built here, and it never changes within a major version: a word moved
// is the bytes of six formats moved (D11). Plain ASCII, because the closing
// entry counts characters as bytes, and free of anything a format would have
// to escape.
var words = []string{
	"account", "amount", "balance", "branch", "budget", "carrier", "charge",
	"client", "contact", "contract", "customer", "delivery", "deposit",
	"discount", "district", "invoice", "ledger", "manager", "market", "member",
	"monthly", "order", "partner", "payment", "pending", "product", "profile",
	"project", "quarter", "receipt", "record", "refund", "region", "report",
	"revenue", "sample", "service", "shipment", "status", "storage", "summary",
	"supplier", "support", "ticket", "transfer", "vendor", "weekly",
}

// Words is that vocabulary, for a format that fills its last entry itself.
func Words() []string { return words }

// texts is what a person reads in an entry, in the letters asked for. No text
// holds a comma, a semicolon, a colon, a quote or a backslash, because each of
// those means something in at least one of the formats.
type texts struct{ people, titles, jobs, towns []string }

var spelled = map[string]texts{
	ASCII: {
		people: []string{"Alice Martin", "Brian Cooper", "Carol Evans", "Daniel Foster", "Emma Hughes", "George Palmer", "Helen Turner", "Oscar Walsh"},
		titles: []string{"Weekly planning", "Budget review", "Release check", "Customer call", "Design workshop", "Quarterly report", "Stock count", "Team lunch"},
		jobs:   []string{"Accountant", "Architect", "Designer", "Driver", "Engineer", "Nurse", "Sales manager", "Teacher"},
		towns:  []string{"Springfield", "Riverton", "Lakeside", "Hillview", "Brookfield", "Fairhaven"},
	},
	// Polish, German, French, Spanish, Danish, Turkish, Greek, Russian and
	// Japanese, and two emoji: letters of two, three and four bytes in UTF-8,
	// and of one and two units in UTF-16.
	International: {
		people: []string{
			"\u0141ucja Wi\u015bniewska", "J\u00fcrgen Gro\u00df", "Zo\u00eb Lef\u00e8vre", "S\u00f8ren \u00d8deg\u00e5rd",
			"\u0130pek \u015eahin", "\u039d\u03af\u03ba\u03b7 \u03a0\u03b1\u03c0\u03c0\u03ac", "\u042e\u043b\u0438\u044f \u041e\u0440\u043b\u043e\u0432\u0430", "\u82b1\u5b50 \u5c71\u7530",
		},
		titles: []string{
			"Za\u017c\u00f3\u0142\u0107 g\u0119\u015bl\u0105 ja\u017a\u0144", "Gr\u00f6\u00dfe und Ma\u00df", "Cr\u00e8me br\u00fbl\u00e9e", "Ma\u00f1ana por la ma\u00f1ana",
			"\u041f\u0440\u0438\u0432\u0435\u0442 \u043c\u0438\u0440", "\u65e5\u672c\u8a9e\u306e\u30c6\u30ad\u30b9\u30c8", "Emoji \U0001F600", "Launch \U0001F680 today",
		},
		jobs: []string{
			"Ksi\u0119gowa", "Gesch\u00e4ftsf\u00fchrer", "Ing\u00e9nieure", "M\u00e9dico jefe", "\u0418\u043d\u0436\u0435\u043d\u0435\u0440", "\u7ba1\u7406\u8005",
		},
		towns: []string{"\u0141\u00f3d\u017a", "K\u00f6ln", "S\u00e3o Paulo", "Malm\u00f6", "\u0391\u03b8\u03ae\u03bd\u03b1", "\u6771\u4eac"},
	},
}

// People is the names of people in the letters asked for, a given name and a
// family name with one space between them.
func People(letters string) []string { return spelled[letters].people }

// Titles is short texts, such as what a meeting is called.
func Titles(letters string) []string { return spelled[letters].titles }

// Jobs is what people do for a living.
func Jobs(letters string) []string { return spelled[letters].jobs }

// Companies is the names of companies nobody runs, in plain letters whatever
// the rest of the file is in.
func Companies() []string {
	return []string{"Blue River Travel", "Cedar Works", "Harbor Foods", "Maple Print", "Stone Bakery", "Summit Tools"}
}

// Towns is the names of towns.
func Towns(letters string) []string { return spelled[letters].towns }
