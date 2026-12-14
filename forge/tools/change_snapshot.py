# card: B13
"""One stdin boundary for the optional change tools. Validate shape, never resolve or repair links."""
import json
import re
import sys

import ratchets

MAX_BYTES = 1 << 20
ID = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}")
BAD_TEXT = re.compile(r"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f\ud800-\udfff]")
LINKS = {"requirements": (), "plan": ("requirements",), "checks": ("requirements", "plan")}


class SnapshotError(ValueError):
    """Only fixed reason codes cross the CLI boundary, not the offending input."""

    def __init__(self, code):
        super().__init__(code)
        self.code = code


def _object(pairs, max_fields):
    # Neither a snapshot nor a check has more than four fields. Bound the duplicate scan first.
    if len(pairs) > max_fields:
        raise ValueError("outside input width")
    return ratchets.one_object(pairs)


def _check_depth(text, max_depth):
    # The deepest input is delta -> snapshot -> checks -> check -> link array.
    # Reject deeper JSON before Python's version-dependent decoder recursion limit.
    depth, quoted = 0, False
    for token in re.finditer(r'\\.|"|[\[\]{}]', text, re.DOTALL):
        symbol = token[0]
        if symbol == '"':
            quoted = not quoted
        elif not quoted:
            depth += 1 if symbol in ("{", "[") else -1
            if not 0 <= depth <= max_depth:
                raise ValueError("outside input depth")


def read_json(stream, *, max_bytes=MAX_BYTES, max_depth=5, max_fields=4):
    try:
        raw = stream.read(max_bytes + 1)
    except OSError:
        raise SnapshotError("input_unreadable") from None
    if len(raw) > max_bytes:
        raise SnapshotError("input_too_large")
    if not raw.strip():
        raise SnapshotError("missing_input")
    try:
        text = raw.decode("utf-8")
        _check_depth(text, max_depth)
        return json.loads(text, object_pairs_hook=lambda pairs: _object(pairs, max_fields), parse_constant=ratchets.no_constant)
    except (ValueError, RecursionError):
        raise SnapshotError("invalid_json") from None


def _require(condition):
    if not condition:
        raise SnapshotError("invalid_snapshot")


def valid_id(value, max_length=128):
    """An opaque, bounded label only, never a path or a command."""
    return isinstance(value, str) and len(value) <= max_length and ID.fullmatch(value) is not None


def _unique(key, seen, code):
    _require(valid_id(key))
    if key in seen:
        raise SnapshotError(code)
    seen.add(key)


def _row(row, section, seen):
    _require(isinstance(row, dict))
    links = LINKS[section]
    fields = {"id", "text", *links}
    if section == "requirements":
        row = {"invariant": False, **row}
        fields.add("invariant")
        _require(isinstance(row["invariant"], bool))
    _require(row.keys() == fields)
    _unique(row["id"], seen, "duplicate_id")
    text = row["text"]
    _require(isinstance(text, str) and not BAD_TEXT.search(text))
    _require(any(c.isprintable() and not c.isspace() for c in text))
    for field in links:
        _require(isinstance(row[field], list))
        refs = set()
        for key in row[field]:
            _unique(key, refs, "duplicate_reference")
    return row


def parse_snapshot(value):
    if value is None:
        raise SnapshotError("missing_input")
    _require(isinstance(value, dict) and value.keys() == {"schema", *LINKS})
    if value["schema"] != "forge-change/1":
        raise SnapshotError("unsupported_schema")
    snapshot = {"schema": value["schema"]}
    for section in LINKS:
        _require(isinstance(value[section], list))
        seen = set()
        snapshot[section] = [_row(row, section, seen) for row in value[section]]
    return snapshot


def run(analyze):
    if sys.argv[1:] == ["--help"]:
        print(analyze.__doc__)
        return 0
    try:
        if sys.argv[1:]:
            raise SnapshotError("invalid_arguments")
        if sys.stdin is None:
            raise SnapshotError("missing_input")
        result = analyze(read_json(sys.stdin.buffer))
    except SnapshotError as exc:
        print(json.dumps({"status": "unknown", "reason": exc.code}))
        return 2
    print(json.dumps(result, sort_keys=True))
    return 0
