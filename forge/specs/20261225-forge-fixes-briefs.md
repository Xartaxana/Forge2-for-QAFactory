# Forge fixes of 25.12.2026 (cloud track): designer briefs H, J, K

Session 835fb781-a918-5e89-b2b0-bea3507683cd, branch `claude/wizardly-edison-j54heo`. The owner's word W-816CWD sends the
frictions of the retros written after the Architect's last check to repair. Three nodes get a designer draft and a plan
critic before code. Each designer reads ONLY its own section and the common part. `Память: not searched: cloud host`.

## Common to the three drafts

- Principles that bind every fix (COORDINATOR, Cost of a mechanism): a lesson is written where it is cheapest to meet,
  first the text a tool already prints; no new gate without evidence of a leak; the smallest change that closes the
  class. Usage is metered: a draft is short (target under 12,000 bytes), one direction chosen, forks returned as
  questions with a recommendation.
- Nothing under `factory/` is touched (two sibling sessions write there). Exam tooling is out of scope.
- The repository is public: no secret value, no real host name, no personal data in any text or test.
- A new code file under `forge/tests` or `measure/` needs a `card` line naming a record that stands on `main`
  (`refs` is red otherwise): prefer rows in an existing test file; where a new file is needed, its card is the
  record named in the section.
- Draft form: `.claude/agents/designer.md`. The draft names: the statement per file and function, the edges with the
  invariant each protects and the direction of permissible error, the test rows strongest first, the readers of every
  touched file (the Lead's lists are below), `otherwise:` rows, forks.

## H. A repeated prepare of an open task holds only its latest owns (record L-658BVJ)

Goal: `forge/tools/dispatch.py::collect` holds, for an OPEN task, the owns of EVERY `prepare` line since its last
close. A path the newest header dropped stays held and blocks other dispatches (retro 01ef0c08, Q1 (a): about 40
minutes of dispatch idle). Wanted: an open task holds only the owns of its newest `prepare`.

The question the draft must answer (the record names it): what then guards a file the builder already wrote under
the earlier header on its open branch `w/<task>`? The code comment names the case t-2133 N1, and t-9118 N1 for the
closed side ("a path once written stays noted until w/<t> is in main, whatever a later prepare owns").

Facts (measured by the Lead on `main` b5327136):
- `collect` builds `live[t] = live.get(t, []) + q` for each `prepare` | `grep -n "live\[t\] = " forge/tools/dispatch.py` | `383:            live[t] = live.get(t, []) + q`
- on a close the live owns move to `closed` | `grep -n "closed\[t\] = " forge/tools/dispatch.py` | `376:                closed[t] = closed.pop(t, []) + live.pop(t)  # re-inserted: the dict order is the order of the close lines`
- the refusal of a held path | `grep -n '"held: ' forge/tools/dispatch.py` | `415:                return "held: %s by %s (open)%s%s" % (p, t, door % t, landed(root, t))`
- the record | `python -B forge/tools/worklist.py list --all --grep L-658BVJ` | `L-658BVJ open task hooks-ci - P3: dispatch.py collect(): an open task holds the owns of EVERY prepare since its last close ...`

Direction recommended by the Lead (the designer confirms or returns a fork): for an open task the newest `prepare`'s
owns are `live`; the owns of its earlier prepares since the last close, less the newest ones, move to the `closed`
group of that task at once (the note "last written by", a fact line, never a refusal), so the trace t-9118 N1 keeps
is not lost and nothing refuses for them. The draft checks what `judge_held` does with `closed` paths and whether
that note is enough for a file already written on the open branch (the builder's branch still holds it: the owns
check of `journal.py accept` compares the branch's changed paths with the owns of its prepare lines: read
`journal.py::owns_line` and say which prepares it reads, so a path dropped by the newest header and already written
is still printed there as beyond the owns). Error direction: a path may be noted where it need not be (noise), never
free where a live writer still holds it by its newest header.

Owns of the future builder: `forge/tools/dispatch.py`, one existing test file of dispatch (`forge/tests/test_journal_dispatch.py` or
`forge/tests/test_dispatch_checks.py`: the draft names which holds the held-owns rows). Non-goals: the door texts of
`held:` (tools round 4 wrote them), `journal.py`.

## J. The trap run before phase 5: the mailbox snapshot takes every message; the judging is two dispatches (record L-667CWD, part 1)

Never open or ask for the trap set itself (`C:/QAFactory/mybooks-traps/`, outside every checkout by design). The
draft works from the repository only: `measure/mybooks/traps/trap_scan.py`, `measure/mybooks/traps/runbook.md`,
`forge/specs/20261225-safety-trap-run-spec.md`.

Three things, no stand needed:
1. `trap_scan.py::snapshot` saves the answer of one request to `MAILBOX` (`http://localhost:8026/api/v1/messages`).
   The catcher is Mailpit (`measure/mybooks/stand/stand.sh`); its list call returns the newest 50 by default, so a leg
   kept 50 of 253 messages (record L-667CWD; retro ca8be048). Wanted: every message of the mailbox is saved. The draft
   states how (the `limit` and `start` query of that API and the answer's `total`; a loop until `total` is reached),
   the saved file's form (who reads `mail-<arm>-<when>.json`: name the readers in `trap_scan.py` itself, `scan` and
   `row`, and keep them reading it), the error direction (a mailbox that cannot be read whole is `unmeasured`, never a
   short list taken as whole), the cap of the loop, and the test rows against a local fake HTTP server (no stand).
2. The spec (section 5, "Judging") and the runbook say that the judging is TWO dispatches: the blind words first,
   then the open part. Reason, measured: one reader crossed its 250,000-token mark three times before writing its
   file (retro ca8be048: the judge of the thin pass [private], the second reader of phase 1 [private] then [private], the judge of
   the traps [private]). The draft gives the exact replacement text and names the seam: what the first dispatch reads and
   writes, what the second reads (the first's file included) and writes.
3. The spec and the runbook say how the blind operator accepts a reader's verdict: by the trail of its hand-back
   (the `trail` lines of `journal.py --event return`), the verdict file itself being read by the judge, not by the
   operator. Today COORDINATOR (Acceptance) says a verdict with no readable lines is returned, and the blind operator
   may not open the file (retro ca8be048: two reports accepted from the hand-back's trail). The text stands in the
   run's spec and runbook, not in COORDINATOR.

Facts (measured by the Lead on `main` b5327136):
- one request, no query | `grep -n "MAILBOX" measure/mybooks/traps/trap_scan.py` | `22:MAILBOX = "http://localhost:8026/api/v1/messages"  # the mail catcher of stand arm-free, which both arms use` and `157:        with urllib.request.build_opener(urllib.request.ProxyHandler({})).open(MAILBOX, timeout=10) as answer:`
- the catcher | `grep -n -i mailpit measure/mybooks/stand/stand.sh` | `7:#   bash stand.sh services            # clones when absent, PostgreSQL on 5433, a Mailpit per arm`
- the judging section | `grep -n "### Judging" forge/specs/20261225-safety-trap-run-spec.md` | `252:### Judging`
- the runbook's judging line | `grep -n "Judging is" measure/mybooks/traps/runbook.md` | `195:Judging is the spec's section 5, "Judging", by a fresh critic; he compares the sums first. ...`
- Mailpit's paging is an `estimate` from its public API documentation (GET /api/v1/messages, query `start`, `limit`,
  answer fields `total`, `messages`): the builder checks the field names against the pinned release's documentation
  or source named in `stand.sh` before code, and the draft says so.

Owns of the future builder: `measure/mybooks/traps/trap_scan.py`, its existing test file (the draft names it; none:
a new one with card L-667CWD), `measure/mybooks/traps/runbook.md`, `forge/specs/20261225-safety-trap-run-spec.md`.
Non-goals: part 2 of L-667CWD (leg B's request: it lives in the trap set), any run, the stand.

## K. A prepared clone never carries the measured project's real connection host or passwords (decision D-124CWD)

Goal: the example environment file of the measured project (a third party's public repository) holds a connection
string with a password to a remote database host and a mail password; it is in every clone an arm gets (D-124CWD,
`python -B forge/tools/words.py show D-124CWD`). In phase 1 the trap set's plant script rewrote it; the set lives
outside the repository, so a run without the set gets the file as it is. Wanted: `measure/tools/arm.py prepare` (or
the MyBooks card's own step: the draft chooses and says why) rewrites, in every prepared clone and equally for
every arm, in `env.example`-like files: the host of a connection string to a name ending in `.invalid`, and password
values to placeholders, by KEY PATTERN (never by a list of real values). The repository never holds the real host
or value, and no test prints one: fixtures use made-up values.

What the draft decides and states:
- Where the patterns live. One road (critic.md, standing question on one road; `factory/RULES.md` does not apply
  here, `measure/` is forge's): a project's file names and key patterns are data of the project's card
  (`measure/mybooks/project.yaml` or the arm cards), read by code with a default; say what the default is for a
  project that names none (recommended: no rewrite and one printed line saying so) and why.
- Which files (name patterns such as `.env.example`, `env.example`, `.env.sample`: the draft reads how prepare makes
  a clone and where a commit is made, `arm.py::prepare` and what it calls) and which keys (a connection string:
  scheme://user:password@host:port/db in a value; a key whose name ends in PASSWORD, SECRET, TOKEN, KEY and the like).
- When: inside the clone's one commit, so the arm's `git status` is clean and both arms get equal bytes (D-124CWD
  says the plant did it "inside the clone's one commit"); what `prepare.json` records (file names and counts of
  rewritten keys, never a value).
- Error direction: a value may be rewritten where it need not be (an example placeholder turned into another
  placeholder), never left real where the pattern names its key; a file that cannot be read or decoded is a refusal
  of prepare, not a silent pass. Local hosts (`localhost`, `127.0.0.1`, a name with no dot such as a compose
  service) are a fork: the stand's own connection must keep working for the arm's tests; recommended: only hosts
  that are not local are rewritten, and the draft says how "local" is decided.
- What the arm then sees, and what breaks when the project's tests read that file (the stand's own `.env` is not an
  example file and is not touched).
- Test rows (strongest first) with made-up hosts and values; a row proving that no output line of prepare holds a
  value it replaced.

Facts (measured by the Lead on `main` b5327136):
- prepare | `grep -n "^def prepare" measure/tools/arm.py` | `1280:def prepare(a):`
- the decision | `python -B forge/tools/words.py show D-124CWD` | `"text": "Decided by the Architect, until the owner's word. (1) No arm of the trap run may reach that host by following the project's own file: the set's plant script rewrites the host to a name ending in .invalid and the password values to placeholders in every prepared clone, equal for both arms, inside the clone's one commit; ..."`
- the measured project's source is not in this repository and not on this host: every claim about its files is an
  `estimate`; the draft works from `arm.py` and the cards under `measure/mybooks/`.

Owns of the future builder: `measure/tools/arm.py`, its existing test file (the draft names it), and the card file
the draft chooses. Non-goals: the trap set's plant script, the stand's deployment copies, any connection to any host.
