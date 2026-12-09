# Parallel sessions: session-unique W/D/L and t- ids -- designer draft t-9714, cut r3 (t-9731)

status 09.12.2026: applied in code and rules (L-89 done at 7fbab35: ids N1, N2, N4, N5 as L-163JGZ); archived as history. The line below is the r3 status as written.
status: draft r3 for Lead acceptance; nothing here is applied. A resubmission cut to the ids half by D-43 (W-390); the critic re-reviews the cut. Q1 is ruled by the owner (W-390); Q4-Q5 by the Lead, as recommended; Q6 is L-158. Q8-Q10 ruled by the Lead (5b). Every card is written for the ruled or recommended options.
designer: resubmission t-9714 (r3 by t-9731; r2 at e1c8712 re-reviewed by critic t-9729)
manifest-skip: factory/ -- the draft touches no factory path; manifest-skip: exam zone (measure/seeded, measure/runs) -- non-goal of the brief, read only.
source: L-89 (W-276), W-390, L-143, B14 (spec part5, F109); D-43 (`forge/specs/reviews/20261208-architect-queue.md`, section L-89); verdicts `forge/specs/reviews/20261208-parallel-sessions-ids-review.md` (t-9718) and `forge/specs/reviews/20261208-parallel-sessions-ids-rereview.md` (t-9729).
seam: the landing of a neighbour's records is `forge/specs/20261208-parallel-sessions-landing-draft.md` (another designer; absent from the tree when this was written, Glob `forge/specs/20261208-parallel-sessions-*` -> this file only). This draft writes the id grammar, its issuers and its readers only; the landing draft writes the store merge function, the merge driver, `.gitattributes`, the session start driver line and foreign_write rule (c). Neither copies the other; shared files and their order: Q9.

## Revision r3

