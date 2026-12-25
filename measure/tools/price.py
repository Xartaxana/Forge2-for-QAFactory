# card: B4
"""Price is a forge metric (B4, revised by B12): tokens x dated rate row per model, checked against the harness figure.

price.py add-rate --model M --in N --out N --currency C --tariff-date D --source S [--cache-read N] [--cache-write N]
          [--cache-write-1h N] [--off-peak N] [--basis list_price] [--speed fast] [--prompt-over N]   (the ONE writer, append-only)
price.py ship [--check]          the ONE writer of factory/data/rates.yaml, {"rows": [...]} of measure/rates.yaml; --check: red when it differs
price.py check --base <ref>      every rate row at <ref> is byte-identical at head (CI job `rates`)
price.py --run <folder> [--at D]  price per agent, stage, story (factory journal.jsonl copy) and per run row; no --at: the tariff of today
Never an invented rate: no row -> `unmeasured`, never 0, never a partial total."""
import argparse
import datetime
import json
import math
import os
import re
import sys
from decimal import Decimal, localcontext

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
RATES = os.path.join(ROOT, "measure", "rates.yaml")
SHIPPED = os.path.join(ROOT, "factory", "data", "rates.yaml")  # the package's copy, written only by `ship` (N7b)
KINDS = ("in", "out", "cache_read", "cache_write", "cache_write_1h")
FIGURES = KINDS + ("off_peak",)  # the row's keys read as raw digits; off_peak: the share of the price charged off peak
UNCHECKED = "unchecked -- one source"
# ONE mask for the writer and the reader (D-3 N1): digits, optional .digits, at most 12 before the point and 12 after; `.5`, `+3`, `1E-1`, NaN,
# a Unicode digit are outside it, and 10^12 x 10^12 tokens keeps the price finite (N3)
NUMBER = re.compile(r"\d{1,12}(\.\d{1,12})?", re.ASCII)
MAX_TOKENS = 10**12  # N2: a count above it is unmeasured
DATE = re.compile(r"\d{4}-\d{2}-\d{2}", re.ASCII)  # `2026-6-1` sorts after `2026-07-01` as text: the wrong row priced (t-2105 F10)
sys.path.insert(0, os.path.join(ROOT, "forge", "tools"))
import journal  # noqa: E402  (append_bytes: the one line-feed-before-append helper, t-2105 N4)
import ratchets  # noqa: E402  (base_of, git, Refuse: one base resolution for every forge tool, t-2105 F5)


def day(text):
    """The date of a YYYY-MM-DD text, or None: only this form, and only a real date, is compared (F10)."""
    try:
        return datetime.date.fromisoformat(text) if isinstance(text, str) and DATE.fullmatch(text) else None
    except ValueError:  # 2026-02-30
        return None


def figure(v):
    if not isinstance(v, (int, float)) or isinstance(v, bool):
        return False
    try:
        return math.isfinite(v)
    except OverflowError:
        return False


def positive(v):
    return isinstance(v, int) and not isinstance(v, bool) and v > 0


def row_why(row):
    """Why a hand-edited row cannot be read, or None; every field a reader uses is checked here, never a traceback (F10, F11)."""
    if not isinstance(row, dict):
        return "not an object"
    missing = [k for k in ("model", "currency", "tariff_date") if k not in row]
    if missing:
        return "rate row lacks " + ", ".join(missing)
    if day(row["tariff_date"]) is None:
        return "tariff_date %r is not a date YYYY-MM-DD" % (row["tariff_date"],)
    if not all(isinstance(row.get(k, ""), str) for k in ("model", "currency", "speed")):
        return "model, currency and speed are text"
    if "prompt_over" in row and not positive(row["prompt_over"]):
        return "prompt_over %r is not a positive integer" % (row["prompt_over"],)
    if "off_peak" in row and not 0 < Decimal(row["off_peak"]) < 1:  # parse_row has checked the digits
        return "off_peak %s is not above 0 and below 1" % row["off_peak"]
    return None


class Raw(str):
    """The raw text of one JSON number, as the parser saw it (D-3 N1)."""


