# PR 101 piece 2 fix round: critic verdict (t-10292PGG)

Review tree /home/user/wt/review-p2 at 784511c8, base c0ebcae9. Node diffs: B c7702645, C 5018246d, D 3ac270fa+f979e4a3, E e6e04886.
Severity key: every fix lands in this round, before PR 101 merges; `blocks node: no` = the diff may stay on the piece 2 branch meanwhile.

## Verdict lines

- node B (journal, local): fit_with_fixes -- the device-name refusal points to a door that does not work (B1); whitespace-only `--about` still makes a no-op event (B2)
- node C (install, paths): fit_with_fixes -- `paths.Rel` is wrong at a volume root (C1); readWitness is still on json.Unmarshal (C2); the verify door (C3); a second marker constant (C4)
- node D (host_adapter): fit_with_fixes -- refusals with no door (D1); a comment that is not true and an unread `at` field (D2); a receipt row of TestHostileOutputCannotLeak that tests nothing (D3)
- node E (knowledge, secret_rows, knowledge-keys.yaml): fit_with_fixes -- the refusal for a known key names neither key nor seq (E1); localPlace keeps a third copy of the component rule (E2); a path comparison and a marker literal outside paths (E3); the percentRef comment (E4)
- g1 F1: fit -- fixed in install/tree.go::treeEntry, copyDigest, row TestExecBitOutsideDigest
- g1 F2: fit -- fixed in install/swap.go::checkStories, the door row walks aside/install/back
- g1 F3: fit_with_fixes -- fixed in install/state.go::digestAt; C3
- g1 F5: fit_with_fixes -- fixed in host_adapter/adapter.go::Run (probe 3 killed); D1
- g1 F6: fit -- fixed in local/store.go::Store.Locked (the lock path and the act), row TestBusyNamesLockAndAct
- g1 F7: fit_with_fixes -- fixed in secret_rows.go::extensions, rule.isRef, decode.go::percentRef (probe 2 killed); E4; the aws-secret-name row is not fixed, and leaving it is right (see Residuals)
- g1 F10: fit -- fixed in paths/paths.go::markerAt, row TestIrregularMarkerRefused (FIFO)
- g1 F12: fit_with_fixes -- fixed in install.go::within, samePath and state.go::Verify through paths.Rel and paths.Canon; C1; the host_adapter site is a residual (D4)
- g1 F13: fit_with_fixes -- fixed in adapter_test.go (profiles in s.Package, f979e4a3); D3
- g1 F14: fit -- rows for Factory/x (local), the exec bit (install) and the 256/257-byte session id (adapter_test.go::TestBindingAndSessionIntegrity)
- g1 F15: fit_with_fixes -- fixed in adapter.go::probe/receipt/list/load/register and secret_rows.go::LoadWithPatterns; D2; sibling C2
- g2 3: fit -- fixed in journal/journal.go::launch through local.LaunchField, row TestRefileLaunchFields
- g2 5: fit -- fixed in knowledge/keys.go::keyRule.PlacePrefix/permits, cli.go::defaults, and the knowledge-keys.yaml row
- g2 6: fit_with_fixes -- fixed in keys.go::checkKeys, knowledge.go::live/ContextWithIDs; E1
- g2 8: fit_with_fixes -- fixed in journal/tickets.go::validTicket through local.Component; B1
- g2 11: fit_with_fixes -- fixed in journal/commands.go::refile; B2
- g3 Store.Locked seam: fit -- fixed in local/store.go::Store.Locked; journal.go:191 still matches it with errors.Is, so wrapping ErrBusy is safe
- tests (Q5): fit_with_fixes -- 2 of 3 probes killed; probe 1 survived its own row and is killed by an older row (traced); D3 is a test row that checks nothing; the probe_state row pins a refusal with no door (D1)
- one road: fit -- place_prefix moves a key-name branch into a data row; the component rule and the resolver each have one home, except E2/E3/C4
- factory node (project differs / free agent): fit -- each fix removes a false refusal or a silent wrong result; project forms stay data
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- C4, E2, E3; grep: `HasSuffix(.*"\.")`, `"\.light-factory"`, `json\.Unmarshal(`, `filepath\.Rel(` over factory/
- CODE QUALITY: fit_with_fixes -- D2 and E4 are comments that are not true; no new function is over 60 lines or over 3 nesting levels (isRef 20, rel 16, markerAt 20)
- VARIETY: fit -- a receipt with points/channels/bindings is now refused as unknown fields; no released producer wrote it, and cmd prepare wraps Checked with a door (cmd/factory/project.go:82); host_adapter's own texts lack it (D1)
- architecture: fit_with_fixes -- AR-9 (a refusal names its door) is touched by every node and AR-15 (one secret table) by E; no commit names an AR-n (non-blocking: name them in the merge note)

