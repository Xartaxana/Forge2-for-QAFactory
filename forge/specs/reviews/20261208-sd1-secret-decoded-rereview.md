# SD-1 plan re-review: draft r1 (critic t-9832JGZ, designer fix round t-9824JGZ, commit 2d419f5a4aaf)

Verdict: fit_with_fixes -- 0 blockers, 5 fixes, 5 notes. Every r0 finding is fixed. The new `secret_write` road is the smallest carrier, and every refusal keeps a door in the spec text. The fixes are text-level. None of them reopens B1 or B2.

## Verdict lines

- Olds (29): fit -- 25 HEAD Olds found once each (part3b 17, part3 3, main spec 2, part5 3), 0 in the other `2026112*-spec*` parts. SD1-P3, P16, P17 and P21 are found once each in OB-2's News and 0 at HEAD. No two SD-1 Old spans overlap. No pending draft's Old overlaps an SD-1 span. The one hit is landed L-164 LF4f (N5).
- B1: fixed -- SD1-P18 (frame 2a enum and `target`), P19 (C3-1 `permitted` both-match, readers, K14), P20 (C4-3 entry, K18), P21 (C4-5 door and `permitted` call), P14, P15 (test row), section 1 "The person's word road". Residuals F1, F2, F5.
- B2: fixed -- SD1-P1 and P6: "each round decodes every valid percent triplet or JSON escape and keeps an invalid one as written", for `hits` and `redact` alike. The K2b rows (SD1-P4, P5) are the stray `%` and the invalid escape beside an encoded token, and a lone `%` with no crash. The text stops on no bad escape. Residuals F4, N1.
- F3: fixed -- SD1-P22 (A25 door, `permitted` call, K2 and test rows).
- F4: fixed -- section 8 greps `unquote\(|unescape\(` and the builder-named functions, for both decode calls. Rerun at HEAD: 0. Control: the bare form gives 2.
- F5: fixed -- K2b 1 MB row, its time in the hand-back (SD1-P4, P5, section 8).
- F6: fixed -- SD1-P7: callers name, refusers refuse.
- F7: fixed -- parity over `token_regex`/`block_regex` ids on a path no `path_glob` row matches (SD1-P4, P5).
- N8, N9, N10, N11, N13: applied, at the places the revision block names. N12: not applied, correctly. The record is the Lead's.
- `secret_write` as the smallest carrier: fit -- it adds one enum value and no field. The value appears in one enumeration only, the frame (grep `write|publish` over the parts: 1 hit; control: `branch_switch` hits the frame and part10). `target` already carries a per-action object. `action: write` would merge the scopes C4-3 keeps apart (quote verified in part3b: "Permission to write, permission to pass a named gate ... have separate scopes"). Residual F1 (scope wording), F3 (id stability).
- doors: fit_with_fixes -- K3 offers the rewrite or `secret_write`. A25 offers `--needs-env` or `secret_write`. Comparison and night: refused, named in the report, rewrite door kept. Forge gate: rewording (N8, named). F2: the exec-command door is missing from the hook's string and has no test row.
- tests: fit_with_fixes -- each fixed passage has its row: B1 -> SD1-P15 (`factory/tests/test_hooks.py`), K14 `test_record.py`, K18 `test_ask.py`; F3 -> A25 K2 `test_run_tests.py`; B2, F5, F7 -> K2b `test_secret_rows.py`; F4 -> DoD; F6 -> text only. F2 and F4 add rows.
- readers: fit_with_fixes -- F5 (the `.bin` door).
- one road (Q12): fit -- one view reader, one permissions road, one question cause (`outward_permission`), one reader (`record.permitted`).
- factory node: fit -- `project differs:` in section 2, `FA:` on every passage. The section-2 line on her `secret_write` word is new.
- VARIETY: fit -- the permission is byte-level and reads no axis value. An unmatched action never opens a write.
- architecture: fit_with_fixes -- AR-9, AR-15, AR-27, AR-28, AR-29, P13, P15 and P31 are named. AR-9 has a gap on F2.
- DUPLICATION AND CONSISTENCY: none found -- I grepped `secret_write` at 2d10deb (0; control `branch_switch` 1) and permission-action enumerations (1). The `.bin` permission door is a neighbour, F5.
- CODE QUALITY: n/a -- plan gate.
- class completeness: I walked the refusers on `hits` (K3, A25, forge gate), the readers of `permissions` (outward hook, X5, `delivery`, `.bin` door, A35) and the decode-failure axis across both views and both decode kinds (N1).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings

**F1 (fix) The scope of a `secret_write` row contradicts small choice 12.** The draft says the row covers one file in three places: SD1-P18 ("`paths`, the one file on which it opens that row"), SD1-P20 ("opens that row on that file only") and section 1 ("Her word opens one row on one file"). Small choice 12 says instead that "a `paths` entry ending in `/` keeps the frame's reading", so an entry ending in `/` holds every path under it. SD1-P19's both-match uses that generic path reading. Input: `permits` `paths: [tests/fixtures/]`, `target` R. Small choice 12 and P19 open R on every file under the folder, while P18 and P20 refuse all but one. K14's "that row on another file -> `none`" does not decide which. The error is the wider one. Fix: choose one rule. The safe one: a `secret_write` entry is one literal file, and `ask.py` refuses an entry ending in `/`, with a K14 or K18 row. The other choice: keep the folder reading, reword P18, P20 and section 1, and have her question say "every file under". The choice is the designer's; the Lead accepts it. Blocks: no; apply before acceptance.

