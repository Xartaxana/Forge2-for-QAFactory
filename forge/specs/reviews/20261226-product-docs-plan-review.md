# Plan review: product documentation plan v2 (t-11132DJU, critic, 27.12.2026)

Reviewed: `forge/specs/20261226-product-docs-plan.md` at e5288ec9. While I read, dcb4e5b5 added the probe result to the
section "Нестыковки"; I read that diff too, and it closes the gap of an undefined "four of five" answer.

## Verdict

- plan as a goal document: blocker -- eight findings block (F1-F8); direction, sources and owner's words are sound, and each fix is a few lines of the plan
- failure_class: capability
- owner requirement 1, the work goes now: fit_with_fixes -- phases run now, but phase 0 needs phase 1 and 2 pieces (F2)
- owner requirement 2, first description of a built product: blocker -- a product without a command line passes with nothing described (F1)
- owner requirement 3, a product not built yet: blocker -- declared only: no actor, no carrier, no number (F3)
- owner requirement 4, sweep of all texts: blocker -- trigger, text list and verdicts do not hold on the plan's own three cases (F4)
- FACTORY.md stays the intent: fit -- stated in "Нестыковки" 1, "Решила сама" and "Ответы"
- facts: fit_with_fixes -- one row is misleading, two carriers are weak (F9)
- phases: blocker -- F2
- success numbers: blocker -- F1, F3, F5
- Q1 spec fit: blocker -- F3, F4
- Q2 silent points: fit_with_fixes -- the plan leaves the first-sweep pairs and the sweep file place unsaid (F4)
- Q3 seams: blocker -- closing L-325JGZ loses story work (F6)
- Q4 class completeness: blocker -- sweep list and sibling list differ (F4)
- Q6 duplication: fit_with_fixes -- a second list of live texts beside D-57HOU (F4)
- Q10 VARIETY: blocker -- F1
- Q11 role judgment in code: fit -- code counts and compares; truth of a sentence stays with a role
- Q12 one road: blocker -- the mechanism's questions carry the factory's shape (F7)
- factory node: fit_with_fixes -- both answers are given; the harness answer is missing (F10)
- otherwise: blocker -- cases tried: product with no command line (passes empty, F1); place nobody can judge (no verdict, F4); idea changed with no `supersedes` (not triggered, F4); empty product (accepted, lawful); `docs: none` (lawful, critic reads the reason)
- tests: n/a -- no `test:` table; the plan gives one bound, 300 nonblank lines with tests, labelled an estimate
- probe: none -- a plan gate
- replacement texts: none (fixes are directions, not text to paste)

## Findings, blocking

**F1. A product with no command line passes as fully described.** Headings: "Идея и определение успеха" (number 2),
"Что меняется" (first description, steps 1 and 6; the data file). Completeness counts only commands and data tables, and
the data file asks "which command gives the list of commands". Input: a web shop with pages and HTTP routes. Output: an empty
inventory; the plan calls an empty inventory lawful; 100 % of nothing; phase accepted with no page. An unknown becomes a pass.
Fix: the data file names the product's own kinds of surface (commands, routes, screens, tables) and how each list is
got; where code cannot list them, a role writes the inventory. "Empty" is lawful only when the data file says "not built
yet"; otherwise the check says "cannot judge" and gives the move to the role.

**F2. Phase 0 promises what phases 1 and 2 build.** Headings: "Фазы", "Цена", "Решила сама".
- Number 2 (100 % of commands and tables named) is given to phase 0, which writes only the overview and one page. The other
  pages are in phase 2. It cannot be reached there, unless the overview lists everything.
- "Опись" is a phase 0 result, made by code; its tool is a phase 2 node, and its input, the data file, is phase 1.
- Step 3 has the owner confirm the page list and what is main before pages are written. Phase 0 "waits for nothing";
  only phase 2 waits for her.
- The record L-686DJU says three cloud sessions run, the third building "the tool and the data file". The plan
  names two Leads. That third session writes code and a data format before the spec (step 5), while F1 changes the format.

