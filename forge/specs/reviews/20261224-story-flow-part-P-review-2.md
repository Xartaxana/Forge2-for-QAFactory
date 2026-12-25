# Re-review of part P, revision r3 (t-11009CWD)

Plan gate on the fix diff 4b37c084..e3787575 of `forge/specs/20261224-story-flow-part-P.md`, against the first verdict, the seams file v5 (section 9), S1's r3 file and the code at `origin/w/story-flow` = 70f772a5. Wordings are proposals; the rulings are the Architect's.

## Verdicts

part P: blocker -- one class, F5's: a pass still rests on a cut launch through `evidence` by two side roads (N1, N2). Two text edits close it; the design stands
failure_class: capability
P1: fit
P2: blocker -- N1, N2; N3, N4, N6 do not block
P3: fit -- every word P2 asks for is said; Q21 and Q22 are in it
P6: fit
Q21: fit_with_fixes -- buildable and satisfiable; N3
seams with S1, S2, C, D: fit_with_fixes -- N5
one road: fit -- code looks for a text in a file and knows no runner or format
factory node: fit -- the three answers stand; with `quote` a story no longer counts worse than a free agent
otherwise: fit -- tried: `ended` "completed" (kept, needs a `quote`), a runner that prints no test names (no line, so `unknown` or a new launch), UTF-16 output (refused, way out named), `result` "skipped" (list printed)
VARIETY: fit -- unfamiliar words are kept, each refusal names a door
DUPLICATION AND CONSISTENCY: fit -- one `fileStore`, `record.Digest`, `paths.Rel` and `paths.Same`; the third streamed digest is gone
CODE QUALITY: fit_with_fixes -- N6
Tests: fit_with_fixes -- the rows of F13 are there; N1 to N3 each bring one
class completeness: walked for F5 -- run named, capture naming its run, capture naming none, run corrected, run withdrawn, file lost, file written over
probe: none -- a plan gate, no new behaviour

## The first verdict's findings

