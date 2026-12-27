# Review: factory/docs/install.md and factory/docs/craft-pages.md (t-11166ERL)

Reviewed head 1ef61512. The binary used for the runs prints the source digest that this head's code gives (b1435496...), so runs and code are the same version. "Blocking" means the sentence is false as written (E1).

## Verdict lines

- factory/docs/install.md: blocker -- six false sentences (I1 to I6), each a small text fix; everything else tried holds
- factory/docs/craft-pages.md: blocker -- two false statements (C1, C2), each a small text fix; everything else tried holds
- failure_class: capability (both pages; the dispatch was right)
- class completeness: walked for each finding: the same claim elsewhere in both pages, README.md, free-request.md, and by grep in safety.md, dashboard.md, journal.md. I4 and I6 are one class (a universal over "commands"); I2 and C2 are one class (a path or text that has a second form)
- E6, contradictions: README.md and dashboard.md say that `collect/` and `dashboard/` carry a `.gitignore` with `*`; install.md says git can see those files; code and a run support README.md (I3). None other found with README.md or free-request.md
- not-run sentences of the builders: `package changed during copy` now run, wording exact; receipt failure run (I5); mid-request change of an installed page run, the page is right; swap failure read in code only; Windows and macOS not run
- builders' three findings: file `.light-factory` and the stop line: stated as it is, run. Edited installed page used without notice: stated as it is, run. `(<nil>)` tail: the page quotes only how the message begins, which is true
- otherwise: tried an unlisted host, an unknown profile, command and option, a missing receipt, a receipt that cannot be removed, a nested `.git`, a missing page copy for page 1 and for page 2; the cases the pages get wrong are I1, I4, I5, C2
- one road: fit -- both hosts and "no profile fits" are described from the data rows, no host gets its own road in the text
- factory node, tests, duplication, code quality: not judged -- text only, no code in the diff, and code review is a non-goal here
- replacement texts: I1 to I9, C1 to C4 re-read against code or a run; not re-read: none
- probe: none -- a docs-only gate, no new behaviour

## Findings: factory/docs/install.md

**I1, blocking** (line 33). "It does not cover file permissions, empty folders or anything inside a `.git` folder."
Only a `.git` at the top of the package is skipped: tools/install/tree.go::tree tests `name == ".git"` on the whole relative path. Run: adding `.git/x` at the top left the digest at 1bb4e33e...; adding `craft/.git/x` changed it to de964464....
Replacement: "It does not cover file permissions, empty folders or a `.git` folder at the top of the package."

**I2, blocking** (line 45). "Then it copies the package to `.light-factory/factory/`, compares the copy, and writes the receipt"
The copy is made and compared in `factory.incoming/package` and moved only after that: tools/install/swap.go::stageCopy, ::lockedInstall. Run with a file changed during the copy: `package changed during copy; retry from the approved release`, and `.light-factory/` held no `factory/`. As written, a reader expects an unverified copy in place.
Replacement: "Then it copies the package into the working folder `.light-factory/factory.incoming/`, compares the copy, moves it to `.light-factory/factory/`, and writes the receipt `.light-factory/install.json`, which records the digest."

**I3, blocking** (line 61). "Other files under `.light-factory/` are not listed in it, so git can see them."
False for two folders that get their own `.gitignore` with `*`: tools/collect/collect.go::ignore, tools/dashboard/page.go::place. Run after an onboarding: `git check-ignore -v` names `.light-factory/collect/.gitignore:1:*` and `.light-factory/dashboard/.gitignore:1:*`. Control: `git status` lists `knowledge.yaml`.
Replacement: "Other files under `.light-factory/` are not listed in it. The folders `collect/` and `dashboard/` get a `.gitignore` of their own, with the line `*`, when the program makes them. Git can see the rest, unless your own ignore rules leave it out."

