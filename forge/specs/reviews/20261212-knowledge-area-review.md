# Plan review: knowledge-area spec r0 (t-10202PKP), critic t-10206PKP

Reviewed: forge/specs/20261212-knowledge-area-spec.md (r0, 46,544 B) against the Lead's rulings (Knowledge-area Q1-Q8 all (a); K1-K3), the frame, part3, part3b, part4 A1, A36, part10 A32, factory/RULES.md, forge/PRINCIPLES.md. Size over the draft cap: recorded in the rulings, not a finding.

## Verdict lines

- section 1 scope, invariants: fit_with_fixes -- "Kept unchanged: the frame 2g precedence" is false under Q6 (a) and k9 (F2); P13 cited for a rule it does not hold (F9)
- section 1 direction of error: blocker -- "an area row narrows a story's roots, never widens them past her word" fails on a person-only area row chosen by a performer-written field (F2); the key reader's story source is two texts (F5)
- section 2 n1-n5 (cases writer, L-419PKP): blocker -- the analyst's fix-round relaunch at `reds` is refused (F1)
- section 2 c1-c5 (C3-2 knowledge block): fit -- one selection, the common line constant untouched; c1 follows F4
- section 2 k1 AREAS: blocker -- F2, F5; F4 non-blocking
- section 2 k2-k5, k7, k8, k12: fit
- section 2 k6, k11 (retire, SUPERSEDE RIGHTS, L-418PKP): fit_with_fixes -- a key with no live row at that level unspecified (F7)
- section 2 k9: fit_with_fixes -- its adversarial list lacks the F2 inputs
- section 2 k10 (K13-K16): fit_with_fixes -- F5's agent-led row, F4's one-area row, F7's row
- section 2 k13: fit_with_fixes -- indentation unseen by E (F8)
- section 2 b1, b2 (C4-1 brief): fit -- the knowledge clause only; m3's caps-and-write-scope OLD still hits once on the build
- section 2 o1, o3, o5-o8 (C4-12): fit -- the one question form, class `team_agreement`, 7 columns as the table head
- section 2 o2, o4: fit_with_fixes -- `one area` leaves key area rows live (F3)
- E acceptance keys: fit_with_fixes -- F1's key, F8
- section 3 readers: fit_with_fixes -- the base line is measurable (F9); C3-6 deps miss C3-1 (F10)
- Q1 (a) understanding.area: fit -- one function for stage, free path and brief
- Q2 (a) pairs outside K1: fit_with_fixes -- the `for frame 2g` line misses property (2) DELIVERY and the retire row form (F6, texts below)
- Q3 (a) rights by rank: fit_with_fixes -- per row only; an area row walks around it (F2)
- Q4 (a) retire entries and key rows: fit
- Q5 (a) no `areas` key: fit
- Q6 (a) narrower first: fit_with_fixes -- ruled; it changes frame 2g precedence, so the frame pair states it and the self-labelled bypass closes (F2); the decision stays the Lead's
- Q7 (a) FACTORY.md lines by the Lead: fit
- Q8 (a) no launch env accepted: fit -- residual named
- one road (P31, Q12): blocker -- the agent-led path (no launch env) reads common key values for a story whose brief already shows its area's entries (F5); no second writer of cases: fit
- factory node (`project differs:`, `free agent:`): fit -- both answered in section 1, k8, k13, o7
- VARIETY: fit -- an unknown area name stored and printed, an unknown story area delivers more, never blocks or defaults silently
- tests (Q5): fit_with_fixes -- rows at doors (`test_knowledge.py`, `test_record.py`, `test_rows.py`), none a wording pin; add the F1, F4, F5, F7 rows to existing keys, no new file
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `retire` (C3-6) and `stale` (C3-1, frame 2a) name one action in two one-writer stores (F11, non-blocking); no second selection: grep `area` over the NEWs, selection only in `applicable()`/`load()`
- CODE QUALITY: none found: no code in this node (spec text only; Glob `factory/**/*.py` 0 at HEAD per the spec, not re-run)
- ratchets: none touched (no gate row, no budget row)
- class completeness: walked the writer gate across every launch kind of A1 at `tests`, `reds`, `report` (F1); the area axis across entries, keys, person-only fields, the free path, the brief, the agent-led path (F2, F5); the area count 0/1/2+ (F4); the way back from an area row for entries and keys (F3, F7)
- probe: none -- plan gate of a spec draft, no code
- overall: blocker -- F1, F2, F5 block landing (failure_class: capability); all three are one-sentence fixes for the r1 section the fix round writes anyway

