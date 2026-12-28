# Review of the build of node N6, two registries (L-705ZSB, t-11269ZSB)

Under review: `w/t-11261ZSB` at 66689bbf85e5, diff from 44d2e17ac. Gate: diff. Windows, git 2.56.0.

## Verdict

build N6: fit_with_fixes -- the code does what the draft says on every edge tried; five fixes, none blocks, all belong in this round (F1-F5)

| Question | Verdict |
| --- | --- |
| Q1 fit to the draft | fit -- sections 2 to 6 walked function by function; names and signatures hold |
| Q2 points left silent | fit -- three edges below |
| Q3 seams | fit -- only owned files; callers keep their calls |
| Q4 class completeness | fit -- one rule of moved (`words.same`) in `judge_base` and `store_loss`; `landing.py` compares by id, as the draft says |
| Q5 tests | fit_with_fixes -- F1, F2; 399 added nonblank test lines against 533 code lines |
| Q6 duplication | fit_with_fixes -- F4 (one text built twice); otherwise none found (list below) |
| Q7 code quality | fit_with_fixes -- F3; no function over 60 lines; the ratchet's limit is 20 |
| Q8 hygiene | fit -- no CRLF; no Cyrillic in the added lines of the tools |
| Q9 ratchets | fit -- no raise; five `ties.json` rows removed, the five the draft names |
| Q10 architecture | fit -- frame I1-I4, I6: one reader, one writer per store |
| VARIETY | fit -- null keys and other chat languages are not judged; nothing stops on an unknown value |
| Q11 judgment in code | fit -- which records are general stays with the Lead |
| Q12 one road | fit -- product words come from the data file |
| factory node | not applicable: nothing under `factory/` changes |
| refusal words name a door | fit_with_fixes -- F4, F5 |
| CI | not run -- F6, a condition of landing, not a defect |

otherwise: cases tried: `checkout -m` with a dirty add (union, 0); data file broken; scope missing or a list (refused, data file named); a malformed id (refused); a folder, BOM or CRLF in place of the forge's file (2; 2; CRLF accepted); forge file broken in a plain merge (stops, wrong cause: F5).

class completeness: axis 1 walked: driver, `store_loss`, `landing.py`, `left_behind`, `promote`; readers `refs.py`, `carry.py`, `memory.py`, `ratchets.py`, `pre-push`, `answers.py`, `check_coverage.py` keep their calls. `serve.py::snapshot` is N15's by the draft.
exclusions that stay: `PLAN` (rows `words.py::factory`, `words.py::forge-2`, until N14); `STRICT = False` (until N14).
replacement texts: F1-F5 re-read and run on the merged tree; not re-read: none.

## The builder's three edges

1. `show`/`resolve`, id in both, data file broken: "cannot judge", 2. **Allowed.** Draft section 2 wants the door, and the door depends on `forge_home`; exit is not 0. `id_cause` needs no data file and still names both files.
2. `merge3`, changed on one side and lost on the other: both named. **Allowed.** As before the change; a conflict either way.
3. No count line when nothing is cited. **Allowed.** Section 4's row is a finding; with none there is no line.

## Findings

**F1. The history of the forge's file is not tested. Fix before merge.** Mutant: `landing.py::history` reads `words.REG` only: **survived**. With it, a field put back to a value that stood only in the forge's file reads as "a new value" and `landing.py` is green. The code is right. In `test_landing_store.py`:
- `W1, OLD, MID = ({"id": "W-1", "open": value} for value in ("new", "old", "mid"))`
- after the `moved-back` commit of `two`:
```
    commit(lines(), lines(MID), on="shipped-back")  # a value only the forge's file ever held
    commit(lines(), lines(W1))
    g(d, "tag", "shipped")
    commit(lines(), lines(MID))
```
- row `("shipped-back", 1, 'W-1 open: "mid" at head, "new" at the merge base'),`
- call `run(two, head, "shipped" if head == "shipped-back" else "main")`

**F2. The skill in T8 proves nothing. Fix before merge.** `test_a_general_file_citing_a_project_record` cites W-1 in both `CLAUDE.md` and the skill. Mutant: `general_cites` skips `.claude/skills/`: **survived**. The draft asks "a skill's among them". Fix: the skill cites `W-3`; records `[A, B, rec(3)]`; expect `cite 2 records` and `would promote 2: W-1, W-3`.

With F1 and F2 applied, both rows pass on the build and fail on the changed code.

**F3. `merge3` reads its own message to decide. `words.py:862-869`. Fix before merge.** For the virtual base it keeps problems with `" changed on " in p`. Reword the text in `judge_base`, and a record changed by hand in a base passes silently. Fix: `judge_base` ends `return probs, lost, moved and not lost and not probs` (docstring `(changes, losses, moved)`), and `merge3` reads:
```
        changed, gone, out = judge_base(b, sides, rel)
        problems += changed + ([] if inner else gone)
        if inner and rid not in by_id(ours) and rid not in by_id(theirs):
            kept.append(b)
        if out and not inner:
            moved.add(rid)
```

**F4. Four refusals of `promote` name no door. `words.py:1044, 1076-1080`. Fix before merge.** Input: `promote D-2`, whose `open` names W-77: `D-2: open names W-77, which stands in neither ... nor ...`, and nothing on what to do. The fourth text repeats `both_finding` without its door. Add at the ends:
- neither file: `(door: name an id that words.py show prints)`
- already there: `(door: leave it out of the call)`
- closure: `(door: restore that record from git, or the Lead records a newer one in place of <rid>)`
- two copies: `probs += [both_finding(i, halves, True) for i in sorted(reached) if ...]`, the condition unchanged

