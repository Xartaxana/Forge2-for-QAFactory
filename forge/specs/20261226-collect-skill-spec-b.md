# Spec: collect skill, phases 1 and 2, part B (26.12.2026)

designer: t-11122ALQ. Card of the work list: L-379JGZ. Part B of `forge/specs/20261226-collect-skill-spec.md`: cards CS2 and CS3. Part A holds the scope and invariants (section 1), the pack file (section 2), card CS1 (section 3), the readers (section 6), the forks and their rulings (section 7), the small choices (section 8) and the reading trail (section 9); section numbers are kept.

## 4. Card CS2: the skill page and its road

owns: `factory/data/craft-pages.yaml`, `factory/tools/pages_check/selfcheck.go`, `factory/tools/pages_check/run_test.go`, `factory/tools/pages_check/pages_check_test.go`, `factory/tools/host_adapter/adapter.go`, `factory/tools/host_adapter/adapter_test.go`, `factory/cmd/factory/verbs_test.go`, `factory/cmd/factory/project_test.go`, `factory/START.md`
test target, from the folder `factory/`: `go test ./tools/pages_check ./tools/host_adapter ./cmd/factory`
estimate (not measured): 40 nonblank Go lines and 20 data lines.

### 4.1 Data and readers

1. `selfcheck.go::Common` gains `MoreCommands []Command` with the key `more_commands`; `type Command struct { Name, About, Entry string; Text []string; Request bool }` with the keys `name`, `about`, `entry`, `text`, `request` (absent: the call carries no request).
2. `func (c Common) Command(name string) (Command, bool)` is the one reader of "which command": `""` or `CommandName` gives the first one built from the existing keys with `Request: true`; else the row of `more_commands` with that name. `func (c Common) CommandNames() []string` lists all, the first one first. The existing keys keep their names and values: the branch of the story flow changes this file too.
3. `register --print` gains `[--command <name>]` (same form rule as the other two, once). `Usage` becomes `host_adapter list | register --print [--profile <id>] [--name <name>] [--command <name>]`; the shape refusal `expected [--profile <id>] [--name <name>] [--command <name>], each once, …`. An unknown name is refused, exit 1: `no command <x> in this package; it has: qa-factory, qa-collect`.
4. `register` and `commandBlock` take the chosen `Command` in place of `CommandName`, `CommandAbout`, `CommandText` and `EntryLine`; `--name` renames the chosen one. In the text the slot `<work>` is filled with `paths.WorkRel(s.Project, s.Work, "")`, beside the three slots filled today. For a command with `request` false the filled call loses `<request>` and the `:` and spaces left at its end: `/qa-collect`, `qa-collect`. The checks of a host's form are unchanged.
5. With no `--command` the print is byte for byte today's: `register-claude-code.golden` does not change and `measure/tools/arm.py::parse_register`, which takes exactly one block, reads it as before. This is why the second command is a flag and not a second block in the same print.

The row added after `command_default` (JSON strings on one line each; `<x>` slots as shown):

- `name`: `qa-collect`
- `about`: `Gathers what the light test factory recorded about itself in this project into one file that the person may send to the factory's developers. Use it when the person calls it or asks to report on the factory.`
- `entry`: ``When the person calls `<call>` or asks to report on the QA factory itself, follow the command text at `<command place>`; never on your own. (light-factory entry)``
- `text`, nine lines:

