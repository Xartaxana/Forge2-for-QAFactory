verdict: blocker

# t-10966SDF review: the brief for twelve craft pages (t-10954SDF, commit 67c1c19e)

failure_class: capability. Four blocking findings (1-4). All sit in text that writers copy word for word (S1, S5, S6) or in the seams, so a writer cannot repair them. All are sentence-size edits. The form, token, index and check-script parts are sound.

## Verdict lines
- S1-S7 against factory/RULES.md and the shipped pages: blocker -- S1, S5 and S6 (findings 1-3); S2 and S7 need a clause (5, 6); S3 and S4 fit
- tokens the checks refuse: fit_with_fixes -- the `internalReference` and `.yaml` traps tried are right; two gaps (8)
- How checked instruction: fit -- a page built from it passes; without line 4, or with a `# ` line inside, it is refused
- section 5, homes: fit_with_fixes -- the pointers opened are true, but two shipped homes of message rules are missing (4)
- section 6, seams: blocker -- three subjects have two homes, one has none (4)
- section 7, index rows: fit -- the twelve rows equal `ruled-rows.json`; one action per page satisfies `validateCoverage`; `actionLines` in `free/record.go` shows each action with its page
- fork rulings: fit_with_fixes -- F1 differs from the sibling spec it cites (1); F2 makes finding 7 matter; F3, F4, F5 consistent
- one road: fit -- no language, project or harness branch; tools are examples
- project differs / free agent: blocker -- both answers are present, but the claim that S1 follows depth words "found by the performer" is false (1), and "no worse" is open (7)
- otherwise: fit_with_fixes -- cases tried: a depth in unknown words (kept); a result word that does not fit (kept); a norm from an unlisted source (taken); a depth practised but never recorded (lost, 1); the word refused or not given (no move, 2); no control possible (no move, 6)
- VARIETY: fit_with_fixes -- nothing stops a stage; the silent default is finding 1
- DUPLICATION AND CONSISTENCY: see 1 (two orders for the depth) and 4
- readers: fit -- `universality.py` says it does not scan `factory/craft`, as the brief implies
- class completeness: walked S1-S7 against each other, RULES.md, the sibling spec's E6 and the shipped pages; all 12 seam rows read, contested subjects searched in four studies; not walked: the wording of the 48 criteria subjects against each study

## Findings

1. **blocks. S1 drops the project's own practice.** Brief, section 1: "the person's words in the request, else the project's recorded answer for this type, else a quick look".
   - Breaks: RULES.md, Universality: "A form the project already keeps, found by the performer, is its way and is followed without a question". It also differs from S6 ("then the project's practice found by you") and from E6 of `20261224-nfr-depth-onboarding-spec.md`, which has "a written rule of the project" before the quick look.
   - Failure: a repository whose pipeline runs accessibility tests on every build, with no recorded answer. S1 gives "a quick look" and the project's autotest practice is ignored. No recorded answer can exist today, since the key is not built, so this is the ordinary case.
   - Fix: "... else the project's recorded answer for this type, else what the project itself does or writes for it, found by you, else a quick look". Use the same order in E6.

2. **blocks. S5 leaves the reader without a move.** "These wait for the person's word ... never run on production, whatever the word."
   - Breaks: RULES.md, Refusals and doors: a refusal "never leaves it without a move"; a ban is "never a dead end". E6 has the missing half: "until then those checks stay open and the rest goes on".
   - Failure: a story says "holds 500 users" and the only stand is production, or the person does not answer. A weak reader stops, or drops the item silently.
   - S5 also omits a limit section 3 states as absolute: "or against a side the project does not own". That sentence is not copied, so no page is sure to carry it.
   - Fix, added to S5: "Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on." Extend the ban to "production or a side the project does not own".

3. **blocks. S6 drops the exception for a practice that contradicts testing logic.** The designer's note says "S6 states the order in full".
   - It does not. `manual-pass` and `test-data` add that a found practice "never widens your rights; it is asked about, with the reason, only where it contradicts testing logic"; `api-and-contract` has the same exception; RULES.md: "only a way that contradicts testing logic is asked".
   - Failure: a project treats a green scan as "accessible", or its pipeline scans a shared stand. S6 tells the reader to follow that.
   - Fix: add that clause to S6.

4. **blocks. Seams with two homes or none** (sections 5 and 6).
   - Shipped homes not named. `api-and-contract` already teaches "a consumer given the same message twice, or two messages out of order, keeps the promise it makes ... a malformed message goes where the project parks such messages". `test-doubles` teaches the duplicate, the wrong order and "a crash between the write and its acknowledgement". The event-driven row leaves only "message schema" to `api-and-contract`, and neither section 5 row mentions messages. The event-driven study lists both overlaps. The writer will teach them a second time.
   - Retries run out, the parked or dead item, the backlog after a stop: event-driven owns "parked", background-processes owns "retry and giving up". Both studies teach it in full (event-driven practices 9-11; background-processes 6, 7, 18). The contested list has no line for it.
   - Work queued or an event sent inside a transaction that rolls back: event-driven practice 1 and background-processes practice 15; no line.
   - Locks a migration takes while the product runs: no home. The migration study calls them only a seam, yet lists them (practices 16, 19); the data-migrations row leaves only "speed" to performance; the concurrency row speaks of two actions on one thing.
   - Page language: the accessibility study's quick look has it and so does localization practice 14; no line.
   - The concurrency row does not say that "in sequence first, then at once, count what is stored" is `test-design`'s; section 5 only hints at it.
   - Fix: one contested line for each. Suggested: messages to event-driven, adding only what the two shipped pages lack; retry to the end and dead jobs to background-processes for jobs, to event-driven for messages; send with commit to event-driven; migration locks to data-migrations; the declared language to accessibility.

