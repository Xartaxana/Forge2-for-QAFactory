# Code and page review of node N5 (t-11190JZI, diff e577093c..56e211be)

node N5, 56e211be: fit_with_fixes -- the command does what the spec orders and no relative link got past it in 6000 random notes read by pandoc; five findings, none blocks.

## Findings

**F1. `factory/docs/install.md`, "Removing the factory", first and third item; does not block, fix before merge.** The list of what goes with the folder leaves out bug reports. `factory/craft/bug.md` ("Form and place"): "The default place is where the work keeps its results (on a flow, the story record)"; `factory/data/assignments.yaml`, the plan's `outputs`: "empty when all stays under .light-factory/". Failure: a person whose project names no place for bugs reads "answers and evidence", deletes the folder and loses the bug reports; the overview's table does not name them either. Second, the person has to find the entry lines in a file of their own, and the page does not say how; every printed entry line ends with `(light-factory entry)` (run: both commands, Claude Code; `qa-factory`, Codex). Fix:

```markdown
- the folder `.light-factory/` of your project. The answers and evidence saved in the records of your requests go with it, and so do bug reports for which nobody named another place; [the overview](../README.md#what-it-stores-in-your-project-and-where) says what else it holds;
- each command file placed outside that folder, such as `.claude/skills/<name>/SKILL.md` for Claude Code;
- each entry line added to the instructions file of your host; it ends with `(light-factory entry)`.
```

**F2. `forge/specs/20261222-first-release-notes.md`, step 7; does not block, fix before merge.** "each link `package/docs/...` written as ..." covers only `docs/`. The command also accepts `[start](package/START.md)` and `[craft](package/craft)` in the notes (run: written, exit 0). Copied by the letter of step 7 into the release text, both stay relative on a page with another address. The spec has the same words. Fix: "each link `package/...` written as `https://github.com/Xartaxana/AIQAFactory/blob/v<version>/package/...`".

**F3. `forge/tools/product_docs.py`, `LINK`; does not block, fix before merge.** The comment says "every form that is refused", and spec section 7 says a link in a diagram is resolved or refused. Two Mermaid forms pass unchanged, exit 0: `link A "docs/nowhere.md" "tip"` (class diagram) and `link A: Page @ docs/nowhere.md` / `links A: {...}` (sequence diagram). Whether GitHub makes them live is not measured; the four diagrams of today are flowcharts and hold none. The Lead may instead narrow the claim in the comment and the spec. The pattern is in the block under F4.

**F4. Same line, `(?-i:https?://|mailto:)`; does not block, avoidable code.** The case-sensitive `re.match` in `relink` already decides the scheme. Without the inline flag 200,000 random targets with `HTTPS://`, `Http://`, `MAILTO:` give the same result, 0 different, 36,801 accepted. My mutant that removes the flag survives for this reason: it is equivalent, not a hole in the tests. The comment's sentence on the lower case stays true. F3 and F4 together:

```python
LINK = re.compile(r"""\]\((?:((?:https?://|mailto:)[^\s()<>\\]+|[^\s()<>\\%&?]+)\))?|\]:|\b(?:href|src|srcset)\s*=|\bclick[ \t]+\S+[ \t]+(?:href[ \t]+)?["']|^[ \t]*links?[ \t][^\n"'@{]*["'@{]""", re.I | re.M)
```

**F5. `write_new`; does not block, fix before merge.** The text is encoded after the file is opened, against section 2 ("Everything is computed before the file is opened"). Input: a lone surrogate in `release.start` (JSON `"\ud800"`) -> traceback `UnicodeEncodeError` and an empty `README.md` left behind; the next run says `exists`. Unlikely input, one line: `raw = text.encode("utf-8")` before `try`, then `handle.write(raw)`. The traceback stays, the empty file does not.

## Each new sentence