## Findings

F1 (blocks). n1, n3, n4: "a `reds` performer launch" excludes the analyst's fix round. A1 lists `fix_round` as a launch kind and C4-1 sets `FACTORY_KIND` to the launch's kind; at `reds` there is no `before: performer` kind (A1: `cases` runs at `tests` and `report` only), so a critic finding `about` CASE-7 (`stage: reds`) relaunches the reds performer with `FACTORY_KIND=fix_round`, `FACTORY_STAGE=reds`; its `revise CASE-7` is refused, the finding cannot be met and travels. A1's `cases` row says the case author is launched at `fix_round` as kind `cases`; the NEW should say it too.
- n1 OLD `or a `reds` performer launch (A26 STAGE 5, W-416JGZ),` NEW `or a launch at stage `reds` of kind `performer` or `fix_round` (the analyst and its fix rounds: A26 STAGE 5, W-416JGZ; the case author's fix-round launch is kind `cases`, A1),`
- n3 OLD `a `reds` performer launch and with no launch env accepted` NEW `a `reds` launch of kind `performer` or `fix_round` and with no launch env accepted`
- n4 OLD `the `reds` performer and with no launch env accepted}` NEW `the `reds` performer, its fix round included, and with no launch env accepted}`; E present keys follow.

F2 (blocks). An area row selects rights by a performer's word. The story's area is the `understanding` row the `sources` performer writes (rank found), read before G1.P. (a) Input: her `raise_permission` common `false`, `raise_permission --area traders` `true` from `answer:S-1/Q-3`; a public-site story whose performer writes `area: traders` -> `load()` gives `true`, `run_stage.py` raises: a right from a found judgment, against frame 2g ADOPTION ("a found practice ... never widens rights"). (b) Input: her `commands.test` common; a performer runs `set commands.test --area x --source found:ci.yml` (AR-1: stored) and writes `understanding` `area: x` -> its own story reads its found value over her word with no question (P27, the dispatch's edge), while k9 refuses the same `set` without `--area`.
- k1 OLD `An `area` widens no right: a person-only key's area row takes her answer as any (A10); SUPERSEDE RIGHTS hold per row.` NEW `An `area` widens no right: a person-only key's area row takes her answer as any (A10); a key or field reads the story's area row only once the story's G1.P closed `answered` with that `understanding` row live (C3-1 `stop_closed`), before that or waived the common row; SUPERSEDE RIGHTS hold per row.`
- k9: add the two inputs above with their outcomes (common value before G1.P answered).
- `for C3-5` (outside K1, the Lead relays or widens): the `understanding` document names the story's area where the project has areas, so her G1.P approval covers it.
- Section 1: drop "Kept unchanged: ... the frame 2g precedence"; state "precedence per level: the story's area row over the common one, rank within a level (Q6)".
Alternative for the Lead: SUPERSEDE RIGHTS across levels (a found `--area` row refused where her common row is live) and person-only keys without area rows; costs per-area accounts.

F3 (fix in r1, non-blocking). o2, o4: `one area` -> "every `area` row superseded by a common one". Under Q6 (a) a common `set` leaves the area row live and narrower first keeps applying it; C3-6 defines no supersede across levels. Input: `stand.address --area traders` `t`, she answers `one area`, a common `set stand.address` -> a `traders` story still reads `t`, the `areas:` line stays.
- o2 OLD `and `one area` (every `area` row superseded by a common one)` NEW `and `one area` (every `area` entry superseded by a common one, every key `area` row retired with `retire <key> --area <name>`, C3-6, its value set common where it differs)`
- o4 OLD `` `one area` -> every `area` row superseded by a common one;`` NEW `` `one area` -> no live `area` row left (entries superseded, key rows retired), no `areas:` line;``

F4 (non-blocking). k1 prints the `areas:` line only at "two or more areas". k13's road "written by a performer that meets a fact of one area" makes the first area row in a project; with one area name no line tells any `understanding` writer to name it, so a key's area row (no entry shows it) never applies. k1 OLD `When live rows carry two or more areas,` NEW `When any live row carries an area,`; c1 `with two or more areas` -> `with any area row`; section 5's line likewise ("a project that writes no `area` pays 0 bytes", unchanged in effect); K14 adds `only KN-3 `area: traders` -> the line `areas: traders; ...``.

F5 (blocks, one road). k1 says `load()` takes the story from "`FACTORY_STORY`, or a command naming it"; section 1 says "unless the command names `FACTORY_STORY=<id>`, C4-5 K2's form". On the agent-led path there is no launch env (C4-5, C4-1); `stand.py probe --story S-2` (A9 takes `--story`) reads common `stand.address` `a` for a `traders` story whose brief (b1) already shows `traders` entries: the flow and its fallback probe different stands for one story (P31).
- k1 OLD `` `load()` takes the story from the launch env (`FACTORY_STORY`, or a command naming it), so every key reader gets its story's area with no call of its own;`` NEW `` `load(story=None)` takes the story its caller names (a tool's own `--story`), else the launch env's `FACTORY_STORY`, else none (common): a reader passes the story it has and selects no area itself;``
- k10 OLD `outside a launch -> `a`,` NEW `outside a launch with no story named -> `a`, `stand.py probe --story` of that story with no launch env -> `t`,`; section 1's sentence aligned.

