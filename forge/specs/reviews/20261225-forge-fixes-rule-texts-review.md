# Review: rule texts of feb310de (t-11088RIL)

Verdict: **blocker** (1 blocking defect, F1; `failure_class: recon`: the prefix was measured on `staticcheck` only).

## Verdict lines
- CLOUD.md, the container's Go: blocker -- the pin is right for `factory_build.py package`; for `go_checks.py` it is not needed, and it breaks `go_checks.py dead` (F1).
- CLOUD.md, red on `refs`: fit -- true (reproduced) and in the right place; it says before the dispatch what the refusal says only at the push.
- critic.md, staticcheck in the layer: fit_with_fixes -- the duty and place are right; "no push runs" is inexact, and a run that cannot happen has no answer (F2).
- builder.md, staticcheck tail: fit_with_fixes -- as F2, and it contradicts CLAUDE.md's narrow-run rule without saying so (F3).
- designer.md, the estimate: fit_with_fixes -- the place is right for estimates a draft carries; the case mixes two figures, and the Lead's own estimates are not reached (F4, F5).

## Findings
**F1 (forge/CLOUD.md:17, blocks).** Input: `GOTOOLCHAIN=go1.26.12 python -B forge/tools/go_checks.py dead`. Output: `cannot judge: positive control of dead did not fire: ... package requires newer Go version go1.27 (application built with go1.26)`, exit 2, in every one of 6 runs. Without the prefix: `dead: 0 findings`, exit 0. `dead` is one of the four jobs `dispatch.py` tells the coordinator to name in a factory builder's DoD (`CI_ONLY`), so a coordinator who follows this line sends a worker to a false failure. fmt, vet, staticcheck, errcheck, cognitive, clone, mod and crap gave the same green result with and without it. staticcheck finds a seeded ST1005 under both versions. Replacement:

> - The container's Go is go1.27.5, the factory's is go1.26.12 (`factory/go.mod`; measured 25.12.2026): put `GOTOOLCHAIN=go1.26.12` before `factory_build.py package`, in a worker's dispatch too. Run `go_checks.py` without it: with it `go_checks.py dead` cannot judge (exit 2). (case: retro fc15f60e)

The clause about the refusal naming the prefix is dropped: whoever meets the refusal reads it there. The line is not noise: it saves a worker the refused run, and no tool says the `dead` half.

**F2 (.claude/agents/critic.md:63, fix before merge).** "No push runs it" is inexact: `ci.yml` runs on a push to main or release and on a pull request; what skips the row is pre-push. Also, a builder with no Go or no network cannot attach a tail, and the critic returns a missing layer as a request, so the round loops. Replacement (+9 bytes):

> - A diff with Go code: the layer also holds the tail of `python -B forge/tools/go_checks.py staticcheck`, or why it could not run: pre-push skips it. (case: pull request 235, ST1005 red on CI after the accept)

**F3 (.claude/agents/builder.md:39, fix before merge).** CLAUDE.md: "Locally run only the narrow test target the work needs; the full sets run on CI, never on this machine. (tool: the `local` key ...)". The line gives `local: false` as its reason to run the job, and by CLAUDE.md that key is the reason not to. A builder reading both can rightly skip it. forge/TESTING.md item 7 speaks only of what pre-push runs, so it does not conflict. Replacement (+58 bytes):

> - A builder changing Go code runs `python -B forge/tools/go_checks.py staticcheck` once before hand-back, though its job is `local: false` (pre-push skips it), and reports its tail, or why it could not run.

**F4 (.claude/agents/designer.md:30, fix before merge).** 255 against 120 is 2.1 times; "2 to 3 times" is the retro's range over four cases. One case with its two numbers is enough. Replacement (-35 bytes):

> - An estimate of a node's code lines counts what the node brings with it: words added to data files, locks, error returns, callers it changes. (case: retro 01ef0c08, 255 lines written against an estimate of 120)

