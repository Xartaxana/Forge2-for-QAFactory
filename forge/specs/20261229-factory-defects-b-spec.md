# Factory defects, part B: 26 items settled (task t-11594CWD, 29.12.2026)

Plan review: `forge/specs/reviews/20261229-factory-defects-plan-review.md`; its findings are taken in here by the Lead, its cuts too. Brief: `forge/specs/20261229-factory-defects-brief.md`. Tree: `w/factory-texts`. Every verdict was read on this tree; no code was run (the designer has no shell). Places are `path::symbol`, below `factory/tools/` unless the path starts with `factory/`. "The page" is the page of `factory/docs` named beside it.

## 1. Frame

variety: none -- no node reads a value of a project's variety axis; each corrects a word, a mask or a list the package itself owns.

Invariants touched, and the check each asks of the builder:

- RULES, Measurement and money, "An unknown is never reported as a fact": B1 (a word of the listing), B3 (`Nothing unmeasured.`). Check: the two tests fail on today's code.
- RULES, Refusals and doors, a refusal names a door the refused party can use: B4, B5. Check: the new words name what the person can do, and what goes with it.
- RULES, Every config key has a default ("every template key has `since` and `absent_means`"): B6 keeps both fields. Check: `TestKeyTable` still refuses a row without either.
- RULES, Continuity, "every field produced has a reader": B6. Check: no Go file and no `forge/product-docs.json` column names the removed field.
- The secret check and the masks (items 8 to 11), the invariant and its allowed error:
  - **The check that refuses** (`local/store.go::Store.Check` over `factory/data/secret-patterns.yaml`): a text with a shape the table describes is never stored where the check stands. It may refuse an honest text, so a shape joins it only when honest texts of that shape are rarer than secrets.
  - **The masks of collect** (`collect/collect.go::mask`, `collect/hide.go::hider`): a mail address of a form the code names never stands in a collect record, whole or in part. It may hide an honest word (`hide.go` head: "A wider mask is allowed, a leak is not"), and it refuses nothing.
- Checks added: none. Checks altered: the mail mask (B2), owner data (code), class safety.

## 2. The items

