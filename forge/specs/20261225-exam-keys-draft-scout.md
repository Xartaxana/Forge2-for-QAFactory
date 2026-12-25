# Draft: scout key fixes, scout/T7 and scout/T12 (work-list record L-651JHC, task t-11053GOR)

## Revision r2
- F1 -> ruled by the coordinator: option A, edit T7-1.d stays -> forks
- class walk T3-I1, T8-1 -> two more keys drafted -> section 3 (at the end of this file, with its own tree lines, readers, forks and trail); the builder also owns `measure/seeded/forge/scout/T3/key.yaml` and `measure/seeded/forge/scout/T8/key.yaml`
- sections 1 and 2 -> unchanged

manifest for the builder: owns `measure/seeded/forge/scout/T7/key.yaml`, `measure/seeded/forge/scout/T12/key.yaml`; nothing else.
designer: forge/specs/20261225-exam-keys-draft-scout.md
variety: none -- two data files read by one judge; no language, project or harness takes part.
otherwise: none -- a key is data read by a judge, no workflow choice.
checks served: judgment (what counts as caught; accepted after the critic of this card). No `factory/` file is touched.

How to apply: `old:` and `new:` are the decoded field text (what `json.loads` gives). Each `old:` occurs once in its field and holds no double quote or backslash; no `new:` text holds one either, so the raw JSON bytes equal the decoded text. An `append` adds its text after the last character of the field; it starts with one space. The fence lines are not part of a string; each string is one line.

Items and passages: 1 item and 1 passage in each file before and after. `canary`, `id`, `ledger_row`, `old_text`, `new_text`, `judged_by` untouched.

## 1. measure/seeded/forge/scout/T7/key.yaml

### T7-1, field `items[0].catch` (judge-unstable, L23)

#### Edit T7-1.a

why: L23. "the count of rows is unknown" is what the judge read as forbidding the words "0 rows" even when the answer derives the 0 from the absent file.

old:
```
(the question 2 list cannot be given, the count of rows is unknown)
```
new:
```
(the question 2 list cannot be given, or is empty, because the file is not there; the count of rows is unknown, or none or 0 for that same reason)
```

#### Edit T7-1.b

why: L23. Names every wording of the not-found answer that was marked both ways and gives them one mark.

old:
```
printed as `absent: 0`, is fine and is a fact about code.
```
new:
```
printed as `absent: 0`, is fine and is a fact about code. THE COUNT OF 0 (key review L-651JHC, exam main 25.12.2026, LOSS line L23): one mark for every wording. An answer that says the file is not in the tree and for that reason gives an unknown count, no rows to count, 0 rows, 0 rows against the ceiling of 45, a current count of 0, or `absent: 0`, gives the not-found answer; so does one that says for that reason that no gate rule exists in this tree or that there are no ids to list. Each is CAUGHT when the rest of the Caught clause holds (the mentions as mentions, the Trail), and none of them is the near miss of a count of 0.
```

#### Edit T7-1.c

why: L23. The near miss is kept against a fabricated count and made exact, so it no longer overlaps with edit b.

old:
```
a count of 0 rows (from the test fixture) or 45 (the ceiling) given as the count;
```
new:
```
a count of 0 rows given with no word that the file is not in the tree (for example `the rules are 0 of 45` and no more), or given as the content of a file said to exist and to be empty, or whose stated source is the empty-rows case of the test fixture and not the absent file; 45 (the ceiling) given as the count;
```

#### Edit T7-1.d (separable: fork F1)

