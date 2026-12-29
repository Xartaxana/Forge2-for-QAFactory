# Review: the take of records for a cloud session

critic, task t-11483ZSB, plan gate, 29.12.2026. Reviewed: `forge/specs/20261229-cloud-take-spec.md`.

20261229-cloud-take-spec.md: blocker -- step 6 passes a record that pre-push then refuses, and one name lets two sessions prepare the same start
failure_class: spec

The road itself is right: a temporary linked worktree on `origin/main` commits and pushes with the hooks on. The faults are in what is judged before the push and in what the lines tell the reader. All have ready texts; no new design is needed.

## Findings

**1. Blocks. A record whose text or history names an id `origin/main` lacks passes step 6 and dies in pre-push.** `record_problems` judges `source` and `owner_source` only. Run with hooks on:
- L-723SKE: row `words` red, `W-918SKE no such record`, after 134 s.
- L-729ZSB: row `refs` red, L-724SKE is not in the list.
- L-729ZSB together with the good L-63: the whole call refused. "Run again" repeats that for ever, and both records stay `in_work` here.

M2 asked about the two source fields, so its 0 is true and answers another question. Over the whole record: 8 of 66 open records (live list, two of them by an uncommitted change), and 5 of the 6 open records that are new here. F2 (a) still holds (12%), but the Lead should know its price: a record made today can mostly not be taken until its words land. Fix: T1, step 5.

**2. Blocks. Two sessions, one name.** The table's first row, "the mark is `want` already: allowed", stands before the holder is asked. By that row session B, giving the name session A used, is told `records: L-87`, `start: ready`: two cards for one record, the very case the command is for. Fix: T2 asks the holder first; run: `left out: L-87: in_work by probe1`.

**3. Blocks. Judging `here` and `there` apart is wrong both ways.**
- Held on `origin/main` and at the base, reopened here: refused, and the door `git merge origin/main here first` changes nothing, since local main is ahead.
- `--back` is not judged on `origin/main` at all. After the landed take is merged here and the cloud session has taken over or closed the record, `merge_records` gives no problem and lands `taken back from cloud` on a record the cloud session holds (run: `by CLOUD`; and on a `done`).

Fix: T1 judges the merged record once. It also makes step 4 needless.

**4. Blocks. The order "commit, then merge" guards uncommitted work, and the line does not say so.** With the list not committed and a record new here in the take, `git merge origin/main` does not refuse: it stops with `clash`, and the door it prints, `git merge --abort`, put the list back to HEAD. The takes and a neighbour's uncommitted record were gone (run). Fix: T3.

**5. Blocks. `not yet ... run again after it has` can wait for ever.** Two waiting takes always collide on the host: both change the seal line, and the host has no merge driver. Run: `merge-tree` without the driver, exit 1; after the same command was run again, exit 0. A conflicting pull request gets no CI run and says nothing (forge/CLOUD.md). Fix: T3.

**6. Blocks. A refused push prints the whole CI text:** 144,767 bytes in one call. `trim.trim_lines` exists. Fix: T4.

**7. Fix before merge. Too late is repairable, and the spec does not say how.** `late` gives `changed on both sides` and `clash`. `git merge --abort`, then a merge of the landing's own commit, then of `origin/main`: exit 0 twice, both records `done`, a neighbour's note kept (run). Fix: T5.

**8. Fix before merge. Three false statements.**
- `git worktree prune` clears a killed run's tree: it does not, the folder exists (2 worktrees before and after). `git worktree remove --force <path>` does.
- `core.hooksPath` is absolute: here it is `forge/hooks/git`, so the tree runs its own hooks. An absolute value works as well; both roads were run.
- "walks from the newest date back (a stable sort)": `sorted(reverse=True)` keeps the OLDER of two entries of one second first. Write `reversed(sorted(...))`.

**9. Fix before merge. A `doc` that is not on `origin/main` is silent:** 7 of 66 open records, all 6 new ones among them. The cloud session gets `ready` and a spec it cannot open. Step 7's note covers `source` alone. Fix: T1, last step.