**I4, blocking** (line 93). "Then commands of the installed copy refuse with `no valid installation receipt in .light-factory (...)`"
Run with the receipt moved away: `host_adapter list`, `free status` and `journal tickets` refuse; `version`, `install --digest`, `stop` and `stop --lift` work with exit 0. cmd/factory/main.go::commands: only the other six commands go through openStore. It matters: the emergency stop still works.
Replacement: "Then the installed copy's commands, other than `version`, `install` and `stop`, refuse with `no valid installation receipt in .light-factory (...)` and name the install command to run."

**I5, blocking** (line 93). "Other failures of the swap or of the receipt are reported in a line that says what to do next."
The failure to remove the old receipt names no next step: tools/install/swap.go::lockedInstall, `remove the old receipt: %w`. Run with `install.json` a folder that is not empty: the whole output is `remove the old receipt: removeat install.json: directory not empty`, exit 1. The old copy stayed; after the folder was removed, the same command installed.
Replacement: "A failure of the swap, or of writing the new receipt, is reported in a line that says what to do next. If the old receipt cannot be removed, the line begins `remove the old receipt:` and gives only the cause: clear it and run the install again."

**I6, blocking** (line 193). "the installed copy's commands that work on your project read the receipt and check where the running copy stands"
`factory stop` works on the project and does neither: tools/stop/stop.go::Run. Run: `stop` set the flag with no receipt, and also when run from the release folder. safety.md says the same of the receipt.
Replacement for the start of the sentence: "Afterwards, the installed copy's commands, other than `version`, `install` and `stop`, read the receipt and check where the running copy stands, but they do not compare the installed files with the digest again."

**I7, missing, not blocking** (table of refusals). An unknown option, or an option with no value, gets another text than the table's first row. Runs: `flag provided but not defined: -bogus; use factory install ...`; `flag needs an argument: -project; use factory install ...`.
Replacement row: "| An option is unknown, or has no value after it | the problem, then the form |"

**I8, missing, not blocking** (What this command refuses). A printed text that matches a secret pattern is refused: tools/host_adapter/adapter.go::register, `s.Check`. Read in code, not run.
Replacement item: "- `register`, when the text it would print matches a secret pattern, shipped or your own."

**I9, missing, not blocking** (line 125). A value has at most 64 characters: adapter.go::validID. Run: a name of 65 letters is refused with exit 2.
Replacement: "A value is made of lowercase letters, digits and `-`, does not start with `-`, and has at most 64 characters."

## Findings: factory/docs/craft-pages.md

**C1, blocking** (line 9). "A file with a lowercase name under `factory/craft/` in the package."
The package has `craft/` at its top; `factory/craft/` is the place in the factory's source. `ls pkg3`: `README.md START.md bin craft data docs`. install.md also has the pages in the release folder itself.
Replacement: "A file with a lowercase name in the folder `craft/` of the package. In your project the installed copy is `.light-factory/factory/craft/`."

**C2, blocking** (line 82). "a page copy gone from the record when a brief needs it: "brief: page ... of ...: is missing""
For a checker's second and later pages the text begins with another word: tools/free/feed.go::pageText. Run with `manual-pass` as page 2 of checker 1: `feed: page manual-pass of .light-factory/free/r-aeef93ec: is missing`. Control: `deep-look` missing for an earlier step gave `brief: page deep-look of ...`.
Replacement: "- a page copy gone from the record when a brief needs it: "brief: page ... of ...: is missing"; when it is a checker's second or later page, the message begins "feed: page"."

**C3, not blocking** (line 78, E3). "After a page, the agent writes the checker's reply to a file and passes it with ..."
This is an instruction, printed by `factory free next` ("Before that, give the checker's reply: ..."). What the program does is refuse the next step without it, which the page says next.
Replacement: "After a page, `factory free next` tells the agent to write the checker's reply to a file and pass it with `factory free said --task <id> --checker <n> --page <p> --file <file>`."

