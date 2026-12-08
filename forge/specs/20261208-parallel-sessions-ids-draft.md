# Parallel sessions: the records road and session-unique W/D/L ids -- designer draft t-9714

status: draft r2 for Lead acceptance; nothing here is applied. Q1 is ruled by the owner (W-390); Q2-Q5 by the Lead, as recommended; Q6 is L-158; Q7 (b) by the Lead (N6). Every card is written for the ruled options.
designer: t-9714 (this file, fix round r2 of the r1 reviewed at c47cc19 by critic t-9718)
manifest-skip: factory/ -- the draft touches no factory path; manifest-skip: exam zone (measure/seeded, measure/runs) -- non-goal of the brief, read only.
source: L-89 (W-276), retro `logs/retro/8bd14f5e-b919-5aff-8e6f-32a4393c4b25.md` Q1 and the refuse lines, L-118, L-143, B14 (spec part5, F109); verdict `forge/specs/reviews/20261208-parallel-sessions-ids-review.md`.

## Revision r2

Full rewrite; examples are placeholders (`L-<n>KQZ`).
- F1 -> worklist `WID_RE`/`DID_RE` sites and `ID_RE` on the grammar -> N1.
- F2 -> W/D token starts at `[1-9]` as `CITE_RE` today (D-00nn unread); L keeps `\d` -> N1, N2.
- F3 -> one resolver `journal.door` over `forge/hooks/_io.py::main_checkout` via `hio.py` -> N1, C5.
- F4 -> `Forms.line` in N2; allow rows for L-158's text and review t-9158; test_hooks in N2's DoD -> N2.
- F5 -> history = ours + theirs' entries ours lacks; judged against ours -> N3, SC6.
- F6 -> no id superseded twice (`common_problems`) -> N3.
- F7 -> no `git merge` before the commit: join, named-path commit, then join's own `-s ours` merge -> N3, N6, 5b.
- F8 -> no rule-file growth; COORDINATOR line replaced at equal bytes -> N4.
- F9 -> N5 owns a closed list (dispatch_line TASK, pin test, `clone_ids`, `issue` session) -> N5.
- F10 -> amend existing rows words.py, worklist.py, foreign_write.py -> N1, N3, N6.
- F11 -> status, section 5 heading; L-158 `open` -> header, 5b.
- Grammar in journal.py: words.py imports journal, so N5's TID could not import words -> N1, SC3.
- Q7 ruled (b) by the Lead -> N6 added; N3's landing merge is join's own.

## 0. Contradictions in the brief (reported, not resolved)

- C1. The r1 brief's "a session with no letter is refused" is written "no session id, hence no tag" (Q1 (b)).
- C2. F109 (spec part5, B14) holds "one developer on one machine", and `forge/specs/recon/carry/forge-hooks-themes.md` dropped clone letters on it; W-276 (owner) says per-session marks were decided; cloud clones break F109's premise, and its residual fired (L-154). W-390 ruled Q1 (b); F109 stays as it is for all but the ids.
- C3. The brief named the start print as a home of the road; B14 rule 5 lets it carry pointers only: one pointer (N4); the steps are join's output.
- C4. The r1 brief quoted 8 of 21 worklist.py readers; section 3 answers my searches and the critic's counts (worklist.py 22, words.py 13, refs.py 13, journal.py 18).
- C5. The r2 brief names `forge/tools/_io.py::checkout_of`; it lives in `forge/hooks/_io.py` (Glob `forge/**/_io.py` -> one file). Tools load hook modules by path today (`dispatch.py::hook`, `hio.py`).

## 1. Scope, invariants, variety

Goal. (a) One legal road for a second coordinator session (an Architect, a second Lead, any clone) to land its work-list and registry records and its files on another session's branch. (b) W/D/L (and t-, N5) ids that two sessions on two branches or clones never issue twice, so a landing never renumbers.

What exists (read):
- `worklist.py::new_record` issues `L-<max+1>`; `words.py::add` takes the caller's id; `serve.py::answer_question` issues `W-<max+1>` itself with 3 tries (a second writer).
- The store tools refuse a linked worktree; words.py and worklist.py name `C:/QAFactory/forge2-repo` (absent on a cloud host), journal.py `<main checkout>`; `_io.py::checkout_of` resolves it right (AR-14 note).
- `foreign_write.py`: rule (b) refuses a branch move in a main checkout, rule (c) a `commit` with no `--` paths; `git merge` is in no `LETTERS` row.
- Critic t-9718 measured (git 2.43.0): `git commit -- <paths>` in a merge -> `fatal: cannot do a partial commit during a merge.` (128); merge over a dirty store -> exit 2; `git merge --continue` -> 0, two parents.

