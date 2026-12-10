# OB-1a: the old onboarding start set against C4-12's topic rows (L-171JGZ, W-304)

Read by the Architect, 10.12.2026. Old carrier: the old forge repository Forge-for-QAFactory (frozen), `plans/project-knowledge-plan.md`, section 3 "Стартовый набор онбординга" (six start items) and 3.1. Today: spec part3b, card C4-12, the rows of `onboarding-topics.yaml`.

| old item | old form | today's home | verdict |
|---|---|---|---|
| 1 app and test repositories, where tests and cases live, the test run command, branch and commit conventions | one packet "found -- right?", one answer | topics `test_places`, `commands`, `results`, `rules`; the ASK preamble "what the factory decided by itself" lists what was found | carried differently: shown, not asked to confirm; she corrects in her answer |
| 2 may the factory write into the application repository | question at onboarding | not a topic: `repositories` is set by G3.P, a found place under a product root goes to the default place until her yes (A2) | carried differently: asked at first need |
| 3 where tickets are read and tracker access, probed at once | question | topic `sources` (ticket route), `results` (tracker) | carried |
| 4 what the factory may write outward: bugs, comments, MR | question at onboarding | not a topic: the stop before an MR and any outward write (BOOT, where the person stands) | carried differently: asked at the first outward write |
| 5 where requirements live besides the ticket | question | topic `sources`, the same words | carried |
| 6 describe the product and its riskiest areas | one optional question | topic `risk` asks the areas; "describe the product" is not asked | half carried: the product description comes from the sources and the stage-2 look |
| 3.1 stands accumulate story by story | not asked at onboarding | topic `stand`, `ask: never` | carried |
| 3.1 roster of users and roles accumulates | not asked at onboarding | topic `users`, `ask: never` | carried |

Conclusion: no start item is lost. Items 2 and 4 moved from onboarding to first need, which follows BOOT provision 6 (at most ten main things, the rest once when first needed) and the stops the owner fixed; the "describe the product" half of item 6 is dropped as a question. No change to C4-12 is proposed.

Trail: the old plan's section 3 and 3.1 read whole (its lines under the heading "## 3. Стартовый набор онбординга"); C4-12 Delivers and the topics table read whole in part3b.
