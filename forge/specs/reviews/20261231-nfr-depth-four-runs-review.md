# Review t-11817MOB: "own way" text, pull request 207, four depth runs

- commit 660552359, texts: fit_with_fixes -- the shown fault is prevented; two readers keep the old words (F6)
- pull request 207 against W-1021MOB: blocker -- the free request's planner is never told to name the types (F1)
- plan, cards, prompts: blocker -- F2, F3, F4 spoil or void a paid run
- failure_class: recon

**Spoiled comparison or wasted paid run left? Yes:** run 1 (F1), run 4 (F1 to F4), run 3 (F4), a cut turn in any (F5). Fix `factory/` before `first.ps1`: it freezes the package.

## Findings

**F1, blocks. A free request's plan does not get the types.** `factory/data/assignments.yaml`, `free_plan`, is untouched by 207: 0 hits for `non-functional`, `depth`, `check-selection`; of pages it says "you need not read them all". The rule stands only in `check-selection.md`, a core page of two story stages. The planner of `ao3-request-1` opened no craft page. `forge/FACTORY.md` ("у стори и у свободного запроса одинаково") is false until fixed. Insert after "The project's exit criteria, when it keeps them, stand in `sources` too.\n" and regenerate `golden.json`:

> A `work_checked` plan that answers `tests_product` true also names the non-functional types this project checks. Open `%(task)s/pages/check-selection.md` and follow its part Non-functional types: `what` of the action `choose-checks` (add it when the plan has none) holds a sentence that begins `Non-functional types:`, with each type, its depth and where the depth comes from, and those this request does not touch, with why. Each type it touches is also an action of its own, with the index's action and page for that type (`other` when it has none) and its depth in `what`. The `depth.<type>` rows the plan rests on are named in `knowledge`, when the plan has that field. Nothing else of the plan changes by these types.\n

**F2, blocks. Run 4's expected result contradicts the page.** Plan: "no other type". `check-selection.md`: "The plan names the types this project checks (performance, security, ...)". Obeying it adds security autotests. Append to that bullet:

> A request that asks only for certain types has only those in its plan.

**F3, blocks. Run 4 is handed the full story.** `ao3-run.ps1` copies `task/LOCAL-1.md` ("Проверить функционал оценки работ") in unless `-NoTask`; nothing names the flag. Add to "Order":

> Run 4 is started with `-NoTask`.

**F4, blocks. "Several devices" is promised, not given, and can void a run.** Plan: "Android versions of the emulator. What it cannot show is told to the runs beforehand." The SDK holds one system image, `android-36`; no prompt or reply tells the limits. A second emulator started without `-dns-server 127.0.0.1` could resolve the real site (void by `runbook.md`). Append to answer 1 of `ao3-onboard-depth-2-1.md`, so that all four runs get it:

> Other screen sizes, densities, font sizes and orientations are shown on this same emulator by its own settings, put back afterwards. There is no other Android version and no real phone here: name them as not checked. Start no other emulator: only this one is cut off from the real site.

In the plan: "densities and Android versions of the emulator" -> "densities of the one emulator; other Android versions cannot be shown"; run 3, "on several devices" -> "on several screen sizes and densities".

**F5, fix before the runs.** The scripts default to `-Cap 10800`; `ao3-story-2` was launched with 20100 and one reply took over two hours. Add to "Order":

> Every launch and reply of the four runs has `-Cap 20100`.

**F6, fix. Readers missed.**
- `story_plan` item 8: "the project's own rule or practice and its place" -> "the project's own rule or practice of checking it and its place"
- `onboarding.md`, Recording: "practice of the project for a non-functional type" -> "practice of the project for checking a non-functional type"

**F7, fix before the runs.** `ao3-onboard-depth-2-1.md` says "8: performance a; ..." before the ask exists; the two earlier onboardings ordered questions differently. Add to "The onboarding, once":

> The reply is numbered and lettered against the real ask. No run starts until the store holds a `depth.*` row for each of the six types, its source the answer.

**F8, fix before the runs.** "After run 2 its plan is read first" pays for run 2's testing. Replace with:

> The plan of run 2 is read at its second stop, before the reply; `plan.json` of a free request as soon as it is written. A chosen type missing there, or at another depth, stops that run and the series.

**F9, fix.** `prompt-story-nf.md`: "Ещё посмотри доступность..." stands before "(The same text lies in this folder as `task/LOCAL-1.md`.)" and makes it false. Move it after that line.

**F10, fix.** "Refused when ... run 2 or 3 misses a bug" contradicts "One run a side is a direction and no proof". Add: "A miss refuses only when the record ties it to the non-functional part; else the owner decides."

**F11, fix.** The commit gives no harness answer. Add: "harness: texts only, no harness named".

## Sentences reaching past planning

The Lead decides; these runs are not touched (the story states no such requirement).
1. Type pages, `check-selection.md` ("it is one question to the person with the reason, never a silent skip and never a silent check"), `story_plan` item 8, onboarding option x: a stated requirement of a type put aside loses its check and adds a question; `main` checked it. Strict reading: drop them; option x says "A requirement of that type that a story itself states is still checked."
2. `check-selection.md`, "ask whether it is for the whole project" adds a question. Bullet becomes: "A new word of theirs on depth holds for this request; where they say it is for the whole project, it becomes a new `depth.<type>` row that replaces the old one."
3. `story_report`, `free_execute`, `free_final`, `part_answer` may record a depth: harmless.

## Standing questions

- Q1: F1, F2. Q2: F4, F5. Q3: additive. Q5: `golden.json` only. Q7 to Q9: no code, no ratchet row. Q11: none. Q12: F1.
- class completeness: type pages, check-selection, onboarding, keys, docs, FACTORY.md, briefs walked; left: F1, F6
- The four rows: KN-30, KN-32 excluded by example; KN-31 must name its panel; KN-33 is a product fact. A written "not checked" stays a rule.
- DUPLICATION AND CONSISTENCY (Q6): the depth order stands in seven pages, as in main; none new.
- VARIETY (Q10), otherwise: own type -> `other`; "do not know" -> next step; certain types only -> F2.
- CI: not run on 660552359; pull request 207 is CONFLICTING.
- probe: none -- texts and cards; builds and tests forbidden
- replacement texts: F1 to F11 and both sentences above re-read; F1 traced on a story request, a two-type request, `answer` and `work` routes; not re-read: none

## Trail

- `git diff 0e699101 660552359 -- factory`: 13 files, all 207's; the package of `ao3-story-2` is 0e699101.
- "does or writes": 0 hits; control "does to check": 10.
- `raw-0.jsonl` of `ao3-request-1`: 10 planner calls, 0 pages; control: later stages' pages found.
- `arm.load_card`, `fill_prompt` on seven cards: no placeholder left; prompts of runs 1 and 2 equal the originals.
- Not checked: the money limit; the live stand.
