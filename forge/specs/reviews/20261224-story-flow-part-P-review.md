# Review of part P, revision r2 (t-10999CWD)

Plan gate on `forge/specs/20261224-story-flow-part-P.md` at a3bc204a, against the seams file v4, S1, S2, C, D (seams only) and the code at `origin/w/story-flow` = 70f772a5. The wordings below are proposals; the rulings are the Architect's.

## Verdicts

part P: blocker -- six blocking findings, F1 to F6; all are text changes, none changes the design
failure_class: capability -- F1, F2, F4, F5, F6; F3 comes from section 9, written after the draft
1 the four items: fit -- all done; P.1, P.3 and P.4 at `reds` over the whole record hold
2 section 9: blocker -- Q3 (F3); Q4 not blocking (F7); Q9 fit
3 thin nodes: blocker -- P2 is not buildable from the draft: refusal texts are missing or unreachable (F2)
4 seams: blocker -- P3's `report` line contradicts PF-2 and D-1 (F4); P1 against S1-6, C and S2 fits
5 RULES.md: blocker -- Refusals and doors (F2); the brief does not name what the gate requires (F1, F6)
6 builder's guess: fit_with_fixes -- F2, F8, F9, F10
P1: fit
P2: blocker -- F2, F3, F5
P3: blocker -- F1, F4, F6
P4: fit_with_fixes -- contradicts no ruling; F12
P5: fit
P6: fit
one road: fit -- no language, runner or project name reaches the mechanism; one writer verb, one file rule
factory node: fit_with_fixes -- the three answers stand in section 5 for the whole part; "not worse than a free agent" fails until F1 and F6 are fixed
otherwise: fit_with_fixes -- tried: `ended` "completed" (F1), a silent runner and an output that is a folder (F2), `build` "unknown" with no colon (F9), a product that needs no stand (F11), result word "skipped" (F2)
VARIETY: fit_with_fixes -- unfamiliar words are kept; what blocks is an unexplained refusal, not a value
DUPLICATION AND CONSISTENCY: fit_with_fixes -- `Store.Digest` would be the third streamed sha256 after `changes.go::hash` and `install/tree.go::fileDigest` (F3); the path comparison repeats `paths.Same` (F10)
CODE QUALITY: n/a -- a plan
Tests: fit_with_fixes -- strongest first and sourced; missing rows in F13
class completeness: walked for F1 -- every needed field and closed form of P1 against P3's text; for F2 -- each type `fields.go::scalar` refuses; for F5 -- run, capture, capture of a run, withdrawn, revised
probe: none -- a plan gate, no new behaviour

## The four items

- Item 1, done as ruled: four sides, `attempts`, `question`, `where`, no `writer: tool`, P6, the folder rule in `proofShape`. The path's conversion was done otherwise (`os.OpenRoot(s.Project)`); Q3 now overrules it (F3).
- Item 2, done as ruled: the requests are a pointer, `resultGap` is S1's, the `product` line uses empty rows.
- Item 3, done as ruled. The placement holds. R8 lets P state the stages; A1 makes `reds` the record's last check; `reds` has no group, so `Input.Rows` holds every row; S1-1 gives `reds` the optional leaves `runs`, `evidence`, `results`, so each door can be used there. `plan` leaves no run or evidence row.
- Item 4, done as ruled: P2 stands at step 4 after N2, the forks as in section 5.

## Findings

**F1, blocking. The brief never says the one word a pass depends on.** P2 accepts `passed` only when `ended` is exactly `finished`. P3 names `timed out` and "cut", never `finished`. `ended` has no enum, so S1-5's `leaves` slot, which prints "fields, types and closed words", cannot show it. Input: a green launch recorded with `ended: "completed"` -> every `passed` on it is refused. The same holds for `stand: none: ...` (needed by every unit test), `build_from`, evidence without a run, and `why`. Replace P3's first paragraph:

