# Re-review t-11550ZSB: the fixes of t-11546ZSB

Commit c16c2397b against 94db014a2, tree `C:/QAFactory/forge2-wt/api-real`. Only the fix diff and the first verdict were judged.

## Verdict lines

- F1: fit -- fixed in `install.md` step 5, word for word
- F2: fit -- fixed in `install.md` step 6, word for word
- F3: fit_with_fixes -- in its place, before the bullet on the notes; the commands run in the page's order; a name in Cyrillic is missed, a fault of the first verdict's own text (R2)
- F4: fit -- fixed in `move-from-old-kit.md` step 5
- F5: fit -- fixed in `move-from-old-kit.md` step 5, a bullet of its own
- F6: fit_with_fixes -- the text is in; its order to the reader, "try each id first", stands under a heading on measurements (R3)
- F7: fit_with_fixes -- the text is in, at the place the first verdict named, and that place is wrong (R3)
- F8: fit -- both places of `checks.md`; one clause to add because of the new line on the free plan (R1)
- F9: fit -- the last line is word for word; the shorter first sentence is true: the page at 0821e13a1 listed "a real service with a model for each role" as not measured
- Seam note (the scheduled job in step 1 of the move): fit -- fixed, word for word
- added: `install.md`, the private repository on the free plan: fit_with_fixes -- the advice is right, "has no such setting" is not (R1)
- added: `api.md`, the id in `model` of `.claude/settings.json`: fit -- `result.txt` shows `svc-a/lead-1` asked for in all three sessions, `run.py` passes no `--model`
- added: `measure/runs/20261229-gateway-settings-id`: fit -- the README agrees with `result.txt` and `run.py`; the `sha` in the output is that of `forge/tools/chat_gateway.py` in this tree; `stub.py` stands where the README says
- tests (Q5), code quality (Q7), Q9, Q10, Q11, Q12, factory nodes: not applicable -- pages and a run's record; `run.py` is a one-off script like its neighbours
- duplication and consistency (Q6): R1 (`checks.md`); otherwise none found: grepped `all-green`, `scheduled job`, `bypass`, `line number`, `context window`, `kit-go`, `CURRENT_CONTEXT`, `ci-requirements` over the tracked pages. `README.md`, `factory/README.md`, `visual/README.md` and `forge/docs/README.md` repeat none of the changed sentences
- line ends (Q8): fit -- no CR and no Cyrillic in the five changed pages
- overall: fit_with_fixes. Blocking: 0. Fix before merge: 3 (R1, R2, R3)

