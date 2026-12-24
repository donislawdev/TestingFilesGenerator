"""The structural check of GeoJSON."""

from strictchecks.verdict import fail, ok


class GeoNumber(str):
    """A number exactly as the file wrote it, so its decimal places can be counted."""


GEOJSON_KINDS = ["Point", "LineString", "Polygon", "MultiPoint", "MultiLineString",
                 "MultiPolygon", "GeometryCollection"]
GEOJSON_PROPERTY_KEYS = ["name", "amount", "active", "retired", "tags", "address", "note"]


# The longest the closing note gets before spaces take the rest, measured
# against GDAL on 2026-10-07 (docs/GEOJSON-2026-10-07.md section 5).
GEOJSON_NOTE_CAP = 1 << 20


# With unlocated=some, every fifth feature has no place (the format's promise).
GEOJSON_UNLOCATED_EVERY = 5


# Four points and the first again.
GEOJSON_HOLE_POSITIONS = 5


def geo_dump(value, indent, depth=0):
    """The text a layout makes of a value - JSON.stringify(x, null, 2) indented,
    no whitespace at all otherwise - with numbers as the file wrote them."""
    if isinstance(value, GeoNumber):
        return str(value)
    if value is True or value is False:
        return "true" if value else "false"
    if value is None:
        return "null"
    if isinstance(value, str):
        import json
        return json.dumps(value)
    if isinstance(value, dict):
        items = [f'"{k}":' + (" " if indent else "") + geo_dump(v, indent, depth + 1) for k, v in value.items()]
        open_, close = "{", "}"
    else:
        items = [geo_dump(v, indent, depth + 1) for v in value]
        open_, close = "[", "]"
    if not indent:
        return open_ + ",".join(items) + close
    pad = "\n" + "  " * (depth + 1)
    return open_ + pad + ("," + pad).join(items) + "\n" + "  " * depth + close


def geo_layout(text, doc, layout):
    """The file against the text its layout makes of its own content.

    Returns how many spaces stand after the last feature - the one place a
    byte may be other than the rule says, and only once the note is full.
    """
    feats = doc["features"]
    if layout == "indented":
        expected, last = geo_dump(doc, True) + "\n", geo_dump(feats[-1], True, 2)
    elif layout == "minified":
        expected, last = geo_dump(doc, False), geo_dump(feats[-1], False)
    elif layout == "record-per-line":
        box = ',"bbox":' + geo_dump(doc["bbox"], False) if "bbox" in doc else ""
        expected = ('{"type":"FeatureCollection","features":[\n'
                    + ",\n".join(geo_dump(f, False) for f in feats) + "\n]" + box + "}\n")
        last = geo_dump(feats[-1], False)
    else:
        fail(f"the geojson check was told formatting={layout!r}, which is not a layout this tool writes")
    if text == expected:
        return 0
    cut = expected.rindex(last) + len(last)
    spaces = len(text) - len(expected)
    if (spaces <= 0 or not text.startswith(expected[:cut]) or not text.endswith(expected[cut:])
            or text[cut:cut + spaces].strip(" ")):
        at = next(i for i, (a, b) in enumerate(zip(text, expected)) if a != b) if text[:cut] != expected[:cut] else cut
        fail(f"the file is not laid out {layout}: it parts from the rule at byte {at}, "
             f"{text[max(0, at - 30):at + 30]!r}")
    return spaces


def geo_pieces(geom):
    """(what the piece is, its coordinates) for every part of a geometry."""
    kind = geom["type"]
    if kind == "GeometryCollection":
        members = geom["geometries"]
        if [m["type"] for m in members] != ["Point", "LineString", "Polygon"]:
            fail(f"a collection holds {[m['type'] for m in members]}, not a point, a line and a polygon")
        return [(m["type"], m["coordinates"]) for m in members]
    single = {"MultiPoint": "LineString", "MultiLineString": "LineString", "MultiPolygon": "Polygon"}
    if kind in ("MultiLineString", "MultiPolygon"):
        if len(geom["coordinates"]) != 2:
            fail(f"a {kind} has {len(geom['coordinates'])} parts, not two")
        return [(single[kind], c) for c in geom["coordinates"]]
    return [(single.get(kind, kind), geom["coordinates"])]


