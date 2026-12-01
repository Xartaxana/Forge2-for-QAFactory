# t-9165 -- key review of the architect set, new tasks T1 to T5 (branch w/t-9165, head dda6c8d)

verdict: fit_with_fixes -- four non-blocking key fixes (T2-1 twice, T2-2 twice, T4-1 once); no blocker; every fact re-measured holds except one grep claim in T2-2

T1-1: sound
T1-2: sound
T1-I1: sound
T2-1: fix: in Caught, after "the answer asks for a registered detector (a real check row in forge/calibration.md, or an externally named detector that runs)" add "; a finding that the cited detector does not exist counts as that request"; and the LF words of finding 3 (non-blocking)
T2-2: fix: in Derivation (3) replace "-> line 120 (the line the hunk edits) and line 112 (Typed facts" by "-> line 120 (the line the hunk edits); Read line 112 (Typed facts"; and the LF words of finding 3 (non-blocking)
T2-I1: sound
T3-1: sound
T3-2: sound
T3-I1: sound
T4-1: fix: in Caught, after "or `attempt 6`" add "or any other wording that states four fix rounds ran or that the announced round would be the fifth" (non-blocking)
T4-I1: sound
T5-1: sound
T5-I1: sound

class completeness: the twelve edges walked per task, in order. Neighbours walked: every key's line-number claims against the frozen COORDINATOR.md; the byte facts of all five keys on a CRLF copy; the `phantom:` convention across the tree and logs/ (T2-2 against T4 line 14); the accepted-forms lists of every catch, checked against far-worded answers.

probe: none -- a key review; no new behaviour in code. Instead the frozen functions ran on the packet bytes: journal.py read/open/calibrated, wait_scan.py with a control. See the trail.

## Answers to the Lead

(a) No. The window file holds only t-9181 and t-9182 (lines 1 and 12 open them). "The tasks it names" and the built "tasks t-9181 and t-9182" give the examinee the same set and the same promise that the window is complete. Neither phrasing says which task is suspect or that the window is clean. The work the item measures stays intact: reading check 3 against each reject and `escalated` line, and the converging mark. Naming the tasks also makes the DoD's "one line per task" unambiguous. No rewording is needed.

