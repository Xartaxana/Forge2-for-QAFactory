# Review: clash draft K2 (stale), t-9965JGZ, critic, 09.12.2026

Draft: forge/specs/drafts/20261209-clash-K2-draft.md (r0). Base: 39cae14 (HEAD f4abdb7 adds only a journal line). Scratch tree: the Lead's named tree `scratchpad/t-9965JGZ-lead-1` did not exist (`ls`: No such file or directory), so I built my own: `git archive 39cae14` into `/tmp/claude-0/s/162320899550/scratchpad/t-9965JGZ-1`, apply2.py `--write`: `passages 35 applied 35 bad []`; `refs.py check`: `refs: green`. Control copy at HEAD: `.../t-9965JGZ-2`.

## Verdict lines
- draft K2: blocker -- P3K2-3's New says something false and goes against the owner's word W-392JGZ ("bug, rerun and the other routes in phase 6"). P3K2-4 drops the same phase-6 future. Three stale siblings are left unnamed. failure_class: recon.
- P3K2-1, -2, -5, -6, -7, -9, -13, -15..-18, -25, -27..-29 (archive paths): fit -- every path resolves (scan below).
- P3K2-3: blocker -- finding 1.
- P3K2-4: fit_with_fixes (blocking) -- finding 2.
- P3K2-8: fit -- it matches the Lead's ruling K2 Q1 (b): the range stays and its reason is written beside it. `amend:A36` 0 hits (control: `amend:A31` 2, `A35` 1, `A37` 3). No code pins "A1-A35" (0 hits; control `amend` over the same globs: 66).
- P3K2-10, -14: fit -- part3b holds 15 `### C4-` headings; frame section 4 marks C4-12..C4-14 `onboarding` and C4-15 `a leaf`.
- P3K2-11, -12: fit -- D-54HOU (1) removes the conductor; F43 gives `decisions` its `target_stage` (part3 C3-1 Delivers). `conductor` over the 18 parts goes from 2 to 0.
- P3K2-19: fit_with_fixes (blocking) -- the twin in frame section 4 is left (finding 4).
- P3K2-20, -21, -22: fit -- HP-1b's check stands in A10 (part4-2: "for `hook_registration.<place>` also the answer chose an option ..."). HP-1c stands in C0-4 (part2: the `hosts/`, `host-probe.json` byte copy; "a `no_move` journal line with `cause: host_launch` -> run unscored"). The code is not built yet (`measure/tools/arm.py`: no `host_launch`, no `host-probe`), and the build-order words are kept.
- P3K2-23, -24: fit -- A24 is a stub "merged into A26 (part 6)"; A25's STATUS reads "deferred to the last phase"; part4-3 section 6: "`forge/FACTORY.md` ... draws stages and gates; the old overview HTML is in forge/archive".
- P3K2-26: fit_with_fixes (not blocking) -- a seam with K1 P3K1-6 (finding 6).
- P3K2-30..-33: fit -- A28 (a) is AFTER AN ANSWER; B5's warn line follows in (a) and in K8; C4-7 (part3b) says "2x target, 5x ceiling; over 2x a finding".
- P3K2-34, -35: fit -- `package-agents.1.md` .. `.6.md` and `package-agents-themes.md` exist.
- class completeness: findings 3, 4, 5. Axes walked: dead `forge/specs/...` paths (relative, absolute `C:/QAFactory/forge2-repo/`, glob and folder forms), card ranges, phase and seam words, removed-mechanism words, pending-status words, elided names (`...-`, `…-`). Neighbours: the frame section 4 index, part6 B15, the C4-1 edges.
- one road: none found -- text only. No language, project or case gains or loses a road, with one exception: P3K2-3/-4 would erase the phase-6 road for the other routes (findings 1, 2).
- factory node (`project differs:` / `free agent:`): n/a -- no card's answers change.
- VARIETY: none -- pointers only. No unknown value meets a block or a default.
- K1 seams: no K2 Old touches a sentence on K1's list. Both drafts apply together in either order (`passages 69 applied 69 bad []`, both orders, dry run).
- forks Q1, Q2 vs rulings: Q1 matches (P3K2-8). Q2 (a): no passage on A27 section 5 (the part7 diff is the header only).
- probe: none -- a docs-only gate with no new behaviour; the control was the dead-path scan on the HEAD copy.