| item | verdict | place on this tree | reason |
|---|---|---|---|
| 6 | code (B1) | `journal/commands.go::printRequests`, `history.apply` | `open` is keyed by the session, so the next start of a chat overwrites the first request and the listing says `ended` of one that is not: false to the person |
| 8 | drop | `secret_rows/decode.go`, `factory/data/secret-patterns.yaml` | bare base64 has the shape of digests, ids and image data: a row for it would refuse honest texts more often than it catches a secret; safety.md says such a token passes |
| 9 | drop, question Q1 | `factory/data/secret-patterns.yaml` row `aws-secret-name` | the refusal comes before anything is written and other words pass; the repair loosens a row the forge's own commit hook reads too; safety.md, "The secret check", tells it |
| 10 | code (B2), in part | `collect/collect.go::emailRe` | a mark before the `@` or an underscore in the host leaves private data in the file that is sent; one line closes both. No dot after the `@`, a quoted name, a bracket address: drop, `name@intranet` has the shape of `pkg@latest` and `root@db1`; collect.md tells it |
| 11 | drop | `collect/hide.go::nameRule`, `pathOnly`, `newHider` | a short name inside a longer word cannot be told from the word; a warning for a short project name would stand at every pack of such a project; collect.md, "What is cleaned", names each case, the link too |
| 12 | drop | `collect/pack.go::take` | only words are a person's own text (ruling Q1 in the code); a fault note is a cleaned sentence about the factory; collect.md, "What it prints", says that tracked notes are packed |
| 13 | drop | `collect/pack.go::packFinding`, `packPath` | left out on purpose, as the names could point at a person's tracker (`packFile`: "a field ... not here never leaves the project"); the records keep both; collect.md, "What the file holds", says "without the request id" and "without the ticket name" |
| 14 | text (B7) | `factory/data/craft-pages.yaml`, `common.more_commands`, `qa-collect`, step 2 | the sentence promises "as they are, less secrets and addresses"; the pack also replaces names and folder paths, and knows only some addresses |
| 15 | drop | `collect/collect.go::Doubt` | whether names are masked is meaning, not form; the program masks the secrets and mail addresses it knows there; collect.md says the program does not check it |
| 16 | drop | `knowledge/knowledge.go::set`, `filed` | both rows are printed and the person's is marked `(their answer)` (`wholeRows`), so no answer is lost or hidden; a refusal would compare words of free text; knowledge.md: "or it adds another row beside it" |
| 17 | drop | `knowledge/knowledge.go::canSupersede` | the message is true (a text row does not hold that key) and its door, `stale`, answers with the words about the person's answer; knowledge.md quotes both messages |
| 18 | gone | `knowledge/cli.go::tellPlace`; `free/save.go::put` (`as_text`), `free/state.go` ("kept as text, so no factory tool reads it") | not silent on either road: the command prints `kept at project: <scope> is not known`, the request's end names the key |
| 19 | drop | `knowledge/knowledge.go::keyedRow` | the store is a history: the new row ends the old one and one value stays live, now with its newer source; knowledge.md says so |
| 21 | drop | `knowledge/knowledge.go::answerCited`, `answerRule` | by design their answer is ended only by their new answer, and the refusal names that door; whether a row says what the reply said is meaning; knowledge.md, last section |
| 22 | text (B5) | `knowledge/knowledge.go::startOver`; `knowledge/patterns.go::JoinSecretPatterns` | the person follows the message and loses the onboarding mark with no word. The second half (an unreadable store lets a request start) is drop: it holds nobody up, and knowledge.md tells it |
| 23 | drop | `knowledge/knowledge.go::keyRefusal`, `secretPatternKey` | several shapes go into one pattern with `\|`, and a new answer changes it in a request; safety.md, "Your own patterns", says both |
| 27 | code (B3) | `dashboard/page.go::builder.warnings` | the page prints `Nothing unmeasured.` beside `unmeasured` prices: false |
| 28 | text (B4) | `dashboard/cmd.go::page` | "free the folder" is said for broken package data too, where it helps nothing |
| 29 | drop | `journal/commands.go::refileLocked` | the record says under what name the request started; the listing and the dashboard read the last refile, and an end moves no ticket (`history.apply`); journal.md, "Move a request or add words", says it |
| 31 | drop | `knowledge/knowledge.go::filed`, `unknownScope` | the cause of 16 in another door: two rows stand, the person's marked as theirs, and the command says the place is not known |
| O3 | text (B6), `default` alone | `factory/data/knowledge-keys.yaml`; `knowledge/keys.go::keyRule` | `default` holds `none` in all five rows and only a test reads it; what is done with no value stands in `absent_means`. `since` stays: RULES demands it by name (Q2) |
| O4 | drop | `collect/collect.go::parse`; `dashboard/blocks.go::faults`, `asked` | a ticket name after `--task` loses nothing: the note stands on the Factory tab under that name; the form alone is checked on purpose ("is not lost"); collect.md tells it |
| O8 | text (B8) | `collect/collect.go`, package comment | "authorized" is defined nowhere, and words, findings and the pack are not named |
| O9 | text (B7) | `factory/START.md`, "Check the local setup before reading knowledge", step 2 | no condition: a person's own `.gitignore` stays (`collect.go::ignore`), and git keeps what it holds |
| O10 | text (B7) | `craft-pages.yaml`, `qa-collect`, the step that begins "Never add" | the same sentence |
| O11 | text (B7) | as 14 | one sentence, one node with 14 |

Counts: gone 1; code 3 (6, 10, 27); text 8 (14, 22, 28, O3, O8, O9, O10, O11); drop 14 (8, 9, 11, 12, 13, 15, 16, 17, 19, 21, 23, 29, 31, O4).

## 3. The nodes

One builder, one go, in this order, on part A's accepted branch. 17 edges and the five of B9. First step of all: the package tests of `journal`, `collect`, `dashboard`, `knowledge` and `host_adapter` on the untouched tree, so that a later red is the node's own.

