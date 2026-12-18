# Plan review: walk the way (L-493LOQ), task t-10438LOQ

Subject: forge/specs/20261218-walk-the-way-spec.md at 05da5bd4. Role: critic, plan gate. Not read: measure/free-path/U3/key.yaml, any seed or answers file.

## Verdict

- spec L-493LOQ: blocker -- 4 blocking findings (F1-F4); failure_class: spec. In the dispatch's words: unfit.
- Q1 universality: fit_with_fixes -- the bullet widens where the existing perception rules apply and names no product, screen or defect kind; F3 and F6 fix two wordings that break on other project kinds.
- Q2 conflicts: blocker -- F2 (test-data), F5 (stop and impossible-step bullets).
- Q3 error direction: fit_with_fixes -- F5.
- Q4 siblings: fit_with_fixes -- F7.
- Q5 DoD and behaviour check: blocker -- F1 (DoD goes red as written), F8.
- one road: fit -- the rule reaches every role through the one page; no language, project or case is left outside it.
- factory node (project differs / free agent): blocker -- F4.
- VARIETY: fit -- on a product with no screens, or no person action before the checked one, the way is empty. Nothing blocks and nothing falls to a silent default.
- class completeness: I walked the axes and neighbours: the page's own bullets, Example and generated critic block; the craft-pages.yaml row; the sibling pages test-data, test-case, deep-look, exploration, stand, check-selection, regression and bug; and the stage rows that load the page.
- probe: none -- plan gate, no new behaviour in code.

## Findings

F1 (blocks). Spec item 3 puts the critic line into the page only. The page's critic list is a block that pages_check generates from `critic_criteria` of the manual-pass row in factory/data/craft-pages.yaml. Measured on a scratch copy: with items 1+2 the result is `pages check: ok`. With item 3 added to the page it is `Error: page manual-pass generated How checked is stale; run factory pages_check --write-how-checked`, exit 1. Carrier: factory/tools/pages_check/pages_check.go, the stale-page fail. Fix: add the criterion to that row's `critic_criteria`, regenerate with `go -C factory run ./cmd/factory pages_check --write-how-checked`, add factory/data/craft-pages.yaml to owns, and change the DoD's "only those insertions" to cover both files.

F2 (blocks). The spec conflicts with test-data. The first bullet of test-data "Making the data" sets the default road: "sign in by a call, create the records by calls, then open the screen at the state the check starts from", because "a screen step that is not under test is slow". manual-pass's own "Walk the check" bullet repeats this ("the account and data made before the walk"). The new bullet calls "data made before the walk" a shortcut whose screens are named as unwalked. Spec section 3 confirms that reading. So every pass on every project would list sign-up and record-making screens as unwalked, and the one way screen that matters gets buried in that noise. Fix: draw the line in the bullet. "The start (what the person already has before this flow: the account and data, made as the `test-data` page says) is not the way; the way begins where this person's flow begins." The door then speaks only of steps of the way. Pointer in test-data: "the state the check starts from (where its person's way begins, the `manual-pass` page)". With this line in place, the page's Example ("Settings > Profile open") stays consistent; the spec should say so, since its rule is "No other byte".

F3 (blocks, universality). "a direct link" is listed as a shortcut. On many projects a direct link is the person's own way: a link in an email, a push notification, a deep link into a mobile screen, a shared URL. A checker on such a project would name the person's own way as unwalked, or would walk a menu route the person never takes. Fix: define the shortcut by whose road it is, not by technique: "A step of the way you take by a road its person does not take (an API call or a script in place of their screens) is said so ...".

F4 (blocks). The spec has no `project differs:` or `free agent:` line (factory/RULES.md, Universality across projects, the "Every factory node" bullet). Section 3's "Universal" paragraph does not answer the first one. A project's own manual-check practice or case form may start at the checked screen, and the page's forms paragraph says to follow a found practice. Fix: add both lines. Suggested: `project differs:` a project form that starts at the checked screen is followed, and the way is named unwalked under it (road: the performer finds it; the person's word in the registry). `free agent:` a free agent walks the way when it judges it needed; the factory gives the same move plus a named door.

F5 (fix before merge, conflicts and error direction). Once the way is part of the check, two existing bullets act on it. First: "Stop at the first deviation ... a second stop on that step is a result". Second: "A step impossible in the product is never worked around ... leave the check unfinished". A broken way step now ends the check before the named screen. The new door ("another way to save time") also reads as permission to get past an impossible way step by API. Nothing sets a priority when time is short. Fix: one clause, for the Lead to decide since it qualifies the impossible-step bullet: "A way step that stops or cannot be done is a result as the bullets below say, never a time saving; the screen the check names is then reached another way, said so, so its own Thens still run; when time will not cover the whole way, cut the way, never the named check, and name what was cut."

