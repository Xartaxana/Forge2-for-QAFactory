# Re-review 2: HP-1b answer chain r2 and HP-1a r7 (plan gate, last bounded round, L-179JGZ) -- critic t-9821JGZ, 08.12.2026

Reviewed: the diff 39d1a469aae7..e105b3c45e5a of the two drafts. The scratchpad `hp1b-r2.diff` is byte-equal to `git diff` of those two files. HEAD adds only journal lines over e105b3c. Bound as dispatched: R1-R8 of t-9820JGZ by their lines, plus checks A and B of the Architect's ruling (architect-queue, section L-179JGZ). No new finding outside the diff.

## Verdict lines

- R1 (HP-1a step 4, `register`'s door, HP-P11; HP-1b applies): fit -- all three now key on "if `ask.py` refuses the project-scope question". That is observable: a non-zero exit, which HP-P25 now asserts. Step 4 covers both branches as the edge asks. On refusal: `register --print` shown once, floors, key absent, `--write` refuses. When `ask.py` takes it: "the question is asked as above". HP-1b's applies line says no further edit is needed. A grep shows no "until HP-1b is applied" or "before HP-1b" left in any card text or passage, only in revision-history lines.
- R2 (`--value` in section 1): fit -- `grep -o "knowledge.py set[^`]*"` over both drafts gives 8 hits. Every one that names a key carries `--value` (3/3). The other 5 are bare mentions of the command.
- R3 (doors, other-key input): fit -- "another place" (`about` `knowledge:hook_registration.B`) and "another key" (not `knowledge:hook_registration`) are now disjoint. The other key is A10's existing adversarial input. The doors are added for `--value` and for the unreadable file. "fix or remove it" is C3-6's own door (part3 C3-6 edges, 1 hit).
- R4 (OB-2 under the writer): fit -- redaction is now a step of the writer `ask.py`. There is one reader, A10/`knowledge.py`, which agrees with section 1.
- R5 (blind spots): fit -- each line is present. Built name has its command and count, cited as of t-9820JGZ. Transitive, pinned value, short stem, prose and stale base are also present. Stale-base premise reproduced: `git diff --stat 39d1a469aae7 HEAD` over part3, part3b and part4-2 is empty.
- R6 (project differs): fit -- "the answer file's place and form -> n/a -- package-internal" is added.
- R7 (Q5 rows): fit -- (a) K1 reads "a key whose row is not `source_must_be: person` (`any`, or no row)". (b) The options case is cited as C4-3's own row, so there is no duplicate. (c) K4 is narrowed to `--form critical`.
- R8 (latest trusted): fit -- "the latest trusted answer counts (C4-3)", which matches C4-3's "Use only the latest applicable trusted answer".
- check A (parenthesis, two causes): fit_with_fixes -- the parenthesis "(HP-1b not yet applied)" is dropped from step 4. The condition "if `ask.py` refuses" covers both causes, and the r7 history line names both. One carrier is thin: after HP-P26 the card's K8 does not carry the comparison/night cause (N1, not blocking).
- check B (K8 refusal, non-zero exit): fit -- HP-P25's Old occurs once in part3b. Its New asserts "any other form with `--scope project` -> refused, exit non-zero, door ...". HP-P26's Old is byte-equal to HP-P25's New (Python compare: True). HP-1b's applies line orders HP-P26 after HP-P25. No owner gap: C4-3 is `state: specified` in `forge/board/plan.json`, so C4-3's builder writes the K8 row into the existing "forms x modes (`--scope project` included)" table.
- one road: fit -- the diff adds no language, project or case branch. The registration question reaches `ask.py` only through C4-3's K8 row, read the same way by every harness.
- factory node: fit -- HP-1b carries both `project differs:` and `free agent:` answers, and R6 adds the lost entry.
- VARIETY: fit -- an unknown or refused state at step 4 leads to print once, floors and key absent. No block, no silent default, and no hand-off beyond showing the lines.
- architecture: fit -- AR-13 and AR-14 are unchanged. Twin writer/reader: writer `ask.py`, now with the redaction step, and reader A10. Walked in trace 2.
- DUPLICATION AND CONSISTENCY: none found -- grepped: `knowledge.py set` forms in both drafts, interim phrases (`before HP-1b|until HP-1b|HP-1b is applied|HP-1b not yet`) in HP-1a, and HP-P25 New against HP-P26 Old.
- CODE QUALITY: none found -- plan gate, no code.
- size: fit -- HP-1a is 39,937 bytes, as dispatched. HP-1b is 10,693 bytes by `wc -c` (10,673 characters), not the dispatched 10,681. Both are under 40,000. The draft does not state its own size, so this is no finding against it.
- hygiene: the `+` lines of the diff hold 0 CR and 0 Cyrillic (control string: 8).
- class completeness: walked the R1 class: every interim clause in HP-1a (step 4, `register` door, HP-P11, the deps line and the r5 history line). The deps line ("until then `register --write` refuses") is a consequence, not a switch. Walked the K8 neighbours: C4-3 Delivers `--scope project` (HP-P19), Modes, K3/K5/K11 comparison clauses, and the test line. Siblings walked: C3-6 `--value` form and the "fix or remove it" door, A10 (3) error direction, and the START.md profile step (HP-P11).
- probe: none -- plan gate, no code, no tree named.

