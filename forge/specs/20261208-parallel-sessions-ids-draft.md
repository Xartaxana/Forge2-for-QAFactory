# Parallel sessions: the records road and session-unique W/D/L ids -- designer draft t-9714

status: draft for Lead acceptance; nothing here is applied. Forks Q1-Q6 are questions, none decided; every card is written for the recommended option and names what changes under the other.
designer: t-9714 (this file)
manifest-skip: factory/ -- the draft touches no factory path; manifest-skip: exam zone (measure/seeded, measure/runs) -- non-goal of the brief, read only.
source: L-89 (W-276, state in_work by session 339087cb), retro `logs/retro/8bd14f5e-b919-5aff-8e6f-32a4393c4b25.md` Q1 and the refuse lines, L-118 (done, 3600db5), L-143 (done, e876ae5), B14 (spec part5, F109).

## 0. Contradictions in the brief (reported, not resolved)

- C1. The `edges:` line says "a session with no letter ... is refused". A letter is one option of the form fork the brief asks to leave open; the draft writes the edge form-neutral: "a session with no session id, hence no tag" (Q1).
- C2. F109 (spec part5, B14) holds rec (a), "one developer on one machine; a second clone a named residual, nothing built for it", and `forge/specs/recon/carry/forge-hooks-themes.md` dropped clone letters on that ground. W-276 (01.12.2026, owner, scope forge) says that per-session letters were already decided. The cloud sessions break the premise of F109 (a). The Lead runs this very dispatch from a cloud clone on branch `ccr-8f3f01ea-yyf9dt`, and the Architect ran in another one. So "one machine" no longer holds even with one developer. The B14 edge "L-ids collide and B11's `check` names duplicates (its door)" is the residual that fired on 08.12 (L-154). This draft re-opens F109 for the W/D/L ids only, as Q1. It needs the owner's word because F109 carries her "Нет, я одна".
- C3. The brief names "the session-start print" as a home of the road. Under B14 rule 5 the start print carries a fixed `refused here:` line and pointers, never rules. The draft adds one pointer line (N4) and keeps the rule in COORDINATOR (one home).
- C4. The brief's readers fact quotes 8 of 21 worklist.py readers and ends in "...". The other lines were not attached, so section 3 answers my own search instead (pattern and count given). The Lead attaches the full `dispatch.py context` output at acceptance.

## 1. Scope, invariants, variety

Goal. (a) One legal road for a second coordinator session (an Architect, or a second Lead, in any clone) to land work-list records and registry records on another session's branch. (b) W/D/L ids that two sessions on two branches or clones never issue twice, so that a merge never renumbers.