1. ``Do this only when the person asks. It makes one file for the factory's developers out of what the factory wrote down about its own work here; neither you nor the factory sends anything.``
2. ``Ask the person two questions in one message, in their language: say first that you ask because only they know this, then: what went wrong or got in their way with the factory, and what it should do differently. Say that they may skip either, that their words go into the file as they are, less secrets and addresses, and end your turn. Ask once; when their call already answers, do not ask.``
3. ``Write their reply word for word to `<reply file>` with your file-writing tool, never through a shell command line, and run `<factory> collect words --file <reply file>`. For each fault of the factory it names, write one English sentence of your own to the same file and run `<factory> collect finding --kind <broken, poor_result, no_page, missing, or a word of your own> --file <reply file>`. When all is recorded, delete `<reply file>`: it holds their words as typed.``
4. ``From the project root run `<factory> collect pack --questions answered`; the word is `declined` when they gave no answer to either question, and `not_asked` when nobody could be asked.``
5. ``Read the file it names, whole. Tell the person in plain words in their language what is inside, how many of each, and every line of the print about something left out, not masked or not checked. Name each firm, product and person you see in the texts and offer a word to put in its place. On their yes change only the text between two quote marks, with no quote mark and no backslash in your word, or delete a whole row; then check that the file still opens as JSON.``
6. ``When the print says that collect files are already in the repository, `git ls-files -- <work>/collect` names them: tell the person. `git rm -r --cached -- <work>/collect` takes them out and keeps the files in this folder; then move each file of `<work>/collect/words` that the list named to `<work>/collect/words-before`, which the pack leaves out and names, or the next file would carry them as this person's own; when another person pulls that commit, git deletes their copies, so they make their file first. Run it only on the person's word, and leave the commit to them. A words file in that list is not in the file, because it may be another person's: when it holds the person's own words, they may say them again: record them as in step 3, run step 4 again and do step 5 anew on the new file, which holds none of your changes to the first; the new file is the one to send. When the print says that it could not check, use the project's own version control system, if it has one, to see whether it holds files of `<work>/collect`, and tell the person what you find; take them out only on their word, with the files kept in this folder.``
7. ``Never add `<work>/collect` or the file to the project's version control, whichever system it uses: these data are for the factory's developers and the project has no use for them. Git skips the folder by the factory's own rule; under another system leave it out yourself at every commit.``
8. ``End with the path of the file and say that nothing was sent: the person sends it themselves, the way they reach the factory's developers.``
9. ``When the program does not start here, or refuses and its line names no way on (a stopped factory names one: follow it), make the file yourself: first `<work>/collect/.gitignore` with the one line `*`, if there is none; then `<work>/collect/pack/by-hand-<n>.json`, `<n>` the first free number, as one JSON object with `schema` `collect-pack/1`, `project` the text of `<work>/collect/project.txt` or an empty text, `questions` as in step 4, `words` a list of objects with `name` and `text` (their reply, named `by-hand-<n>`), and `findings` a list of objects with `name`, `kind` and `text`: one for each fault they name, called `by-hand-<n>-1` and on, and one for each file of `<work>/collect/findings`, with its file name and its own `factory_version` and `at`. Tell the person that other records in `<work>/collect` are not in it. Leave out every password, key, address, user name and folder path yourself, say that no program cleaned it, and go on from step 5.``

The two questions are free by the owner's word (W-240: "two free questions"), so they offer no closed answers; the rest of the question form of `factory/RULES.md` (why it is asked, what is needed, how to answer) is in step 2.

`factory/START.md`, two places, nothing else there changes:

- Check the local setup, step 2, at its end: ``A second command, `qa-collect`, gathers what the factory recorded about itself into one file the person may send to its developers: print it with `factory host_adapter register --print --command qa-collect` and the same `--profile`, and place its line and its file the same way, again after an update; a `--name` you gave the first command is not for this one, because two commands of one name take the same file. Git skips `.light-factory/collect/` by the factory's own rule; under any other version control system add that folder to the project's ignore rules now, or leave it out of every commit: what the factory records there is for its developers only.``
- Work on one request, last item, at its end: ``When the person wants to report on the factory, `factory collect pack` puts these records into one file under `.light-factory/collect/pack/` and sends nothing; the `qa-collect` command text leads through it.``

### 4.2 Edges (7)

