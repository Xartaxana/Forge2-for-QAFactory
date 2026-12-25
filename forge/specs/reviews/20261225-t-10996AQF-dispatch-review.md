# Review of t-10996AQF: dispatch.py header verb, requirements block, held hint, signing clause

Reviewed: branch w/t-10996AQF, head f8cd7c02 over d1848f6e.

verdict: fit_with_fixes -- 0 blocking, 6 fixes to make before the merge

## Verdict lines

A1: fit -- a scratch `new` stored bytes equal to the printed header (`cmp`: same), ending at the duties line, no context lines
A2: fit_with_fixes -- exit unchanged and one line said, but the removal of the old header has no test (F4)
A3: fit -- a refused `new --task` left the stored header of the first call as it was
A4: fit -- the row re-issues with `--task` and reads `edges: second`
A5: fit -- bytes, exit 0; the journal held 2 lines before and after; the row runs with the lock taken
A6: fit_with_fixes -- exit 1 and the door as specified; from a linked worktree the line misleads (F5)
A7: fit -- `/etc/passwd`, a trailing newline or space, dots, empty, 65 characters: exit 2 before any open
A8: fit -- .gitignore row; the test reads `git status -uall`
B1: fit_with_fixes -- one tuple, both prints; requirements a first attempt meets are missing (F1)
B2: fit -- the only number, 300, comes from journal.NOTE_MAX
B3: fit_with_fixes -- each line is true to the code, but one line is no requirement of `new` though the heading says so (F1)
C1: fit_with_fixes -- the line appears, but its door treats any mention as a landing (F2), and it reads only the local main (F3)
C2: fit -- no naming commit: today's text byte for byte (rows `x`, `t-20 and t-2ABC and at-2`)
C3: fit -- a root with no repository gives today's refusal, no exception
C4: fit -- `landed` is called only inside the return of the open refusal; the condition line is not in the diff
D1: fit_with_fixes -- the clause ends the line, but names one of the two lines a session's reminder gives (F6)
D2: fit -- rows for scout, critic, designer
deviation: fit -- boundaries are right: the probe that dropped them was killed by the `t-20 and t-2ABC and at-2` row
gaps: fit_with_fixes -- `--test`, `--owns` and the session id belong in the block (F1); the origin/main lag is worth closing (F3); unpruned headers are fine (about 1 KB each, local, ignored)
class completeness: walked form_problems, problems, otherwise_problems, carry_problems, unknowns_problems, battery_problems, new's owns check, held_by; readers of form_text (`form`, budget.py::form_line) and of the duties line (`check`, retro.py's comment on DUTIES). Left out of the block knowingly: over 200 paths, an owns of `.`, a linked worktree as root, a held path; each is rare or its refusal names its door
tests: fit_with_fixes -- 2 of 3 probes survived (F3, F4); expected values come from the edges; no duplicate row found; no new test file
DUPLICATION AND CONSISTENCY: none found: grepped `.tmp` / `os.replace` over forge/tools and forge/hooks (hits in words, worklist, archive, memory, budget: each tool writes its own); git goes through journal.git_text, the folder through journal.jdir
CODE QUALITY: fit -- no function over 60 lines or 3 levels added; prepared 20 (at the limit), judge_held 12, main 12, re-read from crap_ratchet
one road: fit -- no language, project or runner name enters the diff
factory node: n/a -- forge tools only, nothing under factory/
otherwise: a task word outside the grammar -> `header not stored`, exit unchanged; no stored file -> door; git silent -> refusal as before; a commit that only mentions the id -> bent into "landed" (F2); a session given no reminder -> no line
VARIETY: fit -- no unknown value newly blocks or defaults silently
architecture: no AR-n is named by the commits; I found none touched: the prepare line and the refusing condition are unchanged
ratchet rows raised: none in the diff
CI: no run exists for this branch (the API returns 0 runs), so the ratchets are not confirmed; a draft PR starts one

## Findings

All fixes are in `forge/tools/dispatch.py`. None blocks on its own; each is made in this round.

**F1. REQUIREMENTS (line 85): the first refusals are missing.** Surface: the block's coverage.
- `new --role builder` with nothing else prints only `no session id: pass --session <id>`, exit 2.
- With a session and all but `--test`: `missing: test`. With no owns: `missing: owns`.
- A bare critic gets five `missing:` lines.
- An invented `--task` is refused with `was never prepared or dispatched: omit --task`.
- The attribution line stands under "requirements of new", yet nothing in `new` checks it.

Wanted: after the heading, add these two lines.
- `- every dispatch needs --session <id> (or FORGE_SESSION), --non-goals, --handoff, --edges, --dod and --siblings; no value holds a newline`
- `- new work goes without --task (the id is issued); --task <id> only repeats a task already prepared or dispatched`

Replace the builder line with:
- `- a builder needs --test, at least one --owns, and --card <id> or --carry-skip "<reason>"`

Replace the attribution line with:
- ``- not judged by `new`: write no attribution line (Co-Authored-By and the like) in the dispatch; the builder's duties line rules it``

Test row: none new; `test_requirement_block_by_form_and_help` covers the print and the 200-character limit (the longest of these is 137).

**F2. landed (line 378): a mention is presented as a landing.** Surface: free text of commit messages.
- I replayed the live journal against the first-parent history of origin/main. Of 774 accepted tasks with owns, 19 were named in main before their accept.
- By their subjects, 10 of the 19 are records or dispatch notes, not the work. Example: fd692a0b, `Records: ... builder t-9298 dispatched`, landed 7 minutes before the accept of t-9298.
- In such a case the refusal tells a second Lead to accept a task whose builder is running. The hold stays, but the advice would release it.

