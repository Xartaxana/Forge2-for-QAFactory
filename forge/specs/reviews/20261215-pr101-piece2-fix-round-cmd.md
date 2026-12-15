# t-10293PGG -- critic: PR 101 piece 2 fix round, node A (cmd/factory)

Diff: `git diff c0ebcae9 w/t-10287PGG` (31ef3290, 198b5e5e: args.go new, main.go, project.go, project_test.go), reviewed in /home/user/wt/review-p2 at d463e3a5.

## Verdict lines

- node A: blocker -- item 2 is unmet for most bad-argument inputs, and the partial fix adds a second argument parser in front of the tools' own parsers. failure_class: spec (the owns were cmd/factory only, so the tools' parsers could not be exported).
- item 1 (crap tests for report, approvedStore, prepare): fit -- the rows the dispatch named are present; `go_checks.py crap` re-run: 0 findings.
- item 2 (g4 finding 12, parse before the store): blocker -- F1, F2, F3.
- item 3 (g2 finding 1, cmd part): fit_with_fixes -- F4 (does not block alone); the symlink hole is judged safe (Spot-check 3). Sibling F7 is outside the node.
- TESTS: fit_with_fixes -- probe 1 survived (F4); test-file budget (F6).
- DUPLICATION AND CONSISTENCY: blocker -- F2 (words/flagFirst against four tool parsers), F3 (usage and refusals on two streams); usageOf repeats the body of main.go::usage.
- CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels; args.go:12 comment is false (F3).
- ONE ROAD: fit -- no language, project or harness reaches a shared mechanism through a branch; the profile id in the test is read from the installed package (198b5e5e).
- FACTORY NODE: fit -- the dispatch carries `project differs:` and `free agent:`; journal no longer stops on a knowledge file, which a free agent would never meet.
- ARCHITECTURE / VARIETY: fit_with_fixes -- the unknown (unreadable knowledge) gives a visible line, no block and no silent default in piece 2 (Store.Prefix has no reader in piece 2). Seam S1 is for the piece that lands nextTicket. AR-9 and AR-27 are touched but not named in either commit (F5).
- ratchet rows: none touched. Exclusions that stay: none.
- class completeness: walked every command of main.go::commands (version, pages_check, install, host_adapter, knowledge, journal) for parse-before-store and usage stream, and every reader of knowledge.yaml in piece 2 (knowledge.read, knowledge.CheckWork via install.CheckWork in prepare, install/swap.go:116). Leftovers: F1 to F3 (in the owns), F7 and F8 (outside, named with files).
- probe: 3 runs through forge/tools/mutate_once.py --root /home/user/wt/review-p2, each with its control green: 1 survived, 2 killed (Trail).

## Findings

1. Item 2 unmet: bad options still reach approvedStore and print "no root". The binary was built from d463e3a5 and run in an empty folder outside any project. `journal tickets --bogus`, `journal refile`, `knowledge get`, `knowledge list --x`, `host_adapter probe --profile` and `host_adapter register --bogus` each give rc=1, `no root: walked ...` on stdout. `install --bogus` gives rc=1 with `flag provided but not defined: -bogus` on stdout, and `install --digest extra` gives rc=1 with `use factory install ...` on stdout. The dispatch edge asks for the usage, exit 2, on stderr, for install, host_adapter, knowledge and journal. Severity: blocks merge. failure_class: spec. Smallest fix is in a widened node A whose owns add the four tools' CLI entry files. Each tool exports its argument check, built from its existing parser, and returns its usage error with ExitCode 2: install.go:33-47 `parse`, journal commands.go:234-262 `options` plus the Run switch, knowledge cli.go:53-81, and the shape part of host_adapter adapter.go:402-440 and profileArg. cmd's `ok` calls these checks, and args.go::words and ::flagFirst are deleted.

