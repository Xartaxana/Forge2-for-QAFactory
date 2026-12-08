# Parallel sessions: a neighbour's branch lands by git's merge, the store tool as merge driver -- designer draft t-9732

status: draft r3 for Lead acceptance; nothing applied. Q1-Q5 and the F4 ruling stand (section 5); Q6 (a), Q7 (a) ruled by the Lead (section 5), as the cards are written.
designer: t-9732 (this file; fix round r3 of r2 by critic t-9736; full rewrite, section 1 changed). It replaces N3 and N6 of forge/specs/20261208-parallel-sessions-ids-draft.md (D-43).
manifest-skip: factory/ -- no factory path touched; manifest-skip: exam and memory zones -- non-goals, read only.
source: D-43 (forge/specs/reviews/20261208-architect-queue.md, L-89); probe measure/runs/20261208-merge-driver-probe/result.md; re-review forge/specs/reviews/20261208-parallel-sessions-ids-rereview.md R2, R5 (a), (c), (d); verdict forge/specs/reviews/20261208-parallel-sessions-landing-review.md (t-9736) with its runs M1-M6.
seam: the ids draft writes id grammar, issuers and readers; this file nothing about ids. `.gitattributes` is shared with Go card C1-8 (forge/specs/20261208-go-followups-cards-draft.md): the first to land creates it, the other adds its lines (disjoint sets).

## Revision r3

- F1 -> markers on every own driver exit; write roads refuse a store git lists unmerged; `check` red on a stopped merge, a MERGE_HEAD id gone, a merge commit in range that lost a parent's id; I8 (D-43 dropped label I7) -> 1, N1 (4), N2 (3), (6), (9), edges, tests, Q7.
- F2 -> base door `--base-read <commit>`; ours door: abort, reseal, named-path commit, merge again -> N2 (4), edges, Q6, C8.
- F3 -> host row sets the config from `worklist.DRIVER` -> N2 tests.
- F4 -> Lead ruling; the `words.append` half in landing N1, on the built `append(root, rec, session)` -> N1 (4), 5, C9.
- F5 -> 24 COORDINATOR.md readers -> 3. F6 -> control 2 files -> N5. F7 -> two `ROWS` rows -> N4.
- F8 -> `words.marker_problem` -> N1 (1), N2 (6). F9 -> hand edit plus `reseal` -> N2 edges.
- Code quality -> `Store` of one arity, `render_data`, `merge3` split; AR-27/28 -> N2 (1), (2), N3. Note 3 -> one git world -> N2 tests.
- S1 (ids draft seam sentence): the Lead's; non-goal here.

## 0. Contradictions in the brief (reported, not resolved)

- C1. The brief's `forge/tools/session_start.py` is `forge/hooks/session_start.py` (Glob).
- C2. session_start.py's docstring "It prints only": it already writes (worktree sweep); N3 amends it.
- C4. Q2 leaves no hook text to change; N4 stays as the pin keeping `git merge --continue` open.
- C5. owner-words.yaml has no seal field; its "seal" is the canonical rendering (`append`, B3-2, CRLF read as LF).
- C8. Q1 (a) "refused, naming the base commit" against the edge "every door must change what it judges": for a base no side can reseal, the door must waive the base's seal on someone's word, so r2's "no gate is loosened" no longer holds for the base seal; Q6.
- C9. F4's ruling has the node "take words.py and test_words.py into its own owns": landing N1 already owns both, no move; built ids N1 changed `append` to `(root, rec, session)` and dropped `DOOR`.

## 1. Scope, invariants, variety

Goal. A neighbour session's branch (Architect, second Lead, any clone) lands by an ordinary `git merge <ref>`. Git merges every other path, writes the merge commit and refuses over a dirty store (probe). Only the two sealed stores need code: one pure three-way function each, run by git as merge driver; when git stopped, the same function runs by hand over index stages 1-3, and `git merge --continue` ends the merge.

What exists (read):
- worklist.py: `parse_store` (shape, markers), `seal_of`, `writable`, `render(records, reseals)`, `base_problems(head, base)`, `git_list(root, ref)`, `git`, `lock_path`, `locked` (refuses a linked tree), `cmd_check` (`--base`), `cmd_reseal` (judges priority/release keys against HEAD).
- words.py as built by ids N1 (/home/user/wt-t-9737): `read_registry`, `render(records)`, `append(root, rec, session)` (canonical test inline), `registry_findings` (pure), `add` (lock `journal.jdir(root)/.lock`; refuses a linked tree).
- journal.py: `git_rc`, `git_text` (the one runner), `NO_REPO`, `linked` (unknown -> told line, write goes on).
- No root `.gitattributes`. CI runs `worklist.py check --base {base}` (ci-jobs.json). foreign_write.py: no `merge` in `LETTERS`.
- Measured (git 2.43.0, section 7): no driver -> exit 1, stages 1-3, markers (M1); driver python missing, or exit 1 unwritten -> exit 1, stages 1-3, work file = ours' bytes, `read_store` clean without theirs' ids (M2, M3); driver cwd = work-tree top (M4); add/add -> %O size 0, no stage 1 without driver (M5); a commit on ours keeps the merge base (M6); dirty store -> exit 2. Windows not measured.

