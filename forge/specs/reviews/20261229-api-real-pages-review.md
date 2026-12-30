# Review t-11546ZSB: the pages after the first real service and the first move

Commit 94db014a2, tree `C:/QAFactory/forge2-wt/api-real`. Read as a person or an agent who has only the release.

## Verdict lines

- `forge/api.md`: fit_with_fixes -- the run holds the claim, but the line hides three of its conditions and gives no way to "try each id" (F6, F7)
- `forge/docs/install.md`: blocker -- step 5 says as a fact what is false for an administrator under a branch protection rule; step 6 promises checks where none may run (F1, F2)
- `forge/docs/move-from-old-kit.md`: blocker -- the list `.git/kit-go.txt` lacks part of the pages that went and holds pages that exist (F3)
- `measure/runs/20261229-gateway-real-service/README.md`: fit_with_fixes -- the table agrees with both result files; two sentences to correct (F9)
- tests (Q5): not applicable -- pages and a run's record
- duplication and consistency (Q6): F8; otherwise none found: grepped `all-green`, `ci-requirements`, `stand-in service`, `real service`, `kit-go`, `by line number` over `forge/docs` and `forge/*.md`
- code quality (Q7): none found in `run.py`, a one-off script of 34 lines; its fixed user path has precedent in the repository
- fit to the evidence (Q1): F1, F2, F3, F6. Points left silent (Q2): F4. Seams (Q3): additive, nothing reordered
- judgment in code (Q11), one road (Q12), frame (Q10), ratchet rows (Q9), factory nodes and Go: not applicable. Line ends (Q8): no fault, `git show --check` names none
- overall: blocker, failure_class: spec (the facts handed over were taken for general ones). Blocking: 3 (F1, F2, F3)

class completeness: walked: another account (administrator or not), another machine or clone (hooks set or not), the kit's other group of files (changed, not equal), other files `refs` scans, an empty work list, a main branch that moves during the move. Neighbours: `docs/README.md`, `docs/checks.md`, `docs/roles.md`, `docs/board.md`, `CLOUD.md`. Only `checks.md` needs a change (F8).

probe: none -- a docs-only change, no new behaviour

replacement texts: F1 to F9 re-read; not re-read: none. The commands in F2 (as `--dry-run`) and F3 were run.

## Findings

**F1. blocks. install.md, step 5: "is refused from then on".** Input: the job pushes with the key of the repository's owner, the usual case in a one-person project, and `main` has a branch protection rule with default settings. The page says refused; GitHub lets the push in. GitHub's page "About protected branches": "By default, the restrictions of a branch protection rule don't apply to people with admin permissions to the repository". The reader then rebuilds a job that works, or trusts a guard that is not there. Also: the refusal meets every direct push, not only a job's; and "give it a branch" does not finish the step, because CI does not start on a branch with no pull request (`on:` in `ci.yml`). Replace step 5:

> 5. On GitHub, make the check `all-green` required for `main`. Until then a red run stops no merge. From then on GitHub also refuses
>    a direct push to `main` of a commit that has no green run, a scheduled job's too. An account that may bypass the rule is
>    not refused: in a branch protection rule that is every administrator, unless you turn on `Do not allow bypassing the above
>    settings`. Where the job is refused, let it push a branch and open a pull request, or leave the check not required.