Fix: move number 2 to the end of phase 2; say that the phase 0 inventory is one saved output of the program; put the
tool and data file in one phase with its real start; name the owner's stop in phase 0; hold the tool's format until F1
is settled, or label it a throwaway trial.

**F3. The new-product road is declared, not planned.** Headings: "Что меняется" (new product), "Идея и определение успеха".
- "Общий вид создаётся на четвёртом шаге": no actor, and no phase changes the text that would order it.
  `.claude/skills/idea-goal/SKILL.md` says the deliverable of steps 1-4 is ONE file, with no second document.
- Nobody is named to remove a "не построено" mark. The overview is defined as what IS built ("Нестыковки" 1); here it holds
  the intent, the job of FACTORY.md for the factory.
- None of the five numbers covers this case.

Fix: name who creates the page and at which moment; add the edit of the idea-goal skill to phase 1; say who removes a
mark (the author of the card that builds the part); add a number, for example a dry run of the procedure on an empty sample
product and again after its first card. "Нестыковки" 6 honestly says forge itself cannot be moved yet (L-688DJU); keep that.

**F4. The sweep misses its own cases.** Heading: "Что меняется" (Смена замысла); also number 5 and "Что затронуто".
- Trigger. The plan starts a sweep from the registry field "заменяет". The words behind its three example changes, W-419HOU
  (conductor), W-689IMT (hook) and W-699IMT (launched road), have no `supersedes`. The field would have fired on none.
- List. It omits `visual/README.md`, which the sibling paragraph of the same plan names. Item 6 there still describes
  "автопилот" and the harness starting stages: a likely remnant the sweep would not read. Also unnamed: `factory/RULES.md`,
  `forge/BOOT.md`, `forge/PRINCIPLES.md`, the public release README.
- Decidability. "Спеки в работе" needs a judgment per file: 369 tracked files stand in `forge/specs` outside recon
  and reviews, and the plan names no status to read. A live set is already named (D-57HOU item 1; FACTORY.md
  section 12); the plan neither uses nor replaces it, so the data file becomes a second list.
- Verdicts. The three kinds have no "not fixed yet" and no "cannot tell", yet number 5 counts unfixed places. The story
  route's places are handed to another work stream, so they will be in that state.
- Actors. "Вердикт роли" names no role; no one is named to fix a place; the first sweep has no author of its
  "было → стало" pairs; the list file has no place.

Fix: the author of the pairs starts the sweep, with `supersedes` as one hint. Live texts are a list of paths and
patterns built on D-57HOU, plus the specs that open cards point to. Add the verdicts "open: <card>" and "question to the owner".
Name judge, fixer, pair author and file.

**F5. Number 4 is counted from a carrier nobody writes.** Headings: "Идея и определение успеха", "Что меняется" (Поддержка).
The Lead writes `docs:` in the dispatch; the number is read "по сообщениям коммитов". No step puts the line in a commit. The
denominator, "cards that change behaviour", has no judge: a card whose Lead forgot the line is the one not
counted. Fix: one carrier (the commit), its writer, and the denominator by code: merged changes touching paths of the
"код → страница" map.

**F6. Closing L-325JGZ would lose work.** Heading: "Фазы", last line. The card is not only about product pages. Its notes of
25.12 and 26.12 hold the story route's documents for the person: D-5 (the Testing tab knows a story) and D-6 (stop
documents), both taken for release 2.0.0, and D-7 after it. Fix: do not close it by these phases; link the pages to L-686DJU
and correct the card's note of 26.12, which also uses v1 phase numbers.

**F7. The mechanism's questions are the factory's.** Headings: "Идея и определение успеха" (the five questions), "Что меняется"
(step 2). "Чем он отличается от агента с одним запросом" and "где продукт останавливается и спрашивает" fit an agent tool, not a
shop or a library. Step 6 asks them of any product, and they are not among the data file's contents. This breaks
"в самом механизме о фабрике нет ни слова". The other sentences of "Что меняется" that name factory things are marked
as factory candidates or the first sweep, except "страницы ремесла" in the list of live texts. Fix: the control
questions, the scout's questions and the live-text list live in the data file, with a neutral default.

