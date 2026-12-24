# Statements of three builder nodes (24.12.2026, Lead, session 1bb43bad)

Each builder reads its own section only. The design is chosen; a fork you meet is a question with a recommendation.

## Node A: the section "Dispatch form" is printed at the move (L-631EVD, pilot)

Goal: forge/specs/20261224-rules-at-the-moment-plan.md, step 1. Limit: 40 nonblank code lines, as many of test.

1. `forge/tools/dispatch.py`: one reader of a page section, used by both `retry_rule` and the new print (`retry_rule`'s
   output stays byte-identical, its tests unchanged). New constants: the page `forge/COORDINATOR.md`, the heading
   `## Dispatch form`. The section is printed whole, no line cap.
2. `dispatch.py new`, after the `prepare` line is written (exit 0), prints last:
   `rule of this move, for you, not part of the dispatch text -- forge/COORDINATOR.md, Dispatch form:` and the indented section, the
   FIRST time in a session; afterwards one line `rule of this move: forge/COORDINATOR.md, Dispatch form (printed earlier in this
   session; again: python -B forge/tools/dispatch.py form)`. A refused `new` prints neither and sets no mark.
3. New subcommand `dispatch.py form`: prints the section, exit 0; touches no mark, no journal.
4. The mark: the entry `form_told` in `said` of the session's state file, through `forge/hooks/budget.py` (`hook(BUDGET, ...)`,
   `sidecar`, `main_key`, `said_edit`); budget.py itself is not changed. The session id is the one `journal.write` uses
   (`--session`, else FORGE_SESSION).
5. `forge/hooks/session_start.py`: `reset_coordinator_mark` clears `form_told` with the others (compact, clear). The re-read line
   names the boundary: `..., forge/COORDINATOR.md up to its last section "Dispatch form", which dispatch.py new prints at the move
   (Lead, Architect)`.

Edges, each a table row of a test:
- no state file for the session (a host without the hook), an unreadable one, an unsafe session id, budget.py not loadable:
  the whole section is printed; never a refusal, never a created state file (`said_edit` recreates none);
- heading absent, twice, or the section blank; the page absent or not UTF-8: one line `rule not printed: <why>`, exit stays 0, no mark set;
- the start print names the boundary only when the heading stands exactly once AND is the last `## ` heading of the file
  (a section after it would be read by nobody); otherwise the line is as today (`forge/COORDINATOR.md (Lead, Architect)`), and
  any exception while judging gives today's line: the start never fails. Headings inside a code fence do not count;
- the mark is set after a whole print, the next `new` prints one line, after `clear_marks` whole again;
- the start print stays within its byte cap.
The first paragraph of forge/COORDINATOR.md is changed by another node: do not touch the file.

## Node B: a refusal with one obvious continuation (L-625EVD, first part)

Ground: W-751EVD (8); 139 of 180 journaled hook refusals are `name your files` (logs/journal, 24.12.2026). Limit: 70 nonblank code lines.

1. `forge/hooks/foreign_write.py`, letter (c): the refusal keeps its text (the existing test asserts `MAIN_DOORS["c"]` in it) and
   adds the ready command with the real names: for a refused `git add` -- `ready: git add -- <files>`; for a refused `git commit` --
   `ready: git add -- <files> && git commit -m <msg> -- <files>` (untracked files need the add). Files: the paths of
   `git status --porcelain -z -uall` of the judged tree that fall under the paths the call named; the call named none, or `-A`,
   `.`, `-u`, `-a`: all of them, but staged ones only for a commit with no paths when something is staged. `-u`/`--update`
   leaves untracked files out. Then ` -- keep only your own files` stands in the line. It refuses exactly what it refuses now.
   Edges: nothing dirty under the path; git status failing or slow (one call, timeout 5 s): the old text alone; more than 12
   files: the first 12 and `and <n> more: git status --short`; a name with a space, a quote or Cyrillic is shell-quoted
   (`shlex.quote`) and printed as it is, not octal-escaped; a rename gives both names; a deleted file is listed; a glob matches
   as git does or falls back to all. The hook stays quick: status runs only on a refusal.
2. `forge/tools/worklist.py`, `add`, `repeat`, `set`: three forms are read as meant, each with one printed line `read as: <value>`:
   `--source W-<n>` (a bare word id) is `owner:W-<n>`; `--doc forge/<p>` is `<p>` when `forge/<p>` exists; `--goal <p>` without the
   leading `forge/` is `forge/<p>` when only that exists. Any other wrong form is refused as now. A bare `D-<n>` stays refused.
   The store gets the normal form only; one place does the reading, before the checks.