**C4, missing, not blocking** (The files it keeps). Finished requests leave a note of the pages handed over: tools/free/save.go::pathLine. Run: after the onboarding, `.light-factory/collect/paths/...-1.json` held `"read":["onboarding"]`.
Replacement row: "| `collect/paths/` | notes that finished requests leave: the actions, and the pages handed over whole |"

## Seam and class notes

- The links to `knowledge.md`, `collect.md` and `safety.md` are planned pages, no finding.
- For the program's owner, not a page fix: `remove the old receipt: ...` names no door, against factory/RULES.md, Refusals and doors. Proposed node: give that refusal the "rerun the install" words; owner: the Lead of the install tool. When it lands, the second half of I5's replacement changes with it.

## Spot-checks that hold

- install.md: version line, digest refusals, all nine rows of the refusal table (both directions of the "inside" row), upper-case digest, `new`/`replaced`, `created`/`kept`/`absent`, `--after-cut` with an old copy and with a foreign folder, stop during install, both profiles and the default form, `--name`, `--command`, every refusal of `host_adapter` that the page lists, run from a subfolder.
- craft-pages.md: 33 pages and 38 actions, each action has a page; all page files have both sections; the review criteria of every row stand in its file; no program code reads them from the table (grep `CriticCriteria`: two struct fields, no use; control `MAX_PAGES` in the same grep finds its use); the plan's problems, each printed; one return, then the stop with retry, stop or own words; edits of the installed page and of the record copy; an unreadable page refuses the start and leaves no record folder; the final brief holds no page whole and names `bug.md` and `report.md`.

## Trail

Read: factory/tools/install/{install,state,swap,tree}.go; factory/tools/host_adapter/adapter.go; factory/tools/pages_check/{pages_check,due,selfcheck}.go; factory/tools/free/{record,brief,feed}.go whole, gates.go, next.go, run.go and save.go in part; factory/tools/stop/stop.go; paths.go, refusal.go, store.go, collect.go, page.go in part; factory/cmd/factory/{main,project,version}.go; factory/data/{craft-pages,free-stages}.yaml, assignments.yaml in part, hosts/*.yaml; factory/README.md, START.md, docs/free-request.md; RULES.md and the plan in part; forge/tools/factory_build.py::source_hash.

Runs (scratch t-11166ERL-1, copies of pkg3 where the package was changed), with one output line each:

- `factory install --digest` -> `1bb4e33e05506ec1b7427cb62401f77121e6a924544414180b6017f85a490ab0`
- `factory version x` -> `version takes no arguments; use factory version`, exit 2
- `factory install --project proj --trust-sha256 <digest in upper case>` -> `ignore: created`
- the same with a zero digest -> `package digest differs from the approved digest; use the independently verified release copy`
- install into a project whose `.light-factory` is a file -> `The factory is stopped in this project (who and when: not readable)...`, then `.light-factory must be a real project directory`
- install while the package changes -> `package changed during copy; retry from the approved release`
- `factory host_adapter register --print` -> `command place: .light-factory/qa-factory.md`
- the same with both session variables set -> `the profiles claude-code, codex fit this session; set FACTORY_HOST_PROFILE to the one this session runs in`
- `factory stop` with no receipt -> `The factory is stopped in this project...`, exit 0
- `factory free start --onboard`, then `free next` -> `Brief: .light-factory/free/r-cf66d477/briefs/1-free_onboard.md`
- `factory free next` on a plan with wrong pages -> `- page 'report' is given to two checkers`
- `factory free next` after a second bad plan -> `state: dead_end`
- `factory free said ... --checker 1 --page 3` -> `said: checker 1 page 3 is not in the plan; ...`
- `factory free start --new` with `craft/bug.md` moved away -> `free: craft page bug is unreadable; restore the trusted package (<nil>)`
- installed page edited in mid-request -> 0 marks of the edit in the next brief; control, an edit made before the start: 1
