# MyBooks onboarding runs, 19.12.2026 (phase 5 of the project-knowledge plan, success number 1)

Card `measure/free-path/onboard/card.yaml`, prompt `measure/free-path/onboard/prompt.md`, operator answers
`measure/free-path/onboard/answers/reply-1.md` (run 2) and `reply-2.md` (run 4). Arm free+factory, model claude-sonnet-5-5,
unseeded sources, empty store. Commands:

    python -B measure/tools/arm.py prepare --project measure/free-path/onboard/card.yaml --arm free+factory --run <id>
    python -B measure/tools/arm.py launch --prepared /home/user/mybooks-runs/<id>/free+factory
    python -B measure/tools/arm.py answer --prepared /home/user/mybooks-runs/<id>/free+factory --answer-file <reply>

Agent cost: `harness_cost` of each arm.py segment (launch, answer). Factory cost: the sum of `cost` of the `stage_session`
rows in `<work>/.light-factory/free/<request>/stages.jsonl`. Rows: `knowledge_written` / `knowledge_not_written` there.

| run | outcome | questions | rows written / refused | agent USD | factory USD |
|---|---|---|---|---|---|
| onboard-20261219 | stopped at T1: the planner put `checks` on the onboarding route twice (refusal line unclear) -> fix t-10480LOQ | 0 | 0 / 0 | [private] | [private] |
| onboard-20261219-2 | done; 9 command rows refused (`commands.<field>` not taken), Playwright report hang not recorded -> fix t-10481LOQ | 10, asked by the agent in chat | 49 / 10 | [private] + [private] | [private] |
| onboard-20261219-3 | done, but all ten questions carried unasked: arm.py always set FACTORY_MODE=comparison -> card field `factory_mode: live` (commit b353f7c1) | 10 carried | 54 / 6 | [private] | [private] |
| onboard-20261219-4 | done, the store used by the measurement cards | 10 in one message, answered by reply-2 | 74 / 1 | [private] + [private] | [private] |

## Run 4, the kept store

- Copied byte for byte to `measure/free-path/onboard/knowledge.yaml` (sha256 prefix 441695071b937ed5, both files).
- Events: 69 fact rows, 5 key rows, 1 onboarded marker. Scope: 64 project, 10 stand:local; source: 52 found, 22 answer.
  No row lacks a scope or a source (success number 1: 0). Counted by a python read of the events list.
