# Code-held items: build spec of class 2 items 1-3 and the mechanism questions (designer draft, t-9179)

Base: origin/main ee6ebbe (merged into w/t-9179 at c00d981). Amended by the Lead on the plan review forge/specs/reviews/t-9179-code-held-build-plan.md (B1 to B3, N1 to N14). Owner's word W-285, verbatim:
`H12 четыре вопроса к механизму - строим и проверяем что все уже построенные механизмы имеют ответы на эти вопросы / Строим три пункта класса 2?  - строим`.
Her earlier words (brief): the dispatch tool `больше мешает чем помогает`; `по идее калибровка должна видеть что правило не держится`; `кто ловит неисполнение`.
Sources: forge/specs/recon/code-held-decisions-20261201.md (items 1-3), forge/specs/recon/mechanism-answers-20261202.md (item 4, L-95).
Lead's decisions: F2 C3, F3 rows as the one carrier, F4 gaps only shrink, F5 a missing file means every item is a gap, F6 left; F1 answered by the owner (W-287).

Manifest lines for every builder dispatch made from this file:
- `designer: C:/QAFactory/forge2-repo/forge/specs/20261202-code-held-build.md` (once committed)
- `manifest-skip: none`

## 1. Frame

### 1.1 What is built
| item | file::symbol | what | owner / class |
|---|---|---|---|
| 1 | forge/tools/dispatch.py::wide, called in ::prepared | a warning when a builder dispatch's DoD or test line runs pytest wide | data (code) / shape; advice only |
| 2 | forge/hooks/session_start.py::calibration_text (+ ::when, ::recent, ::compose, ::render) | the start print says when the last calibration ran, or that none ever ran | data / presence |
| 3 | forge/tools/journal.py::beyond, ::owns_line, called in ::write | accept prints the paths w/<task> changed outside the task's owns | data / xref |
| 4 | forge/tools/size_ratchet.py::owed, ::gaps, ::answered; new forge/mechanisms.json | every mechanism item at HEAD needs a complete row of six answers; gaps only shrink | data / presence + xref; the meaning of an answer: judgment (P27), the Architect at forge/calibration.md check 8 |

Nothing refuses a dispatch, an accept or a session start. The one red is item 4's, in the `size` CI job, already red today on a new mechanism without its line (2.4).

### 1.2 Variety walk (forge/siblings.md)
- axis 1 (one road): item 3 reuses dispatch.py::related (and its ` (new)` strip); item 2 moves session_start.py's one ts parser into ::when, read by ::recent and ::calibration_text; item 1 reads spans with dispatch.py's own `TICKS`; item 4 has one carrier of the answers, the row, for new and old items alike.

### 1.3 Invariants touched
- `factory/` is not touched by a node; the Lead's section 4 edits factory/RULES.md (one clause).
- The exit code of `dispatch.py new`, of `journal.py --event accept` and of the session start is today's for the same input; the accept line keeps its form. N1-N3 each hold a row asserting the exit code.
- No node touches forge/budgets.json or forge/calibration.md; the Lead raises the forge_code ceiling to 8266 in the convergence commit (F1, W-287).

