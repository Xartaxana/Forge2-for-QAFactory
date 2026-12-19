# Code review: node N2r (spec r7 part A) with the kept parts of N2 (t-10475LOQ, critic)

Gate: diff. Tree `/home/user/wt/t-10475LOQ`, `w/t-10475LOQ` at a96fd26d. Diff `git diff claude/happy-mccarthy-po17om...a96fd26d` (merge base c6696d5d; 13 files, +473/-381). Read only: no edit of the code.

verdict: fit_with_fixes -- 0 blocking findings, 6 fixes before merge (F1-F6), 1 proposed node (F7), 1 request (F8)

one rule of a rights key (Q1): fit -- write and read call the same `permits(name, value, fromAnswer(source))` over the same table. No row is stored by `set`/`add` that `checkSet` refuses. The asymmetries left are all checks that are stricter on the write.
edges of r7 (Q2): fit_with_fixes -- every edge is in code. Two edges have no test that holds them alone (F1, F2).
texts (Q3): fit -- `part_ask`, `part_answer` and the craft page say nothing about writing knowledge rows. There is no `--key` in data, craft or Go texts. The rule texts still contradict W-646LOQ (F7, proposed node).
tests (Q5): fit_with_fixes -- the item 6 tests are present and mean what they say. Three mutants were all killed. Gaps: F1, F2, F3 (vacuous pins) and F5 (duplicate rows).
leftovers (Q5 of the dispatch): fit_with_fixes -- one comment still describes the keyed road (F4).
RULES walk (Q6): fit_with_fixes -- F7 (Refusals and doors, Text shown to a person) and F8 (Changing the factory).
one road: fit -- one `permits` for the write and the read, and one `fromAnswer`. No language, project or case branch. The prefix routing to `answerCited` is stated twice (F6).
factory node: fit -- r7 carries `project differs:` and `free agent:`, both with content.
VARIETY: fit -- an unknown key becomes a note (`runSet`), or a skipped set event named in the context on read (`checkSet` -> `noted`). An unknown scope is refused, and the refusal names the known names and a door. Nothing blocks on an unknown value.
duplication and consistency: fit_with_fixes -- F5 (test rows) and F6 (routing block).
code quality: fit_with_fixes -- F4 and F6. No new function is over 60 lines or 3 levels of nesting: `checkSet` 9 lines, `noted` 7, `readQuestion` 18, `saidWrite` 11, `AnswerOf` 19.
class completeness: I walked the following:
- every site that tests an answer source (Grep `answerRe|"answer:"|fromAnswer(`: 10 sites)
- write paths: `runSet`, `add`, `Add` (saver), `stale`, `canSupersede`, `keyedRow`
- read paths: `parse` -> `validate`/`validateEntry`, `checkKeys` -> `checkSet`; `CheckWork`
- texts: `part_ask`, `part_answer`, the craft page, Go refusal texts
- removed producers: `%(outcome)s`, `Q.Key/Options/Scope`, `unresolvedLines` and their readers (all gone)

The neighbours are F1-F6. F7 is outside the owns.
ratchets: the diff touches no ratchet row.
hygiene: the diff has no CR byte (`grep -c $'\r'` = 0).
probe: 3 mutants, 3 killed, control green (see the Probe section). Done in scratch archive copies as the dispatch asked, because forge 2 has no runner with `--root`.

## Findings

**F1 (fix before merge; spec item 3 and the code): `event.validate`'s `secret_patterns` line has a dead clause, and the found-source refusal by `parse` alone has no test.**
- Place: knowledge.go:238 `... && !fromAnswer(e.Source) && e.By != "person"`.
- Why the clause is dead: a `by: person` row without an answer source is refused in the same `validateHistory` by `validateEntry` (`personRow` needs `fromAnswer`, knowledge.go:294). So `e.By != "person"` changes no verdict. The spec dictated that wording, so this is a finding against item 3 too.
- Why the refusal is not held: item 3 says "Item 6's table test holds it equal to checkSet". But `TestWriteEqualsRead` reads through `read()`, which is `parse` + `checkSet`, and `checkSet` refuses the same found-source row anyway. The `CheckWork` row at knowledge_test.go:190 (`{"seq":1,"key":"secret_patterns"}`) has kind "", so it is refused by "unexpected key fields" with or without the line.
- Trace: delete the whole line and the found-source refusal by `CheckWork` alone is held by no test. Mutant 3 below covers only the other direction (an answer source wrongly refused).
- Fix: drop `&& e.By != "person"`. Add two `CheckWork` rows: `{"kind":"set","seq":1,"key":"secret_patterns","value":"x","by":"session","source":"found:x"}` -> refused; the same row with `answer:T1/1` -> accepted.

