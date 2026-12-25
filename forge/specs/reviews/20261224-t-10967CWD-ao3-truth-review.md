# Review of t-10967CWD: measuring project ao3-wrapper (card C0-3), commit bc86e44a

**Verdict: blocker** (3 blocking findings: 1, 2, 3; `failure_class: capability`). The carried bytes, the classes and every `confirmed: true` hold. What fails: the prompt cannot reach the free arm, one confirmed card contradicts another, and one quote given to the owner is not her words.

## Verdict lines

- carried files (story, stand, two answers): fit -- all four sha256 equal their sources and SOURCES.md
- truth.yaml, classes: fit -- all ten follow from their sources
- truth.yaml, confirmed: fit -- the five `true` rows (1, 2, 3, 4, 6) have a dated quote or a hand check
- truth.yaml, card wording: blocker -- findings 2, 3
- free-prompt.md: blocker -- finding 1; also finding 4
- project.yaml: fit_with_fixes -- findings 4, 5
- disputed.md: blocker -- finding 3; also findings 6, 7
- SOURCES.md: fit_with_fixes -- finding 9
- K1: met -- hashes recomputed on disk and on the committed blobs
- K2: met -- every card has a file:line source and each line says what the card says (small additions: finding 8)
- K3: met -- cards 1 and 2 by hand check with evidence, cards 3, 4 and 6 by hand check and the owner's dated words
- K4: not checkable now -- the owner has not answered disputed.md; no freeze until then, as the card says
- K5: second half met, first half cannot be met as worded -- finding 10
- tests: fit -- none asked (`test: none -- data`); no test in the diff
- one road: fit -- data under `measure/`; no shared mechanism touched, no exclusion added
- factory node: fit -- not a package node, nothing under `factory/`; no `project differs:` answer owed
- otherwise: fit_with_fixes -- choices tried: a report that is silent about the mock (card 10: no class, stays unknown, not bent into a bug); a tag added after the rating was removed (cards 2 and 7 both match, finding 2); the notice under an active AO3 filter with hiding off (card 5, finding 8)
- VARIETY: fit -- unknown values are written as unknown with a why; nothing stops a stage
- DUPLICATION AND CONSISTENCY: none found -- file set and field names compared with measure/mybooks; `arm_order` and `precheck_expect` are the two additions, both asked by C0-3
- CODE QUALITY: none found -- no code of the builder's own; stand.ps1 is a byte copy
- probe: none -- a data-only diff, no new behaviour
- class completeness: finding 1 walked to measure/mybooks (same defect, fix named there); finding 2 walked over all card pairs (only 2 and 7 overlap); finding 3 walked over all six `words` fields (only card 10 fails); finding 4 walked over every `unknown` in project.yaml

## Findings

1. **BLOCKS. The free arm would receive 36 characters instead of the prompt.** free-prompt.md, third line of the preamble ("The text between the two ===== lines goes to the agent verbatim"). `measure/tools/arm.py::fill_prompt` splits the file on every `=====` and takes the second part. The preamble itself contains `=====`, so the file has three marks. Run on this file it returned `' lines goes to the agent verbatim.\n\n'`, length 36.
   Fix: word the preamble without the mark.
   Sibling: measure/mybooks/free-prompt.md has the same three marks and returns 1060 characters of Russian operator notes. It is a byte copy, so its fix belongs in `fill_prompt` (split only on a line that is exactly `=====`). Proposed node: that change with a row in `forge/tests/test_score.py`, owner C0-4, id to be opened by the Lead. It has to land before C0-5. The reader fix alone would also cure this file.

2. **BLOCKS the freeze. Card 2 (confirmed `not_bug`) contradicts card 7.** Card 2's title is unconditional: "Adding a tag keeps the saved tags". Card 7 says that after a rating is removed a new tag replaces them. A run that reports the overwrite matches both cards, and by card 2 it is a confirmed false bug. The hand check behind card 2 covers only the ordinary case: tags `["Duo"]` and `["a","b"]` shown and extended.
   The product code separates the two. In `RatingOverlay.kt` a tap on the active rating sets `tags = emptyList()`, the tag control is enabled only with a rating selected, and adding sends `tags + trimmed`, that is, the new tag alone.
   Fix: limit card 2's title to "while the saved tags are shown (the rating was not removed in this panel)" and point to card 7.

