# card: L-582NRG (emergency stop: wall time and step counts of real free requests, from their own records)
"""Reads every free request record under a runs root: seconds from the first row to the last, and row counts by kind."""
import collections, datetime, glob, json, os, sys

def at(row):
    t = row.get("at", "")
    if not t:
        return None
    t = t.replace("Z", "+00:00")
    head, _, frac = t.partition(".")
    if frac:
        digits = "".join(c for c in frac if c.isdigit())
        zone = frac[len(digits):]
        t = head + "." + digits[:6].ljust(6, "0") + zone
    return datetime.datetime.fromisoformat(t)

def main(root):
    files = sorted(glob.glob(os.path.join(root, "**", ".light-factory", "free", "*", "stages.jsonl"), recursive=True))
    print("records:", len(files), "under", root)
    for f in files:
        rows = [json.loads(line) for line in open(f, encoding="utf-8") if line.strip()]
        times = [t for t in (at(r) for r in rows) if t]
        kinds = collections.Counter(r.get("kind", "?") for r in rows)
        span = int((max(times) - min(times)).total_seconds()) if times else -1
        gaps = sorted(int((b - a).total_seconds()) for a, b in zip(times, times[1:]))
        rel = os.path.relpath(os.path.dirname(f), root).replace(os.sep, "/")
        print("%s | span_s %d | longest_gap_s %d | rows %d | stage_start %d | gate_return %d | waiting %d | end %s" % (
            rel, span, gaps[-1] if gaps else 0, len(rows), kinds["stage_start"], kinds["gate_return"], kinds["waiting"],
            ",".join(k for k in ("done", "stopped", "dead_end") if kinds[k]) or "none"))

main(sys.argv[1])
