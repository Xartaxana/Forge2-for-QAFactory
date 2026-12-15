# Critic t-10307PGG: diff 58efe38a..5de98f9b (builder t-10306PGG, places are person-only, W-570PGG, W-568PGG)

verdict: blocker -- 2 blocking findings (F1 failure_class spec, F2 failure_class spec), 1 blocking code-quality finding (F3, capability), 4 non-blocking

Per thing:
- factory/data/knowledge-keys.yaml (docs_place, evidence_place rows): fit -- source person, asked_when never, default kept, as W-570PGG says.
- factory/tools/knowledge/keys.go (valid, placeValue, permits, renderValue): fit -- one guard for runSet and the store check; probes 1 and 3.
- factory/tools/knowledge/cli.go (runSet, notTaken): blocker -- F1 (refusal text claims more than the body), F3 (dead parameter).
- factory/tools/knowledge/knowledge.go (ContextWithIDs): fit.
- factory/tools/knowledge/knowledge_test.go: fit_with_fixes -- F1 pins the false text, F4, F5, F6.
- node t-10306PGG and its amendment: blocker -- F2 (no `project differs:` / `free agent:` answers).

## Findings

F1 (blocks merge; failure_class spec: the Lead amendment asked for "the same person text as docs_place"). cli.go:248-249: `set accept_target --value md:qa/x` returns `accept_target is set only by the person's authenticated answer, which this version cannot record; work goes on with the default: markdown and preview`. But the session may set accept_target: `md` and `pdf:docs` are accepted (TestPlacePrefixRow, TestScopedValues). So the text tells the session that a key it may set is person-only. That is the F1 class of t-10299PGG again, which spec Q1(b) names as the defect to avoid. The same test now asserts both sides of it: knowledge_test.go:509 says "a key the session may set is never called person-only", and the new loop at :524-533 asserts `accept_target is set only by`. Surface: the subject of the personOnly sentence. Neighbours walked: docs_place, docs_place.x and evidence_place (true, Source person); accept_target.x with md:docs (same false subject); `md:` empty (same); stale and get (no person text). Smallest fix, in cli.go runSet: split the branch. `row.Source == "person"` keeps `personOnly(row.Key)`. `row.placeValue(e.Text)` gets `personOnly(row.Key+" "+row.PlacePrefix+"<folder>")`, which renders `accept_target md:<folder> is set only by ...`. Optionally add the working move `set accept_target --value <value>` too. In the test loop at :524, accept_target then expects that prefix.

F2 (blocks merge; failure_class spec). The node changes where a project's documents land, which is a form under RULES "Universality across projects". The node text (place.head and place-amend.txt) and the commit carry no `project differs:` and no `free agent:` line. The only answers in reach are stale. Spec 20261215-pr101-piece2-runset-doors section 1 still says "the pors text now says so next to the in-project move". Card C3-5 in spec part3, on the session branch, still says "Place -> docs_place: a folder found inside the granted roots a project place" and "free agent: no -- the performer writes ... in the project's form and place". Under W-570PGG a free agent with the same rights would write where the project keeps its docs. The factory now writes to `<story>/docs/` and leaves the person no road in this version (personOnly: "which this version cannot record"; writer L-450PGG, state open). That answer is allowed only as exit 3 of one road: the owner's word, quoted with its carrier. Smallest fix (the Lead's spec rows): add `project differs:` to the node. It names the road: the default is printed, the project's own place can go in as a note with `knowledge add`, the person's answer comes when L-450PGG lands. Also add `free agent:` naming W-570PGG with its carrier. Then correct the C3-5 lines.

F3 (blocks merge, code quality). cli.go:222-227: `notTaken`'s `value` parameter is never read, which is a dead parameter left over from the removed PlacePrefix case. The `switch` now has one case. The comment at :219-221 still speaks of "a refused place". Fix: drop `value` (at :222 and the call at :252), make the switch an `if`, and trim the comment.

F4 (non-blocking, test). Probe 3 (placeValue returns false) survived against TestForgedKnowledgeIsRefused. No forged row holds a stored `accept_target` `md:` event, which is the amendment's store-check edge. The package still kills this mutant through TestPlacePrefixRow (probe 1 has the same effect). But a drift that touches only checkKeys, for example `permits(ev.Key, strings.TrimPrefix(ev.Value, row.PlacePrefix))`, has no row. Fix: one line in knowledge_test.go:160-162, `{"kind":"set","seq":1,"key":"accept_target","value":"md:qa/x","source":"found:x","by":"session"}`.