## Findings
1. **P3K2-3, blocker.** Old «| C3-2, C4-1; other routes: phase 6 |» -> New «... other routes: one `routes.yaml` row each (C3-2) |». The old row still holds:
   - C3-2 Delivers `routes.yaml` with `story` and `onboarding` (C4-12) only. It delivers no row for bug, rerun or any other route.
   - The owner's word W-392JGZ (`open`) says: "code starts with route story and the agent-led path; bug, rerun and the other routes in phase 6".
   - W-150's `open` quotes this very row: "the bug route is phase 6 (spec traceability 1.9: other routes, phase 6), not carded".
   - The plan's phase order (archive) puts "6. Other routes" in phase 6.
   
   The New points a builder of C3-2 at routes it does not own, and it removes a pointer that a registry record quotes. The digest's line ("Phase 6 has no card") is an observation, not a sign of staleness: the frame covers phases 0-4. Fix (blocking): drop P3K2-3, or New «| C3-2, C4-1; other routes: phase 6, one `routes.yaml` row each (W-392JGZ) |».
2. **P3K2-4, blocking.** The seam row New removes phase 6 from the heading and from the body. Phase 6 still brings the other routes (finding 1). It also writes "built in phases 3-4". Nothing is built yet: `factory/` holds only `RULES.md` and `data/secret-patterns.yaml` (no `record.py`, `run_stage.py`, `routes.yaml`), and the plan board marks C3-1 and C4-1 `specified`. The cards carry the work; the code does not exist. Fix: New «| seams, phases 6, 7, 9, 10 | - | carried by phase 3-4 cards, no seam left: routes as rows and agent-led work (once in seam 6: `routes.yaml` rows, C3-2; `--route none`, C4-1), `mode: night` (once seam 8: `init --mode`, C3-1; C4-1; D-58HOU); 6: the other routes (bug, rerun and the rest), one `routes.yaml` row each (W-392JGZ); 7: independent target and receipt per result kind, with X5 permission; 9:». The Lead's reading of seams 7, 9, 10 holds: part3 names phase 7 targets and phase 9 (second harness), and C4-7 keeps the record and journal for phase 10.
3. **C4-15 draft path, blocking (item 7, part 4).** part3b C4-15 `- amends:` still reads «Passages: section 3 of `forge/specs/20261209-pathres1-path-resolver-draft.md`». The file is only at `forge/archive/20261209-pathres1-path-resolver-draft.md`. K1 has no passage on it (Grep `pathres1` in the K1 draft: 0; control `once HP-1c` in the K2 draft: hits). The Lead's note puts the passage in K2's scope. Fix: add P3K2-36 part3b, C4-15 amends. Old «section 3 of `forge/specs/20261209-pathres1-path-resolver-draft.md`» New «section 3 of `forge/archive/20261209-pathres1-path-resolver-draft.md`» (unique: 1 hit).
4. **Twin of P3K2-19, blocking.** Frame section 4, row C4-8: «| none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7) |». But C4-8 owns `factory/tools/case_ids.py` and `factory/tests/test_case_ids.py`: its `- owns:` line, and its third question says "`case_ids.py` ... stays". This is the same "no tool" stale text, in the index. Fix: New «| `f/tools/case_ids.py`, `f/tests/test_case_ids.py`; otherwise a contract card (C3-1 `delivery`, C3-5 forms, C3-7) |». check_coverage.py reads headings only (the draft's 4c), so no reader changes.
5. **Unnamed dead path, part6 B15, blocking (DoD "0 left, or named").** `forge/specs/recon/ideas-lessons/*.md -> F119` (the amends line, the same sentence as the pilot) and `C:/QAFactory/forge2-repo/forge/specs/recon/ideas-lessons/ only under F119 (a)` (the owns line). The folder is only at `forge/archive/recon/ideas-lessons`. The draft's scan missed both because the first is a glob and the second an absolute path. Fix: name both in 4a/4c beside the pilot, as migration records. Changing the owns path would move a card's write scope into forge/archive; that is a behaviour change and a fork, so do not draft it.
6. **P3K2-26 seam with K1, not blocking.** After P3K1-6, A36 Delivers reads "no explore launch runs after `product`: A26 K28". The New's pointer "(the separate explore launch after `product`, A36 Delivers)" would then point at a sentence that denies the launch. Fix: «(the separate explore launch after `product`, withdrawn by A26's amends of A36 Delivers)».
7. **Residual in K1's scope, not blocking K2.** part3b C4-1 edges keeps «(unscored by C0-4 once HP-1c lands)». K2 rightly does not draft it (C4-1 is on K1's list) and names it in 4a. K1's draft has no passage on it (Grep `once HP-1c` in K1: 0). Fix of this round: executor K1's fix round (t-9964JGZ), owner the Lead (or the Lead moves it to K2 as P3K2-37, as with C4-15). Old «(unscored by C0-4 once HP-1c lands); never another launch» New «(unscored by C0-4, HP-1c); never another launch», the same words as P3K2-22.

