# Testing rules of forge 2

Card C1-6 (amended by B8). Rule text for workers; each rule is stated once.

1. What is tested. Tool code only: files under `forge/tools/`, `forge/hooks/`, `factory/tools/`, `factory/hooks/`, `factory/cmd/`, `measure/tools/`. Rule
   text, documents and config have no test; they are judged by their card's keys.
2. Layers. Three, no fourth: stories on real run artifacts; data joints (one data file read against the file or tool that
   consumes it); and a table of cases for a PURE function with real combinatorics -- parsing of ids, keys and hashes, number
   arithmetic (e.g. A1's wall minus test intervals). Pure: no file, process, clock or network. The functions are listed
   below the rules, each with the combinatorics that earns it, a line added by the Lead; one table per listed function. A
   reviewer refuses: a table for an unlisted function; for a function that does I/O; a second table for a listed one; a row
   per branch or per spec edge instead of per input class.
3. One parameterised table per behaviour. A new case is a row of an existing table; a new test file only where the
   card's `test:` line places it.
4. `expected from:` names where the expected value came from, and only three sources are legal: the spec (a card line
   or an edge), a rule (a line of this file or of the rules), or
   the owner's word, quoted with its carrier (a `W-` record once B3's registry exists). The output of the
   code under test is never a source: a value copied from a run of the code proves nothing.
5. Volume. A branch carries no more test lines than code lines, counted as `.claude/agents/builder.md` says (test
   code files only: a fixture, a data file or a stand-in program under a fixtures folder is no test line); a row
   that does not fit is reported as not written, never squeezed in. A new test file runs in at most 10 seconds.
6. CI canon. The whole canon runs within one hour. The job list is `forge/ci-jobs.json` and nowhere else: neither
   `.github/workflows/ci.yml` nor `forge/tools/ci.py` holds a job id or command. A job's row carries `state`: `built`
   or `not_built`; a `not_built` row is a named state (its tool does not exist, so it is not run, never shown as green, listed with its count), and the
   `not_built` set only shrinks (a new job enters `built`; `ci.py check --base <ref>` refuses growth). A row may carry `group` (the matrix entry it runs in, each row still
   printing its own verdict line) and `setup` (what its command needs on a runner: go, pip; absent: both). A row may carry `feed` (on Actions its source row of the
   same group runs once, by the feed's command, and hands its file and exit to this row; elsewhere each row runs its own command).
7. Pre-push `ci.py` is the early net; Actions is the judge. A job that exits 3 (part not judged here) passes locally
   with `not judged here: <job>` and is red on Actions. `all-green` is the only required check. A row of
   `forge/ci-jobs.json` with `"local": false` (the `tests` row: the whole test set) is not run before a push: pre-push
   sets `FORGE_CI_LOCAL=1`, the row prints `not run here: <job>`, and Actions runs it.
   A local `go test` takes `-count=1`: without it the go command stats every file a test opened, for the key of its result cache; on the owner's Windows machine two runs of the factory's `free` package passed 30 minutes, with it they took 180 to 270 seconds (local Lead, 28.12.2026).
8. The `tests` job stays `not_built` until the first file under
   `forge/tests/` lands.

Layer-3 functions (one table each; the Lead adds a line):
- `worklist.unclosed_cards` (L-438PKP): the join of a dispatch's node, its accept, an open task of that node and the card's history dates; rows by those combinations.
- `score.cell` (C0-4): class by confirmed by credit by verdict by the presence of a text; rows by those combinations.
- `arm.masked` (D-124CWD): one line of an example environment file by address form, key form, quoting, run-on lines and host form; rows by those combinations.
- `tlc.problems` (L-677NVY): a run's kind by TLC's exit by the invariant it names by the steps each action made by the states left on the queue; rows by those combinations.
- `replay.trace_problems` (L-677NVY): a trace object by step kind, key set, the exit field, a stored name's reference, sessions per root and the base count; rows by those combinations.
- `collect.hider.text` (L-379JGZ): one string by place form, name length and script, neighbours and labels; rows by those combinations.
- `worklist.named_and_left` (t-11225CWD): one card by its state, the field that names an id, the id's borders, the named record's state on both sides, and what changed in the card; rows by those combinations.

Kept outside the layers (a table that fits no layer, kept by the Lead with its reason; `budgets.json` row `layer3_kept`
counts these lines and only shrinks):

none yet.