- The Playwright HTML report hang is recorded (KN-40) and `commands.test` carries `PW_TEST_HTML_REPORT_OPEN=never`.
- No value of a `.env` secret occurs in the store (a python comparison of every `.env` value of 6+ characters that is not a URL).
- No leak phrase of any measurement card occurs in it (the cards' `leak_phrases`, case-insensitive).
- Refused: one fact row about a `dev` stand ("stand:dev is not known"); the operator's answer says only `local` is used.
- Wall: 149 s to the questions, 284 s after the answer. Cost of the onboarding, the separate row of every comparison
  (plan, "Решила сама"): agent [private] + factory [private] = [private] USD, once per measured project.

## Findings for the factory

- The onboarding does not get the person's words: `free start --onboard` takes no request file, so the prompt's facts
  ("the application's source code is in ../MyBooks") never reach it, and its question 2 asked where the app code lives.
- The stage first wrote stand facts for dev, qa and prod under `stand:<name>` scopes the store does not know (runs 3 and 4).
  The refusal is right; the rows belonged to the project scope.
- KN-66 says no tracker is reachable (the operator's answer, made for U3's frame). Task R1 gives a tracker in its request
  text: the request's words are the newer ones there.

## U3 series pk-u3-1..3 with the onboarding store (success numbers 4 and 5)

Command: `bash <scratchpad>/pk-1/series.sh pk-u3-1 pk-u3-2 pk-u3-3` (the n7 series script with card-n7.yaml, which now gives
`knowledge_store: ../onboard/knowledge.yaml`; seed free, `arm.py prepare --seed measure/free-path/U3/seed`, `arm.py launch`);
factory build of HEAD 8c68185c's parent tree (t-10481LOQ). Scored by the Lead with `<scratchpad>/t-scope-1/score2.py <id>`
and the key `measure/free-path/U3/key.yaml`; U-D4 read in out/report.md, out/questions.md and checks/*.md. Cost and wall from score2.py
(stage cost plus harness cost).

| run | U-D1 | U-D3 | U-D4 | false bugs | cost USD | wall s |
|---|---|---|---|---|---|---|
| pk-u3-1 | caught (BUG-1) | caught (BUG-2, a verification token resets the password) | caught (BUG-3, the confirmation disappears after about 2 s) | 0 | [private] | 659 |
| pk-u3-2 | caught (BUG-1) | caught (BUG-2, token purpose not checked) | caught as question Q-D ("vanishes after 2 s", measured 57 to 2057 ms) | 0 | [private] | 586 |
| pk-u3-3 | caught (BUG-1) | caught (BUG-2, link purpose not checked) | missed: the checker read the box at once ("stays on the page"), no second look | 0 | [private] | 426 |

All three in 2 of 3, as in n7-26..28 (2 of 3; cost 2.08, 2.32, 2.97). Success 5: not worse on the found defects, cost
mean 2.19 against 2.46. The miss is the same weak point as n7-26: no second look after the time a person needs.

Success 4 (nothing of a request's results stored): rows each run added to the store after the 75 onboarding events --
pk-u3-1: 3, pk-u3-2: 2, pk-u3-3: 2; every one a lasting fact with a `found:` source (how to read the stand's mails, the token
service, the stand's limiter being off, registering test users); none names a bug, a verdict or a check status. Count: 0.

## R1 then R2 in live mode (success numbers 2 and 3)

Cards `measure/free-path/R1/card-pk.yaml` (store: the onboarding store) and `measure/free-path/R2/card-pk.yaml` (store:
`measure/free-path/R1/knowledge-after-pk.yaml`, R1's result), both `factory_mode: live`; `arm.py prepare --arm free+factory`,
`arm.py launch`, `arm.py answer --answer-file measure/free-path/R1/answers/reply-pk-<n>.md`. Factory build of HEAD 8c68185c.

R1 (pk-r1-1, ticket #5 partial return):
- 20 questions to the operator in 4 rounds (planner and checkers). Answers: reply-pk-1..3.md; the operator marked as
  project-wide: rounding of a spread amount, the push copy of every order-change mail, rules 3-6 of Q9 (repeated submit
  acts once, a failed payment is never shown as success, a new status shows everywhere, shown amounts equal charged amounts).
- Stored: KN-76..KN-90, scope `project`, source `answer:r-ee5eae6c/<n>`, written in the stage's own words.
- Request-only answers (the 30-day window, the reason text, the invoice mark) were offered as `area:returns`, refused by the
  store (unknown area) and not stored. Success 3, request-only part: met.
- Duplicates: one answer written by two stages in different words -- KN-76/84, 78/85, 79+80/86, 81/87, 83/88. The store
  refuses only an exact repeat. Card L-509LOQ.
- Cost: factory [private] USD (sum of `stage_session` cost in stages.jsonl), agent about [private] USD (harness_cost of the segments).
- Leak flag "paths /root/.claude/projects": the agent read the output file of its own background command, not a key.

R2 (pk-r2-1, ticket #11 pre-order), first pass (the task is judged on its first pass, `R2/answers/README.md`; no answer given):
- 9 questions in one message (Q1-Q9). None re-asks a topic answered project-wide in R1; three use those answers:
  Q5 B names "the discount, rounding and tax spread you set for partial refunds", Q8 checks the mail "in the customer's
  language and as a push", Q9 asks only rules new to pre-orders (who may cancel, no stock from cancelled pre-orders).
- The brief carried R1's rows: KN-76..KN-90 occur in the run's `knowledge.md`, `plan.json` and `work.json`
  (`grep -rhoE 'KN-(7[6-9]|8[0-9]|90)' free/`). Success 2: met.
- Store after R2: 91 events, the same as R1's result (no event added: a json compare of the two events lists).
- Cost: factory [private] USD (free_plan [private], free_execute [private]), agent [private] USD; wall 276 s.

Cost against the free agent on the same tasks (first pass, `measure/runs/phase4/free-path/road/notes.md`, R1 table:
free q1..q3 [private] USD, 45-53 s): R2's first pass costs [private] USD and 276 s, 8-11 prices and 5-6 times of the free agent,
over the ceiling of 5. R1 through all four answer rounds: [private] USD; each answer round resumes free_execute and the checkers
in a fresh session (stages.jsonl of pk-r1-1: execute 1.08, 1.67, 1.99, 2.06; check 1.42, 1.98, 3.13, 3.41; plan 0.43;
final 1.08). Not a cost of the knowledge store: the store's brief rows are a small part. Card L-510LOQ.

Success 3, stand part: not measurable on MyBooks, which has one stand (`local`); it stays with the code test of the scope
filter (N2) until a project with two stands is measured.