**F2 (fix) A refused command gets a door that never opens.** SD1-P21's hook door names only `ask.py ask` with `secret_write`, "the file and the row id". Section 1 and SD1-P20 say the door for a command holding a match is to write the value to a file first. That road is not in the hook's string. Scenario: `curl -d 'k=<fake>'` is refused. The session asks for some path, she allows it, the row is written, and the same command is refused again: there is no path for `permitted` to match. That loops, an AR-9 gap by the draft's own invariant line. SD1-P15 has no command row. Fix: the P21 door gains "a command holding it: write the value to a file first (that write may take her word), then pass the file". Add a P15 row: a command holding a token-shaped fake -> refused, the door naming the file road; the file written under her row and the command reading it -> allowed. Blocks: no.

**F3 (fix) A `stand` literal row has no id for `target` to hold.** SD-1 makes the row id `hits` names a stored, matched key. C4-11 gives project rows the prefix `project-`, but its "one escaped literal row per value of 8+ characters" has no id form in part3b or in OB-2 (grep `stand-|stand:` gives 0; control: "prefixed `project-`" gives 1). Scenario: if the builder numbers the ids by position, she allows the second `stand` value on `config/test.env`. The stand list is then reordered, and her row opens a different secret on that file with no question. Fix: in SD1-P1 or P6, name the literal row's id as built from the secret's name, never from its value. The alternative: say a `secret_write` row never opens a literal row. Blocks: no.

**F4 (fix) The parity row leaves `redact`'s half of B2 unrowed.** SD1-P4 compares ids over "every text of K5's encoded set", which is the C4-11 K5 (OB-2) texts. Those texts hold no stray `%` and no invalid escape. B2's report-side miss (the word not redacted) is therefore covered only by the one-site DoD grep. "K5" also names the C4-10 tracked-file scan. Fix: "over every text of C4-11 K5's (OB-2) encoded set and K2b's words", in P4 and P5. Blocks: no.

**F5 (fix) A reader of permission rows has no answer.** The `.bin` door in C4-5 edges and in A25 Delivers reads "a live `permissions` row naming the file", without naming an action. Section 6 lists the outward hook, X5, `delivery`, part 4, part 4-2, A35 and PN-2, but not this one. Scenario: a builder who reads "naming the file" as any action lets her `secret_write` (R, F) open F's unread bytes at the outward exit. Fix: add a readers line, "`.bin` door: unchanged, it asks `permitted` for `write`, a `secret_write` row never matches", or name the action in the edge. Blocks: no.

## Notes

- N1: "a round that changes nothing ends that word's rounds" can be read as ending both kinds. Write "ends that kind's rounds". K2b's percent row and `\u` row kill the wrong reading in either order. A word that mixes the kinds (percent-encoded `\u` escapes) is left to OB-2's unstated order. Name it as a residual, or add a row.
- N2: the reused cause `outward_permission` carries class `outward_write` and the `go_on_without` label "it stays local". For a write inside the roots both read wrongly to her, since nothing is written anywhere. Small choice 11 should name the label she sees and the class. `risk` would fit.
- N3: the question names file, row and line, never the value. Its text should say in words what the value is, and that the row then opens every value of that row in that file: a later real secret matching R in F also passes. C4-3 shows the scope to her.
- N4: the K3 door now says both "a value the work needs is named by its variable, never written (S10)" and "a value the work needs as written -> ask the person". Word the two as a real secret against a secret-shaped fake.
- N5: SD1-P20's Old ends where landed L-164 LF4f's text begins ("opens only its scope. Never in `mode: ...`"). After the apply, "Never in `mode: comparison|night`" follows the `secret_write` sentence and still reads right. No action.

## Seam and class notes

- ORDER: after OB-2. SD1-P16 and P21 are disjoint inside OB2-P8's New. PN-2 does not overlap (script). Manifest: C3-1 gets the enum value and `permitted` before the C4-5, C4-3 and A25 calls.
- A25 is deferred to the last phase. SD1-P22 rides with it, and one question on the `--file` path opens both the draft write (K3) and the store (A25), with the same path and row.

## Spot-checks

- Every OB-2 Old found once lies inside an OB-2 New: P21 and P16 in OB2-P8 (read), P3 in OB2-P12 and P17 in OB2-P4 (r0 verdict, OB-2 unchanged since then).
- `permitted` at HEAD (part3 C3-1) matches "`paths` hold the path ... or whose `target` equals the target". P19's both-match edits that clause.
- C4-3 K18 and the PERMISSIONS text read: `ask.py` writes "`paths` or `target` from `permits`", and P20's later sentence says it copies both for `secret_write`.
- `secret_write` gives 0 hits at 2d10deb. Control: `branch_switch` gives 1.
- Specs HEAD vs 2d419f5: `git diff --stat` empty.

## Trail

Read: the r1 draft (whole); my t-9828JGZ verdict; frame 2a permission row; C3-1 `permitted`; C4-3 PERMISSIONS, person classes, K18; C4-5 Delivers, keys and edges; C4-11 literal rows and edges; A25 (whole); OB2-P8, P12, P14 (K5); R18 at HEAD; L-164 LF4f.

Commands (scratchpad t-9832JGZ-1):
- `olds.py`: 29 Olds; each `spec {part: 1} | ob2 0`, or `spec {} | ob2 1` for P3, P16, P17, P21.
- self-overlap: `spans 29 self-overlaps 0`.
- `overlap.py` over `202612*.md` without SD-1: 1 line, `20261208-l164-fixes-draft.md | part3b | A permission needs no refused` (landed, 02c31c5). Control (SD-1 kept): 30 lines.
- `grep -rIn -i "unquote(\|unescape(" forge/hooks`: 0. The bare form: 2 lines in foreign_write.py. Control: piped `unquote(s)` gives 1.
- `git grep -c secret_write 2d10deb24c30 -- forge factory`: none. `branch_switch` in the frame: 1.
- grep `stand-|stand:` over part3b, OB-2 and part5: 0. Control: "prefixed `project-`" gives 1.