2. A second parser of the same argv bytes (RULES "One action, one way": "a second parser of the same bytes is a defect even when it agrees today"). main.go:30-32 tables (`list:0, probe:2, probe_state:0, register:-1`, and so on) repeat the tools' switches and arity checks. They already shadow tool refusals: as called from the binary, adapter.go:409 "list takes no arguments", adapter.go:423 "probe_state takes no arguments", knowledge cli.go:70-71 for `applicable x`, and journal commands.go:252-253 can no longer be reached (the only non-test callers of these Run functions are in cmd/factory). For install, flagFirst sits in front of a parser that already runs before any project is opened (install.go:64). It makes one command answer in two forms: `install` gives exit 2 on stderr, `install --bogus` gives exit 1 on stdout. A new subcommand in a tool now needs a matching cmd edit, or the cmd table refuses it. Severity: blocks merge (same fix as F1).

3. Usage and refusals go to two streams. args.go:12 says "stdout carries command output only", but report (project.go:30) writes every refusal, including the tools' exit-2 input errors, to stdout. Input inside a project: `journal tickets --bogus` gives "refused: use the named options with values", exit 2, on stdout, while `journal bogus` gives the usage, exit 2, on stderr. Neighbours in the same artifact still print the whole usage table on stdout: main.go:62 (unknown command), main.go:39 (`pages_check --x`) and version.go:17 (`version x`), all measured rc=2 with stdout output. g4 finding 12 named "all errors go to stdout, interleaving with JSON output". RULES says a caller that parses stdout gets nothing else there, and `host_adapter probe_state` and `knowledge list --all` print JSON. Severity: blocks merge (in the owns). Smallest fix: write the error line of report to stderr at its three callers (project.go installPackage, project, adapter) and use stderr in usage at those three sites. Then move the version_test.go rows that read "usage:" from `out` to an errs buffer.

4. Probe 1 survived. `prepare(&s, records, stderr)` changed to `prepare(&s, records, out)` passes TestApprovedStoreAndPrepare, so no row shows that the warning goes to stderr or that journal really goes on through `run`. The test drives prepare alone. Severity: fix in this round, not blocking on its own. Smallest fix: one row in TestApprovedStoreAndPrepare, after the broken knowledge.yaml is written: `run(pkg, {"journal","tickets"}, &out)` with stderr swapped for a buffer. Expect exit 0, the `project knowledge: unavailable -- ` line in the buffer, and no such line in out.

5. AR naming: neither commit names the invariants it touches. These are AR-9 (refusal and usage doors), AR-27 (the unknown is reported by name) and AR-2 (no silent default or mid-stage refusal). Severity: not blocking. Smallest fix: name them in the fix-round commit.

6. Test-file budget: project_test.go is a new file with two parameterised tables, TestReport (3 rows) and TestUsageBeforeStore (8 rows plus 3 edge rows). Severity: not blocking. Smallest fix: move TestReport into version_test.go beside TestCommandWriteFailure, which already holds failedWriter.

7. Analog outside node A, the knowledge.yaml reader sibling: factory/tools/install/swap.go:116 `install()` returns knowledge.CheckWork's error before installing, so a broken knowledge.yaml still stops `install`. The dispatch says it must not stop install "in prepare", and install never calls prepare. For the Lead: either widen the install node or record that install keeps this refusal (it has the door "fix or remove it"). Owner: the tools/install node of this round.

8. Analog outside node A: factory/tools/knowledge/knowledge.go:87 "knowledge.yaml must be an ordinary file" names no door (AR-9). It is the knowledge command's refusal and now also journal's warning reason. Smallest fix: add "; replace it with an ordinary file or remove it". Owner: the tools/knowledge node.

## Seam and class notes

- S1 (proposed node N-p2A-S1, owner: the Lead of the piece that lands tools/journal/tickets.go::nextTicket). knowledge.Prefix (knowledge.go:338-347) takes its value from package data (`ticket_prefix` default `LOCAL`, data/knowledge-keys.yaml). Project knowledge only validates it. When knowledge is unreadable, prepare leaves Prefix "" (project.go:98-101), and on the PR head nextTicket fills "" with a literal `"LOCAL"` in code (free-request-pilot tickets.go:150-153). That is a second home of a data default, and it silently drops a package that ships a different prefix. The same branch also relabels a package-data error from loadRules as "project knowledge: unavailable". Fix when the reader lands: knowledge exports a package-only reader of the key's default, prepare keeps it on a knowledge error, and nextTicket loses its literal.
- Items 1 and 3 are touched additively. prepare's signature grew a writer, and both callers are in project.go. No seam file of another node is touched.

