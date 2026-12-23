// The reference tools for the files of banks.
//
// Payment orders have no reader of their own that anybody publishes. What they
// are made of has: quoted fields between commas, which is what the csv module
// reads, and numbers with check digits, which is what python-stdnum knows.
package oracle

// pythonStatementsScript reads a statement file and asks for what an importer
// needs: every transaction, in its order, and a last statement whose balances
// its transactions lead to. The reader keeps the balances of the last
// statement only, so the others are the business of strictchecks/bank.py.
const pythonStatementsScript = `
import sys

def refuse(why):
    print("FAIL", str(why).replace("\n", " ")[:300]); sys.exit(1)

try:
    import mt940
except ImportError:
    print("SKIP no mt940"); sys.exit(0)

try:
    # The names are in one of five character sets and only their place matters
    # here, so every byte is taken for a letter.
    read = mt940.parse(open(sys.argv[1], "rb").read().decode("latin-1"))
except Exception as exc:
    refuse(exc)
rows = [t.data for t in read]
if not rows:
    refuse("no transaction came back")
numbers = [int(r["bank_reference"]) for r in rows]
if numbers != list(range(1, len(rows) + 1)):
    refuse(f"the transactions came back as {numbers[:20]}")
last = [r["amount"].amount for r in rows if r["transaction_reference"] == rows[-1]["transaction_reference"]]
opening, closing = read.data["final_opening_balance"].amount.amount, read.data["final_closing_balance"].amount.amount
if opening + sum(last) != closing:
    refuse(f"the last statement opens with {opening}, its transactions add {sum(last)} and it closes with {closing}")
print("OK", len(rows), "transactions")
`

const pythonOrdersScript = `
import csv, datetime, sys

def refuse(why):
    print("FAIL", str(why).replace("\n", " ")[:300]); sys.exit(1)

try:
    from stdnum import iban
    from stdnum.pl import nip, regon
except ImportError:
    print("SKIP no stdnum"); sys.exit(0)

def judge(n, row):
    if len(row) != 16:
        refuse(f"order {n} has {len(row)} fields")
    if not iban.is_valid("PL" + row[5]) or not iban.is_valid("PL" + row[6]):
        refuse(f"order {n} has an account with wrong check digits")
    datetime.datetime.strptime(row[1], "%Y%m%d")
    if int(row[2]) <= 0:
        refuse(f"order {n} pays {row[2]}")
    for field in (row[7], row[8], row[11]):
        if len(field.split("|")) > 4 or max(map(len, field.split("|"))) > 35:
            refuse(f"order {n} has a field of {field!r}")
    if row[0] == "120":
        payer, statistical = row[11].split("|")[:2]
        if not nip.is_valid(payer) or not regon.is_valid(statistical[1:]):
            refuse(f"order {n} pays ZUS for {payer}, {statistical}")

try:
    # The names are in one of five character sets and only their length
    # matters here. In UTF-8 a letter of two bytes would be counted twice.
    data = open(sys.argv[1], "rb").read()
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        text = data.decode("latin-1")
    rows = list(csv.reader(text.splitlines(), strict=True))
    for n, row in enumerate(rows, 1):
        judge(n, row)
except Exception as exc:
    refuse(exc)
if not rows:
    refuse("no order came back")
print("OK", len(rows), "orders")
`
