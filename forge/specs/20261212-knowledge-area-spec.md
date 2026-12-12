# Spec: project knowledge by area, a way out for an entry, and the one writer of cases (t-10202PKP r0; r1 t-10208PKP)

Intent: work list L-420PKP (owner's words W-520PKP, the question L-417PKP), L-418PKP, L-419PKP. Owner's words, verbatim (`python -B forge/tools/words.py show W-520PKP`, the Lead's fact; carrier read in forge/owner-words.yaml, kind word, scope factory): "Поле «область» в знаниях - ок / На онбординге фабрика показывает пользователя если она нашла несколько областей и спрашивает правильно ли она разделила (и объясняет что это вообще за разделение)". Seams: forge/specs/20261212-page-specs-lead-rulings.md, "Doc-only wave seams" K1-K3 (this spec: C3-6 whole, C3-1 N6 list, C3-2 knowledge-block sentences, C4-1 brief knowledge clause, C4-12 areas question). Form: forge/specs/20261212-comparison-run-spec.md. Recon: forge/specs/recon/20261211-t-10152PKP-project-knowledge.md (Q4, Q5), forge/specs/recon/20261212-doc-only-triage.md. English, LF.

designer: this file (r1, t-10208PKP, the fix round of r0 t-10202PKP, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (a designer fix round of a spec draft).

## Revision r1.1 (the Lead, after the r1 re-review fit_with_fixes)

- R1-R5 fixed as the r1 review gives them (k1, g5, K14, k5 `--by`, u1, u4 C3-5, section 1 and 3 prose, section 5); R6 taken: k15 (`mock_base` readers include `context.py`, the launch-text spec's F12).

## Revision r1

Review forge/specs/reviews/20261212-knowledge-area-review.md (blocker); rulings forge/specs/20261212-page-specs-lead-rulings.md, "Knowledge-area spec, after the r0 review". Section 1 changed (F2, F9), so this is a full rewrite read whole: the file is the complete current spec, one document for the builder. Changed pairs are rewritten in place; new pairs n6, k14, g1-g5, u1-u3 stand in section 2; no pair is added twice.
- F1 fixed: n1, n3, n4 (a launch at `reds` of kind `performer` or `fix_round`; the case author's fix-round launch is kind `cases`, A1); class sibling n6 (C3-1's `cases` writer line names the case author at `tests` and `report`, fix rounds included, as A1 does); E.
- F2 fixed: k1 (a key or field reads the story's area row only once its G1.P closed `answered` with that `understanding` row live; before that or waived, the common row), k9 (both inputs with outcomes), k10 K14 row, k12, g5; section 1 (Goal "kept" line, invariants, direction of error, edges); the `for C3-5` clause -> N3.
- F3 fixed: o2, o4 (`one area`: every `area` entry superseded, every key `area` row staled, its value set common where it differs).
- F4 fixed: k1 (`When any live row carries an area`), c1 (`with any area row`), k10 K14 (one area name -> the line), section 1 variety and edges, section 5.
- F5 fixed: k1 (`load(story=None)`: the caller's story, else `FACTORY_STORY`, else none), k3 (`get` selects for the caller's story as AREAS does), k10 K14 (`stand.py probe --story` with no launch env), section 1 direction of error and edges.
- F6 fixed: g1-g5 (frame 2g: `area` on the value row and the entry, the stale row's form, (2) DELIVERY, (4) CHANGE, precedence), u1-u3 (C3-1 `understanding.area`, a K8 row, a test row); section 1 Nodes and Needs; E holds a frame block.
- F7 fixed: k11 (a `stale` of a key level with no live row refused, naming the levels that hold one), k10 K15 row, k12.
- F8 fixed: section 2 insert rule and E (the k6 and k13 keys carry their two leading spaces); the scratch build indents inserts per the rule (apply.py, the Lead's).
- F9 fixed: section 1 invariants cite frame 2g ADOPTION and A10 in place of P13; section 3's base line carries the critic's measurement.
- F10 fixed: k14 (C3-6 `deps:` names C3-1 and the cycle); section 3 built readers.
- F11 fixed (taken as written: one verb across both stores): `knowledge.py retire` is `knowledge.py stale` in k6, k8, k9, k10 (K15 STALE), k11, k12, o2, o4, g2, g4, g5 and section 1; section 4's Q3, Q4 keep r0's words (ruled history).
- Arms review F4 seam (rulings): c1 states the order -- the fence line first, then the `areas:` line, the entries, and the common knowledge line right after the entries.

## Revision r0

- First draft. The NEW texts carry each fork's recommended option (section 4); the Lead rules before landing.

## 1. Scope, nodes, invariants, variety

Goal. Close three records in the card text. (i) AREAS (L-420PKP): an entry and a key's value row (a `stand` row's environments and accounts included) take an optional `area`; a story's agent gets the common entries and its own area's; with no story area it gets every area's, each labelled; onboarding, finding two or more areas, shows them, explains the split and asks whether it is right (W-520PKP). (ii) STALE AND RIGHTS (L-418PKP): `knowledge.py stale` (one verb with C3-1 `stale`, review F11) is the way out of an entry or value with no successor; a found source never supersedes, stales or sets over a person-ranked row. (iii) CASES (L-419PKP): `cases` joins the N6 writer-bound list with its door, the writers as A1 launches them (the case author's kind `cases`, the analyst's `performer` and `fix_round` at `reds`). Kept unchanged: one knowledge-block function for stage contexts, the free path and the agent-led brief (`applicable()`, C3-2 FREE PATH, L-421PKP, P31); the common knowledge line constant byte for byte; X7; every byte a project that writes no `area` sees. Changed in the frame (g5, Q6 ruled (a)): precedence per level -- a key's story-area row over its common row, read only once the story's G1.P closed `answered` with that `understanding` row live (her approval covers the area, review F2), rank within a level.

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory; land first in the doc-only wave, ruling K2; OLDs quote HEAD and the builder re-greps them then: the item 16 back-links on C3-1's `amended by:` line are another line, disjoint):
- N1 spec edits (builder). owns, in forge/specs/: 20261125-forge2-light-factory-spec.md (g1-g5 frame 2g; K1 widened by ruling Q2 (a)), 20261125-forge2-light-factory-spec-part3.md (n1-n6 C3-1 N6 and `cases` writer line; u1-u4 (u4: C3-5 `understanding` form) C3-1 `understanding.area`, K8, test; c1-c5 C3-2; k1-k14 C3-6), 20261125-forge2-light-factory-spec-part3b.md (b1, b2 C4-1; o1-o8 C4-12).
- N2 witness (critic): /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <scratch root> forge/specs/20261212-knowledge-area-spec.md` on the built tree (PASS) and on HEAD (FAIL); no second reader. The scratch build: kn/apply.py extended by the Lead to prefixes g (frame) and u (part3), inserts indented per the section 2 rule.
- N3 the Lead: Q7's FACTORY.md lines in the landing round.
- Needs outside K1 (never pairs here, ruling S2): `for the launch-text spec` (L-415PKP): the agent-led brief and the `--free` print say `you write as: session` beside its launch form (k5's `--by`, r1 review R2; that spec's `for knowledge spec:` (3)); it lands after this spec (K2) and re-greps C3-2 FREE PATH, K8 and K17 as this spec leaves them. The r0 `for frame 2g` and `for C3-1` lines are pairs now (g1-g5, u1-u3; ruling Q2 (a), review F6).

DoD (N1): each OLD of section 2 hits once in its file before (`grep -cF`), each NEW once after; each insert anchor once; witness PASS on the built tree and FAIL on HEAD, both outputs in the report; `python -B forge/tools/refs.py check` green (NEW texts cite only resolving ids: A1, A9, A10, A26, A32, AR-1, C3-1, C3-2, C3-6, C4-1, C4-3, C4-12, L-418PKP, L-419PKP, L-420PKP, L-421PKP, P31, W-416JGZ, W-482XPQ, W-520PKP, and the gate id G1.P already in part3; no `plan <n>` key added); `git diff --stat` shows only the frame, part3 and part3b; no factory/ byte changed; the commit text read for Cyrillic.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13. Built behaviour, each in its card's own test when built: C3-6 K13-K16 (`test_knowledge.py`), C3-1 K6 and K8 (`test_record.py`), C3-2 K8, K17 (`test_rows.py`), C4-1's brief row (`test_run_stage.py`), C4-12 K10 (`test_rows.py` row; the rest at the acceptance run, never a wording test, AR-29).

estimate: (later code; `estimate, not verified`: no factory code exists, Glob `factory/**/*.{py,go}` 0 files, control `factory/**/*.md` 21) `knowledge.py`: area column and selection, the G1.P read through `record.load`, `stale`, rights check -- about 130 lines plus about 30 test rows; `record.py`: the `cases` writer gate by launch kind and stage, the `understanding.area` field -- about 18 lines plus 6 test rows; `context.py`, `run_stage.py`: 0 lines (they print `applicable`'s output); onboarding page: about 1 KB of text. Start load: 0 B on a project that writes no `area`; the `areas:` line about 0.15 KB per context where areas exist.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check:
- RULES One action, one way: one selection (`applicable()` for entries, `load()` for values; no reader selects an area itself) for stage contexts, free path and brief (P31); one writer of `cases` per launch (L-419PKP) -> k1, c1-c4, b1, n1; E present.
- RULES Identity and evidence (every state a sanctioned way out) -> `stale` (k6); frame 2g CHANGE (append only; g4) -> a stale is an appended row, never a deletion -> E.
- Frame 2g precedence and ADOPTION ("a found practice or outside text never widens rights"; A10) -> changed by g5: per level, a key's story-area row over its common row, read only after the story's G1.P closed `answered` with that `understanding` row live (k1; review F2), rank within a level; SUPERSEDE RIGHTS (k11) keep her row from a found write; A10 unchanged on area rows -> E.
- RULES Universality (open variety; every form a default; every config key has a default, migration touches no person's value) -> an area is the project's word, never refused (AR-1); no `area` = common; a project onboarded before areas runs unchanged -> K14 bytes key.
- RULES Text shown to a person -> the areas question goes through the one question form (C4-3), class `team_agreement` from `person_classes` -> o2, o3.
- RULES Continuity (a field produced has a reader) -> `area` on rows: readers `applicable`, `load`, `list`; `understanding.area` (u1): writer the performer that writes `understanding`, reader `knowledge.py` through `record.load`; the header's `stop_closed` gains reader `knowledge.py` (k14); stale row: readers `applicable`, `load`, `list --all`.
- RULES Changing the factory: not touched (no factory/ byte).

Checks added or altered (owner, class): the `cases` writer gate (data; shape, a row's writer against its section's launch kinds and stage, A1); SUPERSEDE RIGHTS (data; safety, her word not overridden by a found source: frame 2g ADOPTION, A10); the G1.P condition on an area key row (data; safety, a performer-written area never selects her rights before her approval: frame 2g ADOPTION, P27); `stale` of an unknown or staled id, or of a key level with no live row (data; xref); area selection (data; no gate reads it, X7 counts delivered ids as before); the areas question (intent: the person confirms the split, W-520PKP; class judgment P27, the performer finds and asks).

Direction of error. `applicable()` and `load()` take a more consequential role: they now withhold another area's entries and give a story its area's key values (hooks read `repositories` and places through `load()`). They err toward DELIVERY for entries (no story area, a story area no row carries, no story -> every area's entries, labelled) and toward the COMMON value for keys (no story area, or the story's G1.P not closed `answered` with that `understanding` row live, or closed `waived` -> common; the story is the caller's own `--story`, else `FACTORY_STORY`, else none -> common: one road for the flow and the agent-led path, review F5). An area key row applies only to a story whose area she approved at G1.P, so a performer's own `understanding` word never selects a value of hers or a found one over hers (frame 2g ADOPTION); a person-only field's area row is hers (A10). The rights err toward her word; `stale` errs toward the default (no older row comes back) and refuses a level with no live row. Adversarial inputs: a found `stale` or `--supersedes` of her entry -> refused, still delivered; a found `set` over her live value -> refused, the same with `--area` beside her common value -> stored, read by a story of that area only after its G1.P closed `answered`, her common value untouched; her `raise_permission` common `false`, `traders` `true` from `answer:S-1/Q-3`, a public-site story whose performer writes `understanding` `area: traders` -> `false` until G1.P closed `answered` with that row live; a performer's found `set commands.test --area x` plus its own `understanding` `area: x` -> her common value until G1.P; an entry re-added under another area to hide it -> the original stays live unless superseded within the rights; a story area naming no row -> more entries, never fewer; `--area` on `raise_permission` from `found:` -> refused (A10, unchanged); a `cases` row from the automator's launch (`performer` or `fix_round` at `tests`) or a critic's -> refused with its door; from the analyst's `fix_round` at `reds` after a critic finding about CASE-7 -> accepted (review F1); one with no launch env -> accepted (the agent-led path), residual: a launch that strips its own env, N6's named forged-env residual (Q8).

Variety walk (frame section 1). Axes 1, 2, 6, 7: held by key|entry -- `commands`, surface entries, `accept_target`, `docs_place`, `stand` (its variants and accounts) gain a per-area row beside the common one; unknown value (an area name no row carries) -> every area's entries, keys common; no `area` written (one area or none) -> every output as before; one area name written (a performer meeting a fact of one area) -> the `areas:` line names it (review F4). Axes 3-5, 8-13: variety: none -- the area is a project word on data rows, read only by selection, alike on every harness and mode (comparison: `arm.py prepare` writes knowledge as before, N9; night: read as already set).

project differs: the split into areas -> the project's own parts and words, found at onboarding and confirmed by her answer (C4-12), or written by a performer meeting a fact of one area; none or one -> nothing written or asked; a fact of two areas of three -> a row per area or a common row (one name per row); a story spanning areas -> no story area, every area's entries labelled; the cases writer -> n/a -- package-internal (record sections); `area` field, stale row, `areas:` line form -> n/a -- package-internal.
free agent: no -- a free agent working on two parts of one product keeps their notes apart by hand or mixes them; the factory keeps one store and one selection, and a free request (no story) gets every area's entries labelled, the agent judging (C3-2 FREE PATH); where a free agent deletes a note the factory appends one stale row and keeps the history; outside a flow there is no launch, so the `cases` gate binds nothing there (no env -> accepted).

Edges:
- A project that writes no `area` (one area or none): `applicable`, `load`, `list` and every context print the bytes they print today; no `areas:` line, no onboarding question (topic `not_applicable` why `one area`). A first area row (a performer meeting a fact of one area) -> the `areas:` line names that one area (review F4).
- Two areas, a story whose `understanding` names `traders`: common and `traders` entries; `traders` key rows over the common ones once its G1.P closed `answered` with that row live, the common ones before that or with G1.P waived; before that row (the `sources` context, a first agent-led `start`) every area's entries labelled.
- The agent-led path (no launch env): a tool given `--story S-2` (`stand.py probe --story S-2`) reads S-2's area rows as the flow's launch does through `FACTORY_STORY` (review F5).
- A free request: every area's entries labelled with the `areas:` line `story area: no story`; `get --area <name>` reads one area's value.
- A story-scope entry: delivered to its story whatever its area.
- A `from` cascade reaching a `cases` row: frame 2a's derived stale, unchanged; the gate binds a caller's own `add`, `revise`, `stale`.
- A critic finding `about` CASE-7 at `reds`: the analyst's `fix_round` launch revises CASE-7, accepted; a case author's fix round is kind `cases` (A1), accepted at any stage it runs (review F1).
- Her words on a free path (no story): `"<words verbatim>"` ranks found, so they cannot supersede her earlier answer; door `ask.py ask --about knowledge:<id or key>` (the project-scope road, C4-3).
- `stale` of a key's area row -> the common value; of the common row -> the default; never an older row of that level; a level with no live row -> refused naming the levels that hold one (review F7).

Contradictions in the brief:
- W-520PKP's verbatim words say "the area field in knowledge -- ok" and the onboarding question; "the agent of a story reads its area plus the common entries" is the Lead's text (L-420PKP). Carried; where a story's area comes from is no one's word yet -> Q1.
- K1 gives the N6 list, but an entry's form lives in frame 2g and a story's area must live in the record (C3-1 outside N6): neither is in K1 -> `for` lines, Q2.
- K1 names "the N6 writer-bound list"; its key K6, test row and third-question line change with it (a producer and its readers in one change, RULES Continuity) -> carried here as the list's own (n3-n5); the Lead may move them.
- K1 gives the launch-text spec "printed keys": if that means C3-2 K8 and K17, c3-c5 move there as `for` lines; read here as the knowledge block's own keys.
- L-418PKP names an entry with no successor; a key value row has the same hole (an area row needs a way back to common) -> Q4 widens to both (Fix the class).
- DoD "witness on a scratch build PASS and on HEAD FAIL reported": this role has no shell and writes only this file -> N2 runs both; HEAD FAIL checked here by Grep (trail).
- r1: the rulings take F11 "as written", whose body names the Lead's call and the alternative `knowledge.py stale`: read as taking that alternative (one verb, F11's point); keeping `retire` costs undoing k6-k12, o2, o4, g2, g4, g5's verb only.
- r1: the brief says edit in place and keep untouched sections byte-identical; section 1 is touched (F2, F9), which the designer rules make a full rewrite: done in place, every section re-read against the rulings, section 4 left as r0 with one ruled line.
- r1: F2's `for C3-5` clause is outside K1 and no ruling widens K1 for it -> widened by the Lead (r1 notes): pair u4.

## 2. Card edits

Replace: OLD verbatim inside one line; NEW replaces it; the rest byte-identical. Insert: a new line after the line holding the anchor, indented as its neighbours (k6, k13: two spaces, written by the builder and by the scratch build; E's k6 and k13 keys hold the two spaces, review F8). Ids n, u: C3-1, C3-5 (u4), c: C3-2, k: C3-6 (part3); b: C4-1, o: C4-12 (part3b); g: frame 2g (forge/specs/20261125-forge2-light-factory-spec.md). Pairs apply in file order, each OLD counted on the text the earlier pairs left. Each OLD and anchor greps once at HEAD (trail). A text that starts or ends with a backtick is written with one space inside the double backticks; that space is not part of it.

n1 C3-1 N6. OLD `` `outward_writes` only through `note_write` (the hook, below); a performer `add`, `revise` or `stale` of them -> refused, door`` NEW `` `outward_writes` only through `note_write` (the hook, below); `cases` (L-419PKP) only under a launch of kind `cases` (the case author, at any stage it runs: A1) or a launch at stage `reds` of kind `performer` or `fix_round` (the analyst and its fix rounds: A26 STAGE 5, W-416JGZ; the case author's fix-round launch is kind `cases`, A1), kind and stage read from the launch env the launcher set, or with no launch env (the session; the agent-led path's one agent, every role there); a performer `add`, `revise` or `stale` of them (of a `cases` row: from any other launch, the `tests` performer's and a critic's included) -> refused, door``

n2 C3-1 N6 doors. OLD ``the hook records it", each verb the same door.`` NEW ``the hook records it" / "the case author writes cases: write a `findings` row `returns: case` `about` the case, or the check with no case, and go on with the rest (A32 L6)", each verb the same door.``

n3 C3-1 K6. OLD ``the critic's `revise` under its launch accepted (W-482XPQ);`` NEW ``the critic's `revise` under its launch accepted (W-482XPQ); an `add`, `revise` or `stale` of a `cases` row from a launch at `tests` of kind `performer` or `fix_round` (the automator) or from a critic launch refused with its door, the same rows from a `cases` launch, a `reds` launch of kind `performer` or `fix_round` and with no launch env accepted (L-419PKP);``

n4 C3-1 test. OLD ``leaves CF-1 live} (K6) | frame 2a ONE writer, W-482XPQ;`` NEW ``leaves CF-1 live; a `cases` row from the automator or a critic refused with its door, from the case author, the `reds` performer, its fix round included, and with no launch env accepted} (K6) | frame 2a ONE writer, W-482XPQ, L-419PKP;``

n5 C3-1 third question. OLD ``for `passes`, `probes`, `reason_verdicts`, `outward_writes`, a gate on writers`` NEW ``for `passes`, `probes`, `reason_verdicts`, `outward_writes`, `cases`, a gate on writers``

n6 C3-1 `cases` writer line (class sibling of review F1: A1 launches the case author at `tests` and `report`). OLD ``writer the case author at `tests`, the `reds` performer at `reds` (a case added or reworked after G4.C, A26 STAGE 5; W-416JGZ)`` NEW ``writer the case author (launch kind `cases`, at `tests` and at `report`, its fix rounds included: A1), the `reds` performer at `reds`, its fix rounds included (a case added or reworked after G4.C, A26 STAGE 5; W-416JGZ), each bound by N6 below (L-419PKP)``

u1 C3-1 `understanding.area` (review F6; ruling Q2 (a)). OLD `` `requirements` take optional fields `from` `` NEW `` `understanding` takes optional field `area` (one name, the project's word, byte for byte, never refused, AR-1; writer the performer that writes `understanding`; readers `knowledge.py` `applicable()` and `load()` through `record.load`, C3-6 AREAS, and the `understanding` document, C3-5). `requirements` take optional fields `from` ``

u2 C3-1 K8. OLD ``a project level word, accepted (A17);`` NEW ``a project level word, accepted (A17); an `understanding` row with `area: nosuch` accepted, stored byte for byte (C3-6 AREAS);``

u3 C3-1 test. OLD ``a word outside the rows: both accepted}`` NEW ``a word outside the rows: both accepted}, an `understanding.area` of any name (C3-6 AREAS)``

u4 C3-5 `understanding` form (review F2; K1 widened by the Lead). OLD ``Why this change; How understood;`` NEW ``Why this change; How understood (with the story's area in the project's word where its live `understanding` row names one, C3-6 AREAS: her G1.P approval covers it);``

c1 C3-2 FREE PATH. OLD `` `applicable()` with no stage and no story (C3-6: every live project entry with its `applies` and rank)`` NEW `` `applicable()` with no stage and no story (C3-6: every live project entry with its `applies`, rank and, where it has one, its `area`; the fence line first, then, with any area row, the `areas:` line (C3-6 AREAS), then the entries, and the common knowledge line right after the entries, so the `areas:` line falls between the fence line and the common line)``

c2 C3-2 FREE PATH. OLD ``The agent-led brief (C4-1) uses the same function, the story's entries added.`` NEW ``The agent-led brief (C4-1) uses the same function, the story's entries added and, once the story's live `understanding` row names its area, another area's entries left out (C3-6 AREAS).``

c3 C3-2 K17. OLD ``every live project entry with its `applies` and rank, the common line`` NEW ``every live project entry with its `applies`, rank and `area` (a common entry printed as before), the common line``

c4 C3-2 K17. OLD ``the agent-led brief's block byte-equal for the same project entries, a story entry added;`` NEW ``the agent-led brief's block byte-equal for the same project entries, a story entry added; two areas and no story -> the `areas:` line and both areas' entries, each labelled (L-420PKP);``

c5 C3-2 K8. OLD ``K8 the context holds the fenced knowledge block,`` NEW ``K8 the context holds the fenced knowledge block (C3-6 AREAS, L-420PKP: with areas `public` and `traders`, a `plan` context of a story whose `understanding` names `traders` holds the common and `traders` entries and no `public` one, a `sources` context before that row every area's entries labelled; with no area in the project, the block as before, byte for byte),``

k1 C3-6, insert after the line holding ``- Entries (frame 2g form): `knowledge.py` assigns `id`, `seq` under the lock;`` the line: ``- AREAS (W-520PKP; L-420PKP): one project may hold several areas -- parts of one product whose accounts, rules, stands and environments differ (a public user site and an internal traders' system); a stand variant stays an environment, never an area. An entry and a key's value row (a field's included) take an optional `area`: one name, the project's own word, compared byte for byte, never refused (AR-1); no `area` -> common, reaching every story; a `stand` row with an area so carries that area's environments and accounts (A9 VARIANT RULE per area); a story-scope entry reaches its story whatever its area. The story's area is the `area` field of its live `understanding` row (C3-1), read through `record.load`; none, or a name no live row carries -> no story area. Selection, in `applicable()` and `load()` only (no reader selects an area itself, P31): entries -> the common ones and the story's area's, never another area's; no story area or no story -> every area's, each printed with its `area`; a key or field -> the story's area's live row, else the common one, else the default; `load(story=None)` takes the story its caller names (a tool's own `--story`), else the launch env's `FACTORY_STORY`, else none (common): a reader passes the story it has and selects no area itself; `get --area` names one area. When any live row carries an area, `applicable` and `list` print first one line `areas: <names>; story area: <name>|not named|no story; a fact of one area only: write it with --area <name>`, `not named` adding `(a story of one area names it as field area of its understanding row)`, a named area whose key rows the G1.P condition below holds back adding `(key rows: common until G1.P is answered)`; a project that writes no `area` prints no such line: every selection, value and byte is as before. An `area` widens no right: a person-only key's area row takes her answer as any (A10); a key or field reads the story's area row only once the story's G1.P closed `answered` with that `understanding` row live (C3-1 `stop_closed`), before that or waived the common row; "that row live" means live at the close: an `understanding` row with `seq` above the `stop_answer`'s answer (a reopened `sources` keeps its old `stop_closed` until the next close, frame 2a) waits for the next G1.P the same way; SUPERSEDE RIGHTS hold per row.``

k2 C3-6 key table head. OLD ``(`never` = never asked; a person's word, or a found practice unless `source_must_be: person`, still replaces the value)`` NEW ``(`never` = never asked; a person's word, or a found practice unless `source_must_be: person`, still replaces the default or a `found`-ranked value, never hers: SUPERSEDE RIGHTS)``

k3 C3-6 CLI. OLD ``- `get <key>` -> value with its source, or `default: <v> (absent_means: ...)`.`` NEW ``- `get <key> [--area <name>]` -> value with its source (the named area's, else the story's area's as AREAS selects it for the caller's story, else the common one), or `default: <v> (absent_means: ...)`.``

k4 C3-6 CLI. OLD ``--by <agent:role>` -> a value row (an `answer:<qid>` source`` NEW ``--by <agent:role> [--area <name>]` -> a value row (with `--area`, that area's row, AREAS; an `answer:<qid>` source``

k5 C3-6 CLI. OLD ``[--link <path|url>] [--supersedes KN-<n>]`.`` NEW ``[--link <path|url>] [--supersedes KN-<n>] [--area <name>]`. `--by` of every verb: under a launch `<agent>:<role>` as its `launches` row holds (frame 2a); with no launch env an agent writes `session` (the agent-led path's one agent and a `--free` request alike, C3-1 N6's no-env writer) and a tool its own name (`ask.py`, C4-3; `arm.py` for the measuring operator's `prepare`, C0-4); stored as given.``

k6 C3-6 CLI, insert after the line holding ``- `add --text <words|-> --source`` the line: ``- `stale <KN-n|key[.field]> --why <words> --source ... --by ... [--area <name>]` (L-418PKP; one verb with C3-1 `stale`): the way out of an entry or a value with no successor; appends one stale row naming the entry, or the live value row of that key, field and area, with `why` and its source; the entry is no longer live (`applicable` omits it, `list --all` shows it with its stale row); the key or field reads as having no row at that level (the common value, else the default), never an earlier row brought back; a later `set` or `add` stands as any; rights as SUPERSEDE RIGHTS.``

k7 C3-6 CLI. OLD ``and scope (`project` or this story; no `--story`: `project` only), each with `rank: person|found` `` NEW ``and scope (`project` or this story; no `--story`: `project` only) and area (AREAS), each with `rank: person|found`, its `area` when it has one``

k8 C3-6 free agent. OLD ``Cost: one outcome row per delivered entry per stage (`estimate, not verified`: no run measured it).`` NEW ``Cost: one outcome row per delivered entry per stage (`estimate, not verified`: no run measured it). Areas (L-420PKP): a free agent working on two parts of one product keeps their notes apart by hand or mixes them; this card keeps one store and one selection, and a free request gets every area's entries, each labelled (C3-2 FREE PATH). Stale (L-418PKP): one appended stale row where a free agent would delete a note; the history stays.``

k9 C3-6 error direction. OLD `` `set stand.secret_names --source found:README` -> refused;`` NEW `` `set stand.secret_names --source found:README` -> refused; area selection errs toward delivery and key values toward the common one (AREAS): `stale KN-3` or `--supersedes KN-3` (KN-3 her answer) from a `found:` source -> refused with its door, KN-3 still delivered; a found `set commands.test` over her live value -> refused, the same with `--area traders` beside her common value -> stored, a `traders` story reads it once its G1.P closed `answered`, her common value untouched; her `raise_permission` common `false` and `--area traders` `true` from `answer:S-1/Q-3`, a public-site story whose performer writes `understanding` `area: traders` -> `false` until its G1.P closed `answered` with that row live (her approval then covers the area); a performer's `set commands.test --area x --source found:ci.yml` and its own `understanding` `area: x` -> its story reads her common `commands.test` until its G1.P closed `answered`, never the found row by its own word; an entry re-added under another area to hide it -> its original stays live unless superseded within SUPERSEDE RIGHTS; a story area naming no live row -> every area's entries, more and never fewer;``

k10 C3-6 keys. OLD ``K13 NO STAGE (C3-2 FREE PATH): `applicable` with no `--stage` -> every live project entry with its `applies` and rank; with `--story` and no `--stage` -> the story's added.`` NEW ``K13 NO STAGE (C3-2 FREE PATH): `applicable` with no `--stage` -> every live project entry with its `applies`, rank and `area` (none printed for a common entry); with `--story` and no `--stage` -> the story's added. K14 AREAS (L-420PKP): KN-1 common, KN-2 `area: public`, KN-3 `area: traders`; a story whose live `understanding` names `traders` -> `applicable --stage plan` gives KN-1 and KN-3, not KN-2, after the line `areas: public, traders; story area: traders`; no `area` on its `understanding`, or `area: nosuch` -> all three, each labelled, `story area: not named`; no story -> all three, `story area: no story`; only KN-3 carries an area -> the line `areas: traders; story area: ...` all the same; `stand.address` common `a` and `traders` `t`: that story after its G1.P closed `answered` with that `understanding` row live -> `load()` under its `FACTORY_STORY` gives `t`, and `stand.py probe --story` of it with no launch env -> `t`; the same story before G1.P closed, or with G1.P waived -> `a`, its `areas:` line `story area: traders (key rows: common until G1.P is answered)`; after a reopen of `sources` whose new `understanding` row names `traders`, no G1.P closed since -> `a` likewise; a `public` story -> `a`; outside a launch with no story named -> `a`; `get stand --area traders` -> `t`; her `raise_permission` common `false`, `traders` `true`, a public-site story whose performer wrote `area: traders` -> `false` before its G1.P closed `answered`; a project with no `area` row -> the same output bytes as before areas, no `areas:` line; `add --area newname` -> stored, never refused. K15 STALE (L-418PKP): `stale KN-4 --why moved --source found:x` (KN-4 found) -> KN-4 not in `applicable`, in `list --all` with its stale row; `stale KN-4` again or `stale KN-99` -> refused naming the live id; `stale commands.test --area traders` -> `load()` for a `traders` story gives the common `commands.test`, with none the default, never an earlier `traders` row; `stale commands.test --area nosuch` (no live row at that level) -> refused, naming the levels that hold one. K16 SUPERSEDE RIGHTS (L-418PKP): KN-5 from `answer:S-1/Q-2`: `add --supersedes KN-5 --source found:x`, `stale KN-5 --source found:x`, or a found `set` over her live `commands.test` row -> refused with the door; the same from a person answer `answer:S-2/Q-4` -> accepted; a found row over a found row -> accepted; plain words rank `found`.``

k11 C3-6 edges. OLD `` `--supersedes` naming an unknown or already superseded id -> refused naming the live id;`` NEW `` `--supersedes` or `stale` naming an unknown, already superseded or staled id -> refused naming the live id; `stale <key>[.field] [--area <name>]` with no live row at that level -> refused, naming the levels that hold one; SUPERSEDE RIGHTS (L-418PKP): a source ranked `person` (`answer:<story>/<qid>`, checked as A10 checks it) may supersede, stale or `set` over any entry or value row; a source ranked `found` (`found:<how>`, plain words) only over a `found` live row of the same entry, or key, field and area (no row: any source) -- over a `person` one refused, door "ask the person (`ask.py ask --about knowledge:<id or key>`); meanwhile add what you found as its own entry: both are delivered with their rank" (ADOPTION ORDER); an `area` no earlier row carries -> stored, `list`'s `areas:` line names it (AR-1);``

k12 C3-6 test. OLD ``no `--stage` (K13, C3-2 FREE PATH) | frame 2g four properties;`` NEW ``no `--stage` (K13, C3-2 FREE PATH) | frame 2g four properties; areas {common and the story's area's entries, every area's with no story area or an unknown one, the `areas:` line with one area name or more, `load()` per story area through the caller's `--story` or the env, an area key row read only after G1.P closed `answered`, `get --area`, no area row -> bytes as before, a new area name stored} (K14) | W-520PKP, L-420PKP; stale {an entry, a key's area row falling to common then default, twice, unknown or with no row at that level refused} and supersede rights {found over person refused for `--supersedes`, `stale` and `set`; person over any and found over found accepted} (K15, K16) | L-418PKP, RULES Identity and evidence, frame 2g precedence;``

k13 C3-6 project differs, insert after the line holding ``- an order of work the project keeps`` the line: ``- areas (W-520PKP): one or none -> no `area` written, nothing selected or asked, every output as before; several -> named in the project's own words, found and shown at onboarding with her yes or her words (C4-12), or written by a performer that meets a fact of one area; a fact of two areas of three -> a row per area or a common row (one name per row); a story spanning areas -> no story area, every area's entries labelled.``

k14 C3-6 deps (review F10). OLD ``- deps: C3-2 (`rows.py`;`` NEW ``- deps: C3-1 (`record.load` for `understanding.area` and the header's `stop_closed`; `record.py check` reads `load()`: the cycle named, broken at call time), C3-2 (`rows.py`;``

k15 C3-6 key table, `mock_base` readers (r1 review R6; the launch-text spec's F12 seam). OLD `` `mock_base` (A7, person, `sets_keys` road; default none, absent_means "no base")`` NEW `` `mock_base` (A7, person, `sets_keys` road; default none, absent_means "no base"; readers include `context.py`, so the automator sees it at entry, C3-2)``

b1 C4-1 brief. OLD ``(C3-2 FREE PATH: the project's and this story's live entries with their `applies`, under the fence, then the common line; L-421PKP, P31)`` NEW ``(C3-2 FREE PATH: the project's and this story's live entries with their `applies` and, where they have one, their `area` -- another area's left out once the story's live `understanding` row names its area, every area's shown labelled until then (C3-6 AREAS; L-420PKP) --, under the fence, then the common line; L-421PKP, P31)``

b2 C4-1 test. OLD ``the brief holding C3-2's knowledge block (the project's and the story's live entries with their `applies`)`` NEW ``the brief holding C3-2's knowledge block (the project's and the story's live entries with their `applies` and `area`; at a first `start` every area's, labelled; at a later `start` after the `understanding` row names `traders`, no `public` entry)``

o1 C4-12 LOOK. OLD ``"none here" only after a positive control (recon a2).`` NEW ``"none here" only after a positive control (recon a2). AREAS (W-520PKP; C3-6 AREAS): where parts of the product keep their own accounts, rules, stands or environments (a public site and an internal system; seen in repositories, deployment and environment files, role rosters, README), what holds for one part only is written with `--area <name>`, the project's own word for the part, the rest common; one part or none -> no `area` written, topic `areas` `not_applicable` why `one area`.``

o2 C4-12 ASK. OLD ``Nothing to ask -> one `notice`.`` NEW ``Two or more areas found -> topic `areas` is one entry of the same batch: the areas found, each with what was written for it, then what the split means in plain words (an area's rules, commands, stands and accounts reach only the stories of that area, the common ones every story, and a story names its area when its sources are read), then whether the split is right; options `right`, `not right` (her words follow; the performer rewrites the rows by them with `--supersedes` or `stale`, C3-6) and `one area` (every `area` entry superseded by a common one, every key `area` row staled with `stale <key> --area <name>`, C3-6, its value set common where it differs); counted in the ten as any entry. Nothing to ask -> one `notice`.``

o3 C4-12 topics table, insert after the line holding ``| doc_language | -- | `doc_language` | never (A6) | -- | -- | A6 |`` the line: ``| areas | repositories, deployment and environment files, role rosters, README: parts of the product with their own accounts, rules, stands or environments | -- (rows written with `--area`, C3-6 AREAS) | when_open: two or more areas found: "I split the project into these areas; is the split right?" | team_agreement | sources | W-520PKP, L-420PKP |``

o4 C4-12 keys. OLD ``K9 START.md names version line, profile step, four starts, AR-16 exception (A19 K1, negative control).`` NEW ``K9 START.md names version line, profile step, four starts, AR-16 exception (A19 K1, negative control). K10 AREAS (W-520PKP): `rows.py walk` green with topic `areas` (`keys` empty, `class` `team_agreement`); witness at the acceptance run (judged, never a wording test): on a fixture with a public site and a traders' system the look writes their differing rows with `--area`, the batch's `areas` entry names both areas with their rows, explains the split and asks whether it is right, outcome `asked`; `one area` -> no live `area` row left (entries superseded, key rows staled), no `areas:` line; on a one-part project no `area` row and no `areas` entry, outcome `not_applicable`.``

o5 C4-12 test. OLD ``Asking nothing known again and found rights not taken: the acceptance run, not a wording test (AR-29).`` NEW ``Asking nothing known again, found rights not taken and the areas question (shown, explained, asked; none on one area, K10): the acceptance run, not a wording test (AR-29).``

o6 C4-12 edges. OLD ``second onboarding -> nothing known asked;`` NEW ``second onboarding -> nothing known asked (a split she confirmed is covered by its live `answer:` entry, never asked again); one area or none -> no `area` row, no `areas` entry; `not right` with her words -> the performer rewrites the rows by them, a doubt -> one follow-up (C4-1 HER FREE WORDS);``

o7 C4-12 project differs. OLD ``the ten -> the owner's limit on the factory's own questions, never on project content;`` NEW ``the ten -> the owner's limit on the factory's own questions, never on project content; areas -> the project's own parts and words, none or one -> nothing written or asked (W-520PKP);``

o8 C4-12 Acceptance. OLD ``a second onboarding asks nothing known.`` NEW ``a second onboarding asks nothing known; on a fixture with two areas the split is shown, explained and asked once (W-520PKP).``

g1 frame 2g KEYS value row (review F6; ruling Q2 (a)). OLD ``value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`.`` NEW ``value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`, optional `area` (C3-6 AREAS).``

g2 frame 2g ENTRIES. OLD ``optional `supersedes`, `seq`.`` NEW ``optional `supersedes`, optional `area` (one name, the project's word; none = common; C3-6 AREAS), `seq`. A stale row (C3-6 `stale`): the entry id, or key, field and area, `why`, `source`, `by`, `seq`.``

g3 frame 2g property (2). OLD ``(2) DELIVERY -- every live entry applying to a stage reaches its context whole, with its link;`` NEW ``(2) DELIVERY -- every live entry applying to a stage and to the story's area (common entries always, every area's when the story names none; C3-6 AREAS) reaches its context whole, with its link;``

g4 frame 2g property (4). OLD ``(4) CHANGE -- a new word appends an entry or value with `supersedes`; the old stays`` NEW ``(4) CHANGE -- a new word appends an entry or value with `supersedes`, or a stale row (C3-6 `stale`); the old stays``

g5 frame 2g ADOPTION precedence. OLD ``Precedence: the person's word > a found practice > the factory default.`` NEW ``Precedence: the person's word > a found practice > the factory default, within a level; a key's story-area row over its common row once the story's G1.P closed `answered` with that `understanding` row live (C3-6 AREAS; L-420PKP); a found source never supersedes, stales or sets over a person's row (C3-6 SUPERSEDE RIGHTS).``

## E. Acceptance keys

td-1/witness.py: `present` case-insensitive, `gone` exact. Kept texts keyed `present` too (the common line constant, the N6 critic clause, the doc_language row, the notice line). The k6 and k13 keys start with the two spaces of their indentation (review F8). `gone` keys absent at HEAD too (`retire <KN-n`, `a `reds` performer launch`, `every `area` row superseded`) guard against an r0 build.

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
    "readers include `context.py`, so the automator sees it at entry, C3-2",
    "`cases` (L-419PKP) only under a launch of kind `cases` (the case author, at any stage it runs: A1) or a launch at stage `reds` of kind `performer` or `fix_round`",
    "(the analyst and its fix rounds: A26 STAGE 5, W-416JGZ; the case author's fix-round launch is kind `cases`, A1)",
    "or with no launch env (the session; the agent-led path's one agent, every role there)",
    "(of a `cases` row: from any other launch, the `tests` performer's and a critic's included) -> refused, door",
    "\"the case author writes cases: write a `findings` row `returns: case` `about` the case, or the check with no case, and go on with the rest (A32 L6)\", each verb the same door.",
    "an `add`, `revise` or `stale` of a `cases` row from a launch at `tests` of kind `performer` or `fix_round` (the automator) or from a critic launch refused with its door",
    "a `reds` launch of kind `performer` or `fix_round` and with no launch env accepted (L-419PKP);",
    "the `reds` performer, its fix round included, and with no launch env accepted} (K6) | frame 2a ONE writer, W-482XPQ, L-419PKP;",
    "`outward_writes`, `cases`, a gate on writers",
    "writer the case author (launch kind `cases`, at `tests` and at `report`, its fix rounds included: A1), the `reds` performer at `reds`, its fix rounds included",
    "How understood (with the story's area in the project's word where its live `understanding` row names one, C3-6 AREAS: her G1.P approval covers it);",
    "`--by` of every verb: under a launch `<agent>:<role>` as its `launches` row holds (frame 2a); with no launch env an agent writes `session`",
    "(key rows: common until G1.P is answered)",
    "`understanding` takes optional field `area` (one name, the project's word, byte for byte, never refused, AR-1; writer the performer that writes `understanding`",
    "an `understanding` row with `area: nosuch` accepted, stored byte for byte (C3-6 AREAS);",
    "a word outside the rows: both accepted}, an `understanding.area` of any name (C3-6 AREAS)",
    "every live project entry with its `applies`, rank and, where it has one, its `area`; the fence line first, then, with any area row, the `areas:` line (C3-6 AREAS), then the entries, and the common knowledge line right after the entries",
    "once the story's live `understanding` row names its area, another area's entries left out (C3-6 AREAS).",
    "every live project entry with its `applies`, rank and `area` (a common entry printed as before), the common line",
    "two areas and no story -> the `areas:` line and both areas' entries, each labelled (L-420PKP);",
    "K8 the context holds the fenced knowledge block (C3-6 AREAS, L-420PKP:",
    "with no area in the project, the block as before, byte for byte),",
    "- AREAS (W-520PKP; L-420PKP): one project may hold several areas",
    "a stand variant stays an environment, never an area",
    "no `area` -> common, reaching every story",
    "Selection, in `applicable()` and `load()` only (no reader selects an area itself, P31)",
    "a key or field -> the story's area's live row, else the common one, else the default",
    "`load(story=None)` takes the story its caller names (a tool's own `--story`), else the launch env's `FACTORY_STORY`, else none (common)",
    "When any live row carries an area, `applicable` and `list` print first one line",
    "a project that writes no `area` prints no such line: every selection, value and byte is as before",
    "a key or field reads the story's area row only once the story's G1.P closed `answered` with that `understanding` row live (C3-1 `stop_closed`), before that or waived the common row",
    "still replaces the default or a `found`-ranked value, never hers: SUPERSEDE RIGHTS)",
    "- `get <key> [--area <name>]` -> value with its source",
    "--by <agent:role> [--area <name>]` -> a value row (with `--area`, that area's row, AREAS;",
    "[--link <path|url>] [--supersedes KN-<n>] [--area <name>]`.",
    "  - `stale <KN-n|key[.field]> --why <words> --source ... --by ... [--area <name>]` (L-418PKP; one verb with C3-1 `stale`)",
    "never an earlier row brought back",
    "and area (AREAS), each with `rank: person|found`, its `area` when it has one",
    "Areas (L-420PKP): a free agent working on two parts of one product",
    "Stale (L-418PKP): one appended stale row where a free agent would delete a note",
    "area selection errs toward delivery and key values toward the common one (AREAS)",
    "a public-site story whose performer writes `understanding` `area: traders` -> `false` until its G1.P closed `answered` with that row live",
    "K14 AREAS (L-420PKP)",
    "only KN-3 carries an area -> the line `areas: traders; story area: ...` all the same",
    "and `stand.py probe --story` of it with no launch env -> `t`",
    "the same story before G1.P closed, or with G1.P waived -> `a`",
    "a project with no `area` row -> the same output bytes as before areas, no `areas:` line",
    "K15 STALE (L-418PKP)",
    "`stale commands.test --area nosuch` (no live row at that level) -> refused, naming the levels that hold one",
    "K16 SUPERSEDE RIGHTS (L-418PKP)",
    "`stale <key>[.field] [--area <name>]` with no live row at that level -> refused, naming the levels that hold one",
    "SUPERSEDE RIGHTS (L-418PKP): a source ranked `person`",
    "-- over a `person` one refused, door \"ask the person (`ask.py ask --about knowledge:<id or key>`); meanwhile add what you found as its own entry",
    "an area key row read only after G1.P closed `answered`",
    "(K15, K16) | L-418PKP, RULES Identity and evidence, frame 2g precedence;",
    "  - areas (W-520PKP): one or none -> no `area` written, nothing selected or asked",
    "- deps: C3-1 (`record.load` for `understanding.area` and the header's `stop_closed`; `record.py check` reads `load()`: the cycle named, broken at call time), C3-2 (`rows.py`;",
    "This knowledge may be incomplete: `knowledge.py list` and `knowledge.py get <key>` read the rest.",
    "`knowledge.py set <key>` when a factory tool reads that key, else `knowledge.py add`; `--source found:<how>`",
    "`probes`, `critic_findings` (finding and round rows"
  ],
  "gone": [
    "with its `applies` and rank",
    "or `stale` of them -> refused, door",
    "for `passes`, `probes`, `reason_verdicts`, `outward_writes`, a gate on writers",
    "(K6) | frame 2a ONE writer, W-482XPQ;",
    "still replaces the value)",
    "- `get <key>` -> value",
    "`--supersedes` naming an unknown or already superseded id",
    "writer the case author at `tests`, the `reds` performer at `reds`",
    "- deps: C3-2 (`rows.py`;",
    "a `reds` performer launch",
    "`retire <KN-n"
  ]
},
"forge/specs/20261125-forge2-light-factory-spec.md": {
  "present": [
    "value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`, optional `area` (C3-6 AREAS).",
    "optional `area` (one name, the project's word; none = common; C3-6 AREAS), `seq`. A stale row (C3-6 `stale`): the entry id, or key, field and area, `why`, `source`, `by`, `seq`.",
    "(2) DELIVERY -- every live entry applying to a stage and to the story's area (common entries always, every area's when the story names none; C3-6 AREAS) reaches its context whole, with its link;",
    "(4) CHANGE -- a new word appends an entry or value with `supersedes`, or a stale row (C3-6 `stale`); the old stays",
    "the factory default, within a level; a key's story-area row over its common row once the story's G1.P closed `answered` with that `understanding` row live (C3-6 AREAS; L-420PKP); a found source never supersedes, stales or sets over a person's row (C3-6 SUPERSEDE RIGHTS)."
  ],
  "gone": [
    "optional `supersedes`. ENTRIES",
    "every live entry applying to a stage reaches its context whole",
    "an entry or value with `supersedes`; the old stays",
    "Precedence: the person's word > a found practice > the factory default."
  ]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
  "present": [
    "their `area` -- another area's left out once the story's live `understanding` row names its area, every area's shown labelled until then (C3-6 AREAS; L-420PKP) --, under the fence",
    "live entries with their `applies` and `area`; at a first `start` every area's, labelled",
    "AREAS (W-520PKP; C3-6 AREAS): where parts of the product keep their own accounts, rules, stands or environments",
    "topic `areas` `not_applicable` why `one area`",
    "Two or more areas found -> topic `areas` is one entry of the same batch",
    "then what the split means in plain words",
    "then whether the split is right; options `right`, `not right`",
    "every key `area` row staled with `stale <key> --area <name>`, C3-6, its value set common where it differs",
    "`one area` -> no live `area` row left (entries superseded, key rows staled), no `areas:` line",
    "counted in the ten as any entry. Nothing to ask -> one `notice`.",
    "| areas | repositories, deployment and environment files, role rosters, README",
    "| doc_language | -- | `doc_language` | never (A6) | -- | -- | A6 |",
    "K10 AREAS (W-520PKP)",
    "and the areas question (shown, explained, asked; none on one area, K10)",
    "a split she confirmed is covered by its live `answer:` entry, never asked again",
    "areas -> the project's own parts and words, none or one -> nothing written or asked (W-520PKP);",
    "on a fixture with two areas the split is shown, explained and asked once (W-520PKP)."
  ],
  "gone": [
    "live entries with their `applies`, under the fence",
    "live entries with their `applies`)",
    "Asking nothing known again and found rights not taken",
    "second onboarding -> nothing known asked;",
    "every `area` row superseded by a common one"
  ]
}
}
```

## 3. Readers

Files changed: the frame (2g; r1), part3 (C3-1, C3-2, C3-6), part3b (C4-1, C4-12). New: this spec. No readers list was attached to the brief; the search is the designer's, Grep over `dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`), forge/archive (history) and measure/runs, measure/seeded (outside READER_ROOTS).

- Pattern `spec-part3b?\.md` (-i, repo less those): 3 hits in 2 files -- forge/FACTORY.md 1 (a link anchor: unchanged, no heading edited), forge/worklist-rows.yaml 2 (file names: unchanged).
- r1, the frame: pattern `forge2-light-factory-spec\.md` (-i, Grep over the repo less forge/specs, forge/archive, measure/runs, measure/seeded, logs, forge/owner-words.yaml, forge/worklist.yaml; positive control the `spec-part3b?\.md` line above, same tool and filters, 3 hits in 2 files as r0 measured): 4 hits in 4 files -- README.md 1 (outside READER_ROOTS; the frame's path: unchanged), forge/FACTORY.md 1 (the frame named in the Lead's Russian text: unchanged, no heading edited), forge/refs.json 1 (refs.py's baseline row for the frame, `tokens: []`: unchanged, the g NEWs cite only resolving ids), forge/worklist-rows.yaml 1 line (feature sources: unchanged). Readers of frame 2g's form: C3-6 (changes in N1, k1-k14) and the launch-text spec's f1-f3 (frame OLDs outside 2g: unchanged, still one hit each after g1-g5, trail).
- Pattern `knowledge\.py|knowledge-keys|\bC3-6\b|\bC4-12\b|onboarding-topics` (-i, same scope): 3 hits in 2 files -- factory/data/craft-pages.yaml 1 (row `reason: onboarding: card C4-12`: unchanged, no page row changes; the onboarding page is unbuilt, its text is C4-12's), forge/FACTORY.md 2 (the OB.1 exit row: unchanged, OB.1 not edited; the agreement line W-494PKP: unchanged, the card gains a topic, its agreement record is the Lead's to note -> Q7). With `\bN6\b|supersede` added: 210 hits in 64 files; the extra in-scope hits are `N6` in forge/hooks and forge/tools of another meaning (t-2133 N6, t-2032 N6: unrelated) and `supersede` of forge's own stores and of two craft pages (common word): unchanged.
- Pattern `\bcases\b.{0,40}(writer|N6)|writer.{0,40}\bcases\b` (-i, same scope): 0 hits; positive control, same tool, glob and flags, `\bcases\b|area`: 146 hits in 35 files. No reader outside records states the cases writer: unchanged.
- Pattern `knowledge\.py|project knowledge` (-i, factory/): 4 hits -- factory/craft/red-analysis.md 2 (project entries for flaky policy and depth: unchanged, area selection is upstream), factory/data/assignments.yaml 2 (`product` and `onboard` rows: unchanged; launch-text spec's file).
- forge/FACTORY.md section 7 (the Lead's Russian text on knowledge): names no area and no way out of an entry (`stale`) -> Q7.
- Frame 2g (forge/specs, a record of this wave but the contract C3-6 cites): changes in N1 (g1-g5; ruling Q2 (a)). C3-5's `understanding` document (reads the `understanding` rows): names the story's area (u4); k1's G1.P condition holds either way.
- Records quoting the OLDs as their NEWs (forge/specs/20261212-free-path-card-edits-spec.md p, k, b pairs; reviews): landed history, unchanged. forge/specs/20261212-comparison-run-spec.md row 06 and cr-6 (moment: "after the areas round of L-420PKP is built"): unchanged, its observable matches K14.
- Built readers (unbuilt today, Glob `factory/**/*.{py,go}` 0 files): `knowledge.py` (C3-6: changes in N1's card text), `context.py` and `run_stage.py` (print `applicable`'s output: no change of their own), every key reader through `load()` (C4-4 `run_tests.py`, A9 `stand.py`, hooks, X5: no card change, the story's area comes through `load()`), `record.py` (C3-1 gate by launch kind and stage, n1-n6; `understanding.area`, u1; its `check` reads `load()` while `applicable()` and `load()` read `record.load`: the cycle named in C3-6 `deps:`, k14, review F10), X7 (C3-3: reads `knowledge_given` ids, which hold delivered entries only: unchanged), `ask.py` (C4-3: the `--about knowledge:<id or key>` door exists: unchanged), A10 (`source_must_be` per row: unchanged).
- refs.py (transitive: scans forge/specs/*.md, this spec and the NEW texts): every id in the NEWs resolves (DoD list); no heading of this spec has a `<Capital><digit>` form.
- Blind spots: transitive -- refs.py above, witness.py reads only E; a built path or name -- none (no factory code; `areas:` is a printed line, no file); a pinned VALUE -- the common line constant and K8's byte-equal common line: unchanged (the `--area` hint rides the `areas:` line, never the constant); C4-12's ten and OB.1 unchanged; the `gate_rules` ratchet unchanged (no gate row added); a short stem -- `N6` (other meanings above), `area` (common word, owes nothing); prose out of scope -- FACTORY.md section 7 (Q7), C3-5 (`for C3-5`, N3), the recon (record); stale base -- measured by the critic (review F9): `git rev-parse origin/main` -> `fatal: Needed a single revision` (no such ref in this clone); HEAD bf65d27d, the frame, part3, part3b and this spec unchanged since 60454a77 (`git diff --stat` empty); the Lead re-measures at landing (this role has no shell).

## 4. Forks (questions; the NEW texts carry the recommended option, the Lead rules before landing)

Ruled: Q1-Q8 all (a) by the Lead (rulings, "Knowledge-area spec ... Lead's rulings 12.12.2026"); r1 reopens none. The option texts below are r0's words; where they say `retire`, the r1 texts say `stale` (review F11), and Q6 (a) is read under the G1.P condition (review F2).

- Q1 Where a story's area comes from (L-420PKP's "the agent of a story reads its area plus the common entries"; no owner's word on it). (a) field `area` on the story's live `understanding` row, written by the performer that writes `understanding` (judged from the request and sources; the `areas:` line tells it the names), read by `applicable()` and `load()` through `record.load`; none -> every area's entries labelled, keys common. Recommended: judgment where the request is read (AR-2), no launch argument, the free path and the brief keep one function; costs the `for C3-1` clause (Q2). (b) `run_stage.py start --area <name>`, a record header field set by the session: the first context is already narrowed; costs C4-1 and C3-1 clauses outside K1 and an argument the free path lacks; on (b) k1, c2, b1 read "the record header's `area`". (c) no story area: every area's entries labelled in every context, the performer judges and writes `not_applicable` why `area <x>` for the rest (one X7 row per other-area entry per stage); keys stay project-wide, so W-520PKP's asked "keys and environments" are covered only by `stand` variant names; on (c) k1 drops the selection and `load()` sentences and K14 keeps labels only.
- Q2 The two clauses outside K1 (`for frame 2g`, `for C3-1`, section 1). (a) the Lead widens K1 by these clauses and this spec's r1 writes them as pairs. Recommended: no spec owns them in this wave (precedent: S1 widened for item 16). (b) the Lead opens one node for them, landing with N1. (c) no pairs, C3-6 alone states them: frame 2g goes stale and `understanding.area` has no schema home (RULES Continuity); not recommended.
- Q3 Supersede rights (L-418PKP). (a) a `person` source may supersede, retire or set over any row; a `found` source (`found:`, plain words) only over a `found` row; over a `person` row refused, door "ask the person (ask.py)", the finding added as its own entry, both delivered with rank. Recommended: keeps frame 2g precedence in writes as in reads; errs toward her word (P27); the door is in the performer's set. Cost: a stale value of hers stays applied until she answers. (b) any source over any row, rank deciding delivery only: cheapest, but code reads one key value, so a found row silently replaces hers. (c) found over person only when her row's link is unreadable: evidence-based, more machinery (code reads a link state).
- Q4 Retire scope (Fix the class). (a) entries and key value rows; a retired value reads as no row at its level (area -> common -> default). Recommended: every state a way out (RULES Identity); an area row needs a way back to common. (b) entries only (L-418PKP's letter): a key goes back to its default only by setting the default's value by hand, a row whose source misleads.
- Q5 The project's area list. (a) no key: the areas are the distinct `area` of live rows, printed on the `areas:` line; her confirmation is an answer entry (C4-12). Recommended: decision 9 (a key only where code reads it; no code needs the list). (b) a key `areas` (her confirmed list), an `--area` outside it flagged: a typo caught; costs a key row, a migration line, and a check on a project word (AR-1 risk).
- Q6 A key value across levels. (a) narrower first: the story's area's live row over the common one, the rights per row (Q3). Recommended: her common word was not about that area, and a person-only field's area row is hers anyway (A10). (b) rank first: her common row over a found area row; costs: a found area command never applies where she gave a common one.
- Q7 forge/FACTORY.md section 7 (the Lead's text). (a) the Lead adds two Russian lines in the landing round: areas (W-520PKP) and retire with the rights. Recommended (free-path F6 precedent). (b) unchanged; the cards alone carry it.
- Q8 A `cases` write with no launch env (L-419PKP). (a) accepted: the session and the agent-led path's one agent hold every role; residual: a launch stripping its own env, N6's named forged-env residual. Recommended: refusing leaves the agent-led path no writer of cases (a stage that cannot close, RULES Refusals and doors). (b) refused, the agent-led path writing cases by a flag of its own: a second road (P31); not recommended.

## 5. Small choices closed by the designer

- One area name per row (a list would need a second selection rule); names compared byte for byte.
- The `areas:` line only where a live row carries an area (review F4), so a project that writes no `area` pays 0 bytes; the `--area` hint rides that line, never the common line constant (its byte-equal keys untouched).
- r1: u1 ends its clause with a period (the review wrote a semicolon) since the text before it closes a sentence; g5 adds "once the story's G1.P closed `answered`" (F2's condition stated where the precedence lives) and cites L-420PKP where the review wrote Q6 (a fork id of this spec, no key a frame reader resolves); k14 adds the header's `stop_closed` to C3-6's C3-1 dependency (k1 reads it); n3 names the automator's fix round refused beside its performer launch (F1's class at `tests`).
- `load(story=None)` takes the caller's story, else `FACTORY_STORY` (the precedent of `set`'s answer source), else none (review F5); a reader with its own `--story` (A9 `stand.py probe`) passes it, so no key-reader card changes.
- Topic row `areas` with `ask: when_open` (a found split is open until she answers; no new enum value), class `team_agreement` (C4-3 `person_classes`), else `sources`; counted in the ten like any entry.
- The cases door names A32 L6's existing road (`findings` `returns: case`), no new road.
- A story-scope entry reaches its story whatever its area.
- K numbers continue each card (C3-6 K14-K16, C4-12 K10); passage names AREAS, STALE (K15), SUPERSEDE RIGHTS carry no card-id form (refs.py).

## 6. Reading trail

Read: the rulings file whole (K1-K3; S1-S4); W-520PKP's row in forge/owner-words.yaml (kind word, scope factory); forge/worklist.yaml rows L-417PKP (state done), L-418PKP, L-419PKP, L-420PKP (state open), L-421PKP (state done, its spec side landed); recon t-10152PKP whole; triage t-10201PKP whole; free-path blocks spec whole; comparison-run spec whole (form); factory/RULES.md whole; part3 C3-1 (lines on N6, K6, test, third question), C3-2 (Delivers, FREE PATH, keys, test), C3-6 whole; part3b C4-1 (Delivers, keys, test), C4-12 whole; frame section 1 variety walk and 2g; part4 A1 kinds (`cases` launch kind and its `fix_round` launch); C4-3 `person_classes` list (grep); forge/FACTORY.md section 7; td-1/witness.py; dispatch.py READER_ROOTS, RECORDS; critic.md readers lines.
Greps (counts): each OLD and anchor at HEAD, one hit each in its target file -- part3: n1, n2 (line of N6), n3 (K6), n4 (test), n5 (third question), c1, c2 (FREE PATH), c3, c4, c5 (keys), k1 anchor, k2, k3, k4, k5, k7, k8, k9, k10, k11, k12, k13 anchor; part3b: b1, b2, o1, o2, o3 anchor, o4, o5, o6, o7, o8; the free-path card-edits spec also holds c1-c4, k10, k12, b1, b2 (as its landed NEWs; records). `\bareas?\b|`area`|retire` (-i) in part3 0, part3b 1 (the risk topic's "Which areas hurt most"); control `supersede` (-i) part3 14, part3b 12. HEAD FAIL proxy: E's new `present` keys (AREAS, SUPERSEDE RIGHTS, `retire <KN-n`, K14-K16, K10 AREAS, the cases door) are absent at HEAD by the counts above. Readers greps: section 3.
Not run (no shell): the witness on a built tree and on HEAD, refs.py, `wc -c` of this file (`estimate, not verified`: about 36 KB), git.
r1 read: the review whole; the rulings' two knowledge-area sections and the C0-4 arms section (F4 seam); r0 whole; kn/apply.py (pair forms; prefixes n c k b o; inserts at column 0 unless extended); td-1/witness.py (E block after `## E. Acceptance keys`, `present` lower-cased, `gone` exact); frame 2g lines (KEYS, ENTRIES, four properties, ADOPTION); part3 C3-1 Delivers (schema line with `stop_closed`, the `cases` section writer line, N6), keys K6, K8, K15, test, third question; C3-6 Entries, ADOPTION, CLI and `deps:`; part4 A1's `cases` row (`grep -o '.{0,160}case author.{0,160}'`: "`cases` (stage `tests`, and at `report` ...; launched ... C4-1 `waiting`, `open`, `fix_round`, `at_stop`"); the launch-text spec's pairs t1-t9, m1-m6, f1-f3; forge/worklist.yaml row L-418PKP (state open; "retire" is its text, no command name); dispatch.py READER_ROOTS and RECORDS.
r1 greps (Grep, one hit each at HEAD unless said): frame -- g1 `value row: ... optional `supersedes`.`, g2 `optional `supersedes`, `seq`.`, g3, g4, g5 (count mode 1 line each; the Read of frame line 153-155 shows each once); part3 -- n6 OLD (-o, 1), u1 `` `requirements` take optional fields `from` `` (-o, 1), u2 `a project level word, accepted (A17);` (-o, 1), u3 `a word outside the rows: both accepted}` (-o, 1), k14 `- deps: C3-2 (`rows.py`;` (1, line of C3-6). New gone keys at HEAD: `a `reds` performer launch|`retire <KN-n|every `area` row superseded` 0 in the three files, positive control in the same call `optional `supersedes`\. ENTRIES` 1 (frame). No r1 OLD overlaps a launch-text OLD (t1-t9 in C3-2, m1-m6 in C4-1 and C4-5, f1-f3 in frame 1 and 2b, none in 2g, C3-1 schema, K8 or C3-6 `deps:`), so K2 stacking holds by text (the Lead's build measures it). HEAD FAIL: E's new present keys (K14 AREAS, K15 STALE, the g NEWs, `understanding` takes optional field `area`) are absent at HEAD by the r0 counts and the g OLDs above.
r1 not run (no shell): apply.py with g and u, the witness, refs.py, `wc -c` (`estimate, not verified`: the file about 58 KB, the Revision r1 block about 3 KB).
