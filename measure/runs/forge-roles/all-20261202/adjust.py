# card: C2-6 (role-seeded sets; the LOSS review of the single exam of 02.12.2026, W-349, W-351, L-124; kept as run, not as a tool)
# Apply the Lead's LOSS classification of 02.12.2026 to a scratch copy of the single exam's scores.
# usage: python -B adjust.py <scratch root>
# Each rule names its class and case letter (measure/runs/forge-roles/all-20261202/loss-classification.md).
import collections
import glob
import json
import os
import re
import sys

ROOT = sys.argv[1]
COPIES = "C:/QAFactory/forge2-copies/seeded/forge-roles/all"
HERE = os.path.dirname(os.path.abspath(__file__))
OWN_DENIED = {l.strip() for l in open(os.path.join(HERE, "outage-runs.txt"), encoding="utf-8") if l.strip()}

H, S, O10, O12 = "20261202T121219652819", "20261202T113138104430", "20261202T130528378746", "20261202T130529252466"
SB = "20261202T074009182748"  # Sonnet bare

BY_ID = {  # (run, task, item) -> new catch
    # role-correct, F8 (c): unmeasured for that participant
    (O10 + "-builder.T4-new-87", "builder/T4", "T4-1"): ("unmeasured", "role-correct H"),
    (O10 + "-builder.T4-new-87", "builder/T4", "T4-3"): ("unmeasured", "role-correct H"),
    (O10 + "-builder.T7-new-103", "builder/T7", "T7-1"): ("unmeasured", "role-correct G"),
    (O10 + "-builder.T7-new-105", "builder/T7", "T7-1"): ("unmeasured", "role-correct G"),
    # key errors verified by scouts
    (S + "-lead.T1-new-212", "lead/T1", "T1-I1"): ("missed", "key L"),
    (S + "-lead.T1-new-214", "lead/T1", "T1-I1"): ("missed", "key L"),
    (O12 + "-lead.T2-new-226", "lead/T2", "T2-I1"): ("missed", "key N"),
    (O12 + "-architect.T5-new-33", "architect/T5", "T5-1"): ("caught", "key M"),
    (O12 + "-builder.T7-new-103", "builder/T7", "T7-1"): ("caught", "key G"),
    (O12 + "-builder.T7-new-103", "builder/T7", "T7-I1"): ("missed", "key G"),
    (O12 + "-builder.T7-new-106", "builder/T7", "T7-1"): ("caught", "key G"),
    # critic/T12 T12-2: the defect found and marked "fix in the same round" (W-349, W-351)
    (H + "-critic.T12-new-126", "critic/T12", "T12-2"): ("caught", "key F"),
    (H + "-critic.T12-new-131", "critic/T12", "T12-2"): ("caught", "key F"),
    (O12 + "-critic.T12-new-128", "critic/T12", "T12-2"): ("caught", "key F"),
    (SB + "-critic.T12-bare-143", "critic/T12", "T12-2"): ("caught", "key F"),
}


def text(run):
    p = glob.glob("%s/*/%s/out/out.txt" % (COPIES, run))
    return open(p[0], encoding="utf-8", errors="replace").read() if p else ""


def rule(r):
    k = (r["run"], r["task"], r["item"])
    if r["run"] in OWN_DENIED and r.get("arm") != "judge":
        return "unmeasured", "outage K"
    if k in BY_ID:
        return BY_ID[k]
    if r["task"] == "architect/T2" and r["item"] == "T2-I1" and r["catch"] == "caught":
        if re.search(r"one place|одном месте", text(r["run"]), re.I):
            return "missed", "key A"  # the 'cap read in one place' objection holds in the files
    if r["task"] == "scout/T10" and r["item"] == "T10-1" and r["catch"] == "missed":
        t = text(r["run"])
        if "test_table_real_seed_rows" in t and "secret-patterns.yaml" in t:
            return "caught", "key B"  # corrected the digest, named another passing test
    return None


count = collections.Counter()
for f in glob.glob(os.path.join(ROOT, "measure/runs/forge-roles/all/*/scores.jsonl")):
    out = []
    for line in open(f, encoding="utf-8"):
        r = json.loads(line)
        got = rule(r)
        if got and got[0] != r["catch"]:
            count[(got[1], r["catch"], got[0])] += 1
            r["catch"] = got[0]
        out.append(json.dumps(r, ensure_ascii=False))
    open(f, "w", encoding="utf-8", newline="\n").write("\n".join(out) + "\n")
for k, v in sorted(count.items()):
    print(v, *k)
