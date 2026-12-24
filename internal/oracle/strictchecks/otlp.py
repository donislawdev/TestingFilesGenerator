"""The structural check of OTLP JSON."""

import re

from strictchecks.verdict import fail, ok


OTLP_LINE_CEILING = 1 << 20
OTLP_SCHEMA = "https://opentelemetry.io/schemas/1.45.0"
OTLP_PADDING = "tfg.padding"
OTLP_NAMES = {"traces": ("resourceSpans", "scopeSpans", "spans"), "logs": ("resourceLogs", "scopeLogs", "logRecords"),
              "metrics": ("resourceMetrics", "scopeMetrics", "metrics")}


# The instruments of a file of metrics, written out here a second time rather
# than read from the generator: the member that holds the points, the unit,
# what a point carries, how many series, the attribute keys of a series, and
# whether a sum only grows or stays cumulative under delta (UpDownCounter).
OTLP_HTTP_KEYS = (["http.request.method", "url.scheme", "http.response.status_code", "http.route"],
                  ["http.request.method", "url.scheme", "error.type", "http.response.status_code", "http.route"])
OTLP_INSTRUMENTS = {
    "jvm.cpu.recent_utilization": {"member": "gauge", "unit": "1", "value": "double", "series": 1, "keys": ([],)},
    "shop.orders.pending": {"member": "gauge", "unit": "{order}", "value": "int", "series": 1, "keys": ([],)},
    "jvm.cpu.time": {"member": "sum", "unit": "s", "value": "double", "series": 1, "keys": ([],), "monotonic": True},
    "jvm.class.loaded": {"member": "sum", "unit": "{class}", "value": "int", "series": 1, "keys": ([],), "monotonic": True},
    "jvm.memory.used": {"member": "sum", "unit": "By", "value": "int", "series": 3, "keys": (["jvm.memory.pool.name", "jvm.memory.type"],),
                        "updown": True},
    "http.server.request.duration": {"member": "histogram", "unit": "s", "value": "histogram", "series": 16, "keys": OTLP_HTTP_KEYS},
    "jvm.gc.duration": {"member": "exponentialHistogram", "unit": "s", "value": "exponential", "series": 2,
                        "keys": (["jvm.gc.action", "jvm.gc.name"],)},
    "http.server.requests": {"member": "summary", "unit": "s", "value": "summary", "series": 16,
                             "keys": (["exception", "method", "outcome", "status", "uri"],)},
}
OTLP_METRIC_KINDS = {
    "gauge": ["jvm.cpu.recent_utilization", "shop.orders.pending"],
    "sum": ["jvm.cpu.time", "jvm.class.loaded", "jvm.memory.used"],
    "histogram": ["http.server.request.duration"],
    "exponential-histogram": ["jvm.gc.duration"],
    "summary": ["http.server.requests"],
}
OTLP_METRIC_KINDS["mixed"] = [n for k in ("gauge", "sum", "histogram", "exponential-histogram", "summary") for n in OTLP_METRIC_KINDS[k]]


# The bucket boundaries the HTTP conventions name for request durations.
OTLP_REQUEST_BOUNDS = [0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10]
OTLP_QUANTILES = [0.5, 0.95, 0.99]
OTLP_MOST_MEASUREMENTS = 3


# The pitfalls. The enums by the names their .proto files give them, the
# fields that hold a number of 64 bits, and the fields that hold an id.
OTLP_ENUM_NAMES = {"kind": {1: "SPAN_KIND_INTERNAL", 2: "SPAN_KIND_SERVER"}, "code": {2: "STATUS_CODE_ERROR"},
                   "severityNumber": {5: "SEVERITY_NUMBER_DEBUG", 9: "SEVERITY_NUMBER_INFO", 13: "SEVERITY_NUMBER_WARN",
                                      17: "SEVERITY_NUMBER_ERROR"},
                   "aggregationTemporality": {1: "AGGREGATION_TEMPORALITY_DELTA", 2: "AGGREGATION_TEMPORALITY_CUMULATIVE"}}
OTLP_WIDE = {"startTimeUnixNano", "endTimeUnixNano", "timeUnixNano", "observedTimeUnixNano", "intValue", "asInt",
             "count", "bucketCounts", "zeroCount"}
OTLP_ID_KEYS = {"traceId", "spanId", "parentSpanId"}
OTLP_DIGITS = re.compile(r"[0-9]{1,20}")
OTLP_PITFALLS = {"id_encoding": ("hex", "upper-hex", "base64"), "enum_encoding": ("number", "name"), "key_case": ("camel", "snake"),
                 "large_numbers": ("text", "number"), "bom": ("false", "true"), "time_order": ("in-order", "out-of-order"),
                 "end_before_start": ("false", "true"), "empty_envelope": ("false", "true"), "body": ("text", "any-value"),
                 "non_finite": ("false", "true")}


# 2^53 + 1, the whole number a log body of any-value holds.
OTLP_BEYOND_DOUBLES = "9007199254740993"


def otlp_camel(key):
    head, *rest = key.split("_")
    return head + "".join(p[:1].upper() + p[1:] for p in rest)


def otlp_snake(key):
    return "".join("_" + c.lower() if c.isupper() else c for c in key)


def otlp_key(key, settings, canonical):
    """A key the way the specification spells it, and the way this spelling does."""
    snake = settings["key_case"] == "snake"
    plain = otlp_camel(key) if canonical and snake else key
    return plain, otlp_snake(key) if snake and not canonical else plain


