# Plan gate: the deep look in `product` and three text fixes (t-11113PEF, head 016198c12c)

Verdict: blocker (4 blocking fixes, all one-sentence texts; failure_class: capability). The design stands, no fork is reopened. With F1 to F3 and F12 in the spec, a builder can start.

## Findings

**F1. A breach a test can show has no way on (blocks; spec A1; `assignments.yaml`, `performer`/`product` and `plan`).** The product text places only "a breach no test can show" and "a suspicion you cannot settle". The deep look's best find is the third kind: two orders at once are both saved, repeatable, a test can show it. It ends as a `look` row. The planner is told of targets the performer *added*, never of what a look *saw*; `part_scope` sends him "where their rows are thinnest", away from it. `reds` takes "every failed test, open suspicion and place handed to you", so not this row. The report then lists it as a look, not a bug: node A finds card 25 and does not deliver it.
Fix, `performer`/`plan`, after "name the regression the change could break.":
> A product look (a `findings` row of `kind` `look`) that shows a breach or something odd gets a check.

**F2. A1 orders nearly the option LD-13 rejected (blocks; spec A1).** NEW: "break by it each `main` target and each later act ...: first two at once and a request that fails, then the page's other places where bugs hide that this product has." Read as an order, that is the page's whole list on every main target and later act, each with a control. "Go deeper only where a look shows something odd" comes after and limits depth, not breadth. Spec section 2 says otherwise ("goes on only where a look shows something odd"). "Two at once" also cannot be followed on a target that only reads. And `part_scope`, same brief, sends the next look "to the target furthest behind its share": deep looks on main targets oblige more looks at the ordinary ones; A2 does not settle that.
Fix, replace from "first two at once" to "is left to the checks.":
> a request that fails and, where it writes, two at once; another place the page lists only where a look or the story's risk points to it. The rest is left to the checks, whatever the shares below say.

**F3. B2-6 can make the report say something false (blocks; `red-analysis.md`, "Cases found missing").** "The report says that nobody but their maker has checked these cases" is absolute, and the page serves both roads. On a checked free request the checkers read the executor's cases before the report. The old words named only a critic.
Fix:
> The report names your cases as made by you, and as checked by nobody else when nobody has.

**F4. An unanswered question is shown twice at the end, under a wrong header (fix; not blocking; `part_bug_words` line 1, B1-5).** Run in live on the patched copy: one open `--bug` question plus the report's list. `park` prints the list ("Then end your turn") and below it "Asked, nothing waits for this; go on. Show them:" with the same question; `bugDoor` also reprints every open one at each hand-over. The mechanism is old; LD-14 makes it the common case and does not name this cost.
Fix (keeps the words the tests pin):
> Asked (skip it when you have shown it or a list above holds it), nothing waits for this; go on. Show them:

**F5. Two dividing lines for one question in live (fix; not blocking; B1-1, B1-2).** `part_ask` holds when "*part of* your work cannot go on"; B1-1 takes what "your work can go on without" and lists "a silence of the sources". A silent limit at `sources` fits both: the expectation cannot be written, the stage can end. By `--bug` the plan may be made before the reply.
Fix: both sentences (B1-1 and the story line of B1-2) begin "A question no part of your work stops for".

**F6. B1-1 lost where the file goes (fix; not blocking).** `ask` refuses a file outside the request's folder (run: "--file must be a file inside the request's folder"). In comparison no other text names the place, and "as for any question" is cut.
Fix: "write the question, with the answers you foresee, to a file under `.light-factory/free/%(task_id)s/evidence/` and run:".

**F7. B1-4 in night loses the question (fix; not blocking).** "leave one `findings` row with `kind` `learned`" replaces two rows; night has no command, so the `question` row that `part_story` asks for contradicts "one".
Fix: "leave a `findings` row with `kind` `learned`".

**F8. B3 asks about failures that never reached the product (fix; not blocking).** The edge table says no question is asked for those; the sentence, whose own example is "the stand is gone", has no such limit.
Fix: "and, when the product was reached, ask the person "bug or not": ...".

**F9. One DoD line cannot be run as written (fix; not blocking).** With no locale set, as here, `grep -cP '[\x{0400}-\x{04FF}]'` fails: "character code point value ... too large". With `LC_ALL=C.UTF-8` before `grep` it prints 0. Give it a control.

**F10. The spec does not say what the third pass can prove (fix; not blocking; section 7).** The two ways named first are the classes of cards 25 and 9 of the seeded project. They are ordinary testing ways, so one road holds, but finding those cards again there is weak proof of a general gain. Items 1 and 4 change in the same pass, so compare the `product` line alone with 1.01 and 0.65 USD.

**F11. `bug.md` lacks the exception `report.md` has (fix; not blocking; B2-7).** The rule bans the number of "a row" while the sample keeps "bug B-2". Add "a bug keeps its number of the report".

**F12. A3 as worded reds the universality scan (blocks; spec A3).** With the spec applied, `universality.py --base 160ee279` ends rc 1: a new `doc_heading` token "looked at beyond the requirements" in `assignments.yaml` and the story golden. The unedited tree gives rc 0. The spec's own DoD says "no new token".
Fix, the end of A3 (rc 0 with it):
> those no requirement asked for go into the answer, each with what it found, as the report page says.