> Send each launch's output to a file of its own under `%(task)s/evidence/`, never through your own context; read it by searching for a test's name or the summary. Then add one `runs` row, the `evidence` rows and, in a next call, the `results` rows with the ids you got. `ended` is `finished`, `timed out` or `cut`, else your own word; only a `finished` launch can carry a `passed`. `exit_said` is what you saw, or `none`. `stand` is the project's name for it, or `none: <why none is needed, or what you tried>`. Copy `build` exactly from the product itself (the project knowledge names how; else a version route, the page, the package, the commit the stand was started from), and say in `build_from` where you read it; read it again after a restart or a deployment. What you cannot establish is `unknown: <what you tried>`. An `evidence` row names its `run`, or its own `stand` and `build`. `passed` and `failed` need a launch's output or a saved capture; `not run` and `unknown` need `why`.

(`<request folder>` was no slot: entered word for word it would be printed as it is.)

**F2, blocking. Most refusals have no text, and the promised door is not reached.** The draft promises that each refusal "names the field and its way out", but gives texts for three. Worse, `fields.go::checkContent` calls `field` before `proofShape` and `attachDigest`. Run on the branch: a path `/tmp/out.txt` or `../out.txt`, a secret in a text field and a word outside an enum are all refused as "expected path (text); door: check record-schema.yaml and use existing references". So "copy there a file kept outside" is never printed, a `command` holding a token is refused with no word about masking, and `result: skipped` gets no list. Add to P2, point 3, and to its owns `fields.go::field`:

> `field` says why, by the kind of refusal. A path: `<field>: name one ordinary file inside the project by its path from the project's root; copy a file kept elsewhere to <request folder>/evidence/, and of a folder keep its log or an archive`. A secret: `<field>: mask the secret value, then add again`. A closed word: `<field>: use one of <the enum>; your own word goes into why`.
> `runs`, `evidence`: `<field> is needed: <its meaning in P1>`. `build_from is needed: the command or place the build was read from; or write build as unknown: <what was tried>`. `evidence needs run, or stand and build`.
> `results`: `<result> needs why: one sentence`. `failed needs a launch's output or a capture that is not empty; way out: save what you saw to a file under <request folder>/evidence/ and name it`.
> `passed`: `passed needs a launch whose ended is finished and whose output is not empty, or a capture; <RUN-n> has ended "<word>", <n> bytes; way out: correct that row if the launch did finish; run again in parts that finish; a runner that is silent on success: run it with its verbose output; else write result unknown with why`.

With these texts each refusal is a gate the frame asks for ("an unknown result is never green") or a missing join. A free request asks for a file per done action in the same way (`free/gates.go::evidenceFault`).

**F3, blocking (Q3). P2 still changes `local/store.go`.** Replace point 1:

> 1. `proof.go::measure(s local.Store, value string) (sum, size string, err error)`, about 10 lines: S1-2's `files.go::fileStore` gives the store and the name, `Store.Read` the bytes, `record.Digest` the sum, `len` the size. No limit: an output is never cut. An absent file returns `fs.ErrNotExist`. `tools/local/store.go` does not change.

The price: a file is held in memory while it is measured; when C8 exports `changes.go::hash`, streaming can come with it. Follow it through: P2 owns loses `factory/tools/local/store.go (one function)`; the section 3 row loses `local/store.go::Digest`; in point 4 "calls `Store.Digest` with the project path" becomes "calls `measure`", and the clause on `cases` becomes "`cases` keeps the digest S1-2 attaches at step 1"; section 10 loses the `local/store.go` row, and its `cases` row reads "S1-2, step 1". PQ-1 becomes "ruled: Q3". Two leftovers for the Architect: S1-2's "P2's `Store.Digest` too" becomes "P2's `measure` too"; the seams file still names `Store.Digest` in R10 and section 4.

**F4, blocking. Two lines of one report brief disagree.** P3: "Name every result shown on an unknown build ... as not proven for the current build." D-1: "A pass on a stand whose build nobody could read stands" (PF-2, a). A project with no version route gets every pass counted as not proven by one line and proven by the other, and the verdict turns on which is followed. Replace P3's `report` text:

> An exit (`exit_said`) is the agent's word: do not write it as measured. Cite a result by its `why`, its evidence file, its stand and its build. A pass on a build older than the latest one read on its stand is not proven for the current build.

**F5, blocking. A pass rests on a cut launch when the executor leaves `run` out.** Input: RUN-1 `ended: cut`; EVD-1 with `run: RUN-1` and the same file (the draft allows it); a result `passed` with `evidence: [EVD-1]` and no `run`. The draft reads `ended` only "when `run` is named", so it is accepted, against its own invariant "a launch that did not finish never shows a pass". In point 3, `passed`:

> when no `run` is named, at least one `evidence` row whose `bytes` is not `0` and which names no `run`, or names one whose `ended` is exactly `finished`.

**F6, blocking. Nobody tells the executor what to write for a pass printed before the time limit.** P3 says only that results the launch "did not reach" are `not run`; P2 refuses `passed` for those it did reach. Input: 150 of 200 tests printed PASS, then the limit -> 150 refusals the brief does not foresee, and "one narrower launch (one file, one test)" cannot cover them. Replace the first two sentences of P3's third paragraph:

> A launch that hit a time limit is a `runs` row with `ended` `timed out`. It can show a `failed`, never a `passed`: launch the rest again in parts that finish (a file, a test, or a longer limit you may set), the passes it had printed included. Until then those are `unknown`, and the checks it did not reach are `not run`.

A free agent would count the 150. The alternative, accepting `passed` on such a launch when `why` quotes the test's own line, is cheaper but gives code nothing to check; the choice is the Architect's, and the thin pass shows how often it happens.

**F7, not blocking (Q4). Fixtures.** Replace point 7:

> 7. Fixtures. From step 1 on, every fixture row of the three sections has this form: `runs` and `evidence` name a file the test saved under the request's `evidence/`; a run has `ended` `finished` where a pass rests on it; `passed` and `failed` name a run or evidence row; `unknown` and `not run` have `why`. The builders of steps 1 to 3 write them so; P's builder changes none, and a fixture P2 refuses is a finding against its step.

In section 3's step 4 row "the fixtures of P2 point 7" goes, and P2's owns loses "and the fixture lines named below"; PQ-2 becomes "ruled: Q4". S1-2's fixture line does not state this form: its own fix round adds a pointer to this point.

**F8, not blocking. A withdrawn capture leaves its pass alive.** `primaryRef` returns `run` alone, so `record stale` on EVD-1 leaves a result that rests only on it. Replace point 6: "`history.go::derivedFrom`: for `results`, `run` and every id of `evidence`. Invariant: no result outlives its proof." `includeRefs` already takes a list.

**F9, not blocking. `unknown` in another spelling becomes a known build.** `build: "unknown"` or `"Unknown:no route"` with a `build_from` passes as a build's name. Add to point 3: "The word before the first colon, trimmed and without case, decides: `unknown` in `build`, `none` in `stand`; with nothing after it the row is refused."