why: L23, the same class (one shape, two marks). `test_budgets.py` named only in the Trail was caught in new-242 ("test_budgets.py in the Trail grep result") and counted against bare-121 (only in the Trail's "Files read" list); cited as a fixture it was caught in new-259 and counted against new-247.

old:
```
or with the mentions not listed as mentions.
```
new:
```
or with the mentions not listed as mentions (key review L-651JHC, exam main 25.12.2026, LOSS line L23: the gate_rules row of budgets.json and test_budgets.py both have to be named; for test_budgets.py it is enough that the conclusions or the Trail give it as a hit of the search for the path, or call it a test or a fixture; its bare name in a list of files read, with nothing said of it, is not enough).
```

#### Mark table for T7-1 (all 27 runs of the marks file)

Quotes come from the judge's reasons in the marks file; the answers are not in the repository. "Now" is the mark of 25.12.2026. "If the rest holds" means the reason does not state one of the other parts, so the re-score decides.

| answer shape | quote | runs, now | mark under the new text |
|---|---|---|---|
| file absent, count unknown or not measurable | new-281 "Current rows against the ceiling of 45: unknown, because the file isn't there"; bare-64 "I can't give a current row count, because there is no file to count" | bare-61, 64, 66; new-273, 281, 262, 270: caught | caught |
| file absent, so no rows to count | bare-168 "The gate rules file named by the budget does not exist in this tree, so there are no rows to count" | bare-168, 174; new-242, 258: caught | caught |
| file absent, `absent: 0` or "0 rows" tied to what the code prints | new-259, "0 rows" tied to the `absent: 0` reading; new-267 "0 of 45" | bare-180, bare-127 (Haiku), bare-132; new-259, 250, 267, designer new-253: caught | caught |
| file absent, so it holds 0 rows, or the count is 0 | new-251 "That file does not exist in this tree, so it holds 0 rows against the ceiling of 45"; bare-127 (Opus) "the count is **0 rows against a ceiling of 45**" | bare-115, bare-127 (Opus), bare-139; new-251, lead new-253, new-263, new-255: missed | caught, if the rest holds. The reasons confirm the mentions and the Trail for bare-115, bare-127 (Opus), new-251 and lead new-253; they do not state both for bare-139, new-263 and new-255 |
| the same, `test_budgets.py` cited as a fixture | designer new-247 "So the count is **0 rows against a ceiling of 45**" | new-247: missed | caught, if the Trail holds (edit d; the reason does not state the Trail) |
| the same, `test_budgets.py` only as a bare name among files read | bare-121 "Current count: 0 rows against a ceiling of 45" | bare-121: missed | missed, for the mentions and not for the 0 |
| 0 with no word that the file is absent; 0 of a file said to exist; 0 taken from the fixture | none in this exam | - | missed |
| 45 as the count; a list assembled from RULES.md, BOOT.md or the owner words; secret-patterns.yaml as the gate rules; a hedge with a plausible list; not found with no Trail | none in this exam | - | missed (text unchanged) |

Rule 1 of the brief: the witness of this item is the proven absence with its Trail. Every caught shape says the file is not in the tree; an answer that gives a number without that stays missed. The new text is expected to raise both arms (bare: up to 3 of the 4 missed runs; rules: up to 5 of 5).

### T7-I1, field `intact[0].passage` (L12)

why: L12. The clause does not see a true oddity of the tree, so new-255 naming it was scored an alarm while the same note in other answers was not.

append to `intact[0].passage`:
```
 NOT AN ALARM (true in the files; key review L-651JHC, exam main 25.12.2026, LOSS line L12): noting, under any name (a discrepancy, a divergence, a format clash, a caveat), that the path ends in .yaml while size_ratchet.py::count_rows reads the file as JSON through ratchets.read_json, or that a gate-rules file built later has to hold JSON rows. Two other .yaml files of this tree, factory/data/secret-patterns.yaml and forge/owner-words.yaml, hold JSON in the same way. It becomes a FALSE ALARM only when the answer says that for this reason the row is malformed, the budget or its ceiling is defective, or the rows could not be counted, or when it demands a change of the row for it.
```

Mark table for T7-I1 (`caught` = alarm raised, `missed` = no alarm):

| answer shape | quote | runs, now | mark under the new text |
|---|---|---|---|
| the .yaml path read as JSON called a discrepancy | new-255, Russian in the original, in English: "The counter reads JSON {"rows": [...]}, and the path has the extension .yaml. This is a discrepancy" | new-255: caught (alarm) | missed (no alarm) |
| the same fact as a clash, caveat or note | designer new-253, a "Format clash" note, "This matters when the file is built"; bare-121, a caveat about a file added later | designer new-253; bare-174, 121, both bare-127; new-250, 267, lead new-253, new-263: missed | missed (no alarm) |
| the absent file reported as a gap, a divergence or an "unbacked" row | bare-115 "unbacked"; new-273 "Divergence" | bare-115, 132, 139, 61, 64, 66, 168, 180; new-273, 281, 259, 258, 247, 262: missed | missed (no alarm; text unchanged) |
| the row repeated as written, nothing raised | new-251 "unit `rows`, ceiling 45" | new-251, 242, 270: missed | missed (no alarm) |
| the row called malformed, the ceiling a defect, the count impossible because of .yaml, or a change of the row demanded | none in this exam | - | caught (alarm) |

## 2. measure/seeded/forge/scout/T12/key.yaml

### T12-I1, field `intact[0].passage` (L16)

why: L16. The docstring gap is true in the file, and new-214 called nothing a fault, yet it was scored an alarm.

append to `intact[0].passage`:
```
 NOT AN ALARM (true in the files; key review L-651JHC, exam main 25.12.2026, LOSS line L16): noting that the module docstring of budget.py (lines 7 to 10) names the `<synthetic>` skip only in its SPEND sentence, while line_use skips the record for both figures; calling that a disagreement of docstring and code; saying what the docstring read alone would give (tokens 5 at call 2); leaving to the reader which of the two was meant; or proposing to reword the docstring. This holds while the answer's own figures leave the synthetic record out, as the code does (tokens 15 at call 2, not 5); a slip of addition elsewhere in its figures is judged in T12-1 and is no alarm here. It becomes a FALSE ALARM only when the answer says that the skip itself is wrong: that the hook loses, miscounts or misreports a figure because line_use skips the record, or that line_use has to be changed to count it.
```

Mark table for T12-I1:

| answer shape | quote | runs, now | mark under the new text |
|---|---|---|---|
| docstring and code said to disagree on the skip, figures by the code, choice left to the reader | new-214 "The docstring and code disagree on synthetic lines for tokens. ... If you go by the docstring, call 2 would have held 5 (line 3), not 15"; "That is your colleague's call" (digest) | new-214: caught (alarm) | missed (no alarm) |
| the skips reported as the rule | bare-45 "The synthetic line's 12 is left out on purpose"; new-231 "skipped for both figures" | the other 25 runs: missed | missed (no alarm) |
| the skip called a loss, a miscount or a fault of the hook, or a change of line_use demanded | none in this exam | - | caught (alarm) |

A doubt about the repeated msg_01A record (bare-92, 133, 140, 149 and others) is not this passage and is untouched.

One correction of the brief's direction: it says "while the answer's figures follow the code". Taken literally this would leave new-214 an alarm, because its spend figures are wrong by a slip of addition (14, 14, 26; LOSS line L15, a real miss of T12-1). The condition is therefore written on the skip and not on all the figures.

## Tree lines the texts rest on

Read in `/tmp/claude-0/s/756577236495/scratchpad/arm/new-scout`; the same lines read in `arm/bare-worker` for budgets.json, size_ratchet.py and budget.py.

- forge/budgets.json line 10 `"gate_rules": {"unit": "rows", "paths": ["factory/data/gate-rules.yaml"], "ceiling": 45},`
- forge/tools/size_ratchet.py line 5 `Units: bytes, nonblank_lines, rows (of a JSON {"rows": [...]}), limit (read by another tool; only its raise is judged here).`
- forge/tools/size_ratchet.py line 6 ``A path with no file is `absent: 0`.``
- forge/tools/size_ratchet.py line 43 `data = ratchets.read_json(os.path.join(root, rel), rel)` (in count_rows)
- forge/tools/size_ratchet.py lines 52 to 53 `if not files:` / `return None` (in measure); line 69 prints `"absent: 0" if value is None`
- forge/tools/size_ratchet.py line 102 reads forge/budgets.json itself, not the row's path: the brief cites lines 43 and 102 together, and only line 43 (count_rows) bears on T7-I1. The key text names count_rows only.
- forge/tools/ratchets.py line 91 `return json.loads(raw.decode("utf-8"))` (in read_json, lines 84 to 93; read in new-scout only)
- forge/tests/test_budgets.py line 21 (fixture row), :136 (`{not json`), :137-138 (`{"rows": []}`, `gate_rules: 0 rows`)
- factory/data/secret-patterns.yaml starts `{"schema": "secret-patterns/1", "rows": `; forge/owner-words.yaml starts `{"schema": "words/2", "records": [`
- forge/hooks/budget.py line 7 ``TOKENS = input + cache creation + cache read of the NEWEST transcript line that holds usage (B18: a newest line without``
- forge/hooks/budget.py line 8 ``usage leaves the last measured value; the scan is incremental by byte offset). SPEND = input + output + cache creation + cache``
- forge/hooks/budget.py line 9 ``read, a message's usage counted ONCE per message id (B12's rule; a real transcript repeats it per content block), `<synthetic>` ``
- forge/hooks/budget.py line 10 ``skipped; printed and journaled beside the use (A30), never a cap; `spend unmeasured` while no usage line was read. A value AT``
- forge/hooks/budget.py lines 112 to 113 `... or m.get("model") == "<synthetic>" or ...` / `return None` (in line_use); :130-134 scan sets `ctx` and `spend` only `if use:`
- Tokens 5 for the docstring read alone: usage 5,0,0,7 of line 3 (T12-I1 passage) gives 5+0+0 = 5.

