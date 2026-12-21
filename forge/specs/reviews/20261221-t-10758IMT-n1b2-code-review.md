# Code review t-10758IMT: N1b-2 The hook (diff fc695945..efc10ee5, branch w/t-10758IMT)

Spec: the card "N1b-2 The hook" of forge/specs/20261219-free-road-safety-hook-n1b-draft.md (sections 1-4), the main draft's section 1, F1 and F10, the scope file 20261221-release1-safety-scope.md, and three sections of the seams file (Rulings on N2's code review; on the shell reader's code review; on the hook command's hand-back).

## Verdict lines
- node N1b-2 the hook: blocker -- 7 blocking findings (1-7); failure_class: capability (1-4), spec (5-7, ruled after the hand-back)
- hook command (hook.go, bind.go, open.go): blocker -- findings 1, 2, 6, 7
- host_adapter (Hook, Event, HookRules): blocker -- findings 4, 5; 8 not blocking
- data rows (hook-points.yaml, claude-code.yaml, codex.yaml): fit_with_fixes -- finding 9 (claude-code.yaml deny_argv tie, not blocking)
- tests: blocker -- findings 2, 3 (a mutant survives on the session narrowing); 12-14 not blocking
- duplication and consistency: blocker -- findings 1 (second tokenizer beside shell.go), 7 (redactor = project.go::projectPatterns), 10 (`..` split beside paths.Resolve), 11 (hostIDs x3)
- code quality: blocker -- finding 4 (Hook.check cyclomatic 18 > 15), 5 (base CI findings, ruled)
- one road: fit -- no harness, tool or shell name in non-test code under factory/tools/hook (search below with control); tools, fields, dialects, lists are data rows read by capability key
- factory node (project differs / free agent / harness): fit -- the card carries both answers; the harness answer is the owner's word W-683IMT (scope file item 2: only a measured profile row; `unknown:` -> told once, approved copy), carrier quoted, so the claude-code-only hook object is a named exclusion, not a finding; codex.yaml carries `hook: "unknown: ..."`
- VARIETY: fit_with_fixes -- unknown tool -> refused with door; unknown dialect row -> unjudged and named; but a dialect name absent from the table reads as a silent allow (finding 8)
- class completeness: walked the sibling axes of each defect: tokenizers (shell.go lex/unwrap vs personOnly), path rules (paths.Resolve vs hook.refusal), secret join (project.go vs open.go), test helpers (3 copies), complexity (all new functions of adapter.go and tools/hook counted); leftovers carry their fix in this round, none moved
- architecture: fit_with_fixes -- AR-1 (profile row) and AR-4 (paths.Rel) touched, producer and reader walked (HookOf <- load; Event <- Hook rows; HookRules <- readHook); the commit names no AR-n (finding 15)

## Findings

1. **hook.go::personOnly -- a second tokenizer refuses an honest answer naming the person's command; the door loops.** Blocking, logic. It cuts the text at separators and quotes by string replacement instead of reading the command words the shell reader already yields (shell.go `lex` drops heredoc bodies, keeps a quoted operand one word; `unwrap` drops `env` and prefix words). Run (built binary, env-bound): `cat > .light-factory/free/t-1/answer.md <<EOF\nthe person runs factory free said --task t-1\nEOF` -> exit 2 "this command is the person's: name it in your answer" -- the call was naming it in the answer, as that door and the product door ask. Also `git commit -m "document factory free said"` -> exit 2, same door. Surface: free text read as commands; neighbours walked: heredoc body, quoted operand, comment -- all three read as a command by personOnly, none by shell.go. Fix: match the program at the command word of each command the shell reader returns (after its prefix words), one tokenizer.

2. **Doors `free ask` and `free resume --choice stop` are never walked; the `free ask` door names `--file <q>` with no place, and the assignment's place for it is refused.** Blocking, inside the border (door text, test rows). factory/RULES.md Refusals and doors: "a test opens every door a refusal names"; card test (1) "each door's command succeeds in the world", test (3) "`free resume --task <id> --choice stop` walked and the same call exits 0". hook_test.go walks the product door to a patches write only. Run: data/assignments.yaml (the ask instruction) says "write the question ... to a file in the task folder"; Write `.light-factory/free/t-1/q.md` env-bound -> exit 2 "written by its commands"; `free/t-1/evidence/q.md` -> exit 0, and ask.go::questionFile accepts any file inside the request folder. Fix: the door names the place (`<work_root>/free/<task>/evidence/<q>.md`), and test rows run `free ask --ban write` and `free resume --choice stop` in the world, then the refused call again.

3. **Session-bound narrowing of performer_writes has no test row.** Blocking, inside the border. Mutant 2 (`if j.b.request != "" {` -> `if false {` in hook.go::workRoot) survived TestBinding. Run: session S1 open on r-0a1b2c3d, Write `free/r-other/plan.json` -> exit 2 today; under the mutant it would pass unseen. Fix: one TestBinding row: own request's plan.json allowed, another request's refused.

