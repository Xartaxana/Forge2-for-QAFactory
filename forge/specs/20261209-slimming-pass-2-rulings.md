# Slimming pass 2: the conductor leaves, and what else goes (L-199HOU, W-419HOU) -- rulings by the Architect, 09.12.2026

source: the owner's word W-419HOU; work list L-199HOU; decisions D-54HOU, D-55HOU; the rule of the pass is D-52HOU's (slimming draft, section 1).
handoff: this file, whole. It is a ruling, not a passage draft: the Lead has designers turn sections 2 and 3 into exact Old/New by part (each draft under 40,000 bytes), one critic pass per draft as a plan, then the apply. A designer adds no design; a row whose card text shows a gate, security or a cited owner's word that this file did not see comes back to the Architect as one line.
recon: ten read-only scouts, 09.12.2026, one per card group plus one map of the conductor's holders; their anchors were grepped by them. The Architect read the sentences of every row of section 3 and the conductor's defining texts (C4-1 seam, C4-3 DISAGREEMENT), not each card whole. So the lists are `estimate, not verified` for completeness: the designer reads its cards whole and the critic counts.

- project differs: n/a for the conductor (package-internal: who classes her words and who asks at a dead end); a project with one stand on two machines, a huge replay script, a slow test suite: named in section 3 at its row.
- free agent: no. A free agent has no conductor: it reads her words itself and asks her when stuck. After this pass the factory does the same with one launch less.

## 1. What replaces the conductor

The conductor was a separate launch with its own page, called (a) to class her free-words answers and (b) at dead ends. Both go to who already holds the work.