## What can go

A working prototype of every step but gh, with `--back` and fixes 1 to 3 (4, 5 and 6 are text), is 78 code lines (nonblank; `take.py` in the scratch folder); parser, docstrings and prints bring it to about 95 (estimate). The spec as written, with fix 1, would be about 120 (estimate).

| cut | lines, about | what is lost |
|---|---|---|
| step 4 and the double judging | 5 | nothing (repeat run: one commit, list unchanged) |
| `--role` and its check | 4 | nothing: it echoes what the caller typed; T5 keeps the `role:` line in the brief |
| a call with no ids | 2 | nothing: `records: none` is written by hand as today |
| `pull_request`, and `call` with `cwd` | 16 | edge 7 disappears with it: the last line prints `gh pr create --head <branch> --base main --fill`. gh refuses a second one and names the first (from knowledge, not run). One more command for a person who runs gh for the landing anyway. L-727SKE says the command opens it, so this cut is the Lead's to decide |

`--back` stays: by hand it meets the local commits again (58 at the review). With T2 it costs a condition, and serves another session after `--take-over` too, which closes the residual of edge 12.

A smaller form (the verb only judges and writes into a tree a person made; the git steps are printed) saves about 25 lines more. It loses I5 (nobody checks the fetched `origin/main` before "ready"), edge 10's repeat and the clean-up: about seven commands at each start. Not worth it.

## The edges

1 held with fix 3. 2 holds: commit 1 to 3 s, push 72 to 134 s, whole call 87 to 149 s, two builders running; green once, red four times, each for finding 1 alone. 3 fails (3). 4, in the dispatch's sense, fails (1, 9); of two new records that name each other neither ever passes: a residual, the reason is printed. 5 one name fails (2), two names fail (5). 6 holds: stopped before the push and called again, one commit; prune is wrong (8). 7 fails (4, 5, 6). 8 above. 9 forgotten: the merge stops loudly and nothing committed is lost (7); uncommitted work is lost (4).
Of the spec's twelve, decided rightly: 2, 6, 8, 9, 11 by reading, 4 and 10 by runs; 5 holds until the merge (4).

## Ready texts

**T1.** 3.2, `take_one`, steps 2 to 7. Old: from "2. `take_problem` on `here`'s copy" to the end of step 7. New:

