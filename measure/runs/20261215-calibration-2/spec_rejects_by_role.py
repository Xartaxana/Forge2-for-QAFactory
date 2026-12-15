# card: C1-7 (calibration 2, L-460WAS: spec rejects split by role, 15.12.2026; kept as run, not as a tool)
"""Calibration 2, L-460WAS: the window's spec-class rejects split by the role of the rejected task.
Run from the repo root: python -B measure/runs/20261215-calibration-2/spec_rejects_by_role.py
The kind counts are a keyword reading of the reject notes: an estimate, kinds overlap."""
import collections
import glob
import json
import re

KINDS = (("the Lead's own ruling or edit between attempts", r"Lead's|ruling|my edges|the Lead edits|ruled"),
         ("second homes or siblings the statement did not list", r"second home|two homes|restate|sibling|twice"),
         ("owns too narrow, piece boundary, readers", r"owns|piece|still read|caller"),
         ("a word or decision that arrived after the draft", r"after the draft|after dispatch|arrived|before GQ|under the draft|superseded"),
         ("a base-judged CI job missing from the DoD", r"base-judged|CI on"),
         ("project differs / free agent answers missing", r"project differs|free agent"))
role, rows = {}, []
for path in sorted(glob.glob("logs/journal/*.jsonl")):
    for line in open(path, encoding="utf-8"):
        try:
            r = json.loads(line)
        except ValueError:
            continue
        task = r.get("task")
        if r.get("event") in ("prepare", "dispatch") and task not in role:
            m = re.search(r"\b(builder|designer|critic|scout)\b", json.dumps(r))
            if m:
                role[task] = m.group(1)
        if r.get("event") == "reject" and r.get("cause") == "spec" and "2026-12-08" <= r.get("ts", "")[:10] <= "2026-12-15":
            rows.append((task, r.get("note") or ""))
print("spec rejects in the window:", len(rows), dict(collections.Counter(role.get(t, "?") for t, _ in rows)))
for name, pat in KINDS:
    hit = collections.Counter(role.get(t, "?") for t, n in rows if re.search(pat, n))
    print("%3d %s %s" % (sum(hit.values()), name, dict(hit)))
