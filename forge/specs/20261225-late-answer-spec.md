# An answer that comes after a request or story has ended (L-664CWD)

Task t-11078JOR, designer's draft for Lead acceptance. Source: decision D-122CWD, second half; brief `forge/specs/20261225-late-answer-brief.md` (forks A1 to A9 are the Lead's, until the owner's word; they are applied, not reopened). Nothing was run: the designer has no shell. Paths without a root are under `factory/tools/`.

manifest-skip: designer -- this file is the draft itself

Memory (the brief's line, in English): late answer; the person's words; said after end -- not searched: `python -B forge/tools/memory.py find` is refused on this cloud host (no memory archive).

## Revision r1 (25.12.2026, fixes applied by the Lead)

By the plan review `forge/specs/reviews/20261225-late-answer-plan.md` (t-11079JOR, blocker, failure_class: spec; fixes 1 to 10). Entered in place: fix 2 (2.4, `lateQuestion`), fix 3 (2.5, 2.8, T1), fix 4 (2.1 comment, E12), fix 5 (the paragraph on the append), fix 6 (2.10, section 5), fix 7 (estimate, order of tests), fix 8 (2.11), fix 9 (2.7: the door is not added to `refusal`), fix 10 (2.2). Fix 1 is answered another way, decided by the Lead: no new file name is brought in. The question's words go to `.light-factory/request.md`, which every installed project's `.light-factory/.gitignore` ignores already (`install/swap.go::createIgnore`: "request.md and reply.md hold the person's raw words on their way in"); a new name `asked.md` would stay unignored in every project installed earlier, because the installer keeps an ignore file that exists. So `install/` is not written and no later node is owed. Seam with the safety track on `main` (its node P3c edits `free/state.go::view` and `free/free.go::status`): this node's line in `view` stands right after `lastQuestions`; whoever merges second keeps P3c's block last.

## 1. What is built

`factory free said` on a request whose state is `done` or `stopped` writes ONE row to the project's knowledge store and nothing else. The row holds the question's words and the answer. The command prints the row's id and place. The question is named by its number (`--question <n>`) or, when the factory never numbered it, by its own words in a file (`--asked <file>`, new flag). On a request that has not ended nothing changes.

**Contradictions met in the brief** (each is resolved in the draft):

| # | the brief | the code | resolution |
|---|---|---|---|
| X1 | A2: write through `knowledge.Add`, with a source that names the request and says the answer came after its end | `Add` takes only `found:`, `page:`, `answer:<task>/<n>` (and `request <id>` for a need); `answer:` needs the reply to stand in the request's folder already | a small writer `knowledge.AddLate` in the same package, which goes through the same `add` and `save`; its source form `late-answer:<request>` is refused from everybody else |
| X2 | A2: "the store's own redaction of secrets applies" | the store does not redact on a write, it refuses (`local.Store.Check`, "secret detected") | `AddLate` masks first with `knowledge.Redacted`, then the store's check runs |
| X3 | A2: one row, verbatim | a stored text is at most 2000 bytes (`knowledge.MaxText`); a reply file may hold 1 MiB | fork F-d |
| X4 | fact 9: the leading agent learns the door from prints | `common.command_text` of `factory/data/craft-pages.yaml` tells it the opposite: "When `status` says it is done or stopped, they are a new request" | that sentence changes, or the door is never used |
| X5 | fact 3: a numbered late answer is appended to the request's folder | D-122CWD: "the handed report and the record do not change" | the append stops for an ended request (A3 left this to the designer, reasons below) |

**Why the append of fact 3 goes (A3).** The folder is the request's record, so an append changes it. With the append there would be two writes, and a store that fails after the first leaves half an answer; with one write there is no half state. Both kinds of question then go one road. What is lost: `free status` of the ended request does not show the late answer; the store does. And a late answer cannot be cited as `answer:<id>/<n>` (`knowledge.Answers` reads the answer file), so it sets no key; a later request asks for the key and cites that answer.

variety: axis 9 (who answers, and how): any words are kept as they are, no list of words is read. Axis 8 (harness): the door is a printed command and two files, no harness is named. The other axes: none, because the node reads no language, surface, stand or tracker value.

Direction of error: `said` on an ended request goes from "keeps in a folder nobody reads" to "writes knowledge later requests read". It errs toward keeping too much: a row that matters to nobody costs one index line. The adversarial inputs: words that look like a permission (edge E9), like a key or a secret pattern (E10), like another row or a label (E11), and a session that forges the person's answer from the knowledge command (E12).

**Invariants of `factory/RULES.md` touched, with the check each demands**

| heading | how it is kept | check |
|---|---|---|
| Refusals and doors | every refusal here names a command the agent has; words after the end never pass a ban | T3, T6: the test runs the printed door |
| Contracts between code and roles | code reads the state and the presence of words, never their meaning | T1: an odd text is kept |
| Universality, Every choice has an otherwise | section 4 | T1, T2 |
| One action, one way | one store, one write path (`add`, `save`); one test of "this row is the person's words" (`knowledge.Theirs`) | grep: `late-answer:` in one non-test Go file |
| Continuity between stages | the row's readers are named in section 5 | T5 |
| Writing factory code | standard library only; no new verb; the new flag is named in `Usage` and in the printed door | T6 |

Checks the node adds, with owner and class: the size, empty and UTF-8 checks serve data (shape); the masking and the refused forged source serve data (safety, P13); the refusal of `--asked` on a live request is shape. None judges the answer: that is the later request's planner (P27).

`project differs:` the place of the two files is a printed default, any path is accepted; the store's place is package-internal; the 2000-byte limit is the store's own on one row, never on the person's answer, which may take several rows. `free agent:` not worse. A free agent in the same chat keeps the answer only while the chat lives; here the next request finds it. Outside a flow the same command serves a free request and a story: the code asks only whether the request has ended. It works on a harness no package file names.

The three questions of `forge/BOOT.md` are answered by the same lines: the project does it otherwise -- `project differs:`; not worse than the free agent -- `free agent:`; what an agent outside a flow gets -- the last three sentences.

## 2. The builder node (one dispatch)

owns:
- `factory/tools/free/late.go` (new), `factory/tools/free/late_test.go` (new)
- `factory/tools/free/next.go`, `ask.go`, `state.go`, `free.go`, `save.go`, `ask_test.go`
- `factory/tools/knowledge/late.go` (new), `factory/tools/knowledge/late_test.go` (new), `factory/tools/knowledge/knowledge.go`
- `factory/tools/paths/paths.go`
- `factory/data/craft-pages.yaml` (two sentences), `factory/tools/host_adapter/testdata/register-claude-code.golden` (regenerated)

estimate: 95 nonblank code lines added, 6 removed; tests about 165 lines (the branch's test lines stay under its code lines: 3866 against 4191 by the review's count); data 2 lines. Reuse: `knowledge.add`, `Redacted`, `questionsOf`, `questionNumber`, `readGivenFile`, `readReply`.

### 2.1 `knowledge/late.go` (new)

```go
// lateFrom heads the source of the person's answer that came after its request had ended. `free said` on an ended request alone
// writes it, through AddLate; SourceForm takes no such form, so `knowledge add` and a stage's record file cannot.
const lateFrom = "late-answer:"

// Theirs: the row is the person's own words, an answer in a request or one that came after its end.
func Theirs(source string) bool { return fromAnswer(source) || strings.HasPrefix(source, lateFrom) }

// AddLate keeps a question of an ended request with the person's answer, as one row at project scope.
func AddLate(s local.Store, request, question, answer string) (string, error)
```

Behaviour of `AddLate`, in this order:
1. Cut trailing `\r` and `\n` from both texts (`strings.TrimRight(x, "\r\n")`). Nothing else is trimmed.
2. For the question, then the answer: only blanks -> `errors.New(nothing("the question"))` (or `"the answer"`); not valid UTF-8, or a NUL in it -> `the question is not UTF-8 text without NUL; write its file again as UTF-8`; longer than `MaxText` bytes -> for the answer: `the answer is over 2000 bytes, the most one row holds; keep it whole in parts: the same command once for each part`; for the question: `the question is over 2000 bytes, the most one row holds; write only the words that were answered to a file and give it with --asked <file> in place of --question <n>`. The number comes from `MaxText`.
3. `text := Redacted(s, "asked: " + question + "\nanswered by the person after request " + request + " had ended: " + answer)`. Mask the joined text, never the two apart: a secret can stand across the join.
4. `return Add(s, Entry{Text: text, Source: lateFrom + request, Scope: ScopeProject, late: true})`.

The question stands first because the index shows only the first 110 characters of a row.

### 2.2 `knowledge/knowledge.go` (four small edits)

- `Entry` gets a last field `late bool // AddLate's: its texts are bounded and its source made there`. It is unexported, so JSON never holds it and the store's bytes keep their form.
- `validateNew`: first line `if e.late { return s.Check(e.Text) }`. Reason: the row holds two texts of up to `MaxText` each, and its source is no form a session may give.
- `answerRule`: `fromAnswer(old.Source)` becomes `Theirs(old.Source)`. A stage can end the person's late words only with a new answer of theirs, as any answer row.
- `wholeRows`: `if !fromAnswer(e.Source)` becomes `if !Theirs(e.Source)`, so the row is marked `(their answer)`, the mark every brief already explains.
- Comment of `MaxText`: add "; a late answer's row holds a question and an answer, each within it".
- Comment of `fromAnswer`: drop `answerRule` from the readers it names; `Theirs` is that rule's test now.

Do NOT change `handedTo`, `keyRefusal`, `event.validate` or `SourceForm`: a late answer sets no key and is not handed to every stage (fork F-e).

### 2.3 `paths/paths.go`

Next to `ReplyFile`: `const AskedFile = Marker + "/request.md"`, with the comment "where the leading agent writes the words of a question that has no number, for `free said --asked`: the one other file of the factory's folder that an installed project's ignore file names as raw words on their way in, so no new name is left unignored in a project installed earlier; nothing reads it between two commands".

### 2.4 `free/late.go` (new)

```go
// lateDoor is the one text of the way in for an answer that comes after the end: the end print and the refusal say it.
func lateDoor(id string) string

// saidLate is `said` on an ended request: the question and the answer go to project knowledge as one row; the request's folder
// is not written and nothing starts.
func saidLate(s local.Store, rec Record, rs []Row, a map[string]string, out io.Writer) error

// lateQuestion is the question's words: from --asked, else those of question n.
func lateQuestion(s local.Store, rec Record, rs []Row, a map[string]string) (string, error)
```

`lateDoor(id)` returns one line, no line end:
`an answer the person gives after the end to a question of this request is kept for later requests and reopens nothing: write it word for word to .light-factory/reply.md, then: factory free said --task <id> --question <n> --file .light-factory/reply.md; a question with no number: write the question's words to .light-factory/request.md and give --asked .light-factory/request.md in place of --question <n>` (the id and `paths.ReplyFile`, `paths.AskedFile` filled in).

`saidLate`, in this order:
1. The request has not ended (`!journal.StateClosed(lastState(rs))`; only `--asked` leads here) -> error `free: --asked names a question of a request that has ended, and this one goes on; factory free status --task <id> shows its questions with their numbers; answer one with --question <n>`.
2. `--asked` together with `--question`, `--checker` or `--page` -> `local.Usage("--asked <file> stands in place of --question <n>, --checker and --page", Usage)`.
3. Neither `--asked` nor `--question` -> `local.Usage("this request has ended; name the question: --question <n>, or --asked <the file with its words>", Usage)`.
4. The question by `lateQuestion`; its error is returned.
5. The answer: `"option: " + a["option"]` when `--option` is given, else `readReply(a["file"])`.
6. `knowledge.AddLate(s, rec.ID, question, answer)`; an error -> `fmt.Errorf("free: nothing was kept, and the files you gave stay as they are: %w", err)`.
7. Print one line: `kept as <KN-id> in .light-factory/knowledge.yaml, any secret in it masked; request <id> stays ended: its report and record are unchanged, no stage runs, and a chosen word opens or undoes nothing; later requests of this project find the row in what the project knows; when the person wants work done on it now: factory free start --request-file <file>`.

It never calls `goOn`, `writeReply`, `opened.Add`, `appendRow`, `mirror` or `optionOffered`.

`lateQuestion`: with `--asked`, `readGivenFile(path, "question", "give only the words that were answered")`. Else `strconv.Atoi`; not a number -> the same usage error as `said` gives today (`--question <n> stands alone (with --option) and n is a number`). Then `questionsOf` and `questionNumber`; an error of either -> `fmt.Errorf("%w; or name the question by its own words: --asked %s", err, paths.AskedFile)`. Return `qs[n-1].Text` without its lines that begin `For the agent only:` (`regexp.MustCompile("(?m)^For the agent only:.*\n?")`, replaced by nothing): the person was shown the question without them, and the command in such a line must not reach a later stage inside a row marked as their answer.

### 2.5 `free/next.go::said`

- Right after the `saidFlags` check:
```go
	if a["asked"] != "" || journal.StateClosed(lastState(rs)) && a["checker"] == "" && a["page"] == "" {
		return saidLate(s, rec, rs, a, out)
	}
```
- Move the checker half (from `n, err1 := strconv.Atoi(a["checker"])` to the end) unchanged into `func saidPage(s local.Store, rec Record, rs []Row, a map[string]string, out io.Writer) error` and return it. A pure split: `said` would pass the complexity limit of 15 otherwise (`estimate, not verified`; the linter's run says).
- The comment of `said`: name the third form.
- In `saidFlags` the third case becomes `a["option"] != "" && a["question"] == "" && a["asked"] == ""`: a chosen word may come with `--asked`, else the refusals that send the agent to `--asked` would loop.
- A `--checker` call on an ended request is refused by `agentLed` as today.

### 2.6 `free/ask.go::saidNext`

Delete the case `journal.StateClosed(state)` and its text: `saidQuestion` is no longer reached on an ended request.

### 2.7 `free/state.go`

- `refusal` is not changed: it names `factory free status --task <id>` already, and that print holds the door (review fix 9).
- `view`: after `lastQuestions(s, rec, p)` add `if journal.StateClosed(word) { p.printf("%s\n", lateDoor(rec.ID)) }`. It prints with or without open questions: in F6 the open question stood in `out/questions.md`, and code cannot know every place a question was put to the person.

### 2.8 `free/free.go`

- `subcommands["said"]`: flag `"asked": true`.
- `Usage`: after the `--question` form add ` | free said --task <id> --asked <file with the question's words> (--file <file> | --option <the chosen word>) (a request that has ended)`.

### 2.9 `free/save.go::ending`

`_, _, hers = knowledge.Cited(old.Source)` becomes `hers = knowledge.Theirs(old.Source)`, so the person is told when a later request ended their late words.

### 2.10 `factory/data/craft-pages.yaml`, `common.command_text`

- Second step: `a request that has ended is not gone on with.` becomes `a request that has ended is not gone on with, but an answer to one of its questions is still kept (the last step); when its id is not known, <factory> journal tickets, then <factory> journal tickets --ticket <t>, lists earlier requests.` (the two commands in backticks, as in the other steps).
- Last step: ``When `status` says it is done or stopped, they are a new request.`` becomes: ``When `status` says it is done or stopped, nothing is reopened: keep the question with their answer by the command `status` prints for an answer after the end, and tell them where it was kept; only when they also ask for work is that a new request.``

Then rewrite the golden: `UPDATE_GOLDEN=1 go test ./cmd/factory` on the one test that calls `checkRegisterGolden`; only the two lines may differ. An installed project gets the new text when the command file is registered again after an update (START.md says so already).

### 2.11 Tests

Helpers that exist: `staged`, `say`, `saidQ`, `banWorld`, `wordsFile`, `host`, `turn` (package free); `store`, `runOut` (package knowledge). Every row marked "nothing written" compares the store's bytes and all files under the request's folder before and after. Write them in this order of strength: T1, T5, T2, T4, T6, T3. If rows must go, the weakest first: in T2 `--asked` twice, `--asked ""`, the wildcard, then the unknown task; in T3 the runner-led case.

- test: T1 `TestLateAnswerChangesNothingHanded` (free). World: `banWorld` with one permission question asked, a second question asked, `out/answer.md` and `save.json` written, then a `done` row. Four calls: `--question 2 --file`; `--question 2 --file` with other words; `--asked --file` with a question the factory never numbered; `--question 1 --option allow`; `--asked` with `--option undo`. After them: every file under the request's folder and `out/` is byte for byte the same; `opened.Read` has no row; `knowledge.Rows` holds five rows in the order of the calls, each with its question and its answer word for word (one answer is `a "q" $(x) {b} | y` with a line `### reply 9` and one Cyrillic word; the fourth is `option: allow` and its row does not hold `For the agent only:`, the fifth is `option: undo`); each print holds its row id, `.light-factory/knowledge.yaml` and `stays ended`. Repeat the first call on a request ended by `stopped`. Fails without: the whole node.
- test: T2 `TestLateRefusalsWriteNothing` (free), a table on an ended request, nothing written in any row: the store file holds `garbage` -> the error holds `nothing was kept` and `move knowledge.yaml aside`; the store's lock file exists and `s.Wait` is 1 ms -> `lock`; reply of 2001 bytes -> `in parts` (2000 bytes: kept); question of 2001 bytes by `--asked` -> `only the words that were answered` (2000: kept); reply file of `maxRecord+1` bytes -> `over`; empty -> `empty`; missing -> `cannot be read`; byte 0xFF in the reply -> `UTF-8`; `--question 9` -> `no question 9 was asked` and `--asked`; `questions/1.json` broken -> `--asked`; unknown task -> `no request`; `--asked` with `--question`; neither -> `name the question`; `--asked` twice and `--asked ""` -> `bad or missing value`; `--file a.md b.md` (a wildcard the shell opened) -> `bad or missing value`.
- test: T3 `TestAskedOnALiveRequest` (free): `--asked` on a running, a waiting and a dead-end request is refused naming `--question <n>`, nothing written; `--question 1` on a waiting request still writes `questions/1.answer.md` and no knowledge row; a runner-led request (a `running` row) is refused with the text of `part_old_runner`.
- test: T4 `TestLateRowIsTheirs` (knowledge): after `AddLate`, `stale` and `add --supersedes` from `found:x` are refused with `from the person's answer`; `knowledge.Rows` marks the row `(their answer)`; `add --source late-answer:r-1` on the command line is refused with `a source is`; a store with the row reads again; a text `secret_patterns: none` is a plain row and `list` still works.
- test: T5 `TestLateAnswerMasked` (free): a reply with `sk-SECRET1` is kept with `[redacted]` in its place, and neither the store nor the print holds the secret; then a new request is started and its first brief holds the row's id and the first words of the question (the index every planner gets).
- test: T6 `TestLateDoorOpens` (free): the end print of `status` on a `done` request holds `lateDoor(rec.ID)`, and the refusal of `resume --choice retry` names `factory free status --task`; the two commands the door names, run as printed with files at the printed places, succeed. A running request's `status` does not hold it.
- change: `ask_test.go::TestAskAndSaidRefusals`, the check "said after done": expect `stays ended`, the same `stages.jsonl` and no change of `questions/1.answer.md`; its header comment, which states the old behaviour, changes with the check.

local run: `go test ./tools/free ./tools/knowledge -run 'Late|Asked|AskAndSaid|Answer'` and the golden's test, from `factory/`; the full sets run on CI.

DoD: T1 to T6 green; `gofmt` clean; the grep `late-answer:` finds one non-test Go file; the diff of the golden is two lines; no file outside `owns` changed; a critic reads the diff against sections 1 to 4.

### 2.12 The input batteries

| kind | row | answer |
|---|---|---|
| cli-args | quotes; spaces; non-ASCII | T6 variant: `--file` and `--asked` at a path with a space, a quote where the system allows it, and a Cyrillic name; add to T1's third call |
| cli-args | an empty argument; a flag given twice; a wildcard | T2 |
| cli-args | an argument that is a document or a command | T1 (in the file); as `--option` it is kept as text and runs nothing: one more row of T2's world |
| record-file | absent, empty, very large file | T2, at and beyond both limits |
| record-file | a key absent, null, of the wrong type, twice, extra, a new key | not applicable to the two text files (no keys); `questions/<n>.json` is read by today's one reader, whose unreadable case is in T2 |
| record-file | a value out of range | `--question 0` and `-1`: `questionNumber` refuses both; add to T2 |
| record-file | a row valid under the old table | not applicable: no table changes; an older store reads as before (T4) |

## 3. Edges and invariants

| # | edge | invariant |
|---|---|---|
| E1 | ended request, numbered question | one row; the request's folder unchanged |
| E2 | ended request, question never numbered | kept by `--asked` with its own words; never refused for want of a number |
| E3 | request not ended | today's behaviour byte for byte; `--asked` refused with a door |
| E4 | unknown task | refused by `lookup`, nothing written |
| E5 | empty, missing, oversized, unreadable reply or question | refused, nothing written, the files stay; an answer over one row's limit is kept whole in parts |
| E6 | second late answer to the same question | a second row after the first; the first stays live. The same words said twice give two rows |
| E7 | a secret in the reply or the question | masked before the store is touched; if the store's check still finds one, the call is refused and nothing is written |
| E8 | runner-led request | not ended: refused as today; ended (`stop`): an ended request like any other |
| E9 | words or a chosen word that read as a permission | no line in `opened.jsonl`; the store's fence says it grants no rights |
| E10 | words shaped like a key | a plain text row, never a key |
| E11 | words shaped like a row or a label | quoted by the store's readers (`wholeRows`, `fence`), stored verbatim |
| E12 | a session cites `late-answer:` itself | refused by `SourceForm` at `knowledge add` and at a stage's gate; `free said` itself cannot tell who wrote the words, as on a request that goes on |
| E13 | the store cannot be written: broken, locked, full, read-only | the refusal carries the store's own words and door; one write by rename, so no half row |
| E14 | two late answers at one instant | the store's lock orders them; both kept |
| E15 | a request that ends between the read of its state and the write | today's road finishes the append, as before this node; the reverse cannot happen, an ended request never reopens |
| E16 | `factory stop` stands | the command is refused before it runs, as every writer; the reply file stays |

## 4. otherwise

| choice | known cases | any other |
|---|---|---|
| the request's state | `done`, `stopped` go the late road | every other word goes today's road |
| the name of the question | a number; its words in a file | neither: a usage refusal that names both |
| the answer | words; a chosen word by `--option` | a chosen word the question never offered is kept as it is; it opens nothing |
| the question's file or number cannot be read | -- | the refusal names `--asked`, which always works |
| the store | read and written | any fault: refused in the store's own words, nothing written, the files stay |
| the question belongs to no request the agent can name | -- | `factory journal tickets` lists earlier requests (START.md); found none: a new request, as today |
| the person wants work, not a note | -- | the print and the command text name `free start` |

## 5. Readers

From the brief (counts are the Lead's): `next.go` 1, `forge/mechanisms.json`: unchanged, its row names the package folder. `ask.go` 0. `assignments.yaml` 19, `START.md` 58, `forge/FACTORY.md` 46: not reached, the node does not touch these files. `START.md` stays true: it speaks of a request that waits, not of an ended one.

Files the brief did not list, found by the designer's Grep; before dispatch the Lead runs `python -B forge/tools/dispatch.py context --all --owns <the owns of section 2>`:

| changed | who reads it | effect |
|---|---|---|
| `knowledge.go::answerRule`, `wholeRows` | `free/record.go` (`Rows`), `free/brief.go` (`Selected`, `Index`), `free/state.go`, `free/onboard.go`, `free/save.go` (`Stale`, `Add`, `Set`) | unchanged for every row but a late one |
| `Entry` | `dashboard/blocks.go` (needs only), `free/save.go` | unchanged |
| the stored row | the same readers; `dashboard` lists need rows only | the row appears in the index and in `knowledge.md` |
| `refusal` text | `ask.go`, `next.go`, `free.go`, `mayWrite`; tests `ceiling_test.go`, `run_test.go` look for `has ended` | unchanged: the old words stay first |
| the end print | `prints_test.go` and other tests by substring | whether one pins the whole print: not verified, the builder's run says |
| `command_text` | `host_adapter/adapter.go`, `pages_check` tests (form only), the golden | the golden changes here |
| the kept words | `factory/craft/questions-to-person.md`, "Where their answer acts" (knowledge keeps the meaning of their words, never their words) | unchanged: it rules what a stage writes; after the end no stage is left to phrase the row, and D-122CWD asks for the words |
| `questions/<n>.answer.md` after the end | `knowledge.Answers` = `free/answers.go::AnswerOf` | a late answer is no longer there to cite (section 1, what is lost) |
| the golden | `cmd/factory/project_test.go`, `forge/tests/test_score.py`, `forge/tests/test_arm_prepare.py` | the two Python tests read it whole and pin the entry line and the command place, not the two sentences: unchanged |

Blind spots: transitive readers -- the briefs of later requests, through the index (T5). Built names -- none, both new paths are constants. A pinned value: Grep `so no stage reads them` over `factory/tools/free`: 2 hits, `ask.go` and `ask_test.go`, both change here; Grep `is not gone on with` and `they are a new request`: `craft-pages.yaml` and the golden in product files. Prose out of scope -- old specs under `forge/specs`. Base: d66de041 by the brief, freshness not checked (no shell).

## 6. Forks returned (the draft follows the recommendation)

- **F-a. How a question with no number is named.** (a) Its words in a file, `--asked <file>`. (b) The k-th entry of the last stage's `questions_open`. (c) Both. Recommended: (a). It works for every question, also one that stood only in `out/questions.md` or in the chat. (b) breaks when the record file is missing or broken, and the end print gives those questions no number. (c) costs a second road for the same result.
- **F-b. Where the leading agent learns the door.** Recommended set: the end print, the refusal on an ended request, and the two sentences of `command_text` (r1: the refusal keeps its words and leads to the end print by the `status` command it names). The third is not optional: today that text sends such an answer to a new request. Left out: `START.md` and the row `part_bug_words`, whose command already works after the end.
- **F-c. `--option` on an ended request.** (a) Kept as its token (`option: allow`) with the question, opening nothing. (b) Refused. (c) Turned into words by the agent. Recommended: (a): nothing is lost, and a permission for a request that is over has nothing to open.
- **F-d. An answer or a question over 2000 bytes** (new; the store's limit against "verbatim"). (a) Refused with a door that keeps it whole: the same command once per part. (b) The code splits it into rows. (c) A larger row for late answers. Recommended: (a): no code to split, each part verbatim, A6 and A7 kept. (b) could make hundreds of rows of one pasted file; (c) lets one paste weigh on every later index and `knowledge.md`.
- **F-e. Who gets the row whole** (new). (a) Every planner sees its index line and names it when it fits; the stages then get it whole. (b) Every stage of every later request gets it whole, as rows with an `answer:` source are handed today (`handedTo`). Recommended: (a), as A2 says. An `answer:` row was distilled by a stage; a late one is raw, and up to 4 KB of it would go into every brief. The price of (a): the planner must recognise the subject from 110 characters.

Small choices closed by the designer: the scope is always `project`, for a question's own file holds no scope any more; the same words said twice make two rows; the source names the request, not the question number, since the row holds the question itself; the late road counts no chat on the Cost page, the request has ended in the journal too; the texts of the door and prints stand in Go, as the other `free` refusals do, so the shared `assignments.yaml` is not touched.

## 7. Not proven

- Whether the next request's planner uses the kept row. T5 shows only that the row's line reaches its brief. The proof is a live run on a stand by the Architect: the repeated thin pass, with one answer given after the end and one later request on that subject.
- Whether a leading agent follows the changed command text and picks `--asked` for a question with no number: the same live run.
- No stage was run by this track, and no command or test was run by the designer. The line estimate, the complexity count of `said` and the tests' pins of the whole end print are `estimate, not verified`.

## 8. Reading trail

Read whole: the brief, `factory/RULES.md`, `forge/BOOT.md`, `factory/START.md`, `free/state.go`, `free/free.go`, `free/answers.go`, `free/answers_test.go`, `local/store.go`, `knowledge/cli.go`. In part: `free/ask.go`, `next.go`, `feed.go`, `save.go`, `story_rows.go`, `brief.go`, `ask_test.go`, `run_test.go`, `stub_test.go`, `save_test.go`; `knowledge/knowledge.go` and its test; `local/package_data.go`, `local/options.go`; `cmd/factory/project_test.go`; `craft-pages.yaml` (`common`); `assignments.yaml` (rows of the planner and `part_bug_words`); the thin pass README; `forge/owner-words.yaml` (D-122CWD); `forge/batteries.json` (the two kinds).

Load-bearing facts added, each read from its carrier: a write refuses a secret and does not mask it (`knowledge.go::valid`, `store.go::Check`); the forms of a source (`SourceForm`, `sessionSource`, `validateNew`); `MaxText` is 2000 and is checked on a write only (`valid`; `validateEntry` has no length check); the index cuts a row at 110 characters (`INDEX_LINE_CHARS`); only rows with an `answer:` source are handed unasked (`handedTo`); the command text sends a late answer to a new request (`craft-pages.yaml`, last step of `command_text`); the golden and its rewrite switch (`project_test.go::checkGolden`); `StateClosed` is `done` or `stopped` (`journal/account.go`).
