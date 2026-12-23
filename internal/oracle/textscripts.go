// The reference tools for the text files made of whole entries.
//
// Each reads the file with a package its format is commonly read with, and
// asks whether the entries came back as entries - a count above none and the
// values where they belong. What a tolerant reader never says is the business
// of the structural checks in strictchecks/entries.py and cards.py.
package oracle

// textOpening reads the file as text for the readers that take text. A file
// with no byte order mark says its encoding by where its zero bytes are, which
// is enough for the three encodings this tool writes.
const textOpening = `
import sys

data = open(sys.argv[1], "rb").read()
if data[:2] in (b"\xff\xfe", b"\xfe\xff"):
    text = data.decode("utf-16")
elif data[:1] == b"\0" or data[1:2] == b"\0":
    text = data.decode("utf-16-be" if data[:1] == b"\0" else "utf-16-le")
else:
    text = data.decode("utf-8-sig")

def refuse(why):
    print("FAIL", str(why).replace("\n", " ")[:300]); sys.exit(1)

def need(module):
    try:
        return __import__(module)
    except ImportError:
        print("SKIP no", module); sys.exit(0)
`

const pythonDotenvScript = textOpening + `
import io
need("dotenv")
from dotenv import dotenv_values

read = dotenv_values(stream=io.StringIO(text, newline=""))
hosts = {k[:-5]: v for k, v in read.items() if k.endswith("_HOST") and not k.startswith("PITFALL")}
if not hosts:
    refuse("no service came back")
for name, host in hosts.items():
    service, number = name.rsplit("_", 1)
    if host != f"{service.lower()}-{number}.example.com":
        refuse(f"{name}_HOST came back as {host!r}")
    if not read[name + "_PORT"].isdigit() or read[name + "_PASSWORD"] != "change-me" or not read.get(name + "_OWNER"):
        refuse(f"{name} came back as something else")
    if read[name + "_NOTE"].strip('"\'') != read[name + "_NOTE"]:
        refuse(f"{name}_NOTE kept its quotes")
print("OK", len(hosts), "services")
`

const pythonConfigparserScript = textOpening + `
import configparser

read = configparser.ConfigParser()
try:
    read.read_string(text)
    services = [s for s in read.sections() if s != "pitfall"]
    values = {s: dict(read[s]) for s in read.sections()}
except (configparser.Error, ValueError) as exc:
    refuse(f"{type(exc).__name__}: {exc}")
if not services:
    refuse("no section came back")
for s in services:
    if list(values[s]) != ["host", "port", "enabled", "timeout", "folder", "owner", "note"]:
        refuse(f"{s} came back with {list(values[s])}")
    if values[s]["host"] != s.replace("_", "-") + ".example.com" or not values[s]["port"].isdigit():
        refuse(f"{s} came back with the values {values[s]}")
print("OK", len(services), "sections")
`

// pysubs2 rather than the srt package, which is published as source only, and
// CI installs nothing it has no built package of.
const pythonSubtitlesScript = textOpening + `
pysubs2 = need("pysubs2")
try:
    cues = pysubs2.SSAFile.from_string(text, format_="srt").events
except (pysubs2.exceptions.Pysubs2Error, ValueError) as exc:
    refuse(exc)
if not cues:
    refuse("no subtitle came back")
if any(c.end <= c.start or not c.plaintext.strip() for c in cues):
    refuse("a subtitle came back with no text or no time")
if [c.start for c in cues] != sorted(c.start for c in cues):
    refuse("the subtitles came back out of order")
print("OK", len(cues), "subtitles")
`

const pythonICalendarScript = textOpening + `
icalendar = need("icalendar")
try:
    calendar = icalendar.Calendar.from_ical(data)
except ValueError as exc:
    refuse(exc)
entries = calendar.walk("VEVENT") + calendar.walk("VTODO")
if not entries:
    refuse("no event came back")
for e in entries:
    if e.errors:
        refuse(f"an event came back with errors: {e.errors}")
    for name in ("UID", "DTSTAMP", "DTSTART", "SUMMARY"):
        if name not in e:
            refuse(f"an event came back with no {name}")
    end = e["DUE"] if e.name == "VTODO" else e["DTEND"]
    if end.dt <= e["DTSTART"].dt:
        refuse("an event ends before it starts")
if len({str(e["UID"]) for e in entries}) != len(entries):
    refuse("two events share one UID")
print("OK", len(entries), "events")
`

const pythonVobjectScript = textOpening + `
vobject = need("vobject")
try:
    cards = list(vobject.readComponents(text, validate=True, allowQP=True))
except Exception as exc:
    refuse(f"{type(exc).__name__}: {exc}")
if not cards:
    refuse("no contact came back")
for c in cards:
    # The contact of a pitfall has no name in one of the two, or another one.
    if "n" not in c.contents or "fn" not in c.contents or "Pitfall" in c.n.value.family:
        continue
    given, family = c.n.value.given, c.n.value.family
    if c.fn.value != f"{given} {family}":
        refuse(f"{given} {family} came back as {c.fn.value!r}")
print("OK", len(cards), "contacts")
`

const pythonBiopythonScript = textOpening + `
import io
need("Bio")
from Bio import SeqIO

try:
    reads = [(r.id, len(r.seq), len(r.letter_annotations["phred_quality"])) for r in SeqIO.parse(io.StringIO(text), "fastq")]
except ValueError as exc:
    refuse(exc)
if not reads:
    refuse("no read came back")
if any(bases != qualities or not bases for _, bases, qualities in reads):
    refuse("a read came back with no bases")
print("OK", len(reads), "reads")
`

// pythonTool is a reference tool that is a script of ours round somebody
// else's reader.
func pythonTool(name, script string) Checker {
	return Checker{
		Name:   name,
		find:   inPath("python"),
		args:   func(p string) []string { return []string{"-c", script, p} },
		accept: expectOK(name),
	}
}
