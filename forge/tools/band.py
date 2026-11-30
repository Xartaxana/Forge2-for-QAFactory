# card: B12
"""The cost band's one counter (B12; replaces the old tally.mjs): tokens per bucket from a session's transcripts, the price from B4.

band.py <session-id>   prints one JSON object: model, last_ts, ttl_ms, main, sub, agents, cache_hit, bad_lines,
                       and one of price+currency+tariff_from+tariff_to | unknown_rate | no_rates (display only, never written anywhere).
No rate, price table or multiplier lives here: every figure of money is price.compute's, buckets are price.bucket's (exact model match)."""
import glob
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
KINDS = ("in", "out", "cache_read", "cache_write_5m", "cache_write_1h")
CHUNK = 16 * 1024 * 1024
SEEN_KEEP = 5000


def zero():
    return dict.fromkeys(KINDS, 0)


def fresh():
    return {"offset": 0, "totals": zero(), "by_bucket": {}, "seen": [], "last": {}, "calls": 0, "bad": 0}


def tally_ok(t):
    return isinstance(t, dict) and set(t) == set(KINDS) and all(isinstance(v, int) and not isinstance(v, bool) and v >= 0 for v in t.values())


def valid(e):
    """A state entry of this schema; anything else is rescanned from 0, never trusted (a wrong offset would miscount silently).
    The contents are checked too: a shape-valid entry with empty totals or a non-str seen id would crash the fold (critic F2)."""
    return (isinstance(e, dict) and all(isinstance(e.get(k), type(v)) for k, v in fresh().items()) and e["offset"] >= 0
            and tally_ok(e["totals"]) and all(tally_ok(t) for t in e["by_bucket"].values()) and all(isinstance(i, str) for i in e["seen"]))


def count(v):
    return v if isinstance(v, int) and not isinstance(v, bool) and v >= 0 else 0


def usage_tokens(u):
    cc = u.get("cache_creation") if isinstance(u.get("cache_creation"), dict) else {}
    c5, c1 = cc.get("ephemeral_5m_input_tokens"), cc.get("ephemeral_1h_input_tokens")
    # older lines have no TTL split: the whole write counts as 5m
    w5 = count(c5) if c5 is not None else (count(u.get("cache_creation_input_tokens")) if c1 is None else 0)
    return dict(zip(KINDS, (count(u.get("input_tokens")), count(u.get("output_tokens")), count(u.get("cache_read_input_tokens")), w5, count(c1))))


def add(total, t):
    for k in KINDS:
        total[k] += t[k]


def fold(e, seen, j, bucket_of):
    """One transcript object into its entry: once per message id; `<synthetic>` and lines without usage skipped (carried rules)."""
    m = j.get("message") if isinstance(j.get("message"), dict) else {}
    u, model = m.get("usage"), m.get("model")
    if j.get("type") != "assistant" or not isinstance(u, dict) or not isinstance(model, str) or not model or model == "<synthetic>":
        return
    speed = u.get("speed")
    if speed is not None and not isinstance(speed, str):
        e["bad"] += 1  # a wrong-typed speed cannot name a bucket: the line is counted, never folded
        return
    ident = next((i for i in (m.get("id"), j.get("requestId"), j.get("uuid")) if isinstance(i, str) and i), None)
    if ident is not None:
        if ident in seen:
            return
        seen.add(ident)
        e["seen"].append(ident)
    t = usage_tokens(u)
    add(e["totals"], t)
    add(e["by_bucket"].setdefault(bucket_of(model, speed, t["in"] + t["cache_read"] + t["cache_write_5m"] + t["cache_write_1h"]), zero()), t)
    e["calls"] += 1
    e["last"] = {"ts": j.get("timestamp"), "model": model, "ttl1h": t["cache_write_1h"] > 0 or e["last"].get("ttl1h") is True}


def read_line(e, seen, line, bucket_of):
    if b'"usage"' not in line:
        return
    try:
        j = json.loads(line)
    except ValueError:
        e["bad"] += 1  # a torn or damaged usage line: skipped and shown, never silent
        return
    if isinstance(j, dict):
        fold(e, seen, j, bucket_of)


def scan(path, state, bucket_of):
    """New complete lines of one file folded into its saved entry; chunks end at the last newline, a longer line is skipped."""
    size = os.path.getsize(path)
    e = state["files"].get(path)
    if not valid(e) or size < e["offset"]:  # shrank: rescan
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
    state["files"][path] = e
    return e


def find(projects, sid):
    hit = glob.glob(os.path.join(glob.escape(projects), "*", sid + ".jsonl"))
    return hit[0] if hit else None


def stamp(rates):
    # whether price.py imported is part of the stamp: buckets cached while it was absent are bare model ids (critic F4)
    flag = ":p" if price else ":-"
    try:
        st = os.stat(rates)
        return "%d:%d%s" % (st.st_mtime_ns, st.st_size, flag)
    except OSError:
        return "none" + flag


def load_state(path, want):
    """Saved offsets and tokens, or an empty state: absent, unreadable, another schema or another rates file is a full rescan."""
    try:
        with open(path, encoding="utf-8") as f:
            s = json.load(f)
    except (OSError, ValueError):
        return {"v": 1, "stamp": want, "files": {}}
    if not isinstance(s, dict) or s.get("v") != 1 or s.get("stamp") != want or not isinstance(s.get("files"), dict):
        return {"v": 1, "stamp": want, "files": {}}
    return s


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
    main = find(projects, sid)
    if main is None:
        return {"error": "transcript not found", "root": projects}
    state_path = os.path.join(tmp, "cost-band-%s.json" % sid)
    state = load_state(state_path, stamp(rates))

    def bucket_of(model, speed, prompt):
        if price is None:
            return model
        try:
            return price.bucket(model, speed, prompt, rates)
        except price.ratchets.Refuse:
            return model  # the refusal itself is shown by money(); the stamp rescans once the file is fixed

    m = scan(main, state, bucket_of)
    subs = [scan(p, state, bucket_of) for p in sorted(glob.glob(os.path.join(glob.escape(os.path.dirname(main)), sid, "subagents", "*.jsonl")))]
    sub, buckets, fed = zero(), {}, zero()
    for e in subs:
        add(sub, e["totals"])
    for e in [m] + subs:
        add(fed, e["totals"])
        for b, t in e["by_bucket"].items():
            add(buckets.setdefault(b, zero()), t)
    try:
        with open(state_path, "w", encoding="utf-8") as f:
            json.dump(state, f)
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
    base = os.environ.get("CLAUDE_CONFIG_DIR") or os.path.join(os.path.expanduser("~"), ".claude")
    rates = price.RATES if price else os.path.join(ROOT, "measure", "rates.yaml")
    print(json.dumps(report(sid, base, tempfile.gettempdir(), rates)))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
