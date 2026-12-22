# Rulings on the draft forge/specs/20261222-digest-and-selfcheck-out-draft.md (the Architect, 22.12.2026)

The draft of designer t-10771IMT (node G, node S, the rule) returned three forks. All three are technical and are decided by the Architect, until the owner's word (W-691IMT items 1 and 2, decision D-88IMT). The builders follow this file where it differs from the draft.

- GQ1, the old copy after a good install: (a) not kept. Nothing in the factory reads it; to go back the operator installs the older release from her own trusted copy.
- SQ1, a walk of the real factory tree: (a), measured by the Architect on main at 53c67983: `go -C factory run ./cmd/factory rows walk` prints eleven lines "W1 not built: knowledge-keys.yaml: <reader> (<card>)", no other line, and exits 3. Every one of them is a pending reader of the key table, which the knowledge draft (task t-10775IMT, finding 5 of its review) removes. Node S adds the test row "the walk of the real tree has no finding"; while the pending readers stand, the row allows the not-built lines and nothing else.
- RQ1, the sources of the rule's detector: (a) START.md, the craft pages, the data rows and the string literals of other packages, with one allow row for the verb the owner keeps idle.

The draft's contradictions are accepted as it states them: the install receipt stays as the one carrier of the package identity, read and never hashed per command; the built CI row of the page check stays with a Go test command and the unbuilt row of the walk is deleted; the install-time check of the knowledge file is the knowledge draft's.

The order of the nodes on shared files: R1, R2, N3 (the exit check draft), then G, then S; the knowledge nodes follow S (they remove the pending readers the walk still prints).

## Rulings on the plan review (forge/specs/reviews/20261222-t-10771IMT-digest-selfcheck-plan-review.md, critic t-10777IMT)

The review's verdict is blocker on G, S and the rule; every fix is a small edit and none changes the architecture, so no repeat review of the plan follows: the builders build the draft with the lines below, and each node's code diff gets its critic.

Node G:
- G1, taken: in swap.go::lockedInstall the receipt install.json is removed (an absent file is no error) just before the swap. Every failure after that point leaves no receipt, and the store refuses with the install door. Test row 2 gains: a cut after the swap leaves no receipt and the lock folder; a store command is refused; `install --after-cut` restores.
- G2, taken: the hold of swap.go::checkStories runs whenever the receipt's tree is not the digest being installed (no valid receipt included), whatever stands in the folder; a rerun of the same release with its receipt in place is never held. The install reads the receipt for this one comparison through install.Approved. Rows 2 and 5 name both cases.
- G3, decided by the Architect, until the owner's word: the place check stays. W-691IMT item 1 removes the hashing of the package per command; the place check hashes nothing, and without it a release copy run in the project by mistake would write the installed copy's identity into the probe receipt and the records. install.Approved keeps the comparison of the running package's place with the installed copy (state.go::samePath stays for it, about 6 lines) and its refusal "run the installed factory copy". The draft's ladder step L0 is read with this change.
- G4, taken: a tree that is not lowercase hex is refused by install.Approved; a parameter of row 2.
- G5, taken: row 2 gains an empty file, `{}`, a null tree, a number as the tree and a doubled key; each refusal names the install door.
- G6, taken: the message of a failed recovery names both doors: move the old copy back by hand, or reinstall from the release copy with `--after-cut`, which deletes it.
- G7, taken: project.go::approvedStore leaves, its caller calls openStore; in measure/tools/arm.py the pop of FACTORY_MODE that the new ENV_KEEP makes redundant leaves, and row 8 states that the free arm's dropped list now names FACTORY_MODE.

Node S:
- S1, taken: the DoD Grep for the moved function names runs over factory/tools/pages_check and factory/tools/rows only.
- S2, taken: the due line of a gate rule is a plain function `dueLine(r pagescheck.GateRule, required []string)` in walk_check_test.go.
- S3, taken: the node owns every row of forge/mechanisms.json that names the walk verb or its pilot job (eight matching lines counted on main); each is re-worded to "the W1 walk runs in go-test".
- S4, taken: `FreeForms` moves into the test file with the walk; the not-built list is held by a test type, so no name stays in a non-test file with only tests to read it.
- S5, taken; this replaces the draft's contradiction 3 and its item 5: the CI row `pages` and the mechanism row `ci:pages` are retired by the commit line `retire-job: pages -- TestShippedIndex runs in go-test and go-windows`; the page index test stays in those two jobs.
- S6, taken: the node names AR-22 of the frame spec, with go-test as its carrier.
- Added by the Architect, the same class as the verbs (a check of the factory's own package described inside shipped data): the gate row W1 of factory/data/gate-rules.yaml and the pair `{"ci", "rows_walk"}` of pages_check/due.go::gatePairs leave with the verb, with the test rows that pin them. The builder first lists their readers by Grep; a reader outside the walk and the table's own validation stops this item and is reported.

The rule and its detector:
- R1, taken: the sentence names its one standing exception: "the story flow's route loading, which also checks the host profiles and the secret table, stays by W-691IMT item 3 until trial operation".
- R2, taken: the detector counts a verb as named only where the text holds `factory <verb>` followed by a word of that verb's usage, or the usage is one word; it reuses the usage map of TestNamedVerbsAreShipped.
- R3, taken: the tool line of the sentence reads "(tool: `TestShippedVerbsAreNamed`, verbs only; a flag or a step of a request: review)".
- R4, taken: one helper reads the sources for both directions of the verb test.

The SQ1 row (the walk of the real tree has no finding) stands as ruled above.

## Rulings on the code review of node S (the Lead, 22.12.2026; review forge/specs/reviews/20261222-t-10788IMT-s-code-review.md, critic t-10789IMT, fit_with_fixes; reviewed head c7e815f1)

- Findings 1, 2, 3, 6, 7, 8, 9, 10: taken as the review words them. Finding 2 changes ruling R2: a verb whose usage is one word counts as named only where no other word of a command follows it in the text.
- Finding 4: taken by the Lead at the merge, in forge/mechanisms.json.
- Finding 5: both corrections taken. The call of rows.TiedPagesProblem in free/run.go leaves with its test TestStartRefusesATestPageOutsideTheIndex; as free/run_test.go is held by node N3 tonight, the builder of node K1 does it, with the comment of free/run.go near line 220 (finding 7).
- The two work-list records of finding 7 are closed by the Lead at the merge.
