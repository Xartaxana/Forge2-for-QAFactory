# Spec: the test doubles craft page (t-10149PKP, designer draft r0)

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md (v5; "now" list approved W-518PKP; framework later W-517PKP; index rows 8, 14, 25). Recon: forge/specs/recon/20261211-t-10143PKP-test-doubles-practice.md (digest items 1-13, section B). Model of form: forge/specs/20261211-test-design-page-spec.md. Read-when form: forge/specs/20261211-stage-task-pointer-spec.md (t-10139PKP, in flight). Text in A-D is English ASCII, LF. Every OLD quote below hit once in its file before this draft (trail).

designer: this file (draft for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer draft of a craft-page spec, no card carry).

## 1. Scope, nodes, invariants, variety

Goal: choosing, building, sourcing and keeping honest a test double has one home, the new page `factory/craft/test-doubles.md`; `automate.md` and `test-code.md` keep a one-line pointer where their mock rules stood and keep their own use (the plan names the side and the double; a call is asserted by test-code's rule; a test that cannot fail stays test-code's). A project's mock system is in scope; a framework skeleton is not (W-517PKP).

Nodes (disjoint owns; one PR; ORDER: lands after t-10139PKP's N1 data and after the `api-and-contract` page (t-10147PKP), F1, F4):
- N1 page and index. owns: /home/user/Forge2-for-QAFactory/factory/craft/test-doubles.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (one row; one `actions` row if t-10139PKP has landed), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (C2-1 map line), /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages row's `cost` counts, F6). Text: A, A2, C, D.
- N2 two pages. owns: /home/user/Forge2-for-QAFactory/factory/craft/automate.md, /home/user/Forge2-for-QAFactory/factory/craft/test-code.md. Text: B.
- N3 witness. owns: scratchpad/<task>-1/ only; runs /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged: `python3 -I <witness.py> <root> forge/specs/20261211-test-doubles-page-spec.md`.

DoD (each node): each OLD and each span start hits once (`grep -cF`) before the edit, 0 after; witness PASS over E; craft-pages.yaml loads with `json.load`, ids unique, the new row has the neighbours' keys in their order; no byte > 0x7F and no CR in a touched factory file; `wc -c factory/craft/*.md` and `wc -c factory/data/craft-pages.yaml` before and after in the report; `git diff --stat` shows only the node's owns.

test: (strongest first) witness over E, all touched files (N3) | expected from: this spec E; plan success 1 (the hand walk names the page on its action lines). A live role run on the page is the plan's phase 3 and C4-7, outside this spec.

Invariants -> check:
- One home per rule (BOOT provision 2; brief "siblings") -> E `global_counts` (the moved rules hit only the new page) and B (pointers name no rule's content).
- A closed vocabulary is cited from its data file, never copied (C2-1) -> A keeps "the expectation-source file's mock answer sources" verbatim from automate; E `absent_re` on the vocabulary words.
- No id or forge reference in a page or criterion (W-496PKP) -> E `absent_re` `[A-Z]+-[0-9]+`, `forge/`, `amend:`.
- Every form a default; a practice never widens rights (RULES Universality; the index's common rule) -> E `are defaults under the index's common rule`, `any tool named here is an example, never a condition`, `waits for the approval of its root`.
- Expectation never from code (P20) -> E `nothing that stands on invention, common logic or the product's own code`.
- The tester writes no product code (test-code probe rule) -> digest item 5 adapted: E `never a product edit by you` (K5).
- A path a role needs is given to it (RULES Contracts) -> the page's `read_when` (A2) puts it on the pointer's lines; the pointers in B name it where the rules stood; F1 ORDER keeps the moved rules reachable.
- Producer and readers in one commit (RULES Continuity) -> one PR; Readers below.
- Text read at stages is added tersely (RULES Writing factory code) -> page read on its action, not loaded; sizes reported.

Checks added: E keys -- data (the witness), class presence; the row's critic criteria (C) -- judgment (the G3/G4 critics whose sets hold the page, F3; accepted by the Lead), class judgment (P27). No code reads the page. Direction of error (rules move from two pages loaded or pointed at today to one page read on its action): toward the rules read LESS; bounded by the pointer line left at the exact place in automate and test-code, the page's `read_when` on three actions (F2), and the tests critic reading its set (F3). Adversarial: a test stubbing the provider SDK's charge call -> criterion 2 finding; a double answering an unknown request 200 -> finding; a pass seen only on a mock reported without the words -> criterion 4 finding; a project with its own stub server -> used, no proposal; a project with no network-level tool -> an in-process interceptor or a fake by its stack (tools are examples); a recording holding a card number -> masked before stored.

Variety walk (frame section 1): axis 1 (language) and axis 3 (test stack, runner): held by role -- the base and its tool are found or proposed by the project's stack, tools only examples; the mock base is the part4 `mock_base` key's road (axis 3 there), unknown -> no base: one proposal. Axis 2 (surface): held by role -- over the wire serves any surface; message flows have their own failure list. Axis 7 (stand): held by role -- a check without the double runs where the real side is reachable, else "unchecked" and handed on. Axes 4-6, 8-11, 13: variety: none -- choosing a double reads no readiness, source route, destination, host, stop, document language, grouping or onboarding state. Axis 12: functional craft by explicit request (W-518PKP).

project differs: the mock base, its place, its tool, the recording form, the clock and seed hooks -> the project's practice, found by the performer (the index's common rule); a base the project lacks -> one question proposing one, a right never taken from a found practice; the kinds and the order of choice -> defaults: a project's own policy ("no mocks of the database", "contract checks are the platform team's") is its practice; one against testing logic ("mock every collaborator") -> a question with the reason; the examples -> a start, never a list.
free agent: no -- a free agent writes mocks readily, including ones that cannot fail and ones that quietly replace a real check (recon items 3, 12: talk summaries, `estimate, not verified` until plan phase 3); the page adds the order of choice, sourced answers, a refusal of unknown requests, honesty checks and the words for a substituted side.

Contradictions noticed in the brief:
- K1 "pairs on automate.md and test-code.md only": manual-pass.md (writer t-10146PKP) restates the base rule and the real/substituted sides -> F5.
- K2 plan index row 8 ("where mocks go") names automate only; the choice moves here -> F2.
- K3 craft-pages.yaml's row shape is in flux: t-10139PKP drops `stages`, adds `read_when` and `actions`, and its E pins `"pages": 15` -> F1.
- K4 frame card A7 (part4-2) names automate, test-code and manual-pass as the homes of the mock rules -> D1's map line records the move; A7 itself unchanged.
- K5 digest item 5 ("put your own adapter in front") presumes product code; test-code forbids the tester any product code -> adapted: substitute at a boundary the project owns, a missing seam is a question.
- K6 digest item 6 ("the fake is owned by whoever owns the real implementation") is outside a tester's control -> adapted: prefer a fake its owners keep; build your own only when you can keep it in step.
- K7 the `api-and-contract` page, the home of drift checks against a provider (seam ruled by the Lead), is absent today -> F4.
- K8 the page is in no stage set; its criteria are judged only where a set holds it, and G4.C (part4-2) judges "the mock lies in the base, every answer has a source" at the tests stage -> F3.
- K9 forge/mechanisms.json's craft-pages `cost` says 15 pages and 15059 bytes; any new row stales it -> F6.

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
- A mock or a spy is used only where the call itself is what the check must see; when a call is asserted is on the `test-code` page. A mock expects only calls that change something (save, send, pay), never reads. Why: expected reads fix the code's inside, so the check breaks on a harmless change and still passes when the product is wrong.
- Only what is outside the product is substituted, never the product itself and never the part the check verifies: a mock of the unit under test proves only the mock. Why: what is substituted is not tested.
- Keep at least one check without the double for each substituted side the story leans on, run where the real side is reachable; where no stand reaches it, that side is said unchecked and handed on, as the `automate` page says for a check this stand cannot run. Why: a suite that always substitutes a side tests a system other than the one that ships.
- Substitute at a boundary the project owns: its own client or adapter for the third party, or the wire between the product and the service. Never mock the types of a library you do not own: such a mock repeats your guess about the library and stays green when the library changes. Where the product has no such seam, simulate the service over the wire, which needs no change of the product; a seam the product lacks is a question to the team, never a product edit by you. The exception is a failure the real library cannot be made to show on demand, such as a timeout, said as such.
- A check that depends on a third party answering differently each time is automated against a double for the product's own side only; the third party's own behaviour stays a check walked by hand or by a person, with the reason. Why: a double makes the check deterministic, not the third party.

### The project's mock system

- Use the project's own mock base when it keeps one (a mocks folder, a stub-server configuration, recorded fixtures, a shared fake), found by looking, recorded and proposed with the place tests go. Reading and running a found base needs no word; a write into it outside every tests root waits for the approval of its root. A double outside a base is never written. Why: one base serves every check alike; a private second one drifts from it unseen.
- When the story needs a double and the project has none, say so and ask once, proposing one base by the project's own test stack; a yes creates it in the tests root. A project without a tool this page names gets the same practice by the means it has.
- A new base is one place that answers the same way for the tests, for local work and for a manual pass: a stand-in over the wire (a stub server, a recording proxy) or a request interceptor inside the product's process, chosen by the project's stack. Why: one set of answers reused everywhere is one thing to keep honest; a copy per suite is many.
- Build the double at the lowest level that serves (one fake of the store, not a fake of every class that talks to it), and only as faithful as the checks that use it need. Where the real side keeps state (the same read answers otherwise after a write), the double keeps it as named scenarios with their moves, never a fixed answer the next step contradicts.
- Match a request by what the real side tells apart (the method, the path, the fields that change the answer) and no more. Why: a match so loose that a wrong request gets the right answer hides the defect the check aims at.
- A request the double does not know never gets success: it fails at once with a message naming the request. Why: a double that answers anything turns a wrong call into a green check.
- The base has one check of its own, run before the tests that use it: it starts, gives a known request its recorded answer and refuses an unknown one. A double that does not start is a stand block for the checks that use it, never their failure.

### Where each answer comes from

- Every answer a double gives has a named source from the expectation-source file's mock answer sources (a source outside them is written as other with words). Nothing that stands on invention, common logic or the product's own code. A side with no source is not written; ask, and leave that side unchecked until the answer. Why: a double answers as its writer believes the real side answers; only a source makes that belief evidence.
- A recorded answer (traffic to the real side saved through a recording proxy, or taken from the provider's sandbox) is realistic, but it goes stale, replays only the order it saw and can carry secrets or personal data: mask those before the recording is stored, and keep its date. A written answer covers what the real side will not give on demand (an error, an edge, a slow reply) and takes its source from the documentation, a contract or a person's word. Re-record when the real side changes its version or a check against it disagrees with the recording.

### Keeping a double honest

- A fake has its own checks, written against the interface it shares with the real side and run against both: the same input gives the same result and the same error on each. A fake fails at once on a path it does not support. A fake its owners keep is preferred; build your own fake of another team's service only when you can keep it in step, and say when you cannot. Why: an unchecked fake is a second product nobody tests.
- Drift between a double and the real side is caught by checks against the real side on the real side's own rhythm of change, outside the usual run; a failure there opens a task to bring the double back in line, never a red product check. Contract checks against a provider are on the `api-and-contract` page. Why: a double that slowly stops resembling the real side keeps every check green while production breaks.

### Failures on demand

- A double is how the product meets a failure the real side will not give on demand: an error answer, a delay and a timeout, an empty or cut answer, garbage after a success status, a reset connection, the dependency down. For messages: the same message delivered twice, messages out of order (shipped before paid), a crash between the write and its acknowledgement. Assert the product's outcome (what the person sees, what is stored, what is retried, one outcome for a duplicate), never only that a handler ran. Why: a payment provider cannot be made to time out for an hour on request, and a call count says nothing about what the person got.
- Each failure is set up before the action and has its source like any answer (the provider's documented error, a timeout the contract allows). Why: a failure the real side cannot return asks nothing of the product.

### Time and randomness

- Control time through the project's own clock hook or a clock passed into the code, never by changing the machine's time. Choose the clock on purpose: a fixed clock hangs code that waits for time to move; a clock that moves only when the check moves it is exact; an offset clock keeps ticking. Restore a replaced clock after the check; compare dates in UTC or in a time zone the check sets; measure a duration with a clock that never goes back; never mix a real sleep with a controlled clock. The expected value itself is chosen as the `test-code` page says. Why: each of these is a check that passes on one day, in one zone or on one machine only.
- Set the seed of any randomness, write it into the run's output and replay a failure with the same seed; a seed fixed forever can hide what varied ones would find, so say which you chose. Why: a failure that cannot be replayed cannot be narrowed down.

### Over-substitution

- Signs that a check proves only its doubles: the unit under test is a double; a call nobody needs is asserted; a whole contract is stubbed and never checked against the real side; changing the double's answer leaves the check green. Each makes the check one that cannot fail, as the `test-code` page describes; remove the double or narrow it until the check can go red on its defect.
- A check that failed on the real side is never pointed at a double to turn green; that is masking, said as such.

### A double in a manual pass

- A walk by hand uses the same base as the tests: a debugging proxy or the stub server swaps one answer to show an error, a slow answer or a state the stand cannot reach. The pass says which side was swapped and with which answer; the walk itself is on the `manual-pass` page.

### Saying what was substituted

- Say for each check which side is real, substituted or absent, and for each Then which side it speaks about: on a mocked backend, the interface, not the backend. A result that came only from a substituted side never stands for the real side; the report says "checked only on a mock" and what the real side still needs. Why: a person decides on the result, and a green seen only on a double is a claim about the double.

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

## A2. Read-when: the plan index actions (N1)

The page is read before these actions of the plan's index (English words; the id and line form are t-10139PKP's, not invented here):
- row 25: make stubs, mocks or a simulation of an external service (new; t-10139PKP lists rows 23-45 as "not now", and its edge "a page added later ... adds the `actions` row its action lacks" makes N1 its producer).
- row 14: build a test framework or a mock system from scratch (t-10139PKP's existing action `build-framework`, text verbatim).
- row 8: decide what to automate, how many tests and where mocks go (existing `decide-automation`; F2).

Builder rule: if t-10139PKP's N1 has landed (F1 (a)), the row carries `read_when` right after `file` with the ids of rows 8 and 14 and the new id of row 25, in actions-table order, and N1 adds the row-25 `{"id", "text"}` row to `actions` after `build-framework`, text `make stubs, mocks or a simulation of an external service`, id by t-10139PKP S1 (S3 below). If it has not landed, the row takes the neighbours' current shape (`"stages": []`) and the three actions go to the Lead for t-10139PKP's table (F1 (b)).

## B. The allotted pages: old/new pairs (N2)

Form (the model's): OLD verbatim (the text between the double backticks); OLD SPAN = whole lines from the line starting with the first quote to the line starting with the last quote, both included; REMOVE LINES = each whole line starting with the quote; untouched text stays byte-identical.

### Pair a1: automate.md, section Mocks

OLD SPAN: from `- Use the project's own mock base when it keeps one` to `- Only what is outside the product is substituted, never the product itself.` (four bullets).
NEW:
```
- Which side of a check is substituted, with which kind of double, in which mock base and from which sources is decided as the `test-doubles` page says; the plan names the side and the double for each check that substitutes one, and the mock base beside the place tests go.
```
(The heading `### Mocks` stays.)

### Pair a2: automate.md, Examples (the mock line moves to the new page)

REMOVE LINES: `A mock with sources:` and the one blank line before it; the file keeps its final newline as it had.

### Pair t1: test-code.md, Craft, the mocks bullet

OLD: the whole line starting `- Mocks (the project's own mock base first;`
NEW:
```
- A side a test substitutes (a mock, a stub, a fake, a simulated service) is chosen, built, given its answers and named in the result as the `test-doubles` page says.
```

### Pair t2: test-code.md, Craft, the call bullet (inside the line)

OLD: `Use the real collaborator or a fake before a stub or mock.`
NEW: `` The order in which a double is chosen is on the `test-doubles` page. ``
(The assertion rule before it -- assert a call when the call is the requirement, or as weaker proof -- stays: its home is test-code.)

### Pair t3: test-code.md, Craft, the clock bullet (inside the line)

OLD: `uses the project's clock or seed hook, or is computed from the same input the product used;`
NEW: `` uses the project's clock or seed hook (how a clock or a seed is controlled is on the `test-doubles` page), or is computed from the same input the product used; ``

Unchanged, answered: test-code "a test that cannot fail is a ritual: ... an assert on the mock" (its home; the page links it); test-code probe step (2) "on a mock, the mock's answer changed must turn it red" (the critic's probe; linked); test-code catalog "direct dependence on a third-party SDK or protocol -> an adapter in domain terms" (a pattern of the test code's own layers, not a double); automate "depends on a non-deterministic third party" -> walked by hand (stands; the page adds the product's own side against a double and links back); automate's title and its row's criterion "each substituted side names a mock under a base and a source" (the plan still names them, a1); automate "No working test base" (a test base, not a mock base; framework later, W-517PKP).

## C. craft-pages.yaml row (N1)

Insert after the `test-code` row, in the neighbours' JSON form (2-space indent; shape by A2's builder rule; shown in today's shape):
```
    {
      "id": "test-doubles",
      "file": "factory/craft/test-doubles.md",
      "title": "Test doubles: the real side first, a sourced double where it cannot serve, the substituted side named",
      "stages": [],
      "statements": [],
      "critic_criteria": [
        "each substituted side gives the reason the real side could not serve and the kind of double; a side the story leans on keeps a check without the double or is said unchecked",
        "a double that answers an unknown request with success, stands in for the product or the unit under test, mocks a library's own types, or whose changed answer leaves its check green is a finding",
        "every answer a double gives names its source; a recording carries its date and no secret or personal data",
        "each result says which side was real, substituted or absent; a result seen only on a double and reported as the real side's is a finding"
      ],
      "seeded_set": null
    },
```
`statements: []` with D1's map line (no digest row names mocks: grep `mock` over both recon digests, 0 hits; the rules came from amend A7). `seeded_set: null` as every row.

## D. Spec edit

### Edit d1: part2b, C2-1 statement map (N1)

After the line starting `  - test-design (W-505PKP): no digest row` insert: ``   - test-doubles (W-518PKP): no digest row; the mock rules of `automate` and `test-code` (A7) moved to one page`` (two leading spaces).

### Edit d2: forge/mechanisms.json, the craft-pages row's `cost` (N1, F6)

Re-measure after the N1 edit and replace only the numbers: nonblank lines (`grep -c . factory/data/craft-pages.yaml`), bytes (`wc -c`), the page count in "all N pages' How checked" and its line estimate (6 common lines per page); nothing else in the row changes.

## E. Acceptance keys (witness, N3)

`present`: case-insensitive substring (`\n` a newline); `gone`: exact substring absent; `absent_re`: Python regex, no match; factory files refused on a byte > 0x7F or a CR. Global counts: lines matching (case-insensitive regex) per factory/craft/*.md. No `json` key: the row count moves with the parallel page specs (F1); the DoD's `json.load` and unique ids stand in.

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
   "a mock expects only calls that change something (save, send, pay), never reads",
   "never the product itself and never the part the check verifies",
   "keep at least one check without the double",
   "never mock the types of a library you do not own",
   "never a product edit by you",
   "a write into it outside every tests root waits for the approval of its root",
   "ask once, proposing one base by the project's own test stack",
   "a request the double does not know never gets success",
   "the base has one check of its own",
   "the expectation-source file's mock answer sources",
   "nothing that stands on invention, common logic or the product's own code",
   "mask those before the recording is stored",
   "run against both",
   "on the `api-and-contract` page",
   "the same message delivered twice",
   "never by changing the machine's time",
   "write it into the run's output",
   "changing the double's answer leaves the check green",
   "on the `manual-pass` page",
   "which side is real, substituted or absent",
   "checked only on a mock"
  ],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "recorded_from_real|person_word|project_base"]
 },
 "factory/craft/automate.md": {
  "present": [
   "### mocks",
   "decided as the `test-doubles` page says",
   "the mock base beside the place tests go",
   "a proposal for a project with no test base"
  ],
  "gone": [
   "- Use the project's own mock base when it keeps one",
   "When the story needs a mock and none exists",
   "mock answer sources",
   "never gets success",
   "checked only on a mock",
   "A mock with sources:"
  ]
 },
 "factory/craft/test-code.md": {
  "present": [
   "given its answers and named in the result as the `test-doubles` page says",
   "the order in which a double is chosen is on the `test-doubles` page",
   "how a clock or a seed is controlled is on the `test-doubles` page",
   "an assert on the mock",
   "on a mock, the mock's answer changed must turn it red",
   "assert a call when the call is the requirement"
  ],
  "gone": [
   "- Mocks (the project's own mock base first;",
   "before a stub or mock",
   "an unknown request never gets success",
   "real, substituted or absent"
  ]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"test-doubles\",\n      \"file\": \"factory/craft/test-doubles.md\",",
   "\"title\": \"Test doubles: the real side first, a sourced double where it cannot serve, the substituted side named\"",
   "\"each substituted side gives the reason the real side could not serve and the kind of double; a side the story leans on keeps a check without the double or is said unchecked\"",
   "\"every answer a double gives names its source; a recording carries its date and no secret or personal data\"",
   "\"each substituted side names a mock under a base and a source\""
  ]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": ["- test-doubles (w-518pkp): no digest row; the mock rules of `automate` and `test-code` (a7) moved to one page"]
 },
 "global_counts": {
  "mock answer sources": {"test-doubles.md": 1, "others": 0},
  "never gets success": {"test-doubles.md": 1, "others": 0},
  "real, substituted or absent": {"test-doubles.md": ">=1", "others": 0},
  "checked only on a mock": {"test-doubles.md": ">=1", "others": 0},
  "before a stub or mock": {"others": 0},
  "mocks folder": {"test-doubles.md": ">=1", "others": 0}
 }
}
```

Key notes: the `actions` row and `read_when` (A2) are not keyed here: their presence depends on F1; under F1 (a) N3 adds `"\"text\": \"make stubs, mocks or a simulation of an external service\""` to the craft-pages `present` list before the run, and t-10139PKP's K7 (when built) checks the ids. Global counts hold only if F5's manual-pass pair keeps "checked only on a mock" out of manual-pass (today it has none: grep, 0).

## Readers (the Lead's list answered, then the blind spots)

- craft-pages.yaml -> forge/mechanisms.json: its `cost` counts change (d2, F6); `size_ratchet.py` reads only that the six keys are present -- unchanged. forge/tests/test_carry.py: a fixture `pages: []`, reads no field -- unchanged. Unbuilt `pages_check.py` (page <-> row both ways: N1 lands both), `context.py` and the agent-led brief (the pointer, by `read_when`): change in their cards when built.
- automate.md, test-code.md (Grep `automate\.md|test-code\.md|checked only on a mock|mock base`, -i, outside forge/specs, logs, owner-words, worklist: 60 hits in 35 files; outside forge/archive and measure/runs: factory/craft automate 2, test-code 1, check-selection 1, manual-pass 1, craft-pages.yaml 2): craft-pages rows -- titles and automate's criterion unchanged; check-selection's plan form "Where tests go: ... the mock base proposed" -- unchanged, a1 keeps the plan naming it; manual-pass's mock line -- F5. forge/archive (history) and measure/runs (a record of a hand walk) -- unchanged.
- part2b -> forge/refs.json (names the file only): unchanged.
- mechanisms.json -> forge/tools/size_ratchet.py (`ROWS`, six keys): unchanged shape.
- test-doubles.md (new): Grep `test-doubles|test-design`, -i, the same exclusions plus forge/archive and measure/runs: 13 hits in 7 files, all `test-design` (positive control); `test-doubles` alone: 0 in READER_ROOTS less RECORDS (hits only in forge/specs, logs, owner-words). Future readers: automate and test-code (B), the pointer by `read_when`, `pages_check.py`, the critics whose sets hold it (F3).
- Blind spots (critic.md readers line): transitive -- pages linking automate's mocks (check-selection plan form) answered above; manual-pass links `red-analysis`, not automate. Built path or name -- Glob `factory/tools/**`: 0 files, no built code reads a page. Pinned value -- "checked only on a mock" pinned in part4-2 (A7, C3-5 facts: the report word, kept by the page) and in records (recon, the craft-practice edits spec: history); "own mock base first" and "Use the real collaborator or a fake": records only (Grep over forge/specs: 8 hits in 6 files). Short stem -- `mock` is a common word: searched as whole phrases. Prose out of scope -- forge/specs drafts, reviews, recon: history. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (questions to the Lead, each with a recommendation; the draft follows each recommendation)

- F1 landing order with t-10139PKP (K3). (a) this spec lands after t-10139PKP's N1 data: the row carries `read_when`, N1 adds the row-25 action; the moved rules stay reachable through the pointer [recommended: before the pointer, sets load pages whole and test-doubles is in none, so B would take the mock rules out of the `plan` and `tests` context]; (b) this spec first, in today's row shape: t-10139PKP's E `"pages": 15` and its per-page `read_when` list are amended to 16+ rows, and B waits for F3 (b). Note for the Lead: t-10139PKP's E `json` pins 15 rows, so any page spec landing first turns it red.
- F2 which actions read the page (K2). (a) rows 25, 14 and 8: row 8's text names "where mocks go", whose rule now lives here [recommended: a path a role needs is given to it]; (b) rows 25 and 14, as the plan index says; automate's pointer (a1) leads on, one level deep.
- F3 which sets judge the page (K8; set design is t-10139PKP's, so the Lead routes it). (a) `plan` and `tests` hold test-doubles, as they hold automate and test-code; edit part3 C3-2: OLD `| requirements, check-selection, test-design, levels, automate, regression, questions-to-person, stand |` NEW `| requirements, check-selection, test-design, levels, automate, test-doubles, regression, questions-to-person, stand |`; OLD `| test-case, test-design, test-code, manual-pass, exploration, red-analysis, automate, questions-to-person, stand |` NEW `| test-case, test-design, test-code, manual-pass, exploration, red-analysis, automate, test-doubles, questions-to-person, stand |`; executor: t-10139PKP's N2 (it owns part3) or a node the Lead adds to this spec [recommended: the tests critic judges G4.C and these criteria; the test-design spec put its page in its sets the same way]; (b) no set: the four criteria stay unjudged until a later set pass.
- F4 the `api-and-contract` link (K7). (a) keep the link; ORDER: lands with or after that page (t-10147PKP) [recommended: one home for contract checks]; (b) no link: the drift bullet ends at "never a red product check", a second edit later.
- F5 manual-pass's mock line (K1; writer t-10146PKP, one writer per page). (a) the Lead hands that writer the pair: OLD `- The pass uses the same mocks as the tests: the project's own mock base, never a mock outside it; say which sides were real and which substituted; a result seen only on a mock is said so and never stands for the real side.` NEW `` - A side the pass substitutes comes from the same mock base as the tests and is named in the pass, as the `test-doubles` page says. `` [recommended: fix the class in the same wave]; (b) it stays: the base rule and the "real side" rule keep a second home.
- F6 mechanisms.json `cost` (K9). (a) N1 re-measures and updates the counts (d2); a merge with another page spec re-measures [recommended: a stale number in our reach is fixed by the card]; (b) one refresh by the Lead after the page wave (a finding for the work list).

## Small choices closed

- S1 Page order: choose, the mock system, sources, honesty, failures, time, over-substitution, manual use, reporting (recon C outline; kinds folded into "choose").
- S2 automate's mock example moves to the page (a2) and grows into the Examples; the parking-permit portal kept as automate's and levels' product.
- S3 The row-25 action id: English kebab words by t-10139PKP S1, chosen by N1's builder and named in its report (no design weight).
- S4 Row inserted after `test-code`; H1 equals the title.
- S5 Clock kinds, seed logging, fault catalogue and the adapter rule are new text (recon B "not on our pages yet"); the test-code clock rule keeps the expected value (t3 links).
- S6 Vendor names dropped from the page (WireMock, Hoverfly, Pact, Testcontainers, MSW, Toxiproxy, Charles): only kinds of tool, as examples.
- S7 automate's title and criterion unchanged: the plan still names side, double and base (a1).

## Sizes (estimate, not verified: no shell; `wc -c` before and after)

automate 8253 -> about 7.3 KB; test-code 17845 -> about 17.5 KB; test-doubles 0 -> about 11.5 KB; craft-pages.yaml 15059 -> about 15.9 KB. This draft: about 33 KB (`wc -c forge/specs/20261211-test-doubles-page-spec.md`).

similar: manual-pass's mock line restates the base and real-side rules (F5); check-selection's "the defect must not be mocked away" (Seed the defect) is a plan check, not a second home -- unchanged; red-analysis lists the clock among what a run does not control -- a cause, not a control rule, unchanged.
friction: the read-when field is in flight (t-10139PKP), so the row's shape and the action ids hang on landing order (F1); t-10139PKP's E pins 15 rows, which every new page breaks.

## Reading trail

Read whole: the brief; recon t-10143PKP; the plan v5; the model spec (test-design); factory/craft automate, test-code, levels, manual-pass; craft-pages.yaml; factory/RULES.md; part2b C2-1; t-10139PKP sections 1, 2, A, E, Readers, Forks; frame Variety walk; td-1/witness.py; mechanisms.json craft-pages row. Grep: `^## ` over stand.md (4 headings); owner-words W-517PKP, W-518PKP (words read); `mock|stub|fake|double|substitut|simulat|clock|seed` over factory/craft less the two pages (manual-pass 23, check-selection 81 and 108, red-analysis 64, report 59); `mock` over factory less craft (craft-pages 2); `mock` over both recon digests (0; control: the same Grep shape hit factory/craft); `mock_answer|mock base` over spec parts (part3 C3-1 vocabulary, part4 axis 3, part4-2 A7); `test-doubles|test-design` (control above); `craft-pages` outside records (4 files); READER_ROOTS and RECORDS in dispatch.py; critic.md readers lines; size_ratchet `ROWS`; part3 `plan` and `tests` set rows (one hit each). Every OLD, span start and remove-line start: Grep with escapes, one hit each (automate 3 lines, test-code 3). Not run: `wc -c` (no shell).
