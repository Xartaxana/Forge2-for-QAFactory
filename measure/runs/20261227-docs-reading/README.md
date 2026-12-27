# The first reading of the product pages against the code, 27.12.2026

Success number 3 of the goal document `forge/specs/20261226-product-docs-plan.md`: a scout reads every page against the code and the program's output and returns the false sentences; the Architect keeps the dated list. This is the first list. A sentence that stands in two lists in a row has lived past one reading; the goal is none.

**false sentences: 8 on 6 pages** (nine pages read; three pages have none).

## How it was done

- Pages and code: main at the merge of pull request 335 (`f3683ee4`). Nine pages: `factory/README.md` and the eight pages of `factory/docs/`.
- First pass: nine scouts, one per page (tasks t-11196DJU to t-11204DJU, journal of session 2cf7c849). Each read its page whole against `factory/` code and data and the program's printed usage, and returned the sentences it found false, the ones no code can settle, and its trail. Generated blocks were not read: `product_docs.py blocks` compares them. The digests stand verbatim in `forge/specs/recon/20261227-docs-reading-scout-returns.md`.
- Second pass: the Architect read each claimed sentence on the page and its carrier in the code, and ran the program where a run settles it. The package was built by `python -B forge/tools/factory_build.py package <scratch>/pkg` (digest `3da0fee03d48f9b9aa9508c3f7b6bd710cce235be8194a02c227c537b32298a7`) and installed into an empty git repository on Windows 11.
- The two pages returned clean were sampled by the Architect, after their acceptance lines were written (the lines name a check loosely; this is the check that was made): `docs/craft-pages.md`, three refusal texts against `factory/tools/free/record.go`, `next.go` and `gates.go`; `docs/journal.md`, the `remind --days` paragraph against `factory/tools/journal/journal.go::RemindDays`. All held.
- What counts as false here: the code or a run contradicts the sentence as written in a case a reader can meet. A sentence that is true but leaves a case out is listed apart and not counted.
- The scouts claimed 13 sentences false; the second pass confirmed 6 of them and turned down 7. Two more rows came from the scouts' other lists: row 4 was listed as not checkable and a run settled it, row 6 was listed as true but narrow and a run showed the case.
- Size of the reading: about 1,120 sentences, bullets and table rows, as the scouts counted them by hand, page by page (README 134, free-request about 155, install about 140, knowledge about 138, craft-pages 115, journal about 90, dashboard about 104, collect about 150, safety 98). An estimate, not a tool count.

## The false sentences

Each row: the sentence as it stood at the reading, what is true, the carrier, and the commit that corrected it (task t-11207DJU, branch `w/t-11207DJU`).

| n | page | the sentence | what is true | carrier | state |
|---|---|---|---|---|---|
| 1 | `docs/free-request.md`, Starting one | "The output ends with the next command, `factory free next --task <id>`." | When other unfinished requests wait and the reminder is due, the reminder is printed after that line. | `factory/tools/free/free.go::startLocked` returns `sayReminder` after `startRecord` | fixed in 6fda461e |
| 2 | `docs/free-request.md`, Starting one | "`factory free status --task <id>` shows one: its state, the step handed out, the open questions, the record folder, the answers about file changes and the ceilings." | The record folder has its own line only for a request that has ended or stands at a dead end; for a running or waiting one it shows only as the start of the brief's path. | `factory/tools/free/state.go::view` returns before the `record:` line unless `stopsHere` | fixed in 6fda461e |
| 3 | `docs/install.md`, What it is for | "A digest here is a SHA-256 of the package's files, written as 64 hexadecimal digits." | It is the SHA-256 of a sorted list with one row per file: the file's path and the SHA-256 of its content. A renamed file changes it; a digest of one file's bytes is another number. | `factory/tools/install/tree.go::tree` | fixed in 6fda461e |
| 4 | `docs/install.md`, What an install refuses | "When `.light-factory` is a file, the line saying the factory is stopped is printed ahead of the refusal, though you set no stop." | On Windows only the refusal is printed. Run: a folder holding a file `.light-factory`, `factory install --project <it> --trust-sha256 <digest>` printed `.light-factory must be a real project directory`, exit 1, and no stop line. The other systems were not run; `factory/tools/stop/stop.go::Standing` prints the stop line for any error but "does not exist". | the run above; `stop.go::Standing` | fixed in 6fda461e |
| 5 | `docs/knowledge.md`, the scope of a row | "If the stand or area of the scope is not known to project knowledge, the row is not refused." | A `secret_patterns` row is refused at any scope but `project`, known or not, with `<scope>: a secret pattern masks only at scope project`. | `factory/tools/knowledge/knowledge.go::filed`, the `secretPatternKey` case | fixed in 6fda461e |
| 6 | `docs/dashboard.md`, The files it keeps | "`build-error.txt` \| why the background build failed; empty after a good one" | The file is absent until a build fails; a good build empties one that exists and makes none. Run: `factory dashboard page` in a fresh project left `.gitignore` and `index.html` only. | the run; `factory/tools/dashboard/cmd.go::pageEnd` | fixed in 6fda461e |
| 7 | `docs/collect.md`, What the cleaning leaves | "A name of up to four characters can stay where it is part of a path or of a longer word: for the user `zq`, `/opt/zq/x` changes while `zq/x` and `zq` in a sentence stay, and `anna` stays in `annasmith`." | True only for a name written in plain Latin letters and digits. A name of three or four characters with any other letter is replaced inside longer words too, like a long name. | `factory/tools/collect/hide.go::nameRule`: the word-border rule needs `len(name) <= 4` in bytes and no multi-byte character | fixed in 6fda461e |
| 8 | `docs/safety.md`, What it is for | "Besides the files handed to them, they read the factory's records, what git says has changed and, for the dashboard, the session files of your agent application." | The list is closed and leaves out three reads of the project: the content of each file git names as changed (hashed, to tell later whether it changed again), the names of files below the project root when an agent asks for a permission to write (up to a cap), and whether a place named as a source exists. The session files are read for the pack too, not only for the dashboard (found by the builder of the fix, `docs/collect.md` says it). | `factory/tools/changes/changes.go::hash`; `factory/tools/opened/match.go::Count`; `factory/tools/knowledge/knowledge.go::PlaceProblem` | fixed in 6fda461e and 65fe20cd |

