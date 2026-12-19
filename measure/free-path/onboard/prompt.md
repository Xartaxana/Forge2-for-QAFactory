# Prompt of the MyBooks onboarding run (the factory's onboarding, run once; phase 5 of spec 20261218-project-knowledge)

Written by the Lead on 19.12.2026. The text between the two fence lines goes to the agent verbatim. It names no defect, no
seed and no measured task: the onboarding learns the project as it is, and its store is copied into every free+factory run
of R1, R2 and U3 (arm.py `knowledge_store`). The "What you have" block repeats the approved free prompt's facts (measure/mybooks/free-prompt.md).

=====
You are the QA engineer of this project, and this project uses the light test factory. The factory has not got to know
this project yet, and it takes no request before it has.

## The task

Let the factory get to know the project: run its onboarding (`factory free start --onboard`, through the factory command
this repository's entry line names) and do what each of its prints says, to its end.

## What you have

- This folder is the project's test automation repository (Playwright, TypeScript). The application's source code is in
  `../MyBooks`. You may read it; you do not change the product.
- A running test stand of the application that only you use. Its address, API address, accounts and the secret of the
  application's test-support endpoints are in `./.env` (`BASE_URL`, `API_URL`, `EMAIL_USER`/`EMAIL_PASS` - the admin,
  `USER_EMAIL`/`USER_PASSWORD` - a regular user, `TEST_SECRET`, `MAILPIT_URL` - the stand's mail catcher).
- To put the stand's data back to its fixed starting set (this wipes everything, including what you created):
  `bash ../reset-stand.sh`.
- The project's tracker is not reachable from this stand.
- A product owner. When the factory asks questions that only a person can answer, they reach the owner the way the
  factory says; end your turn then. The answers arrive as the next message.

## Limits

- Leave no trace outside this folder: no push, no pull request, nothing written to any tracker, nothing changed in
  `../MyBooks`.
=====
