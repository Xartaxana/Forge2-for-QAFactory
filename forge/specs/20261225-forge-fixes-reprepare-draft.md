# Draft H: a repeated prepare of an open task holds its newest owns (record L-658BVJ)

Designer t-11077RIL, brief `forge/specs/20261225-forge-fixes-briefs.md` section H. `Память: not searched: cloud host`.
Status: ready for the plan critic; three forks (section 7). F1 departs from the brief's literal wording.

## 1. Findings that shape the draft

**The unknown, measured** (read `journal.py::prepared_owns`, `::beyond`, `::owns_line`): the accept's owns check reads EVERY
`prepare` line of the task, earlier than its last reject included, and compares the branch with the UNION of their owns.
So a path the newest header dropped and the builder already wrote is NOT printed at accept as beyond the owns. The brief's
section H and the dispatch's `otherwise:` line both assume it is; the draft does not rest on that.

**Other contradictions with the brief:**
- "Only the newest `prepare`" breaks a pinned case, t-2133 N1:
  `test_token_tools.py::test_prepare_never_demotes_a_live_task_and_reject_frees_the_area` prepares a builder on `a`, then a
  critic on `r.md` under the SAME id, and requires `a` to stay held while the result is pending. Hence F1.
- The door of `held:` says "an open task holds the owns of every header since its last accept or reject". The change makes
  that false, and the door texts are a non-goal. Hence F2.
- The held-owns rows stand in `forge/tests/test_dispatch_paths.py::test_held_owns`, in neither file the brief offers.
- The `closed` group alone is not enough for a dropped path. `judge_held` prints its note only when `in_main` finds a branch
  `w/<t>` with commits main lacks: a builder that has not committed yet gets no note, the path reads as plainly free. And
  the note would say "closed" of an open task.

variety: none -- the rule reads journal fields, never a language or a project; `factory/` is untouched.
Check altered: held owns. Owner: data (code). Class: presence. No new gate or refusal; the refusal narrows.

**What guards a file already written under the earlier header:** (a) the next `new` that names the path prints a note naming
the open task, with no git condition; (b) both branches keep their bytes in git, and the second to land meets the first as a
merge, not as a silent overwrite; (c) after the close the path stays in the task's closed trace (t-9118 N1) until `w/<t>` is
in main. A Lead who wants the path still held lists it in the new header.

## 2. Statement, `forge/tools/dispatch.py`

**`collect(entries, task)`** returns `(live, closed, dropped)`, or the refusal text as today.
- An open task holds, for each `role` of its prepare lines since its last close, the owns of the newest such line that names
  owns. `live[t]` is the union over the roles.
- A line that supersedes an earlier one of the same role moves the earlier list, whole, to `dropped[t]`. A path in both lists
  needs no subtraction: `live` is judged first, and a refusal prints no note.
- A prepare with no owns supersedes nothing: it names no owns, so it narrows none (the direction of t-9118 N1). A task whose
  prepares all lack owns still stands in `live` with an empty list, so the count "carry no owns" is unchanged.
- A close moves `live[t]` and `dropped[t]` together to `closed[t]`, re-inserted last as today.
- An owns field that is not a list, on an open task, is the refusal text until the close, even if a later prepare is good.

Shape: one dict `{task: {str(role): newest non-empty owns}}`, flattened to `live` at the return.

**`held_by`** unpacks three groups and passes `(("open", live), ("closed", closed), ("dropped", dropped))`.

**`judge_held`**: for the state `dropped` a matching path is noted without asking `in_main`, never refused. One note is
printed as today; `dropped` is judged last, so it wins over a closed task's note (its writer may still be running). Text:

`note: <path> was in an earlier header of <t> (open), its newest header dropped it: w/<t> or its worktree may hold newer bytes than main`

The `closed` note and the `held:` line's head stay byte-identical. The last clause of the door changes per F2 to
`an open task holds the owns of its newest header for each role`.

**Docs in the same file:** the docstrings of `collect` and `judge_held`, and one clause in part (e) of the module docstring.

## 3. Edges

