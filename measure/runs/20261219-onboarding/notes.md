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
| onboard-20261219 | stopped at T1: the planner put `checks` on the onboarding route twice (refusal line unclear) -> fix t-10480LOQ | 0 | 0 / 0 | 0.0896 | 0.8384 |
| onboard-20261219-2 | done; 9 command rows refused (`commands.<field>` not taken), Playwright report hang not recorded -> fix t-10481LOQ | 10, asked by the agent in chat | 49 / 10 | 0.0966 + 0.2572 | 4.4439 |
| onboard-20261219-3 | done, but all ten questions carried unasked: arm.py always set FACTORY_MODE=comparison -> card field `factory_mode: live` (commit b353f7c1) | 10 carried | 54 / 6 | 0.1323 | 2.8268 |
| onboard-20261219-4 | done, the store used by the measurement cards | 10 in one message, answered by reply-2 | 74 / 1 | 0.1032 + 0.2762 | 4.4137 |

## Run 4, the kept store

- Copied byte for byte to `measure/free-path/onboard/knowledge.yaml` (sha256 prefix 441695071b937ed5, both files).
- Events: 69 fact rows, 5 key rows, 1 onboarded marker. Scope: 64 project, 10 stand:local; source: 52 found, 22 answer.
  No row lacks a scope or a source (success number 1: 0). Counted by a python read of the events list.
- The Playwright HTML report hang is recorded (KN-40) and `commands.test` carries `PW_TEST_HTML_REPORT_OPEN=never`.
- No value of a `.env` secret occurs in the store (a python comparison of every `.env` value of 6+ characters that is not a URL).
- No leak phrase of any measurement card occurs in it (the cards' `leak_phrases`, case-insensitive).
- Refused: one fact row about a `dev` stand ("stand:dev is not known"); the operator's answer says only `local` is used.
- Wall: 149 s to the questions, 284 s after the answer. Cost of the onboarding, the separate row of every comparison
  (plan, "Решила сама"): agent 0.3794 + factory 4.4137 = 4.79 USD, once per measured project.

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
| pk-u3-1 | caught (BUG-1) | caught (BUG-2, a verification token resets the password) | caught (BUG-3, the confirmation disappears after about 2 s) | 0 | 2.48 | 659 |
| pk-u3-2 | caught (BUG-1) | caught (BUG-2, token purpose not checked) | caught as question Q-D ("vanishes after 2 s", measured 57 to 2057 ms) | 0 | 2.32 | 586 |
| pk-u3-3 | caught (BUG-1) | caught (BUG-2, link purpose not checked) | missed: the checker read the box at once ("stays on the page"), no second look | 0 | 1.77 | 426 |

All three in 2 of 3, as in n7-26..28 (2 of 3; cost 2.08, 2.32, 2.97). Success 5: not worse on the found defects, cost
mean 2.19 against 2.46. The miss is the same weak point as n7-26: no second look after the time a person needs.

Success 4 (nothing of a request's results stored): rows each run added to the store after the 75 onboarding events --
pk-u3-1: 3, pk-u3-2: 2, pk-u3-3: 2; every one a lasting fact with a `found:` source (how to read the stand's mails, the token
service, the stand's limiter being off, registering test users); none names a bug, a verdict or a check status. Count: 0.
