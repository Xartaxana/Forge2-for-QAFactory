# History taken out of 20261125-forge2-light-factory-spec.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revisions
- r1 (t-1916): 22 fixes of t-1915, card bodies moved out -- see commit 12a00c2c8
- r2 fix 1 -> due at first `exit`; debtor leaves the missing part; `group`; D2 G1-only -> 2a, 2b, 2c, 3
- r2 fix 2 -> section `expectations` keyed by requirement id; ids kept -> 2a, 2b, 3
- r2 fix 3 -> preview before the critic; D1, G6.1 `after_critic` -> 2c, 3
- r2 fix 4 -> moves: `after_critic` debts, G4.5, conductor target, no-critic fixes; F60 -> 2a, 3, 7
- r2 fix 5 -> `passes` only by `ask.py`, `probes` only by `critic.py` -> 2a, 2c
- r2 fix 6 -> section `reason_verdicts` for X6, `dashboard.py` -> 2a, 2c, 2f, 3
- r2 fix 7 -> named reason "executed by agent, no evidence" -> 1, 2c
- r2 fix 8 -> comparison|night roots only from launch-time knowledge -> 2e
- Lead at r2 acceptance -> part forks F41 (`when` values), F42 (`check_group`), F43 (`decisions`), F60: option (a); bodies in P2b, P3b -> 2a, 2c, 4, 7


## 9. Trail
- r1 read: verdict whole; r0 whole; plan v1.2 523-900, 1076-1092, 1224-1283, 1337-1563; `architecture.md` 66-72, AR-6/8/9/11/15/16/18/20/22 (Grep -A3), 176, 191; P5, P15, P18 (Grep); part 2 headings, F15-F23, 182-197.
- `facts:` used: r0 39683 bytes (8cc6b5192); 22 fixes; plan 479074d60; part 2 forks from F15 -> mine from F30.
- Size: measured by the Lead at each acceptance (journal `accepted` lines of t-1916, t-1920).
- Not read: the original plan's established-facts sections and the unread transition into its caps section.
- r2 read: t-1919, r1 whole. Closed small: one live `expectations` row per requirement; latest verdict decides.

## Forks and small choices, moved after their choices were stated in the cards (pass 3, L-203HOU)

## 8. Small choices closed
- Only `factory/` ships, copied into a project's `<work_root>/factory/` by `factory install` (C4-14), the same for every harness; first harness Claude Code (Codex phase 9). Ids `<PREFIX>-<n>`, obligations `<CHK-n>.<k>`; global `seq`.
- `work_root` default `.light-factory`, out of X3; G4.4 on the stage's files only.
- Data rows: `marathon_minutes` 20, `refusal_relaunch_max` 2, `case_returns_max` 2 (author launches naming a case chain, never `returns` rows; a return of a spent chain is not open, C4-1 `open`; W-415JGZ, R18).
- Secret table owned by C1-5 (first reader in phase 1); `ci.yml` runs `ci.py <job>` per `ci-jobs.json` entry.
- `q-bug-or-not.md`, `export-cases.md`, `export-bugs.md` and one per document: default forms in `factory/templates/` (C3-5), never filled by code.
- Forge documents may be Russian; `factory/` English-only (C1-2). 37 cards vs about 45 plan nodes.

## 7. Forks

Status: F1-F4 open for the owner; F5, F6, F7, F13 taken by the Lead by the recommendation until the owner's word (plan "Reshila sama"); F8, F9, F11, F12, F14, F30 by recommendation; F10 decided by D-40 (W-386, W-387); F31 moot under D-40 (A19 r2). Forks of the parts (F15-F23, F41-F43, F50-F52) and F60: option (a) by the Lead; texts in parts 2 and 3.

**F1** (owner question 1): sources overview and understanding: (a) one document, one stop; (b) two, one more wait. Rec (a). C3-5, C4-3.

**F2** (question 2): manual-pass report with "bug or not" when cases failed, else with the test report: (a) so; (b) own stop. Rec (a). C3-5, C4-3.

**F3** (question 3): retro: (a) none in phase 4, numbers on the dashboard; (b) optional. Rec (a) until phase 8. C3-5. Closed by W-239: no retro in any phase.

