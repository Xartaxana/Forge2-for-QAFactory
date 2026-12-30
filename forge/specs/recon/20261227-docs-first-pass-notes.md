# Notes of the first description pass (the factory, 27.12.2026)

Phase 0 of `forge/specs/20261226-product-docs-plan.md` (v4), the procedure "the product is built, there is no description". Written by the coordinator of the cloud session 1e5c3234 (the Architect by its model) while the reasons were in context. The Architect of the plan writes the skill from it. The file has two parts: the state of the pass (what a session that continues it must know) and the lessons.

## State of the pass (kept current; the last edit is the truth)

- Branch `claude/gallant-faraday-nj568o`, draft pull request 323 into main. `origin/w/merge-20261226-docs` merged three times; the last merge brought plan v4 and its re-review.
- Step 1, inventory: `forge/specs/recon/20261227-factory-inventory.md`. 24 commands and subcommands (section 6), 8 data tables and 2 host profiles: 34 items.
- Step 2, scouts: ten tasks t-11134ERL to t-11143ERL, digests saved verbatim under `forge/specs/recon/20261227-t-<task>-<slug>.md`, each accepted by trail with a spot check.
- Step 3, the capability map: `forge/specs/recon/20261227-factory-capability-map.md`; its page list is a proposal for the owner (work-list record L-689ERL).
- Step 4, pages: `factory/README.md` (t-11144ERL) and `factory/docs/free-request.md` (t-11145ERL), each by its own builder in its own worktree; the pages are in `forge/factory-build.json::package` (`README.md`, `docs`), and `factory/cmd/factory/verbs_test.go` reads them (t-11146ERL).
- After the owner's word of 27.12.2026 the seven capability pages were written and accepted in the same pull request: see the section "The seven capability pages" at the end of this file.
- Step 5, the critic t-11148ERL: `forge/specs/reviews/20261227-product-docs-first-pages-review.md`, verdict blocker, six blocking findings, all text; one fix round by two fresh builders; the re-review and its result are in the pull request text.
- Step 6, the reader test: `measure/runs/20261227-docs-reader-test/README.md`.
- Step 7, the completeness count: in the pull request text and in the reader-test folder's neighbour section below (Counts).
- Decided by the Architect of this session (each can be undone):
  - The overview is `factory/README.md`: scout t-11134ERL found no code that reads a README.md and the one project walk skips `.light-factory`; plan v4 says the same. The remaining risk is an instruction that says "the README" to an agent whose current folder is inside `.light-factory/factory/`; no code guards it.
  - The builder's card is `L-686DJU`, not `L-325JGZ`: plan v4 ties the pages to the idea record and leaves L-325JGZ open.
  - The inventory counts every subcommand (plan v4).
  - The completeness count is given twice: named anywhere on a page, and named outside the generated block, because the block holds the whole usage output and names every command by itself.
  - The capability page carries no generated block: the one block name the seam allows is `commands`, and a second copy of the whole usage output on a capability page would only repeat the overview.
  - The verb check reads a page whole as prose and its one-line code spans as printed commands, and a page never counts as naming a verb: the overview holds the whole usage output and would make the converse check always pass.
  - No row was added to `forge/siblings.md` for the new main document: the file holds one axis born from a caught case and says an axis is never added by analogy; a register of main-document owners does not exist there. A question for the plan's Architect.
