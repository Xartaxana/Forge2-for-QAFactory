# Plan gate: one `tests` launch per stand (t-11112PEF)

Spec: `forge/specs/20261226-story-finish-cost-spec.md`, head 7f83838b9d.

**Verdict: blocker** (F1 and F2 block; `failure_class: spec`). The approach (LD-7) is right and works with no Go statement changed. The fixes are sentences, one test case and reader answers; no redesign.

## Verdict lines

- new meaning of `groups_max` (1.1): fit -- stated in one sentence; the code reads the number only as "grouped or not" (`story.go::groupName`, `::leadStory`, `story_gate.go::groupsLeft`, `::notLed`, `fields.go`) and prints it in the planner's slot
- direction of error (1.2): fit_with_fixes -- the grouping errs the right way; its last claim, that an unrun check is always reported, does not hold (F1)
- inputs E1, E2, E4, E6, E9, E10, E12 to E17: fit -- each traced in code, table below
- inputs E3, E5: fit_with_fixes -- F3 (checks that need no stand); E5's added check is not in the brief's list (F1's text covers it)
- inputs E7, E8, E11: blocker -- F1, F2
- planner's sentence 4.2: fit_with_fixes -- F3, F4
- tester's sentences 4.3: blocker -- F1: no way on for a launch that cannot hold its list
- readers (6): fit_with_fixes -- F6
- tests, Q5 (4.6, 7): fit_with_fixes -- F5: the pinned number loses its killing power
- DoD: fit_with_fixes -- D1, D2 and the narrow part of D3 run as written; D4 and the acceptance count need F5, F7
- LD-7 (fork F1): fit -- consistent with the evidence; the saving stays an estimate (one run with one conversation), as the Lead's own question says
- LD-8 (fork F2): fit -- a split plan is led, `TestStoryGroups` shows it
- LD-9 (fork F3): fit_with_fixes -- leaving the gate alone is sound; its reason, "the report names those checks not proven", is not what the report's text says (F1)
- LD-10 (fork F4): fit_with_fixes -- the list of places is incomplete (F6)
- LD-11: fit -- a launch leads one group, `stage_start.group_name` names it
- a story in flight: fit -- the key stays, names decide
- seams with items 2 to 4: fit -- the replaced sentences are not touched by the texts draft; F1 also edits the `report` row, which that draft edits elsewhere, so the single writer of LD-4 holds
- Q4 class completeness: fit_with_fixes -- see the line below
- Q6 duplication, Q11 judgment in code: fit -- none found: no reader, writer, helper or code judgment is added
- Q10 VARIETY: blocker -- the size of a conversation (a harness property) is not walked (F1)
- Q12 one road: fit -- one sentence for one, many and no stand; no branch, language or project name
- factory node: fit_with_fixes -- both answers present; the harness answer "works" omits the window (F1)
- size estimate: fit -- measured 33 -> 94 and 28 -> 79 words, net 112, as the spec says

class completeness: fields of the group's name (none, `all`, joined, misspelled, late), ways a launch ends (whole, cut empty, cut part-way, dead end), checks by need (one stand, several, none), size (small, over one conversation), every sentence that speaks of a check with no result; open: F1, F2, F3.

otherwise: `check_group` tried with `all` already led -> check lost silently (F2). Stand of a check tried with a unit check beside a stand -> no rule (F3). `groups_max` tried with 3 -> reaches the text, all led. How a launch ends tried with "list too long for one conversation" -> no door (F1). The person's word tried with "three groups at once" -> read as three launches (F4). `stand` on a run tried with a replacement stand -> kept as written, the group unchanged.

## Findings

**F1 (blocks). A stand's list too long for one launch has no way on, and nothing guarantees the unrun checks are named.** Spec 1.2, E11, 1.5; `assignments.yaml` rows `tests`, `report`.
- Input: 120 checks on one stand; the conversation ends after 60, with a row in every section. `stepWorked` is true, so `handCut` does not re-hand; `leavesFilled` counts rows per section, so G4 passes; the group is led; the story goes on.
- The report's text judges requirements ("a requirement with no result ... not proven"). A requirement with one passed check and one unrun check is not covered by it. So 1.2, E8, E11 and LD-9 claim more than the text says.
- The analysis (section 1, point 2) records contexts growing to 217K to 260K tokens. The node makes such launches the norm, and a harness with a smaller window is an ordinary case (W-662LOQ).
- A door exists with no Go change: a check revised to a new `check_group` is led next. I ran it: checks `a, a, b`, the tester of `a` revises CHK-2 to `a rest`; led `tests/a`, `tests/b`, `tests/a rest`, the last brief listing CHK-4 alone; the story ends `done`.
- Fix: the texts R2 and R3 below. "Not begun" matters: revising a check cascades to the rows that rest on it. LD-9 keeps its ruling with a corrected reason.

**F2 (blocks). E7 is wrong when `all` was already led.** It says the check "gets a launch of its own". Run: groups `all`, `qa`; a late check with no group added during `qa` -> led `tests/all`, `tests/qa`, then `reds`, `report`, `done`, with no line at the report's exit about that check. R2 tells the tester to write the group's name, and R3 names what still slips. Correct row E7 and the last-but-one row of section 5.

**F3 (fix before merge). Checks that need no stand, in a project that has one, have no rule.** 4.2 covers "all checks of one stand" and "no stand". Unit-level checks beside a stand are ordinary; a planner may give them a group of their own, which is the extra launch this node removes. Fix: R1; add the case to section 2.

**F4 (fix before merge). "unless ... project knowledge says otherwise" meets another number.** `craft/stand.md`, handed to the planner, keeps as knowledge "how many groups of checks run **at once**". A row "three at once" would now read as three groups for the stand; groups are always led one after another, so the story pays three launches and gains no parallel work. 6.2 calls the two numbers the same; they are not. Fix: R1 narrows the exception to launches; correct that row of 6.2.
Also in 4.2 and 4.3: "says so in `why`" does not say which account, so the tester cannot tell which checks share with which. R1 and R2: `why` names it.

**F5 (fix before merge). The number's only guard goes blind.** `story_brief.go::groupsMax` starts from 1. With the shipped value 1 the brief prints 1 whether or not the row is read. Probe on the applied spec: `n = max(n, st.GroupsMax)` -> `n = max(n, btoi(st.GroupsMax > 0))` survived `TestStoryBriefs` and `TestStoryGolden`. Section 7 says `TestStoryBriefs` "alone guards" this. Fix, in `TestStoryBriefs` before its `assignments.yaml` swap (about 5 lines): swap `"groups_max": 1` to `3` in the package copy, make a new runner, expect "The most groups for one stand is 3,". The same check in a test of its own passed, and killed the mutant. D4 then allows this edit beside the literal.

**F6 (fix before merge). Readers of the old meaning are missing.**
- `forge/BOOT.md`, "Stages: ... 4 cases, autotests and manual passes, by requirement groups": read at session start, not in 6.3 or LD-10.
- `forge/FACTORY.md`, the paragraph "Тупик": "Остальные группы требований при этом продолжают работу", a fourth place beside LD-10's three. It is also untrue of the code: a dead end in a group stops the request (`TestStoryDeadEndInAGroup`).
- The frame spec, section 1, axis 11: "stage 4 by requirement group" and "key `parallel_max`". Spec 1.4 cites axis 11 as kept without saying that its first words change. Amend it or list it for the Architect with LD-10.
- 6.3 searched field names only, so prose with "requirement group" was missed.

**F7 (fix before merge). The acceptance count over-counts.** Rows with no `returned`, `cut` or `answer` also include a retry after a dead end (`leadStory` hands it with none of these) and a late group. Count the distinct `group_name` values of `tests`, and read any beyond the stands.

## Replacement texts

R1, for 4.2:
> Put all checks of one stand into one group, named by the stand in `check_group`: the tests stage is launched once per group. The most groups for one stand is %(groups_max)s, unless the person or project knowledge asks for several launches there. Stands you cannot show to be separate, or that one check needs together, share a group, as do checks that share an account or data; checks that need no stand join any group, and with no stand at all there is one. In a group of several stands `executable_where` names each check's stand. A check that shares an account or data names it in `why`.

R2, for 4.3:
> Revise or stale only the rows of your own group: a group whose gate has passed is not judged again. A check you add takes your group's name in `check_group`; one that needs a stand outside your group takes a name no check has yet, and gets its own launch. If this launch cannot hold the whole list, revise the checks you have not begun, all to one such name and with their other fields kept: the next launch takes them. Checks whose `why` names the same account or data run one after another. Every check left in the group gets a result; go through this brief's list and the checks you added before you end.

R3, `performer` of `report`, after "a requirement with no result and an unknown result are not proven." (golden too):
> A live check with no result of its own is named as not run, with its reason or that none was given, also where its requirement has another result.

replacement texts: R1, R2, R3 re-read; not re-read: none. Applied to data and golden in a scratch clone, `go test ./tools/free -run TestStory` and `./tools/rows` pass and D2 prints 1. Inputs walked: one stand; two joined; none; unit checks beside a stand; the group `all` (the brief prints that name, so an added check carries it); a list too long.

## Awkward inputs traced

| # | Result |
|---|---|
| E1, E2, E6, E15 to E17 | right: names compared, order of first appearance; `TestStoryGroups` leads three and four groups, the late `mail` last |
| E3 | right for no stand at all; F3 for the mix |
| E4, E5 | right: joins chain (A with B, B with C -> one group); an added check with the same name stays in the launch |
| E7 | wrong when `all` was led: F2 |
| E8, E11 | code as described; the report claim is not: F1 |
| E9, E10, E12 | right: `TestStoryEndReadsEveryGroup` ("never led"), `TestStoryDeadEndInAGroup` |
| E13, E14 | right: numbers come from `stage_start` rows by name |

What the design loses beyond section 3: with two groups, a launch cut part-way put about half the checks at stake; now all of a stand's (F1). A dead end likewise holds the whole stand.

## Spot-checks

- "No code holds the story's planner to the number": confirmed; `GroupsMax` over `factory/tools/free` compares a count only in `gates.go`, the free road.
- Craft pages (`stand.md`, `check-selection.md`, `test-data.md`, `test-code.md`): no contradiction with R1 and R2 but `stand.md`'s "at once" (F4).
- Volume (TESTING item 5): the branch adds 4807 test lines over `origin/main` against 4984 other Go lines under `factory/`; the plan adds 0 net, about 5 with F5 (estimate), against 0 code. The branch carries it.

## Trail

- Read whole: the spec, brief, decisions, analysis, readers file, `story.go`, `story_gate.go`, `story_brief.go`, `next.go`, `story_test.go`, `stages.yaml`, `stand.md`; in part: `run.go`, the gate and end tests, `record/edit.go`, `record-schema.yaml`, `gate-rules.yaml`, `predicates.go`, `assignments.yaml`, `report.md`, `RULES.md`, `TESTING.md`, frame section 1, the texts draft.
- Search: `groups_max|GroupsMax|check_group` over `factory`, `forge` tools, tests, hooks and top documents, `.claude`, `.github`, `measure/tools`: outside `factory/` only `FACTORY.md` (1) and `ci.py` (2), as the spec says (positive control). `by requirement group|групп\S* требований`: `BOOT.md` 1, `FACTORY.md` 3.
- Run on the tree as it stands: `TestStoryGroups`, `TestStoryBriefs`, `TestStoryDeadEndInAGroup`, `TestStoryEndReadsEveryGroup`, `TestStoryGolden`, `TestStoryLinesName`: PASS.
- Spec 4.1 to 4.6 applied by script in a scratch clone: `./tools/free -run TestStory`, `./tools/rows`, `./tools/record`: ok; D1 and D2 print 1. The rest of `./tools/free` was not run.
- Probe (`mutate_once.py --root <scratch clone>`, unmutated control in the tool): `TestStoryBriefs` survived; `TestStoryGolden` survived; F5's test killed. `git status --porcelain` empty after each.
- F1 and F2 runs: a throwaway test in a second scratch clone. Nothing in the repository was changed but this file.
