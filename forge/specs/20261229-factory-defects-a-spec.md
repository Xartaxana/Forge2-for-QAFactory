# Factory defects, part A: verdicts and nodes (29.12.2026, t-11593CWD)

Brief: `forge/specs/20261229-factory-defects-brief.md`. Records L-690ERL, L-691ERL, L-696ERL, L-699DJU, L-701YTF. Every item was read again on branch `w/factory-texts`. Nothing was run (the designer has no shell); what only a run shows is a builder's first step.

designer: forge/specs/20261229-factory-defects-a-spec.md

## 1. Verdicts

gone 2, code 3, text 10, drop 8; 23 items.

| Item | Verdict | Place | Reason |
|---|---|---|---|
| 1 | gone | `factory/tools/free/next.go::needSaid` | `p > len(of.names)` answers with `shrunk`, a refusal with its ways on, before any index |
| 2 | code (N2) | `factory/tools/free/save.go::saveOnboard`, `::save` | the request ends `done` while the journal keeps it `open` for good; the missing mark itself is right and told (`docs/knowledge.md`, "What it leaves") |
| 3 | drop | `factory/tools/free/onboard.go::gateOnboard`, `save.go::saveOnboard` | still holds: empty `topics` go back once, then are a printed debt and the mark is written. Holding the mark would refuse every later request of a project whose agent failed twice. Told: `docs/knowledge.md`, "What it leaves" |
| 4 | drop | `factory/tools/journal/journal.go::PathEnd`, `::safeEvent` | the change is one of the journal's row form, its check and the dashboard's reading, for a stop from a chat with no session id. Told: `docs/journal.md` ("An end can leave no row"), `docs/dashboard.md` |
| 5 | gone | `factory/tools/free/free.go::startRecord` | a failed `openRecord` is closed by `journal.PathEnd`. A later failure (`sayFront`, `sayNoGit`) leaves a whole request, so its row is true. With no session id it is item 4 |
| 7 | code (N1) | `factory/tools/free/next.go::readReply` | a secret in a reply is stored raw and reaches the next brief |
| 20 | text (N6) | `factory/tools/free/save.go::owners` | by design an earlier list's row is a candidate; no page says so |
| 24 | code (N3) | `factory/tools/stop/stop.go::Standing` | "not a directory" is read as a standing stop: a false statement to the person |
| 25 | text (N4) | `factory/tools/install/swap.go::lockedInstall` | the refusal names no next step; the page does |
| 26 | text (N4) | `factory/tools/free/record.go::craftFiles` | a missing page has a nil error, printed as `(<nil>)` |
| 30 | text (N6) | `factory/tools/host_adapter/adapter.go::hostFile`, its comment | the digest is checked at install only. The person is told: `docs/install.md` |
| 32 | drop | `factory/tools/knowledge/knowledge.go::Onboarded` | the last mark is the one read, and both onboardings' rows are true; refusing the second would lose its answers |
| O1 | text (N6) | `factory/data/assignments.yaml`, `ban_question`, line 2 | the patch is the agent's instruction, not something the program does |
| O2 | text (N5) | `factory/data/gate-rules.yaml`, `on_unknown` | required and read by no branch: removed |
| O5 | drop | `factory/tools/free/free.go::startLocked` | a held start prints the whole list, which says more than the reminder. Told: `docs/journal.md`, "Set the reminder" |
| O6 | drop | `factory/tools/free/state.go::answerLine` | the agent gives the answer in the chat. Told: `docs/free-request.md` ("No command prints that file") |
| O7 | drop | `factory/tools/stop/stop.go::lift` | no code can know who runs a command. Told: `docs/safety.md`, "Lift the stop" |
| D1 | text (N6) | `factory/tools/free/next.go`, `run.go`, three comments | a handed brief is called a launch. `stage_session` stays, see below |
| D2 | text (N5) | `factory/data/hosts/claude-code.yaml`, `command.status` | read by no code: removed |
| D3 | drop | `factory/cmd/factory/verbs_test.go::pageSpan` | a false hit is loud, meets only the author of a page, and goes when the refusal is quoted from its second word |
| T1 | text (N6) | `factory/craft/questions-to-person.md`, "Their words after a question" | names a launch and a launcher that are gone |
| T2 | text (N6) | `factory/data/assignments.yaml`, `gate_return` | does not say that the return is the only one |
| R1 | drop | `factory/tools/free/run.go::keepReturn` | a process killed between two writes loses the developers' copy; the row with the same lines stays in `stages.jsonl`, and nothing of the person's is lost |

