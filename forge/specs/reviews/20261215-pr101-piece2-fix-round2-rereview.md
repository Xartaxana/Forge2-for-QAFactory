# PR 101 piece 2, second fix round: critic re-review (t-10295PGG)

Review tree /home/user/wt/review-p2 at b509064c. Fix diffs: B fd499081, C cb532ac0, D 4839d42f, E 4b4fa518. Verdict under re-review: t-10292PGG (20261215-pr101-piece2-fix-round.md). E2, E3, D4 belong to t-10294PGG.
Severity key as in t-10292PGG: every fix lands before PR 101 merges; `blocks node: no` = the diff may stay on the piece 2 branch meanwhile. Blocking findings: 0.

## Verdict lines

- B1: fit -- fixed in local/store.go::Component, device (TrimRight of the stem, the superscript forms) and journal/tickets.go::validTicket; row TestTicketNamesAndRefileEdges
- B2: fit -- fixed in journal/commands.go::refile (TrimSpace); rows "", "   ", "\t"
- C1: fit -- fixed in paths/paths.go::Rel, rel, segments and install/install.go::within, samePath, runInstall, state.go::Verify (fail closed); rows TestRelVolumeRoot, TestRelAbsError (probe 3 killed)
- C2: fit_with_fixes -- fixed in install/state.go::readWitness (local.DecodeJSON); its row checks nothing (F1, probe 2 survived)
- C3: fit -- fixed in install/state.go::digestAt; row TestNonPackagePaths
- C4: fit -- fixed in install/install.go const marker = paths.Marker
- D1: fit_with_fixes -- fixed in host_adapter/adapter.go::errNoReceipt, Checked, state, selected, Status; rows TestBadArgumentsAndProfiles, TestInvalidTrustedProfilesAndReceipt, TestCommands (Status "absent"); F3
- D2: fit -- fixed in adapter.go::receipt, probe (At gone, the time import gone; the comment is now true)
- D3: fit -- fixed in adapter_test.go::TestHostileOutputCannotLeak (receipt decodes, fixture-ok loads, the leak legs run; traced)
- E1: fit -- fixed in knowledge/keys.go::checkKeys; row TestUnknownKeyEventIsSkipped expects seq, key and act
- E4: fit_with_fixes -- not fixed: secret_rows/decode.go::percentRef comment is still not true (F4)
- node B: fit_with_fixes -- F2
- node C: fit_with_fixes -- F1
- node D: fit_with_fixes -- F3
- node E: fit_with_fixes -- F4
- tests (Q5): fit_with_fixes -- 2 of 3 mutant runs valid: 1 killed, 1 survived (F1); one invalid. Every new row sits at a door; no duplicate row; no new file
- one road: fit -- Component stays the one name rule (journal and store read it), Rel the one resolver, DecodeJSON the one record reader; no project or language branch added
- factory node (project differs / free agent): fit -- each fix turns a false or doorless refusal into a working door; nothing a free agent would do better
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3 (two copies of one refusal literal); grep `json\.Unmarshal(` over factory non-test: decode.go:139 (a string unquote, not a record) and adapter.go:381 (accepted in t-10292PGG); `paths\.Rel(` only install.go; `"\.light-factory"` gone from install
- CODE QUALITY: fit -- runInstall 37 lines, device 20 lines at 3 nesting levels, rel 22 lines; no dead branch (Status's ErrNotExist arm is reached by load's wrapped "profile unavailable")
- VARIETY: fit -- host_adapter and the install receipt are new in piece 2 (`git show origin/main:factory/tools/host_adapter/adapter.go` fails: not in main), so no released producer wrote `at` or an extra witness field; an unknown value is refused with a door
- architecture: fit -- AR-9 named by every commit; C also names the one resolver; E names AR-15 (comment only). B's commit has no `axis:` line (the dispatch asked for one): note it in the merge note, not a logic finding

class completeness: walked every caller of local.Component (tickets.go:32, store.go:98), every caller of paths.Rel (install.go:132,137), every json.Unmarshal in install (none left), every receipt reader in host_adapter (selected, Checked, state, Status), the other refusals in checkKeys, and the percent-escape forms around percentRef. Leftovers: the store side of Component (F2, node B); Checked's "invalid local probe receipt" and "local probe receipt unavailable" with no act are already integration items (t-10294PGG, non-goal).

## Findings

F1. factory/tools/install/install_test.go:368-372 (C2 row). The row writes `forged` plus `"extra":1`, but `forged` carries Tree = the digest of the substituted START.md, so after START.md goes back to "release" verify refuses on `w.Tree != digest` whatever the decoder does. Probe 2 (readWitness back to json.Unmarshal) survived; no other install row writes the receipt (grep `put(t, file`). Severity: low; blocks node: no. Smallest fix: build the C2 receipt from the original receipt text read before forging (or set `local.Tree = trust` before marshalling), then add `"extra":1`.