Overall: fit_with_fixes. 0 blocking findings, 1 non-blocking (N1). These are proposals; the check is the Lead's, per L-179JGZ.

## Findings

**N1 (not blocking; forge/specs/20261208-hp1b-answer-chain-draft.md:29, HP-P26 New) -- the card's K8 accepts the registration question with no mode clause, while K4 and check A rely on its refusal in `mode: comparison|night`.**
- After both drafts apply, part3b C4-3 K8 reads "`critical` with `--scope project` as C4-13's registration question (HP-P19) -> the answer file". Neither HP-P19 nor HP-P26 names a mode. C4-3 Modes route comparison/night questions to `<story>/runs/questions/<id>.md`, and a project-scope question has no story.
- The refusal check A names ("`ask.py` also refuses the question in `mode: comparison|night` (K4)") lives only in HP-1b's K4 row and its edge. K8's neighbours K3, K5 and K11 each state their comparison rule in the card.
- Failure scenario: a later C4-3 change works from the card alone. It reads K8 as accepting in every mode, and drops the K4 behaviour as unspecified.
- Nothing is unsafe today. HP-1b's dispatch carries K4 into `test_ask.py`, and the profile step's `probe` and `register --write` already refuse in comparison/night.
- Fix (micro, about 30 bytes): in HP-P26 New, write "`critical` with `--scope project` as C4-13's registration question (HP-P19), outside `mode: comparison|night`, -> the answer file". This is the same open point as t-9820JGZ R7 (c); the Lead may keep the earlier call.

## Seam and class notes

- HP-P25's door "ask it with `--story <id>`" names a road the refused party can reach (RULES Refusals and doors). Before HP-1b, step 4 itself names the move for the session (print once), so the door does not mislead the profile step.
- After HP-P26 the same door serves "a `critical` not so made", which closes the doorless K1 refusals of HP-1b.

## Spot-checks (dispatch traces)

1. HP-1a applied alone. `ask --scope project --form critical --about knowledge:hook_registration.<place>` is "any other form" under HP-P25 K8, so it is refused with a non-zero exit. HP-P19 is not applied, and Delivers still reads "form `collect` only". Step 4: "if `ask.py` refuses" leads to `register --print`'s lines and place shown once, floors, key absent. `register --write` meets "no person-sourced `write`", door "the profile step's question (while `ask.py` refuses it: `register --print` ...)". Holds.
2. Both applied. HP-P26 K8 sends `critical` + `--scope project` as the registration question to `project-answers/<qid>.json`. HP-P19 requires a person-only key, and HP-1a's `knowledge-keys.yaml` row reads `hook_registration` ... `source_must_be person`, so it holds. `answer --option write` writes the answer row (K1). `set hook_registration.<place> --value write --source answer:<qid>` goes through A10 (3) per HP-P21: place equal, option `write` equal to `--value`. The value is stored as `write` with rank `person` (K2). Step 4 needs no edit. Holds.
3. Comparison mode after both. HP-1b K4 and its edge give `ask --scope project --form critical` refused with nothing asked. Step 4's "if `ask.py` refuses" gives print once, key absent and floors. `register --write` and `probe` are refused in comparison/night (HP-1a K8). Holds; the card carrier is N1.

## Trail

- Read: the diff (whole); review t-9820JGZ (whole); architect-queue section L-179JGZ; HP-1a lines with step 4, the `register` door, owns, deps, `knowledge-keys` row, HP-P11, HP-P25 and the revision r7 and r5 lines; HP-1b at HEAD (sections 1, 2, 3, 4 via diff and greps); part3b C4-3 Delivers `--scope project`, Modes, keys K3-K11, the test line and "latest applicable trusted answer"; part3 C3-6 edges; factory/RULES.md Refusals and doors; `forge/board/plan.json` C4-3 state.
- `diff -q` of the scratchpad diff against `git diff 39d1a469aae7 e105b3c45e5a -- <two drafts>`: SAME.
- `git show <rev>:<draft> | wc -c` at 03acbc7 / e105b3c / HEAD: HP-1b 9889 / 10693 / 10693; HP-1a 39370 / 39937 / 39937.
- `git diff --word-diff 03acbc7 e105b3c` (HP-1a): `[-question (HP-1b not yet applied),-]{+question,+}`, plus the r7 line and HP-P25.
- Python Old/New counts: HP-P19 Old 1, HP-P20 Old 1, HP-P11 Old 1, HP-P25 Old 1 in part3b; HP-P21 Old 0 (in OB-P9b's New, as stated); HP-P26 Old 0 (after HP-P25, as stated); P25.New == P26.Old True.
- `grep -c "fix or remove it"` part3: 1 (C3-6 edges).
- `grep -rli project-answers .`: 13 now (it was 10 at t-9820JGZ, before the newer reviews were added); `factory/`: 0.
- `python -B forge/tools/refs.py check`: `refs: green`, exit 0.
