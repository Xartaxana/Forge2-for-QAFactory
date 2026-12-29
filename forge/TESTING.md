# Testing rules of the forge

Rule text for workers, each rule stated once.

1. What is tested. Tool code only: files under `forge/tools/`, `forge/hooks/` and the folders of the project's own tools
   (the rows `rule-code` of `code` in `forge/project/project.json`, those under `forge/` aside). Rule
   text, documents and config have no test; they are judged by their card's keys.
2. Layers. Three, no fourth: stories on real run artifacts; data joints (one data file read against the file or tool that
   consumes it); and a table of cases for a PURE function with real combinatorics -- parsing of ids, keys and hashes, number
   arithmetic (e.g. a run's wall minus test intervals). Pure: no file, process, clock or network. The functions are listed
   below the rules, each with the combinatorics that earns it, a line added by the Lead; one table per listed function. A
   reviewer refuses: a table for an unlisted function; for a function that does I/O; a second table for a listed one; a row
   per branch or per spec edge instead of per input class.
3. One parameterised table per behaviour. A new case is a row of an existing table; a new test file only where the
   card's `test:` line places it.
4. `expected from:` names where the expected value came from, and only three sources are legal: the spec (a card line
   or an edge), a rule (a line of this file or of the rules), or
   the owner's word, quoted with its carrier (a `W-` record). The output of the
   code under test is never a source: a value copied from a run of the code proves nothing.
5. Volume. A branch carries no more test lines than code lines, counted as `.claude/agents/builder.md` says (test
   code files only: a fixture, a data file or a stand-in program under a fixtures folder is no test line); a row
   that does not fit is reported as not written, never squeezed in. A new test file runs in at most 10 seconds.
6. CI canon. The whole canon runs within one hour. The job list is `forge/ci-jobs.json` with its twin in `forge/project/` and nowhere else: neither
   .github/workflows/ci.yml nor `forge/tools/ci.py` holds a job id or command. A job's row carries `state`: `built`
   or `not_built`; a `not_built` row is a named state (its tool does not exist, so it is not run, never shown as green, listed with its count), and the
   `not_built` set only shrinks (a new job enters `built`; `ci.py check --base <ref>` refuses growth). A row may carry `group` (the matrix entry it runs in, each row still
   printing its own verdict line) and `setup` (what its command needs on a runner: go, pip; absent: both). A row may carry `feed` (on Actions its source row of the
   same group runs once, by the feed's command, and hands its file and exit to this row; elsewhere each row runs its own command).
7. Pre-push `ci.py` is the early net; Actions is the judge. A job that exits 3 (part not judged here) passes locally
   with `not judged here: <job>` and is red on Actions. `all-green` is the only required check. A row of
   `forge/ci-jobs.json` with `"local": false` (the `tests` row: the whole test set) is not run before a push: pre-push
   sets `FORGE_CI_LOCAL=1`, the row prints `not run here: <job>`, and Actions runs it. A local run of the project's own
   test tools: forge/project/PAGES.md, where it exists.
8. The `tests` row runs the folders that the code rows with the word `tests` name in the
   project data file; with none it is not judged here (exit 3) and says so.

Layer-3 functions (one table each; the Lead adds a line; those of the project's own tools stand in forge/project/PAGES.md, where it exists):
- `cardfacts.judge`: one card by its stored state, its tasks' journal lines and the commits of main; rows by those combinations.
- `worklist.named_and_left`: one card by its computed state, the id's borders, and what changed in the card; rows by those combinations.
- `band.rows`: a message by its role, its model, its id seen before or absent, and its usage sound, damaged or absent; rows by those combinations.
- `budget.reads`: one tool call by its tool, the heads of its segments, their options and redirects; rows by those combinations.
- `spend_counts.sound`: a counts file by its form, session, host, each column's kind and its days; rows by those combinations.
- `spend_counts.choose`: the copies of one conversation by token sum, own or fetched, time of the send and device name; rows by those combinations.
- `spend_share.answer`: what git's exit and words say of a call that carried no login; rows by the exit and the words.

Kept outside the layers (a table that fits no layer, kept by the Lead with its reason; `budgets.json` row `layer3_kept`
counts these lines and only shrinks):

none yet.
