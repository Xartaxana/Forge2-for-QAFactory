# Critic review: slim2 passages P2C-1..51 for part4, part4-2, part4-3, part7 (t-9878JGZ, plan gate)

draft: forge/specs/20261209-slim2-part4-7-draft.md (designer t-9874JGZ), read at 90966148; source: forge/specs/20261209-slimming-pass-2-rulings.md, D-54HOU, D-55HOU, W-419HOU, W-420HOU. The target files, forge/refs.json and the P2B draft did not change between 90966148 and 7d23bb53 (git diff --stat empty).

## Verdict lines

draft P2C: blocker -- 3 blocking findings (F1 night clause, F2 K5, F4 "stays open"), 1 fork for the Architect that must also align P2B (F3); failure_class: capability (F1, F4), recon (F2: P2B was not read)
apply mechanics: fit -- all 51 Olds applied once each in a clone (P2C-33 range = 1 line); refs after apply: `stale: ...part4-2.md::part3b` (line 48 token), and green but for an unrelated worklist red once that token leaves forge/refs.json: the draft's claim is confirmed
P2C-1, -2, -3, -4: fit -- executes rulings 1(b), 1(c) ladder, P2-3, 1(c) launch kind
P2C-5: fit -- executes: the `dead_end` form is the `conductor` form renamed (rulings 1(b)); its wait keeps the old exclusion, no new gate
P2C-6: blocker -- executes the ladder; the raise clause is beyond the rulings' letter (F3); the night clause it leaves standing misses rulings 1(b) (F1)
P2C-7: fit -- executes 1(c), D-54HOU (3), W-420HOU
P2C-8, -9, -10, -11, -12: fit -- execute P2-3, 1(c) story cap, 1(b) "second cut", 1(c) ladder, 1(c) raise words
P2C-13: fit_with_fixes -- executes; its night tail misses 1(b) (F1)
P2C-14 .. -18: fit -- execute 1(c) story cap and ladder
P2C-19, -20: blocker -- miss rulings 1(a): "else the question stays open" / "or open" survives (F4)
P2C-21 .. -26: fit -- execute 1(a) and 1(b) code-built form
P2C-27: fit_with_fixes -- executes; night tail misses 1(b) (F1)
P2C-28, -29, -30: fit -- execute 1(c) kinds/tools row, 1(c) A13, 1(b) second timeout
P2C-31: blocker -- executes the story cap but leaves "night: waits" beside it, contradicting P2C-7 (F1)
P2C-32 .. -38: fit -- execute 1(b) and P2-4
P2C-39 .. -45: fit -- execute 1(b) (X3/X5 named in the rulings), 1(c) kinds, P2-3
P2C-46, -47, -48, -50, -51: fit -- execute 1(c) A27 scaffolding; the thin contour is `mode: comparison` (part7 A27 K1), so "comparison road" is true
P2C-49: blocker -- misses: drops K5, which P2B-9 reuses (F2)
tests (Q5): fit -- plan gate, no test file; test rows of P2C-18, -36, -37 keep one row per behaviour, no duplicate
duplication and consistency: blocker -- the `dead_end` option set is written two ways across P2C-6 and P2B-6/P2B-18 (F3); night written two ways across A1 and A14 (F1)
code quality: none found: docs-only passages; grepped the applied files for leftover `conductor|drift|shared run|3rd|third|rung|seam|K5|V4`
one road: fit_with_fixes -- no language, project or case reaches the shared mechanism outside its exits; the dead end stays one road only once F1 and F3 are closed
factory node: fit -- project differs and free agent answered (draft section 1, as the rulings' head; P2-4's slow-suite cost carried in P2C-38)
VARIETY: fit -- no axis value added or narrowed; an unknown still ends in `stopped` with the debts named, never a silent default
architecture: fit -- AR-25 (portion 1) re-pointed in P2C-50; AR-18 and AR-16 twins untouched; no producer removed while a reader stays inside the four files (part10 is F5)
class completeness: night/comparison clause at every dead_end site of the four files (5 sites, 4 unfixed); the dead_end option set across A1, A14, C4-1, C4-3; key ids reused across drafts; stale readers of `drift`, shared run, `conductor not built`, the launch kind across forge/specs, factory, .claude (one outside: F5)
probe: none -- plan gate on a passage draft; no new code