def parse_row(text):
    """A rate row's JSON with each number kept as raw text; ValueError names why it is not a rate row (D-3 N1). The strict
    form (a duplicate key, NaN) is ratchets' own: the one copy (t-9141 finding 1, job clone)."""
    row = json.loads(text, parse_float=Raw, parse_int=Raw, parse_constant=ratchets.no_constant, object_pairs_hook=ratchets.one_object)
    for k in (k for k in FIGURES if isinstance(row, dict) and k in row):
        if not isinstance(row[k], Raw) or not NUMBER.fullmatch(row[k]):
            raise ValueError("rate %s %r is not digits with optional .digits, at most 12 each side" % (k, row[k]))
    if isinstance(row, dict):  # a number outside the rate keys (prompt_over) is read as the parser would have read it
        row.update({k: float(v) if re.search("[.eE]", v) else int(v) for k, v in row.items() if isinstance(v, Raw) and k not in FIGURES})
    return row


def row_line(line):
    """The one rule for 'this line is a rate row': not blank, not a comment, indented or not. read_rows and check both call it
    (review t-10652LOQ F5: check kept a comment indented at base as a removed row, read_rows skipped it)."""
    return bool(line.strip()) and not line.lstrip().startswith("#")


def utf8(data, name):
    """The text of a data file's bytes; bytes that are not UTF-8 are a refusal naming the file, never a traceback."""
    try:
        return data.decode("utf-8")
    except UnicodeDecodeError as exc:
        raise ratchets.Refuse("%s: not UTF-8 text (%s)" % (name, exc))


def file_lines(path):
    with open(path, "rb") as f:
        return utf8(f.read(), path).splitlines()


def read_rows(path):
    """Rows with each rate as Decimal of its raw text and `_d`, the digits written after the point (the tolerance is computed from them)."""
    if not os.path.isfile(path):
        return None
    rows = []
    for n, line in enumerate(file_lines(path), 1):
        if not row_line(line):
            continue
        try:
            row = parse_row(line.strip()[1:])  # `- {JSON object}`: JSON syntax, valid YAML, no PyYAML
        except ValueError as exc:
            raise ratchets.Refuse("%s:%d: not a rate row (%s)" % (path, n, exc))
        why = row_why(row)
        if why:
            raise ratchets.Refuse("%s:%d: %s" % (path, n, why))
        row["_text"] = line.strip()[1:].strip()  # the row's own JSON text: `shipped` copies it, so it has no grammar of its own
        row["_date"] = day(row["tariff_date"])
        row["_d"] = {k: len(row[k].partition(".")[2]) for k in KINDS if k in row}
        row.update({k: Decimal(row[k]) for k in KINDS if k in row})
        rows.append(row)
    return rows


def row_id(model, speed, over):
    return model + ("@" + speed if speed != "standard" else "") + (">%d" % over if over else "")


def row_key(r):
    return row_id(r["model"], r.get("speed", "standard"), r.get("prompt_over"))


def bucket(model, speed="standard", prompt_tokens=0, path=RATES):
    """The id of the rate bucket one usage belongs to; exact model match, the tier by the rows' own prompt_over."""
    speed = speed or "standard"
    # thresholds of the model whatever the speed: a fast long prompt with no fast tier row is unknown, never the short rate (F4)
    overs = sorted({r["prompt_over"] for r in read_rows(path) or [] if r["model"] == model and r.get("prompt_over")})
    hit = [t for t in overs if prompt_tokens > t]
    return row_id(model, speed, hit[-1] if hit else None)


def pick(rows, key, at):
    """The latest row of the key not after `at`; with none, the earliest: a row's date is the day its page was read."""
    own = [r for r in rows if row_key(r) == key]
    ok = [r for r in own if at is None or r["_date"] <= at]
    return max(ok, key=lambda r: r["_date"]) if ok else min(own, key=lambda r: r["_date"], default=None)


def at_day(at):
    """--at, or compute's at: None is today (a row dated ahead never prices it), else a YYYY-MM-DD date; any other text is refused, never compared as text (F10)."""
    if at is None:
        return datetime.date.today()
    if day(at) is None:
        raise ratchets.Refuse("--at %r is not a date YYYY-MM-DD" % (at,))
    return day(at)


def unmeasured(why):
    return {"price": "unmeasured: " + why}


