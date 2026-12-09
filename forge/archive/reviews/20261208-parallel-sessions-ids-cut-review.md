# Critic re-review t-9735: parallel-sessions ids draft r3, the cut under D-43 (designer t-9731, node L-89, W-390)

reviewed: forge/specs/20261208-parallel-sessions-ids-draft.md at 8a4953d (r3, read whole; `git diff e1c8712 8a4953d` on it: 98 insertions, 122 deletions; HEAD 1a59b649 holds the same bytes, 37212 B). Section by section against r2 (scratch copies, python difflib per node). Basis: verdict forge/specs/reviews/20261208-parallel-sessions-ids-rereview.md (t-9729) lines 1-4, 9 and its R4; D-43 (forge/specs/reviews/20261208-architect-queue.md, section L-89). I read D-43 "points 1 and 3" as its first paragraph (the ids half goes as its own draft) and its Round bullet (the existing draft cut to N1, N2, N4, N5, critic re-review of the cut), with the R2 bullet's clause "R4's readers are answered for the files the two new drafts touch". Anchors are `file::symbol` or draft section/item.

verdict: fit_with_fixes -- 0 blocking findings; 4 non-blocking fixes (F1-F4), all spec text
probe: none -- plan gate, no new behaviour in a tree

## Verdict lines

1. N1: fit -- items 1-7, edges, tests and the F3 door are byte-equal to r2 except the cross-clone clash sentence, which now points to the landing draft. Item 8 (the double-supersession refusal, which moved out of the cut N3) is in by the Lead's Q8 (a) (5b). My count of its premise: 401 records, 74 `supersedes` strings, none twice. The DoD gains `words.py check`.
2. N2: fit -- byte-equal to r2 except the recount note. The two tagged-like L tokens reproduce (see Spot-checks).
3. N4 (id text only): fit_with_fixes -- the Parallel writers line, the WHERE pointer and the rule-cut clause are gone. What stays is gap (1)'s clone clause (59 -> 55 bytes, measured) and the REFUSED clause. The REFUSED clause claims more than the tools refuse (F1).
4. N5: fit -- the six-file closed list and the TID/TASK pin are as in r2. The reader grep reproduces: 6 hits in 2 files. One wording residue (F4).
5. Cut completeness (only N1, N2, N4 id text, N5 remain; nothing an ids node needs was cut): fit -- N3, N6, I2, I7, SC4, SC6, SC7, Q2, Q3, Q7 and the join/merge adversarial inputs were all join or landing text. No ids node read any of them: N1's tests never named join, and N2's and N5's edges never named it.
6. No join, landing or merge text left: fit -- my case-insensitive grep for join, merge, landing, foreign_write, `-s ours`, gitattributes and driver over r3 finds only the seam line, the Revision list, I5's pointer, Q1 (b)'s residual, Q8, Q9 and the N4 "Not here" sentence. Each one points at the landing draft. None designs it.
7. Readers (R4): fit_with_fixes -- every reader that `dispatch.py context --all` lists for the 22 existing touched files has an answer in section 3. test_serve.py is new and has no reader. The R4 gaps are closed: boot-diet SKILL.md, factory/RULES.md, the dispatch.py block, session-handoff/plan.json/budget.py/snapshot.py, the 19 measured COORDINATOR readers, pre-push's test_budgets/test_token_tools/CLAUDE.md, and words.py's plan.json/ci-jobs.json. The stale-base blind spot is left unanswered (F2).
8. 5b r3 forks (Q8 a, Q9 a, Q10 N4 passage stays): fit_with_fixes -- the cards follow all three rulings (N1 item 8, the Q9 order, N4 Lead-applied). The status line and section 5's heading still call Q8-Q10 open (F3).
9. Seam with the landing draft: fit -- the draft writes no merge function, driver, `.gitattributes`, session-start driver line or foreign_write rule (c). It names the two shared files (session_start.py, test_start_tools.py) and the stores in Q9 (a). The landing draft is still absent from the tree (`ls forge/specs/20261208-parallel-sessions-*` gives this draft only).
10. Siblings (the id grammar readers N2 names): fit -- my regex-site grep over forge/tools, hooks, board, mods, measure/tools, .github and .claude, outside tests, finds `carry.py::DECIDER`, the carry L home test, `refs.py::Forms`, `refs.py::list_ids`, `refs.py::LIST_ID`, `words.py::ID_RE`/`CITE_RE`/`CASE_W_RE`, the worklist `DID_RE`/`ID_RE`/`WID_RE`, the pre-push W fullmatch, the two serve fullmatches, `serve.py::answer_question`'s `max+1`, `journal.TID` and `dispatch_line.py::TASK`. Each is owned by N1, N2 or N5. `CASE_W_RE` feeds `CITE_RE` (`words.py` line findings), so it follows N1 item 5.
11. Tests (Q5, plan): fit -- one row per behaviour, and the expected values come from the spec's own examples. There is no duplicate row: N1's test_serve row and N2's are different behaviours. N4's row pins the `refused here: ` count, which already exists. No mutation probe on a plan.
12. ONE ROAD: fit -- every W/D/L/t issuer passes a session id, and the board passes `board-<CHECKOUT[:12]>`. There is one grammar in journal.py, and dispatch_line keeps its pinned copy. No host or project branch.
13. VARIETY: fit -- the host is held by data (tag from the session, door from git). An unknown session is refused with the door `journal.session_id`. Nothing is issued untagged, and no stage is handed to a person.
14. DUPLICATION AND CONSISTENCY: fit -- `journal.door` reuses `forge/hooks/_io.py::main_checkout` through hio.py, and the double-supersession check lives once, in `words.common_problems`. Grepped: id regex sites (line 10) and `def main_checkout|checkout_of` (one file, forge/hooks/_io.py).
15. CODE QUALITY (plan): fit -- no function shape is fixed by the text.
16. Factory node: n/a -- a forge mechanism, no factory path (as t-9729 line 23).
17. Overall: fit_with_fixes -- 0 blocking. F1-F4 are text fixes that can land before the build, in the Lead's round.

