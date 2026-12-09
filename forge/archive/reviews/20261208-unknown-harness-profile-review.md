# Critic review: HP-1 unknown-harness profile, draft r0 (t-9792JGZ, plan gate)

Reviewed: `forge/specs/20261208-unknown-harness-profile-draft.md` at cbd51c9. The draft and the three spec files have no diff between cbd51c9 and the HEAD read during review (cfa37f6). base cbd51c9 is origin/main: no (211 commits ahead of d19be45).

## Verdict lines

- host-profile hooks plan, her answers of 24.11: blocker -- "accepted by a probe" stops being true after the probe (F1)
- W-404JGZ: fit -- the card is drafted now, before code, and its build is placed in the onboarding phase
- W-398JGZ: fit -- the draft adds no Copilot profile; its reading that W-403JGZ governs the fallback holds (spot-check 3)
- W-403JGZ: fit_with_fixes -- the start clause is right and DN4 hands the brief to PN-2; C4-1's neighbour lines are not amended (F7)
- W-405JGZ: blocker -- `--skip --why` is a road for one answer, and her word is not read back (F3)
- profile is data, no harness name in code (AR-5, C1-2): fit -- `names` is data, K7 counts names
- a probe writes nothing outward: fit_with_fixes -- the launch child's cwd and tool scope are not set (F5)
- every refusal names a usable door: fit_with_fixes -- two doors are missing (F6)
- K rows (known / unknown with a CLI / editor chat only) and a harness update: blocker -- F1 and F2
- Olds once each: fit -- 13 of 13 found exactly once (trail)
- no overlap with other 20261208 drafts; DN notes: fit_with_fixes -- the Olds do not overlap; OB-P10 r2's New repeats HP-P11's New (F8)
- F-HP1 (a): fit
- F-HP3 (a): fit -- the install node stays outside HP-1, as the draft's own fork says
- F-HP2: fit_with_fixes (blocking) -- both options are judged below; owner word W-408JGZ (landed after cbd51c9) closes the fork as (c), which the draft does not offer (F4)
- readers: fit_with_fixes -- the reader lines for the spec files are not answered (F9)
- factory RULES headings touched: fit_with_fixes -- Delivery line 7 is claimed but not kept (F3); Identity line 3 is not walked (F1)
- project differs / free agent per passage group: fit_with_fixes -- the groups are not answered; the C4-1 group's project differs is stale (F7)
- one road: fit -- shipped and assembled profiles share one shape, loader and probe; no harness, project or case is left outside them; Codex at phase 9 is a data file
- factory node (project differs, free agent): fit -- the card answers both, and the free-agent comparison holds
- VARIETY: fit_with_fixes -- an `unknown` value goes to UNPROVEN plus floors (no block, no silent default), except comparison clones, where it lands on the agent-led path (F2)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the profile-step sentence is written twice in A19 (F8); the card id is outside refs.json's id form (F10)
- CODE QUALITY: none found: plan gate, no code
- tests (Q5): fit_with_fixes -- four new parameterised tables in a one-table file; the DoD leaves out the hooks package (F11)
- class completeness: the axes walked are probe currency (profile sha, harness version, registration placement), work roots (live, clone, night), doors (load, `profile set`, `register`, `probe_state`), and the neighbours inside C4-1 (Delivers trigger, project differs, free agent, K6) and A11; F1, F2 and F7 name what is left
- probe: none -- plan gate, no new behaviour in a tree

Overall: blocker, 4 blocking findings (F1, F2, F3, F4); F5-F11 not blocking. failure_class: capability (F1-F3); F4 is a new owner word that came after r0.

## Findings

**F1 (blocking) -- the probe stays "current" while what it proved changes.** Carrier: card Delivers step 1 ("a match with a current probe -> done, nothing runs"), small choice 4, and `probe_state`, which binds only the profile's sha256. Three changes leave that sha the same:
- (i) REGISTER (step 4) runs after PROBE (step 3). On a first run no hook is registered, so every hook point is UNPROVEN. She places the fragment, and the next START.md read finds a current probe and runs nothing. The hook points stay UNPROVEN for good: floors on every story, and a "checked less" line that is now false. Trace 1 says "hook points PROVED where the registration is placed" and also "Next session: probe current, nothing runs". Those two sentences cannot both hold.
- (ii) A harness update breaks a shipped profile's launch line. The probe still reads current, `start` launches, and C4-1 sends the error to `no_move`. That road ends at the conductor, which the draft itself says "is a launch too" (HP-P9). So the run dead-ends, against AR-25. The edge "a harness update ... the re-probe goes red" names a re-probe that nothing triggers.
- (iii) Same class: her trust settings or the harness's binary path change.

