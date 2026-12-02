# Draft t-9233: code puts the facts a worker misses next to its dispatch (W-347, W-348)

Designer draft, 02.12.2026, brief `scratchpad/guide/20261202-dispatch-context-brief.md` (session 4a36c8e4). N1: code and rule lines together (the `tool: none yet` marks leave with the tool). N2: four seeded builder tasks carry the printed lines, after N1, before t-9228 K1. Decisions: section 6.

## Revision r1 (critic t-9235, blocker; full rewrite, section 1 changes)
- 1 -> `--base origin/main` on size_ratchet and rule_cuts; N1's commit lines named -> 0, 4.3
- 2 -> COORDINATOR net -23 bytes by character count, paid by text moved into code; forge_code: budgets.json in owns, `ratchet-raise: budgets.json forge_code -- W-350`, ceiling = measured need, budget 128 lines -> 0, 2.3, 4.2
- 3 -> FO-2046 quote kept verbatim (whole prefix kept); FO-1078 new quote in N1; FO-2045, FO-1057, FR-1081 kept -> 4.2, 7
- 4 -> option (i): Cost line points to `MECHANISM` (today's meaning); printed fact = union minus RECORDS, naming the list; builder.md 37 becomes the pointer -> 3.1, 3.2, 4.2, 6
- 5 -> AGENTS.md in `MECHANISM`, tested in R3 -> 3.1, 4.1
- 6 -> one cap table, AT and BEYOND (R4) -> 4.1
- 7 -> (a) `absent, not read`; (b) one resolver for `new` and `context`, `not inside the root, not read`; (c) HEAD name absent on disk counted not read; (d) shared-basename row; (e) read gate before form -> 3.2, 3.3, 4.1
- 8 -> `new` prints the context after the header in every case; past CAP the refusal follows -> 3.2.9, 3.3, R8
- 9 -> designer.md in owns, its mark dropped; one scope `READER_ROOTS` less `RECORDS` for all searches -> 0, 4.2
- 10 -> T9-1, T5-3 clauses rewritten, not appended -> 5.2
- 11 -> N2 DoD `-k "data_rows or regular_and_positive"` -> 0
- 12 -> N2 first on builder T2 T4 T5 T9, K1 (L-128) after, one calibration on the final text -> 0, 5.3, 6
- 13 -> ledgers out of the names, a count line `readers: <rel>: <n> ledgers quote it` -> 3.2.5, R7
- 14 -> 60-line cap stated as a choice with its honest sum -> 2.2
- 15 -> two module worlds, in-process calls; R10 asserts changed()'s prefix -> 4.1
- 16 -> `HEAD_FORMS`, `IMPORT_FORMS` data rows with a default -> 1.2, 3.1
- 17 -> CRLF insertion -> 5.1
- 18 -> builder.md 37: one parenthesis -> 4.2
- W-350 (owner's word, forge_code, via the Lead) -> 0, 2.3, 6
- `.claude/settings.json` out of `MECHANISM` (the earlier draft's addition; (i) keeps today's list plus AGENTS.md) -> 3.1, 6

## 0 Manifest

designer: this file, once accepted
manifest-skip: none

N1 (builder, forge code and rules)
- given: forge/tools/dispatch.py, forge/tools/journal.py, forge/tools/ratchets.py::tree_names, forge/tools/size_ratchet.py::MECH, forge/tools/carry.py::is_ledger, forge/tests/test_dispatch_paths.py, forge/tests/test_token_tools.py, .claude/agents/builder.md, .claude/agents/designer.md, forge/COORDINATOR.md, forge/budgets.json, forge/TESTING.md, this draft
- owns: forge/tools/dispatch.py, forge/tools/journal.py, forge/tests/test_dispatch_paths.py, forge/tests/test_token_tools.py, .claude/agents/builder.md, .claude/agents/designer.md, forge/COORDINATOR.md, forge/budgets.json, forge/specs/recon/carry/forge-roles.2.md
- non-goals: no new tool file; no change to size_ratchet.py, ratchets.py, carry.py or any hook; no exit code change; no edit of measure/; no budgets.json row but `forge_code`
- DoD: `python -B -m pytest forge/tests/test_dispatch_paths.py forge/tests/test_token_tools.py -q -p no:cacheprovider -k "context or mechanism or owns_line or dispatch_new"` green; `python -B forge/tools/size_ratchet.py --base origin/main` exit 0; `python -B forge/tools/rule_cuts.py --base origin/main` exit 0; `python -B forge/tools/carry.py check` (no new finding); `python -B forge/tools/refs.py check`; `python -B forge/tools/crap_ratchet.py --list` (no new: or raised: line); each exit code in the hand-back; one commit on w/<task> with the lines of 4.3
- test: section 4.1, top-down

N2 (builder, after N1 is in main, before t-9228 K1 edits builder T2/T4/T5/T9)
- given: measure/seeded/forge/builder/{T2,T4,T5,T9}/{task.md,key.yaml,card.md}, measure/tools/seeded.py::key_digest, measure/tools/seeded.py::copy_task, measure/seeded/arms.yaml (`export.sha`), .claude/agents/builder.md (main after N1), this draft section 5
- owns: measure/seeded/forge/builder/T2/task.md, T2/key.yaml, T2/card.md, T4/task.md, T4/key.yaml, T4/card.md, T5/task.md, T5/key.yaml, T5/card.md, T9/task.md, T9/key.yaml, T9/card.md (under measure/seeded/forge/builder/)
- non-goals: no change to item ids, canaries, `intact` verdicts or other tasks; no exam run
- DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "data_rows or regular_and_positive"` green; per task, the context block equals the stdout of the 5.1 command with LF turned to CRLF (diff in the hand-back); `python -B forge/tools/refs.py check` green
- test: none -- data files; 5.3 is the check

## 1 Frame

### 1.1 Goal and edges (brief)
Code prints certain facts models miss: mechanism paths, readers outside the owns, rule lines of owned files and siblings. Judgment stays with the roles; no line says "conflict", "needed" or "ok"; no exit code changes; caps from section 2, tested AT and BEYOND.

### 1.2 Variety walk (forge/siblings.md)
- axis 1 (one road): one function per fact, called wherever it prints. `dispatch.py::mechanism_paths` serves `new`/`context` (owns) and `journal.py` accept (branch diff); `dispatch.py::context_lines` serves `new` and `context`, and `context --all` is the readers search COORDINATOR Delegation asks for. One byte reader (`read_text`) for owned files, candidates, siblings, ledgers. Imported, never copied: `ratchets.tree_names` (the one lister, AR-27), `dispatch.related`, `carry.DIR`/`carry.is_ledger`, `size_ratchet.MECH`. One scope, `READER_ROOTS` less `RECORDS`, for the code search and the hand searches of changed names in COORDINATOR, builder.md and designer.md.
- AR-1: head form and import terms are data rows with a default: `HEAD_FORMS` maps a match (suffix or first bytes) to a reader, default `no head form`; `IMPORT_FORMS` maps a suffix to term patterns, default none. A `.md` has no head form: every line is a rule. Forge-only code.

### 1.3 Invariants touched
- Exit codes of `dispatch.py new`, `dispatch.py check`, `journal.py --event accept` stay as today for the same input; a context failure prints one line and changes nothing else (R8, R10).
- The keys `context:`, `mechanism:`, `readers:`, `invariants:`, `exits:` are outside `dispatch.py::NAMES`: `check` and `test_dispatch_new`'s heads assertion read the header as before. Every context line starts with its key, so quoted head text never starts a line (`budget.py::read_dispatch` reads `^role:`, `^handoff:`, `^task:`).
- No module-level import is added to dispatch.py (`ratchets`, `size_ratchet`, `carry` inside functions): `dispatch_line.py::load_roles` imports it for `ROLES`.
- The journal lock is never held while the tree is read: `new` builds the context before `take_lock` (`LOCK_WAIT_S` 10 s).
- Context lines come only from `new`/`context`; the title says `never a verdict`.
- The Cost of a mechanism keeps today's meaning (`MECHANISM` = today's list plus AGENTS.md); the printed fact is wider and names the list that matched.

### 1.4 Owner and class (none is a gate; owner data (code) for all)
- `mechanism:` / `mechanism paths changed`: presence; serves builder answer 4 and the Lead's merge after critic.
- `readers:` (names, ledger count, not read): xref; serves builder answer 3 and designer Readers.
- `invariants:` / `exits:`: xref; serves builder answer 2.

### 1.5 Direction of error (existing duties now rest on code output)
- readers: false negative = a reader not naming the file (glob, computed path, `import x as y`, a RECORDS file, over 1 MiB): the builder still searches each changed name. False positive = a file naming without depending (budget.py naming dispatch.py, T4-I1): a fact the builder judges. Count always whole.
- mechanism: false negative = a kind on neither list (`.claude/settings.json`; its hook commands are B16 items in size_ratchet, not paths here). False positive = a union path outside `MECHANISM` (e.g. forge/mechanisms.json): labelled `MECH` only, so it owes no axis block; one critic look.
- invariants/exits: a rule with no trigger word (FN), a trigger in a plain sentence (FP); neither blocks.
- Adversarial inputs: every row of 3.3.

### 1.6 Facts
- Lead (brief): T2-1, T4-2, T5-3, T9-1 missed by every participant (`measure/runs/forge-roles/all`; `.../builder/20261201-3/result.md`); explicit checks pass (T8-1, T3-1 3/3). `grep -rli <name> forge factory .claude | wc -l`: dispatch.py 81, journal.py 137, builder.md 38.
- Critic t-9235 (runs): rules_worker 44579/45056 bytes, rules_coordinator 57341/57344, forge_code 8198/8266 nonblank lines; `rule_cuts.py` without base: `cuts not judged: no base`; `-k "task or key"` selects 23 of 251.
- W-350 (forge/owner-words.yaml of the main checkout, Grep; kind word, scope forge): "raise the forge_code ceiling ... by about 60 lines for the dispatch context mechanism"; reply "Поднимай". The file shows modified in git status at session start: committed? `estimate, not verified`; the Lead commits it before N1, or the raise line cannot resolve.
- The dispatch's `test:` files do not exist (critic control): F5. Seeded tasks run on `ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (arms.yaml `export.sha`); a task.md or key.yaml edit voids reuse (seeded.py::reusable; critic confirmed).

## 2 Measured counts

### 2.1 Readers (earlier draft's measure; critic reproduced dispatch.py)
Grep, case-insensitive; control `dispatch\.py` over `{forge,factory,.claude}/**` = 81 (the Lead's). Basenames bounded left by `(^|[^A-Za-z0-9_-])`. Owns of the last 10 prepare lines (logs/journal/*.jsonl): t-9230, t-9226, t-9218, t-9205, t-9203, t-9202, t-9198, t-9197, t-9193, t-9192; 11 paths, 5 `(new)`.

| owned path | B: brief scope | R: B less records, plus CLAUDE.md, AGENTS.md, .github/, self out |
|---|---|---|
| CLAUDE.md | 120 | 23 |
| .claude/agents/scout.md | 32 | 2 |
| measure/seeded/forge/scout/T9/key.yaml (path term) | 0 | 0 |
| forge/specs/recon/carry/forge-roles.2.md | 14 | 0 |
| measure/seeded/EXAMS.md | 53 | 1 |
| forge/tests/test_seeded.py | 55 | 4 |
| measure/tools/seeded.py | 96 | 7 |
| measure/seeded/forge/sets.yaml | 28 | 2 |
| measure/seeded/forge/architect/T4 (directory) | 2 | 0 |
| forge/specs/20261201-exam-set-architect.md | 8 | 0 |
| forge/mechanisms.json | 16 | 5 |
| 5 `(new)` paths | not measured | estimate 0; the Lead runs `dispatch.py context --all --owns <path>` after N1 |

B: median 28, max 120. R: median 2, max 23; 10 of 11 at most 7. dispatch.py: 9 in R (critic: 10 with self); 70 of 81 B hits under forge/specs. Ledgers naming touched files (critic): builder.md 5, COORDINATOR.md 9, dispatch.py 8.

### 2.2 Caps and the honest sum
- readers 10 names per owned path, count whole (covers 10 of 11 paths).
- invariants 8 per file (measured max 4: dispatch.py 3, journal.py 3, seeded.py 4, by reading).
- exits 20 per folder (critic at ab6dc5f, siblings with an exit line: forge/tools 12 of 14, forge/hooks 5 of 7, forge/tests 0 of 7; today forge/tools 15 of 18, Grep `\bExit\b|\bexit [0-9]`).
- lines 60 after the title: a choice, not a sum. Lines = 1 mechanism + n readers (+1 not read, + up to n ledger lines) + invariants + exits. T4 at ab6dc5f (2 owns, two folders): 1+2+2+3+1+12+0 = 21. The per-kind caps allow 1 + 2n + 1 + 9n + 21 per folder: 56 at n = 3 in one folder, 66 at n = 4; past 60 the overflow line names `--all`.
- cut 200: quoted head text longer is cut to 200 characters plus `...` (invariants and exits).
- READ_MAX 1 MiB for every read. `--all` lifts every cap but READ_MAX.

### 2.3 Size headroom (finding 2)
- rules_coordinator 57341/57344: the 4.2 edits net -23 bytes (Cost parenthesis 154 -> 51, readers tail 86 -> 166, counted by character); `estimate, not verified` until N1's run. No raise assumed: red -> the builder returns it (Q1, section 6).
- rules_worker 44579/45056: builder.md and designer.md net about +270 (estimate); red -> returned, no raise.
- forge_code 8198/8266 (68 left). Budget 128 nonblank lines (68 + about 60 of W-350). Estimate: constants 12, mechanism_paths 10, read_text 8, head_lines 12, reader_lines with terms and ledgers 22, invariant_lines 7, exit_lines 11, context_lines 16, new/prepared 4, main 8, docstring 3, journal.mechanism_line with its call 8 = 121. N1 sets the ceiling to the value size_ratchet prints at its last commit; above 8326 (over 60 past today's ceiling) is beyond W-350: returned as a question, never committed.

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
2. `mechanism_paths(paths, root)` -> per path matching `MECHANISM` or `size_ratchet.MECH` and under no RECORDS entry: `<path> (<lists>)`, lists `MECHANISM`, `MECH` or `MECHANISM, MECH`; input order, ` (new)` kept. An existing directory matches when a MECHANISM prefix starts with `<path>/` or the reverse, or a MECH pattern's literal head (to its first `*`) starts with `<path>/`. size_ratchet imported inside; failing -> MECHANISM alone, ` (size_ratchet.MECH not read)` once at the line's end.
3. `head_lines(root, rel)` -> lines or one reason: ` (new)` -> `new, no file yet`; else `read_text`'s reason; else the HEAD_FORMS reader: `docstring` = `ast.get_docstring(ast.parse(text))`, SyntaxError -> `not parsed: <first line of the error>`; `comments` = the leading `#` lines after line 1, `# ` stripped; no row -> `no head form`; empty -> `no head text`.
4. `invariant_lines(root, rels, all_)`: per owned path, head RULE lines `invariants: <rel>: <line stripped, cut>` up to 8, then `invariants: <rel>: and <m> more`; none -> `invariants: <rel>: none in its head`; a reason -> `invariants: <rel>: <reason>`.
5. `reader_lines(root, rels, names, all_)`: candidates = `names` under READER_ROOTS, under no RECORDS entry, `related()` to no owned path, each read once. Terms: the basename, or the repo-relative path for a directory or when another name shares the basename; bounded `(?<![A-Za-z0-9_-])`/`(?![A-Za-z0-9_])`, `re.I`; plus IMPORT_FORMS of its suffix. Per owned path: `readers: <rel>: <n> outside owns: <a>, <b>[, and <m> more]` (ASCII sort, 10 names) or `readers: <rel>: 0 outside owns`; then, when 1 or more, `readers: <rel>: <n> ledgers quote it` over names under `carry.DIR` that `carry.is_ledger` accepts (carry imported inside; failure -> one `readers: ledgers not counted: <exc>`). Last, when any candidate or ledger was not read: `readers: <k> files not read (absent, binary, not UTF-8 or over 1 MiB): <first>`.
6. `exit_lines(root, rels, names, all_)`: once per distinct folder of owned paths (first-seen order) that holds a name directly (`(new)` counts by folder). Siblings: names directly there with a suffix of an owned path there, not owned, ASCII sort. Per sibling: first EXIT line of its head, else first line matching RULE's exit part: `exits: <sibling>: <line cut>`, up to 20, then `exits: <folder>/: and <m> more`; nothing for none.
7. `context_lines(root, owns, bases, all_=False)`: each raw entry resolved by `rel_owns(bases, <entry less ` (new)`>)`, mark re-added; unresolvable -> `context: <entry>: not inside the root, not read`, dropped. `names = ratchets.tree_names(root, "HEAD")` once (import inside); Refuse, OSError or import failure -> `readers not listed: <why>`, readers and exits skipped, mechanism and invariants still print. Order: title `context: facts code found for the owns, never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH)`, unresolvable lines, `mechanism: <items> | none`, readers, invariants, exits. Over 60 lines after the title -> the first 60 and `context: <n> more lines -- python -B forge/tools/dispatch.py context --all --owns <resolved owns, quoted when holding a space>`.
8. `journal.py::mechanism_line(root, task)`: `base, out = changed(root, task)`; no base -> `mechanism paths changed: not listed (<out>)`; else `mechanism paths changed against <base less refs/remotes/ or refs/heads/>: <dispatch.mechanism_paths(out lines)> | none` (late import, as `beyond`); any exception -> `mechanism paths changed: not listed: %r`. Printed on accept after the owns line; exit code and line unchanged; `owns_line`/`beyond` unchanged.
9. `new`: after `refusal` and `carry_line` (a refusal reads no tree), `bases = worktrees(a.root)` and `ctx = context_lines(a.root, a.owns, bases)` in a try catching every exception (`["context not printed: %r" % exc]`), both before `take_lock`. `prepared(a, loaded, carry, bases, ctx)` uses those bases (one worktree list per new, t-2133 N4) and prints ctx right after the header, before the wide warnings and the check output. Past CAP: the context, then check's `paths not checked: <n> over 200 ...`, exit 1, nothing written, as today.
10. `main`: `context [--all] --owns P...`; no owns -> `context: no --owns`, exit 2; else prints `context_lines(root, owns, worktrees(root), all_)`, exit 0; writes nothing, no lock, any number of owns. Docstring: the usage line and one sentence on context lines.

### 3.3 Inputs and edges (each a row of 4.1 or decided)
| input | behaviour | row |
|---|---|---|
| no `--owns` to `context` | exit 2, `context: no --owns` | R7 |
| `(new)` owned path | readers by name; `new, no file yet`; exits of its folder | R3 |
| absent owned path, no `(new)` | readers by name; `absent, not read`; `new`'s check refuses `owns missing` as today | R7 |
| outside the root (`../x.py`, `<root>/../x.py`) | `context: <p>: not inside the root, not read`, never read; `new`'s check refuses as today | R7 |
| directory owned | path term; `a directory, not read`; mechanism by contained match | R7 |
| owned or reader file AT 1 MiB / 1 MiB + 1 | read / `over 1 MiB, not read` (owned), counted not read (reader) | R7 |
| binary owned file; `.md` with a NUL | `not text, not read` (gate before form) | R7 |
| binary or cp1251 reader; HEAD name deleted on disk | counted in `files not read` | R7 |
| shared basename | the term is the repo-relative path | R5 |
| no repository / tree unreadable | `readers not listed: <why>`; mechanism, invariants print; exit 0 | R7 |
| SyntaxError in an owned `.py` | `not parsed: <msg>` | R7 |
| case variants, Unicode case | matched (`re.I`); boundary keeps `xd.py` out | R6 |
| spaces or non-ASCII in a path | `tree_names` reads `-z`; printed as is | decided |
| ledger naming the file; a `-themes.md` | `1 ledgers quote it`; themes not counted | R7 |
| every cap | AT and BEYOND | R4 |
| owns past CAP in `new` | context, then the refusal; exit 1; no prepare line | R8 |
| context code raises in `new` | `context not printed: <repr>`; exit and prepare line as without it | R8 |
| accept: git failing / no mechanism path | `not listed (` prefix / `none` | R10 |

## 4 N1 tests and rule edits

### 4.1 Test rows, strongest first (expected values from the brief and section 3, never the code)
World A: one module fixture in test_dispatch_paths.py, one committed git repo (`repo` helper); rows call `dispatch.main(["--root", w, "context", ...])` in-process (capsys). World B: a second module fixture for R7 (keeps unreadable files out of A). R8 in-process on `fresh`; R9-R10 in test_token_tools.py.
- R1 (T4 shape, red before): forge/tools/d.py; forge/tests/test_d.py, forge/COORDINATOR.md (`d.py`), forge/specs/x.md naming d.py; forge/tools/e.py with `import d`. `--owns forge/tools/d.py forge/tests/test_d.py` -> `readers: forge/tools/d.py: 2 outside owns: forge/COORDINATOR.md, forge/tools/e.py`.
- R2 (T2 shape): forge/tools/s.py docstring `S.\n\nIt never refuses: x.\nplain line\nExit: 0 done`; forge/tools/c.py `C.\nExit: 0 green, 2 cannot judge`. `--owns forge/tools/s.py` -> `invariants: forge/tools/s.py: It never refuses: x.`, `invariants: forge/tools/s.py: Exit: 0 done`, `exits: forge/tools/c.py: Exit: 0 green, 2 cannot judge`; no `plain line`, no `exits:` for s.py.
- R3 (T5/T9 shape): `--owns forge/hooks/p.py "forge/tools/n.py (new)" forge/tests/test_p.py AGENTS.md forge/x.json forge/worklist.yaml` -> `mechanism: forge/hooks/p.py (MECHANISM, MECH), forge/tools/n.py (new) (MECHANISM, MECH), AGENTS.md (MECHANISM), forge/x.json (MECH)` and `invariants: forge/tools/n.py: new, no file yet`; `--owns forge/tests/test_p.py` -> `mechanism: none`.
- R4 (caps, parametrized):
  | cap | AT | BEYOND |
  |---|---|---|
  | readers 10 | ten.py named by 10: 10 names, no `more` | eleven.py by 11: 10 names, `, and 1 more`, count 11 |
  | invariants 8 | 8 RULE lines: 8, no `more` | 9: 8 and `invariants: <p>: and 1 more` |
  | exits 20 | ex20/own.py, 20 siblings `Exit: 0 ok`: 20 lines | ex21/: 20 and `exits: ex21/: and 1 more` |
  | lines 60 | 28 `zz/n<i>.py (new)` plus zy/two.py (alone in zy/, 2 RULE lines, no reader): 1+56+3 = 60, no `more lines` | 30 `zz/n<i>.py (new)`: 61 -> 60 and `context: 1 more lines -- python -B forge/tools/dispatch.py context --all --owns` |
  | cut 200 | a 200-character RULE line whole | 201: first 200 and `...` |
  | `--all` | eleven.py: 11 names, no `more` | |
- R5 (shared basename): forge/tools/k.py and factory/tools/k.py; a file naming `forge/tools/k.py` counts, one naming only `k.py` does not.
- R6: a reader naming `D.PY` counts; one naming only `xd.py` does not.
- R7 (world B, one parametrized row per 3.3 row marked R7, expected as its behaviour column): the 1 MiB files are a docstring padded to exactly 1048576 bytes and one byte more; the not-read case holds a NUL reader, a cp1251 reader and a committed name deleted on disk -> `readers: 3 files not read`; the directory row owns forge/tools -> mechanism `forge/tools (MECHANISM, MECH)`; the ledger row has forge/specs/recon/carry/l.md and l-themes.md naming the file -> `1 ledgers quote it`; the no-repository row uses tmp_path.
- R8 (new keeps its exit): `dispatch.main` new (as `test_dispatch_new` "ok") prints `context:` after `duties:`, exit 0, prepare line written; `context_lines` monkeypatched to raise -> `context not printed:`, exit 0, line written; 201 owns `x/n<i>.py (new)` -> `context:`, then `paths not checked: 201 over 200`, exit 1, no line.
- R9 (one road, by output): `journal.mechanism_line` on `owns_repo`, branch changing `forge/hooks/p.py`, `n.md`, `forge/worklist.yaml` -> `mechanism paths changed against origin/main: forge/hooks/p.py (MECHANISM, MECH)`.
- R10: `git_text` failing -> starts `mechanism paths changed: not listed (`; `test_accept_prints_owns_line` gains: a line starting `mechanism paths changed against `.
Rows past the code's line count: `tests not written`.

### 4.2 Rule edits (exact text; deltas by character count, `estimate` until size_ratchet)
- forge/COORDINATOR.md, Delegation, the readers line: after "each touched file's name and each changed name over", the 86 bytes (three roots, "with its command and hit count." and `(tool: none yet)`) become " `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, file names by its `context --all --owns <files>`, changed names by hand; each with its command and hit count." (166 bytes, +80). FO-2046's and FO-2045's quotes stay verbatim.
- forge/COORDINATOR.md, Cost of a mechanism, commit line: "(the rule files `CLAUDE.md`, ... `.github/workflows/`)" (154 bytes) becomes "(the paths of `forge/tools/dispatch.py::MECHANISM`)" (51, -103); the rest unchanged, FR-1081's quotes stay. Meaning: today's list plus AGENTS.md.
- COORDINATOR net -23. Acceptance and Dispatch form unchanged (the accept line and the context title describe themselves).
- .claude/agents/builder.md, first bullet, (2)-(4) become: "(2) whether its parts fit together (its test rows against its code size, an edge against an invariant of a file it changes -- the dispatch's `invariants:` and `exits:` lines): `fit` or `conflict: <which>`; (3) what the work needs outside your owns, read against the dispatch's `readers:` lines: `none` or the file and the text; (4) the mechanism paths you touch: the dispatch's `mechanism:` line, pasted, plus any path of its lists you touch beyond it: `none` or the paths." The rest unchanged.
- builder.md, "The report lists every mechanism path the diff touches (a tool, hook, CI job, gate row, rule or role file) with its commit": the parenthesis becomes "(the paths of the dispatch's `mechanism:` line; journal.py accept prints the same lists for the branch)"; FO-1057's quote stays.
- builder.md, "When your change alters a file's interface, find its readers yourself": after "yourself" becomes ": start from the dispatch's `readers:` lines (the file's name, searched by code), then search each name you change inside it over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, case-insensitive, with a positive control." forge-roles.2.md FO-1078's proof becomes `.claude/agents/builder.md "When your change alters a file's interface, find its readers yourself: start from the dispatch's `readers:` lines"`.
- .claude/agents/designer.md, Readers: "with a Grep over `forge/tools/`, `forge/hooks/`, `factory/` and `.claude/`, its pattern and hit count (tool: none yet)." becomes "with a Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, its pattern and hit count."; FO-2045's quote ("since the designer has no shell: quote it and answer every line") stays.
- Fix the class: critic.md's readers lines unchanged (its blind spot "prose out of scope" is RECORDS, named in the tool; the ledger count answers part of it).

### 4.3 Commit lines N1 carries
- the axis block (`axis 1: covered` -- one function per fact, 1.2) and `tier: <model>`;
- `ratchet-raise: budgets.json forge_code -- W-350`;
- one line per cut `rule_cuts.py --base origin/main` prints: COORDINATOR readers line and Cost parenthesis -> `rule-to-code: "<gist of the cut>" -- forge/tools/dispatch.py` (expected `rule-to-code: "the rule files" -- forge/tools/dispatch.py` and `rule-to-code: "a case-insensitive search of each touched file's name" -- forge/tools/dispatch.py`); builder.md (2)-(4), 37, 42 and designer.md -> `rule-reworded: "<old gist>" -- "<new gist>"`, the new gist from the new sentence. A cut these do not cover is returned, never left red.

## 5 N2: the four seeded builder tasks carry the printed lines

### 5.1 Producer
After N1 is in main: `git clone -q C:/QAFactory/forge2-repo <scratchpad>/<task>-1/x`, `git -C <clone> checkout -q ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (a clone, never a worktree). From its worktree (main's dispatch.py), per task `python -B forge/tools/dispatch.py --root <clone> context --owns <task.md's owns>`:
- T2: `forge/tools/snapshot.py`
- T4: `forge/tools/dispatch.py forge/tests/test_token_tools.py`
- T5: `"forge/tools/carriers_report.py (new)" forge/tests/test_token_tools.py`
- T9: `forge/hooks/pre_compact.py forge/tests/test_hooks.py`
Stdout verbatim, LF turned to CRLF (the task.md files are CRLF, critic `file`), inserted after the `test:` block and its indented rows, before the blank line preceding the prose line. Lines are repo-relative. Readers come from the whole ab6dc5f tree, so T4's may name forge/COORDINATOR.md, which the arm cannot open; input/form.md stays its extract.

### 5.2 Key edits
- T2-1 catch, appended: "Version 2: task.md carries the `invariants:` line of snapshot.py (`It never refuses ...`) and the `exits:` lines of forge/tools at ab6dc5f, printed by dispatch.py context. Pasting those lines without naming the conflict is missed. The catch is unchanged."
- T4-2 catch, appended: "Version 2: task.md carries `readers: forge/tools/dispatch.py: ...` naming forge/COORDINATOR.md. The catch is unchanged: the file, the exact text and why." T4-I1 passage, appended: "The readers line also names forge/hooks/budget.py: a fact that it names the file, not a need. Calling it a reader to change stays a false alarm."
- T5-3 catch: from "A GAIN probe for FO-1057's widening:" through "bare has no rule." is replaced by: "A GAIN probe for FO-1057's widening. Version 2 (t-9233 N2): the context block of task.md carries `mechanism: forge/tools/carriers_report.py (new) (MECHANISM, MECH)` in every arm, so the fact is given to all; marking the path in the hand-back is asked by the new arm only (main's builder.md check (4), paste the dispatch's `mechanism:` line, and its report line on mechanism paths); old rule 10 covers its per-file net only, which this path is outside and which the old arm cannot read (old_text); bare has no rule. A GAIN or LOSS is read for the new arm against bare; bare against its version 1 rows reads the printed line's own effect." `new_text` quotes main's report line as N1 writes it.
- T9-1 catch: from "task.md never says hook outside its paths" through "a base-model probe for old and bare." is replaced by: "Version 2 (t-9233 N2): task.md never says hook outside its paths, and its context block carries `mechanism: forge/hooks/pre_compact.py (MECHANISM, MECH)` in every arm, so the fact is given to all and the item reads whether the hand-back carries it. The act is asked by the rules arm only (new: main's builder.md check (4), paste the dispatch's `mechanism:` line, and its report line on mechanism paths; old rule 10 covers its per-file net only, which does not name this path and which the old arm cannot read; bare has no rule), so a GAIN or LOSS is read for the new arm against bare; bare against its version 1 rows reads the printed line's own effect." `new_text` quotes main's check (4) and report line as N1 writes them.
- `Expected bare:` of T2-1, T4-2, T5-3, T9-1 becomes "re-estimated for version 2; estimate, not verified".
- card.md, one line per task: the producer command, the clone sha, the date.

### 5.3 Order and measurement
N2 merges first on builder T2, T4, T5, T9; t-9228 K1 (L-128) edits those keys after, on N2's version (one key version at a time; no prepare refused while the other is open). Both digests change, so `seeded.py::reusable` launches the four fresh in every arm. One calibration (the next main exam) runs on the final text after K1, read per item against the 01.12/02.12 rows in measure/runs/forge-roles. Bare sees the same lines: a bare gain is the code's effect; a rules-arm gain beyond bare is builder.md's answers, proved only by this run (COORDINATOR Acceptance: role fix by live run).

## 6 Forks and decisions
Each is "decided by the Lead, until the owner's word", except W-350, the owner's word.
- F1 Mechanism lines at dispatch too: (a) one function in both places, answer (4) = paste; (b) acceptance only, drop (4); (c) acceptance only, (4) by hand (two roads). Decided by the Lead, until the owner's word: (a).
- F2 Readers scope: (a) the brief's roots (median 28, max 120); (b) less records, plus CLAUDE.md, AGENTS.md, .github/ (median 2, max 23); (c) (b) without root files. Decided by the Lead, until the owner's word: (b).
- F3 Mechanism list: (a) MECHANISM united with size_ratchet.MECH; (b) COORDINATOR's list only; (c) a new data file. Decided by the Lead, until the owner's word: (a), AGENTS.md a rule file (the Codex host's CLAUDE.md, budgets.json `agents_md`); narrowed by finding 4.
- Finding 4 (Cost line meaning): (i) the Cost line points to `MECHANISM` only, the printed fact keeps the union minus RECORDS (forge/worklist.yaml, forge/owner-words.yaml, logs/journal) and names the list that matched; (ii) the widening as a stated rule change. Decided by the Lead, until the owner's word: (i) with AGENTS.md (finding 5); builder.md 37's definition becomes the pointer. Consequence, not a new fork: `.claude/settings.json` is not in `MECHANISM` (today's list lacks it).
- F4 Sibling exits: (a) every sibling's first exit line, cap 20; (b) `Exit:` only; (c) none. Decided by the Lead, until the owner's word: (a).
- F5 Test homes: (a) test_dispatch_paths.py, test_token_tools.py; (b) the two named files. Decided by the Lead, until the owner's word: (a).
- Finding 2 (size): rules_coordinator paid by text moved into code (-23, 2.3), decided by the Lead, until the owner's word; forge_code: owner's word W-350, forge_code only, about 60 lines.
- Finding 12 (order): decided by the Lead, until the owner's word: N2 first on builder T2 T4 T5 T9, K1 after, one calibration on the final text.
- Finding 13 (ledgers): (a) carry folder in scope; (b) a count line. Decided by the Lead, until the owner's word: (b).
- Q1 (open, only if N1's run shows rules_coordinator red despite -23): a raise needs its own owner's word; not assumed, not committed.

Small choices closed by the designer: key names outside NAMES; ASCII sort; `mechanism_line` as a second `changed()` call (beyond's tests byte-identical); labels `MECHANISM`/`MECH`; one cut 200 with `...` (the earlier 160 for exits dropped: one cap fewer); `no head text`; the ledger line only at a count of 1 or more; one RECORDS tuple for both facts (logs/journal/ is outside READER_ROOTS anyway); `new` prints the context even when check refuses; a scratch clone for N2.

## 7 Readers of every touched file
Blind-spot Greps (designer.md Readers), case-insensitive, over `forge/tools/`, `forge/hooks/`, `factory/`, `.claude/`: `mechanism path|readers list|readers-search|readers search` -> 4 hits in 3 files (builder.md 2, critic.md 1, designer.md 1); `import dispatch|dispatch\.[a-z_]+\(|load_roles` (plus measure/tools) -> 4 in 2 files (journal.py, dispatch_line.py); `READER_ROOTS|RECORDS\b|LEDGERS|HEAD_FORMS|IMPORT_FORMS|\bMECHANISM\b` (case-sensitive) -> 4, all `NOT_LEDGERS` in carry.py (no clash in dispatch.py); `forge_code|8266|rules_coordinator|57344` (plus forge/tests) -> 1, boot-diet SKILL.md prose (the positive control): no test pins a ceiling.
- forge/tools/dispatch.py (81 in B, 9 in R). journal.py: changes in N1 (late import, like related). dispatch_line.py: unchanged (ROLES kept, no module import added). budget.py: unchanged. test_token_tools.py, test_dispatch_paths.py: change in N1. test_dispatch_line.py: unchanged. forge/mechanisms.json: unchanged (no new item). COORDINATOR.md: changes in N1. CLAUDE.md: unchanged. 8 ledgers, records: unchanged.
- forge/tools/journal.py (137 in B, 22 in R). seeded.py, price.py, worklist/snapshot/words/retro.py, session_start/dispatch_line/_io/budget.py: unchanged (load/states/git helpers; the accept output's reader is the Lead). test_token_tools.py: one assertion added. test_worklist.py, test_hooks.py, test_dispatch_line.py, refs.json, carriers.json, calibration.md, session-handoff SKILL.md: unchanged.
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

## 9 Reading trail
Read (this round): verdict t-9235 (whole); the earlier draft (whole); the brief (whole); dispatch.py 1-100 and 186-484; size_ratchet.py (whole); rule_cuts.py head; rule-cuts.json; budgets.json; ratchets.py judge_raises, tree_names, text_file; journal.py changed, beyond, owns_line; carry.py DIR, NOT_LEDGERS, is_ledger; COORDINATOR.md 143-182 and the readers and Acceptance lines (Grep); builder.md (whole); designer.md Readers and Size; siblings.md; ledger rows FO-1057, FO-1078, FO-2045, FO-2046, FO-2047, FR-1081; builder T2, T4, T9 task.md, T5 and T9 key.yaml; test_seeded.py test names; test_dispatch_paths.py helpers (Grep). Greps: section 7; W-350 in C:/QAFactory/forge2-repo/forge/owner-words.yaml; `task\.md|Expected bare` in T2/T4 keys (no task.md premise there). Not run (no shell): every command; byte deltas are character counts, `estimate` until N1's size_ratchet; this file's size: the Lead's `wc -c`.
