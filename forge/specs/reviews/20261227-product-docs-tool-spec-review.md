# Plan gate: the product documentation tool spec (t-11136OFO, critic, 27.12.2026)

Reviewed: `forge/specs/20261227-product-docs-tool-spec.md` at 27046eac, before any code. I built a scratch prototype of N1 from
sections 3 to 5 and ran it on this tree, on small trees of my own and, in a scratch clone, under the ratchets. "Run" below means that prototype.

## Verdict

- spec, node N1: blocker -- F1 to F6; each is a few lines of the spec, the design stands
- spec, node N2: blocker -- F7; F8 is a trap for the builder
- failure_class: spec
- Q1 fit to the goal: fit_with_fixes -- F7 departs from success number 4; F17
- Q2 silent points: blocker -- F1, F13
- Q3 seams: fit -- additive rows; `test_ratchets.py` two local edits
- Q4 class completeness: fit_with_fixes -- line below
- Q5 test table: fit_with_fixes -- N1 80 test lines against 216 code lines, N2 52 against 110, branch 132 against 326 (the spec's estimates; the branch adds no code or test over main yet); F16
- Q6 duplication: fit -- reuses `ratchets.files_of`, `text_file`, `read_json`, `guarded`, `dispatch.hit`; `factory_build.py` runs the same program for another action
- Q7 quality: fit_with_fixes -- F11
- Q9 ratchet raises: none -- no ceiling or baseline row grows
- Q10 architecture, VARIETY: blocker -- F1, F2: an unknown value passes quietly. No factory invariant is touched
- Q11 role's judgment in code: fit -- code counts and compares; truth of a sentence stays with a role
- Q12 one road: fit -- product facts stand in data rows only; the prototype holds the word "factory" 0 times
- factory node: fit -- nothing in `factory/` changes, no harness is named or needed
- otherwise: blocker -- cases tried: a `from` word misspelt under a mark (F1); a role's list line with another bullet (F2); a usage form with a digit (F9); a `docs:` line naming two pages (F7); a record's document outside `match` (F17); a second kind still empty when `built` turns true (loud, exit 2, right)
- premises re-run: the 24 items and nine lines reproduce; the two pinned tests partly (k8)
- probe: none -- a plan gate, no code under review
- replacement texts: F9's pattern re-read and run (the real nine lines: the same 24 items; three adversarial lines right); not re-read: none

## Findings that block

**F1. A quiet mark hides a broken definition. Sections 5.2, 7, 8.** 5.2 turns any caught `Refuse` into `nothing yet`, exit 0, when `nothing_yet` is true or
`built` is false. Sections 7 and 8 promise exit 2 for a pattern that does not compile and for an unknown `from`. Input: `"from": "comand"`, `built` false. Run: `s: nothing yet (from comand: ...)`, exit 0.
Input: a list with two items, pattern `^- (.+`, mark on. Run: exit 0; the stale-mark finding can never fire, so the kind stays hidden for good.
Fix: split the refusals. A definition fault (missing key, unknown `from`, bad pattern or group count, a path `item` does not match) is exit 2 under any mark;
only "no list" (file absent, program not started or no known line, list empty) is quiet. Add the test row.

**F2. A line the pattern does not know is dropped without a word. Sections 5.1, 8.** Input: a role's list `- Orders`, `* Refunds`, `1. Stock`. Run: `screens: 1 items`,
`named 1 of 1`, exit 0: 100 % with two screens unseen. The same holds for a tenth usage line in another form. For `files` the spec refuses an unmatched path, so
the two roads disagree. A missed item is the spec's own "bad error", and section 5.1 checks it only on the first run.
Fix: `inventory` and `complete` print, per kind, the number of nonblank lines not read as items, and `inventory` shows them; no exit change, since headings and toolchain noise are lawful.

**F3. The CI row judges nothing, its texts say it does, and nobody owns the change. Sections 3.2, 5.3, 5.5, 5.6, 12 Q2.** With no `page` key and no page, `blocks` starts no program (5.3).
Run on this tree: six `not placed yet`, `0 compared`, exit 0. Yet 5.5 says "The real program is started by the CI row, not by a test", and the `cost` and `protects` of `ci:product-docs` say the same.
A broken `line` pattern would stay green. After A's pages land, a deleted block is still `not placed yet`, exit 0, until "the commit that lands after A's pages" adds `page`; that commit has no card, id or owner.
Fix: (1) name the node and owner of the `page` line and of the `code.map` file name; (2) either let the CI row run `inventory` before `blocks` (the `rates` row joins two commands the same way; R7 is the Lead's to widen), or correct the three texts.

**F4. The detectors name something that does not exist. Section 5.6.** All three `detector` answers cite a reading whose "calibration row is phase 3 ..., not written yet". COORDINATOR (Cost of a mechanism) asks where the detector is registered;
an unregistered one is a wish. `size_ratchet.py::answered` tests only the first word, so it counts them: 98 of 146 became 101 of 149 in the run.
Fix: name what exists, as `forge/tools/install_smoke.py` does. Tool: `forge/tests/test_product_docs.py` under the `tests` job. Data file: its data-joint test and exit 2 of the job. CI row: `test_ratchets.py::test_ci_real_list_local_false_set`, which goes red when the row is dropped.
The scout's reading may stay as a second sentence, marked as planned.

**F5. 300 does not hold for N1 either. Sections 5.7 row 6, 9.** The prototype of N1's tool, written from the spec at up to 151 columns, is 258 nonblank lines against 216 estimated, before the split F11 forces.
With the 80 test lines that is about 340. `install_smoke.py` is 110 lines with 104 of tests. Row 6 then stops the builder by design and costs a round.
Fix: settle the limit before dispatch (the Architect's word, about 350), or name now what leaves N1.

**F6. N2 cannot be "dropped whole". Header, sections 3.2, 5.3, 6, 12 Q1.** N1 ships four table blocks, `texts.records` and `code` in the data file, and N2 does not own that file. If N2 is refused, those rows stay with no reader.
Before N2, a page that holds `<!-- generated: stages -->` gives `table blocks are not built yet`, exit 2: session A's page turns CI red with no fix on that page.
Fix: move these rows to N2 and add the data file to its `owns`; until then such a block is `no such block`. Say that N1 and N2 merge together, or that A places no table block before N2.

**F7. A named page left untouched can count as good (N2). Section 6.3.** The goal: `docs: <page>` without an edit of that page is a miss. Three inputs pass:
- `docs: p.md, q.md -- both`, only `p.md` edited: DOCS reads the one word `p.md,`, which names no page; good by the page edit. The same with a semicolon.
- a page in backticks or as a Markdown link names nothing.
- `docs: p.md -- x` plus `docs: none -- tests only`, `p.md` untouched: NONE wins.

Fix: read every page name on the line up to its dash, stripped of surrounding punctuation; test "a named page is untouched" first, then `none`. Add one table row.

## Findings that do not block (fix in the same round)

- **F8. Section 6.3, the log form.** In a scratch repository the record is `\x01<sha>\x02<body>\x03`, NUL, newline, first name, NUL. The first name carries a leading newline, so a commit with one file matches no root and leaves the denominator. State that it is stripped.
- **F9. Section 3.2, `sub`.** `([a-z_]+)` cuts at a digit, dash or capital: `db up-all | db up-one` gives one item `db up`, because repeats are lost; `db v2 | v3` gives `db v`. A missed item, with no bare name to show it. Use `([A-Za-z_][\w-]*)` and correct the sentence. Forms such as `db --dry add` or `[add | rm]` still lose `add`; name them.
- **F10. Section 5.4 and `named`.** "Where does the factory stop and ask the person?" is one of this file's own overview questions; as a page heading it counts `stop` as described. Also "the factory install step". Fix: ask for the command in a code span or after a path. Too low, and visible: `<factory> free status`, `factory knowledge add | list`, `factory.exe free start`. State both directions.
- **F11. Sections 5.3, 9.** `blocks` as one function: the CRAP ratchet says `complexity 26 (limit 20)`. List it as two or three functions.
- **F12. Section 4, optional keys.** `need` covers required keys only. `"timeout_s": "300"` and `"named": 5` end in a traceback, whose exit code 1 reads as a finding; `"elsewhere": "one"` prints a line per letter. Give `need` a default form.
- **F13. Section 5.3, blocks and marks.** `built` false, a block with a `page`, program absent: exit 2 before anything is built (run). Nothing says what a block of a quiet kind does. Fix: build the wanted text only for a block that stands on a page.
- **F14. Section 7, timeout.** On POSIX the refusal comes at once (run: 1.0 s with a live grandchild). On Windows `subprocess.run` waits after the kill until the pipes close, so a hung grandchild of `go run` hangs the tool, not exit 2. Write the output to a temporary file, or state the limit.
- **F15. Section 5.3, `split`.** A block shown as an example inside a longer fence is overwritten by `--write`. A foreign comment `<!-- generated by ... -->` is exit 1 with no way out. Decide both; skipping fenced lines outside a block settles the first.
- **F16. Section 5.5.** Add rows for F1 and F2, and one for `--write` leaving a page with a bad mark alone. Cut first if over budget: "the data file lacks `kinds`", then "an unknown `from`" (F1's row covers it).
- **F17. Section 12 and records.** The goal says "Предел кода", not an estimate, so Q1's sentence is wrong; the total needs the Architect's word before the merge. Q8 leaves out a document the goal includes; print it as an `elsewhere` line, so it is not silently missing. Documents of live records outside `match` (12 of 28 today) vanish: print their number.
- **F18. Section 5.2, message.** In S1 the kind has no mark; `built` is false. "kind::screens marked as nothing yet" sends the reader to a key that is not there. Name which of the two is set.

## Answers

- **k1.** Carried: inventory by kind, the two marks, a role's list with a place, blocks with CI, completeness per kind, unmapped paths, pairs outside the data file, neutral question defaults, dry run (S0, S1, S2 answer as section 10 says). Contradictions: F7, F17. Weak: F1, F2, F3. README assembly is rightly another node.
- **k2.** Section 7: rows "marked nothing yet" and "a pattern that does not compile" contradict each other (F1); "grandchild" is wrong on Windows (F14); the others are right. Section 8: "form of a usage line" is wrong (F2), "`docs:` line" is wrong (F7), "a live text" and records F17; the others are right. Unnamed inputs: marked kind with a broken command, exit 0 with the reason, right; `built` false with one kind holding and one empty, exit 1 and both printed, right; two blocks of one name, each compared, right; block in a fence, F15; CRLF and no newline at the end, bytes kept, right; `kinds` as a list, exit 2 naming the key, right.
- **k3.** 24 is right: the binary's nine lines equal the saved file, and nine table entries with the tools' own argument checks give the same 24. A bar inside brackets or parentheses followed by a space gives a wrong extra item (allowed), but `[add | rm]` also loses `add`; a tab after the bar loses the next form; a leading option loses its form. The direction is not kept for these (F9).
- **k4.** F10. The direction is stated, with one example.
- **k5.** Not as written: F7. The range by first parent works: a commit written before the date and merged after it is counted. `ratchets.ci.DEFAULT_REF` and `commit_of(ref, root=None)` exist; pass `root`.
- **k6.** All three count as answered, and should not: F4. The axis block is right: one line per axis per mechanism.
- **k7.** N1 no (F5). N2 is believable, with no slack after F7. Rows follow `forge/TESTING.md`, strongest first, none per finding; changes in F16.
- **k8.** Yes for the listed readers. Only `test_ci_real_list_local_false_set` turns red (1 failed, 251 passed). `test_ci_real_list_setup` stays green without the edit; keep the edit, but correct 5.6 and section 11. In the clone, size, refs, lint, clone, suppress, vulture, universality, rule_cuts and `ci.py check` exit 0; crap exits 1 (F11).
- **k9.** Q2 (b): green, not meaningful until a page holds the block (F3). When A lands: another block name or a block with no fence is exit 1 (loud; `--write` cures the second), a table block exit 2 (F6). Whichever branch merges second must run `blocks` on the merged tree. Q8 (a) contradicts the goal and says so. W-753EVD was said about another plan, and sets no 300. Q3 to Q7: no contradiction.
- **k10.** Left to a guess: `--root` and `--data` stand after the subcommand in section 10, and a plain top-level parser refuses that; whether "kinds not judged" includes quiet kinds; whether `written` also prints `same`, and what `<m> different` counts after `--write`; the kind names in `need`'s message; the row "page named, `built` false, block absent". Windows: `files_of` gives forward slashes; `--write` must write bytes, or CRLF doubles; F14; a product command that is a `.cmd` script is not found without a shell (exit 2, loud; not run). Whether `go run` works on the owner's computer was not checked.

## Class completeness

class completeness: walked axis 1 (`factory_build.py`, same program, another action; the CI and mechanism rows against `install-smoke` and `factory-build`); quiet marks across all three `from` words and blocks; unread lines across `command`, `files`, `role`; name forms across digit, dash, case, bracket, tab; `docs:` across several pages, quoting and two lines; optional keys. Not walked: `words` and table cells beyond reading.

## Trail

- Read whole: the spec, the goal, the re-review, both recon digests, the usage file, `forge/TESTING.md`, `forge/ci-jobs.json`, `forge/siblings.md`, `factory/cmd/factory/main.go`, `.github/workflows/ci.yml`. In part: the first review (headings, F1, F7), `ratchets.py`, `size_ratchet.py`, `ci.py`, `dispatch.py::hit`, `worklist.py`, `test_ratchets.py` (real-list tests), `COORDINATOR.md` (Cost of a mechanism), `mechanisms.json` (eight rows), `free.go`, `cli.go`, `commands.go`, `collect.go`.
- Run, scratch `t-11136OFO-1`: `product_docs.py inventory`: `commands: 24 items`, `tables: 8 items`, `profiles: 2 items`; `blocks`: `0 compared, 0 different`; `complete`: `named 0 of 34`. Edge scripts `edge.py`, `edge2.py`; `g.sh` (git log); `hang.py`; `sim.sh` (clone, ratchets, `test_ratchets.py`).
- `words.py show` D-57HOU, W-753EVD, W-856DJU, W-857DJU.
- Negative, names free: `git grep -il "product[-_]docs"` over `*.py`, `forge/*.json`, `.github`, `.claude`, `factory`: 0; control `install[-_]smoke`, same form: 4 files.
- Negative, A's pages: no fetched `origin` branch holds `factory/README.md` or `factory/docs/` (`git ls-tree`, after a fetch in the scratch clone); control, `factory/START.md` and `factory/craft/` in the same form: 17 of 18 branches.
- base dcb4e5b5 is origin/main: yes.
- 12 of 28 documents outside `match`: counted over `forge/worklist.yaml`, live records.
- Not done: N2 was not prototyped beyond its two patterns and the log form; nothing ran on Windows.
