# Review t-2123: card B15 amendment (D-5, D-6, D-11) read as a plan

verdict: blocker -- 6 blocking findings; failure_class: recon (live-data cases the card has no rule for: F2-F5), capability (F1 stale lines, F6 a second rule-file reader)
plan read: forge/specs/20261126-forge2-light-factory-spec-part6.md card B15 at d2e7b9d on w/t-2123 (`base d2e7b9d is origin/main: no` -- the unmerged state is out of scope, non-goals)
probe: none -- a plan gate, no new behaviour in code

D-5.1: fit_with_fixes -- the grammar and the resolving rule hold on the live data (edges (a), (b)); the migration of unresolved homes is missing (F4); the rule-file set is a second one (F6)
D-5.2: blocker -- the line-to-row red counts 12 on live data and no migration rule can clear it (F3); 70 rule-only rows with a card proof have no road to green (F5); CHECK KEYS (9) and Tests still say both ways (F1)
D-5.3: fit -- 18 note cells hold Cyrillic, 0 outside straight quotes; `what` 23, `searched` 6, `section` 85, no other cell
D-5.4: fit -- `searched` over 200: 140 rows, over 400: 0; the raise turns them green, cuts nothing
D-5.5: fit_with_fixes -- the card's own red texts are no line reference (edge (f)); K28 names a fixture the grammar refuses (F8); the migration scale is not stated (F10)
D-5.6: fit -- 79 rows, each one W-id (all W-198, which resolves on the branch store), 0 with `spec`
D-5.7: blocker -- the text keeps the files; the owns line still owns their move (F1)
D-5.8: fit_with_fixes -- the invariant holds (no hooks/pilot where cell holds `::` or ` + `: 0 of 7 ledgers); K31 duplicates K18 (F7)
D-6: blocker -- forge-skills.1.md holds four tables; read as written, 164 lines are `outside the table` (F2)
BOTH WORLDS: blocker -- no commit reds CI by this card alone (edge (i)), but the CI-row commit is unreachable as written: F2-F5 leave reds that no named commit clears
one road (Q12): blocker -- the rule-file set is hard-coded in the card while `forge/rule-cuts.json` `files` is the data row a reader already uses (F6)
VARIETY: fit -- every unknown form, file or token is red; the one non-red is the row-to-line count D-11 made on purpose; no silent default, no hand-off
DUPLICATION AND CONSISTENCY: F6 (rule_cuts.parse), F7 (duplicate test rows)
CODE QUALITY: none found: a plan, no code (grep of the card for function sizes not applicable)
class completeness: walked the where grammar over all 14 ledgers, all 17 tracked rule files (headings, fences, carry lines), every pseudo-heading form `(x)` in where cells, every stale both-ways/move line in B15 (amends, owns, CHECK KEYS, keys, edges, Tests), the second rule-file reader (forge/tools/rule_cuts.py); neighbours: the D-5.5 scale, the fence rule for carry lines (F9)

## Findings

F1 (blocks). The card contradicts D-11 in three lines. Owns: "forge/specs/recon/topic-person-questions.md and ...-assessment.md (the D-5.7 move; the store citations through words.py and worklist.py, fork Q3)" and "the `carry:` lines only of the rule files of D-5.1 (the carry-lines node, fork Q4 ...)". CHECK KEYS (9): "the carry check both ways". Tests, rule homes group: "carry line both ways". A weaker builder reads the owns as license to move the files and write carry lines. Fix: drop both owns clauses; (9) reads "every carry id has a carried row naming its section (red); a carried row off the line is counted (D-5.2, D-11)"; the Tests item reads "carry id with no carried row red, row off the line counted".

