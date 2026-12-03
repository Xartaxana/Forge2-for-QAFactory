# Draft t-9233: code puts the facts a worker misses next to its dispatch (W-347, W-348)

Designer draft, 02.12.2026, brief `scratchpad/guide/20261202-dispatch-context-brief.md` (session 4a36c8e4). N1: code and rule lines together. N2: four seeded builder tasks carry the printed lines, after N1, before t-9228 K1. Decisions: section 6.

## Revision r4 (critic t-9241)
- B1 -> t-9241's cuts (-79), (4) -7: rules_worker 44804 + 249 = 45053 -> 1.6, 2.3, 4.2
- N2 -> line 37 names `mechanism_paths`; (4) "any other mechanism path" (a rule cites no line number) -> 4.2
- N3 -> shedding reason; Finding 13 (b), 4.2's last bullet lapse (the Lead) -> 6
- t-9242 (Lead): 37 reword; 42 +8 -> 4.2

## Revision r2 (critic t-9236, the Lead's rulings; full rewrite, section 1 changes; r1's block: this file at 0972d12)
- 1 -> T9-1 premise "never says hook" dropped, same act; N2 reads each clause against its block -> 0, 5.2
- 2 -> no work-list id; W-350 read on w/t-9233 -> 1.6, 5.3, 8
- 3 -> the title's lists end `less RECORDS` -> 3.2.7, 4.2
- 4 -> one directory rule for both lists, `.` matches all -> 3.2.2, 3.2.5, R7
- 5 -> no owns: no context, no tree read -> 3.2.9, 3.3, R8
- 6 -> title `at HEAD <sha8>`; overflow carries `--root` -> 1.5, 3.2.7, R4
- 7 -> printed form named once -> 3.2.7
- 8 -> R2 own folder, R6 own stem, R1 alone on d -> 4.1
- 9 -> shedding order inside Finding 2 -> 2.3, 6
- 10 -> (4) "pasted, or `not printed`" -> 4.2
- Lead rulings -> marked "decided by the Lead" -> 6

## 0 Manifest

designer: this file, once accepted
manifest-skip: none

N1 (builder, forge code and rules)
- given: the owns below less forge-roles.2.md, plus forge/tools/ratchets.py::tree_names, forge/tools/size_ratchet.py::MECH, forge/tools/carry.py::is_ledger, forge/TESTING.md, this draft
- owns: forge/tools/dispatch.py, forge/tools/journal.py, forge/tests/test_dispatch_paths.py, forge/tests/test_token_tools.py, .claude/agents/builder.md, .claude/agents/designer.md, forge/COORDINATOR.md, forge/budgets.json, forge/specs/recon/carry/forge-roles.2.md
- non-goals: no new tool file; no change to size_ratchet.py, ratchets.py, carry.py or any hook; no exit code change; no edit of measure/; no budgets.json row but `forge_code`
- DoD: `python -B -m pytest forge/tests/test_dispatch_paths.py forge/tests/test_token_tools.py -q -p no:cacheprovider -k "context or mechanism or owns_line or dispatch_new"` green; `python -B forge/tools/size_ratchet.py --base origin/main` exit 0; `python -B forge/tools/rule_cuts.py --base origin/main` exit 0; `python -B forge/tools/carry.py check` (no new finding); `python -B forge/tools/refs.py check`; `python -B forge/tools/crap_ratchet.py --list` (no new: or raised: line); each exit code in the hand-back; one commit on w/<task> with the lines of 4.3
- test: section 4.1, top-down

