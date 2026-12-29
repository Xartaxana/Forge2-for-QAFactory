# card: B12
"""The cost band's one counter (B12; replaces the old tally.mjs): tokens per bucket from transcripts, the price from B4; the spend page reads here too.

band.py <session-id>   prints one JSON object: model, last_ts, ttl_ms, main, sub, agents, cache_hit, bad_lines,
                       and one of price+currency+tariff_from+tariff_to | unknown_rate | no_rates (display only, never written anywhere).
No rate, price table or multiplier lives here: every figure of money is the price module's compute, buckets are its bucket
(exact model match). The project names that module and its rate table (keys price_module, rates)."""
import collections
import contextlib
import datetime
import functools
import glob
import hashlib
import importlib.util
import json
import os
import re
import sys
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.append(os.path.join(ROOT, "forge", "hooks"))  # appended: no module name here changes its meaning
import project
import ratchets
from usage_line import BAD, KINDS, SKIP, count, message_use, usage_tokens

SID = re.compile(r"[\w-]+", re.ASCII)  # outside input: a path is never built from anything else
# the one form both fromisoformat and the pane's Date.parse read as an instant (review 4 N10; price.py's DATE guard shape)
# the offset in bounds: fromisoformat read +00:60 as +01:00 and Date.parse gave NaN (review 5 N12)
INSTANT = re.compile(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)", re.ASCII)
CHUNK = 16 * 1024 * 1024
SEEN_KEEP = 5000
VERSION = 2  # the state's schema; v1 files were unsealed and are one rescan, no migration (D-7)


def zero():
    return dict.fromkeys(KINDS, 0)


def fresh():
    return {"offset": 0, "totals": zero(), "by_bucket": {}, "seen": [], "last": {}, "calls": 0, "bad": 0}


def add(total, t):
    for k in KINDS:
        total[k] += t[k]


def instant(v):
    """The timestamp only as a full instant with seconds and a zone that fromisoformat also reads: "t" drew `NaN:NaN` in the pane
    (review 3 N8), and 2026-W48-2, 2026-12-01T10 or +00 passed fromisoformat and still gave Date.parse NaN (review 4 N10)."""
    if not isinstance(v, str) or not INSTANT.fullmatch(v):
        return None
    try:
        datetime.datetime.fromisoformat(v[:-1] + "+00:00" if v.endswith("Z") else v)
    except ValueError:
        return None
    return v


def fold(e, seen, j, bucket_of):
    """One transcript object into its entry: once per message id; what is read and what is damaged is usage_line.message_use's."""
    use = message_use(j)
    if use is BAD:
        e["bad"] += 1
    if use is BAD or use is SKIP:
        return
    ident, model, u = use
    speed = u.get("speed")
    if ident is not None:
        if ident in seen:
            return
        seen.add(ident)
        e["seen"].append(ident)
    t = usage_tokens(u)
    add(e["totals"], t)
    add(e["by_bucket"].setdefault(bucket_of(model, speed, t["in"] + t["cache_read"] + t["cache_write_5m"] + t["cache_write_1h"]), zero()), t)
    e["calls"] += 1
    e["last"] = {"ts": instant(j.get("timestamp")),"model": model, "ttl1h": t["cache_write_1h"] > 0 or e["last"].get("ttl1h") is True}


def rows(messages):
    """{"<role>/<model>": {"requests": n, <token kinds>}} of (role, message) pairs, a message being that of an assistant line:
    what is read and what is damaged is usage_line.message_use's; an id is counted once, for the role that showed it first."""
    out, seen = {}, set()
    for role, m in messages:
        use = message_use({"type": "assistant", "message": m})
        if use is BAD or use is SKIP or use[0] in seen:
            continue
        ident, model, u = use
        if ident is not None:
            seen.add(ident)
        row = out.setdefault("%s/%s" % (role, model), dict(zero(), requests=0))
        row["requests"] += 1
        add(row, usage_tokens(u))
    return out