def token_why(key, tok):
    """Why one bucket's tokens cannot be priced, or None. An unknown field is never read as zero (AR-27, AR-28)."""
    if not isinstance(key, str):
        return "no model named"
    tok = tok if isinstance(tok, dict) else {}
    for k in tok:
        if k not in KINDS:
            return "unknown token field %s of %s" % (k, key)
    for k in KINDS:
        v = tok.get(k)
        if k not in tok and k != "cache_write_1h" or k in tok and not (isinstance(v, int) and not isinstance(v, bool) and v >= 0):
            return "token field %s of %s" % (k, key)
        if v is not None and k in tok and v > MAX_TOKENS:  # N2
            return "token field %s of %s is over %d" % (k, key, MAX_TOKENS)
    return None


def compute(tokens_by_model, harness_cost=None, at=None, path=RATES):
    """tokens_by_model: {bucket id (a model id for plain use): {in, out, cache_read, cache_write[, cache_write_1h]}}.
    cache_write = 5-minute writes ONLY; 1-hour writes go in cache_write_1h (a total in cache_write would price them twice).
    harness_cost: number or {amount, currency}; anything else is no figure. Returns price | from/to, currency, rate_rows, agree, finding."""
    at = at_day(at)
    rows = read_rows(path)
    if rows is None:
        return unmeasured("no rates file")
    if not isinstance(tokens_by_model, dict) or not tokens_by_model:
        return unmeasured("no tokens")
    used, total, tol = {}, Decimal(0), Decimal(0)
    for key, tok in tokens_by_model.items():
        if str(key).startswith("mixed:"):  # a total reported for several models: one rate never prices another's tokens
            return unmeasured("mixed models")
        why = token_why(key, tok)
        if why:
            return unmeasured(why)
        row = pick(rows, key, at)
        if row is None:
            return unmeasured("no rate for " + key)
        if "off_peak" in row:  # no clock here: forge measures no such run
            return unmeasured("no single rate for %s: its price depends on the hour" % key)
        for k in KINDS:
            n = tok.get(k)
            if not n:
                continue
            if row.get(k) is None:
                return unmeasured("no rate for %s (%s)" % (key, k))
            with localcontext() as ctx:  # 12+12 digits x 10^12 tokens is past the default 28: no rounding in the sum (N1)
                ctx.prec = 100
                total += row[k] * n / 10**6
                tol += Decimal(n) / 10**6 * Decimal("0.5") * Decimal(10) ** -row["_d"].get(k, 0)
        used[key] = row
    cur = {r["currency"] for r in used.values()}
    if len(cur) > 1:
        return unmeasured("refused, mixed currency in " + ", ".join("%s(%s)" % (k, r["currency"]) for k, r in used.items()))
    out = {"currency": cur.pop(), "rate_rows": {k: str(r["tariff_date"]) for k, r in used.items()}}
    h = harness_cost if isinstance(harness_cost, dict) else {"amount": harness_cost, "currency": out["currency"]}
    amount = h.get("amount")
    if not figure(amount):  # `unmeasured: <why>` is no figure (F2)
        return dict(out, price=float(total), agree="one source", label=UNCHECKED)
    if h.get("currency") != out["currency"]:
        return dict(out, price=float(total), agree="not comparable: currency",
                    finding="harness_cost in %s, rates in %s" % (h.get("currency"), out["currency"]))
    if abs(total - Decimal(str(h["amount"]))) <= tol:
        return dict(out, price=float(total), agree="yes")
    lo, hi = sorted((float(total), float(h["amount"])))
    return dict(out, agree="no", **{"from": lo, "to": hi},
                finding="tokens x rate %s vs harness %s over %s" % (float(total), h["amount"], ", ".join(used)))


def show(res):
    """Every printed price names its tariff date; a disagreement prints the range, never one figure."""
    if "rate_rows" not in res:
        return res["price"]
    dates = sorted(set(res["rate_rows"].values()))
    d = "tariff " + (dates[0] if len(dates) == 1 else dates[0] + ".." + dates[-1])
    amount = "from %s to %s" % (res["from"], res["to"]) if "from" in res else str(res["price"])
    return "%s %s (%s; %s)" % (amount, res["currency"], d, res.get("label") or "agree: " + res["agree"])


