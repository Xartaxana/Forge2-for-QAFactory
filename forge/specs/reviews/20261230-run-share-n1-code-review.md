# Code review: run_share.py, node N1 of row F33 (t-11757QAK)

Under review: `w/t-11754QAK` at e81f532cc, diff `dbae8cded..e81f532cc`. Spec: `forge/specs/20261230-exam-prices-private-spec.md`. Real sums are written [n].

run_share.py: blocker -- F1: the read-back does not look at the branch, so a changed private copy passes and the public bytes are cut; F3: `check` calls real token counts and prices clean on about 37 pages
test_run_share.py: fit_with_fixes -- the rows are sound; the five places of F1 to F5 have none (texts below)
conftest.py: fit -- every test of `measure/` gets an empty home; the run tool found its setting under it
mechanisms.json: fit_with_fixes -- F8, the line count is wrong
failure_class: spec (F3: most missed forms are absent from section 4 too) and capability (F1, F2)

All fixes below were applied together to a copy in memory and run on the real tree and on the tests; no byte of the branch was changed.

## Findings

**F1. The read-back compares this tool's own files, not what the repository holds.** Blocks (I1, the irreversible step). `deliver`, function `work`: after the push `take()` runs `reset --hard` to the commit just made; git sees nothing changed and rewrites no file, and `place` then reads the very files `send` wrote. Reproduced: a home folder with `.config/git/attributes` holding `* text=auto` (the clone's `GIT_CONFIG_GLOBAL` does not switch that file off), a page with CRLF, `strip`: exit 0, the public page is cut, the private blob has lost its CRLF. That file is absent on the owner's computer today, so nothing is lost yet. The fix compares git's own blob ids of the fetched commit and keeps the person's attributes out of `add`. After it: the same world, the blob equals the bytes sent.

Replace in `measure/tools/run_share.py`:
````
    def send(self, files, _):
````
with:
````
    def stands(self, files):
        """Whether the branch just fetched holds every file's bytes, by git's own ids: the folder only shows what was written here."""
        held = {one.split()[2] for one in self.must("ls-tree", "-r", "-z", "FETCH_HEAD")[1].split("\0") if one}
        return all(hashlib.sha1(b"blob %d\0" % len(data) + data).hexdigest() in held for data in files.values())

    def send(self, files, _):
````

Replace in `measure/tools/run_share.py`:
````
        if not clone.take() or not all(clone.place(rel, data)[1] for rel, data in files.items()):
````
with:
````
        if not clone.take() or not clone.stands(files) or not all(clone.place(rel, data)[1] for rel, data in files.items()):
````

Replace in `measure/tools/run_share.py`:
````
        self.must("add", "-A", "-f")
````
with:
````
        self.must("-c", "core.attributesFile=", "add", "-A", "-f")  # the person's attributes would change line ends
````


**F2. A file held by another program ends the write with a false line.** Blocks. `write`: `read(path)` raises `PermissionError`; `main` prints `runs: nothing was cut` and exits 3 when 2 of 4 files had been cut already. Exit 3 means "nothing cut" in section 4, and the other files are not reached. After the fix: 3 cut, one named and left, exit 1; the same command finishes it.

Replace in `measure/tools/run_share.py`:
````
        same = os.path.isfile(path) and read(path) == old
        if not same or not
````
with:
````
        try:
            same = read(path) == old
        except OSError:  # gone, or held by another program: the others go on
            same = False
        if not same or not
````