F6 (Q2 widening; the fix round's pairs). Frame 2g (forge/specs/20261125-forge2-light-factory-spec.md), each OLD greps once at HEAD:
- OLD `value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`.` NEW `value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`, optional `area` (C3-6 AREAS).`
- OLD `optional `supersedes`, `seq`.` NEW `optional `supersedes`, optional `area` (one name, the project's word; none = common; C3-6 AREAS), `seq`. A retire row (C3-6 `retire`): the entry id, or key, field and area, `why`, `source`, `by`, `seq`.`
- OLD `(2) DELIVERY -- every live entry applying to a stage reaches its context whole, with its link;` NEW `(2) DELIVERY -- every live entry applying to a stage and to the story's area (common entries always, every area's when the story names none; C3-6 AREAS) reaches its context whole, with its link;` (missing from the r0 `for` line: AREAS contradicts the property as written)
- OLD `(4) CHANGE -- a new word appends an entry or value with `supersedes`; the old stays` NEW `(4) CHANGE -- a new word appends an entry or value with `supersedes`, or a retire row (C3-6 `retire`); the old stays`
- OLD `Precedence: the person's word > a found practice > the factory default.` NEW `Precedence: the person's word > a found practice > the factory default, within a level; a key's story-area row over its common row (C3-6 AREAS, Q6); a found source never supersedes, retires or sets over a person's row (C3-6 SUPERSEDE RIGHTS).`
C3-1 (part3): insert before `` `requirements` take optional fields `from` `` (greps once): `` `understanding` takes optional field `area` (one name, the project's word, byte for byte, never refused, AR-1; writer the performer that writes `understanding`; reader `knowledge.py` `applicable()` and `load()` through `record.load`, C3-6 AREAS);``; K15 or a new K-row: an `understanding` row with `area: nosuch` accepted.

F7 (non-blocking). `retire commands.test --area nosuch` (no live row at that level): no outcome stated; an unknown must not pass. k11 append `; `retire <key>[.field] [--area]` with no live row at that level -> refused, naming the levels that hold one`; K15 row.

F8 (non-blocking). Insert rule: k6, k13 indented two spaces; the scratch build (kn/apply.py) inserts both at column 0 and the witness still PASSes. E keys `"  - `retire <KN-n|key[.field]>"` and `"  - areas (W-520PKP): one or none"` with the two spaces; apply.py indents per the rule (tooling, the Lead's).

F9 (non-blocking). Section 1 cites "P13 (rights never from found)"; P13 reads "A person's word carries the factory through any gate". Cite frame 2g ADOPTION and A10. Section 3's base line is measurable: `git rev-parse origin/main` -> `fatal: Needed a single revision` (no such ref in this clone); HEAD moved to bf65d27d during the review, part3, part3b, frame and the spec unchanged since 60454a77 (`git diff --stat` empty).

F10 (non-blocking). C3-6 `deps:` names no C3-1, yet `applicable()`/`load()` now read `record.load`, and `record.py check` reads `repositories` through `load()`: an import cycle. OLD `- deps: C3-2 (`rows.py`;` NEW `- deps: C3-1 (`record.load` for `understanding.area`; `record.py check` reads `load()`: the cycle named, broken at call time), C3-2 (`rows.py`;`.

F11 (non-blocking, Lead's call). `retire` here, `stale` in C3-1 for the same move (a row out with no successor); one word across both stores reads simpler. Alternative: `knowledge.py stale`.

## Seam and class notes

- K1: every NEW sits in an owned passage; b1 leaves the caps-and-write-scope phrase; all 18 launch-text OLDs (t1-t9, m1-m6, f1-f3) hit once on this build (K2 stacking holds). F2's C3-5 need is outside K1 (Lead).
- L-418PKP closed by k6, k11 (with F7); L-419PKP by n1-n5 (with F1); L-420PKP by k1, c1-c5, b1, b2, o1-o8 (with F2-F5).
- One area or none: no `area` row, no `areas:` line, K14's bytes key; 0 B kept under F4's fix.

## Spot-checks

- A36 writes no `cases` row: `grep -oi '\bcases\b'` 0 on the extracted A36 block, control `findings` 4 lines.
- A1 `cases` kind: stages `tests` and `report` only, launched at `fix_round` too (part4 A1 Delivers).
- On the agent-led path the hook's story is the `FACTORY_STORY=<id>` token, no launch env (part3b C4-5).

## Trail

- Build: `git archive HEAD | tar -x -C .../t-10206PKP-1/tree`; `python3 -I .../l415-1/kn/apply.py <tree> forge/specs/20261212-knowledge-area-spec.md` -> `n1 OLD 1 NEW before 0` ... `o8 OLD 1 NEW before 0`, `applied 33`; `python3 -I .../td-1/witness.py <tree> <spec>` -> `PASS` rc 0; same on /home/user/Forge2-for-QAFactory -> 63 lines (`missing ...`, `still there ...`), rc 1.
- `python -B forge/tools/refs.py --root <tree> check` -> `refs: green` rc 0; `--root <ctl copy>` -> `refs: red, 1 findings` rc 1.
- Read: the spec, rulings, built C3-6, C3-1 N6, C3-2 FREE PATH, C4-12, C4-1/C4-5 env, frame 2g, A1, A32 L6, P13/P27/P31, L-417..L-421PKP.
- Launch-text OLDs on the build: t1-t9 part3 1, m1-m6 part3b 1, f1-f3 frame 1.
- Greps for F6 OLDs: frame 5 x 1; part3 `` `requirements` take optional fields `from` `` 1, `- deps: C3-2 (`rows.py`;` 1.