4. **adapter.go::Hook.check cyclomatic 18 (ceiling 15).** Blocking, inside the border. Counted by go_metrics' own rule (if/for/range, case, `&&`/`||`), scratch counter; control: Dialect.valid reads 21 and readHook 14 by the same counter, Dialect.valid matching CI's 21. Cognitive by reading about 13 (under 15). Other new functions: Event 11, Call.read 10, ParseArgs 10, personOnly 9 (cognitive about 12), open 9 -- under both ceilings. profile.check rises 13 -> 14. Fix: split the tool_kinds loop and the verdict check into helpers, no behaviour change.

5. **CI findings on the base: adapter.go::readHook cognitive 16, Dialect.valid cyclomatic 21.** Blocking by the ruling "The CI canon of PR 127 on adapter.go": split each into helpers with no change of behaviour in this node's fix round.

6. **Her `docs_place` and `evidence_place` are not joined into performer_writes.** Blocking, logic, spec-class (ruled after the hand-back). hook.go::workRoot reads only the shipped globs; a place she names below the work root is refused. Fix by the ruling: a project-relative place read from knowledge at each call; below the work root it joins as the place and everything below; outside, nothing (an opened row only); absent, empty or unreadable joins nothing and refuses nothing.

7. **open.go::redactor repeats cmd/factory/project.go::projectPatterns and drops its door.** Blocking (ruled). The copy loses project.go's wrapped door ("move knowledge.yaml aside ... record the corrected pattern"), so a knowledge pattern that does not compile yields the hook door "the operator reinstalls" -- a move that does not fix a knowledge row. Fix by the ruling: one exported join called by both, carrying its door.

8. **hook.go::exec -- an exec row's dialect missing from the dialects table reads as a silent allow.** Not blocking, logic. `d := j.rules.Dialects[c.Row.Dialect]`; the zero Dialect has no writers -> "". Hook.check does not tie the name to the table. Run: profile `"dialect":"posx"`, env-bound `echo x > src/a.go` -> exit 0 empty stderr; control, shipped profile -> exit 2 product door. Fix: a name the table lacks is an unreadable profile (exit 2 with the door), the `unknown:` row alone stays unjudged.

9. **person_only <-> deny_argv tie: card test row absent.** Not blocking, inside the border. Card: "a test asserts each `person_only` row in each shipped profile's `deny_argv`". The builder added `register` to claude-code.yaml by hand; launch_test.go pins a literal list without it. Search: Grep `PersonOnly|person_only` in *_test.go -> adapter_test only (control: hits there); `deny_argv` tests: launch_test.go only. Fix: one row reading HookRules().PersonOnly against each shipped profile's deny_argv.

10. **hook.go::refusal repeats paths.Resolve's `..` split, differently.** Not blocking, inside the border. paths.go Resolve splits on `/` and `\`; refusal on `/` and filepath.Separator, so on Linux `a\..\b` is refused by Resolve yet gets the outside-project door. Fix: a sentinel error from Resolve read with errors.Is.

11. **hostIDs copied in three test files** (tools/hook/hook_test.go, cmd/factory/hook_test.go, host_adapter/adapter_test.go). Not blocking: one helper for the two outside packages (testpkg; adapter_test, package-internal, may keep its own if testpkg importing hostadapter would cycle -- estimate, not verified).

12. **TestAllowed "a knowledge-only permission" builds no knowledge row.** Not blocking. The row writes `src/closed/a.go` with no knowledge entry, so it repeats "no opened row". Fix: record a knowledge row (her free words) first, then the refusal.

13. **The 1 MiB limit AT is untested; cmd's "over 1 MiB" row is malformed anyway.** Not blocking. Run: event of 1048576 bytes -> exit 0; 1048577 -> exit 2 "not one JSON object under 1 MiB". TestHookObject has BEYOND (valid shape) and MaxEvent-1000; cmd's row lacks cwd/tool, so it is red without the limit. Fix: one row at exactly MaxEvent.

14. **Edit is never driven through Run** (card test (1): "Edit of requests/journal.jsonl, opened.jsonl, launch-grant.json"; the test uses Write). Not blocking. Fix: those rows with Edit.

15. **The commit names no AR-n** (AR-1 profile row, AR-4 paths.Rel touched). Not blocking. Fix: name them in the fix round's commit.

16. **OpenRequest has no journal_test.go row** (card owns journal_test.go). Not blocking; reached through TestBinding, mutant 1 killed there. Fix: one row (open, ended by path_end, printed).

Builder's decisions judged: outward_write judging paths, shell, person-only, spawn and unknown tools, secrets only text -- matches the card; usage exit 2 with the marker -- safe, fits "never another code"; unreadable knowledge keeps the shipped table -- matches project.go; unknown dialect still judges person-only and secrets -- fits; `register` in deny_argv -- right, untested (9); lenient event decode -- fine (the payload is the host's); person_only split at separators and quotes -- finding 1.

