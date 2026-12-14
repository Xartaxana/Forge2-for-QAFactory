# card: S11-1 (amends C0-4: the thin node of `launch --task`, the run row, the fingerprint with rules_bundle)
"""The one arm launcher (C0-4); built now as the thin node role-seeded sets need (S11-1, draft t-2037 F4 (a)).

arm.py launch --task <folder> --spec <launch.json> --out <dir> [--dry-run]
  Runs the spec's harness command once, cwd = <folder>, stdin empty, and prints ONE run row (JSON) on stdout; --dry-run
  runs only the version command and prints the row with its fingerprint, no harness session (seeded.py's reuse check).
  The spec (written by seeded.py from measure/seeded/arms.yaml `launch`): command, version_command, text_key, models_key,
  model, role, run, arm, and the fingerprint parts tree, task, rules_bundle. Placeholders in a command: {model}, {role}, {effort} (launch.effort),
  {task} (the folder's task.md text), {role_file} (the folder's role file, mechanism B).
arm.py compare <run.json> <run.json> [--allow FIELD]...   exit 0 comparable, 1 different, 2 invalid row or exception.
  The C0-4 arms table fixes allowed differences. Only S11-1 launch --task supports an optional rules_bundle difference.
Run row: run, arm, mode (comparison), fingerprint, start, end, wall_s, tokens (per model), status (`measured |
unmeasured: <why>`). A key matching cost|usd|price is dropped before anything is written (C0-4 K2). Raw stdout ->
<out>/raw.txt, the agent's text -> <out>/out.txt, the row -> <out>/run.json (all under copies_root).
Exit 0 a row printed (measured or not), 2 refused: spec or folder absent or malformed (the caller records `unmeasured`).
arm.py check-story <plan.json> [--ledger <ledger.json> --cost <runs.json>]
  Read-only story-plan/1 check and optional association check against Cost; exit 0 unmeasured, 2 refused.
arm.py collect --spec <launch.json> --out <dir>
  Reads <dir>/run.json and <dir>/raw.txt of a launch and writes ONE row to <dir>/collected.json (also the last stdout line):
  run, arm, mode, fingerprint, start, end, wall_s, status (from run.json), tokens (per model {in, out, cache_read, cache_write,
  cache_write_1h} or `unmeasured: <why>`; the usage shape is the spec's `shape`, from arms.yaml, never a table here), harness_cost ({amount, currency} or unmeasured; a check, never the price), price (or
  from/to), currency, rate_rows, agree, label, finding (price.compute, at the run's start date), trace. Every unknown is
  `unmeasured: <why>`, never 0. Exit 2: run.json or the spec unreadable or of another run, nothing written. Draft t-9121 N1.
"""
import argparse
import datetime
import hashlib
import json
import os
import re
import subprocess
import sys
import time

MODE = "comparison"
SPEC_FIELDS = ("command", "version_command", "text_key", "models_key", "model", "role", "run", "arm", "tree", "task",
               "rules_bundle")