class completeness: the surface is (a) the cut boundary, walked node by node over r2 and r3 (difflib per section), plus sections 1, 4, 6 and the forks; (b) refusal texts against the tool bodies, walked over the changed REFUSED clause, the new gap (1) clause (it still carries "a collision noticed later is not rewritten", so the hash-clash case stays true) and N1's refusal doors (words add, worklist add). Neighbours: the status line, section headings, the Direction-of-error start rules (W/D, L, and t, which is missing: F4).

## Findings

F1 (N4, does not block; fix before N4 is applied; carrier: draft N4 "does", REFUSED bullet). The new clause reads "a journal, take or store write without a session id". After N1, the store tools refuse only an id-issuing `add` without a session (`worklist.py::cmd_add` via N1 item 4, `words.py add` via item 3). Today, and after N1, these all write with no session: `worklist.py::cmd_repeat` (no `session_of` call), `worklist.py::cmd_set` for `--state done`, `--note` or `--for` (`need_session` is called only for take-over, in_work, priority and release), `cmd_owner_set` and `cmd_reseal`. Input: no FORGE_SESSION, `worklist.py repeat L-5 --source owner:W-9`. What REFUSED tells every session: refused. What happens: written, exit 0. Fix: name what is refused, for example "a journal, take or id-issuing add (worklist.py, words.py) without a session id; an id given to words.py add". The alternative is a node that makes every store write need a session, which is not this cut's scope. The choice is the Lead's.

F2 (readers, does not block; carrier: section 3 Blind spots, "Stale base"). The line defers to the Lead ("no shell"), so the blind spot has no answer. I measured it: `base 8a4953d is origin/main: no` (`git merge-base --is-ancestor 8a4953d origin/main` fails; origin/main is d19be45). `git diff --stat origin/main HEAD -- forge/tools forge/hooks forge/board forge/COORDINATOR.md forge/mechanisms.json forge/refs.json` shows only forge/board/plan.json, which section 3 answers as a text reader. So every reader answer holds at origin/main. Fix: write that line in the draft.

