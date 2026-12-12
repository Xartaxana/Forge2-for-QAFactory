# Review: launch-text gaps r2 spec (t-10219PKP r0), plan gate -- critic t-10220PKP

Reviewed: forge/specs/20261212-launch-text-gaps-r2-spec.md at 36c4243c, with the Lead's F1-F6 rulings (forge/specs/20261212-page-specs-lead-rulings.md, last section). Lead build: /tmp/claude-0/s/677096537136/scratchpad/l415-1/g2.

## Verdict

verdict: fit_with_fixes -- 28 pairs apply byte-exact (every OLD 1 on HEAD, every NEW 1 after), witness PASS on the build and FAIL on HEAD, every landed witness unchanged; 6 findings, none blocking, all small pair edits in this round
pairs t21-t23 (F2 `record.py show`): fit_with_fixes -- one reader (`load`), minimum code; the superseded-then-staled edge has no form (finding 2)
pair t24 (F1 `debt` words): fit -- Lead's F1 (a) as written; one home, no forge id
pairs t25, t26, t44 (F5) and t25, t29 (F6): fit_with_fixes -- the CALLERS neighbour keeps "with `set` and `add`" (finding 5)
pair t27 (brief load line): fit -- as `--free`, AR-11 is a launch's
pairs t28, t37, m21 (goal header): fit_with_fixes -- with a live goal the brief's request has no slot (finding 6)
pairs t29, t33, m22 (`you write as: session`): fit -- C3-6 `--by` and C3-1 N6's no-env writer both exist on HEAD
pairs t30, t34 (`leaves`, purpose constants): fit -- `leaves` (`required|optional`) is frame 2b's own shape; 8 constants for the 8 tool lines
pairs t31, t32 (agent-led caps, write scope): fit -- t32 quotes A12's no-env clause
pair t35 (`cases` files folder): fit
pair t36 (record line, by reference, stage block): fit -- `exit_check.py --story --stage [--group] --when` is C3-3's CLI; `stop` comes in as a frame 2b field line
pairs t38, t40 (K19 LAUNCH TEXT R2 and its row): fit_with_fixes -- K19 claims more than t26 (finding 3); a K18 item is listed under K19 (finding 4)
pair t39 (K18 `bugs`): fit
pairs t41-t43 (`get` form): fit_with_fixes -- the landed K14 example `get stand --area traders` -> `t` now disagrees with K17 (finding 1)
pair m23 (TRAVEL): fit
pair m24 (F4 `FACTORY_STORY` on every factory command): fit_with_fixes -- record.py's side of the road is unwritten (finding 2)
one road: fit_with_fixes -- F2 adds no second road to the record (rows printed are the record's bytes, the bytes context.py prints, through `load`); F4 puts the brief on the launch's own env road; the one gap is that record.py's reading of `FACTORY_STORY` is written nowhere (finding 2). Exclusion that stays: a critic launch gets no `set`/`add`/`stale` line, carried by the common line's "in a critic launch: as a finding instead" and C3-6 CALLERS (on HEAD).
factory node: fit -- `project differs:` names its roads (key values and case folders by their keys and forms, caps by the harness) and `n/a -- package-internal`; `free agent: no`, with what `--free` gains (the `--by` value, `stale`).
variety: fit_with_fixes -- an unknown id -> `no such row`, exit 0, no block, no default; `knowledge.yaml` absent -> the `default:` form. Not walked: the shell axis. m24 prints the POSIX prefix form `FACTORY_STORY=<id>`; F4's cost ("the agent sets the variable its shell's way") is not in the card text (non-blocking: add that clause to m24).
duplication and consistency: fit_with_fixes -- none found as a second implementation (my grep: `record\.py (show|get|read|print|list|rows|cat|dump)\b` 0 across the frame parts; control `record\.py (add|check)\b` 34). Consistency: findings 1, 3, 4.
code quality: none found -- no code; NEW texts checked for ASCII (0 non-ASCII, 0 CR in the spec and both built cards).
tests (Q5): fit_with_fixes -- t23, t40 and t43 each add one row per behaviour at its door (`record.py`, `context.py`, `knowledge.py`); one item is duplicated (finding 4); no pins.
architecture: fit -- AR-8, AR-11, AR-13 and P31 are named, which is right: `show` writes nothing (AR-14 is writers), and no producer is removed.
readers: fit -- section 4 answers each changed file. Stale base, measured: local `origin/main` = 1a3d6c87 (local ref, not fetched), and `git diff --stat 1a3d6c87 HEAD` over part3/part3b is empty, so the OLDs quote the reviewed base.
ratchets: none touched (no factory/ byte, no code).
class completeness: walked the neighbours of each changed card in the same artifact: C3-6 CALLERS / tool lines / FREE PATH for `stale` (finding 5); C3-6 keys K13-K16 for `get`'s printed form (finding 1); C3-2 K15, K16, K18 against K19 (findings 3, 4); C3-1 CLI verbs for a story source (finding 2); C4-1 brief list against t36/t37 (finding 6); other `<what it is for>` tool lines in the amending cards (none beyond the 8; grep `tool (command )?lines?` over parts 3-10).
probe: none -- plan gate, card text only, no new behaviour built; the witness re-run is the control (below).

## Findings

1. t41-t43 vs the landed C3-6 K14 (knowledge spec). After t41, `get` prints `<value> (source: <s>[, area: <name>])`, and a key with fields prints one `<field>: ...` clause per field. K14 still reads "`get stand --area traders` -> `t`". Input: K14's own world (`stand.address` traders `t`), `get stand --area traders` -> K14 expects `t`; K17 (t42) expects `address: t (source: <s>, area: traders)`. A builder writing both rows has one stdout and two expected values. Fix (spec t42, not blocking, this round): add to K17 "K14's `-> <v>` names the selected value; its printed bytes are this form". Do not edit K14 itself, because its bytes may be a knowledge-spec E key.
2. m24 / t21: there is a producer with no written reader. m24 says "each tool reads this story as a launch's env gives it", and the spec's contradictions line says C3-1's CLI "names no `--story` but `init`". C3-1 never says `add`/`revise`/`stale`/`empty`/`check`, or the new `show`, take their story from `FACTORY_STORY` (grep `FACTORY_STORY` in C3-1: only the hook's door text and `answer:` storage). Section 1's direction-of-error line `FACTORY_STORY=nosuch -> record.py refused with its door` names no door, and K19 SHOW has no such row. Also, a `show` of an id superseded by a row that was later staled has no form: t21 prints "superseded by <live id>", but no live id exists. Fix (spec t21/t22, not blocking): append to t21 "every verb but `init` takes its story from `FACTORY_STORY` (the launch env, or the command's own prefix outside a launch, C4-1); none or no record -> refused, door \"name the story (`FACTORY_STORY=<id>`)\""; give the chain edge a form (`<id>: superseded by <last id>`, then `<last id>: stale: <why>`) and one K19 clause for each.
3. t38 K19 claims more than t26. "`set`, `add`, `stale` and the change line's found-change tail stand in every text but a critic launch's" covers `--free` and the brief, and neither of those prints a change line (C3-2 FREE PATH; C4-1's brief list). t26 says "in every launch but a critic's". A test of K19 on `--free` looks for a tail that has no line to sit on. Fix (spec t38, not blocking): split the clause into "`set`, `add`, `stale` in every text but a critic launch's; the found-change tail in every launch but a critic's".
4. t40 lists "`bugs` at `tests`" in the K19 row, but K19 (t38) holds no `bugs` clause. t39 puts it in K18, whose existing row already checks "result kinds per launch" (C3-2 test line, K18 row). So the item is duplicated and carries the wrong label. Fix (spec t40, not blocking): drop "`bugs` at `tests`;" from the r2 set. The K18 row checks it.
5. A class neighbour of F6. C3-6 CALLERS, after t44, still reads "writes what it found or was told with `set` and `add` under this card's source rules" (1 hit on HEAD), while t25/t29 print `stale` to every non-critic text. Fix (spec t44, not blocking): extend t44's OLD through "with `set` and `add`" and the NEW to "`set`, `add` and `stale`". Then check that the OLD still hits once.
6. t37/m21: the request on a brief with a live goal. m21 makes the brief print "the goal header with the request verbatim in it, once" every time, but t37 places the request only under "No live `understanding.goal`". C4-1 re-prints the brief at a later `start`, by which time G1.P may have confirmed a goal, and then C3-2 gives the request no line form. That is N9's class again ("the request may print twice", or here nowhere). Fix (spec t37, not blocking): "...the request in it once (C4-1's request; with a live goal, after the story goal line)".

failure_class: none (no blocker).

## Seam and class notes

- m21-m24 change C4-1 but add no C4-1 key. The brief's behaviour is keyed in C3-2 K19, including m24's plain-line clause, which is a C4-1 constant. The run_stage.py builder must read C3-2 K19 for the brief. That follows the K18 precedent ("`--free` and the brief"), so it is no finding.
- t25/t26/t44 widen knowledge writes to `explore`, `delivery` and `fix_round` as well as `cases`. That is the F5 (a) wording, and it matches the common line those launches already get. It is no wider than the line they already read.
- The E keys cover every NEW: at least one new `present` key per pair, a `gone` key per replacement pair, 34+6 present and 7+3 gone. Long NEWs are keyed by their head only (t22, t34, t38, t42). That is enough while lt/apply.py replaces byte-exact. A hand-applied pair would need the DoD's `grep -cF` of the whole NEW.

## Spot-checks

- `--by session`: C3-6 says, verbatim, "with no launch env an agent writes `session` (... C3-1 N6's no-env writer)". C3-1 accepts no-env writes (K6).
- A launch env means `FACTORY_KIND` is set (C3-2 FREE PATH: "with a launch env (`FACTORY_KIND` set), refused"), so m24's lone `FACTORY_STORY` does not fake a launch.
- C3-2 prints rows "whole and byte-equal to the record", so `show`'s "byte-equal ... as `context.py` prints a row" is one form, not two.
- Key lines are "`<key>: ` and then the bytes `knowledge.py get <key>` prints", so t41's "these are the bytes `context.py`'s key lines print" holds.
- `kind: reading` is in C3-1's `assumptions` enum. `leaves` (`required|optional`) and `stop` are frame 2b fields.
- Key ids: on HEAD, C3-1 holds K14-K18 (its "K20" is "C4-1 K20"), C3-2 runs to K18, and C3-6 to K16, so the new K19, K19 and K17 are free.

## Trail

Read: the spec whole; the rulings' last section; walk r2 section 5; r3 section 8; lt/apply.py; around every OLD on HEAD (a context print of +-250..500 B); C3-1 CLI, N6 and keys; C3-2 context paragraph, FREE PATH, LAUNCH TEXT, K15-K18 and test; C3-3 CLI head; C3-6 CLI, AREAS, CALLERS and K14-K16; C4-1's brief text; A12's no-env clause; A1 (story cap); frame 2b fields; factory/RULES.md Universality.
Commands (verbatim tails):
- witness on the build, from forge/specs: `PASS`, exit 0. On HEAD: exit 1, 45 lines (35 `missing`, 10 `still there`), last line `...part3b.md: still there 'name the story on any outward command'`.
- `python3 -I lt/apply.py` on a fresh copy of HEAD's 4 files: `t21 OLD 1 NEW before 0` ... `m24 OLD 1 NEW before 0`, `applied 28`. The result is byte-equal (cmp) to g2's part3 and part3b. After the apply, every NEW counts 1 (script newcount.py).
- The g2 build differs from HEAD only in part3 and part3b (cmp over forge/specs/*.md and forge/mechanisms.json; diff -rq of factory/ shows only RULES.md missing from g2). Diff: part3 14 lines, part3b 1 line.
- Witness over the 21 specs dated 2026-12-11/12, on HEAD and on a full HEAD copy carrying the build cards: the same result for each, apart from this spec (the 5 pre-existing non-PASS ones are equal on both). The knowledge-area and launch-text-form specs PASS.
- `python3 -B forge/tools/refs.py --root <full copy with build cards> check`: `refs: green`.
Scratch: /tmp/claude-0/s/677096537136/scratchpad/t-10220PKP-1 (ctx.py, newcount.py, ecov.py, tree/, full/).
