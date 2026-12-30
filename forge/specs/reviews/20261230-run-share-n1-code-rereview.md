# Re-review: run_share.py, node N1 of row F33 (t-11762QAK)

Under review: `w/t-11754QAK` at aa120b11f, diff `e81f532cc..aa120b11f`, against the verdict 20261230-run-share-n1-code-review.md. Real sums are written [n]. Lines are those of aa120b11f.

run_share.py: fit_with_fixes -- no fault I made cuts a byte whose original is not on the branch; G1: `fetch` can hand out changed bytes; G2, G3: 44 lines on 8 pages, real readings called clean or ratios cut
test_run_share.py: fit_with_fixes -- sound, both mutants killed; G4: two rows hold real sums; the texts of G1 to G3 need the rows below
mechanisms.json: fit_with_fixes -- 445 is right today, 452 with these texts
PAGES.md: fit -- the line of `run_share.cut` names what the table's rows combine
KEEP, three new rows: fit -- read: `drive.py` holds a stop, `stage_tokens.py` no number of a run, `drill.py` bounds and counters

## The step that cannot be undone (F1, F2)

**Answer: no, in none of the worlds I ran.** A strip of 5 files (LF, CRLF, both, `.json`, `.jsonl`), a bare repository, one fault at the n-th call, for every n:

| place | faults | runs | cut without its original on the branch |
|---|---|---|---|
| each of 17 git calls | killed before it, killed after it, failed | 51 | 0 |
| each of 15 reads | killed, held by another program | 30 | 0 |
| each of 5 writes | killed before, killed after, refused | 15 | 0 |
| each of 5 replacements | killed, refused once | 10 | 0 |

After each fault the same command finished with exit 0, all 5 cut and all 5 originals on the branch by git's own ids. (5 more runs made `write_atomic` raise; it catches OSError itself, so that state cannot occur.) F1 also ran with seven attributes files of a person, among them `text=auto`, `eol=crlf` and an encoding: nothing lost. F2: a held file is named and left, exit 1, the other 4 are cut.
A kill inside a replacement leaves `<file>.<pid>.tmp` with the cut text, no sum: N3 looks at `git status` before its commit.

## Findings

**G1. The person's attributes still work on the way out.** Fix before merge; loses nothing. F1's text guards `add` only (run_share.py:330); `take` runs `reset --hard` without the guard. Home with `* text=auto`, a second computer or a clone thrown away: three LF files come out with CRLF, so `fetch` prints a folder whose bytes are not the person's, and the next `strip` sends each again under a second name (8 files on the branch in place of 5). With `* text eol=crlf` no `strip` ever passes: exit 3, nothing cut. After the text: 5 files, equal bytes, exit 0 in all seven worlds.

Replace in `measure/tools/run_share.py`:
````
    def stands(self, files):
````
with:
````
    def git(self, *args, **how):  # the person's attributes would change line ends, on the way in and on the way out
        return super().git("-c", "core.attributesFile=", *args, **how)

    def stands(self, files):
````

Replace in `measure/tools/run_share.py`:
````
        self.must("-c", "core.attributesFile=", "add", "-A", "-f")  # the person's attributes would change line ends
````
with:
````
        self.must("add", "-A", "-f")
````

**G2. Counts under a quoted key, and `in=N out=N`, pass as clean.** Fix before merge. `{'prompt': [n], 'completion': [n], 'cached': [n]}` on 11 lines of `20261229-gateway-real-service/result-1.txt` and `result-2.txt` (a real service); `in=[n] out=[n]` on 9 lines of `codex-probe-20261225/P12.txt`. Neither stands in the earlier hand list. The second text keeps the fraction of a clock time such as `01:02:03.456`, which these lines would lose.

Replace in `measure/tools/run_share.py`:
````
KEY = r"(?:[\w.]*(?:cost|usd|price|tokens|usage|peak_context)\w*|cache_read|cache_write(?:_1h)?|(?<=[\"'])(?:in|out))"
````
with:
````
KEY = r"(?:[\w.]*(?:cost|usd|price|tokens|usage|peak_context)\w*|cache_read|cache_write(?:_1h)?|(?<=[\"'])(?:in|out|input|output|prompt|completion|cached|reasoning)|(?<![\w.$-])(?:in|out)(?==\d))"
````

