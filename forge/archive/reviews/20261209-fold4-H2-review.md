# Review: fold round 4, group H2 (A1, A6) -- critic t-9970JGZ, 09.12.2026

draft: forge/specs/drafts/20261209-fold4-H2-draft.md at 22f5f62; applied tree /tmp/claude-0/s/162320899550/scratchpad/h2-lead-2 compared with HEAD 22f5f62 (working tree = HEAD for every spec part; only a journal differs).
The one check (round 4 brief, "One critic per draft"): every rule of A1, A6 and their amenders stands in the folded text once, and nothing new appeared.

## Verdict lines
- H2 draft P4H2-1..P4H2-12: fit_with_fixes -- all 12 applied as written. Each moved rule counts 1 over the live parts. Nothing new: the only words that come from no card are the two pointers. One more restatement sits in a leaving amender's body (A26) and is missing from the Q1 hand-on (F1).
- failure_class: recon (one sibling missing from the restatement search; the dispatch was right).
- A6: fit -- untouched. C4-9 names A6 only in its carrier list and deps.
- Section 3d Q1 text (A14, A36): fit_with_fixes -- both Olds are unique in the applied tree (part4-2 1, part4-3 1). Both removals are correct, but one pointer elsewhere goes stale (F2).
- Ruling Q2 (a), A29 leaves: holds -- see S4.
- Ruling Q3 (a), A12 stays: holds -- see S5.
- one road / variety / factory node: none -- text moves between cards. No road, language or project is touched, and no `factory/` file is written.
- class completeness: I checked every amender of A1 (A12, A14, A26, A27, A29, A36, C4-9) and of A6 (C4-9) for clauses naming A1 and for restatements of A1's numbers and rules. My search terms: `none|run|walk`, `(explore, product)`, `stand_wait`/`stand-wait`, `story ceiling`, `subtracts 20 minutes`, `excludes test runs`, `child interval`, `30-turn watchdog`, `30 turns`, `100000 tokens`, `100000 context tokens`, `full comparison`, `extra rewrite`. The neighbours I read: part6 and part8 section 5, A30 (a), and C4-1 K17. Leftovers: F1 and F2 (executors named), plus seam note N1.
- probe: none -- a spec-text gate with no code behaviour to mutate.

## Findings

F1 (blocks the 12 passages: no; it must join the Q1 hand-on before the H4 dispatch). A26 leaves A1's line (3a), but its body still restates A1's `explore` row and A1's 80 %/100 % rule. The part6 A26 Delivers "OLD LIMITS" bullet reads: "12 probes, 3 reproductions per target, 20 minutes per pass -> REPLACED by A1's `explore` row (600 s, 100000 tokens, 30 turns; 80 % `cap_warning`, 100 % cut, the cut edge below) at stage 5". A1 Delivers holds "600 s, 100000 context tokens and a 30-turn watchdog". A1's `run_stage.py` bullet holds "80 %: journal `cap_warning` ... 100 %: process tree stopped; journal `cut`".
- Failure scenario: a measured explore number replaces A1's row by commit, and A26 still says 600 s. That gives two homes, the same class Q1 removes from A36.
- The draft's phrase check searched `30-turn watchdog` only, so "30 turns" was missed (applied tree: `30 turns` 1 hit, part6; `100000 tokens` 1 hit, part6).
- This is not the carry table: the carry row L6 ("OLD LIMITS: A1 explore caps") is a separate table row and stays.
- A26 is H4's card, so by the seam rule the writer is the H4 designer, in the same form as Q1.
- Fix, in the draft's section 3d Q1 (and its echo in section 6), add a third item:
  - Old (draft 3d Q1, the A36 item's last words): «A36 edges keep their own no-raise lines).»
  - New: «A36 edges keep their own no-raise lines).
  - A26 (part6) Delivers OLD LIMITS: Old «REPLACED by A1's `explore` row (600 s, 100000 tokens, 30 turns; 80 % `cap_warning`, 100 % cut, the cut edge below) at stage 5» New «REPLACED by A1's `explore` row (the cut edge below) at stage 5» (A1 Delivers holds the numbers, A1's `run_stage.py` bullet holds 80 % and 100 %; the H4 designer writes it, A26 being H4's card).»
  - Spec Old unique: part6 count 1 in the applied tree.