class completeness: walked the component rule, the path resolver, DecodeJSON, refusal doors and fixture-to-reader places across journal, local, install, paths, host_adapter, knowledge, secret_rows and cmd. Leftovers carry an executor: E2, E3 (node E), C2, C4 (node C), D4 (proposed node), and cmd/factory/project.go:59 (`filepath.Clean(approved) != root.Project`, a path comparison outside paths.Rel) for node A.

## Findings

B1. factory/tools/journal/tickets.go:33, local/store.go:67-77. Input `validTicket("CON")` gives "...is a device name; end it with a letter or digit". CON already ends with a letter, so following the door does nothing. `con.txt` gets the same answer. local.Component's list also differs from Go's isReservedName (internal/filepathlite/path_windows.go): it misses `COM¹²³`/`LPT¹²³` and the trailing spaces before an extension (`CON .x` is accepted). Windows IsLocal catches them only for store paths, not for a ticket recorded on Linux. Severity: low; blocks node: no. Smallest fix: give each cause its own act ("rename it, e.g. CON-1"), trim trailing spaces from the stem, and add the three superscripts.

B2. journal/commands.go:30. Input `refile --about "   "` gives nil (witness) and appends the same kind of no-op event that g2 finding 11 removed for "". Severity: low; blocks node: no. Smallest fix: `strings.TrimSpace(about) == ""`, plus a row.

