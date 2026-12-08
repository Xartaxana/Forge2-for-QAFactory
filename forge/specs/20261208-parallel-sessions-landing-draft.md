# Parallel sessions: a neighbour's branch lands by git's merge, the store tool as merge driver -- designer draft t-9732

status: draft r2 for Lead acceptance; nothing here is applied. Q1-Q5 are ruled by the Lead (section 5); every card is written for the rulings.
designer: t-9732 (this file; fix round r2 of r1, full rewrite: section 1 changed). It replaces N3 and N6 of forge/specs/20261208-parallel-sessions-ids-draft.md, as D-43 directs.
manifest-skip: factory/ -- no factory path touched; manifest-skip: exam and memory zones -- non-goals, read only (the measure/runs probe was read).
source: D-43 (forge/specs/reviews/20261208-architect-queue.md, section L-89); probe measure/runs/20261208-merge-driver-probe/result.md (git 2.43.0); re-review forge/specs/reviews/20261208-parallel-sessions-ids-rereview.md R2, R5 (a), (c), (d).
seam: the ids draft writes id grammar, issuers and readers only; this file writes nothing about ids. `.gitattributes` is one file shared with Go card C1-8 (forge/specs/20261208-go-followups-cards-draft.md): whichever card lands first creates it, and the other adds its own lines.

## Revision r2

