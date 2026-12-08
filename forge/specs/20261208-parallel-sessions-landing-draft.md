# Parallel sessions: a neighbour's branch lands by git merge, the store tool as merge driver, one door -- designer draft t-9747

status: draft r4 for Lead acceptance; nothing applied. A full rewrite, short, under D-46HOU (one door). Q8-Q10 open (section 5); cards written for the recommended options.
designer: t-9747 (this file; replaces designer t-9732's r3 in place). It replaces N3 and N6 of forge/specs/20261208-parallel-sessions-ids-draft.md (D-43).
manifest-skip: factory/ -- no factory path touched; manifest-skip: exam and memory zones -- non-goals, read only; manifest-skip: carry -- a plan draft of node L-89, no card id (brief).
source: D-46HOU (forge/specs/reviews/20261208-architect-queue.md, L-160JGZ); D-43 (L-89); probe measure/runs/20261208-merge-driver-probe/result.md (incl. criss-cross); verdicts forge/specs/reviews/20261208-parallel-sessions-landing-review.md (t-9736) and -rereview.md (t-9744, G1-G8).
seam: the ids draft writes id grammar, issuers and readers; this file nothing about ids. `.gitattributes` is shared with Go card C1-8 (forge/specs/20261208-go-followups-cards-draft.md): the first to land creates it, the other adds its lines (disjoint sets).

## Revision r4

- D-46HOU (1) one door -> every stop: `git merge --abort`, remove the named cause, `git merge` again -> 1, N2 edges, `words.DOOR`.
- D-46HOU (2) dropped -> `merge --stages`, `--base-read`, Q6, Q1, `words.stages`, `marker_problem`, marker writing, `merge_bytes` markers, node N4, `test_merge_stages_door`, `test_merge_seal_doors` base rows -> removed whole.
- D-46HOU (3), G2 -> the gate `words.merge_block` in `worklist.locked` (all five writes, reseal included) and `words.add` -> N1 (3), N2 (5).
- D-46HOU (4), G1 -> base by shape only; criss-cross is git's -> N2 (1), (3), variety.
- D-46HOU (5) -> containment in `merge3` and `base_problems`; the second-landing row; its third landing -> C1, Q8.
- D-46HOU (6) -> one loss detector, `merge_losses` -> N2 (7). D-46HOU (7), G3 -> state rows read "git stops, abort, cause removed, merge exits 0" -> N2 tests.
- G4 -> I8 rewritten. G5 -> N5 control counted at N5's start. G6 -> operation axis, C2, Q9. G7 -> stale-base line written (section 3). G8 -> cannot-judge rows (N1, N2).
- Lead's note (08.12 hand merge of owner-words.yaml, both sides appended) -> the host row and `test_merge3_words` row 1.

## 0. Contradictions in the brief (reported, not resolved)

- C1. D-46HOU (5) "ordered containment ... in base order" refuses the ordinary third landing. Walk (estimate, not run): record X history [h0]. A adds ha, M adds hm. A lands M -> [h0, ha, hm]. M adds hm2, lands A (base M1 = [h0, hm]) -> [h0, hm, hm2, ha]. A adds ha2, lands M again: base = A's merge commit [h0, ha, hm]; theirs [h0, hm, hm2, ha] holds ha then no hm after it -> not contained in order -> refused. No door settles it (`set` cannot reorder a history). Unordered containment holds the decision's loss guard ("every base entry present on each side and in the result") and lands all three. Q8.
- C2. D-46HOU (3) "the test is the presence of MERGE_HEAD" against one road: `git cherry-pick` runs the same driver and stops with CHERRY_PICK_HEAD, not MERGE_HEAD (t-9744 E4), so a stopped pick reaches the stores with no gate. Q9.
- C3. "A seal failing on a side -> reseal on that side": words.py has no reseal; its seal is the canonical rendering, and `append`'s door is "rewrite it with words.render(records) or restore it from git". Q10.
- C4. "Driver not configured -> the config command ... printed": with no driver no forge code runs at the stop. Printed by the first forge code the stop meets: the gate's refusal (N1 (3)) and the start line (N3). Closed so; no new road.
- C5. The Lead's 08.12 evidence: the hand merge of owner-words.yaml ended by `git merge --continue`. Under D-46HOU no merge is concluded by hand; with the driver set, that merge is clean (host row).

## 1. Scope, invariants, variety

Goal. A neighbour session's branch lands by an ordinary `git merge <ref>`. Git merges every other path, writes the merge commit, refuses over a dirty store and handles criss-cross (probe). The two sealed stores need one pure three-way function each, run by git as merge driver. A stop has one door: `git merge --abort`, remove the cause the stop names, merge again. Nothing reads index stages; no merge is concluded by hand.

What exists (read):
- worklist.py: `parse_store` (shape, markers), `seal_of`, `writable` (seal), `save`, `locked` (linked-tree refusal, lock; passed by all five writes: add, repeat, set, owner-set, reseal), `base_problems` (history by prefix), `git_list(root, ref)`, `cmd_check` (`--base`), `cmd_reseal`.
- words.py (ids N1 merged): `read_registry`, `render`, `registry_findings`, `append(root, rec, session)` (canonical test inline), `add` (linked-tree refusal, lock, `append`).
- journal.py: `git_rc`, `git_text`, `NO_REPO`, `linked` (unknown -> told line, write goes on).
- No root `.gitattributes`. CI runs `worklist.py check --base {base}` and `words.py check` (ci-jobs.json). foreign_write.py `LETTERS` holds no `merge`.
- Measured (git 2.43.0): driver clean -> exit 0, both sides, two parents; dirty store -> exit 2, nothing changed; driver exits 1 -> exit 1; no driver -> exit 1, markers (probe); criss-cross with the driver -> two calls (inner, outer), exit 0, all records; driver python missing or exit 1 unwritten -> work file = ours' bytes (t-9736 M2, M3); driver cwd = work-tree top (M4); add/add -> %O size 0 (M5). Windows not measured.

Invariants touched (change check in a DoD):
- I1. No record lost: every id of base, ours and theirs is in the merged store. Check: `merge3` rows (N1, N2); `base_problems(merged, base)` inside `merge3`; `check --base` red on a merge commit lacking a parent's id (N2 (7)). Residual: a hand-concluded merge that drops a field change and no id passes the detector (D-46HOU (6): one detector, ids).
- I2. Never a silent merge: every two-sided difference has a named rule or stops. Check: coverage and unruled-field rows (N2).
- I3. A store is written whole by its render and passes its seal (worklist `seal_of`; words canonical); the driver writes only on a clean merge. Check: green rows re-read bytes through the store's reader; own-fault row.
- I4. The owner's value never changes without her (B11). Check: owner-source row, `base_problems`.
- I5. B14 rule 3 and foreign_write.py unchanged: the door's commands (`git merge --abort`, `git merge`, `git config`) carry no `LETTERS` row (read). Check: none owed (no edit).
- I6. No rule-file growth: N5's clause no longer than the old. Check: `size_ratchet.py`.
- I8. No store write lands while a merge is in progress in the tree, and `check --base` is red on a merge commit that lost a parent's id; reads stay free of git calls (Q7 (a)), so `view`, `line`, plain `check` and the start's list read ours' bytes mid-merge (named). Check: `test_merge_driver_states`, `test_add_merge_gate`, `test_merge_loss_detector`.

Variety: factory axes 1-13 of the frame spec section 1: none -- forge mechanism, no project, language or surface. Forge variety, held by data:
- host (Windows | Linux): driver command from `sys.executable` in `/` form; no code reads a host name. Windows: first row of N2.
- git version: 2.43.0 measured; older unmeasured (estimate); the host row measures each host.
- tree (main | linked): the driver runs in any tree (Q4 (a)); writes stay main-only (`locked`, `add`).
- store (worklist | words): one `STORES` row each, read by path.
- driver state (clean | absent | refusing | own fault | failing to start | exiting unwritten): every non-clean state is a git stop; the gate refuses writes; one door; a hand conclusion meets the loss detector.
- base (sealed | seal failing | shape failing | absent | several merge bases): read by shape, a seal never read; shape failing -> refused naming the base; absent (%O empty) -> None; several bases -> git's inner driver call builds the base (probe).
- operation (merge | cherry-pick | revert | rebase): Q9; the loss detector covers merge commits only (a pick has one parent: named residual).

Checks added or altered (owner, class): a side's seal or canonical test in the driver -- data, shape; field judge, clash, base id or entry gone -- data, xref; unruled field -- data, shape; the merge gate in every store write -- data, safety (P13); `merge_losses` -- data, xref; `base_problems` history by containment (altered, loosened) -- data, xref, on D-46HOU (5) and Q8; driver config at start -- data, presence; settling a true conflict by `set` on one side -- Lead's judgment, P27.

Direction of error.
- `merge3` errs RED on a side's seal failure, an unruled differing field, a base id or entry gone, a both-sided change, a clash, a base failing shape; it picks a side only by named rules (ours first in order; equal priority or release value -> the side holding the owner's source).
- The driver errs to a stop: every non-clean exit is non-zero and leaves %A as git gave it.
- The gate errs as `journal.linked`: no repository -> no merge (write goes on); other git failure -> `merge state not judged: <why>`, write goes on, CI's `check --base` behind it.
- `merge_losses` errs to `cannot judge`, exit 2, on any git or shape failure.
- The start line never says `ok` without reading the config back.
- One loosening, on D-46HOU (5): `base_problems` judges history by containment, no longer by prefix. Adversarial: an entry inserted between base entries passes it; a hand insertion still fails the seal (`check` red).