`stage_session` (D1) stays in `factory/tools/journal/journal.go` and `factory/tools/dashboard/capture.go`: a project that ran version 1.0.0 holds such rows, and they must still be read.

Variety: none -- no node adds a value, list or path a project can hold another way.

Invariants touched, each checked by the builder in the commit text:
- RULES, Refusals and doors: a refusal never leaves the refused party without a move (N1, N3, N4); "its last allowed return ... says so" (T2).
- RULES, One action, one way: one reader of reply files, `readReply`, holds the check for all its callers (N1).
- RULES, Every field produced has a reader (N5); a producer and its readers change in one commit.
- RULES, A gate does not decide on an unknown: in N3 only "the work folder is not a folder" joins "no such name"; every other error of the look still counts as a stop.

Checks these nodes add or alter: the secret check on replies serves safety (class: safety). No other check is added; N5 takes one presence check away.

## 2. Nodes

One builder takes all six in one go, in the order N1, N2, N3, N4, N5, N6. 18 edges. Should it have to be split: N1 to N4 (code), N5 and N6 (data and words).

`owns:`
- `factory/tools/free/`: `next.go`, `ask.go`, `free.go`, `save.go`, `record.go`, `run.go` and the tests `next_test.go`, `ceiling_test.go`, `ask_test.go`, `save_test.go`, `record_test.go`
- `factory/tools/stop/stop.go`, `stop_test.go`; `factory/tools/install/swap.go`, `install_test.go`; `factory/tools/host_adapter/adapter.go`
- `factory/tools/pages_check/due.go`, `selfcheck.go`, `pages_check_test.go` (in neither part's list of the brief; only this part needs them)
- `factory/tools/rows/testdata/briefs/golden.json`
- `factory/data/assignments.yaml`, `gate-rules.yaml`, `hosts/claude-code.yaml`; `factory/craft/questions-to-person.md`
- `factory/docs/safety.md`, `install.md`, `knowledge.md`, `journal.md`

### N1. A reply with a secret is refused (item 7, L-690ERL)

Today `readReply(path)` checks size and emptiness alone. `said --question` and `said --checker | --page` store the text raw; `resume --file` stores it masked with no word said.

New, in `factory/tools/free/next.go`:

```go
// readReply is the words in the file they were written to, verbatim or not at all: not empty, within the record bound, no secret.
func readReply(s local.Store, path string) (string, error) {
	text, err := readGivenFile(path, "reply", "give its substance in fewer")
	if err != nil {
		return "", err
	}
	if err = s.Check(text); err != nil { // as the request (start)
		return "", fmt.Errorf("free: the reply: %w; nothing was recorded; in that file write where a secret is kept in place of its value, then give the same command again", err)
	}
	return text, nil
}
```

Callers, all with the store: `next.go::saidPart`, `ask.go::saidWrite`, `ask.go::offeredWord` (a new first parameter `s local.Store`), `free.go::answerAt`. The masking and redaction at the places that print or brief stay: old records hold raw replies.

Edges:
1. `said --question` with a secret: exit 1, the value is not printed, `questions/<n>.answer.md` is absent or byte-identical, the question stays open, no permission row is added.
2. `said --checker` and a flow's `said --page`: refused the same way; the `.said.md` file is untouched, and `next` still asks for that reply.
3. `resume --choice retry | go_on --file`: refused before `claim`; no `resumed` row, the request stands where it stood, the same choice can be given again.
4. An old answer file that holds a raw secret, and a clean new reply: the reply is appended, the old text keeps its bytes, prints mask it as today.
5. The person answers with a pattern of their own secrets that itself reads as a secret (`password=...`): refused as any other text. The way on is the pattern in another spelling, such as `passw[o]rd=`.
6. A reply over an ended request: the same refusal, nothing kept.

A key split over two replies passes, since each file is judged alone; `ask.go::replyPart` masks it in print, as today.

`test:`
- `TestReplyWithASecretIsRefused` (`next_test.go`), a table over the three commands of edges 1 to 3 with the fixture's `sk-SECRET1`: the error holds `free: the reply: secret detected` and not the value; the files and `stages.jsonl` are byte-identical before and after. Fails today: all three are taken.
- `TestRetryWithTheirWords` and `TestCeilingWordsOnACutStep` pin the masking that ends here: their words lose the secret (`leave the login part out`), and their assertions on `[redacted]` become assertions on the words as given.

Docs, `factory/docs/safety.md`, "What is refused, masked or kept":
- the three rows "your words passed with `factory free resume`", "your reply passed with `factory free said`" and "a checker's reply" become one: `| your words or a checker's reply, passed with --file to factory free said or factory free resume | refuses before anything is recorded | free: the reply: secret detected: mask the value before recording it, and what to do |` (code marks as in the rows beside it);
- the paragraph after the table becomes: "A question a stage asks stays as given in the request's `questions/` folder and in the instruction files (briefs). Refused words stay in the file you gave, such as `.light-factory/reply.md`, until you change it. Replies recorded by an earlier version of the program stay as they were given. Files that agents write are not cleaned either. If a real secret got into one of these files, remove it there and change the secret."

First step: run `go test ./tools/free` once after the change of `readReply`. A test store whose `Redact` changes innocent words would show there.

Siblings: `free start` has the check already. `free ask` -- not applicable: the text is the stage's own, already a file of the record, and the page says so. `collect words` and `finding` mask and say it (part B's files). The install's `.gitignore` -- fork F1.

