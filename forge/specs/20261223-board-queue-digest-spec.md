# Board queue digest for the phone widget (L-620IQC)

Source: W-745IQC. Written by the Architect, 23.12.2026, session c40d929e. One node, one builder.

## Why

The phone widget of the board (a claude.ai artifact, Android) downloads `forge/worklist.yaml` whole from
`raw.githubusercontent.com` at a tap. Measured 23.12.2026: 1,143,662 bytes (`wc -c forge/worklist.yaml`), of them
882,455 in the 506 closed records (done 440, dropped 66) and 457,648 in `history` fields (one `python` count over the
parsed records, this session). The widget shows the live queue only. Its own alert starts at 1,100,000 bytes and it
stops reading at 1,900,000 (the host caps one answer at 512 KB and a run at about 2 MB).

The fix: a small file with exactly what the widget shows, published where the widget can read it. It is not kept
in `main`: a derived file written at every work-list write would conflict at every merge of two branches (the store
itself merges through its own driver, a derived file would not). A workflow publishes it on a one-commit branch.

## Item 1: `forge/board/digest.py` (new)

First line `# card: L-620IQC`. Pure function plus a thin command line.

`build(records, rows, source_bytes) -> dict`, pure, no file access:

```
{"schema": "board-queue/1",
 "source_bytes": <int: the size of forge/worklist.yaml in bytes>,
 "owner": <int>, "architect": <int>,
 "milestones": [{"key": "<key>", "title": "<title>"}],
 "epics": {"<epic id>": "<label>"},
 "cards": [{"id": "...", "title": "...", "column": "...", "epic": "<epic id>" | null,
            "priority": "P1" | "P2" | "P3" | null, "milestone": "<key>" | null}]}
```

- `cards`: every record that `worklist.queue_rank(records, rows)` ranks, in rank order (rank 1 first). No second
  copy of the order: the function is called, not re-written.
- `title`: `title_ru` when it is a non-empty string, else the record's id.
- `column`: `worklist.column_of(record)`.
- `epic`: the `id` of the epic in `rows["epics"]` one of whose `features[].id` equals the record's `feature`; else null.
- `priority`: the record's `priority` when it is one of P1, P2, P3; else null.
- `milestone`: `worklist.earliest(record, worklist.milestone_order(records))`, null when none.
- `milestones`: one object per key of `worklist.milestone_order(records)`, in that order; `title` is the milestone
  record's `title_ru` when a non-empty string, else its `key`.
- `epics`: only the epics at least one card names; label is the epic's `label`, else `title`, else its `id`.
- `owner`, `architect`: the number of records of any kind whose state is not closed (`words.CLOSED`, the set
  worklist.py itself uses) and whose `for` is `owner` / `architect`.

Command line: `python -B forge/board/digest.py [--root D] [--out FILE]`.
- Reads the store bytes once and parses them with worklist.py's own readers (`sealed_store` non-strict, the rows through
  `load_rows`); `source_bytes` is the length of those very bytes.
- Writes `json.dumps(obj, ensure_ascii=False, separators=(",", ":"))` plus one `\n`, UTF-8, to `--out` or to stdout
  (stdout written as bytes, so a Windows console code page cannot break it).
- Exit 0 written; exit 2 when the store or the rows cannot be read or parsed: one line on stderr naming the cause,
  no byte on stdout and no `--out` file written or changed.
- Deterministic: no clock, no commit id, no environment in the bytes; two runs over the same files give the same bytes.

## Item 2: `.github/workflows/board-data.yml` (new)

- Triggers: `push` to `main` only, with `paths`: `forge/worklist.yaml`, `forge/worklist-rows.yaml`,
  `forge/board/digest.py`, `forge/tools/worklist.py`, `.github/workflows/board-data.yml`; and `workflow_dispatch`.
  No `pull_request` trigger of any kind and no `pull_request_target`: a pull request never gets this job's write token.
- Top-level `permissions: contents: write` and nothing else; `concurrency` group `board-data-${{ github.ref }}`,
  `cancel-in-progress: true` (the ref in the group: a manual run on another branch never cancels a run of main;
  corrected 23.12.2026 by review F1 of t-10894IQC).
- One job `publish`, `runs-on: ubuntu-latest`, `timeout-minutes: 5`, `if: github.ref == 'refs/heads/main'`
  (a manual run from another ref publishes nothing).
- Steps: `actions/checkout@v4` with `ref: main` (the newest main, never the event's commit: a re-run of an old run
  cannot put an older queue over a newer one, review F1; credentials stay in the checkout's header configuration;
  the token is never written in a URL or echoed), `actions/setup-python@v5` with 3.12, then one `run` step:
  1. `python -B forge/board/digest.py --out "$RUNNER_TEMP/queue.json"`;
  2. build a tree holding the one file `queue.json` (`git hash-object -w`, `git mktree`);
  3. ask the origin for the branch with `git ls-remote --exit-code` and keep its exit code: 0 the branch exists,
     2 it does not, any other code (network, sign-in) ends the step red with nothing pushed (an unknown is never
     read as "absent", review F3); when the branch exists and its tree equals the new tree: print `unchanged` and
     stop with exit 0;
  4. else `git commit-tree` with no parent, message `board queue of <the checked-out commit, git rev-parse HEAD>`,
     author and committer
     `github-actions[bot] <41898282+github-actions[bot]@users.noreply.github.com>`, and
     `git push --force origin <commit>:refs/heads/board-data`.
  The branch always holds exactly one commit with exactly one file. `set -eu` at the top of the step.
