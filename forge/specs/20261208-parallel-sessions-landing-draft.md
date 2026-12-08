# Parallel sessions: the landing of a neighbour's branch by git's merge with the store tool as merge driver -- designer draft t-9732

status: draft r1 for Lead acceptance; nothing here is applied. Cards are written for the Lead's ruling of D-43 point 6 and for each fork's recommended option; Q1-Q5 stay open.
designer: t-9732 (this file, new draft; replaces N3 and N6 of forge/specs/20261208-parallel-sessions-ids-draft.md as D-43 directs)
manifest-skip: factory/ -- no factory path is touched; manifest-skip: exam and memory zones -- non-goals of the brief, read only (measure/runs probe read).
source: D-43 (forge/specs/reviews/20261208-architect-queue.md, section L-89) whole; probe measure/runs/20261208-merge-driver-probe/result.md (git 2.43.0); re-review forge/specs/reviews/20261208-parallel-sessions-ids-rereview.md findings R2, R5 (a), (c), (d); the old landing text N3, N6 of the ids draft r2.
seam: the ids draft writes id grammar, issuers and readers only. This file writes nothing about ids: no id form, no issuer, no reader of ids.

## 0. Contradictions in the brief (reported, not resolved)

- C1. The brief names `forge/tools/session_start.py`; the hook is `forge/hooks/session_start.py` (Glob `forge/**/session_start.py`: one file, read).
- C2. `session_start.py`'s docstring says "It prints only, exit 0"; D-43 makes it set the driver in the clone's git config. It already writes (the worktree sweep removes folders, B17 (e)); N3 amends the docstring.
- C3. The ids draft (the file as it stands, r2) still carries N3 (join), N6 and, in N4, a COORDINATOR line and a WHERE pointer naming `worklist.py join <ref>`. D-43 drops join. The landing clause of that line and the WHERE landing pointer are landing text: Q5 gives them to this draft (N3, N5).
- C4. `git merge --continue` already passes `foreign_write.py`: `merge` is in no `LETTERS` row (read), and the critic t-9718 measured `git merge --continue` -> exit 0, two parents (quoted in the ids draft, section 1). It commits the same whole index as the ruled pathless commit. So the ruled change to rule (c) may need no code: Q2.
- C5. "one sealed store": `forge/owner-words.yaml` carries no seal field. Its integrity is the canonical rendering (`words.py::append`, B3-2: the bytes equal `render(records)`, CRLF read as LF). Here a words store's "seal" means that.
- C6. The Go follow-ups draft (card C1-8 in forge/specs/20261208-go-followups-cards-draft.md) also creates the root `.gitattributes` (`factory/bin/** binary`). The two drafts add disjoint lines; whichever lands second appends.
- C7. R5 (d) says the clash door is the Lead's call: Q3. R5 (c) covers theirs' and the base's seal; the base is the case with no working door: Q1.

## 1. Scope, invariants, variety

Goal. A neighbour session's branch (an Architect, a second Lead, any clone) lands on the holder's branch by an ordinary `git merge <ref>`. Git merges every path but the two sealed stores, writes the merge commit and refuses over a dirty store, all by itself (probe). Only the stores need code: one pure three-way function per store, run by git as a merge driver, and the same function run by hand over index stages 1-3 when git stopped.