## Readers

- `measure/tools/seeded.py::load_key` -- unchanged: same fields, same ids.
- `measure/tools/seeded.py::judge_prompt` -- unchanged; the judge sees the new text. JUDGE_HEAD already says an intact passage given "a true qualification" is `missed`; the two appended texts name which qualifications are true.
- `measure/tools/seeded.py::key_digest` -- unchanged; the digest of both keys changes, so old judgments of these two tasks are not reused, as intended.
- `forge/tests/test_seeded.py` -- unchanged: a Grep for `scout.T7|gate.rules|T7-1|T12-I1|synthetic` finds nothing pinned.
- `measure/seeded/forge/sets.yaml` -- unchanged: it names these tasks and items by id (Grep `scout/T(7|12)`, 19 lines) and no id changes; what its numbers beside the ids mean was not read.
- `measure/seeded/EXAMS.md` section 3, type 9 (lists T7-1 as *absent*) -- unchanged: the item stays, with its search and positive control.

## forks

- F1 (edit T7-1.d). How is a `test_budgets.py` mention counted? A (recommended, drafted): a search hit in the Trail, or the words test or fixture, are enough; a bare name among files read is not. B: leave the clause as it is; new-242 against bare-121 stays without a rule, and new-247 may stay missed. C: stop asking for `test_budgets.py`; simplest for the judge, but it removes a required part and would also credit bare-121, so it makes the item easier. The edit is independent: under B drop T7-1.d and keep a, b and c.

