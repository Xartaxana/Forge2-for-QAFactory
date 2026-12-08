# Parallel sessions: a neighbour's branch lands by git merge, the store tool as merge driver, one door -- designer draft t-9755JGZ

status: draft r5 for Lead acceptance; nothing applied. Fix round of critic t-9752JGZ (B1, B2, F1-F9) under the Lead's rulings of 08.12, D-46HOU and D-48HOU. Section 1 is touched, so the file is written whole (designer rule: a revision touching section 1 is a full rewrite); N3, N5, sections 4 and 6 keep r4's text apart from the lines the block names.
designer: t-9755JGZ (this file, r5 in place of designer t-9747's r4). It replaces N3 and N6 of forge/specs/20261208-parallel-sessions-ids-draft.md (D-43).
manifest-skip: factory/ -- no factory path touched; manifest-skip: exam and memory zones -- non-goals, read only; manifest-skip: carry -- a plan draft of node L-89, no card id (brief).
source: D-46HOU, D-48HOU (forge/specs/reviews/20261208-architect-queue.md, L-160JGZ); D-43 (L-89); probe measure/runs/20261208-merge-driver-probe/result.md (incl. criss-cross); verdicts forge/specs/reviews/20261208-parallel-sessions-landing-review.md (t-9736), -rereview.md (t-9744, G1-G8), -r4-review.md (t-9752JGZ, B1, B2, F1-F9).
seam: the ids draft writes id grammar, issuers and readers; this file nothing about ids. `.gitattributes` is shared with Go card C1-8 (forge/specs/20261208-go-followups-cards-draft.md): the first to land creates it, the other adds its lines (disjoint sets).

## Revision r5

- B1 -> the clash is unreachable under the tagged id grammar (`journal.next_id`: number + `tag_of(session)`, both stores): a named residual; if met, the stop's door is a by-hand removal of the record on one side by the Lead, then `worklist.py reseal --reason` or `words.render` -> `DOOR`, N1 (2), N2 (1) and edges, states row 6 (stop + door text), section 5.
- B2 -> each side runs `set <id> --note <n>` before each landing (`hist` writes `history`), three landings (D-48HOU), `check --base` green after each -> `test_merge_landing_three` (renamed from `_twice`); `test_merge3_both_sides` (repeats union; notes -> history union).
- Q8 (a) by D-48HOU -> unordered containment with counts in `merge3` and `base_problems`; options (b), (c) and every "under (b)" branch dropped -> C1, N2 (1), (2), direction of error, checks, section 5.
- F1 -> the stale-base line carries t-9752's measurement; the code facts this round leans on re-read at 7de012c6 -> section 3, section 7.
- F2 -> REVERT_HEAD and REBASE_HEAD measured (t-9752); a cherry-pick row in `test_add_merge_gate`; squash, stash pop and am -3 a named residual (owner lead), no index read -> variety (operation), I8, C7.
- F3 -> the variety line on several bases qualified: it holds under unordered containment -> variety (base).
- F4 -> the hand-edit door for a time-stamped state tuple cut, reported as C6; states row 4 names states `set` can agree -> section 0, N2 edges, states row 4.
- F5 -> `git config --get` with `ok=(0, 1)`, rc 1 read as "differs"; rows 1-3 print the config line -> N1 (3), states rows.
- F6 -> one parse call form `parse(raw, name, strict)`; `git_list` defaults to `sealed_store` -> N2 (3), (6), (7).
- F7 -> I8 worded on the refs of `IN_PROGRESS`, with its residuals -> I8.
- F8 -> I9 names AR-13/AR-14 and how each is kept -> section 1.
- F9 -> `test_merge_seal_sides` "ours likewise" cut; `test_merge_true_conflict` cut, its id-and-field assertion moved into states row 4; `DOOR` takes the abort command by a `%s` slot -> N1 (3), N2 (4), tests.
- Siblings -> every `DOOR` clause and states row walked against the roads the tools have (`set`, `reseal`, `words.render`, the config command, a by-hand edit named as such); every row naming history or repeats walked (`case history` holds) -> N2 tests, adversarial inputs.
- r4's revision block stays in git history (14aa3ca), cut here for size.

## 0. Contradictions in the brief (reported, not resolved)

- C1. D-46HOU (5) "ordered containment ... in base order" refused the ordinary third landing (A lands M -> [h0, ha, hm]; M adds hm2, lands A -> [h0, hm, hm2, ha]; A adds ha2, lands M again over base [h0, ha, hm]: no order satisfies both lists). Answered: D-48HOU (a), unordered containment with counts; `test_merge_landing_three` measures the walk.
- C2. D-46HOU (3) "the test is the presence of MERGE_HEAD" against one road: cherry-pick, revert and rebase run the same driver and stop with their own `*_HEAD` (t-9744 E4; t-9752 Trail). Answered: Q9 (b), the Lead's (D-48HOU: not objected).
- C3. "A seal failing on a side -> reseal on that side": words.py has no reseal; its seal is the canonical rendering, and `append`'s door is "rewrite it with words.render(records) or restore it from git". Answered: Q10 (a), the Lead's.
- C4. "Driver not configured -> the config command ... printed": with no driver no forge code runs at the stop. Printed by the first forge code the stop meets: the gate's refusal (N1 (3)) and the start line (N3). Closed so; no new road.
- C5. The Lead's 08.12 evidence: the hand merge of owner-words.yaml ended by `git merge --continue`. Under D-46HOU no merge is concluded by hand; with the driver set, that merge is clean (host row).
- C6. (t-9752 F4) D-46HOU (1) "a true conflict -> set on one side to agree" has no road for a state tuple holding `by` and `since`: `in_work_fields` and `take_over` write `since` = now (read), so two sides that each set or took over `in_work` never agree by `set`. r4's door (a hand edit of the state group, then `reseal --reason`) is no road D-46HOU names: cut. The cards keep D-46HOU's door; states row 4 uses states `set` can agree (done, dropped, held; never in_work). For the Lead, options: (a) such a stop is settled by the Lead's word per case; (b) both sides `set` one agreeable state, the neighbour on its branch (a two-sided door); (c) a merge rule for `by`/`since` (e.g. the newer `since` wins): a rule D-46HOU does not name, the Architect's.
- C7. (t-9752 F2) The designer rule "a residual of this class is a node with owns and a test" against the Lead's ruling and the non-goal "no new node": `git merge --squash`, `git stash pop` and `git am -3` run the driver and stop with 3 unmerged entries and none of the four refs (t-9752 Trail), so their stopped trees pass the gate and no merge commit reaches the loss detector. Written as the Lead ruled: a named residual, owner lead. Options for the owner: (a) the residual (ruled); (b) a gate row reading unmerged entries (`git ls-files -u`): an index read, the Architect's word against D-46HOU (2); (c) a path row for am's `rebase-apply` directory (present after the stop, t-9752): covers am only.

## 1. Scope, invariants, variety

Goal. A neighbour session's branch lands by an ordinary `git merge <ref>`. Git merges every other path, writes the merge commit, refuses over a dirty store and handles criss-cross (probe). The two sealed stores need one pure three-way function each, run by git as merge driver. A stop has one door: `git merge --abort`, remove the cause the stop names, merge again. Nothing reads index stages; no merge is concluded by hand.

What exists (read):
- worklist.py: `parse_store` (shape, markers), `seal_of`, `writable` (seal), `save`, `locked` (linked-tree refusal, lock; passed by all five writes: add, repeat, set, owner-set, reseal), `base_problems` (history by prefix), `git_list(root, ref)` (`parse_store` inline), `cmd_check` (`--base`), `cmd_reseal`. `set <id> --note <n>` with no `--state` appends to `history` (`hist`); `repeat` appends to `repeats` and writes `history` only when it reopens a closed record; `in_work` and `--take-over` write `by`, `since` = now.
- words.py (ids N1 merged): `read_registry`, `render`, `registry_findings`, `append(root, rec, session)` (canonical test inline), `add` (linked-tree refusal, lock, `append`).
- journal.py: `git_rc`, `git_text`, `NO_REPO`, `linked` (unknown -> told line, write goes on); `next_id` = `<prefix>-<n><tag_of(session)>`, refused with no session (worklist `new_record` and words `add` both call it).
- No root `.gitattributes`. CI runs `worklist.py check --base {base}` and `words.py check` (ci-jobs.json). foreign_write.py `LETTERS` holds no `merge`.
- Measured (git 2.43.0): driver clean -> exit 0, both sides, two parents; dirty store -> exit 2, nothing changed; driver exits 1 -> exit 1; no driver -> exit 1, markers (probe); criss-cross with the driver -> two calls (inner, outer), exit 0, all records; driver python missing or exit 1 unwritten -> work file = ours' bytes (t-9736 M2, M3); driver cwd = work-tree top (M4); add/add -> %O size 0 (M5). Stops of cherry-pick, revert, rebase leave CHERRY_PICK_HEAD, REVERT_HEAD, REBASE_HEAD; `merge --squash`, `stash pop`, `am -3` run the driver and leave none of the four; `git config --get` of an unset key exits 1 (t-9752 Trail). Windows not measured.

Invariants touched (change check in a DoD):
- I1. No record lost: every id of base, ours and theirs is in the merged store. Check: `merge3` rows (N1, N2); `base_problems(merged, base)` inside `merge3`; `check --base` red on a merge commit lacking a parent's id (N2 (7)). Residuals: a hand-concluded merge that drops a field change and no id passes the detector (D-46HOU (6): one detector, ids); the clash door's by-hand removal is the Lead's act (named).
- I2. Never a silent merge: every two-sided difference has a named rule or stops. Check: coverage and unruled-field rows (N2).
- I3. A store is written whole by its render and passes its seal (worklist `seal_of`; words canonical); the driver writes only on a clean merge. Check: green rows re-read bytes through the store's reader; own-fault row.
- I4. The owner's value never changes without her (B11). Check: owner-source row, `base_problems`.
- I5. B14 rule 3 and foreign_write.py unchanged: the door's commands (`git merge --abort`, `git merge`, `git config`) carry no `LETTERS` row (read). Check: none owed (no edit).
- I6. No rule-file growth: N5's clause no longer than the old. Check: `size_ratchet.py`.
- I8. No store write lands while an operation is stopped in the tree with a ref of `IN_PROGRESS` (merge, cherry-pick, revert, rebase), and `check --base` is red on a merge commit that lost a parent's id. Residuals (named, owner lead): a merge still running shares no lock with the store tools; a stopped `merge --squash`, `stash pop` or `am -3` leaves none of the refs (t-9752), so its writes pass and no merge commit reaches the detector (C7). Reads stay free of git calls (Q7 (a)), so `view`, `line`, plain `check` and the start's list read ours' bytes mid-merge (named). Check: `test_merge_driver_states`, `test_add_merge_gate` (merge and cherry-pick rows), `test_merge_loss_detector`.
- I9. AR-13, AR-14 (one reader, one writer per store): the driver writes store bytes through git, and `sealed_store`/`parse_bytes` read blobs. Kept: one parser per store (worklist `parse_store`, wrapped by `sealed_store`; words `parse_bytes`, under `read_registry` and `append`); every writer renders through its store's `render` (`save`, `append`, the driver by `STORES[path].render`). Check: green driver rows re-read the written bytes through the store's reader (I3); no parse call in the new code outside `sealed_store`/`parse_bytes` (review).

Variety: factory axes 1-13 of the frame spec section 1: none -- forge mechanism, no project, language or surface. Forge variety, held by data:
- host (Windows | Linux): driver command from `sys.executable` in `/` form; no code reads a host name. Windows: first row of N2.
- git version: 2.43.0 measured; older unmeasured (estimate); the host row measures each host.
- tree (main | linked): the driver runs in any tree (Q4 (a)); writes stay main-only (`locked`, `add`).
- store (worklist | words): one `STORES` row each, read by path.
- driver state (clean | absent | refusing | own fault | failing to start | exiting unwritten): every non-clean state is a git stop; the gate refuses writes; one door; a hand conclusion meets the loss detector.
- base (sealed | seal failing | shape failing | absent | several merge bases): read by shape, a seal never read; shape failing -> refused naming the base; absent (%O empty) -> None; several bases -> git's inner driver call builds the base (probe). This holds under unordered containment (D-48HOU); an ordered rule would refuse a criss-cross of two ping-pong landings (t-9752 F3, a trace).
- operation (merge | cherry-pick | revert | rebase | merge --squash | stash pop | am -3): the first four by `IN_PROGRESS` rows (Q9 (b), measured); the last three stop with none of the refs: named residual, owner lead, no index read (C7). The loss detector covers merge commits only (a pick, squash or am commit has one parent: named residual).

Checks added or altered (owner, class): a side's seal or canonical test in the driver -- data, shape; field judge, clash, base id or entry gone -- data, xref; unruled field -- data, shape; the merge gate in every store write -- data, safety (P13); `merge_losses` -- data, xref; `base_problems` history by unordered containment with counts (altered, loosened) -- data, xref, on D-48HOU; driver config at start -- data, presence; settling a true conflict by `set` on one side -- Lead's judgment, P27 (none for an `in_work` tuple: C6); removing a clashing record by hand -- Lead's judgment, P27.

Direction of error.
- `merge3` errs RED on a side's seal failure, an unruled differing field, a base id or entry gone, a both-sided change, a clash, a base failing shape; it picks a side only by named rules (ours first in order; equal priority or release value -> the side holding the owner's source).
- The driver errs to a stop: every non-clean exit is non-zero and leaves %A as git gave it.
- The gate errs as `journal.linked`: no repository -> no merge (write goes on); other git failure -> `merge state not judged: <why>`, write goes on, CI's `check --base` behind it.
- `merge_losses` errs to `cannot judge`, exit 2, on any git or shape failure.
- The start line never says `ok` without reading the config back.
- One loosening, on D-48HOU: `base_problems` judges history by unordered containment with counts, no longer by prefix. Adversarial: an entry inserted between base entries, or the base's order changed, passes it; a hand insertion still fails the seal (`check` red).

