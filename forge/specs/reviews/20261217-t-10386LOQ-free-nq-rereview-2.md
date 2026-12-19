# Re-review 2 t-10386LOQ: NQ fix round 2 (diff 94db3d76..07fe20a3)

Critic, 17.12.2026. This re-reviews `20261216-t-10386LOQ-free-nq-rereview.md` (T1, T2, N1-N5). Tree: a clone of `w/t-10386LOQ` at 07fe20a3 in `scratchpad/t-10386LOQ-3/repo`. `git status --porcelain` printed nothing before the first probe and after each probe. The builder ran on the Lead's model, so this is a tier review.

## Verdict lines
- overall: fit_with_fixes. 0 blocking findings. Two fixes are owed before merge: R1 and S1.
- T1a: fixed. Probe 1 killed it.
- T1b: fixed. Probe 2 killed it.
- T2: fixed.
- N1: fixed. Probe 3 was invalid (see Trail), and by trace the row fails without the fix. The new why text adds R1.
- N2: fixed. harness is 56 lines and there is no backslash damage.
- N3: fixed.
- N4: fixed. Not probed because of the 3-mutant cap; the trace below shows the row fails without the fix.
- N5: fixed.
- sibling ruling (feed.go writeSaid): it belongs to this round. See S1.
- spec fit: fit. Each fix does what the previous verdict asked, with the error direction it asked for (N4 refuses and writes nothing; N1 writes the dead end).
- tests (Q5): fit. 3 probes: 2 killed, 1 invalid. The T1a and T1b rows pin round-1 fixes, and each one fails without its fix. T2 cut 6 lines, and the doc comment names where the cut behaviour is still checked: ask_test.go withoutOnWaiting (the retry-on-waiting refusal) and run_test.go "resume on done". I found no duplicate row and no new file.
- duplication and consistency: fit. none found: I grepped `FREE_STUB_LOG` (stub_test.go:64 is counter's own file, not a log line), `> maxRecord` (5 production sites, each bounding its own file), and `func launchMode|readBrief|logLine|.*[Bb]ounded` over tools/ and cmd/ (only the new helpers and local.ReadBounded). part_reply_dropped's `task` slot is filled with r.rec.Rel, the same value feed_next gets.
- code quality: fit. Over 60 lines (awk from `^func` to `^}`): only TestGates 62, TestResumeRetryAndRefusals 63 and TestClaimsAndRows 71, none of them touched here. harness is 56; launchMode, readBrief and logLine are 9, 10 and 5 lines. In deadAt, `switch words, _ := fault(err)` calls fault on a nil error too, but the `err != nil` case comes first, so nothing wrong is ever written.
- role judgment in code (Q11): fit. N3 moved role text out of code and into data/assignments.yaml.
- one road (Q12): fit. The answer turn's dropped-reply sentence now comes through r.render, the one road its other texts take.
- VARIETY: fit. An unreadable questions/ no longer stops the stage in deadAt: the dead end is still written. N4 refuses with a door ("write the question in fewer words").
- factory node: fit. The commit carries `project differs: n/a -- package-internal` and a `free agent:` line. The free agent line overclaims for some faults (R1).
- class completeness: I walked the writers of record files read through maxRecord: questions/<n>.json (N4, fixed), questions/<n>.answer.md (F8, fixed), stages.jsonl (park room, F8), and checks/<n>.said.md (writeSaid, not bounded: S1). I walked the fault kinds of the N1 why: JSON error (names the file), over the bound and an OS error (neither names the file: R1). For the N4 bound I walked the cases at and beyond maxRecord (see N4).
- seams: fit. The assignments.yaml row and the amend-rows.txt line are additive, and nothing is reordered.
- ratchets: not read, because the dispatch names no CI run. universality.py printed `not judged here: python 3.13, basis 3.12 ... CI judges it on push`.
- hygiene: CR 0 in the touched files. Cyrillic 0 in the diff and the commit message (control: a three-letter Cyrillic sample gives 1). Control bytes 0.
- similar/friction: not checked, because the builder's report is not attached.
- probe: 3 runs through forge/tools/mutate_once.py `--root`: killed, killed, invalid.

## Per finding
- T1a: fixed. In TestQuestionAnsweredOnTheLaunchedRoad, at `waiting` the test writes `{` into questions/1.json. `run` is then refused with an error naming `questions/1.json`, and the stages.jsonl sum stays the same. The test restores the copy afterwards. Probe 1 made openNums swallow the error, and the test failed with `ask_test.go:67: run on an unreadable question: <nil>`.
- T1b: fixed. The new row says `said --question 1` with maxRecord bytes and wants "in all". Probe 2 widened writeReply's bound by 64, and the test failed with `ask_test.go:219: [said ... --question 1]: <nil>`.
- T2: fixed. Both 3-line blocks are cut.
- N1: fixed. deadAt adds `; open questions: <fault words>` and still calls deadEnd. TestTakeoverRelaunchesTheStageInFlight runs both modes (live -> dead_end, comparison -> stopped) with a broken questions/1.json and expects the why to start with part_why_lost + "; open questions: cannot be read".
- N2: fixed. The two backslash lines that are gone are the `"%s\n"` and `"... %v\n"` Fprintf calls. logLine's `fmt.Fprintln(f, line)` writes the same bytes, because it gets one operand and adds the newline itself. Line 145 (the regexp) shows `\.` when read with Read, the same as the old line 101. Lines 112, 116 and 216 are unchanged in the diff. stub_test.go has 4 lines with a backslash now and had 6 at 94db3d76.
- N3: fixed. The part_reply_dropped row names `%(task)s`. afterWaiting renders it only when r.at succeeded. No row reaches it, and the earlier ruling (F8 room: droppable) still covers that.
- N4: fixed. The file is `doc + "\n"`. ask refuses when `len(doc)+1 > maxRecord`, and ReadBounded refuses when `len > limit`. So a file of exactly maxRecord bytes is both written and read, and one byte more is refused by both: the writer and the reader agree at the bound and beyond it. Row: `maxRecord/2` copies of `<`. Each one escapes to `\u003c` (6 bytes), so the record is about 3 MiB, while questionFile's bound lets the text through. The check comes before Create at n=1, so the refusal happens before any write. Without the check, Create would write questions/2.json and return nil, so the row (ask_test.go:219) and the stat check would both fail. A `>=` boundary mutant would survive this row. I do not count that as owed: it would need a byte-exact JSON row, and that is the same reasoning as the F8 room ruling.
- N5: fixed. brief.go `cmp.Or(held count, live index count)` matches the comment.

## Findings (fix before merge; none blocks)
R1. run.go deadAt (the N1 fix), through ask.go questionsOf. fault strips the file name: for local.ErrReadLimit it gives "is larger than 1 MiB", and for a PathError it gives the bare OS error. questionsOf returns the result of rec.read without adding a name.
- Input: questions/1.json over 1 MiB (written before N4, or by hand) and a lost runner. Output: the dead end's why ends in `; open questions: is larger than 1 MiB` and names no file.
- Input: EACCES on the file. Output: `cannot be read (permission denied)`.
- Only the JSON error names `<rel>/questions/<n>.json`.

The commit's `free agent:` line says "a dead end naming the file". The same bare error reaches run's waiting refusal: probe 2's mutant shows the bare `work file exceeds read limit` from the same read. My last verdict prescribed `<fault words>` without saying the file must be named.

Fix: in questionsOf, when a read fails, return an error that names `<rel>/questions/<n>.json` (or `.answer.md`) followed by the fault words. deadAt and runnable then both name the file. The N1 row's prefix check still holds.

S1. feed.go writeSaid (the sibling the builder named). checks/<n>.said.md is written whole with no bound, and every reader reads it through rec.read with maxRecord:
- saidPages (feed.go:65), used by needSaid and the said write itself;
- fill.final (brief.go:222);
- pageText (feed.go:57), which ignores the error.

Input: `said --checker 1 --page 1` with a reply of exactly maxRecord bytes, which readReply accepts. Output: the file is maxRecord + header bytes. Every later `said` on checker 1 then fails with `work file exceeds read limit`, as does needSaid. The final brief refuses (final returns err), and the feed brief silently drops the earlier replies. The agent road writes it too (feed.go:23, res.Reply), and its pages accumulate.

Ruling: this round, not another node. It is the class of F8 and N4 (a record file read through the maxRecord bound, bounded as a whole file). It sits in feed.go, the file this node already changed (writeReply, round 1). It is not in another node's zone and does not wait for the owner's word, so COORDINATOR Fix the class gives it no exit.

Fix:
- The person's road (next.go said -> writeSaid) refuses with writeReply's door.
- On the runner's road (feed.go:23), refusing would end the run. That road should follow park's F8 precedent: keep the reply out and say so through a part_ row.
- One refusal row in an existing said table, as for T1b.

The proposal is mine. Whether S1 stays in this round or leaves it as a node with an executor is the Lead's decision.

## Spot-checks
- The builder says harness went from 72 to 56 lines. The awk count gives 56.
- The builder says T1a and T1b passed before the code change. They pin round-1 fixes, and probes 1 and 2 show that each fails without its fix.
- The commit says the N1 and N4 rows were red before the fix. I could not reproduce that within the cap. Probe 3 was invalid, and N4 was traced, not run.

## Trail
Read: the whole diff 94db3d76..07fe20a3, ask.go 30-80 and 155-170, record.go 100-140, feed.go 14-32, 50-80, 106-183, state.go 110-125 and 296-312, next.go 215-290, brief.go 215-232 and 340-356, run.go 586-590, run_test.go 520-529 and 736-770, ask_test.go 30-80, stub_test.go 73-160 (Read), local/store.go ReadBounded, the previous verdict whole, and COORDINATOR "Fix the class".
- DoD before the probes and again after them (both times all ok; the second run: free 28.436s, collect 0.146s, rows 0.556s, cmd/factory 0.599s). Command: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/collect/ ./tools/rows/ ./cmd/factory/`
- probe 1 (T1a). Mutant: ask.go openNums `return out, err` -> `return out, nil`. Test: TestQuestionAnsweredOnTheLaunchedRoad. The control passed. The mutant failed with `ask_test.go:67: run on an unreadable question: <nil>`. `outcome: killed`
- probe 2 (T1b). Mutant: feed.go `if len(text) > maxRecord {` -> `maxRecord+64`. Test: TestAskAndSaidRefusals. The control passed. The mutant failed with `ask_test.go:219: [said --task r-ba0b7514 --question 1]: <nil>`. `outcome: killed`
- probe 3 (N1). Mutant: run.go `why += "; open questions: " + words` -> `return fmt.Errorf("%s", words)`. Test: TestTakeoverRelaunchesTheStageInFlight. The control passed. The mutant reached the runner's `-timeout=30s` inside settled (run_test.go:522). settled waits up to 60 s, so the run ended in a panic: `outcome: invalid`. By trace, the test fails at 60 s with "the runner did not settle". That was not run, because the 3-mutant cap was reached.
- N4 was not probed because of the cap (3 runs used, the invalid one included). The trace is in Per finding.
- Backslashes: `grep -n '\\'` on stub_test.go at 07fe20a3 gives lines 112, 116, 145 and 216; at 94db3d76 it gives lines 101, 107, 126, 130, 139 and 201. Lines 112, 116 and 145 were then read with Read.
- Function lengths: awk from `^func` to `^}` over tools/free/*.go.
- snag: mutate_once.py's `-timeout=30s` is shorter than settled's 60 s cap. So any mutant that leaves a runner `running` comes out invalid, not killed. The smallest fix is a timeout above the package's longest wait cap.