def otlp_enum(value, names, canonical):
    """An enum by its number, or by the name its .proto file gives it."""
    if canonical:
        return {n: v for v, n in names.items()}.get(value, value) if isinstance(value, str) else value
    return names.get(value, value) if type(value) is int else value


def otlp_wide(value, canonical):
    """A number of 64 bits as text, or as a number."""
    if canonical:
        return str(value) if type(value) is int else value
    # ASCII digits alone: str.isdigit also takes a superscript two, which
    # int() refuses (review of #233). Twenty is the most a uint64 has.
    return int(value) if isinstance(value, str) and OTLP_DIGITS.fullmatch(value) else value


def otlp_id_spelled(value, encoding, canonical):
    """An id in hex, or in one of the other ways id_encoding names."""
    import base64
    import binascii

    if encoding == "upper-hex":
        return value.lower() if canonical else value.upper()
    try:
        return base64.b64decode(value, validate=True).hex() if canonical else base64.b64encode(bytes.fromhex(value)).decode()
    except (binascii.Error, ValueError):
        return value


def otlp_respell(value, settings, canonical, key=None):
    """A batch spelled the way the specification asks, out of one spelled with
    the pitfalls of settings, or the other way round. Each way changes only
    what the settings name, so a file that ignored one of them does not come
    back to itself when spelled again."""
    if isinstance(value, dict):
        out = {}
        for k, v in value.items():
            plain, name = otlp_key(k, settings, canonical)
            out[name] = otlp_respell(v, settings, canonical, plain)
        return out
    if isinstance(value, list):
        return [otlp_respell(v, settings, canonical, key) for v in value]
    if key in OTLP_ENUM_NAMES and settings["enum_encoding"] == "name":
        return otlp_enum(value, OTLP_ENUM_NAMES[key], canonical)
    if key in OTLP_WIDE and settings["large_numbers"] == "number":
        return otlp_wide(value, canonical)
    if key in OTLP_ID_KEYS and settings["id_encoding"] != "hex" and isinstance(value, str):
        return otlp_id_spelled(value, settings["id_encoding"], canonical)
    return value


def otlp_canonical(batches, settings):
    """The batches spelled the way the specification asks, each checked to be
    exactly what the pitfalls make of that spelling."""
    out = []
    for number, doc in enumerate(batches, start=1):
        canon = otlp_respell(doc, settings, True)
        if otlp_respell(canon, settings, False) != doc:
            fail(f"batch {number} is not spelled the way id_encoding={settings['id_encoding']}, enum_encoding={settings['enum_encoding']}, "
                 f"key_case={settings['key_case']} and large_numbers={settings['large_numbers']} spell it")
        out.append(canon)
    return out


def otlp_tick(n, settings):
    """Where on the clock the nth trace, log record or collection is dated:
    there, or with time_order out-of-order where its neighbour would be."""
    return n ^ 1 if settings["time_order"] == "out-of-order" else n


OTLP_STATUSES = {"realistic": {200, 201, 204, 301, 302, 304, 400, 401, 403, 404, 409, 429, 500, 502, 503},
                 "success": {200, 201, 204, 206},
                 "client-errors": {400, 401, 403, 404, 409, 410, 422, 429},
                 "server-errors": {500, 502, 503, 504}}


# The severity numbers logs.proto gives the first of each range.
OTLP_LEVELS = {"DEBUG": 5, "INFO": 9, "WARN": 13, "ERROR": 17}
OTLP_LEVEL_MIXES = {"realistic": {"INFO", "WARN", "ERROR", "DEBUG"}, "quiet": {"INFO"},
                    "errors": {"ERROR", "WARN", "INFO"}, "debug": {"DEBUG", "INFO", "WARN"}}


# What the HTTP conventions ask of a server span, in the order this tool writes them.
OTLP_REQUEST_ATTRIBUTES = ["http.request.method", "http.route", "url.path", "url.scheme", "http.response.status_code",
                           "server.address", "client.address", "user_agent.original"]
OTLP_HEX = re.compile(r"^[0-9a-f]+$")


# Nineteen digits: every moment from 2001 to 2262 counted in nanoseconds.
OTLP_TIME = re.compile(r"^[1-9][0-9]{18}$")


def otlp_dump(value, indented):
    """The text one layout makes of a value: no whitespace at all, or two
    spaces a level with every value on its own line."""
    import json

    if indented:
        return json.dumps(value, indent=2, ensure_ascii=False)
    return json.dumps(value, separators=(",", ":"), ensure_ascii=False)


def otlp_parted(text, expected):
    """Where a text parts from the text it should be, with what stands there."""
    at = next((i for i, (a, b) in enumerate(zip(text, expected)) if a != b), min(len(text), len(expected)))
    return f"at byte {at}, {text[max(0, at - 30):at + 30]!r}"


def otlp_not_json(literal):
    """NaN, Infinity and -Infinity, which CPython's json reads and writes back
    and no JSON grammar has. Read quietly, one of them in a value nothing else
    looks at would pass the comparison of the layout (review of #230)."""
    raise ValueError(f"{literal} is not a JSON number")


def otlp_object(text, where):
    import json

    try:
        doc = json.loads(text, parse_constant=otlp_not_json)
    except RecursionError:
        fail(f"{where} is nested deeper than a JSON reader goes")
    except ValueError as exc:
        fail(f"{where} is not JSON: {exc}")
    if not isinstance(doc, dict):
        fail(f"{where} is not a JSON object")
    return doc