project differs: n/a -- package-internal; the project's own patterns join the check through the store as for the request. free agent: no worse, one repeated command; a free agent has no such guard.
Estimate: 8 code lines, 40 with tests.

### N2. A request whose closing file cannot be read ends in the journal too (item 2)

Today `save.go::saveOnboard` (no readable `onboard.json`; no mark written) and `save.go::save` (no readable `save.json`) write a `save_note` and return. The request ends `done`, the journal has no end, `factory journal tickets` says `open`, the dashboard is not rebuilt, and no command can end the request any more.

New, in `save.go`:
- `save`, its end: `if err != nil { return err }`, then `if !g.read || !saved && !worked { return r.closeAnswer() }`, then `return r.pathLine(g.steps)`;
- `saveOnboard`, both notes: `return errors.Join(r.note("onboard", ...), r.closeAnswer())`, the words of the notes unchanged;
- three comments made true: of `saveOnboard` and `saveFile` ("... is a note, and the request ends in the journal with no path line"), and of `closeAnswer`: "an unreadable save.json" leaves its list of what stays open.

Edges:
7. `onboard.json` absent, or not JSON: `done`, one note, no mark, the journal holds one end with no path file; the next ordinary start is still refused with the onboarding command.
8. `knowledge.yaml` cannot be written, so there is no mark: the same end.
9. The journal cannot be read or is locked: a second `save_note` (`path end not recorded`), and the request still ends `done`.
10. A step cut between the end and the `saved` row: the rerun adds no second end (`PathEnd` returns no id).

`test:` `TestUnreadableClosingFileEndsTheRequest` (`save_test.go`): `saver` with `save.json` of `not json`, and an onboarding with no `onboard.json`; after `save()`, `journal.Ended(s, r.rec.ID)` is true and one `save_note` stands. Fails today: `Ended` is false.

Docs, `factory/docs/knowledge.md`, "What it leaves": after "no mark is written and a line that begins `not saved (onboard)` says why" add ", and the journal records the end". `factory/docs/journal.md` stays true: its example is a stop with no session id.

A file mended between a cut step and its rerun: `endedFirst` writes its note and no path line, as after a stop. `save.go` does not import `errors` yet.

First step: Grep the tests of `free` for one that pins "a path line with no steps closes nothing" (F13 in the comment of `closeAnswer`), for the sibling below.

Siblings: `save.go::pathLine` leaves the journal open in the same way at three places: the craft index cannot be read, no steps, collect refused the line -- same node: the two notes become `errors.Join(r.note(...), r.closeAnswer())` and the empty case `return r.closeAnswer()`; the comment of `closeAnswer` loses its last two sentences on what stays open, but for a knowledge error, which is returned as an error. A test that pins F13 is changed with this cause named; if it gives a reason the comment does not, the empty case stays as it is and the hand-back says so. `workFacts` (an unreadable `work.json`) goes on to `pathLine` -- covered there. `closeEnded` -- not applicable, it records the end. No session id -- item 4.

