# INS-1 install and entry draft r0 -- plan review (critic t-9829JGZ, 08.12.2026)

Reviewed: forge/specs/20261208-ins1-install-entry-draft.md at 2d10deb24c30 (spec parts, COORDINATOR.md, RULES.md unchanged up to HEAD 0636674). Judged against the Lead's rulings in the draft head (F-INS2 (a), F-INS3 (a), F-INS4 (a)). F-INS1 closed since as (c) by W-414JGZ; its absence is not counted.

## Verdict lines
- INS-P1 frame 1: fit -- Old once (frame); New reads in place.
- INS-P2 frame 4 index: fit -- Old once; the row's form matches C4-12/C4-13 siblings.
- INS-P3 frame 6: fit_with_fixes -- Old once; reader-while-absent misses the hooks (F11).
- INS-P4 frame 8: fit -- Old once.
- INS-P5 A19 Delivers: fit_with_fixes -- Old once; refusal branch wrong (F5); "two head lines" quote one text (N2).
- INS-P6 A19 AR-16, two Olds: fit_with_fixes -- each once; RULES Text shown to a person not walked (F7).
- INS-P7 A12: fit -- Old once.
- INS-P8 C4-5 edges: blocker -- Old once; the fence's door cannot be taken (B2).
- INS-P9 A19, three Olds: fit -- each once.
- INS-P10 C1-8 (8): fit -- Old once.
- INS-P11 doors, four Olds: fit -- each once (part 3, 4-2, 6, 3b).
- INS-P13 C0-4: fit_with_fixes -- Old once at HEAD, but HP-P16 holds the same Old (F4).
- INS-P14 COORDINATOR Release: fit -- Old once; the line's case is B-215, not an owner word, so the Lead may reword it.
- C4-14 card: blocker -- swap and rollback not safe on failure (B1); in-flight states (F1); receipt (F3).
- Tests: fit_with_fixes -- every passage names a row or a reasoned none; `--over` empty has no expected value (F2).
- one road: fit_with_fixes -- one command, one sentence, the arm installs the same way; `--over` is a second road for the person's word (F2).
- factory node (`project differs:` / `free agent:`): fit_with_fixes -- both present; a non-git VCS is `not said` (F9).
- VARIETY: fit_with_fixes -- an unlisted stage state passes silently (F1).
- readers: fit_with_fixes -- blind-spot search reproduced; C4-9's passport reader missed (F10); base: origin/main d19be45e is an ancestor of HEAD, not equal (base is origin/main: no; spec files unchanged since 2d10deb).
- DUPLICATION AND CONSISTENCY: none found: grepped the reinstall-door class, `.gitignore` writers, `install.json|factory.previous|factory.incoming|factory install|.light-factory` over the reader roots.
- CODE QUALITY: n/a -- plan gate.
- Truncation: none found -- 144 lines, sections 1-9 whole; backticks, guillemets and quotes balance on every line (script below).
- class completeness: START.md card (A19: P5, P6, P9 walked against HP-P11..P13, OB-P10, GK-P23 -- no Old overlap); reinstall doors: four in the spec parts, all in INS-P11, plus OB-1 and OB-2 drafts under DN2 (positive control: the four hit); Go follow-ups: applied at 3b4f30b, C1-8 (8) in part 2 is the Old INS-P10 finds; HP-1c (HP-P16) not walked by the draft (F4).
- probe: none -- plan gate, no code.

## Findings

**B1 (blocker) -- the swap and rollback can lose the copy in use.** C4-14 Delivers 6. (i) Rollback: "install removes the package place after the copy verifies", then renames `factory.incoming/`. A recursive remove is not atomic: on Windows a hook process or a scanner holding one file of the package place makes the remove fail midway, leaving a half-deleted copy in use; R7's "the copy in use restored" cannot hold, against section 1 Q5 "On any failure the copy in use stays". (ii) No package place: the steps say "removes an older `factory.previous/`" first and "with no package place yet, one rename". After a cut between the two renames (edges), `factory.previous/` holds the last good copy; the next install takes `--after-cut`, copies, and if it removes `factory.previous/` before its one rename and that rename fails, R7 removes `factory.incoming/`: both copies lost, against the edge's "invariant: never both copies lost". Fix: every branch moves the copy in use aside by rename (rollback included), removes only after the new copy is in place, and never removes `factory.previous/` while no package place exists; K3 gains the rollback and no-place faults. Owner: designer. failure_class: capability.

