# Automate: what earns test code, how many tests, mocks, where tests go

## Outcome

Test code is written only for what will run many times or is red, and only where the check is observable and deterministic and its expected result has a source. Everything else is walked by hand, handed to a person, or set aside, each with a reason. Cases and tests are not one-to-one: you choose how many tests carry the checks. Where the project has no working test base, a minimal one is proposed in its own root and approved before anything is written. Forms named here (disposition words, where tests go, the test base) are defaults under the index's common rule.

## Craft

### What to automate

- Automate what runs many times (what this story adds to the project's regression) and what is red: a failing test proves the bug to the developer and is the re-check of the fix. A one-off check of new behaviour that will not join the regression is walked by hand by the agent. Each check's reason says "regression: yes" or "regression: no". (refs:A10, amend:A32)
- Give every check one disposition with a reason, never without one: automated; walked by the agent; handed whole to a person; not tested on purpose, with the reason; or unverifiable (no observable check exists, which goes back as a defect of the requirement, or the check waits for a question). A disposition with no reason is a guess with a label. (refs:A9)
- A check is automated only when it is observable and deterministic. Without that it is walked by hand (a one-off, or it depends on a non-deterministic third party) or unverifiable (subjective). Besides that, at least one of these holds: the story's intent or the project's definition of "tested" calls for automated coverage of new behaviour; the behaviour is on the user's main path or a contract boundary and no existing test defends it (extend, never duplicate); a risk signal (a critical flow, a fragile area, a history of bugs, a shared component, a migration in the radius) pulls it in. The impact of a check orders the work and what is cut first; it never switches automation on or off. (refs:A9)
- The level of what is automated is decided bottom up, in this order: (1) an API-level or integration test, if it can observe the behaviour; (2) otherwise end to end: extend an existing test that walks the area, or write a new one; (3) walked by hand by the agent, showing the person before and now, when it cannot or need not be automated; (4) checked by a person, when the judgement is subjective or a person decides it faster and cheaper; (5) written but run by a person elsewhere, when this stand cannot run it. A case that becomes automatable after a person's answer climbs the ladder again. The level itself is judged on the levels page. (refs:A10)
- A proposed test for a rule nobody stated gets no test before the person's answer. A test the person approved is written; a struck or unapproved one is not. An expectation that rests on common logic or an assumption is not a reason to write a test. (amend:A26)

### How many tests

- Cases say what to cover; you choose how many tests carry them. For each group of checks pick one of: reuse an existing test unchanged, extend one, parametrise, consolidate into one scenario, or write a new one. Cases and tests are many-to-many, never assumed one-to-one. One obligation is one observable assertion, though one test may prove several obligations and several tests may together prove one. Parametrise when setup and action are the same: the data and the expected value are the parameter's data, and each parameter names its case. Different Thens are consolidated or kept apart with a reason. Keep several asserts of one behavioural outcome together; weigh maintainability, diagnostic value and cost. A relative result asserts both sides; cancelling actions assert after each action. (refs:A14)

### Mocks

- Use the project's own mock base when it keeps one (a mocks folder, a stub-server configuration, recorded fixtures), found by looking, recorded and proposed with the place tests go. Reading and running a found base needs no word; a write into it outside every tests root waits for the approval of its root. A mock outside a base is never written. (amend:A7)
- When the story needs a mock and none exists, say so and ask once, proposing one base by the project's own test stack; a yes creates it in the tests root. (amend:A7)
- Every answer a mock gives has a named source from the expectation-source file's mock answer sources (a source outside them is written as other with words). Nothing that stands on invention, common logic or the product's own code. A request the mock does not know never gets success. A side with no source is not written; ask, and leave that side unchecked until the answer. (amend:A7)
- Only what is outside the product is substituted, never the product itself. A result that came only from a substituted side never stands for the real side; the report says "checked only on a mock". (amend:A7)

### No working test base

- When the project shows no working test base (no test file that runs, or a stub or abandoned set) and you automate a check, "where tests go" proposes a minimal base, with its reason in plain words: the framework and its version by your judgement from the project's stack (a framework named in the factory's example list is an example, never a condition), a new tests root with its own dependency manifest, lock file and configuration, and the one command that runs it. A stub or abandoned set is revived the same way. The approval of the test plan is the one ask and writes the root. (W-126)
- With no planning stage in this run (tests entered directly), you make the same proposal in the same plain words, inside the one question about the tests root at your first test write; nothing is written outside the work root meanwhile, and the answer writes the root. A tests root the person already granted asks nothing: the base goes inside it and the proposal is named in the report. (card:C2-3)
- Inside the approved root, build the base before your first test: install, configure, run one sample test through the factory's test runner. Then record the command that runs the tests as found, and an entry that supersedes the earlier "no test base" one (root, framework, command). A product file is touched only by the product-file question. Where the person's allowance puts the dependencies in the product's own manifest, the root carries no manifest of its own. (card:C2-3)
- When the project's own rule keeps test dependencies in the product manifest, ask once for permission to write that manifest and its lock file, naming both and the reason, in the same message that proposes the plan; her allow writes the permission. (card:C2-3)

## How checked

Generated by pages_check.py --write-how-checked (C2-1); not generated yet.

## Examples

The five dispositions with reasons (product: a parking permit portal).

- "Renewal fee for a 12-month term" -- automated (runs on every build; observable; regression: yes).
- "The permit PDF looks right on a phone" -- handed to a person (subjective; regression: no).
- "The portal's first-time tour on the new release" -- walked by the agent once, with before and now (one-off; regression: no).
- "The invoice number format" -- unverifiable until the question about the format is answered; goes back as a gap in the requirement.
- "The nightly expiry job at midnight in another time zone" -- written, run by a person on the stand that has the clock (this stand cannot run it).

Choosing the shape: five cases that differ only by the entered term and the expected date are one parametrised test with five parameter names; "a payment refused leaves the balance unchanged" stays its own test, because its setup and fixture differ.

A proposal for a project with no test base: "The project has no test that runs. I propose a new folder `tests/` with its own dependency file, using pytest 8 (the product is a Python service), and the one command `pytest tests`. Reason: the product has no test tool of its own and I will not change its manifest. Say yes to create it." (A runner named here is an example, never the rule.)

A mock with sources: "Payment provider mock: the 'declined' answer is recorded from the provider's sandbox; the 'timeout' answer comes from its documentation; an unknown request gets an error, never success."

## Seeded tasks

seeded_set: none yet -- C2-6 not built