`factory/README.md`
- "It is meant for fairly large projects": fit -- W-696IMT as the spec quotes it; the record itself not opened.
- "In our measured runs ... several times ...; 18 lines of code, about 30 to 40 times": fit -- 2.97 in `traps-1/README.md`, 4.5 to 6.2 in `two-roads/result.md`; 32, 38, 42 and "18 lines of code" in `release-walk/result.md`. The `story-thin` numbers not reopened.
- "For something small, ask your agent directly": fit -- follows from it.

`factory/docs/install.md`
- "No command does this. Delete by hand:": fit -- the usage block has no such command.
- "the folder ... go with it; the overview says what else": fit_with_fixes -- F1; the anchor exists.
- "each command file placed outside that folder": fit -- both files, by run; the default form goes with the folder.
- "each entry line": fit_with_fixes -- F1.
- "What your requests made elsewhere ... stays": fit -- true.
- "It has no command to uninstall; what to delete is above": fit.

`release.start`
- 1, clone line and "The factory is the folder `package/`": fit -- walked on a local tag; the public address was not opened.
- 2, the path and `factory.exe`: fit -- `forge/factory-build.json`.
- 2, "This release holds ...; `darwin` is macOS": fit -- the six folders of the package read.
- 2, "no publisher's signature": fit -- no signing step in `release.yml`.
- 2, "We have run the Windows and Linux ones for `amd64`; the others ... not run": fit -- now carried by a log: CI run 52129572745 prints `ok build: windows-amd64` and `ok build: linux-amd64`, each with `install smoke green`; the tool takes the pair from the host and runs that program. `release.yml` also runs the release's own `linux-amd64/factory`. No macOS or arm64 runner in `.github` or `ci-jobs.json`.
- 3, the digest from the release text against `digest.txt`: fit -- step 7 puts it there.
- 4, install, update, remove on the page: fit -- all three sections stand there, and so does the anchor.
- 5, `START.md` in the project too: fit -- the installer's print names that path.
- "What version {version} changes": fit.

`20261222-first-release-notes.md`
- opening sentence, steps 5 and 6: fit -- walked below.
- step 7: fit_with_fixes -- F2.

## The named edges

- **Refusals and section 7, by a run:** each refusal of section 2 exits 2 with its text and no file. Section 7 as written: `./docs/a.md` and `../package/docs/a.md` normalised; `../RULES.md`, another package name, a second pair, a rule or title in a fence refused; CRLF and lone CR give the same bytes as LF.
- **A link form that passes silently:** 19,632 random notes, 11,227 refused, 6000 accepted and read by pandoc: 1929 links, 0 escapes. Control with `]:` removed from the pattern: 14 escapes. By hand: only F3. `poster=`, `cite=`, `action=` also pass; they make no link a reader clicks.
- **The publisher's state:** 0 leaks in the fuzz. No rule, `<hr>`, em dashes, a rule indented by four, a second rule: refused. Two limits no code can see: state written above the rule is taken as notes; with `***` as the only rule, the notes below it are dropped with exit 0. Step 6's "read the result once, whole" is the guard.
- **Removal, literally, in a scratch project** (install, both commands placed, onboarding started, words, dashboard, pack): afterwards `git status` is empty and `CLAUDE.md` is byte for byte the old one; two empty folders `.claude/skills/qa-*` stay. Lost: everything under `.light-factory/` (F1).
- **The seven steps.** 1 to 4: not run (they start a workflow); the headSha command of step 5 answers 056748d1 for the 1.3.0 release run, the same as "built from" in its notes. 5: the log command gives 71 commits, 3 with a `docs:` line. 6: written, 16 links by pandoc, 0 broken, the state absent. 7: put into a scratch repository, tagged, cloned fresh: digest f597ea20... equal, README bytes equal. Found: F2.
- **A test row green with its line broken:** two of my three mutants killed, the third equivalent (F4). No row holds an upper-case scheme; none is needed, since such an address is absolute either way.
- **Code or tests that could go:** the flag of F4. `relink(head, ...)` does nothing with today's title pattern; it stays right, because the pattern is a data row and may be unanchored. No test row to cut.
- **Windows:** not run. By reading: names come from the listing with `/`, folders are compared through `normcase`, `xb` makes no CR. A page renamed only by case: refused (run, `Collect.md`). The package folder's own name is taken as typed, not as listed: `PACKAGE` typed is refused by `start`; `package` typed over a folder `Package` would pass, but the release run makes the name `package`.