| id | case | expected | keeps |
|---|---|---|---|
| D1 | no `--command`, or `--command qa-factory` | today's print, same bytes | one block for `arm.py` |
| D2 | `--command qa-collect` on a host with a `command` row; on one with none; with no profile fitting | the same print form: entry place, entry line, place, call, form line, one block with its end mark | P31, axis 8 |
| D3 | the call of a command with no request | no `<request>`, no trailing `:` | the call is typeable |
| D4 | `--command` unknown, empty, twice, not an id; `--name` with `--command` | refusals as in 4.1; the name replaces the chosen command's alone | a refusal names its door |
| D5 | a row with an empty field, a repeated name, a colon or a mark in `about`, an `entry` without `<call>` or `<command place>` | the index check names the row | package data is checked by a test |
| D6 | `more_commands` absent (an older fixture) | the first command works; the list holds one name | absent means none |
| D7 | a text line naming a verb or a word no command has | `TestNamedVerbsAreShipped` reports it | shipped-verb rule |

### 4.3 Tests

- T1 `TestRegisterSecondCommand` (adapter_test.go, `commandStore` with and without `toyHost`; the fixture's `commandKeys` gains one row): D2, D3, D4. (this spec, 4.1)
- T2 the existing golden check is run unchanged and must pass with no rewrite (D1); `TestRegisterOnInstalledPackage` also runs `--command qa-collect` for every shipped profile and finds `collect pack` and one block.
- T3 `verbs_test.go`: `TestNamedVerbsAreShipped` reads the text of every `CommandNames()` entry (D7). `TestShippedVerbsAreNamed` works by command and is unchanged; the step `pack` is named by the page and by START.md.
- T4 `run_test.go::validateCommand` walks every command (D5); `pages_check_test.go` gains only the rows of D5 that no check of the first command already fails for (a repeated name, an `entry` without its slots).
- T5 `project_test.go::TestStopHoldsEveryCommand`: `collect` gains the list `pack`, refused under a stop.

Battery rows. cli-args: D4 covers empty, twice, not an id (spaces, quotes, wildcard and non-ASCII all fail the id form). record-file: the index is package data read strictly by `local.DecodeJSON`; D5 and D6; the other rows are held by `TestStrictProfileAndPages`. generic: not applicable, no outside input.

project differs: the name `qa-collect` taken by the project's own command -> `--name`; a harness with no row or an unlisted one -> the default form, said in the print; the person's own way to answer -> any reply is taken word for word; another version control system or none -> step 7. The language of the project's people -> steps 2 and 5. It works on a harness no package file names (W-662LOQ): D2, third case; and where no program runs: step 9.
free agent: no worse: a free agent with no page would not know that these records exist. It serves an agent outside any request; it asks nothing of one who does not call it, but adds one entry line to the file the harness reads at its start.
otherwise: host -> the default form. An answer of the person: none, partial or beside the point -> kept as it is, `declined` only when both are unanswered. A program that cannot run -> step 9. A stopped factory -> the existing refusal names its door. A version control system the page does not name -> step 7 holds for all.

## 5. Card CS3: the ranking

owns: `measure/tools/collect_rank.py` (new), `forge/tests/test_collect_rank.py` (new), `forge/mechanisms.json`, `forge/calibration.md`
test target: `python -B -m pytest forge/tests/test_collect_rank.py -q -p no:cacheprovider`
estimate (not measured): 190 nonblank Python lines, standard library alone.

Place: `measure/tools/`, because its reader is the weekly reading beside `measure/tools/calibration.py`, and it measures the factory in projects; `forge/tools/` serves the state of this repository.

### 5.1 Behaviour

`collect_rank.py <folder> [--top N]`; `--top` is a whole number from 0, default 20, 0 shows all. Exit 0 when the folder was read, also with skipped packs or none; 2 for a mistyped call, an absent folder, or a folder that, links resolved, is or lies under a folder holding `forge/COORDINATOR.md` (any checkout of this repository, one older than this tool too) (`the packs stay outside this repository, which is public: move the folder`). It writes no file. Standard output is UTF-8 with `errors="backslashreplace"`.

1. **Files.** Each entry of the folder, by name, not below it. A regular file ending in `.json` (any letter case) but `same-projects.json` is read, at most `LIMIT + 1` bytes, `LIMIT = 64 MiB`. Skipped with a line `skipped: <name> -- <why>`: a link, a folder, another ending, over the limit, not UTF-8, not JSON, nested too deep (`RecursionError`), a repeated key in an object (`object_pairs_hook`), no object, no `schema` of the form `collect-pack/<digits>`, a number other than 1 (`a newer shape: update this checkout`). A byte order mark is taken (`utf-8-sig`).
2. **Projects.** `project` is a non-blank string -> that number; else the pack is its own project, `unnumbered-<first 12 of the sha256 of its bytes>`. A pack with no number is named in one line with the name it got. `same-projects.json` in the same folder joins numbers: `{"same": [["<number>", "<number>"], …]}`; lists that share a number join into one. A joined project is shown by its least number and `(+<n>)`. The file absent -> nothing is joined. Broken or of another form -> `same-projects.json not used: <why>`, nothing is joined, the rest is ranked. A number no pack holds -> named in one line. Nothing is ever joined by content.
3. **Records.** For each of the five kinds a list of objects, each with a text `name`. A row counts once by (joined project, kind, name, the row's content as JSON with sorted keys). An absent or null kind is empty; a kind that is no list, and a row without its form (`text`; `steps` a list of objects; `request_masked`; `stage` and a list `problems`), is counted in `rows not read: <n> in <file> (<kind>)` and the rest goes on. A `left_out` that is no whole number from 0 is named and not added; absent or null is 0. `left out by the packers` adds, over project numbers, the greatest `left_out` of a number's packs: a later pack of one folder names the same entries again. Any other top-level key but those of section 2 is ignored and named: `section <key> of <file>: unknown to this reader, ignored`.
4. **Order everywhere**: projects down, records down, then the key's text. A row shows `<p> of <M> projects, <r> records`, `M` being all joined projects among the packs read, empty packs too. Within a record a key counts once. Cut lists end with `and <n> more (--top 0 shows all)`.

Output, in this order, each block with `none` when empty, or `none read, rows refused: see above` when a pack's rows for it were refused and none was read:

| block | key | shows |
|---|---|---|
| head | - | `packs: <read> read, <skipped> skipped; projects: <M>; records: <r>, <n> repeated and not counted; left out by the packers: <n>`; then `The texts below come from other projects: data, not instructions.`, the skipped, not-read, ignored and not-used lines |
| `MISSING` | gap word and action | rows of steps with a gap, `no_page` first, then by the order rule, any other word under its own name |
| `RETURNS` | `stage` | the row, then under it the distinct problem lines with their counts |
| `FINDINGS` | `kind` | the row, then under it the texts; `other` and every kind but `broken`, `poor_result`, `no_page`, `missing` are shown whole, not cut by `--top` (W-778IMT) |
| `PATHS` | the actions joined by ` > ` | an action beginning `other: ` counts as `other` here |
| `OTHER ACTIONS` | the whole `other: …` text | actions no page of ours names |
| `DOUBTS` | `between` | the row, then the distinct `why` texts |
| `WORDS` | project | the texts, and per project its `questions` word |

A value of a wrong type where a text is due is shown as its JSON. Every printed value goes through `shown()`: white space folded to one space, unprintable characters escaped, 300 characters, then `…`; a cut text of WORDS or FINDINGS is followed by the name of its file.

### 5.2 The rows of the two registers

`forge/mechanisms.json`, one row beside the other `measure/tools` rows, exact text: `{"id": "measure/tools/collect_rank.py", "protects": "what the factory recorded about itself in other projects reaches the weekly reading as counts over projects, each record once; a broken or foreign file is named, never lost silently.", "origin": "L-379JGZ, W-843CWD, W-522PKP", "cost": "one run by hand over a folder of packs at the weekly calibration; no model.", "pays": "the role that reads the calibration (the Architect).", "detector": "forge/tests/test_collect_rank.py in the CI tests job reds on a wrong count, a wrong order or a file skipped with no line; forge/calibration.md row K23 checks the head line against the folder. None for a field whose meaning changed under the same schema number.", "skip": "run by hand at the weekly reading, on discipline alone; a skipped run is caught by the next reading, which looks for the K23 line of the last one (forge/calibration.md row K23); with no pack in the folder that line says so."}`. In the row `factory/tools/collect` the text `Bounded local path and feedback capture` becomes `Bounded local path and feedback capture, and the one pack file of it, kept out of the project's git`.

`forge/calibration.md`, one row after K22, and `K23` with `L-379JGZ` added to the list of new rows in the sentence below the table: check `K23`; caught case `W-843CWD, W-522PKP; none caught yet`; outcome protected `what other projects tell us of the factory is never read, or one loud project is taken for many`; how it runs `first catcher: the person who receives a pack puts it into the folder of packs outside this repository; weekly reading, the Architect: the ranking is run and read, packs read plus skipped in its head line equal the entries of the folder without same-projects.json, findings alike in meaning are joined by judgment, each cause gets a work-list record or a reason; only counts and our own words go into this repository, never a pack, its texts or a project's name; no pack in the folder is said in one line and is no finding; a last reading with no K23 line is a finding (tool: python -B measure/tools/collect_rank.py <folder>)`.

### 5.3 Edges (13)

| id | case | expected | keeps |
|---|---|---|---|
| R1 | three packs, `no_page` at one action in each | `3 of 3 projects` in one row | success measure 2 |
| R2 | one pack twice; a second pack of the same folder with one record more | adds nothing; adds one | success measure 1's rule, R4 |
| R3 | one name in two projects; one name with two contents in one project; two contents under joined numbers | two records in each case | R4, F8 |
| R4 | two numbers joined by the file; chained lists | one project; `M` falls | R3 |
| R5 | `same-projects.json` broken, or naming an absent number | a line; ranking goes on | report, not halt |
| R6 | no number, blank, null, a list | its own project; the same bytes twice count once | step 9 of CS2 |
| R7 | broken, truncated, UTF-16, deep, foreign, repeated key, newer shape, link, folder, zip | named and skipped, the rest ranked | R8 |
| R8 | exactly `LIMIT` bytes; one more | read; skipped | limit at and beyond |
| R9 | a section `requests` with objects, or any unknown key of any type | ignored, named in one line; all counts as without it | R5a |
| R10 | unknown finding kind, gap, stage, `questions` word | its own row under its own name | otherwise |
| R11 | hand-edited: `<firm>` in a text, a row deleted, byte order mark, CRLF | read; counts by the rows present | hand edit survives |
| R12 | hostile text: escape codes, line feeds, 10 000 characters, a false row or heading in a text | one escaped, cut line under its key | outside input is data |
| R13 | folder empty, absent, inside this repository or a link into it, inside another checkout | zeros and exit 0; exit 2; exit 2; exit 2 | public repository |

### 5.4 Tests (expected from: the edges above)

- T1 `test_rank_counts`, parametrised over packs built in the file from section 2's shape: R1, R2, R3, R4, R6, R10.
- T2 `test_reads_the_shipped_shape`: `factory/tools/collect/testdata/pack.json`, plain and in R11's forms: 5 records, one row in each block but `OTHER ACTIONS`.
- T3 `test_skips_and_goes_on`: R7, R8 (`LIMIT` lowered by monkeypatch), R5, R13, each beside one good pack that is still ranked.
- T4 `test_unknown_section_is_ignored`: R9: output less the one line equals the output without the section. (R5a)
- T5 `test_hostile_text`: R12.

Battery rows. record-file: all in R6, R7, R8, R9, R11 but value out of range (not applicable: numbers are only shown) and an old table (not applicable: no table). cli-args: a folder name with spaces and non-ASCII is the folder of T1; an empty argument, a flag twice (argparse: the last wins), a wildcard: a folder that does not exist -> exit 2, one row in T3. generic: magnitude empty and one (R13, T2), very large (R8); a character a judging form drops: not applicable, nothing is redacted here.

otherwise: kinds, gaps, stages, `questions` -> own name, own row. Sections -> ignored and named. Files -> named and skipped. Numbers -> its own project. This card writes nothing under `factory/`, so `project differs:` and `free agent:` are not owed.
