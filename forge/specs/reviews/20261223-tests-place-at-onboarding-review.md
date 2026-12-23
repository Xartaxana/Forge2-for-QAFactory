# Review: the tests' place is asked once, at onboarding (t-10859IMT)

Reviewed: `factory/` at 0d7f7a84 against main 0004a2d2. During the review the branch moved to 41d83d32; that commit touches only `measure/`, so the verdict holds for it.

## Verdict

spec 20261223 build: blocker -- the store and the code fail closed, but two things must change before merge: the onboarding page tells the stage to ask for a folder even where tests lie beside product code (F1), and `free status` names a denied place as allowed (F2). Both fixes are a few lines.
failure_class: spec (F1 is item 6's own words; F2 comes from the last-answer rule added after item 4 was written)

- permission scope in code: fit -- only a typed `allow` to a question recorded in an onboarding request makes an `Any` row
- fail closed: fit -- unreadable HEAD, over-size store, torn line, 1.0.0 row and 1.0.0 question all checked
- overlap rule: fit_with_fixes -- F2, F5
- texts: blocker -- F1; also F3, F6
- cap: fit_with_fixes -- the ban question counts and is not the one ask; F4 is a dead end
- tests: fit_with_fixes -- 2 of 3 mutants survived (F7)
- one road: fit -- no language, project or harness name in code; the branch on `isOnboarding` is the spec's own rule
- factory node (project differs / free agent): blocker -- both answers are present, but "a glob names any layout" is not what the page tells the stage (F1); works on a harness no package file names: yes, nothing here reads a profile
- VARIETY: fit -- an unknown branch, store or option stops no stage; the change is shown to the person
- DUPLICATION AND CONSISTENCY: none found: `opened.Read`, `Standing(`, `strconv.Quote`, `numbersIn` grepped over `factory/`; `quoted` was split out of `changeName`, not copied
- CODE QUALITY: fit_with_fixes -- F9
- ratchet rows raised: none in the diff
- CI: not read -- the branch has no pull request and no run (`gh pr list`, `gh run list` both empty). It needs a draft PR before acceptance.

## Findings

**F1. Blocks. `factory/craft/onboarding.md:25`: `--glob "<that place>/**"` opens product code where tests lie beside it.**
In a project with `src/login.ts` and `src/login.test.ts` "the place where its tests live" is `src`, so the stage asks for `src/**`. After an `allow`, no product change under `src` is shown on any branch, in any later request. Run: `Any allow src/**`, branch `story`, both files written -> `shown []`. FACTORY.md section 8 allows this only by the pattern of the tests' paths and keeps product code red (W-648LOQ). Before this change the same slip lasted one branch. The person does see the pattern and the first files, but the question says it is to write test files.
Fix: the page says the pattern covers test files only: the folder when it holds only tests, else a name pattern such as `**/*.test.ts` or `**/*_test.go`; several patterns are several ban asks; no such pattern -> first need. The matcher already takes it: `**/*.test.ts` is not refused, matches the test and not the product file.

**F2. Blocks. `factory/tools/free/free.go:227`: `free status` says "changes allowed" for a place that is denied.**
Input: `allow tests/e2e/**`, then `deny tests/**`. `opened.Allowed("tests/e2e/a.ts")` is false and the brief lists both in order, but status prints only `changes allowed: tests/e2e/** on branch any (every branch)`. The reverse (`allow tests/**`, then `deny tests/e2e/**`) prints the wide allow with no exception. Under the old rule every printed row was true; the last-answer rule made the filter wrong.
Fix: print every standing row in order, with "changes allowed" or "not allowed" and "where two cover one file, the later decides", as the brief does. Item 4 of the spec changes with it.

**F3. Does not block. The onboarding texts still invite a numbered permission question, the double ask the owner complained of.**
- `assignments.yaml:207` (`part_onboard_request`): "at most 10 questions ... numbered, the options of each by letter", with no exception. The request stands above the page, and code cannot catch a permission question asked as a numbered one.
- `onboarding.md:25` still lists "what the factory may change" among the things to ask, before the exception.
Yes, it is a trap for a weaker model.
Fix: add to the request "the permission to change test files is asked beside them, by its own command"; in the page's list write "what else the factory may change".

**F4. Does not block. A person who answers the ban question in words can lose the only every-branch chance.**
Run: 9 numbered, then the ban ask, 10 in all. The reply "yes, go ahead" is passed with `--file`. `--option allow` is then refused ("answered already ... the stage asks again"), and the re-ask is refused by the cap. It fails closed, but the permission falls back to first need and holds per branch.
Fix: do not count a ban ask whose glob this request has already asked about (`requestAsked` and `questionCap`), or have the page keep one of the 10 free.

**F5. Does not block. With two ban questions in one turn, the order of the `said` calls decides.**
Question 1 `tests/**` allow, question 2 `tests/legacy/**` deny. If the agent passes the deny first, `tests/legacy/a.ts` is allowed, though the person was told "they change nothing there". `part_ask_led` tells the agent to go in order, so this needs a slip. The old rule was weaker still: a narrower refusal never counted.
Fix: the allow line says it also covers any part of the pattern refused before.

**F6. Does not block. Wording a first-time reader stumbles on (`assignments.yaml:278-285`).** Permission to change, not to read, is clear. These are not:
- "on branch any (every branch)": let the slot carry the whole phrase, "on branch main" or "on every branch". Status prints the same words.
- deny: "no longer holds for these files on this branch" is wrong at onboarding, where it holds on every branch. Item 6 asked that the line stay true for both forms.
- "Whatever changes there, changes your product repository": say "These files are part of your product repository."
- allow: "to take it back later, delete the lines with this pattern" does not take it back when a wider allow also covers the files.

**F7. Does not block. Two new behaviours have no test that fails without them.**
- Item 2, "the refusal for an unreadable HEAD stays for both": with the refusal dropped for onboarding, `TestBanRefusalsAndKeepClosed` stays green. It tests an ordinary request only.
- The words for `Any`: with that case removed from `branchWords`, the person would read `on branch :any`. No test in `factory/` names those words (grep for `every branch` and `any (` in tests: 0 hits; the same grep finds `HEAD here`).
Fix: two assertions in `TestOnboardingBanAskBesideTheNumberedOne`, no new test.

**F8. Needs the Lead's decision. Projects onboarded under 1.0.0 are never asked.**
`onboarding_version` stays 1 in `free-stages.yaml`, so they are not onboarded again. Their old "yes" is a knowledge row that opens nothing, and each new branch asks once more: the case in W-711IMT. The release note ("asked once, while the factory gets to know the project", 1.1.0 notes) reads as if it covered them.
Fix: one sentence in the release notes for such projects. Raising the version would repeat the whole onboarding, which I do not advise.

**F9. Does not block. `ask.go:506`: `banLineKeepClosed` now names the `deny` line.** Rename it `banLineDeny`.

## Seam and class notes

Surface: the person's answer, its row, and its three readers (exit check, brief, status). Exit check and brief agree on every order tried; status does not (F2).
class completeness: walked branch (named, other, detached or unreadable, none), option (`allow`, `deny`, 1.0.0 `keep_closed`), overlap (narrow then wide, wide then narrow, both orders), store (torn tail, over-size, old rows), mode (live, unattended), layout (own folder, beside code). Not walked: two worktrees answering at the same moment; the store's lock is unchanged.

Can anything else make or stretch an `Any` row? A stage that writes `opened.jsonl` or `questions/<n>.json` itself can, as before; START.md already says so. Git refuses a colon in a branch name, so no branch can pose as `:any`. A `keep` answer opens nothing. A torn `deny` line is skipped and an earlier `allow` then stands: old behaviour, and status reports the skipped line.

Later stages: the brief lists the answers, and the performer row, the page and `part_ask` agree on `--ban write`. No text in `craft/`, `data/`, `START.md` or `RULES.md` still says open or closed about places to a person or a stage.

Size: 89 code lines added, 44 removed, so net 45, which is the estimate. Nothing sizeable can go without losing an edge. `askedNumbers` has two callers, and `current` is what keeps 1.0.0 answers valid.

## Edge table to tests

| edge | test | fails without the change |
|---|---|---|
| onboarding allow, other branch; file outside the glob | TestExitAllowAtOnboardingHoldsOnEveryBranch | yes, by reading |
| ordinary allow, its branch only | TestBanOptionOpensARowForItsBranch | yes, mutant killed |
| Any allow then branch deny; Any deny after branch allow | TestStore steps, then branch `renamed` | yes, by reading |
| HEAD unreadable: nothing open | TestStore (`refs/tags/v1`) | yes for reading rows; no for the onboarding ask (F7) |
| no repository | TestStore (`bare`) | yes, by reading |
| ban ask before and after; second numbered ask; the cap | TestOnboardingBanAskBesideTheNumberedOne (8 numbered and 2 ban, the 11th refused) | yes, by reading |
| old store | TestStore, `keep_closed` row; TestBanRefusalsAndKeepClosed, old question | yes, by reading |
| nobody is asked | TestBanRefusalsAndKeepClosed, TestUnattendedCarriesTheQuestion | unchanged behaviour |
| the three wordings | TestBriefNamesThePlacesAnswered | yes, by reading |

No duplicate rows and no new test file. Expected values come from the spec, named in each test's comment.

## Trail

- Read: the spec, the whole `factory` diff, `ask.go` and `opened/*.go` whole, `changes.go` 60-260, `onboard.go` 120-370, `run.go` 270-310, `free.go` 185-250, `onboarding.md`, the ask and ban rows of `assignments.yaml`, W-711IMT and W-714IMT, FACTORY.md section 8, RULES.md in part.
- Control, reviewed tree: `go test ./tools/opened` ok 4.8 s; chosen tests of `./tools/free` ok 6.2 s.
- Own probes (F1, F2, F4, F5, torn tail): a throwaway test in a copy of `factory/`; outputs are quoted above.
- Mutants: `mutate_once.py --root <own clone at 41d83d32>`, target `ask.go`, each with a green control run:
  1. `case opened.Any:` never taken, TestOnboardingBanAskBesideTheNumberedOne -> `outcome: survived`
  2. unreadable-HEAD refusal skipped for onboarding, TestBanRefusalsAndKeepClosed -> `outcome: survived`
  3. every request asks for `Any`, TestBanOptionOpensARowForItsBranch -> `outcome: killed`
- A hook refused `git add -A` while I was setting up a scratch repository; I staged nothing and used a clone.
- Not run: the full `factory/tools/free` set, CI, a live onboarding by a weaker model. Whether such a model really asks with `--ban write` is not measured.
