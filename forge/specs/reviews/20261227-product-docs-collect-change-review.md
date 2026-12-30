# Review t-11153ERL: product docs, the collect change

Reviewed head: 38037db5 on `w/t-11152ERL`, two files. Line numbers are those of this head.

## Verdict lines

- factory/README.md: blocker -- F1, F2, F3 (three sentences not true as they stand)
- factory/docs/free-request.md: blocker -- F4
- overall: blocker -- four sentences to replace; the other two and both usage lines are true
- failure_class: spec -- the digest t-11151ERL handed the builder the same overclaims ("each mail address masked", "keeps the folder out of git"); the builder followed it
- E1 no false sentence: blocker -- F1 to F4, each shown by a run
- E2 unstated condition: blocker -- F2, F4; the known `.gitignore` finding is confirmed, and a second condition is added (files git already tracks)
- E3 generated block: fit -- all nine usage lines equal the output of the program built here
- E5 the two pages agree: fit_with_fixes -- both make the same unconditional `.gitignore` claim; F2 and F4 change together
- E6 Cyrillic: fit -- 0 lines in both pages (control character found)
- seams, hygiene: fit -- six lines changed, nothing reordered, no CR
- duplication and consistency: none found beyond E5: grep `collect` over README.md, START.md, docs, craft-pages.yaml
- tests, code quality, architecture, VARIETY, one road, factory node: not judged -- page text only, code review is a non-goal
- otherwise: tried an absent, an empty and a person's own `.gitignore`; a tracked words file; an unreadable record; an unknown folder; a stopped factory; four mail forms. The person's file and the tracked file break F2 and F4, the mail forms break F3
- class completeness: the `.gitignore`, masking and pack-content claims were walked on both pages, START.md and the qa-collect text; leftovers under Siblings
- replacement texts: F1, F2, F3, F4 re-read against code; not re-read: none
- probe: none -- page text only, no new behaviour

## Changed sentences

1. README.md:59 "The package ships a second chat command, `qa-collect`; `factory host_adapter register --print --command qa-collect` prints its text.": true
2. README.md:59 "Its text tells the agent to act only when you ask: the agent then runs ...": F1
3. README.md:59 "`factory collect pack` sends nothing: you read the file and send it yourself if you wish.": true
4. README.md:136, row `.light-factory/collect/`: F2
5. README.md:150 "text sent to `factory collect` is stored with each match and each mail address masked": F3
6. free-request.md:181, item `collect/`: F4
7. README.md:160, usage of `host_adapter`: true
8. README.md:163, usage of `collect`: true

## Findings

**F1, README.md:59, blocks.** "the agent then runs `factory collect pack`, which gathers what the factory recorded about its own work in this project into one new file".
- Too wide: `pack.go::records` reads five folders of `.light-factory/collect/` only. With a started request on disk (`free/r-f59cc701/stages.jsonl`, `requests/`), the count did not move: `Packed: 1 finding, 2 words, 0 paths, 0 doubts, 0 returns.`
- It hides that the person's own words go into the file (`words` in the pack), which matters to someone about to send it.
- It skips a step: the qa-collect text has the agent ask two questions and record the reply before the pack.

Replacement: "Its text tells the agent to act only when you ask: first to ask you what went wrong and what the factory should do differently, unless your call already says it, and to record your reply, then to run `factory collect pack`. That command gathers records from `.light-factory/collect/` into one new file under `.light-factory/collect/pack/`; the file can hold your own words."

**F2, README.md:136, blocks.** "the folder has its own `.gitignore`, written with the one line `*` when absent, which tells git to leave the folder out".
- `collect.go::ignore` keeps any non-empty file. With `# mine` in it, git listed all the records as `??`, and the pack printed: ``The ignore file of .light-factory/collect is not the factory's own (`*`), so git may show these records``.
- Git does not leave out a file it already tracks, even with `*` in place: `AM .light-factory/collect/words/20261227T021117Z-1-request.txt`.
- An empty file is refilled too, not only an absent one.
- "a random number": the file held `rxfiyzitnw6vpoubwg7py6nszc`, letters and digits.