**F2 (fix before merge; tests): the malformed-source edge of `stale` has no killing row.**
- Place: knowledge_test.go:1066-1070 stales KN-1, which is a row citing her answer.
- Why it kills nothing: `answer:T1` fails `fromAnswer`, so `answerRule` refuses that stale whatever the new check at knowledge.go:581 does.
- Trace of a surviving mutant: change knowledge.go:581 from `strings.HasPrefix(source, "answer:")` to `fromAnswer(source)` (the failure named in plan-review F4). A stale of a found-source row with `--source answer:T1` then skips `answerCited`, passes `answerRule` (the old row cites no answer) and is stored. No test fails.
- Fix: add a row that stales a `found:x` row with `--source answer:T1`, expecting refusal with the text "an answer source is answer:<task>/<n>".

**F3 (fix before merge; tests): two negative checks in `TestDoorTexts` look for a phrase that no longer exists.**
- Place: knowledge_test.go:573 `... " is set only by"` and :586 `"accept_target is set only by"`.
- No Go text contains "set only by" any more: Grep found 0 hits outside these two test lines. Positive control: "set only from" has 5 hits.
- So the guards for F1 of t-10299PGG and F1 of t-10306PGG cannot fire. The positive `want` checks still cover most of it.
- Fix: test for " is set only from" instead.

**F4 (fix before merge; leftover): `replyProblem`'s comment describes the removed keyed road.**
- Place: feed.go:176-177. The comment says the guard is "in one place so ask holds it on each offered option (spec r5 item 2, re-review 4 F2: an option said back verbatim was refused)". `ask` holds no options now, and `saidWrite` (ask.go) is the only caller.
- Fix: "said's guard on her words: a `### reply <n>` line in them would forge reply boundaries (N2 review F1)".

**F5 (fix before merge; duplicate rows): two rows of `TestPrecedence` repeat rows of `TestAnswerOutranksFound`.**
- knowledge_test.go:1115-1117 (a found stale of her answer is refused) repeats :1067 (`found:x`).
- knowledge_test.go:1130-1133 (an answer supersedes an answer) repeats :1074-1077.
- Fix: cut both from `TestPrecedence`. Keep its add-path, slot, person-key and field rows (:1112, :1118-1129).

**F6 (fix before merge; duplication and quality): two statements of "an `answer:` source goes to `answerCited`", and one leftover variable.**
- knowledge.go:438-442 (`validateNew`) and :581-585 (`stale`, commented "like validateNew") are the same 5-line block. Fix: one helper, used by both. For example, `answerCited` could return nil for a source that does not begin `answer:`.
- ask.go:199 `fields := map...` is a one-use variable left over from `keyedFields`. Fix: inline it back into `json.Marshal`.

**F7 (proposed node; RULES walk, outside the owns): the rule texts contradict W-646LOQ / D-73LOQ, which N2r builds.**
- Under r7, `raise_permission` (a permission) is stored from a row whose meaning is the stage's reading of her free words.
- These texts still say otherwise:
  - factory/RULES.md, Refusals and doors: "her free words never pass a ban or a gate (D-54HOU)".
  - factory/craft/questions-to-person.md:59: "Her free words never become a permission, an acceptance, a pass or a waiver".
- "code reads back only the offered tokens" (Text shown to a person) still holds literally: code checks only that the answer exists.
- Proposed node N2r-R1:
  - The craft line goes into N4's edit of the page (N4 owns `questions-to-person.md`).
  - The RULES line goes to the Architect, quoting W-646LOQ ("so this holds for rights too", `open` field). No node owns RULES.md.
  - Owner: the Lead opens the node.

**F8 (request; Changing the factory, and the mechanical layer):**
- (a) Commit a96fd26d names no invariants. RULES "Changing the factory" asks the commit or the report to name them. The builder's report, with its `similar:` and `friction:` lines, is not in my given list. If it names them, this is closed. If not, it is a fix before merge.
- (b) The attached layer has no tails for the spec DoD's `go test ./tools/rows/`, `go run ./cmd/factory rows` and `pages_check`. The craft page (+4 lines) and `part_ask` changed, and the golden briefs and page pins are read there. Request: the builder attaches those tails. I did not run them.

## Seam and class notes
- One rule (Q1), traced:
  - Write: `runSet` -> `keyRefusal(row, key, text, source)` -> `add` -> `validateNew` (`answerCited` on an `answer:` source) -> `sessionKeyRefusal` -> `keyRefusal` -> `keyedRow` (`answerRule`).
  - Read: `parse` -> `validate`, `validateEntry` -> `checkKeys` -> `checkSet`.
  - Both use `loadRules` (package data) and `lookup`, and the value is stored as `e.Text` unchanged.
- Asymmetries, all stricter on the write and none in the rights rule:
  - the cited answer must exist (accepted, r7 edge "a store copied without its request records reads");
  - the answer form on a `source: any` key;
  - `MaxText`;
  - scope membership;
  - `by: person`: refused on the write, read when the source is an answer.
- `secret_patterns` in `validate`, compared with `checkSet`:
  - same verdict on the source for every `by` (F1);
  - stricter when the table row is missing, which is intended;
  - blind to the field rule (`CheckWork` alone accepts a bad field cited from an answer, and the read then refuses it). That is acceptable for a parse check.
