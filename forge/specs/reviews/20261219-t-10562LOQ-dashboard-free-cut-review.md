# Plan review: dashboard free-request cut (draft parts A and B, Lead's rulings) -- critic t-10566LOQ

Reviewed: `forge/specs/20261219-dashboard-free-cut-draft.md` (A) and `-draft-b.md` (B) at d65973bc. Gate: plan. Decisions below are proposals; the rulings stay the Lead's and, for Q3, the owner's.

## Verdict lines
- Q3 ruling (money in `requests/journal.jsonl`, `stages.jsonl`): blocker -- the ruling's measured premise is false: the work folder's `.gitignore` hides only the package, not `requests/` or `free/` (F1).
- W-561AMX (no money in the project repository): blocker -- violated on today's code and kept by the ruling (F1).
- W-559AMX (no tokens, no slowdown): fit_with_fixes -- 0 tokens holds; the end build blocks `done` and `free next` up to 5 s, and goes stale for good once history outgrows the cap (F4).
- Ledger (1b clause kept/renamed/deferred on today's Go code): fit_with_fixes -- 11 spot-checks reproduce; the path_end writer `closeEnded` is missing (F5).
- Capture model bounds (section 3): fit_with_fixes -- REACH-FORWARD contradicts the cut's own error direction (F7); a resumed session's second sum is undefined (F8).
- Q1 (a) REACH-FORWARD: fit_with_fixes -- F7.
- Q2 (a) N2b: fit_with_fixes -- F8, F9, F10.
- Q4 (a): fit -- m22/m24 OLDs hit once (Trail); N0's m9/m24/m27/m28 depend on F1.
- Q5 (a) N9 deferred: fit -- no consumer named; not reproduced by me.
- Q6 (a) rename: fit_with_fixes -- the rename is right, its node and a test reader are wrong (F2, F3).
- Q7 (a) line-disjoint: fit -- road-safety N4 owns `adapter.go` (`probe`) as stated; knowledge.go joins the shared list (F6).
- N0: fit_with_fixes -- the F7 money pairs read false after Q3 (a) (F1).
- N1: fit -- owns, DoD, red-before, estimate present.
- N1b: fit -- owns after N1 and road-safety N4; the reuse of probe launch (a) adds no launch.
- N2b: fit_with_fixes -- F8, F9, F10, F13.
- N2: blocker -- DoD Grep false by construction (F11); reuse not named (F14).
- N3: blocker -- the first file of `factory/tools/dashboard` lands without the package's rows (F2).
- N3b: fit -- owns, test with a fixture repo's empty porcelain, red-before named.
- N4: blocker -- its knowledge-keys edit reddens `go test ./tools/rows/` (F3); no exported reader of `doc_language` exists (F6).
- N5: fit -- 1b N5 verbatim; Host, Origin, token rows kept.
- N6: fit_with_fixes -- F4, F5.
- N7a: fit_with_fixes -- no estimate (F12).
- N7b: fit_with_fixes -- `after` misses N3; `mechanisms.json` shared with N2/N4 in parallel (F12).
- N8: fit_with_fixes -- add the ignore check, the profile's argv, wall time at `done` (F1, F4, F9).
- Edges kept from 1b (section 5): fit -- each row maps to a node; the newer-line edge is named.
- Readers (section 7): fit_with_fixes -- `rows/walk_test.go::walkRoot`, `size_ratchet.py` GO_ROOTS, `save.go::closeEnded`, `knowledge.go` unanswered (F2, F3, F5, F6).
- One road: fit -- Codex and labels reach by data rows with a named default; the story narrows by W-656LOQ quoted with carrier; no exclusion found.
- Factory node (project differs and free agent answers): fit_with_fixes -- N7b writes `factory/data/rates.yaml` with no answers (F12).
- VARIETY: fit -- every unknown reads a named word; no block, no silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F14; the Go port of `price.py` is bounded by shared `price_cases.json` plus `ship --check`.
- CODE QUALITY: fit -- none found, plan gate, no code; estimates checked (N2 400 lines carries the whole capture model: watch the 60-line bound).
- Tests: fit_with_fixes -- one world per file kept; N2b red-before is a compile red (F13).
- class completeness: walked -- surface "first file of a new Go package" (knowledge pending, mechanisms row, walk_test build list: all three hit); surface "money place" (`requests/`, `free/`, `dashboard/`, `free status` stdout); surface "path_end writers" (collect, pathLine, closeAnswer, closeEnded).
- probe: none -- plan gate, no new behaviour in a tree; witnesses run in scratch copies (Trail).
- failure_class: spec (F1, the ruling's premise) and recon (F2, F3, F5, F6: readers and order).

Blocking findings: F1, F2, F3, F6, F11 (5).

## Findings

F1 (blocks). Q3 premise. `factory/tools/install/swap.go::createIgnore` writes `/factory/\n/factory.*/\n/install.json*\n` into `.light-factory/.gitignore` (s.Work = project `.light-factory`, `paths.go::Marker`). Witness: a git repo with that exact file, `git check-ignore` on `.light-factory/requests/journal.jsonl` and `.light-factory/free/r-0000abcd/stages.jsonl` -> exit 1 (not ignored), `git status` lists both; control `.light-factory/factory/START.md` -> ignored by `.gitignore:1:/factory/`. So `stage_session.cost` (USD, `journal.go::event.Cost`; `run.go:881` row `sr`) reaches the project repository today, and ruling (a) keeps it "with no exception". Consequences: N4's path exemption makes the money test green on tracked files; N0 applies m9, m24, m27, m28 ("no money ... outside `<work_root>/dashboard/`"), so the frame contradicts the code. Fix (proposal; the Lead's and the owner's call): re-rule Q3 to (b) node NM in this cut (the designer's owns: `journal.go`, `free/run.go`, `free/state.go`, tests, about 120 lines; `free status` prices at display through N3), or put (c) to the owner as her decision with the corrected premise. Either way N8 adds `git check-ignore -v` on both files and the page on MyBooks.

F2 (blocks). N3 has no `after`, but its `price.go` is the first non-test `.go` in `factory/tools/dashboard`. Witness (scratch copy of `factory/`): `factory rows walk --pilot` control exit 0; with `tools/dashboard/price.go` added -> exit 1, `W1 finding: knowledge-keys.yaml (C3-6): reader "dashboard" is built; drop its pending mark`. Same surface: `size_ratchet.py::items` counts every Go dir under `factory/tools/` (GO_ROOTS) as an item needing a mechanisms row, which N2 owns. N1's and N2's DoD "`factory rows` green" go red for N3's reason. Fix: the Q6 knowledge-keys edit and the `factory/tools/dashboard` mechanisms row move to N3 (or N3 after N2), B: section 4 table and N2/N3 owns.

F3 (blocks). N4 adds `dashboard` to `doc_language` readers. `rows/walk_test.go::walkRoot` builds only `record rows knowledge pages_check host_adapter secret_rows exit_check journal paths free`. Witness (scratch copy, Q6 rename plus N4 edit): `go test ./tools/rows/ -run TestWalkStory$` -> FAIL `Findings:[knowledge-keys.yaml (C3-6): unknown reader "dashboard"]`; control on the real tree -> ok. N4's DoD (`./tools/dashboard/ ./cmd/factory/`) would not see it; CI would. Fix: N4 owns `factory/tools/rows/walk_test.go` (add `dashboard` to walkRoot) and its DoD adds `go test ./tools/rows/`.

F4 (fix before N6 dispatch, not blocking merge of the plan). `run.go:177-180`: `saveOnce` then the `done` row; N6 builds inside `pathLine`/`closeAnswer`, so every request's `done` (the launched caller waits on it) and the agent's `free next` wait up to `end_build_cap_s`; "on the launched road it runs in the runner" is not zero wait. A full rebuild rereads every named transcript, so once history exceeds 5 s every end build is cut and the page is never refreshed (build-error each time). Fix: build after `done`, detached as `free.go::spawn` does, or name the growth door (a `stale since` line, `factory dashboard page` by hand); N8 measures wall added at `done`, not only at `collect path`.

F5 (fix in the round). Section 1 lists path_end writers collect, the runner's save, `free next`; missing `save.go:180::closeEnded`, reached from `free.go:486::answerAt` (stop, or `without` at the last stage), merged at 3dbb9495 (16:04) before the draft commit (16:21). Capture reads it generically; N6 does not build after it. Fix: section 1 bound list, N6 owns the `closeEnded` site and one test row. Grep of both draft parts for `closeEnded|answerAt|free answer` -> 0; control `closeAnswer` -> 1 and 2.

F6 (blocks N4 dispatch). The `doc_language` read: `knowledge` exports no key-value reader (exported functions: `Prefix`, `DefaultPrefix`, `Context`, `Rows`, ... none by key); Grep `doc_language` over `factory/` non-test Go -> 0. N4 must add an exported reader in `factory/tools/knowledge/knowledge.go` (not in its owns; road-safety N3 owns it too, so Q7 sharing) or write a second reader of the knowledge store. Fix: N4 owns `knowledge.go` (one exported reader with `absent_means`), listed in section 7 and Q7.

F7 (fit_with_fixes). REACH-FORWARD labels a same-turn tail by guess ("file R2, then refactor Y": Y counts to QA-1), while section 3 "Direction of error" says "never a guessed request". Fix: write the Q1 (b) clause into section 3 BOUNDS, name it as the one exception beside REACH-BACK, and show the tail as its own sub-line so the guess is visible; N8 reports its share.

F8 (fit_with_fixes). `journal.go::bestCosts` says a resumed session's cost is a running total. Reconciliation (b) does not say whether two `tokens` events of one session are summed, maxed or compared per event; a wrong pick double-counts or halves the second sum. Fix: N2 row: a session with two events -> `second sum: not measured: resumed session` until N8 measures cumulative vs per-launch usage.

F9 (fit_with_fixes). N2b edge measures keys with `claude -p --output-format json "ok"`; the profile launches `--output-format stream-json --verbose` (`claude-code.yaml` launch.argv). Measure the profile's argv result line.

F10 (fit_with_fixes). codex `usage: {}` vs `transcript: "unknown: ..."`: an empty map reads as "no kinds", not "not measured". Use the `unknown: <tried>` form (m1, m3).

F11 (blocks N2 DoD). Section 1's check "Grep of `factory/tools/dashboard` for a file read other than through `journal.` and `hostadapter.` = 0" is false once N3 reads `rates.yaml`, N4 reads `dashboard.yaml` and `doc_language`, N6 writes `build-error.txt`. Fix: scope it to the session and journal reads (capture.go and what it calls).

F12 (fit_with_fixes). N7a, N7b carry no estimate ("Py"); N7b's test reads N3's `price_cases.json` yet `after` is `--`; N7b and N2/N4 own `forge/mechanisms.json` in parallel. N7b writes `factory/data/rates.yaml` with no `project differs:` / `free agent:`. Fix: estimates, `after N3`, mechanisms rows sequenced or named line-disjoint, the two answers.

F13 (fit_with_fixes). N2b red-before "the journal_test row reading `tokens` back" is a compile red if written through the new signature. Name the behavioural red: a raw line with `tokens` is skipped on base (`DecodeJSON` strict).

F14 (fit_with_fixes). `Accounting` "per request its current ticket (last wins), open ends": `commands.go::projectRequests` and `journal.go::current` already project this. Name them as reused, not a second projection.

## Seam and class notes
- Shared with road-safety: `adapter.go`, `claude-code.yaml`, `main.go`, `knowledge-keys.yaml`, plus `knowledge.go` (F6). Q7 holds if each dispatch re-checks owns.
- Base: HEAD d65973bc; origin/main e0075255 diverged with forge-only commits since the merge base (`git diff --stat` of factory, measure, forge/tools: only `forge/tools/journal.py`): `base is origin/main: no`, not load-bearing.

## Spot-checks (claim -> carrier)
- `writeRow` stamps `at`: `state.go:137-138` -- yes. `DecodeJSON` strict: `local/json.go:32` -- yes. `safeEnd` printed -> `unknown: no session id`: `journal.go` safeEnd -- yes. `killedLaunch` id `killed:`: `run.go:888-899` -- yes. `ResolveTicket`: `tickets.go:154` -- yes. `launch.result.session`: `claude-code.yaml` `"session": "session_id"` -- yes. `session_id_from` outside host_adapter: Grep -> only `adapter.go` -- yes. `requests/journal` hits: `journal.go:24, 283` -- yes. size_ratchet refusal: `size_ratchet.py:75-76` -- yes. pending `dashboard` mark: `knowledge-keys.yaml:32` -- yes. `turn_unit` 0, control `doc_language` 1 file (data) -- yes. `free start` prints `request %(id)s started`: `assignments.yaml:334` -- yes. No import cycle for `EndBuild`: imports of host_adapter, journal, collect, knowledge -- yes.

## Trail
- Read: brief; both draft parts whole; 1b section 2; cards m1-m36; scout lines on Q1, Q3; RULES Measurement and money; owner-words W-559AMX, W-561AMX.
- Code: `install/swap.go:115-270`; `journal.go:20-441`; `free/run.go:165-200, 881, 945`; `free/save.go:170-200, 296-335`; `free/free.go:451-495`; `rows/walk_data.go:20-102`; `rows/walk.go:55-75`; `rows/walk_test.go:19-40, 150-190`; `knowledge/keys.go:268-300`; `size_ratchet.py:19-100`; `testpkg/copy.go`.
- Run (scratch `t-10566LOQ-1`): Q3 git witness above. Copy of `factory/`: `rows walk --pilot` control exit 0 / with dashboard file exit 1 (finding text quoted). `go test ./tools/rows/ -run TestWalkStory$`: real tree `ok`; copy with the Q6+N4 edit `FAIL ... unknown reader "dashboard"`.
- Snag: a failed `rsync` chain wrote `tools/dashboard/price.go` at the repo root (not `factory/`); I removed it and `git status` was back to its prior state (`M forge/worklist.yaml`, two snapshots: not mine).
