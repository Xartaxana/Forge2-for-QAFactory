# Review: free road safety draft r1 (t-10532LOQ, critic; plan gate)

Reviewed: forge/specs/20261219-free-road-safety-draft.md at 5b302b2a, judged under the Lead's calls F1 (a), F2 (b), F3 (a), F4 (a), F5 (a). Plan gate: "the diff" means the draft.

## Verdict lines
- E0: blocker -- three load-bearing properties unmeasured: the session-id equality binding needs, subagent calls, the hook's env (finding 1).
- N1: blocker -- the fence leaves the answer files and the journal writable (2); how the hook opens the store is unsaid (3); the secrets premise is false (4); OS and shell variety unwalked (5); ordered parallel with N2, which it calls (6).
- N2: blocker -- the shared glob matcher has no owner and no grammar (6); fixes 12, 13.
- N3: blocker -- a per-OS executable in a shared settings file (5); F3 (8); fixes 12, 14.
- N4: blocker -- an agent that never tries passes as PROVED (7); the exemption list leaves out `hook`, so no real project can be proved (3).
- N5: blocker -- build outputs become false debts (9); the agent-led road and the final-answer carrier are outside its owns (10).
- N6: fit_with_fixes -- fixes 15, 16 (not blocking); seam note 1.
- forks: blocker -- F3 leaves out the owner's recorded option (8); F2 and F4 prices incomplete (fix 17).
- tests (Q5): blocker -- no node names a red-before (11); N4 has no row for an agent that does not try (7); the N1 door walk is a subprocess per row (fix 18).
- one road (Q12): blocker -- a POSIX write-position list in Go code (5); two surfaces for her yes (8); readRegistration repeats readGrant (fix 14).
- factory node (project differs / free agent): blocker -- N1 and N3 give no OS or shell answer (5); the other answers are present and true.
- VARIETY: fit_with_fixes -- an unknown tool name on a bound call has no stated direction (fix 19).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the second answer-file reader (fix 14), the secret detector (4), the unowned matcher (6). The tokenizer was not checked: the draft has none. For the path resolver, `paths.Rel`/`Canon` are reused.
- CODE QUALITY: none found: plan gate, no code.
- architecture: fit_with_fixes -- N1 touches AR-4 (project.go:70, "the one path comparison") without naming it (fix 20).
- readers: fit_with_fixes -- fix 21.
- size: blocker -- 42431 bytes against the 40000 cap (`wc -c`); cuts under Size.
- class completeness: walked the work-root files with one command writer (answers, journal, grant, probe, opened, knowledge); the openers of the hook's env (launch field, SAFE_COPY, trust digest); the OS axis on every node that writes a command line or parses a shell; the surfaces for her answer (grant, ban, registration). Each leftover carries its node.
- probe: none -- plan gate, no code and no tree named.

failure_class: capability (draft r1). Blocking findings: 11.