def otlp_batches(text, settings):
    """The batches of the file, each read from text laid out the way formatting
    says and written exactly the way this tool writes a batch."""
    layout = settings["formatting"]
    if layout == "record-per-line":
        if not text.endswith("\n"):
            fail("the file does not end with a newline")
        batches = []
        for number, line in enumerate(text[:-1].split("\n"), start=1):
            size = len(line.encode("utf-8"))
            if size > OTLP_LINE_CEILING:
                fail(f"line {number} is {size} B, and the file receiver of the Collector drops a line longer than {OTLP_LINE_CEILING} B")
            doc = otlp_object(line, f"line {number}")
            if otlp_dump(doc, False) != line:
                fail(f"line {number} is not written the way a batch is: it parts from the rule {otlp_parted(line, otlp_dump(doc, False))}")
            batches.append(doc)
        return batches
    if layout not in ("minified", "indented"):
        fail(f"the otlp check was told formatting={layout!r}, which is not a layout this tool writes")
    doc = otlp_object(text, "the file")
    expected = otlp_dump(doc, True) + "\n" if layout == "indented" else otlp_dump(doc, False)
    if text != expected:
        fail(f"the file is not laid out {layout}: it parts from the rule {otlp_parted(text, expected)}")
    return [doc]


def otlp_records(batches, settings):
    """Every record of the file in order, out of batches that each name one
    resource and one scope and hold as many records as batch says."""
    records, sizes = [], []
    for number, doc in enumerate(batches, start=1):
        held = otlp_scope(doc, number, settings)
        sizes.append(len(held))
        records.extend(held)
    if settings["formatting"] == "record-per-line":
        size = settings["batch"]
        if any(n != size for n in sizes[:-1]) or sizes[-1] > size:
            fail(f"the batches hold {sizes[:6]} records, and batch={size} asks for that many on every line and no more on the last")
    return records


def otlp_resource(number, resource):
    """The service a batch comes from, and nothing else about it."""
    if list(resource) != ["attributes"] or [a["key"] for a in resource["attributes"]] != ["service.name", "service.version"]:
        fail(f"batch {number}: the resource does not carry service.name and service.version and nothing else")
    for a in resource["attributes"]:
        if list(a) != ["key", "value"] or not otlp_text(f"the resource of batch {number}", a["value"]):
            fail(f"batch {number}: the resource attribute {a['key']} is not one key with a text in it")


def otlp_scope(doc, number, settings):
    """The records of one batch, out of an envelope that names one resource
    and one scope."""
    top, mid, leaf = OTLP_NAMES[settings["signal"]]
    if list(doc) != [top] or len(doc[top]) != 1:
        fail(f"batch {number} is not one {top} entry: its members are {list(doc)}")
    res = doc[top][0]
    if list(res) != ["resource", mid, "schemaUrl"] or res["schemaUrl"] != OTLP_SCHEMA:
        fail(f"batch {number}: the resource entry has the members {list(res)}, not a resource, {mid} and the schema of the conventions")
    otlp_resource(number, res["resource"])
    if len(res[mid]) != 1:
        fail(f"batch {number} holds {len(res[mid])} scopes, not one")
    scope = res[mid][0]
    if list(scope) != ["scope", leaf, "schemaUrl"] or scope["schemaUrl"] != OTLP_SCHEMA or list(scope["scope"]) != ["name", "version"]:
        fail(f"batch {number}: the scope entry has the members {list(scope)}, not a named scope, {leaf} and the schema of the conventions")
    if not all(isinstance(v, str) and v for v in scope["scope"].values()):
        fail(f"batch {number}: the scope does not carry its name and its version as text")
    if not scope[leaf]:
        fail(f"batch {number} holds no record, an envelope the specification asks senders not to write")
    return scope[leaf]


def otlp_attributes(what, record, last):
    """The attributes of a record by key, in the order written. The padding
    attribute is taken out: it belongs on the last record of the file and on
    no other, after every attribute that says something."""
    found = {}
    for a in record["attributes"]:
        if list(a) != ["key", "value"] or len(a["value"]) != 1 or a["key"] in found:
            fail(f"{what} has an attribute that is not one key with one value, or a key twice")
        found[a["key"]] = a["value"]
    if (OTLP_PADDING in found) != last:
        fail(f"{what} {'carries' if OTLP_PADDING in found else 'carries no'} {OTLP_PADDING} attribute, and the last record of the file is the one that does")
    if last:
        if list(found)[-1] != OTLP_PADDING:
            fail(f"{what} does not carry {OTLP_PADDING} as its last attribute")
        otlp_text(what, found.pop(OTLP_PADDING))
    return found


def otlp_text(what, value):
    if list(value) != ["stringValue"] or not isinstance(value["stringValue"], str):
        fail(f"{what} has a value that is not text where this tool writes text")
    return value["stringValue"]


def otlp_whole(what, value):
    """A whole number, which the JSON encoding of OTLP writes as text."""
    if list(value) != ["intValue"] or not isinstance(value["intValue"], str) or not OTLP_DIGITS.fullmatch(value["intValue"]):
        fail(f"{what} has a whole number that is not written as text of digits")
    return int(value["intValue"])


def otlp_id(what, value, digits):
    if not isinstance(value, str) or len(value) != digits or not OTLP_HEX.match(value) or not value.strip("0"):
        fail(f"{what} is {value!r}, not {digits} hex digits in lower case with a bit set")


def otlp_time(what, value):
    if not isinstance(value, str) or not OTLP_TIME.match(value):
        fail(f"{what} is {value!r}, not a time in nanoseconds written as text of nineteen digits")
    return int(value)