## Findings

**F1 (blocks the apply; P2C-6, P2C-13, P2C-27, P2C-31).** Rulings 1(b) and D-54HOU (2): at a dead end, "`mode: comparison|night`: no question; `stopped` with the debts named in the report". Rulings 1(b) lists "a second cut on the same set" and "a model that is not available" by name. The draft applies the night clause only to the A1 story cap (P2C-7). Its small choice "A1's cut keeps its existing `mode: night`: waits for the night-mode card" goes against 1(b). After the apply:
- Input: a `mode: night` story hits the story cap during a test run. A1 (P2C-7) gives `stopped`, named. A14 (P2C-31's New followed by the untouched "night: waits for the night-mode card;") waits for a card. One event, two outcomes.
- Input: a second cut in `mode: night`. A1 State `cut` and K2 wait for the night-mode card. C4-1 in P2B-4 and C4-3 in P2B-18 say "never asked in `mode: comparison|night`", i.e. `stopped`.
- A11 (model unavailable, P2C-27): same split.
Surface: the mode clause beside each dead_end site. The neighbours walked are A1 Raise ("night: waits" is about a raise, not a dead end, so it stays) and A36 (no night dead end). Fix: widen the four Olds to take the night clause in, with New "`mode: comparison|night` -> `stopped`, named in the report (D-54HOU)" (in K2: "/ `stopped` (comparison, night)"), and delete the small-choice line. These are the rulings' own words, nothing beyond them.

**F2 (blocks; P2C-49).** P2C-49 drops K5 from part7 A27's C4-1 row, guessing that C4-1 K5 goes away. The guess is wrong. P2B-9 rewrites C4-1 K5 as "the third identical refusal (K2) -> `stopped` and one `dead_end` question ... `mode: comparison` -> `stopped`". After both apply, A27's portion map would carry no slot for that K5. Fix: P2C-49 New keeps "K1, K4, K5" in the portions column, where the old row had K5 beside the question that now lands there.

**F3 (fork Q1; the Architect's call, blocks until decided; P2C-6 with P2B-6 and P2B-18).** My opinion: the cut-cap raise is not inside the rulings' letter.
- Rulings 1(b) fix the dead_end options as `retry`, `go_on_without`, `stop`.
- 1(c) gives "raise it by her number" only at the story cap.
- W-420HOU's question and D-54HOU (3) are about the story cap alone.
So W-420HOU does not cover the cut.

The rulings do leave the cut's numbered raise with no road. I reproduced the draft's premise. A10 (part4-2 Delivers (3)) lets `caps` be set only from a tool-written person answer to a question whose `about` names `knowledge:caps`. A1 Raise takes "the person's answer" as its carrier. A free-words "give 1800 s more" on a `dead_end` goes to a performer by road (a), and no code raises from that. The old 3rd rung's "give N more" (P13, ruling К "every number is a default with a door") would lose its only door at the cut. Meanwhile 1(c) "raise words with no number -> road (a)" presupposes a number road on A1's ladder.

So this is a gap in the rulings. Draft option (a) is the smaller fill, but it changes the option set of a form the rulings fixed. As it stands, P2C-6 and P2B-18 ("at the story cap (A1) raising it by her number") write one form two ways. Proposed node: Q1 goes to the Architect under L-200HOU (owner: architect, one line). Whichever answer comes back, P2C-6 and P2B-6/P2B-18 take the same option list in their fix rounds (executor: lead).

**F4 (blocks; P2C-19, P2C-20).** Rulings 1(a): "No `decisions` row at that launch's return -> read as FIXES done ... No state of its own". P2C-19 keeps "..., else the question stays open." P2C-20 keeps "(classed by the asking stage's performer, or open; ...)". Input: free words on a `new_requirements` question, and the performer's launch returns with no row. A3 reads the question as open; C4-1 (P2B-6) reads it as FIXES done. Fix: P2C-19 New ends "...which classes them by C4-3 DISAGREEMENT (W-401JGZ); no `decisions` row -> FIXES done, judged at the stage's exit (C4-1)". P2C-20 New: "(classed by the asking stage's performer; never read by code)". Silence stays V8's "no answer", which A3 already says elsewhere.

**F5 (not this draft's owns; a sibling with its file).** forge/specs/20261126-forge2-light-factory-spec-part10.md, A34 table row L9, still reads "the probe = A22 (method, shared runs, an unattributable failure rerun alone, ...)". That is a stale reader of what P2C-33..38 remove. Part10 belongs to P2B, and P2B has 0 "shared run" lines (grep -c -i; the same call counts 1 in the frame-rules draft as a positive control). Fix in P2B's fix round (executor: lead, P2B designer). Unapplied drafts keep `drift`: forge/specs/20261130-collector-card-draft.md and forge/specs/20261209-gate-journal-readers-draft.md. Their appliers rebase them, as the rulings' holders paragraph says.

## Seam and class notes

- P2C-6 / P2B-18 / P2B-6: one form, one option list (F3). P2C-49 / P2B-9: key ids (F2). P2C-27, -31 / P2B-4: the night clause (F1).
- P2B-9's own K5 says "`mode: comparison` -> `stopped`" without night, while P2B-4 and P2B-18 say comparison|night. This is a sibling of F1 in P2B, same executor as F5.
- forge/refs.json at the apply: remove the part4-2 legacy token `part3b` + line 48 in the apply commit (measured below).

## Spot-checks

- Every Old found once: the apply script ran all 51 with no count error. Positive control: the same script counts each Old and asserts 1, and the range branch asserted both anchors once.
- DoD greps after the apply: `conductor` (-i) over the four files gives 1 line (part4-3 Fix round r3 M3); `drift` gives 1 line, A36 free agent ("may drift", plain English); `shared run` in part4-2 gives 0. Positive control: the same greps at HEAD give 31, 10 and the A22 lines.
- P2C-30's longer test timeout riding `retry` words is consistent. `test_timeout_s` is `source_must_be: any` (A14 edges), unlike person-only `caps`, so this is not a sibling of F3.
- P2C-33's "as C4-2's probe line says": C4-2's probe line gives each probe its own run id and has the critic judge whether the probed test failed (P27). One probe, one run holds, and the removed attribution invariant has its judge there.
- Blind spots: base 90966148 is origin/main: no (origin/main d19be45e, branch ccr-8f3f01ea). Transitive readers: part10 (F5). No pinned value changes beyond drift 3/15, which have no reader left in a spec part.
- Russian siblings: 98 lines in 18 files under forge/ match `дириж[её]р` after lower() (python; positive control: W-380's words "Сначала дирижёр" match). Top files: the plan 53, recon host-profile plan 8, recon g9 6, board/plan.json 5, overview.html 5, owner-words.yaml 4, ideas-audit 4, factory-architecture 3. Counted, not fixed.
- English siblings in the other drafts ("conductor" lines, Old and New together): frame-rules 62, part3b 56, part8-5 24. Lines with `dead_end`, then those also naming night: frame-rules 23/6, part3b 13/3 (2 name comparison without night: P2B-9 above), part8-5 14/1.

## Trail

- Read: the rulings whole; the draft whole; owner-words rows W-380, W-401JGZ, W-419HOU, W-420HOU, D-54HOU, D-55HOU (status fields: `executed_in`, `open`); worklist L-199HOU, L-200HOU; P2B draft head, P2B-3..9, P2B-16..21; part4 A1 whole after the apply; A3 and A6 sentences; part4-2 A10 Delivers and error direction, A11, A14 edges, A22 lines; part3b C4-2 probe line; part7 A27 comparison and portion lines; forge/tools/refs.py check, scan and legacy code.
- Commands: `git archive HEAD` export and `refs.py check` -> `refs: green` (at 90966148). In a scratch clone (scratchpad t-9878JGZ-1): apply script -> `P2C-33 range lines: 1`, `applied`; `refs.py check --base HEAD` -> `stale: forge/specs/20261125-forge2-light-factory-spec-part4-2.md::part3b` (line 48 token) plus the worklist L-201JGZ red that the Lead committed at ecdb767 and reshaped at c99059f. With the token removed, only the worklist red remains.
- The shared tree was not touched beyond this file.
