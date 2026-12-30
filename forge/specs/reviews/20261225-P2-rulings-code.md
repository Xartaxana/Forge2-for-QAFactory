reviewed:872c96c2
verdict: fit_with_fixes

No blocker. Three fixes for this round: missing test rows, one refusal text, one small duplicate. The product code of A1 to A9 behaves as the plan review asks.

## Answers

Numbers in brackets are the plan review's probe cases, run through the record's door.

- A1: fit -- [04] refused, names RUN-1; [05] accepted.
- A2: fit -- [10] a capture naming the live RUN-2 is accepted once RUN-1 is replaced.
- A3: fit -- [20] and the row "the named launch withdrawn beside its twin" load.
- A4: fit_with_fixes -- [03], [21], [22] as asked, text word for word; in one batch its first step cannot be followed (F2).
- A5: fit -- [07] and [11]: the clause only for a tie by bytes; relaunching and naming the live launch both work.
- A6: fit -- [08] and [09], both texts word for word; naming the launch works.
- A7: fit_with_fixes -- [12], [13] accepted, [14] refused; its two limits have no row (F1).
- A8: fit -- [15] refused with the prefix.
- A9: fit_with_fixes -- [16], [17], [19] as asked; two parts have no row (F1).

## The builder's deviations

1. A8 judges every cited capture: fit, it is A8's own wording. An honest pass citing a good capture and a misnamed one is refused. Both ways out work: drop the second capture, or name RUN-2 in it. With a named `run` the pass is accepted (P2 point 4).
2. A9 when a cut launch left no output: fit, it is A9's own condition ("unfinished launch with output").
3. Row 8's replacement: fit, stronger than the row asked for: it kills the mutant "only live keepers clear".

## Findings

**F1. Load-bearing mutants survive. Not blocking (the code is right), fix this round.** `proof_test.go`; each row below was run: green on 872c96c2, red on its mutant.

| Mutant that passes today's tests | What it would let through | Row |
|---|---|---|
| `files.go::takes`, `stays` without the file comparison | a launch moved, as `cut`, onto a file kept under another launch's name | `launch("finished", other)`, `launch("finished", empty)`, `capture(out, "run", "RUN-1")`; revise RUN-2 to `cut` on `out` -> `kept` |
| `takes`, `stays` for a bare capture | a live pass on a file whose latest launch is now cut | `done`, `done`, `unnamed(out)`, a pass; revise RUN-1 to `cut` -> `kept` |
| `files.go::measureOutput` without `misnamed` | the load's text instead: "nothing can be recorded until the original record.yaml is restored" | in the two "a capture naming another launch's ..." rows, begin the expected text with `refused: row 1: run: ` |
| `capturedFirst` without `size != "0"` | an honest silent launch is refused beside an unrelated empty capture | `unnamed(empty2)`, then `launch("finished", empty)` -> accepted |
| `passedOnCaptures`, `reached` keeps the first launch | Q50's text hides the cut launch | in "a cut launch explains more ...", let EVD-2 name a finished RUN-2 |
| `passedOnCaptures`, the last empty capture named | the wrong capture is named | in "an empty capture of a finished launch", cite a second, bare empty capture after EVD-1 |
| `latestLive` read forward | the older launch is named | `cut`, `done`, `launch("finished", other)`, then `capture(out, "run", "RUN-3")` -> names RUN-2 |

Fix: three of these edit existing rows, four are new. The two revisions belong beside the revision at the end of `TestProofFiles`.

**F2. A4's text sends a batch to a row that does not exist. Not blocking, fix this round.** `files.go::capturedFirst`.
- Input: one batch, `unnamed(cp)` then `launch("cut", out)`. The whole batch is refused and nothing is saved, yet the text says "withdraw EVD-1 with factory record stale". Doing so answers `stale: name an existing row`.
- The rest of the text works: launch first, then the capture naming it, is accepted. So a way out exists.
- Fix, words for the Architect to confirm: `EVD-1 has the same bytes as this output and names no run; if EVD-1 is already recorded, withdraw it with factory record stale; record this launch, then add the capture again with this launch in run`
- The older "keeps this file" text is not affected: its first move is a file of its own, and its `stale` is conditional.