Wanted text of the returned line:
`fact: main names <t> in <sha> <subject>. If that commit is its work, its close line may live in a journal not merged here (another session's branch): land that branch's journal (git fetch origin <branch>; git merge), or accept <t> here naming that commit (B14 rule 6). If it only mentions <t> (a dispatch record, a review), the task may still be running: the hold stands`

Test row: update `FACT` in test_dispatch_paths.py.

**F3. landed: only `refs/heads/main` is read, and that ref lags.** Surface: which ref counts as main.
- In this clone local main is 309 commits behind origin/main. The owner's checkout lags too, by a stored project note (memory: main-checkout-behind-origin).
- Scratch repository with the naming commit only on `refs/remotes/origin/main`: `landed` returns an empty string. The hint is silent for the work most likely to be missing here.
- Probe 2: `refs/heads/main` replaced by `HEAD` survived, so no row holds the ref either.

Wanted: ask `refs/heads/main`, then `refs/remotes/origin/main`, in two calls; the first non-empty answer wins; a missing ref counts as no answer. One call with both refs fails when either is absent. No fetch. The hold and `in_main` do not change. I ran this two-call form in the scratch repository: it found the commit, and gave nothing for an unnamed id and for no repository.

Test rows in `test_held_refusal_names_the_commit_of_main`: (a) the commit only on `refs/remotes/origin/main` -> the fact line; (b) the existing `t-2 off main` case left checked out on w/t-2 -> no fact line.

**F4. store_header (line 1009): the removal of the old header is untested.** Surface: a failed overwrite.
- Probe 1: `os.remove(path)` replaced by `pass` survived. That line is what stops an old header being reprinted as the new one.
- When the removal fails too, the old header is reprinted with exit 0 after only `header not stored: <why>`. I reproduced this with both calls raising PermissionError.
- The `.tmp` file is left behind.

Wanted: remove `path + ".tmp"` as well. If `path` still exists afterwards, the line reads `header not stored: <why>; an older header of <t> is still stored, do not reprint it`. The exit code stays.

Test rows in test_dispatch_line.py: `os.replace` raising on a second `new --task T` -> exit 0, `header T` exits 1, no `.tmp` left; with `os.remove` raising too -> the longer line.

**F5. show_header (line 1027): the no-file line hides where it looked.** Surface: the root.
- Run from this worktree, `header t-10996AQF` says there is no stored header and sends the reader to `new --task`. Headers are stored under the root that issued them, the main checkout. Following the door writes the extra prepare line this verb exists to avoid.

Wanted: `no stored header for <t> at <path> (<why>); it is stored under the root that ran new: try --root <that checkout>; else door: dispatch.py new --task <t> with the same arguments (it writes one more prepare line)`.

Test row: extend the assertion of `test_header_store_edges` with the path.

**F6. SIGN_CLAUSE (line 70): it names one line of two.** Surface: a rule text.
- The reminder in this session gives a Co-Authored-By line and a Claude-Session line. The clause says "its Co-Authored-By line", so a literal builder drops the second. This branch's own commits carry both.
- "Your own session's reminder" does not say which reminder.

Wanted:
`; sign a commit with every attribution line your own session's host gave you (its system reminder), as it stands, and with none when it gave none; never copy one from the dispatch`

Test row: update `SIGN` in test_dispatch_paths.py.

**Replacement texts, read against the same questions.** The F1 lines match the refusals quoted above. The F2 text stays true for a landing and for a mention. The F6 clause gives a builder one source, all its lines, and the empty case; a Lead reads that a line typed in the dispatch is not used.

## Seam and class notes

- budget.py prints form_text whole. The section and block together are 6040 characters (4959 before), and F1 adds roughly 350. That is under the 10,000-character hook limit named in session_start.py.
- The hook shows the block beside the first `dispatch.py new`, not before it. A Lead who wants it earlier runs `form`.
- The hint costs 0.08 s, and only on a refusal.
- `similar:` and `friction:` were not in the text I was given, so I did not check them.

## Spot-checks

- The header DoD re-run: `61 passed, 207 deselected`. The builder's 910 passed and `ci.py --local` were not re-run.
- The case itself: `landed` on the live repository (read only) names f220056f for t-10944IMT.
- Live open tasks with owns: 6, none named by main, so no false hint today.
- The red-before counts were read in the dispatch summary, not re-run.

## Trail

Read: the full diff; dispatch.py 1-75, 100-545, 651-1114; journal.py 62-110, 225-440, 480-510, 660-783; budget.py 315-400; COORDINATOR.md Dispatch form; the builder's header.

Probes, all by `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10996AQF --target forge/tools/dispatch.py`, controls green, `git status --porcelain` empty before and after:
1. `os.remove(path)` -> `pass`, test_dispatch_line.py::test_header_store_edges -> `outcome: survived`
2. `"refs/heads/main"` -> `"HEAD"` in landed, test_dispatch_paths.py::test_held_refusal_names_the_commit_of_main -> `outcome: survived`
3. the id boundaries dropped, same test -> `outcome: killed` (assertion on the `t-20 and t-2ABC and at-2` row)

Scratch folders: /tmp/claude-0/s/045743435767/scratchpad/t-10996AQF-c1 to -c4. `new` ran only against those roots; `header` also ran once against the worktree (read only).
