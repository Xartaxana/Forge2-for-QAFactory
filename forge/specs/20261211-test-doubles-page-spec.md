# Spec: the test doubles craft page (t-10149PKP, designer draft r2)

## Revision r3
- Review forge/specs/reviews/20261212-page-specs-r2-review-a.md (t-10168PKP): 3 -> R9 approval sentence in the mock-base bullet, E `present` key, r2 R9 clause -> A, E, r2; 5 -> map line two leading spaces -> d1

## Revision r2 (full rewrite: section 1 and most cards change)
- B1 -> N1 owns part3; the two C3-2 cells are insertions after `automate` (R5); E part3 key; DoD count 2 -> sections 1, D (d4), E
- B2 -> row in the `read_when` form only; the id `make-doubles` is set here; E keys the row's ids and the action row; the not-landed branch and F1 (b) are dropped -> d2, C, E, Forks
- B3 -> api-and-contract pointer pair a3 carried (R6); N2 owns that page; E keys; reader line -> B, E, Readers
- B4 -> the manual-pass pair is kept here and lands with the page (R6) -> B (m1), Forks F5
- N1 -> the cache-hit exception added to the mock bullet -> A
- N2 -> boundary bullet rewritten; "Only what is outside" now names the adapter exception -> A
- N3 -> in-test dummy/stub/spy exemption from the base rule -> A
- N4 -> seed and masking link `test-data` (R7) -> A, E
- N5 -> "brought to the new form" bullet under Keeping honest -> A, E
- N6 -> automate's row criterion changed (pair c2); S7 withdrawn -> C, E
- N7 -> five reasons added -> A
- N8 -> the written-answer clause cites no vocabulary values -> A
- N9 -> criteria 2 and 4 keyed; automate `absent_re` on a trailing blank line; the received test-code pair stays with test-data by R6 (R6 decides over "Received") -> E, Readers
- N10 -> "the work" for "the story"; the free-path road for the base proposal; results "where the work keeps its results" (R8) -> A, C
- N11 -> no pinned count left; craft-pages 15079 B; page measured; page-sections named as a future reader -> 1, Readers, Sizes
- R1 order (5th), R2 own action row, R3/R6 pairs, R5 no counts and insertions, R7 seed/masking homes, R8 free-path wording, R9 -> the approval sentence in the mock-base bullet; R4 the action is a tester action -> 1, A, d2, B, C, D, E

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md (v5; "now" W-518PKP; framework later W-517PKP; rows 8, 14, 25). Recon t-10143PKP. Model: the test-design page spec. Read-when: pointer spec r1 (t-10139PKP). Review: forge/specs/reviews/20261212-test-doubles-page-review.md. Rulings: forge/specs/20261212-page-specs-lead-rulings.md (R1-R9). Text in A-D: English ASCII, LF.