F2 (blocks). D-6 against forge-skills.1.md: the file holds four tables (headers at lines 23, 79, 168, 204, each under `## <skill>`). D-6 says the table runs from "the header row" to the first non-`|` line and a `|` line after it is red `outside the table`; edges add that such a line blocks the card it names. Read as written, 164 `|` lines (79..249) go red from commit 1 and `rows --card` refuses every card those rows name; read the other way (each `| id |` opens a table) the K32 row "a `|` line after a blank line below the table -> red" is false for this file. The builder must choose. Fix (the choice is the Lead's): either "each `| id |` header line opens a table; header exact, separator next" plus a K32 row, or "one table per ledger; the forge-skills migration merges the four (the `## <skill>` lines go)" plus a migration line. Other 13 ledgers: one table, 0 `|` lines outside, 0 non-row lines inside.

F3 (blocks). Edge (d), measured: 509 carry ids on 61 lines; 0 in no ledger; 12 have no carried row naming that section -- the red the migration must clear. All 12 are `carried` rows whose where names another place: FO-1002, FO-1081 (`builder.md::tools`, `scout.md::tools`), FO-1, FO-2004 (`::model`), FR-247 (designer.md::Handoff and final message; row names critic.md::Critic), FO-1032 (scout.md::Scout; row names builder.md::Builder), FS-145, FS-149 (COORDINATOR.md::Acceptance), FS-165, FS-31 (COORDINATOR.md::Journal, sessions and retro), FS-48, FS-204 (calibration.md::Calibration carry list); the last six name SKILL.md sections. BOTH WORLDS forbids rule-file writes and D-5.1/D-5.2 have no rule that adds a home to a row. The card does not clear it. Fix: one migration sentence -- "a carry id whose row does not name the section: the migration builder adds that section as a ` + ` part of the row's where when the section holds the rule's text, else lists it `carry ids for the Architect: <file>::<heading> <id>`"; the first four clear by F4.

F4 (blocks). Rule-file homes that do not resolve and have no migration rule: 61 parts in tracked rule files besides the 12 `(body)`/`(frontmatter)` cells -- frontmatter keys `tools`/`model`/`description` 16, PRINCIPLES.md `P<n>` 18 (list items under `## Principles`, no headings), TESTING.md numbered rules 7, calibration.md `B1`/`B9` 12, CLAUDE.md `Builder`/`Scout`/`preamble` 8; plus 5 `::(header)` cells (FS-34, FS-36, FS-41, FS-43, FS-46) and one untracked glob home `.claude/agents/*.md::model` (FR-1003). The card's 17 count includes the 5 `(header)` cells, but its rule names `(body)` and `(frontmatter)` only. Fix: "`(header)`, `preamble` and a frontmatter key become the file's first heading; any other unresolved home is pointed at the heading whose span holds the text, else listed for the Architect".

F5 (blocks). D-5.2 migration: "any other row is listed in the migration hand-back". Measured: 70 carried rows whose every home is a rule file keep a card/gate/other proof (e.g. FO-21 "called tool forge/tools/dispatch.py ...", FO-102 "gate forge/tools/universality.py"); the proof check reds them (card not among where). Together with the D-5.1 lists, these stay red, and the CI row lands only with green ledgers. BOTH WORLDS names no step that answers the lists. Fix: BOTH WORLDS adds "commit k+1: the Architect's verdicts on the migration lists (D-5.1, D-5.2, D-5.6, F3); the CI row after it" and D-5.2 says what the migration builder writes when the card proof names no card of the where (rewrite to `rule` + the card as a ` + ` part, or list).

F6 (blocks). Duplication / one road. forge/tools/rule_cuts.py (B22) already reads the rule-file set from `forge/rule-cuts.json` `files` and parses each file into `<file>::<heading>` places with their `carry:` ids, fence-aware (`parse`, IDS_RE, HEADING_RE). D-5.1 hard-codes a second set with different membership: `forge/*.md` takes in forge/calibration.md and forge/siblings.md (1 carry line each, outside rule-cuts.json), and its heading rule `^#{1,6} +` differs from B22's ` {0,3}#{1,6}`. The two drift on the next rule file. rule_cuts.parse keeps one place per id (`setdefault`), so FR-247 on two lines loses one; plain reuse does not fit, so the fix must say which function both share. Fix: D-5.1 reads the rule-file set from `forge/rule-cuts.json` `files` (widened by its owner with a `ratchet-raise` line for the two files) and names one parser both tools import (extend B22's to keep every place, as a node with B22's owner, or B15's own with B22 importing it); the sibling gap (calibration.md, siblings.md carry ids unguarded by rule_cuts today) goes with that node.

F7 (fix before merge). Duplicate test rows: K31 "FH-2 moved to another part -> green" repeats K18 "an id moved between parts against the base -> green"; the Tests group cells {..., an id gone against the base} repeats battery {an id gone against the base, an id moved between parts}. Fix: K31 says the invariant is checked by K18 and the battery; drop the cells item.

F8 (fix before merge). K28: "where `SKILL.md::1. Git` resolving -> green", but D-5.1 makes a bare `SKILL.md` no rule file (`.claude/skills/**/SKILL.md`), so the row is red by D-5.1. Fix: `.claude/skills/x/SKILL.md::1. Git` in K28 and D-5.5.