## Verdict lines

- Q1 spec: fit -- the lower-case scheme is named by the builder, and is the safe direction.
- Q2 silent points: fit -- the title goes through `relink`, blank lines with spaces above the overview's title are skipped; both unnamed, both safe.
- Q3 seams: fit -- the other four commands untouched, `run` gets one name and one loop.
- Q4 class: fit_with_fixes -- axis one road walked: overview, notes, release text (F2), package page; link forms (F3).
- Q5 tests: fit -- 72 added lines against 94; expected values from the spec; no duplicate row; the 22 reds against the old tool are a missing command, not an import; `65 passed`.
- Q6 DUPLICATION AND CONSISTENCY: none found: grep for a link pattern over `forge/tools`, `measure/tools`, `factory` finds no second link reader (the one hit is a path pattern in `dashboard/factory.go`); `"xb"` also in `other_vendor.py`, one line for another purpose. Readers and refusals reused.
- Q7 CODE QUALITY: fit_with_fixes -- F4, F5; every function under 25 lines, nesting 2.
- Q8 CRLF: fit -- no CR in the two pages.
- Q9 ratchets: fit -- no row raised in the diff; the costs 714 and 82 in `mechanisms.json` reproduced.
- Q10 architecture, VARIETY: fit -- an unknown form, placeholder or version is a refusal that names its line; no stage of a request is touched.
- Q11 judgment in code: fit -- links and shape only.
- Q12 one road: fit -- name, address and title pattern are data; no exclusion stays.
- factory node: fit -- `project differs`, `free agent` and the harness answer stand in the spec; checked with Claude Code and the default form.
- otherwise: fit_with_fixes -- tried: link form (F3), scheme `ftp:`, `file:`, `HTTPS:` refused, `{verison}` refused, `2.0-rc1` refused, no system folder refused.
- class completeness: link forms, address schemes, rule forms, line ends, letter case, output states walked.
- `similar:` and `friction:`: neither line is in the brief or the commit.

Before the merge: the CI run found (52129572745, success) is on e577093c; I found none on 56e211be.

replacement texts: F1, F2, F3 with F4, F5 re-read; not re-read: none. F3, F4 and F5 applied on a copy: 65 passed; class, sequence and `click` forms refused; a plain link, an address with `?` and `&`, `<mailto:>`, the prose `A link to "this"` written; the 14 texts hold 39 links, none refused; the README of the walk came out with the same bytes.

## Probes

`mutate_once.py --root` on a clean clone of 56e211be, control `65 passed` first, status empty after:
1. `full not in names` made case-blind: `outcome: killed` (`[a](package/Docs/a.md)`)
2. `(?-i:` removed: `outcome: survived`, equivalent (F4)
3. `len(ends) != 1` -> `not ends`: `outcome: killed` (`two rules`)

## Trail

Read whole: the diff, the spec, its review, `install.md`, the publishing steps, the built README. In part: `product_docs.py` (helpers, new code), `ratchets.py`, `RULES.md`, `TESTING.md`, `START.md`, `release.yml`, `ci-jobs.json`, `install_smoke.py`, `bug.md`, `assignments.yaml`, `free-request.md`, the 1.1.0 to 1.3.0 notes, the three `measure/runs` files named above.

Runs, scratch `/tmp/claude-0/s/594797086082/scratchpad/t-11190JZI-1`: `edges.py`, `more.py` (refusals and forms), `fuzz.py` (`escapes 0`; control `escapes 14`), `eq.py` (`differ 0 accepted 36801`), `s2.py` (replacement), `lk.py` (`16 links bad []`), `proj` (install and removal), `art`, `relrepo`, `fresh` (steps 6 and 7), `ci.log`. Last run in the worktree: `65 passed in 0.93s`; its status is empty.
