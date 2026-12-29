# One command that lands an accepted branch: `to_main.py` (L-709CWD), draft of 29.12.2026

Designer t-11590ZSB. Source: section "L-709CWD" of `forge/specs/reviews/20261228-architect-queue-6.md` (items 1-8, "the ruling") and the Lead's facts. One node, one builder. Sections 1 to 5 are the card (under 25,000 bytes); 6 and 7 are for its acceptance. The card stands on the first option of each fork (section 6); each fork names what another answer changes. The plan critic's ten findings (forge/specs/reviews/20261229-land-command-plan-review.md) are worked in by the Lead, 29.12.2026.

variety: none -- a tool of the forge, not of the product. Classes of the checks: accept, exact commit, green = safety; exit codes and lines = shape. Owner served: data (code) in all; the tool makes no judgment.

## 1. The card (dispatch form)

```
node: L-709CWD
role: builder
given: this file; forge/tools/journal.py; forge/tools/cardfacts.py; forge/tools/child.py; forge/tests/test_cardfacts.py (how a test loads a tool); forge/TESTING.md; forge/mechanisms.json; forge/calibration.md; forge/docs/road.md; forge/docs/README.md
owns: forge/tools/to_main.py (new); forge/tests/test_to_main.py (new); forge/mechanisms.json; forge/calibration.md; forge/rule-origins.md; forge/COORDINATOR.md; forge/docs/road.md; forge/docs/README.md
non-goals: section 5; no live call of gh, in a test or by hand; no change of child.py, journal.py, cardfacts.py, session_start.py, landing.py
edges: section 3
DoD: `python -B -m pytest -q forge/tests/test_to_main.py forge/tests/test_diagrams.py forge/tests/test_codex_arm.py`; then `python -B forge/tools/size_ratchet.py` and `python -B forge/tools/refs.py check` green
siblings: axis 1 (one road for one action): section 4, "Who else does the same"
test: section 3, strongest first
unknowns: how the host answers when main moves between green and the merge | not a premise: only the state MERGED read afterwards counts as landed | the Lead reads the tool's own words at the next such landing
otherwise: an answer of gh, git or the host that this card does not name -> nothing more is done, its words are shown, exit 3 (exit 2 when this call has sent nothing out)
docs: forge/docs/road.md, forge/docs/README.md -- a program of the forge can now open and merge a pull request
```

Name: `to_main.py`; `land.py` would stand beside `landing.py`, the CI check of lost paths. Every printed line begins `to_main: `.
Size (estimate): 210-230 code lines, at most as many test lines, a row each in two tables, four sentences in texts. No function over 60 lines.

## 2. What it does

`python -B forge/tools/to_main.py <branch> [--title T] [--wait S]`

Run by the coordinator from the main checkout, in the background. `--wait` 1800 by default, refused outside 1..3600. First line `# card: L-709CWD`; the docstring holds the exit table and what green means. No flag passes a check, a hook, an accept or a conflict.