def read_line(e, seen, line, bucket_of):
    if b'"usage"' not in line:
        return
    try:
        j = json.loads(line)
    except ValueError:
        e["bad"] += 1  # a torn or damaged usage line: skipped and shown, never silent
        return
    if not isinstance(j, dict):
        e["bad"] += 1  # a usage line that is no object is damaged too (review 3 N7)
        return
    fold(e, seen, j, bucket_of)


def scan(path, files, bucket_of):
    """New complete lines of one file folded into its saved entry; chunks end at the last newline, a longer line is skipped."""
    size = os.path.getsize(path)
    e = files.get(path)  # trusted whole: load_state passed it only under this writer's seal (D-7)
    if e is None or size < e["offset"]:  # shrank: rescan
        e = fresh()
    seen = set(e["seen"])
    with open(path, "rb") as f:
        while size > e["offset"]:
            f.seek(e["offset"])
            buf = f.read(min(CHUNK, size - e["offset"]))
            end = buf.rfind(b"\n")
            if end < 0 and len(buf) < CHUNK:
                break
            if end < 0:
                e["offset"] += len(buf)
                continue
            for line in buf[:end].split(b"\n"):
                read_line(e, seen, line, bucket_of)
            e["offset"] += end + 1
    e["seen"] = e["seen"][-SEEN_KEEP:]
    files[path] = e
    return e


def find(projects, sid):
    hit = glob.glob(os.path.join(glob.escape(projects), "*", sid + ".jsonl"))
    return hit[0] if hit else None


def config_base():
    return os.environ.get("CLAUDE_CONFIG_DIR") or os.path.join(os.path.expanduser("~"), ".claude")


def transcripts(sid, base=None):
    """[main transcript] + its subagents' ones, [] when the host has none; the one road of band and retro (AR-13, t-9576 F7)."""
    projects = os.path.join(base or config_base(), "projects")
    main = find(projects, sid)
    if main is None:
        return []
    return [main] + sorted(glob.glob(os.path.join(glob.escape(os.path.dirname(main)), glob.escape(sid), "subagents", "*.jsonl")))


def everything(base=None):
    """Every transcript of the computer: a session's own file before its workers', older first, so a copied reply is counted
    where it was first said; a file gone since the listing is left out."""
    projects = os.path.join(base or config_base(), "projects")
    found = []
    for path in glob.glob(os.path.join(glob.escape(projects), "**", "*.jsonl"), recursive=True):
        with contextlib.suppress(OSError):
            found.append((os.path.basename(path).startswith("agent-"), os.path.getmtime(path), path))
    return [path for _, _, path in sorted(found)]


def object_of(line):
    try:
        j = json.loads(line)
    except (ValueError, RecursionError):
        return None
    return j if isinstance(j, dict) else None


def objects(path, kinds):
    """The objects of one file, a line at a time; a line whose leading type is outside kinds is passed unparsed. None stands
    for what cannot be read (a cut line, no object, no file), so the caller counts it."""
    head = '{"type":"'
    try:
        with open(path, encoding="utf-8", errors="replace") as f:
            for line in f:
                if line.startswith(head) and line[len(head):].split('"', 1)[0] not in kinds:
                    continue
                yield object_of(line)
    except OSError:
        yield None


def codex_total(j):
    """(input, cached input, output) of a Codex token_count object, else None."""
    info = j.get("payload")
    info = info.get("info") if isinstance(info, dict) else None
    total = info.get("total_token_usage") if isinstance(info, dict) else None
    if not isinstance(total, dict):
        return None
    return tuple(count(total.get(k)) for k in ("input_tokens", "cached_input_tokens", "output_tokens"))