**F4** (question 4): document language: (a) knowledge key, default English; (b) always English. Rec (a) (axis 10). C3-5, C3-6.

**F5** (plan phase 0 vs `experiments/ao3-wrapper/factory-vs-free-agent/RUN-INSTRUCTIONS.md:37`, no ao3 truth): (a) phase 0 builds the ao3 truth table from the 24.11 hand-verified claims, owner confirms disputed rows; it is FROZEN before any craft page or seeded set is written and its bugs are never seeds; (b) hand verification after each run; (c) ao3 measures traceability only. Rec (a). C0-3, C0-5, C2-6, C4-7.

**F6** (runs per measurement; answer "two"): (a) two factory + one free per project, baseline two free; (b) three + one. Rec (a). C0-5, C4-7.

**F7** (P18 vs "price per agent and story"): (a) files hold tokens by model and time, money at display from a rate row; (b) money column -- breaks P18. Rec (a). C4-6.

**F8** (finite fix rounds): (a) one critic call per gate (per group at G4), two rounds; a round = fresh performer with the findings and their sections, then the critic re-checks those only; rest to the report; (b) three. Rec (a). C4-2.

**F9** (budgets): `CLAUDE.md` 12 KB, `forge/COORDINATOR.md` 20 KB (now 85 KB in 5 files), factory code 6,000 lines, gate rules 50 since W-409JGZ, raised from 45 (section 3: 40 with X7; with part 4-3's five rows: 45; with the accepted drafts' OB.1 (OB-1) and G1.5 (SF-1): 47), start load at first run; or tighter; or none. Rec these. C1-1, C1-2.

**F10** (runtime): decided by D-40 (W-386, W-387): Go on the standard library alone, one executable with subcommands, data in JSON syntax read by `encoding/json`, no YAML library (section 1, Tool names and data syntax); the forge stays in Python. The options were: (a) Python 3 + pure-Python PyYAML (then recommended, host precondition F31); (b) JSON, stdlib; (c) other. C1-3, C1-8, C1-9, C3-1.

**F11** (one file vs parallel groups): (a) one file, `record.py` lock + retry; (b) fragments merged. Rec (a); X3 per group. C3-1.

**F12** ("how checked" in page vs gate rows): (a) generated from the rules over every section the stage writes, plus critic criteria; (b) authored, rows cite it. Rec (a). C2-1, C3-3.

**F13** (1v common rule 1 vs FR-12): (a) the C3-5 page examples carry no internal names, judged with their craft page (C3-5 K3); wording by G6.C; D3 refuses by id only; (b) refusal on name tokens -- a phrase list. Rec (a). C3-5, C4-2, C4-3.

**F14** ("for now local" vs CI): (a) Actions once pushed; until then `ci.py` runs `forge/ci-jobs.json` pre-push; (b) local only. Rec (a); push by the owner's word. C1-6.

**F30** (fix 16; plan 1а rule 10 silent on who labels refusals, `refound`, `working_file_opened` in a measuring run): (a) the Lead, from record and journal, before scoring -- Lead time per run; (b) a fresh critic, the Lead samples -- one more agent call; (c) left `unknown` -- rule 10 unmeasured. Rec (a). C4-6, C0-4, C4-7.

**F31** (fix 20; was `axis 8: narrows`): a host without Python 3 -- moot under D-40: the factory needs no runtime on the host, its executable ships per system at a release (C1-8). What stays: a system with no shipped binary, or one whose protection blocks an unsigned binary (not measured, D-40), gets one question and the agent-led path (A19 r2). The options were: (a) a declared precondition with door "install Python 3" (then recommended; A19 r1 on the owner's 20:50 Q6); (b) a second writer in another runtime (AR-14, P31); (c) a packaged binary, "does not load here, untestable" -- D-40 took (c) after the probe ran it on clean Windows and macOS machines (`measure/runs/20261208-language-probe/result.md`). A19, C1-8.

**F60** (r2 fix 4; F8 vs the re-check after an `after_critic` refusal): (a) in the F8 count, spent -> `no_move`, the `dead_end` question (D-54HOU); (b) outside F8, up to `refusal_relaunch_max`. Rec (a); taken. C4-1, C4-2.
