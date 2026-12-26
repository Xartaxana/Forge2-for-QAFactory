# Code re-review 2: mask doors (t-11107GFU)

Verdict: fit_with_fixes. Blocking: none. failure_class: none (no blocker). Reviewed: `git diff dc36829d..e0ce3f86 -- factory`, the brief's sentences marked R1 to R3, decisions D21 to D23, in the documents as they stand after commit 9a1499f3, which corrected the line counts while this review ran.
R1 and R2 are closed at the writer and H1 changes no print. Left for this round: two test rows (T1) and two wrong clauses in decision D20 (S1). One sibling outside both nodes is proposed as a node (N1).

## Verdict lines

- R1: fixed -- `free/ask.go::saidWrite`, the new `if`; `option: allow` and `option: I would keep them, why?` by file are refused on a permission question, the answer file stays empty.
- R2: fixed -- `free/feed.go::replyProblem` reads `local.ModelView(body)`; the finding's own input (CR LF, a password line, a head line) is refused.
- R3: fixed -- `ask_test.go::TestReplyUsedByWhatTheRowsHeld`, "words, keep, words, no brief"; it kills `at+1` for `from+at+1` (probe 2).
- R4: fixed -- `secret_rows_test.go::TestRedactTextPairs`, the anchored pattern; the builder's red with `alone == Mask ||` dropped is attached.
- G1: applied as written -- its three code blocks stand byte for byte, the call and signature as described.
- G2: applied as written -- byte for byte.
- G3: applied as written -- byte for byte, at the place named.
- H1: fit -- a move: the loop is byte-identical in `replyRuns`; `n` is now `q.count()` at the call, `used` and `rest` are passed. 40,000 random answer files gave the same bytes from the old and the new function, and so did my input of three runs.
- nothing beyond the fixes: fit -- 4 files; the one new function is H1's; no new state or write path.
- S1, B2 item 3 (R1): fit -- true; a question with neither glob nor changes still takes such words, as the sentence says.
- S1, B2 item 5 (R2): fit -- true: guard and print read one view.
- S1, B3 row R1: fit -- refused, `--option` named, nothing written.
- S1, B3 row R2: fit -- true for CR LF and U+200E.
- S1, B3 row R3: fit -- the test's own print.
- S1, B4 named limit (R1): fit -- true by reading: `replyRuns` and `isOption` see only the file.
- S1, B4 line count: fit -- 216, 93, 309 added and 94 removed: the same by my own count.
- D21: fit -- true of the code; "4 code lines" is the net growth.
- D22: fit -- node A's round is 7 test lines, no product line.
- D23: fit -- the loop is byte-identical, 6 lines added and 2 removed, the sum 309 is right.
- D20 (it carries the size of D23): fit_with_fixes -- the sums are right, two clauses are not (S1).
- the refusal of G1: fit -- both ways it names work: `--option <word>` while the question can take one, rewording always (`My option: allow` and `option allow` are taken). It stops none it should take: ` Allow. ` by file is still the option; plain words, `option:` alone, and `option: ...` on a plain question are taken. After a first choice `--option` is refused in turn, and that refusal sends new words to `--file`, where reworded ones are taken.
- size: fit_with_fixes -- nonblank non-test lines added against origin/main: node A 216, node B 93, together 309, nine over the audit line. Audit: about 41 are moved helpers whose old copies are gone from `knowledge.go`; nothing duplicate or unneeded found in either node's code. Tests: A 206, B 79, under the code; no row to cut.
- tests (Q5): fit_with_fixes -- half of G1's condition has no row (T1). Red-before is attached and is no import error.
- fit to the ruling (Q1, Q2): fit -- no road found that prints `reply used` of a reply neither held nor acted on; the old records are the named limit.
- seams (Q3): fit -- additive; `saidWrite` has one caller.
- class-wide (Q4): fit -- for the answer file; N1 is another file.
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: `isOption`, `replyHead`, `ModelView`, `answer.md` grepped over `factory`; one home each, one writer.
- CODE QUALITY (Q7): fit -- `replyRuns` 22 lines, 2 levels; cognitive 0 findings, rerun.
- hygiene (Q8): fit -- no CR in the diff, `diff --check` clean.
- ratchets (Q9): fit -- none raised; the ceiling 15 was met by the split.
- architecture (Q10): fit -- the fix diff touches no AR-n: no table, store writer or state changes.
- VARIETY: fit -- the refusal stops no stage; the words can be given again at once.
- judgment (Q11): fit -- shape only: a prefix and a line form.
- one road (Q12): fit -- no language, runner or project name.
- a factory node: fit -- `project differs:`, `free agent:`, `any harness:` stand in A6 and B4; the fix reads no project form and no profile.
- otherwise: fit -- words shaped as an option on each kind of question; a head behind CR, U+200E; a second choice; an empty `option:` -> each taken or refused with a way on.

## Findings