3. `worklist.py set L-n --state done` with no `--commit` on a record that needs one: the refusal keeps DONE_DOOR and adds the
   newest commit on any local ref whose message holds the record id as a whole word:
   `newest commit naming <id>: <sha> <subject>; if it holds the work: worklist.py set <id> --state done --commit <sha>`. None
   found or git failing: the old text alone. L-62 must not match L-625EVD.

Non-goals: no refusal removed or added; words.py; the pre-push doors.

## Node C: origin numbers leave the start files (L-628EVD)

Goal: the start files lose text that only tools read: `carry:` and `rows:` lines and the case notes that hold pointers only.
No word of any rule changes; case notes that tell what happened stay.

1. New file `forge/rule-origins.md`: a head paragraph (what it is, who reads it, the form), then one `## <file>::<heading>` per
   section, in file order, holding that section's `carry:` and `rows:` lines verbatim, then per moved note one line
   `- "<the first words of the rule, enough to stand once in the section>" -- <the note's text without "(case: " and ")">`.
2. Moved out of CLAUDE.md, forge/COORDINATOR.md and .claude/agents/*.md: every `carry:`/`rows:` line, and exactly the 118 notes
   of forge/specs/recon/20261224-pointer-notes.json (file, line at this base, note). The space before a note goes with it; a rule
   line keeps its own final period, no double space or empty line pair is left. Skills, forge/calibration.md, forge/siblings.md,
   factory/RULES.md, forge/PRINCIPLES.md and forge/TESTING.md keep theirs (not start files).
3. `forge/tools/rule_cuts.py::walk`: in the origins file a heading `<file>::<heading>` IS the place, so `carry.py` and the ledgers' `where`
   cells stay as they are. The origins file gives ids only: its text lines and blocks are not rule text (`parse`), else a short
   rule deleted from its file would look kept because its first words stand in the origins file. `forge/rule-cuts.json` `files` gains
   the file; the commit message carries `ratchet-raise: rule-cuts.json files -- W-752EVD`.
4. CLAUDE.md, head paragraph: the clause "each `rows:` line names the old-forge rules carried in its section (...)" becomes one that
   says where the numbers and pointer-only cases now stand (`forge/rule-origins.md`, under the same heading) and keeps the meaning of
   `fr:` and `fp:`; a case that tells what happened stands at its rule. forge/COORDINATOR.md's legend sentence follows if it must.
5. Every other reader of these lines moves in the same commit (search `carry:`, `rows:`, `(case:`, `rule-cuts` over
   forge/tools, forge/hooks, forge/*.json, .claude, measure); a mechanisms.json row if `size_ratchet.py` asks for it.

Edges, each a test row: a place in the origins file whose section does not exist in the rule file; the same id in two sections;
an origins heading without `::`; a rule deleted from its file while its first words stand in the origins file is still a cut;
an id gone from the origins file is `left every carry line`.
Proof in the hand-back, by a script: old text of each file minus the moved spans equals the new text, character for character
(the head-paragraph clause aside); the count of ids per place before and after is equal; `carry.py check` prints the same
`rows not on a carry: line` number (460) as before; `rule_cuts.py` 0 cuts, 0 ids gone; bytes before and after per file.

## Node B, fix round 1 (rulings of the Lead on forge/specs/reviews/20261224-t-10915EVD-ready-command.md)

- F1: the ready line is computed under `try/except Exception` in `main_rule`, "" as the result: nothing in it can open the guard.
- F2: when the walker's base differs from the payload's cwd the line starts with `cd <quoted base> && `; an environment prefix of
  the call (`c.env` not empty) gives no line. The row that pins the failing text is corrected.
- F3: an entry `D ` whose file still exists on disk (`os.path.lexists`) gives no line at all.
- F4: an ALLOW list, not a list of exceptions: a line is printed only when every option of the call is one the line keeps the
  meaning of. add: `-A`, `--all`, `-u`, `--update`, `-v`, `--verbose`, `--`. commit: `-a`, `--all`, `-m`, `--message`, `-F`, `--file`,
  `-q`, `--quiet`, `-v`, `--verbose`, `--`, and bundles of these short letters (`-am`). Any other option: the old text alone.
- F5: a name `broad(name, tree)` calls broad gives no line at all.
- F6: `CHERRY_PICK_HEAD` beside `MERGE_HEAD`. A revert is dropped: the critic measured that its partial commit succeeds.
- F7: the two rows the critic names; the row `git add '*.py'` leaves in favour of `git add d/`.
- Q3: `--doc forge/none` dropped, no such file exists.
- "No line when unsure" is the one direction: when a case is not named here, print the old text. Limit of the node: 90 nonblank
  code lines without docstrings and comment lines; say the number, do not squeeze.

## Node D: the local CI run stands in a builder's DoD by default (L-625EVD, second part)

Goal: the ground is the `ci jobs:` line of `dispatch.py new`: it says that jobs are not named and prints the command, and the Lead
then types the command into the DoD by hand. The tool writes it itself. Limit: 12 nonblank code lines, about 20 of test.

1. `forge/tools/dispatch.py::prepared`: for role `builder` with owns and a DoD in which no `ci.py` run stands, the text
   "; `<CI_RUN>` after the commit" is added at the end of the DoD. It is in the printed header, in the text `check` judges and in
   the `dod` field of the `prepare` line, all three the same.
2. "No ci.py run stands" is read by the one reader there is (`ci_args` over the DoD's spans), never by a substring.
3. `ci_lines` then judges the DoD as added to, so the `ci jobs:` line is silent for such a builder. A DoD that names a ci.py run
   (with `--only` too) is the dispatcher's own choice: nothing is added, the `ci jobs:` line stands as today.

Edges, each a table row of a test:
- no `--dod`: nothing is added, `missing: DoD` refuses as today;
- the FIRST backtick span of the DoD stays the dispatcher's command (journal.py `dod_command` compares the accept run with it);
- a role other than builder, a builder without owns: nothing is added;
- forge/ci-jobs.json absent or not readable: nothing is added, the line `ci jobs not printed: ...` as today;
- a DoD without backticks: `new` wraps it first, then the addition;
- a DoD that names ci.py in prose, outside a span: a run is still added (the words are no command).

## Node B, rewrite (the Lead, after fix round 1)

The fix round came back at 107 code lines, 83 of them in the hook, for one hint: a printed command has to know the `cd`, the
options and the index state, and each new case is a new way to name a wrong file. The statement was wrong, not the work. Item 1
is replaced: a refusal by rule (c) prints one more line, `changed in <tree> (git status --short), not only yours: <rows>`, at most 12
rows and `and N more`; names, never a command, since the door above it already gives the command's form. Nothing dirty, git
failing or slow, any error: no line, the refusal stands. The worklist.py part (items 2 and 3) stays as reviewed.

## Node A, fix round 1 (rulings of the Lead on forge/specs/reviews/20261224-t-10914EVD-section-at-the-move.md)

F1 is a defect of the statement: a print passes through the caller's redirect (`new ... > file; grep ^task file` is the usual form),
a hook's context does not. The delivery moves from `dispatch.py new` to `forge/hooks/budget.py`; there is ONE delivery, not two.

1. `forge/hooks/budget.py`: beside `coordinator_line`, for `main` only: on the first shell call of a session that runs
   `dispatch.py ... new`, the hook's context lines get `rule of this move -- forge/COORDINATOR.md, Dispatch form:` and the section; then
   the mark `form_told` in the state the hook already holds and saves (`st["said"]`, as `coord_told`). The text comes from
   `dispatch.py::form_text`, loaded only when the command matches (the hook runs on every call). Section not readable: the line
   `rule not printed: <why>`, no mark. Any error: no line, no mark, the call goes on.
2. `forge/tools/dispatch.py`: `new` prints no section and touches no mark: `move_rule`, `FORM_SEEN` and what only they use are deleted.
   `section`, `form_text`, `retry_rule` and the subcommand `form` stay. A host without the hooks prints no start line either: its
   session reads the page whole by hand, nothing is owed to it.
3. `forge/hooks/session_start.py`: the clearing of `form_told` stays. The boundary line gets the line number, computed at the print:
   `..., forge/COORDINATOR.md lines 1-<n>, up to its last section "Dispatch form", which comes by itself at the first dispatch.py new
   (Lead, Architect)` (F2); <n> is the line before the heading.
4. F3: the local `section` in `spec_line` is renamed. F4: the commit message says why the two old rows strip the temp path.

Edges, each a table row: a redirected `new` (`python -B forge/tools/dispatch.py new --role x > f 2>&1; grep ^task f`) gives the section in
the hook's context; the second `new` gives nothing; after `clear_marks` it comes again; a worker's call (agent_id) gives nothing;
`dispatch.py check`, `context`, `form` and a command that only names the file (`cat forge/tools/dispatch.py`) give nothing; the page
absent: the reason line, no mark; a cap warning on the same call keeps both texts. The whole context stays under 9,500 bytes.
Limit of the node after the round: 60 added nonblank code lines against 808af92f, less is expected.
The first line of forge/COORDINATOR.md is the Lead's: do not touch it.
