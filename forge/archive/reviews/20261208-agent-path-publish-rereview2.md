# PN-2 draft r2 -- tier re-review of the Lead's fix (critic t-9802JGZ, 08.12.2026)

reviewed: `git diff c6fa08fdf042 87719fcb84bc -- forge/specs/20261208-agent-path-publish-draft.md` (byte-equal to scratchpad/pn2-r2.diff); prior review t-9798JGZ (forge/specs/reviews/20261208-agent-path-publish-rereview.md)

## Verdict lines (findings of t-9798JGZ)
- N1 (the request's route stages): partly fixed -- PN2q now prints the stages of the route named by `start --route none --follows <route id>`, and none when no route fits. PN2r K6 has `story`, `onboarding` and no-`--follows` rows. OB-1 OB-P17 reads header `follows: onboarding`. But the header field has no writer and no schema: R1.
- N2 (CRLF insert): fixed -- PN2u lets an inserted line keep "the line ending the line before it uses". S7, PN2w K6 and PN2x carry the CRLF row. A non-blocking neighbour is left: R4.
- N3 (append list, PN2ff, PN2kk): fixed -- both are under "every other Old". Measured after the apply: `PN2ff new 1 old 0`, `PN2kk new 1 old 0`.
- N4 (snapshot vs the launch line): fixed for the path it named -- PN2mm cites the kept snapshot in the C4-1 launch line, and PN2s says a `tests` row the delivery launch writes never retakes it. The new rule "retaken only when missing" goes too far and reopens t-9791JGZ F3's stale-snapshot part: R2.
- N5 (receipt-token residual): fixed -- 1.5 now reads "any whole token of a confirmed receipt". Grep `the id a confirmed` gives 0; the same command hits `line before` once.
- F11 (append list class): partly fixed -- N3's two passages are right now, but the new PN2mm is mislabelled the same way: R3.

## Verdict lines (this round)
- overall: blocker -- 2 blocking findings (R1, R2); failure_class: capability (both)
- edge W-405JGZ (no road per possible answer): fit -- `--follows` reads a `routes.yaml` row. `story` and `onboarding` appear only as examples and K6 rows; no road per answer
- edge every refusal names a usable door: blocker -- R2 (the door undoes accepted work); R5 non-blocking (unknown `--follows` is silent)
- size: fit -- 39,985 bytes (`wc -c`); 15 bytes of headroom, so the fixes need a trim or a `decomposable:` line
- every Old once: fit -- 38 of 39 Olds occur once at 87719fc. PN2l occurs 0 times now and once after SF15, both at 87719fc and at cdf8bb9 (SF-1 round 4). PN2mm's Old occurs once, as the Lead counted
- no overlap with the other 20261208 drafts: fit -- 163 sibling spans at 87719fc and 176 over the live tree (OB-1 is dirty), 0 overlaps; the PN-2 part3b spans don't overlap each other (24 located). Positive control: the r0 draft at 93d5e30 gives `OVERLAP ... PN2l part3b 'comparison -> never raised.'`
- one road (Q12): fit -- one stage list read from `routes.yaml`/`stages.yaml` by one argument; no route id branched on in code text
- factory node: fit -- 1.4's `project differs:` and `free agent:` are unchanged and still answer
- architecture (frame 2a Header, RULES One action one way bullet 3, one writer): blocker -- R1
- VARIETY: fit_with_fixes -- R4 (encoding: an insert at the first line), R5 (an unknown `--follows` value)
- tests: fit_with_fixes -- the CRLF and `onboarding` rows are added; rows are owed for R1 (`init` with `--follows` -> `check` exit 0) and R2 (a second G6.P approval -> new snapshot)
- DUPLICATION AND CONSISTENCY: fit -- no second implementation found (grep `snapshot|touched|follows` over the PN2 News and parts 3, 3b and frame). The header name `follows` also names question follow-ups (`follows: <qid>`, part3b C4-3, part8); scoped to the header, so this is a note, not a finding
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked N1's carrier over its writer (C3-1 `init`), schema (`record-schema.yaml` header, frame 2a Header), checker (`record.py check`) and readers (OB-P17, `onboarding-<n>`), plus the C4-1 siblings that name `start --route none` (the `no_move` seam, edges, project differs; they hold through their cite to Delivers). Walked N2's rule over insert position (first, middle, last line), mixed endings and paired lines. Walked N4's rule over a cut relaunch, a `delivery_blocked` retry (same launch, stage `held`) and a second delivery after a reopen (R2). Walked F11's class over all 39 passages, measured
- probe: none -- plan gate, no code to mutate

## Findings

R1 (blocking; PN2q, PN2r; frame 2a Header; C3-1 `record.py init`, `record-schema.yaml`, `check`). PN2q keeps the route "in the record header `follows: <route id>`", and PN2r K6 says "header `follows` written". But no part defines that field or a road to write it:
- frame 2a Header lists `story`, `route`, `schema`, `seq`, `mode`, `stages`, `approved_plan_seq`;
- C3-1 `init --story <id> --route <id> --mode live|comparison|night` takes no route to follow;
- C3-1 `check` verifies "header complete; every section/field known".

Input: MyPHLY, `start --story onboarding-1 --route none --follows onboarding`. The launcher either writes the header outside `record.py`, which breaks the one-writer rule, or the builder adds a field the spec never declared. Either way `record.py check` exits 1 on an unknown header field. Then OB-P17 (`ask.py`) and the `onboarding-<n>` numbering read a header the record's own check rejects, so the "rows land" clause of K6 is at risk.

No sibling draft touches the Header line or `init` (fixed-string grep: 0 drafts; control: frame Header line count 1). PN-2 owns the field, and OB-1's readers line says "header `follows` (PN-2)".

Fix: add passages for:
- frame 2a Header: `follows`, a `routes.yaml` id, set at init on route `none` only, else absent;
- C3-1 `init [--follows <route id>]`, checked against `routes.yaml`;
- a C3-1 K row: `init --route none --follows onboarding` -> header written, `check` exit 0;
- the section 5 readers.

R2 (blocking; PN2s, PN2mm, PN2w, PN2x; RULES Refusals and doors bullets 1 and 11; regression of t-9791JGZ F3's non-blocking part). C3-4 stores one snapshot file per story, stage and group (`<story>/runs/world-<stage>-<group>.yaml`). PN2s keeps it "for all its relaunches, retaken only when missing".

Scenario:
1. S-9 delivers, which writes `world-report-delivery.yaml`.
2. The ticket changes, and the resume reopens stages.
3. A `tests` launch edits `tests/test_login.py`, and G4 accepts the edit.
4. G6.P is re-asked and approved. Frame 2a: "a stop re-asked after a reopen"; C4-8 plans re-delivery: "a changed local file re-delivered is a `revise`".
5. The second delivery launch finds the file present and keeps it.
6. The accepted edit is now a `changed`, non-id line, so the check exits 1.
7. The only door is "restore (its snapshot bytes back), then the id edits alone". That undoes critic-accepted tests, while the unrevised `tests` rows still count the newer version's results. A stale snapshot is the factory's state, but it is raised as the performer's non-id change (bullet 11).

Fix: tie the snapshot to its delivery launch by the G6.P answer id on its block line (`deliver: approved by <qid>`):
- a relaunch under the same qid keeps it, whatever rows it wrote, which keeps N4 closed;
- a new qid takes a new one;
- add a K6 row: a second approval -> new snapshot, the reopened edit not judged.

R3 (non-blocking; section 8; F11's class). The append list says PN2mm keeps its Old once inside its New. Its New inserts text inside the Old span, so the Old does not survive. Measured in the clone after SF15 and all 39 passages: `PN2mm new 1 old 0 oldinnew False`. Fix: move PN2mm to "every other Old".

R4 (non-blocking; PN2u, S7; VARIETY encoding). "the line ending the line before it uses" has no referent when the id line is inserted as the file's first line. Input: a CRLF file, form `// case {id}`, `// case 4711` + CRLF inserted at line 1 -> the line is `// case 4711\r` -> no line before -> not "nothing else" -> exit 1. The door "restore, then the id edits alone" fails again at the same place. Fix: "the line ending of its neighbour (the line before it, or the line after it when first)".

R5 (non-blocking; PN2q; VARIETY unknown value). PN2q does not say what happens when `--follows` names no `routes.yaml` row, or is given beside a `--route` other than `none`. C4-1 says this path is "never a refusal" for a request no route fits, but a mistyped id is not that case. A builder will pick a refusal with no door or a silent no-list. Fix: one clause, for example "`--follows` not a `routes.yaml` id -> refused, its door listing the ids; beside a route other than `none` -> refused, door the same `start` without it". Which answer is the designer's choice, but it has to be stated.

## Seam and class notes
- C4-1's `no_move` seam ("Missing route, profile or capability -> the agent-led path (`start --route none`, Delivers)") and its project-differs line still name `start --route none` alone. Both cite Delivers, where PN2q puts `--follows`, so they hold. Whoever fixes R1 may want to add `--follows <route>` there too, within the size cap.
- OB-1 is dirty in this tree (another session). Its working-tree text still reads header `follows: onboarding` (OB-P17, readers line). Nothing in PN-2 r2 contradicts it.
- PN2l still applies after SF-1 round 4 (cdf8bb9): clone `SF15 applied`, then `PN2l new 1 old 1`, `refs: green`.

## Spot-checks (the dispatch's traces)
- MyPHLY red probe, `start --route none --follows onboarding`: the brief prints `onboard` (PN2q, PN2r K6), so the text holds. The header `follows: onboarding` has no writer or schema: fails as specified (R1).
- A request no route fits: no `--follows`, no stage list, the request alone (PN2q; K6 row). Holds.
- A CRLF test file with an inserted id line after line 1: lines split at `\n` give `    // case 4711\r` after `a\r`; the line before ends in `\r`, so it passes, exit 0. Holds. At line 1 it fails (R4).
- A cut delivery launch relaunched after writing a `tests` row: the snapshot is kept (PN2s "never retakes it", PN2mm, PN2w K6). Holds. Its neighbour, a second approval, fails (R2).

## Trail
- Read: the fix diff whole; review t-9798JGZ whole; t-9791JGZ F3; draft sections 0-1.5, 5, 7-9; part3 C3-1 (record-schema header, `init`, `check`) and C3-4 snapshot; part3b C4-1 (launch line, `--route none`, `at_stop` delivery, `no_move`, edges, K6, project differs, free agent); frame axes 1-13, Header, `at_stop` row; OB-1 OB-P17, Start, readers line (HEAD and working tree); owner-words W-403JGZ, W-405JGZ; RULES Refusals and doors.
- `cmp` of the fix diff against scratchpad/pn2-r2.diff: SAME.
- scratchpad/t-9802JGZ-1 (tools copied from t-9798JGZ-1): `olds.py` on clone at 87719fc: 39 passages, each `old 1 new 0`, except `PN2l old 0 new 0`.
- `apply.py` (SF15 then 39): each `new 1`; `old 1` for PN2d, h, l, o, u, w, aa, ee, hh; `PN2mm new 1 old 0 oldinnew False`; diff stat 30 insertions, 29 deletions; `refs: green`. At cdf8bb9: the same `old 1` set, `refs: green`.
- `overlap.py`: 87719fc `sibling spans located 163 overlaps 0`; live tree `176 overlaps 0`; control r0 `overlaps 1`.
- Grep `header.{0,40}follows` over forge/specs/*.md: hits only in the PN-2 and OB-1 drafts (positive control of the same shape: the draft hits); fixed-string grep of the frame Header line (`Header: ` + story, route) over 20261208 drafts 0, frame 1; fixed-string `init --story <id> --route <id>` over drafts 0.
- `wc -c` draft: 39985.
