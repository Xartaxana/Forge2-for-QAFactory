# Spec: a self-check in every craft page's How checked (audit fixes item 12; t-10182PKP, designer r0)

## Revision r1

r1 Lead edit after re-review t-10196PKP: "and when" carried into p17, y1 and the section C item 16 line; F5 (a) in N1 owns and DoD (forge/mechanisms.json cost).

r1 (t-10193PKP): forge/specs/reviews/20261212-page-self-check-review.md findings 1-7 and the Lead's rulings after it (rulings file, "Self-check spec"); nothing else changed. r0 (t-10182PKP): F1-F4 ruled (a).
- 1 -> p6 bullet 2; landed global_counts line -> A, Readers
- 2 -> p17 bullet 4; y1 the stand row's criterion (ruling: owns widen); E stand and index keys; item 16 line; F5 -> 1, A, C, E, Readers, Forks
- 3 -> p5 bullet 1 -> A
- 4 -> c3d NEW -> B
- 5 -> c4 NEW; c3a head line key -> B
- 6 -> c3e NEW -> B
- 7 -> W-81 line for the Lead -> C

Brief: plan item 12; audit section 3 and its two-column table; rulings "Audit wave 2 seams" S1-S4; W-524PKP, W-526PKP. Text in factory/ is English ASCII, LF.

designer: this file (r1, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (audit fix node; no card carry rows)

## 1. Scope, nodes, invariants, variety

Goal: an agent that opened one craft page, with no stage, record or other page (a free request, P32), can check its own action from that page's `## How checked`; the exit rules of a flow's stage stay in the stage's task (the context's due lines, C3-2 POINTER), never in a page.

