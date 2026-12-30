# What to take into finishing the story flow, by the repeated thin pass (26.12.2026)

Asked by the owner's word W-832CWD. By the Architect's session ca8be048; ruled in D-139CWD, until the owner's word. Rests on: `measure/runs/20261225-story-thin-2/README.md` (the pass), `forge/specs/reviews/20261226-thin-pass-2-judging.md` (the judging), `forge/specs/recon/20261226-thin-pass-2-lost-roots.md` (where the roots were lost), the four files `forge/specs/20261224-story-flow-part-{S1,S2,P,C,D}-later.md` (the later nodes), part D section 6 "What the result decides". Four runs are a direction, not a proof.

## 1. What the pass says

1. **Quality: the story is about level with a free request made through the factory, not better.** Confirmed roots 4 and 4 against 7 and 6; with the judge's calls 1 and 6 read the other way, 4 and 4 against 4 and 5. Requirements named right 19 and 21 against 23 and 22. The story is ahead only in false bugs (0 against 1 in one request). Against the free agent it is ahead on requirements, roots and red tests.
2. **Price: 6.08 and 7.35 times the free agent; the request 3.51 and 4.53 times.** A story is a row of subagent conversations, and each conversation has a floor that does not depend on how much it checks:

| run | tests conversations | checks in the plan | price of `tests`, times thin-story-1 | per conversation, times thin-story-1 |
|---|---|---|---|---|
| thin-story-1 | 2 | 16 | 1 | 1 |
| thin-story-2 | 2 | 27 | 0.89 | 0.89 |
| pass2-story-1 | 1 | 58 | 1.06 | 2.1 |
| pass2-story-2 | 2 | 57 | 1.6 | 1.6 |

   (carriers: `cost.txt` of both passes; `tools/stage_context.py` and `tools/record_rows.py` of the repeated pass.) Fifty-eight checks cost one conversation 2.1 times what eight cost one; the same fifty-seven in two conversations cost 1.6 times what fifty-eight cost in one. Inside a conversation each of 70 to 150 model calls reads the whole kept context again (the context growing from [private] to [private] tokens); the record rows are a small part of the output (`tools/stage_output.py`: 14K to 19K characters of 123K to 175K). So the cost falls with the number of conversations, not with a smaller group. My first reading, "smaller groups in fresh contexts", was wrong by these numbers.
3. **Repeatability fails before any test runs.** Of ten losses of a table bug, eight are at `sources`, `product` or `plan`: the requirement or the check was never written, or the product look called the behaviour expected. The craft already names these classes (`craft/test-design.md`: a session that ends in the middle, two tabs, a retry, a double submit; `craft/concurrency.md`), and the stage `sources` is handed that page. So the loss is not a missing line of craft: the same page gave two different sets of norms.
4. **What the request has and the story's early stages do not:** the request's plan and work are handed the page `deep-look` (`factory/data/free-stages.yaml`, `test_page`); the story's stage `product` is handed `stand`, `test-data`, `exploration`, `questions-to-person` (`factory/data/stages.yaml` of w/story-flow). Both requests found card 25 (two orders at once) and card 9; no story found card 25.

## 2. The order part D gives

Row 9 failed: no critic, stop or second return is built before a cost node. Rows 2, 6 and the Q44 bar failed: the part that owns the failed row gets a node first. So: cost, then what loses bugs before the plan, then a third pass; only then anything else.

## 3. Verdict per node and card

**Take, before release 2.0.0, in this order**

