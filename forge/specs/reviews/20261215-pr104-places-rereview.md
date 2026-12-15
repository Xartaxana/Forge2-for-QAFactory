# Critic t-10309PGG: re-review of diff 5de98f9b..ac7d8567 (builder t-10306PGG fix round 2, places person-only, W-570PGG)

verdict: blocker -- 1 blocking finding (R1, failure_class spec: the F2 lines dictated by the dispatch; the fix is the commit message only, no code round), 2 non-blocking

Per thing:
- factory/tools/knowledge/cli.go (runSet, notTaken): fit -- F1 and F3 fixed; probes 1 and 2 killed.
- factory/tools/knowledge/knowledge_test.go: fit_with_fixes -- F4 and F6 fixed; R2 (non-blocking).
- commit ac7d8567 message (node text): blocker -- R1.

## Fixes F1 to F7

- F1: fixed -- cli.go::runSet, the new `row.placeValue(e.Text)` branch before `row.Source == "person"`. `set accept_target --value md:qa/x` now gives `a place for accept_target (md:<folder>) is set only by the person's authenticated answer, which this version cannot record; set accept_target --value md keeps the default place; work goes on with the default: markdown and preview`. The subject is the place. The prefix, default and absent_means come from the key table columns (PlacePrefix, Default, Absent); there is no key literal. The named move works: TestPlacePrefixRow takes `md`. No text calls accept_target person-only: the person branch is reached only by rows with source person, and accept_target is `any`. knowledge.go::event.validate names work_root and secret_patterns only. The fileDoor text for a stored event says "protected or its value is not allowed". knowledge_test.go::TestDoorTexts asserts the place subject, the md move and the absence of `accept_target is set only by`.
- F2: not fixed in full -- commit ac7d8567 has both lines, but see R1.
- F3: fixed -- cli.go::notTaken(row keyRule, key string). The switch with one case is now an `if`, and the comment no longer speaks of a refused place. The single call site is cli.go::runSet (3 grep hits: decl, call, comment).
- F4: fixed -- knowledge_test.go::TestForgedKnowledgeIsRefused adds the stored `accept_target md:qa/x` row. Probe 3 kills the checkKeys drift that the first review named.
- F5: not verifiable at this gate -- the builder's hand-back was not attached, and the commit does not name the retired spec row R7. Non-blocking (a report line).
- F6: fixed -- knowledge_test.go::TestRetireStaleValue comment ("a live observation can be marked stale") and the TestDoorTexts afile comment (the `--link` row reads it). Both are true of the code.
- F7: fixed -- the commit names AR-9 (F1 was its breach) and AR-3 (absent_means kept). No other invariant is touched: the diff changes one refusal text, one signature and tests.

## Findings

R1 (blocks merge; failure_class spec: the dispatch place3 dictated these lines verbatim). This is the F2 residual. factory/RULES.md, Universality across projects, sets the form of the `free agent:` line: "would the factory do this worse than a free agent with the same rights and tools -- a yes is not accepted -- and what the node gives an agent outside a flow". The commit's line is `free agent: yes for form and length, no for place: ...`. That defect has three parts:
(a) the literal answer is the refused `yes`. It also contradicts card C3-5 in part3 on the session branch, `free agent: no -- the performer writes as a free agent would, in the project's form and place ...`. The node changes neither form nor length.
(b) the outside-a-flow half is missing. `knowledge set` is itself the free-request door (runSet refuses any `--by` other than session), so the node owes one clause: on a free request the same refusal prints and the work goes on with the default place.
(c) `project differs:` names "only the person moves a place (W-570PGG)" as the road. In this version that road has no writer: the refusal itself says "which this version cannot record", and worklist L-450PGG (state open, grepped) is the executor of the person-answer writer. The line does not name it. "The document may name the project's folder" is a road no factory text or code carries: a grep of factory/ for `project's folder` and `name the project` (`grep -rni`) gives 0 hits; the control `project's form` in the same shape gives 3. The road that exists is a `knowledge add` note.
Smallest fix: rewrite the two lines in the squash/merge message, or amend ac7d8567 before the push. Code stays unchanged. Proposed text: `free agent: no -- form and length unchanged; place: a free agent might write into the project's folder, the factory writes to its default place by the owner's word W-570PGG (carrier owner-words.yaml); on a free request knowledge set prints the same refusal and the default` and `project differs: the project keeps its documents elsewhere -> the factory writes to its default place and prints it; the session may record the project's folder as a note with knowledge add; the person's answer moves the place once L-450PGG lands the writer (W-570PGG)`. The wording is the Lead's.

R2 (non-blocking, test). knowledge_test.go::TestScopedValues, the place loop: the old assertion held `work goes on with the default: `; the new one keeps only `cannot record; `. No other row asserts that clause for a table person key: a grep of `work goes on with the default` in the test file gives one hit, the work_root row (validate path). A mutant that rewords the person branch's clause at cli.go::runSet (the `row.Source == "person"` return) now survives by trace. Smallest fix: add `strings.Contains(err.Error(), "; work goes on with the default: ")` to that condition. Both the place text and the person text carry it.

