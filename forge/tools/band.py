# card: B12
"""The cost band's one counter (B12; replaces the old tally.mjs): tokens per bucket from a session's transcripts, the price from B4.

band.py <session-id>   prints one JSON object: model, last_ts, ttl_ms, main, sub, agents, cache_hit, bad_lines,
                       and one of price+currency+tariff_from+tariff_to | unknown_rate | no_rates (display only, never written anywhere).
No rate, price table or multiplier lives here: every figure of money is price.compute's, buckets are price.bucket's (exact model match)."""
import datetime
import glob
import hashlib
import json
import os
import re
import sys
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
try:
    import price
except ImportError:  # B4 not built: the band shows tokens only and says why (frame section 6)
    price = None

SID = re.compile(r"[\w-]+", re.ASCII)  # outside input: a path is never built from anything else
# the one form both fromisoformat and the pane's Date.parse read as an instant (review 4 N10; price.py's DATE guard shape)
# the offset in bounds: fromisoformat read +00:60 as +01:00 and Date.parse gave NaN (review 5 N12)
INSTANT = re.compile(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)", re.ASCII)
KINDS = ("in", "out", "cache_read", "cache_write_5m", "cache_write_1h")
# the one list of token counts usage carries, read by counts_ok and usage_tokens alike: two copies drifted apart (review 5 N15)
TOP = ("input_tokens", "output_tokens", "cache_read_input_tokens", "cache_creation_input_tokens")
TTL = ("ephemeral_5m_input_tokens", "ephemeral_1h_input_tokens")
CHUNK = 16 * 1024 * 1024
SEEN_KEEP = 5000
VERSION = 2  # the state's schema; v1 files were unsealed and are one rescan, no migration (D-7)


def zero():
    return dict.fromkeys(KINDS, 0)


def fresh():
    return {"offset": 0, "totals": zero(), "by_bucket": {}, "seen": [], "last": {}, "calls": 0, "bad": 0}


def natural(v):
    return isinstance(v, int) and not isinstance(v, bool) and v >= 0


def count(v):
    return v if natural(v) else 0


def split(u):
    """The TTL split: absent is {}, present and no dict is None: read as "no split", a 1h write was folded as 5m (review 5 N13)."""
    cc = u.get("cache_creation", {})
    return cc if isinstance(cc, dict) else None


def usage_tokens(u):
    i, o, r, w = (u.get(k) for k in TOP)
    c5, c1 = ((split(u) or {}).get(k) for k in TTL)
    # older lines have no TTL split: the whole write counts as 5m
    w5 = count(c5) if c5 is not None else (count(w) if c1 is None else 0)
    return dict(zip(KINDS, (count(i), count(o), count(r), w5, count(c1))))


def add(total, t):
    for k in KINDS:
        total[k] += t[k]


def counts_ok(u):
    """Every token count usage holds is a natural number; an absent one is 0. A str "1500" was folded as a known 0 (review 4 N11)."""
    cc = split(u)
    return cc is not None and all(natural(d[k]) for d, keys in ((u, TOP), (cc, TTL)) for k in keys if k in d)


def untrusted(u, model):
    """No usage object, model id, speed or counts to name a bucket and its tokens: counted, never folded (review 3 N7, review 4 N11)."""
    speed = u.get("speed") if isinstance(u, dict) else None
    return not isinstance(u, dict) or not isinstance(model, str) or not model or (speed is not None and not isinstance(speed, str)) or not counts_ok(u)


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


def dedup_key(m, j):
    # its own function so fold stays under complexity 15 (dispatch d-2122i limits)
    return next((i for i in (m.get("id"), j.get("requestId"), j.get("uuid")) if isinstance(i, str) and i), None)


def fold(e, seen, j, bucket_of):
    """One transcript object into its entry: once per message id; `<synthetic>` and lines without usage skipped (carried rules)."""
    m = j.get("message", {})
    if j.get("type") != "assistant":
        return
    if not isinstance(m, dict):
        e["bad"] += 1  # a message present and no object is damaged; an absent one stays the silent skip (review 4 N11)
        return
    u, model = m.get("usage"), m.get("model")
    if u is None or model == "<synthetic>":
        return
    if untrusted(u, model):
        e["bad"] += 1
        return
    speed = u.get("speed")
    ident = dedup_key(m, j)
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


def rates_tag(rates):
    """The rates file and price import (critic F4), read once per run before the scan: a tag taken at write time sealed
    buckets cut under the old rates as current (review 3 N6, AR-27)."""
    flag = ":p" if price else ":-"
    try:
        st = os.stat(rates)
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


def money(buckets, rates):
    """B4's one source: a figure only when an exact row priced every bucket; else the buckets with no row, or why not."""
    if not buckets:
        return {}
    if price is None:
        return {"no_rates": "price.py not built"}
    try:
        # one bucket per call so every bucket with no row is named, not only the first (r1 F8); a bucket's own text, so a prefix never matches
        missing = [b for b, t in buckets.items() if str(price.compute({b: priced(t)}, path=rates)["price"]).startswith("unmeasured: no rate for " + b)]
        if missing:
            return {"unknown_rate": sorted(missing)}
        res = price.compute({b: priced(t) for b, t in buckets.items()}, path=rates)
    except price.ratchets.Refuse as exc:
        return {"no_rates": str(exc)}  # B4's own refusal text, tokens kept
    if "rate_rows" not in res:
        why = res["price"].replace("unmeasured: ", "", 1)
        return {"no_rates": "no measure/rates.yaml" if why == "no rates file" else why}
    dates = sorted(res["rate_rows"].values())
    return {"price": res.get("price"), "currency": res["currency"], "tariff_from": dates[0], "tariff_to": dates[-1]}


def report(sid, root, tmp, rates):
    if not isinstance(sid, str) or not SID.fullmatch(sid):
        return {"error": "no session id"}
    projects = os.path.join(root, "projects")
    found = transcripts(sid, root)
    if not found:
        return {"error": "transcript not found", "root": projects}
    main = found[0]
    state_path = os.path.join(tmp, "cost-band-%s.json" % sid)
    tag = rates_tag(rates)  # once, before any bucket is cut: the same value seals the write
    files = load_state(state_path, tag)

    def bucket_of(model, speed, prompt):
        if price is None:
            return model
        try:
            return price.bucket(model, speed, prompt, rates)
        except price.ratchets.Refuse:
            return model  # the refusal itself is shown by money(); the stamp rescans once the file is fixed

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
    out.update(money(buckets, rates))
    return out


def main(argv):
    sid = argv[0] if argv else None
    base = config_base()
    rates = price.RATES if price else os.path.join(ROOT, "measure", "rates.yaml")
    print(json.dumps(report(sid, base, tempfile.gettempdir(), rates)))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
