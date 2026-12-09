# Critic plan re-review t-9744: parallel-sessions landing draft r3 (designer t-9732, D-43, node L-89)

Reviewed: the fix diff `git diff de1873a5..5cb2fa39 -- forge/specs/20261208-parallel-sessions-landing-draft.md`, read against verdict t-9736 (forge/specs/reviews/20261208-parallel-sessions-landing-review.md, F1-F9). Q6 (a) and Q7 (a) are judged as the Lead's rulings. Ids N1 is built: merge 707b6f4 is an ancestor of HEAD, and `def append(root, rec, session)` is in words.py with no `DOOR`. I measured git claims on scratch clones (git 2.43.0, Trail).

## Verdict lines

- F1 (driver loss): blocker -- the driver markers, the `stages` refusals in `writable` and `append`, and the three `check` legs all land. But `worklist.py reseal` is a write road that bypasses `writable`, and it still writes into a stopped merge (G2, measured). The operation residual is G6.
- F2 (base door): blocker -- the single-base door now settles (`--base-read`). The ours door is now written as abort, reseal, named-path commit, merge again. With several merge bases, stage 1 is no base commit's blob, and the door degenerates to a clash flood (G1, measured).
- F3: fit -- the host row sets the config from `worklist.DRIVER % sys.executable`, and N2 needs nothing from N3.
- F4: fit -- the `append` half is in N1 (4), on the built `append(root, rec, session)`, with its own row `test_append_merge_state` in N1's DoD.
- F5: fit -- 24 COORDINATOR.md readers are named, each unchanged (counted: 24).
- F6: fit_with_fixes -- "2 files today" reproduces. "3 after" is wrong when N5 lands (G5).
- F7: fit -- the `ROWS` form `(cmd, 0)` matches `test_main_checkout_rule`'s `0 if want == "a" else want`. No new world.
- F8: fit -- `words.marker_problem` has one home. Its message form equals worklist.py `parse_store`'s `"%s:%d: merge conflict marker"` (read), so session_start's `read_store` message is unchanged.
- F9: fit -- the edge names the hand edit plus `reseal` after abort. `cmd_reseal` judges only `priority`, `release`, `owner_source` and `agent_source` against HEAD (read). The state group passes.
- Q6 (a) ruling: blocker on the card, not on the ruling -- the ruling stands. Card N2 (4) binds `--base-read <commit>` to a commit whose blob the door does not read when there are several merge bases (G1).
- Q7 (a) ruling: fit_with_fixes -- the ruling holds for reads (start budget). I8's headline still says "No tool reads ... as clean" (G4). The ruling's own word "write roads" covers `reseal` (G2).
- N1: fit. N2: blocker (G1, G2, G3). N3: fit (AR-27/28 named). N4: fit. N5: fit_with_fixes (G5).
- siblings (axis 1, "a writer and a second writer of one store"): blocker -- worklist.yaml has two write roads, `writable`+`save` and `cmd_reseal`+`save`. Section 4 walks the first only (G2). Words: one write road, `append` (grep `os.replace|"wb"` in words.py: 1 site; control: the same grep finds worklist's `save`).
- VARIETY: blocker -- the base axis lacks "several merge bases" (G1). The operation axis (merge | cherry-pick | rebase) is unnamed (G6, non-blocking). Host, git version, tree and the six driver states are held.
- tests (Q5): blocker -- G3: the fourth row of `test_merge_driver_states` contradicts N2 (4) and `test_merge_true_conflict`. G8: no row for a cannot-judge leg.
- readers: fit_with_fixes -- every line is answered except the stale-base blind spot (G7).
- one road: fit -- one `Store` row per path, one driver, one door, one stage reader. No exclusion stays.
- factory node: n/a -- forge-only (manifest-skip factory/).
- DUPLICATION AND CONSISTENCY: fit -- none found: grep `ls-files|merge-base|MERGE_HEAD` over forge tools and hooks finds no unmerged-index reader (control: the same grep finds `ls-files -s` in session_start.py and `ls-files -z` in refs.py). `marker_problem` has one home and `blob` is one reader.
- CODE QUALITY: fit -- `Store` has one arity (4), `render_data` is defined, and `merge3` is split under 60 lines and 3 nesting levels.
- architecture: fit_with_fixes -- I1-I6 and I8 are named, and I7 is not reused. I8's sentence claims more than its checks (G4).
- plan premises: re-ran 5, and all 5 reproduce: `append(root, rec, session)` at HEAD; the `parse_store` marker form; `grep -rIil "git merge" forge --exclude-dir=specs` returns 2; `ROWS` holds `("git commit -m x", "c")`; the keys `cmd_reseal` judges.
- class completeness: I walked the worklist write roads (`save` callers: 4 through `writable`, 1 `cmd_reseal`), the words write roads (1), the base forms (sealed, failing, unreadable, absent, several merge bases: E2, E3), the operations that run the driver (merge, cherry-pick: E4), the I8 legs per state, and the states table against the door rule. Leftovers: G1, G2, G6.
- probe: none -- plan gate, no new behaviour built.
- overall: blocker -- 3 blocking findings (G1, G2, G3). failure_class: recon for G1 (only the single-base M6 was measured) and for G2 (the axis-1 walk missed `cmd_reseal`); capability for G3.

## Findings

G1 (blocks N2; F2 class, Q6 card, VARIETY). Card: N2 (2) "`base_strict=False` parses the base by shape only, a shape failure read as None", and N2 (4) "blobs by (5) ... a base problem names the merge base(s)". Also the variety line "base (sealed | seal failing | unreadable | absent)". Input: a criss-cross history. Two parallel sessions each merge the other's earlier tip, so `git merge-base --all HEAD MERGE_HEAD` lists two commits. Both tips changed the store, which the seal line always does.
- Measured (E3, no driver): stage 1 = `dffe87c1`, but the two bases' blobs are `ffa3eef6` and `b4bd0604`. Stage 1 holds 1 block of git's conflict markers.
- Measured (E2, configured driver): git runs the driver twice. The first call is the inner merge (`O` = the root base, `A` and `B` = the two merge bases). When that call fails, stage 1 is one base's blob (`134c4854`), without the other base's records.
- Wrong outcome, absent-driver state ("One hand door for all"): the door reads stage 1 with markers, so `base: <marker error>` is refused. `--base-read <commit>` then parses the base by shape and reads None. With base None, every record that one side changed since the true base becomes "new on both, different", a clash with Q3's door (retire and re-add under a fresh id). That is the defect section 5 itself names for Q6 (b), and the door does not settle.
- Also, the commit that `--base-read` names is never the blob it waives, so the Lead's reading of "the base diff" judges something other than what is merged.
- With a working driver, the inner call merges sealed bases cleanly and stage 1 is sealed. So the gap is the absent and failing states plus an inner refusal.
- Fix (the form is the designer's; the choice is the Lead's): when `merge-base --all` lists more than one commit, the door builds its own base. It merges the bases' blobs (`blob(root, "<mb>:<path>")`) with the same `merge3`, recursively as git does, and does not read stage 1. `--base-read <commit>` then waives that commit's blob.
- Also add "several merge bases" to the variety line, note the driver's inner call (its `conflict:` lines print for a virtual base), and add a row to `test_merge_seal_doors`: criss-cross with no driver -> the door merges both records.

G2 (blocks N2; I8, F1, siblings axis 1). Card: I8 "every write road refuses"; N2 (6), where only `writable` reads `stages`; section 4 "Every driver state ends where no tool reads clean". Code: worklist.py `cmd_reseal` reads `read_store` and calls `save` without `writable`. The `save` callers are 4 through `writable` plus `cmd_reseal` (grep `save(root|writable(root`).
- Input (E1, scratch clone, configured driver `"/no/such/python" ...`): both sides run `add`, and the merge exits 1 with 3 unmerged entries. The work file is ours' bytes, without theirs' id. `worklist.py reseal --reason "e1 probe"` exits 0. The reseals go from 4 to 5, and the store stays unmerged. N2 (6) does not change this road.
- Wrong outcome: `merge --stages` then writes the merge of the index stages over the working file, so the Lead's reseal record (a reason, B11's trail) is lost unseen.
- Fix: N2 (6) names `cmd_reseal` too. Either it reads `stages` like `writable`, or the `stages` test moves into the one place both roads pass. Add a row in `test_merge_driver_states`: `reseal` refuses with the door.