**B2 (blocker) -- INS-P8's door cannot be taken outside a launch.** The fence refuses "from any launch kind or no launch env" with door "write what needs changing as a `factory_findings` row (`record.py add`, C3-1)". With no story open there is no record to add to; part 3b C4-1 and C4-9 give that case its road, `collect.py words` (her words verbatim, no story). A person's request to change the factory is kind `person_words` (RULES Refusals and doors 2), whose one writer is the conductor (part 3 C3-1 kinds list), not a session's `record.py add`. Input: the session, no story, writes `.light-factory/factory/data/x.yaml` -> refused with a door no command completes; K11 opens it and fails. Fix: the door names the existing roads by case (in a launch: `record.py add` kind `other`; between launches or no story: her words through the conductor or `collect.py words`). Owner: designer.

**F1 (fix, blocking) -- in-flight check fails open on unlisted states.** Delivers 4 refuses on `open`, `in_critic`, `fix_round`; frame 2a also holds `waiting`, `refused`, `stale`, `shortfall`, `no_move` (relaunch states), and anything else passes. The draft's own error direction is "toward NOT replacing". Fix: classify all twelve 2a states by name; an unknown state value -> R5 naming it; K4 rows follow.

**F2 (fix) -- `--over` is a second road for the person's word.** Frame 1 P13: "a person's word, never the launching model's, passes any gate". A session following START.md can type `--over "ok"` itself; nothing ties the words to her (C4-3's trusted-answer road; HP-1b's project-scope `critical` question is the pending one road outside a story). The Lead ruled `--over` (F-INS2 (a)); the decision on its carrier is the tier above's. Also the battery "`--over` words empty" names no expected outcome (a silent value). Fix: name the carrier (START.md: the session passes only her verbatim words, the receipt records `speaker`), and the outcome for empty words.

**F3 (fix) -- receipt and output disagree with the files.** Rollback keeps `factory.previous/` "as it is", yet the receipt's `previous` is "the replaced copy's receipt `source`" and the output prints `previous: <source> kept at <work_root>/factory.previous` -- false after a rollback (the replaced copy is gone). Delivers 4 puts the `--over` words "onto the first line", but line 1's format in Delivers 9 has no slot. The receipt's write order (after the swap) and its write failure are unsaid.

**F4 (fix) -- INS-P13 and HP-P16 share one Old.** HP-P16 (6b4566fad350, node HP-1c, L-178JGZ) has the Old «`prepare` (clone, fill prompt, stand precheck; `--dry-run` prints the plan)», byte-equal to INS-P13's. The draft says no file holds HP-P16 at HEAD; git does. Whichever applies second finds its Old 0 times. Fix: write the combined New for both orders and add a DN for HP-1c. Seam: HP-P16 byte-copies the registration fragment, whose hook command is the source project's installed `os.Executable` (absolute); after INS-P13 the clone has its own copy -- say which one the clone's hooks run.

**F5 (fix) -- INS-P5's refusal branch sends a working runner to the agent-led path.** "a refusal -> its door, the agent-led path reading this copy meanwhile": on R5, R6b or R7 an installed copy exists and runs; A19's agent-led trigger is "automated runner unavailable". Fix: on a refusal with an installed copy present, follow that copy's START.md; the agent-led path only where no copy runs.

