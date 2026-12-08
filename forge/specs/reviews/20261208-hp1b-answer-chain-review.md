# Review: HP-1b answer chain draft (plan gate, one pass) -- critic t-9819JGZ, 08.12.2026

Reviewed: `forge/specs/20261208-hp1b-answer-chain-draft.md` at HEAD 28bc4a4 (7,414 bytes). Decision D-50HOU (owner-words.yaml, kind decision, scope factory) and architect-queue section L-177JGZ were read by id. Non-goals kept: HP-P19, P20, P21 and P23 are judged only for being verbatim and still applying.

## Verdict lines

- passages HP-P19, P20, P21, P23: fit -- byte-equal to the HP-1 draft at 6b4566fad350. The Olds reproduce at HEAD. HP-P21's Old stands once, in OB-1's OB-P9b New, and 0 times in part 4-2, so it applies after OB-P9b as the applies line says.
- owns: fit -- T1 is closed. There is one clause each in `ask.py` and `knowledge.py`, with rows in `test_ask.py` and `test_knowledge.py`, the same shape as OB-1's owns.
- edges: fit_with_fixes -- F1, F2, F6.
- keys and tests (Q5): blocker -- F1 and F2 block; F5 does not.
- readers (plan gate): fit_with_fixes -- F3.
- T4 (F-HP4 `about`): fit -- section 5 reads `knowledge:hook_registration.<place>`.
- T5 (K row names `--value`): fit as worded in K3. The call it presumes contradicts the CLI (F1).
- one road: fit -- no language, project or case reaches a mechanism outside its exits. The place comes from the profile row (HP-1a), and the person-only rule is HP-1a's `knowledge-keys.yaml` row `source_must_be: person`, read by A10. The project-answers file is the form t-9811JGZ found fit (N1) and F-HP4 (a) ruled. The new text adds no second form.
- factory node: fit -- `project differs:` and `free agent:` are both answered. The free agent would write the harness settings unasked, and here the write waits for her option.
- VARIETY: fit -- an unknown answer state (no file, unreadable, another place, free words) is a refusal with a door. Nothing is defaulted silently, and no stage is stopped: `register --print` serves (D-50HOU).
- architecture: fit_with_fixes -- F4 (AR-13 and AR-14 restated wrongly).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F1 (K2 against C3-6's `set` form) and F5 (b) (a duplicate row).
- CODE QUALITY: none found -- plan gate, no code.
- size: fit -- 7,414 bytes.
- hygiene: CRLF 0, Cyrillic 0 (the same regex on a control string finds 1).
- class completeness: walked the sibling map's axes for the dispatch's siblings: the forms of C4-3 (`collect/words/`, records, project-answers), C3-6 `set` and `applicable`, A10 (3) with OB-P9b, HP-1a step 4, OB-2 redaction. The neighbours walked are the K rows against each owner's test file and the CLI forms. The sibling of F1 is in HP-1a step 4, named with its file in F1.
- probe: none -- plan gate, no code, no tree named.

Overall: blocker. 2 blocking findings (F1, F2), 4 non-blocking (F3-F6). failure_class: capability. Both blockers are text fixes, one phrase each. This verdict proposes them; the routing decision is the tier above's.

## Findings

**F1 (blocking; draft section 3 K2, section 1 Edges) -- K2's `set` without `--value` contradicts the `knowledge.py set` form, and no passage changes that form.**
- C3-6 (part 3, `knowledge.py` CLI) reads `set <key>[.<field>] --value <v> --source answer:<qid>|...`. `--value` is required there, and K9 there refuses an empty one.
- K2 reads `knowledge.py set hook_registration.<place> --source answer:<qid>` -> stored `write`, with no `--value`. HP-1a step 4 makes the same call.
- K3 tests "`--value leave` after the option `write` -> refused", so the value is passed in K3 but absent in K2.
- The precedent is C4-3's waiver: `ask.py` "writes `knowledge.py set stops_waived.<stop id> --value waived --source answer:<qid>`", and C3-6 K8 passes `--value waived`.
- Failure scenario: the C3-6 builder builds `set` as written, with `--value` required. The dispatch's trace 1 then ends in a usage error with no door, never in a stored `write`, so `register --write` can never act. Or the builder makes `--value` optional on his own, which leaves a value to the builder that the spec never stated.
- Fix: K2 reads `--value write`, and the edge reads "a `--value` other than the chosen option -> refused". The sibling is HP-1a step 4 in `forge/specs/20261208-unknown-harness-profile-draft.md`: its call needs `--value <the chosen option>` (the Lead's edit, the same round). The other way is a passage on C3-6's `set` line making `--value` optional for an option answer. Which way to take is the Lead's choice.

**F2 (blocking; section 3 K4 and the test line) -- the refusals for a missing or unreadable answer file belong to `knowledge.py`, but they are filed in `test_ask.py`.**
- K4's first half, "no answer file, an unreadable one -> refused naming the file", is the A10 check. Section 1 names `knowledge.py` "AR-14 one reader for the check", and the dispatch's trace 3 is `knowledge.py set` refused naming the file.
- The test line still puts all of K4 in `factory/tests/test_ask.py`, which C4-3's builder owns.
- Failure scenario: C3-6's builder gets only K2 and K3. A `knowledge.py` that raises a traceback on a missing `project-answers/<qid>.json` passes its own file. Meanwhile C4-3's builder writes a row exercising another owner's tool.
- Fix: move K4's first half to the `test_knowledge.py` rows, and keep "comparison -> `ask --scope project` refused" in `test_ask.py`.
- The same edge reads "an unreadable or foreign answer file". "Foreign" has no definition and no row. Define it (for example, a file whose `qid` field is not its name) or drop it.

**F3 (not blocking; section 4) -- the readers name the wrong carrier and leave the touched tools out.**
- (a) "`knowledge-keys.yaml` `hook_registration.<place>`: written here" is wrong. The value row goes to the knowledge store (`knowledge.yaml`, which C3-6's project-differs list calls package-internal). The `knowledge-keys.yaml` row is HP-1a's (owns: "knowledge-keys.yaml (two rows)").
- (b) `ask.py` and `knowledge.py` have no readers line. T1's fix asked for "`knowledge.py` -- changes here (HP-P21)". There is also a second caller of the A10 check: `applicable`'s rank (C3-6: "`answer:` checked as A10 checks it -> `person`"). It needs one line, for example "unchanged rule: the same resolution".
- (c) The blind-spot lines are absent, and "the Lead's Grep" gives no command or count. I reproduced the Olds myself (Trail), so the premise holds.
- Stale base: HEAD 28bc4a4. There is no local `origin/main` ref, so "is origin/main" cannot be answered: unknown.

**F4 (not blocking; section 1 Invariants) -- AR-13 and AR-14 are restated wrongly.** The frame reads "AR-13, AR-14: `record.py` one reader/writer -> another writer". The draft restates them as "one writer of the answer file (`ask.py`)" and "one reader for the check (`knowledge.py`)". A builder reading that could take `ask.py` writing answer rows outside `record.py` as an AR-13 matter, or the reverse. Fix: "AR-13, AR-14 kept: the file is not a record (as `collect/words/`, C4-9 FK5 (a)); `record.py` stays the record's one reader and writer; the file has one writer, `ask.py`, and one reader, `knowledge.py`."

**F5 (not blocking; section 3) -- rows.**
- (a) HP-P19 narrows the project scope: `critical` only "with `--about knowledge:<key>` for a person-only key", "offered options only". That new refusal has no row. Add to K1 (`test_ask.py`): `ask --scope project --form critical` with no `--about knowledge:`, or about a `source_must_be: any` key -> refused. Without it, the project-answers road takes any critical question.
- (b) K2's "the same with `found:` -> refused (A10)" duplicates part 4-2 A10's test line (`test_knowledge.py` rows `source_must_be` {found, ...}). It also duplicates HP-1a K9 ("`hook_registration` by `found:` refused"). It is the weakest row: cut it.
- (c) The K4 row says comparison, while the edge says `comparison|night`. It is one predicate and fits C4-3's existing "forms x modes" table: write `comparison|night`.

**F6 (not blocking; section 1 Edges) -- which answer row counts is not said.** The free-words door "choose `write` or `leave`" implies a second answer on the same `qid`. K1 speaks of "the answer row", singular. Whether A10 reads the latest live row, as with a record's answer rows (C4-3 revocation), or the first, is left to the builder. Fix: "the latest live answer row counts, as in a record". Also a residual to name: `<work_root>/project-answers/` lies under `work_root`, which every launch's `write_work` may write (part 4-2 A1). A raw Write of a file shaped as `ask.py`'s carries the same exposure as a record's answer rows. That makes it no new hole, but the P13/P25 line should name it as HP-1a names `host-probe.json` (estimate: I found no hook text that guards either).

## Seam and class notes

- OB-1 is accepted (0307987) and OB-P9b is not applied yet (its Old is still in part 4-2). No OB-1 edit is needed.
- spec-walk-p2a2's New, which holds HP-P19's Old, is already in part 3b (count 1). spec-walk-p1b holds an older C3-6 deps line, without C4-11, so it is superseded. No Old collides.
- OB-2 redacts inside `ask.py answer`, so it covers the project-scope write too. It is a writer step, not a reader of the file.
- A place holding dots (`.claude/settings.json`) splits at the first dot, as in `stops_waived.G6.P` (C3-6 K8). Another spelling of the same path fails the string compare, which errs toward refusing.

## Spot-checks (dispatch traces)

1. She chooses `write` on the question about `.claude/settings.json`. K1: `ask --scope project --form critical --about knowledge:hook_registration..claude/settings.json` writes `project-answers/Q.json`, and `answer --option write` adds the answer row. Then `set hook_registration..claude/settings.json --source answer:Q`, outside any launch: A10 resolves to the file, finds it tool-written, speaker `person`, `about` equal, option `write`, and stores `write` with rank `person`. This holds as text only once F1 is fixed. As written, K2's call has no `--value`.
2. The same Q, set for another place B: `about` `...settings.json` is not `...B`, so the set is refused with the door "the same question for this place" (HP-P21, K3).
3. No question was asked: there is no file, so the set is refused naming the file, with the door "ask the registration question". The row sits in the wrong file (F2).

## Trail

- Read: the draft (whole), rereview4 T1-T5 and the spot-checks; D-50HOU; architect-queue L-177JGZ; HP-1a draft (step 4, the knowledge-keys rows, owns, residuals); OB-1 OB-P9b and owns; part 4-2 A10 (3) and its test line; part 3 C3-6 (Delivers, CLI, keys, deps); part 3b C4-3 (owns, test, modes, waiver); frame AR-13/14; OB-2 head lines.
- Python compare of `**HP-P1x**` lines, the draft against `git show 6b4566fad350:<HP-1 draft>`: P19, P20, P21, P23 True, with control HP-P18 False (absent in the new draft). CRLF 0/0. Cyrillic 0, control 1.
- Olds over `forge/specs/*.md`: HP-P19 part3b 1 (and p2a2); HP-P20 part3 1 (and p1b); HP-P23 part3b 1; HP-P21 part4-2 0, onboarding-card 1.
- Grep of `set <key>[.<field>] [--value` forms: 2 hits (part3:172, p1b:105), both with `--value` required. No optional form exists, and the same grep's hits are its positive control.
- `wc -c` draft: 7414. `git rev-parse origin/main`: no such ref.
