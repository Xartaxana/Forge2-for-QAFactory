# Review t-10894IQC: board queue digest (L-620IQC), commit 9297ad25 over dc170035

VERDICT: fit_with_fixes -- blocking: 0; fixes: 3, all non-blocking, all in this round

- forge/board/digest.py: fit -- every field of item 1 holds on the live store; the 16 broken inputs listed in the Trail exit 2 with one stderr line, no stdout, and an existing `--out` file unchanged
- .github/workflows/board-data.yml: fit_with_fixes -- the write token is reachable from main only and never printed; two staleness paths (F1) and one unknown read as "absent" (F3)
- forge/mechanisms.json: fit_with_fixes -- the `skip` answer is false as written, the `cost` number is unmeasured (F2)
- forge/tools/size_ratchet.py: fit -- one additive MECH entry, nothing reordered
- tests (forge/tests/test_board_digest.py): fit -- two stories and one data joint; expected values are literals from the spec
- fit to the spec: fit -- F1 and F2 are the spec's own words built as written; the spec needs the same correction
- DUPLICATION AND CONSISTENCY: fit -- none blocking, see the class notes
- CODE QUALITY: fit -- none found: longest function is `build`, about 18 lines, nesting 1; no dead branch, no unread result
- one road: fit -- no language, project or case name reaches a shared mechanism; the digest and its workflow are a consumer of forge's own store
- factory node: fit -- not applicable, no file under `factory/` changes
- VARIETY / architecture: fit_with_fixes -- AR-27/AR-28 (an unknown never passes) touched by F3; the commit message names no AR
- class completeness: axes walked: broken input (store, rows, record fields), empty input, encoding, git command failure one by one, trigger and ref, run ordering; neighbours: `serve.py::read_work`/`snapshot`, `release.yml`
- probe: none -- `mutate_once.py` accepts targets only under `forge/tools`, `forge/hooks`, `measure/tools`; three calls on `forge/board/digest.py` each printed `outcome: invalid`, which uses the cap of three. No kill is claimed

## Findings

**F1. The published file can go back or stay old after a legitimate manual action.** `.github/workflows/board-data.yml:20-22` and `:30`. Non-blocking, fix in this round. Surface: run ordering. Both cases are reasoned from GitHub's documented behaviour, not run on Actions.
- (a) `concurrency` stands at workflow level and the group has no ref. Someone starts a manual run on another branch while a main run is publishing: the new run joins the group and cancels the main run, then its own job is skipped by the `if`. Nothing is published until the next push on the listed paths.
- (b) `checkout` takes the event's commit. "Re-run jobs" on an older main run, after a newer one has published, puts the older queue over the newer one.
- Smallest fix: group `board-data-${{ github.ref }}`; checkout with `ref: main`, and the commit message from `git rev-parse HEAD` in place of `$GITHUB_SHA`. The spec's item 2 (group name, `<github.sha>`) changes with it.

**F2. The mechanism row says more than is true.** `forge/mechanisms.json:147`. Non-blocking, fix in this round (row and spec item 3).
- `skip`: "nothing a session does can skip it". A head commit message with `[skip ci]` skips push workflows on GitHub, and F1(a) cancels one. Say so, and add that the file then stays old until the next listed push.
- `cost`: "under a minute" has no measurement behind it. Neighbour rows write `not measured` or `estimate, not verified`; do the same or put the first run's time there. "that touches the work list" also omits three of the five paths (digest.py, worklist.py, the workflow).

**F3. A failed `git ls-remote` is read as "the branch does not exist".** `.github/workflows/board-data.yml:41`. Non-blocking, fix in this round. Exit 2 means no such ref; 128 (network, auth) takes the same road, skips the comparison and force-pushes. Reproduced: with `ls-remote` forced to 128 and an unchanged queue, the step exits 0 and replaces the commit by one with the same tree. The content is right, so harm is one needless push. Fix: keep the exit code, accept 0 and 2, end red on any other.

## The four questions

**1. Workflow safety.**
- Events: `push` with `branches: [main]` (a branches filter without `tags` excludes tag pushes) and `workflow_dispatch`, whose job is held by `github.ref == 'refs/heads/main'`. No other event reaches the step. A person with write access could push a branch whose own copy of the file lacks the guard; that person can already push, so nothing is gained.
- Token: in no URL, echo or `run` text; the step has no `set -x`. `checkout@v4` keeps it in the runner's `.git/config` header, as item 2 asks. `release.yml` sets `persist-credentials: false`; here the push needs it.
- Failures: `ls-remote`, see F3. A failed `fetch`, `hash-object`, `mktree`, `commit-tree` or `push` ends red (128) with the branch unchanged. A refused digest ends red (2), branch unchanged.
- `--force` has one explicit refspec, `<commit>:refs/heads/board-data`; in all local runs `refs/heads/main` kept its hash.