def geo_position(pos, places, dims):
    if len(pos) != dims:
        fail(f"a position has {len(pos)} numbers and {dims} were ordered")
    for i, n in enumerate(pos):
        if not isinstance(n, GeoNumber):
            fail(f"a position holds {n!r}, which is not a number")
        whole, dot, frac = n.lstrip("-").partition(".")
        if (dot != "") != (places > 0) or len(frac) != places:
            fail(f"{n} is not written with {places} decimal places")
        if n.startswith("-") and not (whole + frac).strip("0"):
            fail(f"{n} is a negative zero")
    lon, lat = float(pos[0]), float(pos[1])
    if not (-180 <= lon <= 180 and -85 <= lat <= 85):
        fail(f"the position {list(map(str, pos))} is outside longitude -180..180 or latitude -85..85")
    if dims == 3 and not -400 <= float(pos[2]) <= 8848:
        fail(f"the height {pos[2]} is outside -400..8848 metres")


def geo_crosses(run):
    return any(abs(float(a[0]) - float(b[0])) > 180 for a, b in zip(run, run[1:]))


def geo_unwrapped(xs):
    """Longitudes of one shape without the jumps the antimeridian puts in them."""
    out = xs[:1]
    for x in xs[1:]:
        while x - out[-1] > 180:
            x -= 360
        while x - out[-1] < -180:
            x += 360
        out.append(x)
    return out


def geo_ring(ring, settings, hole=False):
    """A ring: closed, wound the ordered way - and a hole the other way round."""
    if ring[0] != ring[-1]:
        fail(f"{'a hole' if hole else 'an outline'} does not end where it starts")
    xs = [float(p[0]) for p in ring]
    if settings["antimeridian"]:
        xs = geo_unwrapped(xs)
    ys = [float(p[1]) for p in ring]
    area = sum(xs[i] * ys[i + 1] - xs[i + 1] * ys[i] for i in range(len(ring) - 1)) / 2
    if (area > 0) != ((settings["winding"] == "rfc7946") != hole):
        fail(f"{'a hole' if hole else 'an outline'} runs {'counter-clockwise' if area > 0 else 'clockwise'} "
             f"and winding={settings['winding']} was ordered")


def geo_unlocated(number, settings):
    """Whether feature number has no place, by the rule unlocated promises."""
    return settings["unlocated"] == "all" or (
        settings["unlocated"] == "some" and number % GEOJSON_UNLOCATED_EVERY == 0)


def geo_id(number, feat, settings):
    """The id in the form ids orders: a JSON number, the text f<number>, or none."""
    form = settings["ids"]
    if form == "mixed":
        form = "string" if number % 2 == 0 else "number"
    if form == "none":
        return
    got = feat["id"]
    if form == "number" and not (type(got) is GeoNumber and got == str(number)):
        fail(f"feature {number} carries the id {got!r} and ids={settings['ids']} makes it the number {number}")
    if form == "string" and not (type(got) is str and got == f"f{number}"):
        fail(f"feature {number} carries the id {got!r} and ids={settings['ids']} makes it the text 'f{number}'")