designer: this file (r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (craft-page spec, no card carry).

## 1. Scope, nodes, invariants, variety

Goal: choosing, building, sourcing and keeping honest a test double has one home, `factory/craft/test-doubles.md`; automate, test-code, manual-pass and api-and-contract keep a pointer where their mock lines stood and keep their own use. A project's mock system is in scope; a framework skeleton is not (W-517PKP).

Nodes (disjoint owns; one commit; ORDER R1: 5th, after the pointer's N1, test-case, test-data, impact-analysis, api-and-contract):
- N1 page, index, sets. owns: /home/user/Forge2-for-QAFactory/factory/craft/test-doubles.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (the row, its `actions` row, automate's criterion), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (map line), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (two C3-2 cells), /home/user/Forge2-for-QAFactory/forge/mechanisms.json (`cost` by command). Text: A, d2, C, D.
- N2 four pages. owns: /home/user/Forge2-for-QAFactory/factory/craft/{automate,test-code,manual-pass,api-and-contract}.md. Text: B; each OLD re-grepped against the page as the earlier landings left it (R6).
- N3 witness. owns: scratchpad/<task>-1/ only; /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged: `python3 -I <witness.py> <root> forge/specs/20261211-test-doubles-page-spec.md`.

DoD: each OLD and span start hits once (`grep -cF`) before, 0 after; `grep -cF 'automate, test-doubles, '` over part3 = 2; witness PASS; craft-pages.yaml loads with `json.load`, ids unique, the row's keys in the neighbours' order; no byte > 0x7F, no CR in a touched factory file; the `cost` of the craft-pages row re-measured by `grep -c .` and `wc -c` in the commit (R5); `wc -c` of the touched pages before/after in the report; `git diff --stat` only the owns.

test: (strongest first) witness over E (N3) | expected from: this spec E; plan success 1. A live run is plan phase 3 and C4-7.

Invariants -> check:
- One home per rule (BOOT provision 2; R7) -> E `global_counts`; B pointers name no rule's content; seed and masking linked to `test-data`.
- A closed vocabulary is cited, never copied (C2-1) -> automate's phrase carried verbatim; E `absent_re` on its values.
- No id or forge reference in a page or criterion (W-496PKP) -> E `absent_re`.
- Every form a default; a practice never widens rights (RULES Universality) -> E `are defaults under the index's common rule`, `waits for the approval of its root`.
- Expectation never from code (P20) -> E `nothing that stands on invention`.
- The tester writes no product code -> E `never a product edit by you`.
- A path a role needs is given to it (RULES Contracts) -> `read_when` (d2), the set cells (d4), pointers in B.
- Producer and readers in one commit (RULES Continuity) -> one commit; Readers.
- The free path (P32, R4, R8) -> "the work", "where the work keeps its results"; the action reads as a tester action.

Checks added: E keys -- data (witness), presence; four critic criteria (C) and automate's changed one -- judgment (the `plan` and `tests` critics, sets by d4; accepted by the Lead), class judgment (P27). Direction of error (rules move from loaded pages to one page read on its action): toward reading LESS; bounded by the pointers left where the rules stood, `read_when` on three actions and both critics' sets. Adversarial: a test stubbing the provider SDK's charge call -> criterion 2; a double answering an unknown request 200 -> criterion 2; a pass seen only on a mock reported as real -> criterion 4; a cache-hit check asserting no store read -> allowed (N1); a one-test stub of its own collaborator -> no base needed (N3); a project with its own stub server -> used, no proposal; no network-level tool -> an interceptor or a fake by its stack; a recording with a card number -> masked first.

Variety walk (frame section 1): axes 1 and 3 (language, test stack): held by role -- the base and its tool found or proposed by the project's stack, tools only examples; the part4 `mock_base` key's road, unknown -> no base: one proposal. Axis 2 (surface): held by role -- over the wire serves any surface; message flows have their own failure list. Axis 7 (stand): held by role -- a check without the double runs where the real side is reachable, else "unchecked". Axes 4-6, 8-11, 13: variety: none -- no readiness, source route, destination, host, stop, document language, grouping or onboarding value is read. Axis 12: functional craft by request (W-518PKP).

project differs: base, place, tool, recording form, clock and seed hooks -> the project's practice found by the performer (the index's common rule); no base -> one question proposing one, never a right from a found practice; kinds and the order of choice -> defaults; a project's own policy is its practice; one against testing logic ("mock every collaborator") -> a question with the reason; examples -> a start.
free agent: no -- a free agent writes mocks readily, including ones that cannot fail (recon items 3, 12, talk summaries; `estimate, not verified` until plan phase 3); the page adds the order of choice, sourced answers, refusal of unknown requests, honesty checks and the words for a substituted side.

Contradictions noticed in the brief: K1 pairs "on automate and test-code only" vs manual-pass's mock line -> F5 (R6). K2 plan row 8 names automate only, the choice moves here -> F2. K4 card A7 (part4-2) names automate, test-code, manual-pass as the mock rules' homes -> d1 records the move; A7 unchanged. K5 digest item 5 (own adapter in front) presumes product code -> adapted (N2). K6 digest item 6 (fake owned by the real side's owner) -> adapted: prefer a fake its owners keep.

## A. factory/craft/test-doubles.md (whole file, N1)

```
# Test doubles: the real side first, a sourced double where it cannot serve, the substituted side named

## Outcome

Each check runs against the real side wherever the real side can serve it. A double stands in only for a side outside the product that is slow, costly, unreachable, unsafe to touch or unable to show the state the check needs, and it is the simplest kind that serves. It lives in the project's mock base, gives only answers a named source supports, refuses what it does not know and is kept in step with the real side. Every result says which sides were real, substituted or absent, and a result seen only on a double never stands for the real side. How the work is judged: a double with no reason, an answer with no source, a double that cannot make its check fail, or a substituted side reported as real is a defect of the work. Forms named here (the kinds, the order of choice, where doubles live, how answers are recorded) are defaults under the index's common rule; any tool named here is an example, never a condition.

## Craft

### Choose: the real side first

- Use, in this order, the first that serves the check: the real dependency, when it is fast, deterministic and safe to use; the real thing started fresh for the run (the same database or broker in a throwaway container, a local copy of the service); a fake; a stub; a mock or a spy last. Why: a failure of the real side is the signal the check exists for, each step down tests less of what ships, and a check that reads state survives a change of the code where a check of calls breaks.
- A lookalike is not the real thing: an in-memory database standing in for the product's own lacks its features, so a query passes on it and fails in production. Use one only where the check touches nothing that differs, and say so.
- Kinds, each for one need: a dummy fills a parameter nobody reads; a stub returns set answers to drive the product into a state (an error, an empty list, a slow reply); a spy is a stub that also records the calls it got; a mock fails the check when the expected calls do not come; a fake is a working shortcut of the real thing (an in-memory store, a local service). A stub or a fake drives state; a spy or a mock observes an output no state shows. Name the kind you used: calling every double a mock hides which need it served.
- A mock or a spy is used only where the call itself is what the check must see; when a call is asserted is on the `test-code` page. A mock expects only calls that change something (save, send, pay), never reads, unless the read itself is the requirement (a cache hit: no read reaches the store). Why: expected reads fix the code's inside, so the check breaks on a harmless change and still passes when the product is wrong.
- Only what is outside the product is substituted (with the one exception below), never the product itself and never the part the check verifies: a mock of the unit under test proves only the mock. Why: what is substituted is not tested.
- Keep at least one check without the double for each substituted side the work leans on, run where the real side is reachable; where no stand reaches it, that side is said unchecked and handed on, as the `automate` page says for a check this stand cannot run. Why: a suite that always substitutes a side tests a system other than the one that ships.
- Substitute at a boundary the project owns: the wire between the product and the service, or, in a check of the code above it, the project's own client or adapter for the third party, the one part of the product a double may stand for; that adapter is itself checked against the real side or the simulated service. Never mock the types of a library you do not own: such a mock repeats your guess about the library and stays green when the library changes. Where the product has no client of its own, the wire serves, with no change of the product; a seam the product lacks is a question to the team, never a product edit by you. The exception is a failure the real library cannot be made to show on demand, such as a timeout, said as such.
- A check that depends on a third party answering differently each time is automated against a double for the product's own side only; the third party's own behaviour stays a check walked by hand or by a person, with the reason. Why: a double makes the check deterministic, not the third party.

### The project's mock system

- Use the project's own mock base when it keeps one (a mocks folder, a stub-server configuration, recorded fixtures, a shared fake), found by looking, recorded and proposed with the place tests go, or, with no plan in the work, named in the one question or in the report. Reading and running a found base needs no word; a write into it outside every tests root waits for the approval of its root. A double outside a base is never written. A double, a recording or a base you add or change reaches the project's repository only after the person approves: at the delivery stop on a flow, by her word on a free request. This holds for a double of a side outside the product; a dummy, stub or spy one test builds for its own collaborator lives in that test, the project's way, and its answers are the test's input. Why: one base serves every check alike; a private second one drifts from it unseen.
- When the work needs a double and the project has none, say so and ask once, proposing one base by the project's own test stack; a yes creates it in the tests root. A project without a tool this page names gets the same practice by the means it has. Why: a base outlives the work, so its form is the team's to agree.
- A new base is one place that answers the same way for the tests, for local work and for a manual pass: a stand-in over the wire (a stub server, a recording proxy) or a request interceptor inside the product's process, chosen by the project's stack. Why: one set of answers reused everywhere is one thing to keep honest; a copy per suite is many.
- Build the double at the lowest level that serves (one fake of the store, not a fake of every class that talks to it), and only as faithful as the checks that use it need. Where the real side keeps state (the same read answers otherwise after a write), the double keeps it as named scenarios with their moves, never a fixed answer the next step contradicts. Why: each extra double is one more thing to keep in step, and fidelity no check reads is code nobody checks.
- Match a request by what the real side tells apart (the method, the path, the fields that change the answer) and no more. Why: a match so loose that a wrong request gets the right answer hides the defect the check aims at.
- A request the double does not know never gets success: it fails at once with a message naming the request. Why: a double that answers anything turns a wrong call into a green check.
- The base has one check of its own, run before the tests that use it: it starts, gives a known request its recorded answer and refuses an unknown one. A double that does not start is a stand block for the checks that use it, never their failure. Why: a broken double turns its checks red or green for a reason that is not the product's.

### Where each answer comes from

- Every answer a double gives has a named source from the expectation-source file's mock answer sources (a source outside them is written as other with words). Nothing that stands on invention, common logic or the product's own code. A side with no source is not written; ask, and leave that side unchecked until the answer. Why: a double answers as its writer believes the real side answers; only a source makes that belief evidence.
- A recorded answer (traffic to the real side saved through a recording proxy, or taken from the provider's sandbox) is realistic, but it goes stale, replays only the order it saw and can carry secrets or personal data: mask those as the `test-data` page says before the recording is stored, and keep its date. A written answer covers what the real side will not give on demand (an error, an edge, a slow reply) and names its source like any other answer. Re-record when the real side changes its version or a check against it disagrees with the recording.

### Keeping a double honest

- A fake has its own checks, written against the interface it shares with the real side and run against both: the same input gives the same result and the same error on each. A fake fails at once on a path it does not support. A fake its owners keep is preferred; build your own fake of another team's service only when you can keep it in step, and say when you cannot. Why: an unchecked fake is a second product nobody tests.
- When the change alters what the product sends to a substituted side or reads from it, the double's answers are brought to the new form from a source before a check on it counts. Why: a double still answering the old form passes a product that the real side would refuse.
- Drift between a double and the real side is caught by checks against the real side on the real side's own rhythm of change, outside the usual run; a failure there opens a task to bring the double back in line, never a red product check. Contract checks against a provider are on the `api-and-contract` page. Why: a double that slowly stops resembling the real side keeps every check green while production breaks.

### Failures on demand

- A double is how the product meets a failure the real side will not give on demand: an error answer, a delay and a timeout, an empty or cut answer, garbage after a success status, a reset connection, the dependency down. For messages: the same message delivered twice, messages out of order (shipped before paid), a crash between the write and its acknowledgement. Assert the product's outcome (what the person sees, what is stored, what is retried, one outcome for a duplicate), never only that a handler ran. Why: a payment provider cannot be made to time out for an hour on request, and a call count says nothing about what the person got.
- Each failure is set up before the action and has its source like any answer (the provider's documented error, a timeout the contract allows). Why: a failure the real side cannot return asks nothing of the product.

### Time and randomness

- Control time through the project's own clock hook or a clock passed into the code, never by changing the machine's time. Choose the clock on purpose: a fixed clock hangs code that waits for time to move; a clock that moves only when the check moves it is exact; an offset clock keeps ticking. Restore a replaced clock after the check; compare dates in UTC or in a time zone the check sets; measure a duration with a clock that never goes back; never mix a real sleep with a controlled clock. The expected value itself is chosen as the `test-code` page says. Why: each of these is a check that passes on one day, in one zone or on one machine only.
- Set the seed of the product's randomness through the project's seed hook and print and replay it as the `test-data` page says for generated data; a seed fixed forever can hide what varied ones would find, so say which you chose. Why: a failure that cannot be replayed cannot be narrowed down.

### Over-substitution

- Signs that a check proves only its doubles: the unit under test is a double; a call nobody needs is asserted; a whole contract is stubbed and never checked against the real side; changing the double's answer leaves the check green. Each makes the check one that cannot fail, as the `test-code` page describes; remove the double or narrow it until the check can go red on its defect.
- A check that failed on the real side is never pointed at a double to turn green; that is masking, said as such. Why: the red was the information the check exists for.

### A double in a manual pass

- A walk by hand uses the same base as the tests: a debugging proxy or the stub server swaps one answer to show an error, a slow answer or a state the stand cannot reach. The pass says which side was swapped and with which answer; the walk itself is on the `manual-pass` page. Why: a person decides on what was real.

### Saying what was substituted

- Say for each check which side is real, substituted or absent, and for each Then which side it speaks about: on a mocked backend, the interface, not the backend. A result that came only from a substituted side never stands for the real side: where the work keeps its results (on a flow, the story record), it says "checked only on a mock" and what the real side still needs. Why: a person decides on the result, and a green seen only on a double is a claim about the double.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A parking permit portal that takes payment through an outside provider. The tools named are examples; the project's own decide.

- Choosing. The renewal fee rounding needs no double: the fee code runs as it is. The permit list after a declined payment needs one: the provider is outside the product and its sandbox cannot decline on demand, so a stub server in the project's mocks folder gives the "declined" answer. One check per release goes through the provider's sandbox without the double.
- A double with sources: "Payment provider stub: the 'declined' answer is recorded from the provider's sandbox on 3 December, card numbers masked; the 'timeout' answer comes from its documentation; an unknown request gets an error naming it, never success."
- Weak: the provider's SDK charge call mocked to return success. Good: the provider simulated over the wire with its recorded answers; the portal's own payment client stays real.
- Weak: "assert charge() was called once" for "a paid permit appears in the list". Good: read the permit list after the payment returns, through another route than the payment call.
- A stateful answer: "GET /payments/42 answers pending until the scenario moves to paid; after that move it answers paid."
- A failure: the provider's "paid" notice delivered twice gives one permit and one receipt, read back from the stored permits.
- A clock: the nightly expiry job, with a clock the check moves past midnight in the permit's time zone, restored after the check.
- Drift: the sandbox check, run when the provider announces a new version, finds a new field in declines; a task to re-record opens, and no product check goes red.
- A result line: "Declined payment leaves no permit: passed, checked only on a mock (provider simulated from the sandbox recording of 3 December); the real decline is in the release check by a person."
```

## d2. Read-when (N1, R1, R2)

The page is read before plan index rows 8 (`decide-automation`: decide what to automate, how many tests and where mocks go), 14 (`build-framework`: build a test framework or a mock system from scratch) and 25 (new: make stubs, mocks or a simulation of an external service). The row carries `"read_when": ["decide-automation", "build-framework", "make-doubles"]` right after `file`, ids in the `actions` table order. N1 appends `{"id": "make-doubles", "text": "make stubs, mocks or a simulation of an external service"}` at the end of `actions` (S3).

## B. Pages: old/new pairs (N2)

Form (the model's): OLD verbatim between the double backticks; OLD SPAN = whole lines from the line starting with the first quote to the line starting with the last, both included; REMOVE LINES = each whole line starting with the quote; untouched text byte-identical.

### Pair a1: automate.md, section Mocks

OLD SPAN: from `- Use the project's own mock base when it keeps one` to `- Only what is outside the product is substituted, never the product itself.` (four bullets).
NEW:
```
- Which side of a check is substituted, with which kind of double, in which mock base and from which sources is decided as the `test-doubles` page says; the plan names the side and the double for each check that substitutes one, and the mock base beside the place tests go.
```
(`### Mocks` stays.)

### Pair a2: automate.md, Examples

REMOVE LINES: `A mock with sources:` and the one blank line before it; the file keeps one final newline.

### Pair t1: test-code.md, the mocks bullet

OLD: the whole line starting `- Mocks (the project's own mock base first;`
NEW: `` - A side a test substitutes (a mock, a stub, a fake, a simulated service) is chosen, built, given its answers and named in the result as the `test-doubles` page says. ``

### Pair t2: test-code.md, the call bullet (inside the line)

OLD: `Use the real collaborator or a fake before a stub or mock.`
NEW: `` The order in which a double is chosen is on the `test-doubles` page. ``

### Pair t3: test-code.md, the clock bullet (inside the line)

OLD: `uses the project's clock or seed hook, or is computed from the same input the product used;`
NEW: `` uses the project's clock or seed hook (how a clock or a seed is controlled is on the `test-doubles` page), or is computed from the same input the product used; ``

### Pair m1: manual-pass.md, the mocks bullet (F5, R6)

OLD: `- The pass uses the same mocks as the tests: the project's own mock base, never a mock outside it; say which sides were real and which substituted; a result seen only on a mock is said so and never stands for the real side.`
NEW: `` - A side the pass substitutes comes from the same mock base as the tests and is named in the pass, as the `test-doubles` page says. ``

### Pair a3: api-and-contract.md (R6; the page lands 4th)

OLD: `Keeping a team's fakes of another service in line with the real one is test-double work, not covered here.`
NEW: ``Keeping a team's fakes of another service in line with the real one is on the `test-doubles` page.``

Unchanged, answered: test-code "a test that cannot fail ... an assert on the mock" and probe step (2) (their homes; linked); its catalog "third-party SDK -> an adapter in domain terms" (a test-code layer); its "Assert a call when the call is the requirement" (its home; t2 keeps it); automate "a non-deterministic third party" (stands; the page links back); automate "No working test base" (a test base; W-517PKP); manual-pass's criterion "personal data masked" and test-data's b4/b5 lines (other lines, test-data's).

## C. craft-pages.yaml (N1)

c1 -- insert after the `test-code` row, neighbours' 2-space JSON form:
```
    {
      "id": "test-doubles",
      "file": "factory/craft/test-doubles.md",
      "read_when": [
        "decide-automation",
        "build-framework",
        "make-doubles"
      ],
      "title": "Test doubles: the real side first, a sourced double where it cannot serve, the substituted side named",
      "statements": [],
      "critic_criteria": [
        "each substituted side gives the reason the real side could not serve and the kind of double; a side the work leans on keeps a check without the double or is said unchecked",
        "a double that answers an unknown request with success, stands in for the product or the unit under test, mocks a library's own types, or whose changed answer leaves its check green is a finding",
        "every answer a double gives names its source; a recording carries its date and no secret or personal data",
        "each result says which side was real, substituted or absent; a result seen only on a double and reported as the real side's is a finding"
      ],
      "seeded_set": null
    },
```
c2 -- automate's row (N6): OLD `"each substituted side names a mock under a base and a source"` NEW `"each check that substitutes a side names the side and the double, and the mock base beside the place tests go"`.
c3 -- `actions`: append the d2 row.
`statements: []` with d1's map line (no digest row names mocks; the rules came from amend A7).

## D. Spec and data edits (N1)

### Edit d1: part2b, C2-1 statement map

After the line starting `  - test-design (W-505PKP): no digest row` insert ``  - test-doubles (W-518PKP): no digest row; the mock rules of `automate`, `test-code` and `manual-pass` (A7) moved to one page`` (two leading spaces).

### Edit d3: forge/mechanisms.json, the craft-pages row's `cost`

Re-measure after the N1 edit by `grep -c . factory/data/craft-pages.yaml` and `wc -c`; replace those numbers and the page count of the How checked clause; nothing else changes (R5).

### Edit d4: part3, C3-2 sets (R5 insertion)

Add `test-doubles` to the cell of set `plan` and to the cell of set `tests`, each right after `automate` (`automate, ` becomes `automate, test-doubles, `), against the then-current lines.

## E. Acceptance keys (witness, N3)

`present` case-insensitive (`\n` a newline), `gone` exact, `absent_re` regex; factory files refused on a byte > 0x7F or a CR; global counts: lines matching per factory/craft/*.md. No count is pinned (R5).

```json
{
 "factory/craft/test-doubles.md": {
  "headings_in_order": ["## Outcome", "## Craft", "## How checked", "## Examples"],
  "present": [
   "not generated yet: the rules your work is checked against will be listed here.",
   "are defaults under the index's common rule",
   "any tool named here is an example, never a condition",
   "a mock or a spy last",
   "a lookalike is not the real thing",
   "a dummy fills a parameter nobody reads",
   "never reads, unless the read itself is the requirement",
   "never the product itself and never the part the check verifies",
   "keep at least one check without the double",
   "the one part of the product a double may stand for",
   "never mock the types of a library you do not own",
   "never a product edit by you",
   "with no plan in the work, named in the one question or in the report",
   "a write into it outside every tests root waits for the approval of its root",
   "reaches the project's repository only after the person approves",
   "lives in that test, the project's way",
   "ask once, proposing one base by the project's own test stack",
   "a request the double does not know never gets success",
   "the base has one check of its own",
   "the expectation-source file's mock answer sources",
   "nothing that stands on invention, common logic or the product's own code",
   "mask those as the `test-data` page says before the recording is stored",
   "names its source like any other answer",
   "run against both",
   "brought to the new form from a source",
   "on the `api-and-contract` page",
   "the same message delivered twice",
   "never by changing the machine's time",
   "as the `test-data` page says for generated data",
   "changing the double's answer leaves the check green",
   "on the `manual-pass` page",
   "which side is real, substituted or absent",
   "where the work keeps its results (on a flow, the story record)",
   "checked only on a mock"
  ],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "recorded_from_real|person_word|project_base|documentation, a contract or a person's word", "(?i)the story leans|when the story needs"]
 },
 "factory/craft/automate.md": {
  "present": ["### mocks", "decided as the `test-doubles` page says", "the mock base beside the place tests go", "a proposal for a project with no test base"],
  "gone": ["- Use the project's own mock base when it keeps one", "When the story needs a mock and none exists", "mock answer sources", "never gets success", "checked only on a mock", "A mock with sources:"],
  "absent_re": ["\n\n\\Z"]
 },
 "factory/craft/test-code.md": {
  "present": ["given its answers and named in the result as the `test-doubles` page says", "the order in which a double is chosen is on the `test-doubles` page", "how a clock or a seed is controlled is on the `test-doubles` page", "an assert on the mock", "on a mock, the mock's answer changed must turn it red", "assert a call when the call is the requirement"],
  "gone": ["- Mocks (the project's own mock base first;", "before a stub or mock", "an unknown request never gets success", "real, substituted or absent"]
 },
 "factory/craft/manual-pass.md": {
  "present": ["comes from the same mock base as the tests and is named in the pass, as the `test-doubles` page says"],
  "gone": ["The pass uses the same mocks as the tests"]
 },
 "factory/craft/api-and-contract.md": {
  "present": ["is on the `test-doubles` page"],
  "gone": ["is test-double work, not covered here"]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"test-doubles\",\n      \"file\": \"factory/craft/test-doubles.md\",\n      \"read_when\": [\n        \"decide-automation\",\n        \"build-framework\",\n        \"make-doubles\"\n      ]",
   "\"id\": \"make-doubles\",\n      \"text\": \"make stubs, mocks or a simulation of an external service\"",
   "\"title\": \"Test doubles: the real side first, a sourced double where it cannot serve, the substituted side named\"",
   "\"each substituted side gives the reason the real side could not serve and the kind of double; a side the work leans on keeps a check without the double or is said unchecked\"",
   "\"a double that answers an unknown request with success, stands in for the product or the unit under test, mocks a library's own types, or whose changed answer leaves its check green is a finding\"",
   "\"every answer a double gives names its source; a recording carries its date and no secret or personal data\"",
   "\"each result says which side was real, substituted or absent; a result seen only on a double and reported as the real side's is a finding\"",
   "\"each check that substitutes a side names the side and the double, and the mock base beside the place tests go\""
  ],
  "gone": ["each substituted side names a mock under a base and a source"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": ["- test-doubles (w-518pkp): no digest row; the mock rules of `automate`, `test-code` and `manual-pass` (a7) moved to one page"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": ["automate, test-doubles, "]
 },
 "global_counts": {
  "mock answer sources": {"test-doubles.md": 1, "others": 0},
  "never gets success": {"test-doubles.md": 1, "others": 0},
  "real, substituted or absent": {"test-doubles.md": ">=1", "others": 0},
  "checked only on a mock": {"test-doubles.md": ">=1", "others": 0},
  "same mocks as the tests": {"others": 0},
  "before a stub or mock": {"others": 0},
  "mocks folder": {"test-doubles.md": ">=1", "others": 0}
 }
}
```

Key note: part3's count of 2 is the DoD's `grep -cF` (the witness checks presence).

## Readers (the Lead's list answered, then the blind spots)

- craft-pages.yaml -> forge/mechanisms.json: `cost` re-measured (d3); `size_ratchet.py` reads only that the six keys exist -- unchanged. forge/tests/test_carry.py: fixture `pages: []`, reads no field -- unchanged. The pointer spec's E keys: automate's `read_when` and every other row unchanged; they pin no count. Unbuilt `pages_check.py`, `context.py`, the agent-led brief: by `read_when`, in their cards.
- automate.md, test-code.md, manual-pass.md (Grep `automate\.md|test-code\.md|checked only on a mock|mock base`, -i, outside records: 60 hits in 35 files; outside forge/archive and measure/runs: automate 2, test-code 1, check-selection 1, manual-pass 1, craft-pages.yaml 2): automate's criterion changes (c2); check-selection's plan form "the mock base proposed" -- unchanged (a1 keeps it); deep-look names manual-pass by name -- unchanged; test-data's pairs on test-code (stays with test-data, R6) and manual-pass b4/b5 touch other lines, landed earlier: OLDs re-grepped (N2).
- api-and-contract.md: its spec's E key on "not covered here" leaves by R6; its other keys untouched by a3.
- part2b -> forge/refs.json (names the file only): unchanged. part3 -> forge/refs.json, FACTORY.md (no set line): unchanged; the sibling specs' set cells land earlier, d4 inserts against them.
- test-doubles.md (new): Grep `test-doubles` over READER_ROOTS less RECORDS: 0 (control `test-design`, same shape: 13 hits in 7 files). Future readers: B's four pointers, the pointer by `read_when`, `pages_check.py`, the `plan`/`tests` critics (d4), the page-sections spec's test-design pair linking `factory/craft/test-doubles.md` (lands after, its E `exists`).
- Blind spots (critic.md): transitive -- check-selection's plan form, above. Built path or name -- Glob `factory/tools/**`: 0 files. Pinned value -- "checked only on a mock" in part4-2 (A7, C3-5 facts: the report word, kept); "is test-double work, not covered here" in the api-and-contract spec's E (leaves, R6); the old phrases elsewhere only in records (8 hits in 6 files). Short stem -- `mock` searched as whole phrases. Prose out of scope -- drafts, reviews, recon. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (all ruled, rulings 2026-12-12; option not taken in brackets)

F1 by R1 [today's row shape]. F2 (a) rows 25, 14, 8 [25, 14 only]. F3 (a) this spec writes the `plan` and `tests` cells, as insertions (R5) [no set]. F4 (a) the link; lands after api-and-contract and carries its pointer pair a3 (R6) [no link]. F5 (a) the manual-pass pair, kept here by R6 [a second home]. F6 (a) N1 re-measures `cost` by command (R5) [a Lead refresh]. No fork open.

## Small choices closed

- S1 Page order by the recon C outline; kinds folded into "choose".
- S2 automate's mock example moves (a2) into the Examples; the parking-permit portal kept.
- S3 Action id `make-doubles`, appended at the end of `actions`, as test-data appends `make-test-data` (one road; the Lead may set one placement rule for all).
- S4 Row after `test-code`; H1 equals the title; `read_when` right after `file` (pointer S3).
- S5 Clock kinds, faults, the adapter rule: new text (recon B); seed and masking linked to `test-data` (R7).
- S6 Vendor names dropped (WireMock, Hoverfly, Pact, Testcontainers, MSW, Toxiproxy, Charles).

## Sizes

automate 8253 -> ~7.3 KB; test-code 17845 -> ~17.5 KB; manual-pass 8735 -> ~8.6 KB; test-doubles ~14 KB (r1 A block 13184, critic's chk.py, plus r2 text); craft-pages.yaml 15079 (`wc -c`, critic) -> ~16.2 KB. This draft: see the hand-back (Grep count of 100-character blocks, calibrated on craft-pages.yaml: 150 blocks for 15079 B).

similar: impact-analysis S5's dropped "mocks that do not reflect the change" now homed here (N5); check-selection's "mocked away" and red-analysis's clock are not second homes, unchanged.
friction: no shell for `wc -c`; the size came from a calibrated Grep count. Action placement in `actions` has no common rule yet (S3).

## Reading trail

Read whole: the review t-10158PKP; the rulings (both passes); the pointer spec r1 sections 1, 2, E; the brief; recon t-10143PKP; the plan v5; the model spec; factory/craft automate, test-code, levels, manual-pass; craft-pages.yaml; factory/RULES.md; part2b C2-1; frame Variety walk; td-1/witness.py; mechanisms.json craft-pages row. Grep: test-data spec (`same mocks|seed|mask|test-code|manual-pass`: b4/b5, seed line, `make-test-data` appended); `test-double work|test-doubles` over the page specs (api-and-contract page line, its E key; page-sections `exists`, link; impact-analysis S5); owner-words W-517PKP, W-518PKP; `mock|stub|fake|double|substitut|simulat|clock|seed` over factory/craft; `mock_answer|mock base` over spec parts (part3 vocabulary, part4 axis 3, part4-2 A7); `craft-pages` outside records (4 files); dispatch.py READER_ROOTS, RECORDS; critic.md readers lines; size_ratchet `ROWS`; part3 `plan`/`tests` rows. OLDs: automate 3 lines, test-code 3, manual-pass 1 (critic's `grep -cF`: 1 each); a3's OLD is in the api-and-contract spec's page text (one hit), re-grepped at landing.