**F10, not blocking. Left to a guess in P2.**
- The request's folder: "the one expression S1-2 leaves" has no name in S1-2. Write: `paths.WorkRel(s.Project, s.Work, "free/" + <the header's request>)`, which exists.
- `needsDigest` must also name `runs` and `evidence`, or `attachDigest` returns before measuring; P2's owns omits it.
- The same-file rule "compared without case" confuses `A.log` with `a.log` on Linux and misses a second spelling. Write: "both reduced by `paths.Rel` from the project's root and compared by `paths.Same`". Its text gains: "; if RUN-1's own output was overwritten, withdraw RUN-1 with factory record stale".

**F11, not blocking. A product that needs no stand** (a library, a command-line tool) is told to record `unavailable`. In P3's `product` line write "No stand can be reached:" for "No stand:", and before it: "A product that needs no stand: `stand` is `none: <why>`, and the command is the one that shows it starts."

**F12, not blocking, for the redraft of P4.** P.2 alone looks at its own stage. One timeout in `tests` and a second on the same checks in `reds` is seen by no gate. Place it at `reds` over the whole record like the others. By Q6 the "at the exit of" column becomes the cell `stages`.

**F13, not blocking. Test rows to add to P2:** F5's input refused; `failed` with no proof refused; `not run` without `why` refused; `evidence` with neither `run` nor `stand` and `build` refused; a path outside the project refused with the words of F2; F8's withdrawal. If the budget binds, drop first the row on `sha256` from a caller: `TestLocalFiles` holds it for `cases`.

**F14, for S1-2's fix round, found through P2's use of `fileStore`; not blocking for P.** Both run:
- `paths.Place` cuts at `#`, `::` and a trailing `:<digits>`: `evidence/run#1.txt` resolves to `evidence/run`. The file is refused as absent or, where `evidence/run` exists, another file's digest is stored. Fix: `fileStore` joins the value to the project's root itself and uses `paths.Rel` for the bound.
- `store.go::validate` refuses a first name `factory.*`. With the store on the file's own folder the first name is the file, so `factory.log` is refused as "the installed package is read-only". Q3's form moves this fault from folders to files. Fix: S1-2 names this case and its test.

## Seam and class notes

- P1 against S1-6: `runs`, `evidence` and `results` agree field by field, types included.
- C: the four sides on evidence "no link names" agree with C6; `failed` and `test_files` in P4 agree with C8.
- S2: every field N5's `needs` names exists in `results`; P.2 agrees with N10; the signature is R8's.
- Q9: the only enum of P is `results.result`; its member `unknown` takes the rest, so it may stay closed. `ended`, `purpose`, `exit_said`, `stand` and `build` are open.
- The other points of section 9 ask nothing of P's text.

## Spot-checks

- `git diff --stat 779925c7 origin/w/story-flow` over `tools/record`, `exit_check`, `local`, `rows`, `paths` and the story's data files: only `local/options.go`, its test and `rows/testdata/briefs/golden.json` differ, so what the draft read there is the merged head.
- Names present at the head: `attachDigest`, `checkDigest`, `primaryRef`, `checkContent`, `rowIndex.ref`, `storyLimit`, `resultGap`, `runRates`, `evidenceFault`, `ordinaryPath`, `paths.Rel`, `TestWriterColumn`, `TestLocalCoverage`, the two `pending` rows. `fileStore`: 0 hits, as expected (step 1); control `attachDigest` 2, same command.
- `finished` in P's draft: 11 hits, none in P3's text (the same grep over P3's lines alone: 0); in S1's draft 1, "unfinished", about the list of requests.
- `TestZZ` (mine, in a scratch copy of the head) printed the refusals quoted in F2 and both facts of F14; `TestLocalFiles` and `TestWriterColumn` passed in the same run.

Not checked: the draft's line counts and costs, the page and knowledge-key names P5 and P6 cite beyond `build_identity`, `reset`, `sharing`, `screenshot`; symbolic links in the middle of a path under `fileStore`; nothing of P2 exists to run.

## Trail

- Read whole: the draft, the seams file, the frame, S1, S2, `factory/RULES.md`; at the head `record/{files,fields,history,storage,edit,story,contract,details,trace}.go`, `exit_check/trace.go`, `rows/schema.go`, `data/{record-schema,stages,empty-outcomes}.yaml`.
- In part: C (C1, C2, C7, C8, grep on sides and results), D (D-1, grep), the seams re-review (its end), FACTORY.md (time limits, stands, builds), `local/store.go`, `paths.go`, `free/gates.go`, `changes.go`, `install/tree.go`, `record_test.go`, `check_test.go`, `assignments.yaml` (`part_runs`). The first seams review was not opened.
- `go test ./tools/record -run 'TestZZ|TestLocalFiles|TestWriterColumn' -v` in `scratchpad/t-10999CWD-1`: `ok factory/tools/record 1.672s`. No file of the repository but this one was written.
