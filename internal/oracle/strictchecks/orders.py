"""Structural checks of payment orders in Elixir-0.

No program that imports these files says what is wrong with one, so the check
is the description the banks publish, field by field
(docs/TEXT-FORMATS-2026-12-23.md section 5): sixteen fields, right check
digits, titles a tax office and ZUS can read. A file with a pitfall holds that
one, in its first order, and no other surprise.
"""

import datetime
import re

from strictchecks.bank import BANK, account_ok
from strictchecks.entries import lines_of
from strictchecks.verdict import fail, ok

ORDER = re.compile(r'(?P<kind>\d{3}),(?P<date>\d{8}),(?P<amount>\d+(?:,\d\d)?),(?P<bank>\d{8}),0,"(?P<own>\d{26})","(?P<account>\d{26})",'
                   r'"(?P<sender>[^"]*)","(?P<name>.*?)",0,(?P<other>\d{8}),"(?P<title>[^"]*)","","","(?P<purpose>\d\d)","ZL(?P<number>\d{10})"')
ONE = {"transfer": ("110", "51"), "split-payment": ("110", "53"), "tax": ("110", "71"), "social-insurance": ("120", "51")}
NAMES = {pair: name for name, pair in ONE.items()}


def weighted(digits, weights):
    """The check digit of a tax number or of a statistical one."""
    return sum(int(d) * w for d, w in zip(digits, weights)) % 11 % 10


def numbers_ok():
    """The tax number and the statistical one every file uses."""
    if weighted("111111111", (6, 5, 7, 2, 3, 4, 5, 6, 7)) != 1:
        fail("1111111111 is not a tax number")
    if weighted("1234567851234", (2, 4, 8, 5, 0, 9, 7, 3, 6, 1, 2, 4, 8)) != 7:
        fail("12345678512347 is not a statistical number")


def four_lines(text, what, odd):
    """A field of four lines of thirty five characters."""
    lines = text.split("|")
    if any(len(line) > 35 for line in lines) and what == "the title of order 1":
        odd.append("long-title")
    elif len(lines) != 4 or any(len(line) > 35 for line in lines):
        fail(f"{what} is {lines!r}")
    return lines


def titled(name, order, title, month):
    """What the title of a payment of this kind has to say."""
    what, whole = f"order {order['number']}, {name}", "".join(title)
    if name == "split-payment":
        vat = int(order["amount"]) * 23 // 123
        shape = rf"/VAT/{vat // 100},{vat % 100:02}/IDC/1111111111/INV/FV/\d{{6}}/TXT/[a-z ]{{1,33}}"
    elif name == "tax":
        shape = rf"/TI/N1111111111/OKR/{month:%y}M{month:%m}/SFP/VAT-7/TXT/[a-z ]{{1,40}}"
        if int(order["amount"]) % 100 or not title[1].startswith("/TXT/"):
            fail(f"{what} pays {order['amount']} with the title {title!r}")
    elif name == "social-insurance":
        shape = rf"1111111111R12345678512347S{month:%Y%m}01"
        if title[0] != "1111111111" or title[1] != "R12345678512347" or title[3]:
            fail(f"{what} has the title {title!r}")
    else:
        # The label of the file is a title as well.
        shape = r"[ -~]+"
    if not re.fullmatch(shape, whole):
        fail(f"{what} has the title {title!r}")


def day_of(order, day, odd):
    """The day of payment, which is one for the whole file."""
    if order["date"] == f"{day.year}0230":
        odd.append("impossible-date")
    elif order["date"] != f"{day:%Y%m%d}":
        fail(f"order {order['number']} is paid on {order['date']} and {day} was ordered")


def pays(order, odd):
    """The amount, and the account it goes to."""
    what = f"order {order['number']}"
    if "," in order["amount"]:
        odd.append("comma-in-amount")
    elif order["amount"] == "0":
        odd.append("zero-amount")
    elif not 10_000 <= int(order["amount"]) < 1_000_000:
        fail(f"{what} pays {order['amount']}")
    account = order["account"]
    one_less = f"{(int(account[:2]) - 1) % 98:02}{account[2:]}"
    if int(account[2:] + "2521" + account[:2]) % 97 != 1 and int(one_less[2:] + "2521" + one_less[:2]) % 97 == 1:
        odd.append("wrong-check-digits")
    else:
        account_ok(account, what)
    if {order["bank"], order["other"], account[2:10]} != {BANK}:
        fail(f"{what} names the banks {order['bank']} and {order['other']}")


def check_elixir0(data, settings=None):
    """Payment orders, one a line."""
    settings = settings or {}
    page = settings.get("code_page", "ascii")
    lines = lines_of(data, {**settings, "encoding": page}, "crlf")
    day = datetime.date.fromisoformat(settings.get("payment_date", "2027-01-04"))
    month = day.replace(day=1) - datetime.timedelta(1)
    numbers_ok()
    seen, senders = [], set()
    pitfall = settings.get("pitfall", "none")
    expected = [] if pitfall == "none" else [pitfall]
    found = []
    for n, line in enumerate(lines, 1):
        order = ORDER.fullmatch(line)
        if not order or int(order["number"]) != n:
            fail(f"order {n} is {line[:200]!r}")
        odd = []
        day_of(order, day, odd)
        pays(order, odd)
        if '"' in order["name"]:
            odd.append("quote-in-name")
        senders.add((order["own"], order["sender"]))
        four_lines(order["name"], f"who is paid by order {n}", odd)
        title = four_lines(order["title"], f"the title of order {n}", odd)
        name = NAMES.get((order["kind"], order["purpose"]))
        if name is None:
            fail(f"order {n} is of the kind {order['kind']}, {order['purpose']}")
        if n > 1 and odd:
            fail(f"order {n} has {odd}")
        found += odd
        if not odd:
            titled(name, order, title, month)
        seen.append(name)
    if found != expected:
        fail(f"the pitfall is {pitfall} and the first order has {found}")
    if len(senders) != 1:
        fail(f"the orders come from {len(senders)} accounts")
    account_ok(senders.pop()[0], "the sender")
    ordered = settings.get("orders", "transfer")
    wanted = set(ONE) if ordered == "mixed" else {ordered, "transfer"}
    if set(seen) != wanted or seen[-1] != "transfer":
        fail(f"orders is {ordered} and the file holds {sorted(set(seen))}, the last one {seen[-1]}")
    foreign = any(ord(c) > 126 for line in lines for c in line)
    if foreign != (page != "ascii"):
        fail(f"code_page is {page} and the file {'has' if foreign else 'has no'} Polish letters")
    ok(f"{len(lines)} orders")