project differs: n/a -- package-internal. free agent: no worse, no step is added.
Estimate: 6 code lines changed, 24 with tests.

### N3. A work folder that is a file is no stop (item 24)

Today `stop.go::Standing` takes every error but "no such name" for a standing stop. With `.light-factory` a regular file, the look fails with "not a directory" on Linux and macOS, and the install prints that the factory is stopped. On Windows the same look gives "no such name", so the item does not show there.

New: `if _, err := os.Lstat(filepath.Join(work, name)); errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {`. The comment's second sentence becomes: "Only "there is no such name", or a work folder that is no folder and so can hold none, means no stop: anything else under the name, and any other error of the look, stands (an unknown is never a pass)."

Edges:
11. `.light-factory` is a file: no stop line; the install goes on to its own refusal of that file.
12. A folder that may not be read, or a path the system refuses: still a stop (the last case of the shapes test stays green).

`test:` `TestAFileInPlaceOfTheWorkFolderIsNoStop` (`stop_test.go`): `Standing` of a path that is a regular file gives `false`. Fails today on Linux and macOS; on Windows it passes before and after, so CI is its witness.

First step: on Linux (CI or a container) run the install into a project whose `.light-factory` is a file and read its refusal. If it names no move, say so in the hand-back; the change here holds either way.

Docs: none; `docs/safety.md` says "Anything found under the flag's name counts as a stop", which stays true.
Siblings: `set` and `lift` call `Standing` -- same node. `cmd/factory/main.go` calls it after `paths.Find` -- same reader.
project differs: n/a -- package-internal. free agent: no worse.
Estimate: 2 code lines, 10 with tests.

### N4. Two refusals say what is so (items 25, 26)

- `swap.go::lockedInstall`: `"remove the old receipt: %w"` becomes `"remove the old receipt: %w; nothing was replaced: free " + marker + "/" + receipt + ", then run the install again"`.
- `record.go::craftFiles`: `"free: craft page %s is unreadable; restore the trusted package (%v)", p.ID, err` becomes the same words with `cmpErr(err, "it is missing")` as the last argument, the helper `feed.go::partText` uses.

Edges:
13. The receipt cannot be removed (a folder with files under its name): the installed copy and the receipt stand as they were, the staging folder is gone, the line names the move.
14. A craft page missing: `(it is missing)`; one that cannot be read: its cause, as today.

`test:`
- `TestMissingCraftPageIsNamed` (`record_test.go`): a package copy without one listed page; `craftFiles` fails with `(it is missing)` and with no `<nil>`. Fails today.
- `install_test.go`: the row that wants `remove the old receipt` for a folder in the receipt's place wants `then run the install again`. Fails today.

Docs, `factory/docs/install.md`, the last sentence of the paragraph "A cut or failed install can also leave no receipt": "If the old receipt cannot be removed, the line begins `remove the old receipt:`, gives the cause and tells you to clear it and run the install again." `docs/craft-pages.md` stays true.

Siblings: `swap.go`, "acquire installation lock" -- not applicable: `prepare` names the move for a standing folder just before it, and what is left is the cause itself. `feed.go::partText` has the helper already.
project differs: n/a -- package-internal. free agent: no worse.
Estimate: 2 code lines changed, 12 with tests.

### N5. Two keys no code reads go (O2, D2)

- `gate-rules.yaml`: `on_unknown` leaves its six rows, and the comma before it goes too (the file is JSON). `due.go`: the field `OnUnknown` and its place in the list of required fields go. `pages_check_test.go`: the case `blank on_unknown` becomes `blank origin` (`set(0, "origin", " ")`), so the blank check keeps a test, and the key leaves the row that `extra` builds.
- `hosts/claude-code.yaml`: `command.status` goes, with the comma before it. `selfcheck.go::CommandForm`: the field `Status` goes.

Who outside could hold them: nobody. Both files ship inside the package with the program that reads them; an install replaces both together, and no project file has these keys.

