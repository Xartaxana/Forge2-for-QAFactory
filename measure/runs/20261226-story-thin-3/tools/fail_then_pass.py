# card: L-698CWD
# How many expected results of a story's record had a `failed` result and a later `passed` one (D-156CWD): counts only, no text of a record.
# Usage: python -B measure/runs/20261226-story-thin-3/tools/fail_then_pass.py <run> [<run> ...]
import json, sys
from collections import Counter, defaultdict
from pathlib import Path

for name in sys.argv[1:]:
    home = Path("C:/QAFactory/" + "mybooks-" + "runs", name, "free+factory/test-automation-framework/.light-factory/free")
    rows = json.loads(next(home.glob("*/record.yaml")).read_text("utf-8"))["rows"]
    replaced = {row["supersedes"] for row in rows if row.get("supersedes")}
    words, standing = defaultdict(list), Counter()
    for row in sorted((row for row in rows if row["section"] == "results"), key=lambda row: row["seq"]):
        words[row["fields"]["obligation"]].append(row["fields"]["result"])
        standing[row["fields"]["obligation"]] += row["id"] not in replaced and row["state"] == "live"
    later = sum("failed" in seq and "passed" in seq[seq.index("failed"):] for seq in words.values())
    print(f"{name}: {len(words)} expected results, a failed and a later passed: {later}, more than one standing row: {sum(n > 1 for n in standing.values())}")
    print("  the words in order:", ", ".join(f"{n} x {seq}" for seq, n in Counter(" > ".join(seq) for seq in words.values()).most_common()))
