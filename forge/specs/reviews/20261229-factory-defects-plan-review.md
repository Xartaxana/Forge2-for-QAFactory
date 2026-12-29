# Plan review: the factory's known defects, parts A and B (t-11596CWD, 29.12.2026)

Reviewed at 5dc6c5ac3, with the Lead's rulings of the brief in. Places are below `factory/tools/` unless the path starts otherwise. "The AWS name" below is the name of the variable that holds the AWS secret key.

## Verdicts

part A (`20261229-factory-defects-a-spec.md`): blocker -- two new texts are false on a road they are read on (A1, A2); failure_class: spec. The code is right; it clears when the texts below are taken in, no new draft is needed.
part B (`20261229-factory-defects-b-spec.md`): blocker -- one new text promises the person a mask the code does not have, on a file that leaves the project (B-1), and node B9 is owed (B-2, the leak is real); failure_class: spec. It clears the same way.

Dropped and gone items: no verdict is wrong. No drop leaves private data leaving the project unsaid on a page (8: safety.md, "Other encodings are not"; 10, 11, 12, 14, 15: collect.md, "What is cleaned", "What it prints").

## Open point 1, B9: it leaks

Run: main-6 copied into the scratch, installed in a scratch project, `factory collect words` on 14 invented texts, then `factory collect pack`. V is an invented 40-character value.

| After the AWS name stands | Stored record | |
|---|---|---|
| a blank, a tab, two blanks | `my key is <secret> V please` | leaks |
| ` is V`, ` -> V`, a quote and V, a table bar and V, V on the next line | the name hidden, V kept | leaks |
| `=V`, `: V`, the JSON pair | `<secret>` | hidden |

The pack held V 9 times: every leaking record. The command also printed "A secret or a mail address was removed from your words.", which is false to the person.

**The draft's widening is not the one to take.** One match over name and value turns the JSON pair into `{"<secret>"}`, which is no JSON; `secret_rows_test.go::TestJSONOutput` asks for a masked key and a masked value. A second row does it, additively. I ran the same 14 texts with that row in the scratch copy: V stands in no record and 0 times in the pack; the JSON pair gave `"<secret>": "<secret>"`; the sentence "the key is in the variable ... of the build server" lost the name alone, as today.

### Node B9, whole

`factory/data/secret-patterns.yaml`, a new row after `aws-secret-name`, which stays as it is:

```
  {"id": "aws-secret-value", "kind": "token_regex", "pattern": "(?i)aws_secret_access_ke[y][^\\r\\n]{0,40}?(?P<secret>[A-Za-z0-9/+]{40,})", "what": "the value of the AWS secret key after its variable name, whatever stands between them; the row above refuses the name itself"},
```

`owns:` add `factory/data/secret-patterns.yaml`, `factory/tools/secret_rows/secret_rows_test.go`, `factory/docs/safety.md` (part A writes that page first).

Edges:
1. Name, then V after any 0 to 40 characters of the same line: both hidden.
2. The name ends a line and V stands alone on the next: hidden too, through `local/store.go::Store.pairs`, which asks the table about both lines as one.
3. A text with the name and no run of 40: the name alone is hidden or refused, as today. No text is newly refused: the row matches only where the name does, and the name is refused already. This holds for the forge's commit hook as well; it prints one more line for a line it refused before.
4. V before the name, V more than 40 characters after it, a shorter value: stay, as today.
5. Old records are cleaned anew by the pack; none is rewritten.

Test: `TestRedact`, two rows (name, blank, V; name, ` is `, V), each wanting two masks; `TestRedactTextPairs`, one row for edge 2. All fail today. V is built in the test (`strings.Repeat("a1", 20)`), the name split as in `TestJSONOutput`. Not run by me: `secret_scan.py` over the new row. By reading, its `check_row` takes a `secret` group with no `ref`; the builder runs the hook's narrow test.

Page `factory/docs/safety.md`, "The secret check": after "is itself a match, whatever stands after it" put ", and a run of 40 or more letters, digits, `/` and `+` that follows it closely is a match too" before ", and so is a web address".

project differs: a value of another form is described by the project's own pattern. free agent: no -- it has no mask. Harness: any. Estimate: 1 line, 5 with tests.

## Open point 2, `part_check_return`: it stays