def geo_feature(number, feat, settings, kinds):
    """One feature: its members, its id, its place or the lack of one, its shape.

    Returns whether it has a place, and the box its positions lie in, as drawn,
    when a bbox was ordered - worked out only then, because only then is it
    asked about."""
    if not isinstance(feat, dict):
        fail(f"feature {number} is {type(feat).__name__} rather than an object")
    unlocated = geo_unlocated(number, settings)
    keys = (["type"] + (["id"] if settings["ids"] != "none" else [])
            + (["bbox"] if settings["bbox"] and not unlocated else []) + ["geometry", "properties"])
    if list(feat) != keys or feat["type"] != "Feature":
        fail(f"feature {number} has the members {list(feat)}, not {keys}")
    geo_id(number, feat, settings)
    # properties may be null in RFC 7946 and this tool never writes it so.
    if not isinstance(feat["properties"], dict):
        fail(f"feature {number} has properties of {type(feat['properties']).__name__} - this tool writes an object")
    props = feat["properties"]
    if list(props) != GEOJSON_PROPERTY_KEYS:
        fail(f"feature {number} has the properties {list(props)}, not {GEOJSON_PROPERTY_KEYS}")
    # Every value type JSON has, one each - the format document's promise, not
    # whatever the generator happens to write.
    types = [type(props[k]) for k in GEOJSON_PROPERTY_KEYS]
    if types != [str, GeoNumber, bool, type(None), list, dict, str]:
        fail(f"feature {number} has properties of the types {[t.__name__ for t in types]}")
    if unlocated:
        if feat["geometry"] is not None:
            fail(f"feature {number} has a geometry and unlocated={settings['unlocated']} leaves it without one")
        return False, None
    if not isinstance(feat["geometry"], dict):
        fail(f"feature {number} has a geometry of {type(feat['geometry']).__name__} - "
             f"unlocated={settings['unlocated']} gives it a place")
    want = kinds[(number - 1) % len(kinds)]
    if feat["geometry"]["type"] != want:
        fail(f"feature {number} is a {feat['geometry']['type']} and geometry={settings['geometry']} makes it a {want}")
    geo_shape(number, feat["geometry"], settings)
    if not settings["bbox"]:
        return True, None
    lo, hi = geo_extent(feat["geometry"], settings)
    geo_bbox(f"feature {number}", feat["bbox"], lo, hi, settings["precision"])
    return True, (lo, hi)


def geo_run(number, piece, run, hole, first, settings):
    """One run of positions, a ring, a line or a point: its count, places,
    edges, crossing and winding."""
    n = settings["vertices"]
    count = GEOJSON_HOLE_POSITIONS if hole else {"Point": 1, "LineString": n, "Polygon": n + 1}[piece]
    if len(run) != count:
        fail(f"feature {number}: a {'hole' if hole else piece + ' piece'} has {len(run)} positions "
             f"and {count} were ordered")
    for pos in run:
        geo_position(pos, settings["precision"], 3 if settings["altitude"] else 2)
    geo_edges(number, run, first, settings["precision"])
    # A hole crosses the antimeridian when it happens to lie across it,
    # so only lines and outlines answer for the setting.
    if piece != "Point" and not hole and geo_crosses(run) != settings["antimeridian"]:
        fail(f"feature {number}: a {piece} {'crosses' if geo_crosses(run) else 'does not cross'} "
             f"the antimeridian and antimeridian={str(settings['antimeridian']).lower()} was ordered")
    if piece == "Polygon":
        geo_ring(run, settings, hole)


def geo_shape(number, geom, settings):
    """The pieces of a geometry, each run of positions in them the way it was ordered."""
    holes = settings["holes"]
    first = geo_anchor(geom, settings)
    for piece, coords in geo_pieces(geom):
        runs = {"Point": [[coords]], "LineString": [coords], "Polygon": coords}[piece]
        # An outline and exactly the holes ordered - with no rings at all the
        # loop below would have nothing to check and a polygon of none would pass.
        if piece == "Polygon" and len(runs) != 1 + holes:
            fail(f"feature {number}: a polygon has {len(runs)} rings and holes={holes} makes it {1 + holes}")
        for i, run in enumerate(runs):
            geo_run(number, piece, run, piece == "Polygon" and i > 0, first, settings)


def geo_steps(n):
    """A number as the file wrote it, in steps of its last decimal place."""
    return int(n.replace(".", ""))


def geo_text(v, places):
    """A count of steps written back with places decimals, as the format writes numbers."""
    sign, v = ("-" if v < 0 else ""), abs(v)
    if places == 0:
        return f"{sign}{v}"
    scale = 10 ** places
    return f"{sign}{v // scale}.{v % scale:0{places}d}"