Fix: bind the probe also to the harness's version fact (C4-5 already has "binary and version facts") and to the registration place's sha256. Or re-run the cheap marker actions for UNPROVEN hook points at every profile step. A launch error at `start`/`next` then reads as a stale probe, and the agent-led path follows. Add one key row: harness version changed -> re-probe -> UNPROVEN -> agent-led path. Draft section 2 Delivers step 1, edges, section 7 item 4.

**F2 (blocking) -- comparison clones always end on the agent-led path.** K8 refuses `profile set` and `probe` under `mode: comparison`. C0-4 `arm.py` runs every arm as `mode: comparison` in a clone with "the clone's `work_root`" (part 3 sources; part 3b C4-9 edges), which has no `host-probe.json`. HP-P9 then reads "`host-probe.json` absent -> agent-led path". So every arm of C0-4 and C4-7 skips stages, and the main measurement is starved. The "launch-time profile" that section 1 (P8, N9) relies on has no producer anywhere. Grep `launch-time profile` over forge/specs finds 1 hit, the draft itself. The draft's own readers blind spot calls arm.py's `register --print` "unchanged", but with no active profile in the clone it has nothing to resolve. Fix: name the producer. Either `arm.py prepare` copies the launching work root's `hosts/` and `host-probe.json` into the clone (and C0-4 gets a seam note), or `run_stage.py start --mode comparison` reads the probe of the work root that launched it. Add a key row for each case.

**F3 (blocking) -- `--skip --why "<her words>"` is a road for one answer, and her word is not standing.** W-405JGZ: write no road per possible answer; the agent writes her new instruction into project knowledge through the usual tool. RULES Delivery line 7: "the probe reads the standing decision first". The draft claims that line as kept ("`--skip`, K8"), but the body passes her word as a flag on each call. On K5's re-probe, or a probe after a package upgrade, the session has no reason to pass it again, so a launch she forbade is run. Fix: drop `--skip` as an interface. The probe reads her standing word (the knowledge row the agent writes, or the prior probe's `why: your word`) before probing `launch`. K8 becomes: her row present -> not probed, UNPROVEN `why: your word`.

**F4 (blocking) -- F-HP2 is closed by W-408JGZ (c).** The Lead's two options, judged against P25/A11:
- (a) She pastes the printed lines. This keeps A11 and C4-5 as written. Its cost is hook points UNPROVEN until she edits a harness file by hand, and under F1 (i) no re-probe ever follows.
- (b) The trust prompt as consent. This needs an A11 exception. It also has no consent at all on a harness whose `trust_prompts` shows no prompt for hook registration, and a place inside a product repository writes into A2's domain for the whole team.
- The owner's word ("Сессия пишет, спросив"): ask once, write on yes, no leaves the floors, and the question names a product-repository file as such. This is an exception to A11 for that file kind only, written in A11 and C4-5.

The fix round adds: an A11 passage and a C4-5 passage (the exception); `register` gains a write mode used only after a `permissions` row; the "no questions" line in section 1 is replaced by "one question, on the registration"; K rows for {yes -> written, re-probe PROVED; no -> floors, never asked again; product-repo place -> named in the question}. P25 itself (model access settings) is not touched. The A11 exception is the owner's carrier.

**F5 (not blocking) -- the launch child is bounded only by its prompt.** Step 3 (a) sets no cwd and no tool scope for the headless child, and the hooks are not registered yet (F1 (i)). K4 uses a fake binary, so it cannot show this. Fix: run the child with cwd `<work_root>/probe/` and A12's `write_work` scope. Name the residual: on a harness with `restrict_tools: no`, only the prompt bounds the child.

**F6 (not blocking) -- doors.** `register --print` with no active profile (no `host-probe.json`) has no outcome and no door. K6's launch-env door "record a finding" names no command (RULES Refusals and doors line 1). Fix: give `register` a refusal whose door is "run the profile step of START.md". Name the findings command in K6.

**F7 (not blocking) -- C4-1 neighbours.** HP-P9 adds the trigger "launch not proven" only to C4-1's edges. C4-1's Delivers ("the host profile ... is missing"), project differs ("no host profile -> `--route none`"), free agent and K6 still name only "no host profile". The draft does not answer project differs or free agent per passage group: frame, C4-5, C4-1/C4-9, A19. Fix: one passage on the C4-1 project-differs line, and one line per group (`unchanged: <why>` or the passage). There is also no edge for a story whose record was initialized with route `none` and whose launch is proven later. Seam with PN-2 PN2r ("a second `start` of the same story").

