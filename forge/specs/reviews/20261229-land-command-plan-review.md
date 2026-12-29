# Plan review: `to_main.py`, one command that lands an accepted branch (L-709CWD)

Critic t-11591ZSB, 29.12.2026. Read: `forge/specs/20261229-land-command-draft.md` at aa7ba39ad; base 87da72c06 is origin/main: yes.

20261229-land-command-draft.md: blocker -- the shape is right and the four forks hold; two passages give a wrong result on orders of events the card names (N1, N2), and the doors printed for a third of the landings lead nowhere (N3).
failure_class: spec
Blocking: N1, N2, N3. Fixed in the same round before the dispatch: N4 to N10.

## Findings

**N1 (blocks). Step 3, looks 1 and 2: a landing by another is told as "main moved".**
Order: the tool waits; a person merges the pull request on the host's page, or a neighbour lands a branch that holds H; next look. Look 1 comes first: main's tip is now the merge commit, no ancestor of H (scratch repository: `merge-base --is-ancestor` exit 1), and `strict` is true here. If the person also pressed "Delete branch", B is "not at H" as well.
Wrong result: exit 3, "main moved", door "merge main in, call again", so a landed branch gets a new commit and a second pull request. `MERGED -> step 5` in look 2 cannot be reached under `strict`; the edge table promises "merged by another: tidied". Pull requests 380, 381, 392 and 280 became merged through a neighbour's landing.
Replacement for looks 1 and 2:
> 1. `gh pr view N --repo R --json state,isDraft,headRefOid,mergeable,title`; not read -> wait, and 2 is not asked. MERGED with `headRefOid` H -> step 5; MERGED otherwise or CLOSED -> stop; draft -> stop, held; `mergeable` CONFLICTING -> stop. `headRefOid` not H -> 2 is asked, then wait.
> 2. `ls-remote` as above. B absent or not at H -> stop, moved. `strict` true and main's tip no ancestor of H (a commit unknown here is none) -> stop, main moved. Before either stop is told, 1 is asked once more: MERGED with H -> step 5.

Test row: merged by another during the wait, B deleted there -> 0, tidied, no merge call.