F6 (fix before merge). The bullet says "every screen and answer" and the self-check says "screens" only. On an API-only service or a CLI wizard, the self-check reads as not applying. The self-check and critic line ask "why", and the bullet does not. "as the next bullets ask" points by position, and the perception bullet is nine bullets further down. Fix: use "screens and answers" in all three texts, add "and why" to the bullet, and replace the positional pointer with "as this page asks of every step".

F7 (fix before merge, siblings). The pages that state a start at the named screen, with their exact places:
- test-case, "The start and the preconditions", first bullet: "the build, the account, the data and the screen, as the `manual-pass` page states the start of a walk". Pointer: "the screen where its person's way to the checked screen begins".
- test-data, "Making the data", first bullet (F2).
- deep-look, "Where bugs hide in a live flow", "Error messages" bullet. Only error messages are read by the manual-pass perception rule, and nothing on the page reaches the way. Per the notes, n7-20's checker 1 "looked only at the request form's error paths". Which page checker 1 held is not in the notes (estimate, not verified: in n7-21, checker 2 held manual-pass). A manual-pass-only edit may not reach that checker. Pointer, worded as a place and never as a kind of message: on the "Go a step at a time" bullet, "on the way to the place you break too, as the `manual-pass` page says of the way".
- No edit needed: exploration (its own rule is "one short path per requirement"), stand (no start rule), regression and bug (they inherit by reference).
- check-selection "Take the walked path" and "goes through it as a person does and records every oddity on the way" is the plan-side twin of this rule. Spec section 4 should name it as the one home of the plan-side rule.

F8 (fix before merge, behaviour check). The acceptance cannot tell the edit from noise. Per the notes, n7-17..22 found all three defects in 4 of 6 runs with no edit. At p = 4/6, the chance of at least 2 of 3 is about 0.74 (binomial, estimate, not verified). The edit also loads at verify-fix and run-regression (craft-pages.yaml `read_when`), and the plan measures neither. Fix: per run, record which page each checker held. Count the mechanism in the checkers' outputs: per by-hand check, were the way's screens walked or named unwalked, against n7-20..22. Count the error direction: named checks unreached or inconclusive, and wall time, against n7-20..22. A run on a project unlike U3 is the Lead's call (W-586LOQ).

F9 (not blocking). The spec does not name the RULES sections it touches (Changing the factory). Fix: name Universality across projects, "Text a factory run reads at every stage ... added tersely", and the twins line (One action, one way, everywhere) for the check-selection twin.

## Seam and class notes

Readers of manual-pass.md (case-insensitive grep "manual-pass" in factory/; positive control: it hits deep-look twice): test-data 1, test-doubles 1, deep-look 2, regression 1, test-case 1, craft-pages.yaml 2, stages.yaml 2. Only craft-pages.yaml changes (F1). The stages.yaml rows read the page by id: unchanged. Pinned value: the critic list (F1). Base: `05da5bd4 is origin/main: no`. The local origin/main ref (6037c68a) is an ancestor 728 commits back, so it is stale; HEAD sits on origin/claude/happy-mccarthy-po17om.

## Spot-checks

- Premise "steps on the way ... never seen": the notes say "Both misses are on the screen a person passes on the way". Confirmed as the notes word it.
- n7-21's miss was a way screen judged "Stays on screen, no timer" with no measurement. That is an existing rule left unapplied, so only the bullet's "judged ... like the screen the check names" reaches it.
- Universality.py was not run: the change has no code.

## Trail

- Read whole: the spec; factory/craft/manual-pass.md; factory/RULES.md; factory/craft/deep-look.md; factory/craft/exploration.md; measure/runs/20261218-autotest-recheck/notes.md.
- Read in part: test-data.md ("Making the data", "Data for a manual pass"); test-case.md ("The start and the preconditions"); check-selection.md (walked path); the craft-pages.yaml manual-pass row; pages_check.go (stale check); the worklist L-493LOQ record.
- Grep "walk|by hand|start at|direct link" over factory/craft: hits in automate, bug, check-selection, deep-look, exploration, regression, stand, test-case, test-data, test-design and test-doubles. Stand grep: no start rule.
- Scratch scratchpad/t-10438LOQ-1, a copy of factory/. Control `go run ./cmd/factory pages_check` -> `pages check: ok`. Items 1+2 -> `pages check: ok`. Item 3 in the page only -> stale error, exit 1.
- Run output n7-20.out holds no checker pages. The seed logs there were not read.