Adversarial inputs:
- both append one words record (08.12); one id, two bodies; both `repeat` one record; ours `--priority P2`, theirs `--release yes`; owner-set against agent set, equal value; both `set` state differently; both `--take-over` (`since` differs);
- the landing ping-pong (C1); a base hand-edited (seal failing, shape fine); a side hand-edited; an unknown field; a base record deleted on a side; empty %O; CRLF;
- driver unset; missing python; `false`; an old tool without `merge`; an exception in `merge3`; `reseal` mid-merge (G2); `git add` + `merge --continue` after a stop; a cherry-pick of a store commit.

## 2. Nodes

Order: N1; then N2 (imports N1); N3 after N1 and after ids N4 (session_start.py REFUSED, test_start_tools.py); N5 last (Lead-applied). Ids N1 is merged (707b6f4), so N1 and N2 may start. Narrow pytest targets only.

### N1 words.py: one parse road, the pure merge, the merge gate
- owns: forge/tools/words.py, forge/tests/test_words.py.
- does:
  1. `parse_bytes(raw, name, canonical)` -> (records, error): `read_registry`'s body after the read, moved whole; with `canonical`, also `raw.replace(b"\r\n", b"\n") == render(records)` with `append`'s message unchanged (the inline test, made once). `read_registry` = read + `parse_bytes(raw, REG, False)` (contract unchanged); `append` reads once and calls `parse_bytes(raw, REG, True)`.
  2. `merge3(base, ours, theirs)` -> (records, problems), pure; base `[]` when absent; records immutable (B3).
     - Base record missing on a side -> `<id>: present at the base, gone on <side>`; differing -> `<id>: changed on <side> outside words.py`.
     - Merged = ours, then theirs' records whose id ours lacks, in theirs' order.
     - One id new on both: equal -> one copy; different -> `<id>: clash, two different records` (Q3's door in `DOOR`).
     - Last, red rows of `registry_findings(merged)` held by neither side's own findings are problems (the ids draft's second-superseder check, no copy).
  3. The gate, one home for both stores (worklist imports words):
     - `DRIVER_NAME = "forge-store"`; `DRIVER = '"%s" -B forge/tools/worklist.py merge %%O %%A %%B %%P'`; `driver_want()` = `DRIVER % sys.executable.replace("\\", "/")`.
     - `DOOR` = `door: git merge --abort; remove the cause named above; merge again. A true conflict: set the record on one side to agree. A seal: worklist.py reseal --reason on that side (words: rewrite by words.render or restore from git). A clash: retire the record on one side with its tool, add it again under a fresh id.`
     - `IN_PROGRESS` (data): `(("MERGE_HEAD", "git merge --abort"),)`; under Q9 (b) also `CHERRY_PICK_HEAD`/`git cherry-pick --abort`, `REVERT_HEAD`/`git revert --abort`, `REBASE_HEAD`/`git rebase --abort` (the last two: estimate).
     - `merge_block(root)` -> refusal text or None. Per row `journal.git_rc(root, ["rev-parse", "-q", "--verify", ref], ok=(0, 1))`, first hit wins: rc 1 -> next row; a failure naming `NO_REPO` -> None; another failure -> prints `merge state not judged: <why>`, None; rc 0 -> `<ref> present: a git operation is in progress in this tree; no store write until it ends.` + `DOOR` with the row's abort command; plus, when `git config --get merge.forge-store.driver` differs from `driver_want()`, `the stores' merge driver is not set here: git config merge.forge-store.driver '<want>'` (a git failure there: `driver config not read: <why>`).
     - `add` calls it after the linked-tree refusal, before the lock: `refused: <text>`, exit 2.
- edges: base `b""` -> `[]` (M5). Unknown field -> `registry_findings` red -> new red -> refused. CRLF as LF. A base failing `canonical` but passing shape -> merged (base by shape). Linked tree: `add` refuses as today.
- test (strongest first): `test_words.py`:
  - `test_merge3_words` (table): both append one record at the tail (the 08.12 case) -> union, ours first, findings clean; one id, two bodies -> clash; base record changed on theirs -> refused naming theirs; base record gone on ours -> refused; both supersede one word -> refused; non-canonical base -> merged.
  - `test_add_merge_gate`: a tmp repo stopped by a text conflict on the registry (no driver) -> `add` exit 2, `MERGE_HEAD present`, the door and the config line; file byte-identical; config set to `driver_want()` -> no config line; no repository -> writes; `journal.git_rc` failing (monkeypatched) -> `merge state not judged`, writes (G8). Red before: `add` writes mid-merge (Grep `MERGE_HEAD` over forge `*.py`: 0 hits).
  - `test_parse_bytes_*`: non-canonical -> refused with `append`'s message; CRLF canonical -> accepted; `read_registry` rows unchanged.
- DoD: `python -B -m pytest forge/tests/test_words.py -q -k "merge3 or merge_gate or parse_bytes"`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N2 worklist.py: the pure merge, the driver, the gate in `locked`, the loss detector, .gitattributes
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, .gitattributes (create or add lines: seam), forge/mechanisms.json (rows `forge/tools/worklist.py`, `forge/tools/words.py`).
- does:
  1. `MERGE_RULES` (data, a row per field) and `merge3(base, ours, theirs)` -> (data, problems), pure; arguments parsed stores or None; split into `merge_records`, `merge_record`, `merge_group`, `merge_appended`, each under 60 lines and 3 nesting levels. `schema` equal on all three, else refused; `records` by `id`; `seal` recomputed by render. Per record:
     - `kind`, `topic`, `text`, `source`, `created`, `goal`, `for`: scalar three-way. Equal sides -> that value; one side equal to base -> the other; both changed differently -> `<id> <field>: changed on both sides`. Absent is a value.
     - `state` group (`state`, `probe`, `redecide`, `commit`, `answer`, `reason`, `by`, `since`): one scalar tuple (`state_fields` sets and drops them together).
     - `priority` group (`priority`, `owner_source.priority`, `agent_source.priority`) and `release` group (`release`, `marked_after_tag`, `owner_source.release`, `agent_source.release`): value three-way, members follow the side whose value is taken; both changed to an equal value -> the side holding the `owner_source` key, else ours. An empty source dict dropped (as `change_field`); any other source key unruled.
     - `repeats`, `history`, top-level `reseals`: append-only. `contained(base_list, side_list)`: every base entry, whole, with its count, is on the side (Q8 (a); under (b) also in base order), else `<id> <field>: an entry of the base is gone on <side>`. One side equal to base -> the other whole; else ours, then theirs' entries on neither base nor ours, in theirs' order.
     - A field in no row: kept when equal on all three, else `<id> <field>: no merge rule`.
     Records: base id missing on a side -> refused (I1); new on one side -> appended, ours first; new on both: equal -> one copy, different -> clash. Post-checks: no duplicate id; `REQUIRED`; no field with both sources; `base_problems(merged, base)` empty.
  2. `base_problems`: the history test becomes `contained(base history, head history)`, message `<id>: history lost an entry of the base's` (the pinned `case history` row asserts "history": holds).
  3. `Store = namedtuple("Store", "parse merge3 render ids")`; `STORES = {LIST: Store(sealed_store, merge3, render_data, <ids of data["records"]>), words.REG: Store(words.parse_bytes, words.merge3, words.render, <ids of records>)}`. `sealed_store(raw, name, strict)` = `parse_store` plus, when strict, the `seal_of` test; `writable` calls it (one seal test). `render_data(data)` = `render(data["records"], data["reseals"])`. `merge_bytes(path, o, a, b)` -> (bytes, problems): `o == b""` -> base None; base parsed with `strict=False` (shape only; failure -> `base: <error>`); sides strict (`ours: <error>`, `theirs: <error>`); then the row's `merge3` and render.
  4. Driver: `main` routes `merge <O> <A> <B> <P>` to `driver(args)` before argparse (no usage exit). `driver`: `\` read as `/`; path not in `STORES` -> `driver fault: <path> has no store row`, exit 2; problems -> `conflict: <path>: <problem>` each, exit 1; any exception -> `driver fault: <why>`, exit 2; every non-zero exit prints `words.DOOR` and writes nothing; clean -> %A written (tmp + `os.replace`), `merged <path>: <n> records`, exit 0. It writes git's temp file, never the store, and passes no gate.
  5. The gate: `locked` calls `words.merge_block(root)` after the linked-tree refusal, before the lock: `Refuse(text)`. All five writes pass `locked` (Grep `locked(root`: 5), reseal included (G2).
  6. `git_list(root, ref, rel=LIST, parse=parse_store)`: one blob reader for any store path (R5 (a)); callers `cmd_check`, `cmd_reseal` unchanged; (7) passes the row's shape parse.
  7. `merge_losses(root, base)`, under `cmd_check --base`: per commit of `git rev-list --merges <base>..HEAD` and per parent (`git rev-list --parents -n 1 <c>`), per `STORES` path: an id at the parent missing at the commit -> red `<path>@<c8>: <id> of parent <p8> is gone`; store absent at the parent -> nothing; absent at the commit, present at a parent -> red `<path>@<c8>: store gone`. Ids only. Any git or shape failure -> `cannot judge: <why>`, exit 2 (G8).
  8. `.gitattributes`: `forge/worklist.yaml merge=forge-store`, `forge/owner-words.yaml merge=forge-store`, a comment naming `worklist.py merge`.
  9. mechanisms.json: `forge/tools/worklist.py` protects gains "a neighbour's branch lands by git merge with this tool as the stores' merge driver; a stopped merge has one door: abort, remove the cause, merge again; no store write while a merge is in progress; check --base is red on a merge that lost an id"; origin gains D-43, D-46HOU, L-89; cost gains "merge3, driver, gate, loss detector: about 220 lines with tests (estimate)"; pays, detector, skip gain "the merge rows under ci:tests". `forge/tools/words.py` protects gains "the registry merges by union; add refuses while a merge is in progress"; origin D-43, D-46HOU; cost "merge3, gate about 70 lines (estimate)".
- edges, each with its invariant; every stop ends by the one door:
  - Driver not configured -> git's text merge stops (probe, M1). Writes refused with the door and the config command; cause removed by running it (or a session start, N3). I2, I8.
  - Driver failing to start (missing python, sh 127; an old tool without `merge`, argparse 2; an import error) or exiting non-zero unwritten -> stop, work file = ours' bytes (M2, M3). Writes refused; the config line when the config differs from this python. A hand conclusion -> CI's `check --base` red when theirs added an id (I1 residual otherwise). I1, I8.
  - Driver refusing, true conflict -> abort; `set` the record on one side to agree; for a time-stamped tuple (`since`: two `--take-over`s never compare equal) a hand edit of ours' state group to equal theirs', then `reseal --reason` (it judges only priority and release keys against HEAD); a named-path commit; merge again. I2.
  - Seal failing on ours -> abort; the Lead reads the diff; `reseal --reason` (words: Q10); `git commit -m <msg> -- <store>`; merge again. On theirs -> the neighbour does so on its branch. I3.
  - Clash -> Q3. Base failing shape -> refused naming `base`; with the driver set, criss-cross bases come from git's inner call (probe). I2.
  - Driver own fault -> exit 2, %A untouched -> as failing to start. I3, I8.
  - Dirty store -> git exit 2, nothing changed (probe); door: commit the stores by named path, then merge. I3.
  - One side only changed a store -> git takes it whole, no driver call.
  - Windows unmeasured: `/`-form python through git's sh, driver cwd, line ends of %O/%A/%B (CRLF read as LF) are rows of the host test; the gate and the loss detector hold whatever the driver does. I2, I8.
  - Field with no rule -> kept only when equal on all three, else refused naming id and field. I2.
- test (strongest first): `test_worklist.py`. Git rows share one module-scoped world (base, ours, theirs commits with both stores and `.gitattributes`), each row in its own `git clone`; pure `merge3` cases are table rows.
  - `test_merge_driver_host` (Windows stays the first row): config `merge.forge-store.driver` = `words.driver_want()`; both sides ran `worklist.py add` and `words.py add`; `git merge` exits 0, both stores hold both sides' records, two parents, `check --base <ours pre-merge>` and `words.py check` green; again by `git -C forge merge`. CI on Linux; the Lead runs this target on the owner's Windows machine and records it under measure/runs (estimate until then).
  - `test_merge_landing_twice` (D-46HOU (5)): both sides `repeat` one record before each landing; A lands M, M lands A, A lands M again: each exits 0, `check --base <ours pre-merge>` green. Red before: the prefix rule refuses the second; ordered containment the third (Q8 (b)).
  - `test_merge_driver_states`, a row per state: unset; `"/no/such/python" -B forge/tools/worklist.py merge %O %A %B %P`; `false`; real driver on a true conflict; real driver with ours hand-edited; real driver on a clash. Each: git exit 1; `worklist.py add`, `worklist.py reseal --reason x` and `words.py add` exit 2 naming the door (the first two rows also print the config command); store bytes unchanged; `git merge --abort`; the cause removed (the printed config command; the same; config set; `set` on ours to agree, commit; `reseal` on ours, commit; retire and re-add on ours, commit); `git merge` exits 0; `check --base <pre-merge>` green. Red before: reseal exits 0 mid-merge (t-9744 E1).
  - `test_merge_loss_detector`: stopped with `false`, then `git add` + `git merge --continue` -> `check --base <pre-merge>` red naming theirs' id and its parent; a clean driver merge -> green; a parent's store failing shape -> `cannot judge`, exit 2; `git rev-list` failing (monkeypatched) -> `cannot judge`, exit 2 (G8).
  - `test_merge_driver_own_fault`: in-process `main(["merge", O, A, <missing B>, LIST])` and a path not in `STORES` -> exit 2, A byte-identical, door printed.
  - `test_merge3_both_sides`: both `repeat` -> both repeats, history union, `base_problems` empty; `--priority P2` against `--release yes` -> `agent_source` holds both keys; owner-set against agent set, equal value -> owner's source kept; base seal failing, shape fine -> merged.
  - `test_merge_seal_sides`: theirs hand-edited -> exit 1 naming theirs; ours likewise; a words side non-canonical -> exit 1 naming it.
  - `test_merge_true_conflict`: both set `state` differently -> exit 1, id and field named, %A byte-identical.
  - `test_merge_rules_cover_fields`: a record through add, repeat, every `set` state, `--take-over`, `--priority`, `--release`, owner-set carries only keys `MERGE_RULES` names; unknown differing field -> `no merge rule`; equal everywhere -> kept.
  - `test_merge_dirty_store`: exit 2, store bytes identical. `test_git_list_path`: owner-words.yaml read with the words parser; missing path -> None.
- DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "merge or git_list"`, `python -B forge/tools/worklist.py check`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N3 session_start.py: the driver set at every start, the landing pointer
- owns: forge/hooks/session_start.py, forge/tests/test_start_tools.py, forge/mechanisms.json (row `forge/hooks/session_start.py`, after N2).
- does:
  1. `driver_text(root)` -> `merge driver: ok | set | not set (<why>) | ? (<why>)`, the `?` form of `git_hooks_text` (AR-27, AR-28: `?` with its reason, never a zero): budget spent -> `? (not collected: start budget)`; `words` loaded lazily via `HIO.tool_module`, failure -> `? (words.py: <exc>)`; main checkout from `HIO.main_checkout(root, GIT_WAIT_S)`; `git config --get merge.forge-store.driver` equal to `driver_want()` -> `ok`; else `git config merge.forge-store.driver <want>`: exit 0 -> `set`, else `not set (<git's first line>)`. Main checkout or linked worktree (common config); idempotent.
  2. `compose` builds the hooks line as `hooks_text(root) + "; " + driver_text(root)`; `hooks_text` and `git_hooks_text` stay byte-equal (their pins in test_hooks.py hold); never cut.
  3. Docstring "It prints only" -> "It prints, sweeps worktrees (8) and sets the stores' merge driver in the git config (D-43)"; the hooks line form gains `; merge driver: <state>`.
  4. `WHERE` gains: "landing: git merge <ref>; on a stop: git merge --abort, remove the cause it names, merge again -- a neighbour's branch" (about 115 B; WHERE goes from 9 lines to 10, about 725 B to 841 B, within the test_hooks pin of 10 lines and 1000 B).
  5. mechanisms.json `forge/hooks/session_start.py`: protects gains "the stores' merge driver is set in every clone at start (D-43)"; cost gains "up to two git config calls per start, inside the start budget".
- edges: no git or repository -> `? (<why>)`, exit 0. Two starts at once -> one sets, the other reads `not set (could not lock config file)` or `ok`; the next start settles. A venv python -> latest start wins. A path with a space -> quoted. A clone never started by the hook -> N2's first edge.
- test: `test_start_tools.py`: `test_driver_text_*`: unset -> `set`, value equal to `words.driver_want()`; second call -> `ok`, config unchanged; non-repository -> `?`; budget spent -> not collected; `config` failing -> `not set (...)`. `test_where_landing_line`: the line present in `WHERE`.
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k "driver_text or where_landing"`, `python -B -m pytest forge/tests/test_hooks.py -q -k "where_to_look or session_start"`, `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/refs.py check`.

### N5 The rule clause (Lead-applied; Q5)
- owns: forge/COORDINATOR.md (Parallel writers line "A session that writes in the main checkout not on the Lead's behalf ...", as it stands).
- does: the clause "sends its commit straight to origin/main by its own road, or puts its records through a `w/<...>` branch" (104 B) becomes "keeps its records on its own branch; the holder lands it by `git merge <ref>` (stores: merge driver)" (100 B; `wc -c`, critic t-9736). The commit carries `rule-reworded:` (`forge/tools/rule_cuts.py`). CLAUDE.md not edited.
- edges: `size_ratchet.py` over a ceiling -> the clause shortens, never a ceiling raise (owner's word).
- test: Grep `git merge <ref>` in COORDINATOR.md -> 1 hit (0 before). Control (G5): Grep `git merge` -i over forge less specs, counted at N5's start, then that count plus COORDINATOR.md.
- DoD: `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/rule_cuts.py`, `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

Critic t-9736's `dispatch.py context` counts (worklist.py 18, words.py 10, session_start.py 7, mechanisms.json 4, COORDINATOR.md 24, .gitattributes 0) stand as the Lead's list. My Grep: case-insensitive, repo less forge/specs, logs, measure/runs, measure/seeded and the two stores (READER_ROOTS less RECORDS, plus README.md, .codex).

- worklist.py -- `worklist\.py|import worklist|tool_module\("worklist"\)`: 24 files, 85 hits.
  - Prose, unchanged: boot-diet SKILL.md, CLAUDE.md, README.md, plan.json, carriers.json, ci-jobs.json (`check --base {base}` unchanged; it gains red rows, no flag).
  - Code, unchanged: serve.py (subprocess writes: a mid-merge refusal is an exit 2 it already shows), foreign_write.py, mods/worklist (register.tsx, plugin.json, marketplace.json), carry.py, refs.py (`ids`), retro.py, words.py (`WORKLIST`); session_start.py's `read_store` read (unchanged).
  - Tests, unchanged: test_hooks.py, test_refs.py, test_words.py.
  - Changed: COORDINATOR.md -> N5; mechanisms.json -> N2; test_worklist.py -> N2; session_start.py, test_start_tools.py -> N3 (they read words, not worklist, for the driver).
- words.py -- `words\.py|import words|tool_module\("words"\)`: 22 files, 49 hits.
  - Unchanged: PRINCIPLES.md, calibration.md, README.md, COORDINATOR.md, plan.json, ci-jobs.json; answers.py, refs.py, ratchets.py, carry.py (`read_registry` contract kept); serve.py and test_serve.py (subprocess `add`: a refusal is exit 2); journal.py, retro.py, pre-push, test_token_tools.py.
  - Changed: test_words.py -> N1; worklist.py -> N2 (`parse_bytes`, `merge3`, `merge_block`, `DOOR`, `driver_want`); session_start.py, test_start_tools.py -> N3 (`driver_want`); mechanisms.json -> N2.
- session_start.py -- `session_start\.py|session_start\b`: 13 files, 36 hits. Unchanged: settings.json, .codex/hooks.json (command only); session-handoff SKILL.md, COORDINATOR.md, plan.json (prose); budget.py; journal.py, snapshot.py, test_token_tools.py (named only); test_hooks.py (pins on `hooks_text`, `git_hooks_text` and `WHERE`'s cap hold). Changed: mechanisms.json, test_start_tools.py -> N3.
- mechanisms.json -- `mechanisms\.json`: 6 files, 13 hits. builder.md, factory/RULES.md, COORDINATOR.md -> unchanged (prose); size_ratchet.py, test_budgets.py -> unchanged (keys unchanged).
- COORDINATOR.md -- the 24 `context` readers (critic t-9736 list), each unchanged: the replaced clause (`straight to origin/main`) hits COORDINATOR.md only (Grep -o, 1). budgets.json `rules_coordinator`: the file shrinks 4 B; rule-cuts.json read by rule_cuts.py in N5's DoD.
- .gitattributes -- `gitattributes` over READER_ROOTS less RECORDS: 0 (control: the same call found `mechanisms\.json` in 6 files). Readers: git; Go card C1-8 (seam). No mechanism row owed (size_ratchet `MECH` holds no root file, critic t-9736).
- New names -- `def (merge3|merge_block|parse_raw|merge_losses|contained|driver)\b|\b(MERGE_RULES|STORES|DRIVER|MERGE_DOOR)\b` over forge `*.py`: 1 hit, secret_scan.py `parse_raw` (so N1 names its function `parse_bytes`: 0 hits; control `def (read_store|writable|locked)` -> worklist.py 3).

Blind spots (critic.md readers-search line):
- Transitive: callers of `locked` (add, repeat, set, owner-set, reseal) and of `add` (CLI, serve.py subprocess) gain one refusal; `read_registry` callers keep the contract; `base_problems` callers (`cmd_check`, `merge3`) read a looser history test (named).
- Built path or name: git builds the driver call from `.gitattributes` and `merge.forge-store.driver`; `forge/tools/worklist.py` resolves at the work-tree top (M4; Windows: host row).
- Pinned VALUE: test_hooks `WHERE` cap (10 lines, 1000 B: holds at 10, about 841 B); the `case history` row of test_worklist (asserts "history": holds); `hooks_text` pins (unchanged).
- Short stem: `merge` is common; `"merge"|def merge` over forge tools, hooks, tests: no clash (r3 count, critic-verified).
- Prose out of scope: specs and reviews naming `--stages` stay history.
- Stale base: environment check is outside this role's tools -- a tier with Bash is needed; the Lead's `context` run states `base <sha8> is origin/main: yes|no` (t-9744 measured 5cb2fa39: no; touched files unchanged to its HEAD).

## 4. Siblings (forge/siblings.md axis 1: both stores through one road)

- Write roads walked: worklist five, all through `locked` (reseal included, G2); words one, `add` -> `append`. Both call the one `words.merge_block`; one `DOOR`; one config text (`driver_want`).
- Merge: one `merge3` form per store, one `STORES` row each, one `merge_bytes`, one driver CLI, one blob reader (`git_list`), one loss detector over `STORES`.
- Seal doors alike: ours reseals, theirs reseals on its branch (words: Q10); base never sealed-judged.
- Test order: N2 sets the driver from `words.driver_want()`; N3 pins the start writes the same value.

## 5. Lead rulings and forks

Standing (08.12.2026): Q3 (clash: retire on one side, add again under a fresh id); Q4 (a) (the driver in a linked worktree too); Q5 (a) (this draft owns N5 and the WHERE pointer); Q7 (a) (writes gated, reads free of git calls); F4 (the words half in N1). Withdrawn by D-46HOU: Q1, Q2, Q6.

Open forks (cards written for the recommended option):
- Q8. Order in append-only lists (C1). (a) recommended: containment unordered -- every base entry, whole, with its count, on each side and in the result; result ours first. Cost: none in code; `base_problems` loses its order test (named loosening). (b) D-46HOU's ordered containment as worded: the third landing of a ping-pong is refused with no door (C1). (c) ordered containment plus a canonical order of new entries (by entry `ts`, then canonical JSON): keeps order, about 25 lines; clock skew across hosts can reorder base entries and refuse (estimate).
- Q9. The operation axis (C2, G6). (a) the gate reads MERGE_HEAD only, as D-46HOU words it; a stopped pick or revert reaches the stores ungated (named residual). (b) recommended, one road: `IN_PROGRESS` rows for CHERRY_PICK_HEAD, REVERT_HEAD, REBASE_HEAD, each with its abort command. Cost: up to 4 `rev-parse` calls per write, one test row (cherry-pick, measured E4; the others estimate). Either way the loss detector sees merge commits only.
- Q10. The words side of "reseal on that side" (C3). (a) recommended: `append`'s existing door (rewrite by `words.render` or restore from git), named in `DOOR`; no new command (non-goal: no new road). (b) `words.py reseal`: a new write road and a trail field the registry lacks.

## 6. Small choices closed by the designer

- SC1. One driver name and CLI for both stores, chosen by %P via `STORES`. SC2. Relative script path, `/`-form `sys.executable`, quoted (M4).
- SC3. The gate, `DRIVER` and `DOOR` live in words.py: worklist imports words, so one home serves both writers and the start hook.
- SC4. The gate sits in `locked` and `add` (the functions every write already passes, beside the linked-tree refusal), before the lock and before any parse: a marker error never shows `writable`'s reseal door mid-merge.
- SC5. Ours first, then theirs' new records and entries in theirs' order. SC6. `merge3` pure. SC7. The driver bypasses argparse.
- SC8. `merge_losses` judges ids only, in `check --base` (CI runs it); words judged there via `STORES`.
- SC9. One module-scoped git world, a clone per row; `false` stands for a driver exiting unwritten. SC10. Node names N1, N2, N3, N5 kept from r3 (N4 dropped by D-46HOU).

## 7. Reading trail and facts

Lead and critic facts: the probe (`cat measure/runs/20261208-merge-driver-probe/result.md`, criss-cross rows); critic t-9736 runs M1-M6 (git 2.43.0); t-9744 E1-E4 (scratch t-9744-1: e1.sh, e2.sh, e3.sh); clause `wc -c` 104 and 100; `dispatch.py context` readers 18/10/7/4/24/0; WHERE about 725 B (critic t-9736).

Facts I added, by reading (Read, Grep with positive controls):
- worklist.py: `parse_store`, `writable`, `save`, `locked`, `base_problems`, `git_list`, `cmd_check`, `cmd_reseal`, `build_parser`, `main`; `locked(root` 5 call sites (add, repeat, set, owner-set, reseal), `save(` the same 5.
- words.py: `read_registry`, `render`, `registry_findings`, `append(root, rec, session)`, `add`; words imports journal only.
- journal.py: `git_rc`, `git_text`, `NO_REPO`, `linked`, `take_lock`, `door`.
- foreign_write.py `LETTERS`: no `merge`. ci-jobs.json: the two check rows. No root `.gitattributes` (Glob; control: forge/specs/.gitattributes found).
- `MERGE_HEAD` over forge `*.py`: 0 (control: `locked\(root` 5 in the same call). `git merge` -i over forge less specs: 2 files (the two stores). COORDINATOR.md clause present (Grep -o).
- test_hooks.py `test_where_to_look_block_never_cut`: `<= 10` lines, `<= 1000` B; WHERE today 9 lines (read). test_worklist.py `case history` row asserts "history".
- D-46HOU and D-43 records (owner-words.yaml) and the queue section L-160JGZ read whole; verdict t-9744 read whole.

Estimates (no shell; the Lead runs them): Windows rows (host test on the owner's machine); C1's walk (`test_merge_landing_twice` measures it); REVERT_HEAD and REBASE_HEAD behaviour; whether git writes MERGE_HEAD before a driver runs (the driver passes no gate either way); this file's size (`wc -c`; about 37,000 B by Grep line-length bands, under 40,000); `refs.py check`.

Needed beyond the manifest: none written; read only.
