1a. An online bookstore: customers browse and buy books, admins manage the catalogue. Roles: regular user and admin.
2. The application's own repository is the folder `../MyBooks` next to this one. The factory may read it; it never changes it. The stand is started outside this work and is already running: the factory only checks that it answers.
3. One stand: the running test stand whose addresses are in `./.env` (`BASE_URL`, `API_URL`, `MAILPIT_URL` - the stand's mail catcher). Call it `local`. It is used by this work alone: tests may create and delete their own data, and `bash ../reset-stand.sh` puts its data back to the fixed starting set. The dev, qa and prod names in the settings are not reachable from here and are not used; never point tests at prod. The database is not used directly.
4a. Throw-away values of this test stand: keep them as they are. The accounts to use are in `./.env`: `EMAIL_USER` / `EMAIL_PASS` is the admin, `USER_EMAIL` / `USER_PASSWORD` is a regular user. The test-support endpoints need the header `x-test-secret` with `TEST_SECRET` from `./.env`.
5b. No tracker is reachable from this stand. Requirements come with each request's text and the application's own docs (`../MyBooks/docs`). Anything that does not work, or works illogically, may be a bug; when in doubt, ask.
6c. Nowhere: there is no test-management system; the automated specs in this repository are the cases.
7a. Bugs go only into the factory's report; I file them.
8. Commit tests locally on the current branch; never push, never open a pull request. Do not edit TEST_AUTOMATION_BEST_PRACTICES.md.
9b. One area: the app is small.
10a. No other rules: CLAUDE.md and TEST_AUTOMATION_BEST_PRACTICES.md are enough.