- Size 40583 B (the Lead's `wc -c`) -> full rewrite, tightened; no node, key or test row dropped -> all.
- Q1 (a) ruled -> refusal names the base commit -> N2 (2), edges; 5.
- Q2 ruled: `git merge --continue` is the door's one form -> N4 is a door pin (one test_hooks row); foreign_write.py is untouched; N3's REFUSED edit dropped; the foreign_write mechanism row and its readers block dropped; door texts -> section 1, N2, N3, N4, 3, 5.
- Q3 ruled -> the clash door text in N1 (2), N2 (1) -> 5.
- Q4 (a), Q5 (a) ruled -> N2 (4), N3 (4), N5 -> 5.
- C3 removed: ids draft r3 (read in the working tree; its Revision r3 "Left:" line drops N3, N6, the Parallel writers line and the WHERE pointer). N5 now rewrites the line as it stands today.
- C6 -> the seam line above.
- ids draft r3 Q8 (a) puts the second-superseder check in its N1 item 8 -> my N1 copy removed; the merge reaches it through `registry_findings` -> N1. Its Q9 (a): ids N1 lands first on shared files -> order.
- New C4: "N4 shrinks to door text only" against "no node dropped" -> N4 kept as the pin that keeps the door open -> 0, N4.

## 0. Contradictions in the brief (reported, not resolved)

- C1. The brief names `forge/tools/session_start.py`; the hook is `forge/hooks/session_start.py` (Glob: one file).
- C2. session_start.py's docstring says "It prints only"; D-43 has it set the git config. It already writes (worktree sweep, B17 (e)); N3 amends the docstring.
- C4. Q2's ruling leaves no hook text to change. N4 stays as the node that pins `git merge --continue` passing rule (c) in the main checkout, so a later letter cannot close the door unseen. The door words live in N2's printed steps and N3's WHERE line.
- C5. "one sealed store": forge/owner-words.yaml has no seal field. Its integrity is the canonical rendering (`words.py::append`, B3-2: bytes equal `render(records)`, CRLF read as LF). "Seal" for words means that.
- C7. R5 (c) also covers the base's seal, which no side can reseal; R5 (d) leaves the clash door to the Lead. Both are ruled (Q1, Q3).

## 1. Scope, invariants, variety

Goal. A neighbour session's branch (an Architect, a second Lead, any clone) lands on the holder's branch by an ordinary `git merge <ref>`. Git merges every other path, writes the merge commit and refuses over a dirty store by itself (probe). Only the two sealed stores need code. Each gets one pure three-way function, which git runs as a merge driver. When git stopped, the same function runs by hand over index stages 1-3, and the merge ends by `git merge --continue`.

What exists (read):
- worklist.py: `parse_store` (shape, conflict markers), `seal_of`, `writable` (seal mismatch refused), `render`, `base_problems(head, base)` (ids kept, history a continuation, owner values), `git_list(root, ref)` (absence by `ls-tree`), `git`.
- words.py: `read_registry`, `render`, `append` (canonical test, B3-2), `common_problems`, `registry_findings(records)` (pure), `add` (lock `journal.jdir(root)/.lock`).
- No root `.gitattributes` (Glob: `forge/specs/.gitattributes` `* -text`, and an exam fixture).
- foreign_write.py: `merge` is in no `LETTERS` row (read); the critic t-9718 measured `git merge --continue` -> exit 0, two parents (quoted in the ids draft r2, section 1; not re-run).
- session_start.py: `hooks_text`; `git_hooks_text`, which test_hooks pins byte for byte; `WHERE` (9 lines, 725 B, cap 10 lines and 1000 B: critic t-9729).
- Probe (git 2.43.0, cloud): no driver -> exit 1, stages 1-3; dirty store -> exit 2, nothing changed; driver and clean tree -> exit 0, both sides' records, two parents; driver exits 1 -> exit 1, CONFLICT, stages 1-3. Windows not measured.

Invariants touched (each with its change check in a DoD):
- I1. No record lost: every id of base, ours and theirs is in the merged store; a base id gone on a side stops the merge. Check: `merge3` rows (N1, N2); `base_problems(merged, base)` empty on every green merge.
- I2. Never a silent merge: every two-sided difference has a named rule or stops at stages 1-3. Check: the coverage row and the unruled-field row (N2).
- I3. A store is written whole by its tool's render and passes its seal (worklist `seal_of`; words canonical). Check: green merge rows re-read the bytes through the store's reader.
- I4. The owner's value never changes without her (B11). Check: the owner-source row (N2), `base_problems`.
- I5. B14 rule 3 (c) unchanged: a pathless `git commit` stays refused in the main checkout; the merge ends by `git merge --continue`. Check: N4's pin row.
- I6. No rule-file growth: N5's clause is no longer than the one it replaces. Check: `size_ratchet.py` (N5).
- I7. A store in a stopped merge is unreadable to its own tools until the hand door runs, so no tool builds on it and a `git add` of it is red at the next `check`. Check: the markers row (N2).

Variety: none on the factory axes 1-13 of the frame spec section 1 (a forge mechanism; no project, language or surface). Forge variety, each held by data:
- host (Windows | Linux): the driver command is built from `sys.executable` in `/` form; no code reads a host name.
- git version: %P needs git 2.10 or later (estimate); the host row measures.
- tree (main | linked): driver and hand door run alike (Q4).
- driver state (configured | absent | stale | refusing): every state that is not a clean merge ends in stages 1-3 with markers, and one door.

Checks added or altered (owner, class):
- Seal of each driver input: data, shape.
- Three-way field judge, clash, base id gone: data, xref.
- Unruled differing field: data, shape.
- Markers on refusal: data, safety (P13).
- Driver config at start: data, presence.
- Settling a true conflict on one side: the Lead's judgment, P27.
- Door pin: data, safety (P13), on the Lead's Q2 ruling.

Direction of error.
- `merge3` errs RED (stops the merge) on a seal failure, an unruled differing field, a base id gone, a both-sided change or a clash. It picks a side only by named rules: ours first in order; for an equal priority or release value, the side holding the owner's source.
- The start line never says `ok` without reading the config back.
- No gate is loosened (Q2).

Adversarial inputs:
- both sides `repeat` one record; ours `set --priority P2`, theirs `set --release yes`; one priority set to one value from two sessions; ours owner-set, theirs agent set, equal value;
- both close one record with two commits; ours closes, theirs takes over;
- theirs edited by hand without reseal; a non-canonical words file; an unknown field; a base record deleted on one side; a store deleted on one side; an empty %O (add/add); CRLF inputs;
- a stale python path in the config; the driver run from a subdirectory.

## 2. Nodes

Order: N1 and N4 in parallel (disjoint owns); then N2 (imports N1); then N3 (reads N2's constants; owns test_hooks session_start rows after N4); then N5 (Lead-applied). Against the ids draft (its Q9 (a)): N1 and N2 after its N1 (words.py, worklist.py, their tests, the words.py mechanism row); N3 after its N4 (session_start.py REFUSED, test_start_tools.py). Narrow pytest targets only (CLAUDE.md); new test functions carry the names the DoD selects.

### N1 words.py: one parse road, the pure merge
- owns: forge/tools/words.py, forge/tests/test_words.py.
- does:
  1. `parse_raw(raw, name, canonical)` -> (records, error): the body of `read_registry` moved out whole. It gains a conflict-marker test with `parse_store`'s regex and message form (`<name>:<n>: merge conflict marker`). With `canonical` it also requires `raw.replace(b"\r\n", b"\n") == render(records)`, the test `append` makes inline today, now made once. `read_registry` = read + `parse_raw(raw, REG, False)` (contract unchanged); `append` uses `parse_raw(..., True)` (message unchanged).
  2. `merge3(base, ours, theirs)` -> (records, problems), pure; records lists, base `[]` when absent. A record is immutable (B3), so every field's rule is `fixed`.
     - A base record missing on a side -> `<id>: present at the base, gone on <side>`; one that differs -> `<id>: changed on <side> outside words.py`.
     - Merged = ours, then theirs' records whose id ours lacks, in theirs' order.
     - One id new on both sides: equal -> one copy; different -> `<id>: clash, two different records; door: abort (`git merge --abort`), retire the record on one side with its tool and add it again under a fresh id, then merge again` (Q3).
     - Last, the red rows of `registry_findings(merged)` that neither side's own findings hold are problems (the merge adds no red). This brings in the second-superseder refusal of the ids draft's N1 item 8, with no copy.
  3. `lock_file(root)` = the path `add` locks today; `add` uses it (N2's door locks the same file).
- edges: base bytes `b""` -> `[]` (git passes an empty %O on add/add; estimate, N2 row). An unknown field -> `problems()` red -> new red -> refused. CRLF is judged as LF, as `append` does.
- test (strongest first): `test_words.py`:
  - `test_merge3_*`: both sides append -> union, ours first, findings clean; one id with two bodies -> clash with the door text; a base record changed on theirs -> refused naming theirs; a base record gone on ours -> refused; both sides supersede one word -> refused (through `registry_findings`).
  - `test_parse_raw_*`: a marker line -> `merge conflict marker` with its line; non-canonical -> refused; CRLF canonical -> accepted.
- DoD: `python -B -m pytest forge/tests/test_words.py -q -k "merge3 or parse_raw"`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N2 worklist.py: the pure merge, the driver, the hand door, .gitattributes
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, .gitattributes (create, or add lines: seam), forge/mechanisms.json (rows `forge/tools/worklist.py`, `forge/tools/words.py`).
- does:
  1. `MERGE_RULES` (data, one row per field) and `merge3(base, ours, theirs)` -> (data, problems), pure; each argument a parsed store or None. Top level: `schema` equal on all three, else refused; `records` by `id`; `reseals` append-only; `seal` recomputed by `render`. Per record present in base and both sides:
     - `id`: the key.
     - `kind`, `topic`, `text`, `source`, `created`, `goal`, `for`: scalar three-way. Equal sides -> that value; one side equal to base -> the other; both changed differently -> `<id> <field>: changed on both sides`. Absent is a value.
     - `state` group (`state`, `probe`, `redecide`, `commit`, `answer`, `reason`, `by`, `since`): the tuple is judged as one scalar (`state_fields` sets and drops them together).
     - `priority` group (`priority`, `owner_source.priority`, `agent_source.priority`) and `release` group (`release`, `marked_after_tag`, `owner_source.release`, `agent_source.release`): the value is judged three-way, and the members follow the side whose value is taken. Both changed to an equal value -> the side holding the `owner_source` key, else ours. `owner_source`/`agent_source` are dicts judged key by key through these groups; an empty source dict is dropped (as `change_field`); any other key is unruled.
     - `repeats`, `history`, top-level `reseals`: append-only. Base must be a prefix of each side, else `<id> <field>: not a continuation on <side>`. Merged = ours, then theirs' entries past base that ours lacks (compared whole), in theirs' order.
     - A field in no row: kept when equal on all three, else `<id> <field>: no merge rule`.
     Records: a base id missing on a side -> refused (I1); a record new on one side is appended, ours first. One id new on both sides: equal -> one copy; different -> clash, with Q3's door text as in N1. Pure post-checks: no duplicate id; `REQUIRED` everywhere; no field with both sources; `base_problems(merged, base)` empty. Checks needing the rows file or the registry (mid-merge itself) stay with `worklist.py check` in CI.
  2. `STORES = {LIST: (sealed_store, merge3, render_store), words.REG: (words parse, canonical, words.merge3, words.render)}`. `sealed_store(raw, name)` = `parse_store` plus the `seal_of` test; `writable` calls it too (one seal test). `merge_bytes(path, raws)` -> (bytes, problems): base `b""` -> None; each side must parse and pass its seal, else `<side>: <error>`. A base failing its seal -> `base <commit or stage 1>: <error>; door: the Lead reads the diff, reseals one side to carry the base's records whole, then merge --stages` (Q1). It runs the store's `merge3` and renders. On problems it returns ours' bytes inside git-style markers (`<<<<<<< forge-store: <first problem>`, ours, `=======`, theirs, `>>>>>>> theirs`). The driver and the hand door share it.
  3. `DRIVER_NAME = "forge-store"`, `DRIVER = '"%s" -B forge/tools/worklist.py merge %%O %%A %%B %%P'` (one home; N3 formats it). The subcommand `merge <base> <ours> <theirs> <path>` reads a `\` path as `/`; a path not in STORES -> exit 2 `no merge rule for <path>`. It writes the result over `<ours>` (tmp + `os.replace`). Clean -> `merged <path>: <n> records`, exit 0. Otherwise it writes the markers, prints `conflict: <path>: <problem>` per problem and `door: python -B forge/tools/worklist.py merge --stages`, exit 1.
  4. Hand door `merge --stages [--root D]`, per STORES path:
     - stages from `git ls-files -u -z -- <path>`; none -> skipped;
     - stage 2 or 3 absent -> `<path>: deleted on one side; a store is never deleted: restore it on that side`; stage 1 absent -> base None;
     - blobs read by (5), then `merge_bytes`; problems -> printed, file unchanged, exit 1;
     - clean -> under the store's lock (`lock_path` / `words.lock_file`) it writes the working file and prints `merged <path>; next: git add <path>, then git merge --continue` (Q2);
     - no store unmerged -> `no store in conflict`, exit 0.
     It runs in any tree (Q4): it writes git's merge of committed sides, never a new record.
  5. R5 (a), no third reader: `git_list`'s `git show` step becomes `blob(root, spec, name, parse)`. Its callers are `git_list(root, ref, rel=LIST, parse=parse_store)` (ref check and `ls-tree` absence as today, any path) and the door (`:<n>:<path>`). `ratchets.py::base_doc` stays untouched.
  6. `writable` and `words.append` read a marker error as `a merge stopped on this store: worklist.py merge --stages`, in place of the reseal door.
  7. `.gitattributes`: `forge/worklist.yaml merge=forge-store`, `forge/owner-words.yaml merge=forge-store`, and a comment naming `worklist.py merge`.
  8. mechanisms.json:
     - `forge/tools/worklist.py`: protects gains "a neighbour's branch lands by git merge with this tool as the stores' merge driver; a stopped merge resolves by `merge --stages`"; origin gains D-43, L-89; cost gains "merge3, driver, door: about 150-200 lines with tests (estimate)"; pays, detector and skip gain "the merge rows under ci:tests".
     - `forge/tools/words.py`: protects gains "the registry merges by union"; origin gains D-43; cost gains "merge3 about 40 lines (estimate)".
- edges, each with its invariant:
  - Driver not configured -> git's text merge. When both sides changed a store, both changed its last line (the work list's seal, the words tail), so the merge stops with markers and stages 1-3 (probe row 1). Door: `merge --stages`. I2, I7.
  - Driver refusing (true conflict, seal, unruled field, clash) -> exit 1, markers, stages 1-3, reasons printed; `merge --stages` reprints them. A true conflict is settled as: `git merge --abort`, `set` the record on one side to agree (or the Lead reseals, for a field no command writes), commit, merge again. I2.
  - Driver failing to start (stale python: sh 127; an old branch without `merge`: argparse 2) -> the same state and door; the next start rewrites the config (N3). I2.
  - Dirty store -> git exit 2, nothing changed (probe). Door: the named-path commit of the stores, then merge. I3.
  - Windows unmeasured: the `/`-form python through git's sh, the driver's cwd (relative script path) and the %O/%A/%B line ends (CRLF judged as LF anyway) each have a row. The hand door holds whatever the driver does. I2.
  - Seal failing on a side -> refused naming it. Ours: the Lead reads the diff, `worklist.py reseal`, merge again. Theirs: the neighbour reseals on its branch. Base: refused naming the base commit (Q1). I3.
  - A field with no rule -> kept only when equal on all three, else refused naming id and field; the coverage row keeps the table complete. I2.
  - One side only changed a store -> git takes it whole, no driver call.
- test (strongest first): `test_worklist.py`:
  - `test_merge_driver_host`, the measurement row. Setup: a tmp repo with this `.gitattributes`, the config set by `session_start.driver_text`, two branches each running `worklist.py add`. `git merge` exits 0 with both records, two parents and `worklist.py check` green; the same from a subdirectory (`git -C forge merge`). CI runs it on Linux. The Lead runs this target on the owner's Windows machine and records the output under measure/runs; the Windows result is an estimate until then.
  - `test_merge3_both_sides`: both `repeat` one record -> both repeats, history union, `base_problems` empty (R2 case 1). `--priority P2` against `--release yes` -> `agent_source` holds both keys (R2 case 2). Owner-set against agent set, equal value -> the owner's source kept.
  - `test_merge_true_conflict`: both set `state` differently via git -> exit 1, stages 1-3, markers, id and field named; `merge --stages` reprints and leaves the file byte-identical.
  - `test_merge_dirty_store`: exit 2, store bytes identical.
  - `test_merge_seal_failure`: theirs hand-edited without reseal -> refused naming theirs; ours likewise; base -> refused naming the base commit.
  - `test_merge_rules_cover_fields`: a record taken through add, repeat, every `set` state, `--take-over`, `--priority`, `--release` and owner-set carries only keys `MERGE_RULES` names. An unknown field that differs -> `no merge rule`; equal everywhere -> kept.
  - `test_merge_stages_door`: driver unset -> git exit 1 -> `merge --stages` writes a sealed store with both records and prints the steps; `git add` + `git merge --continue` -> two parents. A store deleted on one side -> refused. Add/add -> base None. A clash -> refused with Q3's text.
  - `test_merge_markers_block_tools`: after a refused driver, `worklist.py add` and `words.py add` refuse with the door; `worklist.py check` is red.
  - `test_git_list_path`: `git_list` reads owner-words.yaml with the words parser; a missing path -> None.
- DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "merge or stages or git_list"`, `python -B forge/tools/worklist.py check`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N3 session_start.py: the driver set at every start, the landing pointer
- owns: forge/hooks/session_start.py, forge/tests/test_start_tools.py, forge/tests/test_hooks.py (session_start rows only, after N4), forge/mechanisms.json (row `forge/hooks/session_start.py`, after N2).
- does:
  1. `driver_text(root)` -> `merge driver: ok | set | not set (<why>) | ? (<why>)`:
     - budget spent -> `? (not collected: start budget)`;
     - `worklist` loaded lazily via `HIO.tool_module`; a failure -> `? (worklist.py: <exc>)`;
     - main checkout from `HIO.main_checkout(root, GIT_WAIT_S)`; want = `DRIVER % sys.executable.replace("\\", "/")`;
     - `git config --get merge.forge-store.driver` equal -> `ok`; else `git config merge.forge-store.driver <want>`: exit 0 -> `set`, else `not set (<git's first line>)`.
     It runs on every source, from a main checkout or a linked worktree (the config is common), and is idempotent.
  2. `compose` builds the hooks line as `hooks_text(root) + "; " + driver_text(root)`; `hooks_text` and `git_hooks_text` stay byte-equal (pins hold). The hooks line is never cut.
  3. Docstring: "It prints only" becomes "It prints, sweeps worktrees (8) and sets the stores' merge driver in the git config (D-43)". The hooks line form gains `; merge driver: <state>`.
  4. `WHERE` gains one line (Q5): "landing a branch: git merge <ref>; a stopped store: python -B forge/tools/worklist.py merge --stages, then git merge --continue -- a neighbour's work". That makes 10 lines and about 860 B, within the cap (10 lines, 1000 B).
  5. mechanisms.json row `forge/hooks/session_start.py`: protects gains "the stores' merge driver is set in every clone at start (D-43)"; cost gains "up to two git config calls per start, inside the start budget".
- edges: no git or no repository -> `? (<why>)`, exit 0 (K1). Two sessions starting at once -> one sets, the other reads `not set (could not lock config file)` or `ok`; the next start settles it. A venv python -> the latest start wins (any python runs the tool). A path with a space -> quoted. A clone never started by the hook -> N2's first edge.
- test: `test_start_tools.py`:
  - `test_driver_text_*`: unset -> `set`, value equal to `DRIVER` with a `/`-form interpreter; second call -> `ok`, config unchanged; a non-repository -> `?`; budget spent -> not collected; `config` failing -> `not set (...)`.
  - `test_start_where_landing`: the line present, WHERE within its cap, never cut.
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k "driver_text or where_landing"`, `python -B -m pytest forge/tests/test_hooks.py -q -k session_start`, `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/refs.py check`.

### N4 The door's one form kept open (Q2: `git merge --continue`; foreign_write.py unchanged)
- owns: forge/tests/test_hooks.py (one main-rule row).
- does: `test_main_rule_merge_continue_passes`. In a main checkout stopped on a merge (MERGE_HEAD present), `foreign_write.main_rule` returns None for `git merge --continue` and `git merge --abort`. A pathless `git commit -m x` there is still refused with letter (c) (I5 unchanged). The row pins the door; it changes no hook.
- edges: a later `LETTERS` row for `merge` turns this row red, so the door cannot close unseen. The commit `--continue` makes is git's whole index, as the critic t-9718 measured (two parents). Indirect forms are the module's named residual, as today.
- test: the row above, plus N2's `test_merge_stages_door`, which ends by `git merge --continue`.
- DoD: `python -B -m pytest forge/tests/test_hooks.py -q -k main_rule_merge_continue`, `python -B forge/tools/refs.py check`.

### N5 The rule clause (Lead-applied; Q5)
- owns: forge/COORDINATOR.md (the Parallel writers line "A session ... not on the Lead's behalf ...", as it stands; ids draft r3 leaves it).
- does: the clause "sends its commit straight to origin/main by its own road, or puts its records through a `w/<...>` branch" (104 B) becomes "keeps its records on its own branch; the holder lands it by `git merge <ref>` (stores: merge driver)" (100 B; both counted by hand, estimate). The commit carries `rule-reworded:` (`forge/tools/rule_cuts.py`). CLAUDE.md is not edited.
- edges: `size_ratchet.py` over a ceiling -> the clause shortens, never a ceiling raise (the owner's word).
- test: Grep `git merge <ref>` in COORDINATOR -> 1 hit. Control: Grep `git merge` -i over forge less specs hits 10 files, COORDINATOR not among them.
- DoD: `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/rule_cuts.py`, `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

No shell. The Lead's command: `python -B forge/tools/dispatch.py context --all --owns forge/tools/worklist.py forge/tools/words.py forge/hooks/session_start.py forge/mechanisms.json forge/COORDINATOR.md .gitattributes`. Below is my Grep, case-insensitive, over the repo less forge/specs, logs, measure/runs, measure/seeded and the two stores (READER_ROOTS less RECORDS, plus README.md and .codex). foreign_write.py is not changed (Q2), so it has no block.

- worklist.py -- `worklist\.py|import worklist|tool_module\("worklist"\)`: 24 files, 86 hits.
  - Prose or text, unchanged: .claude/skills/boot-diet/SKILL.md, CLAUDE.md, README.md, plan.json, carriers.json, ci-jobs.json.
  - Code, unchanged (no changed name): serve.py (subprocess add/set), foreign_write.py (pane road), mods/worklist (register.tsx, plugin.json, marketplace.json), carry.py and refs.py (`ids`), retro.py (tool keys), words.py (`WORKLIST`).
  - Tests, unchanged: test_hooks.py (but N4's row), test_refs.py.
  - Changed: COORDINATOR.md -> N5; session_start.py -> N3 (`DRIVER`, `DRIVER_NAME`); mechanisms.json -> N2; test_start_tools.py -> N3; test_words.py -> N1; test_worklist.py -> N2.
- words.py -- `words\.py|import words|tool_module\("words"\)`: 20 files, 39 hits.
  - Unchanged: PRINCIPLES.md, calibration.md, README.md, COORDINATOR.md, plan.json, ci-jobs.json; answers.py and refs.py (`read_registry` contract kept); serve.py, carry.py, journal.py, ratchets.py, retro.py, pre-push, session_start.py, test_start_tools.py.
  - Changed: mechanisms.json -> N2; test_words.py -> N1; worklist.py -> N2 (`parse_raw`, `merge3`, `lock_file`).
- session_start.py -- `session_start\.py|session_start\b`: 13 files, 36 hits, plus .codex/hooks.json.
  - Unchanged: settings.json and .codex/hooks.json (command only); session-handoff SKILL.md, COORDINATOR.md, plan.json (prose); budget.py (`clear_marks`); journal.py, snapshot.py, test_token_tools.py (named only).
  - Changed: mechanisms.json -> N3; test_start_tools.py -> N3; test_hooks.py -> N3 only if a session_start row moves (pins untouched), plus N4's row.
- mechanisms.json -- `mechanisms\.json`: 6 files, 13 hits. builder.md, factory/RULES.md, COORDINATOR.md -> unchanged (prose). size_ratchet.py, test_budgets.py -> unchanged (keys unchanged).
- COORDINATOR.md -- budgets.json (rules_coordinator), size_ratchet.py, rule_cuts.py, refs.py, words.py -> unchanged code; N5's DoD runs them. Clause pin: `the holder lands it` over forge less specs -> 0 (control: `not on the Lead's behalf` -> COORDINATOR, 1).
- .gitattributes -- `gitattributes`: 14 files, 21 hits, all under forge/specs plus one owner-words record. READER_ROOTS less RECORDS: 0 (control: the same call found the 14). Readers: git, and Go card C1-8 (seam). size_ratchet `MECH` holds no root file, so no mechanism row is owed.
- Changed names -- `git_list|commit_letter|MAIN_DOORS|read_registry|writable\(|parse_store`: 7 files, 24 hits. answers.py, refs.py (`read_registry`) -> contract unchanged. `git_list` outside worklist.py: 0. seeded.py's `writable` is unrelated. `commit_letter`, `MAIN_DOORS` -> not changed (Q2).

Blind spots (critic.md readers-search line):
- Transitive: the callers of `writable` (add, repeat, set, owner-set) and of `read_registry` (answers, refs, resolve_id) pass through the parse road; only the marker message changes.
- Built path or name: git builds the driver call from `.gitattributes` and `merge.forge-store.driver`. `forge/tools/worklist.py` resolves in the merging tree (estimate: git runs a driver at the work tree's top; the host row measures).
- Pinned VALUE: the hooks line (`tracked executable|hooks: harness|hooks_text\(|git_hooks_text\(` in forge/tests: test_hooks 8 hits, on the two functions left byte-equal); WHERE's cap (test_start_tools).
- Short stem: `"merge"|merge-file|merge3|def merge` over forge tools, hooks, tests -> test_hooks 1 (a fixture `git merge`), test_rule_cuts 2: no clash.
- Prose out of scope: specs and reviews naming join stay as history.
- Stale base: no shell; the Lead's `context` run states it.

## 4. Siblings (forge/siblings.md axis 1)

- worklist.py and words.py: one form `merge3(base, ours, theirs)` -> (result, problems), one shell `merge_bytes`, one driver name, one CLI (N1, N2).
- Store at a ref and at a stage: one blob reader inside `git_list` (R5 (a)); `ratchets.base_doc` stays, no third.
- Seal: `writable` and the driver share `sealed_store`; `append` and the driver share `parse_raw`.
- No driver, a refusing driver and a failing driver end in one state (stages 1-3, markers) with one door.
- Second superseder: the ids draft's one rule, reached by the merge through `registry_findings`.
- One landing door, `git merge --continue`, named in N2's steps, WHERE (N3) and pinned (N4).

## 5. Lead rulings (08.12.2026, on the r1 forks)

- Q1 (a): a base failing its seal is refused, naming the base commit (N2 (2), edges).
- Q2: `git merge --continue` is the door's one form (it passes rule (c) today); the pathless-commit carve-out of rule (c) is withdrawn; foreign_write.py is not changed. N4 keeps the door pinned (C4).
- Q3: a clash is refused; door text: "abort (`git merge --abort`), retire the record on one side with its tool and add it again under a fresh id, then merge again" (N1 (2), N2 (1)).
- Q4 (a): the driver and `merge --stages` run in a linked worktree too (N2 (4)).
- Q5 (a): this draft owns the landing clause (N5) and the WHERE pointer (N3 (4)); ids draft r3 dropped its join text (read).

## 6. Small choices closed by the designer

- SC1. One driver name and one CLI (`worklist.py merge`) for both stores, the store chosen by %P through `STORES`; worklist.py already imports words.
- SC2. The driver command uses the relative script path (the merging tree's own tool) and the start's `sys.executable` in `/` form, quoted.
- SC3. A refusing driver writes markers into %A, so its state equals the no-driver state (I7).
- SC4. Order: ours first, then theirs' new records and entries in theirs' order.
- SC5. The driver part joins the hooks line: no new cut piece, pinned functions untouched.
- SC6. `merge3` is pure; checks needing the rows file or the registry stay with `worklist.py check` in CI.
- SC7. The hand door lives in worklist.py for both stores (words.py gets no git reader).
- SC8. N4 pins the door by a test row, not by hook text (C4).

## 7. Reading trail and facts

Lead facts used: the probe (`cat measure/runs/20261208-merge-driver-probe/result.md`): no driver exit 1, stages 1-3; dirty store exit 2, nothing changed; clean with driver exit 0, both sides' records, two parents; driver exits 1, CONFLICT, stages 1-3; Windows not measured. Its scripts (exp.sh.txt, drv.py.txt) give the driver absolute paths, so the cwd of a relative path is unmeasured. The r1 size, 40583 B (the Lead's `wc -c`).

Facts I added, by reading:
- worklist.py: the field writers (`new_record`, `cmd_repeat`, `change_field`, `held_fields`, `done_fields`, `dropped_fields`, `in_work_fields`, `take_over`, `state_fields`) give the field list `MERGE_RULES` covers; `parse_store` markers; `writable` seal; `git_list` absence; `base_problems`.
- words.py: `read_registry`, `append` canonical with CRLF, `registry_findings` (pure), `add` lock; `ratchets.py::base_doc`, `git`.
- foreign_write.py: `LETTERS` holds no `merge` row; `commit_letter`.
- session_start.py: `hooks_text`, `git_hooks_text` pins, `WHERE`, docstring.
- size_ratchet `MECH`; mechanisms.json rows; `forge/specs/.gitattributes`; Go C1-8's `.gitattributes`.
- ids draft r3 (working tree): Revision r3 "Left:" line, N1 item 8, Q8 (a), Q9 (a), N4 owns.
- Grep counts in section 3 and N5, each with its control.

Estimates (no shell; the Lead runs them):
- Windows: driver cwd, %P form, CRLF (`test_merge_driver_host` on the owner's machine).
- an empty %O on add/add (N2 row); `git merge --continue` passing rule (c) live (critic t-9718, quoted; N4's row measures).
- sizes: N2 (`wc -l` after build); N5 and WHERE bytes (`size_ratchet.py`, the WHERE test); this file (`wc -c`); `refs.py check`.
- commit 8a4953d itself (`git show 8a4953d --stat`; I read the working tree only).

Read: the brief and the Lead's r2 message; D-43; the probe and its scripts; the ids draft r2 and r3; re-review t-9729; worklist.py, words.py, ratchets.py, session_start.py and foreign_write.py (the symbols above); mechanisms.json; dispatch.py READER_ROOTS; critic.md readers-search line; the test_hooks and test_start_tools pins.
Needed beyond the manifest: none written; read only.
