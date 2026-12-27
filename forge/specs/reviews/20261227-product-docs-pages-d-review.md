# Review: factory/docs/collect.md (t-11170ERL)

Reviewed head b4c8c5d8. "Blocking" means the sentence is false as written, or true only under a condition the page does not state (E1). Runs used the package named in the dispatch, in a scratch project, with invented names; `HOME` and `USER` were set to a made-up user.

## Verdict lines

- factory/docs/collect.md: blocker -- seven false or unconditioned sentences (D1 to D7), three of them (D1, D2, D3) promise more cleaning than the code does; each is a small text fix. Everything else tried holds
- failure_class: capability (the dispatch was right)
- class completeness: D1 walked over every sentence on mail addresses (lines 18, 37, 97, 98, 153, 186); D2 over every sentence on names in a doubt (87, 153); D3 over user name, full name, project name and path spellings; D5 over the three records a request leaves
- E6, contradictions: README.md ("each mail address the program recognises") and safety.md ("recognised mail addresses") carry the condition that collect.md leaves out; code and a run support them (D1). No other contradiction that code decides against collect.md
- the builder's sentences not run: now run and true: both refusals of `collect words`, the 20-line limit, the "too short" warning, the paths file of a checked request. "User name could not be read" was read in code only
- otherwise: tried an unknown kind, a task id of no request, an unknown folder, a link in place of `collect/` and of `words/`, a broken rates file, an unreadable journal, no git, tracked records, a stopped request, a session id with no session file. The page gets wrong: D4, D5, D7
- one road: fit -- both hosts are described from their data rows
- factory node, tests, duplication, code quality: not judged -- text only, and code review is a non-goal here
- replacement texts: D1 to D8, M1 to M3 re-read against code or a run; not re-read: none
- probe: none -- a docs-only gate, no new behaviour

## Findings: factory/docs/collect.md

**D1, blocking** (line 18; the same claim in 97, 98, 153). "your text with secrets replaced by `<secret>` and mail addresses by `[masked]`."
Only addresses that fit one pattern are replaced: tools/collect/collect.go::emailRe needs a dot after the `@` and plain characters before it. Run, stored words file and pack file alike: `anna@intranet`, `"anna smith"@example.com` and `anna@[10.0.0.1]` stay whole; `o'brien@example.com` becomes `o'[masked]`; the control `a.b@example.com` becomes `[masked]`.
Replacement, line 18: "your text with the secrets the program recognises replaced by `<secret>` and the mail addresses it recognises by `[masked]`."
Replacement, line 97, first sentence: "In your words, fault notes, doubts and returns, the secrets and mail addresses the program recognises are replaced."
Replacement, line 98, first sentence: "The texts of the records are cleaned again of the secrets and mail addresses the program recognises."
Replacement, line 153, last sentence: "The program itself masks the secrets and mail addresses it recognises there."
Add after "A secret that matches none of them stays." (line 100): "A mail address is recognised by its usual form. One with no dot after the `@`, such as `name@intranet`, one with a quoted name, or one with a number address in square brackets stays. Of an address with an unusual mark before the `@`, such as an apostrophe, a part can stay."
Replacement, line 186: "It does not recognise names of other people, firms or products, secrets that match no pattern, or mail addresses of an unusual form."

**D2, blocking** (line 87). "where the planner was unsure between two routes, why, and the request with names masked"
Masking other people's names is an instruction to the planner (data/assignments.yaml, `request_masked`); tools/collect/collect.go::Doubt checks only that the text is not empty. Run: a plan whose `request_masked` was "Tell Greta Olsen of Fabrikam whether a.txt is right" passed the gate; the doubt file and the pack file both hold that text with both names. Line 153 says it rightly; the table contradicts it (E3).
Replacement: "where the planner was unsure between two routes, why, and the text of the request; the planner is told to mask names in it, and the program does not check that it did"

**D3, blocking** (lines 98, 102). "Your user name, login and the words of your full name become `<user>`. The name of the project folder becomes `<project>`." and "Your user name, when it has one or two characters, is replaced inside paths alone."
tools/collect/hide.go::nameRule treats every such name by its length, the project folder's name and each word of the full name too. Runs:
- project folder `qa`: "The qa project; the qa folder" stays in the pack; only `/opt/qa/z` changes. The print gives no warning: hide.go::newHider sets `shortName` for user names alone.
- user `anna`: `host annabox01; annasmith` stays, with no warning; `user anna` and `anna_x` change. Control: the longer `zorblax` is replaced inside `myzorblaxbox`.
- a path that reaches the project through a link (`.../linkname/y`) stays whole, while `.../qa/x` becomes `<project>/x`.
Replacement for the two sentences of line 98: "Your user name, login and the words of your full name become `<user>`, and the name of the project folder becomes `<project>`, within the limits below."
Replacement for the last sentence of line 102: "How far a name is replaced depends on its length. One of one or two characters is, in most scripts, replaced inside paths alone. One of three or four Latin letters or digits is replaced only where no other Latin letter or digit touches it: `anna` stays in `annasmith`. Any other is replaced inside longer words too. The pack warns you about a user name of one or two characters, not about the other cases or a short project name. A path that reaches your project through a link is not recognised as the project's."

**D4, blocking** (line 71). "A request is priced from the session files when the program learned the session id as the request ran."
The id is not enough: tools/dashboard/capture.go::callers marks a session whose file is not found, and a model with no rate has no price. Run: a request started with a session id in the environment and no session file gives `"price": [], "gaps": ["unmeasured"]`.
Replacement: "A request can be priced only when the program learned the session id as the request ran, the session file is still there and can be read, and the price list holds the model. Otherwise the price is missing or incomplete, and the words beside it say so."