Invariants touched (each with its change check in a DoD):
- I1. An id once written is never renamed. Check: `check --base` keeps base ids; join keeps every id of base, ours, theirs (N3).
- I2. The shared stores are committed whole and together (L-118, Parallel writers (4)). Check: join's printed commit names both (N3).
- I3. Ids stay greppable and stable. Check: one grammar (N1), every reader on it (N2), `refs.py check`/`words.py check` green, D-00nn unread.
- I4. A store is written only by its tool, in a main checkout (B14 rule 4). Check: join under `locked()`; linked-worktree rows stay.
- I5. No silent collision. Check: clash and double supersession refused naming both (N1, N3).
- I6. No rule-file growth (rules_worker 45045 of 45056, rules_coordinator 60275 of 60416, critic). Check: N4 runs `size_ratchet.py`.
- I7. The landing merge has one road: join (N3); hand forms refused in the main checkout (N6 rows).

Variety: none on the factory axes 1-13 of the frame spec section 1 (a forge mechanism; no project, language or surface). Forge variety: host (Windows | cloud clone) held by data (tag from the session id, door path from git; no code reads a host name); session kind (Lead | Architect | second Lead | pane) by one road, every issuer passing a session id; clone count by the tag.

Checks added or altered (owner, class): id grammar at write and id issue: data, shape. Clash and double-supersession refusal: data, xref. Join field conflict: data, xref; the settling `set` is the Lead's judgment, P27. Cite readers on the grammar: data, xref. Door text: data, presence. Landing order (join merges only when nothing is left; the hand forms refused, N6): data, safety. Rule line: intent (W-390, the Lead's Q2 ruling).

Direction of error. The cite readers today err GREEN on a tagged id: `refs.py::LIST_ID` `(?![\w-])` and `words.py::CITE_RE` `\b` skip it unseen, and `refs.py::list_ids` `re.findall(r"L-\d+")` turns a listed tagged id into its plain prefix, so a cite of the missing plain id resolves. After N2 a token that starts like an id but fails the grammar is red `malformed id <tok>`. The start of the token stays as each reader has it today: W/D at `[1-9]` (D-00nn unread, test_words pins it), L at `\d` (a zero-led L is red today and stays red). carry.py and pre-push already err red on the new form with a wrong message; N2 fixes the message.

Adversarial inputs: `W-401KQ`, `W-401kqz`, `W-0KQZ`, `D-0056`; L with two tag letters, lower case, a zero number, a tag then `-2`, in a URL, a plain id and its tagged twin; an explicit `"id"` to `words.py add`; a 128-character session id; two tags clashing on one number; both sides `set` one `state`; both supersede one id; join with `MERGE_HEAD`; a ref lacking the store; a path changed on both sides; `git merge -sours` by hand.

## 2. Nodes