**(a) Her free words (W-401JGZ keeps its rule; its executor changes).** An answer that is not a tool-written option is given verbatim to the performer of the stage that produced the question (the stop's stage performer; `reds` for a G5.P draft; `report` at G6.P), relaunched once with it. That performer classes her words by the `questions` page, which takes the class table from `conductor.md` (OPTION, FIXES, REOPEN, STOP, REMARK; a doubt between classes -> one follow-up naming both), and writes one `decisions` row `by: <its stage>` (`decision: disagreement`, `option` the class, `reason`, `from` the question, `target_stage` when it is REOPEN). Then:
- FIXES: it revises in the same launch (one launch where there were two); a document stop is asked again after frame 2c ORDER.
- REOPEN: it writes the row and ends; `run_stage.py` relaunches `target_stage` with her words verbatim.
- STOP: `run_stage.py` moves to `stopped`. OPTION: `run_stage.py` runs the option as if chosen, her words riding it. REMARK: the row, the words reach the executor verbatim, G6.P prints every remark (as today).
- No `decisions` row at that launch's return -> read as FIXES done by that performer: the stage's exit gate judges the result as at any exit. No state of its own, no second classing launch.
- Unchanged: free words never become `allow`, `accept`, `factory_does`, a pass or a waiver; those count only from `--option` or a reply that is the label alone. With no story open (the registration answer file) free words are refused with the door, as today.
- Code checks of the row: `from` names a live question whose answer holds free words; `target_stage` is a stage of the route at or before the asking one. Nothing else: the class is judgment (P22, P27).
- Her request to change the factory -> the performer that received her words writes the `factory_findings` row `kind: person_words`; with no story open the session calls `collect.py words` (C4-9) itself.

**(b) Dead ends (`no_move`).** One road for every case the conductor took:
- The LAST allowed relaunch of a stage for the same debts (the `refusal_relaunch_max`-th) carries one more line in its relaunch block: "this is the last relaunch for these debts: meet them, name a reason, or ask the person what blocks (`ask.py ask --form critical`)". Asking is the performer's craft; it knows what it tried.
- Still refused after it, or any other `no_move` (a state the data lacks, a launch error, a second cut on the same set, a second test timeout on the same obligations, a third break of one work, a model that is not available, explore's X3 or X5 debt left open): `run_stage.py` moves to `stopped` and puts one question of form `dead_end` (the form `conductor` renamed): text filled by code -- the stage and group in the route's words, each open debt by its rule's plain name with the refusal text verbatim, what was tried from the journal (relaunches, cuts, their results); options `retry` (her words ride it to the stage's performer, one relaunch past the threshold), `go_on_without` where the debt's rule allows a pass, `stop`. Her free words here take road (a).
- `mode: comparison|night`: no question; `stopped` with the debts named in the report (as every other stop there).
- A launch error stays as it is: `no_move` with the error text, never another launch.

**(c) Each other thing the conductor did.**
- Split a group when a role cannot hold it: goes. Over the window `context.py` already hands the rows by reference and the role reads what it needs (C3-2; that mechanism is kept for this reason). A role that still cannot work says so as a `critical` question or a named reason; it is a dead end like any other.
- An `other` reason routed up ("next critic gate, else the person at the next stop, else the conductor"): the last "else" reads "else it stays provisional and is named in the report".
- The story cap at 100 % (W-380, "the conductor first"): W-419HOU is the later word. The running launch finishes or meets its own cap (A1, the fuse of W-223); no new launch starts; then the `dead_end` question with the cap named (options: raise it by her number, stop). In comparison and night: stopped, named. This is told to the owner as a change of W-380.
- A1's ladder: rung 1 (relaunch with the debts by name), then the `dead_end` question; the rung "conductor" between them goes. "Raise words with no number" -> road (a).
- A28: the ways `conductor` leave the cause rows; `tried` written by code for a `dead_end` question lists what the journal shows.
- A29: "killed three times on one work -> the conductor seam, then `critical`" reads "-> the `dead_end` question". The launch kind `conductor` leaves the kinds file, A12's tools row, the lease text, C2-8's count of contexts.
- A27: the scaffolding for "conductor page absent" (`conductor not built`) goes with the page.
- Writers: `decisions` rows `by: conductor` -> by a stage performer in a launch that carries a free-words answer; `reason_verdicts` "from `critic.py`, `ask.py` or the conductor" -> the first two.
- Gone whole: `factory/craft/conductor.md`, `<story>/runs/conductor-<n>-in.yaml`, the `factory_findings` kind `conductor_fallback`, C4-1 K5 (returned nothing twice), the option `agent_path` of the seam (C4-1's `start --route none` road stays as written for a missing route, profile or capability).

**Holders (the scout's map; counts are lines naming the word, by Grep -i):** frame 16 (sections 1, 2a, 2b, 2c, 2d, 3, 4, 5, 7 F60, revisions note); part2 C1-1 1 (a trail, stays); part2b C2-8 2; part3 8 (C3-1, C3-2, forks F42, F43, frame gaps); part3b 20 (C4-1 9, C4-3 6, C4-9 3, C4-13 2); part4 14 (section 1 3, A1 6, A3 3, A4 1, A6 1); part4-2 6 (A11, A12, A13, A14 3); part4-3 5 (A36 3, small choices 1, fix round r3 1); part7 A27 6; part8 13 (section 1, A28 7, A29 3, F142, readers); part10 4 (A34 1 a ledger row, A35 3); factory/RULES.md 5 (Refusals and doors; Text shown to a person; Contracts between code and roles 2; Universality); forge/specs/reports/factory-design.md 1 (a link anchor to the C4-1 heading: the heading loses "conductor seam", the link follows). Implicit routes with no such word: part5 (`no_move` on a second replay timeout), the tests-row-gaps and spec-walk-p4 texts where applied. Unapplied drafts (139 lines in 25 files) are rebased by their appliers. Revision logs, trails and fork records of past rounds stay as history.

RULES rewording, one sentence each: "a free answer goes to the conductor (P22)" -> "a free answer goes verbatim to the performer of the asking stage, which classes it (P22)"; "it calls the conductor through one seam" and "goes through the one seam to the conductor" -> "it stops with one question to the person (`dead_end`)"; "the conductor's seam when no role owns the state" -> "the `dead_end` question when no role owns the state"; "or by the conductor" (writer of a decision) -> "or by the performer that received her words".

## 2. Estimate

`estimate, not verified`: C4-1 loses the seam (input file, launch, return handling, fallback, K5), one launch kind and one page; it gains one question form filled by code and two row checks: about 200 nonblank Go lines less, so C4-1's base for the signal of L-193JGZ reads 1,400. A story with one free-words answer costs one launch less.

## 3. Cuts beside the conductor (each sentence read by the Architect, P2-6 and P2-7 with their cards; no owner's word behind any)

| id | card | what goes | anchor | what stands |
|---|---|---|---|---|
| P2-1 | A28 (part 8) | the ways-out check: the table of ways per cause and `ask.py`'s refusal of a `critical` question until `--tried` holds an entry per way | "refuses when a way of the cause has no entry" | `--tried` stays as free words shown first in the message; "try before asking" is the `questions` page's rule (BOOT provision 7), judged where a critic reads the stage; a refusal that stops an agent from asking hinders acting (BOOT provision 4). The cause ids stay as labels |
| P2-2 | A30 (part 8) | spend and wall warnings: keys `story_spend_warn_tokens`, `story_wall_full_warn_s`, the value written by code at twice the baseline, the `spend_warning` lines at each further 50 % | "written by `knowledge.py` at 2x that project's C0-5 baseline mean" | the spend and time figures stay in the journal and on her dashboard (W-236, W-241); the card's own invariant says these lines never cut, refuse or stop |
| P2-3 | A1 (part 4) | drift signs: rows `drift_read_factor`, `drift_turns_without_row`, the journal `drift` event | "never a refusal or cut" | nothing; the caps and the turn watchdog (W-223) stay, and the 80 % warning stays (it lets the agent write down what is done) |
| P2-4 | A22 (part 4-2) | shared probe runs: several probes in one run, per-test attribution, the invalid-probe rerun | "Shared runs (plan v1.10 F19)" | one probe, one run. Project differs: a slow suite pays more wall time per probe; sharing comes back by a measurement, not before one |
| P2-5 | A25 (part 5) | a replay script over `replay_max_bytes` kept by reference: `stored: reference`, the re-hash, its branches | "a limit guards only the factory's own store, a link in place of a copy" | always a byte copy with its sha256, any size (as C3-1 now stores any size whole) |
| P2-6 | A29 (part 8), read by the Architect: (b), LOCKS AND ORDER, S1-S7, EDGES, (c) | the reset run by `next` inside the lock order: S5 (iv), S6, S7, the state `resetting`, the dead-resetter takeover, the reset's own timeout and `runs` row written by the launcher, the "record busy after the reset" branch, and the edges that exist only for them | "Run the reset with NO lock held" | the states are `known` and `unknown` only. An `unknown` unit with a reset command: the next stand launch takes it as the SOLE holder (as S5 (iv) did), the state stays `unknown`, its block says "stand state unknown after <torn run>: reset it with `stand.py reset`, then rerun <tests>"; `stand.py reset` (the holder's own call, like any run) runs the project's reset command and sets `known` on exit 0. A performer that dies or fails there leaves `unknown`: the next launch gets the same block; one that cannot reset asks `stand_unknown` itself. No reset command -> the `stand_unknown` question by code, as S5 (iii) today. Kept whole: the lease and its units (W-402JGZ), marking `unknown` FIRST at every drop, "no green from a run started on a stand of unknown state" (the state is read at the run's start by `run_tests.py`), the busy road and its question, the other-host rule. Project differs: a reset that takes long is bounded by the launch's own caps (A1), not by a second timer |
| P2-7 | C4-14 (part 3b), card read whole by the Architect | the swap's second road: the folder T (`factory.retired`), the state `rolled-back` with its renames (b'), the undo chains for (a), (b), (b'), the table of cut points replayed at the next install, `previous_tree` in the receipt | "Cut points -> next install: during 5 -> I, P: R6b" | SWAP in three moves: remove an older V; P to V; I to P. P or V is a package at every point (the invariant K3 tests, kept). One undo: I to P fails -> V back to P; that fails -> the folders printed as they stand with the door (R7b). A leftover I (a cut install) -> R6b and `--after-cut` removes it, as today. No P and a V (a cut after P to V) -> the state `new`, V untouched, as today. Rolling back -> install from the older release copy (door of R4b); V stays on disk as the copy she can name. Kept whole: SOURCE, TARGET, the in-flight check with her `install_over` answer (F-INS2), COPY with the tree compare, the receipt, R1-R9, the fence. Project differs: n/a -- package-internal |

## 4. Kept against a scout's proposal, with the reason

- C3-5 `docs_build.py facts` (numbers by code): it is what makes the report's numbers equal the record (RULES: one packet from one source); the factory's gain over a free agent.
- C3-2 rows by reference over the window: it replaces the group split (section 1 (c)).
- C4-6 `dashboard.py` and the usage fields: her words W-236, W-241.
- C4-12 the cap of ten questions: BOOT provision 6. A28's follow-up cap and question identity: they guard her time ("asked once", provision 7), and the gate readers draft just landed on that identity.
- C3-7 / C4-8 the look before a retry of an `unknown` outward item: it prevents a double post outward.
- C4-13 probes and stale marks, C4-10 / C4-11 decoded views and the residue scan: security.
- A29 claims and their liveness (rewritten today under D-51HOU), the stand lease by unit (W-402JGZ), the wait question.
- C4-2 / A13 the fix-round bound and A25's rewrite bound: loop bounds.
- C4-4 `runner-forms.yaml`, the capture context fields: they feed G4.2 and G6.2.
- C4-13 / C4-12 the agent-led path's rows: W-403JGZ.

## 5. Nothing left open at the Architect

- A29's stand reset and C4-14's crash road were read (A29 (b), (c) and the lock order whole; C4-14 whole) and are ruled as P2-6 and P2-7 (D-55HOU).
- Smaller candidates the scouts named and this file does not rule (one branch each) are listed in the queue file, section L-199HOU. They are dropped from this pass with a reason: each costs less code than a spec round costs, and the per-card signal of W-418JGZ (a card past twice its estimate goes to the owner) catches a card that grows. No executor is owed for them.