def otlp_span_lasts(what, sp, settings):
    """When a span starts and ends, the earlier moment first."""
    begin, end = otlp_time(f"the start of {what}", sp["startTimeUnixNano"]), otlp_time(f"the end of {what}", sp["endTimeUnixNano"])
    if settings["end_before_start"] == "true":
        if end >= begin:
            fail(f"{what} ends at or after the moment it starts, and end_before_start=true dates every span the other way round")
        begin, end = end, begin
    if end <= begin:
        fail(f"{what} ends at or before the moment it starts")
    return begin, end


def otlp_inner_span(what, sp, attrs, lasts, parent):
    """Work inside a request: the child of the span before it, inside its time."""
    above, opened, closed = parent
    if sp["traceId"] != above["traceId"] or sp["parentSpanId"] != above["spanId"]:
        fail(f"{what} is not the child of the span before it, in the same trace")
    if type(sp["kind"]) is not int or sp["kind"] != 1 or sp["status"] != {}:
        fail(f"{what} is work inside a request, and is not an internal span with its status unset")
    if list(attrs) != ["code.function.name"] or otlp_text(what, attrs["code.function.name"]) != sp["name"]:
        fail(f"{what} is not named after the function it carries")
    if not (opened < lasts[0] and lasts[1] < closed):
        fail(f"{what} does not lie inside its parent")


def otlp_spans(spans, settings, start, step):
    """Spans in traces of depth spans each: a request, then the work inside it,
    every span the child of the one before and lying inside it."""
    depth, traces, previous = settings["depth"], 0, None
    for number, sp in enumerate(spans, start=1):
        level, what = (number - 1) % depth, f"span {number}"
        want = (["traceId", "spanId"] + (["parentSpanId"] if level else [])
                + ["name", "kind", "startTimeUnixNano", "endTimeUnixNano", "attributes", "status"])
        if list(sp) != want:
            fail(f"{what} has the members {list(sp)}, not {want}")
        otlp_id(f"the trace id of {what}", sp["traceId"], 32)
        otlp_id(f"the id of {what}", sp["spanId"], 16)
        lasts = otlp_span_lasts(what, sp, settings)
        attrs = otlp_attributes(what, sp, number == len(spans))
        if level:
            otlp_inner_span(what, sp, attrs, lasts, previous)
        else:
            due = start + otlp_tick(traces, settings) * step
            traces += 1
            if lasts[0] != due:
                fail(f"{what} opens trace {traces} at {lasts[0]}, and start, rate and time_order put it at {due}")
            otlp_request(what, sp, attrs, settings)
        previous = (sp, *lasts)
    return f"{len(spans)} spans in {traces} traces"


def otlp_request(what, sp, attrs, settings):
    """A server span of the HTTP conventions: named after its method and its
    route, and an error exactly when the response code is 500 or above."""
    if list(attrs)[:len(OTLP_REQUEST_ATTRIBUTES)] != OTLP_REQUEST_ATTRIBUTES:
        fail(f"{what} carries the attributes {list(attrs)}, not those the HTTP conventions ask of a server span")
    code = otlp_whole(what, attrs["http.response.status_code"])
    failed = code >= 500
    if list(attrs)[len(OTLP_REQUEST_ATTRIBUTES):] != (["error.type"] if failed else []):
        fail(f"{what} ends with {code} and {'carries no' if failed else 'carries an'} error.type beside it")
    if type(sp["kind"]) is not int or sp["kind"] != 2:
        fail(f"{what} is a request and its kind is {sp['kind']!r}, not 2 for a server span")
    if sp["name"] != otlp_text(what, attrs["http.request.method"]) + " " + otlp_text(what, attrs["http.route"]):
        fail(f"{what} is named {sp['name']!r}, not after its method and its route")
    if code not in OTLP_STATUSES[settings["status_mix"]]:
        fail(f"{what} ends with {code}, which status_mix={settings['status_mix']} does not hold")
    if failed and (otlp_text(what, attrs["error.type"]) != str(code) or sp["status"] != {"code": 2}):
        fail(f"{what} ends with {code} and is not recorded as an error with that code as its type")
    if not failed and sp["status"] != {}:
        fail(f"{what} ends with {code} and its status is {sp['status']!r}, where the conventions leave it unset")


def otlp_severity(what, en, settings):
    """How grave a log record is, in words and as the number of those words."""
    level = en["severityText"]
    if level not in OTLP_LEVEL_MIXES[settings["level_mix"]]:
        fail(f"{what} has the severity {level!r}, which level_mix={settings['level_mix']} does not hold")
    if type(en["severityNumber"]) is not int or en["severityNumber"] != OTLP_LEVELS[level]:
        fail(f"{what} says {level} and carries the number {en['severityNumber']!r}, not {OTLP_LEVELS[level]}")


def otlp_log_context(what, en):
    """The trace and the span a log record was written in."""
    if type(en["flags"]) is not int or en["flags"] != 1:
        fail(f"{what} names a trace and its flags are {en['flags']!r}, not 1")
    otlp_id(f"the trace id of {what}", en["traceId"], 32)
    otlp_id(f"the span id of {what}", en["spanId"], 16)


