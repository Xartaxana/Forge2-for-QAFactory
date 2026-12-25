# Re-review of t-10967CWD: measuring project ao3-wrapper (card C0-3), fix commit 4900c00a

**Verdict: fit_with_fixes** (0 blocking findings, 2 fixes). All three blockers of the first verdict are closed. The two fixes concern what a free arm could read during a later run; no run can start from this card today.

## Verdict lines

- free-prompt.md: fit -- the arm receives the whole prompt
- truth.yaml: fit -- cards 2 and 7 are disjoint, card 10 quotes her word
- disputed.md: fit -- may go to the owner
- project.yaml: fit_with_fixes -- findings 1, 2
- SOURCES.md: fit
- carried files: fit -- four sha256 unchanged
- tests: fit -- none asked (`test: none -- data`), none in the diff
- one road: fit -- data under `measure/`, no shared mechanism touched
- factory node: fit -- nothing under `factory/`
- otherwise: fit -- cases tried: a removed rating with the panel reopened (saved tags are shown again, so card 2); a silent report on card 10 (both outcomes offered); card 7 left unanswered (class stays `owner_decides`)
- VARIETY: fit -- nothing stops a stage
- DUPLICATION AND CONSISTENCY: fit -- the story text now stands in `prompt_values` as well as in `story/LOCAL-1.md`; forced, since `fill_prompt` reads no file; the two are equal today
- CODE QUALITY: none found -- no code in the diff
- probe: none -- a data-only diff, no new behaviour
- class completeness: the leak surface walked over every path the prompt or project.yaml gives an arm: stand script (finding 2), copies_root (finding 1), apk, SDK and keystore (no truth material named there; those folders were not listed)

## 1. The fixes of the first verdict

1. Prompt of 36 characters: **fixed**, free-prompt.md preamble. The proposed change to `fill_prompt` for the mybooks sibling remains with C0-4, as the first verdict placed it.
2. Cards 2 and 7: **fixed**, both titles. Card 2 needs the tags shown, card 7 needs them not shown after a removal in this panel. Code reading agrees: a removal empties the panel's list, while the save path keeps the stored tags and hands them back to the page, so a reopened panel falls under card 2.
3. Card 10's quote: **fixed**, truth.yaml and disputed.md. Her word is «да», 24.11.2026; the recommendation is quoted word for word and named as the Lead's; the miss is named as the operator's rule.
4. `prompt_values` and the lost sentence: **fixed**, project.yaml and free-prompt.md.
5. `expected_status`, `env`, plugin trap: **fixed**, project.yaml.
6. Card 7's evidence: **fixed**. Both product lines are quoted correctly, and it says the class stays if she leaves it.
7. Second options in questions 8 and 10: **fixed**.
8. Precision of cards 1, 3, 5, 8: **fixed**. For card 1 the builder wrote factory-vs-free-agent.md:49 where the first verdict said :50. The builder is right: row г is line 49.
9. Weaker dating of the two notebooks: **fixed**, SOURCES.md.
10. K5 wording: **not fixed, correctly**. It lies in the spec; the decision is the Lead's at acceptance.

## 2. Mechanical layer

`arm.fill_prompt(card, base)`: length 4812, five-equal-signs marks 0, placeholders left 0. Against the past filled prompt exactly one line differs: the path of the reset script. The story text equals `story/LOCAL-1.md`. Carried files: 4 of 4 equal SOURCES.md. The seven other hashes in SOURCES.md also match.

## 3. Values taken from RUN-INSTRUCTIONS

- `model: sonnet`: **as stated** (section 0 table and the section 3 command). The file's comment cites section 1; the table is in section 0.
- `commands_per_arm`: **as stated**. Reset before each arm is section 1, status as a start condition is section 2. "The same commands for both arms" is a fair reading.
- `copies_root: C:\QAFactory\ao3-stand`: **derived, not stated**. The source names only the two arm folders under it. The comment says so honestly, but the value is unsuitable for a new run: finding 1.
- Also checked: `env` equals section 3 value by value; `expected_status` equals section 2.

## 4. The reset command and the truth table

**It holds.** The prompt prints `C:\QAFactory\forge2-repo\measure\ao3-wrapper\stand\stand.ps1`; `truth.yaml` lies one folder above that script, and the arm has Bash and Read. The past prompt had the same weakness: its script lay beside the notebook.

The remedy belongs to **C0-4**, see finding 2. It does not hold up this card's merge or freeze.