G3 (blocks N2; Q5, a row that cannot go green). Card: `test_merge_driver_states` "a row per state: unset; ...; the real driver on a true conflict. Each: ... `writable` and `words.append` refuse ...; `merge --stages` writes both records, `git add` + `git merge --continue` -> two parents, `check --base <pre-merge>` green". Against: N2 (4) "problems -> printed, file unchanged, exit 1" (the door re-judges the same blobs) and `test_merge_true_conflict` "`merge --stages` reprints, file byte-identical". In the fourth row, either the words store merges clean (words records are immutable and union), so `append` does not refuse, or the world plants a words clash, which the door also refuses. Either way "writes both records ... green" fails. Fix: drop the fourth row from the states table, since `test_merge_true_conflict` already holds it, or give it its own expected values. A builder must not pick.

G4 (non-blocking, fix before build; I8 sentence, Q7 ruling). I8 opens "No tool reads a store of an unfinished or lossy merge as clean". Q7 (a) rules that reads stay free of git calls, so `view`, `line` and the start's work list line do read ours' bytes clean in states M2 and M3. Fix: "No write road writes, and no `check` passes, a store of an unfinished or lossy merge (reads: Q7 (a))".

G5 (non-blocking; N5 control). Card: N5 "`git merge` -i over forge less specs -> 2 files today ..., 3 after". N5 lands after N2-N4, which add `git merge` to forge/mechanisms.json (N2 (8) "lands by git merge"), forge/tools/worklist.py ("then git merge --continue"), forge/hooks/session_start.py (WHERE), forge/tests/test_hooks.py (N4 rows) and forge/tests/test_worklist.py. So the count before N5's edit is at least 7. Fix: count at N5's start, or keep the control to "2 today" and drop "after".