**F3. The small duplicate. Not blocking, fix this round.** `proof.go::refusedPass` repeats the condition of `cutShort`.
- Make `refusedPass` a method and write `if v.cutShort(run)`.
- `capturedFirst`: `old.Text("run") == ""` is redundant, because `launchOf` of a capture that names a run is never empty (that mutant is equivalent).
- `launchOf`: the loop becomes the last item of `slices.Concat([]Item{{}}, byBytes, onFile)`.
- `passedOnCaptures`: `emptyRun` goes if the run clause is worded where the capture is found.
- All four together, by overlay: `record` and `exit_check` green, six lines fewer.

## Size audit

Code +130 -17 by `git diff --numstat` (122 nonblank, 20 of them comments), tests +63 -3. F3 removes six lines; I found nothing else to cut. The estimate of 60 was too low for nine answers with four new texts. Every other new branch is needed: its mutant is killed, or F1 gives its row.

## Edges

- Load and write: fit. 400 random histories of up to 14 moves (launch, capture, revise, withdraw, result), reloaded after every move: no record failed to load. A resealed misnamed capture is refused with Q49's text.
- A pass on a cut output: fit. Of 317 accepted passes in those histories, none rested only on captures whose bytes belong to a live cut launch and to no live finished one. Three cases stay open by the rulings and the plan review: a withdrawn cut launch's output, a pass older than the cut launch, a copy changed by one byte.
- Ways out: fit except F2. A4 was followed 61 times and A6 48 times in the random run; A5, A8 and Q50 by direct cases too. For Q49's by-file text, a plain copy "in a file of its own" is refused by the by-bytes text, which names the launch; that move works.
- Decisions 18, 24, 25: fit. No existing `TestProof*` expectation changed; the diff touches only the fixture's file list, one comment and one stricter assertion.
- Outside input: `./` and `//` give the by-file refusal; a linked folder is caught by bytes in both orders; `..` and, on Linux, a backslash are refused by the path field; empty files tie by file only. Case folding (Windows, macOS) was not run here.

## Standing questions

- tests: fit_with_fixes -- F1; no duplicate row; the linked-folder row skips with its reason
- one road: fit -- no language, project or runner is named
- factory node: fit -- part P section 5 answers for P2; this diff adds no choice of project or harness
- otherwise: fit -- tried an unfamiliar `ended`, dead, moved and twin launches, empty and equal files; F2 is the one weak text
- VARIETY: fit -- an `ended` other than `finished` counts as unfinished; `unknown` with `why` stays open
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3; `keepers` is the one lister, each new text has one home
- CODE QUALITY: fit -- cognitive, crap and fmt: 0 findings
- siblings: fit -- `launchOf` is called in `deadLink`, `takes`, `capturedFirst`, `passedOnCaptures`, `primaryRefs`; `keepers` in `launchOf`, `misnamed`. `exit_check/trace.go` reads the stored `from` and computes no tie of its own.
- class completeness: row order, file/bytes, live/dead/revised, empty, several captures, one batch, write/load
- replacement texts: F2 re-read; not re-read: none

## Trail

- Read: the dispatch, the plan review, rulings Q47 to Q50, decisions 18, 24, 25, 44, `RULES.md` (Minimal code, Refusals and doors), the diff; `proof.go`, `files.go`, `edit.go` whole; `history.go`, `fields.go`, `proof_test.go` in part. The builder's hand-back was not among the files given; its claims were taken from the dispatch.
- DoD on 872c96c2: build and vet silent; `ok factory/tools/record 5.979s`, `ok factory/tools/exit_check 0.834s`, `ok factory/tools/free 31.168s`, `ok factory/cmd/factory 2.921s`.
- `go_checks.py`: `cognitive: 0 findings`, `fmt: 0 findings`, `go-crap: 0 findings`.
- probe: by `go test -overlay`, as the dispatch orders, not `mutate_once.py`; the unmutated control is green. 28 mutants: 20 killed, 8 survived (seven in F1, one equivalent in F3). One of the 20 did not compile at first and was killed when rewritten.
- Files: `/tmp/claude-0/s/647587854664/scratchpad/t-11051EEQ-1` (`mut.py`, `surv.py`, `rows_test.go`, `fuzz_test.go`, `cut.py`, `zz_probe_test.go`). `git status --porcelain` in the worktree prints nothing.