`owns:` `factory/tools/journal/commands.go`, `factory/tools/journal/journal_test.go`, `factory/tools/collect/collect.go`, `factory/tools/collect/collect_test.go`, `factory/tools/dashboard/page.go`, `factory/tools/dashboard/cmd.go`, `factory/tools/dashboard/page_test.go`, `factory/tools/knowledge/knowledge.go`, `factory/tools/knowledge/patterns.go`, `factory/tools/knowledge/keys.go`, `factory/tools/knowledge/knowledge_test.go`, `factory/data/knowledge-keys.yaml`, `factory/data/craft-pages.yaml`, `factory/data/secret-patterns.yaml`, `factory/tools/secret_rows/secret_rows_test.go`, `factory/START.md`, `factory/docs/safety.md`, `factory/docs/journal.md`, `factory/docs/collect.md`, `factory/docs/dashboard.md`, `factory/docs/knowledge.md`.

### B1. The listing's status word (item 6) -- code

File: `factory/tools/journal/commands.go`. Today `history.open` maps a session to its latest request; `history.apply` therefore walks the map to close one, and `printRequests` says `ended` when the session's latest request is another.

New: `history.open` is `map[string]bool`, the ids of the requests that have a start and no end.

- `projectRequests`: `open: map[string]bool{}`.
- `apply`, `free_start`: `h.open[e.Request] = true`.
- `apply`, `path_end`, in place of the walk and its `closed` flag, the comment on who writes the end kept in short:

```go
if !h.open[e.Request] { // "none", "unknown: ..." and a second end close nothing
	return nil
}
delete(h.open, e.Request) // whatever session writes the end: a retry or a stop may run under another (R1, Q7)
```

- `printRequests`:

```go
status := "open"
switch {
case !h.open[e.Request]:
	status = "ended"
case strings.HasPrefix(e.Session, "printed:"):
	status = "unknown"
}
```

Same cause, same node: in the listing without `--ticket`, an end was not counted into the ticket's date when its chat had started a later request; now it is. The order of `journal.Requests` (newest activity first) follows the same time.

Edges:
1. A request with no end whose chat started another: `open`; the later one keeps its own word.
2. The earlier of the two ends after the later one started: `ended`, and the ticket's date is that end's day.
3. A start with a `printed:` session: `unknown` with no end, `ended` when a chat with a session id recorded the end.
4. Journal states: absent prints nothing; a line that is cut or not accepted is skipped as today; an old journal reads with no change, as no row or field changes.

Test: `TestTicketHistory` (its line for `first` asks for `ended` today: that is the defect; it becomes `open login`), with a `path_end` for `first` appended after it and the word and the date asked again. Fails on today's code by the word `ended` before any end. `TestPathEndClosesAcrossSessions` stays as it is.

Who else writes these: `journal.PathEnd` alone writes ends; no person writes the file. Sister: `journal.go::lastMarked` is keyed by the session rightly (it asks what the session did last): not applicable.

Page `factory/docs/journal.md`:
- the table: `open` -- "the journal holds no end for it"; `ended` -- "the journal holds its end"; `unknown` -- "the agent host gave no session id when it started, and the journal holds no end for it";
- "So `ended` here can be a request that is not finished." becomes "So `open` here can be a request that was stopped: an end can leave no row (see below).";
- "An end does not count when the same chat session had started a later request." is removed.

project differs: n/a -- package-internal. free agent: no -- a free agent has no such list; every road prints it through the one command. Estimate: 8 lines without tests (the file gets shorter), 14 with.

### B2. Mail addresses with a mark or an underscore (item 10, in part) -- code

File: `factory/tools/collect/collect.go::emailRe`. One line:

```go
var emailRe = regexp.MustCompile(`[\p{L}\p{N}._%+-][\p{L}\p{N}._%+'!#$&*?^~-]*(?:@|%40)[\p{L}\p{N}_-]+(\.[\p{L}\p{N}_-]+)+`)
```

The first character keeps today's class, so all that is masked today still is, and a quote or a star before an address stays outside the mask. `/`, `=`, braces, bars and the backtick are not added: they part an address from the text around it.

Edges:
5. `anna!@acme.io`, `o'brien@acme.io`, `anna@my_host.io` and `anna@x.my_host.io` are masked whole.
6. Honest words stay: `'@my.org/pkg'`, `pkg@latest`, `root@db1`, `@Test`.
7. A password in a link is still hidden by the secret table, which reads first (`mask`): the order does not change.
8. Old records are read as before and are cleaned anew by the pack; none is rewritten.

Test: `TestEmailReNonLatin`, the four addresses of edge 5 as rows, and a second loop in which each word of edge 6 comes back unchanged. Fails on today's code at `anna!@acme.io`, which stays whole. Rename the test only if its comment no longer fits.

Same cause elsewhere: `mask` is the one door of words, findings, doubts, returns, kind and gap words, and of the pack (`hide.go::hider.text`, `forms`): all covered, same node. `journal refile --about` masks no address: another package, no mask there, journal.md says it; not applicable.

Page `factory/docs/collect.md`, "What is cleaned": the example "or one with an unusual mark, such as an apostrophe, before the `@`" becomes "or one with a name in quotes before the `@`".

project differs: an address form outside the pattern stays in the text and collect.md names it; the person reads the file before sending. free agent: no -- it would send the file by its own reading alone; the mask works on every road. Estimate: 1 line without tests, 9 with.

### B3. Warnings names the price gaps (item 27) -- code

File: `factory/tools/dashboard/page.go::builder.warnings`. After the loop over `b.cap.Unmatched` and before the test for an empty list:

```go
if b.loaded.Why == "" { // with no rate list its own line stands above, and every model would repeat it
	for _, w := range b.total(b.whole()).Why {
		lines = addOnce(lines, w)
	}
}
```

They stand last, so that where the list is cut at `linesShown` a journal or build warning is not pushed out.

Edges:
9. One model with no rate: Warnings holds `no rate for <model>` once, whatever the number of its model requests, and not `Nothing unmeasured.`
10. A unit already named (`session not found`) is not named twice.
11. No rate list at all: the one line of `rates_none`, and no line for each model.
12. Everything priced, or no request at all: the page says what it says today.

Test: `TestWarningsNameTheRateGap` in `page_test.go`: `ratedWorld` with one request on a model that no row prices, two model requests; asks edges 9 and 12. Fails on today's code: the section says `Nothing unmeasured.` First step for this node: if an existing test pins the whole Warnings section of a world with an unpriced model, its expected list gains the line; say so in the report.

Same cause elsewhere: `unmeasured_none` is printed in this one place. `composition` and `topTools` name lost units and no price: not applicable.

Page `factory/docs/dashboard.md`, last section: "Warnings is not the full list of gaps. In a run with a model that had no rate, the price cells said `unmeasured` while Warnings said `Nothing unmeasured.`. Read the price and `Data` cells too." becomes "Warnings names the gaps and does not say which lines they touch, and a long list is cut. Read the price and `Data` cells too."

project differs: a model the rates do not know is named under its own id; the person's `rates.yaml` prices it. free agent: no -- the page is the same on every road and costs an agent nothing. Estimate: 5 lines without tests, 19 with.

### B4. The words when the page is not built (item 28) -- text

File: `factory/tools/dashboard/cmd.go::page`. Today: `dashboard: not built: %s; free the folder`. New: `dashboard: not built: %s; if the dashboard folder is in the way, free it`.

Edge:
13. A link or a file in place of the folder gives the reason and these words, exit 1, and nothing is written through the link (as today); broken package data gives its own cause first.

Test: `TestPageNotBuilt`, its suffix becomes `if the dashboard folder is in the way, free it`. Fails on today's words.

Sisters: `pageEnd` and `archive.go::move` print the cause with no door: not applicable.

Page `factory/docs/dashboard.md`, "Build the page": the quoted form takes the new words, and "The closing words about the folder are printed for other reasons too, so read the reason." is removed.

project differs: n/a -- package-internal. free agent: no -- a message. Estimate: 1 line without tests, 2 with.

### B5. What goes with `knowledge.yaml` when it is moved aside (item 22) -- text

- `factory/tools/knowledge/knowledge.go::startOver`: `move knowledge.yaml aside to start it empty (the onboarding mark goes with it: the next request asks for the onboarding again), then record what you need again with factory knowledge add|set`
- `factory/tools/knowledge/patterns.go::JoinSecretPatterns`: the same brackets after `to start it empty`; the rest stays.

Edges:
14. The words come out for a store that cannot be read, one that is not version 1, one with a bad event, one over 1 MiB, and a write that would pass 1 MiB. In each the file keeps its bytes, as today.
15. An absent store is no error and prints none of this.

Test: `TestFileDoors`, its constant `act` becomes the new text, written out and not taken from `startOver`. Fails on today's words. The tests in `factory/cmd/factory` and `factory/tools/free` ask only for `move knowledge.yaml aside` and stay.

Page `factory/docs/knowledge.md`, "The files it keeps": "The message tells you to move the file aside and record what you need again." becomes "The message tells you to move the file aside, that the onboarding mark goes with it, and to record what you need again." Its later sentence on the mark, and safety.md, stay true.

project differs: a project that keeps the file in its repository can take the older copy back from there; the words forbid nothing. free agent: no -- a message. Estimate: 2 lines without tests, 3 with.

### B6. The field `default` of the key table (O3) -- text, a field no code reads

- `factory/data/knowledge-keys.yaml`: `"default":"none",` leaves the five rows.
- `factory/tools/knowledge/keys.go::keyRule`: the field `Default` leaves.
- `factory/tools/knowledge/patterns.go::SecretPatterns`, comment: "the value none (the key's default) is no pattern" becomes "the value none is no pattern".
- `knowledge_test.go::tableProblem`: `r.Default == ""` leaves.

Who could hold it outside this repository: nobody. The table is package data; a project's `knowledge.yaml` never holds a key row's fields, and table and program are replaced together by one install.

Edge:
16. A project's store written before the change reads the same: `areas: none` and `secret_patterns: none` keep their meaning, as it is in code (`areas`, `SecretPatterns`) and not in the field.

Test: none new; a removed field needs none (`local.DecodeJSON` refuses an unknown one), `TestKeyTable` stays green without `r.Default`.

Page: none changes; the generated table of knowledge.md takes `key`, `observed_fields` and `source_must_be` (`forge/product-docs.json`).

project differs: n/a -- package-internal. free agent: no -- nothing it reads changes. Estimate: 7 lines without tests, 9 with.

### B7. Three sentences about collect (items 14, O9, O10, O11) -- text

`factory/data/craft-pages.yaml`, `qa-collect`, the step that begins "Ask the person two questions":
- today: `that their words go into the file as they are, less secrets and addresses, and end your turn.`
- new: `that in the file the secrets, mail addresses, home and project folder paths and their own user name are replaced where the factory recognises them, that names of other people, firms and products stay until they ask you to change them, and end your turn.`

The same command, the step that begins "Never add":
- today: `Git skips the folder by the factory's own rule; under another system leave it out yourself at every commit.`
- new: ``Git skips the folder by the `.gitignore` the factory puts in it, unless the person's own stands there or git already holds its files: then, and under another system, leave it out yourself at every commit.``

`factory/START.md`, "Check the local setup before reading knowledge", step 2:
- today: ``Git skips `.light-factory/collect/` by the factory's own rule; under any other version control system add``
- new: ``Git skips `.light-factory/collect/` by the `.gitignore` the factory puts there, unless a `.gitignore` of the project's own stands there or git already holds its files; then, and under any other version control system, add that folder to the project's ignore rules now, or leave it out of every commit: what the factory records there is for its developers only.`` (this replaces the whole sentence to its end, the draft's words after `add` included)

Edge:
17. A project that commits these files on purpose keeps them: the sentences order no removal, and step 6 of the command still asks for the person's word first.

Test: none new -- words for an agent; the existing tests of `host_adapter` and `pages_check` show that the data still reads. First step for this node: look in those tests for a pinned text of `qa-collect` (none was found by the search in section 6).

The words reach an agent, so they are proved as T1 and T2 of the brief are: by the live runs that follow the sixth pass. A command file already placed in a harness keeps the old words until `factory host_adapter register --print` is run again, as START.md asks after an update.

Who else orders the same: collect.md, "The files under `.light-factory/`" and "What is cleaned", already states both conditions: unchanged.

project differs: another version control system -- the agent leaves the folder out by hand, as the sentences say. free agent: no -- the words are truer and no longer a rule for it. Estimate: 3 lines, no tests.

### B8. The package comment of collect (O8) -- text

`factory/tools/collect/collect.go`: "Package collect stores authorized free-request paths and words locally." becomes "Package collect keeps the person's words, faults of the factory and a request's paths, doubts and returns in the project, and packs them into one file." No edge, no test, no page. project differs: n/a -- package-internal. free agent: no -- a comment. Estimate: 1 line.

### B9. A secret's value after the AWS variable's name (new, the plan review's run) -- code

Today `collect words` masks the name and keeps the value after a blank, a tab, "is", an arrow, a quote, a table bar or a line break; the pack carries it out of the project. "The AWS name" is the name of the variable that holds the AWS secret key; V is an invented 40-character value.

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

### B10. The refusal of a request at its start names the line and the way on (new, the re-review t-11607CWD) -- code

Today `factory free start` refuses the same innocent words as a reply ("Reset password: https://...") with `free: the request: secret detected: mask the value before recording it`: no line, no way on. The refusal of a reply (`free/next.go::readReply`) names both since part A.

`factory/tools/free/next.go`: the block of `readReply` that begins `if err = s.Check(text)` becomes a function of its own, `refuseSecret(s local.Store, what, text string) error`, whose words begin `free: the <what>:` and are otherwise the same; `readReply` calls it with `reply`, `free.go::start` with `request`. No word of the refusal is written twice.

Edges:
18. A request file with such a line: refused before anything about the request is written, as today; the line and the way on are named, the value is not printed.
19. `start --onboard` with no `--request-file`: the text is the factory's own and passes; nothing changes.
20. A reply is refused in the same words as before.

Test: one row more in the test that holds `free: the request: secret detected` today, or, where none pins it, one check in `TestReplyWithASecretIsRefused`: the line of the request's refusal. Fails on today's words.

Page `factory/docs/safety.md`, the row of the request file: after the quoted words put ", and what to do", as the row of a reply has it.

project differs: the words name the place the project keeps such values in, whichever it is. free agent: no worse, at most one repeated command. Estimate: 4 lines without tests, 6 with.

### Estimate

| node | without tests | with tests |
|---|---|---|
| B1 | 8 | 14 |
| B2 | 1 | 9 |
| B3 | 5 | 19 |
| B4 | 1 | 2 |
| B5 | 2 | 3 |
| B6 | 7 | 9 |
| B7 | 3 | 3 |
| B8 | 1 | 1 |
| B9 | 1 | 5 |
| B10 | 4 | 6 |
| all | 33 | 70 |

`estimate`: nonblank lines written in Go and data, START.md included; the pages add about 9 sentences. To measure: `git diff --numstat` of the builder's branch.

DoD for the builder: the tests named above, each seen red on the old code; the package tests of `journal`, `collect`, `dashboard`, `knowledge`, `host_adapter`, `free` and `cmd/factory`; the pages changed in the same commit as their code; no Cyrillic in `factory/`.

## 4. otherwise

| choice | a case it does not name |
|---|---|
| B1: `open`, `ended`, `unknown` | a request whose end left no row reads `open` (or `unknown` with no session id): kept and shown, `factory free status` settles it; never `ended` with no end |
| B2: the forms of an address | the text stays as written and goes on into the record; collect.md names the forms; the person reads the file before sending |
| B3: the causes of a price gap | any cause is printed in its own words, none is dropped for being unknown |
| B4: the cause of a page not built | the cause is printed as it is; the words on the folder begin with "if" |
| B5: why a store cannot be read | each cause has its own words before the one door |
| a project commits its requests and knowledge on purpose | nothing it commits today disappears or changes form: no node writes, moves or ignores a file it did not before |

## 5. Questions and small choices

Q1 (item 9). The name of the AWS variable is refused wherever it stands, with no value beside it. a) drop, as the page tells it; b) change the row so that the name with a sign and a bare reference passes: every other refusal stays, but a bare name is still refused, which is the commoner case (a knowledge row such as "the key is in the variable ..."); c) match the name only with a 40-character value near it: honest names pass, but a shorter value after a blank passes too, and the forge's commit hook, which reads the same row, loosens with it. **Recommended: a**, now; the finding N1 below touches the same row, and one later node can settle both.