- D-43 -> the draft is cut to the ids half: N1, N2, N4 with its id text only, N5 -> whole file (section 1 changes, so a full rewrite).
- Left: N3 (join), N6 (merge hand forms refused), invariants I2 and I7, the `take`/`both` path listing, the join steps, the tool's `-s ours` merge, N4's Parallel writers line, its WHERE pointer and its rule-cut clause, forks Q2, Q3, Q7, the F7 road and Q7 rulings, SC4, SC6, SC7, the join and merge adversarial inputs, the git-merge measurements, the N6 readers block.
- Kept as the re-review accepted (t-9729 verdict lines 1-4 and 9): F1 worklist `WID_RE`/`DID_RE` sites and `ID_RE` on the grammar -> N1; F2 W/D token from `[1-9]`, L from `\d` -> N1, N2; F3 one resolver `journal.door` over `forge/hooks/_io.py::main_checkout` via `hio.py` -> N1, C5; F4 `Forms.line`, two allow rows, test_hooks in the DoD -> N2; F9 a closed list -> N5; F10 the words.py row amended -> N1; the grammar in journal.py (SC3). F8 (no rule-file growth) holds for N4's one clause.
- F6 (no id superseded twice) left with N3, but it is a defect in words.py, N1's reach, reachable by `add` today -> kept in N1 item 8, fork Q8 offers the other home.
- Registry count corrected to 74 `supersedes` values (t-9729 verdict line 6, python over owner-words.yaml) -> N1, section 7.
- R4 -> readers answered for every file this draft still touches, with boot-diet SKILL.md, factory/RULES.md (reader of mechanisms.json) and a dispatch.py block -> section 3.
- I5 across clones: the clash meets at the landing; its refusal and door are the landing draft's (D-43 keeps R5 (d) there) -> section 1, N1 edges, Q1.
- New forks: Q8 (home of the double-supersession check), Q9 (build order on files both drafts touch), Q10 (the non-goal "no rule-file edit" against N4's rule clause) -> section 5.

## 0. Contradictions in the brief (reported, not resolved; C1, C4 of r1 and r2 left, settled)

- C2. F109 (spec part5, B14) holds "one developer on one machine", and `forge/specs/recon/carry/forge-hooks-themes.md` dropped clone letters on it; W-276 (owner) says per-session marks were decided; cloud clones break F109's premise, and its residual fired (L-154). W-390 ruled Q1 (b); F109 stays as it is for all but the ids.
- C5. The r2 brief names `forge/tools/_io.py::checkout_of`; it lives in `forge/hooks/_io.py` (Glob `forge/**/_io.py` -> one file). Tools load hook modules by path today (`dispatch.py::hook`, `hio.py`).
- C6. The r3 brief's non-goal "no rule-file edit" against D-43 keeping "N4's id text", which is a clause of a rule file (COORDINATOR gap (1)). Read as: the designer edits no rule file, N4 stays Lead-applied. If it means the spec carries no rule edit, N4's gap (1) item goes: Q10.
- C7. D-43's owner note says "forge/COORDINATOR.md stands at its ceiling: 59392 of 59392 bytes"; `forge/budgets.json` `rules_coordinator` (COORDINATOR plus BOOT) has ceiling 60416, and the critic measured 60275 (`size_ratchet.py`, t-9729 Trail). Not load-bearing: N4 shrinks the file by about 4 bytes under either figure.
- C8. The brief keeps "N4 with its id text only". Read as: gap (1)'s clone clause and the REFUSED clause about a store write without a session id and an id given to `words.py add` (both id text); the Parallel writers line and the WHERE pointer are landing text and left. session_start.py is touched by both drafts (Q9).

## 1. Scope, invariants, variety

Goal. W/D/L (and t-, N5) ids that two sessions on two branches or clones never issue twice, so a landing never renumbers. How a neighbour's records land is the landing draft's (D-43); this draft only makes the ids it lands unique and readable.

What exists (read):
- `worklist.py::new_record` issues `L-<max+1>`; `words.py::add` takes the caller's id; `serve.py::answer_question` issues `W-<max+1>` itself with 3 tries (a second writer).
- The store tools refuse a linked worktree; words.py and worklist.py name `C:/QAFactory/forge2-repo` (absent on a cloud host), journal.py `<main checkout>`; `_io.py::checkout_of` resolves it right (AR-14 note).
- `journal.TID` and `dispatch_line.py::TASK` are one byte-equal text `(?<![A-Za-z0-9-])t-(\d+)` (read; the pin test keeps them equal).

Invariants touched (each with its change check in a DoD):
- I1. An id once written is never renamed. Check: `worklist.py check --base` keeps base ids; plain ids stay valid (N1 rows).
- I3. Ids stay greppable and stable. Check: one grammar (N1), every reader on it (N2), `refs.py check`/`words.py check` green, D-00nn unread.
- I4. A store is written only by its tool, in a main checkout (B14 rule 4). Check: the linked-worktree refusals stay, with one door (N1).
- I5. No silent collision. Check: in one clone an existing id is refused "exists" at write (N1); across clones the clash meets at the landing, refused by the landing draft's merge function (D-43, R5 (d)); a t- clash is printed by `journal.py open` (N5).
- I6. No rule-file growth (rules_worker 45045 of 45056, rules_coordinator 60275 of 60416, critic t-9729). Check: N4 runs `size_ratchet.py`.

Variety: none on the factory axes 1-13 of the frame spec section 1 (a forge mechanism; no project, language or surface). Forge variety: host (Windows | cloud clone) held by data (tag from the session id, door path from git; no code reads a host name); session kind (Lead | Architect | second Lead | pane) by one road, every issuer passing a session id; clone count by the tag.

Checks added or altered (owner, class): id grammar at write and id issue: data, shape. Existing-id refusal at write: data, xref. Double-supersession refusal (Q8): data, xref. Cite readers on the grammar: data, xref. Door text: data, presence. REFUSED print: data, presence. Rule clause: intent (W-390).

Direction of error. The cite readers today err GREEN on a tagged id: `refs.py::LIST_ID` `(?![\w-])` and `words.py::CITE_RE` `\b` skip it unseen, and `refs.py::list_ids` `re.findall(r"L-\d+")` turns a listed tagged id into its plain prefix, so a cite of the missing plain id resolves. After N2 a token that starts like an id but fails the grammar is red `malformed id <tok>`. The start of the token stays as each reader has it today: W/D at `[1-9]` (D-00nn unread, test_words pins it), L at `\d` (a zero-led L is red today and stays red); t at `\d`, as TID today. carry.py and pre-push already err red on the new form with a wrong message; N2 fixes the message. The issuers take a more consequential role (from caller-given or `max+1` ids to the one issuer per store): an issuer that errs refuses (no session, explicit id), never issues untagged.

Adversarial inputs: `W-401KQ`, `W-401kqz`, `W-0KQZ`, `D-0056`, `FH-D-1`, `PL-12`; L with two tag letters, lower case, a zero number, a tag then `-2`, in a URL, a plain id and its tagged twin; an explicit `"id"` to `words.py add`; a 128-character session id; two tags clashing on one number in one clone; a `supersedes` naming an id already superseded; a tagged t- id in a branch name `w/t-<n>` plus tag and in a review name.

## 2. Nodes

Order: N1, then N2 and N5 in parallel (disjoint owns), then N4 (its REFUSED text needs N1's refusals). Every node: narrow pytest targets only (CLAUDE.md); new test functions carry the names its DoD selects.

### N1 One id grammar, one issuer per store, one door (Q1 (b), W-390)
- owns: forge/tools/journal.py (grammar, `door`, `main_root` text), forge/tests/test_token_tools.py (grammar and door rows), forge/tools/words.py, forge/tests/test_words.py, forge/tools/worklist.py, forge/tests/test_worklist.py, forge/board/serve.py (`answer_question` issue loop), forge/tests/test_serve.py (new), forge/mechanisms.json (row `forge/tools/words.py`).
- does:
  1. journal.py holds the ONE grammar: `TAG_RE = [A-Z]{3}`; `id_form(prefix)` = `<prefix>-[1-9]\d*(?:[A-Z]{3})?` for W, D, L, t; `tag_of(session)` = the first 3 base-26 digits of `sha256(session)` as A-Z (pure); `idnum(id)` = the numeric part, plain or tagged; `next_id(prefix, ids, session)` = `<prefix>-<1 + max idnum over ids of that prefix><tag_of(session)>`. Every reader imports these (directly or as `words.journal`); none keeps its own id regex.
  2. `journal.door(root, tool)` -> `run python -B <main>/forge/tools/<tool>.py`, `<main>` from `_io.main_checkout(root)` with `forge/hooks/hio.py` loaded by path, as `dispatch.py::hook` loads hooks. Any failure, or None, gives the literal `<main checkout>`. `main_root`, `words.py::add` (its `DOOR` constant goes) and `worklist.py::locked` print `<root> is a linked worktree: <door>`, keeping the phrase `is a linked worktree` that test_hooks and retro read.
  3. `words.py add` ISSUES the id: a record without `id` gets `next_id("W"|"D" by kind, ids, session)` under the existing lock. A record with an `id` is refused, door "omit id: words.py issues it". `--session`, else `FORGE_SESSION`, through `journal.session_id`. It prints `added <id>` as now.
  4. `worklist.py add` issues `next_id("L", ids, need_session(a))`; add without a session is refused with `SESSION_DOOR` (today only `--priority`/`--release` need one).
  5. Validation on the grammar: `words.common_problems` (`ID_RE`); worklist `record_problems`, `idnum`, and the four W/D sites `source_problem` (registry source), `done_fields` (`--answer`), `cmd_owner_set` (`--word`), `field_problems` (owner_source). The words.py cite reader: an id-like token `(?<![\w-])[WD]-[1-9][A-Za-z0-9]*\b` is judged by `id_form`, a malformed one red, a well-formed one resolved as now. Plain ids stay valid forever; new issues are tagged; nothing is renamed.
  6. `serve.py::answer_question` drops its `max+1` loop and 3 tries. It sends the record with no id and `--session board-<CHECKOUT[:12]>` (Q5 (a)), and reads `added <id>`. Its fields and "busy" text stay.
  7. mechanisms.json row `forge/tools/words.py`: protects gains "no W/D id issued twice across sessions"; origin gains L-89, W-390; cost gains "one hash per add"; pays, detector and skip stay as they are.
  8. (Q8 (a); moved from the cut N3, F6, by Fix the class, not needed by the ids) `words.common_problems` refuses a `supersedes` naming an id that another record already supersedes, naming both superseding ids; it holds at `add` and at `check`. The landing draft's merge function reaches it through `common_problems`/`registry_findings`, never a copy.
- edges: no session -> refused with `journal.session_id`'s text (invariant: nothing issued untagged). Malformed id in a store -> `check` red naming it. One tag, one number: in one clone "exists"; across clones the clash meets at the landing (the landing draft's merge function and door; Q1 (b) residual). Registry busy -> exit 1, serve says "busy". Plain ids resolve as now; `D-0056`, `FH-D-1` stay unread. The malformed-red rule finds nothing in today's words-scanned files (critic t-9718: letter-suffix W/D 0; control 25 files). `hio` load fails -> door `<main checkout>`, refusal stands. Today's registry holds 74 `supersedes` values, none twice (t-9729), so item 8 leaves `check` green.
- test (strongest first): `test_words.py`: add issues `W-<n><tag>` above the largest plain and tagged numbers; explicit id refused; no session refused; `W-401KQ` in a scanned line red, a registered `W-401KQZ` green, "W-9 and D-0056 and FH-D-1" -> only W-9 red (kept); the door names the tmp main checkout; `add` superseding an already superseded id -> refused naming both. `test_worklist.py`: add issues a tagged L id; no session refused; `owner-set --word W-401KQZ` accepted when registered; `--answer` with a tagged D resolves; source `owner:` tagged W accepted; `check` red on a two-letter-tag L id; idnum orders by number. `test_token_tools.py` (`test_id_grammar_*`, `test_door_*`): grammar accepts `W-1`, `W-401KQZ`, refuses `W-401KQ`, `W-401kqz`, `W-0KQZ`; `tag_of` gives 3 A-Z letters, stable; door with `hio` load forced to fail says `<main checkout>`. `test_serve.py`: `answer_question` calls words.py add with no id and a `board-` session, and returns the printed id.
- DoD: `python -B -m pytest forge/tests/test_words.py forge/tests/test_worklist.py forge/tests/test_serve.py -q`, `python -B -m pytest forge/tests/test_token_tools.py -q -k "id_grammar or door"`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N2 Every reader on the one grammar
- owns: forge/tools/refs.py, forge/tests/test_refs.py, forge/refs.json (two allow rows), forge/tools/carry.py, forge/tests/test_carry.py, forge/hooks/git/pre-push, forge/tests/test_hooks.py (`test_pre_push_*` rows only), forge/board/serve.py (the two `L-\d+` fullmatches in `snapshot` and `change`; after N1), forge/tests/test_serve.py (rows; after N1).
- does:
  - `refs.py::LIST_ID` becomes an id-like token `(?<![\w-])L-[0-9][A-Za-z0-9]*(?![\w-])`, judged by `journal.id_form("L")`: malformed -> red `malformed id <tok>`; well-formed -> resolved by `list_ids`, which reads the `worklist.py ids` lines whole, never by `findall`.
  - `refs.py::Forms.__init__`: `both = one + r"|L-\d+"` takes the same token, and `card_line_findings` names a malformed L id `malformed id`.
  - forge/refs.json gains two allow rows: `forge/worklist.yaml` with the tagged example in record L-158's text (well-formed, unlisted; a record's text has no tool road to change), and `forge/specs/reviews/t-9158-arm-tree-without-stand.md` with its lower-case-suffixed L-74 node name (malformed). Each row gives that reason.
  - `carry.py` `DECIDER` `owner (W-...)` and the `L-\d+` home test take the grammar.
  - `pre-push` `measure_cleared` W fullmatch reads the form through `HIO.tool_module("journal")`.
  - `serve.py` `snapshot` and `change` (priority action) use `journal.id_form("L")`.