**F2. blocks. install.md, step 6.** Three faults.
(a) "the checks run first" is not true of every such machine. `core.hooksPath` is a setting of one clone, set by the start of an agent session (`session_start.py`, `set_hooks_path`; step 2 of the page says so too). A clone that only runs a scheduled job never gets it: in my fresh clone of the moved project the setting was empty.
(b) The page says a push is slower, not that a red check stops it. With nobody there, the job's commits stay on that machine unseen. The first project's job does this: its last line is `git push`, and the output goes to a log.
(c) "for the `python` that git finds there" gives no way to find it. "Commits" is too wide (the commit hook imports no installed package), and "without you" too narrow (a colleague's machine needs the packages as well). Replace step 6:

> 6. Every other machine that pushes needs the same git and Python, and the packages of step 4. Run this there, in the project's folder, under the
>    account that pushes; it uses the `python` that git finds: `git -c 'alias.p=!python' p -m pip install -r forge/ci-requirements.txt`.
>    Git runs the forge's checks in that clone only after the first agent session there (step 2). From then on a push takes longer, and a
>    red check stops it. A scheduled job's commits then stay on that machine: look for a failed push in its log.

**F3. blocks. move-from-old-kit.md, "search for the names in `.git/kit-go.txt`".** That file holds only the group "Equal to the kit's". The group "Changed" goes by `git rm` and is in no list. In the first project:
- 155 files went, and 32 of them are not in `kit-go.txt`. Among the 32: `BOOT.md`, `DELEGATION_TABLE.md`, `PROCESS/WEEKLY_CALIBRATION_PROTOCOL.md`. So the page's own example, a page of `PROCESS/`, is missed.
- 5 names in `kit-go.txt` exist again, because the forge has files at those paths, such as `.claude/agents/builder.md`. An agent told to "correct" them breaks good references.
- Most hits are history (`DECISIONS.md`, `docs/ADOPTION_LEDGER.md`), which step 4 tells the reader to keep. No command is given either.

Replace the first sentence of that bullet, up to "and correct them.", with the text below; the sentence on `CURRENT_CONTEXT.md` becomes a bullet of its own (F5). The commands need the forge committed, which the first bullet of step 5 does. `main...HEAD` has three dots on purpose: written `main HEAD`, a file that a job added to `main` meanwhile counts as gone (tried). Put the bullet before the one on `old-kit-notes.md`: the search leaves out `forge/`, and so finds the lines of the notes only while they still stand in that file.

> - Pages of your own may still send a reader to a file that went. List what went, then the lines that name it:
>
>   ```sh
>   git diff --name-only --no-renames --diff-filter=D main...HEAD > .git/kit-gone.txt
>   git grep -n -F -f .git/kit-gone.txt -- ':!forge' ':!logs' | grep -v 'forge/BOOT.md'
>   ```
>
>   Correct the pages that you still follow. A record of the past, such as `DECISIONS.md`, stays as it was written.

**F4. fix before merge. move-from-old-kit.md, "The check `refs` reads your own skills too".** True, but it is not only skills. I planted `log.md:120` in a skill, in `CLAUDE.md` and in a page of `forge/project/`: red each time. The last is where the bullet above sends the lines of `old-kit-notes.md`. Second, with no card and no record the check prints `no cards yet: not judged` and passes, so a reader who checks early meets the red later. Replace the bullet:

> - The check `refs` also reads your own text: `CLAUDE.md`, `AGENTS.md`, the role files, the skills and the pages of `forge/project/`. A place named
>   there by a line number, `log.md:120`, turns it red: name the entry by its heading or date. While the project has no card and
>   no record yet, the check judges nothing, so look for such places now.

**F5. fix before merge. move-from-old-kit.md, `CURRENT_CONTEXT.md`.** "Become cards" names no tool, and the work list is not edited by hand (`docs/board.md`: it is written by `worklist.py`). Replace that sentence with this bullet:

> - The open items of `CURRENT_CONTEXT.md`, where you have it, become cards of the [work list](board.md): the agent adds each with
>   `python -B forge/tools/worklist.py add`, whose `--help` names the fields. Then write at the head of the file that it is history now.

**F6. fix before merge. api.md, the line "Measured on a real service".** The run shows less, and more, than the line says. The builder ran on the session's own model, so two models served three roles. The ids came from the variables. The role files were short ones that `run.py` wrote, not the forge's. "May stand in the service's own list" has no carrier in the run: neither result file shows a list. "Try each id first" does not say how. Replace both lines of the bullet:

> - Measured on a real service, in one `claude -p` session: the session and its builder used one model and its scout another, each id set by its variable.
>   The scout read a file, the builder wrote one. The ids had a dot; the role files were short ones made for the run, not the forge's.
> - Another model of that service refused every call. So try each id first: run the `claude` line of terminal 2 with that id as `MODEL_ID`.

**F7. fix before merge. api.md, what the run printed and the page leaves out.** `result-2.txt`: Claude Code "doesn't recognize the model", "so it assumes a context window of 1m tokens". A reader whose model has a smaller window is not told that a long session can outgrow it. Add after the line on the effort setting:

> Claude Code may not know your model's id. In the run on a real service it said so and took the context window for 1 million tokens. If your
> model's window is smaller, set it as the page linked in that warning says.

**F8. fix before merge. The sibling page `forge/docs/checks.md` now says less than these pages.** The row `refs` says only "a reference that leads nowhere", while a line number is red even when it leads somewhere. The row "On GitHub" names a merge only. Replace the item, then the cell under "Refused":

> - `refs`: a reference that leads nowhere, or one by a line number such as `log.md:120`, in the files that `forge/refs.json` and its twin in `forge/project/` name.

> a merge while `all-green` is red, and a direct push to `main` of a commit with no green run, once you make that check required; not for an account that may bypass the rule

**F9. fix before merge. The run's README.md.** The record W-936ZSB is an offer of keys ("можно попробовать"), not a question. It stands only in the uncommitted registry of the main checkout, so it must land with this branch or before it. "Not shown" omits the role files. Replace the paragraph "The question ..." and the last line:

> The owner offered her keys for a try (W-936ZSB): until then the page on the part `api` said that a model for each role had been
> tried on a stand-in service alone.

> Not shown: an interactive session; the forge's own role files (`run.py` writes two short ones); a third model for the builder; roles on two services in one session; Anthropic's own service.

## Seam and class notes

Surface of F1 and F2: a fact seen on one machine and one account, written as a rule for all. Surface of F3: a list made for one step, used in another.

A sibling of the scheduled job, in the same page and pile: step 1 of `move-from-old-kit.md` closes the agent sessions and forgets the job. A job that commits in the checkout under the move puts its commits on `move-to-forge`, since it commits on whatever branch is checked out (seen in the first project's script, not run). Fix before merge; replace the first sentence of step 1:

> **You** close the other agent sessions of the project, and stop a scheduled job that commits in this folder until the merge is done.

## Spot-checks

- Run against page: `result-2.txt` has 8 calls, all status 200, each `served` equal to its `model`; `out.txt` is 41. `result-1.txt` has 8 calls to the scout's model, all 400, and 3 of the Lead's, all 200. "The key in the log: 0" stands in both.
- "An id with a dot" may leave the "Not measured" list: both served ids have one. It is measured for a variable, not for a role file; F6 says so.
- `refs` scans `.claude/skills/**/*.md`: `forge/refs.json`, key `scan`. Unchanged clone green, planted line red.
- Step 5 against `ci.yml`: it runs on a push to `main`, on `release`, on `v*` tags and on pull requests. `pre-push` runs the jobs not marked `"local": false` before the push leaves: the claim "the checks run first" holds where the hook is set.
- Not checked by me: the 0.7 s and 17 s (no output attached); rulesets, whose bypass list differs from that of a branch protection rule; a real push against a required check.
- CI: `gh run list --commit 94db014a2` printed no run. The ratchets on this commit are not judged here.

## Trail

- Read whole: `api.md`, `install.md`, `move-from-old-kit.md`, `checks.md`, `refs.py`, the diff with both result files and `run.py`. In part: `ci.yml` (head), `pre-push` (head and imports), `session_start.py` (`set_hooks_path`), `docs/README.md`, `board.md`, `roles.md`, `CLOUD.md`.
- First project, read only: branch, log, `run_telegram_digest.bat`, `.git/kit-*.txt`, `git grep`.
- Scratch clone `scratchpad/t-11546ZSB-2/dog`: `refs.py check` unchanged `refs: green`; planted in a skill, `CLAUDE.md`, `forge/project/COORDINATOR.md`: `refs: red, 1 findings` each; with `forge/worklist.yaml` taken away: `no cards yet: not judged`.
- Same clone, F3: `kit-gone.txt` 155 lines; the search gives hits in 14 files, none of them the forge's. A file committed to `main` after the branch: two-dot form names it (1), three-dot form does not (0).
- `python -S -B forge/hooks/git/pre-commit` (no installed packages): `gates: ok (1 checks)`, exit 0. `git -c 'alias.p=!python' p -m pip install --dry-run -q -r forge/ci-requirements.txt`: exit 0.
- GitHub's page: docs.github.com, "About protected branches", fetched 29.12.2026.
