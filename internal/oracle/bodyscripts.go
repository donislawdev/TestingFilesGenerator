package oracle

// The two request bodies, read by parsers that are neither our code nor our
// language.

// pythonEmailForm is Python's email package with the HTTP policy, reading a
// form body under the Content-Type a request sends it with. The boundary comes
// from the body's first line, because the file is the body alone and the
// header that names the boundary travels beside it, in the manifest.
//
// The email package reads multipart/form-data with the rules of RFC 2046, the
// same rules RFC 7578 takes, and lists a defect for a broken structure - a
// part with no closing boundary, a part with no headers. A defect is a
// refusal here, as for the mail format. What it says nothing about - how each
// name was ordered to be written - the format's guard asks strict.py.
var pythonEmailForm = Checker{
	Name:   "python email (form)",
	find:   inPath("python"),
	args:   func(p string) []string { return []string{"-c", pythonEmailFormScript, p} },
	accept: expectOK("python email"),
}

const pythonEmailFormScript = `
import email, sys
from email import policy

sys.stdout.reconfigure(encoding="utf-8")
with open(sys.argv[1], "rb") as f:
    data = f.read()
first = data.split(b"\n", 1)[0].rstrip(b"\r")
if not first.startswith(b"--") or len(first) < 3:
    print("FAIL the body does not open with a boundary line"); sys.exit(1)
head = b'Content-Type: multipart/form-data; boundary="' + first[2:] + b'"\r\n\r\n'
msg = email.message_from_bytes(head + data, policy=policy.HTTP)
defects = [type(d).__name__ for d in msg.defects]
parts = list(msg.iter_parts()) if msg.is_multipart() else []
for part in parts:
    defects += [type(d).__name__ for d in part.defects]
    if part.get_content_disposition() != "form-data":
        defects.append("a part that is not form-data")
if defects:
    print("FAIL", ", ".join(defects)); sys.exit(1)
if not parts:
    print("FAIL the body holds no part"); sys.exit(1)
held = sum(len(part.get_payload(decode=True) or b"") for part in parts)
print("OK", len(parts), "parts,", held, "B in them")
`

// pythonJSONBase64 is Python's json and base64 modules reading the body the
// way an API reads it: the object, then the file in its last key decoded.
// Which of the four encodings it is comes from the text itself - a data URL
// opens with data:, the MIME lines carry their breaks, and base64url has
// letters the standard alphabet does not - so the reader needs no settings.
var pythonJSONBase64 = Checker{
	Name:   "python json and base64",
	find:   inPath("python"),
	args:   func(p string) []string { return []string{"-c", pythonJSONBase64Script, p} },
	accept: expectOK("python json and base64"),
}

const pythonJSONBase64Script = `
import base64, binascii, json, sys

with open(sys.argv[1], "rb") as f:
    raw = f.read()
try:
    doc = json.loads(raw.decode("utf-8"))
except (UnicodeDecodeError, ValueError) as exc:
    print("FAIL the body is not JSON:", exc); sys.exit(1)
if not isinstance(doc, dict) or not doc:
    print("FAIL the body is not a JSON object with keys"); sys.exit(1)
value = list(doc.values())[-1]
if not isinstance(value, str):
    print("FAIL the last key does not carry text"); sys.exit(1)
if value.startswith("data:"):
    head, _, value = value.partition(",")
    if not head.endswith(";base64"):
        print("FAIL the data URL is not base64:", head); sys.exit(1)
value = value.replace("\r\n", "")
try:
    if "-" in value or "_" in value or len(value) % 4:
        data = base64.urlsafe_b64decode(value + "=" * (-len(value) % 4))
    else:
        data = base64.b64decode(value, validate=True)
except (binascii.Error, ValueError) as exc:
    print("FAIL the file is not base64:", exc); sys.exit(1)
print("OK", len(data), "B of file under", len(doc), "keys")
`
