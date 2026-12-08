# Parallel sessions: a neighbour's branch lands by git's merge, the store tool as merge driver -- designer draft t-9732

status: draft r3 for Lead acceptance; nothing here is applied. Q1-Q5 and the F4 ruling stand (section 5); Q6 and Q7 are open forks, each card written for the recommended option.
designer: t-9732 (this file; fix round r3 of r2 by critic t-9736, full rewrite: section 1 changed). It replaces N3 and N6 of forge/specs/20261208-parallel-sessions-ids-draft.md, as D-43 directs.
manifest-skip: factory/ -- no factory path touched; manifest-skip: exam and memory zones -- non-goals, read only.
source: D-43 (forge/specs/reviews/20261208-architect-queue.md, section L-89); probe measure/runs/20261208-merge-driver-probe/result.md (git 2.43.0); re-review forge/specs/reviews/20261208-parallel-sessions-ids-rereview.md R2, R5 (a), (c), (d); verdict forge/specs/reviews/20261208-parallel-sessions-landing-review.md (t-9736) and its scratch runs M1-M6.
seam: the ids draft writes id grammar, issuers and readers only; this file writes nothing about ids. `.gitattributes` is shared with Go card C1-8 (forge/specs/20261208-go-followups-cards-draft.md): the first card to land creates it, the other adds its lines (disjoint line sets, critic t-9736 note 2).

## Revision r3