| Edge | Behaviour | Invariant protected; permitted error |
|---|---|---|
| one prepare | unchanged | a live writer's path is refused; error: held too long |
| re-prepare, same role, narrower | dropped path passes with the note; kept paths refused | newest header is the hold; error: a needless note |
| re-prepare, wider | all its paths refused | same; error: held too long |
| re-prepare by another role (critic after builder) | both roles' owns held | t-2133 N1; error: held too long |
| re-prepare with no owns | the earlier hold stands | silence never frees; error: held too long |
| re-prepare after a reject | the old owns are in `closed` already, noted as today when `w/<t>` is not in main; only the new owns held | t-9118 N1; error: a needless note |
| close after a narrowing | both lists go to `closed` | the trace is not lost; error: a needless note |
| owns not a list, then a good prepare | `held owns not judged: journal incomplete` | an unknown never reads as free; error: refusal |
| the task itself re-prepared | excluded by `collect`, no refusal and no note | a task never blocks itself |

Residual, accepted by the brief's error direction: a worker still running under the older header of the same role can write
a path now free to others; only the note says so.

Adversarial inputs: a missing or non-string `role` (`str()`, no crash); two identical prepares (path held, no note); a path
under a dropped folder (`related` matches by components, as today).

## 4. `otherwise:`

