Part 4, record, state and saving: blocker — 4 blocking findings and 1 nonblocking finding at `dcb4e5b526bb`.  
failure_class: capability

### Standing questions

- **Q1 Spec fit: blocker** — interrupted saves can duplicate path evidence or repeat a completed knowledge mutation. A legal append can make the record unreadable.
- **Q2 Unspecified cases: blocker** — a failed start can leave an open journal entry with no request the user can resume.
- **Q3 Seams: fit_with_fixes** — retain the shared `local`, `journal`, `collect`, and `knowledge` entry points. Recovery must span the writer and its caller.
- **Q4 Class completeness: blocker** — the same interruption window affects path files, doubt files, knowledge receipts and onboarding markers. The stage record and request journal also diverge during an interrupted stop.
- **Q5 Tests: blocker** — `TestEndPrintAndSaversRunOnce` leaves `saved` intact, `TestWorkLearnedAndAnswerRoute` reruns after `path_end`, and `TestStaleKeyNameEndsTheOldValue` saves once. Their expectations come from the saver and continuity contracts, but those fixtures cannot distinguish the failure states in F1–F2. `TestLookupRefusesLikeOpen` exercises an already oversized file. The branch test budget and mutation killing power were unverified.
- **Q6 Duplication and consistency: fit on the traced paths** — `Open` and `lookup` share `place`. The state writer delegates persistence to `local.Store`, and the saver uses the existing knowledge and collect writers.
- **Q7 Code quality: fit_with_fixes** — `handed` reports a historical count from mutable live inputs. F5 gives the concrete disagreement.
- **Q8 Hygiene: unverified** — CRLF preservation requires byte-level evidence from the reviewed tree and its base.
- **Q9 Shrink-only ratchets: unverified** — the export supplies neither a base diff nor row-level ratchet output.
- **Q10 Architecture: blocker** — AR-14’s shared writers are present. Their callers can lose the association between a durable effect and the request that produced it. The original commit’s invariant declaration was unavailable.
- **Q11 Role judgment: fit on the traced paths** — the saver checks source, shape and ownership. The stages supply what the person’s answer means.
- **Q12 One road: fit on the traced paths** — `ran` resolves route stages through table predicates and uses the shared savers. Legacy runner requests have the stop door specified in plan §16.1.

**Factory node: blocker.** `project differs:` scopes and craft pages come from project and package data. `free agent:` the factory is responsible for preserving the request and its evidence across a restart, which F1–F4 break. `harness:` the traced saving operations use the store and session interfaces. An unlisted harness was unverified.

**otherwise: blocker.** Traced a fresh path with no session ID, an interruption before a real session’s end row, a readable log at its byte limit, a missing stage log after `free_start`, and a live knowledge store changed after delivery. The printed-session journal behavior is documented. The real-session failures below still occur.

### Findings

1. **Blocking — `save.go::(*runner).pathLine`.** Interrupt a real-session work request after `collect.Path` creates its file and before `journal.PathEnd` records it. On `next`, `saveOnce` finds no `saved` row and `journal.Ended` finds no end. `collect.Path` creates another file under a fresh name, then `PathEnd` associates only the second with the request. The plan’s A §5 item 8 and node NS specify one path line per request. Give the existing collect writer a stable request-scoped identity so the retry can recover the first file before writing the end. Apply the same rule to `doubt`, keyed to the T1 pass, since `doubted` also follows file creation. **Traced** through `next`, `leadOn`, `stages`, `saveOnce`, `pathLine`, `collect.Path`, and `PathEnd`, and through the sibling `doubtOnce` and `collect.Doubt`.