def codex(path):
    """(timestamp, model, tokens by KINDS) for each growth of a Codex session's running total; None for a line that cannot be read."""
    model, before = "codex", (0, 0, 0)
    for j in objects(path, ("turn_context", "event_msg")):
        if j is None:
            yield None
            continue
        payload = j.get("payload")
        if j.get("type") == "turn_context" and isinstance(payload, dict) and isinstance(payload.get("model"), str):
            model = payload["model"] or model
        now = codex_total(j)
        if now is None:
            continue
        said, cached, out = (max(0, a - b) for a, b in zip(now, before))
        before = now
        if said or cached or out:
            yield j.get("timestamp"), model, dict(zero(), **{"in": max(0, said - cached), "cache_read": cached, "out": out})


def bucket_name(prices, model, speed, prompt):
    """The rate bucket of one reply; the model itself where there is no price module or it refuses."""
    if prices.module is None:
        return model
    try:
        return prices.module.bucket(model, speed, prompt, prices.rates)
    except ratchets.Refuse:
        return model  # the refusal itself is shown by money(); the stamp rescans once the file is fixed


Prices = collections.namedtuple("Prices", "module rates table why")  # table: rates as the project writes it


def load_price(root, rel):
    """(module, why): a module with bucket and compute that refuses by ratchets.Refuse; never raising, the pane must stand."""
    path = os.path.join(root, *rel.split("/"))
    sys.path.append(os.path.dirname(path))  # its own neighbours; appended: no name of ours changes its meaning
    try:
        spec = importlib.util.spec_from_file_location("project_price_module", path)
        module = importlib.util.module_from_spec(spec)
        sys.modules[spec.name] = module  # under a name of its own: a dataclass looks its module up here
        spec.loader.exec_module(module)
        if callable(module.bucket) and callable(module.compute):
            return module, ""
        return None, "price_module %s: bucket and compute must be functions" % rel
    except (Exception, SystemExit) as exc:
        return None, "price_module %s cannot be loaded (%s)" % (rel, type(exc).__name__)


def prices(root):
    """The project's price module and table, or why there is no price; a status line stops on no fault of its own keys."""
    try:
        own = project.read(root, ("price_module", "rates"), out=lambda text: print(text, file=sys.stderr))
    except project.Broken as exc:
        return Prices(None, None, None, "; ".join(str(exc).splitlines()))
    for key, thing in (("price_module", "price module"), ("rates", "price table")):
        if own[key] is None:
            return Prices(None, None, None, "this project keeps no %s: not judged" % thing)
    module, why = load_price(root, own["price_module"])
    return Prices(module, os.path.join(root, *own["rates"].split("/")), own["rates"], why)


def rates_tag(prices):
    """The rates file and the loaded price module's file (critic F4), read once per run before the scan: a tag taken at write
    time sealed buckets cut under the old rates as current (review 3 N6, AR-27)."""
    flag = ":-"
    if prices.module:
        try:  # another module cuts other buckets: its path, time and size seal the state as the rates file's do
            st = os.stat(prices.module.__file__)
            flag = ":p:%s:%d:%d" % (prices.module.__file__, st.st_mtime_ns, st.st_size)
        except OSError:
            pass
    try:
        st = os.stat(prices.rates or "")
        return "%d:%d%s" % (st.st_mtime_ns, st.st_size, flag)
    except OSError:
        return "none" + flag


def stamp(tag, files):
    """The state's seal for writer and reader (D-7): version, the run's rates tag, sha256 of the entries."""
    return {"v": VERSION, "stamp": tag, "sha256":hashlib.sha256(json.dumps(files, sort_keys=True, separators=(",", ":")).encode()).hexdigest()}


def load_state(path, tag):
    """Entries only under this writer's seal; any other content is {}, a full rescan: per-field checks never ended (D-7, AR-27)."""
    try:
        with open(path, encoding="utf-8") as f:
            s = json.load(f)
        if not isinstance(s, dict) or set(s) != {"v", "stamp", "sha256", "files"} or not isinstance(s["files"], dict):
            return {}
        want = stamp(tag, s["files"])
    except (OSError, ValueError, RecursionError):
        return {}
    return s["files"] if s["v"] == want["v"] and s["stamp"] == want["stamp"] and s["sha256"] == want["sha256"] else {}