What exists (read):
- `worklist.py`: `parse_store` (shape, conflict markers), `seal_of`, `writable` (seal mismatch refused), `render`, `base_problems(head, base)` (ids kept, history a continuation, owner values), `git_list(root, ref)` (the store at a ref; absence by `ls-tree`, never git's English), `git(root, *args)`.
- `words.py`: `read_registry` (shape), `render`, `append` (canonical check, B3-2), `common_problems` (a `supersedes` must name a known id; nothing refuses a second superseder), `registry_findings(records)` (pure over records), `add` (lock `journal.jdir(root)/.lock`).
- No root `.gitattributes` (Glob: only `forge/specs/.gitattributes`, `* -text`, and a seeded exam fixture).
- `foreign_write.py::commit_letter`: rule (c) refuses a commit with no `--` path or a broad one; `MAIN_DOORS["c"]` names files.
- `session_start.py`: `hooks_text` builds the hooks line; `git_hooks_text` is pinned byte for byte by test_hooks (8 hits); `REFUSED` pinned by test_start_tools on "(door: name your files)".
- Probe (git 2.43.0, cloud host): no driver -> exit 1, stages 1-3; dirty store -> exit 2, nothing changed; driver and clean tree -> exit 0, both sides' records, two parents; driver exits 1 -> exit 1, CONFLICT, stages 1-3. Windows not measured.

Invariants touched (each with its change check in a DoD):
- I1. No record is lost: every id of base, ours and theirs is in the merged store; a base id gone on a side stops the merge. Check: `merge3` rows in N1, N2; `base_problems(merged, base)` empty on every green merge.
- I2. Never a silent merge: every two-sided difference has a named rule or stops the merge with stages 1-3. Check: the rule-table coverage row and the unruled-field row (N2).
- I3. A store is written whole by its tool's render and passes its seal (worklist: `seal_of`; words: canonical). Check: every green merge row re-reads the written bytes through the store's reader.
- I4. The owner's value never changes without her (B11). Check: the owner-source row (N2) and `base_problems` on the result.
- I5. B14 rule 3 (c) in the main checkout: a pathless commit passes only as the commit of a stopped merge (ruling D-43 point 6). Check: N4 rows.
- I6. No rule-file growth: N5's passage is no longer than the text it replaces. Check: `size_ratchet.py` in N5's DoD.
- I7. A store in a stopped merge is unreadable to its own tools until the hand door runs, so no tool builds on it and `git add` of it is red at the next `check`. Check: the markers row (N2).

Variety: none on the factory axes 1-13 of the frame spec section 1 (a forge mechanism; no project, language or surface). Forge variety, each held by data: host (Windows | Linux) -- the driver command is built from `sys.executable` in `/` form, no code reads a host name; git version -- %P needs git 2.10 or later (estimate), the host row measures; tree (main checkout | linked worktree) -- the driver and the hand door run alike in both (Q4); driver state (configured | absent | stale | refusing) -- every state that is not a clean merge ends in one state, stages 1-3 with markers, and one door.

Checks added or altered (owner, class):
- Seal of each driver input: data, shape.
- Three-way field judge, clash, base id gone: data, xref.
- Unruled field that differs: data, shape.
- Markers written on refusal: data, safety (P13).
- Second superseder refused (words): data, xref.
- Rule (c) merge door: data, safety (P13), on the Lead's ruling D-43 point 6 (judgment of the Lead).
- Driver config at start: data, presence.
- Settling a true conflict by `set` on one side: the Lead's judgment, P27.

Direction of error.
- `merge3` errs RED (stops the merge): a seal failure, an unruled differing field, a base id gone, a both-sided change, a clash. It picks a side only by the named rules: ours first in order, and for an equal priority or release value the side holding the owner's source.
- `commit_letter` today refuses every pathless commit in the main checkout. That is red, also on a stopped merge, whose only commit is pathless. After N4 it passes only when git confirms MERGE_HEAD and every token is on the allow-list. A git failure means MERGE_HEAD is unknown, and the commit is refused as today.
- The start line never says `ok` without reading the config back.

Adversarial inputs: both sides `repeat` one record; ours `set --priority P2`, theirs `set --release yes` on one record; both set one priority to one value from two sessions; ours owner-set, theirs agent set, equal value; both close one record with two commits; ours closes, theirs takes over; theirs' store edited by hand without reseal; a non-canonical words file; a record with an unknown field; a base record deleted on one side; a store deleted on one side; an empty %O (add/add); CRLF inputs; a stale python path in the driver config; the driver run from a subdirectory; `git commit -am x`, `-qa`, `--inc`, `--al`, `-m "--all"`, `--message=-a`, `-F -`, `-- path` during a merge; `git -C <main> commit -m x` from a linked worktree; a pathless commit with no MERGE_HEAD.

## 2. Nodes

Order: N1 and N4 in parallel (disjoint owns); then N2 (imports N1's functions); then N3 (reads N2's constants; owns the mechanism rows of session_start.py and foreign_write.py, after N4); then N5 (Lead-applied text). Against the ids draft: N1 after its words.py node, N2 after its worklist.py node, N3 after its session_start node (REFUSED, WHERE), N5 after its COORDINATOR line. Every node runs narrow pytest targets only (CLAUDE.md). New test functions carry the names its DoD selects.

### N1 words.py: one parse road, the pure merge, a second superseder refused
- owns: forge/tools/words.py, forge/tests/test_words.py.
- does:
  1. `parse_raw(raw, name, canonical)` -> (records, error): the body of `read_registry` moved out whole (UTF-8, JSON, schema, records as dicts). It gains a conflict-marker test with `parse_store`'s regex and message form (`<name>:<n>: merge conflict marker`). With `canonical` it also requires `raw.replace(b"\r\n", b"\n") == render(records)` -- the check `append` makes inline today, now made once here. `read_registry` = read file + `parse_raw(raw, REG, False)` (contract unchanged). `append` calls `parse_raw(..., True)` for its canonical test (message unchanged).
  2. `merge3(base, ours, theirs)` -> (records, problems), pure; each argument a records list, base `[]` when absent. Rule: a record is immutable (B3), so every field's rule is `fixed`. A base record missing on a side -> `<id>: present at the base, gone on <side>`. A base record that differs on a side -> `<id>: changed on <side> outside words.py`. Merged = ours' records, then theirs' records whose id ours lacks, in theirs' order. One id new on both sides: equal dicts -> one copy; different -> `<id>: clash, two different records` (Q3). Last, the red rows of `registry_findings(merged)` that neither `registry_findings(ours)` nor `registry_findings(theirs)` holds are problems: the merge adds no red.
  3. `common_problems`: a `supersedes` naming an id that an earlier record already supersedes -> `supersedes <x>, already superseded by <y>`. One rule at `add`, `check` and merge (fix the class: two sides superseding one word union into two superseders, and `superseded()` keeps the last one unseen). Today: 74 `supersedes` values, none twice (critic t-9729, python over the registry).
  4. `lock_file(root)` = the path `add` locks today; `add` uses it (N2's hand door locks the same file).
- edges: an empty base (bytes `b""`) is `[]` (git passes an empty %O on add/add; estimate, N2's row measures). Unknown field -> `problems()` red -> new red -> refused (no field merges without a rule). CRLF input is judged as LF, as `append` does.
- test (strongest first): `test_words.py` `test_merge3_*`: both sides append records -> union, ours first, `registry_findings` clean; one id with two bodies -> clash named; a base record changed on theirs -> refused naming theirs; a base record gone on ours -> refused; both sides supersede one word -> refused naming both superseders; `test_add_second_superseder_refused`; `test_parse_raw_*`: a marker line -> `merge conflict marker` with its line; a non-canonical file -> refused with canonical; CRLF canonical -> accepted.
- DoD: `python -B -m pytest forge/tests/test_words.py -q -k "merge3 or supersed or parse_raw"`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N2 worklist.py: the pure merge, the driver, the hand door, .gitattributes
- owns: forge/tools/worklist.py, forge/tests/test_worklist.py, .gitattributes (new), forge/mechanisms.json (rows `forge/tools/worklist.py`, `forge/tools/words.py`).
- does:
  1. `MERGE_RULES` (data, one row per field) and `merge3(base, ours, theirs)` -> (data, problems), pure; each argument a parsed store or None. Top level: `schema` equal on all three, else refused. `records` by `id`. `reseals` append-only. `seal` recomputed by `render`. Per record present in base and both sides, by field:
     - `id`: the key.
     - `kind`, `topic`, `text`, `source`, `created`, `goal`, `for`: scalar three-way. Equal sides -> that value; one side equal to base -> the other; both changed to different values -> `<id> <field>: changed on both sides`. Absent is a value.
     - `state` group (`state`, `probe`, `redecide`, `commit`, `answer`, `reason`, `by`, `since`): the tuple judged three-way as one scalar (the state rules set and drop them together, `state_fields`).
     - `priority` group (`priority`, `owner_source.priority`, `agent_source.priority`) and `release` group (`release`, `marked_after_tag`, `owner_source.release`, `agent_source.release`): the value field three-way. The members follow the side whose value is taken. Both changed to an equal value -> the side holding the `owner_source` key, else ours. `owner_source` and `agent_source` are dicts judged key by key through these groups. An empty source dict is dropped, as `change_field` does. A key other than priority or release is an unruled field.
     - `repeats`, `history`, top-level `reseals`: append-only lists. Base must be a prefix of each side, else `<id> <field>: not a continuation on <side>`. Merged = ours, then theirs' entries past the base that ours lacks (an entry compared whole), in theirs' order.
     - A field in no row: kept when equal on all three; otherwise `<id> <field>: no merge rule`.
     Records: a base id missing on a side -> refused (I1). A record new on one side is appended, ours first. One id new on both sides: equal -> one copy; different -> clash (Q3). Pure post-checks: no duplicate id; `REQUIRED` on every record; no field with both `owner_source` and `agent_source`; `base_problems(merged, base)` empty. Checks that need the rows file or the registry are not run here: during a merge the registry itself may be mid-merge. `worklist.py check` runs them in CI.
  2. `STORES = {LIST: (sealed_store, merge3, render_store), words.REG: (words parse with canonical, words.merge3, words.render)}`. `sealed_store(raw, name)` = `parse_store` plus the `seal_of` test (`writable` calls it too: one seal test). `merge_bytes(path, raws)` -> (bytes, problems). base `b""` -> None. ours and theirs must parse and pass the seal: `<side>: <error>`. A base failing its seal -> Q1 (a). It runs the store's `merge3` and renders. With problems it returns ours' bytes inside git-style markers (`<<<<<<< forge-store: <first problem>`, ours, `=======`, theirs, `>>>>>>> theirs`). The driver and the hand door share it.
  3. `DRIVER_NAME = "forge-store"`, `DRIVER = '"%s" -B forge/tools/worklist.py merge %%O %%A %%B %%P'` (one home; N3 formats it). Subcommand `merge <base> <ours> <theirs> <path>`: a `\`-form path is read as `/`. A path not in STORES -> exit 2 `no merge rule for <path>`. It writes the result over `<ours>` (tmp + `os.replace`). Clean -> `merged <path>: <n> records`, exit 0. Problems -> markers written, each problem printed `conflict: <path>: <problem>`, then the door line, exit 1.
  4. The hand door `merge --stages [--root D]`, for every STORES path. The path's stages come from `git ls-files -u -z -- <path>`. None -> skipped. Stage 2 or 3 absent -> `<path>: deleted on one side; a store is never deleted: restore it on that side`. Stage 1 absent -> base None. The blobs are read by the one blob reader (5). It runs `merge_bytes`. Problems -> printed, file unchanged, exit 1. Clean -> under the store's lock (`lock_path` / `words.lock_file`) it writes the working file and prints `merged <path>; next: git add <path>, then git commit -m "<msg>"` (N4's door). No store unmerged -> `no store in conflict`, exit 0. It runs in any tree (Q4): it writes git's merge of committed sides, never a new record.
  5. R5 (a), no third reader: the `git show` step of `git_list` becomes `blob(root, spec, name, parse)`. It is used by `git_list(root, ref, rel=LIST, parse=parse_store)` (ref check and `ls-tree` absence as today, now for any path) and by the hand door (`:<n>:<path>`). `ratchets.py::base_doc` is untouched.
  6. `writable` and `words.append` read a marker error as `a merge stopped on this store: worklist.py merge --stages (its output names the rest)`. That replaces the reseal door, which would be wrong there.
  7. `.gitattributes` (new): `forge/worklist.yaml merge=forge-store` and `forge/owner-words.yaml merge=forge-store`, one comment line naming `worklist.py merge`.
  8. mechanisms.json: row `forge/tools/worklist.py` protects gains "a neighbour's branch lands by git merge with this tool as the stores' merge driver; a stopped merge resolves by `merge --stages`". Its origin gains D-43, L-89. Its cost gains "merge3, driver and hand door: about 150-200 lines with tests (estimate)". Its pays, detector and skip gain "the merge rows of test_worklist under ci:tests". Row `forge/tools/words.py` protects gains "a second superseder refused; the registry merges by union"; origin gains D-43; cost gains "merge3 about 40 lines (estimate)".
- edges, each with its invariant:
  - Driver not configured (a clone never started by the hook, a fresh checkout) -> git's text merge. When both sides changed a store, both changed its last line (the seal for the work list, the tail for words), so the merge stops with markers and stages 1-3 (probe row 1). Door: `merge --stages`. I2, I7.
  - Driver refusing (a true conflict, a seal failure, an unruled field, a clash) -> exit 1, markers, stages 1-3, every reason printed. Door: `merge --stages` reprints the reasons. For a true conflict: `git merge --abort`, `set` the record on one side so the two agree (or reseal after the Lead reads the diff, for a field no command writes), commit, merge again. I2.
  - Driver failing to start (stale python path: sh exit 127; an old branch without `merge`: argparse exit 2) -> non-zero, the same state and door. The next session start rewrites the config (N3). I2.
  - Dirty store -> git exits 2 and changes nothing (probe). Door: the named-path commit of the stores, then merge. I3.
  - Windows unmeasured: three unknowns, each with a row. The `/`-form python path through git's sh, the driver's cwd (the relative script path), and %O/%A/%B line ends (CRLF judged as LF either way). The hand door holds whatever the driver does. I2.
  - A store failing its seal on either side -> refused naming the side; ours: `worklist.py reseal` after the Lead reads the diff, then merge again; theirs: the neighbour reseals on its branch. Base: Q1. I3.
  - A field with no rule -> kept only when equal on all three, else refused naming id and field. The coverage row keeps the table complete. I2.
  - Only one side changed a store -> git takes that side whole and calls no driver. A store unchanged by either side -> untouched.
- test (strongest first): `test_worklist.py`:
  - `test_merge_driver_host`, the measurement row. On a tmp repo with this `.gitattributes`, the config set by `session_start.driver_text`, and two branches each running `worklist.py add`, `git merge` exits 0, both records are present, the commit has two parents, `worklist.py check` is green; the same with `git -C forge merge` from a subdirectory. CI runs it on Linux; the Lead runs this one target on the owner's Windows machine and records the output under measure/runs (the first Windows measurement; estimate until then).
  - `test_merge3_both_sides`: both sides `repeat` one record -> both repeats and the history union, `base_problems(merged, base)` empty (R2 case 1). Ours `--priority P2`, theirs `--release yes` -> `agent_source` holds both keys (R2 case 2). Ours owner-set and theirs agent set to one value -> the owner's source kept.
  - `test_merge_true_conflict`: both set `state` differently through git -> exit 1, stages 1-3, markers in the file, the output names id and field; `merge --stages` reprints and leaves the file byte-identical.
  - `test_merge_dirty_store`: exit 2, store bytes identical.
  - `test_merge_seal_failure`: theirs edited by hand without reseal -> refused naming theirs; ours likewise; base -> Q1 (a) text.
  - `test_merge_rules_cover_fields`: a record taken through add, repeat, every `set` state, `--take-over`, `--priority`, `--release`, owner-set carries only keys `MERGE_RULES` names. An unknown field differing -> `no merge rule`; equal everywhere -> kept.
  - `test_merge_stages_door`: driver unset -> git exit 1 -> `merge --stages` writes a sealed store holding both records, prints the steps; `git add` plus a pathless `git commit` -> two parents. A store deleted on one side -> refused. Add/add -> base None.
  - `test_merge_markers_block_tools`: after a refused driver, `worklist.py add` and `words.py add` refuse with the `merge --stages` door, and `worklist.py check` is red.
  - `test_git_list_path`: `git_list` reads `forge/owner-words.yaml` with the words parser; a missing path -> None.
- DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "merge or stages or git_list"`, `python -B forge/tools/worklist.py check`, `python -B forge/tools/words.py check`, `python -B forge/tools/refs.py check`.

### N3 session_start.py: the driver set at every start, the landing pointer, the refusal clause
- owns: forge/hooks/session_start.py, forge/tests/test_start_tools.py, forge/tests/test_hooks.py (session_start rows only, after N4), forge/mechanisms.json (rows `forge/hooks/session_start.py`, `forge/hooks/foreign_write.py`; after N2).
- does:
  1. `driver_text(root)` -> `merge driver: ok | set | not set (<why>) | ? (<why>)`. Past the budget -> `? (not collected: start budget)`. It loads `worklist` through `HIO.tool_module` (lazily; a failure -> `? (worklist.py: <exc>)`). The main checkout comes from `HIO.main_checkout(root, GIT_WAIT_S)`. want = `DRIVER % sys.executable.replace("\\", "/")`. `git config --get merge.forge-store.driver` equal to want -> `ok`. Otherwise `git config merge.forge-store.driver <want>`: exit 0 -> `set`; else `not set (<git's first line>)` (a held `config.lock` included). It runs on every source, from a main checkout or a linked worktree (the config is the common one). It is idempotent: a second start writes nothing.
  2. `compose` builds the hooks line as `hooks_text(root) + "; " + driver_text(root)`. `hooks_text` and `git_hooks_text` stay byte-equal (their test pins hold). The hooks line is never cut.
  3. The docstring: "It prints only" becomes "It prints, sweeps worktrees (8) and sets the stores' merge driver in the git config (D-43)", and the hooks line form gains `; merge driver: <state>`.
  4. `WHERE`: one line "landing a branch: git merge <ref>; a stopped store: python -B forge/tools/worklist.py merge --stages -- a neighbour's work". It replaces the ids draft's join pointer if that was applied (Q5), so WHERE stays at most 10 lines and 1000 B (9 lines, 725 B today: critic t-9729).
  5. `REFUSED`: "a commit without paths (door: name your files)" becomes "a commit without paths but a stopped merge's message-only commit (door: name your files)". The pinned substring stays.
  6. mechanisms.json: row `forge/hooks/session_start.py` protects gains "the stores' merge driver is set in every clone at start (D-43)"; cost gains "two git config calls per start, inside the start budget". Row `forge/hooks/foreign_write.py` protects gains "a pathless commit in the main checkout passes only as a stopped merge's message-only commit (D-43 point 6)"; cost gains "one git call per pathless commit".
- edges: no git or no repository -> `? (<why>)`, exit 0 (the hook never blocks, K1). Two sessions starting at once -> one sets, the other reads `not set (could not lock config file)` or `ok`; the next start settles it. A venv python -> the latest start's interpreter wins (harmless: any python runs the tool). A python path with a space -> quoted in the command. A clone that never runs the hook -> no driver -> N2's first edge.
- test: `test_start_tools.py` `test_driver_text_*`: unset -> `set`, config value equals `DRIVER` with a `/`-form interpreter; second call -> `ok`, config unchanged; a non-repository -> `?`; budget spent -> not collected; a git failure on set -> `not set (...)`. `test_start_where_landing`, `test_start_refused_merge_clause`: the line and clause present, never cut over the cap, the pin "(door: name your files)" kept.
- DoD: `python -B -m pytest forge/tests/test_start_tools.py -q -k "driver_text or where_landing or refused_merge"`, `python -B -m pytest forge/tests/test_hooks.py -q -k session_start`, `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/refs.py check`.

### N4 foreign_write.py rule (c): the door of a stopped merge (ruling D-43 point 6)
- owns: forge/hooks/foreign_write.py (`commit_letter`, `MAIN_DOORS["c"]`, module docstring), forge/tests/test_hooks.py (main-rule rows).
- does:
  1. `commit_letter(rest, tree)`: with no `--` path, it returns None only when both hold. First, `merging(tree)`: `ss.git(tree, "rev-parse", "-q", "--verify", "MERGE_HEAD")` succeeds; `ss.Cannot` -> False. That covers a separate git dir, not only a literal `.git/MERGE_HEAD`. Second, every token of `rest` is on the allow-list: `-m <v>`, `-m<v>`, `--message <v>`, `--message=<v>`, `-F <v>`, `--file <v>`, `--file=<v>`, `--no-edit`, `-q`, `--quiet`, `-n`, `--no-verify`, `-s`, `--signoff`. A value is skipped, never judged. Any other token -- `-a`, `--all`, `-i`, `--include`, `-o`, `--only`, a bundle (`-am`, `-qa`), an abbreviation (`--al`, `--inc`), a positional pathspec, a bare `--` -- returns "c" as today. With `--` paths the rule is unchanged (git itself refuses a partial commit in a merge: critic t-9718, exit 128).
  2. `MAIN_DOORS["c"]` gains: "; a stopped merge: git add <file>... (a store: python -B forge/tools/worklist.py merge --stages first), then git commit -m <msg> with no path". The refusal names that door.
  3. The docstring's rule (c) gains "(but, while MERGE_HEAD exists, a commit carrying only message options)".
- edges: a linked worktree and another repository pass as today (`is_main_checkout`, `other_repository`). `git -C <main> commit -m x` from elsewhere is judged in main, as every letter is. MERGE_HEAD left by a clean `merge --no-commit` -> the commit passes (it is that merge's commit). The whole index is committed, as `git merge --continue` commits it today (C4). A path another session staged in the main checkout would ride along: no worker stages there (CLAUDE.md, shared tree), a named residual. Cherry-pick and revert stops keep today's rule. Indirect forms (alias, script) pass: the module's named residual.
- test: `test_hooks.py` `test_main_rule_merge_commit_*`, each in a main checkout. With MERGE_HEAD: `-m x` -> None; `--no-edit` -> None; `-m "--all"` -> None; `--message=-a` -> None. Without MERGE_HEAD: `-m x` -> "c". With MERGE_HEAD: `-a`, `--all`, `-i`, `--include`, `-o`, `--only`, `-am x`, `-qa`, `--inc`, `--al`, a positional path, a bare `--` -> "c". The refusal text holds `fw.MAIN_DOORS["c"]` and "merge --stages". A linked worktree with MERGE_HEAD -> None, as before. `rev-parse` forced to fail -> "c".
- DoD: `python -B -m pytest forge/tests/test_hooks.py -q -k main_rule`, `python -B forge/tools/refs.py check`.
- under Q2 (b) N4 shrinks to `MAIN_DOORS["c"]` text "; a stopped merge: git add <file>..., then git merge --continue" and its row; `commit_letter` is unchanged.

### N5 The rule clause (Lead-applied; after the ids draft's COORDINATOR line)
- owns: forge/COORDINATOR.md (the Parallel writers line "A session ... not on the Lead's behalf ..." as the ids draft leaves it).
- does: the clause "the holder lands it by `worklist.py join <ref>` and the steps it prints" (71 B) becomes "the holder lands it by `git merge <ref>` (stores: merge driver)" (63 B; counted by hand, estimate). If the ids draft drops the clause in its cut, the same 63 B take the place of its landing words, still no growth. The commit carries `rule-reworded:` (`forge/tools/rule_cuts.py`). CLAUDE.md is not edited.
- edges: `size_ratchet.py` over a ceiling -> the clause shortens, never a ceiling raise (the owner's word).
- test: Grep `git merge <ref>` in COORDINATOR -> 1 hit (control: 0 today, Grep `git merge` over forge less specs: COORDINATOR absent from the 10 files hit).
- DoD: `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/rule_cuts.py`, `python -B forge/tools/refs.py check`.

## 3. Readers of every touched file

No shell: `dispatch.py context` is the Lead's command, to be run as `python -B forge/tools/dispatch.py context --all --owns forge/tools/worklist.py forge/tools/words.py forge/hooks/session_start.py forge/hooks/foreign_write.py forge/mechanisms.json forge/COORDINATOR.md .gitattributes`. The lists below are my Grep, case-insensitive, over the repo less forge/specs, logs, measure/runs, measure/seeded and the two stores, which is READER_ROOTS less RECORDS plus README.md and .codex.

- worklist.py -- Grep `worklist\.py|import worklist|tool_module\("worklist"\)`: 24 files, 86 hits. .claude/skills/boot-diet/SKILL.md, CLAUDE.md, README.md -> unchanged (prose). COORDINATOR.md -> N5. board/plan.json, carriers.json, ci-jobs.json -> unchanged (text, `check` command). board/serve.py -> unchanged (subprocess add/set; no changed name). foreign_write.py -> unchanged by N2 (pane road). session_start.py -> N3 (reads `DRIVER`, `DRIVER_NAME`). mechanisms.json -> N2. mods/worklist (register.tsx, plugin.json, marketplace.json) -> unchanged. test_hooks.py, test_refs.py -> unchanged. test_start_tools.py -> N3 rows. test_words.py -> N1 rows. test_worklist.py -> N2. carry.py, refs.py -> unchanged (`ids`). retro.py -> unchanged (store tool keys by name). words.py -> unchanged reading (`WORKLIST`).
- words.py -- Grep `words\.py|import words|tool_module\("words"\)`: 20 files, 39 hits. PRINCIPLES.md, calibration.md, README.md, COORDINATOR.md, plan.json, ci-jobs.json -> unchanged. board/answers.py, refs.py -> unchanged (`read_registry` contract kept). serve.py, carry.py, journal.py, ratchets.py, retro.py, pre-push -> unchanged (no changed name). session_start.py, test_start_tools.py -> unchanged by N1. mechanisms.json -> N2. test_words.py -> N1. worklist.py -> N2 (calls `parse_raw`, `merge3`, `lock_file`).
- session_start.py -- Grep `session_start\.py|session_start\b`: 13 files, 36 hits, plus .codex/hooks.json (outside READER_ROOTS). .claude/settings.json, .codex/hooks.json -> unchanged (command only). .claude/skills/session-handoff/SKILL.md, COORDINATOR.md, board/plan.json -> unchanged (prose). budget.py -> unchanged (`clear_marks` call). journal.py, snapshot.py -> unchanged (named only). mechanisms.json -> N3. test_hooks.py -> N3 if a session_start row moves (`hooks_text`/`git_hooks_text` pins unchanged). test_start_tools.py -> N3. test_token_tools.py -> unchanged.
- foreign_write.py -- Grep `foreign_write`: 14 files, 50 hits. critic.md -> unchanged (scope prose still true). settings.json -> unchanged. plan.json -> unchanged. _io.py -> unchanged. codex_hook.py -> unchanged (calls `body`). dispatch.py, retro.py -> unchanged (`events`, `parse`, `positional`). mechanisms.json -> N3. test_hooks.py -> N4. test_irreversible.py, test_token_tools.py, test_worklist.py (`PANE_DOOR`), test_start_tools.py -> unchanged.
- mechanisms.json -- Grep `mechanisms\.json`: 6 files, 13 hits. builder.md, factory/RULES.md, COORDINATOR.md -> unchanged (prose). size_ratchet.py, test_budgets.py -> unchanged (rows gain text, keys unchanged).
- COORDINATOR.md -- budgets.json (rules_coordinator), size_ratchet.py, rule_cuts.py, refs.py, words.py -> unchanged code; N5's DoD runs them. The 22 readers the critic measured (R4) read the file, not the clause; my Grep of the clause text outside COORDINATOR: `the holder lands it` over forge less specs -> 0 hits (control: `not on the Lead's behalf` -> COORDINATOR, 1 hit).
- .gitattributes (new) -- Grep `gitattributes`: 14 files, 21 hits, all under forge/specs plus one owner-words record; READER_ROOTS less RECORDS: 0 hits (control: the same call found the 14 records). Readers are git itself and the Go draft C1-8 (C6). size_ratchet.MECH holds no root file, so no mechanism row is owed.
- Changed names -- Grep `git_list|commit_letter|MAIN_DOORS|read_registry|writable\(|parse_store`: 7 files, 24 hits. board/answers.py, refs.py (`read_registry`) -> unchanged contract. test_hooks.py (`fw.MAIN_DOORS["c"] in err`) -> holds (the constant grows). measure/tools/seeded.py -> its own `writable`, unrelated. `git_list` outside worklist.py: 0.

Blind spots (critic.md readers-search line):
- Transitive readers: every caller of `writable` (add, repeat, set, owner-set) and of `read_registry` (answers, refs, resolve_id) passes through N1/N2's parse road; the marker message changes, the contract stays.
- Built path or name: git builds the driver call from `.gitattributes` and `merge.forge-store.driver`. The relative `forge/tools/worklist.py` resolves in the merging tree (estimate: git runs a driver at the work tree's top; the host row measures).
- Pinned VALUE changed: `MAIN_DOORS["c"]` (1 pin, holds); REFUSED (Grep `name your files`: 5 files, 8 hits; test_start_tools pins "(door: name your files)", kept); the hooks line (Grep `tracked executable|hooks: harness|hooks_text\(|git_hooks_text\(` in forge/tests: test_hooks 8 hits, all on the two functions left byte-equal).
- Short stem: `merge` is a common word; judged by `"merge"|merge3|def merge` over forge tools, hooks and tests: test_hooks 1 (a `git merge` in a fixture), test_rule_cuts 2 -> no clash with the new names.
- Prose out of scope: specs and reviews naming join stay as history.
- Stale base: no shell; the Lead's `context` run states it.

## 4. Siblings (forge/siblings.md axis 1: one road for one action)

- worklist.py and words.py: one merge function form `merge3(base, ours, theirs)` -> (result, problems), one shell `merge_bytes`, one driver name, one CLI (N1, N2).
- Store at a ref and store at a stage: one blob reader inside `git_list` (R5 (a)); `ratchets.base_doc` stays, no third.
- Seal test: `writable` and the driver share `sealed_store`; the canonical test of `append` and the driver share `parse_raw`.
- Conflict states: no driver, a refusing driver and a failing driver all end in stages 1-3 with markers; one door.
- Second superseder: one refusal at add, check and merge (N1).
- Session start: the driver line beside the hooksPath line, one git config road.
- Rule (c): one door text for every pathless commit refusal (N4).

## 5. Forks (questions to the Lead, each with a recommendation)

Q1 -- the base's store fails its seal (R5 (c) asks a refusal; no side can reseal history).
- (a) Refused naming the base commit; door: the Lead reads the diff and lands by `merge --stages` after resealing one side to carry the base's records whole. Cost: a hand step on a rare case (CI's `worklist.py check` is red on an unsealed store, so only an unpushed commit can be a bad base).
- (b) The base is judged as absent: every common record must then be equal on both sides, else conflict. Cost: a common case conflicts too; never silent.
- Rec (a), by R5 (c); cards written for (a).

Q2 -- the form of the hand door's commit (C4).
- (a) As ruled: rule (c) lets a pathless commit through while MERGE_HEAD exists. (a1) A deny-list of the ruled flags: it misses bundles (`-am`) and abbreviations (`--inc`). (a2) An allow-list of message options (N4 as written). Cost: about 30 lines with rows (estimate), one git call per pathless commit.
- (b) The door names `git merge --continue`, which passes today and commits the same index. Rule (c) code is unchanged; only the door text changes. Cost: nothing new; the commit form is git's own.
- Rec (b): D-43's cause, "only that needs code", and no new gate state. N4 is written for the ruling (a2) and shrinks to the text if (b) is chosen.

Q3 -- a clash: one id new on both sides with different bodies (R5 (d), the Lead's call).
- (a) Refused naming both bodies; door: the Lead settles it by hand on one side (reseal after reading both), then merges again.
- (b) A door through the id issuers (the ids draft's zone; this draft writes nothing about ids).
- Rec (a) for the refusal; the door text is the Lead's.

Q4 -- the merge in a linked worktree (B14 rule 4: stores are written in the main checkout).
- (a) The driver and `merge --stages` run in any tree: they write git's merge of committed sides, never a new record. Cost: rule 4 reads "a new record", stated in N2.
- (b) Both refuse in a linked worktree. Cost: a builder branch merging main stops on every store change, with no door there.
- Rec (a).

Q5 -- the seam: the COORDINATOR landing clause and the WHERE landing pointer.
- (a) This draft owns them (N3, N5); the ids draft's cut drops its join wording.
- (b) The ids draft keeps and rewrites them.
- Rec (a): they are landing text, and the seam gives the ids draft id text only.

## 6. Small choices closed by the designer

- SC1. One driver name and one CLI (`worklist.py merge`) for both stores, the store chosen by %P through `STORES`; worklist.py already imports words.
- SC2. The driver command uses the relative script path (the merging tree's own tool) and the start's `sys.executable` in `/` form, quoted.
- SC3. MERGE_HEAD is read by `git rev-parse -q --verify MERGE_HEAD`, not a literal `.git/MERGE_HEAD` path (a separate git dir).
- SC4. A refusing driver writes markers into %A, so its state equals the no-driver state (I7).
- SC5. Order: ours first, then theirs' new records and entries in theirs' order.
- SC6. The driver part joins the hooks line; no new cut piece, and the pinned functions are untouched.
- SC7. `merge3` is pure: checks needing the rows file or the registry stay with `worklist.py check` in CI.
- SC8. The hand door lives in worklist.py for both stores (words.py has no git reader and gets none).

## 7. Reading trail and facts

Lead facts used: the probe (`cat measure/runs/20261208-merge-driver-probe/result.md`): no driver exit 1, stages 1-3; dirty store exit 2, nothing changed; clean with driver exit 0, both sides' records, two parents; driver exits 1, CONFLICT, stages 1-3; Windows not measured. The probe's scripts (exp.sh.txt, drv.py.txt) were read: the driver was given absolute paths, so the relative-path cwd is unmeasured.

Facts I added, by reading: the `worklist.py` field writers (`new_record`, `cmd_repeat`, `change_field`, `held_fields`, `done_fields`, `dropped_fields`, `in_work_fields`, `take_over`, `state_fields`) give the field list `MERGE_RULES` covers; `parse_store` marker regex; `writable` seal test; `git_list` ls-tree absence; `base_problems` rules; words `read_registry`, `append` canonical test with CRLF, `common_problems`, `superseded`, `registry_findings` (pure), `add` lock path; `ratchets.py::base_doc` and `git`; foreign_write `commit_letter`, `MAIN_DOORS`, `LETTERS` (no `merge`), `main_refusal` order; session_start `hooks_text`, `git_hooks_text` pins, `REFUSED`, `WHERE`, `git_out`, `git_run`, docstring "prints only"; size_ratchet `MECH` (no root file); mechanisms.json rows of the four tools; `forge/specs/.gitattributes`; the Go draft's `.gitattributes` line; critic t-9729 counts (74 supersedes, none twice; WHERE 9 lines 725 B).

Estimates (no shell; the Lead runs): the driver's cwd and %P form on Windows, and CRLF in %O/%A/%B (`test_merge_driver_host` on the owner's machine); an empty %O on add/add (N2 row); `git merge --continue` passing rule (c) live (critic t-9718's scratch run, quoted, not re-run; Q2); N2 and N4 sizes (`wc -l` after build); N5 bytes (`python -B forge/tools/size_ratchet.py`); this file's size (`wc -c`) and `python -B forge/tools/refs.py check`.

Read: the brief; D-43 whole; the probe and its scripts; the ids draft r2 whole; re-review t-9729 whole; worklist.py (header, constants, seal, render, parse_store, read_store, git, locked, writable, save, session, find, activity, idnum, hist, change_field, agent_fields, new_record, cmd_add, cmd_repeat, state rules, take_over, set_state, cmd_set, cmd_owner_set, ids, field/record/base_problems, git_list, cmd_check, cmd_reseal, parser); words.py (header, constants, read_registry, render, superseded, resolve_id, common_problems, problems, registry_findings, check, parse_record, append, add, main); ratchets.py (git, base_doc); session_start.py whole; foreign_write.py (docstring, doors, letters, main_refusal, main_rule); mechanisms.json rows; dispatch.py READER_ROOTS; critic.md readers-search line; test_hooks session_start pins; test_start_tools REFUSED pin.
Needed beyond the manifest: none written; read only.