### 1.4 Facts
From the brief (its commands): 68 pytest commands in 111 builder DoDs (57 whole files no -k, 11 narrowed, 0 directory, 0 no path, 0 over 3 files); 63 items at 35de7bd, 19 with a line, 44 without, detector 0, skip 0; no `calibrated` event.
Added (Grep over C:/QAFactory/forge2-repo/logs/journal/*.jsonl, newer than the brief's count):
- builder prepare lines, `"event": "prepare".*"role": "builder"`: 113.
- first backticked DoD span runs pytest, ``"role": "builder", "owns": \[[^\]]*\], "dod": "[^`]*`[^`]*pytest[^`]*` ``: 59; two or more `.py` in it (`... pytest [^`]*\.py [^`]*\.py[^`]*` ``): 21, of which with ` -k `: 2; so about 19 (first span only: estimate).
- t-9167, read directly: prepare DoD `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q`; its accept witness tail ends `12 passed, 161 deselected in 55.06s` (pytest's own duration is in the tail).
- .github/workflows/ci.yml: a pull request runs with base `github.event.pull_request.base.sha`, passed as FORGE_BASE by ci.py::resolve_base.
- Glob: forge/tools/*.py 18, forge/hooks/*.py 9, forge/hooks/git/* 2, forge/*.json + *.yaml 11, factory/data/*.yaml 1, measure/tools/*.py 3 = 44 files; the rest of the 63 are settings hook commands, ci ids, gate ids (estimate about 19).

### 1.5 Line estimate (nonblank lines under forge/tools and forge/hooks)
item 1: 15; item 2: 20 (::recent shrinks by 3); item 3: 28; item 4: 18 (the 14-line commit-line loop replaced). Total about 81 (each +-15 %; the review counts 79 to 83 with B1's fix) against 63 left (8103 of 8166 at ee6ebbe). F1: the ceiling goes to 8266. No check is cut to fit.

## 2. Items

### 2.1 Item 1 -- a wide test run in a builder dispatch (dispatch.py)
Where: constants `WIDE`, `PYTEST`, function `wide(text)`; one call in `prepared()` right after `print(header(...))`, for `a.role == "builder"` only, over `"%s %s" % (dod or "", a.test or "")`.
Criterion (C3): in each backticked span every `pytest` run (`\bpytest\b` up to `;`, `&`, `|` or the span's end) is split into words (quotes stripped, `\` read as `/`); files = words matching `\.py($|::)`; directories = words not starting `-`, not files, holding `/` or equal to `.` or `..`. Wide: a directory, or no file, or 2 (`WIDE`) or more files without `::` and no word starting `-k`.
Exact output, one line per wide run, after the header, before the check's lines:
`warning: wide test run (<why>): `pytest<rest of the run>` -- narrow it by -k, :: or fewer files (CLAUDE.md Worker duties); nothing is refused`
`<why>`: `a directory`, `no path` or `<n> whole files`.
Direction of error: a false warning is permitted (a `-c forge/pytest.ini` value or a quoted path with a space read as a directory); a refusal never; `py.test` and a run through `ci.py` are permitted misses.
Shape:
```python
WIDE = 2  # whole test files in one pytest run (no -k, no ::) that make it wide; t-9167 ran 2 for 807 s
PYTEST = re.compile(r"\bpytest\b([^;&|]*)")

def wide(text):
    """Item 1: one warning per pytest run in a backticked span of text that is wide: no path, a directory or WIDE whole files."""
    out = []
    for run in [r for span in TICKS.findall(text or "") for r in PYTEST.findall(span.strip("`"))]:
        words = [w.strip("\"'").replace("\\", "/") for w in run.split()]
        files = [w for w in words if re.search(r"\.py($|::)", w)]
        dirs = [w for w in words if not w.startswith("-") and w not in files and ("/" in w or w in (".", ".."))]
        whole = [f for f in files if "::" not in f]
        many = len(whole) >= WIDE and not any(w.startswith("-k") for w in words)
        why = "a directory" if dirs else "no path" if not files else "%d whole files" % len(whole) if many else ""
        out += ["warning: wide test run (%s): `pytest%s` -- narrow it by -k, :: or fewer files (CLAUDE.md Worker duties); "
                "nothing is refused" % (why, run.rstrip())] if why else []
    return out
```
Edges (invariant in every row: exit code and header as today):
- DoD and test empty or absent: nothing printed.
- several commands: one warning per wide pytest run; narrow runs and other commands silent.
- not pytest (`python -B forge/tools/refs.py check`): nothing.
- `-k` or `::`: never `<n> whole files`; `pytest -q -k x` is still `no path`; `pytest forge/tests -k x` still `a directory`.
- backslash: `forge\tests\test_a.py` a file; `forge\tests` a directory.
- role not builder: nothing.
- a DoD typed without backticks: `prepared()` wraps it before the call, so it is read.
- pytest in `--test` prose with no backticks: not read.
- `dispatch.py check`: no warning (C1).
Test rows (strongest first; through `dispatch.main(["--root", r, "new", "--role", ...])` on a temp root as test_token_tools.py's `BASE`; each asserts exit 0 and the warning or its absence; expected from: this item and the t-9167 prepare line):
1. builder, `` `python -B -m pytest forge/tests/test_a.py forge/tests/test_b.py -q` `` -> `(2 whole files)`.
2. builder, the same with `-k x` -> none.
3. builder, `` `pytest forge\tests` `` -> `(a directory)`; `` `pytest -q` `` -> `(no path)`.
4. builder, `` `pytest forge/tests/test_a.py::t forge/tests/test_b.py` `` -> none (one whole file); `` `pytest a.py::t b.py c.py` `` -> `(2 whole files)`.
5. critic, DoD of row 1 -> none.
6. builder, `` `python -B forge/tools/refs.py check`; `pytest forge/tests` `` -> exactly one warning.
7. builder, narrow DoD, `--test "`pytest forge/tests`"` -> one warning.

### 2.2 Item 2 -- the calibration line at session start (session_start.py)
Where: `when(ts)` (session_start's one journal-ts parser; `recent()` calls it; journal.py::age keeps its own), `OVERDUE`, `calibration_text(entries, bad, found, now)`; `compose()` adds `"cal": calibration_text(loaded[0], loaded[1], loaded[2], now)`; `render()` places `p.get("cal")` right after the facts line, before `session:`; the docstring lists it among the lines never cut; `fit()` unchanged. Reads the `calibrated` lines of every journal compose already loaded: no new read, no git call, no budget spent.
Exact output (one line):
- `calibration: none ever ran -- overdue: tell the owner once, open a --for architect record if none is open`
- `calibration: last 2026-12-02T09:15Z, 0 days ago`
- `calibration: last 2026-11-20T09:15Z, 12 days ago -- overdue: tell the owner once, open a --for architect record if none is open`
- tails, in order: ` (<k> calibrated lines dated in the future or unreadable, ignored)`, ` (journal incomplete)`
- `calibration: unknown -- no journal`
UTC time of `ts`; days = whole days of (now - last); overdue when (now - last) > 7 x 86400 s.
Direction of error: toward the alarm, never toward fresh: a future or unreadable date never counts; an unparsable line adds `(journal incomplete)` (a `calibrated` line may hide in it).
Shape:
```python
def when(ts):
    """The aware time of a journal ts, or None when it does not parse (recent and calibration_text read it so)."""
    try:
        t = datetime.datetime.fromisoformat(str(ts).replace("Z", "+00:00"))
    except ValueError:
        return None
    return t.replace(tzinfo=t.tzinfo or UTC)

def recent(ts, now):
    """(docstring unchanged)"""
    t = when(ts)
    return t is not None and (now - t).total_seconds() <= 86400

OVERDUE = " -- overdue: tell the owner once, open a --for architect record if none is open"

def calibration_text(entries, bad, found, now):
    """COORDINATOR (Journal, sessions and retro): the newest `calibrated` line of every journal, never one dated in the future."""
    if not found:
        return "calibration: unknown -- no journal"
    got = [when(e[0]) for e in entries if (e[4] or {}).get("event") == "calibrated"]
    ok = [t for t in got if t is not None and t <= now]
    last = max(ok) if ok else None
    text = "none ever ran" + OVERDUE if last is None else "last %s, %d days ago%s" % (
        last.astimezone(UTC).strftime("%Y-%m-%dT%H:%MZ"), (now - last).days, OVERDUE if (now - last).total_seconds() > 7 * 86400 else "")
    odd = " (%d calibrated lines dated in the future or unreadable, ignored)" % (len(got) - len(ok)) if len(got) > len(ok) else ""
    return "calibration: " + text + odd + (" (journal incomplete)" if bad else "")
```
Edges (invariant: exit 0, the rest printed as today):
- no journal: `calibration: unknown -- no journal`.
- an unparsable line: readable lines count; ` (journal incomplete)`.
- a line dated in the future: ignored, counted in the tail; an older valid line is the last.
- more than 7 days: overdue; exactly 7 days: not; 7 days and 1 s: overdue.
- today: `0 days ago`, no overdue.
- the 6144-byte cap: the line (about 140 bytes) is never cut; render's cut steps unchanged; a p dict with no `cal` renders as today (test_start_tools.py builds such dicts).
Test rows (strongest first; through `sst.compose(root, "resume")` on a temp root with a journal whose `ts` come from the real clock, as test_start_tools.py does; expected from: this item and the COORDINATOR line):
1. no `calibrated` line -> `none ever ran -- overdue`.
2. one 8 days ago -> `8 days ago -- overdue`.
3. one 1 hour ago -> `0 days ago`, no overdue; one 7 days minus 60 s ago -> no overdue.
4. one in the future and one 2 days ago -> `2 days ago` and `(1 calibrated lines dated in the future or unreadable, ignored)`.
5. an unparsable line beside a `calibrated` one -> `(journal incomplete)`.
6. no logs/journal folder -> `calibration: unknown -- no journal`.
7. `sst.render(p, 4)` with `p["cal"]` set holds the line.

### 2.3 Item 3 -- paths beyond the owns at accept (journal.py)
Where: `beyond(root, task, entries)`, `owns_line(root, task)`; in `write()`, inside the existing `try`, right after `proof = witness(...)`: `if a.event == "accept": print(owns_line(a.root, a.task))`: printed only after a passing witness, outside the journal lock.
Owns: the union of the `owns` of every `prepare` line of the task; matched by `dispatch.related(changed, owned)`, imported late inside `beyond` (dispatch.py imports journal.py at its top).
Changed paths: `git -c core.quotepath=false diff --no-renames --name-only <base>...refs/heads/w/<task>`, base `refs/remotes/origin/main` when it resolves, else `refs/heads/main` (C4).
Exact output (one line):
- `owns check against origin/main: nothing beyond the owns`
- `owns check against origin/main: beyond the owns of t-9180 (a warning; the accept goes on): a/b.py, c.md`
- no prepare line: `... beyond the owns of t-9180 (no prepare line) (a warning; the accept goes on): ...`
- `owns check against origin/main: no changed path (merged already? the check comes before the fast-forward)`
- `owns check: no branch w/t-9180, nothing compared`
- `owns check not judged: <reason>` (git's first line; an owns field not a list of strings; any exception)
- `against main` when origin/main does not resolve.
Direction of error: toward listing more; every git failure is `not judged`, never `nothing beyond`.
Shape:
```python
def beyond(root, task, entries):
    """COORDINATOR Acceptance, the owns check: the paths w/<task> changed since it left origin/main (main when there is none) that
    lie outside the union of the owns of the task's prepare lines. A warning line, never a refusal."""
    qs = [o.get("owns") for o in (e[4] or {} for e in entries) if o.get("task") == task and o.get("event") == "prepare"]
    if not all(isinstance(q, list) and all(isinstance(p, str) for p in q) for q in qs):
        return "owns check not judged: an owns field of %s is not a list of paths" % task
    ref = "refs/heads/w/" + task
    (br, why), (orig, _) = (git_text(root, ["rev-parse", "--verify", "-q", r], ok=(0, 1)) for r in (ref, "refs/remotes/origin/main"))
    if br is None or not br.strip():
        return "owns check not judged: %s" % (why.splitlines() or ["git failed"])[0] if br is None else "owns check: no branch w/%s, nothing compared" % task
    base = "refs/remotes/origin/main" if (orig or "").strip() else "refs/heads/main"
    out, why = git_text(root, ["-c", "core.quotepath=false", "diff", "--no-renames", "--name-only", "%s...%s" % (base, ref)])
    if out is None:
        return "owns check not judged: %s" % (why.splitlines() or ["git failed"])[0]
    import dispatch  # the one path matcher (related, the ` (new)` suffix); late: dispatch.py imports this module
    extra = [p for p in out.splitlines() if p and not any(dispatch.related(p, q) for q in sum(qs, []))]
    head = "owns check against %s: " % base.split("/", 2)[2]
    if not extra:
        return head + ("nothing beyond the owns" if out.strip() else "no changed path (merged already? the check comes before the fast-forward)")
    return head + "beyond the owns of %s%s (a warning; the accept goes on): %s" % (task, "" if qs else " (no prepare line)", ", ".join(extra))

def owns_line(root, task):
    """beyond(), whatever breaks: a warning never changes an accept's exit code or its line."""
    try:
        return beyond(root, task, load(root)[0])
    except Exception as exc:  # noqa: BLE001 -- edge (1): the accept is judged as today
        return "owns check not judged: %r" % exc
```
Edges (invariant in every row: exit code and journal line as today):
- no prepare line: every changed path listed, `(no prepare line)`.
- owns not a list (or a non-string in it): `not judged: an owns field ...`.
- no branch (a scout, critic or designer that wrote in the main checkout; a deleted branch): `no branch w/<task>, nothing compared`.
- local main behind origin/main: base origin/main, so origin's commits are not the branch's; no origin/main: base main, said.
- a path under an owned directory, or owned as ` (new)`: inside, not listed.
- the critic's verdict file: inside when a prepare line of the task owns it, else listed; the Lead's own commits: listed (C6); the Lead judges them by the Acceptance rule.
- a branch cut from another branch not in origin/main (a convergence branch): that branch's paths are listed too (direction: more).
- one road, named (review N6, left by the Lead): `beyond` reads the prepare owns from the entries `load` returns and restates dispatch.collect's not-a-list rule in one line; the two readers merge when a third appears.
- main merged into the branch: the three-dot diff starts at the merge base; main's paths not listed.
- the branch already in main: `no changed path (merged already? ...)`.
- git absent: `not judged: <OS error text>`; a broken dispatch.py: `not judged: <exception repr>`.
- a late accept of a closed task: printed as for any accept.
Test rows (strongest first; through `journal.main([... "--event", "accept", "--run", <passing command>, ...])` on a temp git repo with refs/heads/main, refs/remotes/origin/main (git update-ref), refs/heads/w/t-1 and a hand-written prepare line; each asserts exit 0 and the accept line written; expected from: this item and the COORDINATOR Acceptance line):
1. an owned and an unowned file changed -> only the unowned listed.
2. a path under an owned directory and one owned as `x.md (new)` -> `nothing beyond the owns`.
3. no branch -> `owns check: no branch w/t-1, nothing compared`.
4. local main behind origin/main, the branch cut from origin/main -> only the branch's paths.
5. a rename from an unowned path to an owned one -> the old path listed (code review N3-a).
6. owns written as a string -> `not judged`.
7. no prepare line -> `(no prepare line)` with the paths.
8. `journal.git_text` monkeypatched to `(None, "git not found")`, through `owns_line` -> `owns check not judged: git not found`.

### 2.4 Item 4 -- the mechanism questions for every built mechanism (size_ratchet.py, forge/mechanisms.json)
Carrier: forge/mechanisms.json, `{"rows": [{"id": "<item>", "protects": "..", "origin": "..", "cost": "..", "pays": "..", "detector": "..", "skip": ".."}, ...]}`, one row per line; `id` exactly as `size_ratchet.items` builds it (`forge/tools/x.py`, `settings:budget.py`, `ci:size`, `gate:<id>`). Rejected: answers in each mechanism's own text (a settings command, a ci id, a JSON store have none); rows in forge/calibration.md (prose table, more parsing). The file matches `forge/*.json` in `MECH`, so it is an item with its own row (section 5).
Answer (`answered`): a string, not blank, not starting `not found` (case-insensitive); a `detector` also not starting `none` (COORDINATOR: no registered detector is a wish). `origin: none -- prediction` is an answer. Code checks presence; whether a detector is a calibration check or a named external detector, and whether `skip` names the trigger and the code on the path, is the Architect's judgment at check 8.
Check (in `owed`, run as today only with a base holding budgets.json; it replaces the commit-line loop, `LINE` goes): gaps = the items of a rev with no complete row; a rev with no forge/mechanisms.json has every item as a gap. Red when an answer (item, key) is missing at HEAD that was not missing at the base (a new item, or one complete at the base, counts every key), and when forge/mechanisms.json is absent at HEAD while the base holds it.
Exact output:
- every judged run: `mechanism rows: <a> of <n> items answered`
- per stale row: `ignored: mechanism row `<id>` names no item`
- per item with a newly missing answer, exit 1: `new: mechanism::<item> no complete row in forge/mechanisms.json: lacks <the newly missing keys, comma-separated>`
- the file deleted, exit 1: `new: mechanism::forge/mechanisms.json deleted at HEAD, the base holds it`
- malformed at HEAD or base, exit 2: `forge/mechanisms.json at <rev12>: must be {"rows": [{"id": "<item>", ...}]} (<why>)`; an id with whitespace: ratchets.ident's own exit 2 line.
Shape:
```python
ROWS, KEYS = "forge/mechanisms.json", ("protects", "origin", "cost", "pays", "detector", "skip")  # the six answers, in the tree

def answered(row, key):
    """An answer: text that is not blank and does not start `not found`; a detector that starts `none` is a wish (COORDINATOR)."""
    v = row.get(key) if isinstance(row, dict) else None
    v = v.strip().lower() if isinstance(v, str) else ""
    return bool(v) and not v.startswith("not found") and not (key == "detector" and v.startswith("none"))

def gaps(root, rev, found):
    """({item: keys not answered} for the items of found, ids naming no item) of ROWS at rev; None when rev holds no ROWS."""
    doc = ratchets.base_doc(root, rev, ROWS, lambda line: None)
    if doc is None:
        return None
    try:
        rows = {ratchets.ident(r): r for r in doc["rows"]}
        if len(rows) != len(doc["rows"]):
            raise ValueError("a repeated id")
    except (KeyError, TypeError, ValueError) as exc:
        raise ratchets.Refuse('%s at %s: must be {"rows": [{"id": "<item>", ...}]} (%s)' % (ROWS, rev[:12], exc))
    miss = {i: [k for k in KEYS if not answered(rows.get(i), k)] for i in found}
    return {i: m for i, m in miss.items() if m}, sorted(set(rows) - found)

def owed(root, base, out):
    """B16 (b), the owner's word of 02.12.2026: an answer (item, key) missing at HEAD that was not missing at the base is a finding
    (gaps only shrink; a new item, or one complete at the base, counts every key); so is ROWS absent at HEAD while the base holds
    it; a rev with no ROWS has every item as a gap."""
    head, old = items(root, "HEAD"), items(root, base)
    g_now, g_was = gaps(root, "HEAD", head), gaps(root, base, old)
    now = g_now or ({i: list(KEYS) for i in head}, [])
    was = g_was or ({i: list(KEYS) for i in old}, [])
    for s in now[1]:
        out("ignored: mechanism row `%s` names no item" % s)
    out("mechanism rows: %d of %d items answered" % (len(head) - len(now[0]), len(head)))
    new = {i: [k for k in ks if k not in was[0].get(i, ())] for i, ks in now[0].items()}
    for item in sorted(i for i in new if new[i]):
        out(ratchets.finding("mechanism::" + item, "no complete row in %s: lacks %s" % (ROWS, ", ".join(new[item]))))
    gone = g_now is None and g_was is not None
    if gone:
        out(ratchets.finding("mechanism::" + ROWS, "deleted at HEAD, the base holds it"))
    return 1 if gone or any(new.values()) else 0
```
No owner-word id stands in a code comment or docstring (`the owner's word of 02.12.2026` instead). `size_ratchet.covers` is read only by the old `owed`: N4 deletes it.
The docstring's exit line names `a mechanism item with no complete row in forge/mechanisms.json that is new or was answered at the base` (`run()`'s line: C10).
Red after the change, exactly: (i) a range adds an item (a `MECH` path, a settings hook command, a ci id, a gate id) with no complete row; (ii) an answer present at the base is missing at HEAD (an answer emptied, a row deleted or its id renamed away), or the file is deleted; (iii) exit 2: a malformed file at HEAD or base, a repeated id, an id with whitespace. Not red: a range touching neither a mechanism nor the file; an old gap staying a gap; a stale row.
Open pull requests run on their base sha. With a base from before the landing every base item is a gap, so such a run is red only for items new against that base with no row; the file's own row is complete, so it turns red without touching a mechanism only if another new item reached main between its base and the landing. A pull request in flight that adds a mechanism with only a commit line turns red once N4 lands: it needs a row. N4's DoD checks the landing adds no item but the file.
Direction of error: red on any new or broken gap; old gaps tolerated, counted every run; `not found ...` or a detector `none ...` stays a gap. A duplicated key inside one row reads as its last value (base_doc's json.loads): permitted, named.
Edges (invariant: the exit code follows the red list above):
- an item at HEAD with no row: a gap; red only when new or answered at the base.
- a row naming no item: `ignored`, never red.
- an empty or missing answer: a gap naming the keys.
- answer words: as above.
- a renamed mechanism: the new id is new -> red until the row id is renamed; the old row prints `ignored`.
- a deleted mechanism: its row prints `ignored`; removing it is cleanup, never required.
- the file absent at a rev: every item of that rev a gap; malformed: exit 2.
- the commit line of a new mechanism: not judged by code (it may stay as text for the Architect); CI reads the row.
Adversarial inputs: the file holding JSON `null` (code review N4-a), `rows` not a list, a row not an object, an id not a string or blank, a repeated id, an id with whitespace -> exit 2; an answer that is a number or null -> no answer; a BOM -> base_doc's exit 2; non-UTF-8 bytes read as U+FFFD, which counts as an answer (permitted, named); a large file is read once per rev.
Test rows (strongest first; through `size_ratchet.run` on git fixtures as test_budgets.py::test_mechanism_lines, whose rows head 2, 3, 13 and 16 and the head-11 assert `refs_scan not in o` read commit lines and are rewritten to rows; row 7 reads none and stays; expected from: this item, W-285, COORDINATOR Cost of a mechanism):
1. a new tool, no row -> exit 1, `new: mechanism::forge/tools/x.py no complete row in forge/mechanisms.json: lacks protects, origin, cost, pays, detector, skip`.
2. the same with a complete row -> exit 0, `mechanism rows:`.
3. a new item with `detector: none -- no check`, `origin: none -- prediction` -> exit 1, `lacks detector` only.
4. an old item with no row at base and HEAD -> exit 0.
5. a complete row at the base whose `skip` is emptied at HEAD -> exit 1, `lacks skip`.
6. a row naming no item -> exit 0, `ignored: mechanism row`.
7. a repeated id; `rows` a dict -> exit 2.
8. no file at the base, a new item with no row -> exit 1; no file at the base nor at HEAD, no new item -> exit 0.
9. a tool renamed, its row not -> exit 1 for the new id, `ignored` for the old.
10. a partial row at the base loses `protects` at HEAD -> exit 1, `lacks protects` (and not the keys it lacked before).
11. the file deleted at HEAD, present at the base -> exit 1, `mechanism::forge/mechanisms.json deleted`.

## 3. Nodes
Disjoint owns; each builder runs only its own target. N1 to N4 are built in parallel (F1 answered: W-287); the fill nodes F1-F3 after N4 is in main, one at a time (dispatch.py's held owns refuses a second prepare of one file). The Lead edits the rule lines of section 4 in the landing commit of the named node.

N1 -- item 1. owns: forge/tools/dispatch.py, forge/tests/test_dispatch_paths.py. Build 2.1; rows 1-7 through `dispatch.main` (no table on `wide()`: forge/TESTING.md rule 2 lists no layer-3 function). DoD: `python -B -m pytest forge/tests/test_dispatch_paths.py -q -k "wide or held"` green, once after the last edit, tail quoted; the report says whether a row of test_token_tools.py pins the whole stdout of a builder `new` with a pytest DoD (estimate: none, its `BASE` DoD is `python -B x.py`); if one does, return it.

N2 -- item 2. owns: forge/hooks/session_start.py, forge/tests/test_start_tools.py, forge/tests/test_hooks.py. Build 2.2; rows 1-7 in test_start_tools.py; touch test_hooks.py only where a session_start row pins the line order or emitted size and breaks. DoD: `python -B -m pytest forge/tests/test_start_tools.py -q` and `python -B -m pytest forge/tests/test_hooks.py -q -k session_start` green, once, tails quoted.

N3 -- item 3. owns: forge/tools/journal.py, forge/tests/test_token_tools.py. Build 2.3 and one docstring sentence; rows 1-8. DoD: `python -B -m pytest forge/tests/test_token_tools.py -q -k "accept or owns"` green, once, tail quoted.

N4 -- item 4. owns: forge/tools/size_ratchet.py, forge/tests/test_budgets.py, forge/mechanisms.json (new). Build 2.4; write forge/mechanisms.json with ONE row, its own (section 5); rewrite test_mechanism_lines' commit-line rows, add rows 1-11. DoD: `python -B -m pytest forge/tests/test_budgets.py -q -k mechanism` green; `FORGE_BASE=origin/main python -B forge/tools/size_ratchet.py` exits 0 with `mechanism rows: 1 of <n> items answered` and `forge_code: <v> nonblank_lines (ceiling 8166)`, v at most 8166 (else stop: F1); `git diff --name-only --diff-filter=A origin/main...HEAD` lists no `MECH` path but forge/mechanisms.json.

F1, F2, F3 -- the fill of the built mechanisms. owns: forge/mechanisms.json. Ids from `python -B -c "import sys; sys.path.insert(0, 'forge/tools'); import size_ratchet as s; print('\n'.join(sorted(s.items('.', 'HEAD'))))"`: F1 `forge/tools/*.py`, `measure/tools/*.py` (21 by Glob); F2 `forge/hooks/*.py`, `forge/hooks/git/*`, `settings:*`; F3 `forge/*.json`, `forge/*.yaml`, `factory/data/*.yaml`, `ci:*`, `gate:*`. Writer: a builder (data only); the critic samples 5 rows per node against their sources; the Architect reads the count and gaps at check 8.
Sources in order, each answer ending with its citation in parentheses: (1) the item's `mechanism:` commit line (`git log --format="%h %B" -- <path>`), `(commit <sha7>)`; (2) the card of the file's `# card:` header, `card <id>`; (3) the code, `(read: <file>::<symbol>)`, for cost, pays, skip (the trigger: a settings hook event, a ci-jobs.json job under the required all-green, a called tool); (4) forge/calibration.md for detector (`calibration.md check <n>`) or a detector the mechanism's own text names.
Honesty: no source -> `not found -- searched: <sources>`, the item stays a gap; `none -- prediction` only where a source says prediction; no registered detector -> `none -- <why>`, a gap: the finding the rule asks for. No invented origin.
DoD of each: `FORGE_BASE=origin/main python -B forge/tools/size_ratchet.py` exits 0 and `mechanism rows:` rises by the complete rows written; every id of the group has a row; the report lists the ids left as gaps with key and reason.

## 4. Rule lines whose `tool: none yet` mark a landing changes (the Lead edits them)
- COORDINATOR Journal, sessions and retro, `A calibration overdue by more than 7 days shows as a Last Calibration line ...` -- with N2: becomes `(tool: session_start.py, the calibration line; telling the owner and the record stay the Lead's)`.
- COORDINATOR Cost of a mechanism, `A mechanism also names where the detector for its failure is REGISTERED ...` -- with N4: becomes `(tool: size_ratchet.py, the rows of forge/mechanisms.json; the meaning: calibration check 8)`.
- COORDINATOR Cost of a mechanism, the quoted first line ending `size_ratchet.py refuses growth of the mechanisms count without one mechanism: line per new item.` -- with N4: its last sentence names a complete row of forge/mechanisms.json instead (no mark; a rule edit on the Lead's F3).
- CLAUDE.md Worker duties, `Locally run only the narrow test target the work needs ...` -- with N1: its mark becomes `(tool: the `local` key of `forge/ci-jobs.json`, pre-push skips a local-false row; dispatch.py new warns on a wide pytest run in a builder's DoD or test)`; rules_worker is a bytes row (45056): the Lead reads its size line first (about 80 bytes added, estimate).
- COORDINATOR Cost of a mechanism, `A mechanism also names what stops it from being SKIPPED ...` -- with N4: gains `(tool: size_ratchet.py, the skip answer in forge/mechanisms.json; the meaning: calibration check 8)`.
- .claude/agents/builder.md, `A commit that adds a tool, hook, CI job, gate row, data file or dashboard view carries ...` -- with N4: becomes `A commit that adds a tool, hook, CI job, gate row, data file or dashboard view adds its row to forge/mechanisms.json: id, protects, origin, cost, pays, detector, skip (forge/COORDINATOR.md, cost rule); CI reds a new item without a complete row. (case: B16, digest K2, old rule 10)`.
- factory/RULES.md, `A new factory CLI script is registered ...` -- with N4: its last clause becomes `until that list exists, the script stands on its row in forge/mechanisms.json.`
- COORDINATOR Acceptance, `Acceptance -- the witness run (B18) and the owns check ...` -- with N3: gains `(tool: journal.py accept prints the paths beyond the owns)`. Unchanged: forge/calibration.md row 8, COORDINATOR `Recognition: ...`.

## 5. forge/mechanisms.json as a mechanism: its own row (written by N4)
- protects: every mechanism item at HEAD carries the six answers of COORDINATOR Cost of a mechanism in the tree, so a missing detector or skip guard is a counted gap, not a wish (W-285).
- origin: W-285 and forge/specs/recon/mechanism-answers-20261202.md: 44 of 63 items with no answer in history, 0 of 19 lines naming a detector or a skip.
- cost: one row of six short answers per new mechanism, in the commit that adds it; one more `git show` per rev per `size` run.
- pays: the role that adds a mechanism (the builder under the Lead's dispatch, the Lead for a rule-born item); CI time, negligible.
- detector: calibration check 8 (forge/calibration.md), the weekly reading of the `mechanism rows:` count and a sample of rows against their sources; `ci:size` is this mechanism's own enforcement, not its detector.
- skip: size_ratchet.py::owed runs in the `size` job on every push and pull request under the required `all-green`; deleting the file, a row or an answer present at the base turns it red.

## 6. Forks
F1 (answered by the owner, W-287: `Да, до 8266`) -- the ceiling: about 81 lines (1.5) against 63 left (forge_code 8103 of 8166 at ee6ebbe, by `size_ratchet.py`). The forge_code ceiling goes to 8266. All four nodes are built in parallel, each under 8166 in its own tree; the Lead raises `forge/budgets.json` in the convergence commit with the line `ratchet-raise: budgets.json forge_code -- W-287`; W-287 is committed in forge/owner-words.yaml in the same range. No check is cut.
F2 -- item 1's criterion. C1 by construction: 0 of 68, misses the leak. C2 any whole file: 57 of 68. C3 two or more whole files or C1's forms: about 19 of 59 builder lines, catches t-9167. C4 the witness tail's pytest seconds at calibration, 0 code lines. Decided: C3 (C4 read at calibration).
F3 -- the carrier for a new mechanism: commit line plus row, or the row alone. Decided: the row alone; the commit-line loop goes.
F4 -- the start: gaps only shrink, or all at once. Decided: gaps only shrink.
F5 -- the file absent at a rev: exit 2, or every item a gap. Decided: every item a gap; malformed stays exit 2.
F6 -- a DoD running `ci.py` locally (an analog of item 1): build now (about 2 lines) or wait. Decided: left until a journal line shows a leak.

## 7. Small choices closed
- C1 item 1 warns in `new` only, not in `check`.
- C2 item 1 reads pytest only in backticked spans; a `-k` value holding `/` reads as a directory (a permitted false warning).
- C3 item 2 is its own line after the facts line, never cut, no git call; whole days; overdue strictly over 7 x 86400 s.
- C4 item 3 compares against origin/main when it resolves, else main, and names it; `--no-renames`; `core.quotepath=false`; after the witness, outside the lock.
- C5 item 3 imports dispatch.related late instead of moving it (dispatch.py untouched: N1 and N3 stay disjoint).
- C6 item 3 lists the critic's verdict file and the Lead's commits like any path (an exemption would hide a builder's write).
- C7 item 4 matches a row id to an item by exact identity, not by `covers`.
- C8 item 4 prints stale rows, never red; prints the count, not every old gap (the fill reports list them).
- C9 forge/mechanisms.json is JSON, one row per line; not in forge/carriers.json (not a session carrier).
- C10 `run()`'s `mechanism lines not judged: no base or no budgets.json there` stays byte-equal.

## 8. Readers (the Lead's list answered; my Grep, case-insensitive)
Searches, narrow: `mechanisms\.json|calibrat|size_ratchet|journal\.py|dispatch\.py` over forge/hooks: _io.py 9, budget.py 4, dispatch_line.py 13, session_start.py 2; over .claude: settings.json 1, skills/boot-diet 8, session-handoff 7, session-retro 2; over factory (with calibration.md, budgets.json): RULES.md 1; `import (dispatch|journal|session_start|size_ratchet)|tool_module\("(dispatch|journal)"\)|session_start\b` over forge/tests: test_budgets 1, test_dispatch_paths 1, test_hooks 9, test_start_tools 2, test_token_tools 2, test_worklist 1; forge top-level md/json/yaml: COORDINATOR.md, TESTING.md, calibration.md, carriers.json, ci-jobs.json, refs.json, the two stores. Negative `mechanisms\.json` in forge/tools: 0; positive control: the same Grep found journal.py's `calibrat` hits.
dispatch.py (N1): COORDINATOR.md: unchanged; hooks/budget.py (caps_line): unchanged; hooks/dispatch_line.py reads `dispatch.ROLES`: unchanged; tests/test_dispatch_line.py: unchanged; tests/test_dispatch_paths.py: N1; tests/test_token_tools.py (`new` with a non-pytest DoD): unchanged, N1 reports; tools/journal.py: a NEW reader of `dispatch.related` (N3), its signature becomes a contract; stores: unchanged.
journal.py (N3): skills/session-handoff, COORDINATOR.md (but section 4), calibration.md, carriers.json, refs.json: unchanged; hooks/_io.py, budget.py, dispatch_line.py, session_start.py: unchanged API; tests/test_dispatch_line.py, test_dispatch_paths.py, test_hooks.py: unchanged; tests/test_token_tools.py: N3; tools/dispatch.py: unchanged; MISSING from the Lead's list: tests/test_worklist.py imports journal and patches `journal.linked`: unchanged; stores: unchanged.
session_start.py (N2): .claude/settings.json, skills/session-handoff, hooks/budget.py (clear_marks), tools/snapshot.py: unchanged; tests/test_hooks.py: N2 where a pinned row breaks; tests/test_start_tools.py: N2 (`p.get` keeps its dicts); stores: unchanged.
size_ratchet.py (N4): skills/boot-diet and the COORDINATOR line `A red size job or a boot-budget breach sends the Lead to .claude/skills/boot-diet/SKILL.md`: unchanged, noting a red from a row is no boot diet (as a red from a missing line is not today); skills/session-handoff, forge/ci-jobs.json: unchanged; COORDINATOR.md: section 4; tests/test_budgets.py: N4; stores: unchanged.
budgets.json and calibration.md: changed by no node; readers unchanged. forge/mechanisms.json (new): read by size_ratchet.py only; written by N4, F1-F3.
Blind spots (.claude/agents/critic.md): transitive -- dispatch_line.py -> dispatch.ROLES (unchanged), journal.py -> dispatch.related (new, late); built path -- `refs/heads/w/<task>` in journal.py::task_tree, dispatch.py::in_main and journal.py::beyond, one form; pinned value -- owed's key tuple, pinned by test_budgets.py's `LINE` (N4 rewrites it); CAP 6144 and 8166 unchanged; short stem -- `wide`, `when`, `gaps`, `answered`, `beyond`, `owns_line` not grepped (estimate: no collision; the builder greps `def <name>` in its file); prose -- forge/specs mention these tools: unchanged; stale base -- re-based on ee6ebbe (header).

## 9. Reading trail
The designer's trail stands whole in this file at c00d981 (its section 9); the plan review's trail in its verdict file.
Not read: code-held-themes-20261201.md, code-held-holders-20261201.md; test_hooks.py's session_start rows (N2 reads them); the exact list of 63 items (no shell).