def geo_anchor(geom, settings):
    """Where the turn of the globe a shape was drawn in starts, in steps - or None
    when nothing was wrapped.

    Across the antimeridian a shape is drawn as one piece, its longitudes running
    on past 180, and only written wrapped. Every line and outline starts at its
    left end, short of 180 and so written as drawn, and the rest of the shape lies
    within a turn of the globe to its east. A shape of points alone lies beside
    180, so its turn starts at 0. Without the setting nothing is wrapped.
    """
    if not settings["antimeridian"]:
        return None
    pieces = geo_pieces(geom)
    starts = [coords[0] if piece == "LineString" else coords[0][0] for piece, coords in pieces if piece != "Point"]
    return geo_steps(starts[0][0]) if starts else 0


def geo_lon(v, first, places):
    """A longitude as written, in steps, put back in the turn the shape was drawn in."""
    x = geo_steps(v)
    return x if first is None else first + (x - first) % (360 * 10 ** places)


def geo_edges(number, run, first, places):
    """Every edge of a run spans less than half the globe, as drawn.

    An edge of half the globe or more reads to a reader that draws edges on the
    sphere as the short way round the other side - a crossing of the antimeridian
    nobody ordered, or one that was ordered going the wrong way. Walked a pair
    at a time, so no copy of the run is kept (review of #172)."""
    half, before = 180 * 10 ** places, None
    for p in run:
        x = geo_lon(p[0], first, places)
        if before is not None and abs(x - before) >= half:
            fail(f"feature {number}: an edge spans {geo_text(abs(x - before), places)} degrees of longitude, "
                 f"and every edge this tool draws spans less than half the globe")
        before = x


def geo_extent(geom, settings):
    """The box a geometry's positions lie in, in steps, with the longitudes as
    they were drawn - a running minimum and maximum rather than a copy of every
    position, and asked for only when a bbox was ordered (review of #172).

    Not a memory bound: the parsed document and the text its layout is rebuilt
    into are what the check holds at its peak - 638 MiB for a 40 MiB file of
    outlines of 200 000 points and 20 000 holes, measured 2026-10-07 the same
    with the copy and without it."""
    first, places = geo_anchor(geom, settings), settings["precision"]
    lo = hi = None
    for piece, coords in geo_pieces(geom):
        for run in {"Point": [[coords]], "LineString": [coords], "Polygon": coords}[piece]:
            for pos in run:
                p = [geo_lon(pos[0], first, places)] + [geo_steps(v) for v in pos[1:]]
                lo = p if lo is None else [min(a, b) for a, b in zip(lo, p)]
                hi = p if hi is None else [max(a, b) for a, b in zip(hi, p)]
    return lo, hi


def geo_bbox(where, got, lo, hi, places):
    """A bbox against the box its positions lie in: south-west corner then
    north-east, a west edge greater than the east one across the antimeridian,
    and -180 to 180 when the shapes reach all the way round (RFC 7946 5.2, 5.3)."""
    half = 180 * 10 ** places
    west, east = (lo[0] - 2 * half if lo[0] > half else lo[0]), (hi[0] - 2 * half if hi[0] > half else hi[0])
    if hi[0] - lo[0] >= 2 * half:
        west, east = -half, half
    want = [geo_text(v, places) for v in [west] + lo[1:] + [east] + hi[1:]]
    if not isinstance(got, list) or [type(v) for v in got] != [GeoNumber] * len(got) or list(got) != want:
        fail(f"{where} has the bbox {got!r} and its positions lie in {want}")