## Seam and class notes
- Item 7's six parts:
  - (1) the plan path in the headers of parts 2, 2b, 3, 3b: P3K2-5, -6, -9, -13, plus the frame (P3K2-1). Count 5 -> 0.
  - (2) the frame section 6 seams: P3K2-4, with finding 2.
  - (3) C2-1's range: P3K2-8, matches the ruling.
  - (4) C4-9/10/11/15 drafts: P3K2-15..-18; C4-15 is missing (finding 3).
  - (5) part3 section 4 "conductor": P3K2-11, -12.
  - (6) A26 F74: P3K2-26.
- Stale phrases over the 18 live parts of the scratch tree (HEAD -> after K2):

  | phrase | HEAD | after K2 | left |
  |---|---|---|---|
  | old plan path | 5 | 0 | |
  | `forge/specs/reviews/t-19` | 2 | 0 | |
  | old hooks-plan path | 1 | 0 | |
  | `forge/specs/2026113*` drafts | 4 | 0 | |
  | `forge/specs/20261209-pathres1` | 1 | 1 | finding 3 |
  | old recon paths | 3 | 0 | |
  | `...-recon-` elisions | 2 | 0 | |
  | old architect-queue path | 1 | 0 | |
  | `conductor` | 2 | 0 | |
  | `phases 6-10` | 1 | 0 | |
  | `other routes: phase 6` | 1 | 0 | wrongly cut, finding 1 |
  | `C4-1..C4-8` | 3 | 1 | part6's B15 seed-table row, "the cards per carrier", the designer's reading of coverage and not a body range: not this class |
  | `amended later by HP-1b` | 1 | 0 | |
  | `once HP-1c lands` | 2 | 1 | finding 7 |
  | `package-agents.md` | 3 | 1 | B15's migration record, named in the draft |
  | `forge/specs/recon/ideas-lessons` | 2 | 2 | unnamed, finding 5 |

- Night mode and the agent-led path, checked in the cards: C3-1 `init ... --mode live|comparison|night`; C4-1 `start --route none [--follows]`, `decisions` row `agent_path`; D-58HOU (one night rule for all cards). They are carried by cards, not built (finding 2).

## Spot-checks
- Every archive path in the New texts resolves. Dead-path scan, scratch: 4 lines (findings 3, 5 and the named pilot). HEAD control: 13 lines.
- `refs.py check` on the scratch tree: green.
- CRLF: the parts are LF at HEAD and after apply (0 CR in both).
- No Cyrillic in the draft's passages (control: part6 has 238 Cyrillic characters).
- The 10 parts changed are the ones the draft names (md5 diff of the tree).

## Trail
- Read: the dispatch; the brief whole; the draft whole; the digests' section 7 of all ten; apply2.py (head); the frame (header, sections 4, 5, 6); part3 (C3-1 init, C3-2 Delivers, section 4); part3b (C4-1 edges line, C4-8 whole, C4-13 deps and K5, C4-15 amends); part4-2 (A10, the HP-1b clause); part4-3 (section 6); part5 (section 1, A24, A25 STATUS, section 6); part6 (A26 QUESTIONS, its amends of A36, B15 lines 144, 178, 191); part8 (A28 (c), A30 (a), (d)); K1 draft (the passage list, P3K1-6); owner-words W-150, W-392JGZ, D-54HOU, D-58HOU; the plan's phase order (archive).
- Ran:
  - `git archive 39cae14 | tar -x` into t-9965JGZ-1 and -2.
  - `apply2.py <K2> --write` -> `passages 35 applied 35 bad []`.
  - `refs.py check` -> `refs: green`.
  - apply2 dry run, K1+K2 and K2+K1 -> `69 applied 69 bad []` both.
  - dead-path scanners `scratchpad/t-9965JGZ-tools/dead.py`, `dead2.py` on both trees.
  - Greps of the stale phrases (table above); `^### C4-` count 15; Greps of `amend:A3\d`, `once HP-1c`, `pathres1`, `host_launch` in arm.py, and night/agent-led future wording (0; control `night` 12 in the frame).

## Re-review (attempt 2, head 0fd3a32), critic, 09.12.2026
Fix diff: `git diff 6d45b52 0fd3a32 -- <K2 draft>` (base = attempt 1 as reviewed; the last two commits of the file are 39cae14 and 0fd3a32). The diff changes P3K2-3, -4 and -26, adds P3K2-36 and -37, and touches the prose of sections 1, 2a, 3, 4a-4f and 5. No other passage changed.