**F5 (forge/COORDINATOR.md, Package changes, the `estimate: <n>` line; not blocking; outside this node's owns).** Where no draft gives a number the estimate is "the Lead's own", and the retro's low numbers stood in dispatches, one of them for a fix round (129 against 45). The Lead does not read designer.md at that moment. Proposal for the coordinator, same round: replace "another card: the Lead's own, or `none`" with "another card: the Lead's own, counted as designer.md says, or `none`" (+31 bytes; 142 spare in `rules_coordinator`).

## Both staticcheck lines?
Keep both. They are the producer and the reader of one attachment, not one duty twice. With only the critic's line, the builder learns of it from a returned review; with only the builder's, a missing tail passes unseen.

## Seam and class notes
- class completeness: walked the other `local: false` rows of `forge/ci-jobs.json`, other carriers of the duty, and other estimates. One leftover, N1; estimates: F5.
- **N1, proposed node (the coordinator issues the id; executor: the builder of t-11081RIL, whose owns hold `dispatch.py`).** `forge/tools/dispatch.py::CI_ONLY` names crap, cognitive, errcheck and dead, not `go-staticcheck`: the tool that already prints this lesson at the dispatch misses the very job that went red. Add it, with its row in `forge/tests/test_dispatch_checks.py`. The role lines stay: the tool prints only for `factory/` owns, while staticcheck also judges `forge/tools/go_metrics`. The same node decides on `go-fmt`, `go-vet`, `go-clone` and, for Python tools, `vulture`: all `local: false`, and none named by `CI_ONLY` or a role file.
- Duplication (Q6): none found beyond the pair above; grepped `staticcheck|GOTOOLCHAIN|go_checks` over forge, .claude, .github and CLAUDE.md.
- Ratchets: no ceiling raised. Wording: no model or price word in the five lines.
- otherwise: Go or network absent -> F2, F3; a card line naming a card id, not a work-list record -> `refs` green, and the CLOUD.md line speaks only of a record.
- One road, factory node, tests: n/a, no package file, mechanism code or test in the diff.
- replacement texts: F1, F2, F3, F4 re-read, applied together in a scratch clone: `rules_worker: 49934 bytes (ceiling 50000)`, `refs: green`; F5 re-read, not applied.

## Live runs owed
- builder.md: yes. One builder dispatch with a small Go change whose DoD does not name staticcheck; pass: the report holds the tail.
- critic.md: yes. One critic run on a Go diff whose report lacks the tail; pass: the verdict asks for it and the critic does not run it.
- designer.md: yes. One draft of a node that adds data words and changes callers; pass: the estimate lists them.
- The next real dispatch of each role can serve. The CLOUD.md lines need none: they state command results, proved above.

probe: none -- text only, no new code behaviour.

## Trail
- Read: `git show feb310de`; CLOUD.md whole; the role files around the lines; COORDINATOR (Package changes, Dispatch form); TESTING items 6 and 7; `ci-jobs.json`; `ci.yml` head; `go_checks.py` to `analyze`; `dispatch.py::ci_only_lines`; the decisions file; the three retros by grep; the journal row of t-11044OKF (ST1005, run 51719743534).
- `go version` -> go1.27.5; `factory/go.mod` -> `toolchain go1.26.12`.
- `go_checks.py staticcheck`, no prefix -> `0 findings`, 40 s; with the prefix -> `0 findings`. The analyzer built under each version -> ST1005 on a seeded module.
- `factory_build.py package <new>` -> refused, names the prefix; with it -> built.
- `refs.py check` in the clone with a new tool file: card `L-9999ZZZ` -> exit 1, `not in the work list`; controls `L-650OKF` and `B13` -> exit 0.
- `size_ratchet.py` on feb310de -> `rules_worker: 49902`.
- Not run: `go_checks.py` test, race, fuzz, windows, crap4go, with or without the prefix.
- One `git checkout` meant for the scratch clone was refused by `foreign_write` and not repeated; the review did not need it. Reviewed worktree clean after the runs.