Adversarial inputs:
- both append one words record (08.12); one id, two bodies (residual); both `repeat` one open record (`repeats` only); both `set --note` one record (`history`); ours `--priority P2`, theirs `--release yes`; owner-set against agent set, equal value; both `set` state differently; both `--take-over` (`since` differs: C6);
- the three landings (C1); a base hand-edited (seal failing, shape fine); a side hand-edited; an unknown field; a base record deleted on a side; empty %O; CRLF;
- driver unset; missing python; `false`; an old tool without `merge`; an exception in `merge3`; `reseal` mid-merge (G2); `git add` + `merge --continue` after a stop; a cherry-pick of a store commit; a squash, stash pop or am -3 of one (residual).

## 2. Nodes

Order: N1; then N2 (imports N1); N3 after N1 and after ids N4 (session_start.py REFUSED, test_start_tools.py); N5 last (Lead-applied). Ids N1 is merged (707b6f4), so N1 and N2 may start. Narrow pytest targets only.

### N1 words.py: one parse road, the pure merge, the merge gate
- owns: forge/tools/words.py, forge/tests/test_words.py.
- does:
  1. `parse_bytes(raw, name, canonical)` -> (records, error): `read_registry`'s body after the read, moved whole; with `canonical`, also `raw.replace(b"\r\n", b"\n") == render(records)` with `append`'s message unchanged (the inline test, made once). `read_registry` = read + `parse_bytes(raw, REG, False)` (contract unchanged); `append` reads once and calls `parse_bytes(raw, REG, True)`.
  2. `merge3(base, ours, theirs)` -> (records, problems), pure; base `[]` when absent; records immutable (B3).
     - Base record missing on a side -> `<id>: present at the base, gone on <side>`; differing -> `<id>: changed on <side> outside words.py`.
     - Merged = ours, then theirs' records whose id ours lacks, in theirs' order.
     - One id new on both: equal -> one copy; different -> `<id>: clash, two different records` (unreachable under tagged ids: residual, door in `DOOR`).
     - Last, red rows of `registry_findings(merged)` held by neither side's own findings are problems (the ids draft's second-superseder check, no copy).
  3. The gate, one home for both stores (worklist imports words):
     - `DRIVER_NAME = "forge-store"`; `DRIVER = '"%s" -B forge/tools/worklist.py merge %%O %%A %%B %%P'`; `driver_want()` = `DRIVER % sys.executable.replace("\\", "/")`.
     - `DOOR` = `door: %s; remove the cause named above; run the git command again. A true conflict: set the record on one side to agree. A seal: worklist.py reseal --reason on that side (words: rewrite by words.render or restore from git). A clash (unreachable under tagged ids): the Lead removes the record on one side by hand, then worklist.py reseal --reason (words: rewrite by words.render), commits.` The `%s` slot takes the abort command: `merge_block` fills the hit row's; the driver fills `ABORT_ANY = "git merge --abort (a cherry-pick, revert or rebase: its own --abort)"` (it cannot tell which operation called it).
     - `IN_PROGRESS` (data, Q9 (b), each measured): `(("MERGE_HEAD", "git merge --abort"), ("CHERRY_PICK_HEAD", "git cherry-pick --abort"), ("REVERT_HEAD", "git revert --abort"), ("REBASE_HEAD", "git rebase --abort"))`.
     - `merge_block(root)` -> refusal text or None. Per row `journal.git_rc(root, ["rev-parse", "-q", "--verify", ref], ok=(0, 1))`, first hit wins: rc 1 -> next row; a failure naming `NO_REPO` -> None; another failure -> prints `merge state not judged: <why>`, None; rc 0 -> `<ref> present: a git operation is in progress in this tree; no store write until it ends.` + `DOOR % <the row's abort command>`; plus `journal.git_rc(root, ["config", "--get", "merge.forge-store.driver"], ok=(0, 1))`: rc 1 (unset) or a value other than `driver_want()` -> `the stores' merge driver is not set here: git config merge.forge-store.driver '<want>'`; another failure -> `driver config not read: <why>`.
     - `add` calls it after the linked-tree refusal, before the lock: `refused: <text>`, exit 2.
