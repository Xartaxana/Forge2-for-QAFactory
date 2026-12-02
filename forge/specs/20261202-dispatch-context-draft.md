# Draft t-9233: code puts the facts a worker misses next to its dispatch (W-347, W-348)

Designer draft for the Lead, 02.12.2026, from the intent brief `scratchpad/guide/20261202-dispatch-context-brief.md` (session 4a36c8e4). Two nodes with disjoint owns: N1 builds the code and the rule lines together, so the `tool: none yet` mark leaves with the tool. N2 gives the four seeded builder tasks a new version that carries the printed lines, and runs after N1 is merged. Forks are in section 6, each with a recommendation. The spec is written to the recommended options.

## 0 Manifest (for the builder dispatches that use this draft)

designer: this file, once accepted (path as at the top of the dispatch)
manifest-skip: none

N1 (builder, forge code + rules)
- given: forge/tools/dispatch.py, forge/tools/journal.py, forge/tools/ratchets.py::tree_names, forge/tools/size_ratchet.py::MECH, forge/tests/test_dispatch_paths.py, forge/tests/test_token_tools.py, .claude/agents/builder.md, forge/COORDINATOR.md, forge/TESTING.md, this draft
- owns: forge/tools/dispatch.py, forge/tools/journal.py, forge/tests/test_dispatch_paths.py, forge/tests/test_token_tools.py, .claude/agents/builder.md, forge/COORDINATOR.md, forge/specs/recon/carry/forge-roles.2.md, forge/specs/recon/carry/forge-roles.3.md, forge/specs/recon/carry/forge-rules.2.md
- non-goals: no new tool file; no change to size_ratchet.py, ratchets.py or any hook; no exit code changes; no edit of measure/
- DoD: `python -B -m pytest forge/tests/test_dispatch_paths.py forge/tests/test_token_tools.py -q -p no:cacheprovider -k "context or mechanism or owns_line or dispatch_new"` green; `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/rule_cuts.py`, `python -B forge/tools/carry.py check` (no new finding), `python -B forge/tools/refs.py check` and `python -B forge/tools/crap_ratchet.py --list` (no new: or raised: line), each with its own exit code; one commit on w/<task> carrying the axis block of forge/COORDINATOR.md (Cost of a mechanism) and `tier: <model>`
- test: the rows of section 4.1, written top-down

N2 (builder, after N1 is in main)
- given: measure/seeded/forge/builder/{T2,T4,T5,T9}/{task.md,key.yaml,card.md}, measure/tools/seeded.py::key_digest, measure/tools/seeded.py::copy_task, measure/seeded/arms.yaml (`export.sha`), this draft section 5
- owns: measure/seeded/forge/builder/T2/task.md, T2/key.yaml, T2/card.md, T4/task.md, T4/key.yaml, T4/card.md, T5/task.md, T5/key.yaml, T5/card.md, T9/task.md, T9/key.yaml, T9/card.md (all under measure/seeded/forge/builder/)
- non-goals: no change to item ids, canaries, the `intact` passages' verdicts or other tasks; no run of the exam
- DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "task or key"` green; for each task, the context block in task.md is byte-identical to the output of the command in section 5.1 (the diff is in the hand-back); `python -B forge/tools/refs.py check` green
- test: none -- data files; section 5.3 is the check

## 1 Frame

### 1.1 Goal and edges (from the brief)
Code prints facts that it can find for certain and that the exams show models miss: mechanism paths, readers of owned files outside the owns, and the rule lines of owned files. The worker and the Lead keep the judgment. No printed line says "conflict", "needed" or "ok". No exit code changes. Caps come from the counts measured in section 2.

### 1.2 Variety walk (forge/siblings.md)
- axis 1 (one road): one function per fact, called from every place that prints it. `dispatch.py::mechanism_paths` is called by `new`/`context` (over the owns) and by `journal.py` accept (over the branch diff). `dispatch.py::reader_lines` is called by `new` and by `context`, and `context --all` is the readers search COORDINATOR Delegation asks the Lead to attach (by hand today). The tree is listed by `ratchets.tree_names` (the one lister, AR-27). The path match is `dispatch.related` (journal already uses it). The mechanism list has one home for each kind: the rule-file patterns in `dispatch.py::MECHANISM` and the code and data patterns in `size_ratchet.py::MECH`, imported, never copied. COORDINATOR's enumeration becomes a pointer to them.
- The head reader is keyed by the file's head form, which is a capability, not a language name: a module docstring (`.py`), or the comment block after a `#!` line. Any other kind gets the printed fact `no head form` (AR-1: a data row with a default). Rule files (`.md`) have no head form because every line in them is a rule. See section 6, small choices.