C1. paths/paths.go:85-108 (rel, segments). Input `rel("/", "/a", false)` gives `"", false`; filepath.Rel gives "a" (witness). `C:\` behaves the same way: the trailing empty segment never matches. No piece 2 caller passes a volume root, but this is the one resolver (C4-15): a later caller with project root `D:\` would see every page as outside. The bool also folds an Abs error into "outside", which is the fail-open side for the refusal at install.go:104. Unreachable today (both arguments come from Canon). Severity: medium; blocks node: no. Smallest fix: drop the trailing "/" before the split, and either take only absolute paths or return an error; add a row with root "/".

C2. install/state.go:112 readWitness still reads the installation receipt with json.Unmarshal. This is the class of F15 inside C's owns. Severity: low; blocks node: no. Smallest fix: `local.DecodeJSON(b, &w)` (install already reaches local through knowledge).

C3. install/state.go:102. In Verify (state.go:178), "move .light-factory/factory aside and rerun" does not say what to rerun; its neighbours say "rerun the approved install". Severity: low; blocks node: no. Smallest fix: "...aside and rerun the approved install".

C4. install/install.go:20 `marker = ".light-factory"` duplicates paths.Marker; the new F2/F3 doors use the copy. Severity: low; blocks node: no. Smallest fix: `marker = paths.Marker`.

D1. host_adapter/adapter.go:245-248, 97, 251. After F5, `probe_state` in a fresh project returns the raw "open host-probe.json: no such file or directory" (pinned at adapter_test.go:122); "invalid probe receipt" names no act, though `probe --profile <id>` is the door (profileArg skips selected). Severity: medium; blocks node: no. Smallest fix: on ErrNotExist return "no probe receipt; run probe --profile <id>", append the same act to both "invalid probe receipt" texts, and change the test expectation.

D2. adapter.go:42-49. The comment "nothing a reader ignores" is not true: `At` (adapter.go:47) is written by probe and read nowhere (grep `\bAt\b` gives only the declaration and the write; control `SHA256` gives 3 hits). The dispatch asked for profile, sha and marker. PackageDigest and Synthetic are read by Checked, so they may stay. Severity: low; blocks node: no. Smallest fix: drop `At`, or name the reader that needs it.

D3. adapter_test.go:286. The hostile receipt still carries harness_version, registration and points, so strict decode refuses it before any field is used: the receipt leg of TestHostileOutputCannotLeak tests nothing (traced: a mutant printing r.Marker would survive). Severity: low; blocks node: no. Smallest fix: cut the three fields from the fixture so that decode succeeds and the leak legs run.

D4 (residual, proposed node). adapter.go:378 `filepath.Rel(s.Project, s.Package)`: paths.Rel is inside-only, register may need "../pkg", so a swap changes behaviour; leaving it is right only as a node. Proposed node P2-REL: owner the Lead (opens it), executor the D builder; it decides whether paths.Rel gets an outside form or register refuses a package outside the project.

E1. knowledge/keys.go:167. A set event with a known key and a value not permitted (the test's own `access_scope` row) still gives "invalid or protected knowledge key in knowledge.yaml": no key, seq or door, whole file unusable, the neighbour of g2 finding 6 in the same function. Severity: medium; blocks node: no. Smallest fix: `fmt.Errorf("knowledge.yaml set event %d: key %s is protected or its value is not allowed; fix or remove the event", ev.Seq, inline(ev.Key))`.

E2. knowledge/keys.go:89-98 localPlace keeps its own trailing-dot/space rule without device names, a copy of local.Component. This is the knowledge check B left unwalked; leaving it is not right (E's owns; item 5: one rule in one place). Severity: low; blocks node: no. Smallest fix: call `local.Component(part)` for each part other than ".".

E3. knowledge/knowledge.go:59 compares `filepath.Clean(s.Work)` with a joined literal ".light-factory": a path comparison outside paths.Rel (case-sensitive, not canonical) and a marker literal. Severity: low; blocks node: no. Smallest fix: `rel, in := paths.Rel(s.Project, s.Work); in && rel == paths.Marker`.

E4. secret_rows/decode.go:105-107 (read with Read). The comment says "starts with a letter and has 3 more word characters", but the regex is `[A-Za-z_][A-Za-z0-9_]{2,}`, that is 2 more. Severity: low; blocks node: no. Smallest fix: make the comment and the regex agree (3 characters is already enough: a `%XY%` escape has exactly 2).

## Residuals judged

- E aws-secret-name row: right to leave (the non-goal protects secret-patterns.yaml). It belongs to the F8 node, with its owner question. That node can also weigh what F7 accepts: `password: $ecretPassw0rd99` passes unmasked (witness).
- E percent names under four characters: right to leave. Witness: `%AB%`, `%PW%` and `%ABC%` all pass unmasked, as references; only the comment is wrong (E4).
- host_adapter filepath.Rel: see D4.
- B knowledge story-folder check: see E2.
- Rule 2: header lines with trailing text stay masked by table rows (`X-Api-Key: <hex> # prod` gives `X-<secret> # prod`; `Basic <b64> (staging)` gives `<secret>`).

## Probes (forge/tools/mutate_once.py --root /home/user/wt/review-p2; tree clean before and after each)

1. local/store.go ordinaryPath, first loop over the last part only, TestBusyNamesLockAndAct: control PASS, `outcome: survived`. Traced, not run: the "loose./x" row (store_test.go:53, TestBoundaries) kills it. Not a finding.
2. secret_rows.go rule 2, alternative A without the scheme word, TestRedact: `outcome: killed` (authorization, encoded_header).
3. adapter.go Run back to the generic line, TestBadArgumentsAndProfiles: `outcome: killed` (register --print gives "no active profile").

## Spot-checks

- ErrBusy: errors.Is at journal.go:191 is the only reader.
- adapter.go:375 json.Unmarshal of `pages["common"]` runs after DecodeJSON has checked duplicate keys over the whole document (json.go:24-27). Accepted.
- The combined CI-class run is the Lead's report; I did not re-run it.

## Trail

Read: g1 F1-F15, g2 3/5/6/8/11, g3 Locked lines, the frame spec AR lines, the four dispatch headers; `git diff c0ebcae9 <branch>` for each node; the touched functions in local, journal, install, paths, host_adapter, knowledge and secret_rows (decode.go:104-111 with Read); cmd/factory/project.go:76-90; Go's isReservedName.
Runs (GOTOOLCHAIN=go1.26.12): `go -C factory test -count=1 ./tools/<p>/` for local, journal, paths, install, host_adapter, knowledge, secret_rows: all `ok`. Three mutate_once probes as above. Witness tests via `go test -overlay` (files in scratchpad/t-10292PGG-1) gave the outputs quoted above. `git status --porcelain` stayed empty.