- Edges of r7 traced:
  - found source on a rights key -> `keyRefusal` `personOnly` (`TestRightsKeyFromAnswer`);
  - absent cited answer -> `answerCited` (`answer:T1/9`; binary test with the answer file removed);
  - cited answer with no reply -> `TestAnswerSource`;
  - malformed source on `stale` -> F2;
  - old `by: person` rows: read (`TestHerRowReadsAlone`), superseded only by an answer (`TestAnswerOutranksFound` :1080-1085), field not allowed -> file door (:1098-1102);
  - `work_root` -> `keyRefusal` and `validate`; `work_root.x` is refused by `permits`' field rule;
  - `secret_patterns` from `parse` alone -> F1;
  - old question file with key fields -> `TestAskKeyFlagsGoneOldFileReads`;
  - `ask` with the removed flags -> usage refusal "bad or missing value near" (free.go:58);
  - `said` with a forged reply head -> `saidWrite` -> `replyProblem` before `writeReply` (`TestSaidRefusesForgedReplyHead`).
- Removed producers and their readers: `part_answer` has no `%(outcome)s` and no closing-file sentence. `Q` has no `Key`/`Options`/`Scope`. No caller is left of `unresolvedLines`, `underHer` or `herAnswer`.

## Spot-checks
- DoD symbol Grep (`SetAnswer|AnswerProblem|KeyInfo|CheckOptions|keyOutcome|answerKey|unresolvedLines|d\.unresolved|underHer|personProblem|herAnswer`) over non-test Go: 0. Control `answerRule`: 6.
- `--key`:
  - `factory/data` and `factory/craft`: 0 (control `--blocks`: 1, assignments.yaml).
  - Non-test Go: 0 (control `--blocks`: 5).
  - The 13 files: only ask_test.go:349 and knowledge_test.go:1045, both tests that the flag is gone.
- `offered option` in the 13 files: feed.go:176 (F4) and craft page :59 (the OPTION class, which predates N2r). `unresolved`: 0. `resolve`: 3 hits, unrelated (path resolver, test comment). `SetAnswer`: 0. The positive control for this same shape found `answerRule`.
- `keys_test.go` is gone. The removed test names have 0 hits.
- `Entry.Key` is `json:"-"`, so a hand-written `entry` event cannot carry a key past `checkSet`.
- The old `said` key line was "her answer sets raise_permission = true ..." (567ebf98 ask.go:418), so the negative "sets raise_permission" check in `TestAskKeyFlagsGoneOldFileReads` is a real check.

## Probe
- Control: scratch copy `t-10475LOQ-critic-1`, `go test ./tools/knowledge/ -count=1 -run 'TestWriteEqualsRead$'`, PASS. Worktree `git status --porcelain` was empty before and after.
- Each mutant ran in its own fresh `git archive a96fd26d` copy (`t-10475LOQ-critic-2..4`), with a one-shot string replace that matched exactly once:
  - M1, keys.go `checkSet` `fromAnswer(ev.Source)` -> `false`: **killed**. FAIL at knowledge_test.go:1020: `{ticket_prefix answer:T1/1}: set <nil>, read ... protected or its value is not allowed`.
  - M2, knowledge.go `keyRefusal` `cited := fromAnswer(source)` -> `false`: **killed**. FAIL at :1020: `set ticket_prefix is set only from her answer ..., read <nil>`.
  - M3, knowledge.go:238 drop `!fromAnswer(e.Source) &&`: **killed**. FAIL at :1020: `{secret_patterns answer:T1/1}: set <nil>, read ... secret_patterns is set only from her answer`.
- No FAIL was an import or collection error.
- `TestWriteEqualsRead` crosses all 28 rows of the table file, each field name, both sources and the place value. `work_root` is checked both ways. The positive control is `stored >= len(keys)`. It does fail when `keyRefusal` and `checkSet` diverge (M1, M2). Its hand rows are `by: session` only. That is not a gap, because `set` cannot write `by: person`.

## Trail
- Read:
  - spec r7 items 1-6, edges, owns and DoD; the plan review (t-10474LOQ);
  - factory/RULES.md whole; FACTORY.md section 7 (answer lines); W-646LOQ and D-73LOQ (owner-words.yaml); part B N4 owns line;
  - the whole diff;
  - knowledge.go: 95-345, 395-600, `canSupersede`; keys.go: 40-190; cli.go `runSet`; ask.go: 150-200;
  - knowledge_test.go: 180-227, 556-610, 881-935, 943-1135; install_test.go: 350-366.
- Ran: the Grep lines above; the probe above; `git log -1 a96fd26d`.
- DoD run, `cd /home/user/wt/t-10475LOQ/factory && go test -count=1 ./tools/free/ ./tools/knowledge/ ./cmd/factory/ ./tools/install/`:
```
ok  	factory/tools/free	44.249s
ok  	factory/tools/knowledge	0.539s
ok  	factory/cmd/factory	1.094s
ok  	factory/tools/install	0.060s
```