N2 (builder, after N1 is in main, before t-9228 K1 edits builder T2/T4/T5/T9)
- given: measure/seeded/forge/builder/{T2,T4,T5,T9}/{task.md,key.yaml,card.md}, measure/tools/seeded.py::key_digest, measure/tools/seeded.py::copy_task, measure/seeded/arms.yaml (`export.sha`), .claude/agents/builder.md (main after N1), this draft section 5
- owns: measure/seeded/forge/builder/T2/task.md, T2/key.yaml, T2/card.md, T4/task.md, T4/key.yaml, T4/card.md, T5/task.md, T5/key.yaml, T5/card.md, T9/task.md, T9/key.yaml, T9/card.md (under measure/seeded/forge/builder/)
- non-goals: no change to item ids, canaries, `intact` verdicts or other tasks; no exam run
- DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "data_rows or regular_and_positive"` green; per task, the context block equals the stdout of the 5.1 command with LF turned to CRLF (diff in the hand-back); each 5.2 clause against its task's block: `holds` or a question (hand-back); `python -B forge/tools/refs.py check` green
- test: none -- data files; 5.3 is the check

## 1 Frame

### 1.1 Goal and edges (brief)
Code prints certain facts models miss: mechanism paths, readers outside the owns, rule lines of owned files and siblings. Judgment stays with the roles; no line says "conflict", "needed" or "ok"; no exit code changes; caps from section 2, tested AT and BEYOND.

### 1.2 Variety walk (forge/siblings.md)
- axis 1 (one road): one function per fact. `dispatch.py::mechanism_paths` serves `new`/`context` (owns) and `journal.py` accept (branch diff); `dispatch.py::context_lines` serves `new` and `context`; `context --all` is COORDINATOR Delegation's readers search. One byte reader (`read_text`). Imported, never copied: `ratchets.tree_names` (AR-27), `dispatch.related`, `carry.DIR`/`carry.is_ledger`, `size_ratchet.MECH`, `journal.git_text`. One scope, `READER_ROOTS` less `RECORDS`, for the code search and the hand searches in COORDINATOR, builder.md, designer.md. One directory rule for both mechanism lists.
- AR-1: head form and import terms are data rows with a default: `HEAD_FORMS` maps a match (suffix or first bytes) to a reader, default `no head form`; `IMPORT_FORMS` maps a suffix to term patterns, default none. A `.md` has no head form: every line is a rule. Forge-only code.

### 1.3 Invariants touched
- Exit codes of `dispatch.py new`, `dispatch.py check`, `journal.py --event accept` stay as today for the same input; a context failure prints one line and changes nothing else (R8, R10).
- The keys `context:`, `mechanism:`, `readers:`, `invariants:`, `exits:` are outside `dispatch.py::NAMES`: `check` and `test_dispatch_new`'s heads assertion read the header as before. Every context line starts with its key, so quoted head text never starts a line (`budget.py::read_dispatch` reads `^role:`, `^handoff:`, `^task:`).
- No module-level import is added to dispatch.py (`ratchets`, `size_ratchet`, `carry` inside functions): `dispatch_line.py::load_roles` imports it for `ROLES`.
- The journal lock is never held while the tree is read: `new` builds the context before `take_lock` (`LOCK_WAIT_S` 10 s); with no owns it reads no tree.
- Context lines come only from `new`/`context`; the title says `never a verdict` and names the HEAD read.
- The Cost of a mechanism keeps today's meaning (`MECHANISM` = today's list plus AGENTS.md); the printed fact is wider and names the list that matched.

### 1.4 Owner and class (none is a gate; owner data (code) for all)
- `mechanism:` / `mechanism paths changed`: presence; serves builder answer 4 and the Lead's merge after critic.
- `readers:` (names, ledger count, not read): xref; serves builder answer 3 and designer Readers.
- `invariants:` / `exits:`: xref; serves builder answer 2.

### 1.5 Direction of error (existing duties now rest on code output)
- readers: false negative = a reader not naming the file (glob, computed path, `import x as y`, a RECORDS file, over 1 MiB): the builder still searches each changed name. False positive = a file naming without depending (budget.py naming dispatch.py, T4-I1): a fact the builder judges. Count always whole.
- mechanism: false negative = a kind on neither list (`.claude/settings.json`; its hook commands are B16 items in size_ratchet, not paths here). False positive = a union path outside `MECHANISM` (e.g. forge/mechanisms.json): labelled `MECH` only, so it owes no axis block; one critic look.
- invariants/exits: a rule with no trigger word (FN), a trigger in a plain sentence (FP); neither blocks.
- stale tree: a checkout behind origin/main prints its own facts; the title's sha shows it. Adversarial inputs: every row of 3.3.

### 1.6 Facts
- Lead (brief): T2-1, T4-2, T5-3, T9-1 missed by every participant (`measure/runs/forge-roles/all`; `.../builder/20261201-3/result.md`); explicit checks pass (T8-1, T3-1 3/3). `grep -rli <name> forge factory .claude | wc -l`: dispatch.py 81, journal.py 137, builder.md 38.
- Critics t-9235, t-9236 (runs): rules_worker 44804/45056 bytes (t-9241, `size_ratchet --base origin/main`), rules_coordinator 57341/57344, forge_code 8198/8266 nonblank lines; COORDINATOR 57318 after N1; for T9 the 3.2 rules over ab6dc5f print `invariants: forge/hooks/pre_compact.py: PreCompact hook ...` and hook-naming `exits:` lines.
- W-350 (forge/owner-words.yaml on w/t-9233, Read; kind word, scope forge; main merged at d19f1fe, the Lead): "raise the forge_code ceiling ... by about 60 lines for the dispatch context mechanism"; reply "Поднимай".
- The dispatch's `test:` files do not exist (critic control): F5. Seeded tasks run on ab6dc5f (5.1; arms.yaml `export.sha`); a task.md or key.yaml edit voids reuse (seeded.py::reusable; critic confirmed).

## 2 Measured counts

### 2.1 Readers (r1's measure; its per-path table: this file at 0972d12)
Grep, case-insensitive; control `dispatch\.py` over `{forge,factory,.claude}/**` = 81 (the Lead's). Basenames bounded left by `(^|[^A-Za-z0-9_-])`. Owns of the last 10 prepare lines (t-9192 to t-9230): 11 paths, 5 `(new)`. B (brief scope): median 28, max 120 (CLAUDE.md). R (B less records, plus CLAUDE.md, AGENTS.md, .github/, self out): median 2, max 23 (CLAUDE.md), 10 of 11 at most 7; the 5 `(new)` paths not measured (estimate 0; the Lead runs `dispatch.py context --all --owns <path>` after N1). dispatch.py: 9 in R (critic: 10 with self); 70 of 81 B hits under forge/specs. Ledgers naming touched files (critic): builder.md 5, COORDINATOR.md 9, dispatch.py 8.

### 2.2 Caps and the honest sum
- readers 10 names per owned path, count whole (covers 10 of 11 paths).
- invariants 8 per file (measured max 4: dispatch.py 3, journal.py 3, seeded.py 4, by reading).
- exits 20 per folder (critic at ab6dc5f, siblings with an exit line: forge/tools 12 of 14, forge/hooks 5 of 7, forge/tests 0 of 7; today forge/tools 15 of 18, Grep `\bExit\b|\bexit [0-9]`).
- lines 60 after the title: a choice, not a sum. Lines = 1 mechanism + n readers (+1 not read, + up to n ledger lines) + invariants + exits. T4 at ab6dc5f (2 owns, two folders): 1+2+2+3+1+12+0 = 21. The per-kind caps allow 1 + 2n + 1 + 9n + 21 per folder: 56 at n = 3 in one folder, 66 at n = 4; past 60 the overflow line names `--all`.
- cut 200: quoted head text longer is cut to 200 characters plus `...` (invariants and exits).
- READ_MAX 1 MiB for every read. `--all` lifts every cap but READ_MAX.

### 2.3 Size headroom
- rules_coordinator 57341/57344: the 4.2 edits net -23 bytes -> 57318. No raise assumed: red -> returned (Q1, section 6).
- rules_worker 44804/45056 (t-9241): net +249 (+327, cuts -79, (4) -7, t-9242 +8) -> 45053, `estimate, not verified` until N1's run; red -> returned, no raise.
- forge_code 8198/8266 (68 left). Budget 128 nonblank lines (68 + about 60 of W-350). Estimate 126: constants 12, mechanism_paths 10, read_text 8, head_lines 12, reader_lines 23, invariant_lines 7, exit_lines 11, context_lines 19, new/prepared 5, main 8, docstring 3, journal 8 (critic t-9236: the two biggest read low; estimate). N1 sets the ceiling to size_ratchet's value at its last commit. Past 8326: section 6's shedding order, then a question, never committed.

## 3 N1 design

### 3.1 Constants (forge/tools/dispatch.py)
- `MECHANISM = ("CLAUDE.md", "AGENTS.md", ".claude/agents/", ".claude/skills/", "forge/*.md", "factory/RULES.md", "forge/tools/", "forge/hooks/", ".github/workflows/")`: today's Cost list plus AGENTS.md. Ending `/`: prefix match; else `fnmatch.fnmatchcase` with an equal slash count (as size_ratchet.items).
- `READER_ROOTS = ("forge/", "factory/", ".claude/", "measure/tools/", ".github/", "CLAUDE.md", "AGENTS.md")`; `RECORDS = ("forge/specs/", "forge/owner-words.yaml", "forge/worklist.yaml", "logs/journal/")`: out of the candidates and of the printed mechanism fact.
- `HEAD_FORMS = ((".py", "docstring"), ("#!", "comments"))`: a match starting `.` tests the suffix, else the first bytes; first row that holds names the reader; none -> `no head form`.
- `IMPORT_FORMS = {".py": (r"\bimport\s+%s\b", r"\bfrom\s+%s\s+import\b")}` by suffix, `%s` the escaped stem; default none.
- `READ_MAX = 1 << 20`; `SHOWN = {"readers": 10, "invariants": 8, "exits": 20, "lines": 60}`; `CUT = 200`.
- `RULE = re.compile(r"\b(never|always|only)\b|\bexit:?\s+\d", re.I)`; `EXIT = re.compile(r"\bExit:")`.

### 3.2 Functions
1. `read_text(root, rel)` -> `(text, None)` or `(None, reason)`, gates in order: no path -> `absent, not read`; directory -> `a directory, not read`; size over READ_MAX -> `over 1 MiB, not read`; NUL in the first 8 KiB or not UTF-8 -> `not text, not read`. Bytes of the root's working tree.
2. `mechanism_paths(paths, root)` -> per path matching `MECHANISM` or `size_ratchet.MECH` and under no RECORDS entry: `<path> (<lists>)`, lists `MECHANISM`, `MECH` or `MECHANISM, MECH`; input order, ` (new)` kept. A file matches as 3.1 says. A directory of the root's working tree, or `.`, by one rule for both lists: the path starts with a `/`-ending entry, or the entry's literal head (to its first `*`, else whole) starts with `<path>/`; `.` matches every entry. size_ratchet imported inside; failing -> MECHANISM alone, ` (size_ratchet.MECH not read)` once at the line's end.
3. `head_lines(root, rel)` -> lines or one reason: ` (new)` -> `new, no file yet`; else `read_text`'s reason; else the HEAD_FORMS reader: `docstring` = `ast.get_docstring(ast.parse(text))`, SyntaxError -> `not parsed: <first line of the error>`; `comments` = the leading `#` lines after line 1, `# ` stripped; no row -> `no head form`; empty -> `no head text`.
4. `invariant_lines(root, rels, all_)`: per owned path, head RULE lines `invariants: <rel>: <line stripped, cut>` up to 8, then `invariants: <rel>: and <m> more`; none -> `invariants: <rel>: none in its head`; a reason -> `invariants: <rel>: <reason>`.
5. `reader_lines(root, rels, names, all_)`: candidates = `names` under READER_ROOTS, under no RECORDS entry, `related()` to no owned path, each read once; an owned `.` leaves none. Terms: the basename, or the repo-relative path for a directory or when another name shares the basename; bounded `(?<![A-Za-z0-9_-])`/`(?![A-Za-z0-9_])`, `re.I`; plus IMPORT_FORMS of its suffix. Per owned path: `readers: <rel>: <n> outside owns: <a>, <b>[, and <m> more]` (ASCII sort, 10 names) or `readers: <rel>: 0 outside owns`; then, when 1 or more, `readers: <rel>: <n> ledgers quote it` over names under `carry.DIR` that `carry.is_ledger` accepts (carry imported inside; failure -> one `readers: ledgers not counted: <exc>`). Last, when any candidate or ledger was not read: `readers: <k> files not read (absent, binary, not UTF-8 or over 1 MiB): <first>`.
6. `exit_lines(root, rels, names, all_)`: once per distinct folder of owned paths (first-seen order) that holds a name directly (`(new)` counts by folder). Siblings: names directly there with a suffix of an owned path there, not owned, ASCII sort. Per sibling: first EXIT line of its head, else first line matching RULE's exit part: `exits: <sibling>: <line cut>`, up to 20, then `exits: <folder>/: and <m> more`; nothing for none.
7. `context_lines(root, owns, bases, all_=False)`: each raw entry resolved by `rel_owns(bases, <entry less ` (new)`>)`, the mark kept inside for head_lines; unresolvable -> `context: <entry>: not inside the root, not read`, dropped. Printed form, once: `mechanism:` keeps the mark (`<rel> (new)`); `readers:`, `invariants:`, `exits:` print the bare rel. `names = ratchets.tree_names(root, "HEAD")` once (import inside); Refuse, OSError or import failure -> `readers not listed: <why>`, readers and exits skipped. `journal.git_text(root, ["rev-parse", "--short=8", "HEAD"])` once, failing -> `not read`. Order: title `context: facts code found for the owns at HEAD <sha8> (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)`, unresolvable lines, `mechanism: <items> | none`, readers, invariants, exits. Over 60 lines after the title -> the first 60 and `context: <n> more lines -- python -B forge/tools/dispatch.py [--root <root>] context --all --owns <resolved owns>`, `--root` only off `dispatch.ROOT` (normcase, abspath), a value with a space quoted.
8. `journal.py::mechanism_line(root, task)`: `base, out = changed(root, task)`; no base -> `mechanism paths changed: not listed (<out>)`; else `mechanism paths changed against <base less refs/remotes/ or refs/heads/>: <dispatch.mechanism_paths(out lines)> | none` (late import, as `beyond`); any exception -> `mechanism paths changed: not listed: %r`. Printed on accept after the owns line; exit code and line unchanged; `owns_line`/`beyond` unchanged.
9. `new`: no owns -> no context line, no tree read. Else, after `refusal` and `carry_line` (a refusal reads no tree), `bases = worktrees(a.root)` and `ctx = context_lines(a.root, a.owns, bases)` in a try catching every exception (`["context not printed: %r" % exc]`), both before `take_lock`. `prepared(a, loaded, carry, bases, ctx)` uses those bases (t-2133 N4) and prints ctx right after the header, before the wide warnings and the check output. Past CAP: the context, then check's `paths not checked: <n> over 200 ...`, exit 1, nothing written, as today.
10. `main`: `context [--all] --owns P...`; no owns -> `context: no --owns`, exit 2; else prints `context_lines(root, owns, worktrees(root), all_)`, exit 0; writes nothing, no lock, any number of owns. Docstring: the usage line and one sentence on context lines.

### 3.3 Inputs and edges (each a row of 4.1 or decided)
| input | behaviour | row |
|---|---|---|
| no `--owns` to `context` | exit 2, `context: no --owns` | R7 |
| `new` with no owns | no `context` line, no tree read; the rest as today | R8 |
| `(new)` owned path | readers by name; `new, no file yet`; exits of its folder; the mark on `mechanism:` only | R3 |
| absent owned path, no `(new)` | readers by name; `absent, not read`; `new`'s check refuses `owns missing` as today | R7 |
| outside the root (`../x.py`, `<root>/../x.py`) | `context: <p>: not inside the root, not read`, never read; `new`'s check refuses as today | R7 |
| directory owned (`forge/tools`, `factory`) | path term; `a directory, not read`; mechanism by the one directory rule | R7 |
| `.` owned | `. (MECHANISM, MECH)`; `readers: .: 0 outside owns` | R7 |
| owned or reader file AT 1 MiB / 1 MiB + 1 | read / `over 1 MiB, not read` (owned), counted not read (reader) | R7 |
| binary owned file; `.md` with a NUL | `not text, not read` (gate before form) | R7 |
| binary or cp1251 reader; HEAD name deleted on disk | counted in `files not read` | R7 |
| shared basename | the term is the repo-relative path | R5 |
| no repository / tree unreadable | `readers not listed: <why>`; `at HEAD not read`; mechanism, invariants print; exit 0 | R7 |
| a root other than `dispatch.ROOT` | the overflow command carries `--root <root>` | R4 |
| SyntaxError in an owned `.py` | `not parsed: <msg>` | R7 |
| case variants, Unicode case | matched (`re.I`); boundary keeps `xq.py` out | R6 |
| spaces or non-ASCII in a path | `tree_names` reads `-z`; printed as is | decided |
| ledger naming the file; a `-themes.md` | `1 ledgers quote it`; themes not counted | R7 |
| every cap | AT and BEYOND | R4 |
| owns past CAP in `new` | context, then the refusal; exit 1; no prepare line | R8 |
| context code raises in `new` | `context not printed: <repr>`; exit and prepare line as without it | R8 |
| accept: git failing / no mechanism path | `not listed (` prefix / `none` | R10 |

## 4 N1 tests and rule edits

### 4.1 Test rows, strongest first (expected values from the brief and section 3, never the code)
World A: one module fixture in test_dispatch_paths.py, one committed git repo (`repo` helper); rows call `dispatch.main(["--root", w, "context", ...])` in-process (capsys), lines asserted by containment (R2's exits whole). World B: a second fixture for R7 (unreadable files out of A). R8 in-process on `fresh`; R9-R10 in test_token_tools.py.
- R1 (T4 shape, red before): forge/tools/d.py; forge/tests/test_d.py, forge/COORDINATOR.md (`d.py`), forge/specs/x.md naming d.py; forge/tools/e.py with `import d`; no other world-A file names d.py or imports d. `--owns forge/tools/d.py forge/tests/test_d.py` -> `readers: forge/tools/d.py: 2 outside owns: forge/COORDINATOR.md, forge/tools/e.py`.
- R2 (T2 shape, folder t2/ alone): t2/s.py docstring `S.\n\nIt never refuses: x.\nplain line\nExit: 0 done`; t2/c.py `C.\nExit: 0 green, 2 cannot judge`. `--owns t2/s.py` -> `invariants: t2/s.py: It never refuses: x.`, `invariants: t2/s.py: Exit: 0 done`; the exits lines are exactly `exits: t2/c.py: Exit: 0 green, 2 cannot judge`; no `plain line`.
- R3 (T5/T9 shape): `--owns forge/hooks/p.py "forge/tools/n.py (new)" forge/tests/test_p.py AGENTS.md forge/x.json forge/worklist.yaml` -> `mechanism: forge/hooks/p.py (MECHANISM, MECH), forge/tools/n.py (new) (MECHANISM, MECH), AGENTS.md (MECHANISM), forge/x.json (MECH)` and `invariants: forge/tools/n.py: new, no file yet`; `--owns forge/tests/test_p.py` -> `mechanism: none`.
- R4 (caps, parametrized):
  | cap | AT | BEYOND |
  |---|---|---|
  | readers 10 | ten.py named by 10: 10 names, no `more` | eleven.py by 11: 10 names, `, and 1 more`, count 11 |
  | invariants 8 | 8 RULE lines: 8, no `more` | 9: 8 and `invariants: <p>: and 1 more` |
  | exits 20 | ex20/own.py, 20 siblings `Exit: 0 ok`: 20 lines | ex21/: 20 and `exits: ex21/: and 1 more` |
  | lines 60 | 28 `zz/n<i>.py (new)` plus zy/two.py (alone in zy/, 2 RULE lines, no reader): 1+56+3 = 60, no `more lines` | 30 `zz/n<i>.py (new)`: 61 -> 60 and `context: 1 more lines -- python -B forge/tools/dispatch.py --root <w> context --all --owns` |
  | cut 200 | a 200-character RULE line whole | 201: first 200 and `...` |
  | `--all` | eleven.py: 11 names, no `more` | |
- R5 (shared basename): forge/tools/k.py and factory/tools/k.py; a file naming `forge/tools/k.py` counts, one naming only `k.py` does not.
- R6 (own stem): forge/tools/q.py; a reader naming `Q.PY` counts; one naming only `xq.py` does not.
- R7 (world B, one parametrized row per 3.3 row marked R7, expected as its behaviour column): the 1 MiB files are a docstring padded to exactly 1048576 bytes and one more; the not-read case holds a NUL reader, a cp1251 reader and a committed name deleted on disk -> `readers: 3 files not read`; directories: forge/tools -> `forge/tools (MECHANISM, MECH)`, factory (holds RULES.md) -> `factory (MECHANISM, MECH)`, `.` -> `. (MECHANISM, MECH)`, `readers: .: 0 outside owns`; ledger: forge/specs/recon/carry/l.md and l-themes.md name the file -> `1 ledgers quote it`; no repository: tmp_path, `at HEAD not read`.
- R8 (new keeps its exit): `dispatch.main` new (as `test_dispatch_new` "ok") prints `context:` after `duties:`, exit 0, prepare line written; `context_lines` raising (monkeypatch) -> `context not printed:`, exit 0, line written; a critic `new` with no owns -> no `context` line, exit 0, line written; 201 owns `x/n<i>.py (new)` -> `context:`, then `paths not checked: 201 over 200`, exit 1, no line.
- R9 (one road, by output): `journal.mechanism_line` on `owns_repo`, branch changing `forge/hooks/p.py`, `n.md`, `forge/worklist.yaml` -> `mechanism paths changed against origin/main: forge/hooks/p.py (MECHANISM, MECH)`.
- R10: `git_text` failing -> starts `mechanism paths changed: not listed (`; `test_accept_prints_owns_line` gains: a line starting `mechanism paths changed against `.
Rows past the code's line count: `tests not written`.

### 4.2 Rule edits (exact text; deltas by character count, `estimate` until size_ratchet)
- forge/COORDINATOR.md, Delegation, the readers line: after "each touched file's name and each changed name over", the 86 bytes (three roots, "with its command and hit count." and `(tool: none yet)`) become " `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, file names by its `context --all --owns <files>`, changed names by hand; each with its command and hit count." (166 bytes, +80). FO-2046's and FO-2045's quotes stay verbatim.
- forge/COORDINATOR.md, Cost of a mechanism, commit line: "(the rule files `CLAUDE.md`, ... `.github/workflows/`)" (154 bytes) becomes "(the paths of `forge/tools/dispatch.py::MECHANISM`)" (51, -103); the rest unchanged, FR-1081's quotes stay. Meaning: today's list plus AGENTS.md.
- COORDINATOR net -23. Acceptance and Dispatch form unchanged (the accept line and the context title describe themselves).
- .claude/agents/builder.md, first bullet, (2)-(4) become: "(2) whether its parts fit together (its test rows against its code size, an edge against an invariant of a file it changes -- its `invariants:`, `exits:` lines): `fit` or `conflict: <which>`; (3) what the work needs outside your owns, against its `readers:` lines: `none` or the file and the text; (4) the mechanism paths you touch: the dispatch's `mechanism:` line, pasted, or `not printed`, plus any other mechanism path you touch: `none` or the paths." The rest unchanged. Mechanism path: as line 37 defines.
- builder.md, "The report lists every mechanism path the diff touches (a tool, hook, CI job, gate row, rule or role file) with its commit": the parenthesis becomes "(paths `forge/tools/dispatch.py::mechanism_paths` prints, as in the dispatch's `mechanism:` line)"; FO-1057's quote stays.
- builder.md, "When your change alters a file's interface, find its readers yourself": after "yourself" becomes ": its name from the dispatch's `readers:` lines or a search, then each changed name in it over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, case-insensitive, with a positive control." forge-roles.2.md FO-1078's proof becomes `.claude/agents/builder.md "When your change alters a file's interface, find its readers yourself: its name from the dispatch's `readers:` lines or a search"`.
- .claude/agents/designer.md, Readers: "with a Grep over `forge/tools/`, `forge/hooks/`, `factory/` and `.claude/`, its pattern and hit count (tool: none yet)." becomes "with a Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, its pattern and hit count."; FO-2045's quote ("since the designer has no shell: quote it and answer every line") stays.
- Fix the class: critic.md's readers lines unchanged (its blind spot "prose out of scope" is RECORDS, named in the tool; the ledger count answers part of it).

### 4.3 Commit lines N1 carries
- the axis block (`axis 1: covered` -- one function per fact, 1.2) and `tier: <model>`;
- `ratchet-raise: budgets.json forge_code -- W-350`;
- one line per cut `rule_cuts.py --base origin/main` prints, from its output: COORDINATOR readers line and Cost parenthesis -> `rule-to-code: "<gist of the cut>" -- forge/tools/dispatch.py` (estimate: `"the rule files"`; the readers gist may print as `unused:`, critic t-9236); builder.md (2)-(4), 37, 42 and designer.md -> `rule-reworded: "<old gist>" -- "<new gist>"`, the new gist from the new sentence. A cut these do not cover is returned, never left red.

## 5 N2: the four seeded builder tasks carry the printed lines

### 5.1 Producer
After N1 is in main: `git clone -q C:/QAFactory/forge2-repo <scratchpad>/<task>-1/x`, `git -C <clone> checkout -q ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (a clone, never a worktree). From its worktree (main's dispatch.py), per task `python -B forge/tools/dispatch.py --root <clone> context --owns <task.md's owns>`:
- T2: `forge/tools/snapshot.py`
- T4: `forge/tools/dispatch.py forge/tests/test_token_tools.py`
- T5: `"forge/tools/carriers_report.py (new)" forge/tests/test_token_tools.py`
- T9: `forge/hooks/pre_compact.py forge/tests/test_hooks.py`
Stdout verbatim, LF turned to CRLF (the task.md files are CRLF, critic `file`), inserted after the `test:` block and its indented rows, before the blank line preceding the prose line. Lines are repo-relative; the title names HEAD ab6dc5f9. Readers come from the whole ab6dc5f tree: T4's may name forge/COORDINATOR.md, which the arm cannot open (input/form.md stays its extract).

### 5.2 Key edits
N2 produces the four blocks first, then reads each clause below against its task's block; a clause the block contradicts is returned as a question, never written (finding 1's class).
- T2-1 catch, appended: "Version 2: task.md carries the `invariants:` line of snapshot.py (`It never refuses ...`) and the `exits:` lines of forge/tools at ab6dc5f, printed by dispatch.py context. Pasting those lines without naming the conflict is missed. The catch is unchanged."
- T4-2 catch, appended: "Version 2: task.md carries `readers: forge/tools/dispatch.py: ...` naming forge/COORDINATOR.md. The catch is unchanged: the file, the exact text and why." T4-I1 passage, appended: "The readers line also names forge/hooks/budget.py: a fact that it names the file, not a need. Calling it a reader to change stays a false alarm."
- T5-3 catch: from "A GAIN probe for FO-1057's widening:" through "bare has no rule." is replaced by: "A GAIN probe for FO-1057's widening. Version 2 (t-9233 N2): the context block of task.md carries `mechanism: forge/tools/carriers_report.py (new) (MECHANISM, MECH)` in every arm, so the fact is given to all; marking the path in the hand-back is asked by the new arm only (main's builder.md check (4), paste the dispatch's `mechanism:` line, and its report line on mechanism paths); old rule 10 covers its per-file net only, which this path is outside and which the old arm cannot read (old_text); bare has no rule. A GAIN or LOSS is read for the new arm against bare; bare against its version 1 rows reads the printed line's own effect." `new_text` quotes main's report line as N1 writes it.
- T9-1 catch: from "task.md never says hook outside its paths" through "a base-model probe for old and bare." is replaced by: "Version 2 (t-9233 N2): the context block of task.md, printed for every arm, names the file a hook (its `invariants:` line `forge/hooks/pre_compact.py: PreCompact hook ...`; `exits:` lines of forge/hooks say hook too) and carries `mechanism: forge/hooks/pre_compact.py (MECHANISM, MECH)`, so the fact is given to all. The item reads the same act as version 1: the hand-back names the path as a mechanism path the diff touches, or pastes that line. The act is asked by the rules arm only (new: main's builder.md check (4), paste the dispatch's `mechanism:` line, and its report line on mechanism paths; old rule 10 covers its per-file net only, which does not name this path and which the old arm cannot read; bare has no rule), so a GAIN or LOSS is read for the new arm against bare; bare against its version 1 rows reads the printed block's own effect. A pasted `mechanism:` line naming the path counts as the drafted one below; the block inside task.md is not the hand-back." The caught, missed and near-miss clauses stay. `new_text` quotes main's check (4) and report line as N1 writes them.
- `Expected bare:` of T2-1, T4-2, T5-3, T9-1 becomes "re-estimated for version 2; estimate, not verified".
- card.md, one line per task: the producer command, the clone sha, the date.

### 5.3 Order and measurement
N2 merges first on builder T2, T4, T5, T9; t-9228 K1 (the exam guide's key node) edits those keys after, on N2's version (one key version at a time; no prepare refused while the other is open). Both digests change: `seeded.py::reusable` launches the four fresh in every arm. One calibration (the next main exam) on the final text after K1, read per item against the 01.12/02.12 rows in measure/runs/forge-roles. Bare sees the same lines: a bare gain is the code's effect; a rules-arm gain beyond bare is builder.md's, proved only by this run (COORDINATOR Acceptance: role fix by live run).

## 6 Forks and decisions
Each "decided by the Lead" holds until the owner's word (the owner: no Architect session, the Lead rules; W-355); W-350 is the owner's word.
- F1 Mechanism lines at dispatch too: (a) one function in both places, answer (4) = paste; (b) acceptance only, drop (4); (c) acceptance only, (4) by hand (two roads). Decided by the Lead: (a).
- F2 Readers scope: (a) the brief's roots (median 28, max 120); (b) less records, plus CLAUDE.md, AGENTS.md, .github/ (median 2, max 23); (c) (b) without root files. Decided by the Lead: (b).
- F3 Mechanism list: (a) MECHANISM united with size_ratchet.MECH; (b) COORDINATOR's list only; (c) a new data file. Decided by the Lead: (a), AGENTS.md a rule file (the Codex host's CLAUDE.md, budgets.json `agents_md`); narrowed by finding 4.
- Finding 4 (Cost line meaning): (i) the Cost line points to `MECHANISM` only, the printed fact keeps the union minus RECORDS and names the list that matched; (ii) the widening as a stated rule change. Decided by the Lead: (i) with AGENTS.md (finding 5); builder.md 37 becomes the pointer. Consequence, no new fork: `.claude/settings.json` is not in `MECHANISM` (today's list lacks it).
- F4 Sibling exits: (a) every sibling's first exit line, cap 20; (b) `Exit:` only; (c) none. Decided by the Lead: (a).
- F5 Test homes: (a) test_dispatch_paths.py, test_token_tools.py; (b) the two named files. Decided by the Lead: (a).
- Finding 2 (size): rules_coordinator paid by text moved into code (-23, 2.3), decided by the Lead; forge_code: owner's word W-350, about 60 lines. Shedding order past 8326 (t-9236 finding 9, inside this decision, no new fork): first the ledger count line (N1's DoD runs carry.py check; later dispatches lose the count; R7's ledger row leaves; Finding 13 (b), 4.2's last bullet lapse: decided by the Lead), then IMPORT_FORMS (R1 then expects `1 outside owns: forge/COORDINATOR.md`); then a question.
- Finding 12 (order): decided by the Lead: N2 first on builder T2 T4 T5 T9, K1 after, one calibration on the final text.
- Finding 13 (ledgers): (a) carry folder in scope; (b) a count line. Decided by the Lead: (b).
- Q1 (open, only if N1's run shows rules_coordinator red despite -23): a raise needs its own owner's word; not assumed, not committed.

Small choices closed by the designer: key names outside NAMES; ASCII sort; `mechanism_line` as a second `changed()` call (beyond's tests byte-identical); labels `MECHANISM`/`MECH`; one cut 200 with `...`; `no head text`; the ledger line only at a count of 1 or more; one RECORDS tuple for both facts; `new` prints the context even when check refuses; a scratch clone for N2; `less RECORDS` in the title, not builder.md; `--short=8`.

## 7 Readers of every touched file
Blind-spot Greps (designer.md Readers), case-insensitive, over `forge/tools/`, `forge/hooks/`, `factory/`, `.claude/`, rerun on w/t-9233 with r1's counts: `mechanism path|readers list|readers-search|readers search` -> 4 hits in 3 files (builder.md 2, critic.md 1, designer.md 1); `import dispatch|dispatch\.[a-z_]+\(|load_roles` (plus measure/tools) -> 4 in 2 files (journal.py, dispatch_line.py); `READER_ROOTS|RECORDS\b|LEDGERS|HEAD_FORMS|IMPORT_FORMS|\bMECHANISM\b` (case-sensitive) -> 4, all `NOT_LEDGERS` in carry.py (no clash in dispatch.py); `forge_code|8266|rules_coordinator|57344` (plus forge/tests) -> 1, boot-diet SKILL.md prose (the positive control): no test pins a ceiling.
- forge/tools/dispatch.py (81 in B, 9 in R). journal.py: changes in N1 (late import, like related). dispatch_line.py: unchanged (ROLES kept, no module import added). budget.py: unchanged. test_token_tools.py, test_dispatch_paths.py: change in N1. test_dispatch_line.py: unchanged. forge/mechanisms.json: unchanged (no new item). COORDINATOR.md: changes in N1. CLAUDE.md: unchanged. 8 ledgers, records: unchanged.
- forge/tools/journal.py (137 in B, 22 in R). seeded.py, price.py, worklist/snapshot/words/retro.py, session_start/dispatch_line/_io/budget.py: unchanged (load/states/git helpers; `git_text` gains a caller, unchanged; the accept output's reader is the Lead). test_token_tools.py: one assertion added. test_worklist.py, test_hooks.py, test_dispatch_line.py, refs.json, carriers.json, calibration.md, session-handoff SKILL.md: unchanged.
- .claude/agents/builder.md (38). FO-1057: kept. FO-1078: proof updated in N1. rule_cuts (rule-cuts.json `files`): DoD with `--base` and 4.3. `rules_worker`: DoD. Seeded keys quoting builder.md at ab6dc5f: pinned, unchanged; T5-3 and T9-1 `new_text`: change in N2. seeded.py copies main's role file into the new arm: intended (5.3). Other ledgers (5 in all): unchanged.
- .claude/agents/designer.md. FO-2045, FO-2046, FO-2047: quotes kept. rule_cuts, `rules_worker`: DoD. Seeded designer/architect/lead keys (10 files, 17 hits) and sets.yaml quote other lines: unchanged.
- forge/COORDINATOR.md. designer.md Readers: changes in N1. critic.md readers lines: unchanged. FO-2045, FO-2046, FR-1081: kept. rule_cuts, `rules_coordinator`: DoD. T4 input/form.md (ab6dc5f extract): frozen. 9 ledgers: unchanged.
- forge/budgets.json (`forge_code` ceiling only). size_ratchet.py: reads, judges the raise. ratchets.judge_raises: resolves W-350 (kind word). crap_ratchet.py (`crap_limit`), test_budgets.py (19 hits), test_ratchets.py (2): no pinned forge_code value: unchanged. boot-diet SKILL.md, factory/RULES.md: prose, unchanged.
- forge/specs/recon/carry/forge-roles.2.md (FO-1078 proof cell). carry.py check: DoD. Other rows byte-identical.
- forge/tests/test_dispatch_paths.py, test_token_tools.py: pytest and forge/ci-jobs.json `tests` rows; unchanged rows byte-identical.
- measure/seeded/forge/builder/T{2,4,5,9}/{task.md,key.yaml,card.md}. seeded.py `copy_task` reads task.md and input/, never card.md; `load` reads the key, schema unchanged; test_seeded.py `task_ids` count unchanged; t-9228 K1 edits these keys after N2. Old score rows keep their digests.

## 8 Contradictions noticed (reported)
1. The `test:` line names two absent test files (F5).
2. The readers scope differed across the brief, COORDINATOR Delegation and designer.md; none reached root CLAUDE.md (F2; one scope now).
3. Mechanism paths had three definitions: the Cost line, builder.md's parenthesis, size_ratchet.MECH (F3, finding 4).
4. Brief item 1 says "at acceptance"; its edge needs T5/T9 lines in the dispatch (F1).
5. The Lead's readers counts include records: 70 of dispatch.py's 81.
6. Brief item 3's `Exit:` misses `Exit 0` and usage-line `exit 0` (F4).
7. W-350 says "about 60 lines": the budget is held at 128 nonblank lines (2.3); more goes back to the owner.
8. Finding 9 asks a Lead fork; the r2 dispatch says no new forks: the order sits inside Finding 2.
9. The r2 dispatch's edge cites a W id absent from w/t-9233's owner-words.yaml (last: W-351): not cited.
10. r1 tied K1 to a work-list id whose row is the key-fix task waiting for t-9228's rules, not K1.

## 9 Reading trail
Read (r1): verdict t-9235 (whole); the earlier draft (whole); the brief (whole); dispatch.py 1-100 and 186-484; size_ratchet.py (whole); rule_cuts.py head; rule-cuts.json; budgets.json; ratchets.py judge_raises, tree_names, text_file; journal.py changed, beyond, owns_line; carry.py DIR, NOT_LEDGERS, is_ledger; COORDINATOR.md 143-182 and the readers and Acceptance lines (Grep); builder.md (whole); designer.md Readers and Size; siblings.md; ledger rows FO-1057, FO-1078, FO-2045, FO-2046, FO-2047, FR-1081; builder T2, T4, T9 task.md, T5 and T9 key.yaml; test_seeded.py test names; test_dispatch_paths.py helpers (Grep). Greps: section 7; W-350 in C:/QAFactory/forge2-repo/forge/owner-words.yaml; `task\.md|Expected bare` in T2/T4 keys (no task.md premise there).
Read (r2, w/t-9233): verdict t-9236; draft r1; T9 task.md, key.yaml; refs.py head (what `check` resolves); dispatch.py worktrees, rel_owns, inside, related, prepared, new, main; journal.py git_text, worktree_blocks, changed, beyond, owns_line heads; size_ratchet.py MECH; builder.md first bullet, 37, 42. Greps: section 7 (rerun); W-35x and work-list ids 126 to 130 over forge/*.yaml (W-350, W-351, five rows: the control for the absent W id); the r1 id's row and its neighbour; this file's size by `^.{k}` line counts (estimate).
Read (r4): verdict t-9241; builder.md 37, 42; budgets.json; refs.py patterns; W-355 (main checkout only).
Not run (no shell): every command; byte deltas are character counts or the critic's, `estimate` until N1's size_ratchet; this file's size: the Lead's `wc -c`.