F3 (5b consistency, does not block; carrier: the status line and section 5's heading). The status says "Q8-Q10 are new and open", and the heading says "(Q1, Q4-Q6 ruled, see 5b; Q8-Q10 open)". 5b's last bullet (added in 8a4953d after the WIP commit 832d05e, `git diff 832d05e 8a4953d`) rules Q8 (a), Q9 (a) and Q10 (N4 stays, Lead-applied). Fix: "Q8-Q10 ruled by the Lead (5b)" in both places.

F4 (N1/N5 wording, does not block; carrier: N1 item 1 "for W, D, L, t" against N5's TID). `id_form("t")` gives `t-[1-9]\d*...`, but N5's TID keeps `t-(\d+)` and no named reader calls `id_form("t")`. Input: `t-0ABC` in a journal note. TID reads 0, and `id_form("t")` would refuse it. No consumer diverges today, but the "t" entry is unread and N5's phrase "on N1's grammar" overstates it. Fix: either drop t from item 1's list, or add t to Direction of error's start rule ("t at `\d`, as TID today"), as the sentence already does for L.

## Seam and class notes

- Order: N1, then N2 and N5 on disjoint owns (checked file by file), then N4. N5 shares journal.py and test_token_tools.py with N1 and follows it.
- For the N1 builder (not a spec finding): N1 item 5's cite token has no groups, while `words.py` line and registry findings read `m.groups()` (two groups) and `group(1)` (the letter). The rewrite must keep those readers.
- N2 adds a `journal` import to refs.py and carry.py (today refs.py imports only ratchets). serve.py already imports journal.
- Q9 (a) binds the landing draft to build on N1 for worklist.py, words.py, session_start.py and test_start_tools.py. When it lands, its merge function reaches item 8 through `common_problems`.

## Spot-checks

- Gap (1) clause: `grep -c "worktrees of a clone" forge/COORDINATOR.md` gives 1, in the "Parallel writers own disjoint paths" line. It is pinned nowhere else: the grep for `worktrees of a clone|journal or take write|without a session id` over forge, .claude, CLAUDE.md, AGENTS.md and factory (outside specs and logs) finds 2 hits, COORDINATOR.md and session_start.py, which are the carriers themselves (the positive control).
- REFUSED: `session_start.py::REFUSED` holds "a journal or take write without a session id". `test_start_tools.py` asserts `text.count("refused here: ") == 1`.
- Budgets: `size_ratchet.py` gives rules_worker 45045 (ceiling 45056) and rules_coordinator 60275 (ceiling 60416). C7's "59392 of 59392" is in the architect queue's owner note, which reproduces C7.
- N5 readers: the draft's grep over forge/tools, hooks, board, measure/tools, .github and .claude gives 6 hits in journal.py and dispatch_line.py. My wider grep for `fullmatch|TID.|TASK.` finds no t- shape check elsewhere (journal's `--task` has no shape check). `dispatch.py::prepared` is the one `journal.issue` caller. `journal.collisions` already compares whole `task` values.
- Tagged-like L tokens: `git grep -c -E '(^|[^A-Za-z0-9_-])L-[0-9]+[A-Za-z]' HEAD` over the scan globs gives worklist.yaml 1, reviews/t-9158 1, the draft 0. Control without the letter: 192 files.
- Registry: python over owner-words.yaml gives 401 records, 74 `supersedes` (all str), duplicates [].

## Trail

- Read: draft r3 whole; r2 sections 1, 6, N4 and the siblings; verdict t-9729 whole; architect queue section L-89. Code: `worklist.py` (need_session, cmd_add, cmd_repeat, cmd_set, cmd_owner_set, idnum, regex constants), `words.py` constants and the CITE_RE uses, `journal.py` (TID, ids_in, clone_ids, issue, judge, collisions), `dispatch_line.py` (TASK, line build), `refs.py` (card_line_findings, list_ids, Ctx.list_has), `session_start.py::REFUSED`/`WHERE`, the imports of refs/carry/serve/pre-push/worklist, the mechanisms.json words.py row keys, `rule_cuts.py --help`.
- `python -B forge/tools/dispatch.py context --all --owns <22 touched files>` lists readers: journal 7, words 5, worklist 10, serve 0, mechanisms 4, refs 4, refs.json 0, carry 3, pre-push 5, COORDINATOR 19, session_start 5, dispatch 7, dispatch_line 2, tests 0. Each is matched to section 3.
- `python -B forge/tools/refs.py check` at HEAD is red with 2 findings, both in forge/specs/20261208-go-followups-cards-draft.md (another task's file). It has no finding in the reviewed draft.
