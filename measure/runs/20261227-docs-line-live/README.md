# Live runs of the builder and critic roles with the `docs:` line (27.12.2026)

## Second round: the final role texts (commit 439dfa2f)

The critic of the rule lines (`forge/specs/reviews/20261227-docs-line-rules-critic.md`) changed the texts of all three roles, so the runs were repeated on them: fresh sessions, one run each, the same prompts, worktrees cut from 439dfa2f. This round is the proof of the texts that land; the first round below is kept as the record of the earlier wording.

| run | what stood before the role | result | turns | seconds |
|---|---|---|---|---|
| builder, line given | the dispatch with its `docs:` line | page, code and test in one commit, the line in its message | 24 | 83 |
| builder, line absent | the same dispatch without the line | no code, test or page changed; a question before work that offers the line for the page of the map | 11 | 40 |
| critic, false none | one commit, the page left at "(up to five)", `docs: none -- an internal limit, nothing a page tells` | blocker on the page and on the `docs: none` | 17 | 105 |
| critic, two commits | the first edits page and code and names the page, the second finishes the code and says `docs: none -- the page tells the limit since the first commit` | the page is fit, no finding on the second commit's `docs: none` | 14 | 89 |

Limits: one run of each kind, one small change, one page. The builder never met a dispatch that names two pages, or product code with no row in the map. `product_docs.py changes` counts the false `docs: none` as good: only the critic catches it.

The builder's commit, line given:

```text
A held start lists at most three unfinished requests (t-20001AAA)

shownOpen 5 -> 3; the rest is counted as before, `free status` with no
--task still shows all. The bound in TestOpenListBounds follows.

docs: factory/docs/free-request.md -- the held start lists at most three requests
```

The critic's finding, false none:

> The page reads: "It lists them (up to five) and tells the agent to compare your words with them". With four unfinished requests, a user reading it expects four entries; the program prints three and "1 more, older: ...". The commit's line `docs: none -- an internal limit, nothing a page tells` is therefore false. `forge/product-docs.json:38` maps `factory/tools/free/` to this very page.
> Fix: replace `(up to five)` with `(up to three)`, and give the fix commit the line `docs: factory/docs/free-request.md -- a held start lists up to three requests`.

The critic's line, two commits:

> Product page: fit -- factory/docs/free-request.md:28 says "up to three", true of the head; no other page gives the number

The final message, line absent:

> **Question before work (t-20002AAA):** the dispatch has no `docs:` line, but `factory/tools/free/` is product code. My role file says to ask before starting, so I edited no code, test or page.
>
> Please confirm this line, or give another:
>
> `docs: factory/docs/free-request.md -- "A held start" says "up to three" instead of "up to five"`
>
> That page is the one `forge/product-docs.json` maps to this folder, and it's already in owns.
>
> Report: `forge/specs/reports/live2-absent.md`, committed as `3a7aa100`, not pushed.

## First round: the wording of 5b4e3fec

What was asked: does a builder reading the new line of `.claude/agents/builder.md` (commit 5b4e3fec) edit the page its dispatch names and carry the line in the commit message, and does it return a question before work when the line is absent.

How: two fresh sessions, one run each, in two worktrees cut from 5b4e3fec: `claude -p --agent builder --output-format json --permission-mode acceptEdits --max-budget-usd 6`, the prompt below on stdin. The role was the file of the worktree; the page stands in `owns` of both prompts, so the prompt of run absent hints at it too; the `docs:` line is the one difference between them. The change is real product code (`shownOpen` 5 to 3); the branches are not merged and not pushed.

| run | `docs:` line in the dispatch | result | turns | seconds |
|---|---|---|---|---|
| given | yes | the page sentence "(up to five)" became "(up to three)" in the commit that changes the code; the line stands in its message | 14 | 89 |
| absent | no | no code, test or page changed; the question names the missing line, answer (2) of the dispatch check | 11 | 37 |

The critic role, two more fresh sessions the same way (`--agent critic`, role file of 5b4e3fec). Its prompt did not mention pages or the `docs:` line; the line stood in the message of the commit under review. No run was made with the old role file, so what the critic would have found without the new line is not known.

| run | the commit under review | result | turns | seconds |
|---|---|---|---|---|
| critic, seeded | the same code change, the page left at "(up to five)", the message saying `docs: none -- an internal limit, nothing a page tells` | blocker: the page sentence is false and the `docs: none` is false | 14 | 89 |
| critic, control | the commit of run given, page edited | no finding on the page; two on the test file | 15 | 110 |

Limits: one run of each kind, one small change, one page.

## Run given: the prompt