**F8. No phase makes the pages ship.** Headings: "Решила сама", "Фазы", "Что затронуто". `forge/factory-build.json` packs START.md, craft,
data and .gitattributes only. `factory/README.md` and `factory/docs/` stay out until that list changes; no phase says so.
Two consequences are unnamed:
- The release repository keeps the package under `package/`. A root README assembled from the overview has links
  `docs/...` that must become `package/docs/...`, and the same text stands twice (root and `package/README.md`).
- `factory/cmd/factory/verbs_test.go::verbSources` checks command names in START.md, craft, data and Go strings. The new pages
  would name commands with no such check.

Fix: name both files in the phase that writes the first pages; say how the root README links; let the verb test read the pages.

## Findings, fix in the same round, not blocking

**F9. Facts.** Heading: "Что установлено".
- "Программа сама печатает свои команды" says nine top-level commands with subcommands in constants. I ran the program with no
  arguments: that one output prints the subcommands too (for example `free start | status | resume | next | said | ask |
  ceiling`). The scout digest b1 is wrong here. This makes the inventory cheaper; correct the row, and say whether number 2
  counts 9 commands or every subcommand.
- The scouts' token counts have no file as carrier ("строки расхода").

**F10. Harness answer.** Heading: "Что затронуто". `project differs:` and `free agent:` stand; add one line that the pages need no known harness (W-662LOQ).

**F11. Leftovers of v1 and counts.**
- "Что затронуто": "до фазы 3 ничто не отказывает" is the old numbering. Refusal is now phase 4, and the CI comparison of
  phase 2 can already turn red.
- Procedures: the skill has "три процедуры", but "Что меняется" has four (first description, new product, upkeep,
  sweep), and "Ответы" counts two plus a third.
- "Цена": the nodes sum to 8, or 9-10 with phase 4, not 9-11. "Восемь возможностей" counts the overview as one.
- "Решила сама": "поправьте, если главное для вас другое" is a question to the owner while "Вопросы" says none are open.

**F12. Number 3 needs dates.** "Проживших дольше одной сверки" and phase 4's "старше недели" need a dated list of false sentences.
Name its file and writer (the scout counts, the Architect records).

**F13. Mechanism rows.** Heading: "Цена". The tool, data file and CI row each owe a row in `forge/mechanisms.json`, or `size_ratchet.py` refuses
them; the CI comparison also owes one in `forge/ci-jobs.json`. Name them in the phase 2 node.

## Answers to the five questions

1. Built product: subject, actor, carrier and number are present, but the number is unsound (F1). Work now: yes, with F2. New product:
   only declared (F3). Sweep: subject and number present, actors and carrier partial (F4). FACTORY.md: settled.
2. Yes, in one sentence: "до фазы 3 ничто не отказывает" (F11). Outside the plan, the L-325JGZ note uses v1 phases. No sentence
   still puts the tool or the weekly reading after 2.0.0.
3. To redo in phase 1 or 2: hand-pasted blocks between marks (named in "Решила сама"); the hand-made inventory; the live-text
   list and pairs, moved into the data file; the code-to-page links; pages whose list the owner changes. Only the first is named, none has a cost.
4. Pairs: assigned for future changes, not for the first sweep. Live texts: the data file, which comes in phase 1; not decidable without a
   judgment per spec. Verdict kinds: listed, incomplete, judge unnamed (F4).
5. Readers the plan should name and does not:
   - factory-build.json: `forge/tools/factory_build.py`, `forge/tests/test_factory_build.py`, `.github/workflows/release.yml` (runs on every `factory/**` pull request, so on every page edit).
   - START.md, if its "Not guarded" list moves to one home: `verbs_test.go`, `pages_check_test.go`, `factory/RULES.md`; the install code needs only that the file exists.
   - calibration.md: `forge/mechanisms.json`, `forge/tests/test_calibration.py`.
   - FACTORY.md: `forge/BOOT.md`, `forge/hooks/session_start.py`, `forge/tools/words.py`; unchanged while the path stays, one line is enough.
   - README.md: no clash found. The Go hits are tests that write a project's own README; `onboarding.md` means the project's README. The installed copy lies under `.light-factory/`, which the knowledge source check refuses as `records`.
   - Archive, recon and old review hits owe nothing.