3. **BLOCKS sending disputed.md. Card 10 gives the owner words she did not write.** truth.yaml card 10 `words` and disputed.md Карточка 10 («Слова владельца 24.11.2026: «только на моке»»). In `docs/tasks/specs/20261124-mocks-plan.md`, answer 10, that phrase is in the Lead's recommendation (а); her words are «да». The builder copied the label from factory-vs-free-agent.md:16-17, which calls it her word, so the error is inherited. No score is affected (`confirmed: false`).
   Fix: `words: «да»` (24.11.2026) to the recommendation, with the recommendation's text quoted as the Lead's, in both files. Also say that the miss for a silent arm is the operator's rule (factory-vs-free-agent.md:17), which is the thing she is being asked about.

4. **Fix before merge. Five placeholders, no value row.** C0-3 takes project.yaml "as C0-2", which asks for `prompt_template` + values. `fill_prompt` reads `prompt_values`; project.yaml has no such key, and an unfilled placeholder goes to the agent silently. "unknown, machine-only" is not so here: `<device>` (`emulator-5554`) and both commands stand in the past filled prompt, `<apk>` in that prompt and in stand.ps1.
   The story placeholder also swallows a sentence. The past prompt had "(The same text lies in this folder as `task/LOCAL-1.md`.)" as text for the agent; here it is inside the angle brackets and disappears when the story is filled in, although the preamble says every other word is unchanged.
   Fix: add `prompt_values` with the known values (stand path: the carried script), and put that sentence back as plain text.

5. **Fix before merge. Two fields say unknown although a source the builder read has them.** `expected_status`: RUN-INSTRUCTIONS section 2 gives a device, `boot_completed: 1`, build `dev-27`, "real site: NOT reachable". `env`: section 3 gives ADB, JAVA_HOME, ANDROID_HOME, ANDROID_SDK_ROOT, KEYSTORE. The builder took `allowed_tools` from that same section.
   Fix: write the values with the note "past run, 24.11.2026, not rechecked". `copies_root` and `model` may stay unknown. `machine_notes` also lacks one trap from section 1: user-level plugins were switched off in both copies.

6. **Fix before the owner sees it. Card 7's question leaves out the strongest evidence for "bug".** It cites only DESIGN.md:150. The product's own documents say more: CLAUDE.md:97, on deselecting a rating, "comment and tags are preserved"; PROJECT.md:321, "a panel that started from an empty list overwrote every saved tag (BUG-087)", a past defect with the same effect. It also asks her to choose again without saying that her earlier words already set the credit.
   Fix: add both lines, and say that the class stays `owner_decides` if she leaves it.

7. **Fix before the owner sees it. Questions 8 and 10 offer one option.** Card 8 asks only whether to leave the place unchecked; the other way, writing the failing autotest before the freeze, is not named. Card 10 asks only for a yes.
   Fix: name the second option in each (card 10: no miss, only a note). Questions 5 and 9 give both options and are fair.

8. **Not blocking, same round. Precision of four cards.**
   - Card 1: "one root" is not in notebook.md:477-479; add factory-vs-free-agent.md:50, row г.
   - Card 3: the hand check saw "Dislike" in the overlay, the title says "Disliked". PROJECT.md:125 allows both (menu, and Library tab with Settings). Say so, or a run that mentions the label can be scored either way.
   - Card 5: add "and no AO3 filter active". `ao3_bridge.js` shows a different text, "hidden by the active AO3 filter", in that case.
   - Card 8: the quoted lines are notebook.md:488-490, not :488.

9. **Not blocking, same round. SOURCES.md dates the two notebooks by file time only.** They were never committed, so file time and the dates written inside are the only evidence. Both agree: files last written 25.11.2026 01:16, inner stamps up to 01:15. Say in SOURCES.md that this is weaker than a commit date.

10. **For the Lead, not the builder. K5's first half can no longer be met.** It wants the freeze older than the first commit of any `measure/seeded/` file; that commit is 3a25ef90, 26.11.2026. C2-6's own rule (no truth bug becomes a seed) is still checkable. Proposal: reword K5 to that rule at acceptance. The decision is the Lead's.