**F6 (fix) -- R4 misses one overlap and fits a wrong door.** A `work_root` resolving inside the release tree (project = the release's parent, `work_root: factory`) puts the package place and `factory.incoming/` inside the source: copy into itself. R4 checks only the project folder inside the source. R4's second arm (source in `factory.incoming/`) gets the door "name a project folder outside the release copy", which does not help. Also `factory.previous/` that is not a package is removed unchecked (R9 checks only the package place), against the error direction.

**F7 (fix) -- the second AR-16 exception skips RULES Text shown to a person.** That line puts every text a person reads, a relayed refusal included, through the one question form; section 1's list of RULES lines touched omits it, and the frame AR-16 line names no exception. The A19 bullet that now holds both is titled "on the no-runner road". Name the line in the change check; adding a frame exception is the tier above's.

**F8 (fix) -- RULES lines cited by wrong position.** "Delivery and reporting 6" is the eighth bullet ("Nothing the factory writes or names is tied to one machine"); "Writing factory code 13" is the twelfth (subcommand table). That bullet also asks for the one path resolver for printed paths; the card does not name it.

**F9 (fix) -- `project differs:` silent on a non-git VCS.** `.gitignore` is written whatever the VCS; for Mercurial, SVN or none, what keeps 19 MB out of her history is `not said` (RULES Universality 5). "Deletes the lines" works; deleting the file re-creates it each install.

**F10 (fix) -- missed reader.** C4-9's passport (Q12, collector draft: "install date, package modified") reads what `install.json`'s `at` holds; the readers list says install is the receipt's only reader. Say whether the passport reads it (Continuity 2).

**F11 (fix) -- hooks while the package place is absent.** Between the renames, after a cut, or in a rollback, the registered hook command (`os.Executable` of the installed copy, C1-8 amend) does not exist; what the harness does then is its own (fail-open likely: estimate, not verified), so `outward_write` and `secrets` may lapse. Frame 6's row names only the session. Name the residual and its net (X5 at exit).

**F12 (fix) -- F-INS1 (c) layout.** W-414JGZ: a separate release repository. If it holds the package at its root, the release's `.git/` lies in the package root and "the whole tree" is copied, nested repository included; R3's door assumes `<release>/factory/`. State that VCS metadata is never part of the package, or bind the layout.

**N1 (note)** -- the head says 15 Olds; there are 19, each found once.
**N2 (note)** -- "two head lines" but one quoted sentence.
**N3 (note)** -- DN2 is a line for appliers with no executor; propose the Lead put it into OB-1's and OB-2's fix rounds as a passage.
**N4 (note)** -- the R9 door "move that folder" is the person's in a terminal; the fence refuses it from a session.

## Seam and class notes
Owns touch `outward_write.py` and `START.md` by one clause each, beside HP-1a's clauses; additive. INS-P5 lands inside A19 Delivers ahead of HP-P11's span; order holds ("after the version line").

## Spot-checks
- Each Old counted by a Python `str.count` over `forge/specs/2026112*-spec*.md` and forge/COORDINATOR.md: 19 Olds, each 1 hit in one file (positive control: the same script finds every passage's Old).
- Blind spots: `rg -il "install\.json|factory\.previous|factory\.incoming|factory install|\.light-factory"` over forge (less specs, owner-words, worklist), factory, .claude, measure/tools, .github: 0; control `secret-patterns` over forge: 5 files. `START.md`: 1 (forge/board/plan.json). Reproduces the draft.
- `.gitignore` over spec parts: 4 lines in 3 files; `work_root>/.gitignore`: only this draft. Reproduces.
- C1-8 `PATH` and hook-path sentences: 1 hit each, part 2 only. Reproduces.
- No runtime write into `factory/` in spec parts or drafts (`(writes|into|...) \`factory/...\``: only C1-8's build lines, positive).

## Trail
Read: the draft whole; factory/RULES.md whole; frame sections 1, 2a states, 2e-2g, 4 header, 6, 8; part 2 C0-4, C1-8; part 4-2 A12, A19; part 3b C4-5 Delivers/edges/test, C4-9 Delivers/edges; part 3 C3-1 `factory_findings` kinds, C3-6 `work_root`; forge/COORDINATOR.md Release; forge/PRINCIPLES.md P8, P13, P15, P25, P31; factory-design.md sections 1-3; HP-1a (HP-P10..P18), HP-1b head, OB-1 (OB-P5, OB-P10, `on_unknown` door), OB-2 door, GK-1 (GK-P21..P24); HP-P16/P22 at 6b4566fad350; owner words W-394JGZ, W-404JGZ, W-414JGZ; worklist L-174JGZ; FR-254 carry row.
Commands: the Old counter (scratchpad t-9829JGZ-1/olds.py); balance script; the rg/grep searches above; `git log`, `git merge-base --is-ancestor origin/main HEAD` (yes, 275 commits ahead).

Closing verdict: unfit -- 2 blockers (B1, B2), 12 fixes (F1 blocking), 4 notes; failure_class: capability.