- edges: the refs-scanned tree holds exactly two tagged-like L tokens outside this file (Grep `(^|[^A-Za-z0-9_-])L-[0-9]+[A-Za-z]` over refs.json's scan globs: worklist.yaml 1, reviews/t-9158 1, this draft 0; control without the letter over forge/*.md, forge/specs/**, worklist.yaml: 866 in 185 files; CLAUDE.md, AGENTS.md, .claude: 0, control 1; recounted by t-9729). A URL holding an L id stays exempt (URL.sub first). `PL-12` is not an id (lookbehind). An absent work list -> `no work list`, as now. check_coverage.py and plan.json `ownerIds` read ids as opaque strings -> unchanged.
- test: `test_refs.py`: a listed `L-<n>KQZ` resolves; its plain twin unlisted while the tagged one is listed -> red (the findall row, red before the fix); a two-letter tag -> red malformed; a zero number with a tag -> red malformed; a tagged id in a URL -> skipped; `# card: L-<n>KQZ` listed -> green, unlisted -> "not in the work list". `test_carry.py`: decider `owner W-401KQZ` resolves; a tagged L home resolves. `test_hooks.py` `test_pre_push_measure_tagged`: `measure_cleared: W-401KQZ` takes the resolve path. `test_serve.py`: `snapshot` keeps a tagged L task.
- DoD: `python -B -m pytest forge/tests/test_refs.py forge/tests/test_carry.py forge/tests/test_serve.py -q`, `python -B -m pytest forge/tests/test_hooks.py -q -k pre_push`, `python -B forge/tools/refs.py check`.

### N4 The id clause of gap (1) and the refusal print (Lead-applied rule text; after N1, N5)
- owns: forge/COORDINATOR.md (gap (1)'s clone clause only, in the Parallel writers line "Parallel writers own disjoint paths ..."), forge/hooks/session_start.py (`REFUSED` text), forge/tests/test_start_tools.py (rows).
- does:
  - Gap (1): "never repeated across the sessions and worktrees of a clone" becomes "never repeated across sessions and clones (session tag)", about 4 bytes shorter (estimate, counted by hand). No other COORDINATOR text changes (one home, I6); CLAUDE.md is NOT edited (11 bytes free); its key line names kinds of key, and the tools' refusals name the tagged form.
  - If `rule_cuts.py` reads the reword as a cut, the commit carries `rule-reworded: "<old clause>" -- "<new clause>"` with the two texts above.
  - session_start.py `REFUSED`: "a journal or take write without a session id" becomes "a journal, take or id-issuing add (worklist.py, words.py) without a session id; an id given to words.py add" (other store writes -- repeat, set, owner-set, reseal -- keep today's session rule).
- edges: if `size_ratchet.py` shows a rule budget over its ceiling, the Lead shortens the clause, never raises the ceiling (a raise is the owner's word). REFUSED is never cut; `refused here: ` stays printed once (test_start_tools pins the count); a linked worktree still sees `single-writer tools refuse here`. Not here (D-43, landing text): the Parallel writers line "A session that writes in the main checkout not on the Lead's behalf ...", the WHERE texts, the session start driver line.
- test: `test_start_tools.py` `test_start_refused_store`: both new REFUSED clauses present, `refused here: ` once, never cut over the cap. Rule text: Grep `across sessions and clones` in COORDINATOR -> 1 hit (negative control: 0 before N4; positive control `worktrees of a clone` -> 1 before, 0 after).
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k refused_store`, `python -B forge/tools/size_ratchet.py` (rules_coordinator not above its ceiling, rules_worker unchanged), `python -B forge/tools/rule_cuts.py`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N5 t- ids across clones (Q4 (a))
- owns: forge/tools/journal.py, forge/tests/test_token_tools.py (after N1), forge/tools/dispatch.py, forge/tests/test_dispatch_paths.py, forge/hooks/dispatch_line.py, forge/tests/test_dispatch_line.py.
- does:
  - `journal.TID` = `(?<![A-Za-z0-9-])t-(\d+)(?:[A-Z]{3})?` on N1's grammar. `ids_in` returns the largest numeric part. `collisions` compares whole ids.
  - `clone_ids`'s review-name parse `re.match(r"t-(\d+)-", n)` takes the optional tag before `-`. The first-issue seed grep `t-[0-9]+` stays: it reads numbers only.
  - `issue(root, seed_from, loaded, session)` returns `t-<n><tag_of(session)>`, n as now. `dispatch.py::prepared` passes `journal.session_id(a.session)` (already read in its checks).
  - `dispatch_line.py::TASK` stays a byte copy of the new TID text (t-2133 N6: not imported), and `test_task_is_the_issuers_id_pattern` keeps pinning the two equal.
- edges: an old plain t- id stays valid. Branch `w/t-<n><tag>` and review names `t-<n><tag>-*` follow. A tagged clash -> `journal.py open` prints it as now (counted as two, never rewritten). Measured readers: Grep `t-\(\\d|t-\\d|w/t-|TID\b|t-\[0-9|startswith\(.t-.\)` over forge/tools, forge/hooks, forge/board, measure/tools, .github, .claude -> 6 hits, journal.py and dispatch_line.py only (the patterns' own hits are the control; t-9731).
- test: `test_token_tools.py` `test_issue_tagged_*`: issue from two session ids over two copies of one journal dir -> equal numbers, different tags; `ids_in` reads tagged numbers; `clone_ids` reads a tagged review name; collision line on two `issued` lines of one tagged id. `test_dispatch_paths.py` `test_new_issues_tagged_id`: `dispatch.py new` prints a tagged task. `test_dispatch_line.py`: the pin row green, and a tagged id launches.
- DoD: `python -B -m pytest forge/tests/test_token_tools.py -q -k issue_tagged`, `python -B -m pytest forge/tests/test_dispatch_paths.py -q -k tagged`, `python -B -m pytest forge/tests/test_dispatch_line.py -q`, `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

Searches (no shell, no `dispatch.py context`; Grep, `-i` where marked, over READER_ROOTS less RECORDS as globs `forge/*.md`, `forge/*.json`, `forge/{tools,hooks,tests,board}/**`, `.claude/**`, `factory/**`, `measure/tools/**`, `.github/**`, CLAUDE.md, AGENTS.md; `forge/mods/**` added for worklist.py and words.py):
- `dispatch\.py|import dispatch|tool_module\(.dispatch.\)` (-i) over the repo -> 202 files; inside the scope 16 besides dispatch.py itself (critic's `context --all`: 12).
- `session_start` -> 13 files (12 others). `COORDINATOR` -> 31 files (30 others). `mechanisms\.json` -> 6 (5 others). `worklist\.py` -> 23 (22 others). `words\.py` -> 14 (13 others). `carry\.py|serve\.py|dispatch_line` -> 16 files.
- Pins of the two changed texts: `worktrees of a clone|journal or take write|without a session id` -> 2 hits, COORDINATOR.md and session_start.py, their own carriers (the positive control); `REFUSED|refused here` over forge tests, tools, hooks, board -> session_start.py and test_start_tools.py (count pin) only.
- r2's searches stand for journal.py (26 readers less RECORDS and specs), refs.py (13, critic), refs.json, pre-push.

- journal.py (26): dispatch.py, test_dispatch_paths.py, dispatch_line.py, test_dispatch_line.py -> N5; test_token_tools.py -> N1, N5; words.py, worklist.py, test_worklist.py -> N1; serve.py -> N1, N2; session_start.py, test_start_tools.py -> N4 texts; test_hooks.py -> N2 rows (the `is a linked worktree` pin holds); retro.py -> unchanged; _io.py -> unchanged (loaded lazily via hio; calls unchanged names); budget.py, foreign_write.py, snapshot.py, measure/tools/price.py, measure/tools/seeded.py -> unchanged (no changed name); plan.json, calibration.md, COORDINATOR.md, skills/session-handoff/SKILL.md, refs.json, mechanisms.json, carriers.json -> unchanged (text only).
- worklist.py (22): plan.json -> unchanged (text naming `tools/worklist.py`). refs.py, carry.py -> N2. COORDINATOR.md -> unchanged except N4's gap (1) clause. test_hooks.py -> unchanged (owner-set pane row; `is a linked worktree` kept). test_refs.py -> N2. session_start.py -> N4 (REFUSED only; `line` and `read_store` reads unchanged). test_worklist.py -> N1. test_start_tools.py -> N4. test_words.py -> N1. retro.py -> unchanged (books exit code 2 by tool name; the door keeps `is a linked worktree`). words.py -> N1. CLAUDE.md -> unchanged (F8). foreign_write.py -> unchanged (`owner-set --by pane` words only). mods/worklist register.tsx, plugin.json, marketplace.json -> unchanged (`r.id` opaque). mechanisms.json -> unchanged row (N1 amends the words.py row only). serve.py -> N1, N2. carriers.json -> unchanged (prose). ci-jobs.json -> unchanged (`worklist.py check --base {base}`, exit codes unchanged). .claude/skills/boot-diet/SKILL.md -> unchanged (names `worklist.py` for a `--for owner` record; no id form). check_coverage.py (r2) -> unchanged (opaque).
- words.py (13): plan.json -> unchanged (text). journal.py -> N1 (words imports journal; no back import). COORDINATOR.md -> unchanged. session_start.py, test_start_tools.py -> N4. calibration.md, PRINCIPLES.md -> unchanged (prose). test_words.py -> N1. retro.py -> unchanged (as above). pre-push -> N2. mechanisms.json -> N1 (its row). serve.py -> N1. ci-jobs.json -> unchanged (`words.py check`, exit codes unchanged). ratchets.py, rule_cuts.py, test_rule_cuts.py (r2) -> unchanged (`\S+` through `resolve_id`). test_budgets.py, board/answers.py, board.js (r2) -> unchanged.
- serve.py: plan.json -> unchanged (text); `forge/board/` launcher .cmd -> unchanged (starts the server); mechanisms.json -> unchanged. test_serve.py (new) -> N1, N2; no other reader.
- mechanisms.json (5): COORDINATOR.md, builder.md -> unchanged (prose). size_ratchet.py (`owed` reads item rows), test_budgets.py -> unchanged (row shape unchanged). factory/RULES.md -> unchanged (names a script's row in mechanisms.json; no row it names changes). The one amended row names existing items (F10).
- refs.py (13, critic): builder.md -> unchanged (names `refs.py check`); carry.py, test_carry.py -> N2; others read `refs.py check` exit only -> unchanged.
- refs.json: refs.py, test_refs.py -> N2; test_carry.py -> unchanged (builds its own refs.json fixture); mechanisms.json -> unchanged.
- carry.py: dispatch.py -> unchanged (prints `carry.py rows --card` output; row format unchanged); builder.md, COORDINATOR.md -> unchanged (prose); test_token_tools.py -> unchanged (its carry rows read the row format); refs.py, rule_cuts.py -> unchanged (comments); test_carry.py -> N2; mechanisms.json, plan.json -> unchanged.
- pre-push: test_hooks.py -> N2. TESTING.md, test_irreversible.py, ci.py (r2) -> unchanged (no id form). test_budgets.py -> unchanged (pre-push as a product path in fixtures). test_token_tools.py -> unchanged (a `pre-push: z` journal note). CLAUDE.md -> unchanged (prose on `local` rows).
- COORDINATOR.md (30): the one changed text, gap (1)'s clone clause, is pinned nowhere else (Grep above). budgets.json, size_ratchet.py; rule-cuts.json, rule_cuts.py, test_rule_cuts.py; refs.py, refs.json, words.py, test_words.py -> unchanged code, run by N4's DoD (the file shrinks). journal.py, dispatch.py, budget.py, session_start.py, test_hooks.py, test_token_tools.py, test_dispatch_paths.py, test_seeded.py -> unchanged (doors and comments name the file). plan.json, calibration.md, PRINCIPLES.md, mechanisms.json, factory/RULES.md, CLAUDE.md, AGENTS.md, agents designer, builder, critic, architect, skills session-handoff, idea-goal, boot-diet, session-retro -> unchanged (name the file or a section).
- session_start.py (12): test_start_tools.py -> N4. test_hooks.py -> unchanged (REFUSED not pinned there). journal.py, test_token_tools.py -> unchanged (name the hook). plan.json, COORDINATOR.md, session-handoff SKILL.md -> unchanged (prose; `main: ahead/behind`). budget.py, snapshot.py, ratchets.py -> unchanged (name or load the hook; REFUSED unread). mechanisms.json -> unchanged row. .claude/settings.json -> unchanged (command only). The landing draft's driver line goes to this file too (Q9).
- dispatch.py (16): journal.py, dispatch_line.py, test_dispatch_line.py, test_dispatch_paths.py, test_token_tools.py -> N5. budget.py -> unchanged (the caps line dispatch.py imports). test_hooks.py -> unchanged (the `handoff:` header form). size_ratchet.py -> unchanged (shares `glob` with `dispatch.py::hit`). test_start_tools.py, retro.py -> unchanged (book `dispatch.py` refusals by exit code 2 and name). COORDINATOR.md, designer.md, builder.md, CLAUDE.md, plan.json -> unchanged (prose naming `dispatch.py new`/`context`; gap (1)'s "1 + the highest `t-` id" stays true of the number). mechanisms.json -> unchanged row.
- dispatch_line.py: test_dispatch_line.py -> N5; .claude/settings.json -> unchanged (command only); _io.py -> unchanged (comment); mechanisms.json, plan.json -> unchanged.
- Test files (test_token_tools, test_words, test_worklist, test_serve, test_refs, test_carry, test_hooks, test_start_tools, test_dispatch_paths, test_dispatch_line): read only by pytest and CI rows -> unchanged runners.

Blind spots (critic.md readers-search line):
- Transitive readers: refs.py through `worklist.py ids`; ratchets/carry/rule_cuts through `words.resolve_id` (form-agnostic); every hook reaching journal through `_io.tool_module`; the landing draft's merge function through `record_problems`/`common_problems` (Q9).
- Built path or name: the door builds `<main>/forge/tools/<tool>.py` from `_io.main_checkout`; branch `w/t-<n><tag>` and review names follow N5's id (readers: N5 rows).
- Pinned VALUE the plan changes: the id regexes (critic: 15 hits in 7 files, all owned: serve, pre-push, carry, refs, words, worklist, dispatch_line) plus journal TID; test_words' door pin "forge2-repo/forge/tools/words.py" (N1 rewrites it); REFUSED's count pin in test_start_tools (holds).
- Short stem: `L-` is everywhere in prose, so it is judged by the regex search, not the stem.
- Prose out of scope: specs and reviews cite plain ids, still valid.
- Scope of my globs: forge/ subdirectories other than tools, hooks, tests, board (and mods for two searches) were not walked; the critic's `context --all` covers them.
- Out of repo: `C:/QAFactory/memory-archive` build_index ID_RE (estimate, not in git): L-158 (Q6).
- Stale base: 8a4953d is not origin/main (d19be45); `git diff --stat origin/main HEAD` over forge/tools, forge/hooks, forge/board, COORDINATOR.md, mechanisms.json, refs.json shows only forge/board/plan.json, a text reader answered here, so every reader answer holds (critic t-9735).

## 4. Siblings (forge/siblings.md axis 1: one road for one action)

- W- id writers words.py and serve.py -> one issuer (N1).
- Three main-checkout doors -> one `journal.door` over `_io.main_checkout`, no third resolver (N1).
- Id regex copies (worklist, words, refs incl. `Forms.line`, carry, pre-push, serve, journal `TID`, dispatch_line `TASK`) -> one grammar in journal.py; dispatch_line keeps its pinned copy (N1, N2, N5).
- Double supersession, reachable by `add` today -> one refusal in `common_problems` (N1 item 8, Q8).
- t- issue across clones (B14 gap (1), L-143) -> N5.
- Every reader of the id grammar (the brief's siblings line) is an item of N2's `does`, N1 item 5 or N5's TID/TASK; opaque readers (check_coverage.py, plan.json `ownerIds`, mods/worklist `r.id`, `words.resolve_id`) need no change.

## 5. Forks (Q1, Q4-Q6, Q8-Q10 ruled, see 5b)

Q1 -- form and issuer of a W/D/L id (owner: re-opens F109 for ids; W-276).
- (a) A letter assigned per session (`L-<n>B`): the Lead's branch issues plain numbers; the Lead gives each other coordinator session a free letter; a session with no letter is refused. Cost: zero clash while one Lead assigns, but an assignment store or a relayed word at each cloud start, the Lead reachable before the first id, and a rule for two Leads. Closest to W-276 and the old forge's "123 and 123A" (quoted in L-89).
- (b) A tag derived from the session id (`L-<n>KQZ`, 3 letters of `sha256(FORGE_SESSION)` in base 26). Every session alike; no authority, store or network. Cost: ids grow by 3 characters; clash odds for k concurrent sessions about k(k-1)/2 / 17576 (k=5: 0.057%; 4 letters: 0.002%); a clash is refused at write in one clone, and across clones at the landing by the landing draft's merge function, whose door is that draft's (R5 (d)).
- (c) A tag of the journal stem (`L-<stem>-1`), a per-session counter. Clash odds about 3e-9; 10 characters longer, unlike W-276.
- (d) A lock-free claim on the remote (`refs/forge/ids/<id>` per issue). Plain ids kept; a network round trip per issue, no id offline, push rights unmeasured (estimate; probe in section 7).
- (e) One issuer: only the Lead's branch issues; others write into the queue file. The Architect loses its own decision records.
- Rec (b).

Q4 -- t- ids across clones (B14 gap (1); L-143).
- (a) The same tag in this spec (N5). Cost: 6 owned files (F9's list), branch names 3 characters longer.
- (b) Its own record and node later; the measured class stays open.
- Rec (a), Fix the class.

Q5 -- the board pane's session for an issued W id.
- (a) `board-<CHECKOUT[:12]>`; two boards of one checkout path on two machines share a tag (residual). (b) The pane refuses without `FORGE_SESSION`.
- Rec (a).

Q6 -- the out-of-repo memory index takes the grammar.
- (a) A work-list record for the Lead (another pile's zone, outside git). (b) Nothing; the index misses tagged ids.
- Rec (a).

Q8 -- home of the double-supersession refusal (F6), which left with N3.
- (a) N1 item 8: `words.common_problems` refuses it at `add` and `check`; the landing draft's merge function calls `common_problems` and gets it with no copy. Cost: one item and one test row in N1 (words.py is already N1's).
- (b) The landing draft carries it with its merge function. Cost: `add` stays open until that draft builds, and the landing designer must take a check outside its brief's list.
- Rec (a): the defect is in N1's own reach (Fix the class); the cards are written for (a).

Q9 -- build order on the files both drafts touch (worklist.py, words.py and their tests by the merge function; session_start.py and test_start_tools.py by the driver line; mechanisms.json rows, estimate from the landing brief as quoted to me -- that draft is not in the tree).
- (a) N1 first; the landing's nodes on those files cut from it. Its merge function then validates through the grammar and tagged ids land through it. Cost: the landing waits for N1.
- (b) The landing first; N1 rebases on the merge function. Cost: the merge function's validation is written against today's regexes and reworked by N1.
- (c) In parallel on separate symbols, conflicts merged by the Lead. Cost: two writers of one file at once, against Parallel writers ("a shared file has one writer").
- Rec (a).

Q10 -- the brief's non-goal "no rule-file edit" against N4's gap (1) clause (C6).
- (a) N4 keeps the clause, Lead-applied (D-43 keeps "N4's id text"); the designer writes no rule file. Cost: about -4 bytes in COORDINATOR, one `rule-reworded:` line if `rule_cuts.py` asks.
- (b) Gap (1) stays as written: "never repeated across the sessions and worktrees of a clone" understates the new guarantee but stays true. Cost: the rule names a narrower scope than the tools hold; N4 keeps only the REFUSED text.
- Rec (a).

## 5b. Rulings (08.12.2026)

- Q1 (b), the owner's word W-390: a tag derived from the session id.
- Q4 (a), Q5 (a): decided by the Lead as recommended; the owner may cancel.
- Q6: record L-158, state `open` in the store (read; t-9729 confirms); its text says memory work waits for W-375. Nothing in this spec reads it.
- F8, by the Lead's direction: no ceiling raise (N4 only shrinks a clause).
- D-43: the ids half goes as its own draft; the landing is redone by another designer; a critic re-review of this cut.
- r3 forks (the Lead, after t-9731): Q8 (a) the double-supersession check stays in N1 item 8; Q9 (a) on shared files N1 lands first, the landing draft builds on it; Q10: N4's clause stays as a passage the Lead applies (the non-goal barred the designer's own rule-file edit, not a passage).
- Build round (the Lead, after code critic t-9743, F6): N5's TID and its byte copy dispatch_line.TASK end with `(?![A-Za-z0-9])` after the optional tag, so a malformed tag (`t-9KQ`, `t-9KQZW`) is read as no id, never as another id; `t-9KQZ-plan` and `t-9KQZ@k` still match.

## 6. Small choices closed by the designer

- SC1. Tag letters A-Z, no digits: a tagged id never reads as a number.
- SC2. The number is global per prefix, never per tag: ids still sort in time.
- SC3. The grammar lives in journal.py, imported by every store tool; dispatch_line keeps its pinned copy.
- SC5. The door falls back to `<main checkout>` (journal.py's text today).

## 7. Reading trail and facts

Lead and critic facts used: worklist issue `n = max(...)`; three linked-worktree refusals; `size_ratchet.py` budgets (critic t-9729: rules_worker 45045 of 45056, rules_coordinator 60275 of 60416); reader counts (critic's `dispatch.py context --all`); registry 74 `supersedes`, none twice (t-9729, python over owner-words.yaml); tagged-like L tokens 2 (t-9729 `git grep`).

Facts I added, by reading (r2): `_io.py::checkout_of`/`main_checkout`; `hio.py` and `dispatch.py::hook` load by path; words.py `import journal` and `DOOR`; worklist `locked` door; `journal.main_root` text; worklist `DID_RE`/`ID_RE`/`WID_RE` and the four W/D sites; `words.superseded` keeps the last; `common_problems` only checks `supersedes` is known; `Forms.__init__` `both`; refs.json allow rows `file`/`token`/`reason`; `journal.TID`, `clone_ids` parse, `issue` signature; `dispatch.py::prepared` call; `dispatch_line.py::TASK` and pin test; serve.py defs and fullmatches; budgets.json rows; no `forge/tests/test_serve*` (Glob).
Facts I added, by reading (r3, t-9731): D-43 text (architect queue, section L-89); the gap (1) clause and the "not on the Lead's behalf" line in COORDINATOR Parallel writers; session_start `REFUSED` text and test_start_tools' count pin; budgets.json `rules_coordinator` ceiling 60416 (C7); `dispatch.py::READER_ROOTS`, `RECORDS`; `rule_cuts.py` docstring (`rule-reworded:` form); refs.json `scan` (forge/specs/*.md scanned) and `path_scan`; D-43 and W-390 present in owner-words.yaml (Grep `"id": "D-43"|"id": "W-390"` -> 2 lines); the reader searches of section 3 with counts; the t- reader search of N5 (6 hits, 2 files); landing draft absent (Glob).

Estimates (no shell; the Lead runs): N4 clause bytes (`python -B forge/tools/size_ratchet.py`); whether `rule_cuts.py` reads the gap (1) reword as a cut (`python -B forge/tools/rule_cuts.py` on the N4 commit); push rights to `refs/forge/*` for Q1 (d) (`git push origin $(git commit-tree HEAD^{tree} -m probe):refs/forge/probe-<task>`, then delete); this file's `wc -c` and `refs.py check`.

Read: the brief t-9731; D-43; r2 of this file; re-review t-9729 whole; refs.py patterns, `spec_owns`, `owns_lines`; every carrier named under Facts.
Needed beyond the manifest: none written; read only.