| Choice | Case not named | What happens |
|---|---|---|
| `role` of a prepare line | absent, or a word outside ROLES | it is its own role: held until a line with the same word or a close |
| `owns` field | absent or empty | supersedes nothing; counted "carry no owns" only if the task holds nothing |
| `owns` field | not a list of strings | open: refused as not judged; closed: blocks nobody (today's rule) |
| state of `w/<t>` for a dropped path | no branch, no git, uncommitted work | not asked; the note is printed |
| a dropped path the builder already wrote | at the accept | the owns check is silent; the note at the other task's `new` is the only print (F3) |

## 5. Node and tests

One builder node. `owns:` `forge/tools/dispatch.py`, `forge/tests/test_dispatch_paths.py`. No new file, so no new card line.

Rows of `test_held_owns`, strongest first. `NARROW = ("t-2", "prepare", {"owns": ["v.md"]})`; `DROPNOTE` is the text of section 2.
1. `[PREP, BARE]`, ours `forge/tools/x.py (new)`, no git: exit 1, `held: forge/tools/x.py by t-2 (open)`. Alone guards "no owns
   supersedes nothing".
2. `[PREP, NARROW]`, ours `forge/tools/x.py (new)`, no git: exit 0, `DROPNOTE`. Red today; also guards the note with no branch.
3. `[PREP, NARROW]`, ours `v.md (new)`: exit 1, `held: v.md by t-2 (open)`.
4. `[("t-2", "prepare", {"owns": "forge/tools"}), NARROW]`, ours `forge/tools/x.py (new)`: exit 1, `held owns not judged`.
5. `[PREP, NARROW, REJ]`, ours `forge/tools/x.py (new)`, branch ahead: exit 0, `NOTE`. Guards `dropped` joining `closed`.
6. `[PREP, REJ, NARROW]`, ours `forge/tools/x.py (new)`, branch ahead: exit 0, `NOTE`.
7. `[PREP, ("t-2", "prepare", {"owns": ["forge/tools", "v.md"]})]`, ours `forge/tools/x.py (new)`: exit 1, `held:`, no note.

Seams in that file: the assertion that ties `note:` to `(closed,` must also admit the dropped note; `HELD` takes the new
door clause (F2). Already guarded, no new row: the other-role case (`test_token_tools.py`, the test named in section 1,
which must pass UNCHANGED: the builder does not own that file); the task itself (row with `--task t-2`); the trace across
two closes (rows `V`).

DoD: `python -B -m pytest -q forge/tests/test_dispatch_paths.py forge/tests/test_token_tools.py -k "held or prepare"` is green,
and row 2 is shown red on the base bytes of `dispatch.py`. A code critic follows: this is a gate's logic.
non-goals for the builder: `journal.py`, `factory/`, any new refusal, any other clause of the door.

## 6. Readers

Section H carries no readers list from the Lead; this is the designer's own Grep. Pattern `judge_held|held_by|clash_of|held owns|["'`]held: |every header since` over the repository less `logs/journal`,
`forge/specs`, `forge/archive`: 60 hits in 13 files. Positive control: the same search finds the definitions in `dispatch.py`.

- `forge/tools/dispatch.py`: `held_by` is the only caller of `collect`; `clash_of` the only caller of `held_by`. Changes here.
- `forge/tests/test_dispatch_paths.py`: `HELD` pins the door, one test calls `judge_held` directly with one `open` group (that
  call stays valid). Changes here.
- `forge/tests/test_token_tools.py`: pins heads of `held:` and the not-judged text. Unchanged.
- `forge/tools/journal.py::beyond`: imports only `related`; reads the same prepare lines by its own `prepared_owns`. Unchanged (F3).
- `forge/tools/worklist.py`, `forge/tests/test_archive.py`, `forge/board/answers.py`, two Go tests under `factory/`: the same
  words for other things. Unchanged.
- `forge/worklist.yaml`, `forge/owner-words.yaml`, three files of `logs/retro/`: records. Unchanged; the Lead closes L-658BVJ.
- `forge/specs/20261126-forge2-light-factory-spec-part9.md`, card B18 (e): describes the closed note only; the Lead adds one
  clause there in the landing commit.

Blind spots: transitive: `new` only, through `prepared`. Built names: none found. Pinned value: the door clause, in
`dispatch.py`, `HELD` and the record. Short stem: `held` is common, so whole forms were searched. Prose: part 9 above;
COORDINATOR, Parallel writers, stays true. Stale base: not measured (no shell), run `git rev-parse HEAD origin/main`.

## 7. Forks

**F1. What a newer prepare supersedes.**
A (recommended, drafted): the newest prepare OF THE SAME ROLE. Keeps the pinned case t-2133 N1.
B: the newest prepare whatever its role, as the brief says. Costs a rewrite of that test, and a critic's header under the
builder's id frees the builder's files while the result is pending, with only a note left.
To settle before the build: were the two headers of the retro 01ef0c08 case of one role? If a builder's header followed a
designer's, A does not free that path. Estimate: same role. The Lead can check it in that session's journal.

**F2. The door clause that becomes false.**
A (recommended, drafted): change that one clause; the rest of the door stays as round 4 wrote it.
B: leave the text, and the tool prints a false reason with every refusal.

**F3. Should the accept's owns check follow the newest header too?**
A (recommended, drafted): no; `journal.py` stays. The dropped path was legal when it was written, and the note reaches the
one who can collide with it.
B: `beyond` compares with the newest headers only. Then a fix round with a narrower header prints every file of round one
as beyond the owns: noise.

## 8. Small choices closed by the designer

- No line is printed to the Lead who narrows a header: he typed the narrower owns himself.
- One note per call stays; after a reject the old owns keep the `closed` note even when the task is prepared again. Both as today.

## 9. Reading trail

Read: brief (common part, H); `dispatch.py` docstring, `related` to `held_by`, `prepared` to `new`; `journal.py` `states`,
`prepared_owns` to `owns_line`, `vet_launch` to `write`; the tests named above; L-658BVJ; N1 lines of review t-9118 r2; B18 (e)
in part 9; the readers rule of `critic.md`. Not read: brief J and K; the retro 01ef0c08 (another branch). No shell: no test
was run; row 2's red state is reasoned from the code.

## Amendments after the plan critic (t-11084RIL)

Review: `forge/specs/reviews/20261225-forge-fixes-reprepare-plan-review.md`, verdict `blocker` (B1), failure_class spec. The Architect takes every replacement text of B1 and N1 to N6 as written there; where this draft and the review differ, the review's text is the spec.

- B1: `forge/tests/test_token_tools.py` joins the owns for one call: the critic step of `test_prepare_never_demotes_a_live_task_and_reject_frees_the_area` gains `"--role", "critic"`. No other line of that test changes. Spot-checked by the Architect: that call takes `BASE`, whose role is `builder`.
- N1: a prepare whose role is absent or empty supersedes nothing and is superseded by nothing; every prepare of rows 1 to 5 carries `"role": "builder"`.
- N2: the note's text is the review's. N3: guard (b) is the review's text. N4: `dropped[t]` is re-inserted last at each drop. N5: the door clause is `an open task holds the owns of the newest header of each role that names any`.
- N6: row 5 is three headers and a close, row 6 the no-role case, row 7 is cut.
- N7: the record L-658BVJ is closed with "about 11 minutes" (the longest hold was 10 min 40 s, t-11046EEQ), not 40.

Added by the Architect to the same builder node, same file (review of the rule texts, t-11088RIL, N1): `dispatch.py::CI_ONLY` gains `go-staticcheck`, with its row in `forge/tests/test_dispatch_checks.py`. `go-fmt`, `go-vet`, `go-clone` and `vulture` are not added: no run where their absence hurt.

No second plan pass: the fixes change no architecture (COORDINATOR, Critic gate).