G6 (non-blocking; VARIETY, operation axis). E4: `git cherry-pick` runs the same driver (1 call) and stops with 3 unmerged entries. git writes CHERRY_PICK_HEAD there, not MERGE_HEAD. Rebase and revert use the same machinery (estimate, not verified). For a driver that fails to start, the `stages` legs hold. After `git add` + `--continue`, N2 (9)'s MERGE_HEAD leg and its `rev-list --merges` leg do not see the loss, because the commit has one parent. Fix: name the axis and the residual in I8 and in the variety line, or let the leg read the pick's head with "ids the picked commit added over its parent". Reading MERGE_HEAD's whole id set would be a false red for a pick.

G7 (non-blocking; readers blind spot). Section 3 says "Stale base: no shell; the Lead's `context` run states it", with no `yes|no`. Measured: `base 5cb2fa39 is origin/main: no`. origin/main d19be45e is an ancestor, 81 commits back. The touched tools between them differ only by ids N1 (words.py, worklist.py, which the draft reads as built). From 5cb2fa39 to HEAD, the touched files are unchanged (`git diff --stat` empty). Fix: write the line.

G8 (non-blocking; Q5 rows for unknowns). The cannot-judge legs are the error direction CI rests on, and no row holds them: N2 (9) "Git failure with `--base` -> `cannot judge`, exit 2", and `stages` None -> `merge state not judged` in `writable` and `append`. A parent whose store fails its shape parse in the `--base` leg has no direction at all. Fix: name the direction (cannot judge, exit 2), and add one row (git failing under `check --base`).

## Seam and class notes

1. Ids seam: ids N1 is merged, so landing N1 and N2 may start. Ids N2 and N5 are under code review and not merged. Landing N3 still waits for ids N4 (session_start.py). S1 (the ids draft's seam sentence) stays the Lead's, as the draft says.

## Spot-checks

- F3: `DRIVER % exe` expands `%%O` to `%O` (Python `%`), and N3's `test_driver_text_*` pins the same value.
- F7: `ROWS` with `("git commit -m x", "c")` was read in forge/tests/test_hooks.py, along with fixture `mr`.
- Size: the draft is 38,793 B (Lead's `wc -c`), under 40,000.

## Trail

Read: the verdict t-9736 whole; the draft r3 whole; worklist.py `render`, `parse_store`, `read_store`, `git`, `locked`, `writable`, `save`, `base_problems`, `git_list`, `cmd_check`, `cmd_reseal`, `build_parser`, `main`; words.py `read_registry`, `render`, `append`, `add`; journal.py `git_rc`, `git_text`, `linked_worktree`, `linked`, `clone_ids`; test_hooks.py `ROWS`, `test_main_checkout_rule`; forge/siblings.md.
Commands (scratch /tmp/claude-0/s/162320899550/scratchpad/t-9744-1: e1.sh, e2.sh, e3.sh):
```
E1 merge exit 1 | unmerged: 3 | work file == ours bytes | theirs id in work file: 0 | reseals before: 4 | resealed | reseal exit 0 | reseals after: 5 | unmerged after reseal: 3 | add exit 0 (today, before N2)
E2 [driver] merge exit 1 | merge bases: 8c7bf13d 75308565 | blobs a3840ba1, 134c4854 | stage 1: 134c4854 | driver calls: 2 (first O=root base, A=134c4854, B=a3840ba1)
E2 [none] merge exit 1 | blobs a3840ba1, 134c4854 | stage 1: 1118a61b | driver calls: 0
E3 [none, both bases change the last line] stage 1: dffe87c1 | blobs ffa3eef6, b4bd0604 | stage-1 markers: 1
E4 cherry-pick exit 1 | driver calls: 1 | unmerged: 3 | MERGE_HEAD: 0 | CHERRY_PICK_HEAD present
grep -rIil "git merge" forge --exclude-dir=specs -> forge/worklist.yaml, forge/owner-words.yaml
grep -n "save(root\|writable(root" worklist.py -> writable 368, 386, 485, 510; save 378, 397, 502, 535, 821 (cmd_reseal)
git rev-parse --short=8 origin/main -> d19be45e; merge-base --is-ancestor origin/main 5cb2fa39 -> yes; rev-list --count -> 81
```