F2 (blocks: no; a reader item). Q1 removes A14's "its time remains in the full comparison measurement (A30)". C4-1 K17 (part3b) still credits A14 with that rule: "a 1500 s run under `wall_s` 1200 can finish within its own timeout; the full comparison time retains all 1500 s (A14)".
- After Q1, A14 holds only the timeout move. The comparison rule then stands in A1 MEASURES ("The full elapsed work ... including tests, is measured separately by A30") and in A30 (a) FULL WALL ("WITH tests ... minus human waits").
- No rule is lost, but the pointer would name the wrong card. C4-1 belongs to no round-4 group, so the Lead moves it after the applies (as 3c does for A30).
- Fix, in draft section 3c, add after the A30 reader item:
  - Old: «A30 is no round-4 group's card.»
  - New: «A30 is no round-4 group's card.
- reader item: C4-1 K17 "the full comparison time retains all 1500 s (A14)" -- after Q1 A14 holds only the timeout move: "(A14)" -> "(A14; A1, A30)".»
  - Spec Old unique: part3b count 1.

## Seam and class notes
- N1 (outside H2's zone; no finding against this draft): Q1 keeps A36's edge night line, "its answer is never the person's word: no raise of its caps, no knowledge row, no write root, no extra rewrite". That line restates D-58HOU's night list. The same list stands in five places:
  - C4-1 (part3b)
  - A7 (part4-2)
  - A36 (part4-3)
  - A1 Raise (part4)
  - A2 (part4)
  - Its home is C4-1. A36's amendment of A1 was the `explore` row, not this list, so A36 leaving A1's line does not create the duplicate. Proposed node for the Lead: one home for the night list in C4-1, pointers elsewhere. The owner is the tier above, after round 4.
- 3c's three reader items hold:
  - part6 section 5 still reads "A26 amends A1 (`explore` row at `reds` only)".
  - part8 section 5 still reads "A1 (... `story_wall_s` minus stand waits".
  - A30 (a) still reads "in A1 and in A29 subtracts a union".
- Q3's stated reason ("the Lead's rewrite follows `amends:` lines") would also keep A29 and C4-9: after the apply, both `amends:` lines still name A1 as citations ("bounded by its holder launch's own caps, A1"; "`claim_stale_s` ... A1"; C4-9's carrier list). The ruling still holds on the reason given in S5, so no fix is asked.

## Spot-checks (claims verified, with carriers)
- S1, the 12 passages applied. The character diff of HEAD against the tree shows exactly 12 edits in part4, part4-2, part4-3, part6 and part8. No other file changed (`diff -rq`).
  - P4H2-11's Old ends in "; " and the tree shows the join "...continues; K10" clean.
  - P4H2-6 left A26's amends list well-formed: the next sub-bullet is "C4-1: the plan-stop move".
- S2, every rule moved stands once (applied tree, `grep -o -i -F` over the 18 live parts). Positive controls: `thin node (A27)` gives part3 1, part3b 3, part4 1; `30-turn watchdog` 2 before Q1.

| rule (source) | where it stands now |
|---|---|
| column `stand` (A29) | A1 Delivers (`none|run|walk` 1, part4) |
| `story_wall_s` minus the union of test and stand waits (A29 amends, A29 (b)) | A1 MEASURES (`stand-wait intervals` 1; `story ceiling` 0) |
| full comparison time keeps them (A29) | A30 (a) FULL WALL, minus `stop_wait` only, plus A1's A30 sentence |
| K9 -> K12 | A1 keys (`subtracts 20 minutes` 1, part4), same test file; A29 K9 cited nowhere live (`A29 K9` only in the archive and this draft; control `A29 K17` 2 in clean-spec-digests) |
| explore row at `reds` only, no `(explore, product)` row (A26) | A1 Delivers (`(explore, product)` 1) |
| "the one exception is explore" and its cut edge (A26) | A1 "A cap cuts attempts" and A1 edges |
| `product` row bounds the stage-2 look (A26) | A26 STAGE 2 ("the look included" 1; "stage-2 look too" 0) |
| A1 seam (A14) | A1 MEASURES `wall_s` (`excludes test runs` 0) |
| A36's A1 clause | A1 Delivers "`explore` (... A36)" |