R3 (non-blocking, VARIETY of the data). keys.go::valid does not refuse a row whose default is itself in its place form. Input: a row `{"key":"k","default":"md:docs","place_prefix":"md:",...}`. Output: the refusal names `set k --value md:docs keeps the default place`, which runSet refuses too, so the door does not work (AR-9). No such row exists today; accept_target's default is `md`. Smallest fix: in valid, `|| r.placeValue(r.Default)` makes it a package defect, next to the existing `r.Default == ""` check.

## Standing questions

- tests (Q5): fit_with_fixes (R2). 3 probes, 3 killed, with the control green each time (the runner refuses a red control). Every new row has a door (Run set, Context, Prefix). No duplicate: the forged accept_target row is the only stored place-prefix row. R7 is retired, see F5.
- duplication and consistency: none found. Grep: `personOnly(` gives 1 definition and 3 calls; the new text reuses it; `HasPrefix` on PlacePrefix stays at keys.go::placeValue alone; `notTaken` is called once. No tokenizer, path resolver or second refusal builder was added. The `work goes on with the default: %s` tail is shared by two Errorf calls in one function. That is one road, not a clone (the clone check gives 0 findings by the Lead's DoD facts).
- code quality: none found. runSet spans cli.go lines 229-266 (38 lines, measured by awk), with a flat else-if chain of depth 1. No dead parameter is left, and no comment lies.
- one road: fit. The text is built from table columns. A grep of `"accept_target"|"docs_place"|"evidence_place"` over non-test .go gives 0 hits (control `"ticket_prefix"`: 2). The exclusion that stays, no person road for a place until L-450PGG, has W-570PGG as carrier and L-450PGG as executor (state open).
- factory node: blocker, R1.
- VARIETY: no stage stops. An unknown key is still stored as a note. A place value is refused with a working move and the default is printed. A non-prefix value (`MD:qa`) is a plain value, unchanged. R3 is the data-side gap.
- architecture: AR-9 and AR-3 are named and walked. The producer is runSet and the reader is checkKeys, both through permits. Probe 1 is the positive control on runSet and probe 3 on checkKeys.
- ratchets/CI: not read. ac7d8567 is not pushed, so no CI run exists. The DoD tails are the Lead's stated facts and were not attached verbatim.
- hygiene: `git ls-files --eol` prints `i/lf w/lf attr/text eol=lf` for cli.go; the diff has 0 CR.
- class completeness: I walked every refusal text that knowledge set returns for a key the session may set. That covers valid() errors, the writer check, the place text (accept_target, accept_target.x md:docs, `md:`), notTaken in both forms, the person text (source person rows only), event.validate (work_root, secret_patterns) and the stored-event fileDoor. None calls a session key person-only. Residual: R3.

probe: 1 cli.go runSet, place subject `personOnly("a place for "+row.Key+" ("+row.PlacePrefix+"<folder>)")` -> `personOnly(row.Key)`, test TestDoorTexts: killed (control green; `set accept_target md:qa/x: accept_target is set only by ...`)
probe: 2 cli.go runSet, move `row.Key, row.Default, row.Absent)` -> `row.Key, row.Absent, row.Absent)`, test TestDoorTexts: killed (control green; `set accept_target --value markdown and preview keeps the default place`)
probe: 3 keys.go checkKeys, `!row.permits(ev.Key, ev.Value)` -> `!row.permits(ev.Key, strings.TrimPrefix(ev.Value, row.PlacePrefix))`, test TestForgedKnowledgeIsRefused: killed (control green; `knowledge_test.go:178: context accepted {... "accept_target","value":"md:qa/x" ...}`)

## Trail

- Read: the first review (F1-F7); `git diff 5de98f9b ac7d8567` (2 files, +17/-10); the commit message; place3.head; cli.go lines 217-266; keys.go::placeValue, permits, checkKeys; knowledge.go::personOnly, event.validate; knowledge_test.go::TestForgedKnowledgeIsRefused, TestPlacePrefixRow, TestDoorTexts; knowledge-keys.yaml rows accept_target, docs_place, evidence_place; factory/RULES.md Universality (session branch, W-570PGG exception); owner-words W-568PGG, W-570PGG; worklist L-450PGG (state open); part3 C3-5 free agent line.
- Run: `go test -count=1 ./tools/knowledge/` in /home/user/wt/t-10306PGG/factory gave `ok factory/tools/knowledge 0.061s`. `git status --porcelain` was empty, HEAD ac7d8567.
- Probes: `python -B forge/tools/mutate_once.py --root /tmp/claude-0/s/994208489731/scratchpad/t-10309PGG-1 ...`, run in a clone at ac7d8567 that was clean before and after (`git status --porcelain` empty). The review tree was not touched.
- Not attached: the builder's hand-back (F5), the DoD tails.