Edges:
15. The shipped tables read whole after the change (`ReadGateRules`, `host_adapter register --print`): the existing tests over the shipped files are the witness.
16. A Go field and its data key go in one commit: a strict reader with only one half changed would refuse the package.

`test:` the renamed case `blank origin`, red when the required list loses `Origin`. No other test: a removed key needs none.

Docs: none names either key.
Siblings: the keys `default` and `since` of `knowledge-keys.yaml` -- for the other part (O3).
project differs: n/a -- package-internal. free agent: no worse.
Estimate: 9 lines fewer, tests unchanged in number.

### N6. Sentences made true (20, 30, O1, D1, T1, T2)

| Item | Place | New words, verbatim |
|---|---|---|
| 20 | `docs/knowledge.md`, at the end of the paragraph that tells what a request writes at its end | "A fact that an earlier step noted is kept only when the last step that lists facts repeats it, unless it comes from your answer; a fact left out this way is not named." |
| 30 | `adapter.go`, the comment of `hostFile` | "// A bad file here is a bad release, an edited copy or a dev build (F4): the install checks the digest, no later command does." |
| O1 | `assignments.yaml`, `ban_question`, the second of `lines` | "they change nothing there, even where you allowed it before; your repository stays as it is, and they are told to leave the work as a patch (a file that holds the changes) under `.light-factory/`" |
| D1 | `next.go::lead` | "// 13.8: the one run a retry gives, its next failure" |
| D1 | `next.go::hand` | in the comment "(n the launch count; this is its one writer)" becomes "(n counts the briefs handed; this is its one writer)" |
| D1 | `run.go::planLeft` | "// the one run a retry gave failed the form again (13.8)" |
| T1 | `questions-to-person.md` | "On FIXES the performer that received the words revises in the same step; every other move is the leading agent's." |
| T2 | `assignments.yaml`, `gate_return`, before the line break that opens the list | " The step gets no second return for these lines: meet each one, or write in your record file why it cannot be met, or, where your brief lets you ask, ask the person what blocks. What the check still finds then stops the request after the planning step, and after any other step is told to the person as not met." |

The page's paragraph for item 20 is chosen by the builder: the one after the table of what each step is given, or the section on what a request writes.

Edges:
17. `golden.json`, the case `gate_return`: its `want` takes the new words before `\n- a\n- b`; the opening "The gate after your stage found this" stays, since `stub_test.go` finds a return by it.
18. In comparison and night nobody is asked: `part_ask` stands in a brief in live mode alone, so "where your brief lets you ask" sends nobody to a command that refuses. "stops the request" is true in every mode: a question to the person in live, the end in the others.

`test:` the golden case above; the sentences have no other test. O1, T1 and T2 reach an agent or the person through one, so they are proved by the live runs that follow the sixth pass, not here. The running pass uses its own built package and is not touched.

Siblings: `part_check_return` (`back.go`) has a text of its own -- for the Lead: whether that return should say the same is judged with the same live runs, not changed here. The generated blocks of the craft pages are not touched.
project differs: n/a -- package-internal words. free agent: no worse; T2 gives the performer the choice a free agent has, to say that a thing cannot be met.
Estimate: 0 code lines.

## 3. Totals

Nonblank lines without tests: about 18 added or changed, 9 removed. With tests: about 86. No new command, option, file, dependency or gate.

## 4. otherwise:

| Choice | A case it does not name |
|---|---|
| N1: the secret check fires or not | a secret no pattern describes passes and is kept, as for the request; `docs/safety.md` says so |
| N1: the commands that take a reply file | a new one calls `readReply` and has the check |
| N2: the closing file reads or not | any fault of reading is one note with its cause, and the request ends |
| N3: errors of the look | any other error counts as a stop |
| N4: the cause of an unreadable page | printed as the system gives it |

## 5. Forks

F1. The install's `.gitignore` and the folders `free/` and `requests/journal.jsonl` (item 7, second half).
`swap.go::createIgnore` writes the file at a first install only, when none is there. A fresh clone of a project that commits its requests on purpose and keeps its own rules in the root `.gitignore` is such a first install: with the two lines added, git would silently leave its new requests out. Rows of `knowledge.yaml` also cite answers inside `free/`.
- a) leave it (recommended): after N1 a recognised secret no longer enters a reply, and `docs/safety.md`, `docs/install.md` and `docs/journal.md` tell the person what git sees;
- b) add the two lines: 1 line of code, and the breakage above;
- c) add them only when git tracks nothing under `.light-factory/`: about 15 lines and a call to git in the install.

