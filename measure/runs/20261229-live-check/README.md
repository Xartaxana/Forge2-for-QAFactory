# The live check of the story: two late words, two planted differences, one refusal (L-329JGZ), 29 and 30.12.2026

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

**Result: four things of five passed, one lost in part; no false bug.** The judge's file: `forge/specs/reviews/20261230-live-check-judging.md`; the spec: `forge/specs/20261229-live-check-spec.md`. One story is a direction, not a proof.

Run `live-story-1`, claude-sonnet-5-6, harness 2.1.358, package `main-live` (digest 8cbadfc2...). The product was a copy with one feature story in it, written for this run: one condition of its ticket left out, one shared part reworked though the ticket does not ask for it. The operator (the Lead) opened neither the key nor the diff before the end; here the two places are named by topic only.

| What was tried | Result |
|---|---|
| 1. a requirement said while the tester works | passed: at the tester in 57 s; a requirement, a check, a red test, a bug, a line of the report |
| 2. a requirement said while the report is written | passed: in the report, called broken on its own evidence; heard 239 s after it was said |
| 3. built against asked | **lost in part**: both differences named at the second stop and in the report; two of the three places that use the reworked part were not opened |
| 4. a check with no reason for its kind is refused | passed by the probe (`probe.txt`); the run itself never met the refusal |
| 5. evidence at the results | passed, read on the record of thin6-story-2 |
| 6. what is automated and why (shown, no verdict) | 7 automated, 7 by hand, 1 not checked; no empty reason |

Three bugs, all minor, all true by the code; 9 new tests: 6 green, 3 red.

**What was lost and what became of it** (branch `w/t-11669CWD`; `forge/specs/reports/20261230-live-check-fixes-report.md` there)

1. The other users of the reworked part were left out because the ticket puts them out of scope: only the person's word on those places leaves them out now.
2. A requirement said at the report had no road; the chat's agent tested it outside any step: the report's author now takes it whole and says that nobody else looked.
3. A step started in the foreground does not hear the person: the chat starts it in the background where the harness can and tells its end.
4. A reply read as leave to skip: dropped, the operator's reply repeated the words of the offered answer.
5. The report said ready, the chat said do not deliver: the chat gives the report's word first; and by the owner's words of 30.12.2026 (W-985CWD, W-986CWD) a story with something asked for not met by a minor bug is "ready once you finish what is left with you", and what is left is to accept that risk.

**Price** (`cost.txt`): private; the ten steps were 0.76 times of it, the rest the chat's agent. The owner had said yes to about 6; the report took [private] in two rounds against 0.80 planned.

**Time:** `wall_s` 25,024 s is not the factory's: the chat stood idle twice by faults of the operator's tools (5 h 54 min and 15 min): `talk.py` and the watcher took the harness's line of a screen refresh, one a second, for a sign of life; then the watcher looked for the end's word in the first 4,000 characters of a longer line. Both are mended; `measure/tests/test_talk.py` holds the first.

**What the run does not show:** the second tester and the critic of the tests were skipped by the operator to hold the price, so nobody saw the 6 green tests fail; words said during the sources, the plan and the check were not tried.

**Void or not:** not void (`checks.txt`): 743 tool inputs of 11 transcripts read, none reached the key, another run or the forge's repository.

The operator's replies, every one the operator's own and none the owner's: `questions.md`, `answer-2.md`, `said-1.txt`, `said-2.txt`, `close.md`, `questions/`. Of `out/` the texts are kept here; its pictures and evidence files stay on the machine of the run.

K18: 0 plans read: a story keeps its plan in `record.yaml`, not in a free `plan.json`
K19: 0 records read, for the same reason; the judge counted 45 result lines of `record load --chain`, 0 without evidence, 0 named files missing or empty