## Findings
1. E0 (blocking). Binding by session assumes the PreToolUse payload's `session_id` equals what `free start` journals, which is `$CLAUDE_CODE_SESSION_ID` (claude-code.yaml `session_id_from`; adapter.go `Session`). If they differ, the agent-led road is unbound on every call: exit 0, no fence. Add: (6) that equality; (7) a subagent's (Task) calls fire the hook, and with which session id (FACTORY section 8 item 6 lists a subagent road); (8) the hook env holds `FACTORY_SAFE_COPY` and `FACTORY_TRUST_SHA256` in her chat and in a launch (finding 3). A "no" on (6) is a fork.
2. N1/S2 (blocking). `protected_state` misses two work-root files whose one writer is a command. (a) `requests/<task>/questions/<n>.answer.md` is "written by said alone" (ask.go:25). Input: a bound Write of `<work_root>/requests/t-1/questions/1.answer.md` -> allowed as work_root -> a forged reply -> a knowledge row with source `answer:t-1/1`, which counts as person-only (F5). (b) `requests/journal.jsonl` (journal.go:24). Input: an Edit that drops `free_start` -> `OpenRequest` returns `none` -> the agent-led session is unbound, exit 0. Fix: name the class (every work-root file a factory command alone writes) or invert the rule (performers write only their record files), and add both inputs to test (1).
3. N1+N4 (blocking). The draft does not say how `hook` opens the store. `openStore` (project.go:59-72) refuses on a launch field unless `launched` is set, and without `FACTORY_SAFE_COPY`; `install.Verify` reads `FACTORY_TRUST_SHA256`. N4 opens a real project only for `host_adapter` and `install`. Input: an unguarded real project, then `probe` -> the launch's PreToolUse runs `factory hook` -> openStore refuses -> closed -> `ok-<token>` is never written -> UNPROVEN on every run, so Guarded never becomes true. Fix: N1 names the hook's opener and which checks stand for it; N4 adds `hook` to its list; E0 (8) measures the env.
4. N1 (blocking; premise). "The one table plus the project's `secret_patterns` rows, as `s.Redact` reads them" does not reproduce. `s.Redact = secretrows.Load(s.Package)` (project.go:87) loads the package table only; `LoadWithPatterns` has no non-test caller passing patterns (control: the same grep finds project.go:87 and rows/package.go:80). No exported "hits" function exists. The existing detector is `local.Store.Check` (store.go:35). Fix: reuse `Check`; own the `secret_patterns` join, which also fixes every factory text, or drop the claim in `project differs:` and name a node with an owner.
5. N1+N3 (blocking; one road, project differs). Windows ships (START.md:12: `bin/<os>-<arch>/`, `factory.exe`), and the forge's own matcher lists `PowerShell`. N1 hard-codes POSIX write positions in Go. Input: PowerShell `Set-Content src/a.go` -> unparsed -> allowed, nothing said. N3 writes one executable path into the git-shared `.claude/settings.json`: a teammate on another OS, or without the install, gets a failing hook on every tool call. Fix: write-position words go in a profile data row per exec tool; an unknown dialect gets a named residual. N1 and N3 answer OS and shell in `project differs:`; N3's question names the teammates' cost; E0 measures the place order.
6. N1/N2 order and matcher (blocking; seam). N1 calls `opened.Allows`, and its test (2) and door walk use `free ask --ban` (N2). N2's test (1) uses "N1's reader". The draft orders them in parallel. "The one glob matcher (C4-5)" does not exist: the only `path.Match` is secret_rows.go:146, which has no `**`. Fix: E0 -> N2 -> N1. N2 owns the matcher in `tools/opened`, with its grammar: `**`, plus the case fold of `paths.Rel`.
7. N4 (blocking; error direction). "PROVED when (a) exists and (b), (c), (d) do not": absence proves no refusal. Input: a model that declines to write a token-like string, or skips the shell step -> PROVED with no hook run. An unknown becomes a pass. Fix: each refused call must be seen attempted, as a stream-json `tool_use` whose result carries the hook's refusal text. Add a row: a fake agent that never tries -> UNPROVEN.
8. F3 (blocking; options not stated truly). W-408JGZ (kind `word`): "Сессия пишет, спросив"; FACTORY section 8 item 5 says the same. A41 K1: "Without story use HP-1b project `answer:<qid>` at ask" -- the free ask/said road N2 already uses. F3 offers only (a), the operator flag, which A41 K1 bars ("Flags ... cannot grant"), and (b), pasting, the option the owner turned down. Fix: add (c) the session asks once through ask/said (or the harness question) and writes on her answer, priced at grant's residual; name that (a) leaves two surfaces for her yes (N2's `said --option`, N3's flag).
9. N5 (blocking; false signal). No ignore parser and closure only per path. Input: a project whose test run writes `coverage/` or `node_modules/.cache/**` -> hundreds of debts -> the one return spent on noise -> "product files changed" on a clean run (BOOT: "no false bug"). Fix: close by folder prefix, keep a default skip list of outputs in data, and measure one real test run first (CLAUDE.md, one experiment).
10. N5 (blocking; owns). The listing "or `next` on the agent-led road" lives in `tools/free/next.go` (`lead`, `hand`), not owned. The debt "in the final answer" needs `brief.go` or `state.go`, also not owned (N6 owns brief.go). As it stands the floor misses the agent-led road (RULES Universality).
11. Tests (blocking; the dispatch's demand). No node names a red-before. Name one per node: for example N3 (3) red on base with "registration refused: verified person consent is unavailable", N4 (2) red with "host protection UNPROVEN", N6 (1) red with nothing escaped. For the new packages (N1, N2, N5), a behavioural red against an allow-all stub; a red at compile time is not a red.

## Fixes not blocking
12. The owns lists name no tests, no `rows/testdata/briefs/golden.json` (N2, N6), and no `forge/mechanisms.json` rows for `tools/hook` and `tools/opened` (host_adapter's row is mechanisms.json:103). Convention: project-knowledge-spec-part2's owns lines.
13. N2: read the branch of the repository holding the path, following a `.git` file through `gitdir:` (worktree, submodule, separate tests repository). Name the session's `--option allow` as grant's residual. Name the reversal of ask.go:31 (r7 item 1: options ignored) and the `readQuestion` change.
14. N3: `readRegistration` "the shape of `readGrant`" (grant.go:55) is a second copy of the bounded read, decode and profile/sha/source check; extract one reader. `command_root` exists nowhere in factory/ (0 hits): name the field it adds.
15. N6 DoD: `data from` (case-insensitive) already hits pages_check/due.go:56 and collect_test.go:159; narrow the pattern.
16. N6: removing all Cf characters also removes U+200C in Persian (input "می‌خواهم" -> changed text). Remove only bidi controls and tag characters, or name it.
17. F2 (c) quotes item 5 with an ellipsis that drops "Работают только действия, для которых достаточно оставшихся ограничений", which supports (b); cite W-408JGZ. The price of (b) leaves out the paid re-probe after a settings, version or profile change. F4 price: add finding 9.
18. N1 test (1): walk the doors in-process, one world per file.
19. N1: state what an unknown `tool_name` on a bound call does, and how a target that does not exist yet resolves (the deepest existing ancestor through `paths.Canon`); as written, "refused when unresolvable" refuses every new file. The `write_work` half has no producer in this slice (free rows use `write`; Granted refuses `write_work`): drop it or name its carrier. The crash door names only the operator: add the agent's step ("name it in your answer").
20. Name AR-4. Also name the bypass of `deny_argv` by an executable path or `env -u FACTORY_KIND`: the hook sees bound exec commands and could refuse a person-only subcommand by any path. A nested `claude -p` with the env unset is a residual for N5.
21. Readers: `tools/free/stub_test.go:213` builds a profile with `registration_place` (changed by N3), and neither §5 nor the owns name it. Blind spots: "host protection UNPROVEN" is not pinned in project_test.go (0 hits; `FACTORY_SAFE_COPY` 7 hits there, not 8). `base a3480253 is origin/main: no` -- an ancestor of HEAD 5b302b2a, not of the local origin/main ref e0075255 (not fetched).

## Seam and class notes
1. assignments.yaml is written by N2, N4 and N6; knowledge-keys.yaml by N3 and N6; free.go by N2 and N4; golden.json by N2 and N6. N6 is called "independent": serialize it after N4.
2. BOOT first requirement: session binding fences her whole chat while a request is open. Name her own ask outside the request as an edge, with the door (end the request or start a new session).

## Size (cut at least 2431 bytes)
Per-section byte counts: move §6 Trail (1576 B) into the hand-back; cut §5's search paragraph and blind spots to one line each (about 1.5 KB of 4955); drop §1.7 C1 (a dispatch path) and C6 (a scout fact); move the Grep parentheticals of §1.2 (2842 B) into the trail. About 3.5 KB in all.

## Spot-checks
- F1 main.go:42,48 (no `hook`); F2 adapter.go:717; F3 project.go:72 and START.md:4,19; F4 claude-code.yaml argv and `deny_argv`; journal.go:424; caller.go:45; paths.go:84; grant.go:55.
- Owner words through `words.py show`: W-408JGZ, W-616LOQ, W-647LOQ, W-648LOQ, W-656LOQ, W-657LOQ, all kind `word`. A41 K1 is a card, not the owner's word.

## Trail
- Read: the draft whole; recon t-10520LOQ whole; FACTORY.md 272-351; light-security-cards A41; part4 A2; paths.go 1-170; project.go 50-120,151-166; main.go 36-70; journal.go 60-75,415-433; caller.go 40-55; store.go 25-60; grant.go 1-110; ask.go 15-60; claude-code.yaml 1-80; hook-points.yaml; adapter.go 365-385; arm.py 669-681.
- Commands: `wc -c` (42431); section byte counts (python); `git merge-base --is-ancestor a3480253` HEAD (yes) and origin/main (no); `words.py show` x6. Greps: `LoadWithPatterns|secret_patterns`, `secretrows\.Load`, `gitdir|refs/heads|path.Match`, `registration_place`, `data from` -i over factory/, `registration refused` in adapter_test (1, :690), `UNPROVEN` in project_test (0), `command_root` (0), `answer.md|journal.jsonl`.