- edges: base `b""` -> `[]` (M5). Unknown field -> `registry_findings` red -> new red -> refused. CRLF as LF. A base failing `canonical` but passing shape -> merged (base by shape). Linked tree: `add` refuses as today.
- test (strongest first): `test_words.py`:
  - `test_merge3_words` (table): both append one record at the tail (the 08.12 case) -> union, ours first, findings clean; one id, two bodies -> clash; base record changed on theirs -> refused naming theirs; base record gone on ours -> refused; both supersede one word -> refused; non-canonical base -> merged.
  - `test_add_merge_gate`: a tmp repo stopped by a text conflict on the registry (no driver) -> `add` exit 2, `MERGE_HEAD present`, the door with `git merge --abort` and the config line; file byte-identical; config set to `driver_want()` -> no config line; a store commit cherry-picked onto a conflicting registry (no driver) -> `add` exit 2, `CHERRY_PICK_HEAD present`, the door with `git cherry-pick --abort` (Q9 (b)); no repository -> writes; `journal.git_rc` failing (monkeypatched) -> `merge state not judged`, writes (G8). Red before: `add` writes mid-merge (Grep `MERGE_HEAD` over forge `*.py`: 0 hits).
  - `test_parse_bytes_*`: non-canonical -> refused with `append`'s message; CRLF canonical -> accepted; `read_registry` rows unchanged.