2. **Blocking — `save.go::(*runner).writeFact`.** Start with `commands.test=old`, then save a stale row targeting `commands.test` and a replacement `commands.test=make` citing the same valid answer of this request. Interrupt after the replacement is stored and before `saved`. On retry the stale row runs first again. The key lookup now resolves to `make`. `answerRule` allows the write because the cited answer belongs to this request, so the saver stales the replacement and writes it again under a fresh ID. Even a plain fact has a related receipt gap. If interrupted after `Add` and before `knowledge_written`, replay can report a duplicate refusal for a fact that this request actually stored. `FACTORY.md` §7 requires durable, deduplicated knowledge and an end print that shows what was kept from the person’s answer. Persist an operation identity with each knowledge mutation so replay can recover the resolved target and result, then fill in its receipt. Include onboarding’s marker, which currently appends again on replay. **Traced** through `saveOnce`, `knowledge`, `writeFact`, `ending`, `put`, `staleTarget`, `answerRule`, and `MarkOnboarded`.

3. **Blocking — `state.go::writeRow`, `state.go::claimRows`.** Start with valid JSONL exactly at `journal.MaxRecord`, padded with JSON whitespace. `readRows` accepts it. The next append replaces it successfully with a larger file, which `lookup` and `readRows` then refuse. That takes away `status`, `next`, and `resume`, including stop. The related stop window occurs when `closeEnded` commits the journal end and a later stage-log append fails. The stage record can still offer continuation. Plan node N4b requires a way out of each state, and the request-quality draft Q7 treats the ending as one locked step. Enforce the resulting byte limit in the shared writer, preserve capacity or a recovery door for ending, and publish claim rows as one bounded replacement. Reconcile a committed journal end before allowing another continuation. **Traced** through `appendRow`, `writeRow`, `Store.Append`, `StageRows`, `endRequest`, and `closeEnded`.

4. **Blocking — `record.go::Open` and `free.go::startRecord`.** Interrupt after `journal.Start` commits `free_start` and after the first page copy, before `request.md` and the `start` row. `status --task` reports missing rows, the open-request scan omits the entry, and another `start` allocates a different ID. Calling `Open` with the original ID collides with the first page. Under `RULES.md`, Refusals and doors, interrupted artifacts with usable data are continued by default. Make an unfinished creation discoverable under its original ID and let initialization finish from verified existing copies. A start that cannot be recovered needs an explicit ending and an explanation. **Traced** through `journal.Start`, `Open`, `Store.Create`, `lookup`, and `openOthers.look`.

5. **Nonblocking — `state.go::handed`.** Complete a request against an empty knowledge store, then add an unrelated live project row. Repeating `status` can now print `knowledge handed: 0 of 1 rows`. The denominator uses today’s index and excludes only this request’s recorded writes. The amendment’s N4b line describes what was handed, with no line for an empty store. Capture the count at hand-out and report it from that evidence. Older records without evidence need an unknown count. **Traced** through `status`, `view`, `handed`, `knowledge.Index`, and `knowledge.Selected`.

### Seam and class notes

**class completeness:** Walked creation and lookup, single and multirow writes, stop and journal closure, save and doubt replay, stale targets by key and ID, onboarding markers, and status before and after the store changes. The path replay check also covered the completed file-bearing end, where `endedFirst` correctly skips the second write.

**replacement texts:** none.

### Spot-checks

`input/go-vet.txt` records `exit 0`. `input/go-test.txt` records `panic: test timed out after 10m0s` and reports successful Go jobs on CI run `52023414203` for this commit. I did not independently verify CI.  
probe: none — this dispatch supplied read-only file tools.  
environment check is outside this role's tools -- a tier with Bash is needed

### Trail

Read whole `state.go`, `record.go`, `save.go`, their three matching test files, and both attached DoD files. Read relevant passages of the six specified design and spec documents and `factory/RULES.md`. Read the CLI dispatch and store setup in `main.go` and `project.go`, the calling paths in `free.go`, `entry.go`, `next.go`, and `run.go`, and the called persistence functions in `local/store.go`, `journal/journal.go`, `collect/collect.go`, and `knowledge/{knowledge,keys}.go`. Read the relevant saver, stop, and interruption cases in `run_test.go` and `onboard_test.go`. Searched the other package tests for calls into this part. That cross-test pass was partial.