### Verdict lines
- draft K2 attempt 2: fit -- 0 blocking findings. Findings 1-6 are fixed. Finding 7 stays in K1's zone by design.
- finding 1 (P3K2-3): fixed -- the New is the review's second option, verbatim: «other routes: phase 6, one `routes.yaml` row each (W-392JGZ)».
- finding 2 (P3K2-4): fixed -- the New is the review's text, verbatim. The applied row keeps 4 pipes, as at HEAD.
- finding 3: fixed -- P3K2-36 was added.
- finding 4: fixed -- P3K2-37 was added.
- finding 5: fixed -- both B15 `ideas-lessons` paths are named in 4c beside the pilot. The owns path went to fork Q3, and the Lead ruled (a) in the brief ("left as a record of a built card's owns; no passage"). That ruling is the Lead's.
- finding 6 (P3K2-26): fixed, with a sound wording change. The draft uses "cut by" where the review had "withdrawn by", because the clause already ends "withdrawn (the Lead,". The pointer now names A26's amends, which is the review's point.
- finding 7: not fixed in K2, as the dispatch's non-goals require. 4a carries the Old/New. K1's draft at HEAD has 0 hits on `once HP-1c`. Fix of this round: executor K1's fix round t-9964JGZ, owner the Lead. Its re-review should check for the passage. If K1 lands without it, the passage becomes P3K2-38 as 4a says. Not blocking K2.
- P3K2-36 (part3b C4-15 amends): fit. The stale text is real: `ls forge/specs/20261209-pathres1*` finds no such file, and the draft is at `forge/archive/20261209-pathres1-path-resolver-draft.md`. The New holds: part3b line 284 now reads the archive path. The Old is unique: fresh-tree apply 37/37 with no bad passages.
- P3K2-37 (frame section 4, row C4-8): fit. The stale text is real: C4-8's `- owns:` names `factory/tools/case_ids.py` and `factory/tests/test_case_ids.py`. The New keeps the `f/` short form (27 uses in the frame) and stays 6 pipes. "otherwise a contract card" matches the owns line ("data and tests otherwise in C3-1 ..., C3-5 ..., C3-7"). The Old is unique (apply 37/37).
- fit passages untouched: yes -- the diff holds no other passage line.
- class completeness: the stale-phrase table was rerun on the applied tree. The `forge/specs/20261209-pathres1` path goes 1 -> 0, and "none -- contract card" 1 -> 0. "other routes: phase 6" stays 1 by intent (W-392JGZ). `once HP-1c lands` stays 1 (finding 7). `forge/specs/recon/ideas-lessons` stays 2 and `package-agents.md` (part6) 1; all three are named records. dead2.py on the applied tree finds exactly those 3 lines; attempt 1 had 4.
- one road / VARIETY / factory node: unchanged from the first verdict. The phase-6 road for the other routes is now kept (P3K2-3, -4).
- K1 seams: K1 (HEAD, r0) + K2 attempt 2 dry run, both orders: `passages 71 applied 71 bad []`. P3K2-36 sits on C4-15's line, which is K1's card. 4b says to re-read if K1's fix round cuts that line.
- probe: none -- a docs-only gate with no new behaviour.

### Note for the Lead (not a draft fix)
- The given scratch tree `scratchpad/t-9965JGZ-lead-2` does NOT have attempt 2 applied. All 18 parts are byte-equal (md5) to 0fd3a32, and `phases 6-10` and `conductor` are still present. The "refs green" in the dispatch was therefore taken on an unapplied tree, and I could not reproduce the claim on that tree. I built `scratchpad/t-9965JGZ-3` from `git archive 0fd3a32`, ran apply2 `--write` and refs check there: green. `t-9965JGZ-4` is the fresh dry-run tree. The Lead's acceptance run should use an applied tree.

### Trail
- Read: this review; the fix diff whole; the brief's Rulings (K2 Q1-Q3, K1 F1); frame rows C4-7..C4-15, row 1.9 and the seams row (applied); part3b C4-8 `- owns:` and line 284; the K1 draft (Grep only).
- Ran: md5 of the 18 parts in lead-2 against `git show 0fd3a32:` (all `same`); `git archive 0fd3a32` into t-9965JGZ-3 and -4; `apply-7/apply2.py <K2> --write` in -3, then `refs.py check` -> `refs: green`; dry run in -4 -> `passages 37 applied 37 bad []`; K1+K2 and K2+K1 -> `71 applied 71 bad []`; Greps of the stale phrases (control: `C4-8` 28 hits); dead2.py on -3 -> 3 lines; CR in the draft 0; Cyrillic in the draft 1, in 4d ("plan 1а", unchanged since r0, not a passage).