Words: B the branch; H the commit `refs/heads/B` holds at the start (read once; everything below names H, never B's later tip); R `<owner>/<name>`; N the pull request's number; ROOT the checkout of the tool's own file.

**Calls out.** Every `gh` call and both pushes go through `child.run_child`, which ends the whole process tree at its cap (a killed `git push` else leaves its hook running). It drops stderr unless told: `to_main` passes `err=subprocess.STDOUT`. Environment: `os.environ` plus `GH_PROMPT_DISABLED=1`, `GH_NO_UPDATE_NOTIFIER=1`, `GIT_TERMINAL_PROMPT=0`. Caps: 60 s a `gh` call or the deletion, 1800 s the push. Every `gh pr` call carries `--repo R`. A data answer is read only from output lines that begin with `{` or `[`; an exit other than 0, or a line that does not parse, is "not read", never an empty list. Other git calls: `journal.git_text` / `git_rc` with a timeout (60 s for `ls-remote` and `fetch`, 600 s for `worktree remove`).

**Step 1, before any outward act** (each failure: exit 2 with its door; in this order):
1. `journal.linked_worktree(ROOT)[0]` is not `main` (unknown included) -> refuse with `journal.door(ROOT, "to_main")`: a worker sits in a linked worktree, and the journal there is old.
2. B begins with `w/` and `refs/heads/B` resolves to H.
3. R from `git config --get remote.origin.url`: `github.com`, then `:` or `/`, then `<owner>/<name>`, an ending `.git` or `/` dropped. Anything else is refused, the address never printed (it may hold a token).
4. `git fetch origin main` (it moves `refs/remotes/origin/main` only).
5. `gh pr list --repo R --head B --base main --state all --limit 30 --json number,state,isDraft,headRefOid,isCrossRepository`, rows with `isCrossRepository` true dropped, the highest number first. Code None: gh is absent. Another failure: its words (not signed in, no access). Then the first line that fits:
   - an OPEN draft -> refused: held (F2); another OPEN row -> N is known;
   - a MERGED row whose `headRefOid` is H -> already landed: step 5, no accept asked;
   - the newest row is CLOSED -> refused: a person closed it;
   - else no pull request yet.
   Then `gh pr list --repo R --state open --limit 100 --json number,isDraft,headRefOid,title`: a draft other than N whose `headRefOid` is in the span -> refused, held, with the draft's own door: landing B would merge it too.
6. The accepts (below).
7. The required checks (below); when `strict` is true and origin/main is no ancestor of H -> refused: merge main in.

**The accepts** (F1). One function `accepts(H)`, called here and again right before the merge: a `defect_found` may be written during the wait.
- `journal.load(ROOT)`, lines grouped by task; for each task with an `accept`, `cardfacts.task_of(task, lines)` gives `head`, `accepted`, `accepts`, `card`. The span is `git rev-list H ^refs/remotes/origin/main`. A task is **carried** when its `head` is in the span.
- A carried task is sound when `accepted` is true (no reject after) and no `defect_found` line of it has a `ts` at or after its newest accept. An unsound one refuses the branch.
- What no accept covers: `git rev-list --no-merges H ^refs/remotes/origin/main ^<head of each sound carried task>`, its paths by `cardfacts.add_paths` over `cardfacts.commit(sha, "", False, "")`. A commit whose paths are all records (`cardfacts.record_path`) or that has none (a `kept:` commit) needs no accept. Any other refuses the branch, named by short sha and subject, at most 10.
- What an accept covers by ancestry alone: for each task that `journal.states` gives as `open` or `pending`, `journal.own_tip(ROOT, task)` in the span -> refused, `<task> is not accepted`. (A branch just cut with no commit of its own gives "", and so does a critic's task: neither refuses.)
- `add_paths` returned a text, or a `rev-list` was not read -> refused with its words; only a commit git was read for and that touched nothing needs no accept.
- No carried task: refused. Any `bad` of `journal.load` (an unreadable file, an unparsable line): refused.
- So a joined branch needs exactly the accepts of the tasks whose commits it brings. The id in B's name is not read.

**The required checks.** `gh api repos/R/branches/main/protection/required_status_checks` once: the names are `contexts`, `strict` as given. When it is not read, or `contexts` is empty (main asks for no check, no right to read the protection, a rule set of the newer kind): the name is `all-green`, the last job of the workflow the forge ships (`forge/start/ci.yml`), `strict` is unknown, and one line says so. Where no such check ever runs the tool ends at the cap and has merged nothing on a guess.

**Step 2, out.** `git ls-remote origin refs/heads/main refs/heads/B`. B stands at H there: no push. Else `git push origin H:refs/heads/B`, run in B's linked worktree when there is one, else in ROOT; no force, the hooks run. Then `ls-remote` again, and only that decides: at H = pushed; not at H = exit 2 with the last 20 lines of the push; not read = exit 3. With no N: `gh pr create --repo R --base main --head B --title T --body-file -` (the body on stdin). T by default is the subject of the newest non-merge commit of the span, the body `Accepted: <tasks>.` N is the number at the end of the printed address; none, or a failure -> exit 3. The pull request is opened ready, not as a draft: a draft is the sign of a hold (F2).

**Step 3, the wait.** One look, then a sleep of `POLL_S` = 30, until the next look would fall after `--wait` seconds (`time.monotonic`). In a look a call not read means "wait: <words>", never a verdict:
1. `gh pr view N --repo R --json state,isDraft,headRefOid,mergeable,title`; not read -> wait, and 2 is not asked. MERGED with `headRefOid` H -> step 5; MERGED otherwise or CLOSED -> stop; draft -> stop, held; `mergeable` CONFLICTING -> stop (the host starts no run for such a pull request, so waiting is vain). `headRefOid` not H -> 2 is asked, then wait (the host is late after a push).
2. `ls-remote` as above. B absent or not at H -> stop, moved. `strict` true and main's tip no ancestor of H (a commit unknown here is none) -> stop, main moved. Before either stop is told, 1 is asked once more: MERGED with H -> step 5 (another landed it).
3. `gh api "repos/R/commits/H/check-runs?per_page=100" --paginate --jq ".check_runs[] | {name, status, conclusion, html_url} | tojson"`, one run a line. Suites are never read (another app's stays queued for ever). Exit 0 and no line is "no check run yet".

Green is all of: each required name has a run; every listed run is `completed`; every run of a required name ended `success` (a skipped one is not green); every other ended `success`, `neutral` or `skipped`. A required name absent, or a run not completed -> wait. Else red. At the cap a run that has already ended badly makes the answer red, else pending. Both halves are needed: the name shuts out the early moment when every run seen is green and more are still to be added; "every run" is the ruling's text.

**Step 4, the merge.** Green -> `accepts(H)` again (unsound -> stop) -> `gh pr merge N --repo R --merge --match-head-commit H --body-file -`, the body: the pull request's title, an empty line, `landed-by: forge/tools/to_main.py`. Never `--admin`, `--auto`, `--delete-branch`, never the bare REST call: gh itself refuses a blocked or outdated pull request, where an administrator's bare call may be let through (estimate; section 7). Whatever the exit, `gh pr view` again, up to 5 times, 5 s apart: MERGED -> step 5; OPEN -> exit 3, `pending: pull request <N> is still open after the merge call: <words>; the host may yet merge it` (a merge queue, a call cut at its cap); not read -> exit 3, "not known whether it merged". One merge call a run.

**Step 5, tidying** (also the whole work of a second call after the merge). `git fetch origin main`; it failed, or H is no ancestor of `refs/remotes/origin/main` (squashed or rebased by a person) -> nothing is removed, one leftover. Then each on its own, a failure is a leftover and the next still runs:
- the remote branch: absent -> fine; at H -> `git push --force-with-lease=refs/heads/B:<H> origin --delete B` from ROOT (it forces nothing: it refuses when somebody pushed after the look); elsewhere or refused -> leftover;
- the linked worktree of B, from `journal.worktree_blocks(ROOT)`: none, or B checked out in the main checkout -> not touched, no leftover; its HEAD not H -> leftover; else count and name the ignored paths (`git status --porcelain --ignored --untracked-files=normal`, lines `!!`; the first five are printed before the removal, since git deletes them with the folder) and `git -c status.showUntrackedFiles=normal worktree remove <path>`, never with force: git refuses a changed, untracked or locked one, and its first line is shown.

Then the owed commands are printed; the tool runs none: the local `main`, the local branch (`git branch -d` works only after `main` has moved), the cards.

**A crash.** `main` catches any other exception: its type and text, exit 3. Python's own exit for a traceback is 1, which here means red.

### Exit codes and printed lines

| exit | meaning | lines (`to_main: ` before each) |
|---|---|---|
| 0 | landed | `landed: pull request <N>, commit <H>` (a merge found done: `landed before this call: ...`); `removed: remote branch <B>`; `removed: worktree <path> (<n> ignored paths with it: <the first five>)`; the owed lines |
| 1 | red, nothing merged | `red: <n> check(s) of <H>, nothing merged`; per run `  <name>: <conclusion> <address>`; `door: a real failure: fix it on <B>, have the fix accepted; a cancelled run or a runner's fault: run it again on the host's page; then call again. This tool runs no job again` |
| 2 | refused, this call sent nothing out | `refused: <why>`; `door: <what to do>` |
| 3 | not merged, or not known; what was sent stands | `pending: <why>; this call merged nothing`, or after the merge call one of its two lines in step 4; `door: ...; the same call goes on from here` |
| 4 | landed, something left | the lines of 0, then `left: <what> -- <git's words>` for each |

Owed lines, on 0 and 4: `owed: git -C "<ROOT>" merge origin/main`; `owed: git -C "<ROOT>" branch -d <B>`; per card of the carried tasks `owed: python -B forge/tools/worklist.py show <card>  (its state after the merge)`.
Notes on any exit: `carries: <tasks>`; `note: the checks main asks for were not read (<words>): all-green is waited for`; `waiting: <words>` when the words change.

| why (exit) | door |
|---|---|
| a linked worktree (2) | `journal.door`'s text |
| not a `w/` branch, or absent (2) | name a local branch `w/<task>` |
| origin is not on github.com (2) | land it by hand; this tool knows one host |
| gh absent (2) / its words (2) | install GitHub's `gh` / `gh auth login`, then call again |
| a draft (`<title>`): held (2, 3) | opened for its checks -> `gh pr ready <N>`; kept back by the owner's word -> it stays |
| closed (2, 3) | when not closed on purpose: `gh pr reopen <N>` |
| commits with no accept, beside a carried task T (2, 3) | bring `w/T` to H when B is not `w/T`: `git -C <its worktree> merge --ff-only <H>`, with no worktree `git branch -f w/T <H>` (deleted: first `git branch w/T <T's accepted head>`); then a new accept of T on its check, with a critic's word where one is owed |
| `<task>` is not accepted (2, 3) | accept or reject it |
| no carried task (2) | a task's work: have it accepted. The coordinator's own edits or records under no task: this tool has no road for them, land them by hand; K27 asks the reason |
| a later reject or `defect_found` of `<task>` (2, 3) | have the fix accepted, then write a new accept of `<task>` |
| journal unreadable (2, 3) | mend the named file |
| main moved ahead (2, 3), conflict (3) | merge origin/main into `<B>` in its worktree, resolve, commit, call again |
| push refused (2) | fix what the lines above name |
| the branch moved on origin (3) | `git fetch origin <B>`: see whose commits those are |
| no check run yet; `<k>` of `<n>` ended; no check named `<name>` (3) | call later; no run at all: see the pull request's page |
| the host's words after the merge call (3) | those words |

## 3. Edges and tests

One file, `forge/tests/test_to_main.py`. The world: a bare repository as origin, a main checkout with `logs/journal/s1.jsonl`, a branch `w/t-1` in a linked worktree; `remote.origin.url` is `https://github.com/acme/shop.git` and `url.<bare>.insteadOf` leads it to the bare one. The stand-in gh is a function put over `to_main.child.run_child`: for `argv[0]` `gh` it answers from what the test set, notes the call, and on `pr merge` makes the merge commit in the bare repository (`commit-tree`, `update-ref`); `git` goes to the real function. The test sets `ROOT`, `POLL_S` 0 and a small `--wait`. No network. At most 10 s for the file. expected from: this section and the exit table, never a run of the code.

`test:` lines, strongest first. One table of stops and refusals runs on ONE world with a branch per row (no row merges; a "goes on" row ends as pending, since the stand-in shows no run); four stories have a world each.
1. `test_what_never_merges`, the table: per row what the stand-in or the journal holds, the exit, a word of the `why`, and that no `pr merge` call was made. A row refused before step 2 also has no push and no `pr create`, and the bare repository is unchanged.
   - checks: a red one (1); every run seen green, `all-green` absent (3); the required one skipped (1); no run at all (3); a red one beside one in progress at the cap (1); the answer cut, or exit 1 (3); protection not read, or empty `contexts` -> `all-green` is waited for and the note printed (3).
   - pull request: a draft during the wait (3); CONFLICTING (3); `headRefOid` another commit up to the cap (3); main moved, `strict` true (3); a draft at the start (2); another open draft whose head is in the span (2); a closed one (2).
   - accepts: no accept; a reject after; a `defect_found` after, then a new accept -> goes on; two joined tasks accepted -> goes on; a returned task merged beside the accepted one, and the same under the accepted head -> 2, named; a commit of records only, a merge of main -> go on; `git show` not read -> 2.
   - place: gh absent; another host (its address not printed); a linked worktree as ROOT; a pre-push hook that exits 1 -> 2 with the hook's words.
   - a `defect_found` written at the second look -> 3.
2. `test_the_merge_names_the_commit`: green -> one `pr merge` call with `--match-head-commit` H and no `--admin`, `--auto`, `--delete-branch`; exit 0; remote branch and worktree gone; local `main` and local branch where they were.
3. `test_the_state_decides`: `pr merge` exits 1, state MERGED -> 0; exits 0, stays OPEN -> 3, "still open after the merge call"; state not read -> 3, "not known"; merged by another during the wait and B deleted there, `strict` true -> 0, tidied, no merge call.
4. `test_a_second_call`: after the push alone -> no second push, one `pr create`; after the pull request -> no `pr create`; after the merge -> no merge call, tidied, 0.
5. `test_what_is_left`: an untracked file in the worktree -> 4, the file stands, the remote branch gone; the remote branch at a newer commit -> 4, it stands.

Rows that do not fit under the code's line count are reported as not written, from the bottom up.

| what is read or written | absent / empty | cut or not read | busy | gone or changed between two calls |
|---|---|---|---|---|
| journal | no carried task: 2 | an unreadable file or an unparsable line: 2 | an append is whole lines | read again before the merge |
| `refs/heads/B` | 2 | 2 | - | H was read once; a later local commit does not land, the worktree is left |
| B on origin | pushed | wait, or 3 | - | moved: 3; gone at the tidying: fine |
| `origin/main` | 2 (fetch fails) | 2; in the wait: wait | - | `strict`: 3; else the host judges |
| pull request | created | 2 first, wait later | - | merged by another: tidied; closed or a draft: 3 |
| check runs | wait, 3 at the cap | wait, 3 at the cap | in progress: wait | a run started anew is listed again: wait |
| protection | `all-green` | `all-green` | - | read once; the host judges at the merge |
| worktree | nothing to remove | leftover | locked, a folder in use: leftover | HEAD moved: leftover |
| gh | 2 | words shown | its cap: not read | at the merge the state decides |

Direction of error: a wrong stop costs a second call; a wrong merge puts unaccepted or red work into main. So every "not read" goes to wait or stop. Adversarial inputs: a green run of an older commit (never asked for); the early moment, a `skipped` required check, a hold set during the wait, a branch rebased after its accept (bare commits), all in test 1; a note that merely quotes a task id (only the field `task` is read).

Residuals, said in the docstring: hand-made content inside a merge commit is under no accept (the CI row `landing` judges kept sides); main can move between the last look and the host's merge, and an administrator's merge is then perhaps let through one commit behind (the run on main is the net); a returned task whose branch has moved on or is deleted is not seen under another task's accepted head.

## 4. The other files

- **forge/tools/child.py**: nothing to change; `run_child` takes `err` since pull request 401 (L-739ZSB).
- **forge/mechanisms.json**, a new last row, one line:
`{"id": "forge/tools/to_main.py", "protects": "an accepted branch reaches main only at the exact commit whose checks are green; a commit under no accept is refused (records and the text of a merge commit are not judged), and so is a draft.", "origin": "every session wrote this script by hand; on 28.12.2026 one refused a green merge because it read an older poll.", "cost": "<n> nonblank lines (grep -c .); a wait of one CI run.", "pays": "the coordinator that lands a branch.", "detector": "calibration check K27: merges into main made past the tool; test_to_main.py for its stops.", "skip": "a merge by hand or by the host's button is not stopped; K27 counts it."}`
  In the row of `child.py`: `pays` "diagrams.py, codex_arm.py and to_main.py.", `skip` "none: its callers start a child by it alone.", its line count as measured.
- **forge/calibration.md**, a row after K26 (single backticks in the file):
`| K27 | none yet; kept because the row of forge/tools/to_main.py in forge/mechanisms.json relies on it | work reaches main past the command that asks for the accept and for the exact commit's green | weekly reading: ``git log origin/main --first-parent --since=<last reading> --format="%h %an %s"``, then the same with ``--grep="^landed-by: forge/tools/to_main.py"``; each line of the first that the second lacks is a landing past the tool: their count and share are written, and each needs a reason (a held pull request, records alone, the coordinator's own edits under no task, another host, the days before the tool); the own edits are counted by themselves, and a share that stays above a third goes to the Architect as a question on item 1 of the ruling; one with none is a finding; the line is typed text and proves no more (tool: none yet) |`
- **forge/rule-origins.md**, after the line of "K26": `- "K27" (case: L-709CWD; ruling of the Architect 28.12.2026)`.
- **forge/COORDINATOR.md**, Parallel writers, the bullet "In the same move as a merge": its tag becomes `(tools: to_main.py lands a branch and removes both; session_start removes a closed task's merged, clean one)`.
- **forge/docs/road.md**: "No program of the forge opens or merges it." becomes "`to_main.py`, run by the session, opens the pull request, waits for the checks of that very commit, merges it and removes the branch and its worktree; it stops when an accept is missing, a check is red or the pull request is a draft. A merge by hand is not prevented."
- **forge/docs/README.md**, What it does not do: "Open or merge a pull request." becomes "Merge a pull request by itself: a session runs `to_main.py` for accepted work."

**Who else reads the changed files.** `child.py`: `codex_arm.py`, `diagrams.py`, their tests: unchanged, the keyword has the old value. `mechanisms.json`: `size_ratchet.py` (a complete row for the new tool: given), `project.py`: unchanged. `calibration.md`: a person, weekly; `rule_cuts.py`: a row added is no cut; `calibration.py`: unchanged. `COORDINATOR.md`: `budgets.json` row `rules_coordinator` (ceiling 63187 bytes), about 40 bytes more. The two docs: `product_docs.py`: unchanged. The merge commits: `cardfacts.py` finds accepted work by its head in main, which `--merge` keeps and a squash would lose. The brief carried no readers list of the Lead's.

**Who else does the same.** Accept lines: `journal.py` alone writes them. A push or a merge: a person or a session by hand, or the host's page; not stopped, K27 counts it. A pull request's title and body: `worklist.py take` prints a `gh pr create` line for its own branches: unchanged, this tool refuses those by name. The worktree's removal: `session_start.py::remove_tree` runs the same git command, also without force, for a closed task whose branch is in the LOCAL main; not called here, since it carries the start hook's time budget and deletes the local branch too. It stays the net; both leave the verdict "clean" to git. `landing.py` only judges and is untouched.

## 5. Left out, and why

- A second try at anything: a red job, a merge call, main merged in (F3). Each is a decision.
- Commit statuses of the old kind and rule sets: a required name that is no check run is never found, the tool ends pending; a later row when a project has one.
- Merge queues, squash, rebase: the host's words and exit 3.
- Landing records alone (journal and work list): no accept exists; by hand, as today.
- The hand scripts' work inside the main checkout (moving local `main`, deleting equal untracked files): item 6 forbids it.
- A gate against merges by hand: item 8 asks for a detector.
- A project setting: nothing differs by project beyond what git and the host answer.

## 6. Forks (ruled by the Lead, 29.12.2026: (a) of each, until the critic or the owner says otherwise)

- **F1, which accepts a branch needs.** (a) Coverage, as in section 2: every commit that is not a record is under the head of a sound accept. Nothing is typed and a missing accept is seen; about 30 lines, and a small direct edit of the coordinator on a joined branch then needs an accept. (b) The caller names the tasks, each is checked: about 10 lines, a forgotten one is not seen. (c) As (a), bare commits only printed. Recommended (a). Changes: `accepts`, rows of test 1.
- **F2, what marks a pull request as held.** (a) Any draft; the tool opens its own ready for review. No new sign, and a hold can be set during the wait; costs one `gh pr ready` for a draft that a cloud session opened only to get its checks. (b) A label `held`, drafts made ready by the tool: a second sign to learn, and a hold set as a draft today would be run over. Recommended (a). Changes: step 1.5, `pr create`, three rows.
- **F3, main moved ahead under strict protection.** (a) Stop with the door "merge main in": each landing of a neighbour costs a call and 4 to 7 minutes of checks. (b) The tool merges origin/main in when git finds no conflict, pushes and waits on, at most twice: saves a turn, but the commit that lands was made after the accept, and item 4 gives that merge to the coordinator. Recommended (a) now, (b) when such stops prove frequent. Changes: steps 2 and 3, one test.
- **F4, main asks for no check, or that cannot be read.** (a) `all-green` of the forge's own workflow is waited for, and a line says so. (b) Refuse until the check is required. (a) works in a private repository of the free plan, where the setting does not hold (`forge/docs/checks.md`). Recommended (a). Changes: one function, a row of test 1.

Small choices closed by the designer: the name; `--wait` 1800, `POLL_S` 30; a dirty worktree does not stop the landing (uncommitted work was never accepted), it is left at the end and told there; the remote branch goes by `git push --delete` right after the merge, as the hand script does, so a first and a second call have one road; the local branch is an owed command; a crash is 3.

## 7. The ruling item by item, contradictions, trail

1 accept, coordinator only: the accepts, the refusal in a linked worktree. 2 one commit: step 3, `--match-head-commit`. 3 capped wait: `--wait`, exit 3, test 4. 4 never decides: no such flag, section 5, F2, F3. 5 ends: the exit table. 6 tidies its own: step 5, the owed lines. 7 measured first: done by the Lead on pull requests 398-400. 8 row and detector: section 4, K27.

Contradictions met: (1) the record and `land.sh` open a DRAFT, the ruling makes a draft the sign of a hold: F2. (2) Item 2 says "all ended in success"; the measurement shows the required name is needed too, and a skipped run that is not required would block for ever under the bare words: green joins both. (3) Item 1 says "whose task", a joined branch has five: F1. (4) Item 6 says the remote branch goes "through the merge"; gh's own flag for it may also touch the local branch (estimate), so it goes right after.

Not measured (this role has no shell and no web): the flags and refusals of `gh` above are the designer's knowledge, label `estimate`. For the Lead, reads only, before the dispatch; a different answer changes one line of section 2:
- `gh pr merge --help` (`--match-head-commit`, `--body-file`); `gh pr view 400 --json state,isDraft,headRefOid,mergeable,title`
- the check-runs call of step 3 on a landed head: 17 lines, one JSON object each
- `gh api repos/<repo>/branches/main/protection/enforce_admins`: `false` makes the residual about administrators real here
- for a joined merge M: `git rev-list --no-merges M^2 ^M^1` against the `head` fields of the accepts: how many commits F1 (a) would call bare
- `python -B forge/tools/size_ratchet.py`: the room under `rules_coordinator`; under 40 bytes, the Lead takes the `COORDINATOR.md` edit out of the dispatch.

The unknown (strict protection when main moves between green and the merge): the node does not rest on it; its measurement is the `pending:` line of the first landing that meets it, copied by the Lead into this file.

Trail, read: the ruling's section; `land.sh`, `merge.sh`; whole: `landing.py`, `cardfacts.py`, `child.py`, `ci.yml`, `calibration.md`, `siblings.md`, `TESTING.md`, `budgets.json`; in part: `journal.py`, `session_start.py` (tree_state, remove_tree, worktrees_text, git_run), `pre-push` (parse, run_ci: a deletion skips the ci step), `COORDINATOR.md`, `road.md`, `README.md`; by search: `dispatch.py` (RECORDS, READER_ROOTS), `ci.py`, `start_project.py`, `forge/start/ci.yml`; the record L-709CWD.
Searches: `pr merge|to_main|merge_method`, case-insensitive, outside logs, measure, specs, archive, factory: 1 hit, a quoted word in `forge/forge-words.yaml`, so no tool there merges and the name is free (control of the same shape: `run_child|import child|child\.py`, 11 lines in 6 files). `open or merge|opens or merges|merges it` over the pages: 2, both changed here. Blind spots: no built name seen for `child.py`; stale base: the main checkout may lag origin/main, the Lead cuts the worktree from the latter.

## 8. The Lead's reads of 29.12.2026 (gh 2.103.3)

- `gh pr merge` has `--match-head-commit`, `--merge`, `--body-file`; `gh pr view` and `gh pr list` give every field named in section 2, `mergeable` is UNKNOWN for a merged one.
- The check-runs call of step 3 on a landed head gives 17 lines, one JSON object each. `enforce_admins` is true in this repository.
- Coverage, F1 (a), read over the last 14 merges into main by the `head` of the accepts in the journal: 5 of 14 have no bare commit; 4 have accepts and 1, 1, 2 and 5 bare ones, made by the coordinator after the last accept (records not told apart in this count); 5 have no accept at all (the coordinator's own small branches and records), and land by hand under the ruling's item 1.
- `rules_coordinator` stands at 63071 of 63187 bytes: the edit of about 40 bytes fits.

## 9. The Lead on the plan review (29.12.2026)

Taken as written: N1, N2, N3, N4 (its door and the look at other drafts), N5, N6, N8, N10, the lease on the deletion, and what can go. N9's layout is the card's.
Not taken: one shared function for the worktree's removal (N7): the start hook's `remove_tree` runs under that hook's time budget and also deletes the local branch, which here is an owed command; both leave the verdict to git and both now pin `--untracked-files`.
Not taken: rewording the rule texts that order a draft pull request (N4): this tool opens its own ready, a draft made by hand meets the door.
The critic's question on the coordinator's own edits: no accept of them is possible, since no session certifies its own work, so they are landed by hand and K27 counts them; the share decides whether item 1 is asked again.
