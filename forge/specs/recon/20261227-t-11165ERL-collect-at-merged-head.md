<!-- scout t-11165ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

t-11165ERL scout report: capability "collect" of factory, read at the working tree of /home/user/Forge2-for-QAFactory (the phase 4 changes are in the files).

Head and checks: I could not measure that this tree is the committed HEAD (no Bash tool in this role; "environment check is outside this role's tools -- a tier with Bash is needed"). I made no edit, so no verification run was due; I ran no journal.py command and wrote no accept or reject. My verdict on the questions: none is given beyond the q6 verdicts the question asks for. Memory was not used.

## q1 Chat-facing words: `collect words` and `collect finding`

Shared front:
- Refused while the factory is stopped: `factory/cmd/factory/main.go::run` and `refusedByStop` (collect has no `whileStopped`), with the stop's own line.
- Mistyped call (wrong flags, unknown flag, missing or empty `--file`, unknown word): `factory/tools/collect/collect.go::parse` returns `local.Usage("collect takes words --file <file>, finding with --file <file>, or pack", Usage)`. `local.Usage` (`factory/tools/local/refusal.go::Usage`) appends `; use factory <Usage>`, so the text is "collect takes words --file <file>, finding with --file <file>, or pack; use factory collect words --file <file> | collect finding [--kind <word>] [--task <id>] --file <file> | collect pack [--questions <word>]".
- `--task`: `journal.ValidTicket` (`factory/tools/journal/tickets.go::ValidTicket`) is checked for form; its refusal has "number" replaced by "task" plus the usage suffix (e.g. "refused: task at most 64 bytes").
- `collect.go::Run`: "secret redaction is unavailable" when the store has no redactor.
- `cmd/factory/project.go::prepare`: with records=true, `hostadapter.Session` runs; it refuses only a malformed host session value ("the host's <name> value is not a session id; run from the host session, or unset <var>"). An empty session is accepted.
- Input file: `local.ReadText` (`factory/tools/local/package_data.go::ReadText`) opens the path as given (`readGiven`, os.Open, relative to the current folder, not confined to the project). Messages: "the words file <path> cannot be read: <cause>", "the words file is over 1048576 bytes; send shorter words", "the words file is empty; write the words in it". For finding: noun "finding", shorten "send a shorter sentence". `collect.go::readInput`: "input must be UTF-8 without NUL".