## Spot-checks

1. The builder's claim that "journal tickets --bogus outside a project still says no root" reproduces (F1). The positive control is `journal bogus`: rc=2, usage on stderr.
2. Item 1: `go_checks.py crap` gives `go-crap: 0 findings; coverage 1907/2146`. The rows the dispatch named are present: a refused store naming FACTORY_SAFE_COPY, a launch field, an approved store, prepare with and without records, and a probe door.
3. Symlink hole: CheckWork Lstats and refuses a non-regular file without reading it (knowledge.go:78-95). Under records=true, prepare then skips knowledge.Prefix (project.go:97), so nothing in journal reads through the link. In piece 2 the only Store.Prefix use is project.go: `grep -rn "\.Prefix\b" factory --include=*.go` finds only project.go:98 and :101 outside tests. The positive control, the same grep on origin/w/free-request-pilot, finds tickets.go:151. The knowledge command (records=false) still refuses: the test row expects exit 1, and probe 2 was killed. Judgment: safe for this round, apart from the missing door (F8).
4. The builder's hand-back (DoD tail, similar:, friction:) is not among the given files (fix1/p2A*.txt are the dispatches), so the similar: and friction: lines are not checked against the diff. Request: attach them. I re-ran the narrow DoD part myself.
5. CRLF: base and head of main.go and project.go both have 0 CR, and args.go has 0. Kept.

## Trail

- Read: g4 review finding 12, g2 review finding 1, factory/RULES.md (greps: stdout contract, One action one way, Universality), frame spec section 1 (AR lines) and 2g, fix1/p2A.head, p2A.txt, p2A2.head, p2A2.txt; diff c0ebcae9..w/t-10287PGG; cmd/factory main.go, args.go, project.go, project_test.go, version.go, version_test.go:30-95; tools/install state.go:140-190, install.go:30-90, swap.go:100-130; knowledge knowledge.go:60-130 and :330-350, cli.go:53-98, keys.go:33-48; journal commands.go:234-291, journal.go:100-115; host_adapter adapter.go:394-440; data/knowledge-keys.yaml; free-request-pilot tickets.go:140-175; forge/tools/mutate_once.py.
- `git status --porcelain` in the review tree: empty before and after every probe.
- Control: `GOTOOLCHAIN=go1.26.12 go -C factory vet ./cmd/factory/ && go -C factory test -count=1 -v ./cmd/factory/`: all 6 tests PASS, `ok factory/cmd/factory 0.081s`.
- `python -B forge/tools/go_checks.py crap`: rc=0, `go-crap: 0 findings; coverage 1907/2146 (88.863000932%)`.
- `python -B forge/tools/universality.py`: rc=0, `raises not judged: no base`. The "universality ok" result is as the coordinator states it; I did not reproduce it with a base.
- Binary built to scratchpad/t-10293PGG-1/factory and run in an empty folder: the outputs are quoted in F1 and F3, plus `version x`, `pages_check --x` and `nosuch`, each rc=2 with the usage table on stdout.
- Probe 1: project.go `err = prepare(&s, records, stderr)` changed to `err = prepare(&s, records, out)`, test TestApprovedStoreAndPrepare: control pass, mutant PASS, `outcome: survived`.
- Probe 2: project.go `if unread != nil && !records {` changed to `if unread != nil {`, test TestApprovedStoreAndPrepare: `--- FAIL: TestApprovedStoreAndPrepare`, `outcome: killed`.
- Probe 3: args.go `len(args)-1 <= most` changed to `len(args)-1 < most`, test TestUsageBeforeStore: `--- FAIL: TestUsageBeforeStore`, `outcome: killed`.