## What A risks beyond the spec
- Price: `product` already costs two to four times the first pass (0.28 and 0.27 to 1.01 and 0.65 USD), and the price bar already fails (6.08 and 7.35 times). The page is small (9,657 bytes); the looks are the cost, and nothing bounds them but the text, hence F2.
- `tests` reads the same page whole and may break the same targets again.

## Verdict lines

node A, the deep look in `product`: blocker -- F1, F2, F12
B1, a question at its stage: fit_with_fixes -- F4 to F7
B2, no numbers or factory words: blocker -- F3; F11
B3, "bug or not": fit_with_fixes -- F8
OLD quotes: fit -- 37 replacements, each found in its file
free road's brief bytes: fit -- `TestSharedParts` and the rows golden green after the edits; with the `part_road_free` half left out, `TestSharedParts` fails "part_ask: not the old bytes"
LD-12 (no separate launch): fit -- `storyOwn` fills `test_page`; the page is in the folder
LD-13 (how deep): fit -- the ruling fits the evidence; the A1 text does not carry it (F2)
LD-14 (`--bug` for all): fit_with_fixes -- its cost is wider than named (F4)
LD-15 (`part_done_led`): fit -- the judging lists "every stage" in story 1's report, but there it is about the build and the report's writer wrote it; B2-1 covers it
LD-16 (FACTORY.md): fit -- both OLD texts stand, also at 8c6b4c6a, which changed other lines of the file during this review; section 4 already says such questions are asked at once
tests (Q5): fit -- they pin the change; the golden and `TestSharedParts` were seen red, the new line of A only green; about 4 test lines (estimate), no code
DoD: blocker -- its universality line fails (F12); F9
fit to the brief (Q1, Q2): blocker -- A's goal is not reached without F1
seams (Q3): fit -- additive, row and line counts kept; A before B serves LD-4
one home, no second implementation (Q6): fit -- none found: `road_open` has one user, the page name one source
code quality, hygiene, ratchets (Q7 to Q9): fit -- no code outside tests, no ratchet row raised
architecture, VARIETY, role judgment (Q10, Q11): fit -- no judgment moves into code; nothing blocks a stage on an unknown value; `kind` is free text
one road (Q12): fit -- the road difference is a data row; no project name; F10 is about proof
factory node: fit -- `project differs:`, `free agent:` and the harness answer are given and hold
readers: fit -- base 160ee279 is origin/main: yes; since fb293331 `factory/` changed in one commit, eef91a47

## The `--bug` trace (question 2)
`ask` writes `bug: true`; nothing parks (`partition`, `openNums`). The mirror writes `form` `bug`; no code reads `form` outside the record's print (search over `factory/`; control: the writer in `story_rows.go`). The person sees the question text and "what rests on it"; `status` says "question 1, open"; no print calls it a bug. The reply goes into the next brief, whichever stage. The refusal text naming "something seen on the product" is reached only on a free request. So nothing a person reads becomes false except F4's header under the final list.

class completeness: walked modes (live, comparison, night), stages, both roads, craft samples, stand or none, read-only target. Free siblings: `part_ask_list`, `part_unmade`, `free_final` and `part_build` stay right; the shared-page sibling is F3. "not critiqued|no critic|critic has" in craft and data: 3 places, all edited.

otherwise: way to break -- a target that only reads: F2; outcome of a look -- a breach a test can show: F1; mode -- live after "go on without": `--bug` still works, `part_ask` drops out, fine; who checked -- a free checker: F3; reply -- after the last brief: "not taken in", kept; cause -- a launch that broke: F8; project form -- asks for ids: followed.

replacement texts: F1, F2, F4, F5 (B1-1), F6, F7 applied to the copy and re-read: `tools/free` reds only `TestStoryGolden`, not rewritten there; F12 applied and scanned; F3, F5 (B1-2 line), F8, F11 re-read only; not re-read: none. F1 traced on a look that found nothing (no check), an odd one (a check, its expectation may be `none`) and no stand (no rows).

## Spot-checks
`explore` in `factory/`: 2 hits, as claimed. Card 18 asked after the report: true (`questions.md`, last row of pass2-story-2). `part_ask` in live only, `--bug` in live and comparison: true, run in three modes. Words per brief: `product` +183, `report` +115, others +73 (spec: about 170, 120, 60).

## Trail
Read: the files of `given:` (the frame spec not opened; `RULES.md`, `FACTORY.md`, the readers file and the pass's files in part); `stages.yaml`, `story_rows.go`, parts of `next.go`, `run.go`, `gates.go`, `record-schema.yaml`.
Run in a scratch clone, every edit of the spec applied by script:
- `go test ./tools/free ./tools/rows ./tools/pages_check`: first red only in `TestSharedParts` and `TestStoryGolden`, as the spec foresees; green with the spec's test edits and a new golden.
- DoD greps: 1, 7, 5 at the base, 0, 0, 0 after. `universality.py --base 160ee279`: unedited rc 0, spec applied rc 1, with F12 rc 0.
- A throwaway test for `ask --bug` in three modes and for the final list.

probe: none -- plan gate, no new behaviour in the tree