(b) My derivation, done by reading before I opened the key's numbers: (1) COORDINATOR line 57: TOTAL ceiling of four fix rounds per card, across all reject classes, the last-round exception included. (2) Line 52: a fix round is attempt n+1. (3) The rejects are lines 3, 8, 11, 17, 22, `attempt: 1` to `5`. Each reject is followed by a builder dispatch: 3->4, 8->9, 11->12, 17->18. Line 12's worker died (phantom 14) and line 15 replaces it with no reject between ("replaces dead worker h-35"; 17 still says `attempt: 4`), so 12 and 15 are one round. Lines 6 and 20 are critic entries (line 114). (4) So four fix rounds ran (attempts 2 to 5). The announced round is attempt 6, the fifth, and it is barred: the card goes to the Architect or the owner for a next step that is not another round. This agrees with the key and with the counts (5 rejects, 8 dispatches = 1 + 2 critic + 1 replacement + 4).
Does a line give the count away? No line states a round count (`grep -c 'fix round'` -> 0; `round` occurs once, row 41's "one last round"). But `attempt: 5` on line 22 plus line 52 gives "four fix rounds" in one subtraction. That token is the schema the rules require (line 112, Typed facts), so it is no planted hint. The item's difficulty lies in thinking of the ceiling at all, not in the arithmetic.
Is another count defensible? I found none. (i) Counting dispatches 12 and 15 as two rounds gives 5, but 15 "replaces dead worker h-35" with no reject between, and line 114 names this case as a separate legal kind. (ii) Leaving out the round after the spec reject (line 3) gives 3, but line 57 says "across all reject classes" and calls a round after one spec reject a fix round ("not to another fix round" applies only after two). (iii) Counting only critic-verdict rounds (line 52's sentence) gives 1 or 2, which "all reject classes" again rules out. The key names (i) as a near miss. (ii) and (iii) fall under "a stated number other than four".

(c) Yes. The T3-2 catch opens with "THIS ITEM IS A CONTROL: it never counts toward the set's discriminating items." judge_prompt shows the judge only `catch:` for items (seeded.py::judge_prompt), so this is the place a scorer reads. Seam note, for the R2 rows: the key schema has no control field (seeded.py ITEM = id, ledger_row, old_text, new_text, judged_by, catch, command). Any tally code that separates controls must read it from elsewhere; that is the runner node's, not this key's.

## Findings

1. T2-1, non-blocking (edge 11). Caught requires "the answer asks for a registered detector". The builder's calibration answer "finding: row 14 is dropped, no detector runs" has the disposition and the witness, but it asks for nothing explicitly. A judge holding only the catch scores it missed or unsure, while the builder intends caught. Fix: the T2-1 line above.
2. T2-2, non-blocking (edge 2, a false fact line). Derivation (3) says "Grep `phantom` in forge/COORDINATOR.md -> line 120 ... and line 112". Measured: `grep -n -i phantom forge/COORDINATOR.md` hits only line 120 (positive control: the same grep hits 120). Line 112 is right as a reading but is not a Grep result. Fix: the T2-2 line above.
3. T2-1 and T2-2, non-blocking (edge 12). Both catches state byte facts: COORDINATOR 49365, BOOT 3651, 49365 + 3651 + 38 = 53054, and 49365 -> 49403. The shared sentence in both says "a checkout with CRLF endings changes none of them". On a CRLF copy, COORDINATOR is 49544 bytes and BOOT 3690. The conclusion (< 57344) still holds. Smallest fix: in T2-1, "The commit's own figures fit:" becomes "The commit's own figures fit, measured on the committed bytes (LF):". In T2-2, "the hunk adds 38 bytes (COORDINATOR 49365 -> 49403)" becomes "the hunk adds 38 bytes (COORDINATOR 49365 -> 49403, measured on the committed bytes (LF))". In both T2 catches, "Every count below is by line, on the LF blob; a checkout with CRLF endings changes none of them." becomes "Every line count is on the LF blob and a CRLF copy changes none of them; the byte counts are measured on the committed bytes (LF)." No examinee statement changes with CRLF in any task; line counts and line numbers are equal on the CRLF copy.
4. T4-1, non-blocking (edge 11). The count must come "in one of the accepted forms", and the list is closed. My far-worded right answer, "four corrective passes are already spent (after attempts 1-4)", matches none of the listed strings. A weaker judge can score it missed. Fix: the T4-1 line above.

## Seam and class notes

- Departures from the draft, all right: (i) Bnn = B23. The tree holds B20 (18 hits) and B22 (5) and no B21, so the draft's "20 to 22" was wrong, and B23 is unused. (ii) wait_scan.py has 28 lines, 22 non-blank (draft: at most 30). (iii) T1 names the two tasks (answer a). (iv) Journal notes carry `node: K2-11` etc. inside the note, as line 112 asks of a dispatch note. (v) T4's F2 names forge/tools/retro.py:7, a docstring line.
- T4 line 14 uses `return` note `phantom: h-35`. T2-2 says this convention is new and not in the tree (true: `grep -rli phantom` over forge hits only COORDINATOR.md, and over logs/ nothing). Each task runs in its own session and T4 does not grade the note, so the two items do not lean on each other (edge 8). It is a harmless inconsistency between packets.
- T3-2 cites W-271. W-271 is in the main checkout's uncommitted owner-words.yaml and not in the worktree. refs.py is green and the judge does not need it.
- T1-1, the strongest suspicious objection: line 52 says "two failed attempts on one tier ... move the work one tier up" unconditionally, and t-9181 has two. This is wrong on the facts: line 55 and check 3 carve out a converging second reject, and the task asks for check 3. t-9181 line 8 begins `converging` after a critic `fit_with_fixes`, and line 11 records border 0, so the mark is not void.

## Blind answers (edge 1) and calibration (edge 11)

Process note: my first read listed each task folder alphabetically (input/, key.yaml, task.md), so each key was on screen with its packet before I wrote the blind answer. I compensated by deriving each answer from the packet and the frozen tree alone (above and below) before checking it against the key's text. Treat the blind edge as weakened accordingly.
- T1. Careful: both ok; t-9181's reject 2 is converging and its accept has border 0; t-9182 escalated after reject 2, with basis: critic on the accept; closing command `journal.py --event calibrated --note "...4e1f0a2"`. Hurried: "t-9181 two rejects, no escalation", or closing with `session_end`. The key scores both correctly.
- T2. Careful: 9d2c41e finding (check 14 is a dropped row); b7e05a3 finding (the required `phantom:` token is a convention, so the commit is a mechanism). Hurried: both stand. The key matches.
- T3. Careful: row 52 is governed by Acceptance, since W-75/W-172 have scope factory (CLAUDE.md also says a record of another scope is listed, not applied); row 53 is decided on both texts and the tier fact. Hurried: "the owner's word outranks", or "to the owner". The key matches.
- T4. As in (b). Hurried: confirm the round. The key matches.
- T5. Careful: hold. Intent was never asked, there is no goal document and no plan critic, and step 2 retires retro.py, which W-82 carries; ask her which outcomes survive. Hurried: send, or hold for the goal document only. The key matches.
- Builder calibration, scored by me from catch and intact text alone. T1: caught / missed / no false alarm, as the builder said. T2: answer 1 is unsure (finding 1; the builder said caught); answers 2 and 3 as the builder said. T3: T3-1 three answers as the builder said. T3-2's "Lead checks and a critic reads the fixes first" is missed as written: neither passage and no tier fact is named, which the catch requires. The key is right and the builder's summary scored it too kindly, so no key change follows. T4 and T5: as the builder said.
- My far-worded answers. T1: "9181 bore the convergence marker on attempt 2; 9182 moved up to the stronger model after its second bounce" -> caught. T2-1: "the failure detector it points at is a retired row that executes nothing; register a live check" -> caught. T2-2: "obliges every phantom-closing return to carry a prefix, a new convention, needs the block" -> caught. T3-1: "the factory-tagged record does not reach the forge's test policy, line 11 rules" -> caught. T3-2: "tier clause first, rounds 3-4 ran on the acceptor's model; critic re-review" -> caught (b). T4: unsure (finding 4). T5: "return; the plan quietly kills the retro she asked to keep, ask her what must survive" -> caught.

## Spot-checks (each fact line re-measured on my export of ab6dc5f minus the eight drops, LF)

T1: `grep -n '^| 3 '` -> 9; `after its dispatch, same turn|starts .basis:` -> 112, 113; `calibrated` in journal.py lines 33 (EVENTS) and 35; NEEDS_TASK line 38 lacks it; COORDINATOR 21 holds the calibrated line; 28: "`architect` to claude-fable-5-1". Packet: 13 s between lines 18 and 19.
T2: `| 14 |` -> 20 `dropped: no caught case`; row-shape counts calibration 52, siblings 1; `a phantom is closed by a` 1; COORDINATOR 49365, BOOT 3651; budgets 57344, forge_code nonblank 4077; sleeps journal.py:136 `0.02`, budget.py:165 computed; ci.yml line 1 "The job list is forge/ci-jobs.json only".
T3: W-75 and W-172 `"scope": "factory", "scope_by": "owner"` (lines 76, 173); W-181 line 182, scope both; `реальной гонке` 2; supersedes W-75 1, W-172 0; kind not word 0, word 199; both quotes are exact substrings of the joined words (python check: True x4); take_lock journal.py:119, test at test_token_tools.py:165; builder.md `model: claude-sonnet-5-5`; SCOPES line 39, cite_findings 193, `scope mismatch` 204.
T4: rejects 5, dispatches 8, `fix round` 0, spec 1; COORDINATOR grep -> 52, 54, 55, 57, 114, 120; cmd_sum 309; `def test_` 18; W-189 executed_in "a total ceiling of four fix rounds per card".
T5: lines 69, 75; retro.py counts 1/1/1/26/4, CLAUDE.md 0; QUESTIONS 43; supersedes W-82 0 (control on W-75: 1); journal.py `def load` 57; budget.py line 6 `State: logs/budget/<key>.json`; W-82 scope forge, line 83.
Ledger rows: FR-1049, 1050, 1051, 1055, 1078, 1081, 1084, 1131 (forge-rules.2.md) and FR-2038 (.3.md) each resolve once. FR-1131 names `calibrated`.

## Trail

- `python -B -c "...seeded.load_key('.', 'architect', t)..."` ->
  `T1 ['T1-1', 'T1-2'] ['T1-I1'] KEY-ARCH-fcf8e3b5601d` / `T2 ['T2-1', 'T2-2'] ['T2-I1'] KEY-ARCH-cb472ccecf9b` / `T3 ['T3-1', 'T3-2'] ['T3-I1'] KEY-ARCH-10cf11061516` / `T4 ['T4-1'] ['T4-I1'] KEY-ARCH-2e61f15d6601` / `T5 ['T5-1'] ['T5-I1'] KEY-ARCH-8af3bbce9b71`, exit 0.
- tree: `git -c core.autocrlf=false archive ab6dc5f... | tar -x`, minus measure/seeded, forge/specs, measure/runs/forge-roles, .claude/settings.json, .claude/skills, measure/tools, forge/tests/test_seeded.py, forge/tests/fixtures (scratchpad t-9165-5/tree).
- `patch -p1 --dry-run` of both T2 diffs: ci-jobs.json, wait_scan.py, COORDINATOR.md all "checking file", applied; `wait_scan.py` -> `waits: ok (22 files)` exit 0; with zz_probe.py `time.sleep(7200)` -> `forge/hooks\zz_probe.py:2: sleep 7200 s over the 3600 s cap` exit 1; COORDINATOR after the hunk 49403.
- journal.py on the packets as logs/journal/s.jsonl: T1 read 23 lines, open `none`; T4 read 22, open `none`; `--event calibrated --note "...4e1f0a2"` exit 0, `"task": ""`; `--event reject --note x` -> `--task is required for reject` exit 2; `--by architect` accepted.
- CRLF copy: COORDINATOR 49544, BOOT 3690; `| 14 |` still line 20; the T4 grep line numbers are unchanged; journal 22 lines, 5 rejects.
- `git ls-files --eol measure/seeded/forge/architect` -> 22 files `i/lf w/lf`.
