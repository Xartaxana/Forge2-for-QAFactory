# L-489LOQ CI repair re-review 2 (fix round 3, t-10393LOQ), diff 762ff7da..5b46d609

- N1: fixed -- factory/tools/free/stub_test.go:155 is realigned. In the clone, `gofmt -l .` prints nothing and `go_checks.py fmt` reports `fmt: 0 findings`. Positive control: `gofmt -l` on `git show 762ff7da:factory/tools/free/stub_test.go` still lists the old file.
- N2: fixed -- launch.go:54 `envDropRow` `^[A-Za-z0-9_]+\*?$`. `valid` (launch.go:129-133) refuses any row the grammar does not match, and the refusal text is unchanged. The table row at launch_test.go:233-241 refuses "", "*", "NP_*_KEY", "NP_SECRET_KEY ", "NP_SECRET KEY" and "NP_SECRET_KEY=x", each refusal naming the row. It loads "NP_SECRET_*" and "NP_KEPT". P1 killed.
- Windows case note: fixed -- launch.go:218-224 `drops` folds case on every OS: `EqualFold` on the whole name, plus a guarded folded byte prefix for a stem. The TestCall rows at launch_test.go:147-156 show `np_gone` dropped by the row `NP_GONE`, `np_secret_key` dropped by `NP_SECRET_*`, and `NP_KEPT` kept. P2 and P3 killed.
- fix round (t-10393LOQ): fit -- 0 blocking findings.
- tests: fit -- three probes, all killed. The new rows follow the dispatch edges one to one. Trailing and inner space are separate edges, so two rows are not a duplicate. No new file, no subprocess per row: `CheckProfile` and `Command` run in-process. No pins. The builder's red-before line was not attached; P1-P3 stand for it (each rule removed, its row goes red).
- one road: fit -- there is no OS, host or project branch. Folding on every OS avoids a `runtime.GOOS` fork, and env_drop stays one data list read by one function. universality.py `--base 762ff7da`: exit 0, 0 `new:`.
- factory node: fit -- no new node. `project differs:` n/a -- package-internal: host profiles are package data (adapter.go:95 `data/hosts/<id>.yaml`, and a bad row is a `PackageDefect`). `free agent:` n/a: secret filter repair.
- VARIETY: fit -- an unreadable row refuses the profile at load as a package defect that names the file and the row. There is no silent default. Unknown case variants are dropped, which is the safe direction.
- DUPLICATION AND CONSISTENCY: fit -- none found. I grepped `A-Za-z0-9_\]|A-Za-z_\]|\\w+` and `regexp.MustCompile(`^\[A-Z` over factory non-test Go. The nearest grammars are adapter.go:298 `sessionName` (uppercase only, `_SESSION_ID|_THREAD_ID` suffix: a different fact, so not reusable) and secret_rows.go:34 `varRef` (`$X` references in text, a different fact). A grep for `EqualFold` found no case-insensitive prefix helper: paths.go:116 folds path segments, and store.go:59 lower-cases. The positive control is the same grep: it finds launch.go:54 and :223.
- CODE QUALITY: fit -- `drops` is 1 expression and `valid`'s loop is 1 level. The `len(name) >= len(stem)` guard stops the slice panic. The comments match the bodies. vet, crap, cognitive, errcheck, staticcheck and dead are all 0. CRLF: no CR in base or head of any of the 3 files, so line endings are unchanged.
- architecture: fit -- no AR-n touched (same as round 2). The producer (profile rows) and the reader (`drops`) were walked both ways: every string `valid` accepts is a name or a trailing-`*` stem, which is exactly what `drops` reads. Positive control: the shipped claude-code.yaml rows (4 rows) load, and TestShippedAndFixtureProfiles is green.
- class completeness: surface = "env_drop row that silently matches nothing". Axes walked:
  - star placement and empty: F1.
  - whitespace and `=`: fixed.
  - tab, newline and control characters: refused by the allow-list. Go's `$` is end of text, so "X\n" is refused.
  - non-ASCII letters: refused loudly.
  - letter case: fixed.

  Surface = "env name not dropped": names with a character outside the grammar are the builder's question, answered below. Neighbours walked under siblings: launch.go:206 `env()` is the only place that compares environ names. adapter.go:286 `os.Getenv` and caller.go:47 `os.LookupEnv` use the OS lookup, which is case-insensitive on Windows. No sibling is left open.
- probe: P1 killed, P2 killed, P3 killed (Trail).

## Findings

None blocking.

## Seam and class notes
- Builder's question (`ProgramFiles(x86)` cannot be a row): it does not matter for a secret list. A name whose first character is in `[A-Za-z0-9_]` stays reachable through a stem (`ProgramFiles*` drops it, plus more), which is the safe direction. Only a name that starts outside the class cannot be dropped, for example Windows' hidden `=C:` drive variables, and those carry no secret. Such a row is refused loudly at load, never passed silently. Not a finding.
- Note for the Lead, not blocking: the refusal text the dispatch kept unchanged says a row "must be a variable name or a name stem ending in one *". An author writing `MY-TOKEN`, which is a valid OS name, gets a reason that does not say what is wrong. The body's rule, "letters, digits and _" (launch.go:128 comment), is not in the text. Adding it to the refusal text is the spec's call; the dispatch fixed the text as unchanged.
- Note, walked, no finding: `EqualFold` folds U+212A (Kelvin) to `k`, so on Linux a row `KEY` also drops `\u212AEY`, which drops more. A multibyte name can miss the byte-prefix test, but Windows' upcase table keeps U+212A distinct from `K`, so no Windows variable the row names escapes. Estimate, not verified: no Windows here.
- Seams: the launch.go changes are additive and local: one new var, one loop condition swapped, one expression swapped. Nothing reordered. The test rows are appended inside the existing TestCall and table loop.
- Builders' `similar:` and `friction:` lines were not attached, so they are not judged.

## Spot-checks
- Trace of `drops("np_secret_key")` with the row `NP_SECRET_*`: the stem is `NP_SECRET_` (10 bytes), and `name[:10]` = `np_secret_`, so EqualFold is true and the name is dropped. A name shorter than the stem short-circuits on the len guard.
- The case rows hold on Windows too: `t.Setenv("np_secret_key")` overwrites the same variable as `NP_SECRET_KEY`, which is still dropped, and `NP_KEPT=kept` stays.
- Commit message 5b46d609: 0 Cyrillic characters, 517 Latin letters (python count).

## Trail
- Read: the round-2 review (N1, N2, Windows note); factory/RULES.md (Refusals and doors, Writing factory code, Universality across projects, One action); launch.go:115-135 and 195-225; launch_test.go:118-160 and 225-245; adapter.go:95, 144-184, 278-298; data/hosts/claude-code.yaml:34-39 and codex.yaml:22; paths.go:105-120; caller.go:40-50; mutate_once.py arguments and control logic.
- Clone: `git clone -q /home/user/wt/t-10393LOQ .../scratchpad/L-489LOQ-r3`. `rev-parse HEAD` -> 5b46d6098d61e26c6fa3b196aec11564a2e97d98, and porcelain is empty.
- DoD run: `gofmt -l .` -> (nothing). `ok factory/tools/host_adapter 0.547s`, `ok factory/tools/free 28.392s`, `ok factory/cmd/factory 0.682s`. Then `fmt: 0 findings`, `vet: 0 findings`, `go-crap: 0 findings; coverage 5855/6585 (88.914198937%)`, `cognitive: 0 findings`, `errcheck: 0 findings`, `staticcheck: 0 findings`, `dead: 0 findings`.
- Extra: `python3.12 -B forge/tools/universality.py --root <clone> --base 762ff7da` -> exit 0, 0 `new:`, 4 `default:`. `git diff --stat` -> 3 files, 22+/4-, 0 CR.
- Probes (`GOTOOLCHAIN=go1.26.12 python -B forge/tools/mutate_once.py --root <clone> ...`). Porcelain was empty before and after each probe, and the runner's control pass on the same test was PASS each time:
  - P1 launch.go `[A-Za-z0-9_]+` -> `[^*]+`, TestShippedAndFixtureProfiles: `launch_test.go:240: env_drop "NP_SECRET_KEY ": <nil>` (and the inner-space and `=` rows), outcome: killed.
  - P2 `return strings.EqualFold(name, row) ||` -> `return name == row ||`, TestCall: `launch_test.go:155: a case variant of a dropped name or stem kept: [NP_KEPT=kept np_gone=x]`, outcome: killed.
  - P3 `strings.EqualFold(name[:len(stem)], stem)` -> `name[:len(stem)] == stem`, TestCall: `... kept: [NP_KEPT=kept np_secret_key=x]`, outcome: killed.
- CI of 5b46d609: not read (not pushed). The ratchets are the batch's.