Replacement for the text after "records the requests leave there; `pack/` holds the files that `factory collect pack` makes;": "`project.txt` holds a random code that stands for this project in those files; when the program writes a record there and finds no `.gitignore` in the folder, or an empty one, it writes one with the line `*`, and git then leaves out every file of the folder that it does not already track; a `.gitignore` with other text is kept as it is"

**F3, README.md:150, blocks.** "each mail address". `collect.go::emailRe` needs a plain local part and a dotted domain. Stored result of `collect words`: `Mail [masked] or ann@localhost or "ann b"@example.com or ann@[10.0.0.1].` Three of the four addresses stayed. The bullet's last sentence hedges patterns in general, but does not undo "each".

Replacement for the clause: "text sent to `factory collect` is stored with each match, and each mail address the program recognises, masked"

**F4, free-request.md:181, blocks.** "in a folder with its own `.gitignore` that tells git to leave it out": the same two conditions as F2, neither stated.

Replacement for the item: "`collect/`, local notes about the request's path and problems; when the program finds no `.gitignore` there, or an empty one, it writes one with the line `*`, and git then leaves out every file of the folder that it does not already track;"

Inputs the F2 and F4 texts were traced on: absent, empty, `# mine`, `*` with a tracked file. All four match the runs.

## Siblings (not this diff's files)

No contradiction with sentences 1 and 3. Three texts carry the same class; proposed as one node under L-686DJU, owner the coordinator of the factory texts:
- START.md, setup step 2: "Git skips `.light-factory/collect/` by the factory's own rule": unconditional, as F2.
- craft-pages.yaml, qa-collect: "Git skips the folder by the factory's own rule": the same.
- craft-pages.yaml, qa-collect: "their words go into the file as they are, less secrets and addresses": `hide.go::newHider` also replaces the user name, the project folder's name and home paths in packed words. By code, not run.

## Trail

Read whole: the diff, the digest, collect.go, pack.go, hide.go. In part: adapter.go (130-464), swap.go (`ignoreFile`), changes.go (`Tracked`), main.go (command table), craft-pages.yaml (qa-collect), README.md (118-175 and line 59), free-request.md (160-190), START.md (1-60, long lines cut at 1200 characters on the first pass). The plan: its first 9,000 bytes. RULES.md: grep only.

Program: built with go1.26.12 from this head; a release copy was installed into a scratch `git init` project, `$S/p1`, with `$S` = `/tmp/claude-0/s/114005936746/scratchpad/t-11153ERL-1`.

- usage: README block against the program's usage, `diff`: `USAGE IDENTICAL`
- `host_adapter register --print --command qa-collect`: `command call: /qa-collect`, `command form: host row`, the text, exit 0
- `collect words` with four mail forms and a made-up token: `A secret or a mail address was removed from your words.`; the token was stored as `<secret>`
- `collect pack`, twice: two files, `...-1-<code>.json` and `...-2-<code>.json`; `Nothing was sent: read the file, then send it yourself if you wish.`
- no network: grep `net/http|"net"` over non-test Go files: 0 hits; control of the same shape, `"os/exec"`: 2 hits
- default file: `git check-ignore -v` gives `.light-factory/collect/.gitignore:1:*`
- `# mine`: file kept, seven `??` lines; emptied file: `*` again, 0 lines
- tracked words file: `Already in this project's repository: 1 file of .light-factory/collect.` and `Of them words, left out of the file because they may be another person's: 20261227T021117Z-1-request.txt`
- broken record and unknown folder: `Left out: collect/findings/20261227T021117Z-9.json (not a record the factory wrote)`, `Left out: collect/other (unknown to the pack)`
- stopped factory: `collect pack` refused, exit 1
- reviewed tree after the runs: `git status --porcelain` printed nothing
