# Review: test design pages, as built (critic t-10123PKP, diff gate)

Diff: `git -C /home/user/wt/merge-td diff ccr-4f606c08-4bu8ql..d862548` (e24ee3f N1 t-10122PKP; b523eb0 N2 t-10121PKP; merges 10651ef, d862548). Spec: forge/specs/20261211-test-design-page-spec.md with its amendments; plan critic review forge/specs/reviews/20261211-test-design-spec-review.md (findings 1-12). Tree clean (`git status --porcelain`: 0 lines). Base carries origin/main 4b44fcb0: yes (`merge-base --is-ancestor`).

## Verdict lines

- overall: fit_with_fixes -- 0 blocking findings, 4 non-blocking fixes (1-4) with replacement texts, 1 note (5)
- spec 1 (scope, nodes, invariants): fit -- N1 touched only its three owns (e24ee3f), N2 only its seven (b523eb0); one home per technique holds (global counts, 7-word runs below); the ORDER letter: note 5
- spec A (test-design.md): fit_with_fixes -- byte-equal to spec A with findings 1, 2, 8, 9 applied, except the missing final newline (1); class neighbour (4)
- spec B (pairs b1-b11): fit_with_fixes -- every pair as written, with findings 3-7 and 10 replacing their pairs; two class residuals on the pointing pages (2, 3)
- spec C (index row): fit -- JSON parses, 15 rows, ids unique, row after `check-selection`, `stages: []`, `statements: []`, `seeded_set: null`, title equals H1, criterion 1 is finding 11's text
- spec D (d1-d3): fit -- the four C3-2 cells, the line in part3 (finding 12's text), the part2b map line (two leading spaces) and the part6 `explore` line, each as written
- spec E (keys): fit -- witness PASS on d862548 (trail)
- readers: fit -- premise re-run: only `forge/tools/carry.py` and `forge/tests/test_carry.py` name craft-pages (presence); no pinned page count in forge/tools, forge/tests, factory; `factory/data/stages.yaml` absent, so no code reads the sets
- F1-F7 as built: fit -- F1 no C3-2 edit for deep-look; F2 `test-case` in `reds`; F3 `[]` plus map line; F4 CRUD and the negative on the page, reading use in the requirements pointer; F5 test-code's transition-table pattern kept (count 1); F6 `sources`, `plan`, `tests`, `reds`, `explore`; F7 places on the page, plan and live-run uses on their pages
- finding 1 (rule lost): applied -- test-design.md "check what is left once the flow ends", "compare them."
- finding 2 (misses/mistake): applied -- Settings, CRUD, The negative, Claims (both lines), Error guessing
- finding 3 (check-selection second home): applied -- heading line "and places only a plan meets:"; "- Focus and partial input: its Then ..."
- finding 4 (self-check): applied -- check-selection Self-check, the line naming the `test-design` page and the occasion
- finding 5 (test-code "case"): applied -- test-code Craft, "each invalid value is its own parameter, named by its id"
- finding 6 (depth): applied -- check-selection Techniques, "chosen by meaning and risk"
- finding 7 (both edges): applied -- test-code Examples, "six cases", `lower-limit`, `lower-limit-plus-one`; the six params counted
- finding 8 (oracle, P20): applied -- test-design How to use, "what each value must give comes from the requirements"
- finding 9 (exploring): applied -- test-design How to use, "(the first wide, shallow look uses none)"
- finding 10 (loose boundary): applied -- requirements "- Limits and cases nobody wrote:"; check-selection "A limit or case the text is silent on"; one sibling left in the same artifact (3)
- finding 11 (criterion 1): applied -- craft-pages.yaml row `test-design`, criterion 1
- finding 12 (carrier): applied -- part3, the line after the C3-2 table: W-505PKP for the page, W-506PKP for `test-case`
- one road: fit -- project knowledge reaches the page only by the index's common rule and the page's practice line, as on every page; no project, language or stage branch; no exclusion row added
- factory node: fit -- the spec carries `project differs:` (practice read fresh, a question on a contradiction) and `free agent: no` with its reason; the page holds both roads
- VARIETY: fit -- no code; no value read; axes walked in spec 1
- tests (Q5): fit -- the one test row is the witness over E, expected values from the spec; finding 15's keys would fail with findings 1-11 unapplied (each key is a phrase only the fix brings); no new test file
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- 7-word runs shared with test-design.md: 56 on the base pages (control), on the post-edit pages only labels, the How checked line and F4's kept reading use; one definition fragment left on deep-look (2)
- CODE QUALITY: none found: no code in the diff; `git diff --check` empty; no CR, no byte over 0x7F in factory files (witness); final newline (1)
- ids and forge references in factory pages: none -- added factory lines grepped `[A-Z]+-[0-9]+|forge/|amend:|[A-Z]{1,3}[0-9]+\b`: 0 hits; positive control, same regex on craft-pages.yaml: `refs:A3`
- ratchets: none touched (no ratchet row in the diff)
- class completeness: axis 1 walked over all 15 craft pages (technique-word grep, 7-word runs) and the neighbours inside each touched artifact (each removed bullet against the page; each loose "boundary"); residuals fixed in this round as 2, 3, 4
- probe: none -- docs-only diff, no code behaviour; no runner with `--root` in forge 2; the page was rebuilt from spec A plus the findings by script and compared instead

## Findings

1. test-design.md has no final newline (blocks: no). factory/craft/test-design.md:129 ends with `booking.` and no LF (`git diff` prints "No newline at end of file"); the other 14 pages and craft-pages.yaml end with LF (byte check, trail). A reader that joins the stage's pages (C3-2 `context.py`, unbuilt) would glue the next page's H1 onto the state-model example. Fix: append one LF (`printf '\n' >> factory/craft/test-design.md`); the page then equals spec A with findings 1, 2, 8, 9 byte for byte.

2. Definition fragment left on deep-look (blocks: no). b6 moved the usage-scenario definition to the page, but the Examples heading at factory/craft/deep-look.md:51 still defines it ("each a long route across features"): a later change to the page's definition leaves this line a second form. Fix:
   OLD `Usage scenarios, each a long route across features with what must hold (a start, not a list):`
   NEW `Usage scenarios, each with what must hold (a start, not a list):`
   (grep -F: 1 hit on d862548.)

3. Finding 10's sibling in requirements (blocks: no). factory/craft/requirements.md:63, in "The questions each requirement is checked with", still reads `- Boundaries named.`; the page says only an ordered range has edges, and requirements is read at `sources` and `plan`, where success 3 counts boundary checks on unordered fields. This is the same loose use finding 10 removed two sections below. Fix:
   OLD `- Boundaries named.`
   NEW `- Limits and cases named.`
   (grep -F: 1 hit.) Walked and left, with why: check-selection's critical-depth bullet ("boundaries ... where they apply"; ordered sense), requirements "a criterion written as one example" ("branches and boundaries" of a numeric rule), requirements "a blocker that changes the goal, a boundary" (scope sense), levels and report ("execution boundary", "name the boundaries" of a report).

4. Class examples dropped in the move (blocks: no). deep-look's removed boundary bullet named "Empty, long, pasted, zero and negative values are other classes: take those that fit the field's type"; the page's place keeps empty and pasted but drops long, zero and negative. The rule itself survives ("Only an ordered range has edges"; "the classes its type allows"), so this is not a lost rule; deep-look's example still tries 0 and -1. Fix, factory/craft/test-design.md:98:
   OLD `the classes its type allows: empty, one character, spaces only,`
   NEW `the classes its type allows: empty, one character, a long value, zero, a negative number, spaces only,`
   (grep -F: 1 hit; the witness keys stay green: no key quotes this line.)

5. Note, ORDER letter (blocks: no; no file edit). Spec 1 says N2's edits naming the page land "in the commit that adds it or after". b523eb0 (parent 3097dd0) names `test-design` in C3-2 and on five pages while the page does not exist in it (`git show b523eb0:factory/craft/test-design.md` fails). A26's invariant still holds: it covers a *launchable* stage, and `factory/data/stages.yaml` is absent, so nothing launches. On the merge branch's first-parent history the page (10651ef) comes before the sets (d862548). Recommendation, the Lead's call: merge the PR keeping that order (a merge commit or squash, never a rebase that puts b523eb0 first). In later parallel splits the designer should write ORDER as "in the merge that adds the page or after".

## Seam and class notes

- N1/N2 seam: both nodes edited disjoint files, both merges are clean, nothing was reordered. The craft-pages.yaml row was added between `check-selection` and `levels` with no change to its neighbours.
- Contradictions walked between the page and the five pages: invalid values (page: "may live in one case"; test-code: "its own parameter"; deep-look: "one invalid value per attempt"); depth (check-selection "chosen by meaning and risk" against the page's "by meaning and risk"); exploring (page: "the first wide, shallow look uses none" against exploration); roles from code (check-selection "never invent a role from the code" against the page's "never from the code"); values (test-code "come from its check" against the page's "cases and tests take the values"). None contradict.
- Sets against pointers: every page that names `test-design` sits only in sets that hold it (requirements: sources, plan; check-selection: plan; test-code: tests; deep-look: tests, reds, explore), except exploration in `product`. That pointer says techniques are *not* used there, so `product` needs no page (F6).
- Sizes (`wc -c`), base -> d862548: check-selection 20520 -> 16791, requirements 21413 -> 21003, deep-look 9312 -> 7898, test-code 17326 -> 17845, exploration 4199 -> 4218, test-design 0 -> 12686. Per set: `plan` +8547, `tests` +11810. The brief's "reading does not grow" is false, as K7 says.
- Inside the page, the Settings mistake and the Flags place both say "the off path is the one nobody tests". This repeat sits on one page in two different roles (a technique's mistake, a catalogue place), so it is not a second home.

## Spot-checks

- Page against spec: `pagecheck.py` extracts spec A, applies the review's findings 1, 8 and 9 (OLD/NEW) and finding 2 (inserted lines; each anchor 1 hit), and diffs the result with the built page. The only difference is the final LF (finding 1).
- Rule-loss walk: each removed check-selection, requirements and deep-look bullet was read against the page. All are rewordings, except the class examples in 4. Deep-look's "Check an access rule per role the requirements name" survives as the page's "forgotten for the others; the refusal path is the test; roles come from the requirements".
- Second homes: `runs.py` (7-word runs shared with test-design.md) found 56 runs on the base copies of check-selection, deep-look and requirements (positive control) and only labels on d862548.
- Plan success 1 (global counts): "boundary value", "decision table", "state transition" and "just below, at and just above" sit on test-design only, with test-code's pattern at 1 (witness).

## Trail

- Read: the spec whole, the plan critic review whole, the brief whole, the diff whole, test-design.md whole, test-code Examples, deep-look Examples, requirements headings and its four questions, craft-pages.yaml rows (ids, titles, criteria).
- `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py /home/user/wt/merge-td /home/user/wt/merge-td/forge/specs/20261211-test-design-page-spec.md` -> `PASS` (rerun after this file was written: trail last line). The worktree spec equals the main checkout's spec (`diff`: same).
- Scratch /tmp/claude-0/s/677096537136/scratchpad/t-10123PKP-1/: `pagecheck.py` -> one hunk, the last line, "\ No newline" only; `runs.py <root> 7` -> d862548: labels only; `ctl/` (base pages + new page): 56 lines.
- Byte check: final byte `b'\n'` and 0 CR on 15 files; test-design.md `b'.'`.
- `git log --graph` d862548: e24ee3f and b523eb0 both parented on 3097dd0; `merge-base --is-ancestor e24ee3f b523eb0` -> false.
- Grep `technique words` over factory/craft/*.md (counts per page; test-design 15, requirements 7, check-selection 4, deep-look 3); `grep -rnIl craft-pages forge/tools forge/tests factory` -> carry.py, test_carry.py, the yaml itself.
- Pinned-count grep `\b14\b.{0,20}(pages|rows)` -> 0 hits; the same shape on other numbers -> 3 hits (control).
- Witness rerun at hand-back: PASS.
