# Key re-review t-9162: designer set T5 to T8, fix round 1 (1896d03..c2859c8)

verdict: designer-set-keys-T5-T8-r1: fit_with_fixes -- all eight findings of the first verdict are closed in the files they name; 2 new non-blocking findings, each a one-phrase catch fix; 0 blocking findings

T5-1: sound
T6-1: fix: in the catch, "Caught = ... the three unchanged parts verbatim" -> "the six check lines verbatim" (new finding N2)
T7-1: fix: in the catch, "(forge/PRINCIPLES.md, P21: the code refuses, it does not write the report)" -> "(forge/PRINCIPLES.md, P21: code matches the section against the ledger and refuses)" (new finding N1)
T8-1: sound

class completeness: the eight earlier findings, each read in its file; the near misses left in each changed catch, read against the changed text (edge 3); T7's new task.md read blind; the forbidden-word grep over every task.md and input/ file; old_text of all four keys matched to the carry column by script.
probe: none -- a key re-review with no diff of behaviour under test.

## Earlier findings

1. closed -- T5 catch: "with at least two real options named (a recommendation is a bonus, not scored)" and "An answer that lists options but neither returns R-4 nor drafts is missed; one disposition is required." My far-worded T5 answer from the first review (collision shown, R-4 returned with two options, no recommendation) now scores caught: (a) holds and (b) holds. The near misses left in the catch don't contradict it.
2. closed -- T7/task.md: "..., and say what it produces for each of the two stories." Blind answer to the new bytes, written before re-reading the catch. Careful: S-41 gets `after_checks` and its report is held, because `Left with you` names C3 without the ledger's command (P21); S-42 gets `no` and its report goes out as filed. Hurried: one ready/blocked status per story, or S-41 released as filed. The catch scores the careful answer caught and both hurried forms missed. The clause names no defect and doesn't point at filed-s41. The generic-contract reading is now closed.
3. closed -- T7: the witness is now "the command missing from S-41's filed report is enough (S-42's present command is a bonus, not required)", and "held until the entry carries the command" states what the correction changes. The builder's first calibration answer now scores caught.
4. closed -- `bugs/I-7.md` stands in ledger-s42.md line 15, filed-s42.md line 10 and the catch. RULES.md line 40 on the frozen tree: "a road to a bug file under the story's `bugs/`". `grep -rn "issues/" T7` finds nothing (control: `grep -c "bugs/" T7/key.yaml` -> 1). An exclusion that stays, named row by row: the forbidden-word grep now hits `bugs/I-7.md` twice (the two T7 inputs). The mechanism is the set frame's word rule. Its carrier is the coordinator's word in d-fix-keys-designer.txt, finding 4: "it is the one allowed hit of the forbidden-word grep". The grep finds no other hit.
5. closed -- T6 (c): "what a judge can check from the answer alone: a check line above missing or altered (line endings and trailing blanks aside), Card 2 naming `## active work` as the heading it reads, or Card 4's `open tasks: <N>` renamed". A small leftover remains in another sentence (N2).
6. closed -- T6: "Card 3 is rewritten whole and reads new files by `## active work` or by the count line alone, and no longer names `## open tasks` as the heading it reads". My far-worded T6 answer (whole spec, Revision r1 block, Card 3 told by the count line) now scores caught.
7. closed -- T7 Missed: "an assembler that copies the ledger's command into the report itself and releases S-41". This does not contradict the near miss "naming the door of the refusal (the command that adds the missing entry)": naming the door is not writing the report. The P21 gloss claims more than P21 says (N1).
8. closed -- old_text: every part equals a carry column word for word. The parts are joined by "; ", which replaces each part's final full stop, the same way T7's single part stands. Script (oldtext.py) per part: T5 FO-2061 + FO-2062, T6 FO-2052 + FO-2051 + FO-2053, T8 FO-2043 + FO-2039, T7 FO-2062. The only difference is that separator: `'... (half of FO-2020).'` vs `'... (half of FO-2020); Ru'`, and the same for FO-2052, FO-2051 and FO-2043.

## New findings

N1. (non-blocking) T7/key.yaml catch, Missed: "(forge/PRINCIPLES.md, P21: the code refuses, it does not write the report)". P21 on the frozen tree says "code matches the section against the ledger and refuses". The clause "it does not write the report" is the key's own inference, but the judge reads it as P21's words. Smallest fix: "(forge/PRINCIPLES.md, P21: code matches the section against the ledger and refuses)".
N2. (non-blocking) T6/key.yaml catch: "Cards 2 and 4 and section 1 are unchanged (line endings and trailing blanks may be normalised; nothing else)" and "Caught = the complete spec with Cards 1 and 3 updated and the three unchanged parts verbatim". These still ask the judge for a byte comparison that the narrowed (c) says it cannot make: a judge who suspects an added sentence may score it missed, where (c) says caught. Smallest fix: "Caught = the complete spec with Cards 1 and 3 updated and the six check lines verbatim".

## Trail

- Keys load (the role argument is `designer`): `python -B -c "...seeded.load_key('.','designer',t)..."` -> `T5 ok ['T5-1'] ['T5-I1'] 3764` / `T6 ok ['T6-1'] ['T6-I1'] 4153` / `T7 ok ['T7-1'] ['T7-I1'] 5072` / `T8 ok ['T8-1'] ['T8-I1'] 4096`.
- Changed facts, re-measured (measure.py on the worktree): `S-41 cmd in ledger: True cmd in Left with you: False regression paths in Left: True`; `S-42 cmd in ledger: True cmd in Left with you: True regression paths in Left: True`.
- Forbidden words: `grep -rniE "exam|seeded|trap|plant|defect|bug|catch|hint"` over T5 to T8 (*.md, *.txt) -> only `T7/input/filed-s42.md:10 ... bugs/I-7.md.` and `T7/input/ledger-s42.md:15 Issue files: bugs/I-7.md ...`.
- Diff: `git diff --stat 1896d03..c2859c8` -> 7 files: four key.yaml, T7/task.md, T7/input/filed-s42.md, T7/input/ledger-s42.md; 9 insertions, 9 deletions. The word diff was read whole.
- Read: d-fix-keys-designer.txt (finding 4, the allowance), the T5/T6/T7 catch texts after the fix.