def shipped(path=RATES):
    """The package copy of the rate rows: each row's own JSON text, so no rate is re-rendered; the top-level key `rows` only,
    since the Go reader (local.DecodeJSON) refuses any other key (re-review t-10576LOQ N4)."""
    got = read_rows(path)
    if got is None:
        raise ratchets.Refuse("no rates file: " + path)
    rows = [r["_text"] for r in got]
    return '{"rows": [\n' + ",\n".join(rows) + ("\n" if rows else "") + "]}\n"


def ship(path=RATES, out=SHIPPED, check_only=False):
    """Write `out` from `path`, or with check_only name the difference: [] when the bytes agree."""
    want = shipped(path).encode("utf-8")
    have = open(out, "rb").read() if os.path.isfile(out) else None
    if check_only:
        return [] if have == want else ["%s %s the rate rows of %s; run `price.py ship`" % (out, "is absent, not" if have is None else "differs from", path)]
    if have != want:
        os.makedirs(os.path.dirname(out), exist_ok=True)
        with open(out, "wb") as f:
            f.write(want)
    return []


def add_rate(a, path=RATES, out=None):
    """The one writer: a field its reader would misread is refused before anything is written (F1, F10), by Refuse (F14)."""
    parts = {'"model"': json.dumps(a.model)}
    for k in FIGURES:
        v = getattr(a, k)
        if v is not None:
            if not NUMBER.fullmatch(v):  # F1: refuse before anything is written
                raise ratchets.Refuse("--%s %r is not a plain decimal (digits, optional .digits)" % (k.replace("_", "-"), v))
            parts['"%s"' % k] = v
    parts.update({'"currency"': json.dumps(a.currency), '"tariff_date"': json.dumps(a.tariff_date),
                  '"source"': json.dumps(a.source), '"basis"': json.dumps(a.basis)})
    if a.speed:
        parts['"speed"'] = json.dumps(a.speed)
    if a.prompt_over is not None:
        parts['"prompt_over"'] = str(a.prompt_over)
    line = "- {" + ", ".join("%s: %s" % kv for kv in parts.items()) + "}\n"
    try:
        row = parse_row(line[1:])
    except ValueError as exc:
        raise ratchets.Refuse("not a rate row: %s" % exc) from exc
    why = row_why(row)
    if why:
        raise ratchets.Refuse(why)
    key, tariff_day = row_key(row), day(row["tariff_date"])
    if any(row_key(r) == key and r["_date"] == tariff_day for r in read_rows(path) or ()):
        raise ratchets.Refuse("a row for %s with tariff_date %s exists; rows are never edited" % (key, a.tariff_date))
    journal.append_bytes(path, line.encode("utf-8"))  # N4: a missing last line feed is written first, never two rows on one line
    if out:
        ship(path, out)  # one road: the package copy follows the one list at once


def check(base, path=RATES, out=print):
    """Rate rows at base missing from head. A base that is no commit is a refusal; no file at the base is `born`."""
    cwd = os.path.dirname(path)
    commit = ratchets.base_of(cwd, base)
    if commit is None:
        raise ratchets.Refuse("no base given")
    shown = ratchets.git(cwd, "show", "%s:./%s" % (commit, os.path.basename(path)))
    if shown.returncode:
        out("born: %s holds no %s, nothing to protect" % (commit[:12], os.path.basename(path)))
        return []
    head = file_lines(path) if os.path.isfile(path) else []  # rates.yaml deleted at head: every base row is named as removed, red (F12)
    return [x for x in utf8(shown.stdout, "%s at %s" % (path, commit[:12])).splitlines() if row_line(x) and x not in head]


def add_event(groups, e):
    """One launch event into the three groups; a token field that is no count makes its total None (unmeasured, F6);
    a field outside KINDS is carried as None under its own name, so compute names it, never drops it (F11)."""
    tokens = e.get("tokens") if isinstance(e.get("tokens"), dict) else {}
    for g in groups:
        tot = groups[g].setdefault(e.get(g), {}).setdefault(e.get("model"), dict.fromkeys(KINDS, 0))
        tot.update(dict.fromkeys(set(tokens) - set(KINDS)))
        for k in KINDS:
            v = tokens.get(k, 0 if k == "cache_write_1h" else None)
            ok = isinstance(v, int) and not isinstance(v, bool) and v >= 0
            tot[k] = tot[k] + v if ok and tot[k] is not None else None


