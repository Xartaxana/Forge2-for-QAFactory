# Review t-2123 round 2: card B15 amendment (D-15 on F1-F10) read as a plan

verdict: blocker -- 1 blocking finding (N1), 5 fix before merge (N2-N6); failure_class: capability (N1: a card line states a property of B22's code that the code does not have, and the owns forbid the change it needs)
plan read: `git diff 57e557b..HEAD -- forge/specs/20261126-forge2-light-factory-spec-part6.md` on w/t-2123 (head 91f46d3; card commit 2d84ee3; 1c3d34e and 91f46d3 add refs.json rows only)
probe: none -- a plan gate, no new behaviour in code

F1: fit -- owns lose the topic-file move and the carry-lines clause; CHECK KEYS (9) and the Tests item read one way; `both ways` in the card: 0 hits (control: `moved` 11 hits, same grep)
F2: fit -- D-6 read as written over the 14 ledgers: forge-skills.1.md 4 header lines (23, 79, 168, 204), each followed by the separator, one header text; 0 pipe lines left red; the 13 others one header, 0 red; a repeated header inside a table opens the next table, without a separator it is red: no line to guess
F3: fit_with_fixes -- every one of the 12 ids has one outcome (mapping below); N2 (the FS-48/FS-204 sentence of D-5.1 is false)
F4: fit_with_fixes -- each class of unresolved home has one outcome in the order (1)-(3); N6 (two sections of one file)
F5: fit -- (m3) is green by D-5.2 in both branches: the card branch makes a mixed where whose card proof names a where card; the else branch is `rule` over rule-file homes only; the 8 other `none --` proofs fall in the else branch, as the Architect's answer (2) says
F6: blocker -- the set is `rule_cuts.in_set` over `files` (15 tracked files = the old 17 minus calibration.md and siblings.md; the 4 tracked SKILL.md are all one level deep, so `*/` loses none); the door text matches B22's `ratchet-raise: rule-cuts.json <key> -- <W-n>`; but N1
F7: fit -- K31 now points at K18 and the battery; the cells item is gone, K26-K30
F8: fit -- `.claude/skills/x/SKILL.md::1. Git` in D-5.5 and K28; in_set accepts it under `.claude/skills/*/SKILL.md`
F9: fit as text -- D-5.2, K25 and K33 carry it; its code road is N1
F10: fit_with_fixes -- 31, 75 (26 + 50, 1 overlap) and 758 (756 + 2) are in, with `decomposable`; "another `.md` (0)" turned false under the D-15 set (N2)
BOTH WORLDS: fit_with_fixes -- every measured red maps to a named commit (below), except the owner's `no` and an id (m4) cannot place after her word (N3)
one road (Q12): fit_with_fixes -- one set (`files`), one reader (`walk`), carry.py hard-codes no name; the reader's fence rule is N1
VARIETY: fit -- an unknown config, form, file or home is red or exit 2; the one non-red is D-11's count; no silent default, no hand-off to a person
error direction: fit -- every new rule refuses (exit 2 on a bad `files`, red on a header without separator, a part that cannot be placed stays red); the (m3) else branch to `rule` moves a row toward green on purpose (D-15, not re-opened), named in the hand-back and still bound by the carry check
DUPLICATION AND CONSISTENCY: fixed (F6: one set, one reader); none new found: grep of the card for a second rule-file list or heading regex (`forge/\*\.md`, `\*\*/SKILL`, `#{1,6} +`): 0
CODE QUALITY: none found: a plan, no code
class completeness: walked F1-F10 each; the D-6 contract over all 14 ledgers; the five reds of round 1; every line the fix touched against amends, owns, deps, CHECK KEYS, keys K24-K33, edges, Tests, Readers, BOTH WORLDS and D-5.8; neighbours: B22's kind_of under the new fence rule (N1), deps (N5), the two files outside `files` (N2, N3)

## Findings

N1 (blocks). D-5.1 ONE READER says walk gives kinds "by B22's `kind_of`" and "`heading` and `ids` are given only outside a ``` or ~~~ fence (B22's FENCE_RE toggles it)"; the amends line says rule_cuts' "run's behaviour unchanged" and K33 "`rule_cuts.py` exits as before". forge/tools/rule_cuts.py `kind_of`: the heading test is guarded by `not fence`, the next test `if IDS_RE.match(raw): return "ids"` is not -- today a `carry:`/`rows:` line inside a fence IS read by rule_cuts. Scenario: a builder reuses `kind_of` as the card says; K25's fenced `carry: XX-9` row and K33's "XX-9 absent" go red; the fix needs `kind_of` (or a fence condition in parse), but the owns allow "`walk`, `parse` on it, K33" only. And once fixed, rule_cuts changes behaviour (D-15 answer (1) wants it): a base carry id moved into a fence at head becomes gone (red) -- equal to today only because live fenced carry lines are 0 and test_rule_cuts.py holds no fence (``` 0, ~~~ 0). Fix: D-5.1 says "`kind_of` gains the fence condition for `ids` (D-15 answer (1)); the one behaviour change of rule_cuts.py"; the owns name `kind_of`; the amends line and K33 say "unchanged except a carry:/rows: line inside a fence"; K33 adds "a base carry id on a fenced line at head -> gone, red".

N2 (fix before merge, not blocking). D-5.1 THE TWO FILES: "(FS-48, FS-204 and the 12 `calibration.md` parts among them)" is false: the FS-48 row names `.claude/skills/boot-diet/SKILL.md::How rules for agents are written`, the FS-204 row `.claude/skills/session-retro/SKILL.md::Weekly reduction`; only their carry places include `forge/calibration.md::Calibration carry list`. Measured: 15 where parts name calibration.md (8 `::B9`, 4 `::B1`, 3 bare, one of them the `dropped` FR-101) and 1 names siblings.md (FR-103). Under the D-15 set "another `.md` (0)" in migration (2) is 16. Fix: "15 rows name calibration.md (12 `::B1`/`::B9`, 3 bare) and 1 siblings.md (FR-103); FS-48 and FS-204 stand on calibration.md's carry line (D-5.2 (m4))"; (2) adds: "a part naming one of the two files is rewritten to that file's heading (each holds one heading: `Calibration carry list`, `Siblings: the symmetry map`), the form her word turns green".

N3 (fix before merge, not blocking; the decision is the Architect's). BOTH WORLDS names no step for two reds: (a) her word `no`: the 16 parts and the two files' carry lines stay red and the CI row waits forever; (b) after her `yes`, an id (m4) cannot place goes to "carry ids for the Architect" when commit k+1 may already be behind. Proposed text: "commit k+1 lands after her word (or a second Architect commit answers the lists the word opens); on `no`, the 16 parts go to `homes for the Architect` in that commit".

N4 (fix before merge, not blocking). Tests: K33 and the test_rule_cuts row ask "`parse` parity with the base over the fixtures and the live rule set". A test that reads the live rule files and an old `parse` is a receipt, not a row at a door. The parity is the existing test_rule_cuts.py rows kept unchanged and green; the live-set comparison goes in the builder's hand-back as a one-time witness. Fix: K33 = the `walk` row + N1's fence row + "every existing test_rule_cuts.py row unchanged and green".

N5 (fix before merge, not blocking). `- deps:` names B13 (whose resolver carry.py imports) but not B22, though carry.py now imports `rule_cuts.walk` and `in_set`. Fix: deps + "B22 (`walk`, `in_set`, `forge/rule-cuts.json`)".

N6 (fix before merge, not blocking). Migration (2): "rewritten to the `<file>::<heading>` whose SECTION SPAN holds the rule's text, one ` + ` part per file" leaves a guess when two sections of one file hold it. (m4) and "every place kept" point toward every section. Fix: "one ` + ` part per section holding it".

## The five reds of round 1, by commit
- 164 pipe lines: commit 1 (D-6 amended); after it 0 red (simulated above).
- 12 carry ids: red from commit 1 for 10 (calibration.md's line is unread until her word). FO-1002, FO-1081, FO-1, FO-2004: commits 2..k by D-5.1 (1) -- measured, each id's carry place is its file's first heading (builder.md::Builder, scout.md::Scout, critic.md::Critic, designer.md::Designer). FR-247 (places critic.md::Critic and designer.md::Handoff and final message), FO-1032 (builder.md::Builder and scout.md::Scout), FS-145, FS-149, FS-165, FS-31: commits 2..k by (m4), else listed -> commit k+1. FS-48, FS-204: red only from the owner-word commit; (m4) before the CI row; if listed, N3 (b).
- 61 homes + 5 `(header)` + 1 glob: commits 2..k: 16 frontmatter keys, the preamble parts and the 5 `(header)` by (1); P<n> 18, TESTING 7, Builder/Scout and the glob by (2), else listed -> k+1; the 12 calibration.md parts rewritten in 2..k (N2), green at the owner-word commit; on `no`, N3 (a).
- 70 rule-only rows with a card proof: commits 2..k by (m3), green in both branches.
- 758 line-reference tokens: commits 2..k by D-5.5 (number goes, quote stays), split by `decomposable`.

## Seam and class notes
- Commit 2d84ee3 also writes forge/owner-words.yaml (D-11..D-15 and other store records; W-244 gains only its trailing comma), which its message does not name. This is no finding against the card: it is the store sync the worktree's `words.py show D-15` needs. The merge against main's store is the builder round's work (non-goals).
- refs.json rows 1c3d34e (allow B22 in part 6, the same form as the test_rule_cuts.py row) and 91f46d3 (legacy, no tokens): read; refs green.

## Spot-checks
- Script scratchpad/t-2123-2/m2.py (imports the worktree's rule_cuts: `in_set`, `kind_of`): rule set 15; old card set 17; difference exactly calibration.md and siblings.md; fenced `ids` lines live 0; four first-heading places as above; FS-48/FS-204 row wheres as in N2; calibration parts 15, siblings 1; the D-6 simulation as in F2; SKILL.md tracked 4, all depth 1; test_rule_cuts.py ``` 0, ~~~ 0.
- `grep -n "^#" forge/calibration.md forge/siblings.md`: one heading each.
- kind_of read directly in forge/tools/rule_cuts.py (`kind_of`, `parse` with `into.ids.setdefault`, `in_set`, `raised`, `config_of`).

## Trail
- Read: dispatch d-2123j; round-1 verdict; `words.py show D-15`; the word diff (scratchpad/t-2123-2/wd2.txt, condensed wd2c.txt); card lines amends, D-5.1..D-6, BOTH WORLDS, owns (full); rule_cuts.py docstring, regexes, kind_of, parse, config_of, raised, in_set, trees, run; forge/rule-cuts.json.
- Ran: m2.py (output quoted above); `refs.py check` before commit: `refs: green`.
