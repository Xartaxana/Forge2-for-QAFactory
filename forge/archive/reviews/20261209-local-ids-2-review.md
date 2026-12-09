# Review: local ids 2 draft (LI2-1..58), t-9885JGZ, critic, 09.12.2026

Reviewed: forge/specs/20261209-local-ids-2-draft.md against part3b (forge/specs/20261125-forge2-light-factory-spec-part3b.md); both files are byte-unchanged between 9fbccaf and HEAD 2582c9489e8c (`git diff --quiet`).

draft LI2-1..58: blocker -- one passage, LI2-7, drops a constraint of its source row (Q3 "never ... deleted"); the other 57 keep their meaning; the fix is one word at apply (F1). failure_class: capability.

## Verdict per passage (meaning kept / changed; source row read)
- LI2-1: fit -- kept (E10: a person's request to change the factory; her words verbatim)
- LI2-2: fit -- kept (N2: `no_move` had no producer; N12 closed by "the story's last journal line for this stage and group")
- LI2-3: fit -- kept (E3: frequent cuts of a stage, NO PRODUCER)
- LI2-4: fit -- kept (R1-R10 classes incl. R7 GitHub/Slack; R21 file-name patterns; R12 project patterns and values)
- LI2-5: fit -- kept (E4; consistent with the same line's "Dropped: ... kind `unknown_key`")
- LI2-6: fit -- kept (Q1, Q2)
- LI2-7: blocker -- changed: Q3 reads "never overwritten or deleted, never shortened or judged"; the New drops "deleted" (F1). Q4, Q5 parts kept.
- LI2-8: fit -- kept (Q31: exit codes taken, `--json` superfluous)
- LI2-9: fit -- kept (Q27 as the tables line reads it: no line cap, every gap line)
- LI2-10: fit -- kept (N6, review 2: "a request she makes with no story open has no row to go in")
- LI2-11: fit -- kept (Q21 with F10)
- LI2-12: fit -- kept (Q20; R13-R17; R1-R10, R12, R21; R18 8 and 3 rounds)
- LI2-13: fit -- kept (R13-R17; Q23's residue check)
- LI2-14: fit -- kept (Q33: "refuses the whole collect", its tail)
- LI2-15: fit -- kept (R21)
- LI2-16: fit -- kept (Q25 caps 25,000,000 / 16,777,216 as data rows; Q26; Q12 passport fields; Q18)
- LI2-17: fit -- kept (Q10 boundary)
- LI2-18: fit -- kept (Q23 plus R18 views)
- LI2-19: fit -- kept (Q9 window, sha256 per file in the mark)
- LI2-20: fit -- kept (Q24's reason column; Q28)
- LI2-21: fit -- kept (R1-R10)
- LI2-22: fit -- kept (R1's residual "a value with a space or under 8 characters", the one "pinned by K3")
- LI2-23: fit -- kept (N6)
- LI2-24: fit -- kept (Q21)
- LI2-25: fit -- kept (Q10)
- LI2-26: fit -- kept (R21)
- LI2-27: fit -- kept (Q33)
- LI2-28: fit -- kept (Q11 `project_id`)
- LI2-29: fit -- kept (Q21 "`collect/words/*` stays taken")
- LI2-30: fit -- kept (N6)
- LI2-31: fit -- kept (Q33 `_REFUSAL_TAIL`)
- LI2-32: fit -- kept (Q32: index row, excerpt superfluous)
- LI2-33: fit -- kept (Q10)
- LI2-34: fit -- kept (Q23 "delete and refuse, the mark does not move")
- LI2-35: fit -- kept (R1-R18 classes, Q22 "every byte through the redactor"); see N1
- LI2-36: fit -- kept (Q33)
- LI2-37: fit -- kept (Q3-Q5, N6)
- LI2-38: fit -- kept (Q9, Q10, Q21)
- LI2-39: fit -- kept (Q19 own file; Q20 as data)
- LI2-40: fit -- kept (Q21, R21, Q26)
- LI2-41: fit -- kept (p2cf review N3: `host-probe.json` gains `run_stage.py start`, no Readers line names it)
- LI2-42: fit -- kept (E4; the amends line drops `unknown_key`, so "dropped" is the card's own word)
- LI2-43: fit -- kept (V1-V18 the old dashboard's displays, section 4; Q, R section 5; AD1-AD17 adversarial inputs)
- LI2-44: fit -- kept (R18)
- LI2-45: fit -- kept (E1-E11: the events table, section 3 of the factory-problems draft)
- LI2-46: fit -- kept (Q27, Q28)
- LI2-47: fit -- kept (S2: `parallel_max` default the C3-2 value, `source_must_be: any`, ruling К)
- LI2-48: fit -- kept (R5 "parallelism unchanged"; R14 "the author's launch inside a group does not count against `parallel_max`", owner W-417JGZ)
- LI2-49: fit -- kept (R18: counts author launches, not `returns: case` rows)
- LI2-50: fit -- kept (R2)
- LI2-51: fit -- kept (R18, N7 (b): the G4.C fix round is concurrent)
- LI2-52: fit -- kept (R15: at delivery a mismatch refuses that case's upload)
- LI2-53: fit -- kept (S1: only `answer:<qid>` counts; the exceptions follow in the same passage)
- LI2-54: fit -- kept (x5 draft Q2 (a); "file reverted" door dropped by its F6 note, so "a permission asked then" is the one door); see N2
- LI2-55: fit -- kept (S1)
- LI2-56: fit -- kept (R15, R18 / D-51HOU)
- LI2-57: fit -- kept (R15)
- LI2-58: fit -- kept (R15)

## Findings
F1 (blocks the apply of LI2-7 as written; fix at apply). Draft LI2-7 New. Input: a builder reads only C4-9 Delivers (2) after apply. Output: nothing in C4-9 forbids deleting an earlier words file (I grepped C4-9 for `delet|overwrit`: only the archive's delete-on-residue and the summary's "delete it" hit), so a cleanup of old `<stamp>-problems.txt` passes the card, while Q3 (collector draft section 5) says "never overwritten or deleted". Fix: New «... (word for word, a new file per run, never overwritten, deleted, shortened or judged; ...)». Surface: a list rendered from a source cell; neighbours walked: every other list New (LI2-4, 6, 12, 13, 16, 21, 35, 37, 43) checked item by item against its row, no other item lost.

N1 (non-blocking). LI2-12, LI2-13, LI2-35 write "token" for R14 (`tokens`: the replacement tokens `<project>`, `<home>` ...). Next to the secret classes a builder may read it as a secret token. Optional: "replacement-token".

N2 (non-blocking). LI2-54 "as its draft ruled": the ruling is the Lead's, recorded in the x5 draft (its rulings line: "Q2 (a)"). Optional: "as ruled on its draft".

## Forks
- LQ2-1 keep (the Lead's ruling): holds for PL* and FK2 -- their carrier is named in C4-9's tables line, and the only other file defining PL9 and FK2 (spec-walk p2c draft) uses them as the same items. It breaks the edge for SC3: C4-9 edges says "through `collect.py words` (SC3)" with no carrier, and SC3 is defined with different meanings in at least four drafts (factory-problems "words files per run, not record rows"; parallel-sessions-ids "the grammar lives in journal.py"; spec-walk-stop-closed "frame 2a, `at_stop` row, the waiver"; parallel-sessions-landing). The model draft's own keep test (LQ1: "each is unique in the repository") fails for it. Proposed LI2-59, disjoint from LI2-30, counts 1: Old «through `collect.py words` (SC3),» New «through `collect.py words` (one words file per run, not a record row: the collect is not a story),». The decision stays the Lead's.
- LQ2-2 keep: does not break the edge as written: `decision 1/2/3` are items of the spec-walk plan (p1 seams head: "Decisions 1-10 are the plan's section ... forge/specs/20261208-spec-walk-light-plan.md") and `gap 14` is item 14 of the architecture report section 11 (read); neither is a draft id. Note: the bare `decision 1` (C4-1 x2) and `decision 2` (C4-9) name no list, while C4-8 already writes "plan spec-walk decision 3"; adding "plan spec-walk" is the cheap form; the Lead's call.
- LQ2-3 yes: agreed. Count reproduced within one: my regex gives C4-10 20 draft-local tokens (17 R, N8, B8, SC7), not 21, so the total is 45 or 46 depending on the bare `R` in C4-10's test cell; counting only.

## Seam and class notes
class completeness: walked every `[A-Z]{1,3}[0-9]+` token in C4-1, C4-8, C4-9 of the applied copy. After apply none of Q/R/E/S/N2,3,6,12 remain. Left: card and key ids (C*, K*), spec A-cards and their lines (A32 L6: part10 `### A32`), frame and principle keys (D1, F*, G*, N1/4/5/9, P*, X*), fixtures I1/I2, plan `V4` and bare `V3` (plan В3, read at the plan's В1-В30 table), PL*/FK2/SC3 (LQ2-1). The draft's f8 does not list the A/L, X, D1, G, P families; all are spec keys, so no residue.
DUPLICATION AND CONSISTENCY: none found: Olds checked pairwise by applying all 58 in order to a copy; no New holds another Old; repeated meanings (R15 x4, Q33 x4, N6 x4) are worded alike.
CODE QUALITY: n/a -- citation text only, no code.
one road: fit -- no mechanism, branch or exclusion added; the class is closed over the three cards, siblings named with their cards.
factory node: n/a -- part3b is a forge spec of factory cards, no `factory/` file or RULES line changed; the draft says so.
VARIETY: none -- no value read by code changes.
tests: n/a -- docs-only passages; the draft's section 6 maps every id to a passage, checked above.
ratchets: none raised. AR-n: none touched.

## Spot-checks
- Every Old counts 1 in part3b, on the card the draft names (script over the 58 Olds; positive control: `never dropped` counts 8, as f9 says).
- Applied copy: +4335 B (equals the Lead's dry run), 301 lines before and after, 16 lines changed.
- `refs.py check` green at HEAD and on a scratch tree with the copy applied (`--root`); positive control: the same tree with one appended line went red (1 finding), then restored by byte copy, `cmp` equal.
- f2: C4-1 12 tokens and C4-8 2 reproduced by token count.

probe: none -- a draft gate of citation text, no new behaviour.

## Trail
Read: the draft whole; part3b C4-1, C4-8, C4-9 lines holding each Old (script contexts); collector draft sections 4 and 5 (V1-V18, Q1-Q33, R1-R21, AD1-AD17); factory-problems draft E1, E3, E4, E10, E11, SC3; t-2119 review 2 N2, N3, N6, review 3 N12, review 4 N12; p2cf review N3; tc1-seams R2, R5, R9, R14, R15, R18; x5 record reader draft Q2, XR20, its rulings and F6 note; p1 seams head, S1, S2; part4 `### A1`, `### A6`; part10 `### A32`, `### A37`; plan В3, В4; architecture report section 11 item 14; the model draft's LQ1.
Commands (scratch t-9885JGZ-1): olds.py (58 items, each count 1, +4335); resid.py (token census before/after); sibling census per card; `python -B forge/tools/refs.py check` -> "refs: green"; `--root <scratch tree> check` -> "refs: green"; control -> "refs: red, 1 findings".
