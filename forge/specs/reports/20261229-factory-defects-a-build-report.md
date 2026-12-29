# Build report: factory defects, part A (t-11597CWD, builder)

Commit 96c11abe3 (code), on `w/t-11597CWD`. Not pushed.

## dispatch check
1. Claims, each by grep: `readReply` has four callers -- holds; `on_unknown` is read by no branch -- holds (two hits, the field and the required list); `command.status` read by no code -- holds; `save.go` does not import `errors` -- holds; digest checked at install only -- holds (`cmd/factory/project.go` comment).
2. conflict: (a) `TestRetryWithTheirWords` and `TestCeilingWordsOnACutStep` reworded cannot be red on the old code; their old forms are red on the new code instead. (b) The N2 sibling ends a refused path line in the journal; `TestSaverNamesWhatItCouldNotDo` (A50 K2) asserted no `path_end` there. The spec orders the change; the assertion is inverted. (c) The named test rows do not fit the 1:1 test budget (below).
3. none.
4. mechanism: not printed. Touched: `factory/data/assignments.yaml`, `factory/data/gate-rules.yaml` (MECH), commit 96c11abe3.

## Plan items
- N1 DONE: `free/next.go::readReply` checks every reply; callers in `next.go`, `ask.go`, `free.go`; `safety.md`.
- N2 DONE: `free/save.go`, both onboarding notes, `save`'s end, the three `pathLine` siblings.
- N4 DONE: `install/swap.go`, `free/record.go`, `install.md`.
- N5 DONE: `gate-rules.yaml`, `claude-code.yaml`, `due.go`, `selfcheck.go`, the test row `blank origin`.
- N6 DONE: texts verbatim; `golden.json` changed by hand; item 20 stands in `knowledge.md`, the section on what a request writes.

## Red before
- `TestReplyWithASecretIsRefused`: old `next.go`, `ask.go`, `free.go` by `-overlay`: all three commands took the secret.
- `TestUnreadableClosingFileEndsTheRequest`: both cases `ended false`. A50 K2 row: `a refused line left the request open`.
- Install row: `got remove the old receipt: ... The directory is not empty`. Golden `gate_return`: not byte-equal. `TestBanRefusalsAndKeepClosed`: `keep the patch under the work root`.
- `blank origin`: green on old code, as the dispatch allows.
- Old `TestRetryWithTheirWords`, `TestCeilingWordsOnACutStep` on new code: `free: the reply: secret detected`.

## Lines
Nonblank code lines, the role's command: 41 added, 35 removed; `estimate: 16`.
Branch `--numstat` over `factory/tools`: 67 test lines added against 41 code lines (about 54 of the test lines are new, the rest reworded).
**Question to the Lead:** the rows the DoD names are over the 1:1 budget. All are kept. Take one out, or accept?

## Choices (`otherwise`)
- A path line that cannot be written ends the request -> a new early return added to `pathLine` must call `closeAnswer` itself; nothing holds this.
- Every other choice is named by the spec's section 4.

## RULES.md pass
- Minimal code: two unread keys and a field removed; no new function, option or file.
- Refusals and doors: N1's way on is walked by its test for three commands. N4's door (clear the receipt, install again) is named but no test walks it: the spec asks for the message row only, and the branch is over budget.
- Text shown to a person: texts taken verbatim from the spec.
- Contracts between code and roles: no phrase list; N2 gives an unreadable closing file a move.
- Identity and evidence; Measurement and money: n/a.
- Delivery and reporting: N4 prints `.light-factory/install.json`, relative.
- Writing factory code: standard library only; data in JSON syntax. Hygiene deviation below.
- Universality: no value of a project is read; the project's own secret patterns join through the store.
- One action, one way: `readReply` is the one reader of reply files.
- Continuity between stages: removed keys and their readers in one commit.
- Changing the factory: invariants named in the commit message.

## Other places of the same cause
- N1: `tools/collect/collect.go` reads a given file and masks it, and says so (part B). `cmd/factory/record_cli.go` reads a rows file; its secret handling was not examined.
- N6, the words "work root" still shown in refusals: `journal/journal.go`, `knowledge/knowledge.go`, `local/store.go`, `paths/paths.go`, `install/install.go`. Not in this node.

## similar / friction
- similar: `grep -rnE "readGivenFile\(|local\.ReadText\(" tools cmd` -> collect.go: differs (masks and says so); free.go request: reused (has the check); next.go: changed; record_cli.go: differs (record rows, not a reply).
- similar: `grep -n "r\.note(" tools/free/save.go` -> onboarding two, `pathLine` two: changed; `saveFile`: closed by `save`; `closeAnswer` and `pathEndFailed`: the journal refused; `endedFirst`: already ended; `doubt`: not a closing.
- similar: `grep -rnE "cmpErr\(" tools` -> brief.go, feed.go: the helper reused by record.go.
- friction: `free said` / `free resume` with a secret: before 1 call, 0 refusals; after 1 refusal and 1 retry. Not measured on a live run: another measured run holds this machine.

## Beyond the given basket
`forge/project/ROLES.md`, `forge/TESTING.md`, `forge/project/project.json`, the sources and tests named in the owns.

## Hygiene
Backslash escapes were written through Python heredoc scripts: `factory/tools/free/next_test.go:137`, `factory/data/assignments.yaml:42`, `factory/tools/rows/testdata/briefs/golden.json:726`. The red and green runs cover each.

carry: skipped -- fixes of known defects, no carried row

## Witness
All on 96c11abe3:
```
ok  factory/tools/install 10.172s / pages_check 10.680s / rows 8.818s / host_adapter 13.627s / cmd/factory 42.509s
ok  factory/tools/free 1146.055s   (whole, -timeout 30m, run beside ci.py)
go vet ./... : ok
go_checks cognitive, clone, errcheck, staticcheck, cyclomatic: 0 findings each
ci.py --local --head HEAD: rc 0 (tests, tlc, release-tree*: not run here; coverage: not judged, not importable)
universality.py text on the commit message: 0 lines with Cyrillic
```
No non-test file of `factory/` among the 25 changed holds Cyrillic. No process is left running.