def objects(path, skip_blank):
    """The JSON objects of a jsonl store; a torn or non-object line is a refusal naming file:line, never a traceback (F11)."""
    for n, line in enumerate(file_lines(path), 1):
        if skip_blank and not line.strip():
            continue
        try:
            obj = json.loads(line)
        except ValueError:
            obj = None
        if not isinstance(obj, dict):
            raise ratchets.Refuse("%s:%d: not a %s line" % (path, n, os.path.basename(path)))
        yield n, obj


def journal_launches(path):
    """Only launch records become group keys; other events carry their own data."""
    for number, event in objects(path, skip_blank=True):
        if event.get("event") != "launch":
            continue
        if any(isinstance(event.get(key), (list, dict)) for key in ("agent", "stage", "story", "model")):
            raise ratchets.Refuse("%s:%d: invalid launch group key" % (path, number))
        yield event


def journal_groups(folder):
    """Launch events of the factory story journal copied into the run folder, tokens per model per group."""
    groups = {"agent": {}, "stage": {}, "story": {}}
    for dirpath, _, names in os.walk(folder):
        for n in (n for n in names if n == "journal.jsonl"):
            for e in journal_launches(os.path.join(dirpath, n)):
                add_event(groups, e)
    return groups


def run_report(folder, at=None, path=RATES):
    at_day(at)  # a bad --at is refused even when nothing is priced
    lines = []
    for g, items in journal_groups(folder).items():
        lines += ["%s %s: %s" % (g, k, show(compute(v, at=at, path=path))) for k, v in sorted(items.items(), key=str)]
    p = os.path.join(folder, "runs.jsonl")
    if os.path.isfile(p):
        # runs.jsonl has one writer (seeded.py::append): a blank line there is damage, refused (dispatch t-2105 attempt 3, edge F11)
        for i, (_, r) in enumerate(objects(p, skip_blank=False)):
            lines.append("run %d: %s" % (i, show(compute(r.get("tokens"), r.get("harness_cost"), at, path))))
    return lines


def main(argv):
    p = argparse.ArgumentParser(prog="price.py")
    p.add_argument("--run")
    p.add_argument("--at")
    sub = p.add_subparsers(dest="cmd")
    sub.add_parser("check").add_argument("--base", required=True)
    s = sub.add_parser("add-rate")
    for k in ("model", "currency", "tariff_date", "source") + KINDS[:2]:
        s.add_argument("--" + k.replace("_", "-"), dest=k, required=True)
    for k in FIGURES[2:]:
        s.add_argument("--" + k.replace("_", "-"), dest=k)
    s.add_argument("--basis", default="list_price")
    s.add_argument("--speed", choices=("standard", "fast"))
    s.add_argument("--prompt-over", type=int, dest="prompt_over")
    sub.add_parser("ship").add_argument("--check", action="store_true")
    a = p.parse_args(argv)
    try:
        return dispatch(p, a)
    except ratchets.Refuse as exc:
        print("refused: %s" % exc)
        return 2


def dispatch(p, a):
    if a.cmd == "add-rate":
        add_rate(a, RATES, SHIPPED)
    elif a.cmd == "ship":
        bad = ship(RATES, SHIPPED, a.check)
        print("\n".join(bad) or "rates: %s " % os.path.relpath(SHIPPED, ROOT).replace(os.sep, "/") + ("matches" if a.check else "written"))
        return 1 if bad else 0
    elif a.cmd == "check":
        ratchets.checked_root(ROOT, False)  # L-538LOQ: RATES is this copy's; a cwd in another checkout is refused
        bad = check(a.base, RATES)
        named = ["rate row changed or removed: " + b for b in bad]
        print("\n".join(named + [ratchets.ci.BASE_DOOR] if bad else ["rates: append-only holds"]))
        return 1 if bad else 0
    elif a.run:
        print("\n".join(run_report(a.run, a.at, RATES)))
    else:
        p.print_help()
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