- Found on the way and filed, not fixed (factory code is another node's zone): L-690ERL (a secret in the person's answer is stored unmasked and can be committed), L-691ERL (eight places where the factory's texts or data say more than code does).

## Lessons

### What worked

- The denominator first, from the program itself. The built program's usage output and a `find` over the data folder gave 34 items in minutes, before anyone read a line of code. Every later claim of completeness is a count against that list.
- One scout per capability, all in one message. Ten scouts on the cheapest model ran in parallel; each got one question of the same form: what the capability does, by which commands, what it stores and where, where it stops for the person, what it does not do, with each negative searched and a positive control of the same form. The digests, saved verbatim, became the `given` of the page builders and nothing else was needed to write the pages.
- A capability too large for one digest was split by kind of question, not by folder: "the road of a request" and "its gates and stops".
- The builder's truth edge: every sentence rests on a digest, the inventory, or code the builder read; what none establishes is left out and listed under `not established:` in the hand-back. Both builders returned such a list (seven and four items), and none of those claims reached a page.
- The generated block as a DoD: `diff` of the block's usage lines against the program's own output. It cannot go stale silently in this pass, and it is the seam the tool of session C takes over.
- The critic was told that the digests are leads and the bar is code. It ran the program in a scratch project (two short scripts) and found what reading could not: a secret in an answer stored unmasked, a plan problem that does not stop the request, `stop` drawn as going back into the work. Six blocking findings in 221 seconds, each with its carrier and a replacement sentence, so the fix round was mechanical.
- The reader test on the cheapest model costs almost nothing ([private] tokens, 11 seconds, carrier: the launch's task notification) and has a second output worth asking for: a line `unclear:` naming sentences that read two ways. Both named sentences turned out to be imprecise against code.
- Scouts met defects of the product while describing it. They were kept apart from page text (a section of the map, then one work-list record) and never entered a page.

### What got in the way

- A DoD check that passed without checking. `grep -P '[\x{0400}-\x{04FF}]'` fails with an error in the container's locale, so `! grep` was true for any page. Both builders caught it by a positive control. The form that works: `LC_ALL=C.UTF-8 grep -cP ...` with a control line holding one Cyrillic letter.
- A gap in the dispatcher's own spec. The verb check was specified "in prose mode" with the invariant "a page naming an unshipped command fails"; prose mode skips a word after `factory` that is no command. The builder measured it and asked. The dispatcher should have run the probe line before sending the edge.
- A blocker verdict on pages written from accepted digests. The digests were true; the false sentences came from joining two true statements into one wider one ("text that holds a secret is refused or masked"), from a diagram that drew a choice as one arrow, and from a path written as the repository has it, not as the installed package has it. A digest proves its own claims, not a sentence built from them.
- The commit gate refused the critic's verdict file: its trail quoted the probe's fake password. The value was masked by hand. A critic that probes secret handling should write the probe value masked in its report.
- The plan changed twice during the pass (v2 to v4) and the task named a card the plan later replaced; three merges of the plan branch, and one decision (the card) taken against the task's letter by the plan's newer text.
- `forge/TESTING.md` item 5 (no more test lines than code lines on a branch) cannot hold for a change that is a test alone, which plan v4 orders. Accepted knowingly; a question for the plan's Architect.
- The order of acceptance. One critic per topic means the builders' accepts wait for a verdict that needs the merged state; the owns check was done by hand before each merge (`git diff --name-only <cut>..w/<task>`), because after the merge the diff is empty.
- A count written without its carrier was wrong once (the data files), and was fixed only because the next step counted again by command.
- Small host facts each cost a failed command: the factory builds with `GOTOOLCHAIN=go1.26.12` in the container; python and git commits need the 3.12 venv first in PATH; `git add` and `git commit` in the main checkout take named files only.

### What a session describing another product needs to be told

1. Start from what the product says about itself: run it for its usage, list its data files by command, and write the counts with their commands. Count every subcommand. This list is the denominator of everything later.
2. Split by what a person can do with the product, eight to ten capabilities, not by package or folder. A capability whose digest would not fit is split by kind of question.
3. The scout's question, the same for each: what it does; by which commands and flags; what it stores and where, as code builds the path; where it stops and asks the person, with the choices; what it does not do, each negative searched with a control; what looks claimed in a text but is not in code. The digest is saved verbatim.
4. Decide before the pages: the overview's file name and whether any code or instruction would trip on it; how the pages reach the product's package; which check reads command names and how a page joins it (a page describes, it must not satisfy a check meant for instructions).
5. The builder's edges, reusable as they stand: truth by carrier with a `not established:` list; plain words before a name; commands in backticks, and no "program command word" in prose unless the word is real; a default is called a default with what changes it; paths as the installed product has them, from the project root; no record ids, no money amounts; the section of what the product does not do is built from the searched negatives; one generated block with the exact markers; diagrams with quoted node texts, and every choice drawn as its own arrow.
6. The DoD commands: the block against the program's output; the number of diagrams; the script check with its locale and a control; the name check; the package build into a folder outside the repository.
7. The critic reads against code and runs the product in a scratch project; the digests are leads. Ask for a replacement sentence with each finding. Expect a blocker on the first round and plan one fix round by fresh workers who carry only the page and the verdict.
8. The reader test: a fresh worker on the cheapest model, one file, the five questions, "the page does not say" is valid, plus the `unclear:` line. Run it before the fix round, so that its unclear sentences are fixed with the critic's findings, and once more after.
9. What the product's code contradicts in its own texts goes to the work list as the product's defect, never into a page and never into the same round.

### Counts

- Reader test: five of five answered from the overview alone, in run 1 (before the review's fixes) and in run 2 (after); `measure/runs/20261227-docs-reader-test/README.md`. Run 1 scored five of five on a page that held six false statements: the reader test measures whether the page answers, the critic whether it is true, and neither replaces the other.
- Critic: first review blocker (six blocking, six smaller, all text); re-review: the capability page fit, the overview one diagram block and one pronoun (the block was the first review's own replacement text); a last wording round checked by the Architect against the re-review's lines. Three rounds for the overview, two for the capability page.
- Completeness, by hand against the inventory's 34 items (carrier: the pages at the head of the pull request, counted with `factory <command> <subcommand>` and the data file names): named anywhere 34 of 34 (all 24 commands stand in the generated block, all 10 data files are named in the overview by what they hold); named in the pages' own text by name 14 of 34 (13 commands, 1 data file). Not yet named in the pages' own text: `host_adapter list`; `knowledge add`, `list`, `set`, `stale`; `journal refile`; `collect words`, `collect finding`; `dashboard page`, `archive`, `show`; nine data files by file name.
- Cost of the page work, from each launch's task notification (`subagent_tokens`, `duration_ms`): overview builder [private] tokens, 175 s; capability page builder [private], 232 s; verb test builder [private], 152 s; critic [private], 221 s; fix builders [private], 132 s and [private], 128 s; re-review [private], 134 s; last round [private], 56 s; reader tests [private], 11 s and [private], 16 s. Sum [private] tokens for two pages, a test change, two reviews and two reader tests. The ten scouts and the coordinator's own context are not in this sum (their numbers were not kept in this file).
- Wall time from the first builder's launch to the last accept: about 25 minutes by the journal's `ts` (23:26 to 23:50 UTC, 26.12.2026).

## After main e8c3879c: the description went stale within three hours (27.12.2026)

What happened. The pull request was marked ready at 01:59 UTC with CI green. At about 02:00 main moved (pull request 324, the collect skill): a new command `factory collect pack`, a flag `--command` of `host_adapter register`, a second chat command `qa-collect`. The neighbour session C saw it with its tool (`product_docs.py blocks`: the generated block differs in one line) and wrote to this session. The pull request also showed a merge conflict in `factory/cmd/factory/verbs_test.go` (both sides changed one line of one test).

What was done. Main merged (the conflict kept both sides: main's `commandTexts` and this branch's page pass). Scout t-11151ERL read the change against both pages: no sentence false, four incomplete, two usage lines stale (`forge/specs/recon/20261227-t-11151ERL-collect-change-against-pages.md`). Builder t-11152ERL made five changes with the dispatcher's wording. Critic t-11153ERL ran the program in a scratch project and gave a blocker on four of the six new sentences (`forge/specs/reviews/20261227-product-docs-collect-change-review.md`); a fresh builder copied the four replacement texts; re-review t-11154ERL fit (`forge/specs/reviews/20261227-product-docs-collect-change-rereview.md`).

Lessons for the skill.

- A description is true of one commit. The generated block is the cheapest alarm: one `diff` of the block against the program's usage output showed the change before any reading. Before a description's pull request is marked ready, and again after every merge of main, that diff is run; a difference means the pages are read against the change, not only the block rebuilt.
- A change of the product is described by the same road as the first pass, in small: a scout on the diff against the pages (which sentences does the change make false or incomplete), a builder, a critic with the program. The scout's question that worked: every sentence of the pages that mentions the changed commands, folders or checks, each with "still true" or "now incomplete" and its carrier.
- The dispatcher's own exact wording is not safer than a builder's. Four of the six sentences the Architect wrote into the dispatch, after reading the code, were too wide: "each mail address" (the pattern knows one form), "tells git to leave the folder out" (not when the person's own file stands there, not for a file git already tracks), "what the factory recorded about its own work" (five folders of one place), and the pack's content with the person's words left unsaid. All four were found by runs, none by reading. A sentence with "each", "every", "always", "never" or an unconditional effect on another program (git) is run before it is written, or written with its condition.
- The scout's digest carried the same overclaims ("keeps the folder out of git", "each ... mail address masked"). A digest says what code does; the conditions under which a neighbour program does its part are not in the code the scout reads. The critic's run is where they show.
- Cost of following one product change: scout [private] tokens, builder [private], critic [private], fix builder [private], re-review [private]; sum [private] tokens, about 25 minutes of wall time (02:00 to 02:16 UTC by the journal, plus the CI run). Carrier: each launch's task notification.

Counts after the change. The inventory is 35 items (25 commands, 10 data files). Named anywhere on a page: 35 of 35 (the block holds all 25 commands). Named in the pages' own text by name: 15 of 35 (the 14 before and `collect pack`). Session C's tool counts by its own rule and printed `named 12 of 35` on this tree before the fix: the two counts use different rules for what "named" means, a question for the plan's Architect (which rule the completeness number in a pull request follows).

## The seven capability pages (27.12.2026, after the owner's word on the page list)

The owner confirmed the page list at about 12:14 UTC: all pages are needed, safety is its own page, the pages may be written by parallel workers. The journal and collect were made two pages by this session's decision; the owner confirmed it after the pages were written (W-860ERL: keep two; the page of the story route waits until the route is built, it is still changing). Written: `factory/docs/install.md`, `knowledge.md`, `craft-pages.md`, `journal.md`, `dashboard.md`, `collect.md`, `safety.md`; the overview links them. All are accepted; the journal of session 1e5c3234 holds every round.

How it went. Seven builders in parallel, one page each, each with the scout digests of its capability, the program in a scratch project and the truth edge. Four critics, two pages each (collect alone), sentence by sentence against code and runs. Then fix rounds by fresh builders and re-reviews on the fix diff alone.

Counts (carrier: the verdict files `forge/specs/reviews/20261227-product-docs-pages-<a|b|c|d>-review.md`, `-rereview.md`, `-c-rereview2.md`, `-older-pages-review.md`; blocking + not blocking):

| Page | First review | Re-review of the fix round | After that |
|---|---|---|---|
| install | 6 + 3 | 0 + 2 | last round, word for word |
| craft-pages | 2 + 2 | 1 + 1 | last round, word for word |
| dashboard | 6 + 2 | 1 + 0 | last round, word for word |
| journal | 4 + 1 | 0 + 2 | last round, word for word |
| safety | 3 + 4 | 0 + 2 | last round, word for word |
| knowledge | 10 + 4 | 5 + 1 | a round of shorter texts; a second re-review, 1 + 1; a round that cut two sentences |
| collect | 7 + 4 | 4 + 2 | a round of shorter texts, checked by the Architect against the verdict's run tables |
| overview and free request (links, ten corrected sentences) | 4 + 1 | not sent again: the fix is the verdict's five sentences word for word | three twins in a small batch |

No page passed its first review: 38 blocking sentences in seven pages written by builders who had run the program. No re-review was clean either: 11 blocking sentences in the fix diffs, and most of them were the first critic's own replacement texts, true for the cases that critic ran and false for one more (a stop at the closing list; a key outside the table; a table key at a stand the store does not know; an address with a mark right before the `@`; a price found by the start line when no session id is known).

Lessons for the skill.

- The loop "false sentence, replacement with one more condition, re-review" does not converge for a sentence about edge behaviour. Every condition added is a new universal claim over a grid nobody has run whole. What converged, at once, was the opposite direction: say less. A sentence states the main behaviour; an edge is named as an example ("for example", "can stay", "can be saved"), not as a rule; a clause that a run breaks is cut, never patched. The knowledge page went from 5 blocking to 1 in the round that did this, and the one left was cut too.
- This belongs in the builder's edges from the first round, not in the third: "a sentence about what the program does in a case other than the main one is written only with the run of that case and of one neighbour case; where the cases form a grid (kinds of row, of stop, of address), the sentence either carries the whole grid, run, or says less and marks its examples as examples".
- A replacement text is a new sentence whoever writes it: the critic's (11 of them false in a case), the dispatcher's (the Architect's shorter texts for the collect page were broken by the builder's runs in two places: "stays" for a name spelled otherwise, "one or two characters" for a name in another script), the builder's. The fix builder's rule that worked: copy as given, run the case and one neighbour, and if a run breaks the text, cut and report, never add.
- The re-review must be told that the first critic's texts are not true by authority and to read each added sentence as new; told so, each re-review found what the first had brought.
- A critic that gives a run table with a finding (the collect re-review's table of seven priced requests, the knowledge builder's grid of row kinds) makes the last round checkable by the coordinator without another critic: a shorter sentence is compared with each cell.
- Describing a product at this precision is also a test of it: 32 observations of the program's own defects and rough edges came out of the same runs (`forge/specs/recon/20261227-factory-defects-met-by-docs.md`), among them a panic and an onboarding that ends `done` with no mark. They were kept out of the pages and out of the round.
- The commit gate refuses a literal secret-variable name that a critic quotes in a verdict; the critic dispatch should say that the name of such a variable is written in words, as well as "mask any probe value".
- Workers ran `ci.py --local` twice because the first run went through `tail` and lost the exit code; the dispatch should give the command without a pipe.

Cost of the second half of this work (re-reviews, last rounds, the two older pages; carrier: each launch's task notification, `subagent_tokens`): three re-reviews [private], [private] and [private]; five last rounds of one or two sentences [private], [private], [private], [private] and [private]; the collect fix round [private] and its re-review [private]; the knowledge round with the grid [private], its re-review [private] and the last cut [private]; the collect last round [private]; the older-pages builder [private], its critic [private] and its fix round [private]. Sum [private] tokens. The first half (seven page builders, four first critics, six first fix rounds) was not summed: its notifications left the context at a compaction. A one-sentence fix costs [private] tokens in a fresh builder, almost all of it reading the rules and the page.

Counts at the end. 25 commands and subcommands by the program's usage output, 10 data files: 35 items. Commands named in the pages' own text, the generated block removed: 25 of 25. Data files named by file name: 5 of 10; the other five are described by what they hold. Counted by a script over `factory/README.md` and `factory/docs/*.md` searching `factory <command> <subcommand>` and each file name.
