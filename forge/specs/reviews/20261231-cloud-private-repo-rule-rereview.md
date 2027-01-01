# Re-review: the fixes of the private-repository rule (commit 1047b6240, task t-11787EIN)

Verdict: **fit**. Blocking findings: 0. Each fix F1 to F5 is applied as asked, and the four files hold no other change.

## Verdict lines

- F1, record ids out of the two general files: fit -- `forge/CLOUD.md` and the skill no longer hold W-1001EIN; both origin lines stand in `forge/rule-origins.md` under the headings the first verdict names; `words.py check` exits 0 with `general files: 188 read, 0 citations`
- F2, no address in the chat report: fit -- text B, equal in words
- F3, no setting or a refused call: fit -- text A, equal character for character
- F4, item 5 of EXAMS.md 10.5: fit -- text C, equal once the quote's line is joined; the rest of the item is untouched
- F5, the unmeasured call: fit -- the words stand directly after "Not measured: " in the scheduled-task bullet, the only "Not measured: " in the file
- edge, a fix differs from A, B or C: fit -- no differing word
- edge, a sentence nobody asked for: fit -- the parent's text with only the asked replacements equals the commit's text
- edge, `words.py check` exit: fit -- 0
- edge, origin lines begin with the rule's first words: fit -- "A cloud session whose setting" opens `forge/CLOUD.md:10`; "Run `python -B forge/tools/spend_share.py` in" opens line 47 of the skill, one match each
- edge, place of F5: fit
- Tests: none, a text. The builder's check, `words.py check`, would have shown F1 failing (the first verdict saw it red); it cannot show F2 to F5, which rest on the comparison below.
- Q3 seams: fit -- origin lines are added in the files' own order, nothing reordered
- Q6, Q7, Q8, Q12: no new matter -- no code; line endings unchanged; F1 was the one-road finding and is closed
- class completeness: the three passages and `forge/rule-origins.md`; W-1001EIN remains in EXAMS.md only among the three passages, as the first verdict allows

## Findings

None.

replacement texts: none

## Trail

- Read: `git show 1047b6240` for the four files; the first verdict whole; ROLES.md, critic; head of `forge/rule-origins.md` and its two sections.
- A script over git blobs took the parent's text, put in A, B, C as quoted in the first verdict and the F5 insert, and compared with the commit: `CLOUD exact True`, `SKILL words True`, `EXAMS exact True`. Condition: CLOUD.md and EXAMS.md are compared character for character over the whole file, the quote's lines joined by one space; the skill over the whole file with every run of whitespace taken as one space.
- `forge/rule-origins.md`: 2 lines more than the parent; both added lines stand word for word in the first verdict.
- `python -B forge/tools/words.py check`: exit 0, `2865 citations`, `general files: 188 read, 0 citations`. It ran on the shared working tree, whose four files equal the commit's (whitespace aside).
- Not checked: the commit message's claim that the check was red on 368c346aa; no CI run read. The work-list and journal lines of the commit are out of scope.
- probe: none -- a text, no code behaviour.
- `~/.forge/spend/setting.json` was not opened; no address is written here.