**D5, blocking** (line 149). "when a request that did work ends, the onboarding included, if it has steps to list; an `answer` route leaves none"
A stopped request leaves none, whatever work it did: tools/free/run.go::saveOnce, ::mayWrite. Run: a `work` request stopped while its work stage was out printed `not saved (path): the request ended before its savers: no path line was written`, and `paths/` got no file. Controls: the onboarding and a checked request that reached `state: done` each left one.
Replacement: "when a request that did work is finished, the onboarding included, if it has steps to list; an `answer` route leaves none, and neither does a request that was stopped"

**D6, blocking** (line 44). "A file that cannot be opened, is empty, is larger than 1 MiB or is not UTF-8 text is refused as for your words, and the message speaks of the finding."
For text that is not UTF-8 the message is the same for both commands: `input must be UTF-8 without NUL` (collect.go::readInput). A secret still found after cleaning is refused too, with a different text that the page does not name (missing); run: `secret detected: mask the value before recording it`.
Replacement for that sentence: "A file that cannot be opened, is empty or is larger than 1 MiB is refused as for your words, and the message speaks of the finding. Text that is not UTF-8 gives the same message as for your words. If a secret is still found after cleaning, the message is "secret detected: mask the value before recording it"."

**D7, blocking** (line 83). "how many files of `collect/` were not taken"
It counts entries, not files: tools/collect/pack.go::pack. Run with an unknown folder `words-before/` holding three files and one words file held by git: `"left_out": 2`. The chat text itself has the agent make that folder.
Replacement: "how many entries of `collect/` were not taken; a folder that was left out counts as one"

**D8, not blocking** (lines 97, 187). "Names and paths stay as they are in the files under `collect/`." / "It does not mask names or paths in the records under `collect/`"
One exception, on the safe side: a word after `--kind` longer than 40 characters gets the second cleaning before it is cut (collect.go::word). Run: the findings file holds `a kind that is long with <user> inside i`. A long gap word of a step goes the same way.
Replacement, line 97: "Names and paths stay as they are in these records, except in a kind or a gap word too long to keep whole."
Replacement, line 187: "It does not mask names or paths in the texts of the records under `collect/`; the second cleaning is applied to the pack file."

**M1, missing, not blocking** (after line 19). The page does not say that the file you name is left as it was. Run: after `collect words --file w.txt`, `w.txt` still held the probe secret. The chat text tells the agent to delete its reply file for this reason.
Add: "The command does not change or delete the file you name. If it holds a secret, remove it yourself."

**M2, missing, not blocking** (line 139). The file made by hand gets neither cleaning; the chat text says so ("say that no program cleaned it").
Replacement: "if the program cannot run, write a smaller file by hand, leave out passwords, keys, addresses, user names and folder paths, and tell you that no program cleaned it."

**M3, missing, not blocking** (line 114). Only words files are kept out for being in the repository (pack.go::take). Run with one words file and one fault note tracked by git: the words file was named and left out, the fault note was packed.
Add: "Other records that the repository holds, such as fault notes, are packed, even if another person made them."

## Spot-checks that hold

- Every other quoted refusal and printed line matches the output or the string in code; the wrong-call message and the stop line too, for all three commands.
- Pack fields: findings carry no request id, paths no ticket, `requests` no request text; `from` and `to` are empty strings with no record; the `requests` key is absent when the journal cannot be read.
- `/home/<other>`, `/Users/<other>` and `C:\Users\<other>` become `<home>`; `/srv/...` stays; the name of a made-up person and firm stays.
- Also as stated: paths of all files, `.gitignore` handling, a relative `--file`, the no-git line, a link in place of `collect/`, when a return and a doubt are written. 190 lines; Cyrillic: 0.

## Trail

Read whole: factory/docs/collect.md; tools/collect/collect.go, pack.go, hide.go; tools/dashboard/numbers.go; the scout digest. Read in part: tools/free (save, run), tools/dashboard (capture, page, price, testing, factory), tools/local (package_data, store), tools/journal/tickets.go, tools/changes/changes.go, cmd/factory/main.go; data/ (craft-pages, assignments, free-stages, secret-patterns, hosts); docs/safety.md and dashboard.md; README.md, free-request.md, install.md, journal.md by search.

Runs, in the scratch folder t-11170ERL-1 (projects projalpha, qa, nogit):
- `collect words --file w.txt` -> `A secret or a mail address was removed from your words.`
- `collect words` on a key split by a zero-width character -> `redacted words still contain sensitive data`
- `collect finding --file bad.txt` -> `input must be UTF-8 without NUL`
- `collect finding --task a/b --file w.txt` -> `refused: name the task with - in place of '/'; use factory collect ...`
- `collect pack` with 29 odd entries -> `Left out: and 9 more`
- `collect pack` with user `zq` -> `Your user name is too short to mask everywhere: look for it in the file.`
- `collect pack` with a tracked words file -> `Of them words, left out of the file because they may be another person's: ...`
- `collect pack` with an unreadable journal -> `Requests: not counted (journal lines unreadable and no request read).`
- `factory stop`, then the three commands -> `The factory is stopped in this project ...: factory stop --lift`, exit 1 each; lifted after
- `free start --onboard` to `state: done`; a `work_checked` request to `state: done`; a `work` request stopped -> D2, D5
- `host_adapter register --print --command qa-collect` -> prints the entry line and the command file
- `strace` of one pack with no requests -> reads the collect records, package data and `/etc/passwd`, and starts `git ls-files`

Not run: a full name of several words (the scratch OS user has none), Windows and macOS, a priced session.