It is not the only return. `factory/data/free-stages.yaml`, row `story_check`, has `returns: 2`, and `free/back.go::returnSlots` already picks the sentence: while one is left, "The critic reads your repair once ... and may send something back one last time"; at the last, "Nobody reads this repair after you, and the report will say so." The text also gives the moves RULES asks for: put right, "or why nothing", "One you do not agree with stays as it is", and in live mode `part_ask` closes the brief. No words are owed.

## Findings, part A

**A1 (N1; blocks; `free/next.go::readReply`). The way on named by the refusal is refused again.** Order: the person pastes a password; the refusal says "write where a secret is kept in place of its value"; the agent writes `password: [removed, kept in the vault]`, or `password: Bitwarden`, or the AWS name as the place; the same refusal comes. Shown with the same check through `knowledge add`: each of these is refused. Two more cases: the agent often cannot know where the value is kept, as the person only pasted it; and `local/store.go::Store.Check` also refuses a file that is not UTF-8 (a shell's UTF-16 redirect), for which advice about a secret is false. This holds at every stage, since all callers share the text. Replacement for the format string:

```go
return "", fmt.Errorf("free: the reply: %w; nothing was recorded. In that file put plain words in place of the secret and of the name and sign before it, such as `the test user's password, in the team vault` or `the test user's password, given in the chat`; save the file as UTF-8 and give the same command again", err)
```

Both examples were run and pass the check (`knowledge add` took them). Add to the test one step: the same command with that sentence in the file is taken, for the three commands of edges 1 to 3. RULES asks it ("a test opens every door a refusal names").

**A2 (N6, T2; blocks; `gate_return`). False in a story.** The row serves every stage. "Then stops the request after the planning step": a story's step `story_plan` ("the check plan") reads that as itself, but `free/run.go::left` stops only on `plan_form`, the free request's planner; a story's leftovers become debts. The agent is told of a stop that does not come. And for the planner, writing why a form cannot be met does not prevent the stop. Replacement:

" The step gets no second return for these lines: meet each one, or say in your record why it cannot be met, or, where your brief lets you ask, ask the person what blocks. What the check still finds then is told to the person as not met; if it is the form of `plan.json`, the request stops there."

Verified: an answer turn keeps the spent return (`free/ask.go::answerTurn` hands on `r.returned`), so "no second return" holds on the asking road.

**A3 (N6, O1; before merge; `ban_question`).** "They change nothing there" and "your repository stays as it is" still promise what no code holds: START.md says a write the harness lets through is not stopped. Replacement: "they are told to change nothing there, even where you allowed it before, and to leave the work as a patch (a file that holds the changes) under `.light-factory/`".

**A4 (N6, T1; before merge).** A sibling on the same page, "Where their answer acts": "The runner stores it after the last gate" names the runner that is gone. It becomes "The factory stores it after the last gate". A sibling of D1: `rows/free_stages.go`, the comment "one launch, ungrouped", becomes "one brief, ungrouped"; add the file to `owns`.

**A5 (N6, "work root"; before merge).** The ruling adds it, the spec does not carry it: two refusals in `free/ask.go` ("nobody is asked in this mode", "HEAD here cannot be read"), and `ask_test.go` pins the first by its old words. That pin is the red test.

**A6 (N6, item 20; before merge).** "Unless it comes from your answer" is too wide: `free/save.go::owners` spares only answers of this request. Write "unless it comes from your answer in this request".

**A7 (N2; before merge; docs/knowledge.md).** "and the journal records the end" is false for a host with no session id (item 4), and nobody was told otherwise before. Drop this page change; the code and test stay.

**A8 (N5).** The row `blank origin` passes on today's code, so it is no red test. None is owed for a removed key; say so in the spec. It keeps the blank check covered.

## Findings, part B

**B-1 (B7, item 14; blocks; `craft-pages.yaml`, `qa-collect`, step 2).** "with the secrets, mail addresses, names and folder paths the factory recognises replaced" tells the person that names are hidden. The code hides their own user name and the project's name; collect.md: "Neither cleaning knows the names of other people, firms or products." A person who names a client then relies on it. Replacement for the clause from "that their words": "that in the file the secrets, mail addresses, home and project folder paths and their own user name are replaced where the factory recognises them, that names of other people, firms and products stay until they ask you to change them, and end your turn."

**B-2.** Node B9, above; blocks.

**B-3 (B7, O9; before merge; START.md).** The new sentence names two exceptions and gives no move for them. Replacement: "Git skips `.light-factory/collect/` by the `.gitignore` the factory puts there, unless a `.gitignore` of the project's own stands there or git already holds its files; then, and under any other version control system, add that folder to the project's ignore rules now, or leave it out of every commit: what the factory records there is for its developers only."

**B-4 (B3; before merge; docs/dashboard.md).** "Warnings names a gap once" is not so for `dashboard/price.go::Price`, "%d server tool uses with no rate": each count is its own line. Write "Warnings names the gaps and does not say which lines they touch, and a long list is cut."

## What can go

- **N3 whole.** The case is a `.light-factory` that is a file on Linux or macOS; the install prints the stop line and then its own true refusal. The test passes on Windows before and after, so nobody here sees it red. If it stays: `ENOTDIR` compiles on Windows (`syscall/zerrors_windows.go`).
- `TestMissingCraftPageIsNamed`: a package copy for one word; the one-line change stands without it.
- B6's test row "a field nobody reads": it pins a removal; `local.DecodeJSON` refuses unknown fields anyway.
- N2's page sentence (A7).
- Worth most: N1, N2, B1, B2, B3, B9. The rest are cheap words.

## Standing questions

Spec fit and edges (Q1, Q2): as the findings; N2 on a rerun adds no end, B2's pattern gave edges 5 and 6 as written (tried in Python).
Tests (Q5): fails today by reading: N1, N2, N4's install row, golden, B1, B2, B3, B4, B5; not: N5, N3 on Windows. Sums by the specs' own estimates: A 18 code and about 68 test lines, B 28 and 32; the cuts take about 20, B9 adds 4. Not counted against forge/TESTING.md item 5.
Seams (Q3): safety.md is now in both parts; A first, then B.
Duplication (Q6): none found: `readReply` is the one reader of reply files (grep over `tools`, `cmd`: 4 calls, all in N1).
One road (Q12): fit -- no node names a language, a project or a case.
Request begun on the older package: none stopped; old raw replies are still read and masked in print; no record form changes.
`project differs:`, `free agent:`: present on each node. Harness: fit -- no node needs a shipped profile; D2 removes a key of one profile that no code reads.
VARIETY (Q10): fit -- nothing blocks or defaults on an unknown value.
`otherwise:` cases tried: N1, a reply in UTF-16: refused with false advice (A1); N2, a plan with no actions: the end is recorded; B1, a start with no session id: `unknown`; B2, a name in quotes: stays, the page says so; B3, two causes: both lines; T2, a story step: false (A2).
Siblings not named by the drafts: N1 the non-UTF-8 refusal; N2 none (`save.go` read); N4 none (`swap.go` read); N5 none (`Status`, `OnUnknown` grepped, positive hits at their definitions); N6 A4; B1 none (`commands.go` read); B2 none (`mask` is the one door); B3 `Price`'s counted cause (B-4); B4, B5 none (`cmd.go`, `startOver` read); B6 N5, named by A; B9 the next-line value, covered.
class completeness: secrets walked by separator, line break, JSON, case, length, order; refusals by cause, stage, command.
replacement texts: A1 to A4, A6, B-1, B-3, B-4, B9 re-read; not re-read: none.
probe: none -- a plan gate, no new behaviour in the tree.

## Trail

Read whole: the given files; `free/next.go`, `free/back.go`, `stop/stop.go`, `journal/commands.go`, `collect/collect.go`, `secret_rows/*.go` but for part of the tests. In part: `free/ask.go`, `free.go`, `save.go`, `run.go`, `install/swap.go`, `dashboard/page.go`, `price.go`, `cmd.go`, the data rows, tests and pages named.
Run: the scratch runs above, in `scratchpad/t-11596CWD-1`; `go test -run 'TestRedact$|TestJSONOutput' ./tools/secret_rows`: ok, 2.967s. Nothing in the tree was changed but this file.
Not done: items 5, 16, 17, 19, 21, 23, 29, 31 were judged from the drafts' reasons and the pages, not traced again.
