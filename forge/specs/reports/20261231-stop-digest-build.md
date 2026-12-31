# Build report: the stops of the story, a digest and the full list (t-11803CWD)

Branch `w/t-11803CWD`, commit `e74e49847` on ff5d897ce, not pushed.

## dispatch check
1. Claims. Readers and writers of `questions/`: holds (search for `.Create(` found `writeQuestion`; nothing else writes a `.txt` there). START, the chat page and its golden copy order the whole list: holds. Spec "the golden files are regenerated": false for `rows/testdata/briefs/golden.json` and `amend-rows.txt`: they hold no stop row and no new row exists, so both are untouched.
2. Parts. Conflict: "texts as written" against "universality.py rc 0" (below). Silent: whether "what the story is about, in two or three" belongs to the common frame or to the `story_sources` middle. I took the middle: the plan stop prints no understanding rows and the general row also serves flows that are not stories. E3 "a secret in a row": the record refuses a secret in a row ("mask the secret value"), so the test puts it in a form problem line.
3. Outside owns: none.
4. Mechanism: the dispatch's line was not printed. `mechanism_paths` gives `factory/data/assignments.yaml` (MECH) and `factory/data/craft-pages.yaml` (MECH), both in e74e49847.

## Items
- DONE 1, the file: `listBeside` in `factory/tools/free/stop.go`, called from `openStop` (open stop) and `writeStop`; the lifted-stop print names the `.txt`.
- DONE 2, the four rows: `factory/data/assignments.yaml`.
- DONE 3, `part_ask_led`, `craft-pages.yaml`, its golden copy, `START.md`.
- DONE 4, `docs/story.md`, `docs/free-request.md`, `README.md`.

## Deviations
- `story_sources` says "the sources that were read", not "the sources read": `universality.py` reads the latter as a document heading form (`new: ... (doc_heading)`, rc 1). If the wording must be verbatim, the door is an allow row in `forge/universality-names.json`, outside my owns.
- `listBeside` takes the stop list: a separate `if` in `openStop` raised its cognitive count to 19, a new finding.

## Siblings
Search "whole text|word for word" over `factory/`. One further line, not mended: `part_language` says a question's own text "stays in the person's language, for the chat shows it word for word". It is about the language of questions, not an order on showing a stop.

## Choices (otherwise)
- A line not beginning `For the agent only:` -> kept in the file.
- The file already exists -> left as it is, not compared. A process killed mid-write would leave a short file that is never repaired.
- A stop no longer open (answered or carried) without its file -> none is written.

## RULES.md by heading
- Minimal code: the person could not use a 30,000 character paste.
- Text shown to a person: both answers, their consequences and costs are ordered; no code checks wording.
- Contracts between code and roles: the path the text names is the one code writes.
- Delivery and reporting: the printed path is project-relative.
- Writing factory code: standard library only.
- Universality: a performer with an unknown word is counted under it; a stop from an older package orders no digest.
- One action, one way: one writer of `<n>.txt`, derived from the question's own text.
- Continuity: empty outcome is "no stop, no file"; producer and texts change in one commit.

similar: grep `ReplaceAllString|HasPrefix(..For the agent|SplitSeq|strings.Lines` and `\.Create\(` over `tools/free`, `tools/collect` -> `gates.go:745` differs (strips brackets from a level); `ask.go:409` differs (takes the next number); `collect.go:407` differs (another file, same "exists is fine" form). Positive control: the new lines are among the hits.
friction: not measured: the digest's effect shows only in the next run of the story, which is not ordered.

## Numbers
Code, nonblank non-test Go: 24 added, 1 removed; `estimate: 12` (over: imports, comments, error returns). Branch lines without renames and rewords: test 24, code 25.

## Verification
- DoD tests, exit 0: free 444.353s, rows 4.688s, host_adapter 8.333s, pages_check 5.914s, cmd/factory 36.461s (`ok` each).
- `universality.py` rc 0.
- staticcheck, cyclomatic, cognitive, clone, errcheck, dead: `0 findings` each.
- `ci.py --local --head HEAD` after the commit: exit 0, no FAIL line; Go jobs are `local: false`.
- Red runs: before the code, `look 0: ... 1.txt: The system cannot find the file specified`; with the `writeStop` call removed, the same at look 0; with the `openStop` call removed, at look 1.

Needed beyond `given`: `ask.go`, `flow_test.go`, `run.go`, `local/store.go`, `free-stages.yaml`, `brief_test.go`, the docs.