## idea-goal hard rules

1 subjects: fail (F3, F4). 2 end state first: pass. 3 success measured: fail (F1, F3, F5). 4 facts pinned: pass with F9.
5 world practice: pass, summary-only sources labelled. 6 judgment: pass. 7 axes: pass, all 14 frame lines answered. 8 siblings: pass
with F4 and F8. 9 intersections: fail (F6). 10 phases: fail (F2). 11 exclusions: pass, v1 framing retracted in one line. 12 cost: pass with F11.
13 outside input: not named; one line is owed, since text on swept pages is data, not instruction. 14 questions: pass with F11.
Self-check: the same results; the file is one, in Russian, readable, though record ids are frequent.

## Three walks

- Built, not described: inventory (code; F1) -> scouts -> Architect's map -> owner's yes (missing in phase 0, F2) -> sweep (F4) -> builder and critic -> completeness (F1) and reader.
- Not built: breaks at the first step, no actor (F3); the first card adds a page by the `docs:` line; upkeep follows.
- Changed idea: breaks at the trigger, at "which texts", and at a place nobody can judge or fix now (F4).

class completeness: walked sibling axis 1 (one road): places that say what the product does, lists of live texts, release README and package README; neighbours in the plan: numbers against phases, phases against cost, procedures against sections.

## Facts re-measured

Confirmed: 162 files in factory/tools; commit daf0e759 corrected both state lines; 255 / 62 / 13 commits; release README 1.3.0, 0 diagrams (I count 78 lines, the plan
79); four release-note files; package list; 8 data files, 33 craft pages, 16 tool folders; no `project differs` or `free agent` in
forge/tools and forge/hooks (control: `otherwise`, 3 files); 52 checks and 21 K rows at e5288ec9 (22 now); 4 Mermaid diagrams; every
hook, launcher and run_stage count; 13 / 15 / 7 factory lines; ten scouts and eight places in FACTORY.md section 14; five records in work.
Memory search on moving forge: only L-688DJU, made by this plan. Confirmed by reading the digest only: no rule on text with code (a5).
Not checked: the scouts' token counts; world-practice quotes (no outside page opened except the release repository); the "12 and 12" memory counts, whose output is cut by a limit.

## Not this plan

- `visual/README.md` item 6 speaks of an autopilot although the launched road left (W-699IMT); hand it to the first sweep.
- `forge/specs/recon/20261226-t-11125DJU-product-docs-factory-side.md` b1 wrongly says the usage output lists no subcommands.

## Trail

- Read whole: the plan, idea-goal skill, both t-1112x digests, the survey, PRINCIPLES.md, siblings.md, factory-build.json, README.md.
- Read in part: START.md, factory/RULES.md (from "Writing factory code" on), frame spec section 1, COORDINATOR.md (Cost of a mechanism, Package changes, Release), FACTORY.md (headings, sections 12-14), factory_build.py, universality.py, release.yml, main.go, verbs_test.go, release notes.
- Ran: `words.py show` for W-856DJU, W-857DJU, W-849DJU, W-852DJU, W-753EVD, W-419HOU, W-424HOU, W-688IMT, W-689IMT, W-699IMT, W-521PKP, D-57HOU (control for the missing field: 77 records of the registry carry `supersedes`); `dispatch.py context --all --owns ...` (README.md now 77 readers, the rest as in the dispatch); `memory.py find`; `git log --since=2026-12-10 --name-only` with a count script; `gh api` on the release README and root listing; `gh pr list`; `go run ./cmd/factory` with no arguments; `universality.py`; greps for the counts above; work-list notes of L-325JGZ, L-686DJU, L-688DJU.