class completeness: walked: GitHub's plan and kind of repository; kind of name in the list (kit's, own, Cyrillic); moment of the search (before the forge's commit, after it, after the notes moved); `main` moved meanwhile; orders to the reader that stand under "What was measured" (two, both in R3).

probe: none -- a docs-only change, no new behaviour

replacement texts: R1, R2, R3 re-read in their places; not re-read: none. The command of R2 was run on an ASCII name and on a Cyrillic one.

## Findings

**R1. fix before merge, does not block. `forge/docs/install.md:50`, "has no such setting".** GitHub's API refuses the setting (403, "Upgrade to GitHub Pro or make this repository public"; I repeated the call, for branch protection and for rulesets). The settings page is another matter: a user quotes its notice "Your rulesets won't be enforced on this private repository until you upgrade" (community discussion 184363, an organization's repository). So a rule can stand there and hold nothing. Failure: a reader on the free plan finds the setting, concludes that the line is not about them, and trusts a guard that is not there. Replace the line:

>    GitHub's free plan does not enforce this in a private repository, even where the settings let you write the rule: there, look at
>    `all-green` yourself before each merge and after each push to `main`.

The sibling is `forge/docs/checks.md:25`, the cell under "Refused", which promises the refusal once the check is required. Replace its end "not for an account that may bypass the rule" with:

> not for an account that may bypass the rule, nor in a private repository on GitHub's free plan

**R2. fix before merge, does not block. `forge/docs/move-from-old-kit.md:139`.** The list also holds the project's own files that went (step 4, "Your own"). Git writes a name outside ASCII in quotes and octal codes, so the search never finds it. Input: `wiki/экзамен.md` and `plain.md` deleted, a page names both. Output: only the line on `plain.md`. With the command below: both lines. In the first project all 155 names are ASCII, so nothing was missed there. Replace the line:

>   git -c core.quotepath=off diff --name-only --no-renames --diff-filter=D main...HEAD > .git/kit-gone.txt

**R3. fix before merge, does not block. `forge/api.md:74` and `forge/api.md:80-81`.** Two orders to the reader stand under "What was measured", after everything they are for. Whoever sets the ids stops reading at "A model for each role"; whoever runs one model stops at "Run it". Failure: a long session on a model with a smaller window outgrows it, and the page told of it only at its end. Also, the warning came in the stand-in run too, not only on the real service. Three edits:

(a) Take out lines 80-81 and the empty line before them. After the paragraph "`MODEL_ID` is the exact id ..." (lines 34-35) add a paragraph:

> Claude Code may not know your model's id. It then prints a warning and assumes a context window, 1 million tokens in the runs below. If your
> model's window is another, set it before the next session, as the page linked in the warning says.

(b) In "A model for each role", after "the gateway refuses a reply that names another." (line 46) add:

> Try each id first, while the gateway runs: the `claude` line of terminal 2 with that id as `MODEL_ID`.

(c) Line 74 becomes:

> - Another model of that service refused every call.

## Seam and class notes

Surface of R1: an answer of the API read as the state of the settings page. Surface of R2: git's quoting of names, met wherever a page saves a list of names for a later search; the other lists of the move page hold only the kit's names. Surface of R3: advice filed with evidence.

## Spot-checks

- Word for word: a script compared each quoted text of the first verdict with the pages, spaces folded. 11 of 12 found; the one absent is the first text of F9, shortened on purpose.
- F3 in the page's order, on a clone of the first project at the commit that put the forge in: 155 names, the same list as the project's own; hits in 14 files, none the forge's; both commands end with 0. A line of the notes is found while it stands in `old-kit-notes.md` (1), and not after it moved to `forge/project/` (0): the order on the page is needed. After a commit on `main`: three dots do not name its file (0), two dots do (1). Run before the forge's commit the list has 161 names, so the place after the first bullet is needed too. The `rm` of step 6 takes `kit-gone.txt` away.
- The shipped `CLAUDE.md`, `AGENTS.md`, `.claude`, `.codex` and `.github` of this tree name no file of that list (0 hits; control: `forge/BOOT.md` is found in `.claude` by the same search).
- F7: the warning's link leads to "Correct the window for a gateway or custom model ID" in Claude Code's page `model-config`, which tells how to set the window. The page's advice works.
- Free plan: GitHub's "About protected branches" says that protected branches are available on GitHub Free in public repositories only.
- Not checked by me: the settings page of a private repository of a personal account on the free plan, seen by eye; R1 is worded to hold either way.
- CI: the branch has no pull request and `gh run list --commit c16c2397b` printed no run. The ratchets are not judged here; the branch needs a draft pull request.

## Trail

- Read whole: the four pages, the first verdict, the fix diff, the README of three gateway runs, `result-2.txt` (tail), `result.txt`, `run.py` of the new run. In part: `docs/README.md`, `docs/road.md`, `refs.json`, `foreign_write.py` (options before a git command).
- Scratch: `scratchpad/t-11550ZSB-1` (`dog`, a clone; `cyr`, two files; `verb.py`). The first project was only read.
- `python -B forge/tools/refs.py check` in the tree: `refs: green`.
- `gh api repos/<first project>/branches/main/protection` and `/rulesets`: 403 each, the message quoted in R1; the repository is private.
- Fetched 29.12.2026: docs.github.com "About protected branches"; code.claude.com `model-config.md`; GitHub community discussion 184363.