5. fix, does not block the merge. **S2 against S5.** S2: a stated requirement "is checked like any other requirement, however deep the look". A stated load target cannot be. Add: "within what waits for the person's word".

6. fix, does not block. **S7 has no otherwise, and one known-bad case is too few for a system page.**
   - S7 says a clean answer "counts only after" a control, not what to write when none can be made (a scanner target would need an install that waits for the word). Add: "else it is not measured, and why".
   - A system page has three to six kinds of fault and one listed case. For event-driven that case is the parked message, which says nothing about a duplicate. The study's key control is another: "show the second delivery happened ... No trace of the second = not measured". Fix: on a system page each fault sub-heading names its own control.

7. fix, needs a Lead ruling before S1 is copied. **An explicit request for the type gets a quick look.**
   - By F2 a page opens mainly when the planner picks its action, so mostly when the request is about that type. "Check the security of sign-in" names no depth, so S1 gives a look with "no new tool". A free agent would test it, so "free agent: no worse" is not shown.
   - The recorded default ("do not know" or no answer) is about the onboarding question.
   - Alternative: a request whose subject is the type gets a manual check unless its words say otherwise.

8. fix, does not block. **Token list.**
   - The fourth branch of `internalReference` is not named, and step 5's greps miss it: `sync (exit; code 2): refused -- doors: retry` printed nothing there and was refused by the check. Unlikely; one line is enough.
   - The secret list omits what `secret-patterns.yaml` also matches: `x-api-key:`, `x-auth-token:`, `proxy-authorization:`, `secret_key`, a JSON web token (`eyJ...`), a private key header. Security and privacy pages will meet these.

9. fix, does not block. **`page check: ok` says less than a writer will think.** Trial pages with a 4,000-character Outcome, with no required sub-heading or S sentence, and with a line `x-api-key: abcdefgh12345` (one fault each) all ended `page check: ok`. Section 9 does not claim these are checked. Say so there, name them as the writer's and critic's own checks, or add the Outcome length and secret scan to the script.

10. fix, does not block. **Studies.** Section 6 gives the six non-functional pages the studies of 11.12, and says the new one "is added where one exists". All three exist (t-10955SDF, t-10956SDF, t-10957SDF) and cover two pages each, so the pattern `practice-<id>.md` is wrong for them. Name them, and say which wins when old and new differ.

11. fix, does not block. **Result words on a manual check.** `manual-pass` gives pass, fail, inconclusive; S4 gives held, broken, not measured. Section 2 maps only to `report`. Add the mapping (inconclusive is not measured). Also "not measured ... seen <value>" labels a value that was measured; "not judged: no norm" is plainer.

## Seam and class notes
The surface of findings 1-3 is one: copied sentences that shorten a shipped rule and lose its last clause. S3 and S4 have no such loss.

## Spot-checks
- Shipped homes opened and true: "who may call" to "limits" (`api-and-contract`), masking and names (`test-data`), old version, clock and permission matrix (`test-design`), the control (`manual-pass`), three outcomes (`report`), refusal and absence (`check-selection`), safe to break (`stand`), lowest level (`levels`), order of doubles (`test-doubles`). By search only: `red-analysis`, `automate`, `test-code`, `bug`, `impact-analysis`, `deep-look`. Not opened: `questions-to-person`, `test-case`, `regression` rules.
- Studies: event-driven whole; performance and compatibility, security and privacy, data migrations, background processes, concurrency, accessibility by search. The known-bad cases for performance, compatibility, security, privacy and data migrations fit their studies.
- 38,223 bytes, 0 non-ASCII lines: the DoD holds.

## Trail
- Read whole: the brief, RULES.md, `run_test.go`, `pages_check_test.go`, the plan, the event-driven study, `levels`, `test-doubles`, `api-and-contract`, `report`, `stand`, `check-selection`, `test-data`, `test-design`, `check_page.sh`, `inject_row.py`, `ruled-rows.json`; `manual-pass` with one bullet cut at 1,200 characters. In part: `selfcheck.go`, `free/record.go`, the sibling spec (frame, E1-E3, E6), `secret-patterns.yaml`, `universality.py`.
- `check_page.sh` on a scratch copy, page `command-line`, 14 variants:
  - ok: good page; long Outcome; secret lines; no S sentences; `C-9`, `R-4`, `3D-2`, `D10`; `ci.yml`
  - refused: `w-100`; `C4-12`; `agents.md`; `git-forge/x`; `ci.yaml`; no line 4 ("missing generated block after self-check"); `# note` in How checked ("missing or out-of-order self-check lines"); the gate-shaped line
- `secret_scan.py --staged` in a scratch repository: `Authorization: Bearer abc123` and `x-api-key: abcdefgh12345` found; `Authorization: Bearer <token>` spared, so the brief's advice is right.
- probe: none -- a text gate, no new behaviour in code.