Order: N1, then N2, N3 and N5 in parallel (disjoint owns), then N4 (its gap (1) text needs N5) and N6 (after N2 and N3: test_hooks.py, mechanisms.json, join's merge) in parallel. Every node: narrow pytest targets only (CLAUDE.md); new test functions carry the names its DoD selects.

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
- edges: no session -> refused with `journal.session_id`'s text (invariant: nothing issued untagged). Malformed id in a store -> `check` red naming it. One tag, one number: in one clone "exists"; across clones a clash at join (Q1 (b) residual). Registry busy -> exit 1, serve says "busy". Plain ids resolve as now; `D-0056`, `FH-D-1` stay unread. The malformed-red rule finds nothing in today's words-scanned files (critic: letter-suffix W/D 0; control 25 files). `hio` load fails -> door `<main checkout>`, refusal stands.
- test (strongest first): `test_words.py`: add issues `W-<n><tag>` above the largest plain and tagged numbers, tag = `tag_of(session)`; add with an explicit id refused; add with no session refused; `W-401KQ` in a scanned line red, a registered `W-401KQZ` green, "W-9 and D-0056 and FH-D-1" -> only W-9 red (kept row); linked-worktree door names the tmp main checkout. `test_worklist.py`: add issues a tagged L id; no session refused; `owner-set --word W-401KQZ` accepted when registered; `--answer` with a tagged D resolves; source `owner:` tagged W accepted; `check` red on a two-letter-tag L id; idnum orders by number. `test_token_tools.py` (`test_id_grammar_*`, `test_door_*`): grammar accepts `W-1`, `W-401KQZ`, refuses `W-401KQ`, `W-401kqz`, `W-0KQZ`; `tag_of` gives 3 A-Z letters, stable; door with `hio` load forced to fail says `<main checkout>`. `test_serve.py`: `answer_question` calls words.py add with no id and a `board-` session, and returns the printed id.
- DoD: `python -B -m pytest forge/tests/test_words.py forge/tests/test_worklist.py forge/tests/test_serve.py -q`, `python -B -m pytest forge/tests/test_token_tools.py -q -k "id_grammar or door"`, `python -B forge/tools/refs.py check`.

### N2 Every reader on the one grammar
- owns: forge/tools/refs.py, forge/tests/test_refs.py, forge/refs.json (two allow rows), forge/tools/carry.py, forge/tests/test_carry.py, forge/hooks/git/pre-push, forge/tests/test_hooks.py (`test_pre_push_*` rows only), forge/board/serve.py (the two `L-\d+` fullmatches in `snapshot` and `change`; after N1), forge/tests/test_serve.py (rows; after N1).
- does:
  - `refs.py::LIST_ID` becomes an id-like token `(?<![\w-])L-[0-9][A-Za-z0-9]*(?![\w-])`, judged by `journal.id_form("L")`: malformed -> red `malformed id <tok>`; well-formed -> resolved by `list_ids`, which reads the `worklist.py ids` lines whole, never by `findall`.
  - `refs.py::Forms.__init__`: `both = one + r"|L-\d+"` takes the same token, and `card_line_findings` names a malformed L id `malformed id`.
  - forge/refs.json gains two allow rows: `forge/worklist.yaml` with the tagged example in record L-158's text (well-formed, unlisted; a record's text has no tool road to change), and `forge/specs/reviews/t-9158-arm-tree-without-stand.md` with its lower-case-suffixed L-74 node name (malformed). Each row gives that reason.
  - `carry.py` `DECIDER` `owner (W-...)` and the `L-\d+` home test take the grammar.
  - `pre-push` `measure_cleared` W fullmatch reads the form through `HIO.tool_module("journal")`.
  - `serve.py` `snapshot` and `change` (priority action) use `journal.id_form("L")`.