**F5. A broken forge file is reported as a missing commit. `words.py:821-829`. Fix before merge; it changes a text of draft section 5.3, so the Lead's word.** Input: our side promoted W-1, then `forge/forge-words.yaml` was broken by hand and committed; `git merge side`. Output: `git names no commit of that side here ... (door: use git merge in place of a rebase ...)`, during a `git merge`. The stop is safe; the cause and door are wrong. Fix: `git names no commit of that side here or its <other file> cannot be read, so a move to <other file> cannot be seen`; the `REG` door gains, after `commit, repeat`, `; a broken forge/forge-words.yaml: restore it from git on that side`. The pinned pieces stay.

**F6. Pull request 347 has no CI run.** GitHub shows `CONFLICTING`, `no checks reported`. A local merge with origin/main d4c4a335f is clean, so merge main into the branch and push. On that merged tree in scratch: `words.py check`, `ties.py --home`, `project.py check`, `refs.py check`, `suppress`, `lint`, `clone`, `vulture`, `size` ratchets exit 0 (`lint` and `clone` judged no raises).

## Git commands of section 5.2, tried

| Command | A record added onto a promote | A promote onto an added record |
| --- | --- | --- |
| `merge`, both directions; in a linked worktree | 0, W-1 once, in the forge's file | 0, the same |
| `merge --squash`; `pull` | squash: 0, the same | `pull`: 0, the same |
| `rebase`, `--apply`, `-r` | 0, the same | 1, the door |
| `cherry-pick` | 0, the same | 1, the door |
| `pull --rebase` | not tried | 1, the door |
| `stash pop` | 0, the same | 1, the door |
| `revert` of a promote, both files changed since | | 1, the forge file's door; followed to the end: 0, W-1 only in the project's file |
| criss-cross | 0, W-1 once | |
| octopus | 2, git stops, no driver line | |

A record deleted by hand on theirs: conflict `gone on theirs`, also when ours had promoted it. A side that reverted the promote, merged: W-1 back in the project's file, once.

## Other edges

- **promote cut**, closure over `supersedes`, `rests_on` and `open`: after the cut both files hold W-1, W-2, W-3, D-4; dry run and real run name the four; the end state is right; a third run is refused. A linked worktree: real run 2 with the main checkout's command, dry run 0.
- **add**, two sessions, files holding W-3 and W-9: W-10 and W-11; a second successor of W-9 is refused by name.
- **Id in both, in neither:** `check` 1, `resolve` and `show` 1, `id_cause` names both files; neither: today's line.
- **Broken or absent data file:** `check` and `promote` 2; `add` with scope `forge` is written, any other scope 2; `show` and `resolve` need it only for an id in both; the chat-language check refuses by name.
- **landing.py:** in neither file 1; two gone, one declared: only the other named; the forge's file deleted 1, born with the move 0, broken at the base 2, a reverted promote 0.
- **Callers:** `check` before and after differs by the one `listed:` line (130 records); same time.
- **The four red tests** (`test_serve`, `test_dispatch_line`, `test_refs`) are red at the cut point too: re-run, same names.
- **Real project files in general tests:** none opened by name any more.
- **`ties.json`:** in `words.py` only line 44 (`PLAN`) still holds a project name.
- **No red-before run:** not owed, new behaviour.

## The overrun, 533 lines against 300

150 of the 533 replace a line that stood there (`records` became `book`, `add` was split), so the growth is 383. Every part serves an edge. The largest are `promote` (108 nonblank lines, eight small functions) and the judging of a base record with its two doors (about 35). Duplicate: only the text in F4. Not duplicates: `canonical_halves` beside `read_halves` (a writer needs canonical bytes), `held_back` beside `cited_ids` (different sets by the draft).
Complexity 19 and 16 pass the limit of 20. By my own count they are `merge3`, which F3 lowers, and `registry_findings`, one flat loop.

## Probes

Runner `mutate_once.py --root <scratch clone>`, clean tree, control green each time:
1. `side_other`: byte test dropped -- **killed** by G4 (`gone on theirs` in place of the unknown text).
2. `general_cites`: skills skipped -- **survived** (F2).
3. `landing.py::history`: one file -- **survived** (F1).

## Trail

- Read: the draft, its plan review (verdict, F1-F7), the measurement, TESTING.md, the full diff, `words.py` whole, `worklist.py` 1600-2070, `project.py`, `ratchets.py::tracked`, `refs.py::words_findings`, the old `merge3`, `append`, `add`, `lookup`, `cite_findings`.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11269ZSB-1`: the scripts of the trials; the fixes tried: `tests.patch`, `fixes.patch`.
- New tests on the build: `62 passed` (test_words, narrow), `7 passed` (test_landing_store, narrow).
- Fixes F1-F5 on the merged tree: `194 passed` (test_words, test_landing_store), `23 passed` (driver tests of test_worklist); after the last edit of F3 `31 passed` (narrow).
- `test_home.py` on the merged tree: 15 errors in N13's `foreign_cwd` fixture (`UnicodeDecodeError`); not N6's.
- Not done: the full files and `test_ratchets`, `test_hooks`, `test_budgets` (CI's); the builder's `similar:` and `friction:` lines were not in the dispatch.
