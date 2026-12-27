# Plan review: collect skill, phases 1 and 2 (t-11122ALQ)

Reviewed: `forge/specs/20261226-collect-skill-spec.md` (A) and `-spec-b.md` (B) at 2634b9a6. Fixes are exact text; "blocks" means before the card is dispatched.

## Verdict lines

- whole spec: blocker -- F1 and F2 leak a password and another person's words; every fix is a text change. `failure_class: spec`
- CS1 (pack, ignore file, cleaning): blocker -- F1, F3, F4; then F5 to F8
- CS2 (page and its road): blocker -- F2, F9; then F10, F11
- CS3 (ranking): fit_with_fixes -- F12, F13
- (1) W-848CWD on every write path: blocker -- records, pack and number are covered under git; not covered: a blank or foreign ignore file (F3), the reply file (F10), a project under another system whose agent never opens the page (F9)
- (2) second cleaning: blocker -- it leaks by order (F1) and by name and path form (F4); its size is right, F4 makes it one row shorter
- (3) order of the pack's steps: fit_with_fixes -- every refusal but a late write error comes before the number; two first packs at once can refuse one of them (F7)
- (4) one road of the second command: fit -- same verb, form, host row, block; default print untouched
- (5) counting rule: fit_with_fixes -- gives measures 1 and 2; one unnamed cause of a double record (F13)
- (6) estimates: fit_with_fixes -- nothing in the code is worth cutting; the test tables are too long (F14)
- Q1 fit to the spec: blocker -- "only the sender's own words" fails (F2)
- Q2 silent points: fit_with_fixes -- `<x>` of `/home/<x>` (F4), `--questions` (F5)
- Q3 seams: fit -- added functions only; signatures read by `free` and `dashboard` are kept
- Q4 class completeness: walked: the mask's twin `clean` (F1), the ignore file's twin `dashboard/page.go::place`, both print roads, blank/link/foreign ignore file, name length by script, encoded forms, tracked/untracked words, other version control, no program
- Q5 test plan: fit_with_fixes -- F14; `probe: none -- plan gate, no code`
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: grepped `ls-files`, `gitignore`, `os.ReadDir`, `email` in `factory/**/*.go`; `list` replaces the one lister, `mask` the one mask, `Tracked` uses the one git runner; F7 reuses `Store.Locked`
- Q7 CODE QUALITY: fit -- no code; `pack` has ten steps, so the builder splits it to stay under 60 lines
- Q8 hygiene: n/a -- no package diff
- Q9 ratchets: fit -- one mechanism row, none raised
- Q10 architecture: fit -- AR-4, AR-5, AR-15, AR-27, AR-29 named and kept once F1 and F6 land
- VARIETY: fit_with_fixes -- unknown words, kinds and files are kept or named; other version control: F9
- Q11 role's judgment in code: fit -- firm and person names stay with the role
- Q12 one road: fit -- no language, project or harness branch; the first command's flat keys and `more_commands` have one reader, `Common.Command`
- factory node: fit_with_fixes -- `project differs:`, `free agent:` and the unlisted harness are answered; step 9 is worse than a free agent (F11)
- otherwise: fit_with_fixes -- tried: gap `slow` (own name), kind `annoying` (shown whole), stage of a later release (own row), `--questions later` (kept), Mercurial (F9), ignore file `!*` (F3), program blocked after earlier findings (F11), section `requests` (ignored, named)
- premises: fit -- re-run ones reproduce; base is current: `git merge-base HEAD origin/main` = b099aec3 = origin/main (the brief's 7ae7a9b9 is older)

## Findings

**F1. Blocks. The new mask of words leaks a password hidden today.** A 3.1 item 2 runs `emailRe` before the secret table. Run with the shipped table:

| input | words today | spec's `mask` |
|---|---|---|
| `postgres://admin:S3cr!et9Zq@db.firm.com/x` | `<secret>db.firm.com/x` | `postgres://admin:S3cr![masked]/x` |

`Store.Check` then passes. `clean` has the same defect today (findings, doubts, returns). Also `?u=anna%40firm.com` is no address to `emailRe`.
Fix, 3.1 item 2, first sentence: ``` `mask(s, v) string` is `s.RedactText(emailRe.ReplaceAllString(s.RedactText(v), "[masked]"))`: the secret table reads the text first, because the address mask would eat the `@` a password in a link is known by; `emailRe` takes `(?:@|%40)` in place of `@`. `clean` calls it, then `s.Check`. ```
Fix, T9, add: `; a link `postgres://<user>:<password with !>@<host>` in words and in a finding leaves no part of the password (shipped table)`.

**F2. Blocks. The page's own step makes another person's words the sender's.** B 4.1 step 6: B's words file was committed earlier; A runs `git rm -r --cached`. Reproduced: `ls-files` is then empty and the file stays on disk. A's next pack finds nothing tracked and packs B's words, against Q1.
Fix, step 6, after "keeps the files in this folder;": ``then move each file of `<work>/collect/words` that the list named to `<work>/collect/words-before`, which the pack leaves out and names, or the next file would carry them as this person's own;``
Fix, 3.4 step 9, the error form of the third line gets, when words were packed: ` If records of other people can reach this folder, some of the packed words may be theirs: read them.`
Fix, E6, add: `a words file moved to collect/words-before is left out as unknown`.

**F3. Blocks. A blank or foreign ignore file switches W-848CWD off silently.** `Store.Create` creates, then writes; a cut between leaves 0 bytes, which 3.1 item 3 keeps for good. Measured: with a blank file, and with a link (git refuses to follow it), `git status -uall` lists the record. Keeping a person's file is ruled (R1); silence is not.
Fix, 3.1 item 3, replace "something stands there … untouched;": ``a regular file of 0 bytes is a cut write, so `s.Write` puts `*` there; anything else that stands there (a file, a link, a folder) -> nil, untouched;``
Fix, 3.4 step 9, one more line when the file is not a regular file reading `*`: ``The ignore file of .light-factory/collect is not the factory's own (`*`), so git may show these records: look before you commit.``
Fix, E3: add `; the pack's print says so; a file of 0 bytes is filled`.

**F4. Blocks. Names and paths leak in four forms** (3.3).
- `Иван`, 4 letters, whole word only: `Ивану не понравилось` stays (run on a prototype). Every inflected language does this.
- `Name` = `Ivan Petrov`: `ask Petrov` stays.
- `C:\Users\Anna Smith\x`: `<x>` is undefined; stopping at the space leaves `Smith`.
- `file:///x/%D0%98%D0%B2%D0%B0%D0%BD`: only a space has its percent form.

Also: a project at `/` or `C:\` gives a path form that matches every separator; and the user name `user` turns `<user>` into `<<user>>` in the second pass.
Fixes:
- table, rows 2 to 4 become: `3 or 4 characters, all ASCII | everywhere as a whole word: no ASCII letter or digit beside it`; `5 or more, or 3 or more with a character outside ASCII | everywhere, inside longer words too`; `2, holding a Han, Hiragana, Katakana, Hangul or Thai character | everywhere, inside longer words too`.
- `whoami`, after the sources: ``A `Name` of several words gives itself and each of its words. A project folder that is a volume root gives no rule.``
- step 3: ``<x>` runs to the next separator on the same line when one follows within 64 characters, else to the next white space or quote mark.``
- path form: replace "a space also matches `%20`" with `each character, in a path and in a name, also matches its percent form (%20, %D0%98)`.
- step 4, add: ``A label already in the text (`<secret>`, `[masked]`, `<project>`, `<home>`, `<user>`) is stepped over, never masked again.``
- E13 and E14 take these inputs as rows.

**F5. Fix. The `questions` word misses the name mask.** Step 4 of 3.4 and `h.text` cover strings "from a record"; `--questions "Ivan said no"` is not one.
Fix, step 4: ``Every string, the `questions` word included, goes through `h.text`; that word is cut to 40 characters after it.``

**F6. Fix. The print masks its own fixed words.** Step 9 sends each line through `h.text`. A project folder named `project` gives `Already in this <project>'s repository`.
Fix: ``Print. What comes from outside (a left-out name, a cause, the name of a words file) goes through `h.text`; the fixed words and the path do not.``

**F7. Fix. E10 can refuse.** `Store.Create` makes the name first and the bytes after, so the second first-pack may read an empty `project.txt` and stop with "holds no project number".
Fix, step 6: ``read and, when absent, made under `s.Locked("collect/project.txt", …)` `` in place of "and on `os.ErrExist` it is read again"; and ``every read error but absence gives the same refusal``. Step 5's list of known names gains `project.txt.lock`.

**F8. Fix. Wrong key.** A section 2, "CS3 E9" -> `CS3 R9`.

**F9. Blocks. Outside git nobody is told.** Paths and returns are written on every request; the rule stands only in the `qa-collect` text, which an agent may never open. Under Mercurial or Perforce the usual commit takes the records.
Fix, B 4.1, START.md step 2, add after the second-command sentence: ``Git skips `.light-factory/collect/` by the factory's own rule; under any other version control system add that folder to the project's ignore rules now, or leave it out of every commit: what the factory records there is for its developers only.``
Fix, A section 3, `project differs:`, first item: `The skill page (CS2 step 7) tells` -> `START.md at setup and the skill page (CS2 step 7) tell`.

**F10. Fix. The raw reply stays visible.** Step 3 writes the person's words, uncleaned, to `.light-factory/reply.md`. The installer's ignore file hides it; the brief's case "ignore file absent" does not (measured: `?? .light-factory/reply.md`).
Fix, step 3, at its end: ``When all is recorded, delete `<reply file>`: it holds their words as typed.``

**F11. Fix. Steps 2 and 9.** RULES.md (Text shown to a person) names "the collector's two questions" under the one question form; the spec does not answer it. Step 9 drops findings recorded before the program was blocked, overwrites an ignore file and an earlier by-hand file, and gives no value for `name`.
- Step 2, after "in their language:": insert `say first that you ask because only they know this, then:`. After the nine lines of 4.1 add: ``The two questions are free by the owner's word (W-240: "two free questions"), so they offer no closed answers; the rest of the question form (why it is asked, what is needed, how to answer) is in step 2.``
- Step 9 becomes: ``When the program cannot run here, make the file yourself: first `<work>/collect/.gitignore` with the one line `*`, if there is none; then `<work>/collect/pack/by-hand-<n>.json`, `<n>` the first free number, as one JSON object with `schema` `collect-pack/1`, `project` the text of `<work>/collect/project.txt` or an empty text, `questions` as in step 4, `words` a list of objects with `name` and `text` (their reply, named `by-hand-<n>`), and `findings` a list of objects with `name`, `kind` and `text`: one for each fault they name, called `by-hand-<n>-1` and on, and one for each file of `<work>/collect/findings`, with its file name and its own `factory_version` and `at`. Tell the person that other records in `<work>/collect` are not in it. Leave out every password, key, address, user name and folder path yourself, say that no program cleaned it, and go on from step 5.``

**F12. Fix. The "outside this repository" check misses worktrees.** The Lead runs tools from a linked worktree; packs put into the main checkout lie outside "this" tree and pass.
Fix, B 5.1: `a folder that lies inside this repository once links are resolved` -> ``a folder that, links resolved, is or lies under a folder holding `measure/tools/collect_rank.py` (any checkout of this repository)``. R13 gains `inside another checkout`.

**F13. Fix. Two small gaps of the ranking.** (a) A record is cleaned at pack time, so a renamed project folder or a new secret row changes its content, and a second pack adds it again. Counts over projects do not move, so Q2's ruling covers it; say so. Q2, after "(other content, R4)": `; so does a record cleaned differently in two packs (the folder renamed, a newer secret table)`. (b) `shown()` cuts a person's words at 300 characters with no pointer. B 5.1, last sentence, add: `; a cut text of WORDS or FINDINGS is followed by the name of its file`.

**F14. Fix. Test volume (forge/TESTING.md rule 5).** Estimates, whole branch (it adds no code yet). Code: 290 + 40 + 190 = 520 lines, data lines not counted. Tests as tabled: CS1 about 340 (its share is 290), CS2 about 75 (40), CS3 about 150: 565.
Cut, weakest first: T10 of CS1 (after F7 the lock is the tested helper's); the `changes_test.go` row of T5 (E4 to E6 reach it through the pack); T6 as its own test (rows of T3); D5 rows that repeat a check already failing for the first command. That brings the branch to about 515; the rows of F1 to F4 take the place of T7's repeated bad-record forms.
The code (350 with data, against the plan's 250) grew by R2a, the tracked words, the left-out list and the `--command` flag, each ruled or owed. Not a cut: the mask table, the five kinds, `Plain`. CS3 is under its 200.

replacement texts: F1 to F14 re-read; not re-read: none. F1's mask and F4's name rules were run on: a password link, an encoded address, a plain address, `40% of cases`, `Ивану`, `Ivan Petrov` beside `ivanov`, the names `user` and `project` beside their own labels, a percent-encoded name.

## Seam and class notes

- Owner's words: W-848CWD (F3, F9, F10); W-844CWD, W-561AMX, W-778IMT, W-662LOQ kept.
- Every edge of brief section 5 is in 3.5 or 5.3 with an invariant and a test; the weak ones are named above.
- Exclusions that stay: `task` and `story` not carried (safety limit); records of an earlier version visible until the next collect write (R1); a two-letter name masked in paths only, said in the print (R7, Q3); identical records under two unjoined numbers count as two projects (R3).
- Owns are disjoint; three narrow test targets.

## Spot-checks

- `arm.py::parse_register`: one block, one entry mark, a call holding `<request>`; a second block or entry line in the default print would refuse. The flag is right.
- `<work>` occurs in no line of `command_text` (all eight read), so filling it changes no byte of the golden.
- `Store.Create`/`fresh`: exclusive create, then write (F3, F7). `Store.access` refuses links in any part.
- `ls-files` with `:(literal)` through `changes.go::git`: works in the scratch repository; `GIT_` keys are dropped as the spec says.
- Dashboard and free tests with a file in a kind's place still get an error: `ignore` succeeds, `ordinaryPath` refuses.
- W-850CWD is not on `origin/w/collect-skill` (count 0), as the brief says.

## Trail

Read whole: both spec parts, brief, plan, `collect.go`, `adapter.go`, `selfcheck.go`, `START.md`, `store.go` (from `Check`). In part: `collect_test.go`, `changes.go`, `RULES.md` (long lines cut), `verbs_test.go`, `project_test.go` (the stop walk), `run_test.go::validateCommand`, `page.go::place`, `swap.go::createIgnore`, `arm.py` (parser), `craft-pages.yaml::common`, `claude-code.yaml`, `TESTING.md`, `calibration.md` (K20, K21), `mechanisms.json` (collect row), frame spec section 1 (by search), `PRINCIPLES.md` and `owner-words.yaml` (named records).

Run in a scratch copy: `go test ./tools/collect` -> `ok factory/tools/collect 0.081s` (baseline); a small program with the shipped secret table for F1 and F4; a scratch repository (git 2.43.0) for F2, F3, F10. Go 1.27.5.
Not run: Windows forms, CS2/CS3 tests (no code), the ratchets. Line numbers of tests are my estimates.
