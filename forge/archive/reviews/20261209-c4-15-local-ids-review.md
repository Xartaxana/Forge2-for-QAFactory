# Review: C4-15 local ids draft (LI-1..LI-30) -- critic t-9864JGZ, 09.12.2026

Reviewed: forge/specs/20261209-c4-15-local-ids-draft.md at 7b4fec4 (HEAD). Sources read: forge/specs/reviews/20261209-pathres1-review.md (F1..F10), forge/specs/reviews/20261209-pathres1-rereview.md (N3, N5), forge/specs/20261130-collector-card-draft.md (rows Q11, Q12, R16), forge/specs/reviews/20261208-ins1-install-entry-review.md (B1, F12) and its rereview (B1, F12 closed, K3, K13), part3b C4-14, C4-15.

## Verdict per passage

| LI | id | source meaning (carrier) | verdict |
|---|---|---|---|
| 1 | collector Q11, R16 | Q11: `project_id` (hash of remote plus root relative to git top, by `Within`), in the set A passport (Q12); R16: absolute paths -> `<project>` | meaning kept |
| 2 | F2 | lexical stored form vs resolved judge; scenario: `qa/out` retargeted to `src/` passes `permitted`; key "a retargeted link refused" | meaning kept |
| 3 | F1 | outside paths have no road: (a) lease under `/srv/leases` cannot open, (b) test writes under an outside `tests` root refused, (c) rows | meaning kept (wording note, fix 1) |
| 4 | F6 | two stored forms for one Windows file | meaning kept |
| 5 | F8 | volume read as device id makes a mount inside the project `outside` | meaning kept |
| 6 | F5 | F5 (a): command form that does not depend on the working folder | meaning kept |
| 7 | N5 | `Command` does not escape what it double-quotes: the shell expands `$x`, the hook cannot start | meaning kept (attachment note, fix 2) |
| 8 | Q11 | `project_id` over the root written relative to the git top by `Within` | meaning kept (New omits the remote URL half of the hash; true as stated, the part `Within` serves) |
| 9 | F5 | F5 (b): a root-relative print read from `proj/src` opens the wrong file | meaning kept |
| 10 | F2 | fix "one resolved form for both" | meaning kept |
| 11 | F6 | fix "store the case found on disk" | meaning kept |
| 12 | F8 | device id is the defect | meaning kept |
| 13 | F1 | paths under outside granted roots | meaning kept |
| 14 | N3 | `work_root` missing from the granted roots (fix: add it) | meaning kept |
| 15 | F5 | F5 (c): `Rel(p, from)` with `from` not the root | meaning kept |
| 16 | F1, F2 | as LI-13, LI-10 | meaning kept |
| 17 | F5 | title "the working folder is not the root" | meaning kept |
| 18 | F6, F8 | disk's case; "a volume is a drive letter or UNC share" | meaning kept |
| 19 | F5 | F5 (a) command form | meaning kept |
| 20 | F7 | DoD grep checks less than AR-4 says and runs once; fix wider pattern, counter row | meaning kept |
| 21 | F2 | one resolved form | meaning kept |
| 22 | F2 | one resolved form | meaning kept |
| 23 | F1 | paths under outside roots | meaning kept |
| 24 | F5 | title | meaning kept |
| 25 | N3 | `work_root` among the granted roots | meaning kept |
| 26 | N5 | fix: `Command` refuses, not escapes | meaning kept |
| 27 | F10 | `.light-factory/` sits in her project, "n/a -- package-internal" mislabelled | meaning kept |
| 28 | F1 | F-PR2 decides the value; nothing decided the paths under it | meaning kept (restated outside the parentheses; Delivers head and K10 already grant it, so no new rule) |
| 29 | B1 (INS-1 review) | "the swap and rollback can lose the copy in use" | meaning kept |
| 30 | F12 (INS-1 review) | release `.git/` copied into the package; fix "VCS metadata never part of the package" | meaning kept |

## Findings

1. (fix, not blocking) forge/specs/20261209-c4-15-local-ids-draft.md:32 (LI-3): "under her outside place" calls F1 (b)'s `tests` root a place, but C3-6 keeps places (`*_place`) and roots apart. Also "opens" fits F1 (a), but F1 (b) was a refused write. The rule's own words ("under an outside granted root") stay, so the meaning holds. Suggested: "(so a lease or a test file under her outside place or root is reached)".
2. (fix, not blocking) forge/specs/20261209-c4-15-local-ids-draft.md:40 (LI-7): the new parenthesis sits straight after "the line placed by hand", so "unescaped, the shell would expand it" can be read as describing the hand-placed line, not the reason for refusing. Suggested: "(escaping is not tried: a quoted `$` or backtick would be expanded by the shell and the hook not start; which shell runs it ...". The meaning of N5 is unchanged either way.

