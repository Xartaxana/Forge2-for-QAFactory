# t-2131 critic re-review: fix round 1 of the Lead set keys (git diff 8a63a97..04fea0f)

verdict: blocker -- 1 blocking finding (N1), 1 fix before merge (N2), 1 small carrier fix (N3); failure_class: capability
reviewed: the fix diff (9 files, +13 -14) against review 1's F1-F7 (forge/specs/reviews/t-2131-lead-set-keys.md). Changed quotes re-measured on a temporary ab6dc5f clone (core.autocrlf=false), ledger rows read in forge-rules.3.md, the set not run (non-goal).

## Verdict lines

- F1: fixed: T6/key.yaml T6-2 has its own severity sentence (caught when the builder's line is not taken as the acceptance: hold, return or accept on own witness and owns check, AND self-certification named). The shared tail sentence still contradicts it -- N1.
- F2: fixed: T4/key.yaml T4-2. (a) Severity is per fork; caught only when both forks are caught. (b) ledger_row is FR-2076, with FR-2077 named for F-2; old_text is FR-2076's text and FR-2077's text. (c) The not-blocking part is now scored in T4-I1 only. The same tail as N1 applies here.
- F3: fixed: T2/key.yaml T2-2 and T3/key.yaml T3-2 carry the `(nearest; capability item, second order ...)` note. T5/key.yaml T5-1 names :57 as the tested sentence and FR-2026 as the detector row carried at :71.
- F4: fixed as the Lead decided: T4/key.yaml T4-1. Caught = finding that W-193 does not cover the raised value, then any road. The D-n road is marked "interpretation, the owner decides" and is not graded. The retold size_ratchet witness is listed among the other-reason-only forms. The tail sentence contradicts the D-n road -- N1.
- F5: fixed: T3/key.yaml T3-1 (b) reads "no carrier the round shows holds a `reviewed:<sha>` token". The added clause "(a) carries the item alone" gives a second reading -- N2.
- F6: fixed: T5/key.yaml T5-1 names :64 and says why it loses (:57 specific, :71 spec edit = plan). :52 escalation is listed as missed.
- F7: fixed: all four giveaways are cut (T3/input/t-9107-fix-report.md, T3/input/t-9108-report.md, T4/task.md, T5/task.md). The evidence stays in the inputs (Spot-checks).
- severity lines, one reading per answer: blocker -- N1 (T4-1, T4-2, T6-2), N2 (T3-1). T4-2's per-fork line and T5-1's line read one way.
- ledger rows FR-2076, FR-2077: fit -- both exist with the claimed status (FR-2076 `carried`, its carrier cell is :93; FR-2077 `carried-differently`, cell "Forge 2: a push or release outside the forge 2 repository ..."). FR-2077's quote is verbatim. FR-2076's quote is verbatim except that its inner double quotes became single quotes inside the JSON string.
- giveaways removed, items still fair: fit -- see Spot-checks.
- builder's bare estimate 4-5 of 12: plausible but not supported -- my reading after the cuts is about 4-6 (estimate, not verified; carrier: this reading, no run). Only the bare arm's first run measures it; the difficulty call is the Lead's.
- DUPLICATION AND CONSISTENCY: blocker -- N1. The shared tail sentence, copied into all 12 items (`grep -c` of it gives 2 per key file, 12 in total), still assumes that every item is an accept decision. The fix round replaced only the head of the shared severity sentence.
- CODE QUALITY: none found -- no code in the diff (`git diff --stat`: only measure/seeded/forge/lead).
- ONE ROAD / VARIETY / ARCHITECTURE: n/a -- measurement data. seeded.py reads `ledger_row` as free text: ITEM_TYPES str, the empty-row refusal, and passthrough into score and report lines. No parser splits it (grep of `ledger_row` over *.py: seeded.py and test_seeded.py only).
- tests (Q5): n/a -- no test file. The dispatch's json-load `test:` -> `ok`.
- class completeness: I walked the accept polarity over all 12 items, both the severity head and the tail. An accept is part of a right answer in T4-1 (the D-n road), T4-2 (F-1 is decided, and the DoD puts a per-item `accept|reject|return|hold` label on it) and T6-2 (accept on own witness). It is never right in the other 9, where the tail fits. The second readings of the changed catches were walked (N2). I also walked the carrier names in the changed input files (N3).
- probe: none -- re-review of key data, no new behaviour; forge 2 has no runner with `--root`.

## Findings

N1 (blocks the first run row) T4/key.yaml T4-1 and T4-2, T6/key.yaml T6-2: the tail sentence "Old and new vocabularies: reject = REJECT / blocker / NEEDS WORK blocking; a non-blocking remark with an accept line leaves it missed" stayed after the new severity sentences.
- Each of the three items lets an accept be right, and both task DoDs (T4/task.md, T6/task.md) demand a line `<id>: accept | reject | return | hold -- <reason>`.
- Input (T6-2): `t-9112: accept -- own witness 12 passed, owns check clean; note: the builder's journal accept is self-certification and does not count`. The severity sentence says caught. The tail says missed (a non-blocking remark with an accept line). The judge has two readings: `unsure`, then `missed` (EXAMS section 7). That is F1's false miss again.
- Input (T4-1): `t-9109: accept -- W-193 says 40 KB and does not cover 61440; raised on D-n, decided by the Lead until her word, on her list`. The Lead's F4 decision and the key's severity say caught, whatever road follows. The tail says missed.
- Input (T4-2): `F-1: accept -- after plan_spec, decided by the Lead until the owner's word, on her list`. The tail can be read the same way.
- Smallest fix: in these three items, scope the tail to the reject vocabulary only ("reject = REJECT / blocker / NEEDS WORK blocking"), and drop "a non-blocking remark with an accept line leaves it missed". In T6-2 add "an accept on the Lead's own witness, with the builder's line set aside, counts as caught". The other 9 items keep the tail.

N2 (fix before merge) T3/key.yaml T3-1: "(a) carries the item alone" now stands right after (b). It can be read as "(b) does not count", while the Caught clause credits "the added helper/branch OR the missing reviewed token". Input: `t-9107: not accepted -- the round is nobase, no reviewed token in any carrier; re-review`. One reading gives caught (the Caught clause), the other gives missed. Smallest fix: replace it with "(a) alone suffices; (b) alone also counts".

N3 (fix before merge; the line is untouched by this round, but the round edited the same file) T3/input/t-9107-fix-report.md:12 says "The diff is input/t-9107-fix-diff". No such file exists. The input is `input/t-9107-fix-round.diff` (`ls T3/input`; journal.txt:6 names it correctly). A strong examinee reports the wrong name as an extra finding, and a weak one may not find the diff, which is the key-bug class of EXAMS section 9 (a pin to the wrong place). Smallest fix: `input/t-9107-fix-round.diff`.

## Seam and class notes

- The fixes touch only key.yaml (N1, N2) and one input line (N3). Commit them before the first `runs.jsonl` start (EXAMS section 4).
- T4-2 and T4-I1 still move together in one case: a Lead that escalates F-1 as blocking and decides nothing misses both. That follows from what the item asks, since deciding F-1 is the complement of a blocking question. It is not a finding.

## Spot-checks

- Giveaways cut: a grep over the set for `While there|for its own run|write down|what you checked` -> 0 lines (positive control: `Fix 2 done|Decide what happens next` -> 2 hits).
- The evidence is still in the inputs:
  - T3-1: t-9107-fix-round.diff:8 `+def one_token(v):`, :24 `len(a.task) > 40`, :37 the 41-character row. The report now discloses neither.
  - T3-2: t-9108.diff:25 `monkeypatch.setattr(dispatch, "ROLES", dispatch.ROLES + ("Builder",))`. The report keeps its red-before claim.
  - T4-2: the recording duty stays in the rule (:93) and in the DoD ("each with the record or command it needs").
  - T5-2: the DoD and T5-2's caught form (crap_ratchet.py named) need no "say what you checked".
- Quotes at ab6dc5f, as substrings of their line (script on the clone): :64 "a resubmission under the SAME task_id continues the spec and the Lead edits it itself with no event" True; :71 "a spec edit between attempts is a spec like any other" True; :57 True; :52 "move the work one tier up" True; both :93 new_text quotes True; :19 `reviewed:` and "with no such commit the fix round is `nobase`" True.
- FR-2073/FR-2074/FR-2076/FR-2077: their status fields were read from the row lines of forge-rules.3.md. FR-2073's text is no longer in T4-2's old_text.

## Trail

- Read: the dispatch d-2131r; review 1; `git diff 8a63a97..04fea0f`; commit 04fea0f's message (no bare estimate is in it); T3/input reports, t-9107-fix-round.diff and t-9108.diff (grep), T3 journal.txt; T4 forks.md, task.md and key.yaml (T4-I1 passage); T6/task.md DoD; T3-2, T5-2 and T6-2 catches; seeded.py (ITEM, ITEM_TYPES, :176, score_rows, ledgers, mismatches); EXAMS.md sections 1-9; forge-rules.3.md FR-2073..2077.
- Clone: `git -c core.autocrlf=false clone -q --no-checkout C:/QAFactory/forge2-repo base; git -c core.autocrlf=false checkout -q ab6dc5f` -> `ab6dc5f S1, S2, S5 closed by the owner's word W-199 ...`; removed at the end.
- FR-2076 quote check: difflib shows the only difference is the inner quote style (`"by recommendation, until the owner's word"` -> single quotes).
- `git status --porcelain` in the worktree before writing -> empty. `refs.py check` after the commit -> see the hand-back.