def otlp_log_records(entries, settings, start, step):
    """Log records one tick of the clock apart, each with a severity of the mix
    and, when trace_context says so, the trace and the span it was written in."""
    context = ["flags", "traceId", "spanId"] if settings["trace_context"] else []
    want = ["timeUnixNano", "observedTimeUnixNano", "severityNumber", "severityText", "body", "attributes"] + context
    for number, en in enumerate(entries, start=1):
        what = f"log record {number}"
        if list(en) != want:
            fail(f"{what} has the members {list(en)}, not {want}")
        at = otlp_time(f"the time of {what}", en["timeUnixNano"])
        due = start + otlp_tick(number - 1, settings) * step
        if at != due or en["observedTimeUnixNano"] != en["timeUnixNano"]:
            fail(f"{what} is dated {at}, and start, rate and time_order put it at {due} with the same moment observed")
        otlp_severity(what, en, settings)
        otlp_body(what, en["body"], number - 1, settings)
        attrs = otlp_attributes(what, en, number == len(entries))
        if list(attrs) != ["code.function.name", "code.line.number"]:
            fail(f"{what} carries the attributes {list(attrs)}, not the function and the line it was written at")
        otlp_text(what, attrs["code.function.name"])
        otlp_whole(what, attrs["code.line.number"])
        if context:
            otlp_log_context(what, en)
    return f"{len(entries)} log records"


def otlp_body(what, body, n, settings):
    """What a log record says: a sentence, or with body any-value the seven
    kinds of AnyValue in turn, each holding what the record says."""
    import base64

    kind = n % 7 if settings["body"] == "any-value" else 0
    shapes = ["stringValue", "boolValue", "intValue", "doubleValue", "arrayValue", "kvlistValue", "bytesValue"]
    if list(body) != [shapes[kind]]:
        fail(f"{what} has the body {list(body)}, and record {n + 1} with body={settings['body']} holds {shapes[kind]}")
    v = body[shapes[kind]]
    good = {
        0: lambda: isinstance(v, str) and v,
        1: lambda: v is True,
        2: lambda: v == OTLP_BEYOND_DOUBLES,
        3: lambda: type(v) in (int, float) and 0 < v < 1,
        4: lambda: [list(x) for x in v["values"]] == [["stringValue"], ["intValue"]] and v["values"][0]["stringValue"],
        5: lambda: [x["key"] for x in v["values"]] == ["message", "code.line.number"],
        6: lambda: base64.b64decode(v, validate=True).decode("utf-8"),
    }[kind]
    try:
        held = good()
    except (ValueError, TypeError, KeyError, UnicodeDecodeError):
        held = False
    if not held:
        fail(f"{what} has a {shapes[kind]} body that does not hold what a record says")


def otlp_temporality(name, stated, inst, settings):
    """Whether a metric counts from the start or since the collection before."""
    want = 2 if settings["temporality"] == "cumulative" or inst.get("updown") else 1
    if type(stated) is not int or stated != want:
        fail(f"{name} states the temporality {stated!r} and temporality={settings['temporality']} asks for {want}")


def otlp_metric(number, m, settings):
    """The points of one metric, out of the members its instrument has."""
    name = m.get("name") if isinstance(m, dict) else m
    if not isinstance(m, dict) or name not in OTLP_INSTRUMENTS:
        fail(f"batch {number} holds a metric {name!r} this tool does not write")
    inst = OTLP_INSTRUMENTS[name]
    member, monotonic = inst["member"], inst.get("monotonic")
    if list(m) != ["name", "description", "unit", member] or not m["description"] or m["unit"] != inst["unit"]:
        fail(f"the metric {m['name']} has the members {list(m)} and the unit {m.get('unit')!r}, not a {member} in {inst['unit']}")
    data = m[member]
    temporal = ["aggregationTemporality"] if member in ("sum", "histogram", "exponentialHistogram") else []
    want = ["dataPoints"] + temporal + (["isMonotonic"] if monotonic else [])
    if list(data) != want or (monotonic and data["isMonotonic"] is not True):
        fail(f"the {member} of {m['name']} has the members {list(data)}, not {want}")
    if temporal:
        otlp_temporality(m["name"], data["aggregationTemporality"], inst, settings)
    if not data["dataPoints"]:
        fail(f"{m['name']} in batch {number} holds no point")
    return data["dataPoints"]