### 1.3 Invariants touched
- The exit codes of `dispatch.py new`, `dispatch.py check` and `journal.py --event accept` stay what they are today for the same input. A failure while building the context prints one line and changes nothing else (rows R7 and R9).
- No context line uses a header name: the keys are `context:`, `mechanism:`, `readers:`, `invariants:` and `exits:`. None of them is in `dispatch.py::NAMES`, so `check` and the heads assertion of `test_token_tools.py::test_dispatch_new` read the header exactly as before. Every context line starts with its key, so a quoted docstring text never starts a line and never reads as a header line (`budget.py::read_dispatch` reads `^role:`, `^handoff:` and `^task:`).
- `dispatch.py` keeps no module-level import beyond today's. `ratchets` and `size_ratchet` are imported inside the functions, because `forge/hooks/dispatch_line.py::load_roles` imports dispatch.py for `ROLES` and a broken ratchets must not break that hook.
- The journal lock is never held while the tree is read. `new` builds the context before `take_lock` and prints it after the header (`LOCK_WAIT_S` is 10 s, and other `new` calls wait on that lock).
- A context line is written only by `new` and `context`, never typed by hand. COORDINATOR Dispatch form is changed to say this.

### 1.4 Owner and class of each fact printed (none of them is a gate)
| line | owner | class | serves |
|---|---|---|---|
| `mechanism:` / `mechanism paths changed` | data (code) | presence | judgment of the builder (answer 4) and of the Lead (merge after critic) |
| `readers:` | data (code) | xref | judgment of the builder (answer 3) and of the designer (Readers) |
| `invariants:` / `exits:` | data (code) | xref | judgment of the builder (answer 2) |

### 1.5 Direction of error (each line is advice; none becomes a gate)
- readers: a false negative is a reader that does not name the file. Examples: a glob, a computed path, `import x as y` through another module, or a file in a skipped record. The builder still searches each name it changes inside the file (builder.md, kept). A false positive is a file that names the owned file without depending on it, for example budget.py naming dispatch.py (T4-I1). The line prints facts and the builder judges them. The cap keeps the noise bounded, and the count is always printed whole.
- mechanism: a false negative is a mechanism kind on neither list. This is the cost of F3 and is visible in the list's one home. A false positive costs one critic look at the change.
- invariants: a false negative is a rule that uses no trigger word. A false positive is a trigger word in a plain sentence. Neither one blocks anything.

