# Plan review: story flow part S (t-11094JOR)

Reviewed: `forge/specs/20261225-story-flow-part-S.md` ("the spec") against the tree at 2a032cb8. The drafted code and texts were applied to a scratch copy of `factory` and run.

**Verdict: blocker**, failure_class: recon (the designer had no shell; `tools/record/proof.go` was not read). Four blocking fixes, B1 to B4. All have their text below and were run in the scratch copy. No redraft is needed: with them written into the spec the build can start. B1 needs one word of the coordinator, because ruling F2 rests on a false premise.

## Verdict lines

- S0 merge: fit -- the merged `gate`, `changes.go` and `brief` stand as section 2 says; `shared-free.json` is unchanged by the merge.
- S1 build rule: blocker -- B3; the rest fits.
- S2 change check: blocker -- B1, B2, B4; the matching, the one question and the dead ends work as drafted.
- S3 safety block: fit_with_fixes -- N1.
- one road (Q12): fit -- one `runsPart`, one safety line, one `exitChanges`; the only fork by flow is where the results are named (plan or record). No language or project name in code.
- factory node: fit_with_fixes -- `project differs:`, `free agent:` and the harness answer stand for S1 to S3; S2's `project differs` is wrong for evidence (B1).
- otherwise: blocker -- cases tried: an `origin` in the project's own word (passed unasked, B2); a build named by the person's place or only by the request (B3); nobody to ask (B3); a test inside a product file (B4); a mode nobody named (carried, right); an `answer` that is no path (names nothing, right).
- VARIETY (Q10): fit -- nothing stops or defaults silently; an unread record names no place.
- duplication (Q6): fit -- `readObject`, `storyRecordOf`, `opened.Match` are reused. For `begins` no equal was seen in the files read (`record`'s `sameName` is private and compares whole paths); no package-wide search was made.
- code quality (Q7): fit -- `ownPlaces` is about 25 lines, 2 levels.
- tests (Q5): fit_with_fixes -- S2-1 cannot be built as written (B1); budget, N2.
- class completeness: axes walked -- path spelling, deletion, no hash, liveness, wildcard, folder, own word in a known field, mode, dead end; neighbours -- the six places, both prints, `changes_question`'s three lines, the four `performer` rows.
- replacement texts: B1 to B4, N1 re-read; not re-read: none.
- probe: none -- plan gate.

## Findings

**B1 (blocks). Evidence outside the request's folder cannot be in the record.** Spec section 4 (rows `evidence.path`, `runs.run`), F2, test S2-1. `record/proof.go::launchShape` refuses both. Input: an `evidence` row with `path` `proof/shot.txt`. Output:
`refused: row 1: path: a run or a capture keeps a file of this request; copy it to .light-factory/free/<id>/evidence/ and name the copy`; the same for `runs.run`.
So the two entries in `ownPlaces` are dead, F2's risk does not exist, and S2-1's "evidence outside the work root" cannot be written. What does exist: `part_save_form` tells the report stage to copy a bug's evidence "to where the request keeps evidence". No row can name that copy, so it is asked about, while the free plan's `outputs` covers it.
Fix in code:
```go
	for _, row := range d.Live("bugs") {
		places = append(places, row.Text("file"))
	}
```
in place of the loop over the map of three sections. Strike the two rows from the field table and the evidence from S2-1 (leave it once among the files asked about).
To rule: a copy of evidence outside the request's folder is (a) *recommended* asked once, as F4's documents are; or (b) passed when its hash equals the `sha256` of a live `evidence` or `runs` row. (b) follows D-131CWD's word "evidence" more closely, but would pass a product file the story edited and then captured, and any empty file. Under (a), say in the spec that D-131CWD's "evidence" is met inside the request's folder only.

**B2 (blocks). An old test that was only run passes unasked.** Spec section 4, `ownPlaces`; section 7, row `origin`. The exception needs `origin` `existing`, but no brief asks for it on a test only run: `performer`/`tests` speaks of "an old test or case you *changed*". The field has no producer for this case, against the spec's own invariant. Inputs tried, both files changed:
`{"test": "tests/old_unmarked.py::x"}` -> `made`; `{"test": "tests/old_other.py::x", "origin": "the project's own"}` -> `made`. The second is an unknown word read as a pass.
Fix, code:
```go
		if origin := row.Text("origin"); origin != "" && origin != "new" && row.Text("action") == "" {
			continue // not said to be new, nor changed by the story (an old one only run): a change of it is asked about
		}
```
Fix, text, in `performer`/`tests` after "an old case also keeps its own id and title in `original`.":
> An old test or case you only ran has `origin` `existing` and no `action`.

Section 7's `origin` row becomes: known `new`, `existing`, none; any other word with no `action`: asked about. Add the second input to S2-1.

**B3 (blocks). Two of S1's texts say something `part_build` denies.**
(a) S1-a always records "the person is asked". In comparison and night nobody is, and `part_build` wants "nobody was asked yet", so that a later request asks. As drafted, the row reaches project knowledge as a false fact and stops the later question.
(b) S1-b: "When the product names none, `build` is `unknown` ... look no further". When a row marked (their answer) names the deployment system, `part_build` lets the stage read it there; S1-b forbids it. The spec's edge "no story sentence forbids it" is false. S1-b also gives no place to a build only the request names, though the spec's word table says `build_from` holds it.
Fix, S1-a whole:
> When the product names none and the person is to be asked how this project names a build, prepare it for the report stage in two `findings` rows: one with `kind` `question`, its text ready to ask; one with `kind` `learned`, that the project's way to name a build is not known yet, with what was tried, its source and its scope `stand:<name>`, and that the person is asked or, when nobody can be asked, that nobody was asked yet. Do not wait for the answer.

Fix, S1-b whole:
> `build` is the answer that "The build under test" above speaks of, copied exactly, and `build_from` says where you read it; read it again after a restart or a deployment. When neither the product nor a way named in project knowledge gives one, `build` is `unknown: <what you tried>` and `build_from` is `the product names no build`, then, as the request's word, the build the request names, if any: that is a complete answer, look no further. The commit of your work folder is not the stand's build.

Traced: product answers; a knowledge command; the person's place; the request's word alone; nothing. `placeShape` reads `build_from` only for emptiness, so each is accepted.

**B4 (blocks). Product code passes through `test`.** Ruling F3 (b) closes `files` only. Input: `test` `src/lib.rs::tests::adds` (a test inside a product file), `src/lib.rs` changed -> `made`: every product edit of that file passes unasked. Code cannot tell; the row can. The last sentence of S2's brief text becomes:
> `test`, the file by its path from the project's root, then the test's name (for a test inside a product file, the name first); `files`, every other file you wrote for it, by its path, never product code, a folder only when all in it is yours.

A name first does not match `begins`, so the file is asked about. The folder clause is for `files` `["pkg"]`, which passed `pkg/one.go`; the free plan's `outputs` carries a like warning.

**N1 (does not block, same round). The sentence of S3 has no clear "these rows".** It follows "a row of `knowledge` in `save.json`", so it reads as the knowledge rows. Replace:
> Where a part of this brief speaks of your record file, it means the rows you add here (at the report stage, `save.json`); what it sends to `questions_open` is, before the report stage, a `findings` row with `kind` `question`.

**N2 (does not block). The test budget is at its limit.** Nonblank added lines over `origin/main` 6760b843: test 4477, code 4516. With the plan (estimate, S0's 12 included): test 4571, code about 4566 after B1. Cut, weakest first: S2-3 becomes one more assertion in S2-2's world; S1-1 and S3-1 share one loop of `TestStoryBriefParts`.

**N3 (does not block). Asked although named, to be said in the edges table:** a `files` entry or case path with `[` (`app/[id]/h.ts`) or a backslash; a `test` spelled `tests\a.py::x`. `begins("src/a.go~", "src/a.go")` is true: add `~` to the refused signs, `"/_-.~"`.

## The edges of the dispatch, tried on the drafted code

| input | outcome |
|---|---|
| deleted file a case names | `left`, printed "(deleted)" |
| no hash | `madeHere` false |
| record broken | `made` empty, all in `left` |
| withdrawn case | `left` |
| `files` `*.txt`, `.`, `../up.txt` | `left`: `top.txt`, `src/a.go`, `up.txt` |
| `files` `tests/data/`, `pkg` | `made`, all in the folder (B4) |
| `files` with an empty text | refused by the record's writer |
| old test, `origin` `existing`, no `action` | `left` |
| test text not beginning with its file | `left` |
| `src/a.go` against `src/a.go.bak`; `tests/a_test.py.bak` against the row's `tests/a_test.py` | false; `left` |
| `./tests/a_test.py::test_x` | `made` |
| `answer` "", ".", "../x", "final message", null | names nothing |

**The question.** Whole stories were led in live, night and comparison with a changed `src/a.go`. To the end: one question, at `report`, in the story's word; live, after `keep`: `resumed gate saved done`, no second question; the other modes: `carried`, `done`. Dead end at `reds` and at `report`: no question, and the print holds `src/a.go` under the stop line. A bug file was listed as a result and never asked about.

**The no-git debt.** It moves to `report`, before the gate row, so `left`'s count from the gate row does not move. The node 5 readers are `reportDebts` and the loop of `TestStoryEndDebtsAfterACut`, which counts on its own: it needs the same skip written there too.

**Free bytes.** `changes_question` with its two lines, and `part_runs` + `part_build`, rendered by the drafted code, equal the base rows byte for byte (4095 bytes). The `tools/rows` goldens and 283's tests stay green. A missing road line is returned as an error: `the row part_road_story has no line 12`; `changesNote` must join `m.err` on both of its returns, the early `done` one too.

## The five red tests

1. `TestStoryDeadEndInAGroup`: wants one debt; the no-git line is now said only at `report`, never reached here.
2. `TestStoryEndDebtsAfterACut`: its own loop counts the no-git debt as a second debt of `report`.
3. `TestStoryEndAfterAChangeAtReds` (A, C): `reportDebts` takes in the no-git line where none is wanted.
4. `TestStoryEndReadsEveryGroup` (never led, then withdrawn): the same.
5. `TestStoryGolden`: `part_safety` stands in all six briefs.

With the spec's corrections, all fixes above and S2-4, only `TestStoryGolden` stays red, as it must until it is written anew.

## Seam and class notes

- Beyond B3 no story row repeats or contradicts `part_build`; "start it" in `product` and the reset in `part_proof` read right beside `part_safety`.
- Sizes in bytes, before -> after the draft: sources 11294 -> 13101, product 18373 -> 21036, plan 22341 -> 24148, tests 24836 -> 27573, reds 21728 -> 24388, report 21171 -> 22978. Section 6's estimates hold.
- The three questions of BOOT are answered rightly: S1 after B3; S2 after B1, B2 and B4; S3 as it stands.

## Trail

- Read: the spec, the brief, D-131CWD; BOOT; `changes.go`, `brief.go`, `story_brief.go`, `opened/match.go`, `changes/changes.go`, `late.go` whole; parts of `run.go`, `ask.go`, `state.go`, `record/{fields,files,proof,story}.go`, `record-schema.yaml`, `stages.yaml`, the named rows of `assignments.yaml`, the story tests. Not opened: part T and `factory/RULES.md`; the invariants were judged as the spec quotes them.
- Premises rerun: the five red tests (reproduced); "a field of type path is one ordinary file from the root" (true, but incomplete: B1).
- Commands, in `/tmp/claude-0/s/533862811576/scratchpad/t-11094JOR-1/factory`: `go test ./tools/free -run 'TestZEdges|TestZBegins|TestZWalk|TestZSizes|TestZFree' -v` (my probes); after the fixes `go test ./tools/free/... ./tools/rows/... ./tools/record/... ./cmd/factory`: `tools/rows`, `tools/record`, `cmd/factory` ok, `tools/free` red in `TestStoryGolden` alone. `tools/collect` and `tools/exit_check` ok on the draft. The five tests of S0 and 283's are green with N3's `~` too.
- Not run: CI, Windows path behaviour, a stage by a model.