- edges: the refs-scanned tree holds exactly two tagged-like L tokens outside this file after r2 (Grep `(^|[^A-Za-z0-9_-])L-[0-9]+[A-Za-z]` over refs.json's scan globs: worklist.yaml 1, reviews/t-9158 1, this draft 0 after r2; control without the letter over forge/*.md, forge/specs/**, worklist.yaml: 866 in 185 files; CLAUDE.md, AGENTS.md, .claude: 0, control 1). A URL holding an L id stays exempt (URL.sub first). `PL-12` is not an id (lookbehind). An absent work list -> `no work list`, as now. check_coverage.py and plan.json `ownerIds` read ids as opaque strings -> unchanged.
- test: `test_refs.py`: a listed `L-<n>KQZ` resolves; its plain twin unlisted while the tagged one is listed -> red (the findall row, red before the fix); a two-letter tag -> red malformed; a zero number with a tag -> red malformed; a tagged id in a URL -> skipped; `# card: L-<n>KQZ` listed -> green, unlisted -> "not in the work list". `test_carry.py`: decider `owner W-401KQZ` resolves; a tagged L home resolves. `test_hooks.py` `test_pre_push_measure_tagged`: `measure_cleared: W-401KQZ` takes the resolve path. `test_serve.py`: `snapshot` keeps a tagged L task.
- DoD: `python -B -m pytest forge/tests/test_refs.py forge/tests/test_carry.py forge/tests/test_serve.py -q`, `python -B -m pytest forge/tests/test_hooks.py -q -k pre_push`, `python -B forge/tools/refs.py check`.

### N3 The join: a neighbour's branch lands by tool and named commits (Q2 (a), Q3 (a))
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, forge/tools/words.py, forge/tests/test_words.py (after N1), forge/mechanisms.json (row `forge/tools/worklist.py`).
- does:
  - `worklist.py join <ref>` and `words.py join <ref>` run in the holder's main checkout under `locked()` (a linked worktree refused with N1's door). A `MERGE_HEAD` present -> refused, door "finish or abort the merge first". ours = the working store (must parse and carry its seal; pending uncommitted records are kept); theirs = the store at `<ref>`; base = the store at `git merge-base HEAD <ref>`, read through `git_list` / an equal words reader. The joined store is written whole by the tool's writer (`os.replace`).
  - worklist records: every id of base, ours and theirs is kept (I1). A record new on one side is appended, ours first. On a record changed on both sides, each field is judged three-way against base: changed on one side -> that side; changed on both to different values -> the whole join is refused naming id and field, door `set` the record on one side, then join again. History = ours' history + theirs' entries that ours lacks (an entry compared whole), in theirs' order. A record new on both sides with one id: same bytes -> one copy; different -> refused as a clash (I5). `reseals` are the union by (date, reason); the seal is recomputed. The result must pass `record_problems`, `base_problems(joined, ours)`, and contain theirs' history entries in theirs' order.
  - words: ours + theirs' records whose id ours lacks, in theirs' order; same id with different bytes -> refused (clash). `common_problems` gains: a `supersedes` naming an id already superseded -> refused naming both superseding ids. This holds at `add` and `check` too (fix the class; today's registry: 75 `supersedes` values, none twice, read). The result passes `registry_findings` and renders canonically.
  - Paths (worklist.py join only; the two stores excluded): from `git diff --name-status <base> <ref>`, a path whose working content equals `<ref>`'s is not printed. One unchanged on our side since base (committed and working) prints `take: git checkout <ref> -- <path>` (deleted at ref: `git rm -- <path>`). One changed on both sides prints `both: merge by hand`.
  - Steps printed after a write: `next: take the paths above, then git commit -m "<ref> landed" -- forge/worklist.yaml forge/owner-words.yaml <paths>, then join again`. A join with nothing to join, no `take` path and a clean index runs `git merge -s ours --no-edit <ref>` itself (a subprocess, not a Bash call, so N6's refusal does not see it) and prints `landed <ref>`; git's refusal is relayed. That merge records the landing (the tree stays HEAD's), so the next join's base is `<ref>`.
  - Both: `joined <n> records from <ref>`. A ref unreadable -> refused naming git's line. Store absent at the ref -> `nothing to join`; absent at base -> base empty.
  - mechanisms.json row `forge/tools/worklist.py`: protects gains "a neighbour's records land by join, every id kept"; origin gains L-154, retro 8bd14f5e Q1; cost gains "join: about 120-160 lines with tests (estimate)"; pays: CI; detector: `worklist.py check --base` in CI; skip: the worklist CI row.
- edges: no git merge touches a store before the commit, so the holder's uncommitted records are ours and are kept, and the commit names both stores whole (I2, L-118). A join run twice prints `nothing to join` (idempotent). A merge that changed one store -> both joins still run; the other prints `nothing to join`. A join git cannot judge -> refused, never a half file. A neighbour's branch landed twice: after `-s ours` the base is its old tip, so only new records and paths come. A `both` path stays listed after its hand merge (its content differs from `<ref>`), but it does not hold back the landing merge.
- test: `test_worklist.py` `test_join_*` in a tmp repo with two branches. Each branch adds records and appends history to one shared record -> both kept, history = ours then theirs' new entries, `base_problems(joined, ours)` empty, the stores committed by the printed named-path commit. A rerun -> `nothing to join`, `landed <ref>`, HEAD tree unchanged, `git merge-base HEAD <ref>` = `<ref>`; with a `take` path left -> no merge. A third run after one more neighbour record -> only that record lands. Both sides `set` `state` differently -> refused naming id and field, file byte-identical. Same id new on both sides -> clash refused. `MERGE_HEAD` present -> refused. A neighbour-only path -> `take`; a both-sides path -> `both`. `test_words.py` `test_join_*`: union in order; same id different bytes refused; both sides superseding one id -> refused naming both; `add` superseding a superseded id -> refused.
- DoD: `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_words.py -q -k "join or supersed"`, `python -B forge/tools/refs.py check`.

### N4 The rule line and the start pointer (Lead-applied rule text; after N1-N3, N5)
- owns: forge/COORDINATOR.md (the Parallel writers line "A session that writes in the main checkout not on the Lead's behalf ..." and gap (1)'s clone clause), forge/hooks/session_start.py (`REFUSED`, `WHERE` texts), forge/tests/test_start_tools.py (rows).
- does:
  - The COORDINATOR line is REPLACED, not added to (one home, I6), by: "- A session not holding the branch (an Architect, a second Lead, any clone) writes records by the store tools on its own branch, never pushing to another's; the holder lands it by `worklist.py join <ref>` and the steps it prints; after a push from a branch the Lead fast-forwards the main checkout's local `main`, and the start print shows its ahead/behind. (tool: ahead/behind print, none yet) (case: plan S10, B14: six local commits against six pushed in 26 minutes, both appending the tail of one plan file; L-89)". Bytes: about 516 for about 514 replaced (estimate, counted by hand).
  - Gap (1): "never repeated across the sessions and worktrees of a clone" becomes "never repeated across sessions and clones (session tag)", about 4 bytes shorter.
  - The dropped clause "sends its commit straight to origin/main by its own road" is a cut: the commit carries `rule-reworded:` lines (`forge/tools/rule_cuts.py`).
  - CLAUDE.md is NOT edited (11 bytes free); its key line names kinds of key, the tools' refusals name the tagged form.
  - session_start.py `WHERE` gains: "landing a neighbour's branch: worklist.py join <ref> (COORDINATOR Parallel writers)". `REFUSED` "a journal or take write without a session id" becomes "a journal, take or store write without a session id; an id given to words.py add".
- edges: if `size_ratchet.py` shows a rule budget over its ceiling, the Lead shortens the new line's case clause, never raises the ceiling (a raise is the owner's word). Block (6) stays within its cap; REFUSED and WHERE are never cut; a linked worktree still sees `single-writer tools refuse here`.
- test: `test_start_tools.py` `test_start_where_join`, `test_start_refused_store`: the pointer and clauses present, never cut over the cap. Rule text: Grep `worklist.py join` in COORDINATOR -> 1 hit (negative control: 0 before N4).
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k "where_join or refused_store"`, `python -B forge/tools/size_ratchet.py` (rules_coordinator at most 60416, rules_worker unchanged), `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N5 t- ids across clones (Q4 (a))
- owns: forge/tools/journal.py, forge/tests/test_token_tools.py (after N1), forge/tools/dispatch.py, forge/tests/test_dispatch_paths.py, forge/hooks/dispatch_line.py, forge/tests/test_dispatch_line.py.
- does:
  - `journal.TID` = `(?<![A-Za-z0-9-])t-(\d+)(?:[A-Z]{3})?` on N1's grammar. `ids_in` returns the largest numeric part. `collisions` compares whole ids.
  - `clone_ids`'s review-name parse `re.match(r"t-(\d+)-", n)` takes the optional tag before `-`. The first-issue seed grep `t-[0-9]+` stays: it reads numbers only.
  - `issue(root, seed_from, loaded, session)` returns `t-<n><tag_of(session)>`, n as now. `dispatch.py::prepared` passes `journal.session_id(a.session)` (already read in its checks).
  - `dispatch_line.py::TASK` stays a byte copy of the new TID text (t-2133 N6: not imported), and `test_task_is_the_issuers_id_pattern` keeps pinning the two equal.
- edges: an old plain t- id stays valid. Branch `w/t-<n><tag>` and review names `t-<n><tag>-*` follow. A tagged clash -> `journal.py open` prints it as now (counted as two, never rewritten). Measured readers: Grep `t-\(\\d|t-\\d|w/t-|TID\b` and `t-\[0-9|startswith\("t-"\)` over forge/tools, forge/hooks, forge/board, measure/tools, .github -> journal.py and dispatch_line.py only (the patterns' own hits are the control).
- test: `test_token_tools.py` `test_issue_tagged_*`: issue from two session ids over two copies of one journal dir -> equal numbers, different tags; `ids_in` reads tagged numbers; `clone_ids` reads a tagged review name; collision line on two `issued` lines of one tagged id. `test_dispatch_paths.py` `test_new_issues_tagged_id`: `dispatch.py new` prints a tagged task. `test_dispatch_line.py`: the pin row green, and a tagged id launches.
- DoD: `python -B -m pytest forge/tests/test_token_tools.py -q -k issue_tagged`, `python -B -m pytest forge/tests/test_dispatch_paths.py -q -k tagged`, `python -B -m pytest forge/tests/test_dispatch_line.py -q`, `python -B forge/tools/refs.py check`.

### N6 The hand forms of the landing merge refused (Q7 (b), the Lead)
- owns: forge/hooks/foreign_write.py (`LETTERS`, `MAIN_DOORS`, module docstring), forge/tests/test_hooks.py (main-rule rows; after N2), forge/mechanisms.json (row `forge/hooks/foreign_write.py`; after N3).
- does: `LETTERS` gains `"merge": merge_letter`, letter (d), always: `-s ours`, `-sours`, `--strategy=ours`, `--strategy ours`, or `--continue` -> "d". `MAIN_DOORS["d"]` = "a neighbour's branch lands by worklist.py join <ref>, which runs the landing merge; a stopped merge: git merge --abort". `main_refusal` judges (d) like (b): main checkout only, no dirty-tree test. The docstring's rule list gains (d). The mechanism row: protects gains "the landing merge only by join"; origin Q7, L-89; cost: one row; pays, detector, skip as now.
- edges: a linked worktree passes (`is_main_checkout`, as every letter); a tree of another repository passes (`other_repository`); `git merge` with any other flags (`--no-commit`, `--abort`, `--ff-only`, `-X ours`, plain) is left as today; `-C <dir>` and `cd` resolve the tree as now. Join's own merge is a subprocess, unseen by the hook. In the main checkout a merge stopped on a conflict can then only be aborted (rule (c) already refuses a plain `git commit`); conflicts are resolved in a linked worktree. An indirect form (alias, script) passes: the module's named residual.
- test: `test_hooks.py` `test_main_rule_merge_*`, one per item: each ours spelling refused (d) in a main checkout, door names `worklist.py join`; `--continue` refused (d); the same commands in a linked worktree -> None; another repository -> None; `--no-commit`, `--abort`, `-X ours`, plain -> None; `git -C <main> merge -s ours x` from elsewhere -> refused.
- readers (dispatch.py context, Lead, HEAD 4b7771c; 7 outside owns): .claude/agents/critic.md -> unchanged (names the hook's scope in prose: protected roots and foreign trees still true). .claude/settings.json -> unchanged (command only). forge/board/plan.json -> unchanged (text naming the file). forge/mechanisms.json -> N6 (row). forge/tests/test_hooks.py -> N6 (rows). forge/tests/test_worklist.py -> unchanged (`PANE_DOOR` only). forge/tools/dispatch.py -> unchanged (loads the hook for `events`, `parse`, `positional`). BOOT.md holds no "refused here" line (Grep `refused here` over forge/*.md, forge/hooks/*.py, CLAUDE.md -> session_start.py only), so it stays unchanged; session_start's REFUSED is N4's and needs no merge clause (the door speaks at the refusal).
- DoD: `python -B -m pytest forge/tests/test_hooks.py -q -k main_rule_merge`, `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

Searches (no `dispatch.py context` for me): worklist.py, words.py as in r1 (28, 31 files), checked against the critic's `context --all` (22, 13). journal.py: Grep `import journal|tool_module\("journal"\)|journal\.py|journal\.main_root|journal\.TID` over READER_ROOTS -> 186 files; less RECORDS and specs, 26. Changed names: Grep `journal\.(TID|issue|clone_ids|main_root|ids_in|collisions)|J\.(...)` -> test_token_tools.py, dispatch.py, test_dispatch_line.py, test_start_tools.py (comment). `refs\.json` -> refs.py, test_refs.py, test_carry.py, mechanisms.json. `mechanisms\.json` -> COORDINATOR.md, builder.md, size_ratchet.py, test_budgets.py.

- worklist.py: CLAUDE.md -> unchanged (F8). COORDINATOR.md -> N4. plan.json -> unchanged (opaque ids). serve.py -> N1, N2. foreign_write.py -> N6. session_start.py -> N4. mechanisms.json -> N1, N3. mods/worklist (register.tsx, plugin.json, marketplace.json) -> unchanged (`r.id` opaque). refs.py, carry.py -> N2. check_coverage.py -> unchanged (opaque). ci-jobs.json -> unchanged. journal.py -> N1/N5 (`clone_ids` reads t- only).
- words.py: PRINCIPLES.md, calibration.md -> unchanged. pre-push -> N2. test_start_tools.py -> N4. retro.py -> unchanged (exit code and tool name; door keeps `is a linked worktree`). ratchets.py, rule_cuts.py, test_rule_cuts.py -> unchanged (`\S+` through `resolve_id`). test_budgets.py, board/answers.py, board.js -> unchanged.
- journal.py (26): dispatch.py, test_dispatch_paths.py, dispatch_line.py, test_dispatch_line.py -> N5; test_token_tools.py -> N1, N5; words.py, worklist.py, test_worklist.py -> N1/N3; serve.py -> N1/N2; session_start.py, test_start_tools.py -> N4 texts; test_hooks.py -> N2/N6 rows (`is a linked worktree` pin holds); retro.py -> unchanged; _io.py -> unchanged (loaded lazily via hio; calls unchanged names); budget.py, foreign_write.py, snapshot.py, measure/tools/price.py, measure/tools/seeded.py -> unchanged (no changed name, Grep above); plan.json, calibration.md, COORDINATOR.md, skills/session-handoff/SKILL.md, refs.json, mechanisms.json, carriers.json -> unchanged (text only).
- refs.py (13, critic): builder.md -> unchanged (names `refs.py check`); carry.py, test_carry.py -> N2; others read `refs.py check` exit only -> unchanged.
- refs.json: refs.py, test_refs.py -> N2; test_carry.py -> unchanged (builds its own refs.json fixture); mechanisms.json -> unchanged.
- pre-push: TESTING.md, test_irreversible.py, ci.py -> unchanged (no id form); test_hooks.py -> N2.
- mechanisms.json: size_ratchet.py (`owed` reads item rows), test_budgets.py, builder.md, COORDINATOR.md -> unchanged; both amended rows name existing items (F10).
- COORDINATOR.md: `forge/budgets.json` (rules_coordinator), size_ratchet.py, rule_cuts.py, refs.py, words.py -> unchanged code; N4's DoD runs them.
- session_start.py: test_start_tools.py -> N4; test_hooks.py -> unchanged; .claude/settings.json -> unchanged (command only).
- dispatch_line.py: test_dispatch_line.py -> N5; .claude/settings.json -> unchanged (command only).
- test_serve.py (new): no reader.

Blind spots (critic.md readers-search line):
- Transitive readers: refs.py through `worklist.py ids`; ratchets/carry/rule_cuts through `words.resolve_id` (form-agnostic); every hook reaching journal through `_io.tool_module`.
- Built path or name: the door builds `<main>/forge/tools/<tool>.py` from `_io.main_checkout`; branch `w/t-<n><tag>` and review names follow N5's id (readers: N5 rows).
- Pinned VALUE the plan changes: the id regexes (critic: 15 hits in 7 files, all owned: serve, pre-push, carry, refs, words, worklist, dispatch_line) plus journal TID; test_words' door pin "forge2-repo/forge/tools/words.py" (N1 rewrites it).
- Short stem: `L-` is everywhere in prose, so it is judged by the regex search, not the stem.
- Prose out of scope: specs and reviews cite plain ids, still valid.
- Out of repo: `C:/QAFactory/memory-archive` build_index ID_RE (estimate, not in git): L-158 (Q6).
- Stale base: critic `base d19be45e is origin/main: yes`; mine: no shell.

## 4. Siblings (forge/siblings.md axis 1: one road for one action)

- W- id writers words.py and serve.py -> one issuer (N1).
- Three main-checkout doors -> one `journal.door` over `_io.main_checkout`, no third resolver (N1).
- Id regex copies (worklist, words, refs incl. `Forms.line`, carry, pre-push, serve, journal `TID`, dispatch_line `TASK`) -> one grammar in journal.py; dispatch_line keeps its pinned copy (N1, N2, N5).
- Double supersession, reachable by `add` today and by join -> one refusal in `common_problems` (N3).
- t- issue across clones (B14 gap (1), L-143) -> N5.
- foreign_write: `git merge --continue` and `-s ours` unjudged -> refused in the main checkout (N6).

## 5. Forks (Q1-Q6 ruled, see 5b; options kept as asked)

Q1 -- form and issuer of a W/D/L id (owner: re-opens F109 for ids; W-276).
- (a) A letter assigned per session (`L-<n>B`): the Lead's branch issues plain numbers; the Lead gives each other coordinator session a free letter; a session with no letter is refused. Cost: zero clash while one Lead assigns, but an assignment store or a relayed word at each cloud start, the Lead reachable before the first id, and a rule for two Leads. Closest to W-276 and the old forge's "123 and 123A" (quoted in L-89).
- (b) A tag derived from the session id (`L-<n>KQZ`, 3 letters of `sha256(FORGE_SESSION)` in base 26). Every session alike; no authority, store or network. Cost: ids grow by 3 characters; clash odds for k concurrent sessions about k(k-1)/2 / 17576 (k=5: 0.057%; 4 letters: 0.002%); a clash is refused at write or join and is settled only by a superseding record.
- (c) A tag of the journal stem (`L-<stem>-1`), a per-session counter. Clash odds about 3e-9; 10 characters longer, unlike W-276.
- (d) A lock-free claim on the remote (`refs/forge/ids/<id>` per issue). Plain ids kept; a network round trip per issue, no id offline, push rights unmeasured (estimate; probe in section 7).
- (e) One issuer: only the Lead's branch issues; others write into the queue file. The Architect loses its own decision records.
- Rec (b).

Q2 -- the road of records to another session's branch (L-118's class).
- (a) Own branch plus tool join (N3, N4). Cost: two subcommands (estimate 120-160 lines with tests) and steps at each landing.
- (b) Legalise a push to the holder's branch: the holder's live copy diverges; its next whole-store commit drops the pushed records unless it pulls first.
- (c) A queue file only (Q1 (e)'s road).
- Rec (a).

Q3 -- both sides change one field of one record.
- (a) Refuse the whole join naming id and field; door `set` on one side. (b) Ours wins, theirs' value into a history note. (c) The later history date wins.
- Rec (a): (b) and (c) change a value without its writer's act; an owner value never changes without her.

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

Q7 (ruled (b) by the Lead) -- `git merge` forms are in no `foreign_write.py::LETTERS` row. A hand `git merge -s ours <ref>` run before the paths are taken drops them while the branch reads landed; `git merge --continue` commits the whole index (critic's analog).
- (a) A named residual: the join prints the `-s ours` step only when no `take` path is left, and the COORDINATOR line points to those steps. Cost: a hand misorder is unjudged, with no detector.
- (b) A node N6 (owns `forge/hooks/foreign_write.py`, `forge/tests/test_hooks.py` rows): a `merge` row refusing `-s ours`/`--strategy=ours` and `--continue` from Bash; the join runs the landing merge itself through git once nothing is left. Cost: about 30-50 lines with rows (estimate), and a store tool that writes one merge commit.
- Rec (b) by Fix the class; the cards are written for (b): N3 runs the merge, N6 refuses the hand forms.

## 5b. Rulings (08.12.2026) and the Lead's directions of r2

- Q1 (b), the owner's word W-390: a tag derived from the session id.
- Q2 (a), Q3 (a), Q4 (a), Q5 (a): decided by the Lead as recommended; the owner may cancel.
- Q6: record L-158, state `open` in the store (read); its text says memory work waits for W-375. Nothing in this spec reads it.
- F7 road, by the Lead's direction (no partial commit in a merge, no merge over a dirty store, an ordinary named-path commit): join + named commit + `git merge -s ours`. The critic's road (`merge --no-commit` ... `merge --continue`, exit 0) ends in a whole-index commit rule (c) does not judge; here the only unnamed commit carries HEAD's tree unchanged. `-s ours` on a clean index is documented git, unmeasured here: N3's first row measures it.
- F8, by the Lead's direction: no ceiling raise; replacement only (N4).
- Q7 (b), by the Lead: N6; join runs the landing merge.

## 6. Small choices closed by the designer

- SC1. Tag letters A-Z, no digits: a tagged id never reads as a number.
- SC2. The number is global per prefix, never per tag: ids still sort in time.
- SC3. The grammar lives in journal.py, imported by every store tool; dispatch_line keeps its pinned copy.
- SC4. Join order ours first: the holder's lines stay stable in the diff.
- SC5. The door falls back to `<main checkout>` (journal.py's text today).
- SC6. History judged against ours, theirs' entries a contained run (critic's first option; a date order would rewrite ours' history).
- SC7. Paths are listed by worklist.py join only (always run).

## 7. Reading trail and facts

Lead and critic facts used: worklist issue `n = max(...)`; three linked-worktree refusals; the git refusals and `--continue` pass (critic, scratch repo t-9718-1, read from the verdict, not re-run); `size_ratchet.py` budgets (critic); reader counts (critic's `dispatch.py context --all`).

Facts I added, by reading: `_io.py::checkout_of`/`main_checkout` (AR-14 dirname note); `hio.py` and `dispatch.py::hook` load by path; words.py `import journal` and `DOOR`; worklist `locked` door; `journal.main_root` text; worklist `DID_RE`/`ID_RE`/`WID_RE` and the four W/D sites; `base_problems` prefix test; `words.superseded` keeps the last; `common_problems` only checks `supersedes` is known; 75 registry `supersedes` values, none twice (Grep `"supersedes": "[WD]-\d+"`, list read); `Forms.__init__` `both`; refs.json allow rows `file`/`token`/`reason`; tagged-like L tokens (N2 edges, with controls); L-158 `open`; `journal.TID`, `clone_ids` parse, `issue` signature; `dispatch.py::prepared` call and its `session_id` check; `dispatch_line.py::TASK` and pin test; foreign_write `checkout_letter`, `commit_letter`, `LETTERS`; session_start `REFUSED` text; serve.py defs and fullmatches; COORDINATOR line and gap (1); budgets.json rows; no `forge/tests/test_serve*` (Glob).

Estimates (no shell; the Lead runs): N3 size (`wc -l`); N4 line bytes (`python -B forge/tools/size_ratchet.py`); `git merge -s ours` on a clean index (N3's first row); push rights to `refs/forge/*` for Q1 (d) (`git push origin $(git commit-tree HEAD^{tree} -m probe):refs/forge/probe-<task>`, then delete); this file's `wc -c` and `refs.py check`.

Read: the brief; r1; verdict t-9718; records L-89, L-118, L-143, L-154..L-158; W-276, W-390; COORDINATOR Parallel writers; worklist.py (constants, locked, save, need_session, idnum, base_problems, git_list, ids); words.py (header, constants, superseded, resolve_id, common_problems, findings, registry_findings); journal.py (linked_worktree, linked, ids_in, session_id, main_root, clone_ids, issue); _io.py (head, checkout_of, main_checkout, journal_root); hio.py; refs.py (Forms, card_line_findings, list_ids, Ctx, key_findings, spec_owns); refs.json; foreign_write letters; dispatch.py (hook, READER_ROOTS, checks, prepared); dispatch_line.py; serve.py defs; carry.py imports; pre-push imports; mechanisms.json rows; budgets.json; session_start REFUSED.
Needed beyond the manifest: none written; read only.
