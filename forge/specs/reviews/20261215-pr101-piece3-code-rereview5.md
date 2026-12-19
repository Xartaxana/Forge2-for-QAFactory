# PR 101 piece 3, re-review 5 (round 5 diff: rereview4 T1 and F2)

task: t-10332PGG, critic. Tree /home/user/wt/piece3-int at f663c4e4; diff `git diff ab092319 f663c4e4 -- factory/tools/local factory/tools/host_adapter`.

## Verdict

overall: fit_with_fixes -- 0 blocking; 3 fixes before merge (F2a, F2b, F3). All are text-only: the refusal class (PackageDefect) and its door do not change.
T1 (cut TestPackageBytes): fit -- it is deleted. TestPackageData still covers its behaviour: absent at package_data_test.go:44, link and dir at :47-50. Probe P2 shows the link row kills the regular-file mutant.
F2 (name the profile file once): fit_with_fixes -- right for a link or a directory, still wrong in the Lstat branch, and the TrimPrefix form does not fit RULES (F2a, F2b).
builder question (should PackageBytes return a PathError without the prefix?): yes, fix now (F2b).
tests: fit -- the new Count==1 condition at adapter_test.go:672 kills the old-text mutant (P1). Its expected value comes from rereview4 F2. No duplicate row.
DUPLICATION AND CONSISTENCY: fit_with_fixes -- load parses the error text that local builds (F2a). There are two builders of one name (F3).
CODE QUALITY: fit -- no new function, and no nesting change.
one road / VARIETY / factory node: fit -- no literal was added and no default. The node is package-internal (`project differs: n/a`).
architecture: fit -- no AR invariant or ratchet row is touched.
class completeness: surface "a caller re-adds the file name to an error from PackageBytes or PackageData". Walked: all 8 PackageData callers and readHost (Trail). One more site in the same class: knowledge/keys.go:57 (F2b).
probe: 2 runs, 2 killed (P1, P2), each with a green control.

## Findings

F2a. Fix before merge, not blocking. adapter.go:121-123. `strings.TrimPrefix(err.Error(), hostFile(id)+": ")` reads local's error text by its shape. This fails two RULES lines. "One action, one way": a second parser of the same bytes is a defect even when it agrees today. "Detectors and refusals": a refusal's lines are built once. The strip also depends on two things staying true: hostFile(id) building the same string as readHost's path.Join, and local keeping its `%s: ` format. If either drifts, the strip silently does nothing. "Refusals and doors" is kept, since the class and the door are unchanged. Smallest sound form: load adds no name of its own, so line 122 is dropped and line 123 becomes `return profile{}, "", local.PackageDefect(err.Error())`. This needs F2b. An OpenRoot error still names the package folder.

F2b. Fix before merge, not blocking. local/package_data.go:35-36 and :41-43 wrap a *fs.PathError that already names the file. Witness at f663c4e4, with data/hosts made a file: `factory package defect: data/hosts/x.yaml: cannot be read (statat data/hosts/x.yaml: not a directory); ...`, which names the file twice. Fix: return `err` as is in both branches, and keep the `%s:` prefix only on the "expected a regular file" error. Also update the doc line at :15 ("is the *fs.PathError") and the comment at secret_rows.go:116. The same class also sits at a sibling: knowledge/keys.go:57 calls `keysDefect(err.Error())`, and keysDefect prefixes `data/knowledge-keys.yaml: ` again (keys.go:85). Fix: `local.PackageDefect(err.Error())`. This takes owns beyond the round: local/package_data.go, knowledge/keys.go and the secret_rows comment. Widening the round is the Lead's decision.

F3. Fix before merge, not blocking. adapter.go:144 builds `name := path.Join("data", "hosts", id+".yaml")`, but hostFile(id) at :74 already builds the same name. Use `name := hostFile(id)`.

## Seam and class notes

- The label wrappers keep a short table label and card id, followed by the path once (once F2b lands): due.go:59, rows.go:194/197, schema.go:82 and walk_data.go:128. Not a finding.
- Out of scope, named for the Lead: secret_rows.go:118 says "invalid table" for a link, because the not-regular error is not a PathError. The door is the same.

## Spot-checks

- F2a+F2b+keys applied in scratch clone t-10332PGG-2: the 6 reader packages are `ok`, and the witness now reads `factory package defect: statat data/hosts/x.yaml: not a directory; install ...`, with the file named once.
- Hygiene: 0 CR and 0 Cyrillic in the diff and the commit message. Positive control: 1 for each.

## Trail

- Read: notes.md, rereview4 T1/F2, the diff, package_data.go, adapter.go:60-160, package_data_test.go:1-52, RULES whole, the 8 PackageData call sites, and keys.go:84.
- Measured: os.Root Lstat gives `statat data/hosts/x.yaml: not a directory`, which is a PathError that names the file relative to the root.
- Clone t-10332PGG-1 at f663c4e4: status 0. Control: TestPackageData and TestProfileNotRegular PASS.
- P1: adapter.go TrimPrefix line -> `cause := err.Error()`, test TestProfileNotRegular: `linked: ... data/hosts/linked.yaml: cannot be read (data/hosts/linked.yaml: expected a regular file)`, `outcome: killed`.
- P2: package_data.go `if !info.Mode().IsRegular() {` -> `if info == nil {`, test TestPackageData: `link.json accepted: true <nil>`, `outcome: killed`. Status afterwards: 0.
- `go test -count=1 ./tools/local ./tools/host_adapter ./tools/knowledge ./tools/rows ./tools/pages_check ./tools/secret_rows` in clone 2: `ok` for all 6.