- DoD: `python -B -m pytest forge/tests/test_words.py -q -k "merge3 or merge_gate or parse_bytes"`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N2 worklist.py: the pure merge, the driver, the gate in `locked`, the loss detector, .gitattributes
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, .gitattributes (create or add lines: seam), forge/mechanisms.json (rows `forge/tools/worklist.py`, `forge/tools/words.py`).
- does:
  1. `MERGE_RULES` (data, a row per field) and `merge3(base, ours, theirs)` -> (data, problems), pure; arguments parsed stores or None; split into `merge_records`, `merge_record`, `merge_group`, `merge_appended`, each under 60 lines and 3 nesting levels. `schema` equal on all three, else refused; `records` by `id`; `seal` recomputed by render. Per record:
     - `kind`, `topic`, `text`, `source`, `created`, `goal`, `for`: scalar three-way. Equal sides -> that value; one side equal to base -> the other; both changed differently -> `<id> <field>: changed on both sides`. Absent is a value.
     - `state` group (`state`, `probe`, `redecide`, `commit`, `answer`, `reason`, `by`, `since`): one scalar tuple (`state_fields` sets and drops them together).
     - `priority` group (`priority`, `owner_source.priority`, `agent_source.priority`) and `release` group (`release`, `marked_after_tag`, `owner_source.release`, `agent_source.release`): value three-way, members follow the side whose value is taken; both changed to an equal value -> the side holding the `owner_source` key, else ours. An empty source dict dropped (as `change_field`); any other source key unruled.
     - `repeats`, `history`, top-level `reseals`: append-only, judged by unordered containment with counts (D-48HOU). `contained(base_list, side_list)`: every base entry, compared whole, is on the side at least as many times as in the base, else `<id> <field>: an entry of the base is gone on <side>`; the result is held to the same test. One side equal to base -> the other whole; else ours, then theirs' entries ours lacks (by count), in theirs' order.
     - A field in no row: kept when equal on all three, else `<id> <field>: no merge rule`.
     Records: base id missing on a side -> refused (I1); new on one side -> appended, ours first; new on both: equal -> one copy, different -> clash (unreachable under tagged ids: residual, edges). Post-checks: no duplicate id; `REQUIRED`; no field with both sources; `base_problems(merged, base)` empty.
  2. `base_problems`: the history test becomes `contained(base history, head history)`, message `<id>: history lost an entry of the base's` (the pinned `case history` row pops the last entry and asserts "history": holds).
  3. `Store = namedtuple("Store", "parse merge3 render ids")`; `STORES = {LIST: Store(sealed_store, merge3, render_data, <ids of data["records"]>), words.REG: Store(words.parse_bytes, words.merge3, words.render, <ids of records>)}`. One parse call form for both rows: `parse(raw, name, strict)` -> (parsed, error) (`words.parse_bytes(raw, name, canonical)` has it). `sealed_store(raw, name, strict)` = `parse_store` plus, when strict, the `seal_of` test; `writable` calls it (one seal test). `render_data(data)` = `render(data["records"], data["reseals"])`. `merge_bytes(path, o, a, b)` -> (bytes, problems): `o == b""` -> base None; base parsed with `strict=False` (shape only; failure -> `base: <error>`); sides strict (`ours: <error>`, `theirs: <error>`); then the row's `merge3` and render.
  4. Driver: `main` routes `merge <O> <A> <B> <P>` to `driver(args)` before argparse (no usage exit). `driver`: `\` read as `/`; path not in `STORES` -> `driver fault: <path> has no store row`, exit 2; problems -> `conflict: <path>: <problem>` each, exit 1; any exception -> `driver fault: <why>`, exit 2; every non-zero exit prints `words.DOOR % words.ABORT_ANY` and writes nothing; clean -> %A written (tmp + `os.replace`), `merged <path>: <n> records`, exit 0. It writes git's temp file, never the store, and passes no gate.
  5. The gate: `locked` calls `words.merge_block(root)` after the linked-tree refusal, before the lock: `Refuse(text)`. All five writes pass `locked` (Grep `locked(root`: 5), reseal included (G2).
  6. `git_list(root, ref, rel=LIST, parse=sealed_store)`: one blob reader for any store path (R5 (a)); it returns `parse(out, "<rel>@<ref>", False)`; callers `cmd_check`, `cmd_reseal` unchanged (`sealed_store(..., False)` is `parse_store`); (7) passes `STORES[path].parse` with no wrapper.
  7. `merge_losses(root, base)`, under `cmd_check --base`: per commit of `git rev-list --merges <base>..HEAD` and per parent (`git rev-list --parents -n 1 <c>`), per `STORES` path: an id at the parent missing at the commit -> red `<path>@<c8>: <id> of parent <p8> is gone`; store absent at the parent -> nothing; absent at the commit, present at a parent -> red `<path>@<c8>: store gone`. Ids only. Any git or shape failure -> `cannot judge: <why>`, exit 2 (G8).
  8. `.gitattributes`: `forge/worklist.yaml merge=forge-store`, `forge/owner-words.yaml merge=forge-store`, a comment naming `worklist.py merge`.
  9. mechanisms.json: `forge/tools/worklist.py` protects gains "a neighbour's branch lands by git merge with this tool as the stores' merge driver; a stopped merge has one door: abort, remove the cause, merge again; no store write while a merge is in progress; check --base is red on a merge that lost an id"; origin gains D-43, D-46HOU, D-48HOU, L-89; cost gains "merge3, driver, gate, loss detector: about 220 lines with tests (estimate)"; pays, detector, skip gain "the merge rows under ci:tests". `forge/tools/words.py` protects gains "the registry merges by union; add refuses while a merge is in progress"; origin D-43, D-46HOU; cost "merge3, gate about 70 lines (estimate)".
- edges, each with its invariant; every stop ends by the one door:
  - Driver not configured -> git's text merge stops (probe, M1). Writes refused with the door and the config command; cause removed by running it (or a session start, N3). I2, I8.
  - Driver failing to start (missing python, sh 127; an old tool without `merge`, argparse 2; an import error) or exiting non-zero unwritten -> stop, work file = ours' bytes (M2, M3). Writes refused; the config line when the config differs from this python. A hand conclusion -> CI's `check --base` red when theirs added an id (I1 residual otherwise). I1, I8.
  - Driver refusing, true conflict -> abort; `set` the record on one side to agree; a named-path commit; merge again. An `in_work` tuple (`by`, `since` = now) has no such door: C6. I2.
  - Seal failing on ours -> abort; the Lead reads the diff; `reseal --reason` (words: Q10 (a)); `git commit -m <msg> -- <store>`; merge again. On theirs -> the neighbour does so on its branch. I3.
  - Clash (one id new on both, different bodies) -> unreachable under tagged ids: an id is `<n><tag_of(session)>`, so two sessions meet on one id only by a 3-letter tag collision, one session writing on both sides, or a hand-edited id. Named residual (Lead's ruling on B1). If met: stop; door: the Lead removes the record on one side by hand (a by-hand store edit), then `worklist.py reseal --reason` (words: rewrite by `words.render`), a named-path commit, merge again. I1 (named), I2.
  - Base failing shape -> refused naming `base`; with the driver set, criss-cross bases come from git's inner call (probe). I2.
  - Driver own fault -> exit 2, %A untouched -> as failing to start. I3, I8.
  - Dirty store -> git exit 2, nothing changed (probe); door: commit the stores by named path, then merge. I3.
  - One side only changed a store -> git takes it whole, no driver call.
  - A stopped `merge --squash`, `stash pop` or `am -3` -> no ref of `IN_PROGRESS`, writes pass: named residual, owner lead (C7). I8.
  - Windows unmeasured: `/`-form python through git's sh, driver cwd, line ends of %O/%A/%B (CRLF read as LF) are rows of the host test; the gate and the loss detector hold whatever the driver does. I2, I8.
  - Field with no rule -> kept only when equal on all three, else refused naming id and field. I2.
- test (strongest first): `test_worklist.py`. Git rows share one module-scoped world (base, ours, theirs commits with both stores and `.gitattributes`), each row in its own `git clone`; pure `merge3` cases are table rows.
  - `test_merge_driver_host` (Windows stays the first row): config `merge.forge-store.driver` = `words.driver_want()`; both sides ran `worklist.py add` and `words.py add`; `git merge` exits 0, both stores hold both sides' records, two parents, `check --base <ours pre-merge>` and `words.py check` green; again by `git -C forge merge`. CI on Linux; the Lead runs this target on the owner's Windows machine and records it under measure/runs (estimate until then).
  - `test_merge_landing_three` (D-48HOU): one open record X with history [h0] in the world; before each landing each side runs `worklist.py set X --note <side><n>` (`hist` appends to `history`); A lands M, M lands A, A lands M: each `git merge` exits 0; after each, `check --base` against each parent (ours pre-merge, theirs' tip) green, and X's history holds every note once. Kills (trace, estimate): a prefix rule in `merge3` (landing 2: theirs [h0, ha1, hm1, ha2] over base [h0, hm1]); a prefix or ordered rule in `base_problems` (landing 2, `--base` theirs' tip [h0, ha1, hm1, ha2] against [h0, hm1, hm2, ha1, ha2]); an ordered rule in `merge3` (landing 3: base [h0, ha1, hm1, ha2], theirs [h0, hm1, hm2, ha1, ha2, hm3]). Red before: no driver, and the prefix rule refuses landing 2.
  - `test_merge_driver_states`, a row per state: (1) unset; (2) `"/no/such/python" -B forge/tools/worklist.py merge %O %A %B %P`; (3) `false`; (4) real driver on a true conflict in states `set` can agree (ours `set X --state dropped --reason a`, theirs `--reason b`; never in_work, C6); (5) real driver with ours hand-edited; (6) real driver on a clash (one id placed by hand new on both sides with different bodies, each side then `reseal --reason`: the residual). Each: git exit 1; `worklist.py add`, `worklist.py reseal --reason x` and `words.py add` exit 2 naming the door (rows 1-3 also print the config command); store bytes unchanged. Row 4 also asserts the driver's line names X and `state`. Rows 1-5: `git merge --abort`; the cause removed (rows 1-3: the printed config command; row 4: ours `set X --state dropped --reason b`, commit; row 5: `reseal --reason` on ours, commit); `git merge` exits 0; `check --base <pre-merge>` green. Row 6 (Lead's ruling on B1): the stop and the door's clash clause asserted, then `git merge --abort`; no landing walked. Red before: reseal exits 0 mid-merge (t-9744 E1).
  - `test_merge_loss_detector`: stopped with `false`, then `git add` + `git merge --continue` -> `check --base <pre-merge>` red naming theirs' id and its parent; a clean driver merge -> green; a parent's store failing shape -> `cannot judge`, exit 2; `git rev-list` failing (monkeypatched) -> `cannot judge`, exit 2 (G8).
  - `test_merge_driver_own_fault`: in-process `main(["merge", O, A, <missing B>, LIST])` and a path not in `STORES` -> exit 2, A byte-identical, door printed with `ABORT_ANY`.
  - `test_merge3_both_sides`: both `repeat` one open record -> both `repeats` entries, `history` untouched; both `set --note` -> history union, ours first, `base_problems` empty; `--priority P2` against `--release yes` -> `agent_source` holds both keys; owner-set against agent set, equal value -> owner's source kept; base seal failing, shape fine -> merged.
  - `test_merge_seal_sides`: theirs hand-edited -> exit 1 naming theirs; a words side non-canonical -> exit 1 naming it.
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
  - Changed: test_words.py -> N1; worklist.py -> N2 (`parse_bytes`, `merge3`, `merge_block`, `DOOR`, `ABORT_ANY`, `driver_want`); session_start.py, test_start_tools.py -> N3 (`driver_want`); mechanisms.json -> N2.
- session_start.py -- `session_start\.py|session_start\b`: 13 files, 36 hits. Unchanged: settings.json, .codex/hooks.json (command only); session-handoff SKILL.md, COORDINATOR.md, plan.json (prose); budget.py; journal.py, snapshot.py, test_token_tools.py (named only); test_hooks.py (pins on `hooks_text`, `git_hooks_text` and `WHERE`'s cap hold). Changed: mechanisms.json, test_start_tools.py -> N3.
- mechanisms.json -- `mechanisms\.json`: 6 files, 13 hits. builder.md, factory/RULES.md, COORDINATOR.md -> unchanged (prose); size_ratchet.py, test_budgets.py -> unchanged (keys unchanged).
- COORDINATOR.md -- the 24 `context` readers (critic t-9736 list), each unchanged: the replaced clause (`straight to origin/main`) hits COORDINATOR.md only (Grep -o, 1). budgets.json `rules_coordinator`: the file shrinks 4 B; rule-cuts.json read by rule_cuts.py in N5's DoD.
- .gitattributes -- `gitattributes` over READER_ROOTS less RECORDS: 0 (control: the same call found `mechanisms\.json` in 6 files). Readers: git; Go card C1-8 (seam). No mechanism row owed (size_ratchet `MECH` holds no root file, critic t-9736).
- New names -- `def (merge3|merge_block|parse_raw|merge_losses|contained|driver)\b|\b(MERGE_RULES|STORES|DRIVER|MERGE_DOOR)\b` over forge `*.py`: 1 hit, secret_scan.py `parse_raw` (so N1 names its function `parse_bytes`: 0 hits; control `def (read_store|writable|locked)` -> worklist.py 3). r5: `\b(ABORT_ANY|IN_PROGRESS|DOOR|sealed_store)\b` case-sensitive over forge `*.py`: `DOOR` in foreign_write.py, secret_scan.py, refs.py, test_dispatch_paths.py (module-local; test_hooks reads `fw.DOOR` by module), 0 in words.py and worklist.py; the other three 0 (control: `\b(STATES|STATE_RULES)\b`, same call shape, 9 hits).

Blind spots (critic.md readers-search line):
- Transitive: callers of `locked` (add, repeat, set, owner-set, reseal) and of `add` (CLI, serve.py subprocess) gain one refusal; `read_registry` callers keep the contract; `base_problems` callers (`cmd_check`, `merge3`) read a looser history test (named).
- Built path or name: git builds the driver call from `.gitattributes` and `merge.forge-store.driver`; `forge/tools/worklist.py` resolves at the work-tree top (M4; Windows: host row).
- Pinned VALUE: test_hooks `WHERE` cap (10 lines, 1000 B: holds at 10, about 841 B); the `case history` row of test_worklist (asserts "history": holds); `hooks_text` pins (unchanged).
- Short stem: `merge` is common; `"merge"|def merge` over forge tools, hooks, tests: no clash (r3 count, critic-verified).
- Prose out of scope: specs and reviews naming `--stages` stay history.
- Stale base (t-9752 F1, measured there): `base 14aa3cae is origin/main: no`; origin/main d19be45e, 109 commits behind it and an ancestor; the touched files differ (ids N1/N5 and the Lead's commits); `git_rc`, `NO_REPO`, `linked` unchanged since 5cb2fa39. r5 re-read at this branch's ref 7de012c6 (.git/refs/heads/ccr-8f3f01ea-yyf9dt, as that file says) the code it leans on: `hist`, `cmd_repeat`, `cmd_set`, `state_fields`, `in_work_fields`, `take_over`, `base_problems`, `git_list`, `journal.next_id`, `tag_of`. A fresh `base <sha8> is origin/main` line is the Lead's `context` run (environment check is outside this role's tools -- a tier with Bash is needed).

## 4. Siblings (forge/siblings.md axis 1: both stores through one road)

- Write roads walked: worklist five, all through `locked` (reseal included, G2); words one, `add` -> `append`. Both call the one `words.merge_block`; one `DOOR`; one config text (`driver_want`).
- Merge: one `merge3` form per store, one `STORES` row each, one `merge_bytes`, one driver CLI, one blob reader (`git_list`), one loss detector over `STORES`.
- Seal doors alike: ours reseals, theirs reseals on its branch (words: Q10 (a)); base never sealed-judged. Clash door alike: a by-hand removal, then the store's own seal road (`reseal --reason`; `words.render`).
- Test order: N2 sets the driver from `words.driver_want()`; N3 pins the start writes the same value.

## 5. Lead rulings and forks

Standing (08.12.2026): Q4 (a) (the driver in a linked worktree too); Q5 (a) (this draft owns N5 and the WHERE pointer); Q7 (a) (writes gated, reads free of git calls); t-9736's F4 (the words half in N1). Withdrawn by D-46HOU: Q1, Q2, Q6. Taken in r5:
- Q8 (a), D-48HOU: unordered containment with counts in `merge3` and `base_problems`; the row walks three landings. Cost: `base_problems` loses its order test (named loosening).
- Q9 (b), the Lead's (D-48HOU: not objected): `IN_PROGRESS` rows for MERGE_HEAD, CHERRY_PICK_HEAD, REVERT_HEAD, REBASE_HEAD (measured, t-9752). Cost: up to 4 `rev-parse` calls per write; the cherry-pick row in `test_add_merge_gate`. The loss detector sees merge commits only.
- Q10 (a), the Lead's: `append`'s existing door (rewrite by `words.render` or restore from git), named in `DOOR`; no new command.
- B1 ruling (replaces Q3's retire-and-re-add, which left the id on that side): the clash is unreachable under tagged ids, a named residual; door: by-hand removal by the Lead, then `reseal --reason` or `words.render`; states row 6 asserts stop and door text.
- F2 ruling: squash, stash pop, am -3 a named residual, owner lead; no index read (C7 carries the options).
- F4 ruling: states row 4 names set-agreeable states; the `in_work` tuple goes to the Lead as C6 (options there).

Open forks: none in the cards; C6 and C7 are reported with their options for the Lead.

## 6. Small choices closed by the designer

- SC1. One driver name and CLI for both stores, chosen by %P via `STORES`. SC2. Relative script path, `/`-form `sys.executable`, quoted (M4).
- SC3. The gate, `DRIVER` and `DOOR` live in words.py: worklist imports words, so one home serves both writers and the start hook.
- SC4. The gate sits in `locked` and `add` (the functions every write already passes, beside the linked-tree refusal), before the lock and before any parse: a marker error never shows `writable`'s reseal door mid-merge.
- SC5. Ours first, then theirs' new records and entries in theirs' order. SC6. `merge3` pure. SC7. The driver bypasses argparse.
- SC8. `merge_losses` judges ids only, in `check --base` (CI runs it); words judged there via `STORES`.
- SC9. One module-scoped git world, a clone per row; `false` stands for a driver exiting unwritten. SC10. Node names N1, N2, N3, N5 kept from r3 (N4 dropped by D-46HOU).
- SC11. The driver's door names `ABORT_ANY` (it cannot tell the operation); `merge_block` names the hit row's command. SC12. Theirs' entries ours lacks are counted (a multiset), matching containment with counts. SC13. `test_merge_landing_twice` renamed `test_merge_landing_three`.

## 7. Reading trail and facts

Lead and critic facts: the probe (`cat measure/runs/20261208-merge-driver-probe/result.md`, criss-cross rows); critic t-9736 runs M1-M6 (git 2.43.0); t-9744 E1-E4 (scratch t-9744-1: e1.sh, e2.sh, e3.sh); t-9752 Trail (scratch t-9752JGZ-1/ops.sh: the seven operations' refs and unmerged entries, `config --get` unset rc 1, stale base); clause `wc -c` 104 and 100; `dispatch.py context` readers 18/10/7/4/24/0; WHERE about 725 B (critic t-9736).

Facts I added, by reading (Read, Grep with positive controls):
- worklist.py: `parse_store`, `writable`, `save`, `locked`, `base_problems`, `git_list`, `cmd_check`, `cmd_reseal`, `build_parser`, `main`; `locked(root` 5 call sites (add, repeat, set, owner-set, reseal), `save(` the same 5.
- r5, at 7de012c6: worklist.py `hist`, `cmd_repeat` (`history` only on reopen), `cmd_set` (`--note` with no `--state` -> `hist`), `set_state`, `state_fields`, `in_work_fields` and `take_over` (`since` = now), `new_record` (`journal.next_id`), `base_problems` (prefix), `git_list(root, ref)` (`parse_store` inline); journal.py `next_id`, `tag_of` (3 letters of sha256(session)), `id_form`; words.py `add` issues by `journal.next_id`; D-48HOU read whole (status: decision, scope forge, decided_by architect).
- words.py: `read_registry`, `render`, `registry_findings`, `append(root, rec, session)`, `add`; words imports journal only.
- journal.py: `git_rc`, `git_text`, `NO_REPO`, `linked`, `take_lock`, `door`.
- foreign_write.py `LETTERS`: no `merge`. ci-jobs.json: the two check rows. No root `.gitattributes` (Glob; control: forge/specs/.gitattributes found).
- `MERGE_HEAD` over forge `*.py`: 0 (control: `locked\(root` 5 in the same call). `git merge` -i over forge less specs: 2 files (the two stores). COORDINATOR.md clause present (Grep -o).
- test_hooks.py `test_where_to_look_block_never_cut`: `<= 10` lines, `<= 1000` B; WHERE today 9 lines (read). test_worklist.py `case history` row asserts "history".
- D-46HOU and D-43 records (owner-words.yaml) and the queue section L-160JGZ read whole; verdicts t-9744 and t-9752 read whole.

Estimates (no shell; the Lead runs them): Windows rows (host test on the owner's machine); the three-landing walk and its kills (`test_merge_landing_three` measures them); whether git writes MERGE_HEAD before a driver runs (the driver passes no gate either way); am's `rebase-apply` on older git (C7 (c)); this file's size (`wc -c`; estimate by Grep line-length bands in the hand-back, under 40,000); `refs.py check`.

Needed beyond the manifest: none written; read only.