`collect words --file` (`collect.go::words`):
- Masks with `collect.go::mask`: the secret table (`s.RedactText`, shipped patterns in `factory/data/secret-patterns.yaml` plus the project's own, `factory/tools/knowledge/patterns.go::SecretPatterns`), then the mail-address regex. Secrets become `<secret>` (`local.Mask`); mail addresses become `[masked]`. It does NOT mask names, paths or places; that is the pack's second cleaning only.
- Refusals: "the words with secrets removed exceed 1 MiB: send shorter words"; "invalid redacted words"; "redacted words still contain sensitive data" (`s.Check` after masking).
- Writes `collect/words/<stamp>-<n>-request.txt` with the masked text (stamp format `20060102T150405Z`, `collect.go::create`).
- Prints: "A secret or a mail address was removed from your words." only when the text changed; otherwise nothing. The path is not printed.

`collect finding [--kind] [--task] --file` (`collect.go::finding`):
- `clean` = the same mask, then `s.Check`; refusals "secret detected: mask the value before recording it" or "expected UTF-8 text without NUL".
- Kind (`collect.go::word`): trimmed, lower-cased; one of broken, poor_result, no_page, missing is kept. Any other text is kept as cleaned text cut at 40 characters; a cut text gets the second cleaning (`hide.go::newHider`, `hider.text`). Empty kind becomes "other".
- Task: cleaned only (form checked in parse).
- Writes `collect/findings/<stamp>-<n>.json`, fields `kind`, `text`, `task`, `factory_version`, `at` (`collect.go::Found`).
- Prints: "A secret or a mail address was removed from your sentence." only when the text changed. The path is not printed.

## q2 What a free request leaves in collect/ without `factory collect`

Search: `collect\.(Findings|Words|Path|Doubt|Return|Run|...)` over factory non-test files. Free calls only `collect.Path`, `collect.Doubt`, `collect.Return` (positive control: the same pattern matched those three calls and the `"collect/` strings in collect/pack.go). Free never writes words/, findings/, pack/ or project.txt.

- `collect/paths/<stamp>-<n>.json`: `factory/tools/free/save.go::pathLine`, called from `save.go::save` at the end of the request (run.go::saveOnce after the last stage). Work route: `save.go::workFacts` (plan steps); onboarding: `save.go::saveOnboard` (plan steps); save-route: `save.go::saveFile`/`saveSteps`. Answer route: `save.go::closeAnswer` writes a journal path_end only, no file. No file when the step list is empty, when `journal.Ended` says the request ended, or after a stop (`run.go::mayWrite`). Unknown actions become "other: not in the index"; pages the code handed and no step named become one step "other: across the request" (`save.go::pathSteps`). Fields (`collect.go::pathLine`): `steps` [action, read, gap (gap omitted when empty)], `factory_version`, `at`, `story` (ticket or null), `stage`, `group`, `kind` (the last three are always null: Path sets none). Refusal: a `path` note row in stages.jsonl, "collect refused the line: ...".
- `collect/doubt/<stamp>-<n>.json`: `save.go::doubt` from `run.go::doubtOnce` after the T1 gate, when plan.json `route_doubt` is an object (`free/gates.go::Plan`, `readDoubt`). Fields: `between` (joined " / "), `why`, `request_masked` (`collect.go::Doubt`; `request_masked` required). Refusal: a `doubt` note row.
- `collect/return/<stamp>-<n>.json`: `run.go::giveBack` when a gate sends problem lines back. A `gate_return` row is appended to stages.jsonl first (`stage`, `group`, `problems`), then `collect.Return`. Fields: `stage`, `group`, `problems`, `factory_version`, `at`. Once per send (`returnKept`). Refusal: a `gate_return` note row.
- `collect/.gitignore` (content "*\n"): created by `collect.go::create` before the first record of any writer, free's included.

## q3 `factory collect pack [--questions <word>]` at this tree

Reads:
- Top level of collect/ (`pack.go::pack`, `list`). Allowed entries: findings, words, paths, doubt, return, pack, project.txt, project.txt.lock, .gitignore. Anything else is left out, "unknown to the pack". A link or a file in collect's place refuses the whole pack: "collect/ is a link or not a folder".
- The five record folders (`pack.go::records` → `take`). Names must match `<stamp>-<n><tail>`; reads are bounded: findings, paths, doubt, return up to 7 MiB; words up to 1 MiB; each must be UTF-8 without NUL and parse as its kind.
- collect/pack/: listed only, not read.
- collect/project.txt: read under lock (`pack.go::projectNumber`); created when absent.
- collect/.gitignore: read at print time (`pack.go::print`).
- git: `factory/tools/changes/changes.go::Tracked` runs `git ls-files -z -- :(literal)collect` in the project (the factory asks git; the effect is git's). Used for words only (tracked words are set aside as possibly another person's) and for the print.
- Package data: `data/craft-pages.yaml` (`pages_check.ReadIndex`: action and page ids kept verbatim); `data/free-stages.yaml` (`rows.FreeStagesIn`: stage ids and route words kept verbatim; request stage names); `data/rates.yaml` (`dashboard/page.go::rateList`).
- Request numbers (`dashboard/numbers.go::Requests`, wired by `cmd/factory/main.go::init`):
  - `.light-factory/requests/journal.jsonl` (`journal/journal.go::journalPath`, `Accounting`).
  - `.light-factory/free/<id>/stages.jsonl` (`journal.StageRows`): stage_start/end windows (`dashboard/capture.go::windows`) give stage times and open windows; gate_return rows give returns.
  - `.light-factory/free/<id>/plan.json` (`dashboard/testing.go::plan`): the route word.
  - Agent host session transcripts outside the project, located by the host profile places: `factory/data/hosts/claude-code.yaml` (`~/.claude/projects/*/{session}.jsonl`) and `factory/data/hosts/codex.yaml` (`~/.codex/sessions/...`), with child files (`host_adapter/transcript.go::Transcripts`, `ReadTranscript`). Their token counts are priced (`dashboard/capture.go::priced`, `Money`).
  - `.light-factory/dashboard/rates.yaml`, the person's rate correction (`page.go::rateList`, `folderState`).
  - Not on this path: `numbers.go::Requests` and `requestRow` do not reference `launches`/`runRates` (runs.jsonl) or save.json, work.json, onboard.json.
- Negative-claim control: `numbers.go::Requests` writes nothing (it calls rateList, Capture, index, FreeStagesIn, groups, requestRow; no write call in those paths was found). `Capture` and `Requests` only read.

Pack file (`pack.go::packFile`), field by field:
- `schema`: "collect-pack/1".
- `about`: the constant text ("What the light test factory recorded about itself ... Nothing has been sent. Before you send this file you may change any text between quotes, or delete whole rows.").
- `factory_version`: the program's version (not cleaned).
- `project`: the random 26-character number of collect/project.txt (`numberRe`).
- `made_at`: UTC time of the pack.
- `from`, `to`: earliest and latest stamp of the five record kinds, from file names; absent when no record.
- `questions`: the `--questions` word, cleaned and cut at 40 characters; default "not_said".
- `left_out`: count of left-out lines plus set-aside words.
- `findings`: `name`, `kind`, `text`, `factory_version`, `at`. The finding's `task` is dropped (no field in `packFinding`), with no print line about it.
- `words`: `name`, `text`.
- `paths`: `name`, `steps` [`action`, `read`, `gap`], `factory_version`, `at`. The path's `story` is dropped (no field in `packPath`), with no print line.
- `doubt`: `name`, `between`, `why`, `request_masked`.
- `return`: `name`, `stage`, `group`, `problems`, `factory_version`, `at`.
- `requests` (absent when not counted): one object per request: `request`, `route`, `stages` [`stage`, `handed`, `seconds`, `open`], `returns`, `price` [`currency`, `from`, `to`], `gaps`.

Masking (`hide.go::hider.text`, applied by `pack.go::clean` to every string field of the rows, and by `sift` to the request rows):
- Kept as they stand: exact matches of ownWords (kinds, gaps, the request gap words, "other", "unknown", the version, answered, declined, not_asked, not_said, free-stage ids and route words, action and page ids); RFC3339 times.
- Secrets and mail addresses: `clean` (`local.Plain`, the secret table, the mail regex). A text that cannot be cleaned, or still fails the check, is replaced whole by `<secret>`.
- Places: the project folder path becomes `<project>`; the home folder path, in any separator or drive form, and any path under a home-like folder ("users", "home") become `<home>`.
- People: the OS user name, login, USERNAME, the home folder's last segment, and the words of the full name become `<user>`; the project folder's name becomes `<project>`. Names of two characters or fewer count only as path parts or standalone words.
- Not cleaned: file-level `factory_version`, `project`, `made_at`, `from`, `to`, `left_out`, `schema`, `about`, record names, time stamps.
- Requests: the request id is restored after cleaning; the price `currency`, `from`, `to` are restored after cleaning (not masked); a route or stage word outside the tables becomes "other"; a gap word outside the fixed list becomes "other".

Leaves out and prints:
- Left out with a line "Left out: collect/<name> (<reason>)": "unknown to the pack", "not a record name", "not a record the factory wrote", "not UTF-8 text without NUL", the read limits, "collect/<dir> is a link or not a folder".
- Set-aside words: "Of them words, left out of the file because they may be another person's: ..." (only for words listed by git).
- Requests with an id the factory did not write: left out and counted ("; k left out: an id the factory did not write").
- Print order: "Packed: n finding, n word, n path, n doubt, n return."; then the request line "Requests: N, with the route, stage times, returns and price of each" plus "; k of them not measured whole" when any row has gaps; "Prices use the package's rates alone: the rate correction file of the dashboard could not be read." when the correction is unread; or "Requests: not counted (<masked cause>)." when counting failed (file has no requests key). With no journal, the list is empty ("Requests: 0 ...") and no error.
- Then the first 20 left-out lines, "Left out: and N more", the git line (one of: "Could not check whether collect files are already in this project's repository (...)", "No collect file is in this project's repository.", or "Already in this project's repository: N file(s) of collect/ ... Nothing in the repository was changed"); the .gitignore warning when it is not "*"; user-name warnings; "File: <path>"; "Nothing was sent: read the file, then send it yourself if you wish."

Refusals (no file written): "collect/ is a link or not a folder"; "collect/project.txt holds no project number: delete that file and run factory collect pack again; a new number is made"; lock busy after 10 s ("record busy: retry the operation: lock ... is held; no factory command running? delete ..."); write errors. A request-counting error is not a refusal; it becomes the "not counted" line.

Writes: `collect/pack/<stamp>-<n>-<project>.json`; `collect/project.txt` (first pack only); `collect/.gitignore`; `collect/project.txt.lock` (transient, renamed and removed by `store.go::releaseLock`).

## q4 Files of .light-factory/collect/ the code can create

- `.gitignore`: `collect.go::ignore`, called by `create` (every words, finding, path, doubt, return write, from the CLI or free) and by `pack.go::projectNumber`. Content "*\n"; created when absent; rewritten when 0 bytes; kept otherwise.
- `words/<stamp>-<n>-request.txt`: `collect words` (CLI), masked text.
- `findings/<stamp>-<n>.json`: `collect finding` (CLI).
- `paths/<stamp>-<n>.json`: free, after the request's last stage (not on the answer route).
- `doubt/<stamp>-<n>.json`: free, after T1, when the plan holds route_doubt.
- `return/<stamp>-<n>.json`: free, when a gate sends problem lines back.
- `pack/<stamp>-<n>-<project>.json`: `collect pack`.
- `project.txt`: `collect pack`, once; a random 26-character lower-case base32 string.
- `project.txt.lock`: `collect pack`, transient during the number read.
- Not created by code: `words-before/`. The qa-collect text tells the agent to move files there by hand; pack lists it as "unknown to the pack".

## q5 Chat command `qa-collect` (factory/data/craft-pages.yaml, common.more_commands)

Steps the text tells the agent to take:
1. Do this only when the person asks; neither the agent nor the factory sends anything.
2. Ask two questions in one message, in their language: what went wrong, and what the factory should do differently; say they may skip either, and that words go into the file as they are, less secrets and addresses; end the turn. Ask once; do not ask when their call already answers.
3. Write their reply word for word to `<reply file>` with the file-writing tool (never via a shell command line); run `<factory> collect words --file <reply file>`; for each factory fault named, write one English sentence in the same file and run `<factory> collect finding --kind <word> --file <reply file>`; delete `<reply file>` when all is recorded.
4. From the project root run `<factory> collect pack --questions answered` (the word is `declined` or `not_asked` otherwise).
5. Read the file it names, whole; tell the person what is inside, how many of each, and every print line about something left out, not masked or not checked; offer a word for each firm, product and person seen in the texts; on a yes change only the text between quote marks (no quote mark or backslash), or delete a whole row; check the file still opens as JSON.
6. If the print says collect files are already in the repository: `git ls-files -- <work>/collect` names them; `git rm -r --cached -- <work>/collect` only on the person's word, moving the listed words files to `<work>/collect/words-before`; if the print says it could not check, use the project's own version control to look and tell the person.
7. End with the file's path and say nothing was sent.
8. If the program does not start or refuses with no way on, write the file by hand: `<work>/collect/.gitignore` with `*`, then `pack/by-hand-<n>.json` in the pack shape.

Never, according to the text: write the reply through a shell command line; add `<work>/collect` or the file to the project's version control ("Git skips the folder by the factory's own rule; under another system leave it out yourself at every commit"); leave out nothing of passwords, keys, addresses, user names and folder paths in the by-hand file without saying so; take files out of git without the person's word; choose the offered word for the person.

Discrepancy (fact): step 2 tells the person that words go in "less secrets and addresses". The pack also replaces the user's name, the project's name, and project and home paths in every text (hide.go), and the words command masks only secrets and addresses. The text describes less than the code does.

## q6 The two pages: every sentence that mentions collect, the pack, qa-collect, masking or the collect folder's .gitignore

factory/README.md:
- Line 11: "They are first collected once, before the first request (*onboarding*)." Mentions "collected" for project knowledge, not the command. Still true (onboarding not checked).
- Line 59 (qa-collect paragraph), sentence 1: "The package ships a second chat command, `qa-collect`; `factory host_adapter register --print --command qa-collect` prints its text." Still true (craft-pages.yaml more_commands; `cmd/factory/project_test.go` asserts the printed text contains "collect pack"; the test was not run).
- Line 59, sentence 2: "Its text tells the agent to act only when you ask: first to ask you what went wrong and what the factory should do differently, unless your call already says it, and to record your reply, then to run `factory collect pack`." Still true in substance (craft-pages.yaml qa-collect text steps 1-4).
- Line 59, sentence 3: "That command gathers records from `.light-factory/collect/` into one new file under `.light-factory/collect/pack/`; the file can hold your own words." NOW INCOMPLETE. Carrier: `pack.go::pack`, `requests`, `dashboard/numbers.go::Requests`. The five collect/ folders are read, but the same file also carries a `requests` section built from the request journal, each request's stages.jsonl and plan.json, the agent host's session transcripts outside the project, and rate files. "into one new file under `.light-factory/collect/pack/`": still true. "the file can hold your own words": still true (`words`, `questions`, finding texts).
  Corrected: "That command gathers what the factory recorded in `.light-factory/collect/` (your words and fault notes, and the paths, doubts and returns the requests left there) and, for each free request, its route, stage times, returns and price from the request journal, the request's stage record and plan, and the agent's session files, into one new file under `.light-factory/collect/pack/`; the file can hold your own words, and its request figures hold only ids, the factory's own words, counts and amounts."
- Line 59, sentence 4: "`factory collect pack` sends nothing: you read the file and send it yourself if you wish." Still true in code: pack writes only under collect/ and runs local git ls-files; no network call found in the pack's paths (not traced beyond these).
- Line 128 (.light-factory/.gitignore for the install folder): mentions .gitignore but not the collect folder's. Out of scope; not checked.
- Line 136 (table row `.light-factory/collect/`): "your words and notes about faults of the factory, and records the requests leave there; `pack/` holds the files that `factory collect pack` makes; `project.txt` holds a random code that stands for this project in those files; when the program writes a record there and finds no `.gitignore` there, or an empty one, it writes one with the line `*`, and git then leaves out every file of the folder that it does not already track; a `.gitignore` with other text is kept as it is". Still true as to what the program writes (`collect.go::ignore`, `create`; `pack.go::projectNumber`; `pack.go::print` warns for other text). The git effect is git's, not checked.
- Line 150 (masking bullet), sentence 1: "Some texts are checked against the shipped secret patterns and any you add." Still true (`secret-patterns.yaml`, `knowledge/patterns.go::SecretPatterns`).
- Line 150, sentence 2: "A request or a knowledge row that holds a match is refused, text sent to `factory collect` is stored with each match, and each mail address the program recognises, masked, and questions and answers are masked when the program prints them." NOW INCOMPLETE for the collect clause: text sent to `collect words` or `collect finding` is stored with each secret match replaced by `<secret>` and each mail address replaced by `[masked]`; it is refused only when a match still stands after masking. Names and paths are not masked at that point. The request and knowledge refusals and the print masking were not traced.
  Corrected collect clause: "text sent to `factory collect words` or `factory collect finding` is stored with each secret match replaced by `<secret>` and each mail address replaced by `[masked]`, and is refused only when a match still stands after that; names and paths are not masked by those commands (the pack masks them later)."
- Line 150, sentence 3: "Files are not cleaned: your answer to a question is stored as you gave it, in `questions/` of the request record and in the brief that passes it on, and so is whatever the agents write." Mentions masking by "not cleaned"; about the request record, not collect. Still true as far as the collect code goes (pack does not read questions/); the request brief path not traced.
- Line 163 (usage line for collect): "usage: factory collect words --file <file> | collect finding [--kind <word>] [--task <id>] --file <file> | collect pack [--questions <word>]". Still true; it matches `collect.go::Usage`.
- The README row for `.light-factory/collect/` is in one table; no other README line mentions collect or masking.

factory/docs/free-request.md:
- Line 181 (outside-folder list, item `collect/`): "`collect/`, local notes about the request's path and problems; when the program finds no `.gitignore` there, or an empty one, it writes one with the line `*`, and git then leaves out every file of the folder that it does not already track;". NOW INCOMPLETE. The folder also holds the person's words and fault notes written by `factory collect words|finding`, and the pack folder. The `.gitignore` is written when the program writes a record there (and by pack), not whenever it "finds" none.
  Corrected: "`collect/`, notes the request leaves there about its path, its doubts and the problems a gate sent back (`paths/`, `doubt/`, `return/`), and the words and fault notes you give with `factory collect`; when the program writes a record there and finds no `.gitignore` there, or an empty one, it writes one with the line `*`; a `.gitignore` with other text is kept."
- No other sentence in free-request.md mentions collect, the pack, qa-collect, masking or a .gitignore for collect.

Search note for q6: the terms were matched case-insensitively over both pages (collect, pack, mask, gitignore, qa-collect); "pack" also matches "package" (README lines 61 and 163 area), which were skipped as unrelated.

Phase-4 search note: the phrase from the question was searched across the repository. The README line 59 contains it; the review `forge/specs/reviews/20261227-product-docs-collect-change-review.md` (F1) proposed it as a replacement.

## Trail
Read (Read tool, paths): /tmp/claude-0/s/114005936746/scratchpad/since/phase4.diff (whole); factory/tools/collect/collect.go (whole); factory/tools/collect/hide.go (whole); factory/tools/collect/pack.go (whole); factory/tools/dashboard/numbers.go (lines 1-60 plus the diff's full copy); factory/tools/local/store.go (lines 20-70, 160-178, 416-567); factory/tools/local/package_data.go (33-70); factory/tools/free/save.go (108-137, 216-240, 318-330, 360-420, 525-625); factory/tools/free/run.go (96-140, 140-185, 605-637); factory/tools/journal/journal.go (15-44, 225-254, 330-530); factory/tools/journal/tickets.go (14-33); factory/tools/dashboard/factory.go (150-225); factory/tools/dashboard/testing.go (80-130, 530-570); factory/tools/dashboard/capture.go (107-166, 196-280, 626-650, 671-720, 786-805); factory/tools/dashboard/page.go (76-97, 515-530, 590-594, 904-933); factory/tools/dashboard/price.go (196-235); factory/tools/host_adapter/transcript.go (715-790); factory/tools/knowledge/patterns.go (1-60); factory/data/craft-pages.yaml (15-36); factory/data/secret-patterns.yaml (grep only); factory/README.md (55-60, 120-171); factory/docs/free-request.md (165-194); factory/cmd/factory/main.go (25-104); forge/specs/reviews/20261227-product-docs-collect-change-review.md (30-49).
Grep (ripgrep, case-insensitive where noted): `collect` (-i) over factory, files_with_matches; `collect\.(Findings|Words|Path|Doubt|Return|Run|Requests|CheckArgs|Usage|Found)\b|"collect/|\.light-factory/collect|collect/\.gitignore` over factory non-test; `collect` (-i) over factory/tools/free non-test; `pathLine\(|func \(r \*runner\) save\(|saveOnce\(|doubtOnce\(|closeAnswer\(|...` over factory/tools/free non-test; `gathers records|can hold your own words|one new file` (-i) over the repository; `collect|pack|mask|gitignore|qa-collect` (-i) over README.md and docs/free-request.md; `place:|\{session\}` over factory non-test; `ReadBounded|...|filepath.Join\(` over factory/tools/dashboard non-test; `Mkdir|MkdirAll` over factory/tools/local; `func Transcripts|UserHomeDir|\.claude|projects|Glob|ReadDir|Getenv|...` over factory/tools/host_adapter non-test; `func Accounting|journal.jsonl|...` over factory/tools/journal; `func (b \*builder) ...|ticketKeys|members` over factory/tools/dashboard; `func ReadText|func Usage|func Cause|func Options` over factory/tools/local; `Redact:|func redact|Redact =` over factory; `collect\.(...)` and `"collect/` over factory (repeated, positive control above); `func Tracked|ls-files|exec.Command` over factory/tools/changes; `func Session\(|...` over host_adapter adapter.go; `free-stages|rates\.yaml"|craft-pages|ReadIndex\(` over factory/tools; `func project\(|whileStopped|func always|stopped` over factory/cmd/factory; `Mkdir` check in store.go access.
Glob: factory/tools/collect/**, factory/**/*collect*, factory/data/**/*secret*.
Not run: any command, go test, git (no Bash tool).

## Not done
- HEAD identity: not measured (no Bash tool; "environment check is outside this role's tools -- a tier with Bash is needed"). The code read is the working tree, whose files contain the phase 4 changes.
- The journal, transcript and rates internals behind the request figures were followed at the level of the readers that Requests calls (Capture, windows, plan, transcripts, rateList); each helper's full body (e.g., `groups`, `total`, `Load`/`withCorrection` beyond the cited part, `hostadapter.Transcripts` child matching) was not traced line by line.
- Stop-flag line text (`factory/tools/stop`) not read.
- `local.Plain`/`ModelView` normalisation and the knowledge secret-pattern merge were taken as named, not read.
- The request and knowledge refusals and the print-masking clauses of README line 150 were not traced (out of collect's scope).
- The by-hand pack shape in qa-collect step 8 was not checked against the code's pack reader.
- Test files were not read or run (`project_test.go` only grepped).
- Judgement on code quality: non-goal, not given.
