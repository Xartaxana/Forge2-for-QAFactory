verdict: fit_with_fixes

# Re-review of the fixes 62789c08..b6a9e629 (t-10988IMT)

B1 to B5, K1 to K3 are closed as listed; nothing that worked is broken. Two small fixes are left, both tried in a clone.

## Verdict lines

- B1: closed in code, no test row -- F2
- B2: closed -- row in `TestBlockPage`; probe killed
- B3, B4: closed by reading -- `held` cuts at 200, tone `whole` on id, day and age; no rows, none asked
- B5: closed -- "another version" now tells unknown from none; `spelt` is gone. Keeping the archive note in `archive_test.go` is right
- K1: closed for a known place -- F1 for its sibling
- K2: closed for one old row -- F1 for two
- K3: closed
- tests: fit_with_fixes -- F2
- one road, factory node, VARIETY, otherwise: fit -- no name, no new stop; edges below
- DUPLICATION AND CONSISTENCY: none found: the fix reuses `held`, `cut`, `live`
- CODE QUALITY: fit
- class completeness: walked `filed`, `Holds`, `keyedRow`, `factReason`; F1 is left

failure_class: capability

## Findings

**F1, fix before merge. Rows kept at project are cleaned only once the place is known.** `factory/tools/knowledge/knowledge.go`, `add`: `moved` runs after `filed`, which has turned the scope into project.

- Input 1: `commands.run` = "npm start", then "npm go", both at `stand:zz`, not known. Both lines stay live and contradict each other. K1, one step earlier.
- Input 2: one need added twice at that unknown stand, met 2026-10-01 and 2026-11-15; then the stand becomes known and the need is written again. It gets 2026-11-15: the last old row wins, while the comment and spec 3b say "the day it was first met". Rare: the saver refuses the second copy (`Holds`), `Add` does not.

Smallest fix: call `moved(s, d, &e)` before `filed`. Tried: input 1 leaves one line, input 2 keeps 2026-10-01, their answer still stays; `knowledge`, and `free -run 'TestNeedSaved|Save'`, are green. The stale row's words "stands at its own place now" are then not always true: say "written again". Add input 1 to `TestOneScopeRoad`.

**F2, fix before merge. Nothing guards B1.** The first review ran the dashboard tests green with the B1 fix, and the diff adds no row for it.
Smallest fix: `factory/tools/dashboard/factory_test.go:212`, search `html` instead of `p` for "No problems recorded"; that world has a missing record and `html` holds All too. Tried: green on b6a9e629, red with `blocks.go` of 62789c08.

## Edges run

| Edge | Result |
|---|---|
| a key under several old values | all ended |
| a key that is the beginning of another (`commands.run.extra`, `commands.runner`) | stay |
| the same key of an area; a row of the person's answer | stay |
| a need with no day | takes the day of the write |
| two old rows of one need | F1 |
| Dockerfile, "my profile", `profile://`, "the file:" before a web address | taken as pages |
| "see file://", `view-source:file://`, `x-file://`, a bracket or a Cyrillic letter before it, `file:/` | refused |

Decided, no fix:

- A note or need kept at project whose own text begins "commands.run: " ends with the key. It cannot be told from a key's copy, and the history keeps it.
- `page:see https://w and file:///...` and the glued "seefile://" pass.

## Seam notes

- HEAD 5c1c8957 changes nothing under `factory/` after b6a9e629.
- PR 181 (draft): `ci` run 51677024407 was still queued, so the ratchets are not judged here.

## Trail

- Read: the fix diff whole; `knowledge.go`, `blocks.go`, `save.go` around it; the tests; the first review.
- Control in a clean clone at b6a9e629: `go test ./tools/knowledge ./tools/dashboard ./tools/collect` ok; `go vet` of the first two clean.
- Probes, `mutate_once.py`, status empty after each; the limit of three:
  - 1, B1's condition put back: `outcome: invalid` (I named two tests)
  - 2, B3's cut dropped: `outcome: invalid` (the same)
  - 3, B2's condition dropped, `TestBlockPage`: `outcome: killed` (blocks_test.go:92)
- In place of probe 1: `blocks.go` of 62789c08 under the new tests is red only at blocks_test.go:92 (B2), and at F2's line once that is changed.
- Not done: the full `free` package.
