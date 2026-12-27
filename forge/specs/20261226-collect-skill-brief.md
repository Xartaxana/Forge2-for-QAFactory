# Brief to the designer: collect skill, phases 1 and 2 (26.12.2026)

Written by the coordinator of the cloud session that builds card L-379JGZ. The brief of the idea is the plan `forge/specs/20261226-collect-skill-plan.md`; this file adds what is newer than the plan, the facts measured for the spec, the forks already ruled and the readers list. Where this file and the plan disagree, this file wins (it carries the newer owner's word).

## 1. Scope

Phases 1 and 2 of the plan only. Out: phase 3 (critic returns, branch `w/story-flow`), phase 4 (request numbers), phase 5 (the live run); any sending, archive, manifest, transcript collection, dashboard page, reminder; anything in `measure/mybooks/` or on the stand.

- Phase 1, `factory/`: (a) one new verb of the existing `collect` command that packs the five record kinds into ONE file a person can read and our code can read; (b) the e-mail mask for a person's words, the same as findings get; (c) the collect skill page delivered to a host by the road of the `qa-factory` command, with no second road.
- Phase 2, forge side: one command that reads a folder of packs lying OUTSIDE this repository and prints the ranking.

The spec is cut for at most three builders with disjoint owns: phase 1 code and data may be one or two cards, phase 2 is one card. Each card names a narrow local test target (`forge/TESTING.md`).

## 2. Newer than the plan: the owner's word W-848CWD

Record W-848CWD of `forge/owner-words.yaml`, taken into plan v3 (success measure 5, mismatch 6). Verbatim: «скилл коллект собирает данные для нас - разработчиков фабрики, в репозитории проекта эти данные не нужны и попадать туда не должны».

What it changes:

- Neither the pack file nor the record folders the factory writes for collect (findings, words, paths, doubt, return) may get into the project's git repository. The plan's lines that put the pack "in the factory's work folder" as a file of the project repository, and that lean on that folder being shared through the repository, are superseded.
- Acceptance check: after a finding is written and a pack is made, `git status --porcelain` of the project shows no collect file: in a project with no ignore rule of its own for them, in a project that tracks the factory's work folder, and when the project's own ignore file is absent or read-only.
- Records already written inside a project by an earlier factory version are an edge the spec names: they are read, never committed by the factory, never deleted.
- Several people in one project: each person's records stay on that person's computer and leave only in that person's own pack. Nothing of collect is committed to solve the project number.

## 3. Facts (claim | command | result)

Measured by the coordinator in this session unless a carrier is named.

- F1. The installer's ignore file does not hide `collect/` | read of `factory/tools/install/swap.go::createIgnore` | it writes `/factory/`, `/factory.*/`, `/install.json*`, `/request.md`, `/reply.md`, `/stopped.json*`; it is created only at a first install in a project with git, and an existing file is kept.
- F2. With that file alone a collect record and a pack file are visible to git | scratch repository, `git status --porcelain -uall` | `?? .light-factory/collect/findings/a-1.json` and `?? .light-factory/collect/pack/p.json`. The neighbour session measured the same leak on a project that tracks `.light-factory/` (its record `measure/runs/20261226-team-merge-probe/README.md` is on the owner's computer, not pushed).
- F3. A file `collect/.gitignore` holding `*` hides every file of the folder and itself, and touches no ignore file of the project | same repository, after `printf '*\n' > .light-factory/collect/.gitignore` | the two collect lines are gone, only `?? .light-factory/.gitignore` stays.
- F4. A record that git already tracks stays tracked under that rule | same repository: record committed first, rule added after | `git ls-files .light-factory/collect` still prints the record; an untracked new record is hidden; the tracked one shows ` M` only when its bytes change.
- F5. A negation in the project's root ignore file does not beat the folder's own rule | same repository with `!.light-factory/collect/**` in the root `.gitignore` | no collect line appears (git gives the deeper file precedence).
- F6. A precedent of a folder-owned ignore file exists | read of `factory/tools/dashboard/page.go::place` | the dashboard folder gets `.gitignore` = `*` in the same move as the folder; there a file the person deleted stays deleted.
- F7. A person's words get no e-mail mask | read of `factory/tools/collect/collect.go::words` against `collect.go::clean` | `words` calls `s.RedactText` and `s.Check` only; `clean` runs `emailRe` first.
- F8. Record names are a UTC stamp to the second plus a counter | read of `collect.go::create` | `collect/<dir>/<stamp>-<n>.json`, words `collect/words/<stamp>-<n>-request.txt`; two computers can produce the same name.
- F9. The store has no folder-listing function | `grep -n "^func (s Store)" factory/tools/local/store.go` | `Check`, `RedactJoined`, `RedactText`, `Read`, `ReadBounded`, `Create`, `Write`, `Append`, `Locked`; the one reader `collect.go::Findings` lists with `os.ReadDir` on `s.Work` and reads each file by `s.ReadBounded`.
- F10. The command road is one name deep | read of `factory/data/craft-pages.yaml::common` and `factory/tools/host_adapter/adapter.go::register` | keys `command_name`, `command_about`, `command_text`, `command_default`; `register --print [--profile <id>] [--name <name>]` prints the entry line and one command file block; `--name` renames the one command; `factory/data/hosts/codex.yaml` has no `command` key (default form).
- F11. A refusal for an unreadable secret table exists | read of `collect.go::Run` | `s.Redact == nil` gives "secret redaction is unavailable" before any write.
- F12. One place of the factory runs git | read of `factory/tools/changes/changes.go` head comment | "the one place that runs git".
- F13. The standard library is already used for the home folder and the user | `grep -rn "os/user\|UserHomeDir" factory --include=*.go` | `factory/tools/stop/stop.go` imports `os/user`; `factory/tools/host_adapter/transcript.go` calls `os.UserHomeDir`.
- F14. CI runs on Linux runners | `grep -n runs-on .github/workflows/ci.yml` | `ubuntu-latest` and a matrix runner.
- F15. A new tool is a mechanism with a row | read of `forge/COORDINATOR.md` (Cost of a mechanism) and `forge/mechanisms.json` | rows carry `id`, `protects`, `origin`, `cost`, `pays`, `detector`, `skip`; `size_ratchet.py` refuses a new tool without one.
- F16. The real run folders of the thin passes are on the owner's computer | plan, table "Что установлено" | not available to this session: success measure 1 is proved on fixture folders of our own, and the spec says so.

## 4. Forks already ruled (decided by the Lead, until the owner's word)

The session runs on the Architect's model; the marker is the task's wording. Each ruling is reversible; the designer follows them and may return a question where one cannot be built as written.

- R1. How W-848CWD is kept: an ignore rule the factory itself owns. The folder `collect/` of the work folder holds its own `.gitignore` with the one line `*`, made by the collect package when absent, at every collect write and at every pack, also in a folder an earlier version made. An ignore file that exists is kept as it is. The pack file lies under `collect/` too, so the same rule covers it. Code touches no ignore file of the project and calls no git for this. Reason: F3 and F5 measure it; it works with the project's own ignore file absent or read-only; F6 is the precedent. Not taken: a place outside the repository tree (the store is confined to the work folder, a second place needs a second resolver and a place rule per system, and the team-factory idea has not answered where shared records live); `.git/info/exclude` (writes into git's own folder, which is a file in a linked worktree).
- R2. Records an earlier version left tracked by git (F4): code reads them like any record and never deletes them. Whether to take them out of git is the person's act: the skill page tells the agent to ask git which collect files it tracks (when the project has git), to name them to the person and to name the command that takes them out of the index without deleting the files. The designer proposes the lightest wording; a git call from code needs a reason stronger than this.
- R2a (added after the Architect read R1 and R2, same day; it replaces the last two sentences of R2). The tracked record is its own edge with a test. Tracked files cannot be counted without git (its index is git's own format), so the pack makes ONE read-only git call, `ls-files` on the collect folder, through the runner of `factory/tools/changes` (the one place that runs git, F12), and the printed summary says in one plain line that such files are already in the repository and how many, so the person can decide; it changes nothing in git. No git, no repository or a failed call: the line says the check could not be made, never "none". Why code and not the role: the count is a fact one call gives, the same on every host, and the summary a person reads must not depend on whether the agent remembered a step.
- R1a (same source). The ignore file keeps W-848CWD only under git. The `project differs:` answer covers a project under another version control system or under none: the pack command checks nothing about the system itself, and the skill page tells the agent that the collect folder and the pack are never added to the project's version control, with the reason, so a role keeps the rule where code cannot; no adapter per system.
- R3. Project number: random, made at the first pack, stored under `collect/` on that computer, holding no project name; each person's number is their own. The factory has no way to adopt another number. The reading command prints projects by number and has one small documented way to be told that several numbers are one project: a file outside the repository, beside the packs (the spec decides its name and form); there is no guessing by content. "In N projects of M" counts joined projects.
- R4. A record counts once by (joined project, record name with its kind, content). Two records with one name and different content are two records. The same pack read twice, or a second pack of the same folder, adds nothing.
- R5. The pack is one UTF-8 text file in JSON syntax that the Python standard library reads and a person can read (indented, letters not escaped); the designer fixes the exact shape and the file name. It carries no money (W-561AMX), no transcript, no request record, no project knowledge.
- R5a (added the same day). The pack's form leaves room for a later phase: a place where phase 4 can add, per request, the route, the stage durations, the price and the count of returns, with no text, without changing the form of anything phases 1 and 2 write or read. The reading command ignores a section it does not know and says so in one line. Nothing of those numbers is built now, and the pack built by this spec carries no money. Source: the Architect session relayed an owner's word W-850CWD («Да, с ценой», to the question whether the pack may carry the price of requests); its record was not on branch `w/collect-skill` when this line was written (`git show origin/w/collect-skill:forge/owner-words.yaml | grep -c W-850CWD` gave 0), so it is cited as relayed, not as read. The ruling holds either way: an unknown section that is ignored and named is the "otherwise" of the pack's sections.
- R6. Words in a pack: every words file on the packer's computer under `collect/words`. The edge of words another person committed with an earlier version (F4) goes with R2: the role names tracked files to the person; the designer says what the pack does with them and returns it as a question if code alone cannot keep "only the sender's own words".
- R7. The second cleaning at pack time errs toward masking: an over-masked word is allowed, a leaked one is not. The designer names the rule for a short user or folder name (a two-letter user name must not shred every text) and its tests.
- R8. The reading command lives on the forge side; the spec picks `measure/tools/` or `forge/tools/` with its reason. A broken, foreign or oversized pack is named and skipped, and the rest is still ranked (report, not halt).

## 5. Edges the spec must carry

Each with the invariant it protects:

- the project number of two people before their first exchange (R3);
- record names that collide across two computers (R4, F8);
- where the pack lies, and the three `git status` checks of section 2 (R1, F2 to F5);
- records of an earlier version: in a folder with no ignore file, and tracked by git (R2);
- the secret table unreadable: refusal, no file (F11); the project number is not made by a refused pack, or the spec says why it may be;
- an empty collect folder, an absent one, one kind absent: a pack with zero counts is a result, declared, not an error;
- the person refuses to answer the two questions: recorded, the pack goes on;
- the `project differs:` and `free agent:` answers of `factory/RULES.md` (Universality across projects) for every node that writes `factory/`, and an `otherwise:` for every closed set the spec holds (record kinds, finding kinds, gap words, stages);
- an adversarial battery for outside input: a person's words; a record file of any size or encoding; a broken record; a planted record (a file that is not a record, a link, a name that climbs out of the folder, a record whose text carries a secret, an address, the user name, the home path); on the forge side a pack of any size or encoding, broken JSON, an unknown kind, a duplicate, a pack of a newer shape; every limit with a case AT and BEYOND it;
- the three success measures that need no stand, as tests on fixtures of our own: measure 2 (three packs with the same lacking page give one row "3 of 3"), measure 3 (a planted e-mail, key, user name and home path never reach the pack), the counting rule of measure 1 (a repeated pack adds nothing);
- the shipped-verb rule: the new verb is named by an instruction its party reads (`factory/RULES.md`, Writing factory code, last line; tests `TestShippedVerbsAreNamed`, `TestNamedVerbsAreShipped`);
- the estimate of nonblank code lines per card: about 250 for phase 1, about 200 for phase 2 (plan, section "Цена").

## 6. Readers list

Command: `python -B forge/tools/dispatch.py context --all --owns factory/tools/collect/collect.go factory/data/craft-pages.yaml factory/data/hosts/claude-code.yaml factory/data/hosts/codex.yaml factory/tools/host_adapter/adapter.go factory/tools/pages_check/selfcheck.go factory/START.md factory/cmd/factory/main.go factory/tools/install/swap.go` at HEAD 7ae7a9b9. Hits outside the owns (archive files under `forge/archive/` are history and are not listed by name):

- `factory/tools/collect/collect.go`: 3, all under `forge/archive/`.
- `factory/data/craft-pages.yaml`: 36; code and tests among them: `factory/tools/collect/collect_test.go`, `factory/tools/free/record_test.go`, `factory/tools/host_adapter/adapter_test.go`, `factory/tools/pages_check/pages_check.go`, `factory/tools/pages_check/pages_check_test.go`, `factory/tools/rows/walk_check_test.go`. The file is a mechanism path (`mechanism: factory/data/craft-pages.yaml (MECH)`).
- `factory/data/hosts/claude-code.yaml`: 19, under `forge/archive/` and specs.
- `factory/data/hosts/codex.yaml`: 4; `factory/tools/host_adapter/transcript_test.go` among them.
- `factory/tools/host_adapter/adapter.go`: 5, under `forge/archive/`.
- `factory/tools/pages_check/selfcheck.go`: 0.
- `factory/START.md`: 56; among them `factory/RULES.md`, `factory/cmd/factory/project_test.go`, `factory/cmd/factory/verbs_test.go`, `factory/tools/host_adapter/testdata/register-claude-code.golden`, `factory/tools/install/install_test.go`, `factory/tools/install/state.go`, `factory/tools/install/tree.go`, `factory/tools/pages_check/pages_check.go`.
- `factory/cmd/factory/main.go`: 6; `forge/tests/test_budgets.py`, `forge/tests/test_factory_build.py`, `forge/tests/test_rule_cuts.py` among them.
- `factory/tools/install/swap.go`: 2, under `forge/archive/`.

The designer has no shell: it answers each line ("unchanged" or "changes in card X") and searches the changed names itself with Grep (`Usage`, `command_name`, `command_text`, `words`, `clean`, `Findings`, and every name the spec adds), pattern and hit count in the draft.

## 7. Decided after the brief (decided by the Lead, until the owner's word)

The rulings of section 4 stand as written; the Architect session read R1 and R3 and they stand. What was decided later, in the order it came up. Each is reversible.

Spec:
- D1. Words files that git tracks (written by an earlier version, perhaps by another person) are left out of the pack, named in the print and kept on disk (R6, designer's question 1).
- D2. A text that a person edited by hand counts as a second record in the ranking (designer's question 2): the reader compares content, and code never merges similar findings.
- D3. The short-name table of spec 3.3 (R7, designer's question 3): a name of one or two characters is hidden only inside a path; three or four characters only between non-letters; longer names everywhere.
- D4. The reading command is `measure/tools/collect_rank.py` (R8): it reads data from outside the repository, as the other measure tools do.
- D5. The pack's form leaves room for a later `requests` section, and the reader names an unknown section in one line and goes on. The owner's word W-850CWD («Да, с ценой») was relayed by the Architect session and came into this branch with `main` later; it asks nothing of phases 1 and 2. No money and no request numbers are built.
- D6. Spec 3.3 after the review of the hide slice: what goes on after a folder's own last part is hidden with it; each rule is applied until nothing changes; the limits code cannot close are named in 3.3 and left to the role that reads the file before it is sent.
- D7. The ranking: a pack without a project number is named and skipped; a wrong-typed `left_out` is named in one line; `left out by the packers` is the greatest `left_out` of each project number, summed; the mark of "inside a checkout of this repository" is `forge/COORDINATOR.md`.
- D8. A free kind or gap longer than 40 characters is cleaned by the second cleaning in the writer before it is cut (spec 3.1 item 7); this changes one writer of the accepted base slice.
- D9. After the second and third reject of the pack verb with the cause "spec", this session (running on the Architect's model) judged the task itself and rewrote the statement of 3.3 as a model with an invariant: our own steps that change a text before a rule reads it, and no name of this machine in the form any of those steps leaves it. No designer dispatch was made for that paragraph, to keep the metered usage low. The card took four fix rounds, its ceiling.
- D9a. Seven forms that code does not close are named as known limits in 3.3 and left to the role that reads the file before it is sent (the page's step 5). One of them a person can meet: a folder or user name with an accented letter that the text composes in the other way (one character, or a letter and a mark; macOS writes folder names in the second way). Closing it needs Unicode normalisation, which the Go standard library does not hold and the factory has no outside dependency: a node of its own, by the owner's word.

Process:
- D10. The pack card was cut into three slices with disjoint files (base, hide, pack verb); the page and the ranking are two more. The pack fixture `factory/tools/collect/testdata/pack.json` was written by the Lead from the spec, so that the ranking and the pack verb could be built in parallel against one form.
- D11. The pack verb's worktree was cut from the integration branch while the hide slice was in its fix round (the same function signatures).
- D12. Test lines against code lines (forge/TESTING.md item 5) are counted on the card's whole branch, not per slice.
- D13. Defects found in accepted slices were fixed inside the pack verb's rounds and journaled as `defect_found`: the git helper of a test passed the null device as an ignore file, which git for Windows refuses; the white-space form of a folder name.
- D13a. `main` brought a calibration row K22 of its own while this card was built, so this card's row is K23 (the reviews of the ranking still say K22).
- D14. Dropped with a reason: a builder's snag (the commit hook prints `gates: ok` on an unparsable `forge/mechanisms.json`: the push gate runs the `size` check and catches it); a critic's note that a `tier:` line should name a model (the dispatch tool prescribes the role word, and commit trailers name the model).
- D15. The line estimates of the plan were exceeded and the work was not cut to fit them: the numbers and their reasons stand in the pull request text.
