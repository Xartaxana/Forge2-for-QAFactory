# Review t-11406ZSB: product-description.md, journal.md and the README diff of the forge's description

Reviewed head 369a79e31. Tried on a release built from it (1.0.0-alpha.1) and two projects started from that release: p1 for the journal, p2 for an invented program `adder` with a data file, a page, a local `origin` and the push hook on.

forge/docs/product-description.md: verdict: blocker -- two sentences are false by a run (F1, F2), and the answer to "does it update itself?" leaves out half of the agents' rules (F3) (failure_class: capability)
forge/docs/journal.md: verdict: blocker -- one sentence is false by a run (F4), one calls a rule what code holds (F5) (failure_class: capability)
forge/docs/README.md (its diff): verdict: fit_with_fixes -- all three links resolve; the new row says "once you ask" (F6)

The patch below answers F1 to F6.

## Verdict per edge

- edge 1, no false sentence: verdict: blocker -- F1, F2, F4, F6
- edge 2, rule or code: verdict: fit_with_fixes -- F5
- edge 3, a person of another project: verdict: fit -- no product name, no record id (control: the same search finds one in the skill); every link of the three pages resolves in p1
- edge 4, one name: verdict: fit -- the main words are used as on the other pages
- edge 5, the diagrams: verdict: fit -- each arrow walked below; the four diagrams of the three pages render, no syntax error
- edge 6, the honest answer both ways: verdict: blocker -- what code does not hold is told and true; the rules side has no sweep, and does not say that a false sentence gets fixed (F3)
- edge 7, refused and written all the same: verdict: fit -- every item reproduced; see F7 for what the mending of the program will make false
- (Q4) class completeness: the siblings of F1 and F2 on the same page (table row `changes`, the push bullet) walked, one more fixed
- (Q5) tests: n/a -- pages only
- (Q6) DUPLICATION AND CONSISTENCY: none found: the reject marks and the push checks are told on road.md too, in the same sense
- (Q7) CODE QUALITY, (Q12) one road: none found: the diff holds no code

probe: none -- a docs-only gate, no new behaviour

## Findings

F1, blocks. product-description.md, "tells which landed changes edited no page they owe". Input: a commit on mapped code, no page edited, message `docs: none -- inner`. `changes` counts it good and prints nothing (two such commits in p2, both good). Surface: what is a miss. Neighbours run: a page edited with no line (good), a line that names another page (miss), no line and no page (miss). The table row "counts landings that kept their page" has the same fault.

F2, blocks. product-description.md, "Other code under the listed code folders is printed as `not in the map`". Input: code named under `unpaged`. Printed: `no page owed: src/dev/ (1 landings): a helper`. Both kinds are uncounted.

F3, blocks. product-description.md, "Does it update itself?". The owner asked for both halves: code does not mend a stale sentence, and the agents have rules for that case. The section never says that what the critic and the readings find is fixed, and omits the sweep. The patch makes four bullets of it. Carriers: the product code lines of builder.md and critic.md, the skill C.2, C.4, C.7 and D, calibration row K24 ("each is fixed by the skill").

F4, blocks. journal.md, "it prints the earlier causes". Input: a task rejected once with `tooling`, then `dispatch.py new --task`. No `retry:` line is printed. After a further `spec` reject: `retry: 1 earlier reject(s) of this task (causes: spec)`; the tooling one stays unnamed.

F5, fix before merge. journal.md, "By rule the task is not reopened". Code holds it, as the same page says higher up: both a `dispatch` line and `dispatch.py new --task` for an accepted task exit 2, `accepted work is never reopened`.

F6, fix before merge. README.md, "pages that the session writes once you ask for them". For a product's first idea nobody asks: the session makes the overview after the yes to the goal document (skill B.2, idea-goal, step 6), as product-description.md says itself.

F7, no edit now; belongs to the commit that mends the program. journal.md, "But an `accept` or a `reject` that names a number never issued is written" is true today and false after the mending: that commit cuts it.

## The three defects of the program

1. Accept and reject for a number never issued: confirmed. `accept --task t-901` and `reject --task t-902` exit 0 and write. The harm goes further: after hand-made lines for t-901 to t-905 the number after t-1WSR was t-906WSR. This repository's journal holds 18 such rejects, all with a stray CR in the number, and 0 such accepts. Fix, in `journal.py::judge`, before `vet_reject(a, entries)`:

```python
    if a.event in CLOSING and st is None:
        raise Refused("%s was never prepared or dispatched: nothing to %s; nothing written" % (a.task, a.event))
```

   Tried on a clone: both are refused with exit 2; a task prepared and never launched can still be rejected. `test_token_tools.py` and `test_journal_dispatch.py`: 360 passed before, 4 failed and 356 passed after. The four are three rows of `test_journal_write` and `test_journal_concurrent_writers`, which accept a number never issued: their worlds need an issued task first. Known cost: a task issued in another clone cannot be closed here until its journal is pulled. Siblings, also written for a number never issued: `return`, `defect_found`, `escalated` (each run). They close nothing, but they move the next number too. Refusing them too is the Lead's to decide.

2. A second accept with no run: confirmed as behaviour, refuted as a hole. The first accept needed its run, and no launch can follow an accept, so nothing new goes unproved. After a reject the run is still required (exit 2 without it). A test row and a comment in `judge` hold it on purpose. This journal has 24 second accepts, 13 with no run, 12 of these on tasks of other roles than builder; at least seven say "correction", and by the page a correction is a new line. Smallest fix: none; a refusal would close that road.

3. `.gitignore` without `logs/journal/.lock`: confirmed. In p1, after the first `dispatch.py new`, `git status` lists `?? logs/journal/.lock` and `git check-ignore` exits 1. Here a tracked `logs/journal/.gitignore` hides it, and the release does not carry that file. Fix: one line `logs/journal/.lock` in the root `.gitignore`, above `# project lines`. Tried on a copy of the release: ignored. The tools' other lock files stand outside the checkout's files.

## Diagram arrows

- product-description.md: yes and no of the first choice (builder.md, product code line); critic owed or not (Acceptance rule); found, corrected, back to the first choice; a miss warned and the push went on (run); a stale block passed the push, and the block check exits 1 on it (run); no miss, then CI.
- journal.md: prepare, dispatch, return (runs); a failing command writes no line (line count unchanged) and the judgment comes again; a scout's accept with no command; reject, then the same number again, or closed. Each choice has both arrows.

## Spot-checks

- `docs_data: null`: all five commands print the quoted line and exit 0, given their required arguments.
- Samples of the table: each form reproduced in p2.
- First push to an empty remote: `WARN: docs: not judged: no base`, the push went on. Second push: the `miss:` block and a warning, exit 0. `ci.py --local`: `not run here: product-docs`.
- Accept: a file never committed passed, the line held the commit without it; another command than the task's was pointed out and accepted; the last 20 lines kept, a 500-character line cut.
- Rejects: a second plain one refused, `converging` written, a third `converging` refused, `escalating:` written, a plain one after `escalated` written with attempt 4.
- `defect_found` with no role and colon: refused. `--by builder`: written. The five commands of the last table print what it says.

replacement texts: F1 to F6 re-read in place, each with its case and one neighbour from the runs above; not re-read: none

not established: that the CI job itself goes red on GitHub (the command it runs exits 1 and 2 here; no Actions run was made); the hook's launch line in a live Claude Code session (its code read only).

## Trail

- Read whole: the two pages, the skill, `product_docs.py`, `journal.py`, `calibration.py`, road.md. In part: README.md, `pre-push`, `dispatch_line.py`, `retro.py`, `trim.py`, COORDINATOR.md, roles.md, session.md, idea-goal, calibration row K24.
- Runs, in the scratch folder t-11406ZSB-1: `forge_build.py build`, `start_project.py`, the journal and product_docs commands above, two pushes to a local bare repository, `mer.py` (`blocks 4 svgs 4 title ['OK'] syntax errors 0`).
- After the patch, in a clone: `product_docs.py blocks`: `blocks: 5 compared, 0 different`; `complete --data forge/forge-docs.json`: `named 30 of 72`, as before it; `git apply --check` against 369a79e31 passes.

## The patch

````diff
diff --git a/forge/docs/README.md b/forge/docs/README.md
index bcfcaf6f5..d175b6cb2 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -115,7 +115,7 @@ release outside this repository, spending, changes of host settings and a narrow
 | Tasks handed out, accepted and rejected | `logs/journal/` |
 | A snapshot, written before a long conversation is shortened to a summary | `logs/journal/snapshots/` |
 | Goal documents, specs, reviews | `forge/specs/`, by rule |
-| What your product does today | pages that the session writes once you ask for them: [the description of your product](product-description.md) |
+| What your product does today | by rule, pages that the agents write: [the description of your product](product-description.md) |
 | Past conversations | a folder `memory-archive` beside your checkout, outside git |
 
 A new answer that replaces an old one is a new record naming the old one, and the old one stays. Past conversations are kept once you make