- The file's first comment lines name the card (`# card: L-620IQC`) and say in two lines what the branch is for and
  who reads it (the phone widget of the board, `raw.githubusercontent.com/.../board-data/queue.json`).

## Item 3: registry rows

- `forge/tools/size_ratchet.py::MECH`: add `.github/workflows/board-data.yml` beside `.github/workflows/release.yml`
  (the same one-entry form), so the mechanism net sees the workflow.
- `forge/mechanisms.json`: one row, id `.github/workflows/board-data.yml`, the six answers:
  - protects: the phone widget reads the queue in tens of kilobytes instead of the whole work list, so the widget
    keeps working as the list grows (W-745IQC).
  - origin: 23.12.2026, the widget's alert fired at 1,143,662 bytes of forge/worklist.yaml against its 1,100,000 line;
    its stop is 1,900,000.
  - cost: one job per push to main that touches one of its five paths (the work list, its rows file, digest.py,
    worklist.py, the workflow); job time not measured (estimate, not verified: under a minute); one write-scoped
    token for that job.
  - pays: CI time; nobody at a dispatch or a commit.
  - detector: the widget itself: with no digest it falls back to the whole file and its alert `Файл растёт` shows
    again at a tap; the workflow's own red run on main.
  - skip: the workflow runs on every push to main touching its paths; a head commit message with `[skip ci]` skips
    it, and the published file then stays old until the next push on those paths (the widget shows the older queue,
    nothing breaks); a broken run leaves the last published file in place. (corrected by review F2)

## Item 4: `forge/tests/test_board_digest.py` (new)

Few and strong, by forge/TESTING.md: stories on real artifacts and one data joint, no table for `build` (it is not a
listed layer-3 function). Expected values come from this spec (`expected from:` names the item), never from the
code. Test lines stay under the code lines of items 1 and 2 together; the file runs in under 10 seconds.
- Story 1, the command line on a temporary root holding a small sealed store and a rows file in the store's real
  form (built the way forge/tests/test_serve.py or test_worklist.py build theirs): the `cards` order equals the order
  of `worklist.queue_rank` over the same store; a closed record and a milestone record are absent from `cards`; each
  field rule of item 1 is seen once with its fallback (a feature no epic holds -> null; priority absent -> null; all
  the card's milestones closed -> null; no `title_ru` -> the id); `owner` and `architect` skip closed records;
  `epics` holds only named epics; two runs give identical bytes; the bytes are UTF-8 JSON with a Cyrillic title kept
  as is (no `\u` escape), end with one newline, and `source_bytes` equals the store file's size.
- Story 2, the refusal: a root with no store -> exit 2, empty stdout, no `--out` file.
- Data joint: `.github/workflows/board-data.yml` read as text against item 2: no `pull_request` in it, its push
  branches are `[main]` only, its permissions block is `contents: write` only, the job carries the
  `refs/heads/main` guard, the published file name `queue.json` and branch `board-data` are the ones item 2 names,
  the checkout names `ref: main` and the concurrency group carries `github.ref` (the two lines of review F1).

## Edges, each with its invariant

- Empty queue -> `"cards": []`; no live milestone -> `"milestones": []`: the widget draws its empty state, the file is
  still valid.
- A record with a `feature` no epic holds -> `epic` null (the widget shows it grey, `Без эпика`); never a KeyError.
- A milestone key on a card that is closed or unknown is skipped by `earliest`; a card with none live -> null.
- A title with a quote, a backslash or a line break is escaped by `json.dumps`, never written raw.
- The store or the rows file unreadable or unparsable -> exit 2 and nothing published: the workflow step fails red
  and the branch keeps the last good file. The seal is not judged here: the non-strict reader does not check it
  (corrected 23.12.2026 after the builder's dispatch check, t-10894IQC); `worklist.py check` on CI judges seals, and
  the widget read the same unsealed bytes from main before.
- A push to a branch other than main, or a manual run from one, publishes nothing.
- Size: for today's store the output is expected under 64,000 bytes; the builder reports the measured number with
  its command. No ceiling in code.

## Non-goals

- No change to `forge/worklist.yaml`'s format, to worklist.py's behaviour or to `forge/board/serve.py`.
- No row in `forge/ci-jobs.json`: this is not a check of a pull request, and `ci.yml` stays read-only.
- The widget itself (a claude.ai artifact) is changed by the Architect in the same session, not by the builder.
- No archive of closed records out of the store: a separate idea, not this node.
