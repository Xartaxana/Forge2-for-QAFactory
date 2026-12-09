# PATHRES-1 re-review (t-9846JGZ, critic, 09.12.2026)

Reviewed: forge/specs/20261209-pathres1-path-resolver-draft.md r1 (card C4-15, node L-186JGZ) against verdict forge/specs/reviews/20261209-pathres1-review.md, diff 8992fe9a9562..c297612c8e4b. Lead rulings r1 (F1, F2, F4, F5) not re-opened.

## Verdict lines
- draft PATHRES-1 r1: fit_with_fixes -- F1-F10 fixed; 0 blocking; N1-N9 fix before merge (not blocking). Two of them are apply-order seams with accepted drafts.
- F1: fit -- granted roots (Delivers 2-4, PR-P11), outside literal plus segments, `Abs` returns it, containment per root (Delivers 3). PR-P5 and PR-P6 now agree. Keys in K10, test_record, test_hooks. New gap N3.
- F2: fit -- one resolved form for records and every judge (Delivers head, choice 5, PR-P4, PR-P24). K3 covers the retargeted link and `/var` vs `/private/var`. Wording nit N6.
- F3: fit -- each site in my list has a passage (PR-P24..P35) or an `unchanged:` line (C4-6, C4-8, C3-7 `delivery`, A7 Delivers, C4-5 `register`). The amends line has all of them. New gap N4 in PR-P16.
- F4: fit_with_fixes -- PR-P36 and PR-P37 route C4-9 through `Find`/`Within`. The seam has no executor and a base that may move (N9).
- F5: fit_with_fixes -- `command_root` profile row, `Command`, K8, K11, the test_hooks subfolder row, the print rule in Delivers 9. Encoding gap N5; print rule has no row (N7).
- F6: fit -- disk case in Delivers head; K4 `C:\P\A\B.md` -> `a/b.md`.
- F7: fit -- wider pattern in the DoD, Python forms included, a row on every CI.
- F8: fit -- a volume is a drive letter or UNC share; K4 mount row.
- F9: fit -- facts line gives both files; owns names rows in C4-5's file.
- F10: fit -- marker line is `fixed`, carrier F-PR1 (a). The proposed node is still unopened (N8).
- tests: fit_with_fixes -- every row my Tests list asked for is present (K3, K4, K8, K10-K13, site rows). Missing: a row for the Delivers 9 print. One duplicate (N7).
- class completeness: walked the granted-roots axis (each root kind A2 and C3-6 name, against PR-P11's Grant list -> N3), stored-vs-outside form at every journaled store (PR-P16, PR-P27, PR-P33 -> N4), and the encoding neighbours of `Command` (quote, `$`, backtick -> N5). Twins `ask.py`/`permitted` (PR-P32/PR-P4/PR-P24) and `observe`/`world.py diff` (PR-P16/PR-P27) walked both ways: they agree.
- one road: fit -- C4-9 now takes the root from `Find` (F4); the A2 matcher and the C3-4 join take the resolver's form (PR-P34, PR-P27). No exclusion stays.
- factory node (project differs / free agent): fit -- both answers present. The marker carries its carrier.
- duplication and consistency: fit_with_fixes -- N6 (two wordings for one rule). Otherwise none found. I grepped `lexical` over the draft: 1 hit, choice 5 "dropped" (control `the`: 95).
- code quality: n/a -- plan gate.
- VARIETY: holds (unknown harness: empty `command_root` -> absolute at install, the walk from the event's folder). One break: N4, where an outside observe path has no stored form and its readers get an unknown.
- Olds: fit -- 39 Olds, each once in its named base (Spot-checks). Seam orders: N1, N2.
- probe: none -- plan gate, no new behaviour in code.

## Findings
**N1 (fix before merge, not blocking) -- PR-P32 vs PN-2 PN2k: no apply order works as written.** Touches frame 2a `paths` (writer twin), RULES Changing the factory. PN-2 (forge/specs/20261208-agent-path-publish-draft.md) is accepted (t-9783JGZ) and unapplied. Its PN2k Old «write one `permissions` row: `action`, `paths` or `target` from `permits`,» lies inside PR-P32's Old.
- PR-P32 applied first: PN2k matches 0 times.
- PN2k applied first: PR-P32 matches 0 times.

Measured, not estimated. The applier's count check stops the apply, so nothing goes wrong silently. Fix: PR-P32's Old becomes the prefix «makes `ask.py` write one `permissions` row: `action`, `paths`» (base count 1) and applies after PN2k. With that Old, both apply (1, 1). Add a section 4 line naming the order.

**N2 (fix before merge, not blocking) -- apply orders unnamed for live holders of new Olds.** Section 4 names no PN-2, SF-1 or tests-row seam. The HP-1a line gives no text order. Each order below was measured; both edits survive in it, and the reverse order breaks one:
- PN2dd before PR-P26.
- HP-P4 before PR-P39. HP-1a is accepted (t-9818JGZ) and unapplied.
- TR15 before PR-P31.
- PR-P33 before SF19 (SF-1 is accepted, t-9803JGZ, unapplied). Alternatively, shorten PR-P33's Old to «A check whose `executable_where` is another place» (base count 1), and then either order works.

Fix: one line per pair in section 4.

**N3 (fix before merge, not blocking) -- `work_root` is missing from the granted roots.** PR-P11, Delivers 2; touches AR-4, A2. A2 ranks `work_root` as a root (PR-P34 "`work_root` > `tests` > `product`"). C3-6 places lists "`work_root`, or a place outside the granted roots -> the person's word". PR-P11's Grant list (`repositories`, `docs_place`, `evidence_place`, `lease_place`, `accept_target`) leaves it out. Scenario: she sets `work_root: /data/qa`. `Expand` gives `/data/qa/stories/S-1/...`, `Rel` returns `outside`, and `record.py add` refuses every store. Fix: add `work_root` to the Grant list, or add an edge saying `work_root` must be inside, with its door, and a K10 row.

**N4 (fix before merge, not blocking) -- PR-P16 does not say how an outside path is journaled.** Touches 2e, X5, the error direction. "`paths` in the resolver's stored form, journaled so by `observe.py`" does not cover a path under no granted root: `Rel` returns `outside: <resolved>`, which has no `Stored`. An open point (`observe`) still records such a path, and PR-P27 ("not X3's") and X5's `outward_write` read it. Silence here lets the builder drop it, and a dropped outside path is an X5 fail-open. Fix: keep it as the resolved absolute path, marked `outside` (PR-P33 already says "read as given"), and add a test_hooks row.

**N5 (fix before merge, not blocking) -- `Command` does not escape what it double-quotes.** Delivers 7, PR-P12; touches P8, F-PR3. Input: `work_root: qa/$x` (her word) -> `"$CLAUDE_PROJECT_DIR/qa/$x/factory/bin/linux-amd64/factory"`. The shell expands `$x` and the hook cannot start (fail open, per the draft's own estimate). The same holds for `"` and backticks, and for an empty token with a home like `/home/a$b`. `unstorable` covers only `\` and control bytes. Fix: `Command` refuses `"`, `$` and backtick in the quoted part, with a K8 row.

**N6 (not blocking) -- one rule, two wordings.** The Delivers head says "the rest appended cleaned"; the edges ("A path not on disk") say "the rest as given". "As given" would admit a `..` segment that the stored form forbids. Fix: the edges say "cleaned".

**N7 (not blocking) -- tests.** K11's third item (`Find` from `proj/src` -> `proj`) repeats K1 (start `repo/sub/proj/src/a` -> `repo/sub/proj`): cut it. Delivers 9's rule (a print block names the root once, never stored) has no row: add one to test_run_tests.

**N8 (not blocking) -- carried residual.** PATHRES-1b, proposed in the first verdict (F10), is not open (forge/worklist.yaml: `PATHRES-1b` 0 hits, control `PATHRES` 1). I restate it as a proposed node, owner the Lead: the owner's word on a fixed marker folder, quoted with its carrier.

**N9 (not blocking) -- C4-9 seam.** Section 4 says "apply after the collector card" but names no executor. The named base, forge/specs/20261130-collector-card-draft.md, says "nothing here is applied"; if its Q and R tables move when it lands, PR-P36/P37's base moves with them. Fix: base "Q11/R16 where the collector card lands them", executor the collector card's applier.

## Seam and class notes
- Tests-row (current text, in re-review t-9845JGZ):
  - PR-P7 / TR11: disjoint Olds in one C3-5 sentence ("default `<id>.md`; relative to the project root (AR-4)"). Either order works; both survive (measured 1, 1 both ways). TR11 already names this.
  - PR-P31 / TR15: TR15 first, then PR-P31. PR-P31's Old stands once inside TR15's New, and after both edits the G4 `manual_pass_report` ("the same") also opens through `Abs`. The reverse order leaves TR15 at count 0.
- Other holders of new Olds:
  - Applied (their text is in the base): rewalk-fixes (PR-P24, PR-P32; 39/42 News in base); spec-walk-p1a (PR-P28, PR-P30; 3/3); five-projects (PR-P29, PR-P30; 63/65); p2a2 (PR-P31), p2b (PR-P33), p2e (PR-P35) (their sentence is the base sentence).
  - Live: PN-2 (PR-P26, PR-P32; 1/45), SF-1 (PR-P33; 5/55), HP-1a (PR-P39; 0/20), tests-row (PR-P31).
  - No other holder: PR-P25, P27, P34, P36, P37, P38.

## Spot-checks
- 39 Olds: a Python count per Old over the parts, RULES and the collector card gives 1 each, in the named file (control: 39 Old markers parsed).
- I applied all 39 PR passages to copies, then counted every `Old: «»` of the 202612* drafts. Breaks: PN2k, PN2dd, HP-P4, TR15 only.
- The reverse run (each draft first, then PR Olds) breaks PR-P32 (PN-2) and PR-P33 (SF-1). It also shows PR-P22 and PR-P24 at count 2, which is double-applying already-applied rewalk text, so not real.
- Acceptance: journal accept events t-9783JGZ (PN-2), t-9803JGZ (SF-1), t-9818JGZ (HP-1a).
- Size 38722 B (`wc -c`).

## Trail
- Read: the verdict, the r1 draft whole, the tests-row head with TR11/TR15, PN2k/PN2dd/SF19/HP-P4, base context for PR-P24/P26/P29/P30/P31/P33/P35/P39 and C3-5 Where, C4-9 head, the collector card head, worklist L-170JGZ/L-186JGZ.
- Scripts under /tmp/claude-0/s/162320899550/scratchpad/t-9846JGZ-1: `olds.py`, `sim.py`, `sim2.py`, `st.py`, `order.py`.
- Commands: `git status --porcelain` (journal only, not mine); greps above; `python -B forge/tools/refs.py check`.
