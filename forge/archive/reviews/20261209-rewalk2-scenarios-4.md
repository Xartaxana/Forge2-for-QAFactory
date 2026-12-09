# Re-walk 2 of the scenarios of 27-28.11, share 4: open seams O1-O4, parallel runs 1-4, filed-bug check (critic t-9853JGZ)

Base: spec at a5ab29f (HEAD f78a13f, no spec change since a5ab29f; the Lead's 44af5cb passages re-read, see Seam notes); the apply is b7e6165 (`git diff c3c2eaa b7e6165`); the earlier re-walk fixes are 6a59291. Previous verdict: `forge/specs/reviews/20261208-rewalk-scenarios-4.md` (t-9727, unfit: F1, F2). Legend kept: "path holds" = the spec gives the executor the authority and a way to the result (an honest partial result counts); "open" = the executor would decide for the spec. "apply: yes/no" = whether b7e6165 changed that row's path.

**Verdict: fit_with_fixes -- 0 blocking findings, 3 non-blocking (N1-N3). F1 and F2 of t-9727 are closed (at 6a59291; they still hold after today's apply). F3, F4 and F5 are closed too.**

## Verdict lines

1. O1 (supplied case, no route): fit -- path changed, result still right; apply: yes. The case author now lands each supplied case first as a `cases` row (`obtained_by` its supplier, original id and words verbatim, `path` its saved copy). That is C3-2 "Two performers per `tests` group" (W-415JGZ), on top of C3-2 supplied inputs (`stated_build`, `variant`, no `exits` row for an unrun stage) and W1 `supplied`. Route `none` gains `--follows <route id>` and the header `follows` (C4-1 brief, K6; frame 2a header). Still in place: C4-1 K7 (Z-14 / Z-15) and C3-3 K13.
2. O2 (receipt and recovery of delivery): fit_with_fixes -- path changed, result still right on the standard route; apply: yes. The holding keys:
   - frame 2a `at_stop` (one delivery launch of the `report` performer after G6.P, under the G6.P `publish` rows or her earlier `opens: story` rows; X5 at its return; a cut leads to a relaunch that re-checks `unknown` rows first; the states told by a `notice` or by `delivery_blocked` entries; `held` until answered);
   - C4-1 `at_stop` (snapshot kept across relaunches; a cut goes through A1's ladder) and C4-1 K13, K14;
   - C3-7 Receipts, and C3-7 "The report gives each item its destination and state ... the states are those the delivery launch after G6.P left";
   - C4-5 hook row (publication only in the delivery launch, or under an `opens: story` row, PN-2/W-400JGZ);
   - C4-3 `outward_permission` and K23.

   The three-item acceptance (confirmed / hung / refused) traces whole. Open on the agent-led path only (N1).
3. O3 (acting on a saved human pass): fit -- path holds; apply: wording only. Frame 2a `refused`, C4-1 K8 (CHK-7.1 lifted and unproven, CHK-8.1 stays; another rule, row, input, build, variant, launch-env answer, revoked pass or D1 lifts nothing). Revocation goes through `ask.py stale ... "revoked: answer <qid>"` (C4-3). The apply's D1 change makes a due document unwritten a D1 presence debt whose door is "write it ... (never `passes`)", and makes C3-3 "`passes` ... none on D1". Both agree with K8.
4. O4 (evidence kept, record busy): fit -- path holds; apply: no. C4-4 "Artifact saved, row refused" (`bind.yaml`), C3-1 `bind`, C4-1 K6 (`bind --all`, `findings` row).
5. Parallel 1 (resources): fit_with_fixes -- path changed, result still right; apply: yes. F1 is closed by A29 ACROSS WORK ROOTS: `lease_place`; work roots naming one `name` and one place share one lease; an unreadable place goes the BUSY road, never a local fallback; another host's holder is kept; mixed runs follow `walks:<n>` never both. Today's A29 (b) LEASE UNIT (W-402JGZ) makes the lease, `sharing` and `reset` per `<name>/<variant>`, with all-or-none units in one L2 hold. Also holding: C3-6 `stand` `variants` fields (part 4-2), A29 K13, K14, K16. A29's own deliverables line contradicts LEASE UNIT (N3).
6. Parallel 2 (results of parallel attempts): fit -- path changed, result still right; apply: yes. C4-4 head bullet and K12 (`attempt`, `variant`, separate `runs/<id>/`). A torn run marks only its own unit, and a result reads as "on a stand of unknown state" only when its unit was torn (A29 (c), K16). The check `variant` is in frame 2a. Two stories in two work roots: A29 ACROSS WORK ROOTS.
7. Parallel 3 (reproducible manual pass): fit -- path changed at 6a59291, result right; apply: no (only the doc's destination and its per-group duty changed, L-181/L-182JGZ). F3 is closed: C3-5 `manual_pass_report` row ("steps as performed, in order, from a stated start ..., each observation tied to its step"), C2-4 `manual-pass` line, A9 carried-items line. Credentials are kept apart by A35 L5 and by `account`/`secret_names` being person-only (S10).
8. Parallel 4 (saved steps without the agent): fit -- path changed, result still right; apply: yes (SD-1). F4 is closed by C3-3 `result_per_obligation`: a row closing a `pending` counts when its `from` names her trusted answer to a question whose `holds` names that row. A25's first bullet replaces its deferral. SD-1 adds the `evidence.py replay` secret check with a `secret_write` door (A25 K2, C4-11). Still in place: A25 K10 (known-defect / fixed build, replay `wall_s`).
9. Bug check, intake: fit -- path changed, result still right; apply: yes (`--follows`). F5 (a) is closed by C2-5 `bug` page "Verifying a filed bug's fix" (title row "Bug: write one; verify a filed bug's fix", reached through the route `none` page index and the `craft_ref` pointer). The intake roads are C4-1 `--route none` and the direct `tests` entry (C3-2).
10. Bug check, "fix confirmed": fit_with_fixes -- path holds on the standard route (direct `tests` entry; the tracker change goes through the G6.P delivery launch, frame 2a `at_stop`, C3-7); apply: yes (PN-2). On route `none` the tracker write after the report stop is open (N1).
11. Bug check, "same bug remains": fit_with_fixes -- path changed; apply: yes (RD-1, W-406JGZ). The red cites the filed ticket (`known_bug`) and no draft is written (A26 DUPLICATES; G5.1 met, K19). No stop is raised. She reads it in the report's Product bugs at G6.P (frame 2c, A26). Open part: the report owes steps, new evidence for that ticket and a keep-open / reopen proposal (N2).
12. Bug check, "another defect": fit -- path changed, result still right; apply: yes. One bug per root cause with `manifestations`, `duplicates` (`extends`, `distinct_from`) and `linked` (G5.3, A26, A35 L10). The original check's verdict is kept per obligation (G4.2, G6.2).
13. Bug check, "blocked / not yet possible": fit -- path changed at 6a59291, result right; apply: no. F5 (b) is closed by C2-5 `bug` page: a green on a build not identified, or with the original failure unestablished, is "not yet possible", judged at G6.C. A9's count of greens on an unidentified build stays unchanged as data. Causes `test_error` and `environment` are kept (C3-3).

## Findings

**N1 (non-blocking; card C4-1, the route `none` brief line and K6).** Input: route `none` (launch unproven, C4-13 door; or no route fits), a filed-bug verification whose report proposes closing BUG-31. At the report stop, `ask.py` asks the tracker destination with `opens: story` (the line the apply added: "at the report stop each outward destination with `opens: story`, as no delivery launch runs here (C4-3)"). Her `allow` comes back, and the session runs `FACTORY_STORY=<id> <tracker command>`; the hook allows it (C4-5). Trace:
- C3-7 Receipts (`unknown` before each send, then the settled state) are told only to "the delivering performer", which is the delivery launch.
- The item states are told only by that launch (frame 2a `at_stop`).
- C4-5 HER REQUEST says "X5 at the next stage exit judges each `delivery` row". After the report stop, route `none` has no next exit, and `run_stage.py` enters or exits no stage there (C4-1).

Output: a hung create can sit with no `unknown` row, and no state reaches her. The report she approved stays the last word on what landed. The scenario wants tracker actions "по общему контракту доставки (P8, C3-7)". A free agent would at least say what landed. Smallest fix, one role step taken alike on both roads: append to the C4-1 brief line "after each outward write, its `delivery` row through `record.py` as C3-7 Receipts say, then `exit_check.py --stage report --when exit` once more (X5 over them), the states told by one `notice` (`ask.py ask --form notice`)". Add the matching clause to C4-1 K6.

**N2 (non-blocking; card C2-5 `bug` page, optional join in A26).** Input: a supplied ticket PROJ-12, and the same check red on the fixed build with the same root cause. Trace: the red gets `known_bug: PROJ-12` and no draft is written. The facts and `test_report.md` Product bugs list it "per red: tracker key, root cause, why the same cause" (A26 K19). The C2-5 page lists the outcome "same bug" but no content for it. Output: the report names the ticket. It carries no steps, no evidence ids of the new red and no proposal. The scenario row wants "шаги и новое свидетельство для того же тикета. Агент предлагает оставить его открытым или переоткрыть". Smallest fix: C2-5 "Verifying a filed bug's fix" gains "same bug: the red cites the ticket (`known_bug`); the report gives the steps that reproduced it (its check's case) and its run and evidence ids, and proposes keeping the ticket open or reopening it (an outward change only under G6.P)". If wanted, A26's listing gains "its run and evidence ids" as a data join.

**N3 (non-blocking; card A29, deliverables line).** A29 says "C2-4 `stand.md` rule ... key `stand` `sharing` stays whole-stand". Two passages say the opposite. A29 (b) LEASE UNIT (applied today, W-402JGZ) says "lease, state (c), `sharing`, `reset`, `reset_timeout_s` are per unit `<name>/<variant>`". C3-6 `stand` `variants` (part 4-2) gives each variant its own `sharing`. Two passages contradict on the Parallel 1 row: a builder of `stand.md` or `stand.py` reading the first keeps one `sharing` per stand. That errs toward safety (a coarser lease), but it contradicts K16. Smallest fix in A29: "key `stand` `sharing` stays per lease unit (LEASE UNIT, (b)), never per resource".

## Seam and class notes
- F2 (t-9727) closure, both worlds. Producer: the delivery launch (`run_stage.py`, kind `delivery`, A1 row, `FACTORY_KIND=delivery`). Readers: the C4-5 hook, X5, C3-7, C4-3 (`notice`, `delivery_blocked`). Each names the other. The PN-2 road before the end (`opens: story`) is one row of C4-3, read through `record.permitted(..., opens="story")`. No second permission store.
- TC-1a2's case door inside the delivery launch (refused, then the case author, one G4.C round, then one `retry`; stage `held`, never `exited`) keeps the O2 states. A mismatch again leads to `not_sent` with its why (C4-1 `at_stop`, C4-8 K3).
- Lead note, re-read at 44af5cb (SF2, SF6, SF9a, SF11b, INS-P11, INS-P13): the C4-3 DISAGREEMENT bullet ends "Free words never become `allow`, `accept`, `factory_does`, a pass or a waiver", which agrees with O2 (leave only by `allow`) and O3 (a pass only by `accept`; revocation through `ask.py stale`). Its G6.P FIXES (`report` relaunched, the stop asked again) comes before the delivery launch, so frame 2a `at_stop` is not crossed. G1.5 and the `sources_check` row are scoped to `sources`, outside these rows. INS-P11 (door wording) and INS-P13 (C0-4 prepare) touch no row here. All 13 verdict lines stand.
- N1 is one class with t-9852JGZ F1 (same C4-1 route-`none` brief line: re-check `unknown` rows after a cut). One fix round on that line should carry both clauses.
- No holding key was renamed or removed (K-ids re-resolved at HEAD).
- class completeness: axes walked:
  - (1) a write after the last stop, per launch mode: route `story` holds (delivery launch); route `none` gives N1; comparison and night have no outward write (frame 2e).
  - (2) spec bullets deferring to the report: `Before implementation` counts 0 at HEAD in parts 5 and 8, against 1 each at c541c07 (positive control). The only report link left is C4-4's witness link, with its rule beside it.
  - (3) stores keyed per work root: the lease crosses work roots by `lease_place`; record and journal are per story by design.
  - (4) the `known_bug` change across the four bug outcomes: "same bug" gives N2; "another defect" holds by `extends` / `distinct_from`; "blocked" and "confirmed" are untouched by it.
  - (5) the per-unit lease against every `sharing` reader: A29 (b), C3-6 and K16 agree; the deliverables line does not (N3).

Standing lines:
- one road: N1. The agent-led path is left outside the receipt and told-state step with no carrier (W-403JGZ names it "less reliable" but does not exclude receipts). The fix is exit (2): one role step taken alike.
- factory node: C4-1, A29, C2-5 and A26 each carry `project differs:` and `free agent:` at HEAD.
- VARIETY: no silent default found; an unreadable `lease_place` goes the BUSY road.
- duplication and consistency: the A29 contradiction is N3; otherwise none found (greps: `whole-stand`, `lease_place`, `opens: story`).
- code quality: n/a, spec text only.

probe: none -- docs-only scenario walk, no new behaviour, no runner with `--root`.

## Spot-checks
- "F2 closed": frame 2a `at_stop`, C4-1 `at_stop` and C3-7 all name the one delivery launch and the relaunch after a cut. The previous negative ("no launch after G6.P") no longer reproduces.
- "`known_bug` new today": it counts 0 in part 6 at c3c2eaa and is present at HEAD (A26, K19).
- "Route `none` delivery is new today": "as no delivery launch runs here" counts 0 at c3c2eaa in part 3b and 1 at HEAD.
- "`whole-stand`": 1 hit (A29 deliverables). It sat in a paragraph the apply touched, and its text is unchanged.

## Trail
- Read: the previous verdict whole; the report's sections "Параллельные прогоны", "Проверка заведённого бага", "Открытые стыки"; `20261208-rewalk-fixes-draft.md` (head, F-map, section 1); `factory/RULES.md` (head, Delivery, today's diff).
- Read in the spec at HEAD (by card and passage):
  - frame 2a states, header, `refused`, `at_stop`, OUTWARD, 2c, axes 6-9;
  - C3-2 (supplied inputs, two performers, stage table), C3-3 `result_per_obligation`, C3-5 `manual_pass_report`, C3-7 (Receipts, report sentence);
  - C4-1 (brief, `at_stop`, `stopped`, K6, K8, K13), C4-3 (`outward_permission`, K7, K23), C4-4 (head, `record`, Artifact saved, not executable here), C4-5 (HER REQUEST, A1 row);
  - A9 build rule, C3-6 `stand` (part 4-2), A25 (part 5), A26 (part 6), A29 (part 8), C2-4 and C2-5 (part 2b).
- Commands:
  - `git log`, `git diff --stat` and `git diff --word-diff` for c3c2eaa..b7e6165, saved to `scratchpad/t-9853JGZ-1/`; keyword filter over the changed words;
  - python passage extractors per card;
  - greps as in Spot-checks;
  - `git show c541c07:` / `c3c2eaa:` counts;
  - `python -B forge/tools/refs.py check` before writing: `refs: green`.