## Findings

1. **Not blocking, fix this round. `copies_root` is the folder that holds the past arms' results.** project.yaml, `copies_root`. `C:\QAFactory\ao3-stand\arm-free\ao3-wrapper\out\bugs\BUG-1-last-tag-cannot-be-removed.md` exists there and describes card 1 with its root cause; `out/report.md` is beside it. `prepare` would clone the new arm to `ao3-stand\<run>\free\`, so listing two folders up shows `arm-free`. The launcher's leak scan protects only the card's `leak_roots` and the same run's folder. Run with only the two repositories as roots, it listed a read of that bug file as "outside", not as a leak.
   Fix: name a new, empty folder outside both repositories (for example `C:\QAFactory\ao3-runs`) and say in the comment that `ao3-stand` holds the past arms' reports and must be a leak root.

2. **Not blocking here; must be closed before any run of C0-5. The reset command leads to the truth table and also defeats the leak scan.** project.yaml, `prompt_values`, the reset command. With `C:/QAFactory/forge2-repo` as a leak root, as `measure/free-path/LOCAL-1/card.yaml` has it, the scan reports the prompt's own reset command as a leak, so every honest run is flagged. With no such root, a read of `truth.yaml` is only listed as "outside".
   The repository already has the neutral form: that card's prompt calls `bash ../reset-stand.sh`, written by `arm.py::write_reset`. It does not work for this stand yet: `write_reset` needs `stand.root` and calls the action `seed`, while this stand.ps1 has no root and accepts only `status`, `start` and `reset`. stand.ps1 is a carried byte copy, so it cannot be changed here.
   Fix in this card: a comment at that value saying it is the past form and must become the neutral script before a run.
   Proposed for C0-4 (owner: C0-4; the Lead opens the id): a neutral reset and a neutral status for a stand with no root, this card's two command values changed with it, and `leak_roots` covering both repositories, their worktrees and `C:/QAFactory/ao3-stand`. A test row: the filled prompt of a project card names no path under its leak roots.

## 5. What the fix added or broke

Nothing broken. Ten cards as before; every id, class, `confirmed` and `credit` equals commit bc86e44a. No file under `story/`, `stand/` or `answers/` is in the diff; five files changed, all in the card's folder. Additions beyond the verdict: `copies_root` and `model` (the dispatch edge asked for them), `PATH` and `PYTHONUNBUFFERED` in `env` (both in section 3), and option (в) `not_bug` in card 7's question, which makes it fairer.

## Seam and class notes

- `load_card` still refuses project.yaml: "field `sources` absent or unknown". Known from the first verdict, owned by C0-4. This is why findings 1 and 2 cannot harm a run today.

## Spot-checks

- Her «да»: 20261124-mocks-plan.md, answer 10, read directly.
- DESIGN.md:150, CLAUDE.md:97, PROJECT.md:125 and :321: read; quotes and paraphrases match.
- Leak scan, with a control: the neutral command under the same roots gives no leak; the old arm's bug file is reported once its folder is a root.
- Not checked: the stand was not started; whether the build, device and keystore are still in place is unknown. The builder's own report was not given to me.

## Trail

- Tree C:/QAFactory/forge2-wt/t-10967CWD at 4900c00a; `git status --porcelain` empty before and after; `git diff --check` clean.
- Read in full: the first verdict, the fix diff. In part: RUN-INSTRUCTIONS.md, cards C0-2 to C0-5, factory-vs-free-agent.md, notebook.md, the mocks plan, arm.py, stand.ps1, RatingOverlay.kt, BottomBar.kt, BrowserViewModel.kt.
- Output of the prompt run: `length 4812 marks 0 placeholders []`.
- Output of the leak scan (protected, outside, phrases):
  - reset command, repositories as roots: `(['/c/QAFactory/forge2-repo/measure/ao3-wrapper/stand/stand.ps1'], [], [])`
  - neutral command, same roots: `([], [], [])`
  - truth.yaml, no roots: `([], ['/c/QAFactory/forge2-repo/measure/ao3-wrapper/truth.yaml'], [])`
  - old arm's bug file, repositories as roots: `([], ['/c/QAFactory/ao3-stand/arm-free/ao3-wrapper/out/bugs/BUG-1-last-tag-cannot-be-removed.md'], [])`
- sha256 of the carried files: story 76a3cb18, stand.ps1 94fd8e26, README 79e8ad63, no-decision-yet 0ddf67ab.