diff --git a/forge/docs/journal.md b/forge/docs/journal.md
index 3de7ba275..b3d5bf484 100644
--- a/forge/docs/journal.md
+++ b/forge/docs/journal.md
@@ -75,8 +75,8 @@ it), `recon` (the looking up was wrong) or `tooling` (a tool failed). Tooling re
 Of what repeated rejects lead to, code holds this much. A counted reject stores its attempt number. Counting from
 the task's last accept or escalation, a second one is refused unless its note begins with a mark saying which case
 it is, and a third unless the note begins with `escalating:`. When `dispatch.py new --task` issues the task again,
-it prints the earlier causes. What happens next, such as a stronger model or a rewritten spec, is rule: see [the
-road](road.md).
+it prints the causes of the earlier counted rejects. What happens next, such as a stronger model or a rewritten spec,
+is rule: see [the road](road.md).
 
 ## A defect found after acceptance
 
@@ -86,8 +86,8 @@ It gets a line under the accepted task's number:
 python -B forge/tools/journal.py --session <session> --event defect_found --task <task> --note "builder: empty input crashes"
 ```
 
-The note begins with the role concerned and a colon. The old accept line stays. By rule the task is not reopened;
-the fix is new work.
+The note begins with the role concerned and a colon. The old accept line stays. The code refuses a new launch
+of the accepted task, so the fix is a new task.
 
 ## Looking for yourself
 
diff --git a/forge/docs/product-description.md b/forge/docs/product-description.md
index 6353fb54e..cc87606f6 100644
--- a/forge/docs/product-description.md
+++ b/forge/docs/product-description.md
@@ -16,12 +16,17 @@ What code does:
 
 - lists what the product has, the way the data file says;
 - compares each generated block of a page with its source, and writes it when someone runs `blocks --write`;
-- tells which landed changes edited no page they owe (a landing is a merge into `main`, or a commit made on it directly);
+- names the landed changes that neither edited a page the data file maps to their code nor said `docs: none` with a reason (a landing is a merge into `main`, or a commit made on it directly);
 - runs the block comparison in CI, as the job `product-docs`, and warns at a push about misses.
 
-What an agent does by rule, with no code holding it: writes the sentences, edits a page in the commit that changes the code, has a critic read it where one is owed, and reads the pages against the code weekly and before a release.
+What agents do by rule, with no code holding it:
 
-Code refuses no push, commit or task because a page was not edited, a `docs:` line is missing or a sentence is false. What goes red is the CI job: for example when a generated block differs from its source, or when the tool cannot judge it. The check before a push leaves this job out.
+- whoever changes the code edits the page in the same commit, when the page should say something else;
+- a critic, where one is owed, reads the page against the change, and a false sentence goes back to be corrected;
+- weekly and before a release, scouts read the pages against the code, and a sentence confirmed false is fixed;
+- when your word or a decision cancels something, a sweep looks for the texts that still say the old.
+
+Code refuses no push, commit or task because a page was not edited, a `docs:` line is missing or a sentence is false. Finding and fixing a stale sentence rests on the rules above. What goes red is the CI job: for example when a generated block differs from its source, or when the tool cannot judge it. The check before a push leaves this job out.
 
 ## How a change reaches a page
 
@@ -67,7 +72,7 @@ Each is `python -B forge/tools/product_docs.py <command>`. The outputs below are
 | `inventory` | lists each kind of thing the product has, and the texts the data file names | `commands: 2 items, 0 lines not read as items`, then `add` and `total` |
 | `blocks` | compares the generated blocks; `--write` rewrites the differing ones | `blocks: 1 compared, 0 different` |
 | `complete` | says which items the text of the pages, outside the blocks, names | `commands: named 1 of 2` and `unnamed: total` |
-| `changes --since <date or commit>` | counts landings that kept their page | `miss: <commit> add: round the sum: no page edited: docs/adding.md` and `changes: good 2 of 3` |
+| `changes --since <date or commit>` | counts the landings on mapped code and names the misses | `miss: <commit> add: round the sum: no page edited: docs/adding.md` and `changes: good 2 of 3` |
 | `readme` | builds a release's first page from the overview and your notes | `written: <path> (version 1.0)` |
 
 `changes` reads `origin/main` unless you give `--ref`. It exits 0 even when it prints misses, and `complete` exits 0 with items unnamed. `readme` also takes `--package`, `--notes`, `--out` and `--version`.
@@ -75,5 +80,5 @@ Each is `python -B forge/tools/product_docs.py <command>`. The outputs below are
 ## What it does not do
 
 - No program judges whether a sentence is true. A mapped page edited with no `docs:` line counts as good for `changes`.
-- `changes` judges the code the data file maps to a page. Other code under the listed code folders is printed as `not in the map` and not counted.
+- `changes` judges the code the data file maps to a page. Other code under the listed code folders is printed by folder and not counted.
 - The tool writes no sentences of its own about your product, no diagram and no data file.
````