F2. factory/tools/local/store.go:62,65 through store.go:98 (ordinaryPath). The journal wraps Component's text with "the number:", but the store returns it bare. Witness (overlay test): `Write("stories/PROJ-4./record.yaml")` gives "the name ends in . or space; drop it", and `Write("stories/ok/CON.yaml")` gives "...rename it, for example CON-1". Neither names the part, so the act cannot be followed without guessing. Severity: low; blocks node: no. Smallest fix: in ordinaryPath, `return fmt.Errorf("work path part %q: %w", part, err)`.

F3. factory/tools/host_adapter/adapter.go:97 and :257. The same literal `errors.New("invalid probe receipt; run probe --profile <id>")` appears twice, next to the new errNoReceipt var. Severity: low; blocks node: no. Smallest fix: `var errBadReceipt = errors.New(...)` beside errNoReceipt, used at both sites.

F4. factory/tools/secret_rows/decode.go:105-107. The new comment says "a percent escape (%XY%) holds exactly two characters between its percent signs, so no escape can match". That is not true. An escape is `%XY`. A non-ASCII escape (first hex digit A-F) followed by a word character and a later `%` matches. Witness (overlay test): `percentEscape("%A9s%40")` gives `"%A9s%", 5`: the escape is kept as a reference, so `Caf%C3%A9s%40` ("Cafés@") does not decode. The old comment's ASCII scope was the true part. The wrong premise came from t-10292PGG's own smallest fix, which the dispatch copied (failure_class: spec). Severity: low; blocks node: no. Smallest fix: the comment says that an ASCII escape starts with a digit 0-7, so it never matches, and that a non-ASCII escape followed by a word character and `%` is read as a reference (example `%A9s%40`). Whether that decoding gap matters for redaction goes to the F8 node that t-10292PGG already proposed (owner: the Lead opens it; executor: the E builder).

## Spot-checks

- C1 volume root: on Linux `/` gives segments [""], and `/a` gives ["", "a"]. A UNC root `\\s\sh\` trims to `//s/sh`. Abs cleans every non-root trailing separator, so the TrimSuffix affects only roots. TestRelAbsError ran and passed; it did not skip (`go test -v`).
- C1 callers: runInstall and Verify return the Rel error before any refusal or write. They are unreachable today (Canon arguments), and they fail closed.
- B1 against Go's isReservedName: Go also cuts the stem at `:`. badRune (tickets.go:45) and validate (store.go:46) refuse `:`, so the gap cannot be reached. strings.ToUpper folds `ı` to I, so `conın$` is refused where Go accepts it. That is a fail-closed over-refusal and its door works. It is not a finding.
- D1: Status on a fresh store reaches errNoReceipt (TestCommands asserts "absent"). selected still returns "", nil on a missing receipt, and register then gives "no active profile; use --profile <id>".
- D3: the hostile receipt holds only known fields and fixture-ok passes load, so a mutant writing r.Marker to the output fails the leak check (traced, not run: the probe cap was spent).
- E1: inline() is at keys.go:197. ev.Seq is the event's own seq (knowledge.go:121 checks the order).
- The combined run on b509064c (go_checks rows, crap coverage 1929/2173, ci jobs) is the Lead's report. I did not re-derive it.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/review-p2; `git status --porcelain` empty before and after each)

1. install/state.go readWitness, DecodeJSON to json.Unmarshal, TestVerifyRequiresIndependentApproval: control PASS, `outcome: invalid` (the local import became unused).
2. The same mutant with `_ = local.DecodeJSON;` kept: control PASS, `outcome: survived` (F1).
3. paths/paths.go rel, the first segments error returned as nil, TestRelAbsError: control PASS, `outcome: killed` ("Abs error folded false <nil>").

## Trail

Read: t-10292PGG verdict whole; dispatch headers p2B2/p2C2/p2D2/p2E2.head; `git diff X~1 X` for fd499081, cb532ac0, 4839d42f, 4b4fa518; tickets.go:1-60; store.go:40-130; install/state.go:18-50,95-215; install_test.go:185-197,335-373; paths.go Rel/rel/segments; adapter.go:60-100,174-200,246-300; adapter_test.go:45-56,281-300; decode.go:60-135 (Read); local/json.go:15-40; knowledge keys.go:160-170.
Runs (GOTOOLCHAIN=go1.26.12): `go -C factory test -count=1 ./tools/<p>/` for journal, local, install, paths, host_adapter, knowledge, secret_rows: all `ok`. `go test -v -run TestRel ./tools/paths/`: three PASS. There were two overlay witnesses: scratchpad/t-10295PGG-1/witness_test.go (secret_rows) and wb_test.go (local). The three probes are listed above. HEAD stayed b509064c and the tree stayed clean.
