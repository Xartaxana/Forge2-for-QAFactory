# Re-review: HP-1b answer chain draft r1 (plan gate, the Lead's fix of t-9819JGZ) -- critic t-9820JGZ, 08.12.2026

Reviewed: the diff 28bc4a4c9eed..39d1a469aae7 for the two drafts. The scratchpad `hp1b-r1.diff` is byte-equal to `git diff` of those two files. HEAD c388bbe adds only a journal line. Scope as dispatched: F1-F6 of t-9819JGZ, and new defects. From HP-1a only step 4's `--value` and the r6 lines tied to HP-1b are judged.

## Verdict lines

- F1 (`--value` on `set`): fit_with_fixes -- K2 reads `--value write` and HP-1a step 4 reads `--value <the chosen option>`; C3-6's CLI form (part3 `set <key>[.<field>] --value <v> ...`) is untouched. A neighbour is left in the same artifact (R2).
- F2 (file refusals): fit_with_fixes -- K4's file half is in `test_knowledge.py` and its mode half in `test_ask.py`. "Foreign" is now defined, but the definition overlaps the another-place edge with a different refusal (R3).
- F3 (readers): fit_with_fixes -- (a) the store row is `knowledge.yaml` and the `knowledge-keys.yaml` row is HP-1a's: closed. (b) There are `ask.py` and `knowledge.py` lines, and `applicable` is unchanged: closed. (c) The blind spots are partial and rest on no command (R5).
- F4 (AR-13, AR-14): fit -- restated word for word as proposed. The readers section now contradicts it (R4).
- F5 (rows): fit_with_fixes -- (a) the K1 refusal row is added, (b) the `found:` half is cut (HP-1a K9 keeps it), (c) K4 reads `comparison|night`. Q5 notes in R7.
- F6 (which answer counts, residual): fit_with_fixes -- both are written, and the residual carries `estimate, not verified`. "Live" names nothing for an answer row (R8).
- passages HP-P19, P20, P21, P23: fit -- section 2 lies outside every hunk of the diff.
- HP-1a step 4 `--value`: fit. HP-1a r6 interim lines tied to HP-1b: blocker -- R1.
- keys and tests (Q5): fit_with_fixes -- R7.
- readers (plan gate): fit_with_fixes -- R4, R5.
- one road: fit -- no language, project or case reaches a shared mechanism outside its exits. The place is the profile's row, and the person-only rule is the `knowledge-keys.yaml` row read by A10.
- factory node: fit_with_fixes -- both answers are present. The `project-answers/` n/a entry was dropped from HP-1a and not carried here (R6).
- VARIETY: fit -- every unknown answer state refuses, and none defaults silently. Two refusals name no door (R3).
- architecture: fit -- A10, AR-13 and AR-14 are named. The twin (writer `ask.py`, reader `knowledge.py`) is walked both ways in the traces below.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R4 (two sections disagree on the readers) and R7 (b) (a duplicate row). Grepped: `knowledge.py set` forms in both drafts; `project-answers` across the repo; C4-3's test line.
- CODE QUALITY: none found -- plan gate, no code.
- size: fit -- 8,782 bytes, as the dispatch says. HP-1a is 39,023 bytes.
- hygiene: HP-1b has CRLF 0 and Cyrillic 0; the control string finds 1. HP-1a's 3 Cyrillic letters are the old "ruling К" ids, not in this diff.
- class completeness: walked the F1 class (every `knowledge.py set` call in both drafts), the F2 class (every file refusal and every refusal's door in the edges), and the F4 neighbours (section 4 against section 1). For the interim clauses I walked step 4, `register`'s door, HP-P11 and HP-1b's owns and passages. The siblings walked are C3-6 CLI, C4-3 Modes and its "latest applicable trusted answer" line, A10 (3) and its error direction, C4-9 comparison, and OB-2's `ask.py answer` passage.
- probe: none -- plan gate, no code, no tree named.

Overall: blocker. 1 blocking finding (R1) and 7 non-blocking (R2-R8). failure_class: capability (introduced by the fix diff). These fixes are proposals; the decision is the Lead's.

## Findings

**R1 (blocking; HP-1a step 4, `register`'s door, HP-P11; HP-1b owns and applies) -- r6 makes the interim a behaviour, and HP-1b has nothing that ends it.**
- r6 step 4 reads "until HP-1b is applied the question is not asked: the session shows `register --print`'s lines and place once". HP-P11 (A19, the text of `factory/START.md`) adds "(until HP-1b is applied: `register --print`'s lines and place shown once, no question)". The r5 text was a consequence that becomes vacuously true later. r6's text is a switch keyed on a forge node id, which no session can observe.
- HP-1b's passages touch C4-3, C3-6 and A10 only. Its owns are `ask.py`, `knowledge.py` and two test files. Nothing in HP-1b strikes the clauses, and nothing edits `START.md`, which HP-1a's builder writes (HP-1a owns START.md, HP-P11) and which lands first (D-50HOU: HP-1a does not wait).
- Failure scenario: HP-1a lands, and START.md tells the session "no question, show the print lines". HP-1b then lands with its tools ready, but START.md and card C4-13 still say the question is not asked. The session never asks, no answer exists, no `hook_registration` row exists, and `register --write` never acts. HP-1b's "What it gives" is never delivered, and no line names why.
- Fix (the Lead's choice): (a) HP-1b gains a passage striking the three interim clauses (C4-13 step 4, `register`'s door, A19), plus one clause in `factory/START.md` added to its owns (a sentence, as OB-P10 writes another one there). Or (b) the interim is phrased by a condition the session can observe, so that no switch is needed.

**R2 (not blocking; HP-1b section 1 "What it gives") -- a sibling of F1 in the same artifact.** The line still reads `knowledge.py set hook_registration.<place> --source answer:<qid>` with no `--value` (Grep of `knowledge.py set[^`]*` over both drafts: 8 hits, this one is the only call without it). Fix: add `--value <the chosen option>`.

**R3 (not blocking; section 1 Edges) -- "foreign" overlaps "another place", and two refusals name no door.**
- Input: Q's `about` is `knowledge:hook_registration.B`, and the call is `set hook_registration.A --value write --source answer:Q`. The "another place" edge refuses with the door "the same question for this place". "Not about `knowledge:<the key set>`" also matches when "the key set" is read as the dotted key `hook_registration.A`, and it refuses "naming the file" with no door. C3-6's grammar `<key>[.<field>]` permits both readings.
- The intended case is A10's existing adversarial input "an answer to a question about another key" (part4-2 A10, error direction), which already has the row "other key's question" in `test_knowledge.py`.
- Two refusals name no door: the foreign or unreadable file, and "a `--value` other than the chosen option". The RULES headings line claims "every refusal above names a door".
- Fix: "one whose question's `about` names another key (not `knowledge:hook_registration`) -> refused as A10's other-key input, door 'the registration question for this place'". Add the doors "`set --value <the chosen option>`" and, for an unreadable file, C3-6's "fix or remove it".

**R4 (not blocking; section 4, first line) -- it contradicts section 1's new "one reader, `knowledge.py`".** Section 4 lists "OB-2's redaction" as a reader. OB-2's passage on `ask.py answer` (onboarding-extras draft) reads "before anything is stored `ask.py` passes `--words` through C4-11's `redact`": that is a writer step. Fix: name it under the writer `ask.py`.

**R5 (not blocking; section 4 Blind spots, manifest-skip line) -- the claims have no premise, and lines are missing.**
- "no readers search run" contradicts the manifest-skip line "the Lead's Grep".
- "`project-answers` occurs only in HP-1 drafts" gives no command. My `grep -rli project-answers` finds 10 files: the two drafts, 4 reviews, `forge/worklist.yaml`, `forge/owner-words.yaml` (D-50HOU) and the journal. Control: `collect/words` finds 16. None of the 10 is a reader, so the substance holds, but the sentence is not true as written.
- These lines are missing: transitive readers, the built path (`<qid>.json`), pinned value, short stem, prose out of scope, stale base.
- Fix: one line each, and the command with its hit count.

**R6 (not blocking; HP-1b project differs) -- an entry was lost in the split.** r6 dropped "`project-answers/` -> n/a -- package-internal" from HP-1a. HP-1b's line has no such entry. Fix: add "the answer file's place and form -> n/a -- package-internal".

**R7 (not blocking; section 3, Q5).**
- (a) K1's "about a `source_must_be: any` key" tests one value, while HP-P19's predicate is "a person-only key". A builder who refuses only on `any` passes an unknown key (C3-6: a key with no row "never refused"). Write "a key whose row is not `source_must_be: person` (`any`, or no row)".
- (b) "or with no options" duplicates C4-3's table row "one option left" (part3b C4-3 test line; the rule "fewer than two role-written options is refused"). It is the weakest row: cut it or cite that row.
- (c) K4's "`ask --scope project` refused" also covers `--form collect`. For that form no passage adds the refusal: C4-3 Modes send `comparison|night` questions to the launching model, and C4-9 runs a comparison clone `--not-asked`. Narrow the row to `--form critical`. Whether HP-P19 gains a mode clause is the Lead's call.

**R8 (not blocking; Edges, F6 wording) -- "latest live" is not C4-3's rule.** C4-3 reads "Use only the latest applicable trusted answer". Answer rows have no stale state: `record.py stale` is for passes and permissions. Input: her `--option write` row, then a later row with a non-person speaker. "Latest live" picks the later row and refuses; "latest trusted" picks hers and stores. The error is toward refusing. Fix: "the latest trusted answer counts (C4-3)".

## Seam and class notes

- OB-2's residue door `ask.py ask --form critical --about knowledge:secret_patterns` (a `person` key, part3b) stays open under K1's refusal row.
- HP-1a K9 keeps "`hook_registration` by `found:` refused" after F5 (b), so that behaviour is still checked once.

## Spot-checks (dispatch traces)

1. She chooses `write` on the question about `.claude/settings.json`. `set hook_registration..claude/settings.json --value write --source answer:Q` outside any launch goes through HP-P21's A10 (3): the source names no story, so the file `project-answers/Q.json` is read. The row is tool-written by `ask.py`, the speaker is `person`, the `about` equals `knowledge:hook_registration..claude/settings.json`, and the option is `write`, equal to `--value`. The value is stored as `write`, with rank `person` (C3-6 `applicable`). Holds.
2. The same with `--value leave`: HP-P21 says "the value being that option", and `leave` is not `write`, so it is refused (K3). The door is not stated (R3).
3. `ask --scope project --form critical` with no `--about knowledge:` falls outside HP-P19's two allowed shapes, so it is refused (K1, `test_ask.py`). Holds.

## Trail

- Read: the diff (whole); review t-9819JGZ; HP-1b draft at HEAD (whole); D-50HOU (owner-words.yaml); part3 C3-6 `set` line and edges; part3b C4-3 (Delivers, Modes, "latest applicable trusted answer", test line), C4-9 comparison edge; part4-2 A10 (3), error direction, test line; onboarding-extras OB-2 `ask.py answer` passage; factory/RULES.md Refusals and doors.
- `diff -q` of the scratchpad diff against `git diff 28bc4a4c9eed 39d1a469aae7 -- <two drafts>`: SAME.
- `grep -n -o "knowledge.py set[^`]*"` over both drafts: 8 hits; HP-1b line 12 is the one without `--value`.
- `grep -rli project-answers`: 10 files; control `collect/words`: 16.
- Python byte check: HP-1b 8782 bytes, CRLF 0, Cyrillic 0, control 1.
- `python -B forge/tools/refs.py check`: `refs: green`, exit 0.
