# X5 record reader draft (L-161JGZ, XR1-XR20) -- plan review, critic t-9857JGZ (09.12.2026)

Subject: forge/specs/20261209-x5-record-reader-draft.md at 0e214545512c (designer t-9855JGZ; Lead rulings Q1 (a), Q2 (a), Q3 (a)).

## Verdict lines

- x5-record-reader-draft: blocker -- one blocking finding (F1): the X5 join between a diff path and an `outward_writes` row misses every path under no granted root, which is the draft's own K2 example, so a revocation after the write does not keep it there; failure_class: recon. 8 fixes in total, 1 blocking.
- (1) D-41 and D-47HOU kept: fit -- X5's `at` for a path write reads only `outward_writes` rows through `record.load` and `permitted` (XR12). The D-47HOU pre-send clause sits outside XR6's Old and is untouched. X5's enumeration through C3-4's `observe` touched set is S10, which is L-192JGZ's class and out of scope.
- (2) C3-1 one writer, the hook through `note_write`: fit_with_fixes -- `record.py` stays the one writer, `note_write` holds the lock, and an absent or unreadable record keeps the hook's closed refusal with C3-1's own doors. Fixes F2 (a row the hook never allowed) and F7 (a `stage` value defined nowhere).
- (3) edges: blocker -- no allow row -> refused as today: fit (XR9, XR19). Two writes of one path -> two rows: fit (XR6, XR9, XR19). A revocation after the write keeps it (C4-3): fit for a path under a granted root (K18 `src/a.py`), fails for a path under no granted root (F1).
- (4) Olds and News: Olds fit -- each of the 20 Olds occurs exactly once at HEAD. News coherent: fit_with_fixes (F3, F4, F5, F6).
- (5) readers: fit -- the measured reader set matches section 5. Siblings: fit_with_fixes (F7: two neighbours in the same artifacts are left as "similar" with no executor).
- tests (Q5): fit_with_fixes -- one test line per passage, no duplicate row. K18 lacks the outside-root case that would have shown F1 (F1 adds it).
- one road: fit -- no project, language or host branch. The host varies only through its profile (axis 8), and no data row is narrowed.
- factory node: fit -- `project differs:` and `free agent:` are answered (section 1). The free agent keeps no record of allowed writes.
- VARIETY: fit -- an UNPROVEN `outward_write` point, or the agent-led path, writes no rows, and X5 keeps the latest-`seq` floor (no block, no silent pass).
- duplication and consistency: none found -- `note_write` reuses `permitted` and the C3-1 lock, with no second reader of `permissions`. Grepped `note_write|outward_writes|OWR` over the spec parts: 0 hits (control: `knowledge_writes`, hits in part3).
- code quality: n/a -- plan gate, no code.
- class completeness: walked the D-41 class (S0-S10, sends S1-S4 and S10 to L-192JGZ per Q3 (a)); the path-form axis across producer and reader (F1); the hook-verdict axis per event and across hooks (F2); the "inside the roots" wording across XR2, XR17 and XR19 (F3); the neighbours frame 2a Readers and C4-6 kinds (F7).
- probe: none -- plan gate, no new behaviour in code.

## Findings

**F1 (XR2, XR6, XR8, XR12, XR13; blocking).** `note_write` stores `path` "as `permitted` compared it ... stored as held" (XR6). For a path under no granted root, `permitted` holds her literal as a root, so the stored form is that literal plus segments (C4-15 `Abs`: "led by a granted literal -> that literal plus segments"). On the other side, X5 enumerates path writes from C3-4's touched set, which is the paths of `observe` events (part4 A2 edge; C3-4). C4-5 journals those paths as follows: "under no granted root: `Rel`'s `outside: <resolved>`, never dropped". XR12 joins the two byte for byte.

Input: `FACTORY_STORY=S-9 cp out/nightly.yml ../ci/nightly.yml` under PRM-1 (her literal entry `/w/ci/nightly.yml`). OWR-1.path is `/w/ci/nightly.yml` at seq 40. PRM-1 is revoked at 45. At the exit, the diff entry is `outside: /w/ci/nightly.yml`, so no row matches. `at` falls to the latest `seq`, `permitted` returns `none`, and X5 records a debt. C4-3 says this write "keeps it". The error runs toward a debt, but the node's purpose fails for its typical row. If C3-4 instead drops such paths from X5 ("one under no granted root is not X3's"), the rows have no reader at all.