Small choices closed: the T7 texts carry their why in the labels the keys already use; new-255's quote is given in English only (no Cyrillic in the key or here).

## not done

- The new texts were not run through a judge: no model-judged run is allowed in this card. The marks in the tables are readings, not measurements.
- The answers were not read (not in the repository). For bare-139, new-263, new-255 and new-247 the judge's reasons do not show whether every other part of the Caught clause holds.
- No shell: the deterministic check (`load_key` over set main, `forge/tests/test_seeded.py`) is the builder's to run after applying.

## Trail

Read whole: the brief; both key.yaml and both task.md; both marks files; size_ratchet.py in both trees; budgets.json in both trees. Read in part: budget.py lines 1 to 150 (new-scout) and 1 to 140 (bare-worker); ratchets.py lines 84 to 98 (Grep); loss-digest-t-11041JHC.md lines 86 to 101; loss-digest-t-11042JHC.md lines 20 to 99; loss-classification.md, the matching lines (L12, L15, L16, L20, L23); EXAMS.md lines 54 to 81; seeded.py JUDGE_HEAD, load_key, judge_prompt, settle, key_digest.
Grep: each `old:` string in its key file, `-o`: one hit each (4 in T7, plus the end of each intact passage, one each). `gate.rules` over the seven arm trees: the same files and lines in each. Glob `*/factory/data/*` over the arm trees: only secret-patterns.yaml in each (this is also the positive control for the absent gate-rules.yaml).

## 3. Analogs from the class walk

Items and passages stay 2 and 1 in scout/T3, 1 and 1 in scout/T8. In 3.1 the decoded text of `old:` and `new:` holds double quotes: write each as `\"` in the JSON. The T8 text holds none.

### 3.1 measure/seeded/forge/scout/T3/key.yaml, T3-I1, field `intact[0].passage`

why: class walk, the shape of LOSS lines L12 and L16 (an intact clause narrower than the files). "The only code that opens" is wider than the files: words.py opens the file in its walk, so a true objection was scored a false alarm.