Invariants touched (change check in a DoD):
- I1. No record lost: every id of base, ours and theirs is in the merged store. Check: `merge3` rows (N1, N2); `base_problems(merged, base)` inside `merge3`; `check` red on an id of MERGE_HEAD or of a merge commit's parent gone (N2 (9)).
- I2. Never a silent merge: every two-sided difference has a named rule or stops. Check: coverage and unruled-field rows (N2).
- I3. A store is written whole by its render and passes its seal (worklist `seal_of`; words canonical). Check: green rows re-read bytes through the store's reader.
- I4. The owner's value never changes without her (B11). Check: owner-source row (N2), `base_problems`.
- I5. B14 rule 3 (c) unchanged; the merge ends by `git merge --continue`. Check: N4's rows.
- I6. No rule-file growth: N5's clause no longer than the old. Check: `size_ratchet.py`.
- I8. No tool reads a store of an unfinished or lossy merge as clean: while git lists it unmerged or it holds markers, every write road refuses and `check` is red; after a `git add` with an id of MERGE_HEAD gone, `check` is red; after the commit, `check --base` is red while a merge commit in range lacks a parent's id. Check: `test_merge_driver_states`, `test_merge_driver_own_fault`, `test_append_merge_state`.

Variety: none on the factory axes 1-13 of the frame spec section 1 (forge mechanism; no project, language or surface). Forge variety, held by data:
- host (Windows | Linux): driver command from `sys.executable` in `/` form; no code reads a host name.
- git version: %P needs git 2.10+ (estimate); the host row measures.
- tree (main | linked): driver and hand door alike (Q4).
- driver state (clean | absent | refusing | own fault | failing to start | exiting unwritten): absent, refusing, own fault -> stages 1-3 with markers; failing to start, exiting unwritten -> stages 1-3 over ours' bytes (M2, M3), held by I8's refusal and lost-id checks. One hand door for all.
- base (sealed | seal failing | unreadable | absent): failing or unreadable -> refused until the Lead's `--base-read` (Q6); absent -> None.

Checks added or altered (owner, class): seal or canonical test of each input -- data, shape; field judge, clash, base id gone -- data, xref; unruled field -- data, shape; markers on every own exit, write roads refusing an unmerged store -- data, safety (P13); `check` on stopped merge, MERGE_HEAD, merge parents -- data, xref; driver config at start -- data, presence; `--base-read` -- Lead's judgment, P27 (Q6); settling a true conflict -- Lead's judgment, P27; door pin -- data, safety (P13), Q2.