What exists (read):
- `forge/tools/worklist.py::new_record` issues `L-<max+1>` over its own file (`n = max(...)`, the Lead's grep hit).
- `forge/tools/words.py::add` takes the id the caller writes and refuses one that exists.
- `forge/board/serve.py` (pane answers) issues `W-<max+1>` itself and retries 3 times on "exists". That is a second id writer of one store (siblings axis 1).
- All three store tools refuse a linked worktree (Lead fact, grep `linked worktree`: `words.py::add`, `worklist.py::locked`, `journal.py::main_root`). Their doors name `C:/QAFactory/forge2-repo`, a path that does not exist on a cloud host (read: `words.py::DOOR`, `worklist.py::locked`). journal.py says `<main checkout>`.
- `foreign_write.py` rule (b) refuses a branch switch in a main checkout, and rule (c) refuses a commit with no paths.
- COORDINATOR Parallel writers already holds "A session that writes in the main checkout not on the Lead's behalf ... puts its records through a `w/<...>` branch". It assumes one machine and says nothing about the stores of another branch.

Invariants touched (each with its change check in a DoD):
- I1. An id once written is never renamed. Checks: `worklist.py check --base` keeps every base id (base_problems); join keeps every id of both sides (N3 tests).
- I2. The two shared stores are committed whole and together, neighbours' records too (L-118, COORDINATOR Parallel writers (4)). Check: the join leaves both stores whole and sealed, and N4's rule line names both in one commit.
- I3. Ids stay greppable and stable. Check: one grammar (N1) with every reader on it (N2), and `refs.py check` / `words.py check` green on the tree.
- I4. A store is written only by its tool, in a main checkout (B14 rule 4). Check: join runs under `locked()`, and the linked-worktree tests stay.
- I5. No silent collision. Check: a clash at write or at join is refused, names both sides and is never written (N1, N3 tests).
- I6. No forge rule text in this dispatch (non-goal). The rule edits are node N4's, dispatched after acceptance.

Variety: none on the factory axes 1-13 of the frame spec section 1. This is a forge mechanism and reads no project, language or surface. The forge's own variety is walked here: host (Windows main checkout | cloud clone on Linux) is held by data. The tag comes from the session id, the door path from `git rev-parse --git-common-dir`, and no code reads a host name. Session kind (Lead | Architect | second Lead | board pane) is held by one road: every issuer passes a session id, the pane included (N1). Clone count (1 | n) is held by the tag, so no branch reads the count.

Checks added or altered (owner, class):
- id grammar at write (words add, worklist add): data, shape.
- id issue (tag + number): data, shape.
- clash refusal at write and join: data, xref.
- join field conflict refused: data, xref. The settling `set` is the Lead's judgment, P27.
- cite checks in refs.py / words.py taking the new form: data, xref.
- linked-worktree door text: data, presence.
- rule line (COORDINATOR): intent (the owner's word on Q1/Q2).

Direction of error. The cite readers today err GREEN on a tagged id. `refs.py::LIST_ID` `(?![\w-])` and `words.py::CITE_RE` `\b` skip `L-157KQZ` / `W-401KQZ` unseen. Worse, `refs.py::list_ids` `re.findall(r"L-\d+")` turns a listed `L-157KQZ` into its plain prefix, which makes a cite of the missing plain id of that number resolve. After N2 a token that starts like an id but fails the grammar is red ("malformed id"), never skipped: the error points toward refusing. carry.py and pre-push already err red on the new form, with a wrong message (N2 fixes the message).

Adversarial inputs (the builder's and the critic's list): `L-157AB` (two letters), `L-157abc` (lower case), `L-0KQZ`, `L-157KQZ-2`, `W-401KQZ` inside a URL, a plain id and its tagged twin (`L-<n>`, `L-<n>KQZ`) both listed, a record with an explicit `"id"` given to `words.py add`, a session id of 128 characters, two sessions whose tags clash with the same number, a join where both sides `set` one record's `state`, a join of a ref holding conflict markers, and a join where the ref lacks the store.

## 2. Nodes

Order: N1, then N2 and N3 in parallel (disjoint owns), then N4. N5 is conditional on Q4. Every node: no wide pytest locally (CLAUDE.md, narrow targets only).

### N1 One id grammar and one issuer per store (for Q1 rec (b))
- owns: forge/tools/words.py, forge/tests/test_words.py, forge/tools/worklist.py, forge/tests/test_worklist.py, forge/board/serve.py (the W- issue loop only), forge/mechanisms.json (one row).
- does:
  1. `words.py` holds the ONE grammar. It defines `TAG_RE = [A-Z]{3}` and `id_form(prefix) = <prefix>-[1-9]\d*(?:[A-Z]{3})?` for W, D, L (and t if Q4 (a)). It adds `tag_of(session)`: the first 3 base-26 digits of `sha256(session)` as A-Z, a pure function. It adds `next_id(prefix, ids, session)`: `<prefix>-<1 + the largest numeric part over ids of that prefix, plain or tagged><tag>`. worklist.py, refs.py, carry.py, serve.py and pre-push import these (N2), and none keeps its own id regex.
  2. `words.py add` ISSUES the id. A record given without `id` gets `next_id(W|D by kind, ids, session)` under the existing lock. A record given with an `id` is refused, door "omit id: words.py issues it (one road, t-9714)". `--session` is new, else `FORGE_SESSION`; with neither -> refused with `journal.session_id`'s text. It prints `added <id>` as now (the caller reads its id there).
  3. `worklist.py add` issues `next_id("L", ids, need_session(a))`. Add without a session -> refused with SESSION_DOOR. Today add needs a session only with `--priority`/`--release`.
  4. Validation: `words.common_problems` and `worklist.record_problems` take `id_form`. `words.py` `CITE_RE`, `line_findings` and `exist_findings` take N2's reader rule (an id-like token judged by the grammar, a malformed one red), since words.py is this node's file (SC3). Existing plain ids stay valid forever, and new issues are always tagged (migration: none renamed, none rewritten).
  5. `idnum()` returns the numeric part of plain and tagged alike. Order ties break by the full id string.
  6. `serve.py` (pane answer) drops its own `max+1` loop and its 3 retries. It sends the record with no id and `--session board-<CHECKOUT[:12]>`, then reads `added <id>`. Its board-only text and fields stay.
  7. The linked-worktree doors of words.py and worklist.py name `<main checkout>/forge/tools/<tool>.py`, the main checkout read by `git rev-parse --path-format=absolute --git-common-dir` (parent dir), else the text `<main checkout>`. This fixes the class in the node's reach: the C:/ door misleads a cloud host.
  8. mechanisms.json: one row `tool:id-issue` with six answers. Protects: no W/D/L id issued twice across sessions. Origin: L-89/W-276, L-154. Cost: one hash per add. Pays: CI. Detector: `worklist.py check` duplicate line and `words.py add` exists-refusal. Skip: the worklist and words CI rows.
- edges: session id absent -> refused, door "pass --session <id> (B2 prints it at start)" (invariant: no id is issued untagged after N1). Malformed id in a store -> `check` red naming it (invariant: grammar holds on every row). Two sessions with one tag and one number -> the second add in a clone that holds the first is refused "exists". Across clones it surfaces at join (N3) as a clash, never written over (residual of Q1 (b), named with its odds). A pane answer with the registry busy -> words.py exit 1, and serve.py says "busy" as now. A plain id cited after N1 -> resolves as now. The malformed-red rule finds nothing in today's words-scanned files (measured: Grep `(^|[^A-Za-z0-9_-])[WD]-[0-9]+[A-Za-z]` over the rule files, worklist, plan.json, factory/ and the factory design -> 0; control without the letter -> 280 in 11 files).
- test (strongest first): `test_words.py`: add issues `W-<n><tag>` above the largest plain and tagged numbers, the tag equal to `tag_of(session)`; add with an explicit id refused with its door; add with no session refused; grammar accepts `W-1`, `W-401KQZ` and refuses `W-401KQ`, `W-401kqz`, `W-0KQZ`; door names the computed main checkout. `test_worklist.py`: add issues a tagged L id; no session refused; `check` red on `L-157AB`, green on a plain id and its tagged twin both present; idnum orders tagged by number.
- DoD: `python -B -m pytest forge/tests/test_words.py forge/tests/test_worklist.py -q` and `python -B forge/tools/refs.py check`.

### N2 Every reader on the one grammar
- owns: forge/tools/refs.py, forge/tests/test_refs.py, forge/tools/carry.py, forge/tests/test_carry.py, forge/hooks/git/pre-push, forge/tests/test_hooks.py (pre-push rows only), forge/board/serve.py (the two `L-\d+` fullmatches; after N1 merges, same file), forge/specs/20261208-parallel-sessions-ids-draft.md (examples only, see edges).
- does:
  - `refs.py::LIST_ID` becomes an id-like token `L-[0-9][A-Za-z0-9]*` (not after `[\w-]`, not before `-\w`), judged by `words.id_form("L")`. A malformed token is red `malformed id <tok>`, and a well-formed one is resolved by `list_ids`. `list_ids` reads the `worklist.py ids` lines whole, never by `findall("L-\d+")`.
  - The same rule for W/D in `words.py` is built in N1 (its file, SC3); N2 tests it through `refs.py check` only.
  - `carry.py` `DECIDER` `owner (W-...)` and the `L-\d+` home test use the grammar.
  - `pre-push::measure_refusal` reads the W form through `HIO.tool_module("words")`.
  - `serve.py::snapshot` and the `priority` action of the board's POST handler use `words.id_form("L")`.
- edges: this draft holds the only 8 tagged-like tokens of the scanned files (measured: Grep `(^|[^A-Za-z0-9_-])L-[0-9]+[A-Za-z]` over refs.json's scan globs -> 8, all here; control without the letter: 432 in 55 files). Under the new reader they turn red, so N2 rewrites them in this file to the `L-<n>KQZ` placeholder in the same commit (owns widen: this file). A URL holding `L-12` stays exempt (URL.sub first, as now). A word like `PL-12` is not an id (lookbehind, as now). An absent work list -> `no work list`, as now (invariant: an unknown is never green). `check_coverage.py` and plan.json `ownerIds` read ids as opaque strings -> unchanged (section 3).
- test: `test_refs.py`: `L-157KQZ` listed -> resolves; its plain twin not listed while the tagged one is -> red (the findall bug's row; the builder shows it red before the fix); `L-157AB` -> red malformed; a URL with `L-157KQZ` -> skipped. `test_carry.py`: an `owner W-401KQZ` decider resolves, a tagged L home resolves. `test_hooks.py`: pre-push `measure_cleared: W-401KQZ` takes the resolve path.
- DoD: `python -B -m pytest forge/tests/test_refs.py forge/tests/test_carry.py -q -k "list or decider or home"` and `python -B forge/tools/refs.py check`.

### N3 The join: records of another branch land by tool, never by a text merge (Q2 rec (a))
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, forge/tools/words.py, forge/tests/test_words.py (after N1, same branch or sequential), forge/mechanisms.json (one row).
- does:
  - `worklist.py join <ref>` and `words.py join <ref>`, run in the main checkout of the session that holds the target branch, under `locked()` (a linked worktree refused, as every write). Each reads ours = the working file, which must parse and carry its seal (a conflicted file is refused: run it before `git add`, or after `git checkout --ours -- <store>` named by file, which rule (a) passes). It also reads theirs = `git show <ref>:<store>` and base = `git show $(git merge-base HEAD <ref>):<store>`, each through `git_list` / an equal reader, and writes the joined store whole.
  - worklist: every id of base, ours and theirs is kept (I1). A record new on one side is appended in that side's order, ours first. On a record changed on both sides, history = base + ours' new entries + theirs' new entries, and a field changed on one side takes that side. A field changed on both sides to different values (`state`, `by`, `priority`, `owner_source`...) -> the whole join is refused, naming id and field; door: `set` the record on one side, then join again. A record new on both sides with one id and different bytes -> refused as a clash (I5). `reseals` are the union by (date, reason), and the seal is recomputed. The result must pass `record_problems` and `base_problems` against base, ours and theirs.
  - words: ours + theirs' records whose id ours lacks, in theirs' order. The same id with different bytes -> refused (clash). The result must pass `registry_findings` (a `supersedes` names an earlier record) and render canonically.
  - Both: `join` prints `joined <n> records from <ref>`, and with nothing to add `nothing to join`. A ref unreadable -> refused naming git's line. A store absent at the ref -> `nothing to join` (born). Absent at base -> base = empty.
  - mechanisms.json row `tool:store-join` (protects I1/I2 at a merge; origin: L-154 renumbering, retro 8bd14f5e Q1; detector: `worklist.py check --base` in CI).
- edges: the Lead's own uncommitted records in the main checkout are ours, so they are kept, and the joined file is committed whole with both stores (I2, L-118). A join run twice -> the second prints `nothing to join` (idempotent). A merge that touches only one store -> join that one, and the rule line still commits both. Join from a linked worktree -> refused with N1's door. A join cannot judge (git fails) -> refused, never a half file (invariant: the store is replaced only whole, by `os.replace`).
- test: `test_worklist.py` join: two branches each adding records and each appending history to one shared record -> both kept, history ordered base/ours/theirs, `check --base` green against both parents; both sides set `state` differently -> refused naming id and field, file byte-identical; same id new on both sides -> clash refused; second run -> nothing to join; conflicted working file -> refused. `test_words.py` join: union in order; same id different bytes refused; theirs' record superseding a base record passes.
- DoD: `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_words.py -q -k join` and `python -B forge/tools/refs.py check`.

### N4 The rule line and the start pointer (Lead-applied rule text; after N1-N3 merge)
- owns: forge/COORDINATOR.md (Parallel writers), CLAUDE.md (Worker duties key line), forge/hooks/session_start.py (REFUSED and WHERE texts), forge/tests/test_start_tools.py (the fixed-text rows), forge/carriers.json (no change expected; read).
- does:
  - COORDINATOR Parallel writers. The line "A session that writes in the main checkout not on the Lead's behalf ..." is REPLACED (one home) by text to this effect: "A coordinator session that is not the holder of a branch (an Architect, a second Lead, in this or another clone) writes records only through the store tools in its own checkout, on its own branch, under its own session id. Its ids carry its tag (W/D/L, Q1). It never pushes to another session's branch. The holder lands that branch by `git merge --no-commit <ref>`, then `worklist.py join <ref>` and `words.py join <ref>`, then one commit naming both stores and its other files (`-- <paths>`). A refused join is settled by `set` on one side, never by a hand edit. After a push from a branch the holder fast-forwards its local `main`, and the session start print shows ahead/behind". Gap (1) is amended so that "never repeated across the sessions and worktrees of a clone" covers W/D/L across clones by the tag. Gap (4) gains "a join keeps both stores whole and together". The rule-cut gate needs `rule-reworded:` commit lines for the replaced text (`forge/tools/rule_cuts.py`).
  - CLAUDE.md Worker duties key line: `W-<n>`/`D-<n>`, `L-<n>` becomes `W-<n>[TAG]`/`D-<n>[TAG]`, `L-<n>[TAG]`.
  - session_start.py `WHERE` gains one pointer: "records of another branch: worklist.py join / words.py join -- when landing a neighbour's branch (COORDINATOR Parallel writers)". `REFUSED` gains "an id given to words.py add (door: omit it); a store write without a session id".
- edges: block (6) stays within its cap; REFUSED and WHERE are never cut (existing rule); a session in a linked worktree still sees `single-writer tools refuse here`.
- test: `test_start_tools.py` rows: the new WHERE pointer and REFUSED clauses present, never cut over the cap. Rule text: a key-presence run (Grep `worklist.py join` in COORDINATOR, 1 hit; negative control `words.py join` absent before N4).
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k "refused or where"`, `python -B forge/tools/words.py check` and `python -B forge/tools/refs.py check`.

### N5 t- ids across clones (only if Q4 (a))
- owns: forge/tools/journal.py, forge/tests/test_token_tools.py, forge/tools/dispatch.py, forge/tests/test_dispatch_paths.py, and every t- reader the builder's own search finds (estimate: session_start.py branch parse `w/t-...`, retro.py, refs.py; command for the Lead: `git grep -n -E "t-\\\\d|t-\(\\\\d|TID" -- forge .claude CLAUDE.md`).
- does: `journal.issue` returns `t-<n><tag>` (tag of the issuing session, n as now: 1 + the largest numeric part of journals and clone_ids). `TID`, `ids_in` and `collisions` take the grammar from words.py. Branch `w/t-<n><tag>` follows.
- edges: an old plain t- id stays valid. A tagged id with a clash -> `journal.py open` prints the collision as now (counted as two, never rewritten).
- test: issue from two session ids in two copies of one journal dir -> distinct ids with equal numbers and different tags; `ids_in` reads the numeric part of tagged ids; collision line on two `issued` lines of one tagged id.
- DoD: `python -B -m pytest forge/tests/test_token_tools.py -q -k issue` and `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

Search, mine (no `dispatch.py context` available to me): Grep `worklist\.py|import worklist|worklist\.yaml` over READER_ROOTS less RECORDS, specs excluded by hand. Result: 28 non-record files besides worklist.py. Grep `words\.py|import words|owner-words` over forge/tools, hooks, board, tests, forge/*.json|md, CLAUDE.md, AGENTS.md, .claude, .github, measure/tools: 31 files. Id regex search `L-\\d|L-\[1-9\]|W-\\d|W-\[1-9\]|D-\\d|D-\[1-9\]|\[WD\]-` outside forge/specs: 11 hits in 7 files (positive control: the hits themselves; `import` over the same root globs: 68 hits).

Brief's quoted readers, answered:
- worklist.py: CLAUDE.md -> changes in N4 (key form). COORDINATOR.md -> changes in N4. plan.json -> unchanged: `ownerIds` and task ids are opaque strings, and tagged ids enter as strings. serve.py -> changes in N1 (issue loop) and N2 (fullmatch). foreign_write.py -> unchanged: the `owner-set --by pane` refusal reads no id; `git merge` and named `git add` pass rules a/b/c. session_start.py -> changes in N4 (texts), and its `w/t-` branch parse changes only in N5. mechanisms.json -> changes in N1, N3 (rows). mods/worklist (register.tsx, plugin.json, marketplace.json) -> unchanged: ids are opaque in the pane (`r.id`). The 13 unquoted lines -> see my list below.
- words.py: COORDINATOR.md -> N4. PRINCIPLES.md -> unchanged (P-ids only). plan.json -> unchanged. serve.py -> N1/N2. calibration.md -> unchanged (cites by text). ci-jobs.json -> unchanged (`words.py check`, `worklist.py check --base` commands keep their form). pre-push -> N2. session_start.py -> N4. mechanisms.json -> N1/N3. test_start_tools.py -> N4. test_words.py -> N1/N3. journal.py -> unchanged unless Q4 (a) (N5); it reads the stores only for t- ids (`clone_ids`), so tagged W/D/L do not affect it. retro.py -> unchanged: it counts refusals by exit code and tool name.

My further readers: refs.py, test_refs.py -> N2. carry.py, test_carry.py -> N2. ratchets.py -> unchanged: `RAISE_RE` takes `\S+` and resolves through `words.resolve_id`, so a tagged W resolves. rule_cuts.py, test_rule_cuts.py -> unchanged (`\S+` tokens, resolve_id). dispatch.py, test_dispatch_paths.py -> unchanged unless N5. test_token_tools.py -> unchanged unless N5. test_hooks.py -> N2 (pre-push rows). test_budgets.py -> unchanged (reads words for the ratchet line only). board/answers.py -> unchanged (prints ids). board/board.js -> unchanged (no id pattern; control: 73 hits of `function|\.id\b`). check_coverage.py -> unchanged: ids are opaque and duplicates are counted by string. refs.json -> unchanged (globs). carriers.json -> unchanged. BOOT.md -> unchanged (state line cites ids by text). .claude/skills/boot-diet/SKILL.md -> unchanged (names the tools). measure/tools/seeded.py -> unchanged (comments only, exam zone).

Blind spots (critic.md readers-search line):
- Transitive readers: refs.py through `worklist.py ids` (N2 reads whole lines); ratchets/carry/rule_cuts through `words.resolve_id` (form-agnostic).
- Built path or name: none built from the id.
- Pinned VALUE the plan changes: the regexes listed above, 11 hits in 7 files.
- Short stem: `L-` is in prose everywhere, so it is judged by the regex search, not by the stem.
- Prose out of scope: specs and reviews cite plain ids, which stay valid.
- Out of repo: `C:/QAFactory/memory-archive` build_index ID_RE (named in `forge/specs/20261202-memory-ask-spec.md`; estimate, not in git). Tagged ids are invisible to it until it takes the grammar; a work-list row is owed by the Lead (Q6).
- Stale base: `base <sha8> is origin/main: unknown -- no shell`.

## 4. Siblings (forge/siblings.md axis 1: one road for one action)

- Two writers of the W- id: words.py (caller-given) and serve.py (own max+1). Made one issuer in N1.
- dispatch.py/journal.py t- issue (B14 gap (1)) is the same defect class across clones (L-143 measured t-9284..t-9288 colliding). N5, by Q4.
- journal.py session ids: harness ids, unique per session. The tag is derived from them, so no new id source is added.
- foreign_write rules (b) and (c): unchanged. Road (a) needs no branch switch: the second session writes on the branch it was opened on, and the holder runs `git merge` and named `git add`, both legal.
- The linked-worktree door text in journal.py (`<main checkout>`), words.py and worklist.py (`C:/...`): made one form in N1.

## 5. Forks (questions, with recommendation and cost; none decided)

Q1 -- form and issuer of a W/D/L id (owner: re-opens F109 for ids; W-276).
- (a) A letter assigned per session: `L-157B`. The holder of the Lead's branch issues plain numbers. The Lead gives each other coordinator session a free letter (A..Z, then AA..), and a session with no letter is refused, door "ask the Lead for a letter". Cost: zero clash while one Lead assigns. But it needs an assignment store or a relayed word at each cloud start, the Lead must be reachable before the first id, and two Leads need a rule for who assigns. This is closest to W-276's words and to the clone-letter section of the old forge's offload spec ("123 and 123A", quoted in L-89).
- (b) A tag derived from the session id: `L-157KQZ`, 3 letters of `sha256(FORGE_SESSION)` in base 26. Every session alike, the Lead included; no authority, no store, no network. Cost: ids grow by 3 characters. Residual clash odds for k concurrent sessions are about k(k-1)/2 / 17576 (k=5: 0.06%; 4 letters: 0.002%). A clash is refused at write or join and is then unresolvable without a superseding record. "Letter" reads as "letters".
- (c) A tag of the journal stem: `L-8bd14f5e-1`, a per-session counter. Provenance comes by grep (the id names its session file), and the clash odds are about 3e-9. Cost: 10 characters longer, and the form is unlike W-276.
- (d) A lock-free atomic claim on the remote: each issue pushes a unique commit object to `refs/forge/ids/<id>`, and a refused push means "taken, try n+1". Plain ids are kept with no reader change. Cost: a network round trip per issue, no id offline, and push rights to a custom ref namespace from a cloud host are unmeasured (estimate; one experiment first, CLAUDE.md: push one test ref from a cloud session and from the Windows checkout).
- (e) One issuer: only the Lead's branch issues. Others write their records into their queue file (`forge/specs/reviews/<date>-architect-queue.md`, which exists), and the Lead lands them. Cost: no new form. But the Architect loses the right to write decision records (COORDINATOR Owner's words), and it cannot cite its own new D-id in the same move.
- Rec (b): one road for every session and host, nothing to assign, nothing to measure. The cards are written for (b). Under (a) N1's `tag_of` becomes a lookup with a refusal; under (d) N1 becomes the claim and N2 shrinks to nothing; under (e) N1-N2 drop and N3 is not needed.

Q2 -- the road of records to another session's branch (owner: COORDINATOR rule; L-118's class).
- (a) Own branch plus tool join (N3, N4). Cost: two subcommands (estimate 120-160 lines with tests, not measured) and one more step at each merge. The second session waits for the holder's merge.
- (b) Legalise the status quo: a plain clone of the holder's branch, then a push to it. Cost: the holder's live working copy diverges from its branch. Its next whole-store commit (L-118) drops the pushed records unless it pulls first, and the sealed tail conflicts each time. A scratch clone is outside foreign_write's view.
- (c) A queue file only (Q1 (e)'s road).
- Rec (a).

Q3 -- what a join does when both sides change one field of one record.
- (a) Refuse the whole join, naming id and field; door `set` on one side.
- (b) Ours wins and theirs' value goes into a history note.
- (c) The later history date wins.
- Rec (a): (b) and (c) change a value without its writer's act, against the base_problems spirit, and an owner value never changes without her.

Q4 -- t- ids across clones (sibling, B14 gap (1); L-143).
- (a) The same tag in this spec (N5). Cost: about 5-8 reader files (estimate, command in N5), and branch names grow by 3 characters.
- (b) Out of this spec as its own work-list record and node. Cost: the measured class (L-143) stays open.
- Rec (a), by Fix the class. It is asked because the brief scopes W/D/L.

Q5 -- the board pane's session for an issued W-id.
- (a) `board-<CHECKOUT[:12]>`. Two boards of one checkout path on two machines share a tag (a residual).
- (b) The pane refuses to answer without `FORGE_SESSION` in its environment.
- Rec (a): the owner is one person at one board.

Q6 -- the out-of-repo memory index (`C:/QAFactory/memory-archive` build_index ID_RE) takes the grammar.
- (a) A work-list record for the Lead (another pile's zone, outside git).
- (b) Nothing; the index misses tagged ids.
- Rec (a).

## 5b. Rulings (08.12.2026)

- Q1 (b), the owner's word W-390: a tag derived from the session id (`L-157KQZ`).
- Q2 (a), Q3 (a), Q4 (a), Q5 (a): decided by the Lead as recommended, the owner may cancel.
- Q6: a work-list record for the memory index, held by the owner's word on memory work (W-375); nothing in this spec reads it.

## 6. Small choices closed by the designer

- SC1. Tag letters are upper-case A-Z with no digits, so `L-157KQZ` never reads as a number.
- SC2. The number part is global per prefix (the largest over plain and tagged + 1), never per tag, so a tagged id still sorts in time.
- SC3. N2's words.py cite edit rides with N1 (same file); N2 owns no words.py line.
- SC4. Join order is ours first, then theirs, which keeps the holder's lines stable in the diff.
- SC5. The door path is computed from `--git-common-dir`; on failure the literal `<main checkout>` stands (as journal.py).

## 7. Reading trail and facts

Lead facts used: worklist id (`grep -n "n = max" forge/tools/worklist.py` -> one hit, re-read in `new_record`); linked-worktree refusals (three hits, re-read in `words.py::add`, `worklist.py::locked`, `journal.py::main_root`); readers (quoted, C4); clash (`git log -S"L-155"`, not re-run, no shell).

Facts I added, by reading:
- L-154 (created 14:27:43Z, W-386) and L-155 (created 14:29:41Z, critic source) both exist in forge/worklist.yaml, and L-89 is in_work by 339087cb.
- serve.py issues `W-<max+1>` with 3 retries (serve.py::answer block, `record["id"] = "W-" + ...`).
- `refs.py::list_ids` uses `re.findall(r"L-\d+")`.
- `words.py::CITE_RE` ends in `\b`.
- `words.py::DOOR` and `worklist.py::locked` name `C:/QAFactory/forge2-repo`.
- `journal.py::clone_ids` reads the stores for t- ids only.
- pre-push imports `hio`, so `HIO.tool_module` is available.
- ratchets `RAISE_RE` uses `\S+`.
- F109 and the B14 edges are in spec part5; the clone-letter drop is in forge-hooks-themes.md.
- The current branch is `ccr-8f3f01ea-yyf9dt`, from the dispatch header, not measured.

Estimates (no shell; the Lead runs): N3 size (`wc -l` after build); the t- readers count (N5 command); push rights to `refs/forge/*` from cloud (`git push origin $(git commit-tree HEAD^{tree} -m probe):refs/forge/probe-<task>`, then delete it); `python -B forge/tools/refs.py check` on this file (DoD).

Read: the brief; L-89, L-118, L-143, L-154, L-155, L-156; retro 8bd14f5e; W-276; spec part5 B14 and F109; COORDINATOR Parallel writers and Owner's words; worklist.py (header, store, lock, add, check, reseal, ids); words.py (header, grammar, cite, registry, add); journal.py (header, worktree rule, session_id, clone_ids, issue, collisions); foreign_write.py header; session_start.py (REFUSED, WHERE, main_sync, linked_line); refs.py (LIST_ID, list_ids, key_findings); check_coverage.py whole; serve.py (snapshot, answer issue, priority); carry.py (DECIDER, homes); pre-push (imports, measure_refusal); mechanisms.json rows; siblings.md; designer.md; critic.md readers lines; dispatch.py READER_ROOTS/RECORDS; frame spec section 1 variety walk.
Needed beyond the manifest: none written; read only.