F9 (fix before merge). D-5.2 SECTION SPAN skips fences for headings only; a `carry:` line inside a fence (e.g. a dispatch example) would be read as carry ids. Live: 0 (raw 61 = fence-skipped 61). Fix: "a line inside a fence is no carry line".

F10 (fix before merge). Counts to correct in the card: headings with `, ` or ` and `: 31, not 32 (fence-skipped, 17 tracked files); code/other/bare where cells: 75, not 77 (26 code-file `::` cells, 0 other `.md`, 50 bare-path cells, 1 overlap). D-5.5 states no scale: 758 line-reference tokens in ledger cells (756 note, 2 where: FR-1001, FR-2001 `forge/COORDINATOR.md:3`). Add it, so the migration can be split (`decomposable`) if needed.

## Seam and class notes
- Edge (a): no heading holds ` + ` or `::` (0 of 17 files); two cells put a bare path after a rule part (FS-29, FR-2013), which the grammar reds as an unknown card (refusing); no card-list part can hold `::` by the grammar.
- Edge (b): no heading twice in one file (control: `Detector` found in two SKILL.md files, which is legal per file); 14 fenced headings in idea-goal/SKILL.md, all Cyrillic, which the fence rule skips; no heading holds Cyrillic.
- Edge (h): every new rule errs toward refusing; the one count is D-11's.
- Edge (i): test_carry.py and test_token_tools.py build tmp_path worlds; no CI job reads live ledgers (`grep carry forge/ci-jobs.json .github/workflows/ci.yml`: 0), so commit 1 cannot red CI.

## Spot-checks (handoff counts, re-measured)
Script: scratchpad/t-2123-1/m.py (rows = lines `^\| [A-Z]{2,3}-\d+ \|` split on `|`; rule ledgers = the seven files, 1080 rows, 0 with a cell count other than 12).
- ` + ` in where: 66 (all ledgers: 66); `;` in where: 0 (control `;` in note: 846; `;` in where over all 14 ledgers: 154). Card: 66/0 -- reproduced.
- CLAUDE.md::Worker duties: 78 rows (51 carried, 27 carried-differently); its carry line 26 ids, all 26 among the 78; carried rows off the line 52. Card: 78/26/52 -- reproduced.
- carry lines: 61 (raw `^carry:` 61, fence-skipped 61) in 13 of 17 tracked rule files; tokens not `F[ROS]-\d+`: 0; above the first heading: 0. Reproduced.
- dropped with decider `-`: 79 (rules.1 11, rules.2 7, rules.3 4, roles.1 5, roles.2 19, roles.3 23, skills 10); distinct W-ids per note: 1 in all 79 (W-198); `spec <key>`: 0. Reproduced.
- code file, other .md or bare path: 75 cells (card 77; F10).
- `::(body)`/`::(frontmatter)`: 12 cells (7/5); with `::(header)` 17. Card's 17 reproduced only with `(header)` (F4).
- note cells with Cyrillic: 18, outside straight quotes 0. Reproduced.
- Dropped rows with `::` in where: 7 (card: 7). topic-person-questions over forge2-repo forge/factory/.claude: 4 files (owner-words.yaml 7 hits today, worklist.yaml 2).
- line_ref_tokens over B15's text: 0 (positive control: 758 in ledger cells).

## Trail
- Read: dispatch d-2123h; words.py show D-5, D-6, D-11, W-198; card B15 (whole); forge/tools/carry.py (parse, cards_of, card_rows, refusals); forge/tools/refs.py (line_ref_tokens, all_aliases, tracked); forge/tools/rule_cuts.py (docstring, regexes, parse); forge/rule-cuts.json; forge/budgets.json; grep of dispatch.py and the two test files for `carry`.
- Ran: m.py over the worktree (output quoted above); a table-span pass over 14 ledgers (forge-skills.1.md: header 23, end 75, 164 `|` lines after; every other ledger 0); a pass over all-rule-only carried rows by proof (`none -- text only` 436, `-` 433, card/gate/other 70, other `none --` 8); `grep -c "^carry:"` per rule file (calibration.md 1, siblings.md 1).
- Not read: the architect-queue sections L-29/L-35 in full (the decisions' text sufficed; D-5..D-11 not re-opened); carry-check.txt (the counts were re-measured directly).