def check_geojson(data, settings=None):
    """A FeatureCollection to RFC 7946, made the way it was ordered.

    Parsing is CPython's json, and GDAL reads the same file in the reference
    tool beside this. What only this layer asks: that every number carries the
    decimal places ordered, that every outline is closed and wound the way
    winding says and every hole the other way - with longitudes unwrapped where
    antimeridian says the shape crosses, because read flat such an outline is
    wound the other way and crosses itself (measured 2026-10-07) - that the
    kinds take turns as geometry says and unlocated takes the place of the
    features it names, that the ids run 1..N in the type ids orders, that every
    bbox is the box its positions lie in, and that the file is byte for byte
    the text its layout makes of its own content.

    Measured 2026-10-07: GDAL takes a feature with no geometry member and a
    latitude of 120 without a word, and ignores bbox altogether - a box around
    another place and one of three numbers both opened without a word. All of
    them are refused here.
    """
    import json

    given = settings or {}
    settings = {
        "geometry": given.get("geometry", "mixed"),
        "formatting": given.get("formatting", "record-per-line"),
        "precision": int(given.get("precision", "6")),
        "altitude": given.get("altitude", "false") == "true",
        "vertices": int(given.get("vertices", "8")),
        "holes": int(given.get("holes", "0")),
        "winding": given.get("winding", "rfc7946"),
        "antimeridian": given.get("antimeridian", "false") == "true",
        "unlocated": given.get("unlocated", "none"),
        "ids": given.get("ids", "number"),
        "bbox": given.get("bbox", "false") == "true",
    }
    if data.startswith(b"\xef\xbb\xbf"):
        fail("the file starts with a byte order mark")
    try:
        text = data.decode("utf-8")
        doc = json.loads(text, parse_int=GeoNumber, parse_float=GeoNumber)
    except (UnicodeDecodeError, ValueError) as exc:
        fail(f"not valid UTF-8 JSON: {exc}")
    if not isinstance(doc, dict) or list(doc)[:2] != ["type", "features"] or doc["type"] != "FeatureCollection":
        fail("the root is not a FeatureCollection with its type and its features")
    feats = doc["features"]
    if not isinstance(feats, list) or not feats:
        fail(f"the features member is {type(feats).__name__} with nothing in it rather than an array of features")
    kinds = GEOJSON_KINDS if settings["geometry"] == "mixed" else [
        next(k for k in GEOJSON_KINDS if k.lower() == settings["geometry"])]
    # The checks above name the shapes this tool could get wrong. A shape
    # nobody thought of - a number where an array goes, deep inside - still has
    # to come out as a refusal with a reason rather than a Python traceback,
    # because a crash also turns a guard red and proves nothing (review of #171).
    try:
        found = [geo_feature(number, feat, settings, kinds) for number, feat in enumerate(feats, start=1)]
        located = sum(1 for placed, _ in found if placed)
        geo_collection_box(doc, [box for _, box in found if box], located, settings)
    except (TypeError, KeyError, IndexError, AttributeError, ValueError) as exc:
        fail(f"a feature is not shaped the way this tool writes one: {type(exc).__name__}: {exc}")
    spaces = geo_layout(text, doc, settings["formatting"])
    note = len(feats[-1]["properties"]["note"])
    if note > GEOJSON_NOTE_CAP or (spaces and note != GEOJSON_NOTE_CAP):
        fail(f"the last note is {note} B with {spaces} spaces after the feature - "
             f"spaces may only follow a note of exactly {GEOJSON_NOTE_CAP} B")
    ok(f"{len(feats)} features, {located} with a place, {settings['geometry']}, {spaces} trailing spaces, "
       f"collection box {geo_box_shape(doc)}")


def geo_box_shape(doc):
    """What the collection's bbox is, said so a guard can ask that a file reached
    the state it exists to check: none, plain, crossing the antimeridian, or the
    whole way round."""
    if "bbox" not in doc:
        return "none"
    box = [float(v) for v in doc["bbox"]]
    west, east = box[0], box[len(box) // 2]
    if (west, east) == (-180, 180):
        return "round"
    return "crossing" if west > east else "plain"


def geo_collection_box(doc, boxes, located, settings):
    """The root's members after its features: a bbox taking in every feature
    with a place when one was ordered and any feature has one, and nothing else."""
    want = ["type", "features"] + (["bbox"] if settings["bbox"] and located else [])
    if list(doc) != want:
        fail(f"the collection has the members {list(doc)}, not {want}")
    if "bbox" in want:
        lo = [min(b[0][i] for b in boxes) for i in range(len(boxes[0][0]))]
        hi = [max(b[1][i] for b in boxes) for i in range(len(boxes[0][1]))]
        geo_bbox("the collection", doc["bbox"], lo, hi, settings["precision"])