MONEY = re.compile(r"cost|usd|price", re.I)
ROLE_FILE = ".claude/agents/%s.md"
MONEY_KEEP = ("harness_cost", "price", "from", "to", "currency", "rate_rows", "agree")  # the one allow-list of a collected row (INV-3)
RAW_CAP = 16 * 2**20  # B12's chunk size; the largest of 96 real raw.txt is 13389 bytes
MAX_MODELS = 8
RUN_KEYS = ("run", "arm", "mode", "fingerprint", "start", "end", "wall_s", "status")
START = re.compile(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z", re.ASCII)
SPEEDS = ("standard", "fast")
TRACE = "unchecked: no prepare record (C0-4 prepare owes the source re-read, after C0-2/C0-3)"
ABSENT = object()
# the harness usage shape is DATA (measure/seeded/arms.yaml `shapes`, copied into the spec by seeded.py, D-20 Q3 (b));
# SHAPE_FORMS: per field its JSON type, its inner predicate and the words of the refusal; the one table seeded.py's load_arms and
# read_spec both check through shape_why
def strings(v):
    return all(type(x) is str for x in v)


def path_of(v):
    # an empty path makes at_path return the whole raw document (t-9141 review r2 N1); an empty step names no key
    return isinstance(v, list) and bool(v) and all(type(x) is str and x for x in v)


def shown(v, form=repr):
    """A harness value inside an `unmeasured:` text (AR-27, review r2 "similar:"): a dict or a list by its type only, never
    its body (money keys, the agent's result text); a scalar cut at 60 characters."""
    if isinstance(v, (dict, list)):
        return "<%s>" % type(v).__name__
    s = form(v)
    return s if len(s) <= 60 else s[:57] + "..."


def token_map(v):
    import price
    return strings(v.values()) and sorted(v.values()) == sorted(price.KINDS)


def run_expect(v):
    return all(isinstance(x, list) and len(x) == 2 and path_of(x[0])
               and isinstance(x[1], (str, int, float, type(None))) for x in v)


SHAPE_FORMS = {
    "map": (dict, token_map, "a map onto the five token names, each once"), "cache_total": (str, lambda v: True, ""),
    "zero": (list, strings, "a list of strings"), "info": (list, strings, "a list of strings"),
    "money": (list, lambda v: len(v) == 2 and strings(v), "a list of two strings"),
    "expect": (dict, lambda v: all(x is None or type(x) is str for x in v.values()), "a map of strings or null"),
    "run_expect": (list, run_expect, "a list of [path (a non-empty list of non-empty strings), scalar or null]"),
    "cost_key": (str, lambda v: True, ""), "cost_currency": (str, lambda v: True, ""),
    "speed_path": (list, path_of, "a non-empty list of non-empty strings")}
# (bad(value, limit), text); the limit is price.MAX_TOKENS, one source (finding 5)
COUNT_CHECKS = ((lambda v, n: type(v) is not int, "is not a whole number"), (lambda v, n: v < 0, "is negative"),
                (lambda v, n: v > n, "is over {n}"))


class Refuse(Exception):
    """The spec cannot be launched: exit 2, no row."""


def now():
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def sha(data):
    return hashlib.sha256(data).hexdigest()


def drop_money(value, keep=()):
    """C0-4 K2: a key matching cost|usd|price never reaches a written row, at any depth. `keep` exempts exact names of the
    TOP level only (a key wrongly kept is worse than one wrongly dropped, INV-3); the default is the launch behaviour."""
    if isinstance(value, dict):
        return {k: drop_money(v) for k, v in value.items() if k in keep or not MONEY.search(str(k))}
    if isinstance(value, list):  # a usage nested in a list leaked costUSD into runs.jsonl (t-9141 finding 2)
        return [drop_money(v) for v in value]
    return value


def strict_loads(text):
    """The ONE strict JSON form (L-62), ratchets' own: a duplicate key, NaN and Infinity are ValueError, as is a BOM (the bytes are decoded as plain UTF-8)."""
    import price
    return json.loads(text, object_pairs_hook=price.ratchets.one_object, parse_constant=price.ratchets.no_constant)


class Unreadable(Exception):
    """A document that cannot be read: `kind` (absent, unreadable, empty, broken), `why` (the short refusal text) and `detail`
    (the strict reader's own text, line and column kept) for the data files' message (t-9141 finding 4)."""

    def __init__(self, kind, why, detail=None):
        super().__init__(why)
        self.kind, self.why, self.detail = kind, why, detail or why


def parsed(data):
    try:
        doc = strict_loads(data.decode("utf-8"))
    except UnicodeDecodeError:
        raise Unreadable("broken", "not UTF-8")
    except (ValueError, RecursionError) as exc:
        raise Unreadable("broken", "not JSON (%s)" % type(exc).__name__, str(exc)[:120])
    if not isinstance(doc, dict):
        raise Unreadable("broken", "not one JSON object")
    return doc


def read_strict(path, *, limit=RAW_CAP, expected_sha=ABSENT):
    """The ONE strict reader of launch.json, run.json, raw.txt and (through seeded.py) the data files: the dict, or Unreadable
    (INV-7: no input gives a traceback)."""
    if not os.path.isfile(path):
        raise Unreadable("absent", "absent")
    try:
        with open(path, "rb") as fh:
            data = fh.read(limit + 1)
    except OSError as exc:
        raise Unreadable("unreadable", "unreadable (%s)" % type(exc).__name__)
    if not data.strip():
        raise Unreadable("empty", "empty")
    if len(data) > limit:
        raise Unreadable("broken", "over %d bytes" % limit)
    if expected_sha is not ABSENT and sha(data) != expected_sha:
        raise Unreadable("broken", "SHA-256 differs from the ledger")
    return parsed(data)


def read_doc(path, **checks):
    """(dict, None) or (None, why): read_strict for the callers that print the short why."""
    try:
        return read_strict(path, **checks), None
    except Unreadable as exc:
        return None, exc.why


def load_json(path, what, *, private=False, **checks):
    doc, why = read_doc(path, **checks)
    if why:
        subject = what if private else "%s %s" % (what, path)
        raise Refuse("%s: %s" % (subject, why))
    return doc


def read_spec(path):
    spec = load_json(path, "spec")
    missing = [f for f in SPEC_FIELDS if f not in spec]
    if missing:
        raise Refuse("spec %s: no %s" % (path, missing[0]))
    if "shape" in spec:  # a spec with none is an old launch.json or a hand call: collect says unmeasured, never refuses
        why = shape_why(spec["shape"])
        if why:
            raise Refuse("spec %s: shape %s" % (path, why))
    return spec


def shape_why(shape):
    """The ONE check of a usage shape, for read_spec and seeded.py's load_arms: None, or the tail of the refusal ("has no X",
    "field X must be ..."). Outer type and inner form of every field, so no shape reaches collect that crashes it (INV-7)."""
    if not isinstance(shape, dict):
        return "is not an object"
    unknown = sorted(set(shape) - set(SHAPE_FORMS))
    if unknown:
        return "has unknown field %s" % unknown[0]
    for field, (kind, inner, form) in SHAPE_FORMS.items():
        if field not in shape:
            return "has no %s" % field
        if not isinstance(shape[field], kind):
            return "field %s must be a %s" % (field, kind.__name__)
        if not inner(shape[field]):
            return "field %s must be %s" % (field, form)
    return None


def task_text(folder):
    try:
        with open(os.path.join(folder, "task.md"), encoding="utf-8") as fh:
            return fh.read()
    except (OSError, ValueError):
        return ""


def fill(argv, spec, folder):
    """The placeholders of a command row; {task} carries task.md whole (the E0 row runs with no tools, so the prompt is
    the task; Windows refuses a command line over ~32 KB, which run_cmd reports as a harness that cannot start)."""
    if any("{effort}" in a for a in argv) and not (isinstance(spec.get("effort"), str) and spec["effort"].strip()):
        # W-363: compared models run at one effort; a missing key never falls back to the harness default (02.12 ran with none)
        raise Refuse("a command names {effort} but the spec has no non-empty string `effort` (arms.yaml launch)")
    values = {"{effort}": spec.get("effort"), "{model}": spec["model"], "{role}": spec["role"], "{task}": task_text(folder),
              "{role_file}": os.path.join(folder, ROLE_FILE % spec["role"])}
    return [re.sub(r"\{effort\}|\{model\}|\{role\}|\{task\}|\{role_file\}", lambda m: values[m.group(0)], a) for a in argv]


def run_cmd(argv, cwd):
    """(exit code, stdout text), or (None, why) when the process cannot start."""
    try:
        # W-363: the --effort flag is the only effort source; an env override would change a run the fingerprint calls equal
        env = {k: v for k, v in os.environ.items() if k not in ("CLAUDE_CODE_EFFORT_LEVEL", "CLAUDE_EFFORT")}
        done = subprocess.run(argv, cwd=cwd, capture_output=True, stdin=subprocess.DEVNULL, env=env)
    except OSError as exc:
        return None, "cannot start (%s)" % (exc.strerror or type(exc).__name__)
    return done.returncode, done.stdout.decode("utf-8", "replace")


def harness_version(spec, cwd):
    """The version line; "" when the command fails (an unknown harness never fingerprints as equal to another)."""
    code, out = run_cmd(fill(spec["version_command"], spec, cwd), cwd)
    return out.strip().splitlines()[0] if code == 0 and out.strip() else ""


def fingerprint(spec, harness):
    """C0-4's fingerprint as named fields, so compare names the one that differs; S11-1 adds rules_bundle (I1)."""
    launch = sha(json.dumps([spec["command"], spec["text_key"], spec["models_key"]], sort_keys=True).encode("utf-8"))
    return {"mode": MODE, "model": spec["model"], "harness": harness, "launch": launch, "tree": spec["tree"],
            "task": spec["task"], "rules_bundle": spec["rules_bundle"],
            "effort": spec.get("effort")}  # W-363: a run at another effort (or an old row with none) never compares equal


def compare(a, b, allow=()):
    """None when the two fingerprints are equal in every field outside allow, else the first differing field (sorted)."""
    for field in sorted(set(a) | set(b)):
        if field not in allow and a.get(field) != b.get(field):
            return field
    return None


def doc_of(out):
    try:
        doc = json.loads(out)
    except ValueError:
        return None
    return doc if isinstance(doc, dict) else None


def model_status(spec, models):
    """S11-1 edge: the model the harness reports must be the row's one id, else `unmeasured: model` (none reported too)."""
    reported = sorted(models) if isinstance(models, dict) else []
    if reported != [spec["model"]]:
        # the joined ids are cut as one text: sub-agents can report many models (AR-27, review r3 R1)
        return "unmeasured: model (row %s, reported %s)" % (spec["model"], shown(", ".join(reported) or "none", str))
    return "measured"


def from_json(spec, out):
    doc = doc_of(out)
    text = None if doc is None else doc.get(spec["text_key"])
    if not isinstance(text, str):
        return "unmeasured: no `%s` text in the output" % spec["text_key"], "", {}
    models = doc.get(spec["models_key"])
    return model_status(spec, models), text, drop_money(models if isinstance(models, dict) else {})


def outcome(spec, code, out):
    """(status, agent text, tokens). Every launch failure is `unmeasured: <why>`: an unmeasured run never scores."""
    if code is None:
        return "unmeasured: harness %s" % out, "", {}
    if code != 0:
        return "unmeasured: harness exit %d" % code, "", {}
    if not out.strip():
        return "unmeasured: no output", "", {}
    return from_json(spec, out)


def write(out_dir, name, text):
    os.makedirs(out_dir, exist_ok=True)
    with open(os.path.join(out_dir, name), "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)


def session(spec, cwd, out_dir):
    start, t0 = now(), time.monotonic()
    code, out = run_cmd(fill(spec["command"], spec, cwd), cwd)
    wall = round(time.monotonic() - t0, 3)
    status, text, tokens = outcome(spec, code, out)
    write(out_dir, "raw.txt", out)
    write(out_dir, "out.txt", text)
    return {"start": start, "end": now(), "wall_s": wall, "tokens": tokens, "status": status}


def emit(row, out_dir=None):
    if out_dir:
        write(out_dir, "run.json", json.dumps(row, indent=1) + "\n")
    print(json.dumps(row))
    return 0


def launch(a):
    spec = read_spec(a.spec)
    if not os.path.isdir(a.task):
        raise Refuse("task folder %s: absent" % a.task)
    harness = harness_version(spec, a.task)
    row = {"run": spec["run"], "arm": spec["arm"], "mode": MODE, "fingerprint": fingerprint(spec, harness)}
    if a.dry_run:
        return emit(row)
    row.update(session(spec, a.task, a.out) if harness else {"status": "unmeasured: harness version unknown"})
    return emit(row, a.out)


def key_why(m, u, shape):
    """Rule 5, first checks: an unknown usage key (any money-looking key outside `money` too), then a missing mapped key."""
    known = {*shape["map"], shape["cache_total"], *shape["zero"], *shape["info"], *shape["money"], *shape["expect"]}
    bad = [k for k in u if k not in known]
    if bad:
        return "unknown usage key %s of %s" % (shown(bad[0], str), shown(m, str))
    gone = [k for k in shape["map"] if k not in u]
    return "no %s for %s" % (gone[0], m) if gone else None


def count_why(m, u, shape):
    """Rule 5, counts: whole number, then sign, then size, over every count in turn; then the cache total against 5m + 1h."""
    import price
    counts = {k: u[k] for k in (*shape["map"], shape["cache_total"]) if k in u}
    for bad, text in COUNT_CHECKS:
        for k, v in counts.items():
            if bad(v, price.MAX_TOKENS):
                return "%s of %s %s" % (k, m, text.format(n=price.MAX_TOKENS))
    named = {name: u[k] for k, name in shape["map"].items()}
    total = u.get(shape["cache_total"])
    if total is not None and total != named["cache_write"] + named["cache_write_1h"]:
        return "cache write total %s of %s is not 5m %s + 1h %s" % (total, m, named["cache_write"], named["cache_write_1h"])
    return None


def expect_why(m, u, shape):
    for k, want in shape["expect"].items():
        want = m if want is None else want
        if u.get(k) != want:
            return "%s of %s is %s, expected %s" % (k, m, shown(u.get(k), str), want)
    return None


def usage_tokens(m, u, shape):
    """One model's normalised tokens, or `unmeasured: <why>` for the FIRST failing check."""
    if not isinstance(u, dict):
        return "unmeasured: usage of %s is not an object" % m
    why = key_why(m, u, shape) or count_why(m, u, shape) or expect_why(m, u, shape)
    return "unmeasured: " + why if why else {name: u[k] for k, name in shape["map"].items()}


def token_field(doc, models_key, shape):
    models = doc.get(models_key)
    if not isinstance(models, dict):
        return "unmeasured: no %s object in raw.txt" % models_key
    if len(models) > MAX_MODELS:
        return "unmeasured: %d models over %d" % (len(models), MAX_MODELS)
    return {m: usage_tokens(m, u, shape) for m, u in models.items()}


def cost_field(doc, models_key, shape):
    """Rule 6: the harness figure, a check and never the price; read whatever the status, never 0 by default."""
    import price
    key, v = shape["cost_key"], doc.get(shape["cost_key"], ABSENT)
    if v is ABSENT:
        return "unmeasured: no %s in raw.txt" % key
    if not price.figure(v):
        return "unmeasured: %s %s is not a finite number" % (key, shown(v))
    if v < 0:
        return "unmeasured: %s is negative" % key
    models = doc.get(models_key)
    for m, u in models.items() if isinstance(models, dict) else ():
        if isinstance(u, dict) and u.get(shape["money"][1], "list") != "list":
            return "unmeasured: cost basis %s of %s, not list" % (shown(u[shape["money"][1]], str), m)
    return {"amount": v, "currency": shape["cost_currency"]}


def at_path(doc, path):
    for p in path:
        if not isinstance(doc, dict) or p not in doc:
            return ABSENT
        doc = doc[p]
    return doc


def run_why(spec, run, doc, tokens):
    """Rule 7 (a)-(d): the run's own state, the models, the tokens, the start date."""
    if run.get("status") != "measured":
        return "unmeasured: run unmeasured"
    status = model_status(spec, doc.get(spec["models_key"]))
    if status != "measured":
        return status
    money = [m for m in sorted(doc[spec["models_key"]]) if MONEY.search(m)]  # rule 9 would drop its tokens and rate row: a price nobody can recompute
    if money:
        return "unmeasured: model id %s matches cost|usd|price" % shown(money[0], str)
    bad = [tokens] if isinstance(tokens, str) else [t for t in tokens.values() if isinstance(t, str)]
    if bad:
        return "unmeasured: tokens: " + bad[0][len("unmeasured: "):]
    import price
    start = run["start"]
    if not (isinstance(start, str) and START.fullmatch(start) and price.day(start[:10])):  # 2026-02-30 is the run's own bad date, not the rates'
        return "unmeasured: no run start date (start %s)" % shown(start)
    return None


def dimension_why(doc, shape):
    """Rule 7 (e)-(f): tier, geo, credit and fast mode are dimensions no rate row carries; only the measured values price."""
    for path, want in shape["run_expect"]:
        v = at_path(doc, path)
        if v is ABSENT:
            return "unmeasured: %s absent" % ".".join(path)
        if type(v) is not type(want) or v != want:  # type-exact: 0.0, False and "0" are not 0
            return "unmeasured: %s %s has no rate row" % (".".join(path), shown(v))
    speed = at_path(doc, shape["speed_path"])
    return None if speed in SPEEDS else "unmeasured: speed %s not reported" % shown(None if speed is ABSENT else speed)


def rate_why(doc, models_key, speed, tokens, shape, rates):
    """Rule 7 (g)-(h): no per-call usage exists, so a tiered model is never priced at its base tier; web searches have no rate."""
    import price
    for m in tokens:
        if price.bucket(m, speed, price.MAX_TOKENS, rates) != price.bucket(m, speed, 0, rates):
            return "unmeasured: no per-call usage for tiered model %s" % m
    for m, k in ((m, k) for m in tokens for k in shape["zero"]):
        v = doc[models_key][m].get(k, ABSENT)
        if v is ABSENT:  # an absent count is not 0 (AR-27/AR-28)
            return "unmeasured: no %s for %s" % (k, m)
        if not (type(v) is int and v == 0):
            return "unmeasured: %s %s of %s have no rate row" % (shown(v, str), k, m)
    return None


def price_fields(spec, run, doc, shape, tokens, cost, rates):
    """Rule 7: the first matching line wins; the date is the run's own start, never today's (INV-2)."""
    import price
    mk, speed = spec["models_key"], at_path(doc, shape["speed_path"])
    try:
        why = run_why(spec, run, doc, tokens) or dimension_why(doc, shape) or rate_why(doc, mk, speed, tokens, shape, rates)
        if why:
            return {"price": why}
        at = run["start"][:10]
        res = price.compute({price.bucket(m, speed, 0, rates): t for m, t in tokens.items()}, cost if isinstance(cost, dict) else None, at, rates)
    except price.ratchets.Refuse as exc:
        return {"price": "unmeasured: rates refused (%s)" % exc}
    p = res.get("price")
    return {"price": p + " at " + at} if isinstance(p, str) and p.startswith("unmeasured: ") else res


def measured_fields(spec, run, doc, rates):
    """Rules 4-7: tokens, harness_cost, price from the ONE raw document."""
    mk, shape = spec["models_key"], spec.get("shape")
    if shape is None:
        return dict.fromkeys(("tokens", "harness_cost", "price"), "unmeasured: spec names no usage shape")
    tokens, cost = token_field(doc, mk, shape), cost_field(doc, mk, shape)
    return {"tokens": tokens, "harness_cost": cost, **price_fields(spec, run, doc, shape, tokens, cost, rates)}


def collect_row(spec, out_dir, rates=None):
    """Rules 1-8: the collected row of one launch out folder (before the allow-list of rule 9); Refuse on a run row not usable."""
    import price
    path = os.path.join(out_dir, "run.json")
    run = load_json(path, "run row")
    if run.get("run") != spec["run"]:
        raise Refuse("run row %s: run %s is not the spec's run %s" % (path, run.get("run"), spec["run"]))
    row = {k: run[k] for k in RUN_KEYS if k in run}
    doc, why = (None, "no harness session") if "start" not in run else read_doc(os.path.join(out_dir, "raw.txt"))
    if why:  # the same why in the three fields; raw.txt of an earlier launch is never read for a run with no session
        why = "unmeasured: " + (why if "start" not in run else "raw.txt " + why)
        row.update(dict.fromkeys(("tokens", "harness_cost", "price"), why))
    else:
        row.update(measured_fields(spec, run, doc, rates or price.RATES))
    return {**row, "trace": TRACE}


def collect(a):
    spec = read_spec(a.spec)
    path = os.path.join(a.out, "run.json")
    try:  # a document nested past the writer's recursion limit still parsed: the same why the reader gives
        row = drop_money(collect_row(spec, a.out), keep=MONEY_KEEP)
        text = json.dumps(row, indent=1) + "\n"
    except RecursionError:
        raise Refuse("run row %s: not JSON (RecursionError)" % path)
    final = os.path.join(a.out, "collected.json")
    try:
        with open(final + ".tmp", "w", encoding="utf-8", newline="\n") as fh:
            fh.write(text)
        os.replace(final + ".tmp", final)
    except OSError as exc:
        if os.path.isfile(final + ".tmp"):  # exit 2 = nothing written
            try:
                os.remove(final + ".tmp")
            except OSError:
                pass
        raise Refuse("collected.json %s: cannot write (%s)" % (final, type(exc).__name__))
    print(json.dumps(row))
    return 0


# C0-4 ARMS. The same cells apply to plans and recorded fingerprints. None requires a SHA-256.
STORY_CELLS = ("package", "entry_line", "skills", "knowledge", "path")
UNSUPPORTED_STORY_ARMS = ("free+pages", "free+pages+knowledge", "factory-led")
STORY_ARMS = {
    "free":         ("none", "none", "n/a",  "none", "free"),
    "free+factory": (None,   None,   "kept", None,   "free"),
    "factory":      (None,   "none", "kept", None,   "launcher"),
}
STORY_LABELS = ("project", "model", "harness", "effort", "variant")
STORY_DIGESTS = ("story", "answers", "truth", "commits", "stand", "build", "seed_command", "data",
                 "allowed_tools", "rights", "limits", "prompt", "seed")


def concrete(value):
    return (isinstance(value, str) and value.isprintable() and value == value.strip()
            and value.lower().partition(":")[0].strip() not in ("", "none", "unknown", "n/a", "unchecked", "unmeasured"))


def check_fingerprint(fp, where, labels, digests, fixed):
    if not isinstance(fp, dict):
        raise Refuse(where + "needs a fingerprint")
    for field in labels:
        if not concrete(fp.get(field)):
            raise Refuse(where + "supply a concrete " + field)
    for field in digests:
        value = fp.get(field)
        if field == "seed" and value == "none":
            continue
        if not isinstance(value, str) or not re.fullmatch("[0-9a-f]{64}", value):
            raise Refuse(where + field + " needs a SHA-256")
    for field, expected in fixed.items():
        if fp.get(field) != expected:
            raise Refuse(where + field + " must be " + expected)
    if len(fp) != len(labels) + len(digests) + len(fixed):
        raise Refuse(where + "unexpected fingerprint field")


def story_fingerprint(row, where):
    cells = dict(zip(STORY_CELLS, STORY_ARMS[row["arm"]]))
    digests = (*STORY_DIGESTS, *(field for field in cells if cells[field] is None))
    fixed = {field: value for field, value in cells.items() if value is not None}
    fp = row["fingerprint"]
    check_fingerprint(fp, where, STORY_LABELS, digests, dict(fixed, mode=MODE))
    if fp["variant"] not in ("plain", "return", "env_down"):
        raise Refuse(where + "use an A30 variant: plain, return or env_down")
    if row.get("project", fp["project"]) != fp["project"]:
        raise Refuse(where + "project differs from fingerprint")


def task_fingerprint(row, where):
    # S11-1 uses a Git export commit and hashes of the command, task files and rules.
    fp = row["fingerprint"]
    labels = ("model", "harness", "effort")
    if row["arm"] == "judge":
        check_fingerprint(fp, where, labels, ("launch", "task"), dict(mode=MODE, tree="none", rules_bundle="none"))
    else:
        check_fingerprint(fp, where, labels + ("tree",), ("launch", "task", "rules_bundle"), dict(mode=MODE))
        if not re.fullmatch("[0-9a-f]{40}(?:[0-9a-f]{24})?", fp["tree"]):
            raise Refuse(where + "tree needs a Git commit")


def comparison_row(path):
    row = load_json(path, "run row")
    for field in ("run", "arm"):
        if not concrete(row.get(field)):
            raise Refuse("run row needs a concrete " + field)
    if row.get("mode") != MODE:
        raise Refuse("run row needs mode comparison")
    if "fingerprint" not in row:
        raise Refuse("run row needs a fingerprint")
    if row["arm"] in STORY_ARMS:
        story_fingerprint(row, "run row: ")
    elif row["arm"] in UNSUPPORTED_STORY_ARMS:
        raise Refuse("unsupported C0-4 arm " + row["arm"] + " requires its own story fingerprint")
    else:
        task_fingerprint(row, "launch --task row: ")
    return row


def check_allow(requested, allowed):
    for field in requested:
        if field not in allowed:
            raise Refuse("cannot allow a difference in " + field)


def story_difference(left, right, requested=()):
    # Comparing against free alone misses different packages or knowledge on the two installed arms.
    a, b = STORY_ARMS[left["arm"]], STORY_ARMS[right["arm"]]
    allowed = [field for field, x, y in zip(STORY_CELLS, a, b) if x != y]
    first, second = left["fingerprint"], right["fingerprint"]
    if "path" in allowed:
        if first["prompt"] == second["prompt"]:
            return "prompt (use a distinct launcher prompt)"
        allowed.append("prompt")
    check_allow(requested, allowed)
    return compare(first, second, allowed)


def compare_cli(a):
    left, right = comparison_row(a.a), comparison_row(a.b)
    if (left["arm"] in STORY_ARMS) != (right["arm"] in STORY_ARMS):
        raise Refuse("cannot compare a C0-4 arm and a launch --task row")
    if left["arm"] in STORY_ARMS:
        field = story_difference(left, right, a.allow)
    else:
        check_allow(a.allow, ("rules_bundle",))
        field = compare(left["fingerprint"], right["fingerprint"], a.allow)
    print("comparable" if field is None else "refused: fingerprints differ in %s" % field)
    return 0 if field is None else 1


def story_slots(path, expected_sha=ABSENT):
    plan = load_json(path, "story plan", private=expected_sha is not ABSENT, expected_sha=expected_sha)
    if set(plan) != {"schema", "runs"} or plan["schema"] != "story-plan/1":
        raise Refuse("supply only schema story-plan/1 and runs")
    rows = plan["runs"]
    if not isinstance(rows, list) or len(rows) != 6:
        raise Refuse("plan six fresh slots")
    return rows


def checked_slots(rows):
    counts = dict.fromkeys(STORY_ARMS, 0)
    seen = {key: set() for key in ("run", "copy", "reset")}
    for i, row in enumerate(rows):
        where = "row %d: " % (i + 1)
        if not isinstance(row, dict) or set(row) != {*seen, "arm", "fingerprint"}:
            raise Refuse(where + "supply only run, copy, reset, arm and fingerprint")
        if not isinstance(row["arm"], str) or row["arm"] not in counts:
            raise Refuse(where + "arm must be one of " + ", ".join(counts))
        counts[row["arm"]] += 1
        for key, ids in seen.items():
            value = row[key]
            if not isinstance(value, str) or not re.fullmatch("[a-z0-9][a-z0-9_-]{0,63}", value) or value in ids:
                raise Refuse(where + "use a fresh lowercase id for " + key)
            ids.add(value)
        story_fingerprint(row, where)
        for j, earlier in enumerate(rows[:i], 1):
            difference = story_difference(earlier, row)
            if difference:
                raise Refuse(where + "mismatch with row %d: %s" % (j, difference))
    if any(n != 2 for n in counts.values()):
        raise Refuse("plan two fresh slots per arm")
    return {r["run"]: r["arm"] for r in rows}


# Only the association fields of C4-6. Dashboard capture remains the sole reader of usage exports.
def cost_label(value):
    return isinstance(value, str) and re.fullmatch("[A-Za-z0-9][A-Za-z0-9_.-]{0,127}", value)


def story_manifest(path, schema):
    doc = load_json(path, schema, private=True, limit=1 << 20)
    fields = {"schema", "ticket", "runs"}
    if schema == "story-ledger/1":
        fields.add("plan_sha256")
    if set(doc) != fields or doc["schema"] != schema or not cost_label(doc["ticket"]):
        raise Refuse("supply a %s manifest with a file-safe ticket" % schema)
    if not isinstance(doc["runs"], list) or not 1 <= len(doc["runs"]) <= 6:
        raise Refuse(schema + ": supply one row per associated slot, at most six")
    return doc


def story_sessions(row, where, seen):
    sessions = {}
    for ref in row["sessions"]:
        if not isinstance(ref, dict) or set(ref) - {"id", "stage"} or not cost_label(ref.get("id")):
            raise Refuse(where + "supply a file-safe session id and optional stage")
        sid = ref["id"]
        if sid.lower() in seen or len(seen) >= 128:
            raise Refuse(where + "use at most 128 distinct sessions")
        if "stage" in ref and (row["arm"] != "factory" or not cost_label(ref["stage"])):
            raise Refuse(where + "only factory sessions may name a file-safe stage")
        seen.add(sid.lower())
        sessions[sid] = ref.get("stage")
    return sessions


def story_associations(doc, slots):
    ledger = doc["schema"] == "story-ledger/1"
    result, seen = {}, set()
    for i, row in enumerate(doc["runs"], 1):
        where = "%s row %d: " % (doc["schema"], i)
        if not isinstance(row, dict) or set(row) != {"run", "arm", "sessions"}:
            raise Refuse(where + "supply only run, arm and sessions")
        run = row["run"]
        if not isinstance(run, str) or run not in slots or run in result:
            raise Refuse(where + "use each planned run only once")
        if row["arm"] != slots[run]:
            raise Refuse(where + "arm differs from plan")
        if not isinstance(row["sessions"], list) or (not ledger and not row["sessions"]):
            raise Refuse(where + "list sessions; only the ledger may have an empty list")
        result[run] = story_sessions(row, where, seen)
    if ledger and result.keys() != slots.keys():
        raise Refuse("ledger must list all six slots, even without a session")
    return {run: ids for run, ids in result.items() if ids}


def check_story(a):
    if (a.ledger is None) != (a.cost is None):
        raise Refuse("supply --ledger and --cost together")
    ledger = story_manifest(a.ledger, "story-ledger/1") if a.ledger is not None else None
    rows = story_slots(a.manifest, ledger["plan_sha256"] if ledger else ABSENT)
    slots = checked_slots(rows)
    if ledger is None:
        print("unmeasured: plan only (6 slots, no launches)")
        return 0
    expected = story_associations(ledger, slots)
    cost = story_manifest(a.cost, "cost-pilot/1")
    if cost["ticket"] != ledger["ticket"]:
        raise Refuse("Cost ticket differs from ledger")
    actual = story_associations(cost, slots)
    missing = []
    for i, run in enumerate(slots, 1):
        if actual.get(run) != expected.get(run):
            raise Refuse("plan row %d: Cost sessions differ from ledger; check session ids and stages" % i)
        if run not in expected:
            missing.append(str(i))
    gap = "; unlinked plan rows: " + ", ".join(missing) if missing else ""
    print("unmeasured: metadata only (%d/6 slots linked%s; launches and exports not verified)" % (len(expected), gap))
    return 0


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    la = sub.add_parser("launch")
    for flag in ("--task", "--spec", "--out"):
        la.add_argument(flag, required=True)
    la.add_argument("--dry-run", action="store_true")
    co = sub.add_parser("compare")
    co.add_argument("a")
    co.add_argument("b")
    co.add_argument("--allow", action="append", default=[])
    story = sub.add_parser("check-story", help="check a three-arm plan without launching or scoring")
    story.add_argument("manifest")
    story.add_argument("--ledger", help="private story-ledger/1 pinned to the frozen plan")
    story.add_argument("--cost", help="sanitized cost-pilot/1 manifest to compare with the ledger")
    cl = sub.add_parser("collect")
    for flag in ("--spec", "--out"):
        cl.add_argument(flag, required=True)
    a = ap.parse_args(argv)
    try:
        return {"launch": launch, "compare": compare_cli, "check-story": check_story, "collect": collect}[a.cmd](a)
    except Refuse as exc:
        print("refused: %s" % exc)
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