F5 (non-blocking, test report). knowledge_test.go:518: row R7 changed from `accept_target.x md:docs` to `accept_target.x docs`. The reason is that the md: value now gets the person text before the field text, so spec R7 ("field named before the place") is retired. The builder's hand-back does not name this. With F1's fix the text for `accept_target.x md:docs` becomes true. Name the change in the hand-back.

F6 (non-blocking, lying comments). knowledge_test.go:278, TestRetireStaleValue: "an unusable observation can still be marked stale". The test no longer has an unusable observation; that behaviour is removed (see the edge answer below). knowledge_test.go:510: "afile ... a place through it is not a folder (H1)". No place row depends on afile any more; it is still used by `--link afile` at :541. Reword both comments.

F7 (non-blocking). The commit names no AR-n. The diff touches AR-9 (a refusal's door is usable; F1 is its breach) and AR-3 (the person text names absent_means, which is kept). The frame spec asks the commit to name them.

## Edges

- W-570PGG, a session set of docs_place or evidence_place: refused with the person text whatever the value, inside or outside the project. Run: TestScopedValues and TestDoorTexts rows ../external, qa/reports, qa/proof, afile/sub, docs_place.x. The work goes on with the default. accept_target md:<folder> is refused, but with a false subject (F1). `md` alone is still taken (TestScopedValues and TestPlacePrefixRow at control, green).
- A stored session event: refused by keys.go checkKeys -> permits -> fileDoor, with this text: `knowledge.yaml event N: key docs_place is protected or its value is not allowed; move knowledge.yaml aside to start it empty, then record what you need again with factory knowledge add|set`. That door names a working move: the file is set aside and each event is re-recorded. Every table person key already takes this route. The knowledge.go `validate` personOnly branch is a key-name list for non-table keys (work_root, secret_patterns). Adding docs_place there would be a second road. The builder's route is the right one. No migration is owed: `git show origin/main:factory/data/knowledge-keys.yaml` prints `does not exist in 'origin/main'`, so piece 2 was never released.
- A person_outside_roots row is a package defect: valid() at keys.go:66-71. TestRetiredSourceIsPackageDefect kills that mutant by trace: with the mutant, loadRules reaches the ticket_prefix check, the message changes, and the test fails.
- Removed code: localPlace, projectPlace, valueClause, placeRule, the renderValue `s` parameter and permits' placeOK. All are unexported. A Grep over factory/ finds no caller left (positive control: placeValue and personOnly give 8 hits). No case that exists today is lost. The in-project place check served only places a session could store, and none can be stored now.
- get of an unset docs_place prints `default: <story>/docs/ (absent_means: default, printed)` (TestScopedValues). applicable prints no default for any unset key, before and after this diff, because ContextWithIDs walks live entries only. The edge's premise holds for get, not for applicable. This is not a regression of the diff.
- The unavailable state is really gone. Every live keyed entry passed checkKeys' permits. permits no longer has a value-dependent true branch, and every place value is refused. So valueClause's `unavailable:` could not fire. Seam: when L-450PGG lands a person writer, a stored place can stop resolving again, and that node must give its reader a check (part8 says through the resolver's `Abs`).
- The builder's RULES.md pass: "Continuity: no person_outside_roots, placeRule, localPlace, projectPlace left in factory/" is verified. 2 hits remain, both in the new test, which is intended. "Minimal code net -50" is consistent with the stat (+70/-100, tests included). "placeValue the only place-form check" is verified: a Grep for HasPrefix on PlacePrefix gives the one site. "Universality: defaults kept" misses the contradiction in residual N1. "Refusals and doors" misses F1.

## Standing questions

- tests (Q5): fit_with_fixes. 3 probes, 2 killed and 1 survived (F4). Each row has a door. There is no duplicate: "invalid or duplicate key row" has no other test row. The red-before of TestRetiredSourceIsPackageDefect holds by trace. The rewritten TestRetireUnavailablePlace behaviour is removed by the owner's word (edge above).
- duplication and consistency: none found. Grep: HasPrefix(.*PlacePrefix, `is set only by the person` gives 1 code literal (knowledge.go:117), personOnly, the tokenizer (`inline`), the refusal builders (fileDoor, notTaken), and no path resolver touched. The diff merges two prefix sites into one (placeValue).
- code quality: F3 (cli.go:219-227). No function over 60 lines or 3 nesting levels was added.
- one road: fit. The rule rides the data columns `source_must_be` and `place_prefix`. Grep `"docs_place"|"evidence_place"|"accept_target"` over non-test .go gives 0 (control `"ticket_prefix"` gives 2). The exclusion that stays is a place left without a person road until L-450PGG. Its carrier is W-570PGG, and its executor is L-450PGG (open).
- factory node: blocker, F2.
- VARIETY: no stage stops. A value outside the place form (`MD:qa`, ` md:qa`) is taken as a plain session value, the same as before (case-sensitive HasPrefix). Seam for the future docs_build reader of accept_target: it must take the place form only through placeValue, or the person rule leaks.
- architecture: producer runSet and reader checkKeys share permits. Probe 1 is the positive control on both. AR naming: F7.
- ratchets/CI: no row raised. The CI for 5de98f9b cannot be read because the commit is not pushed (PR 104 head is 58efe38a, measured by `gh api repos/.../pulls/104`).
- hygiene: LF kept (`git ls-files --eol`), no CR in the diff.
- class completeness: walked every person row (14, one branch), the place keys (docs_place, evidence_place, accept_target md:; no other key is a place), every set, stale and get text for a person key, and the store check. Residuals are proposed as nodes below.

## Residuals (proposed nodes, the Lead opens them)

- N1, owner Lead (executor of W-568PGG/W-570PGG; `executed_in` is empty). factory/RULES.md "Universality across projects" ("the place a result lands ... A form the project already keeps, found by the performer, is its way and is followed without a question") and "Delivery and reporting" ("the project's bug form and place when the project keeps one (found by the performer ...)") contradict W-570PGG for places. Amend them, or ask the owner whether W-568's "every project and task document" covers bug places.
- N2, owner Lead (spec rows): spec 20261215-pr101-piece2-runset-doors still holds text S, N2, PLACE_RULE, R2-R5, R8-R10, Q1, Q2 and the section 1 frame and variety. Card C3-5 in part3 still holds the place lines (F2).
- N3, owner: the builder of the stand `lease_place` field (spec part8, "source_must_be: person, as docs_place"). The table's source is per row, and stand is `any`, so a person-only field needs a column (the builder's own snag names the same gap for the prefix).

probe: 1 keys.go permits, guard `if r.placeValue(value) { return false }` dropped, test TestPlacePrefixRow: killed (control green; `accept_target "md:docs": ok=false err=<nil>`)
probe: 2 cli.go runSet, `|| row.placeValue(e.Text)` dropped, test TestDoorTexts: killed (control green; `set accept_target md:qa/x: accept_target is not a field or value ...`)
probe: 3 keys.go placeValue returns `false`, test TestForgedKnowledgeIsRefused: survived (control green) -> F4

## Trail

- Read: the diff (5 files); keys.go 1-225; cli.go 190-265; knowledge.go 60-230 and 380-430; knowledge_test.go 155-305, 385-400, 500-605; knowledge-keys.yaml (27 rows printed); factory/RULES.md 1-102; owner words W-568PGG and W-570PGG; place.head; place-amend.txt; spec runset-doors sections 1, 2 and 9; part3 lines citing W-570PGG and the C3-5 answers; part8 lease_place; worklist L-450PGG (state open).
- Run: `go test -count=1 ./tools/knowledge/` in /home/user/wt/t-10306PGG/factory gave `ok factory/tools/knowledge 0.058s`. The review tree was clean before and after.
- Probes: `python -B forge/tools/mutate_once.py --root <clone> ...` in /tmp/claude-0/s/994208489731/scratchpad/t-10307PGG-1, a clone of w/t-10306PGG at 5de98f9b, clean (`git status --porcelain` empty before and after). The review tree was not touched.
- Not attached: the builder's DoD tails (go_checks, ci.py jobs). They were not re-run here; that is a request to the Lead.
