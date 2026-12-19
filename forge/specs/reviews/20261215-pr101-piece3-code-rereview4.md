# PR 101 piece 3, re-review 4 (round 4 diff: aeb N2, rereview3 R1)

task: t-10330PGG, critic. Tree /home/user/wt/piece3-int at ab092319; diff `git diff 3d72ea63 ab092319 -- factory/tools/local factory/tools/host_adapter factory/tools/rows`.

## Verdict

overall: fit_with_fixes -- 0 blocking, 1 fix before merge (T1), 1 low (F2).
aeb N2 (local.PackageBytes): fit -- package_data.go::PackageBytes holds the Lstat, absent, regular-file and ReadFile steps. PackageData and adapter.go::readHost both call it.
refusal and error classes kept: fit -- PackageData: absent gives (false, nil), and the Lstat, non-regular, ReadFile and decode errors keep their old `name: ...` text. readHost: absent still satisfies errors.Is(os.ErrNotExist), so load still returns notShipped. Non-regular and other read errors still become PackageDefect. Only the text changes, see F2.
rereview3 R1: fit -- assignments.go:76 now says "launch_at on a staged row", word for word as prescribed. The test row at rows_test.go:82 asserts that phrase. No other reader has the old text (grep in Trail).
tests: fit_with_fixes (T1) -- the new rows kill mutants, but rows that already existed kill them too.
DUPLICATION AND CONSISTENCY: fit -- N2's duplicate is gone. The remaining sibling sites are ruled below.
CODE QUALITY: fit -- PackageBytes is 19 lines, has one nesting level and no dead branch. The guard at adapter.go:144 is reached (traced in Spot-checks).
one road / VARIETY / factory node: fit -- no language, stage or project literal was added, and no value has a new default.
architecture: fit -- this is a reader refactor. No producer or reader of an AR invariant moves. The two callers keep their contracts.
class completeness: surface "a confined Lstat + regular + ReadFile read of a root file". Walked: every `Lstat(` under factory/tools (18 production hits), install/tree.go::fileDigest (Open+Stat) and install/state.go::readWitness.
probe: 3 runs, 3 invalid, cap reached. Kills are established by trace, not by a probe (Trail).

## Findings

T1. Fix before merge, not blocking. package_data_test.go::TestPackageBytes, lines 54-81, repeats the existing rows. PackageData now calls PackageBytes, so TestPackageData already covers the same three cases at the same door: link.json (link), dir.json (directory) and absent.json (absent) (package_data_test.go:44-49). Trace for the regular-file mutant (`!IsRegular` removed): os.Root.ReadFile follows the in-root link `link.json -> ok.json` and decodes `{"a":1}`, which gives found=true, so the row "link.json accepted" fails. The builder's note says only the new link row kills this mutant, which is wrong. The one thing the new test adds is `data == nil` on absent, and no caller reads that: PackageData drops the data, and readHost returns it alongside an error that load acts on first. Also, its link row passes silently when no link can be made, because there is no t.Skip. Fix: cut TestPackageBytes.

F2. Low, not blocking. adapter.go:116-121. The profile refusal now names the file twice. For a link, the text was "data/hosts/x.yaml: cannot be read (expected a regular file)". It is now "data/hosts/x.yaml: cannot be read (data/hosts/x.yaml: expected a regular file)". For an Lstat error the name appears 3 times, because the PathError carries it too. The class is unchanged. Optional fix: in load, use err.Error() without the hostFile prefix.

## Sibling ruling (Lstat-ReadFile pairs in the notes)

RULES "One action, one way" says that a helper wired into some sites but not all is not adopted. Ruling per site:
- pages_check.go::checkFile, lines 273-286: should call PackageBytes. It reads package data in the same three steps, and turns `!found` into its own fail line. No test pins its text ("is not regular" has 0 test hits). Cheap enough for this round. If the Lead keeps the round narrow, it goes into the record below.
- install/state.go::regular and readWitness, lines 76-115: should converge. They do node()+IsRegular+ReadFile+DecodeJSON, which is PackageData's shape. The notes' "ReadFile only" is wrong. But install.json is a work file, so calling it "Package" would be a lying name. Needs a record.
- knowledge.go::CheckWork, lines 80-93: same shape, but it keeps two refusal classes, wholeFile (with the startOver door) and unreadable. PackageBytes returns one untyped error for both, so calling it as it stands would lose the door. Needs a record.
- rows/package.go:93: its Lstat+IsRegular check is now repeated inside CheckProfile→readHost→PackageBytes. Drop the pre-check; the result is the same miss. Record.
- Stay out, because nothing is read: install/tree.go:17 node (admits directories), rows/pages.go:40 resolve and rows/walk_data.go:99 (presence and size checks), rows/package.go:44 (table presence), journal/tickets.go:85 (a directory), install/tree.go::fileDigest (streams through Open).

Proposed node for the Lead to open, with the owner of local/ as executor and the owners of pages_check, install, knowledge and rows as co-signers. Steps: rename PackageBytes to a name that is not tied to the package; export a not-regular sentinel so callers can keep their classes; wire it into checkFile (unless done this round), readWitness and CheckWork; drop the package.go:93 pre-check. Opening the node is the Lead's decision.

## Spot-checks

1. Trace of the readHost guard: with `if false`, data=nil and err=nil, so DecodeJSON gives "expected a JSON object", load gives "not a profile", and the row `probe --profile missing` (adapter_test.go:127), which expects "is not shipped", fails.
2. Hygiene: 0 Cyrillic and 0 CR in the diff and in both commit messages. The touched Go files are ASCII.

## Trail

- Read: notes.md; aeb N2; rereview3 R1; the diff; adapter.go:65-150 and :546; package_data_test.go whole; the sibling sites above; json.go:17-29; RULES (One action, Refusals, Writing factory code).
- `git status --porcelain | wc -l` in the shared tree gave 0. Clone with `--shared` to scratchpad/t-10330PGG-1/tree at ab092319: status 0.
- Control: `go -C factory test -count=1 -run '...' ./tools/local ./tools/host_adapter ./tools/rows` gave PASS for TestPackageData, TestPackageBytes, TestBadArgumentsAndProfiles, TestProfileNotRegular and TestLoadRefusesBrokenStory, and `ok` for all 3 packages.
- P1 and P2: `if !info.Mode().IsRegular() {` -> `if false {` with TestPackageBytes, then with TestPackageData. Both gave `declared and not used: info`, `outcome: invalid`. My mutant left `info` unused.
- P3: `if err == nil && !found {` gave `--old must occur exactly once` (it also occurs at adapter.go:581), `outcome: invalid`.
- Clone status after the probes: 0.
- `grep -rn "repeats kind/stage\|bad kind, stage"` gave 1 hit, assignments.go:76. Positive control: "expected a regular file" gave 2 hits.