Replace in `measure/tools/run_share.py`:
````
DECIMAL = re.compile(r"(?<![\w.,])(?<![A-Za-z]-)(?<!wall_s[= ])(?<!\"wall_s\": )\d+[.,]\d{2,}(?![.,]?\d)(?!\s?(?:s\b|%|times\b|x\b|раз))")
````
with:
````
DECIMAL = re.compile(r"(?<![\w.,])(?<![A-Za-z]-)(?<!\d:)(?<!wall_s[= ])(?<!\"wall_s\": )\d+[.,]\d{2,}(?![.,]?\d)(?!\s?(?:s\b|%|times\b|x\b|раз))")
````

**G3. Three faults of the table rule.** Fix before merge.
(a) F3's exemption of ratios is undone by the two-decimals rule: `| [n] / [n] | **<ratio>** |` under `price, USD` and `ratio` loses the ratio on 5 lines of `20261225-traps-1/README.md`.
(b) Limit readings whose unit stands in the heading (`Codex windows after (5 h, weekly)`) stay: 16 lines of `20261226-cross-vendor-critic/README.md`, `20261227-other-vendor-free-request/README.md`, `main-codex-20261225/README.md`.
(c) A cell with `and` between its numbers stays whole: 3 lines of contexts in `20261225-story-thin-2/README.md`.

Replace in `measure/tools/run_share.py`:
````
    named = bool(cells and UNIT.search(cells[0][0]))
````
with:
````
    named = bool(cells and UNIT.search(cells[0][0]))
    ratios = []
````

Replace in `measure/tools/run_share.py`:
````
        if goes and not re.search(r"[^\W\d_]", re.sub(r"USD|EUR|" + NUM + SIZE, "", cell[0], flags=re.I)):
````
with:
````
        if RATIO.search(head) and not goes:
            ratios.append(cell.span())
        if LIMIT.search(head):
            got += [(cell.start() + m.start(1), cell.start() + m.end(1), "limit") for m in READINGS[0].finditer(cell[0])]
        if goes and not re.search(r"[^\W\d_]", re.sub(r"USD|EUR|\band\b|" + NUM + SIZE, "", cell[0], flags=re.I)):
````

Replace in `measure/tools/run_share.py`:
````
        got += [(*m.span(), "amount") for m in DECIMAL.finditer(line)]
````
with:
````
        got += [(*m.span(), "amount") for m in DECIMAL.finditer(line) if not any(a <= m.start() < b for a, b in ratios)]
````

**G4. The test file holds real sums.** Fix before the branch is pushed again. My predecessor's row, taken word for word, carries a cache count of `three-seeds/result.md`, a price of a free run and an amount of `memory-rule/1-after/answer.md`; KEEP then hides them, since `measure/tests` is "made-up numbers". The same two values stand in the committed verdict `forge/specs/reviews/20261230-run-share-n1-code-review.md`, fix F3's test text: change them there too, and in the main checkout's copy.

In `measure/tests/test_run_share.py`, the row `| run | cache read | times: price |`: write `1,234,567` for the count in the column `cache read` and `3.21` for the first amount after `price, USD`. In the row that begins `1.0 to 1.2 USD`: write `0,12` for the amount before `$`. The results in both rows do not change.

In `forge/project/mechanisms.json`, row `measure/tools/run_share.py`, `445 nonblank lines` becomes `452 nonblank lines`.

### Tests (expected from: spec sections 1 and 4)

With made-up numbers. On the branch's tool these give 4 failed, 20 passed, each on its own assertion; with the texts 24 passed in 5.5 s.

Replace in `measure/tests/test_run_share.py`:
````
    before, must = tree(root), run_share.Runs.must
````
with:
````
    before = tree(root)
````

Replace in `measure/tests/test_run_share.py`:
````
        m.setattr(run_share.Runs, "must", lambda clone, *a, **k: must(clone, *(a[2:] if a[0] == "-c" else a), **k))
````
with:
````
        m.setattr(run_share.Runs, "git", spend_share.Clone.git)
````