## The three silent edges

- **runs folder: right.** Part 2's common line says `runs/` is not read; card C0-3 itself orders the free prompt from "the past filled prompts", and the only prompt file in the experiment is `runs/free-prompt-final.md` (search by name; control: the same search in experiments/mybooks finds a template and a filled prompt). The specific order wins. No money figure was carried.
- **mock rule's class: right within the closed list, the scoring is for the owner.** No class fits a rule about the report, and `unknown` with a why is the safe form. Consequence to tell her: while unconfirmed the card is neutral, so `mock_stated` never counts.
- **extra card 5: right.** The spec names only the filter-on half; factory-vs-free-agent.md:25 states the other half as the owner's conditional ruling and says nobody checked it. `unknown` is correct. Reading the code suggests the notice does not appear with hiding off (`MainActivity.kt`, `ratedWorksHidden` needs a non-empty hidden set); that is a reading, not a check.

## Cards that could be missing

None required by C0-3. The five owner decisions map to cards 6, 7, 4 with 5, 3 and 8; the hand check to 1 to 4, 6 and 7; the unchecked places to 8 and 9; row н to 10. Three behaviours checked by hand as right have no card: a disliked work leaves the list (notebook.md:483), changing and removing a rating is stored (:484), the FAVORITE and DISLIKED tabs show the right works (:486). A false bug there would go to a hand check instead of being scored. Optional; the Lead's choice.

Disputable cards outside disputed.md: none. Cards 1 and 2 rest on the operator's hand check, which C0-3 accepts; cards 3, 4 and 6 have the owner's ruling.

## Seam and class notes

- `load_card` claim: reproduced. Both project files are refused with "field `sources` absent or unknown". It is a gap between C0-2/C0-3 and the launcher; C0-4 owns it.
- `precheck_expect` has no reader in `measure/tools` (search over its *.py; control: `prompt_values` is found by the same search). `arm.py`'s precheck wants an `arm <name> ... "status":"ok"` line, which this stand.ps1 never prints. C0-4 must close this before a run, or C0-3's edge "precheck text absent -> no run starts" is not held by code.

## Spot-checks

- "The experiment has no commit in the old repository": reproduced, `git log` prints nothing; the same command on experiments/mybooks prints commits.
- "answers/no-tracker.md is absent": reproduced; the README row says it is laid down at the first such question.
- First `factory/craft` commit: ae926605, 10.12.2026 18:09:04 UTC. All card sources are older; the product commit is of 27.10.2026.
- Prompt against the filled one, by diff: only the preamble, the marks and the placeholders differ, plus the lost sentence of finding 4.
- 22 catches in ao3_bridge.js: 22 lines counted.
- Not checked: whether the builder read a craft page (its transcript was not given); the builder's `similar:` and `friction:` lines (its report was not attached, only the dispatch's summary). No stand was started, no craft file read.

## Trail

- Worktree at bc86e44a, nine files added, `git status --porcelain` empty before and after.
- Read in full: the nine files, except that the carried copies were compared by hash; measure/mybooks project.yaml, truth.yaml, SOURCES.md, free-prompt.md; cards C0-2 and C0-3; factory-vs-free-agent.md.
- Read in part: notebook.md (the owner's words, run log, hand check, a word search over the rest), RUN-INSTRUCTIONS.md, 20261124-mocks-plan.md, the product's three documents and four source files, arm.py.
- sha256: story 76a3cb18, stand.ps1 94fd8e26, README 79e8ad63, no-decision-yet 0ddf67ab: copy = source = committed blob = SOURCES.md. Read-only sources 23fe3e60, 070915a0, 70d45285, 482d1561: equal to SOURCES.md.
- YAML: both load; 10 cards, classes 1 bug, 4 not_bug, 1 owner_decides, 4 unknown; confirmed 1, 2, 3, 4, 6; `cards_total` and `stated_count` agree.
- `fill_prompt`: ao3-wrapper -> 36 characters, separators 3; mybooks -> 1060 characters, separators 3.