Q2 (O3). The brief orders a field no code reads to be removed; RULES, Universality, demands `since` on every template key. **Recommended:** `since` stays and `default` goes, as B6 has it. The other way needs a change of the RULES line and is no part of this round.

Closed by the designer: the price gaps stand last in Warnings; the first character of a mail address keeps today's class; no `for the other part` lines, as no change of part B falls into part A's files. `free/save.go` and `free/state.go` were read for item 18 only.

## 6. Readers, new findings, trail

Readers of what changes:
- `history.open`: `journal/commands.go` alone (search `\.open\b` in `factory/tools/journal`: 5 lines, all there): changes in B1. The order of `journal.Requests` is read by `free/entry.go` and `free/onboard.go`: no change needed, an end is now activity of its request.
- `emailRe`: `collect.go::mask` and its test: B2. The dashboard shows findings as stored: unchanged.
- The words `free the folder`: `cmd.go`, `page_test.go`, dashboard.md: B4.
- `startOver`: `knowledge.go`, `knowledge_test.go`; through its first words `cmd/factory/project_test.go` and `free/save_test.go`: unchanged.
- `knowledge-keys.yaml`: `knowledge/keys.go` (B6), `forge/product-docs.json` (does not take `default`: unchanged), `forge/project/mechanisms.json` (a line of prose: unchanged), `rows/walk_check_test.go` (names the file: unchanged), `free/stop_test.go` and `knowledge/patterns_test.go` (edit a copy of the table; the builder's run shows that no replacement leans on `default`).
- `qa-collect` text and START.md: `host_adapter` prints the first; the old words stand also in `forge/worklist.yaml`, `measure/runs/20261228-story-thin-5/README.md` and specs: history, unchanged (search of the two old phrases over the tree: 11 files, two of them the ones changed).
- The Lead's list of readers was not in the brief; these are the designer's searches. `forge/tools/dispatch.py::READER_ROOTS` was not walked as such.

The finding of the draft, now node B9:
- N1. By reading (the plan review ran it: it leaks): in `collect words`, a line with the AWS variable's name, a blank and the value loses the name to the mask and keeps the value, since row `aws-secret-name` matches the name alone and the name-and-value rule of `secret_rows.go::extensions` needs `:` or `=`; the check after the mask then finds nothing. Widening that row's match over the value (`(?:[^\r\n]{0,20}?[A-Za-z0-9/+]{40})?` after the name) would hide it and loosen nothing. To decide: a run of `factory collect words` on an invented value.

Trail. Read whole: the brief, the recon files, the decisions, `factory/RULES.md`; `collect/collect.go`, `hide.go`, `pack.go`; `knowledge/knowledge.go`, `keys.go`, `cli.go`, `patterns.go`; `journal/journal.go`, `commands.go`, `tickets.go`, `account.go`; `dashboard/cmd.go`, `page.go`, `price.go`; `secret_rows/secret_rows.go`; `local/store.go`; `pages_check/due.go`; `secret-patterns.yaml`, `knowledge-keys.yaml`; START.md; the pages collect, knowledge, journal, dashboard, safety. In part: `free/save.go`, `dashboard/blocks.go`, `craft-pages.yaml` (the head and `qa-collect`), the tests of `journal`, `collect`, `dashboard` and `knowledge` named above. Not read: `secret_rows/decode.go`, `forge/hooks/secret_scan.py` (that it reads the same table is said by `secret_rows.go` and the docs sweep), `dashboard/capture.go` beyond two function names, `free/state.go` beyond the lines a search showed.
Negative claims and their controls: no Go code outside the test reads `keyRule.Default` or `keyRule.Since` (search `\.Default\b|\.Since\b` over Go, Python and JSON: the hits are `changes.Since`, `d.Since`, `time.Since` and the test, so the form of the search works).
