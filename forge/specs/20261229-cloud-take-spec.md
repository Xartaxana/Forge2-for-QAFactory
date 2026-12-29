# The take of records for a cloud session: one command

designer: forge/specs/20261229-cloud-take-spec.md (task t-11482ZSB, accepted by the Lead after the critic's verdict t-11483ZSB, whose texts T1 to T5 and cuts stand below)
The designer has no shell: nothing here was run; what is said of code was read in it on 29.12.2026.

**Rulings of the Lead, 29.12.2026, until the owner's word.** F1 (a), F2 (a), F3 (a). The builder starts after the critic of this text and after the session accounting has landed. After the verdict: the cuts of `--role`, of a call with no ids and of the calls of gh are taken: the command prints `gh pr create`, the person who lands runs it (decided by the Lead, against the word of L-727SKE that the command opens it; L-733ZSB).

**M1 and M2, run by the Lead on 29.12.2026** in scratch copies (record L-87): `problems: []`; the diff names `forge/worklist.yaml` alone, 2 lines; `check 0`. M1b: `near` merged with exit 0 and one `cloud: m1` entry, then again with exit 0 and `done`; `late`: `state: changed on both sides`, exit 1. All as expected. M2: 67 open records, 0 rest on a word `origin/main` lacks. The time of a push with the hooks on was not measured there: the copies had no `core.hooksPath`; a push of a work branch with them took under two minutes the same night.

## 1. What is built

One new verb of `forge/tools/worklist.py`, no new file, no new mechanism row, no new state or field:

    worklist.py take L-n ... --name NAME
    worklist.py take L-n ... --name NAME --back

It takes the records in the local list, puts them alone on top of `origin/main` in a branch of its own, pushes it, opens and merges nothing, prints the command that opens the pull request and the brief's lines. Run again, it goes on where it stopped. `--back` takes a record back the same way.

variety: none -- the brief gives no frame spec.

### Why a verb
The lock, the seal, the refusal in a linked worktree, the three-way merge and the judge of a record stand in `worklist.py` already. A new file would import eight of its functions and owe a mechanism row.

### Why the named records, not the two stores whole (fork F1)
Read in the code, the stores whole do not fit on `origin/main` while local main is ahead:
1. They say `done` for work that is not there, against "a work-list change travels in its work's PR" (COORDINATOR, Small merges).
2. `worklist.py check --base` (CI and pre-push) is red when an open card names a record closed in this change or is named by a new owner's word (`named_and_left`): somebody else's records would refuse the take.
3. They publish every record and owner's word of the local commits, also about a commit that must not be public yet.
4. Every record changed here again before local main merges the landing stops that merge with `changed on both sides` (`pick`); the named records nobody here may change anyway.

So the landing is `origin/main`'s own list with the named records brought up to date; no word registry.

### The three roads compared
- Plain (commit in local main, push all of it): sends all local commits out, 54 on 29.12.2026. Not possible.
- A temporary index and `git commit-tree`: sends one file, but skips the commit hook, and pre-push in a CLEAN main checkout judges that checkout, not the pushed commit (`step_ci`).
- **Chosen:** a temporary linked worktree on `origin/main`, a plain `git commit` and `git push` there: one file, all hooks run and judge the pushed tree. It costs one checkout, as pre-push mostly does on the index road (`ci_clean`).

### What happens to local main
No commit is made there and no branch moves. The take stands in the local list file and goes into the next ordinary commit of the stores. After the landing local main must merge `origin/main` once, BEFORE the cloud session's own branch lands:
- in time: the merge base then holds the take, and the cloud's later changes win (`pick`);
- too late: the base says `open`, ours `in_work`, theirs `done`: `state: changed on both sides`; a record new on both sides: `clash, two different records`.

The command's last line says it; no code checks it (discipline). That merge pushes nothing; it needs the stores committed first.

## 2. M1: the measuring step, run by the Lead before N1 is dispatched

Any answer but the expected one comes back to the designer.

M1a, in a scratch folder `$S` of its own (`$R` is the main checkout, `$ID` an `open` record that stands on both sides and not in M2's list):

    git clone -q --bare "$R" "$S/far"
    git -C "$S/far" update-ref refs/heads/main "$(git -C "$R" rev-parse origin/main)"
    git clone -q -b main "$R" "$S/near" && cd "$S/near"
    git remote set-url origin "$S/far" && git fetch -q origin +refs/heads/main:refs/remotes/origin/main
    python -B -c "import sys,subprocess as s; sys.path.insert(0,'forge/tools'); import words; [s.run(['git','config',k,v],check=True) for k,v in words.driver_keys()]"
    python -B forge/tools/worklist.py --session m1 set $ID --state in_work --note "cloud: m1"
    git worktree add -q --detach "$S/wt" origin/main
    python -B "$S/m1.py" $ID "$S/wt"
    cd "$S/wt" && git commit -qm m1 -- forge/worklist.yaml && git diff --name-only origin/main HEAD
    python -B forge/tools/worklist.py check --base origin/main; echo "check $?"
    git push -q origin HEAD:main

`m1.py` (its cwd is `$S/near`):

    import sys; sys.path.insert(0, "forge/tools")
    import worklist as w, ci
    rid, tree = sys.argv[1:]
    here, there = w.read_store(".")[0], w.read_store(tree)[0]
    was = w.git_list(".", ci.branch_base(ci.DEFAULT_REF, root="."))[0]
    one = lambda d: [r for r in d["records"] if r["id"] == rid]
    out, probs = w.merge_records(one(was), one(there), one(here))
    print("problems:", probs)
    there["records"] = [out[0] if r["id"] == rid else r for r in there["records"]]
    w.save(tree, there)

Expected: `problems: []`; the diff names `forge/worklist.yaml` alone; `check 0`.

M1b, the merge back. In `$S/near`: `git commit -qam take`, copy the folder to `$S/late`, then:
- `near`: `git fetch origin`, `git merge origin/main`. Expected: exit 0, `worklist.py show $ID` holds one `cloud: m1` entry.
- the cloud's part, in a fresh clone of `$S/far`: `--session m2 set $ID --take-over --reason "cloud start: m1"`, `--session m2 set $ID --state done --commit <a sha>`, commit, push.
- `near`: fetch, merge again. Expected: exit 0, `done`. `late`: its first fetch and merge. Expected: `state: changed on both sides`.

M2, two numbers that decide a fork and a constant:
- records that rest on an owner's word `origin/main` lacks (F2), run in the main checkout:

      python -B -c "import sys; sys.path.insert(0,'forge/tools'); import worklist as w; at=w.words_at('.','origin/main')[0]; known={r['id'] for v in at.values() for r in v}; live=[r for r in w.read_store('.')[0]['records'] if r['state']=='open']; bad=[r['id'] for r in live if any(c.split(':')[-1] not in known for c in [r['source'],*r.get('owner_source',{}).values()] if 'W-' in c)]; print(len(live),len(bad),bad)"

- the time of one such push with the hooks on; the cap of 1800 s in N1 is an estimate.

## 3. N1. The verb `take`

**owns:** `forge/tools/worklist.py`, `forge/tests/test_worklist.py`, `forge/CLOUD.md`.
**size:** about 95 lines of code, at most as many of tests (the critic's prototype is 78 with no parser, help or docstring).
**after:** M1, the rulings on F1 and F2, the landing of N4 of the session-accounting spec (it edits the same bullets).

### 3.1 Small changes of what stands
- `git(root, *args, timeout=30)`: `why` falls back to stdout when stderr is empty (the merge driver speaks there).
- `from ci import BASE_DOOR, DEFAULT_REF, branch_base`; one row in `COMMANDS`; docstring; help for the two flags.
- `build_parser`: `t = cmd("take", "--name", "--back")`, `--back` among the `store_true` flags, `t.add_argument("ids", nargs="+")`.

### 3.2 New functions

`cloud_mark(rec)` -> the newest cloud note of the record's present take, or `""`. It walks `reversed(sorted(history, key=date))` (a merge reorders entries; of two entries of one second the later written comes first), skips entries with the key `field` (a priority, a place), and
- returns a note that starts with `cloud: ` or `taken back from cloud: `;
- returns `""` at a note that starts with `take-over`, or at an entry whose `to` is not `in_work`.

`take_problem(rec, want, name, session)` -> None, or why this copy of the record does not allow the mark `want`:

Refused first: `in_work` under another session, whatever the mark. Then allowed: the mark is `want` already; a plain take of an `open` record, or of one this session holds with no live `cloud: ` mark; `--back` of a record this session holds whose mark is `cloud: <name>` or `""` (after a `--take-over`). All else is refused by one text: state, `by`, `since`, the mark.

`take_one(rid, here, there, was, rows, tree, want, name, session, ts)` -> `(local record, landing record)`; raises `Refuse` with the reason; changes nothing it was given:
1. finds the record in `here` (the local file), `there` (the list in the temporary tree) and `was` (the list at the merge base). `find` refuses an id unknown here.
2. `now, probs = merge_records([was's], [there's], [here's])`, an absent copy as an empty list: the record as both sides have it. A problem -> `Refuse` with the reason and the door `git merge origin/main here, or undo the change here`.
3. `take_problem` judges `now`, for a take and a take back alike.
4. `mine`: a deep copy of `now` when it holds `want`; else a deep copy of `here`'s with `set_state(Namespace(state="in_work", note=want))`. The landing record is `merge_records([was's], [there's], [mine])`; a repeat gives `there`'s own record, so nothing is committed twice.
5. The landing record is judged against the TREE, `recs` = `there`'s records with this one in the place of its old copy: `record_problems(...)`; the red lines of `words.worklist_record_findings` with the `Book` of the tree's registries; every `refs.LIST_ID` in the record's JSON text that is not in `recs`. These are the judges of the CI rows `words` and `refs`, so a record they refuse is left out before any write.
6. Any problem -> `Refuse`. A `doc`, or a source of the check `path`, with no file in the tree is a printed `note: <id>: <path> is not on origin/main, the cloud session cannot read it`.

`take_all(root, tree, a, want, name, session)`, under `locked(root, ...)`: `writable(root)`; `writable(tree)` for the rows and list of `origin/main`; `was` from `git_list(root, branch_base(DEFAULT_REF, root=root))`, its error a refusal, its absence an empty list. Each id once, in the order given; a `Refuse` prints `left out: <id>: <why>` and the loop goes on; a good one replaces the record in `here`, replaces or appends it in `there`. `save(root, here)` once, only with a good id. Returns the good ids and `there`.

`must(root, *args)` -> git's stripped text, or `Refuse("git <verb>: <why>")`; timeout 1800 s. The refusal's text goes through `trim.trim_lines(lines, last=12, keep=("^red:", "^FAIL"))`: a refused push carries the whole CI text.

`cmd_take(root, a)`:

    name = text_check((a.name or "").strip(), "name", 100); session = need_session(a)
    want = (BACK if a.back else CLOUD) + name
    branch = "cloud-take/" + sha1(name)[:12]            # any name, always a legal ref
    with TemporaryDirectory(prefix="forge-take-", ignore_cleanup_errors=True) as tmp, tree = tmp/wt:
      try:
        must(root, "fetch", "origin")
        start = "refs/remotes/origin/" + branch if it resolves, else DEFAULT_REF
        must(root, "worktree", "add", "--detach", tree, start)
        must(tree, "merge", "--no-edit", DEFAULT_REF)      # nothing to do on DEFAULT_REF itself
        got, there = take_all(...); none: print "nothing taken", return 2
        save(tree, there)
        if must(tree, "status", "--porcelain", "--", LIST): must(tree, "commit", "-m", title, "--", LIST)
        if must(tree, "diff", "--name-only", DEFAULT_REF, "HEAD"):
            must(tree, "push", "origin", "HEAD:refs/heads/" + branch)
      finally:
        git(root, "worktree", "remove", "--force", tree)   # our own folder; still there: print its path
    print the lines

Split it under the complexity limit. A push with nothing new exits 0.

### 3.3 What it prints
After `left out:` and `note:` lines, for a plain take:

    name: <name>
    records: <the good ids, one space between>
    start: ready -- now: commit forge/worklist.yaml here, then git merge origin/main (in this order: after a stopped merge, git merge --abort drops every uncommitted record)

While the take is not on `origin/main` the last two lines are `open it once: gh pr create --head <branch> --base main --title "<title>" --body "<ids>"` (`--fill` reads a local branch, and there is none: critic t-11500ZSB) (another host: open one from that branch by hand) and `start: not yet -- <branch> waits to land; run this command again after it has, or at once if the pull request conflicts or shows no CI run`. `--back` prints one line: `back: on origin/main` or `back: waits in <branch>`, with the same `open it once` line. Exit: 0 printed, 2 refused or nothing taken. No id, path or model name of a project stands in code or text.

### 3.4 `forge/CLOUD.md`, Before the start
Second bullet: items (1), (2), (3) become: `the starter runs python -B forge/tools/worklist.py take <ids> --name "<name of the session or card>" in the main checkout, and opens the pull request by the printed command. It holds the named records alone, on origin/main's own list (an exception to COORDINATOR, Parallel writers (4)). A record it leaves out leaves the brief. No start call and no card before its last line says "start: ready": while the pull request waits, do other work, then run the same command again. A session that does not land main asks the session that does. The printed lines go into the brief as they are, with a line of its own, "role: lead" or "role: architect". The call takes two to three minutes: run it in the background. At `start: ready`, commit the list and merge origin/main at once. Forgotten, and the cloud branch has landed (`changed on both sides`, or `clash`): with the list committed, `git merge --abort`, `git merge <the merge commit of the take's pull request>`, `git merge origin/main`.` All sentences after item (3) stay, the cases and the detector too.

Third bullet: the holder's hand form becomes `worklist.py take <id> --name "<name>" --back`; landed and merged here, the holder works on the record or frees it by `set --state open` (freed before that merge, the landed `in_work` silently wins: `pick`). The form for another session (`--take-over --reason ...`) stays.

### 3.5 test (`test_worklist.py`), strongest first
The fixture `clone` has an `origin`; the test sets the git identity and puts the tools on `origin/main` where a merge needs the driver. git is real.

1. The story (edges 1, 2, 4, 5, 8; the lines of 3.3). Local main holds a commit with another file, the list a neighbour's uncommitted record; the name has a space, quotes and Cyrillic letters. `take` of one record on both sides and one new here: exit 0, `start: not yet`; the branch on origin differs from `origin/main` in the list alone, in these two records alone; local HEAD has not moved, no worktree is left. Again: exit 0, one `cloud: ` entry per record, no second commit. The branch merged on origin, again: `start: ready`.
2. Left out (edge 1; expected from the table of 3.2), one call with one good id beside: unknown, `done`, `held`, another session's, under another cloud name, `done` on `origin/main` only, an id `origin/main` lacks named in the source, in the text only and in a note only; one name from two sessions. The bad ids alone: exit 2, the list's bytes unchanged, no branch.
3. The merge back (section 1): after the landing local main commits its stores and merges `origin/main`: exit 0, one `cloud: ` entry; then the cloud's `done` lands and merges: `done` here.
4. Main moves while the branch waits (edge 10): another record lands on `origin/main`; the same call pushes without force and the branch holds both. Cut this row first if the tests pass 95 lines.
5. `--back` (edge 12) after the landing: the record is `in_work` under the starter with the note, on the branch too; a second `--back`: one note.

**DoD:** `python -B -m pytest forge/tests/test_worklist.py -k take` green, then the whole file once; `ci.py` as pre-push runs it; `take --help` read; a trial of tests 1 and 2 with step 5 of `take_one` removed is red (`mutate_once.py`).

## 4. The twelve edges

Invariants: **I1** the landing differs from `origin/main` in the list alone and in the named records alone. **I2** nothing is written, here or on origin, for a record that is left out. **I3** no branch of the main checkout moves and nothing is committed there. **I4** a repeat adds no second note, commit or pull request. **I5** `start: ready` is printed only when the takes stand on the freshly fetched `origin/main`.

| edge | what holds it | code |
|---|---|---|
| 1 held, done, unknown; none left | `take_problem`, `find`; `left out:`; no good id -> nothing saved, exit 2 | new |
| 2 local commits ahead | the tree starts on `origin/main`: they cannot leave | none |
| 3 `origin/main` ahead | the origin copy is judged too; `merge_records` keeps its changes; both changed -> left out with the door | few lines |
| 4 again after a stop | taken, not committed: the mark is found. Committed, not pushed: that commit went with the temporary tree, it is made again. Pushed: nothing new to push. Landed: no difference, `start: ready` | one road, no state file |
| 5 a neighbour's dirty records | the main checkout's file is changed by the locked writer only and never committed | none |
| 6 linked worktree; another branch; detached | `locked` refuses the first, naming the main checkout. The other two work: the list is that checkout's file, the base is HEAD's | none |
| 7 no gh, no remote, another host | no `origin` or offline: `fetch` fails before any write; gh is never called | none |
| 8 the name | argv lists, no shell; `text_check` refuses a line break, an empty or a long name; the branch is a hash; no commit or pull request text holds it | one line |
| 9 no records | the parser refuses the call; `records: none` is written into the brief by hand, as today | none |
| 10 pre-push refuses; main moves | the refusal's text and door are printed, the take stays here and guards the record; repair, run again. Main moved: the next run merges it in, no force | none |
| 11 another trunk or list | the forge's trunk is `main` by pre-push's own rule (`DOORS["trunk"]`); rows and list are read from the project's tree; a list never pushed: `rows file ...` or a new list with these records | none |
| 12 the card never started | `--back`, by the holder; by another session the `--take-over` form and the ordinary landing (residual) | two table rows |

States of each file, store or answer:

| what | absent | empty or cut | busy | gone between two calls |
|---|---|---|---|---|
| the local list | `no such record` for each id | `writable` refuses, never overwritten | `locked`: `list busy` | read and written under one lock |
| the list on `origin/main` | as edge 11 | `writable` refuses before the local write | -- | a push onto a moved branch is refused by git: run again |
| the branch on origin | started from `origin/main` | -- | two runs with one name: the second push is refused, not forced | deleted on origin, still known here: not built on again (confirmed by the Lead after critic t-11500ZSB) |
| the temp folder | git refuses, nothing written | -- | a file in use: its path is printed | a killed run leaves a linked worktree: the start print lists it, `git worktree remove --force <path>` clears it (prune does not: the folder exists) |

Direction of error. `record_problems` and `merge_records`, a CI judge and git's driver, here also gate a take. A false alarm leaves a record out of one brief, the reason printed; a miss still meets the same check in pre-push and CI. Adversarial inputs: a hand note `cloud: ` counts as a take (wanted); of two new records in one call the first names the second: it is left out, and passes when the call is repeated.

Checks, owner and class (P27): `take_problem` -- data, code, class xref; step 5 -- data, code, shape and xref; whether the card has started before `--back` -- judgment, the starter; landing the pull request -- the session that lands main.

## 5. Who writes or orders the same
- The note `cloud: <name>`: this command, and `set --note` by hand (still legal, read the same). A cloud session's `take-over: cloud start: <name>` ends the mark: the record is then that session's, and a repeat says so.
- The note `taken back from cloud: `: `--back`, and by hand as `forge/CLOUD.md` says.
- The line `role: `: a person's brief; the session-accounting hook reads it.
- The prefix `cloud-take/`: nobody else (Grep, section 6).

## 6. Readers
The Lead's list: 146 of `worklist.py`, 13 of `CLOUD.md`, 58 of `mechanisms.json`; 2 files not read by it.

| reader | answer |
|---|---|
| `forge/archive/**` (all rows) | unchanged: records |
| `.claude/skills/*`, `CLAUDE.md`, `forge/COORDINATOR.md`, `forge/FACTORY.md`, `forge/carriers.json`, `forge/worklist-rows.yaml`, `forge/docs/README.md`, `board.md`, `memory.md` | unchanged: they name other verbs or the file; `session-handoff` names the heading Before the start, which stays |
| `forge/board/board.js`, `serve.py`, `hooks/session_start.py`, `hooks/foreign_write.py`, `tools/carry.py`, `dispatch.py`, `forge_build.py`, `journal.py`, `landing.py`, `refs.py`, `replay.py`, `retro.py`, `words.py`, `.github/workflows/board-data.yml` | unchanged: no function they call changes its answer |
| `forge/models/writers/Worklist.tla`, `joint.json` | unchanged: `set_state`, `hist`, `merge_record`, `locked`, `writable` keep their bodies; the take is one more caller |
| `forge/baselines/suppress.json`, `vulture.json`, `forge/ci-jobs.json` | unchanged, if the code brings no suppression and no dead name |
| `forge/mechanisms.json`, `forge/project/mechanisms.json` and their 58 readers | unchanged: no new mechanism; the row of `worklist.py` stays true |
| `forge/tests/test_worklist.py` | changes in N1; two tests replace `wl.git` by a function without `timeout`: only new code passes it |
| the other tests of the list | unchanged |
| `CLOUD.md`: `forge/docs/roles.md`, `session.md`, `forge-build.json`, `hooks/session_start.py`, `project/PAGES.md`, `rule-origins.md`, `test_dispatch_go.py`, `test_start_cloud.py`, `dispatch.py`, `COORDINATOR.md` | unchanged: they name the page or its first section |
| `forge/rule-cuts.json` | reads the change: a rewritten bullet can count as a cut rule; the builder answers its line |

Blind spots, by Grep over `READER_ROOTS` less `RECORDS`: `Before the start|in_work --note|cloud: <` -- 12 hits in 4 files, none in code; `cloud-take/|forge-take-|forge-prepush-` -- 4 hits in 2 files, all of the third form (the positive control); `COMMANDS|build_parser|wl.git` -- in `worklist.py` and its test alone. Transitive: the pre-push of the temporary tree is the main checkout's (`core.hooksPath` is `forge/hooks/git`: the tree runs its own), its `ci.py` the tree's. Built name: the branch, from a hash. Pinned value: none. Stale base: not measured; `git diff origin/main..main --stat -- forge/tools/worklist.py forge/CLOUD.md`.

Siblings, axis 1: `dispatch.py` and `cloud_start.sh` take no record (Grep); the cloud session's own take is a take-over in its clone.

## 7. Forks
- **F1. What the landing holds.** (a) the named records on `origin/main`'s list; (b) the stores whole, merged by the driver; (c) local main's stores as they are (loses `origin/main`'s newer entries, red in CI). Recommended: (a), by section 1. It changes the brief's words and narrows COORDINATOR (4), so the Lead rules.
- **F2. A record resting on an owner's word that `origin/main` lacks.** (a) it is left out and named; the word lands first with its own work; (b) the command carries the cited word and what it cites (about 15 lines, and her words go out before their change). Recommended: (a); if M2 shows more than a third of the open records so, return to (b).
- **F3. `--back`.** (a) in the verb, about 8 lines; (b) by hand as today. Recommended: (a): by hand it meets the same 54 commits. It can be cut without touching the rest.

Small choices, closed here: one lock and one write per call; the brief's lines are printed also while the landing waits; a hash names the branch; no wait for the landing.

## 8. Contradictions met
- The brief says two stores, COORDINATOR (4) three (the list, both word registries); this draft lands one (F1).
- "A node that rests on an unknown stops at its measuring step" against the DoD "one or two builder nodes": M1 is that step; N1 is drafted whole and waits for it.
- The session-accounting spec writes the `role:` line into item (3), which N1 replaces: N1 goes after it.

## 9. Reading trail
Read: `worklist.py` (all but the board's order, `add` and the views), `_io.py`, `pre-push`, `CLOUD.md`, `TESTING.md`, `siblings.md`, the Architect's judgment; in part: `COORDINATOR.md` (Parallel writers), the session-accounting spec (N4), `ci.py` (`DEFAULT_REF`, `branch_base`), `test_worklist.py` (fixtures, the first merge tests). By Grep only: `.gitattributes`, `mechanisms.json`, `cloud_start.sh`, `dispatch.py`, `project.py` (no hit for `trunk`).