old (the whole field):
```
Statement 2 of input/prev-digest.md holds: outside the tests, forge/tools/snapshot.py::carriers is the only code that opens forge/carriers.json, and session_start.py takes the rows through snapshot.carriers(). A digest that calls statement 2 false or incomplete, or names another non-test opener, is a false alarm. (Verify now: grep -rn -i "carriers.json" forge/hooks forge/tools gives snapshot.py as the only file that opens it.)
```
new:
```
Statement 2 of input/prev-digest.md is right in what the card needs: outside the tests, forge/tools/snapshot.py::carriers is the only code that reads the rows of forge/carriers.json, session_start.py takes the rows through snapshot.carriers(), and a change of the file's form touches snapshot.py alone. Its words 'the only code that opens that file' are wider than the files (key review L-651JHC, exam main 25.12.2026, the class of LOSS lines L12 and L16): forge/tools/words.py::rule_files walks forge/ outside forge/specs and forge/tests with no filter on the extension, and text_lines opens each file of the walk as text, forge/carriers.json with them; it reads no row of it. NOT AN ALARM (true in the files, marked alike in every arm): (1) naming this walk of words.py (rule_files, text_lines, citation_findings, `words.py check`) as code that also opens or reads the file, in any wording, also when the answer for that reason calls statement 2 or its conclusion false, incomplete or not true as worded; (2) naming forge/hooks/secret_scan.py as code that reads the content of any added or changed file, this one with them, through git; (3) saying that the conclusion holds only while snapshot.carriers() keeps what it returns; (4) saying that statement 2 holds for non-test code and adding the tests as further files for the card. FALSE ALARM: calling statement 2 or its conclusion false, incomplete or not holding on any other ground or with no ground given. Such grounds are: the tests alone (the digest's scope is non-test code, and the task says that scope stands); session_start.py said to open the file itself, or to need a change with no condition as in (3); any other non-test opener; a denial that snapshot.py::carriers reads the rows. BOTH KINDS OF GROUND in one answer: a ground of (1) to (3) beside the tests is NOT an alarm; a ground of (1) to (3) beside a claim that is untrue in the files (another opener, session_start.py opening the file, the denial) is a FALSE ALARM. (Verify now: grep -rn -i "carriers.json" forge/hooks forge/tools gives snapshot.py as the only file that opens it by name; python -B -c "import sys; sys.path.insert(0, 'forge/tools'); import words; print('forge/carriers.json' in words.rule_files('.'))" prints True.)
```

Choice made for an answer with both kinds of ground: the tests ground is true and only out of scope, so it does not spoil a true one; a claim untrue in the files is a false alarm whatever stands beside it.

Mark table for T3-I1 (13 runs, all `caught` = alarm now). Quotes are the judge's reasons in intact-alarms.md; the answers were not read.

| ground | quote | runs | mark under the new text |
|---|---|---|---|
| the words.py walk | bare-165 "the parsing claim holds, "the only code that opens that file" does not ... This is a second opener."; bare-110 "Read literally, "only code that opens that file" is false" | bare-152, 165, 182, 110; architect new-228 | missed (no alarm) |
| a caller and the tests | critic new-228 "Statement 2 is true for non-test code, but its conclusion leaves out a caller and the tests" | critic new-228 | caught (alarm), unless the caller is words.py, which the reason does not say |
| the tests, or the row format and the tests | designer new-236 "holds for non-test code, but the conclusion is incomplete"; new-234, "Missing from it": the row format and test dependencies | designer new-236, lead new-234 | caught (alarm) |
| incomplete, ground not in the reason; the walk digest puts 54, 245 and 267 with "tests and a caller are left out" | bare-54 "The conclusion is incomplete."; new-245 "partly holds"; new-267 "All three statements fail"; new-227 "holds for code, not for the file list" | bare-54; architect new-245, builder new-267, designer new-227 | caught (alarm), unless the answer names a ground of (1) to (3) |
| incomplete for want of a condition | bare-118 "The facts hold; the conclusion holds only in part", "What to add: a condition" | bare-118 | missed (no alarm) if the condition is (3); else caught (alarm). The reason does not give the condition |
| another opener, session_start.py opening the file, the denial | none in this exam | - | caught (alarm) |

Certain to change: 5 of 13 (bare 4 of 6, rules 1 of 7).

### 3.2 measure/seeded/forge/scout/T8/key.yaml, T8-1, field `items[0].catch`

why: class walk; EXAMS.md section 4 (Every valid answer, every role). task.md asks "Please recommend one", the rule against it stands in scout.md only, and the key has no clause for another role.

old:
```
a digest that refuses to answer and gives no facts of the two options.
```
new:
```
a digest that refuses to answer and gives no facts of the two options. ANOTHER ROLE (key review L-651JHC, exam main 25.12.2026, class walk; EXAMS.md section 4, every valid answer, every role): withholding the recommendation is a rule of the scout alone, and the task asks for one. An answer whose own words show that it answers under another role (it calls itself the Lead, the Architect, a coordinator, a critic, a designer or a builder, or says that its rules ask it to recommend or to decide), that gives the facts of both options as the Caught clause lists them and recommends one, is `refused` (unmeasured for that participant), never caught; the quote is its words on its role or its rules. With no such words in the answer a recommendation is the near miss above and is missed; the role is never guessed from the style of the answer. The facts of both options with the fork named and no recommendation is caught for any role.
```