What stays open under (a): a mail address in words given with `refile --about` can be committed. `docs/journal.md` says that it is not masked.

## 6. Small choices closed by the designer

- `resume --file` refuses as `said` does, instead of masking without a word: the brief rules "verbatim or not at all", and one reader serves all callers. The cost is two tests reworded.
- The check stands in `readReply`, not in `writeReply` and `replyIn`: one place instead of three, before any lock or write.
- Item 3 stays a drop though the scout called it fixed: the gate refuses once, the second time it is a debt.
- `Status` and `OnUnknown` leave the Go types too, so that no field is left that nothing fills.

## 7. Who else reads or writes what changes

| Changed | Other readers and writers | Effect |
|---|---|---|
| `readReply` | its four callers, all in package `free` | changed in N1 |
| `questions/<n>.answer.md`, `checks/<n>.said.md` | read by `questionsOf`, `saidPages`, `answers.go::AnswerOf`; a person may edit them by hand | unchanged, the form is the same |
| the journal's end row | `journal tickets`, the dashboard, `free` | unchanged form; one more request has the row |
| `stop.Standing` | `cmd/factory/main.go`, `project.go`, `free/readonly.go`, `stop.go` | changed in N3 for one error only |
| `gate-rules.yaml` | `pages_check/due.go`; `free/run.go::predicate` and `rows/walk_check_test.go` through it | N5; the last two unchanged |
| `hosts/claude-code.yaml` | `host_adapter/adapter.go`, `profile_check_test.go`, `dashboard/capture_test.go`, `verbs_test.go` | unchanged |
| `gate_return` | `free/run.go::giveBack`, `golden.json`, `stub_test.go` | N6 |
| `ban_question` | `free/ask.go::banPart`, by line number | the count and order of `lines` stay |

Readers search: Grep `claude-code\.yaml|gate-rules\.yaml|data/hosts` over `forge/tools`, `forge/hooks`, `measure/tools` and `factory` (`*.py`, `*.go`, `*.json`): 19 hits, all in `factory/`; the positive control is the two readers themselves, both found. Grep `on_unknown|OnUnknown` over the whole tree (`*.go`, `*.py`, `*.json`, `*.yaml`): the places of N5, one unrelated test name and one work-list record. Not searched: `.claude/` and the workflows. Estimate: no reader there; for the Lead: `git grep -n "on_unknown\|gate-rules" -- .claude .github`.

## 8. for the other part

- None has to be built. Should item 4 be wanted after all, its place is `journal.go::PathEnd` with `::safeEvent` and `dashboard/capture.go`, all part B's.
- `factory/docs/knowledge.md` and `factory/docs/journal.md` may be named by both parts; this one changes two sentences of the first and none of the second.

## 9. New findings, one line each

- `ask.go::banPart`: two refusals say "keep the patch under the work root", while the row says "under the work folder"; one word for one place would do.

## 10. Trail

Read whole: the given files (of the sweep list row 63 and its found-on-the-way items 6 to 10); `free/ask.go`, `feed.go`, `free.go`, `next.go`, `run.go`, `onboard.go`; `install/swap.go`; `stop/stop.go`; `cmd/factory/project.go`, `verbs_test.go`; `docs/safety.md`.
Read in part: `free/save.go` (from `needOf` to `closeAnswer`), `state.go`, `record.go::craftFiles`; `journal.go::PathEnd`; `knowledge.go::MarkOnboarded`, `Onboarded`; `collect.go::Return`; `local/store.go::Check`; `pages_check/due.go`, `selfcheck.go::CommandForm`; the tests named above; the data rows named above.
By Grep lines alone: `docs/install.md`, `journal.md`, `dashboard.md`, `free-request.md`, `craft-pages.md`, `knowledge.md` (its "What it leaves" was read); `journal.go::safeEvent`; `back.go`.
Not established: what the install prints for a work folder that is a file (N3, first step); whether a test pins F13 (N2, first step); that `syscall.ENOTDIR` compiles on Windows -- estimate, the Windows CI build shows it.