**F8 (not blocking) -- the A19 sentence is written twice.** OB-1 r2's OB-P10 New (in the file as it stands) writes "after the version line comes the host profile step -- a profile shipped ... accepted point by point by `host_adapter.py probe`". HP-P11's New, in the sentence before, writes "THE PROFILE STEP (HP-1) follows the version line". Once both are applied, A19 Delivers states the step twice, with two writers. Fix: HP-P11 keeps the commands, OB-P10 cites HP-1 only (DN1 widened), or the reverse. The Lead picks one. The Olds do not overlap. HP-P9's Old is also RF3b's and p2a1's, but both are already applied and their News stand in part 3b, so the overlap is harmless.

**F9 (not blocking) -- readers.** Section 8 answers the factory files only. The dispatch gives two reader lines: part 3b and part 4-2 are read by `forge/board/plan.json` (field `source`, a path), and part 4-2 also by `forge/refs.json` (a `line_ok` row keyed by file and tokens). Neither has a heading form, so the answer is "unchanged: path-keyed, no heading read". The frame (HP-P1..P3) needs the same line. The stale-base line says "not measured". Measured: no, cbd51c9 is 211 ahead of origin/main.

**F10 (not blocking) -- the card id is outside the id form.** `forge/refs.json` `card_id` is "A<n> | B<n> | C<d>-<n>". A heading `### HP-1` is invisible to `card_index`, and a built file's `// card: HP-1` line fails `card_line_findings` ("no `card: <id>` line"). OB-1 has the same class (`forge/specs/20261208-onboarding-card-draft.md`). The Lead's placement assigns the id, and the passages' "(HP-1)" citations follow it. Proposed: a Lead node for both cards.

**F11 (not blocking) -- tests and DoD.** The card adds four parameterised groups to `test_hooks.py`: probe, `probe_state`, `profile set` with its battery, and load `unknown`. C4-5 declares that file "one table". Fix: make them rows of C4-5's table (point x case), or a file per package. The DoD runs "host_adapter and run_stage packages only", but under frame D-40 `test_hooks.py` maps to the hooks package (`hooks_test.go`). The owned `outward_write`/`secrets` marker clause is then outside the DoD. Fix: name the hooks package in the DoD.

## Seam and class notes

- C0-4 `arm.py` (part 2): F2's producer, or a seam note.
- A11 and C4-5: W-408JGZ's exception passages (F4).
- OB-1 topic `harness`: DN3's preamble line changes under W-408JGZ (ask once, not "add the printed lines").
- PN-2: DN4, DN5 and PN2r (F7).

## Spot-checks

1. Owner 24.11 (plan section 2.1 item 3, section 1 quote "хуки собираются у пользователя так, как надо на его текущем харнесе"): quoted correctly. The floor includes "запускаться без человека из командной строки". K3 (editor chat) is below that floor and is routed by W-403JGZ, which is consistent.
2. W-399JGZ supersedes plan section 16 (the person picks the model): correct, and the draft has no model point.
3. W-398JGZ against W-403JGZ: W-403JGZ was asked "one rule for every unknown harness" with no proven launch, and it is later. The fallback is a step of the one road, so the reading holds.
4. P25 text (PRINCIPLES): model access settings. A11 widens it to harness config. F4 is judged against A11.
5. The readers premise was re-run: 0 hits in factory, .claude, measure, .github, CLAUDE.md and AGENTS.md. Control: same grep plus `|journal\.py` over forge/tools, 7 files.
6. W-408JGZ is absent at cbd51c9 (`git show cbd51c9:forge/owner-words.yaml | grep -c W-408JGZ` -> 0) and present at HEAD.

## Trail

- Read: the draft (whole); the plan, sections 1, 2, 3, 4, 13-16; owner-words W-391..W-408JGZ; part 3b C4-1 (edges, project differs, free agent), C4-5 (whole); part 4-2 A11, A12, A19; frame Tool names (D-40) and AR lines; PRINCIPLES P25; factory/RULES.md (all headings); refs.py Forms, card_line_findings, card_index; refs.json card_id and the part 4-2 row; plan.json source rows; part 2 C0-4 Delivers; OB-1 r2 OB-P10 and its HP-1 lines; PN-2 passages on C4-5/C4-1.
- Commands, outputs as given: a script in `/tmp/claude-0/s/162320899550/scratchpad/t-9792JGZ-1/olds.py` -> HP-P1..P13 each count 1. `ov2.py` (Olds in the «» and "" forms over 20261208-*.md) -> 2 overlaps, both HP-P9 (rewalk-fixes RF3b, spec-walk-p2a1), both already applied (`grep -c` of their News in part 3b: 1, 1). `git rev-list --count origin/main..cbd51c9` -> 211. `python -B forge/tools/refs.py check` -> `refs: green`.