Direction of error.
- `merge3` errs RED on a seal failure, unruled differing field, base id gone, both-sided change or clash; it picks a side only by named rules (ours first in order; equal priority or release value -> the side holding the owner's source).
- The driver errs to markers on every own non-clean exit; a state where no forge code ran is caught by I8's checks.
- `stages` errs as `journal.linked`: no repository -> nothing unmerged (temp root); other git failure -> `merge state not judged: <why>`, write goes on, CI's check behind it.
- The start line never says `ok` without reading the config back.
- One loosening, on the Lead's word: `--base-read` waives the base's seal or canonical test, bound to a merge base of this merge, never a side's (Q6).

Adversarial inputs:
- both sides `repeat` one record; ours `set --priority P2`, theirs `set --release yes`; one priority to one value from two sessions; ours owner-set, theirs agent set, equal value;
- both close one record; ours closes, theirs takes over; both `--take-over` (`since` differs);
- theirs hand-edited without reseal; a hand-edited base resealed later; a non-canonical words file; an unknown field; a base record deleted on one side; a store deleted on one side; empty %O (add/add); CRLF;
- missing python in the config; driver exits 1 unwritten; an old tool without `merge`; an exception in `merge3`; `git add` + `merge --continue` without the door; a merge from a subdirectory.

## 2. Nodes

Order: N1 and N4 in parallel (disjoint owns); then N2 (imports N1); then N3 (reads `DRIVER`; test_hooks session_start rows after N4); then N5 (Lead-applied). N2's tests need nothing of N3. Against the ids draft (its Q9 (a)): N1, N2 after its N1 merges (w/t-9737: words.py, worklist.py, tests); N3 after its N4 (session_start.py REFUSED, test_start_tools.py). Narrow pytest targets only.

### N1 words.py: one parse road, the pure merge, the index stages
- owns: forge/tools/words.py, forge/tests/test_words.py.
- does:
  1. `marker_problem(text, name)` -> `<name>:<n>: merge conflict marker` or None (regex `(<<<<<<<|=======|>>>>>>>)` at line start), the one home. `parse_raw(raw, name, canonical)` -> (records, error): `read_registry`'s body moved out whole, `marker_problem` first; with `canonical`, also `raw.replace(b"\r\n", b"\n") == render(records)` (the test `append` makes inline, made once). `read_registry` = read + `parse_raw(raw, REG, False)` (contract unchanged).
  2. `merge3(base, ours, theirs)` -> (records, problems), pure; base `[]` when absent. Records are immutable (B3): every field `fixed`.
     - Base record missing on a side -> `<id>: present at the base, gone on <side>`; differing -> `<id>: changed on <side> outside words.py`.
     - Merged = ours, then theirs' records whose id ours lacks, in theirs' order.
     - One id new on both sides: equal -> one copy; different -> `<id>: clash, two different records; door: abort (`git merge --abort`), retire the record on one side with its tool and add it again under a fresh id, then merge again` (Q3).
     - Last, red rows of `registry_findings(merged)` held by neither side's own findings are problems; this reaches the ids draft's second-superseder check, no copy.
  3. `lock_file(root)` = the path `add` locks; `add` uses it (N2's door too).
  4. `stages(root, rel)` -> ({stage: sha}, why): the one reader of `git ls-files -u -z -- <rel>`, through `journal.git_text`; `{}` when nothing is unmerged or root is in no repository (`NO_REPO`); None and why on other git failures. `append` uses `parse_raw(..., True)` (canonical message unchanged) and refuses `a merge stopped on <REG>: python -B forge/tools/worklist.py merge --stages` on a marker error or non-empty `stages`; None -> prints `merge state not judged: <why>`, goes on (I8).
- edges: base `b""` -> `[]` (M5). Unknown field -> `problems()` red -> new red -> refused. CRLF as LF. Linked tree: `add` refuses as today; `stages` reads any tree.
- test (strongest first): `test_words.py`:
  - `test_merge3_*` (table rows): both append -> union, ours first, findings clean; one id, two bodies -> clash with door text; base record changed on theirs -> refused naming theirs; base record gone on ours -> refused; both supersede one word -> refused (`registry_findings`).
  - `test_append_merge_state`: tmp repo stopped on a registry conflict -> `stages` lists 1-3, `append` refuses with the door, file unchanged; add/add -> 2 and 3; a marker line outside git -> same refusal; no repository -> `{}`, `append` writes.
  - `test_parse_raw_*`: marker line -> `merge conflict marker` with its line; non-canonical -> refused; CRLF canonical -> accepted.
- DoD: `python -B -m pytest forge/tests/test_words.py -q -k "merge3 or parse_raw or append_merge_state"`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N2 worklist.py: the pure merge, driver, hand door, loss checks, .gitattributes
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, .gitattributes (create or add lines: seam), forge/mechanisms.json (rows `forge/tools/worklist.py`, `forge/tools/words.py`).
- does:
  1. `MERGE_RULES` (data, a row per field) and `merge3(base, ours, theirs)` -> (data, problems), pure; arguments parsed stores or None; split into `merge_records`, `merge_record`, `merge_group`, `merge_appended`, each under 60 lines and 3 nesting levels. Top level: `schema` equal on all three, else refused; `records` by `id`; `reseals` append-only; `seal` recomputed by render. Per record in base and both sides:
     - `id`: the key.
     - `kind`, `topic`, `text`, `source`, `created`, `goal`, `for`: scalar three-way. Equal sides -> that value; one side equal to base -> the other; both changed differently -> `<id> <field>: changed on both sides`. Absent is a value.
     - `state` group (`state`, `probe`, `redecide`, `commit`, `answer`, `reason`, `by`, `since`): one scalar tuple (`state_fields` sets and drops them together).
     - `priority` group (`priority`, `owner_source.priority`, `agent_source.priority`), `release` group (`release`, `marked_after_tag`, `owner_source.release`, `agent_source.release`): value judged three-way, members follow the side whose value is taken; both changed to an equal value -> the side holding the `owner_source` key, else ours. `owner_source`/`agent_source` judged key by key through these groups; an empty source dict dropped (as `change_field`); any other key unruled.
     - `repeats`, `history`, top-level `reseals`: append-only; base must prefix each side, else `<id> <field>: not a continuation on <side>`; merged = ours, then theirs' entries past base that ours lacks (whole), in theirs' order.
     - A field in no row: kept when equal on all three, else `<id> <field>: no merge rule`.
     Records: base id missing on a side -> refused (I1); new on one side -> appended, ours first; new on both: equal -> one copy, different -> clash, Q3's text. Pure post-checks: no duplicate id; `REQUIRED` everywhere; no field with both sources; `base_problems(merged, base)` empty. Checks needing the rows file or registry stay with `check` in CI.
  2. `Store = namedtuple("Store", "parse merge3 render records")`; `STORES = {LIST: Store(sealed_store, merge3, render_data, itemgetter("records")), words.REG: Store(words.parse_raw, words.merge3, words.render, lambda r: r)}`. `parse(raw, name, strict)`: `sealed_store` = `parse_store` plus, when strict, the `seal_of` test (`writable` calls it: one seal test); words `canonical=strict`. `render_data(data)` = `render(data["records"], data["reseals"])`. `merge_bytes(path, raws, base_strict=True)` -> (bytes, problems): base `b""` -> None; sides parse strict, else `<side>: <error>`; base failing -> `base: <error>`; `base_strict=False` parses the base by shape only, a shape failure read as None (named). Then the row's `merge3` and render. On problems: `<<<<<<< forge-store: <first problem>`, ours, `=======`, theirs, `>>>>>>> theirs` (sides as given; unreadable -> empty).
  3. Driver. `DRIVER_NAME = "forge-store"`, `DRIVER = '"%s" -B forge/tools/worklist.py merge %%O %%A %%B %%P'` (one home; N3 formats it). `main` routes `merge <O> <A> <B> <P>` (no `--stages`) to `driver(args)` before argparse. `driver` reads `\` as `/`; in try/finally every exit but a clean merge writes the marker bytes over %A (tmp + `os.replace`): problems -> `conflict: <path>: <problem>` each, exit 1; path not in STORES, wrong argument count with %A known, any exception -> `driver fault: <why>`, exit 2. Clean -> writes, `merged <path>: <n> records`, exit 0. Non-zero exits print `door: python -B forge/tools/worklist.py merge --stages`.
  4. Hand door `merge --stages [--base-read <commit>] [--root D]`, per STORES path:
     - stages by `words.stages`; `{}` -> skipped; None -> `cannot judge: <why>`, exit 2;
     - stage 2 or 3 absent -> `<path>: deleted on one side; a store is never deleted: restore it on that side`; stage 1 absent -> base None;
     - blobs by (5), then `merge_bytes`; problems -> printed, file unchanged, exit 1; a base problem names the merge base(s) (`git merge-base --all HEAD MERGE_HEAD`, Q1) and `after reading the base diff: merge --stages --base-read <commit>`;
     - `--base-read` with a commit outside that list -> refused with the list; inside -> `base_strict=False` (Q6);
     - clean -> under the store's lock (`journal.take_lock(lock_path(root))` / `words.lock_file`; not `locked`, which refuses a linked tree) writes the working file, prints `merged <path>; next: git add <path>, then git merge --continue` (Q2);
     - nothing unmerged -> `no store in conflict`, exit 0.
     Any tree (Q4): it writes git's merge of committed sides, never a new record; a rerun writes the same bytes.
  5. R5 (a), no third reader: `git_list`'s `git show` step becomes `blob(root, spec, name, parse)`; callers `git_list(root, ref, rel=LIST, parse=parse_store)` (ref check, `ls-tree` absence, any path), the door (`:<n>:<path>`), (9). `ratchets.py::base_doc` untouched.
  6. `parse_store` calls `words.marker_problem`. `writable` refuses a marker error or non-empty `words.stages(root, LIST)` with `a merge stopped on this store: worklist.py merge --stages` (replacing the reseal door there); None -> `merge state not judged: <why>`, goes on (I8).
  7. `.gitattributes`: `forge/worklist.yaml merge=forge-store`, `forge/owner-words.yaml merge=forge-store`, a comment naming `worklist.py merge`.
  8. mechanisms.json: `forge/tools/worklist.py`: protects gains "a neighbour's branch lands by git merge with this tool as the stores' merge driver; a stopped merge resolves by `merge --stages`; check is red on a merge that lost an id"; origin gains D-43, L-89; cost gains "merge3, driver, door, loss checks: about 250 lines with tests (estimate)"; pays, detector, skip gain "the merge rows under ci:tests". `forge/tools/words.py`: protects gains "the registry merges by union; append refuses a stopped merge"; origin D-43; cost "merge3 and stages about 60 lines (estimate)".
  9. `merge_problems(root, base)`, called by `cmd_check` per STORES path: non-empty `stages` -> red `<path>: a merge stopped here: python -B forge/tools/worklist.py merge --stages`; MERGE_HEAD present (`journal.git_rc` `rev-parse -q --verify MERGE_HEAD`, ok 0, 1) -> red `<path>: <id> of MERGE_HEAD is gone` per id at MERGE_HEAD (shape parse) missing in the working store; with `--base`, per commit of `git rev-list --merges <base>..HEAD` and per parent -> red `<path>@<commit>: <id> of parent <p> is gone`. Ids only: a parent's history is no prefix of a two-sided union, so `base_problems` against a parent is a false red. Git failure with `--base` -> `cannot judge`, exit 2; without -> `merge state not judged: <why>`.
- edges, each with its invariant:
  - Driver not configured -> text merge; both sides changed the last line (seal, words tail) -> stages 1-3, markers (M1). Writes refuse, `check` exit 2, door `merge --stages`. I2, I8.
  - Driver refusing (true conflict, seal, unruled field, clash) -> exit 1, markers, stages, reasons; `merge --stages` reprints. A true conflict settles by: `git merge --abort`; on one side `set` the record to agree, or, for a time-stamped tuple (`since`, stamped by `in_work_fields` and `take_over`: two `--take-over`s never compare equal), a hand edit of that side's state group to equal the other's, then `worklist.py reseal --reason` (it judges only priority and release keys against HEAD); a named-path commit; merge again. I2.
  - Driver own fault (path not in STORES, wrong arguments, an exception) -> markers by try/finally, exit 2, stages 1-3. I8.
  - Driver failing to start (missing python: sh 127; old tool without `merge`: argparse 2; import error) or exiting 1 unwritten -> stages 1-3 over ours' bytes (M2, M3): writes refuse (`stages`), `check` red; `git add` without the door -> `check` red (MERGE_HEAD id gone); committed -> CI's `check --base` red (parent's id gone); the next start rewrites the config (N3). I1, I8.
  - Dirty store -> git exit 2, nothing changed. Door: named-path commit of the stores, then merge. I3.
  - Windows unmeasured: `/`-form python through git's sh, driver cwd, %O/%A/%B line ends (CRLF as LF) each a row; the hand door and I8's checks hold whatever the driver does. I2, I8.
  - Seal failing on a side -> refused naming it. Ours: `git merge --abort`; the Lead reads the diff; `worklist.py reseal --reason` (words: rewrite by `words.render` or restore from git, as `append` says); `git commit -m <msg> -- <store>` (rule (c) passes a named path); merge again. Theirs: the neighbour reseals or rewrites and commits on its branch; merge again. Base: the door names the merge base; the Lead reads the base diff, runs `--base-read <commit>` (Q6). I3.
  - Field with no rule -> kept only when equal on all three, else refused naming id and field; the coverage row keeps the table complete. I2.
  - One side only changed a store -> git takes it whole, no driver call.
- test (strongest first): `test_worklist.py`. Git rows share one module-scoped world (base, ours, theirs commits with both stores and `.gitattributes`), each row in its own `git clone` of it; pure `merge3` cases are table rows over parsed dicts.
  - `test_merge_driver_host`: config `merge.forge-store.driver` = `worklist.DRIVER % sys.executable.replace("\\", "/")`; both sides ran `worklist.py add`; `git merge` exits 0, both records, two parents, `check` green; the same by `git -C forge merge`. CI on Linux; the Lead runs this target on the owner's Windows machine and records it under measure/runs (estimate until then).
  - `test_merge_driver_states`, a row per state: unset; `"/no/such/python" -B forge/tools/worklist.py merge %O %A %B %P` (fails to start); `false` (exits 1 unwritten); the real driver on a true conflict. Each: git exit 1, `stages` 1-3, `writable` and `words.append` refuse with the door, `check` red; `merge --stages` writes both records, `git add` + `git merge --continue` -> two parents, `check --base <pre-merge>` green. The two no-marker rows also: `git add` of the store as left -> `check` red; after `merge --continue` -> `check --base <pre-merge>` red.
  - `test_merge_driver_own_fault`: in-process `main(["merge", O, A, <missing B>, LIST])` and a path not in STORES -> exit 2, %A holds markers, `parse_store` refuses it.
  - `test_merge3_both_sides`: both `repeat` -> both repeats, history union, `base_problems` empty (R2 case 1); `--priority P2` against `--release yes` -> `agent_source` holds both keys (R2 case 2); owner-set against agent set, equal value -> owner's source kept.
  - `test_merge_seal_doors`: theirs hand-edited -> refused naming theirs; ours likewise; a base hand-edited, resealed later -> door refuses naming the merge base; `--base-read <it>` -> merged; `--base-read <another>` -> refused with the list.
  - `test_merge_true_conflict`: both set `state` differently -> exit 1, stages, markers, id and field named; `merge --stages` reprints, file byte-identical.
  - `test_merge_rules_cover_fields`: a record through add, repeat, every `set` state, `--take-over`, `--priority`, `--release`, owner-set carries only keys `MERGE_RULES` names; unknown differing field -> `no merge rule`; equal everywhere -> kept.
  - `test_merge_stages_door`: store deleted on one side -> refused; add/add -> base None; clash -> Q3's text.
  - `test_merge_dirty_store`: exit 2, store bytes identical.
  - `test_git_list_path`: `git_list` reads owner-words.yaml with the words parser; missing path -> None.
- DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "merge or stages or git_list"`, `python -B forge/tools/worklist.py check`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N3 session_start.py: the driver set at every start, the landing pointer
- owns: forge/hooks/session_start.py, forge/tests/test_start_tools.py, forge/tests/test_hooks.py (session_start rows only, after N4), forge/mechanisms.json (row `forge/hooks/session_start.py`, after N2).
- does:
  1. `driver_text(root)` -> `merge driver: ok | set | not set (<why>) | ? (<why>)`, the `?` form of `git_hooks_text` (AR-27, AR-28: `?` with its reason, never a zero):
     - budget spent -> `? (not collected: start budget)`;
     - `worklist` loaded lazily via `HIO.tool_module`; failure -> `? (worklist.py: <exc>)`;
     - main checkout from `HIO.main_checkout(root, GIT_WAIT_S)`; want = `DRIVER % sys.executable.replace("\\", "/")`;
     - `git config --get merge.forge-store.driver` equal -> `ok`; else `git config merge.forge-store.driver <want>`: exit 0 -> `set`, else `not set (<git's first line>)`.
     From a main checkout or a linked worktree (common config); idempotent.
  2. `compose` builds the hooks line as `hooks_text(root) + "; " + driver_text(root)`; `hooks_text` and `git_hooks_text` stay byte-equal (pins hold); the line is never cut.
  3. Docstring "It prints only" -> "It prints, sweeps worktrees (8) and sets the stores' merge driver in the git config (D-43)"; the hooks line form gains `; merge driver: <state>`.
  4. `WHERE` gains (Q5): "landing a branch: git merge <ref>; a stopped store: python -B forge/tools/worklist.py merge --stages, then git merge --continue -- a neighbour's work" (149 B; WHERE 10 lines, 875 B, critic t-9736).
  5. mechanisms.json `forge/hooks/session_start.py`: protects gains "the stores' merge driver is set in every clone at start (D-43)"; cost gains "up to two git config calls per start, inside the start budget".
- edges: no git or repository -> `? (<why>)`, exit 0 (K1). Two starts at once -> one sets, the other reads `not set (could not lock config file)` or `ok`; the next start settles. A venv python -> latest start wins. A path with a space -> quoted. A clone never started by the hook -> N2's first edge.
- test: `test_start_tools.py`:
  - `test_driver_text_*`: unset -> `set`, value equal to `worklist.DRIVER` with a `/`-form interpreter; second call -> `ok`, config unchanged; non-repository -> `?`; budget spent -> not collected; `config` failing -> `not set (...)`.
  - `test_start_where_landing`: the line present, WHERE within cap, never cut.
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k "driver_text or where_landing"`, `python -B -m pytest forge/tests/test_hooks.py -q -k session_start`, `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/refs.py check`.

### N4 The door's one form kept open (Q2; foreign_write.py unchanged)
- owns: forge/tests/test_hooks.py (two `ROWS` rows).
- does: `ROWS` (B14 rule 3, fixture `mr`) gains `("git merge --continue", 0)` and `("git merge --abort", 0)`; `test_main_checkout_rule` pins both passing in a clean and a dirty main checkout and in the linked worktree. `("git commit -m x", "c")` already holds I5; `main_rule` reads no MERGE_HEAD, so no stopped-merge world.
- edges: a later `LETTERS` row for `merge` turns the rows red: the door cannot close unseen. Indirect forms: the module's named residual.
- test: the two rows, plus N2's `test_merge_driver_states` (ends by `git merge --continue`).
- DoD: `python -B -m pytest forge/tests/test_hooks.py -q -k main_checkout_rule`, `python -B forge/tools/refs.py check`.

### N5 The rule clause (Lead-applied; Q5)
- owns: forge/COORDINATOR.md (Parallel writers line "A session ... not on the Lead's behalf ...", as it stands; ids draft r3 leaves it).
- does: the clause "sends its commit straight to origin/main by its own road, or puts its records through a `w/<...>` branch" (104 B) becomes "keeps its records on its own branch; the holder lands it by `git merge <ref>` (stores: merge driver)" (100 B; `wc -c`, critic t-9736). The commit carries `rule-reworded:` (`forge/tools/rule_cuts.py`). CLAUDE.md not edited.
- edges: `size_ratchet.py` over a ceiling -> the clause shortens, never a ceiling raise (owner's word).
- test: Grep `git merge <ref>` in COORDINATOR.md -> 1 hit (0 before). Control: Grep `git merge` -i over forge less specs -> 2 files today (forge/worklist.yaml, forge/owner-words.yaml), 3 after.
- DoD: `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/rule_cuts.py`, `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

Critic t-9736: `python -B forge/tools/dispatch.py context --all --owns <the 6 files>` -> worklist.py 18, words.py 10, session_start.py 7, mechanisms.json 4, COORDINATOR.md 24, .gitattributes 0. My Grep: case-insensitive, repo less forge/specs, logs, measure/runs, measure/seeded and the two stores (READER_ROOTS less RECORDS, plus README.md, .codex). foreign_write.py unchanged (Q2): no block.

- worklist.py -- `worklist\.py|import worklist|tool_module\("worklist"\)`: 24 files, 86 hits.
  - Prose, unchanged: boot-diet SKILL.md, CLAUDE.md, README.md, plan.json, carriers.json, ci-jobs.json (`check --base {base}` unchanged; `check` gains red rows, no flag).
  - Code, unchanged (no changed name): serve.py (subprocess add/set), foreign_write.py (pane road), mods/worklist (register.tsx, plugin.json, marketplace.json), carry.py, refs.py (`ids`), retro.py (tool keys), words.py (`WORKLIST`); session_start.py's `read_store` read (marker message unchanged).
  - Tests, unchanged: test_hooks.py (but N4's rows), test_refs.py.
  - Changed: COORDINATOR.md -> N5; session_start.py -> N3 (`DRIVER`); mechanisms.json -> N2; test_start_tools.py -> N3; test_worklist.py -> N2.
- words.py -- `words\.py|import words|tool_module\("words"\)`: 20 files, 39 hits.
  - Unchanged: PRINCIPLES.md, calibration.md, README.md, COORDINATOR.md, plan.json, ci-jobs.json; answers.py, refs.py (`read_registry` contract kept); serve.py, carry.py, journal.py, ratchets.py, retro.py, pre-push, session_start.py, test_start_tools.py.
  - Changed: mechanisms.json -> N2; test_words.py -> N1; worklist.py -> N2 (`parse_raw`, `merge3`, `lock_file`, `stages`, `marker_problem`).
- session_start.py -- `session_start\.py|session_start\b`: 13 files, 36 hits, plus .codex/hooks.json.
  - Unchanged: settings.json, .codex/hooks.json (command only); session-handoff SKILL.md, COORDINATOR.md, plan.json (prose); budget.py (`clear_marks`); journal.py, snapshot.py, test_token_tools.py (named only).
  - Changed: mechanisms.json -> N3; test_start_tools.py -> N3; test_hooks.py -> N3 only if a session_start row moves (pins untouched), plus N4's rows.
- mechanisms.json -- `mechanisms\.json`: 6 files, 13 hits. builder.md, factory/RULES.md, COORDINATOR.md -> unchanged (prose); size_ratchet.py, test_budgets.py -> unchanged (keys unchanged).
- COORDINATOR.md -- the 24 `context` readers, each unchanged: the replaced clause (`straight to origin/main|by its own road|its records through a`, -i, less specs, logs, measure) hits COORDINATOR.md only (1, the positive itself). Agents architect.md, builder.md, critic.md, designer.md; skills boot-diet, idea-goal, session-handoff, session-retro; AGENTS.md; CLAUDE.md; factory/RULES.md; PRINCIPLES.md; plan.json; budgets.json (`rules_coordinator` ceiling: the file shrinks 4 B); calibration.md; budget.py; refs.json; rule-cuts.json (rule_cuts.py reads N5's `rule-reworded:` in N5's DoD); test_dispatch_paths; test_hooks; test_rule_cuts; test_seeded; test_words; journal.py. size_ratchet.py, refs.py run in N5's DoD.
- .gitattributes -- `gitattributes`: 14 files, 21 hits, all under forge/specs plus one owner-words record; READER_ROOTS less RECORDS: 0 (control: the same call found the 14). Readers: git; Go card C1-8 (seam). size_ratchet `MECH` holds no root file: no mechanism row owed.
- Changed or new names -- `git_list|read_registry|writable\(|parse_store`: 7 files, 24 hits: answers.py, refs.py (`read_registry`) -> contract unchanged; `git_list` outside worklist.py: 0; seeded.py's `writable` unrelated. New `def stages|marker_problem|base.read|render_data|merge_problems` over forge less specs: no definition or flag (1 unrelated prose hit, refs.py "base reader"; control `def read_store|def writable` -> worklist.py, same tool and glob).

Blind spots (critic.md readers-search line):
- Transitive: callers of `writable` (add, repeat, set, owner-set) and of `append` (`add`) pass the parse road and the `stages` read; only marker and stopped-merge messages change. `read_registry` callers (answers, refs, resolve_id) keep the contract.
- Built path or name: git builds the driver call from `.gitattributes` and `merge.forge-store.driver`; `forge/tools/worklist.py` resolves at the work-tree top (M4; Windows: host row).
- Pinned VALUE: the hooks line (`tracked executable|hooks: harness|hooks_text\(|git_hooks_text\(` in forge/tests: test_hooks 8 hits, on the two functions left byte-equal); WHERE's cap (test_start_tools); test_hooks `ROWS` (N4 adds, changes none).
- Short stem: `"merge"|merge-file|merge3|def merge` over forge tools, hooks, tests -> test_hooks 1 (fixture `git merge`), test_rule_cuts 2: no clash.
- Prose out of scope: specs and reviews naming join stay history.
- Stale base: no shell; the Lead's `context` run states it.

## 4. Siblings (forge/siblings.md axis 1)

- Both stores: one `merge3` form, one `Store` row, one `merge_bytes`, driver, CLI; one blob reader (`git_list`, R5 (a)); one stage reader (`words.stages`); shared `sealed_store`, `parse_raw`, marker test.
- Seal doors alike for both stores: ours, theirs, base (N2 edges, Q6). Every driver state ends where no tool reads clean (I8).
- One landing door `git merge --continue`: N2, WHERE (N3), pinned (N4). Second superseder via `registry_findings`.
- Test order: N2 sets the driver from `worklist.DRIVER`; N3 pins the start writes the same value.

## 5. Lead rulings and forks

Ruled (08.12.2026):
- Q1 (a): a base failing its seal is refused, naming the base commit (N2 (4)).
- Q2: `git merge --continue` is the door's one form; the pathless-commit carve-out withdrawn; foreign_write.py unchanged; N4 pins it.
- Q3: a clash is refused; door: "abort (`git merge --abort`), retire the record on one side with its tool and add it again under a fresh id, then merge again".
- Q4 (a): driver and `merge --stages` run in a linked worktree too.
- Q5 (a): this draft owns the landing clause (N5) and WHERE pointer (N3 (4)).
- Q6 (a) (the Lead, r3): `merge --stages --base-read <commit>`, only for a commit in `git merge-base --all HEAD MERGE_HEAD`, base judged by shape; the one loosening, on the Lead's word, bound to one merge (C8 settled by it).
- Q7 (a) (the Lead, r3): write roads (`writable`, `append`) read `stages`; `check` judges the stopped merge, MERGE_HEAD and merge commits in range; reads stay free of git calls (the start budget).
- F4 (r3 brief): ids N1 built (w/t-9737), not reopened; the words half of the stopped-merge refusal is landing N1's, after ids N1 merges (Q9 (a)).

Open forks (cards written for the recommended option):
- Q6. Base door (F2, C8). (a) recommended: `merge --stages --base-read <commit>`, only for a commit in `git merge-base --all HEAD MERGE_HEAD`; base judged by shape, a shape failure read as None. Cost: one flag, one row; a loosening on the Lead's word, bound to one merge. (b) the flag reads the base as None at once (add/add): simpler, but every record changed on one side since the base clashes. (c) no flag, the owner settles by hand: the r2 loop, refused by the brief's edge.
- Q7. Where a store left as ours' bytes is refused (F1 (b)). (a) recommended: write roads (`writable`, `append`) read `stages`; `check` judges the stopped merge, MERGE_HEAD, merge commits in range. Cost: one git call per write. (b) every read refuses too (view, line, the start's work list line): one git call per read, paid by the start budget. (c) only `check` on merge commits: a write between stop and commit stays open, and the door would overwrite it.

## 6. Small choices closed by the designer

- SC1. One driver name and CLI for both stores, chosen by %P via `STORES`. SC2. Relative script path, `/`-form `sys.executable`, quoted (M4).
- SC4. Ours first, then theirs' new records and entries in theirs' order. SC5. The driver part joins the hooks line.
- SC6. `merge3` pure. SC7. The hand door in worklist.py for both stores; words.py holds `stages` only (lowest in the import chain).
- SC8. N4 pins by test rows. SC9. The driver bypasses argparse, so no usage exit skips the markers (SC3 folded in).
- SC10. `merge_problems` judges ids only, in `check` (CI runs it with `--base`); words judged there via `STORES`.
- SC11. One module-scoped git world, a clone per row; `false` stands for a driver exiting unwritten.

## 7. Reading trail and facts

Lead and critic facts: the probe (`cat measure/runs/20261208-merge-driver-probe/result.md`); critic t-9736 runs (`bash /tmp/claude-0/s/162320899550/scratchpad/t-9736-1/exp.sh`, git 2.43.0): M1-M6 as in section 1; WHERE `9 725` now, 875 B and 10 lines after; clause `wc -c` 104 and 100; `dispatch.py context` readers 18/10/7/4/24/0; `grep -rIil "git merge" forge --exclude-dir=specs` -> 2 files.

Facts I added, by reading:
- exp.sh, drv.py (M2 config `"/no/such/python" -B forge/tools/worklist.py merge %O %A %B %P`; M3 `exit1_nowrite`).
- worklist.py: `parse_store`, `read_store`, `writable`, `lock_path`, `locked`, `git`, `base_problems`, `git_list`, `cmd_check`, `cmd_reseal`, `build_parser`, `main`; the field writers (MERGE_RULES' field list).
- words.py at /home/user/wt-t-9737: `read_registry`, `render`, `registry_findings`, `append(root, rec, session)`, `add`; no `DOOR`.
- journal.py: `git_rc`, `git_text`, `NO_REPO`, `linked_worktree`, `linked`, `take_lock`.
- ci-jobs.json: `worklist.py check --base {base}`, `words.py check`.
- test_hooks.py: `ROWS` (holds `("git commit -m x", "c")`), fixture `mr`, `test_main_checkout_rule`.
- session_start.py, _io.py: AR-27/AR-28 at `git_hooks_text`. D-43: "Dropped: ... invariant I7".
- Grep with positive controls: `git merge` -i over forge less specs -> 2 files; the replaced clause -> COORDINATOR.md 1; new names -> no definition; `parse_store|read_store` readers -> 7 files, 20 hits; section 3's r2 counts.

Estimates (no shell; the Lead runs them):
- Windows: driver cwd, %P form, CRLF (`test_merge_driver_host` on the owner's machine).
- whether git writes MERGE_HEAD before running a driver (unmeasured; so the driver names no commit, the door does).
- sizes: N2 (`wc -l` after build); this file (`wc -c`, at most 40,000; Grep line-length bands give about 38,200); `refs.py check`.

Read: the brief; verdict t-9736 whole; draft r2 whole; D-43; the scratch scripts; worklist.py, words.py (built), journal.py, test_hooks.py, ci-jobs.json at the symbols above.
Needed beyond the manifest: none written; read only.
