# Re-review: A39 N2 and N3, the fix round (t-11815ZAK)

Diff 780391dd..efb5e075, branch w/t-11815ZAK: c9540501 (F1 to F7), abfb50f4 (report), efb5e075 (the Lead's sentence in `docs/story.md`).

- N2: fit_with_fixes -- both blockers are closed; one new fix, F8, does not block the merge
- N3: fit -- F3, F4, F5 are in and true; efb5e075 is right

Per fix of review 1 (each compared with its exact text in the diff):

- F1: closed -- in as written; without `skipped > 0 ||` the test is now red (probe)
- F2: closed -- all four items in as written (four strings and one page sentence), and true against `sortChanges` and `opened.Read` for a cut line, an unknown option word and a store over its bound
- F3: closed -- in as written; `flow.go` puts evidence and run output into the same `Outputs`
- F4: closed -- both sentences in as written
- F5: closed -- in as written; agrees with the brief's "Only when the request itself asks for this act, ask once"
- F6: closed -- function, comment and import gone, the check in as written; `Changes` covered 94.7% in its own package
- F7: closed -- in as written; agrees with `Standing`
- efb5e075, the evidence paragraph: fit -- same rule as F3, same code path

Standing questions:

- Q1 fit to the spec: fit_with_fixes -- the dispatch's edge "every sentence the person reads is true" is met in every print; two pages miss it (F8)
- Q2: as review 1
- Q3 seams: fit -- only the named strings changed, nothing reordered
- Q4 class completeness: fit_with_fixes -- F8
- Q5 tests: fit -- F1 kills, F6 keeps invariant D (order, ends, another request told nothing) in one row
- Q6 duplication and consistency: fit -- no new function, reader or helper in the diff
- Q7 code quality: fit -- none found: strings and one comment only
- Q8 hygiene: fit -- `git diff --check` silent, no CR in the diff
- Q9 ratchets: fit -- no row touched
- Q10 architecture, VARIETY, Q11, Q12, factory node, otherwise, exclusions: as review 1; the diff changes no behaviour
- volume: fit -- from main (66d4acfc) 244 test lines against 261 code lines

class completeness: axis "exit-check sentence", every page: `free-request.md` closed by F2; `README.md` and `story.md` left (F8); `START.md` and `safety.md`, Changed files, say what is asked about and never that the rest is not, so they stay true. Axis "state of the store": cut line, unknown option word, over the bound, allow before a cut deny.

## Finding

**F8. Not blocking. With a damaged `opened.jsonl` two pages still say flatly that files are not asked about.** Surface: a page sentence with "does not ask you about". Input: `outside/**` allowed, one cut line in the store, `outside/y.md` changed: it is asked about, while `README.md` says it is not. The same holds for a plan's result and `docs/story.md`. My first review listed both pages and put the exception only into `free-request.md`. The harm is small: status, the question and the stop line all explain it when it happens.

- `factory/README.md`, Files changed outside the allowed places
  - old: `is still asked about). For the rest you choose`
  - new: ``is still asked about; while `.light-factory/opened.jsonl` cannot be read whole, files in allowed places and in places for results are too). For the rest you choose``
- `factory/docs/story.md`, Where results go
  - old: ``of all these, a deleted file, or one in a place where you answered `deny`, is still asked about.``
  - new: ``of all these, a deleted file, or one in a place where you answered `deny`, is still asked about. While `.light-factory/opened.jsonl` cannot be read whole, all of these outside `.light-factory/` are asked about.``

The evidence paragraph of `story.md` needs no text of its own: "all of these" covers evidence.

replacement texts: F8 re-read; not re-read: none. Applied to a copy, each old text found once; `pages_check`, `opened`, `cmd/factory` green there.

## Probe

`mutate_once.py` on a clean clone of efb5e075, so the worktree stayed untouched; control green, `git status --porcelain` empty after.

1. `sortChanges`, `skipped > 0 ||` removed, TestOutputsAreNotAsked -- outcome: killed

    changes_test.go:395: allow before the cut: made [] left [5 (not a string) bugs/BUG-1.md gone/old.txt notes/deep/x.md src/a/x.go src/a/x_test.go top.md] <nil>

The list lacks `closed/a.md`, which is the effect the row is there to catch.

## Trail

- Read: review 1; `git diff 780391dd HEAD` whole; `factory/RULES.md`; ROLES.md, critic; `changes.go` to `changesNote`; `opened.go` from `Read` to `Standing`; the exit-check sentences of all pages, by grep over `factory` (it finds the known ones in `free-request.md`, its positive control).
- Run in the worktree, `go test -count=1`:

    ok factory/tools/free 28.280s
    ok factory/tools/opened 0.374s
    ok factory/tools/rows 0.220s
    ok factory/tools/knowledge 13.926s
    ok factory/tools/pages_check 0.325s

- On the clone: `gofmt -l .` and `go vet` (free, knowledge, opened) silent. `git diff --numstat 66d4acfc HEAD -- 'factory/*.go'` gives the volume sums.
- Not judged: CI (the API lists no run for this branch), so `go-crap` and `ties` are unread; staticcheck is the builder's line; Windows; a live model run.
- Copy: scratchpad `t-11815ZAK-5/c`.