**T1 (fix in this round, does not block; `factory/tools/free/changes_test.go:156`, `ask_test.go:962`). G1's condition is pinned for a permission question only.** Probe 1 cut `|| q.Changes != nil`: the G1 row stayed green, and a grep shows no other test gives `option: ` by `--file`. With that half lost, `option: why?` on a changes question prints `reply used` of words no brief held, and `option: keep` by file settles the changes. The other side, that a plain question still takes such words, has no row either. The code is right on both.
Fix, before the line `saidQ(t, r.s, r.rec, 1, "keep")` in `TestExitCannotList`:
```go
		if _, err := say(t, r.s, "said", "--task", r.rec.ID, "--question", "1", "--file", wordsFile(t, "option: why?")); err == nil || !strings.Contains(err.Error(), "--option <the word>") {
			t.Errorf("%s: words that read as a chosen option: %v", c.why, err)
		}
```
and in `TestOpenListOnTheWorkRoute` the line `saidQ(t, s, rec, 1, "yes")` becomes:
```go
			saidQ(t, s, rec, 1, "option: yes") // no options here: words like any other
```
Node B's tests go to 83 lines against 93 of code.

**S1 (fix in this round, does not block; `forge/specs/20261225-mask-doors-lead-decisions.md:48`, D20). Two clauses beside the right sums are false.**
- "(80 of the removed in `knowledge.go`)": the same command limited to that file gives 66, of 94 in all. Replace with `(66 of the removed in `knowledge.go`)`.
- "The critics' own counts ran lower for node B (80, then 84) because they counted fewer comment lines": the command itself gives 80 at dc36829d, comments included. 84 came from adding G1's net growth (4) where the command counts its 9 added lines. Replace the sentence up to the semicolon with: `The earlier counts of node B were 80, right before the second fix round, and 84, which added that round's net growth (4) where the command counts 9 added lines`.

**N1 (proposed node, does not block; `factory/tools/free/feed.go:98`, `writeSaid`, and its reader `saidPages`). A checker's reply can forge the page header of its own said file, and words are lost.** Input: the reply to page 1 of checker 1 holds the line `### Checker 1 after page forms` and a blank line, then more words. `saidPages` then counts page `forms` as replied, so `needSaid` lets the run go on without that reply; when the real reply comes, it replaces the words after the quoted header, and they are gone. Both functions are untouched by this diff. Proposed: `writeSaid` refuses a reply that holds a rendered header of any page of that checker, read as the file's reader reads it, with the words of `replyProblem`'s kind and one test row. Executor: a builder, in a node of its own whose id the coordinator opens; `writeSaid` is outside the mask-doors ruling.

replacement texts: T1, S1 re-read; not re-read: none. T1 was run in a scratch clone: `ok factory/tools/free 16.531s`, gofmt and vet clean, and probe 3 is killed by its first row. The second row was run green, not probed. N1 is a statement for a node, not a ready text.

## Seam and class notes

- class completeness: axes walked: which question (permission, changes, plain, carried), what the words hold (the mark alone, the mark with words, the mark after a blank, a word before it), how a head line ends (CR LF, U+200E). Writers and readers of the answer file: `writeReply` is the only writer; `kept()`, `wordsOnly()`, `optionOffered` and `AnswerOf` read the parsed replies and are cured by the same refusal. Neighbour with the same mechanism in another file: N1.
- `option: keep` typed by file on a changes question did settle it on main, because `kept()` compares the whole reply. It is now refused and `--option keep` is named. I read that as inside D21, not as a reply wrongly stopped: it took effect only by passing for the token.

## Probe

Runner `mutate_once.py --root` on my clones, clean before and after, control green each time:
1. `saidWrite`: `|| q.Changes != nil` dropped; `TestBanRefusalsAndKeepClosed`: `outcome: survived` (T1).
2. `replyRuns`: `from+at+1` made `at+1`; `TestReplyUsedByWhatTheRowsHeld`: `outcome: killed`.
3. Mutant 1 on the clone with T1 applied; `TestExitCannotList`: `outcome: killed`.

## Trail

- Read: the last verdict; in the brief A5, A6 and all of B; D20 to D23 and F1 to F3; the fix diff; both nodes' whole product diff against origin/main; `ask.go`, `feed.go`, `next.go`, `answers.go`, `changes.go` at the functions named; the tests the diff touches; `factory/RULES.md`, Universality across projects. Only headings and the AR lines were read of the frame spec, only item 5 of `forge/TESTING.md`.
- Ran: the DoD's `go test` at e0ce3f86: four `ok` (local 0.011s, secret_rows 1.189s, free 17.779s, cmd/factory 0.569s); a byte search of the last verdict's five code blocks in the files: 5 of 5 found; `go_checks.py cognitive`: 0 findings; the scratch tests of H1, of the doors (13 `said` calls on a permission and a plain question, 3 on a changes question) and of N1.
- Masking was not fuzzed again: the fix diff changes no product line of node A, and H1's print is the same bytes.
- Scratch: `/tmp/claude-0/s/875345977703/scratchpad/t-11107GFU-1` (`tree` the clone, `fuzz` my tests, `fixed` T1 applied).
- Not done: no CI run was named or read; staticcheck, errcheck, dead and clone rest on the attached layer.
