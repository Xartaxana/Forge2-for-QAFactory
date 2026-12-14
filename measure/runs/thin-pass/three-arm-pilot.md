<!-- card: C0-4 -->
# Three-arm story pilot: frozen plan and offline Cost check

**Unmeasured.** This is a local rehearsal, not a result of A27 or cr-1. Compare one frozen story across three conditions, not against an unrelated free-request baseline. Two fresh slots per condition; each slot gets its own run, clean copy and stand reset. Before a real run those conditions must be verified, not just declared.

- `free`: one ordinary request. No package or factory entry.
- `free+factory`: the same request, with the installed package and its entry. The agent chooses what to do; no stage is started by the operator.
- `factory`: the standard story route, not `factory-led`. Same package, retained skills and knowledge as `free+factory`, distinct launcher prompt, no free entry. A local preview or replay is not a launch.

## Try it with synthetic inputs

Run this Python (3.10+) in an **empty, private scratch directory**. It freezes a
toy request and its conditions as UTF-8 bytes with no trailing newline.
The synthetic labels below do not attest to any real package, build,
execution or judge. The planned arm and run IDs are reused for a separate
[Cost](cost-pilot.md) import, never as evidence of launches.

```python
import hashlib, json
from pathlib import Path

def digest(value):
    return hashlib.sha256(value.encode("utf-8")).hexdigest()

def write(name, rows):
    with Path(name).open("x", encoding="utf-8", newline="") as out:
        for row in rows:
            print(json.dumps(row, sort_keys=True), file=out)

story = "Check that the empty basket total is zero and one selected item totals its price."
frozen = dict(story=story, answers="fixture units; one item costs 5",
              truth="synthetic basket oracle v1", commits="fixture revision 1",
              stand="offline basket", build="fixture-v1", seed_command="no seed",
              data="empty basket; one item available at 5", allowed_tools="inspect fixture",
              rights="no external writes", limits="no launches")
shared = {k: digest(v) for k, v in frozen.items()}
shared.update(project="fixture", model="claude-opus-5-5", harness="synthetic v1",
              effort="high", variant="plain", mode="comparison", seed="none")
free = dict(shared, prompt=digest(story), package="none", entry_line="none",
            skills="n/a", knowledge="none", path="free")
plus = dict(free, package=digest("fixture package v1"), entry_line=digest("free entry v1"),
            skills="kept", knowledge=digest("fixture context v1"))
flow = dict(plus, prompt=digest("Launch story: " + story), entry_line="none", path="launcher")
arms = [("free", free), ("free+factory", plus), ("factory", flow)]
slots = [("a", ["sa"]), ("c", ["sc"]), ("d", ["sd", "se"]),
         ("d2", ["sflow"]), ("c2", ["sgap"]), ("a2", ["sfree"])]
plan, costs = [], []
for (run, sessions), (arm, fp) in zip(slots, arms + arms[::-1], strict=True):
    plan.append(dict(run=run, copy="copy-"+run, reset="reset-"+run, arm=arm, fingerprint=fp))
    costs.append(dict(run=run, arm=arm, sessions=[dict(id=s) for s in sessions]))
write("plan.json", [dict(schema="story-plan/1", runs=plan)])
# Synthetic shortcut only. Never derive a real association ledger from Cost.
pin = hashlib.sha256(Path("plan.json").read_bytes()).hexdigest()
write("ledger.json", [dict(schema="story-ledger/1", plan_sha256=pin, ticket="fixture", runs=costs[::-1])])
write("runs.json", [dict(schema="cost-pilot/1", ticket="fixture", runs=costs)])

def event(session, request, minute, output=0):
    usage = dict(input_tokens=1000, output_tokens=output, cache_read_input_tokens=0,
                 cache_creation=dict(ephemeral_5m_input_tokens=0, ephemeral_1h_input_tokens=0),
                 server_tool_use=dict(web_search_requests=0), service_tier="standard",
                 inference_geo="global", iterations=[dict(type="message")])
    return dict(type="assistant", sessionId=session, requestId=request,
                timestamp=f"2026-12-13T10:{minute:02d}:00Z",
                message=dict(model=shared["model"], usage=usage))

write("sa.jsonl", [event("sa", "a1", 0), event("sa", "a2", 1)])
write("sc.jsonl", [event("sc", "c1", 0), event("sc", "c2", 3)])
write("sd.jsonl", [event("sd", "d1", 1)])
write("se.jsonl", [event("se", "d1", 2, 1000), event("se", "d2", 3)])
write("sflow.jsonl", [event("sflow", "d3", 4)])
write("sfree.jsonl", [event("sfree", "a3", 5)])
# No sgap.jsonl: the export for the second free+factory slot is missing.
```

From the repository root, run `python -B measure/tools/arm.py check-story <path-to-plan.json>`. Exit 0 prints `unmeasured: plan only (6 slots, no launches)`; exit 2 refuses an invalid plan. Change the last row's stand digest to another SHA-256 to see a refusal. IDs are distinct within each of `run`, `copy`, `reset`: 1–64 lowercase ASCII letters, digits, hyphens or underscores, starting with a letter or digit.

The shared digests identify the story, answer set, truth version, source revisions, stand, build, seed command, initial data, allowed tools, rights and budgets. `seed` is a patch SHA-256 or `none`. Use lowercase SHA-256 for all digests. `variant` is `plain`, `return` or `env_down` (A30), not the arm. All other shared fields must agree exactly. The checker reads only the manifest. It verifies consistency, not honesty, isolation or permissions; it never creates copies, runs the harness or scores evidence.