- F1 -> a driver that fails to start or exits without writing leaves ours' bytes (M2, M3): the driver writes markers on every exit of its own (try/finally, argparse bypassed); the write roads refuse while git lists a store unmerged; `check` is red on a stopped merge, on an id of MERGE_HEAD gone, and (with `--base`) on a merge commit in range that lost a parent's id. Variety line, I1's check, new I8 (the old label I7 was dropped by D-43), edges and a row per state -> 1, N1 (4), N2 (3), (6), (9), edges, tests, Q7.
- F2 -> base door: `merge --stages --base-read <commit>`, bound to a merge base of this merge, judges the base by shape only, so it changes what it judges; ours door written as abort, reseal, named-path commit, merge again; words' canonical doors alike -> N2 (4), edges, Q6, C8.
- F3 -> N2's host row sets the config from `worklist.DRIVER % sys.executable` -> N2 tests.
- F4 -> Lead ruling: ids N1 is built (w/t-9737), not reopened; the `words.append` half moves to landing N1, which owns words.py and test_words.py and lands after ids N1 merges (Q9 (a)); written against the built `append(root, rec, session)` -> N1 (4), 2, 5.
- F5 -> the 24 COORDINATOR.md readers each answered -> 3.
- F6 -> the control now reads 2 files (measured by Grep) -> N5.
- F7 -> N4 is two junction rows in test_hooks.py `ROWS` -> N4.
- F8 -> one marker test, `words.marker_problem`, called by `parse_store` -> N1 (1), N2 (6).
- F9 -> the true-conflict door names the hand edit plus `reseal`, since `set` stamps `since` -> N2 edges.
- Code quality -> `STORES` rows of one arity (`Store` namedtuple), `render_data` defined, `merge3` split by named functions; AR-27/AR-28 named in N3 -> N2 (2), N3.
- Note 3 -> one module-scoped git world for the N2 git rows; pure cases are table rows -> N2 tests.
- S1 (the ids draft's seam sentence) is the Lead's (non-goal here).

## 0. Contradictions in the brief (reported, not resolved)

- C1. The brief names `forge/tools/session_start.py`; the hook is `forge/hooks/session_start.py` (Glob: one file).
- C2. session_start.py's docstring says "It prints only"; it already writes (worktree sweep, B17 (e)); N3 amends it.
- C4. Q2 leaves no hook text to change; N4 stays as the pin that keeps `git merge --continue` open.
- C5. forge/owner-words.yaml has no seal field; its "seal" is the canonical rendering (`append`, B3-2: bytes equal `render(records)`, CRLF read as LF).
- C7. R5 (c) covers the base's seal, which no side can reseal; R5 (d) leaves the clash door to the Lead (Q1, Q3).
- C8. Q1 (a) "refused, naming the base commit" against the brief's edge "every door must change what it judges": a door that changes what it judges for a base no side can reseal must waive the base's seal on someone's word. The draft's r2 line "No gate is loosened" no longer holds for the base seal alone; Q6 puts the form to the Lead.
- C9. The F4 ruling says the node that needs `words.append` "takes words.py and test_words.py into its own owns": landing N1 already owns both, so no owns move; the built ids N1 changed `append` to `append(root, rec, session)` and dropped `DOOR`, and N1 is written against that.

## 1. Scope, invariants, variety

Goal. A neighbour session's branch (an Architect, a second Lead, any clone) lands on the holder's branch by an ordinary `git merge <ref>`. Git merges every other path, writes the merge commit and refuses over a dirty store by itself (probe). Only the two sealed stores need code: one pure three-way function each, run by git as a merge driver; when git stopped, the same function runs by hand over index stages 1-3, and the merge ends by `git merge --continue`.

What exists (read):
- worklist.py: `parse_store` (shape, markers), `seal_of`, `writable`, `render(records, reseals)`, `base_problems(head, base)`, `git_list(root, ref)`, `git`, `lock_path`, `locked` (refuses a linked worktree), `cmd_check` (`--base`), `cmd_reseal` (judges priority/release keys against HEAD).
- words.py (built ids N1, /home/user/wt-t-9737): `read_registry`, `render(records)`, `append(root, rec, session)` (canonical test inline), `registry_findings(records)` (pure), `add` (lock `journal.jdir(root)/.lock`; refuses a linked worktree).
- journal.py: `git_rc`, `git_text` (the one runner), `NO_REPO`, `linked` (an unknown writes on with a told line).
- No root `.gitattributes` (Glob: `forge/specs/.gitattributes`, an exam fixture). CI runs `worklist.py check --base {base}` and `words.py check` (forge/ci-jobs.json).
- foreign_write.py: `merge` in no `LETTERS` row; `git merge --continue` -> exit 0, two parents (critic t-9718).
- session_start.py: `hooks_text`, `git_hooks_text` (pinned byte for byte), `WHERE` (9 lines, 725 B; cap 10 lines, 1000 B).
- Probe and critic t-9736 (git 2.43.0): no driver -> exit 1, stages 1-3, markers (M1); a driver whose python is missing, or one that exits 1 without writing -> exit 1, stages 1-3, the work file is ours' bytes with no markers, `read_store` reads it clean without theirs' ids (M2, M3); the driver's cwd is the work-tree top, also for `git -C forge/sub merge` (M4); add/add -> %O exists, size 0; without a driver stage 1 is absent (M5); a commit on ours does not move the merge base (M6); dirty store -> exit 2, nothing changed. Windows not measured.

Invariants touched (each with its change check in a DoD):
- I1. No record lost: every id of base, ours and theirs is in the merged store. Check: `merge3` rows (N1, N2); `base_problems(merged, base)` in `merge3`; `check` red when an id of MERGE_HEAD or of a merge commit's parent is gone (N2 (9)).
- I2. Never a silent merge: every two-sided difference has a named rule or stops. Check: the coverage row, the unruled-field row (N2).
- I3. A store is written whole by its tool's render and passes its seal (worklist `seal_of`; words canonical). Check: green merge rows re-read the bytes through the store's reader.
- I4. The owner's value never changes without her (B11). Check: the owner-source row (N2), `base_problems`.
- I5. B14 rule 3 (c) unchanged; the merge ends by `git merge --continue`. Check: N4's rows.
- I6. No rule-file growth: N5's clause is no longer than the one it replaces. Check: `size_ratchet.py` (N5).
- I8. No tool reads a store of an unfinished or lossy merge as clean: while git lists it unmerged or it holds markers, every write road refuses and `check` is red; after a `git add` with an id of MERGE_HEAD gone, `check` is red; after the commit, `check --base` is red while a merge commit in range lacks an id of a parent. Check: `test_merge_driver_states`, `test_merge_driver_own_fault`, `test_append_merge_state`.

Variety: none on the factory axes 1-13 of the frame spec section 1 (a forge mechanism; no project, language or surface). Forge variety, each held by data:
- host (Windows | Linux): the driver command is built from `sys.executable` in `/` form; no code reads a host name.
- git version: %P needs git 2.10 or later (estimate); the host row measures.
- tree (main | linked): driver and hand door run alike (Q4).
- driver state (clean | absent | refusing | own fault | failing to start | exiting without writing): absent, refusing and own fault end in stages 1-3 with markers (the driver writes them on every exit of its own); failing to start and exiting without writing end in stages 1-3 over ours' bytes (M2, M3), held by the stopped-merge refusal and the lost-id checks of I8. One hand door for all.
- base (sealed | seal failing | unreadable | absent): a seal failure or unreadable base is refused until the Lead's `--base-read` (Q6); absent -> None.

Checks added or altered (owner, class):
- Seal or canonical test of each driver input: data, shape.
- Three-way field judge, clash, base id gone: data, xref.
- Unruled differing field: data, shape.
- Markers on every own exit; write roads refuse an unmerged store: data, safety (P13).
- `check`: stopped merge, id of MERGE_HEAD gone, merge commit lost a parent's id: data, xref.
- Driver config at start: data, presence.
- Base taken by shape on `--base-read`: the Lead's judgment, P27 (Q6).
- Settling a true conflict on one side: the Lead's judgment, P27.
- Door pin: data, safety (P13), on the Lead's Q2 ruling.

Direction of error.
- `merge3` errs RED on a seal failure, an unruled differing field, a base id gone, a both-sided change or a clash. It picks a side only by named rules: ours first in order; for an equal priority or release value, the side holding the owner's source.
- The driver errs to markers: any exit of its own other than a clean merge writes them; a state where no forge code ran is caught by I8's checks, never read as clean.
- `stages` errs like `journal.linked`: no repository -> nothing unmerged (a temp root); any other git failure -> the line `merge state not judged: <why>` and the write goes on, the CI check behind it.
- The start line never says `ok` without reading the config back.
- One loosening, on the Lead's word only: `--base-read` waives the base's seal or canonical test, bound to a merge base of this merge, never a side's test (Q6).

Adversarial inputs:
- both sides `repeat` one record; ours `set --priority P2`, theirs `set --release yes`; one priority set to one value from two sessions; ours owner-set, theirs agent set, equal value;
- both close one record; ours closes, theirs takes over; both `--take-over` one record (`since` differs);
- theirs edited by hand without reseal; a hand-edited base resealed later; a non-canonical words file; an unknown field; a base record deleted on one side; a store deleted on one side; an empty %O (add/add); CRLF inputs;
- a missing python in the config; a driver exiting 1 unwritten; an old tool without `merge`; an exception inside `merge3`; `git add` + `merge --continue` without the door; the driver run from a subdirectory.

## 2. Nodes

Order: N1 and N4 in parallel (disjoint owns); then N2 (imports N1); then N3 (reads N2's `DRIVER`; owns test_hooks session_start rows after N4); then N5 (Lead-applied). N2's tests need nothing of N3. Against the ids draft (its Q9 (a)): N1 and N2 after its N1 merges (built on w/t-9737: words.py, worklist.py, their tests); N3 after its N4 (session_start.py REFUSED, test_start_tools.py). Narrow pytest targets only (CLAUDE.md).

### N1 words.py: one parse road, the pure merge, the index stages
- owns: forge/tools/words.py, forge/tests/test_words.py.
- does:
  1. `marker_problem(text, name)` -> `<name>:<n>: merge conflict marker` or None, regex `(<<<<<<<|=======|>>>>>>>)` at line start: the one home (`parse_store` calls it, N2 (6)). `parse_raw(raw, name, canonical)` -> (records, error): `read_registry`'s body moved out whole, plus `marker_problem` first; with `canonical` it also requires `raw.replace(b"\r\n", b"\n") == render(records)`, the test `append` makes inline today, made once. `read_registry` = read + `parse_raw(raw, REG, False)` (contract unchanged).
  2. `merge3(base, ours, theirs)` -> (records, problems), pure; records lists, base `[]` when absent. A record is immutable (B3), so every field's rule is `fixed`.
     - A base record missing on a side -> `<id>: present at the base, gone on <side>`; one that differs -> `<id>: changed on <side> outside words.py`.
     - Merged = ours, then theirs' records whose id ours lacks, in theirs' order.
     - One id new on both sides: equal -> one copy; different -> `<id>: clash, two different records; door: abort (`git merge --abort`), retire the record on one side with its tool and add it again under a fresh id, then merge again` (Q3).
     - Last, the red rows of `registry_findings(merged)` that neither side's own findings hold are problems (the merge adds no red); this reaches the ids draft's second-superseder check with no copy.
  3. `lock_file(root)` = the path `add` locks today; `add` uses it (N2's door locks the same file).
  4. `stages(root, rel)` -> ({stage: blob sha}, why): the one reader of `git ls-files -u -z -- <rel>` through `journal.git_text`; `{}` when nothing is unmerged or root is in no repository (`journal.NO_REPO`); None and why on any other git failure. `append` uses `parse_raw(..., True)` (canonical message unchanged), and refuses with `a merge stopped on <REG>: python -B forge/tools/worklist.py merge --stages` on a marker error or a non-empty `stages`; on None it prints `merge state not judged: <why>` and goes on (I8).
- edges: base bytes `b""` -> `[]` (M5: %O size 0 on add/add). An unknown field -> `problems()` red -> new red -> refused. CRLF judged as LF. A linked worktree: `add` refuses as today; `stages` reads any tree.
- test (strongest first): `test_words.py`:
  - `test_merge3_*` (table rows over records): both sides append -> union, ours first, findings clean; one id with two bodies -> clash with the door text; a base record changed on theirs -> refused naming theirs; a base record gone on ours -> refused; both sides supersede one word -> refused (through `registry_findings`).
  - `test_append_merge_state`: a tmp repo stopped on a conflicting merge of the registry -> `stages` lists 1-3 and `append` refuses with the door, file unchanged; add/add -> stages 2 and 3; a marker line in a registry outside git -> the same refusal; a root in no repository -> `{}`, `append` writes.
  - `test_parse_raw_*`: a marker line -> `merge conflict marker` with its line; non-canonical -> refused; CRLF canonical -> accepted.
- DoD: `python -B -m pytest forge/tests/test_words.py -q -k "merge3 or parse_raw or append_merge_state"`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N2 worklist.py: the pure merge, the driver, the hand door, the loss checks, .gitattributes
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, .gitattributes (create, or add lines: seam), forge/mechanisms.json (rows `forge/tools/worklist.py`, `forge/tools/words.py`).
- does:
  1. `MERGE_RULES` (data, one row per field) and `merge3(base, ours, theirs)` -> (data, problems), pure; each argument a parsed store or None. Split by named functions (`merge_records`, `merge_record`, `merge_group`, `merge_appended`), each under 60 lines and 3 nesting levels. Top level: `schema` equal on all three, else refused; `records` by `id`; `reseals` append-only; `seal` recomputed by render. Per record present in base and both sides:
     - `id`: the key.
     - `kind`, `topic`, `text`, `source`, `created`, `goal`, `for`: scalar three-way. Equal sides -> that value; one side equal to base -> the other; both changed differently -> `<id> <field>: changed on both sides`. Absent is a value.
     - `state` group (`state`, `probe`, `redecide`, `commit`, `answer`, `reason`, `by`, `since`): the tuple is one scalar (`state_fields` sets and drops them together).
     - `priority` group (`priority`, `owner_source.priority`, `agent_source.priority`) and `release` group (`release`, `marked_after_tag`, `owner_source.release`, `agent_source.release`): the value is judged three-way, the members follow the side whose value is taken. Both changed to an equal value -> the side holding the `owner_source` key, else ours. `owner_source`/`agent_source` are dicts judged key by key through these groups; an empty source dict is dropped (as `change_field`); any other key is unruled.
     - `repeats`, `history`, top-level `reseals`: append-only. Base must be a prefix of each side, else `<id> <field>: not a continuation on <side>`. Merged = ours, then theirs' entries past base that ours lacks (compared whole), in theirs' order.
     - A field in no row: kept when equal on all three, else `<id> <field>: no merge rule`.
     Records: a base id missing on a side -> refused (I1); a record new on one side is appended, ours first; one id new on both sides: equal -> one copy, different -> clash with Q3's door text as in N1. Pure post-checks: no duplicate id; `REQUIRED` everywhere; no field with both sources; `base_problems(merged, base)` empty. Checks needing the rows file or the registry stay with `worklist.py check` in CI.
  2. `Store = namedtuple("Store", "parse merge3 render records")`; `STORES = {LIST: Store(sealed_store, merge3, render_data, itemgetter("records")), words.REG: Store(words.parse_raw, words.merge3, words.render, lambda r: r)}`. `parse(raw, name, strict)`: `sealed_store` = `parse_store` plus, when strict, the `seal_of` test (`writable` calls it, one seal test); `words.parse_raw` with `canonical=strict`. `render_data(data)` = `render(data["records"], data["reseals"])`. `merge_bytes(path, raws, base_strict=True)` -> (bytes, problems): base `b""` -> None; each side must parse strict, else `<side>: <error>`; a base failing -> `base: <error>` (the door names the commit, (4)); with `base_strict=False` the base is parsed by shape only, and a base failing shape is read as None (add/add), named in the output. It runs the row's `merge3` and renders. On problems it returns `<<<<<<< forge-store: <first problem>`, ours, `=======`, theirs, `>>>>>>> theirs`, each side's bytes as given (a side unreadable -> empty).
  3. Driver. `DRIVER_NAME = "forge-store"`, `DRIVER = '"%s" -B forge/tools/worklist.py merge %%O %%A %%B %%P'` (one home; N3 formats it). `main` routes argv `merge <O> <A> <B> <P>` (no `--stages`) to `driver(args)` before argparse, so no argparse exit leaves %A untouched. `driver` reads a `\` path as `/`; inside try/finally, every exit but a clean merge writes the marker bytes over %A (tmp + `os.replace`): problems -> `conflict: <path>: <problem>` per problem, exit 1; a path not in STORES, a wrong argument count with %A known, or any exception -> `driver fault: <why>`, exit 2. Clean -> writes the merge, `merged <path>: <n> records`, exit 0. Every non-zero exit prints `door: python -B forge/tools/worklist.py merge --stages`.
  4. Hand door `merge --stages [--base-read <commit>] [--root D]`, per STORES path:
     - stages from `words.stages`; `{}` -> skipped; None -> `cannot judge: <why>`, exit 2;
     - stage 2 or 3 absent -> `<path>: deleted on one side; a store is never deleted: restore it on that side`; stage 1 absent -> base None;
     - blobs read by (5), then `merge_bytes`; problems -> printed, file unchanged, exit 1. A base problem names the merge base(s) (`git merge-base --all HEAD MERGE_HEAD`, Q1) and the door: `after reading the base diff: merge --stages --base-read <commit>`;
     - `--base-read` naming a commit outside that list -> refused with the list; inside it -> `merge_bytes(..., base_strict=False)` (Q6);
     - clean -> under the store's lock (`journal.take_lock(lock_path(root))` / `words.lock_file`; not `locked`, which refuses a linked tree) it writes the working file and prints `merged <path>; next: git add <path>, then git merge --continue` (Q2);
     - no store unmerged -> `no store in conflict`, exit 0.
     It runs in any tree (Q4): it writes git's merge of committed sides, never a new record; run twice it writes the same bytes.
  5. R5 (a), no third reader: `git_list`'s `git show` step becomes `blob(root, spec, name, parse)`; callers `git_list(root, ref, rel=LIST, parse=parse_store)` (ref check and `ls-tree` absence as today, any path), the door (`:<n>:<path>`) and (9). `ratchets.py::base_doc` stays untouched.
  6. `parse_store` calls `words.marker_problem`. `writable` refuses a marker error or a non-empty `words.stages(root, LIST)` with `a merge stopped on this store: worklist.py merge --stages` in place of the reseal door; None -> `merge state not judged: <why>`, write goes on (I8).
  7. `.gitattributes`: `forge/worklist.yaml merge=forge-store`, `forge/owner-words.yaml merge=forge-store`, and a comment naming `worklist.py merge`.
  8. mechanisms.json:
     - `forge/tools/worklist.py`: protects gains "a neighbour's branch lands by git merge with this tool as the stores' merge driver; a stopped merge resolves by `merge --stages`; check is red on a merge that lost an id"; origin gains D-43, L-89; cost gains "merge3, driver, door, loss checks: about 250 lines with tests (estimate)"; pays, detector and skip gain "the merge rows under ci:tests".
     - `forge/tools/words.py`: protects gains "the registry merges by union; append refuses a stopped merge"; origin gains D-43; cost gains "merge3 and stages about 60 lines (estimate)".
  9. `merge_problems(root, base)`, called by `cmd_check` for every STORES path: red `<path>: a merge stopped here: python -B forge/tools/worklist.py merge --stages` on a non-empty `stages`; when MERGE_HEAD exists (`journal.git_rc` `rev-parse -q --verify MERGE_HEAD`, ok 0 and 1), red `<path>: <id> of MERGE_HEAD is gone` for each id held at MERGE_HEAD (shape parse) and not in the working store; with `--base`, for each commit of `git rev-list --merges <base>..HEAD` and each parent, red `<path>@<commit>: <id> of parent <p> is gone`. Ids only: a parent's history is not a prefix of a two-sided union, so `base_problems` against a parent would be a false red. A git failure with `--base` -> `cannot judge`, exit 2; without it -> `merge state not judged: <why>`.
- edges, each with its invariant:
  - Driver not configured -> git's text merge: both sides changed the store's last line (the seal, the words tail), so stages 1-3 and markers (M1). Writes refuse (markers), `check` exit 2, door `merge --stages`. I2, I8.
  - Driver refusing (true conflict, seal, unruled field, clash) -> exit 1, markers, stages 1-3, reasons printed; `merge --stages` reprints them. A true conflict is settled: `git merge --abort`; on one side `set` the record to agree, or, for a time-stamped tuple (`since`, which `in_work_fields` and `take_over` stamp; two `--take-over`s never compare equal), a hand edit of that side's state group to equal the other's, then `worklist.py reseal --reason` (it judges only priority and release keys against HEAD); a named-path commit; merge again. I2.
  - Driver own fault (path not in STORES, wrong arguments, an exception in `merge3`) -> markers by try/finally, exit 2, stages 1-3. I8.
  - Driver failing to start (missing python: sh 127; an old tool without `merge`: argparse 2; an import error) or exiting 1 without writing -> stages 1-3 over ours' bytes (M2, M3). Writes refuse (`stages`), `check` red (stopped merge); a `git add` without the door -> `check` red (an id of MERGE_HEAD gone); a commit -> CI's `check --base` red (a parent's id gone); the next start rewrites the config (N3). I1, I8.
  - Dirty store -> git exit 2, nothing changed (probe). Door: the named-path commit of the stores, then merge. I3.
  - Windows unmeasured: the `/`-form python through git's sh, the driver's cwd and the %O/%A/%B line ends (CRLF judged as LF anyway) each have a row; the hand door and I8's checks hold whatever the driver does. I2, I8.
  - Seal failing on a side -> refused naming it. Ours: `git merge --abort`; the Lead reads the diff; `worklist.py reseal --reason` (words: rewrite by `words.render` or restore from git, as `append` says); `git commit -m <msg> -- <store>` (rule (c) passes a named path); merge again. Theirs: the neighbour reseals or rewrites on its branch and commits; merge again. Base (sealed or canonical test): the door names the merge base; the Lead reads the base diff and runs `--base-read <commit>` (Q6). I3.
  - A field with no rule -> kept only when equal on all three, else refused naming id and field; the coverage row keeps the table complete. I2.
  - One side only changed a store -> git takes it whole, no driver call.
- test (strongest first): `test_worklist.py`. The git rows share one module-scoped world (base, ours, theirs commits holding both stores, `.gitattributes`); each row works in its own `git clone` of it. Pure `merge3` cases are table rows over parsed dicts.
  - `test_merge_driver_host`: config `merge.forge-store.driver` = `worklist.DRIVER % sys.executable.replace("\\", "/")`; both sides ran `worklist.py add`. `git merge` exits 0 with both records, two parents, `check` green; the same by `git -C forge merge`. CI runs it on Linux; the Lead runs this target on the owner's Windows machine and records it under measure/runs (an estimate until then).
  - `test_merge_driver_states`, one row per state: unset; `"/no/such/python" -B forge/tools/worklist.py merge %O %A %B %P` (fails to start); `false` (exits 1 unwritten); the real driver on a true conflict (refusing). Each: git exit 1, `stages` lists 1-3, `writable` and `words.append` refuse with the door, `check` red; `merge --stages` writes both records, `git add` + `git merge --continue` -> two parents, `check --base <pre-merge>` green. For the two no-marker rows also: `git add` of the store as left -> `check` red (MERGE_HEAD id gone); after `git merge --continue` -> `check --base <pre-merge>` red (a parent's id gone).
  - `test_merge_driver_own_fault`: in-process `main(["merge", O, A, <missing B>, LIST])` and a path not in STORES -> exit 2, %A holds markers, `parse_store` refuses it.
  - `test_merge3_both_sides`: both `repeat` one record -> both repeats, history union, `base_problems` empty (R2 case 1); `--priority P2` against `--release yes` -> `agent_source` holds both keys (R2 case 2); owner-set against agent set, equal value -> the owner's source kept.
  - `test_merge_seal_doors`: theirs hand-edited -> refused naming theirs; ours likewise; a base hand-edited and resealed later -> the door refuses naming the merge base; `--base-read <that commit>` -> merged; `--base-read <another commit>` -> refused with the list.
  - `test_merge_true_conflict`: both set `state` differently -> exit 1, stages, markers, id and field named; `merge --stages` reprints, file byte-identical.
  - `test_merge_rules_cover_fields`: a record through add, repeat, every `set` state, `--take-over`, `--priority`, `--release`, owner-set carries only keys `MERGE_RULES` names; an unknown differing field -> `no merge rule`; equal everywhere -> kept.
  - `test_merge_stages_door`: a store deleted on one side -> refused; add/add -> base None; a clash -> Q3's text.
  - `test_merge_dirty_store`: exit 2, store bytes identical.
  - `test_git_list_path`: `git_list` reads owner-words.yaml with the words parser; a missing path -> None.
- DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "merge or stages or git_list"`, `python -B forge/tools/worklist.py check`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N3 session_start.py: the driver set at every start, the landing pointer
- owns: forge/hooks/session_start.py, forge/tests/test_start_tools.py, forge/tests/test_hooks.py (session_start rows only, after N4), forge/mechanisms.json (row `forge/hooks/session_start.py`, after N2).
- does:
  1. `driver_text(root)` -> `merge driver: ok | set | not set (<why>) | ? (<why>)`, the `?` form of `git_hooks_text` (AR-27, AR-28: a part that cannot say is `?` with its reason, never a zero):
     - budget spent -> `? (not collected: start budget)`;
     - `worklist` loaded lazily via `HIO.tool_module`; a failure -> `? (worklist.py: <exc>)`;
     - main checkout from `HIO.main_checkout(root, GIT_WAIT_S)`; want = `DRIVER % sys.executable.replace("\\", "/")`;
     - `git config --get merge.forge-store.driver` equal -> `ok`; else `git config merge.forge-store.driver <want>`: exit 0 -> `set`, else `not set (<git's first line>)`.
     It runs from a main checkout or a linked worktree (the config is common) and is idempotent.
  2. `compose` builds the hooks line as `hooks_text(root) + "; " + driver_text(root)`; `hooks_text` and `git_hooks_text` stay byte-equal (pins hold). The hooks line is never cut.
  3. Docstring: "It prints only" becomes "It prints, sweeps worktrees (8) and sets the stores' merge driver in the git config (D-43)". The hooks line form gains `; merge driver: <state>`.
  4. `WHERE` gains one line (Q5): "landing a branch: git merge <ref>; a stopped store: python -B forge/tools/worklist.py merge --stages, then git merge --continue -- a neighbour's work" (149 B; WHERE 10 lines, 875 B, critic t-9736).
  5. mechanisms.json row `forge/hooks/session_start.py`: protects gains "the stores' merge driver is set in every clone at start (D-43)"; cost gains "up to two git config calls per start, inside the start budget".
- edges: no git or no repository -> `? (<why>)`, exit 0 (K1). Two sessions starting at once -> one sets, the other reads `not set (could not lock config file)` or `ok`; the next start settles it. A venv python -> the latest start wins. A path with a space -> quoted. A clone never started by the hook -> N2's first edge.
- test: `test_start_tools.py`:
  - `test_driver_text_*`: unset -> `set`, the value equal to `worklist.DRIVER` with a `/`-form interpreter; second call -> `ok`, config unchanged; a non-repository -> `?`; budget spent -> not collected; `config` failing -> `not set (...)`.
  - `test_start_where_landing`: the line present, WHERE within its cap, never cut.
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k "driver_text or where_landing"`, `python -B -m pytest forge/tests/test_hooks.py -q -k session_start`, `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/refs.py check`.

### N4 The door's one form kept open (Q2; foreign_write.py unchanged)
- owns: forge/tests/test_hooks.py (two `ROWS` rows).
- does: `ROWS` (B14 rule 3, fixture `mr`) gains `("git merge --continue", 0)` and `("git merge --abort", 0)`. `test_main_checkout_rule` then pins both as passing in a clean and a dirty main checkout and in the linked worktree. The pathless `("git commit -m x", "c")` row already holds I5; `main_rule` reads no MERGE_HEAD, so no stopped-merge world is added.
- edges: a later `LETTERS` row for `merge` turns the rows red, so the door cannot close unseen. Indirect forms are the module's named residual, as today.
- test: the two rows, plus N2's `test_merge_driver_states`, which ends by `git merge --continue`.
- DoD: `python -B -m pytest forge/tests/test_hooks.py -q -k main_checkout_rule`, `python -B forge/tools/refs.py check`.

### N5 The rule clause (Lead-applied; Q5)
- owns: forge/COORDINATOR.md (the Parallel writers line "A session ... not on the Lead's behalf ...", as it stands; ids draft r3 leaves it).
- does: the clause "sends its commit straight to origin/main by its own road, or puts its records through a `w/<...>` branch" (104 B) becomes "keeps its records on its own branch; the holder lands it by `git merge <ref>` (stores: merge driver)" (100 B; `wc -c`, critic t-9736). The commit carries `rule-reworded:` (`forge/tools/rule_cuts.py`). CLAUDE.md is not edited.
- edges: `size_ratchet.py` over a ceiling -> the clause shortens, never a ceiling raise (the owner's word).
- test: Grep `git merge <ref>` in COORDINATOR.md -> 1 hit (0 before). Control: Grep `git merge` -i over forge less specs -> 2 files today (forge/worklist.yaml, forge/owner-words.yaml), 3 after with COORDINATOR.md.
- DoD: `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/rule_cuts.py`, `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

Critic t-9736 ran `python -B forge/tools/dispatch.py context --all --owns <the 6 files>`: worklist.py 18, words.py 10, session_start.py 7, mechanisms.json 4, COORDINATOR.md 24, .gitattributes 0 readers. My Grep below is case-insensitive over the repo less forge/specs, logs, measure/runs, measure/seeded and the two stores (READER_ROOTS less RECORDS, plus README.md and .codex). foreign_write.py is not changed (Q2), so it has no block.

- worklist.py -- `worklist\.py|import worklist|tool_module\("worklist"\)`: 24 files, 86 hits.
  - Prose or text, unchanged: boot-diet SKILL.md, CLAUDE.md, README.md, plan.json, carriers.json, ci-jobs.json (the `check --base {base}` command is unchanged; `check` gains red rows, no new flag).
  - Code, unchanged (no changed name): serve.py (subprocess add/set), foreign_write.py (pane road), mods/worklist (register.tsx, plugin.json, marketplace.json), carry.py and refs.py (`ids`), retro.py (tool keys), words.py (`WORKLIST`); session_start.py's `read_store` reader (marker message unchanged).
  - Tests, unchanged: test_hooks.py (but N4's rows), test_refs.py.
  - Changed: COORDINATOR.md -> N5; session_start.py -> N3 (`DRIVER`); mechanisms.json -> N2; test_start_tools.py -> N3; test_worklist.py -> N2.
- words.py -- `words\.py|import words|tool_module\("words"\)`: 20 files, 39 hits.
  - Unchanged: PRINCIPLES.md, calibration.md, README.md, COORDINATOR.md, plan.json, ci-jobs.json; answers.py and refs.py (`read_registry` contract kept); serve.py, carry.py, journal.py, ratchets.py, retro.py, pre-push, session_start.py, test_start_tools.py.
  - Changed: mechanisms.json -> N2; test_words.py -> N1; worklist.py -> N2 (`parse_raw`, `merge3`, `lock_file`, `stages`, `marker_problem`).
- session_start.py -- `session_start\.py|session_start\b`: 13 files, 36 hits, plus .codex/hooks.json.
  - Unchanged: settings.json and .codex/hooks.json (command only); session-handoff SKILL.md, COORDINATOR.md, plan.json (prose); budget.py (`clear_marks`); journal.py, snapshot.py, test_token_tools.py (named only).
  - Changed: mechanisms.json -> N3; test_start_tools.py -> N3; test_hooks.py -> N3 only if a session_start row moves (pins untouched), plus N4's rows.
- mechanisms.json -- `mechanisms\.json`: 6 files, 13 hits. builder.md, factory/RULES.md, COORDINATOR.md -> unchanged (prose); size_ratchet.py, test_budgets.py -> unchanged (keys unchanged).
- COORDINATOR.md -- the 24 `context` readers, each unchanged, since the replaced clause (`straight to origin/main|by its own road|its records through a`, -i, less specs, logs, measure) hits COORDINATOR.md only (1 hit, the positive itself): agents architect.md, builder.md, critic.md, designer.md; skills boot-diet, idea-goal, session-handoff, session-retro; AGENTS.md; CLAUDE.md; factory/RULES.md; PRINCIPLES.md; plan.json; budgets.json (`rules_coordinator` ceiling: N5 shrinks the file by 4 B); calibration.md; budget.py; refs.json; rule-cuts.json (N5's `rule-reworded:` line is read by rule_cuts.py, its own DoD); test_dispatch_paths; test_hooks; test_rule_cuts; test_seeded; test_words; journal.py. size_ratchet.py and refs.py run in N5's DoD.
- .gitattributes -- `gitattributes`: 14 files, 21 hits, all under forge/specs plus one owner-words record; READER_ROOTS less RECORDS: 0 (control: the same call found the 14). Readers: git, and Go card C1-8 (seam). size_ratchet `MECH` holds no root file, so no mechanism row is owed.
- Changed or new names -- `git_list|read_registry|writable\(|parse_store`: 7 files, 24 hits. answers.py, refs.py (`read_registry`) -> contract unchanged; `git_list` outside worklist.py: 0; seeded.py's `writable` is unrelated. New names `def stages|marker_problem|base.read|render_data|merge_problems` over forge less specs: no definition or flag (1 unrelated prose hit, refs.py "base reader"; control: `def read_store|def writable` -> worklist.py, same tool and glob).

Blind spots (critic.md readers-search line):
- Transitive: the callers of `writable` (add, repeat, set, owner-set) and of `append` (`add`) pass through the parse road and the `stages` read; only the marker and stopped-merge messages change. `read_registry` callers (answers, refs, resolve_id) keep the contract.
- Built path or name: git builds the driver call from `.gitattributes` and `merge.forge-store.driver`; `forge/tools/worklist.py` resolves at the work-tree top (M4; Windows: the host row).
- Pinned VALUE: the hooks line (`tracked executable|hooks: harness|hooks_text\(|git_hooks_text\(` in forge/tests: test_hooks 8 hits, on the two functions left byte-equal); WHERE's cap (test_start_tools); test_hooks `ROWS` (N4 adds rows, changes none).
- Short stem: `"merge"|merge-file|merge3|def merge` over forge tools, hooks, tests -> test_hooks 1 (a fixture `git merge`), test_rule_cuts 2: no clash.
- Prose out of scope: specs and reviews naming join stay as history.
- Stale base: no shell; the Lead's `context` run states it.

## 4. Siblings (forge/siblings.md axis 1)

- worklist.py and words.py: one form `merge3(base, ours, theirs)` -> (result, problems), one `Store` row each, one shell `merge_bytes`, one driver name, one CLI.
- Store at a ref and at a stage: one blob reader inside `git_list` (R5 (a)); `ratchets.base_doc` stays, no third. Index stages: one reader, `words.stages`, for append, writable, the door and `check`.
- Seal: `writable` and the driver share `sealed_store`; `append` and the driver share `parse_raw`; one marker test, `words.marker_problem`.
- Seal doors of both stores alike: ours (abort, reseal or canonical rewrite, named-path commit, merge again), theirs (the neighbour), base (`--base-read`, Q6).
- Every driver state ends in a state no tool reads as clean (I8), with one hand door.
- Second superseder: the ids draft's one rule, reached through `registry_findings`.
- One landing door, `git merge --continue`, named in N2's steps, WHERE (N3) and pinned (N4).
- Test order: N2's rows set the driver from `worklist.DRIVER` themselves; N3's rows pin that the start writes the same value.

## 5. Lead rulings and forks

Ruled (08.12.2026):
- Q1 (a): a base failing its seal is refused, naming the base commit (N2 (4)).
- Q2: `git merge --continue` is the door's one form; the pathless-commit carve-out of rule (c) is withdrawn; foreign_write.py unchanged; N4 pins the door (C4).
- Q3: a clash is refused; door text: "abort (`git merge --abort`), retire the record on one side with its tool and add it again under a fresh id, then merge again" (N1 (2), N2 (1)).
- Q4 (a): the driver and `merge --stages` run in a linked worktree too.
- Q5 (a): this draft owns the landing clause (N5) and the WHERE pointer (N3 (4)).
- F4 (r3 brief): ids N1 is built (w/t-9737), not reopened; the words half of the marker/stopped-merge refusal is landing N1's, landing after ids N1 merges (Q9 (a)).

Open forks (the cards are written for the recommended option):
- Q6. The base door (F2, C8). (a) recommended: `merge --stages --base-read <commit>`, accepted only for a commit in `git merge-base --all HEAD MERGE_HEAD`; the base judged by shape only, a shape failure read as None. Cost: one flag, one test row; a loosening on the Lead's word, bound to one merge. (b) the flag reads the base as None at once (add/add): simpler, but every record changed on one side since the base becomes a clash. (c) no flag: the owner settles by hand; no door, the r2 loop (the brief's edge refuses it).
- Q7. Where a store left with ours' bytes is refused (F1 (b)). (a) recommended: the write roads (`writable`, `append`) read `stages`, and `check` judges the stopped merge, MERGE_HEAD and the merge commits in range. Cost: one git call per write. (b) every read refuses while `stages` lists the store (view, line, the start's work list line too): stricter, one git call per read, the start budget pays. (c) only `check` on merge commits: the window between the stop and the commit stays open to a write that the door would then overwrite.

## 6. Small choices closed by the designer

- SC1. One driver name and one CLI (`worklist.py merge`) for both stores, chosen by %P through `STORES`; worklist.py already imports words.
- SC2. The driver command uses the relative script path and the start's `sys.executable` in `/` form, quoted (M4: cwd is the work-tree top).
- SC3. Every own non-clean exit of the driver writes markers into %A (I8).
- SC4. Order: ours first, then theirs' new records and entries in theirs' order.
- SC5. The driver part joins the hooks line: no new cut piece, pinned functions untouched.
- SC6. `merge3` is pure; checks needing the rows file or the registry stay with `worklist.py check` in CI.
- SC7. The hand door lives in worklist.py for both stores; words.py holds no blob reader, only `stages` (it sits lowest in the import chain; reads through `journal.git_text`).
- SC8. N4 pins the door by test rows, not by hook text (C4).
- SC9. The driver bypasses argparse, so no usage exit skips the markers.
- SC10. `merge_problems` judges ids only (a parent's history is no prefix of a union) and lives in `check`, which CI already runs with `--base`; words' merges are judged there through `STORES`, not by a second check in words.py.
- SC11. One module-scoped git world for N2's git rows, each row in its own clone; exit `false` stands for a driver that exits unwritten.

## 7. Reading trail and facts

Lead and critic facts used: the probe (`cat measure/runs/20261208-merge-driver-probe/result.md`); critic t-9736 scratch runs (`bash /tmp/claude-0/s/162320899550/scratchpad/t-9736-1/exp.sh`, git 2.43.0): M1-M6 as quoted in section 1; WHERE `9 725` now, 875 B and 10 lines with the new line; clause `wc -c` 104 and 100; `dispatch.py context --all --owns <6 files>` readers 18/10/7/4/24/0; `grep -rIil "git merge" forge --exclude-dir=specs` -> 2 files.

Facts I added, by reading:
- exp.sh and drv.py (the M2 config `"/no/such/python" -B forge/tools/worklist.py merge %O %A %B %P`; M3 `exit1_nowrite`).
- worklist.py: `parse_store`, `read_store`, `writable`, `lock_path`, `locked`, `git`, `base_problems`, `git_list`, `cmd_check`, `cmd_reseal`, `build_parser`, `main`; the field writers give `MERGE_RULES`'s field list.
- words.py at /home/user/wt-t-9737: `read_registry`, `render`, `registry_findings`, `append(root, rec, session)`, `add` (linked-worktree refusal, lock); `DOOR` absent there.
- journal.py: `git_rc`, `git_text`, `NO_REPO`, `linked_worktree`, `linked`, `take_lock`, `release_lock`.
- forge/ci-jobs.json: `worklist.py check --base {base}`, `words.py check`.
- test_hooks.py: `ROWS` (holds `("git commit -m x", "c")`), fixture `mr`, `test_main_checkout_rule`.
- session_start.py and _io.py: AR-27/AR-28 at `git_hooks_text`.
- D-43 ("Dropped: ... invariant I7").
- Grep, each with its positive control: `git merge` -i over forge less specs -> 2 files; the replaced clause -> COORDINATOR.md, 1; new names -> no definition (control `def read_store|def writable`); `parse_store|read_store` readers -> 7 files, 20 hits; the section 3 counts of r2.

Estimates (no shell; the Lead runs them):
- Windows: driver cwd, %P form, CRLF (`test_merge_driver_host` on the owner's machine).
- whether git writes MERGE_HEAD before it runs a driver (unmeasured; the driver therefore names no commit, the door does).
- sizes: N2 (`wc -l` after build); this file (`wc -c`, at most 40,000); `refs.py check`.

Read: the brief; the verdict t-9736 whole; this draft r2 whole; D-43; the scratch scripts; worklist.py, words.py (built), journal.py, test_hooks.py, ci-jobs.json at the symbols above.
Needed beyond the manifest: none written; read only.