- S3, nothing new. Every word P4H2-1 adds comes from A26's bullet. "only" restates "keeps one row" together with A36's "at `reds` only". The other additions are the two pointers and "(K12)". The test row text comes from A29's fragment and A1 MEASURES.
- S4, Q2 (a). A29's "a second break ... is A1's 2nd cut ... cuts and breaks of one work share A1's count" has its home in C4-1 THE DEAD END: part3b reads "a second break of one work (cuts and breaks share A1's count)". The frame `no_move` row (spec.md) says the same. A1's own text says nothing of breaks, so no A1 rule stays in A29. A29's remaining A1 mentions are citations of A1's caps applied to A29's own subjects.
- S5, Q3 (a). A12 Delivers defines A1's `tools` column ("column `tools` per launch kind x stage in `launches.yaml` (A1), kinds `read|write_work|write|exec|web`"). It is a whole mechanism, and A1 points "`tools` (A12)". This is one home with a pointer.
- S6, A27 stays and A1 gains the pointer. A27's "A1: IN for the `performer` row ... rung 2" is A27's thin-node subject, and the pointer form matches C3-5 and C4-4..C4-6 ("Read with this card: this card's thin node (A27)").
- S7, C4-9 leaves. Its A1 and A6 mentions are its carrier list and deps, and the round 3 brief's re-ruling reads "C4-9's carrier list is a citation, nothing cut".
- S8, Q1 removals are correct.
  - A14: the stage and story exclusion is in A1 MEASURES. "25-minute ... can finish" is in A1 K6 and C4-1 K17, and the 1800 s is `test_timeout_s` (part3 and part3b: `test_timeout_s` 1800). The comparison retention is in A1/A30.
  - A36: the numbers and "a measured number replaces a row" are in A1 Delivers. "comparison and night no raise" is in A1 Raise and A36 edges. D-58HOU and ruling К are cited in A1. The Old holds a Cyrillic К (U+041A), which the Old text reproduces (byte check). After the cut, A14 Delivers ends at "(THE DEAD END)."
- S9, the amenders that leave keep no clause naming A1. In the applied tree, A14, A26 and A36 have no A1 in their `amends:`. A29's `amends:` has A1 only inside the C3-6/A9 and data-row clauses (citations).

## Trail
- Read: the header c5.hdr; the round 4 brief (whole); the round 1 brief ("What a fold is", "Seams"); the draft (whole). In the tree: part4 A1 (whole), part4-2 A12 and A14, part4-3 A36 (whole), part6 A26 (amends, the A1 lines), part8 A29 (A1 lines) and A30 (a), part7 A27 (A1 lines), part3b C4-9 (A1/A6 lines) and C4-1 K17 and THE DEAD END; round 3 brief, the line holding "G3 Q2 re-ruled".
- `diff -rq --exclude=.git . <tree>`: 5 spec parts plus 1 journal differ. A Python difflib character diff (scratchpad/t9970-wd.py) printed the 12 edits.
- Python count of the Q1 Olds: A14 Old: part4-2 1; A36 Old: part4-3 1, non-ASCII ['0x41a']. The F1 and F2 Olds: part6 1 and part3b 1.
- Phrase counts as in S2 (`grep -o -i -F` per phrase over `*light-factory-spec*.md` in the tree).
- `python -B forge/tools/refs.py check`: tree `refs: green`; HEAD control `refs: green`.