Nodes (one PR; landing after the definition spec and item 16, rulings S3; each OLD re-read on the tree as they leave it):
- N1 pages and C2-1. owns: /home/user/Forge2-for-QAFactory/factory/craft/*.md (20 files; the `## How checked` section only, S1), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (the C2-1 page-form passage on How checked only, S1), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (the `stand` row's `critic_criteria` only; ruling after the r0 review), /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages `cost` only; F5 (a), R5). deps: item 16 landed (stand.md body, its substitution rule; section C). Text: A (p1-p20, y1), B (c1-c7).
- N2 witness. owns: scratchpad/<task>-1/ only; runs `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261212-page-self-check-spec.md` (unchanged; reads section E).
actions rows, read_when ids, C3-2 set cells: none owed (no page or action added); craft-pages.yaml: y1 only; mechanisms.json: F5.

DoD (N1): witness PASS over E; no byte > 0x7F and no CR in a touched factory file; `git diff -U0 -- factory/craft` shows every hunk between a page's `## How checked` line and its next `## ` heading, one hunk per page, 20 pages, T1 after the heading and the stub after T2 (`grep -n` of the three lines per page in the report); `git diff --stat` shows only N1's files; `wc -c factory/craft/*.md` before and after in the report (fact: 249455 total before, the Lead's command); y1: one added line in the `stand` row (`git diff -U0`), the index still loads as JSON; the craft-pages `cost` re-measured by command (`grep -c .` and `wc -c` of the index) and its output in the report.

test: (strongest first) witness over E on a scratch tree, all N1 files (N2) | expected from: plan item 12; audit section 3 table rows 3-4; rulings S1-S3. A live run on a free request is item 18's hand assembly (S4), outside this spec.

Checks added or altered (owner, class):
- the 20 self-checks (A) -- judgment: the agent on its own work, and the critic, who answers each How checked criterion (C4-2; factory/data/assignments.yaml critic rows), accepted by the Lead; class judgment (P27).
- the stand row's new criterion (y1) -- judgment: the critic, accepted by the Lead; class judgment (P27).
- C2-1 K4 (B, c5): a page with no self-check or no shared lines -> red; regeneration leaves the self-check byte-identical -- data (code: `pages_check.py`, unbuilt); class presence and shape.
- C2-1 K6 (c6): a new due row reaches the context, never a page -- data (code); class xref.
- E keys -- data (the witness); class presence and shape.
Direction of error (a stub becomes criteria the critic answers, advice to gate): a wrong self-check line yields a false finding; the critic weighs or rejects each criterion in its note (craft-pages.yaml `common`), so the error costs a note or a fix round, never a block; no code reads a self-check line except K4's presence. Adversarial inputs: a free request opening `stand.md` alone -> every stand question answerable with no record, stage or other page; a self-check line that adds a rule the Craft lacks -> critic finding (K-judgment, c3 "without adding a rule"); a self-check line beginning `Not generated yet:` -> the generator would take it for its block: forbidden by small choice s5; a gate row added at `plan` -> its line in the `plan` context, `check-selection.md` byte-identical (K6); a page with no Examples section (test-data, impact-analysis) -> the generated block ends at end of file.

Invariants touched (factory/RULES.md; frame section 1) -> check:
- Every factory node answers project differs / free agent (RULES Universality) -> below.
- Every form of the factory is a default (RULES Universality) -> the questions ask about outcomes, never a form; E has no form word pinned.
- Text read at every stage is added tersely (RULES Writing factory code) -> about 3-4 questions per page, read on action (W-515PKP), never at start; `wc -c` before/after in the DoD.
- A rule stands once (BOOT provision 2; C2-1 Craft "each rule once") -> a question asks about a Craft or Outcome rule, adds none; the three pages with a Craft self-check point to it (F3).
- No id or forge reference in a page (W-496PKP) -> the NEW text carries none (read in A); the critic checks it (judgment: page examples at HEAD carry ids such as R-4, so no `absent_re` key can stand).
- Told at entry (W-81, W-407JGZ, AR-10) -> the due lines stay in every stage's context (c3), the pages no longer carry them.
- A page never assumes a story record (R8, P32) -> no question names a stage, story or record field.
- English, no Cyrillic in factory/ (CLAUDE.md, C1-2) -> the witness's ASCII check.

Variety walk (frame section 1):
- axis 6: held by key|role -- a result's form and place stay the project's; the bug question keeps "nothing outward without her permission" (R9); unchanged.
- axis 7: held by key|role -- the stand questions ask about the stand the work used, its safety mark and a substitute (item 16's rule).
- axis 9: held by role -- no question adds a stop; a question the agent cannot answer is said, never asked of the person by this section.
- axis 12: functional craft only (the 20 pages at HEAD).
- free path (P32, R4): the core -- every question works with no stage; the same text serves a flow's stage, the agent-led fallback and a free request.
- axes 1-5, 8, 10, 11, 13: variety: none -- the section reads no command, surface, runner, readiness, source route, host, language key, group or onboarding state.
- narrows: none.

project differs: the self-check's questions -> ask about outcomes, never a form, so a project's case, bug or report form passes them unchanged; a project's own review checklist -> a knowledge entry the work follows (A21's line, unchanged), the self-check never replaces it; the section's lead and closing lines and the generated block's head line -> n/a -- package-internal.
free agent: no -- a free agent checks its own work by habit and often hands it back unchecked (audit section 3; `estimate, not verified`); the page gives it, with only the page open, the questions its critic would ask.

Contradictions noticed in the brief:
- K1 plan item 12 says "each of the 15 pages"; HEAD holds 20 (facts: `ls factory/craft | wc -l` 20; the audit counted the main branch). This spec walks 20.
- K2 the non-goal "no stage exit rules move into pages" vs C2-1 at HEAD: the generator writes every gate row due at a page's stages and X1-X7 into every page's How checked (A21). Pages would carry exit rules once `pages_check.py` is built -> F1.
- K3 C2-1 at HEAD: "no page edited by hand: `--write-how-checked` is the one road" vs item 12, which needs page text in How checked -> F1.
- K4 check-selection, impact-analysis and test-case already carry "Self-check before you finish" in their Craft (Grep count 3), outside S1's grant -> F3.
- K5 S3 lands item 16 before item 12: the stand question on substitution rests on item 16's Craft words -> section C.

## 2. The 20-page walk

HEAD state, every page: `## How checked` holds only the stub "Not generated yet: the rules your work is checked against will be listed here." (Grep `Not generated yet` over factory/craft: 20 files, one line each; positive control `How checked` 20). No page's How checked says how to check one's own action, so no page is "already says it". No page is "not applicable": each page serves an action whose result can be checked (questions-to-person: the question itself).

Verdicts, questions drawn from each page's Outcome and index criteria: changed -- requirements p1, questions-to-person p2, report p3, test-design p6, levels p7, automate p8, api-and-contract p9, regression p10, test-code p12, test-doubles p13, manual-pass p14, exploration p15, deep-look p16, test-data p18, red-analysis p19, bug p20 (verify-fix included); changed, pointing to the page's Craft self-check plus one line (F3) -- impact-analysis p4, check-selection p5, test-case p11; changed after item 16 lands, with item 16's rule -- stand p17 (section C).

## A. Page pairs (node one)

Every pair pN edits `factory/craft/<page>.md`, its `## How checked` section only. OLD, once per page (the stub line; the heading and the blank line around it stay as each page has them):

```
Not generated yet: the rules your work is checked against will be listed here.
```

NEW = line T1, a blank line, the page's bullets below, a blank line, line T2, a blank line, the OLD line unchanged (it holds the generated block's place, c3; s1).

T1:
```
Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:
```
T2:
```
A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.
```

p1 requirements.md
```
- Has every source you found its outcome, and every sentence of the text you were given a home: a requirement, a branch of one, or "obliges nothing" with the reason?
- Is each requirement one verifiable statement, its source quoted as written, with the damage if it is broken and whether it is new or changed?
- Did each contradiction between sources (both quotes kept) and each silence of the text become a question?
- Did any expected value come from the code? Enough: a quote you can point to. Weak: your paraphrase, or what the product does today.
```
p2 questions-to-person.md
```
- Could the sources, the product, the project's files or an earlier answer settle it? Then it is no question.
- Is it asked once, in the words of the work, with a closed set of answers she can give in a sentence and the price of each?
- Did the work go on past it, with what rests on the answer marked?
- Is any factory word, unexplained id or machine state left in it?
```
p3 report.md
```
- Does the answer come first, then what is proven, what is broken, what is left to the person, what was chosen not to be checked and what could not be checked, with its cost?
- Can each claim point to its witness, and does each number come from the work's own facts, none typed by hand?
- Is anything unknown shown as passed, or anything open (an observation, a limitation, a question, an unconfirmed assumption) left out?
- Would a reader who never saw the factory understand every word?
```
p4 impact-analysis.md
```
- Ask each question under Self-check before you finish, above.
- Enough evidence for a place: a reference, a call path, a configuration or a record that ties it to the change. Weak: a name match or a guess, and then it is labelled a guess.
- Does "touches nothing else" give its reason, and is the way the method errs named?
```
p5 check-selection.md
```
- Ask each question under Self-check before you finish, above. Where one names another page, the story or a hand-over, ask instead: does a check on a high rung say why no lower level can observe it, does each technique you used name its occasion in the request or the product, and does one requirement followed from its source reach its check and Then with no word lost?
- Enough for a check: a Then that fails when its hypothesis's defect is planted, from a source you can quote. Weak: a Then that held before the change, or one whose source is the code.
```
p6 test-design.md
```
- Does each technique you used name its occasion in the request or the product, and each class it touches have an example or a reason to leave it?
- Is each edge of an ordered range taken with its three values, or left with a reason?
- Is each invalid value tried on its own, every other input valid?
- Have you said what the techniques you used leave out?
```
p7 levels.md
```
- Does each check sit at the lowest level that can observe its behaviour through a stable interface, with a reason where it sits higher?
- Is each level word of the project mapped to a rung?
- Was a level the project lacks asked once, with the reason, and the answer followed?
- Are checks that differ by one branch merged?
```
p8 automate.md
```
- Will each test run many times or guard a red, with a check that is observable and deterministic and an expected result that has a source?
- Has every other check its disposition (by hand, to a person, set aside) with its reason?
- Does each check that substitutes a side name the side and the double?
- With no working test base, was a minimal one proposed and approved before anything was written?
```
p9 api-and-contract.md
```
- For each changed operation, did you take each item of the list (result code, shape, error answer, who may call, another user's object, a repeated call, a list, limits, across calls) or say why not?
- Does each expected answer come from the requirement or the published description, never from what the interface answers today?
- Is each change to an interface others use named compatible or breaking, with the consumers it reaches?
- Weak: an access rule checked with one account where roles or owners are named; a status-only check where an error can ride in a success answer.
```
p10 regression.md
```
- Does each place on the list say how it may suffer, what checks it today and what that needs of a stand, and does a place nothing checks stay on the list with how to check it?
- Is "no regression" given with its reason?
- On a run: does it name its build and its baseline run, or that there is none, sort every red against that run, count a red as known only with its bug, and say what did not run?
```
p11 test-case.md
```
- Ask each question under Self-check before you finish, above.
- Read each case as someone who has only the case: every guess you would have to make is a gap to close or a question to ask.
```
p12 test-code.md
```
- Would each test go red on the defect its check aims at: on the build before the change, or on the smallest wrong change of the line under test? One you could not show able to fail says so.
- Does it see something no lower test already sees, with an assert no stricter than the requirement?
- Was an existing test looked for first, and extend, merge or parametrise weighed before a new one?
- Is anything reported as run that did not run, and is what could not be automated said with its reason?
```
p13 test-doubles.md
```
- Does each double give the reason the real side could not serve, and is it the simplest kind that serves?
- Does each answer it gives name its source, and does it refuse a request it does not know?
- Change one answer of the double: does its check go red? If not, the double hides the defect.
- Does each result say which sides were real, substituted or absent?
```
p14 manual-pass.md
```
- Does every verdict quote a capture of this attempt, and every pass a quote per Then and its completion proof?
- Is every oddity met on the way written down?
- Was a message a person must read judged as read, its duration measured, not by its presence?
- Is anything reported as checked that did not run, and are what slowed or blocked you and what was left unwalked said?
```
p15 exploration.md
```
- Is each look a row made when it was made, not written up afterwards?
- Is every place you opened answered, and does a look that found nothing say what was tried?
- Did you say whether it starts, whether the feature is there, whether it is grossly broken, and what is visible that nobody asked about?
```
p16 deep-look.md
```
- Did each attempt break the flow the way a user's world does (a dependency fails, a reload in the middle of a save), not only as the requirements list?
- Is each look a row made as you went, every place you opened answered, and a look that found nothing given what was tried?
- Are what slowed or blocked you and what was left unwalked said?
```
p17 stand.md (after item 16 lands; its fourth bullet asks item 16's rule, section C)
```
- Before step 1, do you know which stand you are on, whether the project marked it safe to break, and what each check needs of it?
- Does each block name its owner and its remedy in names only, never a value, with what you tried?
- Was each red told from a stand block by a second route, and is a product answer kept a red?
- If you used another stand than the one meant: was it allowed for that check and chosen before it ran, compared equal on what the check depends on, are the stand used, what kept the meant one out and when it was seen, and who allowed the other all said, does a check that needs the meant stand stay open, and was a busy stand read again just before you chose?
```
p18 test-data.md
```
- Does each check run on data it made, or on a type the project declared shared, never on an existing record, the first of a type or a guessed id?
- Is any production id, environment constant, credential, saved session or real person's data in a test, case, fixture or artifact? Masked data a key still links to a person counts as real.
- Does cleanup delete only the ids the check's own setup returned, children first, and report each failed delete?
- Do created names follow the project's pattern, or are they unique per run and worker, and is the seed of random data in the run's output?
```
p19 red-analysis.md
```
- Does each red's root cause name the readings weighed and the run, capture or control that rules each out?
- Did you look at each product red's neighbours before anything was drafted?
- Do reds with one cause stand as one bug, and is a bug already filed cited, not drafted again?
- Is each change to a red's test files accounted for, and each suspicion you could not settle listed with why?
```
p20 bug.md
```
- Could a stranger replay it from its stated start: the steps, the expectation with its source, what happened, the evidence and the failing test or why there is none?
- Is the damage said as who loses what, with no "may", and does its origin rest on a run or a record, or say it cannot be established?
- Verifying a fix: does a confirmed verdict rest on both runs and the checks of what the fix touched, and does a report that did not reproduce name the conditions tried, the build and what stayed untried?
- Is it still a draft, nothing sent outward or closed without the person's permission?
```

y1 factory/data/craft-pages.yaml, the `stand` row's `critic_criteria` (item 16's for-line, p17's fourth bullet as a criterion). OLD (once in the file):
``"a block names its owner and the change that ends it; a product answer is never filed as a stand block",``
NEW: the OLD line, then this line, indented as it:
``"a check on another stand than the one meant was allowed for that check and chosen before it ran, compared equal on what the check depends on, and names the stand used, what kept the meant one out and who allowed the other, and when the obstacle was seen; a check that needs the meant stand stays open; a busy stand was read again just before the choice",``

## B. Spec pairs: the page-form passage on How checked, part2b (node one)

c1 (C2-1 Delivers, the section's parenthesis). OLD:
```
`## How checked` (F12 (a): generated by `pages_check.py --write-how-checked` from `gate-rules.yaml`, its one home, with the page key, never a field of the gate row; what it holds and its line form: How checked below)
```
NEW:
```
`## How checked` (the page's self-check, written with the page, then a block `pages_check.py --write-how-checked` generates from the index; what each holds: How checked below)
```
c2 (C2-1 Delivers, last clause). OLD:
```
`--write-how-checked` (the one road for that section).
```
NEW:
```
`--write-how-checked` (the one road for that section's generated block; the self-check above it is page text, never generated).
```
c3 (the How checked bullet: five spans of its one line; between them its X1-X7 parenthesis, LINE FORM clause and quoted head line stay byte for byte). c3a OLD:
```
- How checked (plan v1.10 F1; owner W-81): a page's `## How checked` = every gate row due at (the exit or after_critic column of, C3-2) any stage whose craft set holds the page, from that stage on, plus the implied rules X1-X7 present in `gate-rules.yaml` (A27) on EVERY page (they
```
c3a NEW:
```
- How checked (plan v1.10 F1; owner W-81; audit fixes plan item 12): a page's `## How checked` holds two parts, in this order. (1) The self-check, page text its author writes and changes with the page, never generated: the questions an agent asks of its own result with only this page open, whatever asked for the work (a stage of a flow or a free request, P32): how to tell the result is right, how to spot an error, what evidence is enough and what is weak; it opens with the line every page shares, "Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:", and closes with the shared line "A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked."; it names no stage, record field, gate row or factory tool, and asks about the page's Outcome and Craft without adding a rule they lack. (2) The generated block, from its first line to the next heading: the `common` critic criteria (F212) and the page's own `critic_criteria`, under the head line, the index `common` entry's `how_checked_head` (it lands with `pages_check.py`), "Where your work has a critic, it also reads your work against these:" (until `pages_check.py` is built, the line "Not generated yet: the rules your work is checked against will be listed here." holds its place); `pages_check.py --write-how-checked` regenerates it on every change of the index. The gate rows due at a stage are no page text (F12 (a): `gate-rules.yaml` their one home, with the page key, never a field of the gate row): every gate row due at (the exit or after_critic column of, C3-2) the stage, plus the implied rules X1-X7 present in `gate-rules.yaml` (A27) at EVERY stage (they
```
c3b OLD ``A26), plus the `common` critic criteria (F212) and the page's own critic criteria. LINE FORM`` NEW ``A26). LINE FORM``
c3c OLD ``the section's head line, once:`` NEW ``the lines' head line, once:``
c3d OLD ``; `pages_check.py --write-how-checked` regenerates it on every change of `gate-rules.yaml` or `stages.yaml` (K4 equality).`` NEW ``; the generator builds them from `gate-rules.yaml` and `stages.yaml` at each context, none stored (K4: line form, head line once, X rows).``
c3e OLD ``is in its context before work; pages are read when their action comes (W-515PKP).`` NEW ``is in its context before work (W-81, W-407JGZ) and a page read on a free path carries no stage's rule; pages are read when their action comes (W-515PKP). A card that puts a gate row or a gate's job in a page's How checked (told at entry by it, copied into it, regenerated in it, standing in it, or as it says; A21) means these context lines (F2).``

c4 (keys, K4). OLD:
```
K4 How checked equals its regeneration; each generated line holds the line form above, and its head line stands once (W-407JGZ); every page's How checked holds the X rows present in `gate-rules.yaml` beside its due rows (K4 equality covers it: the generated text includes them), a page lacking a present X row -> red (A27); every page's How checked holds the common entry after regeneration;
```
NEW:
```
K4 a page's generated block equals its regeneration, and regeneration leaves every byte above it (the self-check) unchanged; every page's How checked holds the two shared self-check lines, the index `common` entry's `self_check_open` and `self_check_close`, with at least one bullet line between them, before its generated block, a page lacking one -> red naming the page; every page's How checked holds the common entry after regeneration; the generator's due lines for each stage hold the line form above, their head line once (W-407JGZ), the X rows present in `gate-rules.yaml` beside the due rows, a stage's lines lacking a present X row -> red (A27);
```
c5 (keys, K6). OLD:
```
K6 adding G3.5 to `plan`'s exit regenerates `check-selection` How checked with the row.
```
NEW:
```
K6 adding G3.5 to `plan`'s exit adds its line to the `plan` context's due lines and leaves every page byte-identical.
```
c6 (edges). OLD:
```
`gate-rules.yaml` absent (before C3-3, part 3) -> How checked holds critic criteria and `gate rows: none yet`, green (a page check is no exit) -- after C3-3 it must equal regeneration;
```
NEW:
```
`gate-rules.yaml` absent (before C3-3, part 3) -> the context prints `gate rows: none yet` and a page's How checked holds its self-check and critic criteria, green (a page check is no exit) -- after C3-3 the context's due lines must equal regeneration; a page read with no stage (a free request, P32) -> its How checked is whole without any context: the self-check, then the criteria;
```
c7 (edges, F212; and test). OLD 1:
```
(no page edited by hand: `--write-how-checked` is the one road);
```
NEW 1:
```
(no generated block edited by hand: `--write-how-checked` is its one road; the self-check is edited only with its page);
```
OLD 2:
```
How checked from due rows / common criteria printed in every How checked, a page lacking it red
```
NEW 2:
```
How checked self-check kept byte-identical, generated block from the index, due rows in the context only / common criteria printed in every How checked, a page lacking it red / a page with no self-check red
```
Unchanged in C2-1: Common critic criteria (F212) line, project differs, free agent, third question.

## C. For other items (the Lead relays them)

- for item 16 (stand substitution, owner of stand.md outside How checked): stand.md's Craft states the rule that p17's fourth question asks, in these terms or the builder of item 12 re-reads them (S3): a substitute stand is allowed and chosen before the check and compared equal on what the check depends on; the stand used, the first obstacle and when it was seen, and who allowed the other are all said; a check that needs the first stand stays open; a stand reported busy is checked again before a substitute. A term item 16 words otherwise -> p17's fourth bullet takes item 16's words at item 12's landing.
- for item 15 (comparison, owner of C2-7, C2-8 in part2b): no need; the same file, a disjoint passage; item 15 lands after item 12 (S3) and re-greps its OLDs.
- for the Lead at landing: W-81 `open` -> the exit checks told at entry by the context's due lines (C3-2 POINTER, C2-1 How checked), through the words tool.

## E. Acceptance keys (witness, node two)

Key forms as witness.py reads them (`present` lowercased, `gone` exact, `headings_in_order` exact first occurrences, global counts lines per factory/craft/*.md); ASCII and no CR on every factory file; no page or byte count pinned (R5).

```json
{
 "factory/craft/requirements.md": {"present": ["obliges nothing\" with the reason?"]},
 "factory/craft/questions-to-person.md": {"present": ["then it is no question."]},
 "factory/craft/report.md": {"present": ["would a reader who never saw the factory understand every word?"]},
 "factory/craft/impact-analysis.md": {"headings_in_order": ["### Self-check before you finish", "## How checked", "Ask these of your own result", "Ask each question under Self-check before you finish, above.", "Not generated yet:"], "present": ["is the way the method errs named?"]},
 "factory/craft/check-selection.md": {"headings_in_order": ["### Self-check before you finish", "## How checked", "Ask these of your own result", "Ask each question under Self-check before you finish, above.", "Not generated yet:"], "present": ["a then that fails when its hypothesis's defect is planted"]},
 "factory/craft/test-design.md": {"present": ["have you said what the techniques you used leave out?"]},
 "factory/craft/levels.md": {"present": ["is each level word of the project mapped to a rung?"]},
 "factory/craft/automate.md": {"present": ["has every other check its disposition"]},
 "factory/craft/api-and-contract.md": {"present": ["never from what the interface answers today?"]},
 "factory/craft/regression.md": {"present": ["count a red as known only with its bug, and say what did not run?"]},
 "factory/craft/test-case.md": {"headings_in_order": ["### Self-check before you finish", "## How checked", "Ask these of your own result", "Ask each question under Self-check before you finish, above.", "Not generated yet:"], "present": ["read each case as someone who has only the case"]},
 "factory/craft/test-code.md": {"present": ["one you could not show able to fail says so."]},
 "factory/craft/test-doubles.md": {"present": ["change one answer of the double: does its check go red?"]},
 "factory/craft/manual-pass.md": {"present": ["is every oddity met on the way written down?"]},
 "factory/craft/exploration.md": {"present": ["not written up afterwards?"]},
 "factory/craft/deep-look.md": {"present": ["a reload in the middle of a save"]},
 "factory/craft/stand.md": {"present": ["was a busy stand read again just before you chose?", "whether the project marked it safe to break, and what each check needs of it?"]},
 "factory/craft/test-data.md": {"present": ["the first of a type or a guessed id?"]},
 "factory/craft/red-analysis.md": {"present": ["did you look at each product red's neighbours before anything was drafted?"]},
 "factory/craft/bug.md": {"present": ["nothing sent outward or closed without the person's permission?"]},
 "factory/data/craft-pages.yaml": {"present": ["compared equal on what the check depends on, and names the stand used, what kept the meant one out and who allowed the other"]},
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": [
   "`## how checked` (the page's self-check, written with the page, then a block",
   "(the one road for that section's generated block; the self-check above it is page text, never generated)",
   "a page's `## how checked` holds two parts, in this order",
   "where your work has a critic, it also reads your work against these:",
   "the gate rows due at a stage are no page text",
   "`context.py` prints the lines of the rules due at the stage, by this generator, at the start of its context (c3-2 pointer)",
   "means these context lines (f2)",
   "k4 a page's generated block equals its regeneration",
   "leaves every page byte-identical",
   "a page read with no stage (a free request, p32)",
   "the self-check is edited only with its page",
   "a page with no self-check red",
   "k7 a page row with empty or absent `read_when`"
  ],
  "gone": [
   "(F12 (a): generated by `pages_check.py --write-how-checked` from `gate-rules.yaml`",
   "(the one road for that section).",
   "a page's `## How checked` = every gate row due at",
   "K6 adding G3.5 to `plan`'s exit regenerates `check-selection` How checked with the row.",
   "-> How checked holds critic criteria and `gate rows: none yet`",
   "(no page edited by hand:",
   "How checked from due rows"
  ]
 },
 "global_counts": {
  "Ask these of your own result": {"others": 1},
  "it never counts as checked": {"others": 1},
  "Not generated yet": {"others": 1},
  "Self-check before you finish": {"check-selection.md": 2, "impact-analysis.md": 2, "test-case.md": 2, "others": 0}
 }
}
```

The `Not generated yet` count pins that the stub stays once (s1); the K7 key pins that c4-c5 left the pointer's K7 in place.

## Readers (each file the spec changes)

- factory/craft/*.md, `## How checked` (20 files). Grep `How checked` -i over READER_ROOTS less RECORDS (forge/tools/dispatch.py::READER_ROOTS: forge/, factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; RECORDS: forge/specs/, owner-words, worklist, logs/journal/): 25 hits outside forge/archive/ -- factory/craft 20 (the section heads), factory/data/assignments.yaml 3, factory/data/craft-pages.yaml 1, forge/mechanisms.json 1; forge/archive/ about 75 files (historical, unchanged); .claude/, .github/, measure/tools/, CLAUDE.md, AGENTS.md 0 (the same Grep's factory/ hits are its control). Answers:
  - assignments.yaml critic rows ("answer each How checked criterion of the ... pages") -> unchanged: the critic now answers the self-check too, judging by the same page (BOOT provision 2).
  - craft-pages.yaml `common` criteria ("answer each How checked criterion"; "on check-selection, each self-check line is a criterion ...") -> unchanged: F3 (a) keeps the Craft subsections.
  - mechanisms.json craft-pages `cost` ("its 6 common lines ... print in all 20 pages' How checked") -> unchanged: the criteria still print there (c3).
  - forge/tools/universality.py (Cyrillic over factory/) -> unchanged; NEW text ASCII.
  - landed page specs' E keys pinning `not generated yet: the rules your work is checked against will be listed here.` (test-case, test-data, impact-analysis, api-and-contract, test-doubles, test-design, pointer-sets; Grep 34 files, specs among them) -> still green: the stub stays verbatim (s1); landed global_counts over factory/craft walked (16 specs, HEAD vs build; the r0 review's run): test-design's `just below, at and just above` stays 1 (p6).
  - future: the performer on any path (pointer `read_when`), the critic (C4-2 "whose How checked criteria it answers"), `pages_check.py` and `context.py` (unbuilt) -> the C2-1 text in B; item 16's spec -> section C; measure/runs/20261211-l10-tests-stage-prompt/prompt.md -> historical, unchanged.
- factory/data/craft-pages.yaml, the `stand` row (y1). Grep `craft-pages|critic_criteria` -i over the repo less RECORDS, forge/archive/, logs/: 31 hits in 5 files -- the index 22 (control), forge/mechanisms.json 1, forge/tests/test_carry.py 1, measure/runs/ 2 files (outside READER_ROOTS). Answers: the critic of a stand action (assignments.yaml critic rows) -> answers the new criterion; mechanisms.json craft-pages `cost` ("581 nonblank lines, 26390 bytes") -> stale by one line, F5; test_carry.py (a `pages: []` stub) -> unchanged; landed specs' `json` keys on the index -> unchanged: still JSON, no `stand` row pinned (Grep `"id": ?"stand"` over forge/specs 0, control `"id": ?"[a-z-]+"` 24); item 16 (no index edit, its F5 (a)) -> unchanged; `pages_check.py` (unbuilt) -> prints it in stand's How checked; measure/runs/ -> historical.
- part2b C2-1 passage. Readers: the `pages_check.py` builder (unbuilt) -> changes here (c1-c7); the `context.py` builder (C3-2 POINTER) -> unchanged, the due lines were already printed there; the pointer spec's landed pairs c3, c4 (forge/specs/20261211-stage-task-pointer-spec.md) -> their NEW phrases kept verbatim, K7 kept; the cards whose lines say a gate row is told at entry by, copied into or regenerated in a page's How checked -> F2 (Grep `told at entry[^.;]*How checked` -i over forge/specs: 10 lines in part4, part4-2, part6, part10; plus part3b C4-1 "which `report` How checked copies verbatim", part10 C2-2 K5 and its edges line, part10 A34 Delivers "How checked rides in the pages"); item 15 (C2-7, C2-8, same file) -> section C; forge/refs.json names the file only -> unchanged.
- Blind spots (critic.md, Review form and plan gate): transitive readers -> `context.py` -> every launch (unbuilt; prints due lines, unchanged); a built path -> `pages_check.py` reads `factory/craft/<id>.md` from the index (unbuilt); a pinned value -> page bytes: no ratchet (Grep `craft` -i in forge/budgets.json 0, control `boot` 2; size_ratchet.py MECH lists no factory/craft); a short stem -> "self-check" (craft-pages.yaml common line, answered above); prose out of scope -> intro lines "Craft page for the stage that ..." in report, requirements, questions-to-person (similar); stale base -> not measured, no shell.

## Forks (questions to the Lead; none decided)

- F1 (K2, K3) what a page's How checked holds and who writes it. (a) the self-check, page text, then the generated block with the critic criteria only; the gate rows and X1-X7 printed only in the stage's context, as C2-1 already prints them (recommended: plan item 12 "exit rules stay in the stage task", the audit table, W-81's words met at entry by the context since pages are read on action, W-515PKP); cost: c3-c7 as written. (b) the self-check above today's generated block whole (gate rows, X rows, head line, criteria): the least spec change, but a page carries a stage's exit rules once built, against item 12 and the non-goal, and a free request reads rules no stage of its own owes. (c) the self-check as a `self_check` field of each index row, printed by the generator: keeps "no page edited by hand" whole; craft prose moves into JSON, an author edits two files, owns widen to craft-pages.yaml. Owner of the call: the Lead (W-81's `open` reading is the Lead's).
- F2 the cards that still say "told at entry: `<page>` How checked (A21)" or alike (listed in Readers). (a) one reading line in C2-1 (c3 last sentence) (recommended: one home, S1's grant); (b) a pair on each line in this spec, owns widen to part3b, part4, part4-2, part6, part10 (about 14 short pairs, about 2.5 KB); (c) a node of its own after item 12 lands.
- F3 (K4) the Craft "Self-check before you finish" of check-selection, impact-analysis, test-case. (a) How checked points to it and adds the evidence line (recommended: one home, S1 grants How checked only); (b) move each into How checked (one form on 20 pages; owns widen to three Craft passages; the landed specs' keys still pass); (c) leave How checked without a self-check on these three: against item 12.
- F4 stage words in the index's critic criteria that will print in How checked once generated ("the plan critic's three assumption questions" on 8 rows, test-code's "where stage 2 saw it", "the approved checklist"). (a) leave: the generated head line frames them as the critic's, the critic has the questions in its role (recommended; no defect for its reader); (b) reword them here, owns widen to craft-pages.yaml `critic_criteria`; (c) a for-line to whoever next owns the index.

- F5 (r1, y1) the craft-pages `cost` in forge/mechanisms.json, stale by y1's line. (a) N1 owns that `cost` and re-measures it by command in its commit, as R5 asks of a page spec (recommended: one road for an index edit); (b) the next landing that owns it (R5) re-measures: stale until then. Owner of the call: the Lead.

## Small choices closed

- s1 the stub line stays verbatim below the self-check as the generated block's placeholder: landed specs' keys stay green; `pages_check.py` replaces it when built.
- s2 one lead line (T1) and one closing line (T2) on all 20 pages: one form, counted by E.
- s3 two to four questions per page, drawn from its Outcome, Craft and index criteria; an evidence line ("Enough ... Weak ...") where the page names evidence kinds.
- s4 each page keeps its spacing after `## How checked` (three pages, exploration, deep-look, stand, have no blank line there); the pair replaces the stub line only.
- s5 the generated block is found from the first line equal to its head line, or beginning `Not generated yet:`, to the next `## ` heading or end of file; no self-check line starts with either.
- s6 stage-free words: "the work", "the request", "the text you were given"; never stage, story, record field or tool.

## Sizes

Added per page about 0.5-1 KB (T1, T2 and the bullets), about 14 KB over the 20 pages, 249455 -> about 264 KB (`estimate, not verified`: from the fences, no shell; the builder reports `wc -c`). part2b grows by about 1.3 KB (c3). Read on action, never at start. This draft: r0 37895 B (the Lead's `wc -c`); r1 in the hand-back (Grep `[\s\S]` multiline count, plus one byte per Cyrillic letter).

## Reading trail

The brief; plan item 12 and its table; audit section 3 whole (lines of "Самостоятельность ремесла" and "Если нужного кубика нет"); rulings whole (R1-R10, S1-S4); witness.py whole; part2b C2-1 whole (Delivers, How checked, keys, edges, test); test-case page spec (form, E, readers); craft-pages.yaml whole; factory/RULES.md Writing factory code, Universality; frame Variety walk; owner words W-81, W-407JGZ, W-515PKP, W-524PKP-W-526PKP; pages: stand.md, test-case.md whole, check-selection and impact-analysis self-checks, test-data tail, Outcome of all 20. Greps: `How checked` -i over factory/craft (20) and the repo (count, 149 files); `Not generated yet` -i (34 files; factory/craft 20); `Self-check before you finish` (3); `counts as checked|your own result|hand it on` over factory/craft (3 hits, none of the new terms; control); `[A-Z]+-[0-9]+|forge/` over factory/craft (ids in examples); `told at entry[^.;]*How checked` (10 in 4 files); A21 card; `whose How checked`; pointer spec pairs on C2-1; `craft` in budgets.json (0; control `boot` 2); dispatch.py READER_ROOTS, RECORDS; size_ratchet, universality roots. Not run: `wc -c`, git base (no shell).
r1: the review and rulings whole; item 16 spec D for-lines; the index's `stand` row; witness.py. Greps: the y1 OLD over factory/ (2: stand.md, the index once); `craft-pages|critic_criteria` (5 files); `"id": ?"stand"` over forge/specs (0; control 24); the mechanisms.json craft-pages `cost`; each r1 OLD in this file (once); size by character count (r0: 37851 + 44 Cyrillic = 37895, equal to `wc -c`).