def priced(t):
    return {"in": t["in"], "out": t["out"], "cache_read": t["cache_read"], "cache_write": t["cache_write_5m"], "cache_write_1h": t["cache_write_1h"]}


def money(buckets, prices, at=None):
    """B4's one source: a figure only when an exact row priced every bucket; else the buckets with no row, or why not.
    at: the day (YYYY-MM-DD) whose tariff prices them; without it the module's own today."""
    if not buckets:
        return {}
    if prices.module is None:
        return {"no_rates": prices.why}
    compute = prices.module.compute if at is None else functools.partial(prices.module.compute, at=at)
    rates = prices.rates
    try:
        # one bucket per call so every bucket with no row is named, not only the first (r1 F8); a bucket's own text, so a prefix never matches
        missing = [b for b, t in buckets.items() if str(compute({b: priced(t)}, path=rates)["price"]).startswith("unmeasured: no rate for " + b)]
        if missing:
            return {"unknown_rate": sorted(missing)}
        res = compute({b: priced(t) for b, t in buckets.items()}, path=rates)
    except ratchets.Refuse as exc:
        return {"no_rates": str(exc)}  # B4's own refusal text, tokens kept
    if "rate_rows" not in res:
        why = res["price"].replace("unmeasured: ", "", 1)
        return {"no_rates": "no %s" % prices.table if why == "no rates file" else why}
    dates = sorted(res["rate_rows"].values())
    return {"price": res.get("price"), "currency": res["currency"], "tariff_from": dates[0], "tariff_to": dates[-1]}


def report(sid, root, tmp, prices):
    if not isinstance(sid, str) or not SID.fullmatch(sid):
        return {"error": "no session id"}
    projects = os.path.join(root, "projects")
    found = transcripts(sid, root)
    if not found:
        return {"error": "transcript not found", "root": projects}
    main = found[0]
    state_path = os.path.join(tmp, "cost-band-%s.json" % sid)
    tag = rates_tag(prices)  # once, before any bucket is cut: the same value seals the write
    files = load_state(state_path, tag)
    bucket_of = functools.partial(bucket_name, prices)
    m = scan(main, files, bucket_of)
    subs = [scan(p, files, bucket_of) for p in found[1:]]
    sub, buckets, fed = zero(), {}, zero()
    for e in subs:
        add(sub, e["totals"])
    for e in [m] + subs:
        add(fed, e["totals"])
        for b, t in e["by_bucket"].items():
            add(buckets.setdefault(b, zero()), t)
    try:
        with open(state_path, "w", encoding="utf-8") as f:
            json.dump(dict(stamp(tag, files), files=files), f)
    except OSError:
        pass  # the state is a cache: a failed write only costs a rescan
    divisor = fed["in"] + fed["cache_read"] + fed["cache_write_5m"] + fed["cache_write_1h"]
    out = {"model": m["last"].get("model"), "last_ts": m["last"].get("ts"), "ttl_ms": 3600000 if m["last"].get("ttl1h") else 300000,
           "main": m["totals"], "sub": sub, "agents": sum(1 for e in subs if e["calls"] > 0),
           "cache_hit": fed["cache_read"] / divisor if divisor else None, "bad_lines": m["bad"] + sum(e["bad"] for e in subs)}
    out.update(money(buckets, prices))
    return out


def main(argv):
    sid = argv[0] if argv else None
    base = config_base()
    with contextlib.redirect_stdout(sys.stderr):  # the pane reads stdout as JSON: a print of the price module is no part of it
        out = report(sid, base, tempfile.gettempdir(), prices(ROOT))
    print(json.dumps(out))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