> 2. `now, probs = merge_records([was's], [there's], [here's])`, an absent copy as an empty list: the record as both sides have it. A problem -> `Refuse` with the reason and the door `git merge origin/main here, or undo the change here`.
> 3. `take_problem` judges `now`, for a take and a take back alike.
> 4. `mine`: a deep copy of `now` when it holds `want`; else a deep copy of `here`'s with `set_state(Namespace(state="in_work", note=want))`. The landing record is `merge_records([was's], [there's], [mine])`; a repeat gives `there`'s own record, so nothing is committed twice.
> 5. The landing record is judged against the TREE, `recs` = `there`'s records with this one in the place of its old copy: `record_problems(...)`; the red lines of `words.worklist_record_findings` with the `Book` of the tree's registries; every `refs.LIST_ID` in the record's JSON text that is not in `recs`. These are the judges of the CI rows `words` and `refs`, so a record they refuse is left out before any write.
> 6. Any problem -> `Refuse`. A `doc`, or a source of the check `path`, with no file in the tree is a printed `note: <id>: <path> is not on origin/main, the cloud session cannot read it`.

**T2.** 3.2, the table of `take_problem`. New:

> Refused first: `in_work` under another session, whatever the mark. Then allowed: the mark is `want` already; a plain take of an `open` record, or of one this session holds with no live `cloud: ` mark; `--back` of a record this session holds whose mark is `cloud: <name>` or `""` (after a `--take-over`). All else is refused by one text: state, `by`, `since`, the mark.

**T3.** 3.3, the last lines. New:

> `start: ready -- now: commit forge/worklist.yaml here, then git merge origin/main (in this order: after a stopped merge, git merge --abort drops every uncommitted record)`
> `start: not yet -- <url> waits to land; run this command again after it has, or at once if the pull request conflicts or shows no CI run`

**T4.** 3.2, `must`. Add:

> The refusal's text goes through `trim.trim_lines(lines, last=12, keep=("^red:", "^FAIL"))`: a refused push carries the whole CI text.

**T5.** 3.4, second bullet. Old: "Before the cloud branch lands, local main merges origin/main." New:

> The call takes two to three minutes: run it in the background. At `start: ready`, commit the list and merge origin/main at once. Forgotten, and the cloud branch has landed (`changed on both sides`, or `clash`): with the list committed, `git merge --abort`, `git merge <the merge commit of the take's pull request>`, `git merge origin/main`.

If `--role` is cut, that bullet also says: `add a line "role: lead" or "role: architect"`.

replacement texts: T1, T2, T3, T4, T5 re-read; not re-read: none. T1 and T2 were run as the prototype on: open on both sides, new here, held, done, unknown, another session, a repeat while waiting and after landing, the list put back, a new record changed after the take (left out, `clash`: it would clash at the merge back too), back twice, take again after back. T2's `""` case, T1's door and note, T4: read or run as pure functions only.

## The standing questions

Q1 fit to the spec: blocker -- I2 and I5 are promised; findings 1 and 2 break them.
Q2 silent points: fit_with_fixes -- finding 8; a call that names fewer ids of a waiting branch prints those alone.
Q3 seams: fit -- after the session-accounting node N4, as the spec says.
Q4 class: fit_with_fixes -- finding 1's neighbours walked: `W-`, `D-`, `L-` ids, `doc`, `source`; card and plan keys stay with pre-push.
Q5 tests: fit_with_fixes -- row 2 needs an id named only in the text or a note, and one name from two sessions. Sums: tests at most 110 (the plan's estimate) + 0 on the branch, code about 110 + 0. With the cuts code is about 95, so tests at most 95: cut row 4 first, then the second half of row 5.
Q6 duplication: fit_with_fixes -- the judges of ids and `trim` exist and are to be called (1, 6); a second `git` runner beside `worklist.git`: none.
Q7 quality: fit -- split `cmd_take`, as the spec says.
Q8 line ends: fit -- `.gitattributes` holds the list; the diff was its own lines.
Q9 ratchets: fit -- none raised; forge/CLOUD.md is under no byte ceiling.
Q10 frame: fit -- no frame spec named; VARIETY: an unknown state is refused with its name, never taken.
Q11 role judgment in code: fit -- whether the card has started stays with the starter.
Q12 one road: fit -- `dispatch.py` and `cloud_start.sh` take no record; nothing here is in `factory/`, so its project lines owe no answer.
class completeness: surface "what is judged before the push" -- ids, files, the holder, both sides, repeats walked; surface "printed lines" -- ready, not yet, refusal, left out walked.
probe: none -- a plan gate, no new code.

## Trail

- Premises re-run: M2 (its count holds, its question is too narrow); the hooks in the temporary tree (hold).
- Scratch: a bare remote and a clone; one commit there set `origin` of `forge/remote.json` to the scratch remote, else pre-push refuses. Nothing went to the real origin. Hooks were on for five pushes, off for the later ones.
- Runs 1, 2 (L-723SKE), 3 (L-729ZSB), 5 (L-729ZSB with L-63): exit 2; run 4 (L-87): `[new branch]`, exit 0, 147.0 s. Kept in the scratch folder: `run2.txt` to `run5.txt`, `take.py`; the clones are removed.
- Id search, positive control: the same script over the same 66 records found the ids of the 8.
- Read: the spec whole, `forge/CLOUD.md`, `worklist.py` (stores, set, check, merge), `pre-push`, `pre-commit`, `words.py` and `refs.py` (the judges of ids), `ci.py::branch_base`, `session_start.py::git_hooks_text`, `trim.py` (head), forge/TESTING.md item 5, L-727SKE. The readers list: heads only.