**2. digest.py.** Rank order comes from `queue_rank`, called. Title, column, epic, priority, milestone and their fallbacks, `milestones`, `epics`, `owner`, `architect` and `source_bytes` match item 1; an independent recount on the live store agrees (Trail). `source_bytes` is the length of the parsed bytes. Output is built in full before any write, so a refusal cannot leave a partial file.
- Not a finding: a record whose `feature` is a list gives a traceback and exit 1. The store parses, item 1 promises exit 2 only for unreadable or unparsable input, and nothing is written or published.
- Unwritable `--out`: no harm. The path is `$RUNNER_TEMP`; reproduced with a missing folder: exit 1, step red, branch unchanged.

**3. Tests.** Story 1 runs the real command on a store rendered by `worklist.render`; story 2 is the refusal; the third reads the workflow text. By reading, not by probe: counting closed records would give `owner` 3 against 2; dropping the P1..P3 filter would give `P9` against null; returning 0 on refusal fails story 2; a second branch, a `pull_request` trigger, a wider permissions block or a lost guard each fail the joint. Order is compared with `queue_rank` and also with a literal list, so it does not rest on the called function alone. No table, no duplicate row found. Volume: 66 non-blank test lines against 114; 3 tests in 0.35 s.

**4. Mechanism row.** `protects` true (24,133 bytes measured). `origin` agrees with the spec's figures. `pays` true. `detector` says plainly that the fallback is the widget's own, and names the red run as the second detector. `cost` and `skip`: F2.

## Seam and class notes

- `digest.py` repeats the shape of `serve.py::read_work` (read bytes, `sealed_store`, rows), but calls worklist.py's readers, as the spec orders. `read_work` is bound to serve's own root and Russian messages, so no reuse is owed. The feature-to-epic map also stands in `forge/board/check_coverage.py:52` as an id set only: not a copy.
- Title fallback differs from `serve.py::snapshot` (record text there, id here): the spec's choice. No live card uses the fallback today.
- Size ratchet: no budget row raised; `mechanisms` has ceiling null. MECH grows by the entry the spec names.
- Tooling gap for the coordinator to open as a node: `mutate_once.py` cannot target `forge/board/*.py`, so no board code can be probed. Proposed: add `forge/board` to its allowed roots; owner: the forge tools Lead.
- No Cyrillic in digest.py or the workflow (control: 7 lines found in the test file). No CRLF change.

## Spot-checks

- Known and decided, not raised: the seal edge and the non-strict reader.
- `size under 64,000 bytes`: 24,133, reproduced.
- Not checked: the CI run of the branch and the behaviour on Actions (no network in this dispatch).

## Trail

Read: the spec whole; TESTING.md rules; release.yml; the full diff; `serve.py`; worklist.py `parse_store`, `sealed_store`, `read_store`, `load_rows`, `rows_of_bytes`, `queue_rank`, `milestone_order`, `earliest`, `column_of`, `is_queued`; the head of ci.yml; `test_serve.py:60-110`; the AR lines of the frame spec.

- `python -B -m pytest forge/tests/test_board_digest.py -q -p no:cacheprovider` -> `3 passed in 0.35s`
- `digest.py --out` on the live store -> rc 0, 24133 bytes, `source_bytes` equal to the file (1145357), owner 2, architect 1, 121 cards = 121 ranked; epic and title mismatches against my own recount: `[]`
- Refusals, each rc 2, stdout 0 bytes, one stderr line, `--out` still `KEEP`: broken syntax, not UTF-8, empty, a list, two objects without the schema field, conflict marker, store is a folder, rows absent, rows broken, rows `{}`, an epic without label, an epic without features, a record without `state` (also without `id`, `kind`)
- rc 0: empty queue, `milestones` a string or nested list, `priority` a list. rc 1 with a traceback: `feature` a list
- The workflow step's text run in a scratch clone with a local bare origin: absent -> pushed, one file, no parent, bot author and committer; again -> `unchanged`, rc 0; changed store -> forced update, `rev-list --count` 1; broken store -> rc 2. A `git` shim failing one command at a time: `fetch`, `hash-object`, `mktree`, `push`, `commit-tree` -> rc 128, branch unchanged; `ls-remote` -> rc 0, new commit
- `mutate_once.py`, three calls -> `probe: --target must be a .py file under forge/tools, forge/hooks, measure/tools`, `outcome: invalid`
- Worktree after all runs: `git status --porcelain` empty, HEAD 9297ad25