| what | card | size | why, from the pass |
|---|---|---|---|
| A1. The cost node: fewer, fuller conversations. One `tests` conversation per stand (not per group); `sources`, `product` and `plan` led by one performer in one conversation (this second half needs the owner's word: part D section 6) | new card, feature story-lead | data in `stages.yaml` and the leader's table; a designer sizes it | point 2 above. Estimate, not verified: story 2 falls most, by the first half; each story a little by the second; about 6 to 6.5 times the free agent after both, still over five |
| A2. The deep look in the stage `product` (S1-10) | L-359JGZ | about 40 lines | point 4 above; it is the one page the cheaper and no worse road has |
| A3. Texts the pass showed wrong, no code: a question is asked at the stage that met it, not kept for the report's list (F4); the report says no requirement or check number and no word of the factory (F5); a red whose cause cannot be established is put to the person as bug or not (card 18 of story 2) | new card, feature story-docs | data | F4, F5 of the pass README; the scout's row for card 18 |
| A4. The third pass on MyBooks: two stories against the two requests of this pass, kept | L-646CWD | a measuring run | acceptance of A1 to A3 |
| A5. The choice "story or free request" and the flow's skill (S1-11) | L-495LOQ | about 40 lines | not from the pass: without it a released story starts only by a command's flag. Built after A4 passes |
| A6. The Testing tab knows a story (D-5) | L-325JGZ, its part | about 15 lines | not from the pass: a story's result is not shown on the dashboard today. With A5 |
| A7. The stops at the understanding and at the test plan, with their documents (N10, D-6; N12 with them) | L-336JGZ, L-327JGZ, L-325JGZ, L-357JGZ | about 205 lines | the frame's own promise (BOOT, where the person stands), and the only place a person can add a norm the story did not write: eight of ten losses are there. Cannot be measured by a comparison run, where no stop is asked. After A4 passes on price, as part D orders |

**After release 2.0.0, each only on a measured case**

| what | card | why not now |
|---|---|---|
| The critic, its rounds and probe (N8, N9, D-7, P5, the critic lines of C) | L-335JGZ | [private] USD a read on a story that is over the ceiling; S2's own note: the critics alone take near half of it. First candidate if the third pass still loses norms before the plan: the plan's critic alone, kept by what it catches |
| Limits, reasons, the other gate predicates (N5, N6) | L-278JGZ, L-335JGZ | no exit of this pass went wrong for want of them |
| Second return and `without`, a late requirement, back from the report (N7, N11, N13) | L-335JGZ, L-329JGZ | no case in two passes; the late-answer door carried every late answer |
| Proof predicates P.1 to P.4 | L-337JGZ, L-345JGZ, L-358JGZ | the judge found no number that disagrees and no pass on a stale build |
| C3 to C8: sources of expectations, the change under test, doubles, what the agents changed, a test changed after a red | L-328JGZ, L-331JGZ, L-330JGZ, L-324JGZ, L-351JGZ | 0 false bugs in four story runs; MyBooks has no double; no case |
| Lasting knowledge, two performers per group, ready cases, who did the step (S1-7, S1-8, S1-9, S1-12) | L-334JGZ, L-419PKP, L-10 | S1-8 adds a conversation per group, which point 2 says is the dear thing; the others have no case. S1-12 is taken earlier only if the cost node's design uses it |
| The main comparison on a second project (D-9) | L-646CWD, its second half | waits for the launcher on ao3-wrapper (L-642CWD) and for MyBooks to pass |

**Not part of finishing the story flow (stay ideas, after 2.0.0)**

| what | card | why |
|---|---|---|
| Deferred observations raised in the next story | L-361JGZ | not in the one-road design; a late answer is already kept as project knowledge |
| Partial delivery to several destinations | L-368JGZ | delivery outward stays behind the owner's word (frame plan F8) |
| The skill that collects remarks on the factory from projects | L-379JGZ | not a story node |

The owner's own: L-471LOQ (harder hidden gaps in requirements) stays hers; the pass says the requirements row is where a story should win and does not yet.

## 4. Sizes

Taken: about 300 lines of code and two data changes (A2, A5, A6, A7; A1 sized by its designer). Left for a measured case: about 480 lines of S2, 125 of S1, 85 of P, the predicates of C and 15 of D (the parts' own estimates).

## 5. What is the owner's

1. May `sources`, `product` and `plan` be led by one performer in one conversation (A1, second half)? It goes against "each stage has a fresh context" (BOOT, provision 1). Recommended: yes, as an experiment in the third pass, kept only if the roots do not fall.
2. If the third pass is still over five times the free agent, the next lever is what a story's `tests` stage owes: it writes 72 to 75 tests where a request writes 17 to 22 and the free agent 13. That question comes to her with the third pass's numbers, not before.
3. Pull request 155 is not merged on a NOT PASS; the branch takes main in meanwhile.