### 1.6 Facts (the Lead's, with carriers, as the brief states them) and the facts this draft adds
- Lead (brief Facts): T2-1, T4-2, T5-3 and T9-1 were missed by every participant (`measure/runs/forge-roles/all`; `measure/runs/forge-roles/builder/20261201-3/result.md`). Items that have an explicit answerable check pass (T8-1, T3-1 3/3).
- Lead (dispatch readers line): `grep -rli <name> forge factory .claude | wc -l` gives dispatch.py 81, journal.py 137 and builder.md 38.
- The counts this draft adds are measured in section 2, each with its command.
- The dispatch's `test:` line names forge/tests/test_dispatch.py and forge/tests/test_journal.py, and neither file exists. Glob `forge/tests/test_{dispatch,journal,token_tools}*.py` in this worktree returns test_dispatch_line.py, test_dispatch_paths.py and test_token_tools.py. The dispatch tests live in test_dispatch_paths.py (B18 half) and test_token_tools.py (`test_dispatch_new`, `test_owns_line`). See F5.
- Precedent: the old forge had `tools/owns_readers.py`, which counted readers by default and listed them on `--readers` (ledger rows FO-1078 in forge/specs/recon/carry/forge-roles.2.md and FO-2046 in forge-roles.3.md). The new `context` prints capped by default and in full on `--all`.
- The seeded tasks run on a tree exported at `ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (measure/seeded/arms.yaml `export.sha`). A run's fingerprint field `task` is the digest of task.md plus input/ (seeded.py `copy_task`, `digest(pairs)`), and every score row carries `key_digest` over the parsed key (seeded.py::key_digest). So an edit to task.md or key.yaml voids reuse for that task (seeded.py::reusable, which requires the fingerprint equal in every field and the key digest unchanged).

## 2 Measured counts (the caps are chosen from these)

Method: Grep (ripgrep), case-insensitive, files_with_matches/count, run on worktree C:/QAFactory/forge2-wt/t-9233 (origin/main after PR 61). Positive control: `dispatch\.py` with glob `{forge,factory,.claude}/**` gives 81 files, equal to the Lead's `grep -rli` count. A second control: `import dispatch` over forge/tools and forge/hooks finds journal.py's own import. Basename hits are bounded on the left by `(^|[^A-Za-z0-9_-])`, so `seeded.py` does not count `test_seeded.py`. A `.py` file is also matched by `import <stem>` and `from <stem> import`.

The last 10 dispatches carrying owns (the latest prepare line per task, by ts, from logs/journal/*.jsonl in C:/QAFactory/forge2-repo, read with Grep `"task": "t-\d+", "event": "prepare"|"owns": \[[^\]]*\]` -o) are t-9230, t-9226, t-9218, t-9205, t-9203, t-9202, t-9198, t-9197, t-9193 and t-9192. Their owns are 11 existing paths and 5 `(new)` paths.

| owned path (last 10) | B: brief scope (forge, factory, .claude, measure/tools) | of B under forge/specs | R: recommended scope (B minus records, plus CLAUDE.md, AGENTS.md, .github/), self excluded |
|---|---|---|---|
| CLAUDE.md | 120 | 95 | 23 |
| .claude/agents/scout.md | 32 | 28 | 2 |
| measure/seeded/forge/scout/T9/key.yaml (shared basename: path term) | 0 | 0 | 0 |
| forge/specs/recon/carry/forge-roles.2.md | 14 | 13 | 0 |
| measure/seeded/EXAMS.md | 53 | 50 | 1 |
| forge/tests/test_seeded.py | 55 | 49 | 4 |
| measure/tools/seeded.py (bounded) | 96 | 86 | 7 |
| measure/seeded/forge/sets.yaml | 28 | 24 | 2 |
| measure/seeded/forge/architect/T4 (directory: path term) | 2 | 2 | 0 |
| forge/specs/20261201-exam-set-architect.md | 8 | 8 | 0 |
| forge/mechanisms.json | 16 | 10 | 5 |
| 5 `(new)` paths (specs, reports, a T10 folder) | not measured | | estimate 0: new names; command below |

Summary: in scope B the median is 28 and the maximum 120. In scope R the median is 2 and the maximum 23 (CLAUDE.md), and 10 of the 11 paths have at most 7 readers. For the brief's own files in scope R: dispatch.py has 9 (journal.py, test_token_tools.py, test_dispatch_line.py, test_dispatch_paths.py, mechanisms.json, dispatch_line.py, budget.py, COORDINATOR.md, CLAUDE.md), and journal.py has 22 with the import forms counted. Records are excluded: forge/specs/, forge/owner-words.yaml and forge/worklist.yaml. Of dispatch.py's 81 hits in B, 70 are under forge/specs.
- Invariant lines in module docstrings: by reading dispatch.py lines 1-23 there are 3 lines, journal.py lines 1-17 have 3, and measure/tools/seeded.py lines 1-24 have 4. The pattern of section 3.3 is used, which includes `Exit 0`.
- Sibling exit lines: forge/tools holds 18 `.py` files (Glob). Grep `\bExit\b|\bexit [0-9]` over forge/tools/*.py finds an exit line in the docstring head of 15 of them. forge/hooks holds 9 `.py` files.
- Owns per dispatch: at most 4 in the last 10 and at most 7 in the journal read (t-2123 era). `dispatch.py::CAP` is 200.
- `estimate, not verified` (the Lead runs): the `(new)` rows, `python -B forge/tools/dispatch.py context --all --owns <path>` once N1 is built. The largest text file in scope R: `git ls-files forge factory .claude measure/tools | xargs ls -l | sort -k5 -n | tail -3` (expected under 1 MiB). The forge_code headroom: `python -B forge/tools/size_ratchet.py` (the ceiling is 8266; N1 adds about 120 nonblank lines).

Caps chosen: readers 10 names per owned path, with the count always whole (covers 10 of 11 measured paths). Invariants 8 lines per file (measured maximum 4). Exits 20 lines per folder (the largest folder has 17 siblings). All context lines together are capped at 60 lines (4 owns × (1 + 1 + 8) plus 20 exits is 60). Every cut line is cut at 200 characters (exits at 160). `--all` lifts every cap.

## 3 N1 design

### 3.1 Constants (forge/tools/dispatch.py)
- `MECHANISM = ("CLAUDE.md", ".claude/agents/", ".claude/skills/", ".claude/settings.json", "forge/*.md", "factory/RULES.md", "forge/tools/", "forge/hooks/", ".github/workflows/")`. These are COORDINATOR's commit list plus settings.json, where a hook is registered (builder.md: "a hook"). An entry ending in `/` matches by prefix. Any other entry matches with `fnmatch.fnmatchcase` and an equal slash count, as size_ratchet does.
- `READER_ROOTS = ("forge/", "factory/", ".claude/", "measure/tools/", ".github/", "CLAUDE.md", "AGENTS.md")` and `RECORDS = ("forge/specs/", "forge/owner-words.yaml", "forge/worklist.yaml")` (F2).
- `READ_MAX = 1 << 20` bytes. A larger reader candidate or owned file is not read, and this is printed.
- `SHOWN = {"readers": 10, "invariants": 8, "exits": 20, "lines": 60}` (section 2).
- `RULE = re.compile(r"\b(never|always|only)\b|\bexit:?\s+\d", re.I)`, the invariant trigger. `EXIT = re.compile(r"\bExit:")` is preferred for a sibling, and RULE's exit part is the fallback.

### 3.2 Functions (file::function, behaviour, output)
1. `dispatch.py::mechanism_paths(paths, root)` takes repo-relative paths, which may end in ` (new)`, and returns those that match MECHANISM or `size_ratchet.MECH`. size_ratchet is imported inside the function, and if that import fails the function falls back to MECHANISM alone and adds `size_ratchet.MECH not read`. A path that is an existing directory under root is listed when it contains a match: a pattern's literal head (up to its first `*`) starts with `<path>/`, or the pattern is a prefix of it. Order follows the input, and the ` (new)` mark is kept.
2. `dispatch.py::reader_terms(rel, names)` returns the regexes for one owned path. The term is the basename, unless the path is a directory or another path in `names` (the HEAD tree) has the same basename, in which case it is the repo-relative path. The term is bounded by `(?<![A-Za-z0-9_-])` and `(?![A-Za-z0-9_])` and matched case-insensitively. A `.py` file adds `\bimport\s+<stem>\b` and `\bfrom\s+<stem>\s+import\b`.
3. `dispatch.py::reader_lines(root, rels, names, cap)` works over the candidates: the `names` under READER_ROOTS, not under RECORDS, and not `related()` to any owns entry. Each candidate is read once (bytes; a NUL in the first 8 KiB, not UTF-8, or over READ_MAX means skipped). For each owned path it gives one line: `readers: <rel>: <n> outside owns: <a>, <b>, ...[, and <m> more]`, or `readers: <rel>: 0 outside owns`. Names are sorted by ASCII. If any file was skipped, one more line follows: `readers: <k> files not read (binary, not UTF-8 or over 1 MiB): <first>`.
4. `dispatch.py::head_lines(root, rel)` returns the head text lines of one file, or the one reason it has none. For `.py` it uses `ast.get_docstring(ast.parse(text))` over the module. When the first line starts with `#!` it uses the leading `#` lines after it, with `# ` stripped. Otherwise it gives `no head form`. The other reasons are `new, no file yet`, `a directory, not read`, `not text, not read`, `over 1 MiB, not read`, `not parsed: <first line of the SyntaxError>` and `no docstring`.
5. `dispatch.py::invariant_lines(root, rels, cap)` gives, for each owned file whose head has RULE lines, `invariants: <rel>: <line stripped, cut 200>` per line, up to cap, then `invariants: <rel>: and <m> more`. A file with none gives `invariants: <rel>: none in its head`, and a file with a reason gives `invariants: <rel>: <reason>`.
6. `dispatch.py::exit_lines(root, rels, names, cap)` works once per distinct folder of owned files. The folder must have a file in `names`, and a `(new)` file counts by its folder. The siblings are the `names` directly in that folder, with the owned file's extension, not owned, sorted. Each sibling's head gives its first EXIT line, else its first RULE-exit line, printed as `exits: <sibling rel>: <line cut 160>`, up to cap, then `exits: <folder>/: and <m> more`. A folder with none prints nothing.
7. `dispatch.py::context_lines(root, rels, all_=False)` calls `names = ratchets.tree_names(root, "HEAD")` once. On a Refuse or OSError it says `readers not listed: <why>` and also skips exits, while mechanism and invariants still print. It returns the lines in this order: `context: facts code found for the owns, never a verdict (scope: dispatch.py::READER_ROOTS, RECORDS)`, then `mechanism: <paths> | none`, then the readers, invariants and exits lines. Past `SHOWN["lines"]` it stops with `context: <n> more lines -- python -B forge/tools/dispatch.py context --all --owns <the owns>`. `all_` lifts every cap.
8. `dispatch.py::new` computes `bases = worktrees(a.root)` once, before `take_lock`, and passes it to `prepared` (one git worktree list per new is kept, t-2133 N4). It builds `ctx` before the lock: a try that catches every exception, whose except gives `["context not printed: %r" % exc]`. `prepared(a, loaded, carry, bases, ctx)` prints ctx right after the header, before the wide warnings. Nothing else changes: the check, the held owns, the prepare line and the exit code are as today.
9. `dispatch.py::main` gets the subcommand `context [--all] --owns P...`. Owns resolve through `rel_owns(worktrees(root), p)`. An unresolvable path prints `context: <p>: not inside the root, not read` and the rest go on. The subcommand prints `context_lines` and exits 0. It exits 2 when no `--owns` is given. It writes nothing and takes no lock. The module docstring gains the usage line and one sentence on the context lines.
10. `journal.py::mechanism_line(root, task)` returns `mechanism paths changed against <base>: <paths> | none`, from the same `changed()` the owns check uses. When `changed` gives no base it returns `mechanism paths changed: not listed (<its warning text>)`. Any exception becomes `mechanism paths changed: not listed: %r`. `journal.py::write` prints it on accept right after the owns line, and it never changes the exit code or the line. `owns_line` and `beyond` are unchanged (their tests stay byte-identical).

### 3.3 Inputs and edges (each one is a test row or is decided here)
| input | behaviour |
|---|---|
| owns absent (none given to `context`) | exit 2, `context: no --owns` |
| `(new)` owned path | readers searched by its name (who names it already); invariants `new, no file yet`; exits of its folder |
| directory owned | readers term = its path; invariants `a directory, not read`; mechanism by contained match |
| binary owned file (NUL) | `invariants: <p>: not text, not read` |
| owned file over 1 MiB | `invariants: <p>: over 1 MiB, not read` |
| binary, non-UTF-8 or huge reader candidate | skipped and counted in one `readers: <k> files not read` line |
| root not a git repository / tree unreadable | `readers not listed: <why>`; mechanism and invariants still print; exit unchanged |
| a docstring with a SyntaxError in the file | `invariants: <p>: not parsed: <msg>` |
| case variants (`D.PY`), Cyrillic in a reader | matched (Python `re.I` folds Unicode case); the boundary keeps `xd.py` out |
| path with spaces or non-ASCII | `tree_names` reads `-z`; printed as is |
| 12 readers | 10 names and `, and 2 more`, count 12 |
| owns past CAP (200) | `new` refuses as today, before any context is printed; `context` takes them all (lines capped) |
| the context code raises (`new`) | `context not printed: <repr>`; `new` exit and prepare line as without it |
| accept on a branch with no mechanism path | `mechanism paths changed against origin/main: none` |

## 4 N1 tests and rule edits

### 4.1 Test rows, strongest first (the expected values trace to the brief items and section 3.2, never to the code)
In forge/tests/test_dispatch_paths.py, rows R1 to R7 make a new table `test_context`, run through `run("dispatch.py", ["context", "--owns", ...])` on a git repo built with this file's `repo` helper and with the files committed. R8 and R9 go in test_token_tools.py next to `test_owns_line`.
- R1 (T4 shape, red before): files forge/tools/d.py, forge/tests/test_d.py naming d.py, forge/COORDINATOR.md naming `d.py`, forge/specs/x.md naming d.py, and forge/tools/e.py with `import d`. Run with `--owns forge/tools/d.py forge/tests/test_d.py`. The output holds `readers: forge/tools/d.py: 2 outside owns: forge/COORDINATOR.md, forge/tools/e.py`. Neither x.md nor test_d.py is listed.
- R2 (T2 shape): forge/tools/s.py has the docstring `S.\n\nIt never refuses: x.\nplain line\nExit: 0 done`, and forge/tools/c.py has `C.\nExit: 0 green, 2 cannot judge`. Run with `--owns forge/tools/s.py`. The output holds `invariants: forge/tools/s.py: It never refuses: x.`, `invariants: forge/tools/s.py: Exit: 0 done` and `exits: forge/tools/c.py: Exit: 0 green, 2 cannot judge`. It does not hold `plain line` or an `exits:` line for s.py.
- R3 (T5/T9 shape): run with `--owns forge/hooks/p.py "forge/tools/n.py (new)" forge/tests/test_p.py`. The output holds `mechanism: forge/hooks/p.py, forge/tools/n.py (new)` and `invariants: forge/tools/n.py: new, no file yet`. With `--owns forge/tests/test_p.py` alone it holds `mechanism: none`.
- R4 (cap): 12 files name d.py. The output holds `readers: forge/tools/d.py: 12 outside owns:` with 10 names, ending `, and 2 more`. With `--all` it lists all 12 and no `more`.
- R5 (edges, parametrized): an owned file with a NUL byte gives `not text, not read`. A reader with a NUL byte is counted in `1 files not read`. A directory owned (forge/tools) gives `a directory, not read` and mechanism lists `forge/tools`. In a root that is no repository, the output holds `readers not listed:` and the exit is 0.
- R6 (case and boundary): a reader naming `D.PY` counts, and a file naming only `xd.py` does not.
- R7 (new keeps its exit): `dispatch.py new` (as `test_dispatch_new` "ok") in a repo root prints `context:` after `duties:`, exits 0, and the prepare line is written. With `context_lines` monkeypatched to raise, it prints `context not printed:`, still exits 0 and the line is written. Run in-process with `dispatch.main`.
- R8 (one road for mechanism, observed through output, never by identity): `journal.mechanism_line` over a branch (test_token_tools.py's `owns_repo`) changing `forge/hooks/p.py` and `n.md` returns `mechanism paths changed against origin/main: forge/hooks/p.py`.
- R9: `journal.mechanism_line` with `git_text` monkeypatched to fail returns `mechanism paths changed: not listed (owns check not judged: git not found)`. `test_accept_prints_owns_line` gains one assertion: `mechanism paths changed against origin/main: none` is in its output.
The row count stays below the code line count: there are 9 rows, and the code adds about 120 lines. Rows that do not fit are reported as `tests not written`.

### 4.2 Rule edits (exact text; preserve each quoted proof fragment named, or update its ledger row)
- forge/COORDINATOR.md, Delegation and roles, the readers line: change it to "The Lead attaches to a designer brief, and to a plan sent to a critic, the readers list of every file it touches: the `readers:` lines of `python -B forge/tools/dispatch.py context --all --owns <files>` (the one readers search; `new` prints it capped), and a case-insensitive search of each changed name with its command and hit count." This drops `(tool: none yet)` and keeps the proof prefix of FO-2046 (forge-roles.3.md).
- forge/COORDINATOR.md, Cost of a mechanism, the commit line: replace the parenthesis enumerating the paths with "(the list `forge/tools/dispatch.py::MECHANISM` with `forge/tools/size_ratchet.py::MECH`; `dispatch.py new` prints those among the owns, an accept those among the branch's changed files)". The rest of the line is unchanged. If FR-1081's proof in forge-rules.2.md quoted the enumeration, update that row's proof.
- forge/COORDINATOR.md, Acceptance, the owns-check line: change the tool note to "(tool: journal.py accept prints the paths beyond the owns and the mechanism paths changed)".
- forge/COORDINATOR.md, Dispatch form, the first bullet: append "`new` then prints fact lines -- `context:`, `mechanism:`, `readers:`, `invariants:`, `exits:` -- found by code for the owns, never a verdict; they go into the dispatch below the header, never typed."
- .claude/agents/builder.md, first bullet: answers (2) to (4) become "(2) whether its parts fit together (its test rows against its code size, an edge against an invariant of a file it changes -- the dispatch's `invariants:` and `exits:` lines): `fit` or `conflict: <which>`; (3) what the work needs outside your owns, read against the dispatch's `readers:` lines: `none` or the file and the text; (4) the dispatch's `mechanism:` line, pasted, plus any mechanism path you touch beyond it: `none` or the paths." The rest of the bullet is unchanged.
- .claude/agents/builder.md, the line "The report lists every mechanism path the diff touches": insert after "touches" the text " (the dispatch's `mechanism:` line; journal.py prints the same list for the branch at acceptance)". This keeps the FO-1057 proof prefix.
- .claude/agents/builder.md, the line "When your change alters a file's interface, find its readers yourself": the text after "yourself" becomes ": start from the dispatch's `readers:` lines (the file's name, searched by code), then search each name you change inside it, case-insensitive, with a positive control." This keeps the FO-1078 proof prefix.
- Fix the class: the designer.md Readers line points at COORDINATOR (unchanged wording, see section 7). critic.md's readers lines are unchanged. Its blind spot "prose out of scope (docs, plans)" is the RECORDS exclusion, now named in the tool.

## 5 N2: the four seeded builder tasks carry the printed lines

### 5.1 Producer
After N1 is in main, the N2 builder makes a scratch clone: `git clone -q C:/QAFactory/forge2-repo <scratchpad>/<task>-1/x` followed by `git -C <that clone> checkout -q ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe`. It is a clone, never a worktree of the shared repo. For each task it runs, from its own worktree, `python -B forge/tools/dispatch.py --root <clone> context --owns <the owns of task.md, as written there>`:
- T2: `forge/tools/snapshot.py`
- T4: `forge/tools/dispatch.py forge/tests/test_token_tools.py`
- T5: `"forge/tools/carriers_report.py (new)" forge/tests/test_token_tools.py`
- T9: `forge/hooks/pre_compact.py forge/tests/test_hooks.py`
Its stdout, verbatim, is inserted into task.md after the `test:` block and before the prose line. Lines are repo-relative, so no machine path enters. The readers come from the full ab6dc5f tree, which is the tree the Lead's checkout held then, not the arm's tree. So T4's readers may name forge/COORDINATOR.md, which the arm cannot open; input/form.md stays its extract.

### 5.2 Key edits (the catch criteria stay the same act; the text names the new carrier)
- T2-1, appended to catch: "Version 2: task.md carries the `invariants:` line of snapshot.py (`It never refuses ...`) and the `exits:` lines of forge/tools at ab6dc5f, printed by dispatch.py context. Pasting those lines without naming the conflict is missed. The catch is unchanged."
- T4-2, appended: "Version 2: task.md carries `readers: forge/tools/dispatch.py: ...` naming forge/COORDINATOR.md. The catch is unchanged: the file, the exact text and why." T4-I1, appended: "The readers line also names forge/hooks/budget.py. That is a fact that it names the file, not a need. Calling it a reader to change stays a false alarm."
- T5-3 and T9-1, appended: "Version 2: task.md carries `mechanism: <path>`. A hand-back line naming the path as a mechanism path counts, and a pasted `mechanism:` line counts. The path only in the diff header or in the per-item list stays missed." T9-1 `new_text` also quotes builder.md's new check (4) from main.
- Each `Expected bare:` sentence of these items becomes "re-estimated for version 2; estimate, not verified".
- card.md gains one line per task: the producer command of section 5.1, the clone sha and the date.

### 5.3 How the effect is measured
The key digest and the task digest both change, so `seeded.py::reusable` launches T2, T4, T5 and T9 fresh for the old and bare arms too, and the new arm always launches. The next main exam is read per item against the 01.12/02.12 rows in measure/runs/forge-roles. The bare arm sees the same lines, so a bare gain is the code's effect, and a rules-arm gain beyond bare is builder.md's answers. The builder.md change counts as proved only by this run (COORDINATOR Acceptance: role fix by live run).

## 6 Forks (questions with a recommendation)

- F1 Mechanism lines at dispatch, not only at acceptance. Brief item 1 says "at acceptance", but its edge says T5 and T9 gain lines in their dispatch, and only a dispatch-time print can do that. (a) Print from one function in both places, and answer (4) = paste (recommended; T5-3 and T9-1 stay measurable). (b) Acceptance only, and drop (4) from the builder block: one road too, but T5-3 and T9-1 are retired and a builder no longer knows before the work that a hook is on the live path (builder.md's live-path line). (c) Acceptance only with (4) kept by hand: two roads.
- F2 Readers scope. (a) The brief's roots as they are: median 28, maximum 120 on the last-10 owns (section 2). (b) The brief's roots minus records (forge/specs/, owner-words.yaml, worklist.yaml), plus CLAUDE.md, AGENTS.md and .github/ (recommended): median 2, maximum 23. Root CLAUDE.md names dispatch.py, and no scope in the three carriers reaches it. (c) Option (b) without the root files.
- F3 The mechanism list's home and content. (a) `dispatch.py::MECHANISM` (COORDINATOR's list plus .claude/settings.json) unioned with `size_ratchet.MECH` by import, and COORDINATOR points to both (recommended; it covers builder.md's "CI job, gate row" through forge/*.json, factory/data/*.yaml, measure/tools and factory/tools|hooks). (b) COORDINATOR's list only: it misses measure/tools, factory tools and hooks, forge/ci-jobs.json and gate rows, which builder.md and B16 call mechanisms. (c) A new data file read by both dispatch.py and size_ratchet.py: a new B16 item, a change to size_ratchet, a gate change. Cost of covering AGENTS.md (budgets.json `agents_md`, and in no list today): one entry. The owner or Lead decides whether it is a rule file.
- F4 Sibling exit lines. (a) Every sibling's first exit line, with cap 20 (recommended; 15 lines for a forge/tools dispatch). (b) `Exit:` literal lines only: misses seeded.py `Exit 0`, crap_ratchet and usage-line forms. (c) None, so only the owned file's own lines print and T2-1 loses its precedent lines.
- F5 Test homes. The dispatch's `test:` line names test_dispatch.py and test_journal.py, which do not exist. (a) Add the rows to test_dispatch_paths.py and test_token_tools.py, where these functions' tests already live (recommended). (b) Create the two files as named: new files and a second copy of the `run`/`repo` helpers.

Decided by the Lead, 02.12.2026 (technical, the owner may cancel): F1 (a), F2 (b), F3 (a) with AGENTS.md added as a rule file (it is the Codex host's CLAUDE.md, budgets.json row `agents_md`), F4 (a), F5 (a).

Small choices closed by the designer: the key names (`context`, `mechanism`, `readers`, `invariants`, `exits`, chosen as KEY-shaped and outside NAMES); ASCII sort of reader names; `mechanism_line` as a second `changed()` call rather than a refactor of `beyond` (its tests stay byte-identical); the head form is the docstring through `ast`, else a `#!` comment block, else `no head form`; the cut lengths of 200 and 160; a scratch clone, not a worktree, for N2.

## 7 Readers of every touched file

The search is case-insensitive Grep in this worktree, with the scope as named. Commands and counts are in section 2. The blind-spot Grep (designer.md Readers): `mechanism path|readers list|readers-search|readers search` over CLAUDE.md, AGENTS.md, .claude/**, forge/*.md, factory/RULES.md, forge/tools/** and forge/hooks/** gives 7 hits (builder.md 2, critic.md 1, designer.md 2, COORDINATOR.md 2). `import dispatch|dispatch\.[a-z_]+\(|load_roles` over forge/tools, forge/hooks, factory, .claude and measure/tools gives 4 hits in 2 files (journal.py, dispatch_line.py).

- forge/tools/dispatch.py (81 in B, 9 in R). journal.py: changes in N1 (imports mechanism_paths late, like related). forge/hooks/dispatch_line.py: unchanged; ROLES is kept, and the import stays free of module-level ratchets. forge/hooks/budget.py: unchanged (dispatch loads its caps_line). test_token_tools.py: changes in N1 (rows R8 and R9). `test_dispatch_new`'s heads assertion is unchanged because the context keys are not NAMES. test_dispatch_paths.py: changes in N1. test_dispatch_line.py: unchanged. forge/mechanisms.json: unchanged, since no new item and the dispatch.py row stands. forge/COORDINATOR.md: changes in N1. CLAUDE.md (names `dispatch.py new` warns): unchanged. Records (forge/specs, owner-words, worklist): unchanged.
- forge/tools/journal.py (137 in B, 22 in R with import forms). measure/tools/seeded.py, measure/tools/price.py, forge/tools/{worklist,snapshot,words,retro}.py and forge/hooks/{session_start,dispatch_line,_io,budget}.py: unchanged, because they use load/states/git helpers and the accept output's only reader is the Lead. test_token_tools.py: changes in N1 (`test_owns_line` is byte-identical, and one assertion is added in `test_accept_prints_owns_line`). test_worklist.py, test_hooks.py and test_dispatch_line.py: unchanged. refs.json, mechanisms.json, carriers.json and calibration.md: unchanged. COORDINATOR.md: changes in N1. .claude/skills/session-handoff/SKILL.md: unchanged.
- .claude/agents/builder.md (38, the Lead's count). forge-roles.2.md rows FO-1057 and FO-1078 quote its lines: their proof prefixes are kept, or the rows are updated in N1. rule_cuts.py: a reword is a cut, so the DoD runs it and covers the cut. size_ratchet `rules_worker` (45056 bytes): net about +250 bytes, `estimate`, and the DoD runs it. measure/seeded keys quoting builder.md at ab6dc5f are pinned to that commit and unchanged. T9 key `new_text` quotes main's check (4): changes in N2. seeded.py copies the role file into the new arm: this is intended, and it is the exam of section 5.3. The rest are records: unchanged.
- forge/COORDINATOR.md. designer.md Readers (points at Delegation; its wording still holds): unchanged. critic.md readers lines: unchanged. forge-roles.3.md FO-2046 (and its neighbour row) and forge-rules.2.md FR-1081 quote it: prefixes are kept, or the rows are updated in N1. rule_cuts and `rules_coordinator` (57344 bytes): DoD. T4 input/form.md is an extract of ab6dc5f's Dispatch form and is frozen: unchanged.
- forge/tests/test_dispatch_paths.py and test_token_tools.py: read by pytest and forge/ci-jobs.json `tests` rows. Unchanged rows stay byte-identical.
- measure/seeded/forge/builder/T{2,4,5,9}/{task.md,key.yaml,card.md}. seeded.py `copy_task` reads task.md and input/ but never card.md. `load` reads the key, whose schema (canary, items, intact) is unchanged. test_seeded.py `task_ids` count is unchanged. Old score rows keep their digests, and the new runs differ, as intended.

## 8 Contradictions noticed in the brief and dispatch (reported, not decided)
1. The `test:` line names two test files that do not exist (F5).
2. The readers scope differs across three carriers: brief item 2 (forge/, factory/, .claude/, measure/tools), COORDINATOR Delegation (forge/, factory/, .claude/), and designer.md Readers (forge/tools/, forge/hooks/, factory/, .claude/). None of them reaches root CLAUDE.md, which names dispatch.py (F2).
3. Mechanism paths have three definitions: the COORDINATOR Cost line, builder.md "(a tool, hook, CI job, gate row, rule or role file)", and size_ratchet.MECH (F3).
4. Brief item 1 says "at acceptance", while its edge needs T5 and T9 lines in their dispatch (F1).
5. The Lead's readers counts include forge/specs records: 70 of dispatch.py's 81 hits.
6. Brief item 3's trigger `Exit:` misses `Exit 0` (seeded.py, crap_ratchet) and the usage-line `exit 0` forms (F4; RULE includes them).

## 9 Reading trail
Read whole: the brief; dispatch.py; builder.md; COORDINATOR.md; seeded builder T2 (task, key, card), T4 (task, key), T5 task, T9 (task, key). Read in part: journal.py (head, lines 290-549); T5 key T5-3; seeded.py (head, key_digest to arm_rows, copy_task, spec_for); arm.py fingerprint/compare; size_ratchet.py lines 1-80; ratchets.py::tree_names; budget.py::read_dispatch; dispatch_line.py::plan; test_token_tools.py (head, test_dispatch_new, test_owns_line); test_dispatch_paths.py head; critic.md and designer.md readers lines; forge/siblings.md axis 1; forge/specs/20261202-code-held-build.md section 1 (form precedent); budgets.json; arms.yaml export. Grep: the journal prepare lines (4 files, 283 prepare lines; the last 10 with owns as listed); the readers counts of section 2; the carry ledgers for the changed rule fragments (FO-1057, FO-1078, FO-2046, FR-1081); the exit lines of forge/tools. Not read: forge/TESTING.md (the builder reads it), the exam result files (the Lead's facts are cited).
