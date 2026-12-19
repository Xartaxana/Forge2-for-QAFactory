# PR 101 piece 3, re-review 6 (round 6 diff: rereview5 F2a, F2b, F3, keys sibling)

task: t-10334PGG, critic. Tree /home/user/wt/piece3-int at ded803ec (read only); diff `git diff f663c4e4 ded803ec` (6 files). Last round 4 of 4: anything left goes to the work list.

## Verdict

overall: fit -- 0 blocking, 0 fixes.
F2a: fit -- the TrimPrefix parser is gone. load returns `local.PackageDefect(err.Error())`, the same form adapter.go:377 already uses for HookTable.
F2b: fit -- PackageBytes returns the Lstat and ReadFile errors as is. The `%s:` prefix is kept only on "expected a regular file". The doc line and the secret_rows comment are updated, and secret_rows' `errors.As` still matches the unwrapped error.
F3: fit -- readHost uses `name := hostFile(id)`. No other builder of `data/hosts/<id>.yaml` is left (grep).
keys sibling: fit -- the PackageData site (keys.go:57 at f663c4e4) now goes to `local.PackageDefect`.
no logic beyond: fit -- the diff only changes texts and comments and drops one import.
tests: fit -- each new row kills a mutant of what it pins (P1, P2). TestProfileNotRegular kills the re-added-name mutant (P3). The expected values come from rereview5 F2b. Neither row duplicates another, and neither builds a new world.
deviation path import: fit -- F3 removed its only use, and the package compiles.
deviation keys site: fit -- the builder followed rereview5's text. Rereview5's own clone (t-10332PGG-2/tree) edited the OpenRoot site at line 52, so its spot-check covered a different site from the one its finding named. The OpenRoot site keeps keysDefect: that error names the folder, not the file.
deviation row placement: fit -- the Lstat row sits in local, which owns the behaviour. The keys row tests the keys site.
ReadFile branch: dropped, not needed now. To reach it you need a regular file that Lstat sees and ReadFile cannot open. Mode bits do not stop root, and tests run here as root (`whoami`: root). The only other way in is a race. The branch is the same one-token `return nil, false, err` as the Lstat branch that P1 pins.
DUPLICATION AND CONSISTENCY: fit -- none found. Grepped: `TrimPrefix(...Error()` across factory (0 hits; positive control: 4 TrimPrefix hits) and `path.Join("data"` (0; control: 10 path.Join hits).
CODE QUALITY: fit -- no new function and no change in nesting.
one road / VARIETY / factory node: fit -- no literal and no default added; package-internal (`project differs: n/a`).
architecture: fit -- PackageBytes' error contract changed. Its reader, its producers and the tests change in one commit, as RULES (Detectors and refusals) asks.
class completeness: walked all 8 PackageData/PackageBytes callers, plus ReadIndex and HookTable callers. Each now names the file once (label wrappers: a short label plus the path).
probe: 3 runs, 3 killed, each with a green control.

## Work list (not this round)

W1. adapter.go:415 collectIDs: `data/hosts: cannot be listed (` + an os.ReadDir PathError) names the folder twice, once relative and once absolute. Same surface, but a different producer.
W2. adapter.go:487: a ReadIndex read error is reported as "no entry line", so the cause is lost.
W3. rereview5's note on secret_rows.go:118 ("invalid table" for a link) still stands.

## Trail

- Read: notes.md, rereview5, the diff, package_data.go, adapter.go:60-160/400-420/485-490/560-600, keys.go:40-95, the three test rows, RULES sections 5-25/64-94, the 8 caller sites.
- Clone t-10334PGG-1 (`git clone -b w/piece3-int`, at ded803ec, status 0): `go test -count=1` on local, host_adapter, knowledge, rows, pages_check, secret_rows: all 6 `ok`.
- P1 package_data.go Lstat branch re-wrapped with `fmt.Errorf("%s: %w", name, err)`, TestPackageData: `ok.json/x: statat ok.json/x: not a directory`, `outcome: killed`.
- P2 keys.go `local.PackageDefect(err.Error())` -> `keysDefect(err.Error())`, TestPrefixTable: `data/knowledge-keys.yaml: data/knowledge-keys.yaml: expected a regular file`, `outcome: killed`.
- P3 adapter.go load -> `PackageDefect(hostFile(id) + ": " + err.Error())`, TestProfileNotRegular: linked and dir both doubled, `outcome: killed`. Status afterwards: 0.
- Hygiene: 0 CR and 0 Cyrillic in the diff and the commit message. Positive controls: 1 each.