## Claimed by a scout and not confirmed

- `README.md`, "against one pattern of your own": the scout read that the redactor takes every `secret_patterns.<name>` row. The commands write no such row: `knowledge.go::keyRefusal` refuses a dotted key with `takes no field`, and one key holds one live value. A dotted row reaches the file only by a hand edit. The sentence holds.
- `docs/install.md`, "gives only the cause": the line carries the system's error, which names the operation and the file with the cause. The sentence sets this line against the ones that say what to do next. Not false.
- `docs/install.md`, "and so do bug reports for which nobody named another place": the place is the craft page's wording (`factory/craft/bug.md`, the default place), not code. Not checkable; the warning errs on the safe side.
- `docs/install.md`, the list under "What this command refuses": the heading stands in the section about `register`, and the next sentence names what `list` shares. Not false.
- `docs/knowledge.md`, the `--scope` row: the row names the forms a scope is meant to take. Any other text but `request` and `this request` is taken too and kept at `project` (run: `--scope foo` printed `kept at project: foo is not known`; the two words are refused by `knowledge.go::ScopeForm`, which the builder of the fix caught in the Architect's replacement text). True but leaves a case out; added to the fix as one sentence.
- `docs/knowledge.md`, "Text, source, scope, key, value and the reason of `stale`": the scope of `stale` is not checked for a secret (run: a key-shaped `--scope` was not refused as a secret), and the sentence does not say it is. Not false.
- `docs/dashboard.md`, "It is one file": the sentence is about the page, and the page's last section lists the folder's other files. Not false.
- `docs/safety.md`, "in the default mode the program stops for your answer at both": the page's last section says that a write is not held back. Not false.

## True but leaving a case out (not counted, no fix owed)

- `docs/craft-pages.md`: the reply command is printed with the brief of the page it belongs to; "whether they are the right pages is not checked" holds for every page but the two tied ones; a malformed profile id gets another refusal than "is not shipped".
- `docs/journal.md`: the `path_end` row is also written by the rollback of a failed start and by the close of the answer route.
- `docs/free-request.md`: the program itself creates `checks/evidence/`, agents save under `evidence/`; a plan `scope` the store does not know is a plan-form problem; a ticket name differing only in case is accepted.

## Sentences no code settles

Listed page by page in the digests file: advice to the reader, what the host application does (which agent starts, whether it sets a session variable), the trial sentences of `docs/collect.md`, the measured cost sentence of the overview. The exit codes the first capture showed as 0 after a refusal were the capture's fault: run directly, a refusal exits 1 and a wrongly typed command 2, as `docs/install.md` says.

## Not done

- No request was run to its end: rows 1 and 2 rest on the code alone.
- Linux and macOS were not run (row 4 names it).
- The generated blocks and the three diagrams were not read.
