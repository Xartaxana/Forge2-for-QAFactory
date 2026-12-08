# Spec walk phases 2-4: apply brief (the Lead, 08.12.2026)

Six builders apply the accepted drafts of phases 2-4 into the spec files, one builder per group of target files (disjoint owns).
Drafts (all in `forge/specs/`): `20261208-spec-walk-{p2a1,p2a2,p2b,p2c,p2d,p2e,p2f,p3a,p3b,p3c,p4}-draft.md` and `20261203-requirements-completeness-draft.md` (A37).
Rulings: `20261208-spec-walk-p2-4-seams.md` (U1-U32). Old quotes were checked at cd2b6e0 (phase 1 applied); the files have not changed since, except as listed here.

## Rules for every builder

1. A passage is applied when its header names one of your files (`frame` = `20261125-forge2-light-factory-spec.md`; `part N` = the file whose name ends `-partN.md`; `RULES` = `factory/RULES.md`). Read every draft's passage section for your files; skip the rest.
2. Each Old must occur exactly once in your file before you replace it. An Old that is gone because an earlier passage (any draft) already rewrote that text: apply the later New to the new text only when both intents are plainly kept, and list it in the hand-back as `merged: <draft> <passage> over <draft> <passage>`; otherwise leave it and return it as a question. An Old found zero or two times for another reason: a question, never a guess.
3. Cut from New text every pointer that only a draft reader can resolve: `U<n>`, `seams U<n>`, `ruling U<n>`, `T<n>` seam ids, `p2b`/`p3c`-style draft names (U24's class). Owner words `W-<n>`, decisions `D-<n>`, card ids, `L-<n>` and plan keys stay.
4. No `<file>:<n>` line reference; no new `### <id>` heading except where a passage moves a card heading (A37, C4-9..C4-11).
5. Apply in draft order p2a1, p2a2, p2b, p2c, p2d, p2e, p2f, p3a, p3b, p3c, p4, A37. One commit per file is fine.
6. The hand-back lists per file: passages applied (count per draft), merged ones, questions, and the DoD output.

## Groups

| builder | owns | besides the passages |
|---|---|---|
| A | frame | U27: frame P13 line, axis 9 and 2a `at_stop` read `stops_waived` as a map ("listed" -> "with a `waived` row"). |
| B | part3, part3b | p2a2 P2A-5: the C3-6 `stops_waived` key row as a map (U15) and C3-6 K8's New; U27: C3-2 Stops line and K6 "listed" -> "with a `waived` row"; U6: C3-3 `no_stale` -> `no_unresolved`; p2c F3: the C3-6 `publish_commands` row (U28); p2c F1 (b): the C3-6 `secret_patterns` row, C3-2 and C3-6 deps gain C4-11; p2c F1 (c): C4-4 deps gain C4-11, `stand.py` reads through `load` and `hits` with a K2 row; p3c section 10 F2: the three C3-5 insertions as written there; the collector cards C4-9..C4-11 land as p2c says; U33 N1 (p2b P17) and N2 (p2b P1's last sentence). |
| C | part4, part4-2, part4-3 | p2a P2A-6: the same refusal count in A1 (U15); p2c F1 (e): A9 masking reads through `load` and `hits`, a K2 row in its test; U31: A9 cites the C4-4 G2.1 tool-run sentence by pointer. |
| D | part5, part6 | U33 N4: p3a P21's parenthesis; P2A-6 in A26; p2c F1 (e): A25 `evidence.py replay` reads through `load` and `hits`, a K2 row in its test. |
| E | part2, part7, part8, `20261130-collector-card-draft.md` | P2A-6 in A28; U31: A28 cites the C4-4 `reds` tool-run sentence by pointer; p2c F1 (a): the part 2 C1-5 placement sentence as written in that line. |
| F | part10, part2b, `factory/RULES.md`, `20261203-requirements-completeness-draft.md` | A37 lands as its own text says (part10 home, part2b, frame lines go to builder A by rule 1); U24 N1: A37's context line keyed on optional `sources` leaves; N2: it carries "no second stop"; N4: A37 section 7 closes U4 vs A10 as "no conflict"; U31: A34 cites the clause `rerun_per_agent_run`; RULES rows of every draft (`factory/RULES.md` English, no Cyrillic). |

Every group: U33's class line for p2f's C4-4 node, applied by whichever builder's file that passage names.

Left to the Lead after the merge: `forge/board/check_coverage.py` drops its hard-coded `A37`, `C4-9`, `C4-10`, `C4-11` once the headings are in the spec files; the `amended by:` map of p2c F1 (d) goes to phase 5 with the rest of the amended-by pass; the 28 L-14 details (C2-2, C4-3, RULES) are a designer task after this apply, against the applied text.

## DoD of every builder

`python -B forge/tools/refs.py check && python -B forge/board/check_coverage.py`, plus for F `grep -c -P "[\x{0400}-\x{04FF}]" factory/RULES.md` (0).
