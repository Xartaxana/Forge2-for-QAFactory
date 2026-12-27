# Review: items R1-R6 and Q1-Q4 in factory/README.md and factory/docs/free-request.md (t-11176ERL)

Reviewed head 1528b85e; both pages are the same at the later head c438492a. "Blocking" means the sentence is false as written, or true only under a condition it does not state (E1). Runs used the package named in the dispatch, in scratch projects.

## Verdict lines

- factory/README.md: blocker -- R4 states an instruction as a fact and is contradicted by a run (F1); R5 is false when a profile is named (F2)
- factory/docs/free-request.md: blocker -- Q4 is false for a stopped onboarding (F3); Q3 is false for a second onboarding already open (F4)
- failure_class: capability
- blocking findings: 4, each one sentence; one more fix does not block (F5)
- class completeness: twins of each changed sentence were searched in both pages (onboarding, one turn, default form, rebuilt, masking, `collect/`); no other false twin found
- tests, killing power: not applicable -- text only
- probe: none -- a docs-only gate, no new behaviour
- duplication and consistency: none found: the changed sentences were compared with collect.md, safety.md and knowledge.md; knowledge.md already says that a stopped onboarding leaves no mark, which contradicts Q4
- code quality: not applicable -- no code in the diff
- one road: fit -- the two hosts are described from their data rows; no way of its own for a host or project
- factory node, architecture, VARIETY: not applicable -- no mechanism, producer or reader is changed
- otherwise: cases tried are under each item; the pages get wrong a named profile, a stop, and a second open onboarding
- replacement texts: F1 to F5 re-read in place and against the runs or code named; not re-read: none

## Items

- true: R1
- true: R2
- true: R3
- false: R4 -- F1
- false: R5 -- F2
- true: R6 (non-blocking wording fix, F5)
- true: Q1
- true: Q2
- false: Q3 -- F4
- false: Q4 -- F3

## Findings

**F1, R4, blocking** (README.md:90). "The onboarding asks its questions in one turn, at most ten under one onboarding version by default."
The one turn is the brief's instruction (data/assignments.yaml, `free_onboard`), and the same brief orders a second ask for the permission to write. Run: a numbered ask was recorded as question 1, a second numbered ask was refused ("the onboarding asks once"), and a permission ask was then recorded as question 2. A stopped onboarding followed by a new one asked again: 6 questions, then 5 refused ("6 are asked so far"), then 4 accepted. The number itself is right.
Replacement: "The onboarding's instructions tell the agent to ask its numbered questions in one turn. The program takes at most one such ask in an onboarding request, and by default it refuses an ask that would bring the questions it counts under one onboarding version, permission questions included, above ten."

**F2, R5, blocking** (README.md:53). "for Codex, and when no profile fits your session, the program prints a default form."
Run with no session variable set, so that no profile fits: `register --print` gives `command form: default: no profile fits this session`, and that line itself advises `--profile <id>`. `register --print --profile claude-code` in the same session gives `command form: host row`. The sentence denies the way out the program offers.
Replacement: "for Codex, and when no profile fits your session and you name none, the program prints a default form."

**F3, Q4, blocking** (free-request.md:32). "When its file `onboard.json` can be read at the end, and the knowledge file can be read and written, it leaves the knowledge rows about the project that the program accepts and a mark that onboarding is done."
Run: `onboard.json` written and valid, then `free resume --choice stop`: `state: stopped`, no `knowledge.yaml`, no mark. The same at an open question. Code: tools/free/free.go::endRequest runs no saver. The page itself says that `stop` ends a request, so "at the end" does not exclude it.
Replacement: "When the onboarding ends as `done`, its file `onboard.json` can be read then, and the knowledge file can be read and written, it leaves the knowledge rows about the project that the program accepts and a mark that onboarding is done. An onboarding that you stop leaves neither."

**F4, Q3, blocking** (free-request.md:32). "Once the mark stands and the knowledge file can be read, the program onboards the project again only when a newer version of the program asks for it."
The refusal stands at the start alone (tools/free/onboard.go::reonboardRefusal). Run: two onboardings opened, the second with `--new`; the first finished and left its mark; the second then went on to `state: done`, wrote another row and a second mark, with the same program version. A new `free start --onboard` at that point was refused.
Replacement: "Once the mark stands and the knowledge file can be read, the program starts another onboarding of the project only when a newer version of the program asks for it."

**F5, R6, not blocking** (README.md:150). "if you have recorded it from your answer to a question"
In the ordinary way a stage writes the pattern into its file and the program records it. Run: a pattern in `onboard.json`, citing the answer, was in force after the onboarding with no `knowledge` command run. A reader who recorded nothing would think that none is in force.
Replacement for the clause: "and against one pattern of your own if one is on record from your answer to a question and the knowledge file can be read."