Smallest fix:
- XR6 Old «`path` as `permitted` compared it (a path under no granted root, held by her literal entry, F-PR2, is stored as held, not refused as under no root)» New «`path` the hook event's path byte for byte (`host_adapter`'s stored form, the string `observe.py` journals and C3-4's touched set lists; under no granted root `outside: <resolved>`, C4-5)».
- XR2 Old «`path` (as `permitted` compared it, C4-15)» New «`path` (the hook event's path as `host_adapter` stores it, C4-5)».
- XR8: split the clause so that a `permissions` entry keeps "her literal, F-PR2", while an `outward_writes` `path` takes "the form `host_adapter` gives, `outside: <resolved>` included".
- XR13 K18 gains «`../ci/nightly.yml` under her literal entry (F-PR2), OWR-1 (seq 40), PRM-1 revoked (45) -> met, `at` 40».
- Section 1 AR-4 line: name both producers (hook event, `observe`).

The designer may instead have X5 re-resolve the diff entry the way `permitted` does. In either case, the X5 enumeration of a path under no granted root is to be stated or cited.

**F2 (XR2, XR6, XR17, section 1 error direction; fix before apply).** `note_write(story, path)` writes a row per path, before the hook's verdict on the whole event (`host_adapter` events carry `paths`, plural).

Input: `FACTORY_STORY=S-9 cp a ../ci/nightly.yml ../ci/other.yml` with PRM-1 for `nightly.yml` only. OWR-1 is written for `nightly.yml`, `other.yml` gets `none`, and the hook refuses the command. OWR-1 then records an allow that never happened, against XR2's "One row is written for each path write the hook allows". The same happens when the `secrets` hook refuses a write that `outward_write` allowed. If PRM-1 is revoked and the path is later written past the hook, X5 meets it at seq 40. That falls outside the residual XR17 names ("after an allowed write").

Smallest fix:
- XR6 Old «Library `note_write(story, path)`» New «Library `note_write(story, paths)`». Add: «under one lock hold `permitted` for each path of one hook event; all held -> one row per path, the ids returned; any not held -> nothing written, the paths not held returned (the hook refuses the event)». Replace «One row per call» with «One call per event».
- XR17 gains «A row is the hook's allow, not proof the write landed (another hook refused it, the tool failed); a later write of that path past the hook is judged by it: the same residual».
- In section 1, drop "the row records a true moment".

**F3 (XR2, XR19; fix before apply).** "None is written for a write inside the roots" contradicts XR13's K18 (`src/a.py` under a `product` root, OWR-1). Under A2, a `product` root is a `repositories` root, and a write there outside its `test_form` needs a `permissions` row.

- XR2 Old «None is written for a write inside the roots,» New «None is written for a write the roots allow without a permission (A2: `work_root`, a `tests` root, a `test_form` match),».
- XR19 Old «a write inside the roots,» New «a write the roots allow,».

**F4 (XR5, XR3, XR7; fix before apply).**
- XR5's New sends every hook call through `note_write`. The publication allow (C4-5 Delivers, `permitted(story, "publish")`) stays a direct call. New «the `outward_write` hook (C4-5; `at` the latest `seq`: a path write through `note_write` below, which records the allow; a publication directly, journaled with its allow)».
- The door "make the write with a write tool ..." cannot be used with no launch env: C4-5 K2 says "a write tool has no line: write by a command". In XR3 and XR7, the door becomes «make the write under her live `permissions` row (a write tool in a launch; outside one a command naming `FACTORY_STORY=<id>`, C4-5 K2): the hook records it».

**F5 (XR20; fix before apply).** "only a write with no `outward_writes` row of its path (made past the hook, C3-3)" leaves out the write the hook allowed while the record was busy (XR17: allowed, no row). Old «(made past the hook, C3-3)» New «(made past the hook, or allowed while the record was busy, C4-5; C3-3)».

**F6 (XR12, XR13, XR17, XR20; fix before apply).** The door "the file reverted" has no premise. C3-4's touched set is the paths of `observe` events, so a reverted file was still touched. A2 clears only a story-created file "by removing it". Smallest fix: drop «or the file reverted» / «the file reverted or» in the four passages, keeping «a permission asked then». The alternative is to cite the C3-4 or A2 text that removes a reverted path from X5's enumeration. That is an S10 matter for L-192JGZ, so citing it may not be possible here.

**F7 (section 8 Similar; neighbours, fix in this round).** The draft makes the hook a writer and keeps its allow line with a new `record busy` mark (XR17, XR19). Two neighbours in the artifacts it edits are left with no executor. Two passages fix them; each Old occurs once at HEAD:
- XR21 frame 2a: Old «`critic.py`, `ask.py`, `dashboard.py`.» (the `- Readers:` line) New «`critic.py`, `ask.py`, `dashboard.py`; the `outward_write` and `secrets` hooks through `permitted` and `note_write` (C4-5).»
- XR22 part3b C4-6 Delivers: Old «`stop_wait`, `no_move` (fields» New «`stop_wait`, `allow` (the `outward_write` and `secrets` hooks' allow: point, `permissions` row ids, `seq`, `record busy` when so; a measurement with no gate reader, D-41), `no_move` (fields».
- Each needs one test line (C3-2 W1, C4-6 `test_journal`).

**F8 (XR6, XR2; fix before apply).** "`stage` from the launch env `FACTORY_STAGE`, none -> `none`" picks a value that no spec defines for a row's `stage`. The frame Row and `check` know only stage ids. Smallest fix: XR6 Old «none -> `none`» New «none -> the literal `none: outside a launch` (the form C4-4 gives `attempt`)», and add the same sentence to XR2.

## Seam and class notes

- The S10 seam: X5's enumeration and the `at` join now meet at one string (F1). L-192JGZ's record carrier for the touched set has to keep the form F1 fixes. The Lead should name this in L-192JGZ's dispatch.
- The C4-1 seam (t-9856JGZ, A29): XR20 touches only K14's last clause, additively.
- No shrink-only ratchet row is touched. No staying exclusion.

## Spot-checks

- Olds: a script counted each Old in `git show HEAD:<part>`: all 20 = 1, every New = 0. The parts are unchanged from 4c6d867 through 0e214545 and 80356207 (`git diff --stat`, empty for forge/specs).
- Readers: `dispatch.py context --owns <frame> <part3> <part3b>` at 80356207 lists plan.json and refs.json for the frame and plan.json for each part, which matches section 5. Base: `git rev-parse --short=8 origin/main` = d19be45e, an ancestor of HEAD, so "base 0e214545 is origin/main: no" (it is ahead, not stale).
- Names defined: `FACTORY_STAGE` (C4-1 env `FACTORY_STORY/STAGE/GROUP/AGENT/ATTEMPT`), `record_lock_wait_s` (C3-1 Lock, 10 s), `record.py init` / `check` doors (C3-1 edges), and `permitted` action `write` (frame permission enum) are all present. `stage: none` is defined nowhere (F8; control: `none: outside a launch`, 2 hits in part3b).
- D-41 and D-47HOU read with `words.py show` (kind decision, scope factory, decided_by architect).
- The draft's claim "C4-15 (in the PATHRES-1 draft)" is stale: C4-15 is placed in part3b (4c6d867). No effect.

## Trail

- Read: the draft whole. Frame 2a (Sections, Row, permission row, ONE writer, Readers), section 1 AR lines, section 3 X5. part3 C3-1 (permitted, writer-bound, Lock, check, K14, third question, test), C3-3 (outward_permitted, K14-K17, test), C3-4 Delivers. part3b C4-5 whole, C4-1 K14, C4-1 launch env, C4-3 revocation, C4-6 Delivers, C4-15 `Rel`/`Abs`. part4 A2 edges. Architect queue L-152 and L-159JGZ (reopened). Worklist L-192JGZ.
- Commands: `git rev-parse HEAD` -> 0e214545... (then 80356207 after the dispatch commit). Old/New counter script (scratchpad t-9857JGZ-1/olds.py) -> 20 lines `old@HEAD 1 new@HEAD 0`. `words.py show D-41`, `words.py show D-47HOU`. `dispatch.py context --owns ...` (output quoted above). Greps for FACTORY_*, record_lock_wait_s, `outside:`, F-PR2, revert.
