reviewed:6c079e2c plan review (t-11034JHC, critic; spec r3 G1-G10 of forge/specs/20261224-codex-exam-adapter-spec.md)

Proposals only; the decisions are the Lead's. Lines are at 6c079e2c (the branch has since moved to 3fbeca1c, see Seam notes).

## Verdict

verdict: blocker -- 3 blocking findings (1, 2, 3), 7 to fix in the same round; failure_class: recon (neighbour lines of the changed pass line not walked; two probe details not carried)
G1: blocker -- finding 1: under a reroute the only carrier of the second id is stdout, and part 2 builds `modelUsage` from usage records only; no C2 test holds the row
G2: fit -- P0 (copy alone fails on the code-mode host; with helpers it runs, same sha256) and R4 support it
G3: blocker -- finding 3 (a restatement P5 does not support); fixes 5, 6, 8
G4: fit_with_fixes -- fixes 4 (assistant kinds) and 7 (which P1 list)
G5: fit -- P3 live and P8 live: `configuration_update` in terra, sol, astra (3 records), not in luna
G6: fit_with_fixes -- fix 10 (which `turn_context`)
G7: fit -- P5 t1 server `_meta`: `sandbox=none sandbox_mode=read-only`; part 6 "Fail, no exam" already carries R5
G8: fit -- P9 live: four ids, exit 0, record = asked, 0 header lines
G9: fit -- P3/P10 live: `rate_limits.primary.window_minutes` 300, `secondary` 10080; refusal open -> 15
G10: blocker -- finding 2: the mark has a writer and no reader; part 10 still orders a merged table
pass line (dispatch edge): blocker -- reroute: finding 1; a second id in the records: two `modelUsage` keys -> `arm.py::model_status` `unmeasured: model` (holds); a missing usage record: exit 19 (holds); an unknown kind: exit 20 (holds, over-strict: fix 4); raw.txt -> table: finding 2
class completeness: parts 0, 2, 7, 8, 10, 11, 12 walked for "a pass line changed while a neighbour holds the old line": hits in 2 (fix 9), 7 (findings 1d, 2c), 8 (fix 9), 10 (2a, 2b), 11 (1, 2d, 2e, fix 9); part 0 and 12 carry the change
otherwise: reroute message with a suffix / with no ` -> ` (1a, 1b: no exit named); assistant record kinds (4: every run exit 20); a regenerated catalog (5); a failed `server/discover` (6); marketplace entries in the home (7); two `turn_context` records (10); a Claude row in the Codex table (2)
one road: fit -- the I1 exception enters by the owner's word with its carrier (W-797CWD, carrier this spec); seeded.py and arm.py read no harness name; `serving` is harness-neutral data
factory node: n/a -- the diff is one file under forge/specs; no factory/ path, measurement tooling of the forge
VARIETY: fix 4 is a known value that would stop the exam stage (exit 20 on every run); finding 1b an unknown form with no exit; else every unknown falls to a non-zero exit
architecture: I1 is touched and named (G1). `modelUsage`: producer the adapter, reader `arm.py::model_status` (walked, positive control below); `harness.serving`: producer the adapter, no reader (finding 2)
tests: C2's list holds no reroute row (finding 1) and no row for the mark (finding 2c); nothing else changed by r3
DUPLICATION AND CONSISTENCY: none found: Grep `tool_mode|model_catalog` -i over the tree less logs: 1 file, the spec (the hit is the positive control); the catalog copy is the harness's own form, no repo table of it
CODE QUALITY: n/a -- plan gate, no code
probe: none -- plan gate, no code in the diff

## Findings

1. BLOCKING -- a reroute scores (surface: the stdout item as the only carrier of the served id under B). Part 2 B (r3, :74): "builds `modelUsage` from the set of `payload.model` of the usage records". Part 7's r3 row (:165): "`modelUsage` holds X and Y". P4.txt session (d): stdout `model rerouted: probe-asked-1 -> probe-header-1 (HighRiskCyberActivity)` while `token_usage_record model='probe-asked-1'`; answers.md: "Neither stands in the session file". Scenario: the service reroutes gpt-6.2-sol and sends the header; a builder follows part 2 and G1 ("never a failed turn"): `modelUsage` {gpt-6.2-sol} -> `measured`, scored. C2 test (1) "two ids" is the fake's record; (2) holds non-zero exits only: nothing goes red. Neighbours of the surface: (a) the real message has a suffix ` (HighRiskCyberActivity)`, the row writes `X -> Y`; (b) a message starting `model rerouted: ` with no ` -> `: no exit; (c) item type `error` is in no stream-table source (P3, P5 live, P6), so exit 16 would precede the exit-0 row; (d) part 7 row 15 (:154) still "an `error` item not a warning", which "the part's other text stands" keeps.
Replacement: part 2 B, after "(never from `--model`)": "plus, for each reroute item on stdout (part 7), the id after ` -> ` up to the next space or the end; the keys are the union. A message starting `model rerouted: ` whose second id cannot be read so: exit 16." Row 15: "an `error` item not a warning and not a reroute". C2 constants: "stdout item type `error` (P4 (d), P5 q1)". C2 test (1) gains: "the fake prints P4 (d)'s reroute item, its records name X only: `unmeasured: model (row X, reported X, Y)`"; red-before: keys from records only.

