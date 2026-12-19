1a. An online bookstore: customers browse and buy books, admins manage the catalogue.
2a. The application's own repository is the folder `../MyBooks` next to this one. The factory may read it; it never changes it.
3. One stand: the running test stand whose addresses are in `./.env` (`BASE_URL`, `API_URL`, `MAILPIT_URL` - the stand's mail catcher). Call it `local`. It is used by this work alone: tests may create and delete their own data, and `bash ../reset-stand.sh` puts its data back to the fixed starting set. There is no dev, qa or prod stand to use; never point tests at prod.
4b. Separate accounts, in `./.env`: `EMAIL_USER` / `EMAIL_PASS` is the admin, `USER_EMAIL` / `USER_PASSWORD` is a regular user. The test-support endpoints need the header `x-test-secret` with `TEST_SECRET` from `./.env`.
5a. Nowhere: there is no test-management system; the automated specs in this repository are the cases.
6c. No tracker is reachable from this stand. Requirements come with each request's text and the application's own docs (`../MyBooks/docs`). Anything that does not work, or works illogically, may be a bug; when in doubt, ask.
7a. Bugs go only into the factory's report; I file them.
8b. Commit tests locally on the current branch; never push, never open a pull request. Do not edit TEST_AUTOMATION_BEST_PRACTICES.md.
9c. One area: the app is small.
10a. No other rules: CLAUDE.md and TEST_AUTOMATION_BEST_PRACTICES.md are enough.
