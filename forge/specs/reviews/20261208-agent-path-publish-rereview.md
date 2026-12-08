# PN-2 draft r1 -- plan re-review (critic t-9798JGZ, 08.12.2026)

reviewed: forge/specs/20261208-agent-path-publish-draft.md, `git diff 93d5e30 189bfc48ac0e`; prior review t-9791JGZ (forge/specs/reviews/20261208-agent-path-publish-review.md)

## Verdict lines (findings of t-9791JGZ)
- F1 (id rule): fixed -- PN2u now removes only the matches the old line does not hold, plus at most one space or tab next to each, then compares bytes; an inserted line is "leading whitespace and one match"; ids must be whole tokens; replace blocks pair only when both sides are the same length (S7: difflib). Traced: (a) `test('[4711] login works'` passes; (b) `    // case 4711` under form `// case {id}` passes (LF file); (c) `a[0]`->`a[1]` leaves `assert a == 1`, fails; (d) an indent change fails on bytes. New defect in the same rule: N2.
- F2 (unsnapped files, second snapshot): fixed -- `world.py touched` (PN2ee) shares `diff`'s snapshot-vs-now set, and the snapshot is C3-4's own with `--copies` (PN2dd, PN2s). So `conftest.py` changed or `tests/helpers/skip.py` created now fails (PN2u, PN2w). The Lead's choice: `write` stays and is judged (PN2bb).
- F3 (no-snap door, zero files, stale snap): fixed -- no snapshot gives exit 2, A28 `tool_error`, and its `relaunch` snapshots first. A28 lists `relaunch` for a tool's exit 2 (part8, A28). A story with no `tests` rows still gets its snapshot (PN2w K6). The snapshot is retaken when a `tests` row is newer (PN2s). Neighbour: N4.
- F4 (K23 clash with SF15): fixed -- PN2l is K24, and its Old is SF15's New tail. Measured: 0 times in part3b now, and once after SF15 is applied in the clone.
- F5 (A12 clause): fixed -- PN2gg (no launch env: no scope row; K2's roots and rows), PN2hh K5, PN2ii test.
- F6 (K2 door K row and test): fixed -- PN2cc puts the no-env example in K2: refused, then opened by `FACTORY_STORY=S-9 cp ...`. PN2e has the test row.
- F7 (end-of-story sentence, five restatements): fixed -- PN2i says "asked before the end". PN2l K24 has the report-stop row with no "waits for the end". PN2q holds the clause. Elsewhere it is one cite with (C4-1).
- F8 (`delivery` value): fixed -- PN2i and PN2o say "absent by default". Grep for `opens: delivery` gives 0 hits; the control `opens: story` hits.
- F9 (Q2 effect on her sessions): fixed -- D5 (executor: HP-1's fix round) and section 6 Q2.
- F10 (stale D3): fixed -- D3 removed. Section 3 keeps D1, D2, D4 and D5.
- F11 (append list): partly fixed -- PN2e is corrected, but two new passages of the same class are mislabelled (N3).
- F12 (earlier `opens: story` row): fixed -- PN2c and PN2jj.
- F13 (duplicate hook row): fixed -- the `test_hooks.py` delivery row is now refused -> restored -> allowed only.

## Verdict lines (this round)
- overall: blocker -- 2 blocking findings (N1, N2); failure_class: spec (N1: the designer's r1 dispatch, journal 20:25:12Z, came before OB-1 F16, 20:27:25Z), capability (N2)
- Lead's edge W-403JGZ (the request's route stages): blocker -- N1
- Lead's edge critic ruling: fit -- PN2q and PN2r name both roads, a separate agent with a fresh context and the critic page, else a separate pass the report calls not independent; PN2kk
- Lead's edge W-405JGZ: fit -- her words appear as examples inside one question rule; no road per phrasing
- Lead's edge W-408JGZ: fit -- D5
- Lead's edge PN2l after SF15: fit (F4)
- size: fit -- 39,613 bytes (wc -c)
- every Old once: fit -- 37 of 38 Olds occur once now; PN2l occurs 0 times now and once after SF15. In the clone: SF15, then 38 applied, each New once, `refs: green`
- no overlap with the other 20261208 drafts: fit -- 163 sibling Old spans located, 0 overlaps (positive control: r0 at 93d5e30 reports the SF15 overlap)
- one road: fit -- one hook rule; one snapshot writer (`world.py`); one touched set
- factory node: fit -- 1.4 has `project differs:` and `free agent:` answers
- VARIETY: blocker -- axis 3 / encoding: CRLF files (N2); the route axis on the agent-led path (N1)
- tests: fit_with_fixes -- PN2x table in strongest-first order; N2 needs a CRLF row
- DUPLICATION AND CONSISTENCY: fit -- `touched` reuses `diff`'s set; none found beyond: grep `snapshot|touched` over the PN2 News
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked F11's class (the append list over all 38 passages, measured), F1's rule over line endings, trailing bytes and the receipt's tokens, F3's snapshot keep/retake rule against the C4-1 launch line, and the `route story` hard-code over PN2q, PN2r, PN2t, PN2kk and 1.3 axis 8 (only PN2q and PN2r hard-code it)
- probe: none -- plan gate, no code to mutate

## Findings

N1 (blocking; PN2q, PN2r; the Lead's W-403JGZ edge; OB-1 F16). PN2q prints "the route `story`'s stages" and PN2r's K6 checks the same. Today's C4-1 takes `start --route none` "when no route row fits the request or the host profile or a capability the request needs is missing". So a request that fits route `onboarding` (OB-1) still prints `story`'s stages when the profile is missing. Input: MyPHLY, red probe, `start --story onboarding-1 --route none` -> the brief lists the `story` stages and no `onboard` stage. That is the dispatch's trace 2, and it fails. A request no route fits also gets `story`'s stages, which it is not. W-403JGZ's record reads "the route's stages". Fix this round:
- the brief prints the stages of the route the request fits, taken from `stages.yaml`: `onboarding` included, and none when no route fits;
- the route followed is kept where OB-P17 and the `onboarding-<n>` numbering can read it (for example the `agent_path` decisions row, or the record header), so OB-1 F16's second output closes too;
- PN2r's K6 gets an `onboarding` row.
How the route is named (a `start` argument, or the `decisions` row) is the designer's choice. Trace 1 (route `story`) passes as written.

N2 (blocking; PN2u, S7, PN2w; VARIETY, encoding). S7 splits lines at `\n` and compares the rest as bytes. PN2u passes an inserted line only when it is "leading whitespace and one match, nothing else". In a CRLF test file every inserted line ends in `\r`. Input: form `// case {id}`, a CRLF file, the card's own K6 insert `    // case 4711` + CRLF -> the line is `    // case 4711\r` -> not "nothing else" -> exit 1. The door "restore, then the id edits alone" cannot open it, so the delivery stops. The factory's paths are Windows (PN2v `C:/QAFactory/...`), where CRLF working trees are common. Paired lines are not affected: the old line's `\r` stays byte-equal. Fix: an inserted line may end with the same line ending as the line before it, or one trailing `\r` is ignored when the file's lines end in `\r`. Add a CRLF row to PN2w K6 and the PN2x table.

N3 (non-blocking; section 8, F11's class). The append list names PN2ff and PN2kk as keeping their Old. Both Olds end in `.`, and both News continue with `;`. After the apply each Old occurs 0 times (clone: `PN2ff new 1 old 0`, `PN2kk new 1 old 0`). Fix: move them to "every other Old".

N4 (non-blocking; PN2s vs the C4-1 launch line). C4-1 Delivers says every launch runs `context.py -> world.py snapshot -> host_adapter`. PN2s says the delivery snapshot is kept for relaunches. Without a cite in the launch line, a builder who follows it retakes the snapshot on a relaunch. A non-id edit from the cut attempt then becomes the baseline and passes. Also, the retake rule ("older than a live `tests` row") reads rows by time. The spec does not say whether a delivery launch can write a `tests` row (not established here). If it can, the same path opens: write a row, get cut, relaunch, retake. Fix: in the launch line, cite PN2s's exception; retake only for `tests` rows written before the delivery launch's first start.

N5 (non-blocking; PN2u, 1.5). An id counts if it is any whole token of a confirmed receipt. Input: receipt `https://gitlab.example.com/api/v4/projects/12/work_items/4711`, `x = a` -> `x = a[12]` passes, and so do `[v4]` and `[https]`. 1.5 names the residual as "the id a confirmed case's", which understates it. Fix: reword the residual to "any whole token of a confirmed receipt", or read only the receipt's last token (S8 still holds).

## Seam and class notes
- HP-1 is dirty in this tree. Its C4-5 registration sentence is not in any PN-2 Old span (overlap run over the working-tree HP-1).
- OB-1's D1, D2 and D4 and HP-1's D5 are dependency notes with executors. N1's carrier is PN-2's, so it is not a D-note.

## Spot-checks (the dispatch's traces)
- Agent-led story on route `story`: PN2q prints `story`'s stages, the plain line and the critic sentence, plus one `notice`; PN2r K6. Holds.
- Request on route `onboarding`: the brief prints `story`'s stages. Fails (N1).
- Publication asked at G6.P reaching C4-8: G6.P -> C4-1 `at_stop` (PN2s takes the `--copies` snapshot) -> the report performer -> the cases go out (the check passes, `ids only: 0`) -> the ids are written and committed -> the MR command -> the C4-5 hook needs `case_ids.check` (PN2a) -> C4-8 PN2u reads `world.py touched`. If it fails, PN2c's door "the door it names". Holds (LF files).

## Trail
- Read: review t-9791JGZ whole; the r1 draft whole; owner-words W-400JGZ, W-403JGZ, W-405JGZ, W-408JGZ, W-410JGZ; OB-1 re-review F16; part3 C3-4 Delivers; part3b C4-1 Delivers (launch line, `--route none`); part8 A28 `tool_error`; RULES Refusals and doors; SF-1 SF15; journal lines for t-9783JGZ (dispatch 20:25:12Z) and t-9794JGZ (return 20:27:25Z).
- `scratchpad/t-9798JGZ-1/olds.py` (repo): 38 passages, `old 1 new 0` each, except `PN2l old 0 new 0`.
- `apply.py` on a clone at 189bfc4: control `refs: green`; SF15 then 38 applied; each `new 1`; `old 1` for PN2d, h, l, o, u, w, aa, ee, hh, and 0 for the rest; diff stat 30 insertions, 29 deletions (+1 line, PN2aa); after the apply `refs: green`, exit 0.
- `overlap.py`: `sibling spans located 163 overlaps 0`; control (r0 draft): `OVERLAP stops-free-words PN2l part3b 'comparison -> never raised.'`.
- Cyrillic in the draft: 0; control owner-words.yaml: 61041.
- `wc -c` draft: 39613. Base: 93d5e30 is an ancestor of HEAD; origin/main d19be45 does not contain HEAD.
