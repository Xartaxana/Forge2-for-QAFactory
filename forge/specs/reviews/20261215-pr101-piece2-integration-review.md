# t-10299PGG -- code review of PR 101 piece 2 integration node (P1 t-10297PGG, P2 t-10298PGG)

Tree /home/user/wt/review-p2, `git diff b509064c 6edd3c1a`. Spec forge/archive/20261215-pr101-piece2-integration-node.md.

## Verdict lines

- I1 local/refusal.go: fit -- Usage/PackageDefect built once; TestRefusals matches the spec rows.
- I2 Usage and CheckArgs: fit_with_fixes -- F5, F6, F8 (none blocking).
- I3 cmd checks, args.go deleted: fit -- binary walk (Trail) gives exit 2, 0 stdout bytes, the form on stderr for all 17 refusals; the edge shapes give exit 1 "no root" on stderr.
- I4 knowledge doors: blocker -- F1 (the (c1) text says a session key is person-only).
- I5 host_adapter doors: blocker -- F2 (a second copy of the probe door), F9 (new go-windows red); F3, F4 non-blocking.
- I6 approved copy via paths.Rel: fit -- probe 2 killed.
- I7 cmd and install tests: fit.
- I8 journal doors: fit_with_fixes -- R1 (old go-windows red in the same row, not caused by this diff).
- I9 re-review leftovers: fit_with_fixes -- F7 (the comment gives the wrong reason). F1 and F2 fit.
- tests (Q5): fit_with_fixes -- probes 2 and 3 killed; F5, F8, F9.
- one road (Q12): fit -- no language, project or host name gets its own branch; profile ids are data rows (`data/hosts/<id>.yaml`).
- factory node: fit -- the spec manifest has the `project differs:` and `free agent:` answers. The free-agent claim holds: the binary refuses before any project opens.
- DUPLICATION AND CONSISTENCY: blocker -- F2. Proposed node N1: the journal and knowledge option-pair loops.
- CODE QUALITY: fit_with_fixes -- the new functions are under 60 lines and 3 nesting levels. F2 also applies here (`withProbeDoor`'s variadic `move` ignores any value after the first).
- architecture: fit -- e778839a names AR-9, AR-2, AR-27, AR-4, AR-15, AR-3 and S5; 33b6d690 names AR-9, AR-15. All four `filepath.Rel/Clean` readers now go through paths.Rel (grep 0, base 3).
- VARIETY: fit -- the diff reads no axis value. An unknown profile id or key gets a named refusal, never a silent default.
- stream contract: fit -- `report` and `usage` write only to the package `stderr`. Sibling note S-a covers pages_check.
- ratchets: none touched -- the diff is limited to 24 files under factory/; no shrink-only row is added or raised.
- class completeness: walked every command of main.go::commands (6, binary), every changed refusal in the 24 files, every report caller (project.go 5, main.go 1), the F2 path comparisons and the ordinaryPath callers. Leftovers: F1 (cli.go:217), F3/F4 (adapter.go:256, :262, :328), S-a (pages_check.go:146), R1 (journal_test.go:175).
- failure_class: F1 spec; F2, F9 capability.

## Findings

F1 (blocking, I4, AR-9/AR-3). factory/tools/knowledge/cli.go:217. `runSet` returns the (c1) person-only text whenever `row.permits` fails. That covers `source_must_be: any` keys too: a wrong field, a key with no field, or a value outside `place_prefix`. Witness (scratch copy, Trail):
- `set commands.bogus --value x` gives `commands is set only by the person's authenticated answer, which this version cannot record; work goes on with the default: find and record the project command`.
- `set commands.build --value make` is accepted.
- The same false text comes back for `linter.x` and for `accept_target --value md:../x`.

The session is told to stop recording a key it is allowed to record. The base text was also wrong, but this node rewrote the line to fix its door. The spec scoped (c1) to the catch-all branch, so failure_class is spec.

Smallest fix: branch on `row.Source`.
- `person`, or `person_outside_roots` with a non-local place: keep `personOnly`.
- Otherwise: `<name> is not a field or value that <key> takes (fields: <row.Fields>); set one of them, or knowledge add it as a note`.
- Add two rows to TestDoorTexts: one `commands.bogus` row and one `commands.build` control.

F2 (blocking, I5, DUPLICATION). factory/tools/host_adapter/adapter.go:308 writes the probe door as its own literal (`...then rerun factory host_adapter probe --profile <id>`). The one builder, `withProbeDoor` at :140, sits 170 lines above and takes a `move` for exactly this case. Change it to `withProbeDoor(fmt.Errorf("synthetic probe unavailable: %w", err), "check that the work root is writable")`. Make `move` a plain string ("" for none) and update the TestDoorsAndActs assertion.

F3 (non-blocking, I5, AR-9). adapter.go:256-257. `prepare` calls `Checked` before `Session`. With `FACTORY_HOST_PROFILE=../x` and a valid receipt, `Checked` refuses with "probe profile differs ...; run factory host_adapter probe --profile <id>". That door cannot work: `probe --profile ../x` fails CheckArgs, and any valid id leaves the mismatch in place. The new `Session` text (adapter.go:175) is therefore unreachable on the cmd road for an invalid id. Fix: before the comparison in `Checked`, return the same `Session` refusal (one var, read by both) when the env value fails `validID`.

F4 (non-blocking, I5; the builder's claim, judged). In `Checked` (:262) and `state` (:328), a load error keeps its own text. For a PackageDefect that is right, because Verify ran just before. For `notShipped` (the receipt names a profile this release lacks) the text only says that `host_adapter list` names the shipped ones, with no act after it. Fix: in those two callers, wrap `notShipped` with `withProbeDoor`. `probe` (:302) stays as it is.

F5 (non-blocking, I2, test). factory/tools/install/install_test.go:390. The row `{"--project","p","--project","q","--trust-sha256","x"}` is refused only for the bad digest. Install accepts duplicate options (flag keeps the last value). Binary witness: `install --project a --project b --trust-sha256 <64 a>` gets exit 1 from the package, not 2. The spec's "duplicate option" row for install is unmet and the test hides that. Fix: give the row a valid digest. Then the Lead rules either a duplicate refusal in `parse` (flag.Value counting) or "install keeps last-wins", written in the spec, with the row dropped.

F6 (non-blocking, I2; the builder's claim, judged). The spec says knowledge "Usage is built from the table". Instead, cli.go:17 holds a const, and the `list --all` form lives in code at :48 outside `shapes`. Today the const and the table agree. A new subcommand or option can drift apart from them with no test noticing. Fix: add a `form` column to `shape` and build `Usage` in a var from the sorted table, or the Lead amends I2 to allow a const. The Lead decides.

F7 (non-blocking, I9 F4). factory/tools/secret_rows/decode.go:107-108. The comment says an ASCII escape never matches because "its two characters are hex digits that cannot be a three-character name". `%7Fs%` holds three word characters. The real reason is that the first character, 0-7, is a digit, and a name must start with a letter or `_`. The TestRedact row "first digit 7" exists to pin exactly this. Fix the wording.

F8 (non-blocking, Q5). Spec I2 asks for accepted rows where "Run's error, if any, has no ExitCode 2". Only install runs Run for those rows. The journal, knowledge and host_adapter accepted rows call only CheckArgs. This is equivalent today, because each Run calls the same parser. Fix: add `Run(local.Store{}, args, io.Discard)` with `!errors.As(err,&coded)` to those three loops, or the Lead accepts the gap.

F9 (blocking, I5, Q5; CI). The new TestDoorsAndActs "list" leg replaces `data/hosts` with a file. On Windows, `os.ReadDir` of a file returns an error that `errors.Is(os.ErrNotExist)`, so `collectIDs` returns nil and the row fails. CI run 49444236601, go-windows: `adapter_test.go:510: list: <nil>`. That is a new red against the base. Fix: skip that leg on Windows and give the reason, as TestCheckWorkUnreadable does. No portable fault reaches adapter.go:366.

R1 (non-blocking for this node; it keeps all-green red). journal_test.go:175 `ambiguous ticket: Ab, aB` already failed go-windows at base b509064c (run 49435325217, at :171): a case-folding file system holds one folder for both names. P1 owns this file and touched this row. Fix it in this round by skipping the row where the FS folds case, with the reason.

## Seam and class notes

- S-a: factory/tools/pages_check/pages_check.go:146 `reportFailure` writes `error: ...` to stdout, including the refusal for an unreadable index at :91 and :95. This is outside the node's owns and is a sibling of (a1). Proposed node N2, owner the piece-2 Lead: decide whether a checker's findings count as command output, and if not, send them to stderr.
- N1 (proposed, owner the piece-2 Lead): journal/commands.go:240 and knowledge/cli.go:70 are two option-pair readers with different empty-value rules. One reader in `local`, with the allowed list as a parameter, would remove the second. The clone ratchet does not flag them.
- DoD grep 5 (the builder's claim, judged): agreed, a spec defect. I5 itself requires `var errBadReceipt = errors.New("invalid probe receipt")`, so `errors.New("invalid probe receipt` counts 1 at HEAD. The grep should have been 1, or should have excluded the var.
- S1 to S6 are left as named. `report(err, redact)` loses `out` (choice 7), so the PR-head callers fail at compile time (S5).
- The builder-branch runs (49444226805, 49444230099) fail `secrets` on `forge/specs/reviews/20261214-pr101-g1-safety-install.md:41` against base 370d36fb. That is outside this diff; on 6edd3c1a against b509064c, `secrets` is success.

## Spot-checks

- DoD greps, base -> HEAD (git grep, factory non-test): Rel/Clean 3->0; `words\(|flagFirst|usageOf` 9->0; `ExitCode() int` in tools: commands.go:20 -> refusal.go:11; probe door in cmd 1->0; `errors.New("invalid probe receipt` 2->1; `report(out` 6->0; `context --free` in tools Go 1->0; `answer cannot be authenticated` 2->1. Every count is non-zero on one side, which is the positive control.
- Old texts pinned outside the diff (`run probe --profile|fix or remove|profile unavailable|requires authenticated policy|...|usage: factory`): no reader outside factory. The only other hit is factory_build.py:176, its own usage. Control: `usage: factory` hits main.go and project_test.go.
- Stream: 25 binary runs, every refusal had 0 bytes on stdout. `version` gave 23 bytes on stdout, rc 0.
- CI 49444236601 on 6edd3c1a: every job success except go-windows (F9, R1), so all-green fails. This matches the builders' claims for go_checks and ci jobs; I did not re-run any ratchet.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/review-p2; `git status --porcelain` empty before and after each)

1. project.go `relErr != nil || !in || rel != "."` -> `relErr != nil || !in`, TestApprovedStoreAndPrepare: outcome invalid (compile error: `declared and not used: rel`). The control passed.
2. The same site, `rel != "."` -> `rel != rel`, TestApprovedStoreAndPrepare: outcome killed, `approved copy ".../001/sub": <nil>`. The control passed.
3. keys.go localPlace, `local.Component(part) != nil` -> the old dot/space rule, TestDoorTexts: outcome killed, `localPlace("CON/x") = true`. The control passed.

## Trail

Read: the node spec, whole; the dispatch headers p2I1.head and p2I2.head; `git diff b509064c 6edd3c1a` of all 24 files; adapter.go:340-420; keys.go:73-148; knowledge-keys.yaml; paths.go:75-110; store.go:50-75; install.go:36-75; project.go:20-125; main.go:60-98; pages_check.go:88-151; mutate_once.py; commit messages e778839a, 33b6d690.

Runs (GOTOOLCHAIN=go1.26.12):
- `go -C factory test -count=1` for cmd/factory, tools/install, journal, knowledge, host_adapter, local, secret_rows: all `ok`.
- `go build -o .../t-10299PGG-1/factory ./cmd/factory`, then 25 invocations in an empty folder. Examples:
  - `journal refile` rc=2 out=0 `name --request <id>; use factory journal ...`
  - `nosuch` rc=2 `usage: factory version`
  - `install --digest` rc=1 `factory package defect: package unreadable: ...`
  - `knowledge list --all` rc=1 `no root: ...`
  - `version` rc=0 out=23
- Scratch witness /tmp/claude-0/s/994208489731/scratchpad/t-10299PGG-1/fx (a copy of factory/ with zz_witness_test.go): output quoted in F1.
- `gh run view 49444236601` (6edd3c1a) and `--log-failed` for go-windows: quoted in F9 and R1. Base run 49435325217 go-windows: `journal_test.go:171: want refusal "ambiguous ticket: Ab, aB", got <nil>`.
- Three mutate_once probes, above.
