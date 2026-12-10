<!-- card: C2-4 -->
# Stand: where the checks run, its data and its blocks

## Outcome
You know what stand you are on, whether it is safe to break, and what each check needs from it before step 1. Checks use their own data and clean it up; real data never reaches an artifact; a block names its owner and the change that ends it; a product answer is never filed as a stand block.

## Craft
- A stand is unsafe to break until the project marks it safe: absence of the mark means unsafe, not unknown. A destructive check runs only on a stand so marked. Which stand to use, and how to bring it up, is the project's word or what you find in its files; a found account is a proposal, never a right. With no stand found, say "no environment" and what you tried. (refs:A29)
- An environment problem is a blocker, not a debt line, and has one owner. The factory owns data seeding, bringing up or mounting the test stack's services, and test configuration: fix it in the same stage, never an application-code change. The person owns what is beyond your rights or access (a missing credential, a flag only an admin can flip, VPN): that goes to her as a concrete list of what is needed from whom. A block that never ends is a finding about the stand's setup, not something to absorb. (refs:A29)
- Every block carries its remedy, in names only: what kind of change (a flag, a credential, data, a service), where (the file and lines, or the variable NAME), what to set, what to restart. Never a value: an artifact is read by everyone the story is shown to. Credentials live where the project keeps them (its environment file, secret store or CI variables), never in a test or a record; if a check signs in as another account than its case names, say so. (refs:A29, amend:A35)
- A blocked area is stopped and reported with the concrete list of what is missing. It is never routed around and never skipped silently, and "chronic" or "pre-existing" is no reason to leave it. Only the person's explicit word to defer turns a block into a tracked deferral, and it is closed with the reason that she decided not to check. (refs:A29)
- When the environments available leave a consequential observation unresolved, ask the person through the `questions` page; independent work goes on. (card:C2-4)
- How many groups of checks run at once on the stand is the key `parallel_max`: the project's practice or the person's word, else the stage's default. (card:C2-4)
- Checks that share a mutable resource (an account, a data set, a results folder) without proven isolation get one `check_group` and run in the order of its check list. The plan's critic judges this. (amend:A29)
- Tell the stand from the product by a second route: before a red is blamed on either, repeat the check another way (a direct call, stand health). A product answer is never a stand block: a wrong status code, a wrong body or a failed assertion is a red. (amend:A33)
- A defect of the check is told from a defect of the product by a control and the requirement quote. (amend:A33)
- A block from a fixture the check's Then never asks for is the author's own defect: build the minimum the Then needs, through the API. A timeout is the project's per-test limit killing your test: fit it or mark it as the project does, never a stand block. (amend:A33)
- An obstacle the screen shows is cleared and the step run again. Record a failure only when the product does not do what the check demands. A step that fails twice with nothing in its way is inconclusive: the product stays the default, hand it on with both attempts' captures, and never write "stand unavailable" without a shown obstacle. (amend:A33)
- A check creates and verifies its own deterministic data and cleans it up. Depending on an existing record, or on "the first available" one of a type, is a defect, unless the project declared that type shared seeded data: read the declaration, never recall the strategy. (refs:A30, slices:A9) Where the stand cannot be cleaned, tag your data with a run-unique tag and filter on it in every query. (amend:A33)
- Accounts and data come the project's way first: the account of the project's `stand` key (the person's alone) or the seeding practice you find. With neither, create an account with a generated name; never a global admin. (amend:A33)
- Data the project marked as real never reaches an artifact verbatim: screenshots, pasted output, case steps and bug repro steps carry masked or generated stand-ins. (refs:A30, slices:A25)
- A case states what it needs from the stand before step 1 (a flag, data, an account, an environment, a service), and each need is checked before the plan goes to the person. Say who provides it: the case itself, a stand account, or the person. What only the person can say reaches her once, as one grouped question per case. (slices:A22)
- Never switch a branch of a product or tests repository; the build under test is the one the stand runs. A result on a build not identified is no evidence for another build; when identity matters and nothing establishes it, ask. (amend:A35)

## How checked
Generated by pages_check.py --write-how-checked (C2-1); not generated yet.

## Examples
A block with its remedy (a made-up gym-class booking app; the runner and tracker are only examples):
- Weak: "Login broken on QA, cannot test."
- Good: "Blocked: sign-in answers 401 for the member account. Owner: the person. Remedy: credential, variable MEMBER_PASSWORD in the CI secret store, set it to the QA member's password and restart the booking service. Tried: sign-in by hand, a direct call to the sign-in route, the stand health route (up)."

Product answer or stand block:
- "The booking route returns 200 with an empty seat count where the requirement says 'the seats left'. A wrong body: a red, not a block."
- "The page shows a cookie banner over the Book button. Cleared it, ran the step again: the booking works."

A shared resource: two checks both edit the demo member's profile and the stand has one demo member: one `check_group`, the order of its check list as written.

## Seeded tasks
seeded_set: none yet -- C2-6 not built