def otlp_place(name, held, slots, points):
    """Puts the points of one metric after those before it, each in its place in
    a collection."""
    for k, pt in enumerate(held):
        wanted, series = slots[len(points) % len(slots)]
        if wanted != name or (k == 0 and series != 0):
            fail(f"point {len(points) + 1} is a point of {name}, where the order of a collection puts series {series + 1} of {wanted}")
        points.append((name, series, len(points) // len(slots), pt))


def otlp_metric_points(batches, settings):
    """Every point of the file in order, each with its metric and its place in
    a collection: the instruments of metric_kind in their order, every series
    of each, a metric opening at the first series of a collection and closing
    at the last, and in record-per-line one collection to a line."""
    names = OTLP_METRIC_KINDS[settings["metric_kind"]]
    slots = [(name, j) for name in names for j in range(OTLP_INSTRUMENTS[name]["series"])]
    points, sizes = [], []
    for number, doc in enumerate(batches, start=1):
        earlier = len(points)
        for m in otlp_scope(doc, number, settings):
            held = otlp_metric(number, m, settings)
            otlp_place(m["name"], held, slots, points)
            if points[-1][1] != OTLP_INSTRUMENTS[m["name"]]["series"] - 1 and number != len(batches):
                fail(f"{m['name']} in batch {number} closes before its last series")
        sizes.append(len(points) - earlier)
    if settings["formatting"] == "record-per-line" and (any(n != len(slots) for n in sizes[:-1]) or sizes[-1] > len(slots)):
        fail(f"the lines hold {sizes[:6]} points, and a line holds one collection of {len(slots)}")
    return points


def otlp_double(what, value, low=0.0, high=1e16):
    if type(value) not in (int, float) or not low <= value < high:
        fail(f"{what} is {value!r}, not a number from {low} up to {high}")
    return value


def otlp_count(what, value):
    if not isinstance(value, str) or not OTLP_DIGITS.fullmatch(value) or (len(value) > 1 and value[0] == "0"):
        fail(f"{what} is {value!r}, not a count written as text of digits")
    return int(value)


class OtlpPoint:
    """One point of a file of metrics, and what is asked of it.

    earlier is what the methods gave back for the same series a collection
    before: the number of a sum, or the count and the buckets of a histogram.
    """

    def __init__(self, number, name, collection, pt, settings):
        self.what, self.name, self.inst = f"point {number} ({name})", name, OTLP_INSTRUMENTS[name]
        self.collection, self.pt, self.settings = collection, pt, settings
        self.cumulative = (settings["temporality"] == "cumulative" or self.inst.get("updown")
                           or self.inst["member"] in ("gauge", "summary"))
        self.after = self.at = 0

    def rest(self):
        """The members that hold what was measured."""
        return [k for k in self.pt if k not in ("attributes", "startTimeUnixNano", "timeUnixNano")]

    def dated(self, start, step):
        """The point stands where its collection is, over the time it counts."""
        self.at = start + (otlp_tick(self.collection, self.settings) + 1) * step
        self.after = self.at - step
        if otlp_time(f"the time of {self.what}", self.pt.get("timeUnixNano")) != self.at:
            fail(f"{self.what} is dated {self.pt.get('timeUnixNano')}, and collection {self.collection + 1} "
                 f"at interval={self.settings['interval']} is at {self.at}")
        begun = otlp_time(f"the start of {self.what}", self.pt.get("startTimeUnixNano"))
        kind, due = ("cumulative", start) if self.cumulative else ("delta", self.after)
        if begun != due:
            fail(f"{self.what} starts at {begun}, and a {kind} point starts at {due}")

    def attributes(self, last):
        attrs = otlp_attributes(self.what, self.pt, last) if "attributes" in self.pt else {}
        if "attributes" not in self.pt and last:
            fail(f"{self.what} is the last point of the file and carries no {OTLP_PADDING} attribute")
        if list(attrs) not in [list(k) for k in self.inst["keys"]]:
            fail(f"{self.what} carries the attributes {list(attrs)}, not those of {self.name}")
        return attrs

    def measured(self, earlier):
        """What the point says, held against the point before it."""
        kind = self.inst["value"]
        if kind in ("double", "int"):
            return self.one_number("asDouble" if kind == "double" else "asInt", earlier)
        count, total = self.counted(earlier)
        if kind == "summary":
            return self.quantiles(count)
        return self.spread(kind == "histogram", count, total, earlier)

    def one_number(self, field, earlier):
        if self.rest() != [field]:
            fail(f"{self.what} carries {self.rest()}, not one {field}")
        share = self.name == "jvm.cpu.recent_utilization"
        if share and self.settings["non_finite"] == "true" and self.collection % 4 in (1, 3):
            self.not_finite()
            return earlier
        n = otlp_double(self.what, self.pt[field], 0.0001) if field == "asDouble" else otlp_count(self.what, self.pt[field])
        if share and not n < 1:
            fail(f"{self.what} says the process used {n} of one processor")
        if self.inst.get("monotonic") and self.cumulative and n < (earlier or 0):
            fail(f"{self.what} is {n}, below the {earlier} the counter had reached")
        return n

    def not_finite(self):
        """The values no JSON number holds, in turn."""
        want = "NaN"
        if self.collection % 4 == 3:
            want = "Infinity" if self.collection // 4 % 2 == 0 else "-Infinity"
        if self.pt["asDouble"] != want:
            fail(f"{self.what} reports {self.pt['asDouble']!r} in collection {self.collection + 1}, where non_finite=true reports {want!r}")

    def counted(self, earlier):
        """How many measurements the point holds, and their sum."""
        count = otlp_count(f"the count of {self.what}", self.pt.get("count"))
        total = otlp_double(f"the sum of {self.what}", self.pt.get("sum"), 0.0001)
        kind, most = ("cumulative", "any") if self.cumulative else ("delta", OTLP_MOST_MEASUREMENTS)
        if count < 1 or (not self.cumulative and count > OTLP_MOST_MEASUREMENTS):
            fail(f"{self.what} counts {count} measurements, and a {kind} point here counts 1 to {most}")
        if self.cumulative and earlier and count < earlier[0]:
            fail(f"{self.what} counts {count}, fewer than the {earlier[0]} the series had counted")
        return count, total

    def quantiles(self, count):
        if self.rest() != ["count", "sum", "quantileValues"]:
            fail(f"{self.what} carries {self.rest()}, not the count, the sum and the quantiles")
        qs = self.pt["quantileValues"]
        if [q.get("quantile") for q in qs] != OTLP_QUANTILES or any(list(q) != ["quantile", "value"] for q in qs):
            fail(f"{self.what} reports the quantiles {[q.get('quantile') for q in qs]}, not {OTLP_QUANTILES}")
        vals = [otlp_double(f"a quantile of {self.what}", q["value"], 0.001, 2.000001) for q in qs]
        if vals != sorted(vals):
            fail(f"{self.what} has quantile values {vals} that fall")
        return (count,)

    def spread(self, plain, count, total, earlier):
        """The least, the most and the buckets, which have to hold the count."""
        least = otlp_double(f"the least of {self.what}", self.pt.get("min"), 0.001, 2.000001)
        most = otlp_double(f"the most of {self.what}", self.pt.get("max"), least, 2.000001)
        if not count * least - 1e-6 <= total <= count * most + 1e-6:
            fail(f"{self.what} sums {total} over {count} measurements from {least} to {most}")
        buckets = self.histogram(earlier) if plain else self.exponential(least, most)
        if sum(buckets) != count:
            fail(f"the buckets of {self.what} hold {sum(buckets)} measurements and its count says {count}")
        if self.cumulative and plain and earlier and any(a < b for a, b in zip(buckets, earlier[1])):
            fail(f"a bucket of {self.what} holds fewer measurements than it held a collection before")
        return count, buckets

    def histogram(self, earlier):
        """The buckets of the bounds the HTTP conventions name."""
        want = ["count", "sum", "bucketCounts", "explicitBounds"] + (["exemplars"] if "exemplars" in self.pt else []) + ["min", "max"]
        if self.rest() != want or self.pt["explicitBounds"] != OTLP_REQUEST_BOUNDS:
            fail(f"{self.what} carries {self.rest()}, not {want} with the bounds the HTTP conventions name")
        buckets = [otlp_count(f"a bucket of {self.what}", c) for c in self.pt["bucketCounts"]]
        if len(buckets) != len(OTLP_REQUEST_BOUNDS) + 1:
            fail(f"{self.what} has {len(buckets)} buckets for {len(OTLP_REQUEST_BOUNDS)} bounds")
        since = [a - b for a, b in zip(buckets, earlier[1])] if self.cumulative and earlier else buckets
        self.exemplars([i for i, n in enumerate(since) if n])
        return buckets

    def exponential(self, least, most):
        """The buckets an exponential histogram counts in, from an offset on."""
        pt, want = self.pt, ["count", "sum", "scale", "positive", "negative", "min", "max"]
        if self.rest() != want or type(pt["scale"]) is not int or pt["scale"] != 3 or pt["negative"] != {}:
            fail(f"{self.what} carries {self.rest()} at scale {pt.get('scale')!r}, not {want} at scale 3 with nothing below nought")
        positive = pt["positive"]
        offset = positive.get("offset", 0)
        if list(positive) not in (["offset", "bucketCounts"], ["bucketCounts"]) or type(offset) is not int or offset == 0 and "offset" in positive:
            fail(f"{self.what} has the positive buckets {list(positive)}, not an offset left out at nought and the counts")
        buckets = [otlp_count(f"a bucket of {self.what}", c) for c in positive["bucketCounts"]]
        end = offset + len(buckets)
        if not buckets or buckets[0] == 0 or buckets[-1] == 0 or offset < -80 or end > 8:
            fail(f"{self.what} writes buckets {offset} to {end - 1}, which do not start and end with a count inside -80 to 7")
        if not 2 ** (offset / 8) < least * (1 + 1e-9) or not most <= 2 ** (end / 8) * (1 + 1e-9):
            fail(f"{self.what} measured from {least} to {most}, outside the buckets it writes")
        return buckets

    def exemplars(self, hit):
        """When exemplars is on, one exemplar for every bucket the collection
        measured in (hit) and none for any other, each dated inside its
        interval, in the order of the buckets."""
        if "exemplars" not in self.pt:
            if self.settings["exemplars"]:
                fail(f"{self.what} names no measurement, and exemplars=true asks it to")
            return
        if not self.settings["exemplars"]:
            fail(f"{self.what} names measurements, and exemplars=false asks for none")
        found = [self.exemplar(ex) for ex in self.pt["exemplars"]]
        if found != hit:
            fail(f"{self.what} names measurements in the buckets {found}, and its collection measured in {hit}")

    def exemplar(self, ex):
        """The bucket one named measurement falls in."""
        if list(ex) != ["timeUnixNano", "asDouble", "traceId", "spanId"]:
            fail(f"an exemplar of {self.what} has the members {list(ex)}, not the time, the value, the trace and the span")
        when = otlp_time(f"the time of an exemplar of {self.what}", ex["timeUnixNano"])
        if not self.after < when <= self.at:
            fail(f"an exemplar of {self.what} is dated {when}, outside the interval its collection covers")
        otlp_id(f"the trace of an exemplar of {self.what}", ex["traceId"], 32)
        otlp_id(f"the span of an exemplar of {self.what}", ex["spanId"], 16)
        v = otlp_double(f"the value of an exemplar of {self.what}", ex["asDouble"], 0.001, 2.000001)
        return next((i for i, b in enumerate(OTLP_REQUEST_BOUNDS) if v <= b), len(OTLP_REQUEST_BOUNDS))


def otlp_metrics(batches, settings, start, step):
    """Points dated by their collection, every series carrying the same
    attributes in every collection, and values that add up: a cumulative count
    never falls, the buckets of a histogram hold its count, a delta holds what
    one interval measured, and an exemplar sits in a bucket its collection
    counted."""
    points = otlp_metric_points(batches, settings)
    seen, before = {}, {}
    for number, (name, series, collection, pt) in enumerate(points, start=1):
        point, key = OtlpPoint(number, name, collection, pt, settings), (name, series)
        point.dated(start, step)
        attrs = point.attributes(number == len(points))
        if seen.setdefault(key, attrs) != attrs:
            fail(f"{point.what} carries other attributes than series {series + 1} of {name} carried before")
        before[key] = point.measured(before.get(key))
    return f"{len(points)} points in {points[-1][2] + 1} collections"


def otlp_settings(given):
    """What the file was ordered with, each setting held against the values it
    has, so a word this tool does not know is a refusal that names it."""
    settings = {
        "signal": given.get("signal", "traces"),
        "formatting": given.get("formatting", "record-per-line"),
        "start": given.get("start", "2026-08-01T12:00:00Z"),
        "status_mix": given.get("status_mix", "realistic"),
        "level_mix": given.get("level_mix", "realistic"),
        "trace_context": given.get("trace_context", "true") == "true",
        "metric_kind": given.get("metric_kind", "mixed"),
        "temporality": given.get("temporality", "cumulative"),
        "exemplars": given.get("exemplars", "false") == "true",
    }
    # The numbers are read against the ranges the format declares, so a word
    # or a nought handed to this check is a refusal that names the setting
    # rather than a traceback a guard would read as the checker falling over
    # (review of #230).
    for name, default, most in (("batch", "512", 1000), ("rate", "1", 1000000), ("depth", "3", 100), ("interval", "60", 86400)):
        told = given.get(name, default)
        if not OTLP_DIGITS.fullmatch(told) or not 1 <= int(told) <= most:
            fail(f"the otlp check was told {name}={told!r}, and {name} is a whole number from 1 to {most}")
        settings[name] = int(told)
    if settings["signal"] not in OTLP_NAMES:
        fail(f"the otlp check was told signal={settings['signal']!r}, which is not a kind of telemetry this tool writes")
    if settings["status_mix"] not in OTLP_STATUSES or settings["level_mix"] not in OTLP_LEVEL_MIXES:
        fail(f"the otlp check was told status_mix={settings['status_mix']!r} and level_mix={settings['level_mix']!r}, and one of them is not a mix this tool draws from")
    if settings["metric_kind"] not in OTLP_METRIC_KINDS or settings["temporality"] not in ("cumulative", "delta"):
        fail(f"the otlp check was told metric_kind={settings['metric_kind']!r} and temporality={settings['temporality']!r}, and one of them is not one this tool writes")
    for name, spellings in OTLP_PITFALLS.items():
        settings[name] = given.get(name, spellings[0])
        if settings[name] not in spellings:
            fail(f"the otlp check was told {name}={settings[name]!r}, and {name} is one of {', '.join(spellings)}")
    return settings


def otlp_decoded(data, settings):
    """The text of the file, past the byte order mark when bom asks for one."""
    bom = data.startswith(b"\xef\xbb\xbf")
    if bom != (settings["bom"] == "true"):
        fail(f"the file {'starts' if bom else 'does not start'} with a byte order mark, and bom={settings['bom']}")
    try:
        return data[3 if bom else 0:].decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")


def otlp_moment(told):
    """A moment as a recipe writes it, in nanoseconds since 1970."""
    import calendar
    import time

    try:
        return calendar.timegm(time.strptime(told, "%Y-%m-%dT%H:%M:%SZ")) * 10**9
    except ValueError:
        fail(f"the otlp check was told start={told!r}, which is not a moment written as 2026-08-01T12:00:00Z")


def otlp_past_the_empty_line(text, settings):
    """The rest of a file that opens with an envelope holding nothing."""
    top = OTLP_NAMES[settings["signal"]][0]
    empty = '{"%s":[]}\n' % (otlp_snake(top) if settings["key_case"] == "snake" else top)
    if settings["formatting"] != "record-per-line" or not text.startswith(empty):
        fail(f"empty_envelope=true and the file does not open with the line {empty.strip()}")
    return text[len(empty):]


def check_otlp(data, settings=None):
    """OTLP in its JSON encoding, made the way it was ordered.

    The Collector reads the same file in the reference tool beside this and is
    asked to write it back byte for byte. What only this layer asks, because
    it is told the settings: that the file is laid out as formatting says and
    no line is longer than the file receiver reads, that every batch but the
    last holds batch records, that the clock runs from start at rate, that the
    traces are depth spans deep with every child inside its parent, that a
    span is an error exactly when its response code says so, that the
    severities and the response codes come from the mix ordered, and that the
    padding attribute sits on the last record and on no other.

    Measured 2026-11-10 (docs/OTLP-2026-11-10.md section 3): the Collector
    reads an enum written as a name, keys in snake case and a span that ends
    before it starts, and drops a line it cannot read without a word. All of
    them are refused here.
    """
    settings = otlp_settings(settings or {})
    text = otlp_decoded(data, settings)
    start = otlp_moment(settings["start"])
    if settings["empty_envelope"] == "true":
        text = otlp_past_the_empty_line(text, settings)
    try:
        batches = otlp_canonical(otlp_batches(text, settings), settings)
    except RecursionError:
        # The JSON reader of Python goes deeper than the functions that write
        # and spell a batch again, which stop at a thousand levels (review of
        # #233).
        fail("a batch is nested deeper than this check follows")
    step = 10**9 // settings["rate"] if settings["signal"] != "metrics" else settings["interval"] * 10**9
    # The checks name the shapes this tool could get wrong. A shape nobody
    # thought of still has to come out as a refusal with a reason rather than
    # a Python traceback, because a crash also turns a guard red and proves
    # nothing (the lesson of check_geojson, review of #171).
    try:
        if settings["signal"] == "metrics":
            held = otlp_metrics(batches, settings, start, step)
        elif settings["signal"] == "traces":
            held = otlp_spans(otlp_records(batches, settings), settings, start, step)
        else:
            held = otlp_log_records(otlp_records(batches, settings), settings, start, step)
    except (TypeError, KeyError, IndexError, AttributeError, ValueError) as exc:
        fail(f"a record is not shaped the way this tool writes one: {type(exc).__name__}: {exc}")
    ok(f"{held}, {len(batches)} batches, laid out {settings['formatting']}")
