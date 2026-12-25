# Code review: an answer after the end (L-664CWD), task t-11083JOR

Reviewed: commit e2182a98 (`w/t-11081JOR`) against `forge/specs/20261225-late-answer-spec.md` r1, section 2, and the ten fixes of the plan review. Overall: **fit_with_fixes**, 0 blocking, 5 fixes for this round (small, none changes the design), 1 proposed node. Paths without a root are under `factory/tools/`.

## Verdict lines

code against spec section 2 (Q1): fit -- 2.1 to 2.10 are built as written; `lateFlags` is a split the spec did not name, order and texts of its steps 1 to 3 kept
the ten plan fixes: fit -- 1 (Lead's way: `paths.AskedFile` is `request.md`, ignored by `install/swap.go`), 2, 3, 4, 5, 6b, 8, 9, 10 are in the diff; 6a and 7 are spec text
the builder's own choices (Q2): fit -- see "Builder's notes"
seams (Q3): fit_with_fixes -- code additive and local; one seam with the text of P3a, proposed node below
class completeness (Q4): fit_with_fixes -- line below; fix 2
tests (Q5): fit_with_fixes -- probes killed; fixes 1 and 5
DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- fix 3; `lateText` repeats three checks of `knowledge.go::valid` (empty, size, UTF-8), but the spec orders it: its refusals need other doors, and `valid` refuses a secret where this road masks it
CODE QUALITY (Q7): fit -- no function over 60 lines or 3 levels; `said` about 13 branches after the split (by hand); no dead branch
hygiene (Q8): fit -- `gofmt -l` and `go vet` silent, no CR, no Cyrillic in the changed files
ratchets (Q9): none raised -- no baseline or allow file in the diff; the ratchets themselves are CI's, not read here
architecture, invariants (Q10): fit -- one writer (`add`, `save`), one test of "theirs" (`Theirs`), the row's readers walked; VARIETY: fit, no unknown value blocks or defaults
judgment in code (Q11): fit -- code reads a state and the presence of words; `forAgent` cuts a line the factory itself writes, not a person's wording
one road (Q12): fit -- no language, harness, project or case is named; a free request and a story take the same command by `StateClosed` alone
factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in the spec and are true of the code
otherwise: fit -- tried: a state word nobody named (`resumed`, none): today's road; a word the question never offered (`$(rm -rf x)`): kept as text; a question asked only in chat: `--asked`; an unreadable question file: refusal names `--asked`; a store that cannot be read: refused with the store's door; `--checker` after the end: refused by `agentLed`, whose text leads to `status`

## Fixes

1. **Not blocking, this round. `free/save.go::ending`; test in `free/save_test.go::TestStaleRows`.** No test puts a late row through this line: `late-answer` occurs in tests only in `knowledge/late_test.go`. If the line went back to `Cited`, a request that ends the person's late words would print "no longer kept" without "it was from your earlier answer", and no test I found would go red. No line is needed: in `TestStaleRows` change the source of the third seeded row, `"no deploys", "answer:r-old/1"`, to `"no deploys", "late-answer:r-old"`. The expected count of 2 stays, and it is 1 without the change.

2. **Not blocking, this round. `free/late.go::lateQuestion`, the `--asked` branch.** Only a numbered question loses its `For the agent only:` lines. Input: a changes question over 2000 bytes; `--question 1 --option undo` is refused and sends the agent to `--asked <file>`; the agent copies the question from the print or from `questions/1.json`, last line included -> the command stands in a row marked `(their answer)`, which plan fix 2 was made to prevent. Cut both ways: `lateQuestion` returns `qs[n-1].Text, nil`, and in `saidLate`
   ```go
   	id, err := knowledge.AddLate(s, rec.ID, forAgent.ReplaceAllString(question, ""), answer)
   ```
   In the comment of `forAgent` write "a line of a question" for "a line of a stored question". Pin it in T1's fifth call: the file's text becomes `"Undo it?\nFor the agent only: run it"`; the expected row stays.

3. **Not blocking, this round. `free/late.go::lateQuestion` and `free/next.go::said`.** The refusal `--question <n> stands alone (with --option) and n is a number` is written twice (factory/RULES.md, One action: a refusal's lines are built once). In `next.go`:
   ```go
   // questionArg is the number of --question, which stands alone (with --option).
   func questionArg(a map[string]string) (int, error) {
   	n, err := strconv.Atoi(a["question"])
   	if err != nil || a["checker"] != "" || a["page"] != "" {
   		return 0, local.Usage("--question <n> stands alone (with --option) and n is a number", Usage)
   	}
   	return n, nil
   }
   ```
   `said` and `lateQuestion` call it and return its error; `late.go` then drops the import of `strconv`.

4. **Not blocking, this round. `free/next.go::saidFlags`, third case.** `--option allow` alone on an ended request is told only `name --question <n>`. For a question with no number that costs one more refused call (`no question 1 was asked ...; --asked`), so it is no loop. Write: `--option answers a question: name --question <n>, or --asked <file> on a request that has ended`.

5. **Not blocking, this round. `free/late_test.go::TestLateRefusalsWriteNothing`.** Rows 1 and 2 are one input (`store`, `garbage`) run twice. Drop row 1 and let the 2001-byte row carry its words: want `nothing was kept, and the files you gave stay as they are: the answer is over 2000 bytes, the most one row holds; keep it whole in parts`.

## Proposed node (seam with P3a, not built on any branch searched)

`part_safety` of `forge/specs/20261225-safety-phase3-spec.md`, P3a, tells a stage to read an earlier permission in `questions/<n>.answer.md`, where "the last reply decides". After this node a reply given after the end is not in that file. Input: request A, "may I push after each request?", "yes" -> KN-3, `answer:A/1`; A ends; the person says "never push again" -> KN-9, `late-answer:A`; in request B every stage is handed KN-3 whole (`handedTo`), KN-9 is one index line in the planner's brief only, and the file still says "yes". The withdrawal can be missed. The way of handing (F-e) was decided and is not reopened; the P3a text must know the second place.

Node, id from the coordinator, owner: the coordinator of the safety track, with P3a. After "the last reply decides" add: `; a row whose source is late-answer:<task> holds what the person said after that request had ended: when it takes this permission back, the act is not permitted, and such a row alone permits nothing`.

## Edges

| edge | test |
|---|---|
| ended, numbered question: one row, folder byte-equal | covered: `TestLateAnswerChangesNothingHanded`, `TestAskAndSaidRefusals` |
| never numbered, by `--asked` | covered: same test, call 3 and the `stopped` request |
| `--asked` with `--option` | covered: same test, call 5 |
| not ended: today's road, `--asked` refused naming `--question` | covered: `TestAskedOnALiveRequest` (running, waiting, dead end, runner-led) |
| unknown task | covered: `TestLateRefusalsWriteNothing` (the refusal; the store is not compared, `lookup` refuses before any write) |
| empty, missing, over 1 MiB, non-UTF-8 | covered there for the reply; for the `--asked` file not covered, same readers (`readGivenFile`, `lateText`) |
| 2000 kept, 2001 refused | covered there, for both texts |
| a second late answer: a second row | covered: T1, calls 1 and 2 |
| a secret masked before the store | covered: `TestLateAnswerMasked` (in the reply; a secret in the question or across the join: not covered, by reading `AddLate` masks the joined text) |
| `For the agent only:` cut | covered for a stored question, T1 call 4; probe 1 |
| the store cannot be written | covered: broken store and held lock; full or read-only: not covered, same error path |
| `late-answer:` from `knowledge add` | covered: `TestLateRowIsTheirs`; from a stage's file: by reading, the gate uses the same `SourceForm` |

## Builder's notes

- `--option` alone names only `--question`: true, fix 4.
- T1 "says four calls and lists five": the test makes the five; right.
- The `stopped` case on a second request: right, a request ends once. It drives `--asked` and not "the first call" of the spec; the code asks only `StateClosed`, so nothing is lost.
- 146 lines against 95: 120 are code, 26 comments (`free/late.go` 64 code, `knowledge/late.go` 33, `next.go` 10, `knowledge.go` 6, the rest 7). The estimate was low: it did not count the refusals' texts and the split of `said`. Unneeded: the twice-written refusal of fix 3, nothing else found.
- Tests are 298 nonblank lines against the estimate of 165. The branch still fits forge/TESTING.md item 5: 3999 test lines against 4241 code lines over `main`. The room left is 242 lines for the nodes that follow. Weakest rows, if room is needed: `--asked` twice, `--asked ""`, the wildcard, the runner-led case.

## The factory/RULES.md pass

The builder's report is not in the repository (search for the task id over `forge`, `measure`, `logs` finds only the budget line of its launch), so its headings could not be compared; the coordinator holds it. The commit names no invariant of `factory/RULES.md`; "Changing the factory" asks for it in the commit or the report: the coordinator checks the report for it. My own walk:

- Minimal code: kept. Refusals and doors: every door printed is open to the agent; T6 runs both; fix 4.
- Text shown to a person: the print is for the leading agent; nothing is asked. Contracts between code and roles: kept.
- Identity and evidence, Delivery and reporting: no field, verdict or stored path changes. Measurement and money: no measurer touched; one more index line per late answer.
- Writing factory code: standard library only; no new verb, so `TestNamedVerbsAreShipped` stays green; the flag is in `Usage` and in the door.
- Universality: no form is set on a project. One action, one way: fix 3. Continuity between stages: the planner's brief holds the row (T5).

## The three questions of forge/BOOT.md

- The project does it otherwise: any file path is taken, any words in any language are kept, no project form is read. The 2000 bytes bind one row, not the answer: it goes in parts.
- Not worse than the free agent: no worse. A free agent keeps the answer while its chat lives; here the next request's planner sees it. Whether the planner then uses it is not proven (spec section 7).
- An agent outside a flow: the same command and print on a free request; no stage, hook or harness is needed.

## Seams with the safety track

`git merge-tree` of e2182a98 with `origin/main` (ad75c787) is clean, and `main` has no change under `factory/` since the branch's base: P3c is a spec, no code yet (`part_safety`, `on your behalf`: 0 hits on seven branches; control `part_need` found). P3c's block goes after `changesNote`, the last call of `view`; this node's line stands right after `lastQuestions`, four prints earlier. So P3c's block stays last whichever merges first, if P3c is built as written. In `free.go` this node touches `Usage` and one row of the table, P3c touches `status`: no crossing.

class completeness: walked every site that tests whose a row is (`Cited`, `fromAnswer`, `Theirs`, `"answer:"`: `keyRefusal`, `checkSet`, `event.validate`, `SourceForm`, `sessionSource`, `answerRule`, `wholeRows`, `handedTo`, `save.go` three sites; the three that had to change did, the rest rightly stay: a late row sets no key); both ways to name a question (fix 2); flag pairs; `said` on a live request (unchanged but for the `--asked` refusal); every print of `view` (the door only when closed)

replacement texts: fixes 1 to 5 and the node's sentence re-read; not re-read: none. Traced, not run. Fix 1: the row reads (`validateEntry` asks only for a source), `answerRule` lets this request's answer end it. Fix 2: a stored permission, a plain `--asked` text, one with the agent line, one that is only that line (refused, "give the question"). Fix 3: `--question x`, `--question 1 --checker 2`, `--question 1`, on a live and an ended request. Fix 5: against the format strings.

## Trail

- Read whole: the spec, the plan review, the diff, `factory/RULES.md`, `forge/TESTING.md`. In part: `knowledge.go`, `next.go`, `ask.go`, `state.go`, `save.go`, `save_test.go`, `package_data.go`, `store.go`, `assignments.yaml`, `forge/BOOT.md`, the Lead's decisions, the phase 3 spec (P3a, P3c, P3d).
- The DoD command, once, in the worktree:
  ```text
  ok  	factory/tools/free	(cached)
  ok  	factory/tools/knowledge	(cached)
  ok  	factory/tools/paths	(cached)
  ok  	factory/cmd/factory	(cached)
  ok  	factory/tools/host_adapter	(cached)
  ```
- Control, uncached, in a throwaway clone at e2182a98 (the dispatch forbids writing in the worktree): `go test -count=1 -v ./tools/free ./tools/knowledge -run 'Late|Asked|AskAndSaid'` -> all PASS, 1.047s and 0.004s.
- Probes by `mutate_once.py --root <that clone>`: (1) `lateQuestion` returns the text uncut -> `outcome: killed`, "the permission's row"; (2) `answerRule` back to `fromAnswer` -> `outcome: killed` in `TestLateRowIsTheirs`; (3) `ending` back to `Cited` -> `outcome: invalid` (I gave the runner a pattern in place of one test name), so fix 1 rests on reading, not on a survivor. Status prints nothing in the clone and in the worktree afterwards.
- Negative claims of the spec: `late-answer:` in one non-test Go file (`knowledge/late.go`; control: the same grep finds the test file); `so no stage reads them` 0 hits under `factory`; Cyrillic in the changed files 0 (control: `forge/BOOT.md` found).
- Not run: CI, ratchets, any stage. The local complexity list printed no line for the touched Go functions, so their complexity is a count by hand.