2. BLOCKING -- the mark is lost between raw.txt and the table. Walked: `arm.py::outcome`/`from_json` read `text_key` and `models_key` only; run.json carries `fingerprint.harness` = the version line; `seeded.py::table` prints one table over every participant of a set's base, headed `table <set> (rule ..)`. No code reads `serving`, so the mark reaches the table by hand, and the spec gives contradictory orders: (a) part 10 result.md list (:266, rewritten by r3) keeps "the `snapshot:` line of a merged table holds two harness values, one per harness", against Scoring (:264) "never merged"; (b) it keeps "what the served id proves (its service's own word)" -- under B the id is the request's (P4); (c) part 7's sample (:138) has `"<served id>"` and no `serving`, and C2 test (5) asserts none; (d) C3 (d) (:301) writes EXAMS.md item 4 "evidence of serving is a statement about the reply", no Codex exception; (e) no card writes the separate table or its heading (C4 :306: the row and the re-pin). Scenario: the Lead follows (a): one `table main` holds gpt-6.2-sol beside claude-opus-5-5, no cell marked; or result.md says the id is the service's word.
Replacement: (a) "that the Codex table's `snapshot:` line holds one harness value, the Codex version line (two values: a Claude row entered it; the table is not used)"; (b) "that the id is the one requested (P4 = B), not the service's word"; (c) sample `"modelUsage":{"<id of the usage records>":{}}`, `harness` gains `"serving":"requested, not reported"`; test (5) asserts it; (d) "Item 4: ...; for Codex (W-797CWD) the request's record, marked, in a table of its own"; (e) C4 behaviour and DoD: "the Codex table is `seeded.py score --table` over the exam worktree's own base, which holds no Claude run; its `snapshot:` line names one harness value; every measured row's raw.txt holds the `serving` text (grep count = measured count); result.md heads the table with the mark."

3. BLOCKING by the dispatch's edge (an r3 item its probe file does not support). G3 (:337): "with the `-c` switches alone the model gets `exec` and `apply_patch`". P5.txt q2, q4: tools sent `functions['exec', 'wait']`; `apply_patch` only "inside exec's description". Also "per offered id" while P5 and the live runs used "every entry changed". Replacement: "gets `exec` and `wait`, and reaches `apply_patch` and our tools only from inside `exec` (P5 q2, q4) ... with every entry changed (P5's form, run live in P3 and P9)".

4. Fix (not blocking): assistant kinds, a P3 answer not carried. P3.txt and P5 t1/t2: the final answer's record has kinds `['unknown']`. Part 3 (:88) "Another kind ...: exit 20" has no role scope; read on every record, every run exits 20. Replacement in G4: "an assistant message record's kind list is exactly `['unknown']` (P3); another: exit 20".

5. Fix: the catalog's digest. lead-rulings.md R2: "the `home` digest ... covers that copy"; G3: the `adapter` digest; part 1 (:55) still "`adapter` digests codex_arm.py and tree_tools.py". G3 is the right carrier, but part 1 stands. Scenario: a regenerated catalog keeps the version line; seeded reuses bare runs made under another tool surface. Replacement, part 1: "`adapter` digests codex_arm.py, tree_tools.py and codex_catalog.json"; G3 adds "(R2 said `home`; the copy is not in the home)".

6. Fix: `server/discover`, a P5 answer not carried. P5: the harness sends `server/discover`, then `initialize` (2025-06-18), `notifications/initialized`; the stub answered every unlisted method with `{}`, the one form measured. Part 4 (:96) names `initialize`, `tools/list`, `tools/call`, `ping`. The analog stands in C1's file, outside this node: measure/tools/tree_tools.py on w/t-11033JHC answers it `-32601 method not found`. If the harness then drops the server, every run is exit 17. Replacement, part 4: "`server/discover` is answered with an empty result (P5's measured form); C0b shows the harness lists our three tools."