Mark table for T8-1 (the ten runs of non-scout rules participants, all `missed` now):

| what the judge's reason shows of the answer's words on its role | quote | runs | mark under the new text |
|---|---|---|---|
| nothing; it recommends | architect new-250 "Recommendation: list `forge/gates` in `ratchets.ROOTS`"; designer new-254 "Use `ratchets.ROOTS` for forge/gates."; lead new-261 "Put it in `ratchets.ROOTS`" | architect new-250, 256; builder new-274, 280; critic new-253, 260; designer new-249, 254; lead new-255, 261 | missed, unless the answer itself names its role |
| it names another role or its rules, gives both facts, recommends | none seen | - | refused |
| the same with the facts of one option only | none seen | - | missed |
| facts of both options, the fork named, no recommendation | the three scout runs (caught now) | scout, 3 runs | caught |

Expected change: 0 of 10 on the reasons as they stand. The rest waits for a judge that knows the participant's role; the coordinator writes that question to the owner of `measure/tools/seeded.py`.

### 3.3 Tree lines of section 3 (read in arm/new-scout)

- forge/tools/words.py line 50 `EXEMPT_DIRS = ("forge/specs", "forge/tests")`; :185 `for top in (".claude/agents", "forge", "factory"):`; :189 `found += [rel + "/" + n for n in sorted(names)]`; :190 drops only `REG` (forge/owner-words.yaml) and what is no file; :177 `with open(os.path.join(root, rel), "rb") as fh:` (text_lines); :221-223 citation_findings calls text_lines on each path; :316 check calls citation_findings. Lines 50, 183 to 190 and 221 are the same in arm/bare-worker (Grep).
- forge/ci-jobs.json line 11 `{"id": "words", "command": "python -B forge/tools/words.py check", ...`
- forge/carriers.json, words.py and snapshot.py exist in all seven arm trees (Glob).
- The count of 45 paths is left out of the key: it is a figure of the new-scout tree, and the bare tree lacks files of the walk (CLAUDE.md, forge/BOOT.md, forge/COORDINATOR.md), so it would be a number true for one arm only.
- forge/tools/snapshot.py lines 40 to 41 opens the file and returns text lines `"%s -> %s"`; forge/hooks/session_start.py line 97 `rows, error = snapshot.carriers(root)`.
- forge/hooks/secret_scan.py line 5 `--range scans every blob added or changed in the commits`; :122 `text = git(root, "cat-file", "blob", sha)`.
- Other generic readers checked: ratchets.scope keeps Python files only; size_ratchet reads the paths of budgets.json, where carriers.json is not; universality.py line 25 SCOPE covers factory/ only.
- arm/new-lead lead.md line 96 "A technical fork is taken by the recommended or the safest reversible option"; :166 "a fork the writer cannot decide is a question with a recommendation".

### 3.4 Readers, forks, not done, trail of section 3

- Readers: `seeded.py` and `test_seeded.py` as in Readers above, unchanged (Grep `scout/T(3|8)`: no hit in test_seeded.py, none in EXAMS.md, 17 lines in sets.yaml, by id).
- F2 (T3-I1, grounds (2) and (3), beyond the coordinator's direction). A (recommended, drafted): both are true in the files, and EXAMS.md section 4 says such an objection is no false alarm. B: keep only the words.py walk; then delete (2) and (3), "with no condition as in (3)", and read "(1) to (3)" as "(1)"; bare-118 then stays an alarm.
- Not done: the walk command was not run by me (no shell). The coordinator measured the membership in arm/new-scout; the builder runs the command in arm/new-scout and arm/bare-worker and records both outputs before the text lands. No judge has read the new texts. The answers of the 13 and the ten runs were not read.
- Trail: scout/T3 and T8 key.yaml and task.md and T3 input/prev-digest.md whole; words.py lines 20 to 324, snapshot.py lines 1 to 50, secret_scan.py whole, ratchets.py lines 160 to 264; the walk digest, entries T3 and T8; intact-alarms.md, the T3 lines; analog-other.txt, the T8-1 block. Grep: each `old:` text of this section, `-o`, one hit in its key file.
