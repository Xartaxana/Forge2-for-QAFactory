<!-- card: C0-4 -->
# Three-arm story pilot: plan only

**Unmeasured.** This is a local rehearsal, not a result of A27 or cr-1. Compare one frozen story across three conditions, not against an unrelated free-request baseline. Two fresh slots per condition; each slot gets its own run, clean copy and stand reset. Before a real run those conditions must be verified, not just declared.

- `free`: one ordinary request. No package or factory entry.
- `free+factory`: the same request, with the installed package and its entry. The agent chooses what to do; no stage is started by the operator.
- `factory`: the standard story route, not `factory-led`. Same package, retained skills and knowledge as `free+factory`, distinct launcher prompt, no free entry. A local preview or replay is not a launch.

## Try it with synthetic inputs

Run the following Python in a new scratch directory to create a disposable `plan.json`. These hashes identify fixture labels, not real project bytes. Do not put keys, commands, credentials, raw transcripts or answers in a plan.

```python
import hashlib, json
from pathlib import Path

def digest(label):
    return hashlib.sha256(label.encode()).hexdigest()

shared = {k: digest(k) for k in
          "story answers truth commits stand build seed_command data allowed_tools rights limits".split()}
shared.update(project="fixture", model="model-1", harness="test 1", effort="high", variant="plain", mode="comparison", seed="none")
free = dict(shared, prompt=digest("request"), package="none", entry_line="none", skills="n/a", knowledge="none", path="free")
plus = dict(free, package=digest("package"), entry_line=digest("entry"), skills="kept", knowledge=digest("context"))
flow = dict(plus, prompt=digest("launcher"), entry_line="none", path="launcher")
arms = [("free", free), ("free+factory", plus), ("factory", flow)]
runs = [dict(run=f"r{i}", copy=f"c{i}", reset=f"s{i}", arm=name, fingerprint=fp)
        for i, (name, fp) in enumerate(arms + arms[::-1])]
with Path("plan.json").open("x", encoding="utf-8") as out:
    json.dump({"schema": "story-plan/1", "runs": runs}, out, indent=2)
```

From the repository root, run `python -B measure/tools/arm.py check-story <path-to-plan.json>`. Exit 0 prints `unmeasured: plan only (6 slots, no launches)`; exit 2 refuses an invalid plan. Change the last row's stand digest to another SHA-256 to see a refusal. IDs are distinct within each of `run`, `copy`, `reset`: 1–64 lowercase ASCII letters, digits, hyphens or underscores, starting with a letter or digit.

The shared digests identify the story, answer set, truth version, source revisions, stand, build, seed command, initial data, allowed tools, rights and budgets. `seed` is a patch SHA-256 or `none`. Use lowercase SHA-256 for all digests. `variant` is `plain`, `return` or `env_down` (A30), not the arm. All other shared fields must agree exactly. The checker reads only the manifest. It verifies consistency, not honesty, isolation or permissions; it never creates copies, runs the harness or scores evidence.

## Before measuring

Keep [cr-1](../../../forge/specs/20261213-free-first.md) separate. Require [host evidence and overhead controls](../phase4/free-path/safety/README.md), the flow safety checks, an approved story and tests location, and the remaining [A27 prerequisites](../../../forge/specs/20261126-forge2-light-factory-spec-part7.md). Freeze inputs and private judging criteria before running. Verify fresh copies, resets and fingerprints independently. Blind judges to arm and order, use both orders and judge controls. Report missed expectations, false alarms, evidence, verdict, repeatability, time, tokens, cost and questions. Unverified effects stay unmeasured.