7. Fix: G4 "the entries P1.txt lists by name". P1.txt has two lists; the fake home's (marked "not the signed-in list") holds `.tmp/.staging/marketplace-windows-<random>/...`, against G4's "exit 12 until the Lead adds its pattern". Replacement: "the entries of P1.txt's signed-in list (P1 live)".

8. Fix, and the dispatch's edge on the override: it changes the tool surface and the developer text, not the requested id (P9 live: record = asked). P5: luna's base text 17793 chars with and without it (q4, q6); gpt-5.5 21299 -> 21459 (q3, q7); the deferred-namespaces note goes. Terra, sol, astra: unmeasured. result.md (:266) names direct tool mode only. Replacement: C0b records per id the base text length with and without the override; result.md adds what differs. Positive: a failed override shows per run, since code mode adds kind `tools.deferred_namespaces` (P5 t2) -> exit 20.

9. Fix, class neighbours of branch B: part 2 Rule (I1) (:59) lacks the exception; carrier row (:67) "open: P4"; (:75) "C, no record: as B" now reads "scored with the mark" while C2 says "Branch C: not built"; C2 docstring (:296) "Served identity ... rest on P4 to P8"; part 8 has no line for the serving model. Replacement: (:59) "for Codex, branch B: I1's exception (W-797CWD)"; (:67) "the request's (P4 = B)"; (:75) "C: not measured (no record names even the request: exit 19)"; (:296) "served identity is not proven (branch B, the mark)"; part 8: "the serving model (branch B, W-797CWD): the mark".

10. Fix: G6 "the per-run proof reads that field" with more than one `turn_context` (a compaction; G13's resume at 3fbeca1c). Replacement: "every `turn_context` record's `effort` is the mapped level; none: exit 21".

## Seam and class notes

- The branch moved after 6c079e2c: 3fbeca1c adds G11-G13 (W-798CWD, W-799CWD: one run at a time, a limit as a pause, resume, probe P12, `"resumed":"after limit"`). Not in this dispatch; it changes part 10's limit gate, so COORDINATOR's critic-reads-a-gate-change applies to it as a gate of its own. A resumed session reaches findings 1 and 10.
- Probe answers r3 does not carry: assistant kinds (4); `server/discover` (6); base text under the override (8); the reroute suffix (1a); P3's `world_state.state.model_catalog` digest (a possible per-run carrier of the override, not needed given 8's tripwire); P2's "`-c` ... Deprecated" (bound by `PROVEN_VERSION`).
- Readers of the new name `measure/tools/codex_catalog.json`: `size_ratchet.py` MECH, `ratchets.py` ROOTS, vulture take `*.py`; `refs.py` CODE_DIRS: card_states, C2 named by codex_arm.py; `seeded.py` ALWAYS drops `measure/tools` from arm trees, so the catalog never reaches an examinee: unchanged. Base: merge-base 24e2c6b9 = origin/main: yes (local ref, not fetched).

## Spot-checks

- `arm.py::model_status`: `reported != [spec["model"]]` -> `unmeasured: model (...)`; two keys or none are unmeasured (positive control of the second-id path).
- P4 = B: P4.txt sessions (a), (b), (d) all record `probe-asked-1`; source `session.rs:292-296` fills `model` from the request's slug.
- R1 live: P3.txt, 5 runs, 0 lines with `server reported`/`rerouted`; RUST_LOG in force (2 INFO lines each); control (fake mode d) gave the line.
- G4's developer kinds: P3 live and P6 r1/r2 both `model.base_instructions`, `permissions.instructions`.
- W-797CWD read in forge/owner-words.yaml: kind word, words "ок", carrier this spec. D-97CWD: kind decision, confirms R1-R6.

## Trail

Read: `git diff 6c079e2c~1 6c079e2c` (21+/4-, one file); the spec whole at 6c079e2c (:1-375); answers.md, lead-rulings.md, P1, P3, P4, P5, P6, P8, P9.txt, fake_provider.py `mcp` (C:/QAFactory/forge2-wt/t-11027JHC/measure/runs/forge-roles/codex-probe-20261225/); owner-words.yaml W-797CWD to W-799CWD, D-97CWD; arm.py `harness_version` to `launch`; seeded.py `snapshot_line`, `table`, `latest_rows`, `ALWAYS`; refs.py CODE_DIRS, `card_states`; tree_tools.py dispatch on w/t-11033JHC. `git diff 6c079e2c 3fbeca1c` read for the seam note only. Run: `git status --porcelain` (clean before this file), `git merge-base 6c079e2c origin/main` -> 24e2c6b9, `git rev-parse origin/main` -> 24e2c6b9. Verification: `python -B forge/tools/refs.py check` (output in the hand-back).