## The builder's remarks (E6)

1. False as it stands: F1.
2. Q4's conditions are each needed: with an unreadable knowledge file the request ended `done`, with "knowledge not written" and "the onboarding marker was not written"; with a readable one the row and the mark were written. "That the program accepts" is needed: a pattern row with a `found:` source was refused while its neighbours were saved. One condition is missing: F3. Q3's condition is needed: with the file broken, `free start --onboard --new` started; with it whole, it was refused. "Again" is too wide: F4. That the file can be written was judged in code only (`MarkOnboarded` returns the write error).
3. "One pattern" and "can be read" hold. A `found:` source is refused; a second pattern from the command line is refused, as the first stays; `secret_patterns.<name>` is refused. With the file unreadable the probe value was stored unmasked, with a warning. Only "you have recorded it" misleads: F5.
4. No profile: default. Codex by session or by `--profile`: default. Claude Code by session, by `--profile` or by `FACTORY_HOST_PROFILE`: its own form. Both sessions at once, or an unknown profile: refused, no form printed; the sentence does not speak of these. The named profile makes it false: F2.
5. True. The brief says "at most 10 in the whole onboarding of the project", the page presents it as what the brief tells, and the bracket matches `onboardingAsked` and the 6 + 5 run.
6. Both sentences promise no more than allowed. Stored words kept the name and paths and masked the address of usual form; the pack gave `<user>`, `<project>` and `<home>`. An address with no dot after the `@` stayed, which "recognises" covers.

## Seam and class notes

- R1: seven links in the fix list's order; every target exists in the repository and in the built package; no line says more than the linked page's first paragraph.
- R2: with the journal unreadable the pack printed "Requests: not counted" and the file had no `requests`; the condition is right.
- R3: refusal after masking was reached with a pattern that also matches the label `<secret>`: words and finding both refused. A words file near 1 MiB that grows past it when masked is refused too, for size, not for a match; the sentence stands.
- Q1: the pack, words, finding and path records each stand in the folder as described; `.gitignore` was written with the first record.
- Q2: a stop with no session id recorded no end and built no page; an onboarding that finished with no session id recorded its end and built the page.
- E4: the generated block is unchanged and its usage lines equal the program's output.
- E5: every changed sentence belongs to a named item; the one addition, the bracket in free-request.md, is the twin the builder names.
- E7: no non-ASCII character and no secret-like string in the added lines.

## Trail

Read: the diff; the fix list; both pages; collect.md, safety.md and knowledge.md; the first paragraphs of the other four pages. Code under factory/tools: free/onboard.go, free/save.go, free/next.go, free/free.go (from `startRecord` on), free/ask.go (to `questionCap`), collect/collect.go, collect/hide.go, collect/pack.go, knowledge/patterns.go, knowledge/keys.go, knowledge/cli.go, parts of knowledge/knowledge.go, host_adapter/adapter.go (from `readHost` on), dashboard/end.go; cmd/factory/project.go; the onboarding texts of data/assignments.yaml and craft/onboarding. factory/RULES.md and the plan were not read.

Commands, with a line of output each (scratch projects a to e under t-11176ERL-1):

- `host_adapter register --print`, no session: `command form: default: no profile fits this session; ...`
- the same with `--profile claude-code`: `command form: host row`
- the same with `--profile codex`: `command form: default: this host has no measured command form; ...`
- the same with both session variables: `the profiles claude-code, codex fit this session; set FACTORY_HOST_PROFILE ...`
- `free resume --choice stop` with `onboard.json` written: `state: stopped`; `ls knowledge.yaml`: `No such file or directory`
- `free next` on the second open onboarding after the mark: `state: done`, `knowledge written: KN-3`; knowledge.yaml then holds two `onboarded` events
- `free start --onboard --new` after the mark: `free: this project was onboarded (request ..., onboarding version 1) ...`
- `free ask`, second numbered ask: `free: the onboarding asks once, all its questions in one ask, and has asked; ...`
- `free ask --ban write`: `question 2 recorded; ...`
- `free ask`, 5 after 6: `free: the onboarding asks at most 10 questions in all, over every request and every stage; 6 are asked so far ...`
- `collect words`, own pattern on record: `A secret or a mail address was removed from your words.`
- `collect words`, label matched: `redacted words still contain sensitive data`
- `collect pack`, journal broken: `Requests: not counted (journal lines unreadable and no request read).`
- `cmp` of the generated block with the earlier version, and of its usage lines with `go run ./cmd/factory`: no difference
- non-ASCII count over the added lines: 0, control 1; `collect words` over the added lines printed no masking line