Replace in `measure/tests/test_run_share.py`:
````
    root, url, _ = world
    theirs(tmp_path, url,
````
with:
````
    root, url, setting = world
    theirs(tmp_path, url,
````

Replace in `measure/tests/test_run_share.py`:
````
    assert run(root, "fetch") == 0
````
with:
````
    spend_share.drop(os.path.join(os.path.dirname(setting), "runs"))  # a new computer: every file comes from the branch
    assert run(root, "fetch") == 0
````

Replace in `measure/tests/test_run_share.py`:
````
    ("measure/a.jsonl", '{"note": "cost 3 USD", "reason": "2 tokens", "cache_read": 5}', None, 2),
````
with:
````
    ("measure/a.md", "| price, USD | ratio | context | 5 h, weekly |\n|---|---|---|---|\n| 3.21 | 1.23 | 7K and 9K | 11 %, 12 % |",
     "| price, USD | ratio | context | 5 h, weekly |\n|---|---|---|---|\n| [private] | 1.23 | [private] and [private] | [private] %, [private] % |", 0),
    ("measure/a.txt", "01:02:03.456 in=1234 out=5 {'prompt': 4321}", "01:02:03.456 in=[private] out=[private] {'prompt': [private]}", 0),
    ("measure/a.jsonl", '{"note": "cost 3 USD", "reason": "2 tokens", "cache_read": 5}', None, 2),
````

## The new grammar on the real tree

8,802 tracked files, both commits, in memory. 210 lines differ on 57 files; I read all of them, over 150 being lines only the new form cuts.
- Cut and no sum of a run: seconds and turns in a cell shared with a price (`road/notes.md`:103-105, `story-thin/README.md`:87), ratios in a row named by its unit (`story-thin-5/README.md`:84, `memory-recall-hard/result.md`:32-33), one ratio, one date. No code change; list B.
- A second pass changes nothing, on every file, before and after my texts.
- JSON: no `.json` or `.jsonl` is named and left. I listed every numeric key that stays: wall, turns, exits, ports, counts; no money, no tokens. 28 strings stay in `reason`, all a task's caps or a task's made-up numbers.
- Named and left: 2 files, `20261227-story-walk-price/price.py` and `main-codex-terra-20261225/pause_at_bare_end.py`. By hand.
- N3's independent command: 338 files before, 78 after, none with a sum but `price.py`. It cannot give the 0 of N3's DoD: code with key names, `"harness_cost": "unmeasured: ..."`, stops, `[private]` after a key. The DoD should read: every remaining hit is one of these four.

## What the pages still need from a hand (for N3, with the texts above applied)

All paths under `measure/runs/`. Found by two searches of mine over the cut text; a sum with no word and no decimals can still escape them, so step 3's reading stays.

**A. Real sums still there: cut or turn into a ratio**
- `20261217-n7-entry/notes.md`:46
- `20261219-onboarding/notes.md`:56, 57, 93, 94
- `20261220-resume-usage/README.md`:28, 29
- `20261223-emergency-stop/notes.md`:54; `20261223-emergency-stop/walk_pages.out`
- `20261223-memory-recall-hard/3-A-1/answer.md`:10-14, 17, 18 and its copy `judge/q3-Y.md`, same lines
- `20261223-memory-recall-hard/3-B-1/answer.md`:8 to the table's end, 18, 19 and its copy `judge/q3-X.md`, same lines
- `20261223-memory-rule/1-after/answer.md`:20
- `20261223-release-1.2.0/README.md`:7
- `20261225-statement-lesson/README.md`:37
- `20261225-story-thin-2/README.md`:75-81, 116; `20261225-story-thin-2/result-ru.md`:38
- `20261226-story-thin-3/README.md`:81-88
- `20261226-cross-vendor-critic/README.md`:172, 173, 204 (window readings)
- `20261227-other-vendor-free-request/README.md`:63-66 (window readings)
- `20261227-story-walk-price/`: `README.md`:30, 34; `price.txt` whole; `turns.txt` whole; `price.py`
- `20261228-story-thin-4/README.md`:19 (the bar in the heading), 26
- `20261228-story-thin-5/README.md`:19 (the bar); `20261228-story-thin-5/checks.txt`:27 (the bar)
- `20261229-live-check/cost.txt`:1, 2 (two bars: cut if computed from a price)
- `forge-roles/main-20261225/result.md`:18
- `forge-roles/main-claude-bare-20261226/README.md`:29
- `forge-roles/main-savant-20261225/README.md`:12; `forge-roles/main-savant-20261225/pay_guard.log`:2-26
- `forge-roles/main-codex-20261225/README.md`:44 (points of a window)
- `forge-roles/main-codex-terra-20261225/README.md`:18 (points); `pause_at_bare_end.py` beside it
- `forge-roles/main-codex-sol-20261226/gpt-6.2-sol.driver.log`:31; `run_exam.py`:111 beside it
- `forge-roles/codex-probe-20261225/`: `P5-live.txt`:34, 43, 58, 67, 82, 91, 106, 115; `P11.txt`:13, 14; `P12.txt`:185; `answers.md`:162
- `phase4/free-path/one-road-walk/result.md`:55
- `phase4/free-path/two-roads/result.md`:16
- `phase4/free-path/selfcheck/result.md`:34
- `phase4/free-path/road/notes.md`:83, 277 (a bar inside backticks shifts the columns)

**B. Cut though no sum: restore from the private copy**
- dates, written with their year: `20261217-n7-entry/notes.md`:46, 48; `20261223-memory-recall-hard/`: `1-B-1/answer.md`:15, `2-A-1/answer.md`:39, `2-B-1/answer.md`:23, `6-A-1/answer.md`:31, `judge/q1-X.md`:15, `judge/q2-X.md`:39, `judge/q2-Y.md`:23, `judge/q6-Y.md`:31; `forge-roles/main-codex-sol-20261226/README.md`:23; `phase4/free-path/road/notes.md`:248
- a count of code lines: `20261222-memory-recall/judge/`: `records-q1.txt`:45, `records-q3.txt`:43, `records-q4.txt`:9 and 43, `records-q5.txt`:73, `records-q7.txt`:43; a count of bytes: `20261227-story-walk-price/README.md`:31
- ratios, written with `times`: `phase4/free-path/three-seeds/result.md`:25; `phase4/free-path/unfamiliar/result.md`:24; `phase4/free-path/road/notes.md`:179, 190; `20261228-story-thin-5/README.md`:84; `20261223-memory-recall-hard/result.md`:32, 33
- seconds and turns: `20261225-story-thin/README.md`:87; `phase4/free-path/road/notes.md`:103-105
- a shop price: `20261228-story-thin-5/README.md`:63; public list prices: `forge-roles/all-20261222/result.md`:20

A restored number stays only when its line holds no amount any more; run `check` after each page.

**C.** Every table column that became all `[private]`, and every sentence that compared two sums: step 3 of N3 as written.

## Seam and class notes

Surface: the read-back, and the place of a number's unit. Walked: unit before, after, in a key, in the heading, in the row's first cell, in the table's title (list A); quoted and bare keys; `and`, `to`, `/`, `,` between numbers; clock times; a bar inside a cell.
class completeness: git faults, held files, kills, attributes in and out walked; `spend_share.Clone` and `talk_share` run `reset` the same way, but nothing is cut after them.

- Fit to the spec (Q1), silent points (Q2): fit; every fault leaves the bytes
- Seams (Q3): fit, additive
- Class (Q4): G1 is the other half of F1, G3 (a) of F3
- Tests (Q5): fit_with_fixes; no duplicate row, 5 to 9 s of 10
- Duplication (Q6): none to merge. `attributesFile`, `hash-object`, `blob %d` over forge/tools, forge/hooks, measure/tools: forge_build.py:339 has the same one-line blob id inside a longer function, product_docs.py:631 the same guard in its own git call
- Code quality (Q7): fit; `spans` stays under 30 lines and 3 levels
- Hygiene (Q8): CRLF kept in the runs
- Ratchets (Q9): no raised row in the diff; the CI run was not attached, not judged
- Architecture, VARIETY (Q10): fit; an unknown is named and left
- Roles and code (Q11), one road (Q12): fit; a measuring tool of this repository
- Factory node: n/a -- no factory file
- otherwise: tried an attributes file with an encoding (bytes equal), a quoted key (passed, G2), a heading with the unit of a limit (passed, G3), a held file (named)

replacement texts: G1 to G4 and the tests re-read and run together. Inputs traced: a plain line, a clock time, a quoted key, a price column, a ratio column, a windows column, a cell with `and`, seven attributes files, a fresh clone, the whole tree.

## Trail

Read: the dispatch, spec sections 1 and 4 to 6, the first verdict, the diff, `run_share.py`, its test, `spend_share.Clone`, `rounds`, `memory.write_atomic`, `journal.git_rc`. Not opened: `~/.forge`; no real remote; the worktree prints nothing in `git status --porcelain` at the end.
The worktree may not be written, so tests and probes ran in a clone of aa120b11f in my scratch folder, `run_share.py` byte-equal, status clean.
Control: `22 passed in 8.25s`.
probe: `not clone.stands(files) or` dropped from `deliver` -- outcome: killed (test_no_byte_is_cut_unless_the_private_copy_stands)
probe: `and not RATIO.search(head)` dropped from `spans` -- outcome: killed (test_cut)
probe: one call refused by the runner for a wrong test name -- outcome: invalid
