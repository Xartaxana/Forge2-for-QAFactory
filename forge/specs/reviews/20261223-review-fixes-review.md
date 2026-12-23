# Review of 564d94b7: fixes after the outside review (critic, t-10844IMT, 23.12.2026)

Verdict: fit_with_fixes. No blocker; six small fixes, all before merge.

- G1: fit_with_fixes -- the gates refuse what the spec says and return no real record for nothing; F1, F3, F4, F5.
- G2: fit -- the share text gives the spec's numbers in every share row; 4 of the 6 real requests were returned by the old "exactly one is main".
- S1: fit_with_fixes -- flags and reader are right; F2, F6.
- S2: fit -- the names I looked up exist (trail).
- Tests: fit_with_fixes -- 3 of 4 mutants survived, two of them load-bearing (F4).
- One road: fit -- one text reader in `local`, one form `--file`, no project or language name in code.
- Factory node: fit -- the three answers stand in the spec and hold in the code.
- Duplication and consistency: F3 (the door's text stands twice). Otherwise none found: grep of `os.Open|ReadFile|ReadBounded|ReadText` over `free` and `collect`.
- Code quality: fit; no function over 60 lines or 3 levels among the new ones.
- VARIETY: fit -- only a second bad `route_doubt` stops a request, the spec's choice.
- class completeness: every edge row walked; neighbours: numeric names, places outside the project, the end print.

## Findings

**F1. A numeric action id is named by the row's place, so the wrong action is named** (`gates.go:721 rowName`; fix before merge).
Input: `done: [{"action":2,"evidence":[]},{"action":1,"evidence":["a_test.go"]}]`. Output: "action 1 in `done` ... needs `evidence`". Action 1 is whole; 2 is the bad one. `readPlan` accepts numeric ids (`fmt.Sprint`), and the old text printed the value with `%v`, so this is a regression.
Fix: in `rowName` take a non-null value by `fmt.Sprint`, as `readPlan` does; name a row without a label "row 1", not "action 1". One test row.

**F2. Three texts tell the agent to write the reply to a file and do not say where** (`assignments.yaml`, row `part_ask_led`; `next.go:254 saidCommand`; `START.md`, Work on one request; fix before merge; the spec's gap too).
Only the command text names a place (`.light-factory/reply.md`). An agent that has only the print may write `reply.md` in the project root. The factory then lists it as a changed file: probe on `gitWorld`, output "what differs now ...: reply.md". By START.md the stage's end check then asks the person to keep or undo it. Standard input left no file.
Fix: name `.light-factory/reply.md` in the three texts, the name `adapter.go:412` already uses. Goldens follow.

**F3. The door meant for the stage is printed to the person, once per bad row** (`gates.go:529 evidenceDoor`, `gates.go:725 defectDoor`, `changes.go:215 debt`; fix before merge).
Input: three done rows with no evidence, left after the return. Each problem is 454 characters, 1362 together, about 350 of each being the door. `debt` puts the whole problem in `line`, `endNotes` prints it, and the command text tells the agent to show each `debt` line. She reads the stage's instructions three times. (Read in code, not run.)
The same door also stands in `gate-rules.yaml`, T2 `door`, which nothing prints (the spec says so).
Fix: start both doors with one shared mark and cut `line` at it in `debt`; `problem` stays whole, because `left` counts rows.

**F4. Two load-bearing branches have no test** (`gates_test.go`, `TestGates`; fix before merge).
- `route_doubt` as a list, number or boolean: with the check narrowed to strings the test stays green. This is the silent loss item 12 repairs. Row: `planDoubt("[\"work\",\"answer\"]")`, refused.
- "both empty" said beside "must be a list" (`gates.go:518`): dropping the condition survives, since rows look for one text only. Assert in "T2 done not a list" that no problem says "both empty".
- Weaker: a defect that is no object has no row. The mutant there changes only the refusal's words, `isFile` still refuses. Row, if there is room: `"defects":["x"]`.
Room: "T2 evidence empty" (`gates_test.go:331`) goes through the same branch as "T2 done with no evidence" and "T2 evidence a string"; it can go.

**F5. A defect file kept outside the project gets a refusal that does not fit** (`gates.go:725`; the same words in the `free_final` form line; fix before merge).
Input: `"file":"../out/a.png"`, the file existing. Output: "is not a file here; name the file that describes the defect; when the defect stands only in the answer or in a tracker ...". Neither case is this one, so the stage has no move.
Fix: "when it stands only outside the project, in the answer or in a tracker, name ..." in both places. Golden "FINAL" follows.

**F6. Test names and comments still say stdin** (fix before merge).
`ask_test.go:153`: the table field `stdin` now holds the file's words; rename it `words`. The comment above `TestReplyLandsByteIdentical` says "their reply on stdin". `collect_test.go:298` uses "`targets` has 2 main targets", a refusal that no longer exists; any present refusal serves.

## The four questions

1. **Error direction.** The new gates over copies of the six finished requests under `C:/QAFactory/mybooks-runs`: no return by any new check. Seven knowledge sources (`../MyBooks/...`) showed as missing: an old check, and my copy lacks the neighbour folder. Page names were not judged (the test's index is a fixture).
2. **Texts.** `gate_return` reads right for a fresh subagent and for the same one. The executor's line, the T2 door and the `not_done` form agree. Trouble only in F2, F3, F5.
3. **`said` flags.** Order: request found, 1.0.0 request refused, `--option` with `--file`, neither, `--option` without `--question`, then the old checks. An empty value and a repeated flag are refused by `parse` as before.
4. **Size.** 172 added, 94 removed. Needless: the door's second copy (F3), the test row named in F4. The three thin readers in `free` each carry their own words; not duplicates.

## Edges with no test

By my probe, all as the spec says: evidence null, a number, an object; an object as an item; `a_test.go:12`; `done`, `not_done`, `learned` null or absent; a `not_done` row or a defect that is no object; a defect that is a folder or outside; `defects` null, `[]`; `pages` null; `route_doubt` `""`, `[]`, 5, false; a missing reply file; a byte-order mark and a non-UTF-8 byte (kept).
By reading only: `questions_open` null or `[]`; a byte-order mark in `collect words`.
The one difference is the row's name in F1.

## Siblings

Standard input: only `record_cli.go`, `knowledge/cli.go` (both named by the spec) and comments of other commands. One main target: only the fixture in F6.

## Trail

- Read: the spec; the diff apart from `golden.json`; RULES.md in part (its last sections); the outside review only as the spec cites it; `run.go`, `next.go`, `state.go`, `changes.go`, `paths.Place` in part; the data rows.
- S2 names looked up: `actions`, `read_when`, `knowledge.yaml`, `session_id_from`, `FACTORY_HOST_PROFILE`, `FACTORY_STORY`, `refile`, `--after-cut`, `--trust-sha256`; not every name.
- Clone `scratchpad/t-10844IMT-1/repo`; control run of the diff's tests in `free`, `local`, `collect`: ok.
- `mutate_once.py`, target `gates.go`, test `TestGates`:
  1. "both empty" condition dropped: `outcome: survived`
  2. `isFile` in `evidenceFault` replaced by `os.Stat`: `outcome: killed`
  3. `readDoubt` refuses strings only: `outcome: survived`
  4. `defectProblems`, blank-file case narrowed: `outcome: survived`
- CI: `gh run list --branch w/t-10841IMT` prints nothing: no run for this head; it needs a pull request before the merge.
