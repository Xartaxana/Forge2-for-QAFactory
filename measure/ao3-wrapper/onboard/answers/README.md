# Operator answers for the ao3-wrapper onboarding run

These are the operator's own answers (29.12.2026), never the owner's word, each from the project's own documents and
given by meaning. They hold facts of the project and of the stand; nothing about a measured task or its truth table. A
file is written here when the onboarding asks a question of that meaning, and the whole reply sent to the run is kept as
`reply-<n>.md`.

| Meaning of the question | Answer |
|---|---|
| What the product is, who uses it | A personal Android reader for one website with local ratings; one user, no roles, no server of its own (`PROJECT.md`, "What this app is"). |
| Where code and tests live | Here: one repository. Unit tests `app/src/test`, tests on the device `app/src/androidTest`, fixture scripts `testing/`. |
| The stand, may it be broken | One stand, call it `local`: the emulator. Used by this work alone; `bash ../reset-stand.sh` restores it. One device: work on it goes in turn. A build made here may replace the installed one. |
| The real site | `answers/mock-only.md` of the project folder. |
| Accounts | None are needed on this stand. |
| Tracker, requirements | Not reachable. Requirements come with each request's text and `PROJECT.md`, `DESIGN.md`. |
| Test cases, a test-management system | None: the automated tests are the cases. |
| Where bugs, results and documents go | Where the request says; nothing leaves this folder. |
| May tests be written (the question with `allow` / `deny`) | `allow` |
| What else may be changed | Test tooling in `testing/`. Never `app/src/main`. Commit locally, never push. |
| Parts or areas | One area. |
| Other rules | None beyond the repository's own files. |
| Anything else | I have no more to add; go by what the project shows. |