- F1: fixed.
- F2: fixed. Each kind of refusal has a text. The order (caller's digest, `field`, `proofShape`, then `attachDigest`, `quoteStands`) fits `edit.go::append`, which calls `body` before `attachDigest`; S1-2 states the same order. A blank value is refused by `field` in general words first; the sentence after the list of checks covers it. One text is missing: N3.
- F3: fixed. `measure` agrees with S1-2's `fileStore(s, value) (local.Store, string, bool)`; `local/store.go` is untouched.
- F4: fixed otherwise, by Q22, word for word: holds. D-1 says the same.
- F5: not fixed as a class. The input of the first verdict is refused; N1 and N2 are not.
- F6: fixed otherwise, by Q21: holds, with N3.
- F7: fixed as worded; the wording was too short (N4).
- F8: fixed as worded; one link further is open (N1).
- F9: fixed.
- F10: fixed, all three points.
- F11: fixed.
- F12: fixed, in the later file.
- F13: fixed, all six rows.
- F14: fixed in S1-2 (uncut join; the store one folder higher for `factory.*`; Q29).
- Review D's F15 (Q22), review C's N1 (Q20): fixed.

## Q21, the questions asked

- Which file, when: the file of the `runs` row the result names, at the write, after `checkContent`. Clear.
- Can a performer satisfy it: yes. The brief asks for a part of the line as the file has it, so colour codes and long lines do no harm.
- Looking it up at the write only: holds. A load must not depend on a kept file; P.1 checks the files later. S1-2's `checkPath` still opens a path at load, but takes an absent file, so a lost file does not block; the test row "loads after the file is gone" guards it.
- A lost file at the write itself: no text (N3).

## New findings, all in text the fix round wrote

**N1, blocks P2. A corrected or withdrawn run leaves a pass alive.** RUN-1 `finished`; EVD-1 names `run: RUN-1`; RES-1 `passed` with `evidence: [EVD-1]` and no `run`. The executor corrects RUN-1 to `timed out`. `history.go::cascade` follows `From` alone; RES-1's `From` is [EVD-1], and EVD-1 has none, so both stay live: a pass on a cut launch, against "no result outlives its proof". A new `passed` on EVD-1 is accepted too, since EVD-1 still points at the old row. The other way round, a launch corrected to `finished` stays refused through EVD-1, with the advice to correct it. In P2 point 7, `derivedFrom`:

> `history.go::derivedFrom`: for `results`, `run` and every id of `evidence`; for `evidence`, `run`. So when a run is corrected or withdrawn, the captures that name it and the results that rest on either become stale and are written again.

The test row "a capture withdrawn: ..." ends: "A run row revised, and one withdrawn: its result, the capture that names it, and a result that names only that capture are stale." Section 4 of the seams file, row `tools/record/`, gains "and for `evidence` its `run`".

**N2, blocks P2. The cut launch's own output, added as a capture with no launch.** RUN-1 `cut`, file `evidence/out.txt`. EVD-1: `path` the same file, `stand`, `build`, `build_from`, no `run`. The same file with the same sha256 is allowed, so `passed` with `evidence: [EVD-1]` is accepted without a `quote`. In P2 point 4, `passed`, after "is exactly `finished`":

> An `evidence` row that names no `run` but keeps the file of an earlier `runs` row (the comparison of point 5) counts as naming that row, the latest one if there are several; whether that row is live is not asked, so a load judges as the write did.

Test: this input is refused, and the text names RUN-1.

**N3, does not block. The quote is looked up in whatever the file holds now.** RUN-1 `timed out`, `out.txt`. The narrower launch is written over `out.txt` and not yet recorded; `passed` on RUN-1 with a line of the second launch is accepted. Q21 asks for the launch's saved output. And when the file is gone, `quoteStands` has no text. In point 6, after "line ends read alike":

> The bytes are first compared by `record.Digest` with the run row's `sha256`. An absent file or another digest is refused: `quote: <file> is no longer the output <RUN-n> was measured on; put that output back, or withdraw <RUN-n> with factory record stale and launch the check again; or write result unknown with why`.

The signature gains the stored sum: `quoteStands(s local.Store, quote, file, sum string) error`. Test: the file written over after the run row, and the file removed: both refused.

**N4, does not block; tell the builder of step 1 now. The fixture form is incomplete.** Point 8 names the file, `ended`, the links and `why`, but `proofShape` also asks the fields P1 marks "yes". A fixture run written by point 8 alone is refused at step 4 with `command is needed`. After "saved under the request's `evidence/`" add:

> and have every field P1 marks "yes", with `build_from` unless the build is unknown; an `evidence` row has `shows`, and `run` or its own `stand` and `build`

**N5, does not block. Two places where S1's file differs.**
- S1-2, fixtures, says "P2, point 7"; the form is now point 8.
- S1-6 gives `exit_check` as a reader to "a `ref` or `refs` type". P1 also gives it to `results.obligation`, whose type is `obligation`; P1 is right, `trace.go::resultGap` reads it. S1-6 should read "a `ref`, `refs` or `obligation` type".

**N6, does not block. `proofShape` is estimated at 68 lines in one function**, over the forge's limit of about 60. In point 4 write: "`proofShape` only chooses by section: `launchShape` for `runs` and `evidence`, `resultShape` for `results`."

## Seam notes

- `runs`, `evidence` and `results` in P1 and S1-6 agree field by field, `quote` included; the known words of `ended` are the three P3 names.
- D-1 keeps a pass shown inside a cut launch in `save.json`'s `passed` and counts it apart in the answer; P3's "Count apart" agrees.
- Nothing a thin node needs went to the later file: it holds P4, P5, the ruled forks with their reasons, the cards' texts and r2's block.
- Limits the part names itself, not findings: a quote that shows another check, a file made by hand.

## Trail

- Read whole: the part file, its first review, the later file, the seams file, S1's r3 file; at the head `record/{files,fields,history,edit}.go`, `local/store.go`, `paths/paths.go`; in part `record/storage.go`, `exit_check/trace.go`, `record-schema.yaml`; P2 and P3 of r2. S2, C and D by grep on the shared names.
- N1 and N2 are traced through `derivedFrom`, `includeRefs`, `cascade`, `Revise` and `append` as P2 changes them; nothing was run, since P2 does not exist.
- `Store.Digest`: `grep -c` gives 0 in the seams file, 0 in S1, 1 in P (section 8, where it says the function left); control `fileStore`, same files: 3, 2, 5.
- Not checked: line counts and costs beyond N6; the later file as design.

part P: blocker -- it becomes `fit` when N1 and N2 are entered as worded; N3 to N6 go in with the same edit; build steps 1 to 3 need not wait