**F3. Forms of real sums that `check` calls clean.** Blocks. Found with my own words over the tree after the cut:
- a number, then `$`: 40 lines on 3 pages (`phase4/free-path/road/notes.md` nearly whole);
- `N output tokens`, `N cached`, `N prompt`, `N completion`: 21 lines on 18 pages, among them the `result.md` of thirteen role exams. The number and `tokens` are listed in the spec; one word between them hides it;
- a table whose unit stands in the row's first cell (`| price, USD | [n] | [n] |`): 12 lines on 10 pages, most of them prices or contexts of whole runs;
- a column headed `cache read`, `$` or a form of `доллар`;
- the first end of `A to B USD` or `A to B tokens`.
Two of the pages are in no hand list of N3: `20261223-memory-rule/1-after/answer.md`, and `main-savant-20261225/pay_guard.log` (22 lines of `[prompt, completion, requests] {...: [n, n, n]}`; a `.log` is not in N3's search).
Same place, the other way: a column headed `times the free run: price, time` was cut on 9 lines, though such ratios stay by section 1.
With the texts: 161 more lines cut on 37 files, all read. Wrong in 5 of them, all in `road/notes.md`: seconds and turns in a cell shared with a price (3 lines), one ratio of time, one date without a year. Those 9 lines stay; a second pass changes nothing.

Replace in `measure/tools/run_share.py`:
````
SPAN = r"(?:\s?[-–]\s?" + NUM + SIZE + r")?"  # `A-B tokens`: both ends go
````
with:
````
SPAN = r"(?:\s?(?:[-–]|to\b|до\b|against\b|против\b)\s?" + NUM + SIZE + r")?"  # `A-B tokens`, `A to B USD`: both ends go
SORT = r"(?:(?:input|output|cached?|prompt|completion|reasoning|read|write|estimated)[ -]){0,3}"  # `N output tokens`
````

Replace in `measure/tools/run_share.py`:
````
(?=\s?(?:USD|EUR|доллар|tokens?\b|токен))",
    r"(?<![\w])(?:USD|EUR)\s?(" + NUM + r")",
    r"(\$" + NUM.replace(r"(?<![\w.,])", "") + SIZE + r")",
````
with:
````
(?=\s?(?:USD|EUR|\$(?![\w{(\"'@*#?!$-])|доллар|" + SORT + r"tokens?\b|токен))",
    r"(?<![\w])(?:USD|EUR)\s?(" + NUM + SPAN + r")",
    r"(\$" + NUM.replace(r"(?<![\w.,])", "") + SIZE + SPAN + r")",
    r"(?<![\w.,])(\d(?:[ ,.\u00a0]?\d){3,})(?=\s(?:input|output|cached|prompt|completion|reasoning)\b)",
````

Replace in `measure/tools/run_share.py`:
````
HEADING = re.compile(r"USD|price|cost|tokens|input|output|cached|context", re.I)
````
with:
````
UNIT = re.compile(r"USD|EUR|\$(?!\w)|доллар|tokens|токен", re.I)  # in a row's first cell it names the whole row
HEADING = re.compile(UNIT.pattern + r"|price|cost|input|output|cache|context", re.I)
RATIO = re.compile(r"\btimes\b|\bratio\b", re.I)  # `times the free run: price, time` stays
````

Replace in `measure/tools/run_share.py`:
````
    cells = list(re.finditer(r"(?<=\|)(?:\\\||[^|])*", line)) if heads else []
    for head, cell in zip(heads, cells):
        bare = re.sub(r"USD|EUR|(?<=\d)\s?[kKMкМ](?![^\W\d_])", "", cell[0])
        if HEADING.search(head) and not re.search(r"[^\W\d_]", bare):
            got += [(cell.start() + m.start(), cell.start() + m.end(), "amount") for m in re.finditer(NUM, cell[0])]
````
with:
````
    cells = list(re.finditer(r"(?<=\|)(?:\\\||[^|])*", line)) if line.lstrip().startswith("|") else []
    named = bool(cells and UNIT.search(cells[0][0]))
    for at, cell in enumerate(cells):
        head = heads[at] if at < len(heads) else ""
        goes = named or bool(UNIT.search(head)) or bool(HEADING.search(head)) and not RATIO.search(head)
        if goes and not re.search(r"[^\W\d_]", re.sub(r"USD|EUR|" + NUM + SIZE, "", cell[0], flags=re.I)):
            got += [(cell.start() + m.start(), cell.start() + m.end(), "amount") for m in re.finditer(NUM + SIZE, cell[0])]
````


Not covered by a rule, for N3 by hand (add to its step 3): `pay_guard.log`; `in N, out N` in `20261223-emergency-stop/notes.md` and `walk_pages.out`; a count with `млн` and no word `токен` in the answers of `20261223-memory-recall-hard`; model names followed by bare sums in `main-20261225/result.md`; lists such as `N, N and N thousand tokens` in `20261228-story-thin-4/README.md`; the bar of row 9 as a column heading in the READMEs of story-thin-4 and 5.

**F4. A sum inside a JSON string, and `in`, `out`, `cache_read` outside `tokens`, pass as clean.** Blocks: an unknown becomes a pass. `{"note": "cost 3 USD"}` and `{"in": 120, "out": 5000, "cache_read": 900000}` give no hit in `.json`, `.jsonl` or a `.txt` line, while the same words in plain text are cut. On today's tree: 27 strings in 11 files, all shop prices or a judge's quotes, no real sum. The fix names and leaves; `reason` is skipped, since section 1 keeps reasons. With F6 it leaves no file of the tree red.

Replace in `measure/tools/run_share.py`:
````
    if not isinstance(value, dict):
        return value
    out = {}
````
with:
````
    if isinstance(value, str) and any(spans(one, []) for one in value.split("\n")):
        found.append(("", "text in a field"))
    if not isinstance(value, dict):
        return value
    out = {}
````

Replace in `measure/tools/run_share.py`:
````
        out[key] = walk(inner, found)
````
with:
````
        out[key] = inner if key == "reason" else walk(inner, found)  # a judge's words on a task stay
````

Replace in `measure/tools/run_share.py`:
````
COUNTED = re.compile(r"token|context|usage|percent|reset", re.I)
````
with:
````
COUNTED = re.compile(r"token|context|usage|percent|reset|cache|^(?:in|out|input|output|prompt|completion)$", re.I)
````


**F5. `$1` in a shell script.** Fix before merge. 8 of the 13 named files, and `cc.sh.txt`, hold nothing else. Smallest form: `$` and one digit is no amount in a file whose name holds `.sh`; elsewhere it stays an amount. After it 5 named files are left, all Python: `drive.py` (a stop), `stage_tokens.py` and `drill.py` (zeros and code), `pause_at_bare_end.py` (limit readings in comments), `20261227-story-walk-price/price.py` (real token counts). The first three get KEEP rows in N3's step 4, the last two are cut by hand; then `check` can turn green.

Replace in `measure/tools/run_share.py`:
````
        if any(a < end and start < b for a, b in stops):
            continue
````
with:
````
        if any(a < end and start < b for a, b in stops):
            continue
        if ".sh" in os.path.basename(rel) and re.fullmatch(r"\$\d", line[start:end]):  # an argument of a shell script
            continue
````


**F6. The shop's prices are cut in the live check, and two KEEP rows are needed for F3 and F4.** Fix before merge. 11 lines of `20261229-live-check` (`out/requirements.md`, `record.txt`, `stop-2.md`) lose price filters of the tested shop. I searched the files these rows hide for USD, EUR, `доллар`, tokens and cost keys: only the made-up fares of `critic-signs/project`.

Replace in `measure/tools/run_share.py`:
````
    ("measure/runs/forge-roles/**/judges/**",
````
with:
````
    ("measure/critic-signs/project/**", "a made-up project"),
    ("measure/runs/*/trace-*.txt", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/out/**", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/questions/**", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/plan-2.txt", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/record.txt", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/stop-2.md", "the tested shop's prices"),
    ("measure/runs/forge-roles/**/judges/**",
````


**F7. Smaller wrong cuts.** Fix before merge. (a) A whole line with `context window` is skipped, a price in it too. (b) `wall_s [n]` with a space loses its seconds on 8 lines of two `checks.txt`. (c) A stop or a cap somebody set is cut on 5 pages, and a hand that restores it makes `check` red for ever.

Replace in `measure/tools/run_share.py`:
````
    if "context window" in line.lower():  # a model's property
````
with:
````
    if "context window" in line.lower() and not re.search(r"USD|EUR|\$|доллар", line, re.I):  # a model's property
````

Replace in `measure/tools/run_share.py`:
````
(?<!wall_s=)
````
with:
````
(?<!wall_s[= ])
````

Replace in `measure/tools/run_share.py`:
````
    "measure/mybooks/traps/runbook.md": ("over 46 USD in a phase",),
````
with:
````
    "measure/mybooks/traps/runbook.md": ("over 46 USD in a phase",),
    "measure/runs/20261211-l10-tests-stage-prompt/prompt.md": ("context 300000 tokens",),
    "measure/runs/20261212-l10-tests-stage-prompt-r2/prompt.md": ("context 300000 tokens",),
    "measure/runs/20261227-docs-line-live/README.md": ("--max-budget-usd 6",),
    "measure/runs/20261228-critic-signs/README.md": ("stop at 5 USD",),
    "measure/runs/20261228-story-thin-5/README.md": ("is 20 USD a story",),
````


**F8. The mechanism row says "about 340 nonblank lines"; there are 413, and 442 with these texts.** Fix before merge. In `forge/project/mechanisms.json`, row `measure/tools/run_share.py`, replace `about 340 nonblank lines;` with:

```
442 nonblank lines (read: grep -c .);
```

### Test texts (`measure/tests/test_run_share.py`, expected from: spec sections 1 and 4)

On the branch as it is 5 of these 22 fail, each on its own assertion; with the fixes 22 pass in 6 to 9 s. T2 also covers a file changed after it was sent (section 4, step 6), which no row checked; it passes on both. F2 gets no row of its own: the same branch of `write`.

Replace in `measure/tests/test_run_share.py`:
````
import json
import os
````
with:
````
import hashlib
import json
import os
````

Replace in `measure/tests/test_run_share.py`:
````
import os
import subprocess
````
with:
````
import os
import pathlib
import subprocess
````

Replace in `measure/tests/test_run_share.py`:
````
    first = tree(root)
    assert run(root, "check") == 1
````
with:
````
    first = tree(root)
    put(pathlib.Path(os.environ["HOME"], ".config/git/attributes"), "* text=auto\n")  # a person's setting that changes line ends
    assert run(root, "check") == 1
````

Replace in `measure/tests/test_run_share.py`:
````
    notes, other, mine = held
````
with:
````
    notes, other, mine = held
    stored = git(url, "rev-parse", "forge-runs:" + notes)
    assert stored == hashlib.sha1(b"blob %d\0" % len(first[notes]) + first[notes]).hexdigest()  # the branch's own bytes
````

Replace in `measure/tests/test_run_share.py`:
````
    monkeypatch.setattr(run_share, "deliver", lambda *_: None)  # the sending is the two tests above
````
with:
````
    late = root / "measure/runs/x/notes.md"
    monkeypatch.setattr(run_share, "deliver", lambda *_: put(late, "9 USD\n"))  # the sending is the two tests above
````

Replace in `measure/tests/test_run_share.py`:
````
    assert run(root, "strip", "measure/none") == 1 and
````
with:
````
    assert late.read_bytes() == b"9 USD\n"  # changed since it was sent
    assert run(root, "strip", "measure/none") == 1 and
````

Replace in `measure/tests/test_run_share.py`:
````
    ("measure/runs/r/x.out", '"total_cost_usd": 2', None, 1),
````
with:
````
    ("measure/a.txt", "1.0 to 1.2 USD, 0,12 $, 1200 output tokens (1100 cached)",
     "[private] USD, [private] $, [private] output tokens ([private] cached)", 0),
    ("measure/a.md", "| run | cache read | times: price |\n|---|---|---|\n| a | 1,234,567 | 4.5 |\n| price, USD | 3.21 | 7 |",
     "| run | cache read | times: price |\n|---|---|---|\n| a | [private] | 4.5 |\n| price, USD | [private] | [private] |", 0),
    ("measure/a.jsonl", '{"note": "cost 3 USD", "reason": "2 tokens", "cache_read": 5}', None, 2),
    ("measure/a.sh", 'cp "$1" "$2"', None, 0),
    ("measure/runs/r/x.out", '"total_cost_usd": 2', None, 1),
````


## The builder's questions

1. **Size.** Needed, not padding: 26 functions take 336 lines, the longest 28; the tables and patterns take about 90. The estimate of 190 was made before revision r2 added kinds, limit readings, tables and the two-decimal rule. What can go without loss today: the KEEP rows `measure/runs/**/*.ts` and `measure/**/out/evidence/**` (0 files are kept by them alone); the spec names them for later runs, so I leave them. No test row to cut.
2. **Missed forms:** F3, F4.
3. **13 files left:** F5.
4. **`mybooks/seeded/runbook.md`, the line with a stop and a bar:** handled. The stop stays, the bar becomes `[private]`; N3 writes `five times the free run` there.
5. **One-decimal numbers:** for the hand, not the grammar. By my wider count 45 changed lines keep one; most are model names, seconds, section numbers and ratios, and a rule would cut them. The real sums among them are ends of ranges (F3 takes them), the bar, two amounts in `20261225-story-thin-2/result-ru.md` and token counts in `road/notes.md`.
6. **Damage.** On the branch 850 lines of 131 text files change. I read 282 of them, from 130 files, and searched all of them for the wrong kinds. Cut wrongly: 13 dates without a year, 12 shop lines (one in `20261228-story-thin-5/README.md`, left for the hand), 9 ratio lines, 8 `wall_s`, 7 counts of lines or bytes, 6 stops and caps, 2 lines of ratios without `times`, 1 shell line. Left wrongly: 161 lines (F3). JSON: 270 files, only fields of section 1 went, no other line changed its form. After the fixes the dates, the counts and the 2 ratio lines remain wrong. A hand can restore them from the private copy, and they stay clean once no amount is left on the line. A narrower date rule would let a sum such as 12.10 pass, so I propose none.
7. **KEEP, 6,935 files:** wide enough for the future, but nothing is hidden today. The command of N3 and my own pattern over every kept file give only made-up usage, the task's caps (`tokens 250000/400000`), the price list and shop text. Positive control: the same run hits `measure/rates.yaml`, `measure/tests` and `fake_provider.py`.

## Seam and class notes

Surface: the grammar of amounts and the read-back. Walked: unit before, after, a word between, unit in the row or the column, ranges, Russian forms, JSON strings, unknown keys, thousands, CRLF, byte order mark, non-UTF-8, a held file, a kill between two writes.
class completeness: grammar and faults walked as above; `spend_share.Clone.send` and `talk_share` share the attributes gap of F1, but they cut nothing afterwards, and their files are written with LF, so no byte is lost there.

- Fit to the spec (Q1): blocker -- F1, F2, F4
- Silent points (Q2): F2; otherwise the safe way (a file with one unknown hit is not written at all)
- Seams (Q3): fit; conftest and the mechanism row are added to, nothing reordered
- Class (Q4): F3, F4
- Tests (Q5): fit_with_fixes; sources named, no duplicate row, 178 test lines on 477 code lines, 8 to 9 s of the 10 allowed; by reading, the row `spoiled` holds only the folder's side of the read-back (F1)
- Duplication and consistency (Q6): none to merge. `private` has the frame of `talk_share.fetched` (about 8 lines alike; lock, wait and class differ, and that file is outside the owns); `listed` differs from `ratchets.tracked` by untracked files and git's words. Searched: `ls-files`, `spend_counts.lock`, `release_lock` over forge/tools, forge/hooks, measure/tools
- Code quality (Q7): fit; no function over 60 lines, nesting within 3
- Hygiene (Q8): CRLF kept in the cut files, seen in the runs
- Ratchets (Q9): no raised row in the diff; the CI run of the branch was not attached and is not judged here
- Architecture and VARIETY (Q10): F4 is the one silent default; the rest names and leaves
- Roles and code (Q11): fit, the check judges data
- One road (Q12): fit; a measuring tool of this repository, no package file, no language branch
- Factory node: n/a -- no factory file
- otherwise: tried an unknown kind (named), an unknown key (named, but F4), a text in a JSON field (passed, F4), a person's git attributes (passed, F1), a held file (false line, F2), a kill (finished by the same command)
- `similar:` and `friction:`: the builder's lines were not in my dispatch; not checked

replacement texts: F1 to F8 and T1 to T3 re-read and run together. Inputs traced: an object, a row, a JSON line in a text, a plain line, a table with a unit in the column and in the row, a ratio column, a shell file, a stop, a kept file, a held file, a killed run.

## Spot-checks

- "`check` exits 1 and lists by kind": reproduced (named 13 left, objects 98, rows 172, text 131 to cut).
- "A second run changes nothing": holds on every file, before and after the fixes.
- Kill between two writes: the same command finished the cut; the private files equal the first bytes; one commit.
- No address or value on a screen: seen in every output of my runs; the held-file line of F2 names a local path only.

## Trail

Read: the dispatch, spec, plan review (F1 to F14), the diff whole, `spend_share.py`, parts of `talk_share.py`, `memory.py`, `arm.py`, `ratchets.py`, TESTING.md. Not opened: `~/.forge`. No real remote; HOME and USERPROFILE stood in the scratch folder.
Control run on the branch: `18 passed in 8.47s`. Proposed tests on the branch: `5 failed, 17 passed`. With the fixes: `22 passed in 8.62s`.
probe: none -- the call of mutate_once.py on the worktree was refused by the permission check of this session, and I did not go round it; `git status --porcelain` in the worktree prints nothing.
