# Spec: the one launcher's new arms -- the comparison spec's arms on the launcher card (L-428PKP; t-10200PKP r0)

Intent: forge/specs/20261212-comparison-run-spec.md section 1 (Needs: `for C0-4`) and section 2 (the arm table); the Lead's rulings forge/specs/20261212-page-specs-lead-rulings.md, "Comparison spec": Q2 (a) at least two fresh runs per arm, Q3 (a) one node on part2 C0-4 for the new arms, landing before C4-7 runs (one launcher, P31), Q4 (a) `factory-led` a chosen fallback arm on a proven launch, scored; owner's word W-526PKP (an action is written with when it runs). Seams: "Audit wave 2 seams" S1 (C0-4 is owned by no audit item), S2 (a need in another's passage is a `For the Lead` line, never a pair), S4. English ASCII, LF.

designer: this file (r0, t-10200PKP, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (a designer draft of a spec node; no card carry rows).

## Revision r0

- First draft. No mid-task message.

## 1. Scope, nodes, invariants, variety

Goal. Card C0-4 (part2) prepares, launches and scores the four new arms of the comparison spec's section 2 -- `free+pages+knowledge`, `free+factory`, `free+factory` with `skills: none`, `factory-led` -- through the one launcher `arm.py`, defined in ONE table (ARMS) with no second road; and turns C0-4's guard `never an arm on the agent-led path` so that a CHOSEN `factory-led` arm on a proven launch is scored, while the invariant the guard protects still holds. Kept unchanged: the `free`, `free+pages` (C2-7) and `factory` arms, K1-K7, every refusal and door of `prepare`, the seed fold, the price rules, the `launch --task` rows of the seeded sets.

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory; lands after the comparison spec's text (landed 12.12, t-10199PKP, audit fixes plan row 15) and before C4-7's runs):
- N1 card edits (builder, or the Lead). owns: forge/specs/20261125-forge2-light-factory-spec-part2.md, card C0-4 only (pairs a1-a10 of section 3).
- N2 witness (critic): /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <scratch root> forge/specs/20261212-c04-new-arms-spec.md`; expected PASS on a scratch tree with N1 applied, FAIL on HEAD.
- N3 the later code node (builder, after N1 and after the cards in a10's deps are built): owns C0-4's own `owns:` -- measure/tools/arm.py, measure/tools/score.py (absent at HEAD), forge/tests/test_score.py. Described by section 4's `test:` and `estimate:` lines only; no code here.

DoD (N1): each OLD of section 3 hits once in part2 before (`grep -cF`), each NEW once after; witness PASS over E on the landed tree; `python -B forge/tools/refs.py check` green (the NEW texts cite only: C0-2, C0-3, C0-5, C2-7, C3-1, C3-2, C3-6, C4-1, C4-7, C4-9, C4-13, C4-14, L-428PKP, P8, P13, P31; no `plan <n>` key, no line reference); `git diff --stat` shows only part2; no factory/ byte changed; the commit text read for Cyrillic.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13. The code tests are N3's (section 4).

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check:
- P31 one road: every arm, old and new, is one ARMS row of `arm.py`, prepared, launched and scored by it; the factory's own commands do the factory's work in a clone -- install (`factory install`, C4-14), the entry line (`register --write`, C4-13 ENTRY), the knowledge write (`knowledge.py set`, C3-6), the knowledge print (`context --free`, C3-2 FREE PATH), the agent-led start (`run_stage.py start --route none --follows story`, C4-1); arm.py re-implements none of them -> a2, a3; K8.
- The agent-led guard (C4-13): its invariant is "a scored run walked the path its arm names; a broken or unproven launch never scores as the factory". Kept: `factory-led` is prepared only on a PROVED launch with the factory arm's refusals; a `factory` run whose record is on route `none`, or a `factory-led` run whose record is not `none` following `story`, is unscored; in `mode: comparison` a not-PROVED launch is still `no_move` with `cause: host_launch`, unscored (C4-1, kept) -> a1, a5 (K12), a7.
- P8 no trace: every new step writes only the clone; the source's `git status` and HEAD are equal before and after `prepare`; a source holding the factory entry line refuses every arm -> a2, a5 (K9).
- P13: no pass and no outward permission from the operator, in any arm; a `passes` row in ANY record of the clone unscores the run (a `free+factory` agent may open a record of its own) -> a6.
- P7: one model per comparison (fingerprint `model`, kept).
- RULES Measurement and money: an unknown is never a fact -> `entry_line: unchecked: <why>` is never clean; `skills: none` with nothing to remove is refused, never a run that claims scenario 14 -> a5, a7.
- RULES Continuity ("every field read has a producer"): the frame's decision 10 (part 1: "written into knowledge before a comparison launch, the same for both arms, by C0-4 `arm.py prepare`") has no producer step in C0-4 at HEAD (Grep `knowledge` -i over part2: 0 hits; control: `compare` hits line 40) -> fixed in a2 (the node's own reach); its data producer (`project.yaml` `knowledge:`) -> Q3.
- RULES One action, one way: one reader per fact -- the knowledge bytes are cut from the one printer's output, never re-parsed per entry (Q4); the entry line is the one `register --print` prints.
- factory/RULES.md "Changing the factory": not touched (no factory/ byte).

Checks added or altered (owner, class): ARMS cells measured on the clone (data, code; shape and presence); cross-arm `compare` by the ARMS cells (data; xref); a no-package clone holding the package or the entry line refused (data; presence); `free+pages+knowledge` bytes equal to the paired C run's (data; xref, through `compare`'s `knowledge` field); `skills: none` with nothing to remove refused (data; presence); the record's route against the arm's `path` (data; xref); a `passes` row in any record of the clone (safety, P13; widened from comparison records); the guard turned (judgment of the Lead, Q4 (a), accepted by the owner's tier: her cancel stands open).

Direction of error. The guard's meaning narrows (an agent-led run becomes scorable), so an existing check takes a more consequential role. Every doubt errs toward NOT scoring and NOT claiming: a record on another route than the arm's -> unscored; a knowledge cut with no fence or two fences -> refused, never appended; a paired C run of another commit, task or package -> `compare` names the field; `skills: none` with no flow skill -> refused (a C run never stands in for NO FLOWS); a no-package clone that could not be checked for the entry line -> `unchecked`, never clean. Adversarial inputs: a source with the entry line committed (contamination toward A) -> every arm refused; a package folder tracked in the source -> a `free` clone holds it -> refused; a knowledge entry whose value holds the fence line -> two fences -> refused; `--knowledge-from` naming a C run of another source commit -> refused naming `commit`; a skill the install placed outside the package (a harness's skill place) -> the removal follows it, a name left anywhere -> refused; a `free+factory` agent that opens a live record and writes a pass row through `ask.py` -> unscored (a6); a `factory` start that silently went agent-led -> its record on route `none` -> unscored.

Variety walk (frame section 1). Axes 1-7, 9-13: variety: none -- a forge measuring tool on the forge's measuring projects; every axis is held fixed per comparison by the fingerprint and is the same for every arm. Axis 8 (harness): the new arms read the harness only through the project's launch rows (`project.yaml`) and the source's profile (C4-13: `entry_place`; C4-14: where the install puts a skill); arm.py names no harness. A profile with no `entry_place` or `entry_place: unknown` -> `free+factory` refused with a door (never a silent default); a project with no stand row for a new arm -> the ARMS row's `stand_as` arm's row, named in the run row (a data default, AR-1).

project differs: the paths, forms and lists this node fixes -- the ARMS table, the fingerprint fields, `knowledge.md` in the run folder -> n/a -- forge-internal (a forge measuring tool, not the package); where a project holds its own way: the entry place and the skill places -> the source's profile and install output (the performer's road, C4-13, C4-14); the stand row per arm -> `project.yaml` with the `stand_as` default; the project's knowledge -> `project.yaml` `knowledge:` rows (Q3).
free agent: the node measures exactly the question RULES asks ("would the factory do this worse than a free agent with the same rights and tools"): `free` is the control arm of every pair; `free+factory` asks it on a free request with no stages, and `skills: none` asks it with the flows taken away. It gives an agent outside a flow nothing itself; it lets C4-7 prove what the factory gives one.

Contradictions in the brief and premises measured:
- "turns the agent-led guard ... a row of `forge/tests/test_score.py`": no such row exists (Grep `agent-led|agent_led|route none` -i over test_score.py: 0 hits; control `def test_` in the same call: 26 hits) and `measure/tools/score.py` is absent (Glob `measure/tools/*.py`: arm.py, chat_gateway.py, price.py, seeded.py). The guard is card text only; N3 writes its row.
- `arm.py` at HEAD has no `prepare` (its subcommands: `launch`, `compare`, `collect`; Read). The new arms ride C0-4's unbuilt `prepare`; N3 builds on it (section 4 estimate).
- Frame decision 10 puts the knowledge write in C0-4 `prepare`; C0-4 says nothing of knowledge (above) -> fixed in a2. Without it the KNOWLEDGE comparison would compare empty knowledge on both sides.
- "every flow skill removed": no card ships a flow skill; the package's `skills/` holds `collect` alone (part 1 layout row "`skills/` (C4-9)"; Grep `factory/skills/[a-z-]+` over forge/ less archive: `collect` only) while FACTORY.md section 2 says a person starts a flow by its skill -> Q1.
- C0-4 calls install's printed `follow` line "the arm's entry line"; C4-13 ENTRY's entry line is another thing (the line ending `(light-factory entry)` in the entry place) -> a9 renames the first.
- C4-1 lists the agent-led path's causes (no route row, no PROVED launch, a missing capability) and no CHOSEN cause on a proven launch: `estimate, not verified` whether `start --route none --follows story` is accepted on a PROVED launch -> Q6; K12 catches either outcome.
- "witness on a scratch build PASS and on HEAD FAIL reported": this role has no shell -> not run (final message).

## 2. The arms table (ARMS), as pair a2 writes it into the launcher card

One row per arm, in `arm.py` alone. Cells are the values the fingerprint must show, measured on the clone; `compare` of two ARMS rows lets differ exactly the fields whose cells differ.

| arm | prompt | package | entry_line | skills | knowledge | path | stand_as |
|---|---|---|---|---|---|---|---|
| `free` | `free` (C0-5's) | none | none | n/a | none | free | -- |
| `free+pages` | `free+pages` (C2-7) | none | none | n/a | none | free | `free` |
| `free+pages+knowledge` | `free+pages+knowledge` | none | none | n/a | given | free | `free` |
| `free+factory` | `free` (C0-5's) | installed | placed | kept | given | free | `free` |
| `free+factory`, `skills: none` | `free` (C0-5's) | installed | placed | none | given | free | `free` |
| `factory` | `launcher` | installed | none | kept | given | launcher | -- |
| `factory-led` | `brief` | installed | none | kept | given | led | `factory` |

Read off: `free` vs `free+factory` may differ in `package`, `entry_line`, `skills`, `knowledge` (prompt and path equal); `free+factory` vs `free+pages+knowledge` may differ in `prompt`, `package`, `entry_line`, `skills` -- `knowledge` must be equal, which is the byte-equality check of C4-7 K6; `free+factory` vs `factory`: `knowledge` and `package` equal (the same knowledge and package for both, decision 10).

## 3. Card edits

OLD verbatim inside one line of part2 C0-4; NEW replaces it; the rest byte-identical. Each OLD hits once at HEAD (trail). a2, a3 and a4 start one character inside a code span (their OLD and NEW begin after its opening backtick, which stays in the card).

a1 C0-4 Delivers (the guard). OLD ``never an arm on the agent-led path (C4-13; a row of `forge/tests/test_score.py`)`` NEW ``never an arm on the agent-led path taken because the launch is not PROVED (C4-13; a row of `forge/tests/test_score.py`): a scored run walks the path its arm names, so a broken or unproven launch never scores as the factory; the chosen fallback arm `factory-led` (ARMS below; forge/specs/20261212-page-specs-lead-rulings.md, Comparison spec, Q4 (a)) walks the agent-led path on a launch the probe proves, under the same refusals as a factory arm``

a2 C0-4 Delivers (end of the line). OLD ``measure/tools/score.py`: cells, table rows, `passes` count, `compare`.`` NEW ``measure/tools/score.py`: cells, table rows, `passes` count, `compare`. ARMS (forge/specs/20261212-comparison-run-spec.md section 2; L-428PKP; one launcher, P31): every arm is one row of one table in `arm.py`, the only place an arm is defined, with its cells `prompt`, `package`, `entry_line`, `skills`, `knowledge`, `path` and `stand_as` (the arm whose `project.yaml` stand row runs when the project names none for this arm, named in the run row); seven rows: `free` (C0-5's prompt; no package; no entry line; path `free`); `free+pages` (C2-7); `free+pages+knowledge` (`free+pages` and, appended after the pages, the knowledge block of a paired `free+factory` run, byte-equal: `prepare --knowledge-from <that run's folder>`); `free+factory` (C0-5's prompt in a clone given a factory arm's byte copy and install above, no PROVED launch asked since the arm launches no stage (C3-2 FREE PATH), then the factory entry line placed in the clone by the installed package's own `register --write` for the profile's entry place (C4-13 ENTRY); launched by the `free` launch row; the operator calls no `run_stage.py`); `free+factory` with `skills: none` (as `free+factory`, then every skill of the installed package whose name is not on the row's keep list, `collect` (C4-9), removed from the package and from any place the install put it, the names in `skills_removed`); `factory`; `factory-led` (prepared as `factory`; `launch` runs the `factory` launch row's `run_stage.py start` with `--route none --follows story` (C4-1), which sets the mode as for `factory` and launches nothing, then one session of the `free` launch row whose task is the brief `start` printed). KNOWLEDGE WRITE (part 1, decision 10): for every arm carrying the package, `prepare` writes the `knowledge:` rows of `project.yaml` (the measuring card's roots, never findings) into the clone by the installed package's own `knowledge.py set` (C3-6), then runs the clone's `context --free` (C3-2 FREE PATH) once, keeps the knowledge block it printed, cut at the printer's own fence lines (arm.py reads no entry), as `knowledge.md` in the run folder, and its sha256 as the fingerprint's `knowledge`. A source holding the factory entry line refuses every arm; a clone of an arm with no package that holds the package folder or the entry line (the line the source's installed `register --print` prints) is refused before launch, never scored.``

a3 C0-4 Fingerprint. OLD ``variant` (the measuring variants, A30). Comparable iff all equal; `compare` refuses otherwise, naming the field.`` NEW ``variant` (the measuring variants, A30); the ARMS cells, each measured on the clone and never copied from the table: `package` (sha256 of the installed package tree, or `none`), `entry_line` (sha256 of the placed factory entry line, `none`, or `unchecked: <why>`), `skills` (`n/a | kept | none`), `knowledge` (sha256 of the knowledge block, or `none`), `path` (`free | launcher | led`); a `launch --task` row of the seeded sets keeps its fingerprint as it is. Comparable iff all equal; `compare` refuses otherwise, naming the field; two rows of two ARMS arms are comparable iff equal in every field but those whose ARMS cells differ between the two arms (so `free+factory` against `free+pages+knowledge` holds `knowledge` equal: the byte-equality check); no `--allow` widens that.``

a4 C0-4 Run row. OLD ``human_count`, `passes`, `status` (`measured | unmeasured: <why>`);`` NEW ``human_count`, `passes`, `status` (`measured | unmeasured: <why>`); ARMS fields `skills_removed` (the removed skill names, or `[]`), `records` (per record found in the clone at `collect`: its route, `follows` and `mode`), `stand_as` (when the project names no stand row for the arm);``

a5 C0-4 keys (end of K7). OLD ``a patch that does not apply -> refused, no clone left.`` NEW ``a patch that does not apply -> refused, no clone left. K8 ARMS: `prepare --dry-run` of each of the seven rows prints its cells, no network; a cross-arm `compare` lets differ exactly the fields whose cells differ and names any other; K9 a clone of an arm with no package holds no package folder and no factory entry line (checked on the clone; `unchecked: <why>` is never clean); the source's `git status` and HEAD are equal before and after every `prepare`; K10 `free+factory`: the package tree-equal to the source's installed one, the entry line once in the clone's entry place and nowhere in the source, the knowledge block's sha256 in the row; with `skills: none`: no removed name left anywhere in the clone, `collect` kept, `skills_removed` not empty; K11 `free+pages+knowledge`: the appended bytes' sha256 equals the paired `free+factory` row's `knowledge` (`compare` names `knowledge` otherwise); K12 `factory-led` is refused with no PROVED launch as `factory` is, and its record is on route `none` with `follows: story`; a `factory` record on route `none`, or a `factory-led` record on any other route -> unscored, named.``

a6 C0-4 edges (the pass rule). OLD ``a `passes` row in a comparison record -> run unscored, named (a launching model's pass never counts, P13)`` NEW ``a `passes` row in any record of the run's clone -> run unscored, named (a launching model's pass never counts, P13; a `free+factory` agent may open a record itself, whose `mode` is the one `record.py init` gives it, ARMS)``

a7 C0-4 edges (end of the line). OLD ``factory arm before `record.py` exists (C3-1, part 3) -> `launch` refuses it naming the card (part 1 section 6).`` NEW ``factory arm before `record.py` exists (C3-1, part 3) -> `launch` refuses it naming the card (part 1 section 6). ARMS: `skills: none` on a package whose skills are all on the keep list -> refused, door "no flow skill to remove: record NO FLOWS as `not run: no flow skill shipped`" (a `free+factory` run never stands in for it); a removed skill name still found in the clone -> refused, no clone left; `free+pages+knowledge` with no paired `free+factory` run folder, or one whose fingerprint differs in a field outside the two arms' differing cells -> refused naming the field; the clone's `context --free` output with no knowledge fence, or more than one -> refused naming it (bytes of an unknown cut are never appended); `project.yaml` with no `knowledge` key for an arm carrying the package -> refused, door "write `knowledge:` in project.yaml (the measuring card's rows, or `[]`)"; `[]` -> nothing written, the empty block's sha256 recorded; `register --write` failing, or the profile's `entry_place` absent or `unknown` -> `free+factory` refused, door "run the profile step of START.md in the source project, then `prepare` again"; a `free+factory` agent that starts a flow itself -> scored as it ran, its records in `records`, never rerun for it; a project with no stand row for a new arm -> the row's `stand_as` arm's row, named, never a silent default.``

a8 C0-4 test. OLD ``compare refuses | this card; judgment battery | this card's edges.`` NEW ``compare refuses | this card; judgment battery | this card's edges; ARMS {seven rows' dry-run cells; a cross-arm compare lets differ only the differing cells, an unequal `knowledge` named; a no-package clone holding the package folder or the entry line -> refused; a source holding the entry line -> refused for every arm; `skills: none` with nothing to remove -> refused, a removed name left -> refused; `factory-led` with no PROVED launch -> refused; a `factory` record on route `none` -> unscored; a `passes` row in a record the agent opened -> unscored; a seeded `launch --task` row's fingerprint unchanged} | forge/specs/20261212-c04-new-arms-spec.md; fixture command rows, never a harness.``

a9 C0-4 Delivers (a name). OLD ``its printed `follow` line is the arm's entry line`` NEW ``its printed `follow` line is the arm's follow line (the sentence a person says in chat; not the factory entry line of C4-13 ENTRY, which only `free+factory` places, ARMS)``

a10 C0-4 deps. OLD ``- deps: C0-2, C0-3; F7, F21.`` NEW ``- deps: C0-2, C0-3; F7, F21; ARMS past `free+pages` (L-428PKP): C3-2 FREE PATH (`context --free`), C3-6 (`knowledge.py set`), C4-1 (route `none` with `--follows`), C4-9 (`collect`, the kept skill), C4-13 ENTRY (`register --write`, `register --print`), C4-14 (install); built after those cards and before C4-7's runs.``

For the Lead (outside C0-4; S2 form, each a need with its executor):
- `for C4-1` (part3b; C4-1's owner): one clause letting its caller name the agent-led path itself (`start --route none --follows <route>` on a PROVED launch, the `decisions` row's reason `chosen by the caller`) -- Q6.
- `for C0-2 and C0-3` (measure/mybooks/project.yaml; measure/ao3-wrapper/project.yaml, not yet built): a `knowledge:` key, the measuring card's rows (test places, commands, stand), before C4-7's runs -- Q3.
- `for item 15` (part3b C4-7 K6): "equal in every field but the arm's prompt and package" -> "equal in every field but those C0-4's ARMS cells let differ" -- Q7.
- the actions table of forge/specs/20261212-audit-fixes-plan.md row 15: L-428PKP's code node N3 lands before cr-1 (the comparison spec's moment line already says "and L-428PKP's arms built"; no new action).

## E. Acceptance keys

td-1/witness.py: `present` case-insensitive, `gone` exact. Kept texts are keyed `present` too (the seed fold, K7, the `free` arm's `passes: n/a`).

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part2.md": {
  "present": [
    "never an arm on the agent-led path taken because the launch is not PROVED (C4-13; a row of `forge/tests/test_score.py`)",
    "a scored run walks the path its arm names, so a broken or unproven launch never scores as the factory",
    "the chosen fallback arm `factory-led` (ARMS below; forge/specs/20261212-page-specs-lead-rulings.md, Comparison spec, Q4 (a))",
    "ARMS (forge/specs/20261212-comparison-run-spec.md section 2; L-428PKP; one launcher, P31): every arm is one row of one table in `arm.py`",
    "`free+pages+knowledge` (`free+pages` and, appended after the pages, the knowledge block of a paired `free+factory` run, byte-equal",
    "the factory entry line placed in the clone by the installed package's own `register --write` for the profile's entry place (C4-13 ENTRY)",
    "every skill of the installed package whose name is not on the row's keep list, `collect` (C4-9), removed",
    "`launch` runs the `factory` launch row's `run_stage.py start` with `--route none --follows story` (C4-1)",
    "KNOWLEDGE WRITE (part 1, decision 10)",
    "by the installed package's own `knowledge.py set` (C3-6), then runs the clone's `context --free` (C3-2 FREE PATH) once",
    "A source holding the factory entry line refuses every arm",
    "`entry_line` (sha256 of the placed factory entry line, `none`, or `unchecked: <why>`)",
    "a `launch --task` row of the seeded sets keeps its fingerprint as it is",
    "two rows of two ARMS arms are comparable iff equal in every field but those whose ARMS cells differ between the two arms",
    "ARMS fields `skills_removed` (the removed skill names, or `[]`), `records`",
    "K8 ARMS: `prepare --dry-run` of each of the seven rows prints its cells, no network",
    "K11 `free+pages+knowledge`: the appended bytes' sha256 equals the paired `free+factory` row's `knowledge`",
    "K12 `factory-led` is refused with no PROVED launch as `factory` is",
    "a `passes` row in any record of the run's clone -> run unscored, named",
    "`skills: none` on a package whose skills are all on the keep list -> refused, door \"no flow skill to remove",
    "`project.yaml` with no `knowledge` key for an arm carrying the package -> refused",
    "ARMS {seven rows' dry-run cells;",
    "its printed `follow` line is the arm's follow line (the sentence a person says in chat; not the factory entry line of C4-13 ENTRY",
    "- deps: C0-2, C0-3; F7, F21; ARMS past `free+pages` (L-428PKP): C3-2 FREE PATH",
    "K7 `prepare --seed`",
    "free arm (no record) -> `passes: n/a -- no record`, never 0"
  ],
  "gone": [
    "never an arm on the agent-led path (C4-13;",
    "a `passes` row in a comparison record -> run unscored",
    "its printed `follow` line is the arm's entry line"
  ]
}
}
```

## 4. The later code node: test and estimate lines

N3 owns C0-4's owns (measure/tools/arm.py, measure/tools/score.py, forge/tests/test_score.py), lands after C0-4's `prepare` exists and after the cards of a10's deps. Tests run fixture command rows and fixture packages (a fake `factory` executable printing install, `register`, `knowledge.py set` and `context --free` lines), never a harness or a stand (C0-4 edge).

test: (strongest first; N3 writes them top-down until its test lines reach its code lines)
- the guard: a `factory` record on route `none` -> unscored, named; a `factory-led` record on route `story` or with no `follows` -> unscored; `factory-led` prepare with `launch` not PROVED -> refused with the factory door | C0-4 a1, a5 K12; C4-13.
- P13: a `passes` row in a live record a `free+factory` agent opened -> run unscored | a6; P13.
- byte-equality: `free+pages+knowledge` from a paired C run -> appended sha256 equals the C row's `knowledge`, `compare` comparable; one byte changed in `knowledge.md` -> `compare` names `knowledge`; a C run of another commit -> refused naming `commit` | a3, a5 K11, a7.
- contamination: a source holding the entry line -> every arm refused; a `free` clone holding the package folder (tracked in the source) -> refused; source `git status` and HEAD equal before and after each prepare | a2, a5 K9; P8.
- the cut: `context --free` output with no fence, or two (an entry holding the fence line) -> refused naming it | a7.
- `skills: none`: a fixture package with `collect` and one flow skill (also copied to a harness skill place) -> both copies gone, `collect` kept, `skills_removed` = that name; a package with `collect` alone -> refused with its door | a5 K10, a7; Q1.
- cross-arm compare table: per pair of the seven rows, the fields let differ are exactly the differing cells (one table-driven test, expected from section 2, never from code output, P20); an `--allow` beyond them refused | a3, a5 K8.
- seeded rows kept: a `launch --task` row's fingerprint byte-equal to its HEAD form; forge/tests/test_seeded.py green | a3; seeded.py's `arm.compare` reuse.
- defaults: no `knowledge` key -> refused; `knowledge: []` -> empty block's sha256; no stand row for a new arm -> `stand_as` named | a7.
estimate: arm.py +300 to +400 lines over C0-4's `prepare` (itself unbuilt: arm.py at HEAD has `launch`, `compare`, `collect` only, 551 lines by Read), of which ARMS table and cross-arm compare about 60, knowledge write and cut about 70, entry and contamination checks about 70, skills removal about 50, `factory-led` launch and record check about 60 -- `estimate, not verified`; forge/tests/test_score.py +200 to +300 lines with the fixture package. If N3 does not fit its ceiling: `decomposable: ARMS table + compare + fingerprint | package arms (knowledge, entry, skills) | factory-led + record checks`, disjoint by function, one file each in turn.

## 5. Readers

File changed: forge/specs/20261125-forge2-light-factory-spec-part2.md (C0-4 only). Files the later N3 changes: measure/tools/arm.py, measure/tools/score.py (new), forge/tests/test_score.py. New: this spec, `knowledge.md` per run folder (built by N3). No readers list was attached to the brief; the searches are the designer's, Grep over `dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`), glob `{forge/*.md,forge/*.json,forge/*.yaml,forge/tools/**,forge/hooks/**,forge/tests/**,factory/**,.claude/**,measure/tools/**,.github/**,CLAUDE.md,AGENTS.md}`, -i.

- `spec-part2\.md`: 21 hits in 5 files; less RECORDS (owner-words 4, worklist 14): forge/refs.json 1 (a row naming the file: unchanged, no line reference added; refs.py check in the DoD); forge/tests/test_refs.py 1 (a fixture name `x-spec-part2.md`, not this file: unchanged); forge/worklist-rows.yaml 1 (a feature's source path: unchanged).
- `\bC0-4\b`: 27 hits in 10 files; less RECORDS (owner-words 3, worklist 5): measure/tools/arm.py 6 (header, TRACE, drop_money, fingerprint: changes in N3; the seeded `launch --task` fingerprint kept, a3); measure/tools/seeded.py 3 (and its `arm.compare` reuse call: unchanged -- the ARMS rule applies only to two ARMS rows, seeded arms are `new`, `old`, `bare` (measure/seeded/arms.yaml), no name shared); measure/tools/chat_gateway.py 1, forge/tests/test_chat_gateway.py 1 (card tag: unchanged); forge/tests/test_score.py 2 (changes in N3); forge/tests/test_seeded.py 4 (unchanged, must stay green: N3's test line); forge/tests/fixtures/harness.py 1 (unchanged; N3 adds its own fixtures); forge/mechanisms.json 1 (arm.py row "one launcher for every arm": unchanged, still true).
- `fingerprint`: 57 hits in 8 files; less RECORDS (owner-words 3, worklist 2): arm.py 17 (N3), seeded.py 18 and test_seeded.py 14 (unchanged: seeded fingerprints kept), test_score.py 1 (a RUN fixture: unchanged), mechanisms.json 1 (unchanged), forge/COORDINATOR.md 1 (the release fingerprint, another meaning: unchanged).
- `never an arm|agent-led path`: 15 hits in 3 files; less RECORDS: factory/RULES.md 2 (Writing factory code, the agent-led line "the agent-led path of the chosen flow ... never a free request": unchanged; `factory-led` walks exactly that path).
- `free\+factory|free\+pages|factory-led|skills: none`: 1 hit in 1 file, forge/worklist.yaml (a record) -> 0 in scope; positive control: the `\bC0-4\b` search above, same tool, glob and flags, 27 hits.
- Records read as readers (forge/specs, not scanned by scope): part3b C4-7 m1, m3 name the four arms by the names ARMS uses (unchanged, consistent); C4-7 K6 "equal in every field but the arm's prompt and package" -> `for item 15` line (Q7); part3b C4-13 "unscored by C0-4, HP-1c" and C4-14 "`arm.py prepare` installs into the clone first": unchanged, ARMS uses both; part2b C2-7 "comparable with C0-5 in every fingerprint field but the prompt": unchanged, ARMS lets `free`/`free+pages` differ in `prompt` alone; part1 decision 10: now carried (a2); C0-5: unchanged; the comparison spec section 2: the table here is its arms, unchanged.
- forge/FACTORY.md (in scope, Russian): its agent-led lines (section 2 table and paragraph; section 8 line "only when the launch cannot be confirmed") describe the live product: unchanged -- `factory-led` is a measuring arm, not a product path; Q6 names the C4-1 clause it needs. Its free-path run line (the comparison's runs, at least two fresh per arm): unchanged.
- Blind spots: transitive -- seeded.py calls `arm.compare` (a8's seeded row, N3's test), refs.py scans forge/specs (DoD), witness.py reads only E; a built path or name -- `knowledge.md` in the run folder, 0 readers today (new), `ARMS` a passage name in capitals with no card-id form; a pinned VALUE -- none changed (K1-K7 kept, `present` keys pin K7 and the `free` arm's `passes: n/a`); a short stem -- `ARMS` as a word: Grep `\bARMS\b` (case-sensitive) is not run here, `estimate, not verified`, the critic greps it; prose out of scope -- the audit report and plan: records; stale base -- `base <sha8> is origin/main`: environment check is outside this role's tools -- a tier with Bash is needed.

## 6. Forks (questions; the NEW texts carry the recommended option; the Lead rules before landing)

- Q1 `skills: none` when the package ships no flow skill (today: `collect` alone). (a) `prepare` refuses, door "record NO FLOWS as `not run: no flow skill shipped`"; NO FLOWS (cr-3) waits for a flow skill. Recommended: errs toward not claiming scenario 14. (b) run it; `skills_removed: []` and `result.md` names "equal to `free+factory`": cheap, measures nothing new. (c) read "flow skill" wider -- also remove the route rows or START.md's flow text: changes bytes the pointer and `context --free` print, so it is no longer the same C arm; not recommended. On (b) a7's first clause and K10's "not empty" go.
- Q2 the `mode` of a record a `free+factory` agent opens itself. (a) the record keeps the mode `record.py init` gives it; the run row is `mode: comparison`; a `passes` row in ANY record of the clone unscores the run (a6); the operator never grants a pass or outward permission (C0-4, kept); the clone has no `origin` (P8). Recommended: no factory change, P13 held by one widened rule. (b) `for C3-1/C4-1`: a factory node letting `arm.py` mark a clone so a launch-free `init` writes `comparison`: a second road for the mode, carried in every live package. On (b) a6 stays as HEAD.
- Q3 producer of the knowledge rows (decision 10's "roots from the measuring card"). (a) `for C0-2 and C0-3`: a `knowledge:` key in each `project.yaml` (test places, commands, stand), written by the Lead or the cards' owners before C4-7's runs. Recommended: one producer with owns, data not code. (b) `arm.py` derives knowledge from `project.yaml`'s existing fields (stand, env): a hidden mapping, a second meaning of those fields; not recommended.
- Q4 the knowledge bytes `free+pages+knowledge` appends. (a) the block `context --free` printed in the prepared C clone, cut at the printer's own fence lines (arm.py reads no entry; no fence or two -> refused). Recommended: the bytes the C agent is offered, C4-7 m1's wording. (b) `knowledge.py applicable` stdout (the one function behind the block): no cut, but not the bytes C printed; C4-7 m1 and K6 would need rewording.
- Q5 how `factory-led` starts. (a) `arm.py launch` runs the `factory` launch row's `run_stage.py start --route none --follows story` (mode set as for `factory`), then one `free`-row session with the brief as its task. Recommended: one road for the mode. (b) the session gets C0-5's prompt plus "use the story flow" and runs `start` itself, closer to audit scenario 02's "skill invoked", but the mode then reaches `init` through the agent's own call: a second road; not recommended.
- Q6 C4-1 names no chosen cause for the agent-led path on a PROVED launch. (a) `for C4-1`: one clause by its owner (the caller's `--route none --follows <route>` is taken as written, `decisions` reason `chosen by the caller`), before cr-5. Recommended. (b) no edit; `factory-led` runs and, if `start` refuses or takes the standard route, K12 unscores it and matrix row 02 stays `not run: C4-1 takes no chosen agent-led path`.
- Q7 C4-7 K6 wording. (a) `for item 15`: "but those C0-4's ARMS cells let differ". Recommended: K6 read literally forbids the `entry_line`, `skills` and `knowledge` differences ARMS allows for `free` against `free+factory`. (b) unchanged, K6 read as a summary of ARMS.

## 7. Small choices closed by the designer

- ARMS is a table in `arm.py`, not project data: the arms are the same for every project; what a project varies rides `project.yaml` (`stand_as`, `knowledge`).
- `free+factory` asks no PROVED launch: it launches no stage, and a free request needs no `run_stage.py` (C3-2 FREE PATH); asking it would drop the harnesses where the free path works. It still needs the profile's entry place (a7's door).
- The entry line stays as `register --write` leaves it (not folded into HEAD as a seed is): a person's tree after `write` looks so; no second writer of her entry place.
- `factory` and `factory-led` clones get no entry line: C4-7's K1 `factory` rows stay comparable.
- `knowledge` is measured for every package arm by the same `context --free` call, so `free+factory` against `factory` also proves the same knowledge was written (decision 10, "the same for both arms").
- `skills: none` is its own ARMS row (a compare key) while its run row keeps `arm: free+factory` and `skills: none`, as C4-7 m1 words it.
- New fingerprint names `package`, `entry_line`, `skills`, `knowledge`, `path` share no name with the seeded fingerprint's (`mode`, `model`, `harness`, `launch`, `tree`, `task`, `rules_bundle`, `effort`; arm.py `fingerprint`, Read).
- No heading of this file carries a card-id form (refs.py).

## 8. Reading trail

Read: the comparison spec (whole); part2 lines 1-60 (C0-2, C0-3, C0-4, C0-5); measure/tools/arm.py (whole); rulings "Common rulings" head, "Audit wave 2 seams", "Comparison spec" and the next two sections; td-1/witness.py; factory/RULES.md sections Measurement through Changing the factory; measure/mybooks/project.yaml.
Grep windows (no whole read): part3b C4-1 (agent-led causes, `--route none`, comparison `no_move`), C4-5 portability key, C4-7 (m1, m3, project differs), C4-9 owns, C4-13 ENTRY and K12, C4-14 output and `mode: comparison` edge; part3 C3-2 FREE PATH (`context --free` prints the knowledge block under the pointer's fence); part1 decision 10 and the record header `mode` ("set at init by the launcher"); part2b C2-7 Delivers; the audit section 8 row 14; FACTORY.md agent-led and free-path lines; dispatch.py READER_ROOTS, RECORDS; critic.md readers lines; audit fixes plan row 15.
Greps (counts at HEAD, part2): a1 OLD 1 (line of C0-4 Delivers), a2 1, a3 1, a4 1, a5 1, a6 1, a7 1, a8 1, a9 1, a10 1 (each one `-o` hit on one line; the a1 text also hits once in forge/specs/reviews/20261212-comparison-run-review.md, another file). `knowledge` -i in part2: 0. test_score.py `agent-led|agent_led|route none`: 0 (control `def test_`: 26). `factory/skills/[a-z-]+` over forge/ less archive: `collect` (and `qa-story` in a 12.03 legacy report). `### S11-1` heading in forge/specs: 0 (so the NEWs do not cite S11-1). Readers greps: section 5.
Not run (no shell): witness, refs.py, `grep -cF`, `wc -c`, git.
