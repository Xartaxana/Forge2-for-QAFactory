"""Local Claude Code and Codex usage inside one stretch of time, by model. For calibrating the plan limit.

Usage: python window.py <from, ISO UTC> <to, ISO UTC or "now"> [--record <limit % all models> <limit % Fable> <note>]
Example: python window.py 2026-12-28T21:00:00Z now --record 12 15 "local work only"
Reads only ~/.claude/projects and ~/.codex/sessions; with --record appends one line to readings.jsonl beside this file.
One model reply is counted once (by its message id), with the usage of its last written line.
"""
import collections
import datetime
import glob
import json
import os
import sys

HOME = os.path.expanduser("~")


def parse(s):
    if s == "now":
        return datetime.datetime.now(datetime.timezone.utc)
    return datetime.datetime.fromisoformat(s.replace("Z", "+00:00"))


start, end = parse(sys.argv[1]), parse(sys.argv[2])
best = {}
files = [f for f in glob.glob(os.path.join(HOME, ".claude", "projects", "**", "*.jsonl"), recursive=True) if os.path.getmtime(f) >= start.timestamp() - 60]
for f in files:
    try:
        fh = open(f, encoding="utf-8", errors="replace")
    except OSError:
        continue
    with fh:
        for line in fh:
            if '"usage"' not in line or '"assistant"' not in line:
                continue
            try:
                r = json.loads(line)
            except Exception:
                continue
            m = r.get("message")
            if r.get("type") != "assistant" or not isinstance(m, dict) or not isinstance(m.get("usage"), dict):
                continue
            try:
                ts = parse(r.get("timestamp") or "")
            except Exception:
                continue
            if not (start <= ts < end) or m.get("model") == "<synthetic>":
                continue
            u = m["usage"]
            row = (m.get("model") or "unknown", int(u.get("input_tokens") or 0), int(u.get("output_tokens") or 0),
                   int(u.get("cache_creation_input_tokens") or 0), int(u.get("cache_read_input_tokens") or 0))
            mid = m.get("id") or r.get("uuid")
            if mid not in best or row[2] > best[mid][2]:
                best[mid] = row
by = collections.defaultdict(lambda: [0, 0, 0, 0, 0])
for model, i, o, cw, cr in best.values():
    b = by[model]
    b[0] += i; b[1] += o; b[2] += cw; b[3] += cr; b[4] += 1

# Codex: the session total is cumulative, so take the growth between events that fall inside the stretch
for f in glob.glob(os.path.join(HOME, ".codex", "sessions", "**", "*.jsonl"), recursive=True):
    if os.path.getmtime(f) < start.timestamp() - 60:
        continue
    model, prev = "codex", None
    for line in open(f, encoding="utf-8", errors="replace"):
        if '"turn_context"' in line[:200]:
            try:
                model = (json.loads(line).get("payload") or {}).get("model") or model
            except Exception:
                pass
            continue
        if '"token_count"' not in line:
            continue
        try:
            r = json.loads(line)
            tot = ((r.get("payload") or {}).get("info") or {}).get("total_token_usage")
            ts = parse(r.get("timestamp") or "")
        except Exception:
            continue
        if not isinstance(tot, dict):
            continue
        now = (int(tot.get("input_tokens") or 0), int(tot.get("cached_input_tokens") or 0), int(tot.get("output_tokens") or 0))
        d = now if prev is None else tuple(max(0, a - b) for a, b in zip(now, prev))
        prev = now
        if start <= ts < end and sum(d):
            b = by[model]
            b[0] += max(0, d[0] - d[1]); b[1] += d[2]; b[3] += d[1]; b[4] += 1

total = [sum(v[k] for v in by.values()) for k in range(5)]
print("from %s to %s, files read %d" % (start.isoformat(), end.isoformat(), len(files)))
print("%-28s %12s %12s %14s %16s %8s" % ("model", "input", "output", "cache write", "cache read", "replies"))
for model, v in sorted(by.items(), key=lambda kv: -sum(kv[1][:4])):
    print("%-28s %12d %12d %14d %16d %8d" % (model, *v))
print("%-28s %12d %12d %14d %16d %8d" % ("all", *total))
print("tokens with cache %d, without cache %d" % (sum(total[:4]), total[0] + total[1]))

if "--record" in sys.argv:
    k = sys.argv.index("--record")
    rec = {"taken": datetime.datetime.now(datetime.timezone.utc).isoformat(timespec="seconds"), "from": start.isoformat(), "to": end.isoformat(),
           "limit_all_pct": float(sys.argv[k + 1]), "limit_fable_pct": float(sys.argv[k + 2]), "note": sys.argv[k + 3] if len(sys.argv) > k + 3 else "",
           "by_model": {m: v for m, v in by.items()}}
    path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "readings.jsonl")
    with open(path, "a", encoding="utf-8") as fh:
        fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
    print("recorded in", path)