**N2 (blocks). "The accepts": an accept covers commits nobody accepted.**
Passage: "a returned but never accepted task among them shows by its bare commits". False when the accepted head stands on top. Order: T0 returned; its branch is merged into T1's; T1 accepted; T0 never. `^<head of T1>` removes T0's commits too, nothing is bare, it lands. This is the usual shape here: `w/t-11573ZSB` holds "Merge branch 'w/t-11574ZSB'"; the head of t-11521ZSB lies under that of t-11539ZSB. No real case in the last 24 merges.
Add after "What no accept covers":
> - What an accept covers by ancestry alone: for each task that `journal.states` gives as `open` or `pending`, `journal.own_tip(ROOT, task)` in the span -> refused, `<task> is not accepted`. (A branch just cut with no commit of its own gives "", and so does a critic's task: neither refuses.)

Residual for the docstring: a returned task whose branch has moved on or is deleted is not seen. Test 4: the row "one of two only returned" is written twice, side by side and under the accepted head.

**N3 (blocks). The doors for "no accepted task; commits with no accept".**
Both rows say "have the task that made them accepted". In all six refusals of the replay no task made those commits: they are the coordinator's own. An accept takes its head from `refs/heads/w/<task>` only (`journal.own_tip`), so on a joined branch such as `w/L-739ZSB-join` "accept again" changes nothing and the call is refused for ever.
Replacement rows:
> | commits with no accept, beside a carried task T (2, 3) | bring `w/T` to H when B is not `w/T`: `git -C <its worktree> merge --ff-only <H>`, with no worktree `git branch -f w/T <H>` (deleted: first `git branch w/T <T's accepted head>`); then a new accept of T on its check, with a critic's word where one is owed |
> | no carried task (2) | a task's work: have it accepted. The coordinator's own edits or records under no task: this tool has no road for them, land them by hand; K27 asks the reason |

Tried with `own_tip` in a scratch repository: moved -> H; deleted and made anew at H -> "" (the wrong way); made at the old head, then moved -> H. The journal takes a second accept of a closed task (`judge`, read, not run: no task has two accepts with a head yet).

**N4. F2: a draft has two meanings, and a joined hold is not seen.**
(a) The rules tell every session to open a DRAFT to get checks (`.claude/agents/critic.md`, `session_start.py` twice, both `ci.yml`), and `land.sh` does. So most landings meet "held", and the habitual answer `gh pr ready <N>` is the same command that lifts the owner's hold. (b) Order: the owner holds pull request X; B holds X's commits; B lands, the host marks X merged. Item 4 is broken in silence.
Door:
> a draft (`<title>`): opened for its checks -> `gh pr ready <N>`; kept back by the owner's word -> it stays

Step 1.5, add:
> - `gh pr list --repo R --state open --limit 100 --json number,isDraft,headRefOid,title`: a draft other than N whose `headRefOid` is in the span -> refused, with the same door.

It costs one command per joined draft (four in the pull requests read). The rule texts that say "a draft PR" belong to another node: the Lead opens it, "a pull request for checks is opened ready".

**N5. An unknown that becomes a pass.**
"A commit ... that has none needs no accept": when `add_paths` fails it returns the reason and leaves `paths` None or []. Order: `git show` times out -> every bare commit "has no path" -> goes on. The same class: `journal.linked` answers False for "unknown".
> `add_paths` returned a text, or a `rev-list` was not read -> refused with its words; only a commit git was read for and that touched nothing needs no accept.
> 1. `journal.linked_worktree(ROOT)[0]` is not `main` -> refuse ...

**N6. After the merge call exit 3 must not say "nothing merged".**
Order: the merge call is cut at 60 s, or the host queues it (`gh pr merge --help`: with a merge queue "auto-merge will be enabled"); the state reads OPEN; the tool says "nothing merged"; the host merges a minute later.
> OPEN after the merge call -> exit 3, `pending: pull request <N> is still open after the merge call: <words>; the host may yet merge it`

**N7. Step 5 repeats `remove_tree` and loses its pin.**
`git status --porcelain --ignored` has no `--untracked-files=normal`. Under `status.showUntrackedFiles=no` an ignored `secret.txt` was not listed (scratch repository); with the flag it was. So "0 ignored paths with it" is printed while a file is deleted.
> count and name the ignored paths (`git status --porcelain --ignored --untracked-files=normal`, lines `!!`; the first five are printed before the removal)

Better: both git calls become one function of `journal.py` that the start hook calls too (two more files in `owns`); if not, the Lead writes the reason.
The remote branch: `git push --force-with-lease=refs/heads/B:<H> origin --delete B` refuses when somebody pushed after the look (tried: "stale info") and removes one residual. It forces nothing; if the word is unwelcome under item 4, the residual stays.

**N8. The door of "red" is wrong for a cancelled run.**
Two past heads (189ff7f76, 1c3c40993) carry a green `all-green` and a later one, failed after its run was cancelled; the call lists both. Stopping is right by item 2, but "fix it on `<B>`" asks for a commit and a new accept where nothing is broken.
> door: a real failure: fix it on `<B>`, have the fix accepted; a cancelled run or a runner's fault: run it again on the host's page; then call again. This tool runs no job again

**N9. The tests do not fit their limits as laid out.**
Nine parameterised tests, about 41 rows, a world each. One git call takes 41 ms here; a full landing makes about 22: about 40 s (estimate) against 10 s. TESTING.md item 3 asks for one table per behaviour. Lay out: one table "stops and refuses" (tests 1, 4, 5, 6, 9) on ONE world with a branch per row: no row merges, and a "goes on" row ends as pending because the stand-in shows no run; four stories with a world each (2, 3, 7, 8).
Volume: code 212 to 232 lines, tests about 205 plus 4 rows for N1, N2, N4, N5; the branch adds none yet. No spare. Cut first, weakest first: "not signed in"; "after all of it"; "one in progress"; "`contexts` of another name".

**N10. Texts that claim more than the code does.**
`mechanisms.json` "merges no unaccepted commit": records and hand-made text of a merge commit pass.
> "protects": "an accepted branch reaches main only at the exact commit whose checks are green; a commit under no accept is refused (records and the text of a merge commit are not judged), and so is a draft."

K27: by its list of reasons five of the last 14 landings would each be a finding.
> each needs a reason (a held pull request, records alone, the coordinator's own edits under no task, another host, the days before the tool); the own edits are counted by themselves, and a share that stays above a third goes to the Architect as a question on item 1

## Section 8: are the refusals right?

Replayed with records told apart: 8 of 14 pass (344, 400, 396, 391, 390, 389, 388, 387), 6 are refused, not nine. The counts hold for the journal of today, lines up to each merge, `cardfacts.record_path` as the records.
- 399: five own commits after the last accept, `install.py` and the version among them. Right; B is `w/<task>`, so a second accept is enough.
- 393, 394, 395, 397, 398: no accept at all. Right by item 1; 394 changed `forge/hooks/git/pre-push`, which shows why. The door is not enough (N3).
- Merges before 387 say nothing: the first accept with a `head` is of 29.12, 03:22Z.

The hand script therefore stays alive for about a third of the landings, with the fault this card was opened for. For the Lead: the coordinator's own edits get a task id and a `w/<task>` branch before they start; then the tool lands them too.

## Forks

- F1: (a) holds, with N2 and N3. (b) would not have shown the five commits of 399.
- F2: (a) holds, with N4.
- F3: (a) holds, and (b) contradicts item 4. N1 is needed for (a) to be true.
- F4: (a) holds: a failed read leads to a wait, never to a merge.

## What can go (about 12 lines)

- The two kinds of unparsable journal line and their note: any `bad` of `journal.load` refuses (0 of 15,452 lines today).
- `git remote get-url` as a second source; the note on uncommitted paths at the start (the tidying tells it).
- `--body-file`: `gh pr edit` does it.

## Standing questions

- Q1 spec fit: N1 (item 5), N4 (item 4); items 2, 3, 6, 7, 8 are met.
- Q2 silent points: N5, N6; the others go the safe way.
- Q3 seams: fit -- `err=` keeps the old default; the `COORDINATOR.md` edit is 45 bytes, 116 are free.
- Q4 neighbours: see class completeness.
- Q5 tests: N9.
- Q6 duplication: N7 (`session_start.py::remove_tree`). Other seconds: none found (`gh pr|gh api` over tools, hooks, docs, `.claude`: only printed hints; same-shape control `worktree remove`).
- Q7 quality: fit -- the look and the accepts must be functions of their own to stay under 60 lines.
- Q8 line ends: n/a. Q9 ratchets: a new row, no raise.
- Q10 frame: n/a, a forge tool. VARIETY: fit -- an unknown answer stops with its words and a door, after N3 and N5.
- Q11 judgment in code: fit -- accept, commit and green are facts.
- Q12 one road: fit -- no project or language name; another host is refused with a door.
- otherwise: tried a merge queue (N6), a cancelled run (N8), a rule set (pending), a fork's pull request (dropped), a deleted remote branch (N1).
- readers: answered in the draft; missed: the rule texts that order a draft pull request (N4).
- premises re-run: `strict` true, `all-green`, `enforce_admins` true: reproduced. Lead's bare counts 1, 1, 2, 5: reproduced; records apart: 0, 0, 0, 5.

class completeness: surface "an order of events read by a chain of first-fit lines": push, checks, neighbour's landing, late `defect_found`, late draft, merge by a person, cut merge call, second call walked; faults N1, N2, N4, N6. Surface "not read taken as empty": journal, `add_paths`, `linked`, protection, check runs walked; fault N5. A new round on an accepted task cannot occur (`vet_launch` refuses it).
probe: none -- a plan gate, no code exists
replacement texts: N1 to N8, N10 re-read; not re-read: none. Traced: N1 with merged by another (B kept, B deleted), main moved, B moved, view not read; N2 with pending under the head, fresh cut, critic's task, B itself pending; N3 by the scratch run.

## Trail

- Read whole: the draft, `cardfacts.py`, `child.py`, `TESTING.md`, `land.sh`, `merge.sh`. In part: the ruling; `journal.py`; `session_start.py` (tree_state, remove_tree); `pre-push`; `ci.yml`; `COORDINATOR.md` and `calibration.md` by search.
- `cover.py 24` (scratch folder `t-11591ZSB-1`, reads only): the plan's coverage over 24 merges with journal lines up to each merge.
- `gh` reads: `pr list`, `pr view`, both protection calls, check-runs of 10 heads (17 runs, 20 with the second workflow), `run list` (900 runs, 871 heads).
- Scratch repositories: ignored count, lease on a deletion, strict ancestor, `own_tip` after a move.
