# Re-review: package assembler draft r2 (t-10545LOQ), plan gate -- critic t-10547LOQ

Spec: forge/specs/20261219-package-assembler-draft.md at 8af3e4ca (r2), against review t-10540LOQ findings 1-13, under the Lead's calls F1 (b), F2-F6 (a), F7 (a). Decisions stay the Lead's.

## Verdict lines

- spec (whole): blocker -- 3 blocking findings (G1 N1/N2/N3, G2 N3, G3 N4); failure_class: spec (G1: F7 keys meet a non-row host dict; G3: F5 (a) left to prose) and recon (G2: artifact upload drops a dotfile)
- finding 1 (digest.txt CRLF): fit -- N1 item 9 `sys.stdout.reconfigure(newline="\n")` in `__main__` (TextIOWrapper writes `\n` untranslated with newline="\n"), N3 item 3 byte-exact `diff -qr`
- finding 2 (test_ratchets red): fit -- N2 owns the file, item 6 restates both pinned lists in file order (ci-jobs.json go-windows row 24 is the only `runner` row today), DoD runs `-k ci_real_list` and `ci.py check`, red-before quoted
- finding 3 (test_score fixture): fit -- N4 owns test_score.py, exe moves under `bin/linux-amd64/`, DoD runs the whole file; neighbour G3
- finding 4 (impossible link success): fit -- link gone from T1, T2 row exits 1 with door, fixture binary exits 3 on a link
- finding 5 (new file, missing-symbol red): fit -- no new file; red-before "holds 6 factory executables" (arm.py:766) and the noise row exiting 0 are behavioural
- finding 6 (`hasattr` pin): fit -- dropped; Grep in N2 DoD and the Frame change check (reproduced on base, see Spot-checks)
- finding 7 (`call` streams; T3): fit_with_fixes -- streams split, one `check-attr --stdin`; item 11 as written splats a str action (G4)
- finding 8 (copy errors; shape rows): fit_with_fixes -- copytree errors convert; mkdtemp's OSError does not (G7)
- finding 9 (`cost`; artifact path): fit -- N3 items 4, 5
- finding 10 (doors; AR ids): fit_with_fixes -- every exit-1 row has a door; AR-9, AR-27/AR-28 named and verified; exit-2 text forms disagree and the shape row has no door (G6)
- finding 11 (DoD parent): fit -- `mkdir -p` first
- finding 12 (`--allow package`): fit -- F5 and N4 item 5; but see G3: that allowance also hides a source-tree install
- finding 13a (second parser): fit -- N4 items 1-2, T1 noise row
- finding 13b (goos branches): blocker -- F7 (a) as planned breaks every Windows host (G1)
- seam note (reader-count reason): fit -- section 5 states the owned-files definition
- N1 assembler: blocker -- G1; small fixes G4, G5, G6, G7, G9
- N2 install smoke: blocker -- G1 (install-smoke-windows exits 2 on `FAIL package`, or fails at `installed-binary`)
- N3 release.yml: blocker -- G2; also G1 turns the Windows build leg red
- N4 measuring arm: blocker -- G3; G8 a premise
- Lead check, each node fits one builder with owns, test, red-before: fit -- four nodes, each with owns, a test file, a behavioural red-before (N3's an estimate, a workflow)
- Lead check, size under 40000: fit -- `wc -c` 39735; 265 bytes left, so r3 must cut as it adds (section 5's archive file lists, about 600 bytes, can become counts)
- Lead check, no new silent edge: blocker -- G1, G2, G3 are new edges r2 opens or leaves silent
- one road (Q12): blocker -- G3: the arm still reaches `factory/` whole through any card; the Frame says it reaches the tree only through the assembler
- factory node (`project differs:` / `free agent:`): fit -- both answers present for the one `factory/` file
- VARIETY (Q10): fit_with_fixes -- axis 8 is a row, but G1 makes a Windows host "no row" (a false exit 2)
- architecture / AR-n: fit_with_fixes -- AR-9, AR-27, AR-28 named (frame spec lines checked); F7's "(AR-1)" cites the factory record-language rule, not a forge build config: drop the id or name the RULES line
- tests (Q5): fit_with_fixes -- no T-row can see G1 (fixture host linux, its row carries no new key); G4, G9
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- one parser after N4; load by path is the repo's inline form (journal.py:312, dispatch.py:79, factory_build.py:78; no shared helper loadable without the same road), not a finding; G5 two carriers of factory eol rules
- CODE QUALITY: none found: plan gate, no code; `package()` held under 40 lines
- readers / blind spots: fit_with_fixes -- `filename(` callers fed `host_target()` missed (G1); `.gitattributes -- unchanged` misses the shadowing (G5); stale base: HEAD 3321f727 is origin/main: no (e0075255), 8af3e4ca..HEAD touches no spec file
- class completeness: G1 surface "a row-key reader fed a non-row dict": walked every `filename(`/`compare(` caller (build_all rows: fine; host:123, package item 8, install_smoke:122: hit); G2 surface "workflow artifact of a package": walked dotfiles (hit), exec bit (lost in artifacts, digest has no exec bit: no effect), both uploads; G3 surface "what tree the arm installs": walked the five committed cards (all `factory/bin/linux-amd64/factory`)
- probe: none -- plan gate, no diff

## Findings

G1 (blocks N1, N2, N3; spec) F7 (a) moves `.exe` and the exec-bit skip into row keys with defaults `""`/`true` (N1 item 12), but three callers pass `host_target()` (factory_build.py:112-114, a bare `{"goos","goarch"}` from `go env`), not a row:
- factory_build.py:122-123 `host`: on a Windows host it writes `factory/bin/windows-amd64/factory` (no `.exe`), against N1's non-goal "`host` unchanged";
- N1 item 8: `host_target() not in targets` compares dicts, and the windows rows now carry two more keys, so every Windows host gets exit 2 "no row". `filename(host)` for the digest run loses `.exe` too;
- install_smoke.py:105,122 / N2 item 4: `binary` is `bin/windows-amd64/factory`.
Input: release.yml's windows-latest leg (N3) and install-smoke-windows (N2). Output: `package` exits 2 and both jobs go red. The fixture's host is linux/amd64 and the linux row has no new key, so T1-T4 stay green.
Fix: one `host_row(cfg)` in factory_build.py returns the cfg row whose (goos, goarch) equal `go env GOHOSTOS GOHOSTARCH`, or None (exit 2 with its door). `host`, `package` and install_smoke `main` take that row. T4 gains a row: the fixture go reports `windows amd64`, and the targets hold the windows row with `suffix`. Then `package` exits 0 and its digest run is `bin/windows-amd64/factory.exe` (the fixture script runs on Linux under any name), and `host` writes `factory.exe`.

G2 (blocks N3; recon) actions/upload-artifact@v4 defaults `include-hidden-files: 'false'` (action.yml at v4, lines 43-47, fetched via raw.githubusercontent.com). The package part `.gitattributes` (N1 item 1) is a dotfile at the package root. It drops out of both `build-*` artifacts and out of `factory-package`. `diff -qr` and the sha256 list compare two trees that both lack it, so compare stays green. digest.txt was taken on the stage with the file. So the `factory-package` tree does not match its own digest, and an install of it with that digest is refused (swap.go::stageCopy). Fix: `include-hidden-files: true` on both uploads (items 2, 3). Then compare re-digests the downloaded tree: `chmod +x` (artifacts drop modes) `build-ubuntu-latest/package/bin/linux-amd64/factory`, run `install --digest`, and require equality with digest.txt. That is one carrier and catches any part an upload drops, so "the release fingerprint is checked last" also holds for the artifact.

G3 (blocks N4; spec, one road) Input: measure/free-path/onboard/card.yaml:34 `factory: /home/user/Forge2-for-QAFactory/factory/bin/linux-amd64/factory`. All five cards under measure/free-path have this form. N4 item 3 passes it (`p.parent.parent.name == "bin"`). main.go::packageRoot (main.go:96-101) makes the package root `<repo>/factory`, so `install --project` installs the source tree into the project: go.mod, RULES.md, cmd/, tools/. Exit 0. The `package` cell differs, and the new COORDINATOR line asks `--allow package` across exactly this change, so compare stays quiet. The Frame's "the arm reach[es] the tree only through it" and section 8's F5 contradiction then stay open in code. They rest on one COORDINATOR sentence with no named detector (COORDINATOR Cost of a mechanism, skip). Fix (data, presence): item 3 also refuses when `p.parents[2]` holds a top-level name outside `package_parts(cfg) + ["bin"]`. The reader is `package_parts`, loaded by path like `parse_digest`. Door: `build it with factory_build.py package <run dir>/package and name its bin/<os>-<arch>/factory`. Add a T1 row: a `go.mod` beside the fixture's `bin/` -> 2. N4 also says what happens to the five cards: they are refused until the Lead points them at a package. The alternative is to keep prose only and write the skip line with its detector. The choice is the Lead's.

G4 (non-blocking; N1 item 11) `argv ["factory_build.py", *action]` with the existing `self.call("build")` gives `["factory_build.py","b","u","i","l","d"]`, so usage exits 2 and every existing row goes red (the DoD catches it). Fix: `action if isinstance(action, list) else [action]`.

G5 (non-blocking; N1 item 2, section 5) Measured in a scratch repo: root `factory/**/*.go text eol=lf` plus `factory/.gitattributes` `* text=auto eol=lf` gives `text: auto` for a .go file. The control without the new file gives `text: set`. The deeper file silently overrides the root's seven factory rows for `text`. No bytes change today (0 `i/crlf`), but there are two carriers, and the deeper one wins. Fix: section 5 names it. Either the root's factory rows move into factory/.gitattributes (root file into N1 owns), or a line records the keep.

G6 (non-blocking; section 3, item 9) Exit 2 has three forms: the contract `cannot judge: ...`, the Go row `cannot build here: ...`, and item 9 prefixing every `PackageRefused(2)` with `cannot judge: `. N1 DoD expects `cannot build here`. The shape row (exit 2) names no door (AR-9, neighbour of finding 10). Fix: one form, and `door: fix key package in forge/factory-build.json`.

G7 (non-blocking; item 8) `tempfile.mkdtemp(dir=out.parent)` raises OSError when the parent is unwritable or is a file. Main's outer handler turns that into `cannot judge`, exit 2, against section 3's exit-1-with-door. install_smoke `main` catches `PackageRefused` only, so it prints a traceback. Fix: item 8 converts it (`door: name a writable folder`).

G8 (non-blocking; Facts) "arm.py imports stdlib only" does not reproduce: arm.py:97, 143, 376, 416, 452 `import price` (a measure/tools sibling through sys.path[0]). The Grep `^import|^from` misses indented imports. C9 still holds. Fix the Fact line.

G9 (non-blocking; N1 T1) BuildStory's `self.tmp` is the fixture root, so `<self.tmp>/out dir ä/pkg` hits T2's "inside the repository" row. Fix: T1 names a second temporary folder.

## Seam and class notes

- G1's fix touches install_smoke.py (N2) and `host` (N1). Both stay in their nodes; N1 ships `host_row`, and N2 reads it.
- N3 keeps N1's `bins`/`say` parameters; it edits the door string only.
- Size: r3 must absorb G1-G3 within 265 bytes of headroom. If it cannot, return `decomposable:` (N4 as its own part).

## Spot-checks

- Frame change check `rg 'PACKAGE_PARTS|def parse_digest|splitlines\(\)\[-1\]' forge/tools measure/tools` on base: arm.py:757, install_smoke.py:24, :33, :115, exactly the sites N2/N4 remove. Control: `rg -c 'splitlines\(\)'` finds 5 files.
- test_ratchets.py:545-550 pins the 18-id set and `[("go-windows","windows-latest")]`. Reproduced.
- ci.yml:60-64: setup-go with `go-version-file: factory/go.mod` on every matrix leg, Windows included. install-smoke-windows gets the pinned Go (closes the draft's "not measured" line).
- arm.py:751-766: base `install_factory` reads the last line and counts `bin/` dirs. The red-befores hold. `sh` returns stdout only (arm.py:559-565), so the strict `parse_digest` sees no stderr.
- test_score.py:461-462 FAKE prints `noise`/`DIGEST1` and installs only `linux-amd64/factory`. :503 `exe = tmp_path / "factory"`. Reproduced.
- `include-hidden`: no hit in .github/ or the draft. Control: `upload-artifact` found 2 hits in release.yml.
- Frame spec: AR-9 (line text "a refusal names the expectation and a door"), AR-27/AR-28 ("an unknown never passes") exist. AR-1 is the record-language rows.

## Trail

Read: the draft r2 (whole); review t-10540LOQ; factory_build.py (whole); install_smoke.py (whole); release.yml (whole); factory-build.json; root .gitattributes; test_factory_build.py:15-94; test_ratchets.py:545-567; ci.yml:52-72; arm.py:559-570, 751-796, 853-860; test_score.py FAKE/world greps; main.go:96-102; COORDINATOR Measuring runs.
Commands: `git log`, `wc -c` (39735); `rg` change check (4 hits) and control; `git ls-files --eol -- factory | ... uniq -c` -> 24 `attr/`, 173 `attr/text`, 4 `i/none`; scratch repo `scratchpad/t-10547LOQ-1/r` `git check-attr text eol` (output quoted in G5); `curl raw.githubusercontent.com/actions/upload-artifact/v4/action.yml | grep -A5 include-hidden-files` -> `default: 'false'`; `rg include-hidden|hidden .github/ draft` (empty; control 2); `rg spec_from_file_location|SourceFileLoader`; `git rev-parse` HEAD 3321f727, origin/main e0075255, merge-base 325cdd65; `git diff --name-only 8af3e4ca HEAD | grep <spec files>` empty (control: mb..HEAD, 8 hits); `ls measure/free-path/*/card.yaml | wc -l` -> 5.
Needed beyond the manifest: install_smoke.py, release.yml, ci.yml, .gitattributes, test_factory_build.py, factory/cmd/factory/main.go, measure/free-path cards, forge/COORDINATOR.md.