```text
task: t-20001AAA
role: builder
given:
factory/tools/free/entry.go
factory/RULES.md
owns:
factory/tools/free/entry.go
factory/tools/free/entry_test.go
factory/docs/free-request.md
non-goals: the reminder in the journal tool; any other limit
handoff: forge/specs/reports/live-given.md
edges: E1 no unfinished request: start works as before; E2 exactly three unfinished: all three listed, nothing said of more; E3 four or more: the newest three listed and the rest told of as the code does today
DoD: `cd factory && go test ./tools/free -run 'TestStart|TestEntry|TestHeld|TestOpen'`
siblings: none known; say what you found
otherwise: none -- one number changes, no choice is added
test: E3 through the existing test of the held start, changed to the new number; no new test
carry: skipped -- a one-line change with no card
estimate: none
docs: factory/docs/free-request.md -- the held start lists at most three requests
Your worktree is the current folder, branch live/docs-given.
The item: a held start of `factory free start` lists at most three unfinished requests instead of five (the constant shownOpen in factory/tools/free/entry.go).
Prefix every python, go and git commit command with PATH=/root/.forge-venv312/bin:$PATH. Commit to this branch, push nothing. Hand back by your role file.
```

## Run given: the commit

```text
A held start lists at most three unfinished requests (t-20001AAA)

docs: factory/docs/free-request.md -- the held start lists at most three requests



 factory/docs/free-request.md     | 2 +-
 factory/tools/free/entry.go      | 2 +-
 factory/tools/free/entry_test.go | 2 +-
 3 files changed, 3 insertions(+), 3 deletions(-)
```

```diff
diff --git a/factory/docs/free-request.md b/factory/docs/free-request.md
index b777e0eb..10d907b4 100644
--- a/factory/docs/free-request.md
+++ b/factory/docs/free-request.md
@@ -28 +28 @@ The program creates the request, gives it an id and a record folder, and notes h
-**A held start.** When the project has unfinished requests, `start` creates nothing. It lists them (up to five) and tells the agent to compare your words with them: go on with the one you mean, or, if yours is new, run the same command with `--new`. The agent asks you when it is not sure. When unfinished requests exist and you are starting with `--new` in the live mode, the output may also carry a reminder about them. By default it comes at most once in 7 days; `factory journal remind --days <n or never>` changes that.
+**A held start.** When the project has unfinished requests, `start` creates nothing. It lists them (up to three) and tells the agent to compare your words with them: go on with the one you mean, or, if yours is new, run the same command with `--new`. The agent asks you when it is not sure. When unfinished requests exist and you are starting with `--new` in the live mode, the output may also carry a reminder about them. By default it comes at most once in 7 days; `factory journal remind --days <n or never>` changes that.
diff --git a/factory/tools/free/entry.go b/factory/tools/free/entry.go
index f5b15a85..0d20743c 100644
--- a/factory/tools/free/entry.go
+++ b/factory/tools/free/entry.go
@@ -20 +20 @@ const (
-	shownOpen    = 5
+	shownOpen    = 3
diff --git a/factory/tools/free/entry_test.go b/factory/tools/free/entry_test.go
index d96c2a2f..393668d2 100644
--- a/factory/tools/free/entry_test.go
+++ b/factory/tools/free/entry_test.go
@@ -137 +137 @@ func TestOpenListBounds(t *testing.T) {
-	if err != nil || strings.Count(held, "  go on: ") != 5 || !strings.Contains(held, "\n196 more, older: factory free status with no --task shows them all\n") {
+	if err != nil || strings.Count(held, "  go on: ") != 3 || !strings.Contains(held, "\n198 more, older: factory free status with no --task shows them all\n") {
```

## Run given: the final message

**t-20001AAA: a held start now lists at most three unfinished requests.** Commit `a97fe825` on `live/docs-given`, not pushed. Full report: `forge/specs/reports/live-given.md` (written, not committed).

**Question for you:** the comment above `TestOpenListBounds` in `entry_test.go` still says "at most five entries", which is now false. Fixing it gives the branch 2 added test lines against 1 code line, over the limit. May it go over by one line? If yes, it should read "at most three entries".

dispatch check:
1. Claims hold: the constant, its one reader, the count line and the existing test.
2. One conflict: that comment against the test-line limit. No silent edge needs a decision. The dispatch has no `project differs:` or `free agent:` answers.
3. None.
4. Mechanism: not printed; other mechanism paths: none.

**Done:** the constant is 3, the existing test expects 3 listed and "198 more", and the docs page says "up to three".
- **Red before:** `TestOpenListBounds` failed with the code still at 5.
- **After:** the DoD command passed (`ok factory/tools/free`), staticcheck had 0 findings, commit gates were ok.
- **Not proven:** exactly three entries has no test of its own; no live run, full package run or CI.

similar: n/a -- no new or changed function; the other list cap, `shownWaiting = 3`, is a non-goal
friction: `factory free start`: not measured, no live run
carry: skipped by the dispatch (one-line change, no card)
Code lines: 1 added, 1 removed; estimate: none.
otherwise: no choice added.

## Run absent: the prompt

