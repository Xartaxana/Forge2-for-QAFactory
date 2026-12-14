# Decision-first controls: L-30 and L-437PKP

2026-12-14, Dot on Linux; public checkout `7451c6b`, local temporary input, no host transcript or model call. Budget: 10 minutes per probe; stop at the distinguishing control. The combined replay command took 0.1 s in this checkout; reviewer time and avoided rework were not measured.

| Card | Fork set before the run | Observed | Decision and limit |
|---|---|---|---|
| L-30 | Can the two existing readers share a single counting policy, or must the parsing be separated from folding? | Consecutive repeat: hook/panel = 30/30. Interleaved repeat: 40/30. | Share decoding first; do not silently substitute one counter for the other. The hook assumes consecutive duplicates; the panel deduplicates the replay per file within its retained history. The interleaved case is synthetic and does not show that a real host emits it. Recheck with an approved trace before deciding to align the folds. |
| L-437PKP | Is the saved trail probe evidence of a particular file, or only a coarse hint? | For a claim of `factory/RULES.md`, the exact name gives 0 flags, a hit in another directory also gives 0, and a missing basename gives 1. | The basename result cannot corroborate a path or a read. Use it as a hint only; when L-30 lands, preserve the cross-directory control before judging any path-level check. No real worker's report was run in this replay. |

Reproduce from the repo root using only the two existing readers and the saved predicate:

```sh
python -B - <<'PY'
import ast, json, os, sys, tempfile
from pathlib import Path
sys.path[:0] = ["forge/hooks", "forge/tools"]
import budget, band

source = Path("measure/runs/20261212-trail-unbacked-probe/probe.py").read_text()
pred = next(n.value for n in ast.walk(ast.parse(source))
            if isinstance(n, ast.Assign)
            and any(isinstance(t, ast.Name) and t.id == "bad" for t in n.targets))
for observed in ["factory/RULES.md", "other/RULES.md", "another/file.md"]:
    flags = eval(compile(ast.Expression(pred), "<trail predicate>", "eval"),
                 {"os": os, "blob": observed, "paths": ["factory/RULES.md"]})
    print("L-437PKP", observed, "flags", len(flags))

def row(ident, count):
    return json.dumps({"type": "assistant", "message": {
        "id": ident, "model": "fixture-model", "usage": {"input_tokens": count}}})

with tempfile.TemporaryDirectory() as temp:
    path = Path(temp) / "trace.jsonl"
    a, b = row("a", 10), row("b", 20)
    for name, rows in [("consecutive", [a, a, b]), ("interleaved", [a, b, a])]:
        path.write_text("\n".join(rows) + "\n")
        state = {"offset": 0, "ctx": None, "spend": 0, "last_id": None}
        if not budget.scan(path, state):
            raise RuntimeError("could not read the replay fixture")
        result = band.scan(str(path), {}, lambda *_: "fixture")
        print("L-30", name, "hook/panel", budget.spend_text(state), result["totals"]["in"])
PY
```