### Check the associations before importing

From the repository root, use the three private files from the example:

```text
python -B measure/tools/arm.py check-story <plan.json> --ledger <ledger.json> --cost <runs.json>
```

Expect exit 0 and `unmeasured: metadata only (6/6 slots linked; launches and exports not verified)`.
The checker reads just these files, not usage exports or session histories.
In a copy of `runs.json`, swap the two free runs' session IDs: both still
look valid to Cost alone, but the join must refuse them (exit 2).

- Keep the ledger separate from the dashboard. For a real comparison,
  use an **independent** record of the ticket, frozen plan SHA-256 (exact
  bytes, including any final newline) and all six planned run/arm pairs.
  Supply only the association fields shown above. Keep evidence of the
  actual launch, copy, reset and fingerprint privately alongside it.
- List the session IDs from that evidence, including resumes and children.
  Use the [Cost format](cost-pilot.md) for each row and optional stage.
  Both manifests are limited to 1 MiB each and 128 distinct sessions.
  IDs must match exactly; IDs differing only in case cannot be reused.
  Run and session order do not matter.
- **No association:** use `sessions: []` in the ledger and omit only that
  run from Cost. The check names unlinked plan rows by position. If none
  have sessions, keep the plan-only result and skip the import.
- **Missing export:** keep the known session ID in both files. Do not
  replace it with a made-up ID, remove a repeat or supply zero usage.

Exit 2 also refuses a changed plan, a missing ledger row, a foreign run or
ticket, a duplicate, a mismatch or either option supplied alone.
Matching declarations cannot detect the same false attribution in both
files. Check the underlying evidence separately; this is not proof of
launches or completeness. Recheck the exact manifest used for each import.

### Read the synthetic Cost output

- In a **fresh** private [Cost analysis copy](cost-pilot.md), import only
  `runs.json` and the six synthetic JSONL files. No session files from any
  other run. Run `factory dashboard page --input runs.json`.
- Check two runs listed per arm. For `a, c, d, d2, c2, a2` the expected token
  counts are **2000, 2000, 3000, 1000, unmeasured, 1000**. Request `d1` is
  repeated with a larger output; count only its final usage, once. The known
  total is 9000 tokens, not a complete amount. Missing `sgap` must not turn
  into zero, a cheaper winner or an omitted repeat. No price ratio is valid.
  This exercises the same import pattern as `TestCostRepeats` (which uses a
  synthetic tariff and larger token units).

## Freeze the real comparison before any slot

Replace every toy fingerprint with a digest of the corresponding approved
input bytes (or the concrete label where required). Freeze the same task,
operator-answer policy, private key version and limits before the first
run. Keep actual answers, keys and credentials out of both manifests. Lock
the plan's digest outside the copies. Independently compare actual inputs
and harness settings to that plan for each slot; preserve invalid runs and
reasons, never silently substitute a replay, a guided run or a different
task. A failure to discover PDCA in a valid free+factory slot is an outcome,
not a reason to retry it.

### Blind comparison sheet

Use [C2-7 K5](../../../forge/specs/20261125-forge2-light-factory-spec-part2b.md).
Within each repeat, pair each arm with both others: `a/c, c/d, a/d`, then
`a2/c2, c2/d2, a2/d2`. Do not pair best runs or pool the repeats.
The operator assigns neutral X/Y aliases by lot per pair. Keep the mapping,
run IDs, order, arm names, launcher traces and Cost away from judges.
Normalize results to one form without dropping build IDs, observations,
unresolved questions or the links needed to verify a claim.

Give fresh critics the same frozen criteria and anonymized evidence in
**both orders**. Include twin results (expect a tie) and a result versus a
copy with evidence from another build (expect the correctly grounded one).
Record one sheet per pair, order and round privately:

```text
pair alias | order (X/Y or Y/X) | round | criterion ID
X: finding or miss | expectation source | action | observation | build | evidence
Y: finding or miss | expectation source | action | observation | build | evidence
false alarms or unsupported claims | unresolved gaps | delivery verdict per side
winner or tie or unmeasured | reason | control verdicts
```

If order changes the winner or a control fails, rejudge once with fresh
critics. If still unstable, record `unmeasured` and why. Only after freezing
the verdicts unblind and compare both repeats' verdicts and confirmed bug
sets. Audit PDCA (including attempted disproof and any correction) against
the trace separately; phase names are not evidence. Record boundary breaches
separately and stop on unauthorized effects. Keep full elapsed time through
the checked report distinct from dashboard active time. Do not rank missing
or partial costs, average away worse quality rows or count questions as a
quality penalty.

## Before measuring

Keep [cr-1](../../../forge/specs/20261213-free-first.md) separate. Require [host evidence and overhead controls](../phase4/free-path/safety/README.md), the flow safety checks, an approved story and tests location, and the remaining [A27 prerequisites](../../../forge/specs/20261126-forge2-light-factory-spec-part7.md). Freeze inputs and private judging criteria before running. Verify fresh copies, resets and fingerprints independently. Blind judges to arm and order, use both orders and judge controls. Report missed expectations, false alarms, evidence, verdict, repeatability, time, tokens, cost and questions. Unverified effects stay unmeasured.
