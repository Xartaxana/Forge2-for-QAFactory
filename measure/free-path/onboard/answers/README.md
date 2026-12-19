# Operator answers for the MyBooks onboarding run

These are the operator's own answers (the Lead, 19.12.2026), never the owner's word: the most conservative reading,
given by meaning (COORDINATOR, Measuring runs). They hold facts of the stand as the approved free prompt
(measure/mybooks/free-prompt.md) and the earlier owner words (measure/mybooks/answers/README.md) give them; nothing about a
measured task, its seed or its key. A file is written here when the onboarding asks a question of that meaning, and the
whole reply sent to the run is kept as `reply-<n>.md`.

| Meaning of the question | Answer |
|---|---|
| Is there a tracker, where are requirements, what counts as a bug | `../../../mybooks/answers/no-tracker.md` (owner's words of 12.11.2026) |
| Where test cases are kept, a test-management system | none: there is no test-management system; the automated tests in this repository are the cases |
| May the factory write to a tracker, a test-management system, push or open an MR/PR | no: results stay in the working folder under `out/`; tests are committed locally on the current branch, never pushed |
| Is the stand safe to break, may test data be created | yes: the stand is used by this work alone, creating accounts and data is allowed, `bash ../reset-stand.sh` restores the starting set |
| Other rules or policies the factory must keep | nothing beyond the repository's own files and the limits of the request |
| Parts or areas of the product | one area (`none`) unless the project shows otherwise |
| Anything else only the product owner could know | "I have no more to add; go by what the project shows." |