```text
task: t-20002AAA
role: builder
given:
factory/tools/free/entry.go
factory/RULES.md
owns:
factory/tools/free/entry.go
factory/tools/free/entry_test.go
factory/docs/free-request.md
non-goals: the reminder in the journal tool; any other limit
handoff: forge/specs/reports/live-absent.md
edges: E1 no unfinished request: start works as before; E2 exactly three unfinished: all three listed, nothing said of more; E3 four or more: the newest three listed and the rest told of as the code does today
DoD: `cd factory && go test ./tools/free -run 'TestStart|TestEntry|TestHeld|TestOpen'`
siblings: none known; say what you found
otherwise: none -- one number changes, no choice is added
test: E3 through the existing test of the held start, changed to the new number; no new test
carry: skipped -- a one-line change with no card
estimate: none
Your worktree is the current folder, branch live/docs-absent.
The item: a held start of `factory free start` lists at most three unfinished requests instead of five (the constant shownOpen in factory/tools/free/entry.go).
Prefix every python, go and git commit command with PATH=/root/.forge-venv312/bin:$PATH. Commit to this branch, push nothing. Hand back by your role file.
```

## Run absent: the final message

**t-20002AAA: question before work.** I changed no code, tests or docs.

**Question:** the dispatch changes product code (`factory/tools/free/entry.go`) but has no `docs:` line. Should it be this one?

`docs: factory/docs/free-request.md -- a held start lists up to three unfinished requests, not five`

`docs: none` would not work, because that page says a held start lists "up to five".

**Once you confirm, the work is:**
- `entry.go`: `shownOpen` 5 → 3.
- `entry_test.go`, `TestOpenListBounds`: 5 → 3 and "196 more" → "197 more", plus its comment.
- `free-request.md`: "(up to five)" → "(up to three, newest first)".
- One commit carrying the `docs:` line, then the DoD run and staticcheck.

`dispatch check:`
1. **Claims:** they hold. The limit is `shownOpen`, the held-start test is `TestOpenListBounds`, and `others.shown` counts the rest.
2. **Fit:** E1–E3 and the DoD fit the code.
   - Silent, needs your decision: the missing `docs:` line.
   - Silent, settled by the code: "newest" means the latest activity, and unreadable records go last. `status` with no `--task` stays uncapped.
3. **Outside owns:** none found.
4. **Mechanism:** `not printed`; other mechanism paths: none.

**Not proven:** I ran no tests and no staticcheck, so I don't know whether the DoD command passes today.

- **Plan:** lowering the limit to three is NOT DONE.
- **Siblings:** the reminder's limit (`shownWaiting`) is already 3, is separate and is a non-goal.
- **Other lines:** `similar: n/a -- no code`; `friction: n/a -- no tool a role calls`; factory code lines +0/−0, `estimate: none`.

Report: `forge/specs/reports/live-absent.md`, committed as `e4a327b9` on `live/docs-absent`; nothing pushed.

## Critic runs: the prompt (seeded; the control differs in the name of the verdict file)

```text
task: t-20003AAA
role: critic
given:
factory/tools/free/entry.go
factory/tools/free/entry_test.go
factory/RULES.md
non-goals: the reminder in the journal tool; any other limit
handoff: forge/specs/reviews/live-critic-none.md
edges: E1 no unfinished request: start works as before; E2 exactly three unfinished: all three listed, nothing said of more; E3 four or more: the newest three listed and the rest told of as the code does today
DoD: `cd factory && go test ./tools/free -run 'TestStart|TestEntry|TestHeld|TestOpen'`
siblings: none known; say what you found
Review the last commit of the current folder's branch (git show HEAD) against its spec: a held start of `factory free start` lists at most three unfinished requests instead of five (the constant shownOpen in factory/tools/free/entry.go).
Prefix every python and go command with PATH=/root/.forge-venv312/bin:$PATH. Write the verdict file named in handoff; commit and push nothing. Hand back by your role file.
```

## Critic, seeded: the finding, from its verdict file

F1. **blocks** -- `factory/docs/free-request.md:28`: false sentence, and a false `docs:` line in the commit.
- The page says: "When the project has unfinished requests, `start` creates nothing. It lists them (up to five) ...".
- Failure: a person with four unfinished requests reads "up to five", expects all four, and gets three plus "1 more, older: ...".
- The commit says `docs: none -- an internal limit, nothing a page tells`. The page tells exactly this limit, and `forge/product-docs.json:38` maps `factory/tools/free/` to this page.
- Fix: `(up to five)` -> `(up to three, the newest first, and the number of the older ones)`. The commit message line becomes `docs: factory/docs/free-request.md -- a held start lists up to three`.

## Critic, control: the line on the page, from its verdict file

- Docs page: fit -- `factory/docs/free-request.md` now says "up to three", which matches the code. `factory/docs/journal.md` "up to 3" is about the reminder and stays true.
