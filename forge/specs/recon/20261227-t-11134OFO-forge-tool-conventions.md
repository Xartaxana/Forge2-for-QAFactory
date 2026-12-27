# Recon t-11134OFO: the form of a forge tool, its test, its CI row, its mechanism row, the size measure (L-686DJU)

The scout's final message, verbatim (saved by the coordinator of cloud session de1888d4, 26.12.2026). Spot check by the acceptor: `grep -n '"forge/\*.json"\|^TESTS' forge/tools/size_ratchet.py`, `grep -n '"forge_code"' forge/budgets.json`, `grep -n 'OPTIONAL\|^SETUP' forge/tools/ci.py` -- the three claims hold (MECH holds `forge/*.json`; `forge_code` has `ceiling: null`; `setup` takes `go`, `pip`). Measured by the acceptor, not by the scout: `python -B forge/tools/size_ratchet.py` prints `mechanism rows: 98 of 146 items answered`, `tests: 33829 lines, product: 40675 lines (ratio 0.83)`, exit 0.

---

DIGEST t-11134OFO (scout, facts only, no judgment, no file written, no shell: no verification run, no accept/reject). Verdict: none; the answers below are facts with their carriers.

a1. Form of a small forge tool. Read forge/tools/trim.py::main and forge/tools/refs.py::main (refs.py: lines 1-400 and 415-631 read, 400-415 not read).
- Parsing: both use argparse. trim.py::main is one flat parser (--root, --last, --keep, positional file); refs.py::main has subparsers (`add_subparsers(dest="cmd", required=True)`: check [--base], cards, legacy <file> --base).
- Repo root: trim.py has none (`--root` "accepted for the common door ... trim reads no repository data"). refs.py: `ROOT` = three dirnames up from the file, then `ratchets.root_of(a)` (ratchets.py::root_of: --root, else ROOT after a foreign-cwd refusal).
- Shared helpers: trim.py imports only stdlib (argparse, collections, contextlib, re, sys); its helpers are trim.py::read_lines, cut, trim_lines. refs.py imports ratchets, words, journal (forge/tools/*.py) and uses ratchets.Refuse, read_json, text_file, root_of, base_of, files_of, tracked, base_doc, git, judge_list, raw_of; words.plan_key_ok, OFF_BRANCH, id_expect, REG, read_registry, line_refs, twin_note; journal.id_form.
- Exit codes: trim.py::main: 0 printed; 2 for --last below 1, a --keep pattern that does not compile, unreadable file. refs.py::main: 0 green, 1 red (`refs: red, N findings`), 2 cannot judge (Cannot, printed `cannot judge: ...`). Shared convention in ratchets.py::verdict: codes checked in order 2, 1, 3, else 0; ratchets.guarded maps Refuse to 2.
- Output: trim writes the joined lines as bytes to stdout; refs prints each finding line, then `refs: green` or `refs: red, N findings`; `legacy` prints json.dumps.
- Header, first 10 lines of forge/tools/trim.py verbatim:
```
# card: C1-4
"""Trim run output before it enters a context: keep the last N lines, plus dropped lines a --keep pattern matches.

trim.py [--root D] [--last N] [--keep REGEX]... [file]     file defaults to stdin; N defaults to 30

At or under N lines the text is printed whole. Over N: a first line [trimmed K of M lines] (K = lines not printed),
the kept lines in their order, then the last N lines. Bytes read as UTF-8 with replacement; if any were replaced the
marker is printed even when K is 0. Exit: 0, 2 for N below 1, a pattern that does not compile or a file
that cannot be read.
"""
```
Header form: line 1 `# card: <id>`, then a module docstring with a usage line, then the exit line.

a2. Tests. Folder forge/tests/, file names test_<name>.py (e.g. test_budgets.py, test_token_tools.py, test_refs.py, test_ratchets.py); fixtures folder forge/tests/fixtures/ (holds fake_codex.py). trim's test is not its own file: test_token_tools.py::test_trim (parametrized) and test_token_tools.py::test_trim_lines_and_read_lines_width. test_token_tools.py is about 1000+ lines, not small.
- Imports of test_token_tools.py (module head): `import json, os, re, shutil, subprocess, sys, time`, `import pytest`, `T = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")`, `sys.path.insert(0, T)`, `from dispatch import DUTIES  # noqa: E402`.
- Helper: `def run(tool, args, root, stdin=b"", env=None, cwd=None):` runs `[sys.executable, "-B", os.path.join(T, tool), "--root", str(root)] + args` via subprocess, returns (returncode, text).
- Small test quoted verbatim, test_token_tools.py::test_trim_lines_and_read_lines_width:
```
def test_trim_lines_and_read_lines_width():
    import io
    sys.path.insert(0, T)
    import trim
    data = b"x" * 1000 + b"\n" + "\u00e9".encode() * 900 + b"\nok\nlast"
    cut5 = ["x" * 5 + "...", "é" * 5 + "..."]
    assert trim.trim_lines(trim.read_lines(io.BytesIO(data), 5), 3) == ["[trimmed 1 of 4 lines]", cut5[1], "ok", "last"]
```
- Fixtures: pytest tmp_path (test_token_tools::test_trim, every run through --root <tmp_path>); test_budgets.py has an autouse fixture `clean_env(monkeypatch)` and a module-scoped `world(tmp_path_factory, steps)` building git repositories; helper `put(root, files)`.
- forge/tests/conftest.py (10 lines): no fixture function; it only sets GIT_CONFIG_COUNT/KEY/VALUE env entries (maintenance.auto false, gc.auto 0) at import. Names provided: none.
- Test header: first line `# card: <id>` (test_budgets.py `# card: C1-2`, test_token_tools.py `# card: C1-4`, conftest.py `# card: L-662XHI`).

a3. forge/ci-jobs.json.
- Row keys (ci.py::check_fields, FIELDS and OPTIONAL): required `id` (job id, ID_RE [a-z0-9_-]+; reaches $GITHUB_OUTPUT), `command` (a shell line; tokens {base} {head} {range} {share} {module} {exit} filled in run path), `card` (non-empty string), `state` (built | not_built). Optional `local` (JSON bool; false = not run under --local or FORGE_CI_LOCAL=1, i.e. pre-push), `runner` (ubuntu-latest | windows-latest), `group` (matrix entry id, default own id: ci.py::entry_of), `setup` (list of go, pip), `feed` (object with keys row, before, run, after, command; source row's single run on Actions).
- Row count: 33 (grep of rows; positive control: `"state": "built"` matched 33; `"state": "not_built"` matched 0). `"local": false` on 19 rows.
- Row quoted, a tool check (forge/ci-jobs.json::size):
  {"id": "size", "command": "python -B forge/tools/size_ratchet.py", "card": "C1-2", "state": "built", "group": "quick-a", "setup": []}
- Row quoted, local false (forge/ci-jobs.json::install-smoke):
  {"id": "install-smoke", "command": "python -B forge/tools/install_smoke.py", "card": "C1-8", "state": "built", "local": false, "setup": ["go"]}
- Readers: forge/tools/ci.py::load (reads forge/ci-jobs.json at run time), parse_rows, matrix (prints count/include JSON, writes $GITHUB_OUTPUT), check, main. forge/tools/size_ratchet.py::items calls ids(root, rev, "forge/ci-jobs.json", "ci:") (each row id counted as item `ci:<id>`). forge/hooks/git/pre-push runs ci.py (child env FORGE_CI_LOCAL=1). .github/workflows/ci.yml job `list` runs `python -B forge/tools/ci.py matrix ...` and `check`; job `matrix` runs `ci.py --only "$JOB_ID"`. The workflow is NOT generated: it reads the list at run time, and its header says the list is the only job list. A new row therefore becomes a CI job with no workflow edit. Grep for ci-jobs (non-test, non-archive) also hits CLAUDE.md, forge/TESTING.md, forge/COORDINATOR.md, forge/calibration.md (prose), forge/tools/crap_ratchet.py (prose in docstring), forge/tools/dispatch.py (text only).

a4. forge/mechanisms.json.
- Row keys: `id`, `protects`, `origin`, `cost`, `pays`, `detector`, `skip` (seven; all 146 rows match this key sequence by a regex count of 146). The six answers are size_ratchet.py::KEYS = ("protects", "origin", "cost", "pays", "detector", "skip").
- Row count: 146 (`^\{"id": ` lines; the wrapper line 1 is `{"rows": [`).
- Tool row, forge/mechanisms.json for id "forge/tools/trim.py": `{"id": "forge/tools/trim.py", "protects": "run output is cut to its last N lines plus the lines a --keep pattern matches before it enters a context, with a marker that says what was dropped (card C1-4).", ...` (origin, cost "93 nonblank lines of code; one pass over the text per use", pays, detector "none -- calibration check K5 ...", skip "on discipline alone -- no hook or job calls trim.py ..." follow; quoted in part).
- CI row, forge/mechanisms.json id "ci:size": `{"id": "ci:size", "protects": "the size ceilings of forge/budgets.json and the six mechanism answers of every item turn CI red when exceeded or missing (cards C1-2, B16).", ...` (rest of row: origin, cost, pays, detector, skip).
- Which function decides a new item: forge/tools/size_ratchet.py::items. Counted items: files matching MECH globs at HEAD (ratchets.tree_names, the committed tree): "forge/tools/*.py", "forge/hooks/*.py", "factory/tools/*.py", "factory/hooks/*.py", "measure/tools/*.py", "forge/hooks/git/*", "forge/tools/*.sh", "forge/hooks/*.json", "forge/*.json", "forge/*.yaml", "factory/data/*.yaml", ".github/workflows/release.yml", ".github/workflows/board-data.yml"; the directory of any .go file under factory/tools, factory/hooks, factory/cmd, forge/tools; settings hook commands of .claude/settings.json (hooks()); `ci:<id>` per forge/ci-jobs.json row; `gate:<id>` and `view:<id>` per factory/data/gate-rules.yaml and dashboard.yaml. Not counted: .claude/skills, forge/tests, *.md. glob() is fnmatch with the same count of "/" (direct children only).
- Output and exit: owed() prints `mechanism rows: N of M items answered`, then for each new gap `new: mechanism::<item> no complete row in forge/mechanisms.json: lacks <keys>` (ratchets.finding), and `ignored: mechanism row ... names no item` for rows with no item; returns 1 when a gap is new versus the base, or when the rows file is deleted while the base holds it. A malformed rows file is ratchets.Refuse (exit 2): `must be {"rows": [{"id": "<item>", ...}]}`. answered(): a blank answer, one starting `not found`, or a detector starting `none` is NOT answered (so a `detector: "none -- ..."` row leaves a gap; many existing rows do). owed() runs only when the base holds forge/budgets.json; else `mechanism lines not judged`. A missing row on a new item is therefore exit 1 with the finding line; the measure itself never prints a verdict for it.

a5. forge/budgets.json and size_ratchet.py.
- Rows counting forge code or tools (quoted verbatim):
  "forge_code": {"unit": "nonblank_lines", "paths": ["forge/tools/**/*.py", "forge/hooks/**/*.py", "forge/board/**/*.py", "measure/tools/**/*.py"], "ceiling": null}
  "factory_code": {"unit": "nonblank_lines", "paths": ["factory/tools/**/*.go", "factory/hooks/**/*.go", "factory/cmd/**/*.go"], "ceiling": null}   (Go, not forge)
  "mechanisms": {"unit": "mechanisms", "ceiling": null}
- Test files: not counted in forge_code (forge/tests is outside its globs); size_ratchet.py's figure line prints `tests: N lines, product: P lines` (TESTS = forge/tests/**/*.py, PRODUCT excludes tests), never a verdict.
- A new forge/tools/<new>.py: counted by forge_code (nonblank_lines; open row: ceiling null, "measured only", W-226) and is a mechanisms item (needs a row with the six answers). Its test in forge/tests/: counted by no budgets row. Measurement uses ratchets.files_of (a disk glob, so untracked files count), items() uses the committed tree.
- A new forge/<x>.json: counted by no budgets row (rows' paths: CLAUDE.md, .claude/agents/*.md, forge/COORDINATOR.md, forge/BOOT.md, forge/specs/*.md, AGENTS.md, forge/TESTING.md, the Go and Python globs above, factory/data/gate-rules.yaml); it IS a mechanism item via "forge/*.json" in MECH.
- Recorded value of forge_code: not found: no non-archive file holds a number for it (ceiling null). Only size_ratchet.py run prints it; not run here (no shell).
- `ratchet-raise:`: defined in forge/tools/ratchets.py::RAISE_RE = `r"^[ \t>]*ratchet-raise: (\S+) (\S+) -- (\S+)[ \t\r]*$"` (multiline). Read in ratchets.py::judge_raises over the commit messages of `base..HEAD` (`git log`); each needed key (grown ceiling, changed unit or paths, removed row, lower floor; size_ratchet.py::raised) needs a line `ratchet-raise: budgets.json <row> -- <W-n | D-n>` whose id resolves to a record. Called from size_ratchet.py::run and universality.py. Mentioned as the rule in .claude/skills/boot-diet/SKILL.md.

a6. forge/tools/refs.py.
- Card line of a code file: code_kinds row `"glob": "**/*.py", "comment": "#"` (forge/refs.json), so every tracked .py file (tools and tests alike) needs `# card: <id>` within the first 3 lines. refs.py::card_ids_of: the line must start with the comment, and Forms.line must match the rest. Regex as built from refs.json card_id `A<n> | B<n> | C<d>-<n>`: `card:\s*((?:A\d+|B\d+|C\d-\d+|L-[0-9][A-Za-z0-9]*)(?:\s*,\s*(?:A\d+|B\d+|C\d-\d+|L-[0-9][A-Za-z0-9]*))*)(?:\s*$|\s*[(;.:]|\s+--)`. Missing line: red `no `# card: <id>` line in the first 3 lines`. An id needs exactly one heading `^### (A\d+|B\d+|C\d-\d+) ` in forge/specs/*.md or forge/archive/ (refs.py::card_index); an L-<n> id must be in the work list (worklist.py ids). Only tracked files are read (git ls-files): an untracked new file is not checked until added. Skipped if its sha256 in SOURCES.md is frozen.
- Spec under forge/specs/*.md (refs.json scan row, not frozen): line references `<alias>:<n>` (aliases from spec file names plus refs.json line_ref_aliases audit, v1.10) and `<name>.<ext>:<n>` are red when new; card ids must resolve exactly once; `plan <h>` keys must resolve once in the plan copy (words.plan_key_ok); L-tokens must be well-formed and in the work list; two `- status:` lines in one card are red (status_findings); copy edited without a legacy row is red. Not checked for a spec: `- owns` paths (only used by card_states for `cards`), backticked paths (path_scan covers forge/BOOT.md, forge/rule-origins.md, CLAUDE.md, .claude/agents/*.md, forge/COORDINATOR.md, forge/TESTING.md only).
- A new tool's text is not scanned by refs (its only check is the card line); `refs.py cards` lists cards with owns under CODE_DIRS and no code file naming them.

a7. forge/tools/universality.py: scans factory/tools, factory/hooks, factory/cmd for every name of forge/universality-names.json (NAME_ROOTS; case-insensitive, camelCase-bounded); factory/data for forms (result_place, level, severity, doc_heading) and the default_of marker; all of factory/** (TEXT_ROOT, SCOPE = factory/**) for Cyrillic U+0400-U+04FF. It does not read forge/tools (grep `forge/tools|forge/` in universality.py: only the REL path and the Names docstring). Word "factory": grep (case-insensitive) in forge/tools gave hits only as string literals, comments and paths in carry.py, dispatch.py, factory_build.py, go_checks.py, and others (first 60 hits shown, truncated); no check was found that scans forge/tools for the word "factory": refs.py CODE_DIRS and size_ratchet GO_ROOTS name factory/ and forge/tools/ as roots of counted code, not as word scans. Positive control for the universality grep: NAME_ROOTS/TEXT_ROOT hits present.

a8. forge/siblings.md: one axis.
- "1 one road for one action (old SIBLING_MAP axis 34)" — what ties: "every place that does the same action: a hook and the tool it calls, a script and its copy, a writer and a second writer of one store". Caught case cell cites a dev1.jsonl location and calibration row 42. The file ends with `carry: FR-103`.

a9. forge/tools/dispatch.py constants, verbatim:
MECHANISM = ("CLAUDE.md", "AGENTS.md", ".claude/agents/", ".claude/skills/", "forge/*.md", "factory/RULES.md", "forge/tools/",
             "forge/hooks/", ".github/workflows/")
READER_ROOTS = ("forge/", "factory/", ".claude/", "measure/tools/", ".github/", "CLAUDE.md", "AGENTS.md")
RECORDS = ("forge/specs/", "forge/owner-words.yaml", "forge/worklist.yaml", "logs/journal/")

Memory: consulted (index only); no note bore on this task; nothing from memory is used in this digest.

Trail:
- Glob: forge/tools/** ; forge/*.json ; .github/workflows/* ; forge/tests test globs (`**/{test_*.py,*_test.py,conftest.py}`); forge/tools/**/*.py tool list.
- Read: forge/tools/trim.py (1-150); forge/tools/refs.py (1-400, 415-514, 560-631); forge/tools/ratchets.py (via Grep only); forge/tools/size_ratchet.py (1-245); forge/tools/ci.py (1-137, 229-290, 407-420); forge/tools/universality.py (1-80); forge/tests/conftest.py; forge/tests/test_budgets.py (1-90); forge/tests/test_token_tools.py (1-60); forge/ci-jobs.json (1-60); forge/mechanisms.json (1-40, 48-55); forge/budgets.json; forge/refs.json (1-32, 400-426); forge/siblings.md; forge/tools/dispatch.py (630-641); .github/workflows/ci.yml (1-115).
- Grep: `^def |^class |^[A-Z_]+ = |argparse|...` on forge/tools/refs.py; `"code_kinds"|"glob"|"comment"` and `card_id|path_scan|...` on forge/refs.json; `def root_of|def base_of|...` and `RAISE_RE|def verdict|...` on forge/tools/ratchets.py; `ratchet-raise|def verdict|...` repo-wide (archive excluded); `forge_code|forge/tools/\*\*/\*\.py` repo-wide; `"local": false` and `"state": "built"|"not_built"` counts on forge/ci-jobs.json; `ci-jobs|LIST_REL|runs_locally|ci_lines` repo-wide (excluding tests, specs, logs, measure, archive); `ci-jobs` repo-wide; `ci\.py|ci-jobs|ci_lines|def ci_named` on dispatch.py (head 10 only, not reported); `ci-jobs|ci\.py` on crap_ratchet.py; `ci-jobs|mechanisms\.json` on size_ratchet.py; `^\{"id": ...` counts and `"id": "(forge/tools/...|ci:...)"` on forge/mechanisms.json; full-key-sequence regex count on forge/mechanisms.json (146); `forge/tools|forge/|NAME_ROOTS|...` on universality.py; `factory` (case-insensitive) on forge/tools (60-hit head).
- Hooks: forge/hooks/git/pre-push (Grep of ci.py mentions only).

Not done:
- No shell: no tool run (not size_ratchet, refs, ci.py, pytest); no measured value for forge_code; no environment check. No edit made, so no verification run is due.
- refs.py 400-415 (base_findings) not read; ratchets.py, words.py, journal.py, worklist.py only through grep hits; RAISE_RE and judge_raises body read only as grep excerpts.
- The 146 mechanism rows were checked by key sequence and by the tool/CI ids named; the text of the other rows was not read.
- The grep for `factory` in forge/tools stopped at 60 hits; the rest unread.
- dispatch.py: only the three constants (a9) were read, as asked; the ci-jobs hits in it were noted by grep, not read.
- No accept/reject run (per duties); no verdict on the merits (per non-goals): facts only.
