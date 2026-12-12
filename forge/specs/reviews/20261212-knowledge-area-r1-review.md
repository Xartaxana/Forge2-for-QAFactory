# Plan re-review: knowledge-area spec r1 (t-10208PKP), critic t-10213PKP

Reviewed: the fix diff 60454a77..5a8b2321 of forge/specs/20261212-knowledge-area-spec.md (byte-equal to scratchpad l415-1/kn-r1.diff) against the r0 verdict (forge/specs/reviews/20261212-knowledge-area-review.md), the rulings "Knowledge-area spec, after the r0 review" and "Knowledge-area spec r1 ... Lead's notes", frame 2a/2g, part3 C3-1, C3-5, C3-6, part3b, part4 A1, A9. HEAD moved to cea31241 during the review; the frame, part3, part3b and the spec are unchanged since 5a8b2321 (`git diff --stat` empty).

## Verdict lines

- F1 (cases writer at `reds` fix round): fit -- fixed in n1, n3, n4 as given; class sibling n6 added; E keys hold the new texts
- F2 (area row by a performer's word): fit_with_fixes -- fixed in k1, k9, k10 K14, k12, g5, section 1; R1 (the approved row after a reopen) and R4 (the held-back keys unseen) are new findings in the same passage
- F3 (`one area` leaves key rows live): fit -- o2, o4
- F4 (`areas:` line at one area): fit -- k1, c1, K14 row, section 5
- F5 (agent-led story source): fit -- k1 `load(story=None)`, k3, K14 `stand.py probe --story` row; section 5's line left stale (R5)
- F6 (Q2 pairs): fit_with_fixes -- g1-g5 and u1-u3 written; g5 drops the row binding (R1)
- F7 (`stale` of an empty level): fit -- k11, K15, k12
- F8 (indentation): fit -- the build puts k6 and k13 at two spaces under their anchors' indentation; the E keys carry the two spaces, so a column-0 build fails them
- F9 (P13 cite, base line): fit -- `P13` 0 hits in the NEWs (1 hit, the r1 note itself); base line carries the measurement
- F10 (deps cycle): fit -- k14
- F11 (one verb): fit -- the designer read F11 as `stale` across both stores, `retire` renamed. `retire` has 0 hits on the build in the three target files (positive control `\bstale` 20 hits in part3; inside C3-6: 0 at HEAD, 6 on the build). Q3, Q4 and Q7 keep r0's word under a ruled line. The Lead's FACTORY.md lines (Q7) should say `stale`.
- n6: fit -- matches A1 (`cases` launched at `tests`, at `report` and at `fix_round`, env `FACTORY_KIND=cases`); "N6 below" holds (N6 sits after it in the C3-1 line)
- u1-u3: fit_with_fixes -- u1 lists no C3-5 reader once u4 lands (R3)
- k14: fit
- g1-g5: fit_with_fixes -- R1 on g5; g1-g4 read coherently on the build
- C3-5 understanding-document clause (K1 widened by the Lead): pair given -- u4 (R3); the OLD hits once in part3 and 0 in the sibling specs
- `--by` of a writer with no launch: pair given -- R2. C3-6 names only `--by <agent:role>`; the arms r2 a2 defers to "the knowledge spec names an operator writer".
- arms R1 seam: fit -- a row from `add --applies all --scope project` with no `--area` is common, so it reaches every story and the free print. With no area row there is no `areas:` line, so the bytes are as before. Where any area row exists, c1 puts the `areas:` line inside the cut (fence first, common line right after the entries).
- one road (P31): fit -- one `load(story)` road for the flow and the agent-led path (F5); one verb `stale`; R2 gives every launchless writer one `--by` rule
- factory node: fit -- `project differs:` and `free agent:` answered (section 1, k8, k13, o7)
- VARIETY: fit_with_fixes -- an unknown area delivers more, never blocks. But a story area whose key rows are held back reads common with no line saying so (R4).
- tests (Q5): fit_with_fixes -- the new rows sit in existing keys (K14, K15, C3-1 K8 and test), with no new file and no wording pin. The reopen case has no row, so the wrong reading of R1 passes every row (R1 adds it).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- section 5 restates `load()`'s story source in r0's form and contradicts k1 (R5). Grep `area` over the NEWs: selection only in `applicable()`/`load()`; `get --area` is a read the caller names.
- CODE QUALITY: none found: no code in this node (spec text; Glob `factory/**/*.py` 0 per the spec, not re-run)
- ratchets: none touched
- class completeness: walked the F1 writer gate over every A1 kind at `tests`, `reds`, `report` (`explore` and `delivery` refused, as before); the G1.P condition over first close, waiver, reopen and comparison/night answers (R1, R4, seam note); the story source over flow, agent-led and free path (F5); launchless writers over brief, `--free`, `ask.py`, `arm.py prepare` (R2); readers of `understanding.area` (R3)
- probe: none -- plan gate of a spec fix round, no code
- overall: fit_with_fixes -- F1-F11 closed. R1-R5 are text fixes for the Lead's landing fix, none blocking the merge. All five are applied and witnessed together on a scratch build (Trail), with R6 a seam item.

## Findings

R1 (non-blocking; apply at landing). k1 (spec line 116) says "G1.P closed `answered` with that `understanding` row live". Frame 2a writes `stop_closed` "only on the move out of `at_stop` to `exited`; any other move ... leaves them as they are". So a reopened `sources` keeps `answered` until the next close. Input: her G6.P `intent changed` reopens `sources`; the performer stales UND-1 (`public`) and writes UND-2 `area: traders`. Under the "live now" reading, `raise_permission --area traders` `true` applies before she sees UND-2. g5 (line 172) drops the binding altogether, and no K14 row tells the two readings apart.
- k1 OLD `before that or waived the common row; SUPERSEDE RIGHTS hold per row.` NEW `before that or waived the common row; "that row live" means live at the close: an `understanding` row with `seq` above the `stop_answer`'s answer (a reopened `sources` keeps its old `stop_closed` until the next close, frame 2a) waits for the next G1.P the same way; SUPERSEDE RIGHTS hold per row.`
- g5 NEW and its E frame key alike (2 hits): `once the story's G1.P closed `answered` (C3-6 AREAS; L-420PKP)` -> `once the story's G1.P closed `answered` with that `understanding` row live (C3-6 AREAS; L-420PKP)`
- k10 K14 (line 134) OLD `the same story before G1.P closed, or with G1.P waived -> `a`;` NEW `the same story before G1.P closed, or with G1.P waived -> `a`, its `areas:` line `story area: traders (key rows: common until G1.P is answered)`; after a reopen of `sources` whose new `understanding` row names `traders`, no G1.P closed since -> `a` likewise;`

R2 (non-blocking; the Lead's notes and arms r2 a2 ask it). There is no `--by` value for a writer with no launch. Frame 2a takes `by` from the launch's `<agent>:<role>`, and `ask.py` already writes `--by ask.py` (C4-3). k5 (line 124) NEW, appended: `` `--by` of every verb: under a launch `<agent>:<role>` as its `launches` row holds (frame 2a); with no launch env an agent writes `session` (the agent-led path's one agent and a `--free` request alike, C3-1 N6's no-env writer) and a tool its own name (`ask.py`, C4-3; `arm.py` for the measuring operator's `prepare`, C0-4); stored as given.`` E present key: its first clause up to `writes `session``. Needs line (line 36): `for the launch-text spec`: the agent-led brief and the `--free` print say `you write as: session` beside its launch form. Alternative for the Lead: C4-4's literal `none: outside a launch` for agents.

R3 (non-blocking; the K1 widening the Lead gave). Pair, part3 C3-5 (prefix u, so apply.py takes it; the legend line 86 reads "u: C3-1, C3-5 (u4)"): u4 OLD ``Why this change; How understood;`` NEW ``Why this change; How understood (with the story's area in the project's word where its live `understanding` row names one, C3-6 AREAS: her G1.P approval covers it);`` with its E present key. u1 (line 100) OLD ``reader `knowledge.py` `applicable()` and `load()` through `record.load`, C3-6 AREAS)`` NEW ``readers `knowledge.py` `applicable()` and `load()` through `record.load`, C3-6 AREAS, and the `understanding` document, C3-5)``. The prose these make stale:
- N1 owns (line 33): `u1-u3` -> `u1-u4 (u4: C3-5 `understanding` form)`
- N3 (line 35): drop `the `for C3-5` clause below (relayed, or K1 widened by a pair: review F2)`
- line 36: drop the `for C3-5` sentence
- line 82: `-> N3 (the Lead relays or widens), never a pair here.` -> `-> widened by the Lead (r1 notes): pair u4.`
- section 3 (line 310): `names no area until the `for C3-5` clause lands (N3)` -> `names the story's area (u4)`

R4 (non-blocking, VARIETY). A story whose `understanding` names `traders` with G1.P waived (a `stops_waived` row, C3-6) reads every key from the common row for good. Its `areas:` line still says `story area: traders`, so a `plan` performer probes `stand.address` `a` for a traders story with nothing telling it why. k1 (line 116) OLD ``` `not named` adding `(a story of one area names it as field area of its understanding row)`;``` NEW ``` `not named` adding `(a story of one area names it as field area of its understanding row)`, a named area whose key rows the G1.P condition below holds back adding `(key rows: common until G1.P is answered)`;``` with its E key; K14 as in R1.

R5 (non-blocking, consistency). Section 5 (line 334) OLD `- `load()` takes the story from `FACTORY_STORY` (the precedent of `set`'s answer source), so no key-reader card changes.` NEW `- `load(story=None)` takes the caller's story, else `FACTORY_STORY` (the precedent of `set`'s answer source), else none (review F5); a reader with its own `--story` (A9 `stand.py probe`) passes it, so no key-reader card changes.`

## Seam and class notes

- R6 (seam, non-blocking, not on my build). The launch-text spec's `for knowledge spec:` (1) (its F12) asks this spec to carry `context.py` on the `mock_base` row. r1 has 0 `mock_base`, and C3-6 is this spec's alone (K1). Pair k15: OLD ``` `mock_base` (A7, person, `sets_keys` road; default none, absent_means "no base")``` (1 hit in part3) NEW ``` `mock_base` (A7, person, `sets_keys` road; default none, absent_means "no base"; readers include `context.py`, so the automator sees it at entry, C3-2)```. Without it, that spec's gap 20 half stays open; the routing is the Lead's.
- In comparison and night the launching model answers G1.P (C3-3 stops table), so "her approval covers the area" is the model's there, the same as every other stop. This is frame policy, not this spec's.
- Stacking: u4's OLD is absent from the launch-text and arms specs (grep 0), so K2 holds.

## Spot-checks

- A1 (part4): `cases` "launches it: C4-1 `waiting`, `open`, `fix_round`, `at_stop`; ... env `FACTORY_KIND=cases`": n1/n6 match.
- Frame 2a: `stop_closed` written "only on the move out of `at_stop` to `exited`; any other move to `exited` leaves them as they are" (R1 premise).
- A9 (part4-2): `stand.py probe --story [--variant <name>]`: F5's caller story exists.
- arms r2 a2: "C3-6's `--by` as the knowledge spec names an operator writer" (R2 premise).

## Trail

- r1 build: `git archive HEAD | tar -x -C .../t-10213PKP-1/tree`. `python3 -I .../l415-1/kn/apply.py <tree> forge/specs/20261212-knowledge-area-spec.md` printed 43 lines `OLD 1 NEW before 0` or `ANCHOR lines 1 NEW before 0`, then `applied 43`, rc 0. `python3 -I .../td-1/witness.py <tree> <spec>` printed `PASS`, rc 0. The same witness on /home/user/Forge2-for-QAFactory printed 92 lines, rc 1 (HEAD FAIL). `refs.py --root <tree> check` printed `refs: green`.
- Fix build: .../t-10213PKP-1/fixes.py applied R1-R5 and u4 to a copy of the spec (each OLD at its expected count). On tree2, apply.py printed `applied 44`, the witness printed `PASS`, the HEAD control printed 95 lines, and refs printed `refs: green`.
- Read: the fix diff, spec r1 whole, the rulings 184-294, the r0 review, frame 2g on the build (diff vs HEAD), C3-1 schema and `cases` line positions, C3-5 form table, C3-6 key rows, A1, A9, the launch-text `you write as` and `for knowledge spec` lines, arms r2 R1 lines.