## Q1-Q12
- Q1 card lines to code and test: Command, Exits, Opener, profile object, Binding, spawn, secrets have code and rows; outward_write narrowing (3), performer_writes her places (6), person_only deny_argv (9), Doors walks (2) lack a row or code.
- Q2 edges: as the card decides, except the dialect-name gap (8) and person-only false reds (1).
- Q3 direction: unbound -> exit 0 silent (run M); every unreadable input -> 2 (run I, cmd rows); exits only 0 or 2 through the row; a bound typo dialect allows (8).
- Q4 doors: `free ask` and `free resume` not walked; `free ask` place missing (2); person-only door loops (1); knowledge-pattern door wrong (7).
- Q5 names: none in non-test code (search below).
- Q6 one home: second tokenizer (1), redactor (7), `..` split (10); Event, HookRules, opened.Match, paths.Rel each one.
- Q7 limits: BEYOND tested, AT probed only (13).
- Q8 empty/absent/broken: empty, null, array, missing fields, broken journal line, missing/garbage/truncated package files covered.
- Q9 secrets: the secret door echoes nothing (TestSecrets, TestHookSecrets assert); refusal echoes error text of package files only.
- Q10 reads: an unbound call reads profile, rules, secret table, knowledge and the digest before binding -- what the card's Exits demands (refuse unreadable inputs bound or not); not a finding.
- Q11 data: one decode each (load, readHook); exec dialect not tied to the table (8).
- Q12 wrong implementation: mutants 1 and 3 killed, 2 survived (3).

## Probes (mutate_once.py, root = a clean shallow clone of w/t-10758IMT at efc10ee in scratch; status empty before and after)
- probe: bind.go `id == "none" ||` -> `id == "" ||`, TestBinding: control PASS, mutant FAIL (S2, S3, unknown refused) -- outcome: killed.
- probe: hook.go `if j.b.request != "" {` -> `if false {`, TestBinding: control PASS, mutant PASS -- outcome: survived (finding 3).
- probe: hook.go `return w.unreadable(re.what, re.err)` -> `return ""`, package cmd/factory, TestHookExits: control PASS, mutant `--- FAIL: TestHookExits` (the outcome line was cut by my output filter; the FAIL is the parent's, not a build error) -- killed. Note: brokenFiles' closure reports on the parent t, so its subtest shows PASS while failing.

## Trail
- Read: n1b draft sections 1-4; scope file; seams rulings (three sections); diff of all 13 files; journal.go openRequest; journal/commands.go projectRequests/apply (path_end closes); free/state.go place (folder = request id); free/free.go resume/offeredAt; free/ask.go ask, questionFile; data/assignments.yaml ask text; paths.go Resolve, Rel, IsMarker, Same; opened/match.go; secret_rows Load; local/store.go Check; project.go projectPatterns; main.go run/packageRoot; RULES.md Refusals and doors; go_checks.py; go_metrics complexity().
- `go -C factory test -count=1 ./tools/hook/ ./cmd/factory/ -run 'Hook|Refused|Allowed|Binding|Secrets'` -> `ok factory/tools/hook 1.878s` / `ok factory/cmd/factory 1.780s`.
- `go -C factory test -count=1 ./tools/host_adapter/ ./tools/journal/ ./tools/rows/` -> `--- FAIL: TestProfileNotRegular ... A required privilege is not held by the client.` / `--- FAIL: TestStoriesAndUnwritable ... A required privilege is not held` / `ok factory/tools/rows 11.022s` (the two known symlink reds only).
- Binary built to scratch proj/.light-factory/factory/bin/windows/factory.exe; probe.py, probe2.py (verbatim tails): `A q file in task folder: exit 2 ... written by its commands`; `A2 ... evidence: exit 0`; `C commit message ...: exit 2 ... this command is the person's`; `H answer via heredoc ...: exit 2 ... this command is the person's: name it in your answer`; `F own plan.json, session-bound: exit 0`; `F2 other request's plan.json: exit 2`; `F3 session-bound person cmd: exit 0`; `E profile dialect typo ...: exit 0 out=b'' err=''`; `E control ...: exit 2 ... write a patch`; `M unbound product write: exit 0`; `I event of 1048576 bytes: exit 0`; `I event of 1048577 bytes: exit 2`.
- Complexity: scratch counter with go_metrics' rule -> `adapter.go:1118 check cyclomatic 18`, `adapter.go:1047 valid cyclomatic 21` (control matches CI), `adapter.go:999 readHook cyclomatic 14`, `adapter.go:1161 Event 11`, `adapter.go:1193 read 10`, `hook.go ParseArgs 10`, `personOnly 9`, `open.go open 9`.
- `python -B forge/tools/universality.py` -> exit 0, only `default:` record-schema rows and one binary listed. Grep -i `claude|codex|"Bash"|"Write"|"Edit"|posix|powershell|PreToolUse|tool_name|session_id` over hook.go, open.go, bind.go -> only the kind words `write`/`exec` (data keys, not names); control: the same grep on hook_test.go -> 5.
- Cyrillic in the diff: 0 (control `ж` -> 1). Line ends: all lf, as the base. Nonblank non-comment added Go code (non-test): 467 lines against the estimate 400, under 2x.