No passage changes meaning. 0 blocking.

## Seam and class notes
- Edge "after apply no draft-local id left in C4-12..C4-15": I applied LI-1..30 to an in-memory copy. What is left is R1..R9 (C4-14's own refusals, defined in its Delivers: "required (R1)", "-> R8", "-> R9", "-> R5", "-> R6") and N9 three times (frame contract, part3 "N9 (no new roots in comparison/night)"). Both are correctly left (draft small choices 2, 4). Positive control: the same regex on the base gives 33 hits (31 in C4-15, 2 in C4-14). 10 lines changed, line count unchanged.
- Siblings, counted, not fixed (same regex shape, `grep -o -w`, card ranges from the `### ` headings). C4-9: 71 hits, Q 45 over 23 ids (Q1..Q33) and R 26 over 7 ids (R1, R10, R12, R13, R17, R18, R21). C4-1: 8 (R15 x2, R16 x3, R18 x3). C4-8: 3 (R15 x1, R16 x2). Outside the asked set, C4-2 has 1 (R15 at its ref line). The draft's own trail names more in C4-9 (E3..E10, N2, N12); I did not count those. They are a proposed node for the Lead to open, owner the Lead.
- LQ1 (prefixed F-OB/F-HP/F-INS/F-PR kept): this is a non-goal by the Lead's ruling. Not reviewed.

## Spot-checks
- Every Old exactly once at HEAD: all 30 at count 1, as part of the apply (the Lead's script check reproduced, not extended).
- No other in-flight Old broken: all 26 Olds of RW2-28..RW2-53 (forge/specs/20261209-rewalk2-fixes-draft.md) still count 1 after the LI apply (count 1 before).
- Draft fact "31 occurrences in C4-15": reproduced (`grep -n -o -w` over part3b gives 2+4+2+1+1+6+7+6+2 = 31 on the C4-15 lines).

probe: none -- docs-only wording draft, no new behaviour.
class completeness: walked every id occurrence in C4-12..C4-15 (the 33 hits), each id back to its source finding. Sibling cards counted above. Same-surface neighbours (frame ids N9, card-defined R1..R9) were checked and correctly left.
tests: n/a -- no test file, no behaviour; the draft's section 6 Grep test was reproduced (above).
duplication and consistency: none found -- F2 is rendered two ways (consequence in LI-2, fix in LI-10/21/22), and N5 two ways (hazard in LI-7, fix in LI-26). Each rendering is true to the source.
code quality: n/a -- no code.
one road: no mechanism touched; the citation text only.
variety: none -- citation text, read by no code.
LI-1..LI-30: fit_with_fixes -- 30 meanings kept, 0 changed; 2 non-blocking wording fixes (LI-3, LI-7).

## Trail
- Read: the draft whole; part3b C4-14 test line and C4-15 lines (scratch copy /tmp/claude-0/s/162320899550/scratchpad/c415.txt); pathres1 review F1..F10 (F1, F2, F5 in full); rereview N3, N5 and summary lines F1, F5; collector draft rows Q11, Q12, R16; INS-1 review B1 (full), F12; INS-1 rereview B1, F12, the Tests line (K3, K13); C4-14 K3, K13; rewalk2 RW2-46..53 heads.
- Script /tmp/claude-0/s/162320899550/scratchpad/t-9864JGZ-1/apply.py output: `passages 30` (no count != 1 line); `residual Counter({'R5': 8, 'R9': 4, 'R6': 4, 'N9': 3, 'R8': 3, 'R2': 3, 'R3': 2, 'R1': 2})`; `lines changed 10 linecount same True`; RW2-28..53 all `(1, 1)`.
- Control: `control base 33 {'B1': 1, 'F12': 1, 'Q11': 2, 'R16': 1, 'F2': 5, 'F1': 5, 'F6': 3, 'F8': 3, 'F5': 6, 'N5': 2, 'N3': 2, 'F7': 1, 'F10': 1}`.
- DoD `python -B forge/tools/refs.py check` (HEAD, draft not applied): tail `legacy rows not judged against a base` / `refs: green`.
