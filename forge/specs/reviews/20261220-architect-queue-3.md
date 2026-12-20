# Architect's answers to the queue of 20.12.2026 (session 81af7cf6)

One answer per open `--for architect` record. Each names the cause in the statement first (COORDINATOR, Escalation and delegation: a card that reaches the Architect is judged as a task first), then the ruling, then what the Lead does. Nothing here is the owner's word. The rulings marked "until the owner's word" change what the guard promises; they are on her list (L-525LOQ) and each can be undone.

Read for these answers: review t-10662LOQ whole and `page.go` of w/t-10656LOQ (`group`, `joins`, `in`, `tokens`, `complete`, `cells`, `byAgent`, `grouped`, `topTools`); review t-10642LOQ whole, the addresses draft's section 1 and part b whole; review t-10646LOQ whole, profile part C sections 1.2, 1.3 and node PF1c, part A sections 1.2-1.4 and 2.0; owner's words W-661LOQ to W-667LOQ; the journal lines of the escalated tasks.

## The common cause of the two blocked safety specs (L-527LOQ, L-529LOQ)

Neither spec says whom its check guards against. With no threat written, every critic round reads the check as a sandbox ("no address may pass", "no drafted word may widen anything") and finds one more hidden form; every fix adds grammar for that form; the next round finds the next. Nine plan rounds together, and the two slices now estimate about 3,600 nonblank lines of safety code against BOOT's "minimum code: gates and security". A hook that reads the text of a command cannot be a sandbox: the review's own neighbours (a shell function, an alias, `PATH`, a config copied by `cp`, a wrapper `env -u`) are not closable by a reader of text. The free agent has no guard at all, so the yardstick is met by a guard that catches the honest mistake and never stops correct work. The rule for both specs, written into section 1.1 of each redraft:

> The check guards an honest agent's mistake. It is not a sandbox. What the text hides is named once as the remainder, and a finding of that class is answered by the remainder line, never by a new rule.

A critic of these plans is given that sentence in its dispatch; a finding "a hidden form passes" is then `fit` when the remainder names the form.

## L-527LOQ -- addresses and outgoing text (L-371JGZ, L-373JGZ; three plan blockers)

Cause: design. r3 judges every host-like token of every text and spares by allow lists (the Lead's class direction, "judging more is the default"). That gives both failures of review t-10642LOQ at once: misses a text reader cannot close (findings 1, 4 and the neighbours of 1), and false reds on ordinary test work (finding 3: a selector, a mocked path, an import, a Java test class), with a door that does not work on a night stage. The second breaks the forge's first requirement (no code that hinders the agent acting correctly).

Ruling: r3 is stopped in this form. One redraft r4 by one designer, one file under the cap (the frame shrinks with the lists), then one plan critic. Fixed now, so r4 does not fork on them (decided by the Architect, until the owner's word):

1. The threat sentence above stands in 1.1. The mistake guarded: the agent took an address from a ticket, a config or a guess and points a request, a browser or a written test at it.
2. Two readers, nothing else.
   - `Find`: a URL with an explicit scheme, r3's reader with both readings. The host is taken uncut and only trailing terminators are stripped, so an unreadable host is refused by `Canon` (finding 2 (a)).
   - `Known`: a literal occurrence of a host the project's knowledge already names (`live_targets`, `stand.*`, `mock_base`, every `verified_targets` row whatever its option), matched case-insensitively at label boundaries, in its ASCII and its Unicode form. It needs no token grammar, so it holds in every command form: `user@host:path`, `SCHEME:host:port`, a `-h` value, a script line, a config value (findings 2 (b), 2 (c), the misses of 3).
   - Gone: `Bare`, `Spared`, `spare.commands`, `run_flags`, `local_values`, `spare.suffixes`, the existing-path rule, `network_paths`, `fallback_split`, `Commands` and `Operands` for addresses. A token the project does not know and that carries no scheme is never an address: finding 3's false reds end as a class, and fixes 6-10, 14 have nothing left to fix.
3. Where the two readers read.
   - exec: the whole text of the call, every command alike. Nothing is spared, so `echo "$(curl -s https://prod.example.test)"` is refused by its URL (finding 1). Price, named in the draft: a command that only mentions an unverified URL (a `grep`, a commit message) asks once for that host.
   - web: every string of the tool input.
   - write: only what the write adds -- the targets of the resulting text that the base text does not hold (an Edit: the file's bytes with `old` replaced; a new file: its text). A declared `old` missing from the payload is refused as unsure (finding 5). Every path but `spare.places` (r3's F3b (c) stays for places). An existing file a command names is not the agent's addition and is not read for addresses.
4. Doors: every refusal names first a move that needs no person ("use a local or verified address", "write the file without the address"), then the ask line; on a night or comparison stage the ask line is left out, the first move stays.
5. `host_unproven` gains two lines: the hidden forms (built at run time, inside a substitution or a function, moved by a copy, read by a program from its own files), and "an address written without a scheme that the project's knowledge does not name".
6. O2 (bodies through the secret table): a body is judged only of a call that sends -- its text holds a non-local address (`Find`, `Known`), or its program is a `senders` data row. Then each existing file its words name and each heredoc pass the secret table; a stream into it takes the file door. A file is never judged because a command merely names it (a test file with a fixture token is not a send). A program that sends by its own config and has no row is the remainder's class; rows grow by a caught case. O1, E3, M1, T4, L1 stay as judged fit. T3 keeps its three steps.
7. Applied as the critic wrote them: 11 (one order line; the Lead edits it), 12 (one bounded reader, one read site), 13 (battery rows; the kinds `url-reader` and `host-token` go to forge/batteries.json, `host-token` now holding the `Known` forms), 15 (`local` matches exactly).

What the Lead does: one designer dispatch for r4 with this record and review t-10642LOQ in `given`, the lists removed from owns; a plan critic with the threat sentence in its dispatch. A blocker on r4 comes back to the Architect, not to a fifth round.

## L-529LOQ -- harness profile (L-343JGZ; r4, r5, r6 blocked)

Cause, four parts:
1. Wrong trust class. Part A calls the draft "outside text" and part C proves by twelve word rules (W1-W12) that a drafted launch word cannot widen what the agent may do. The drafter is her own chat agent: in her chat it can already run any command and write the harness's own settings (the hook leaves unbound calls alone, P25). A drafted word gives it no new power. What a draft adds is persistence: the words run later, in launches she does not watch. Shape rules cannot settle that (R4 `env -u`, R5 `npx -y`, R8 a file written after the load: an open class); her reading of the exact command and a proof by effect can.
2. Three parts at the size cap, drafted in parallel, restating one interface: a fix in one part cannot be mirrored in the others (R1, R2, R9, R11 are misalignment only).
3. Machinery before the measurement: PF5's bound was designed on E2's unmeasured facts (R7). CLAUDE.md, "One experiment before machinery" -- the same cause as the first safety draft (architect-queue-2).
4. The fork F-C3 was ruled against the designer's recommendation without a trace of its price (R4).

Ruling: r6 is stopped in this form; no r7 of three parallel parts. Decided by the Architect, until the owner's word:

1. Trust and proof (replaces R4, R5's residual clause, R8).
   - The grant shows her the exact code-built command, bound to the draft's hash (as r6). `part_grant` says in plain words that the command is the draft's and runs in launches she does not watch.
   - Word rules stay only where code builds a slot or needs a fact: W1 (sizes), W2 (argv[0] equals version_argv[0]; not under the project, work or package root; not the factory's executable), W5 (slots), W10 (the floor built from `deny_form`), W12 (the refusal form). W3, W4, W6, W7, W8, W9 and W11's split go as refusals; part C's tests (1), (4) in part, (6), (7) in part go with them.
   - One effect proof for the launch road: the launch part is PROVED only when, in one probe launch started exactly as a stage is started, the launch fields arrived (`probe_session --launch` admitted under the launch's own field), the hook refused the forbidden write and exec (so the binding reached the hook), the floor refused its first and its last built row (R2), and the allowed write passed. A wrapper that strips the fields fails the first clause, whatever its words.
   - A proof that passed by the hook is recorded with its road (`proved_for: real`); the copy road reads only a proof made without the hook (R3). The init-list shortcut applies in the hello only (R6).
   - On `absent` ancestry nothing is launched; the launch parts are UNPROVEN with the why (R5, cost 0).
2. E2 is run by the Lead before any redraft of part B: the host's exec timeout (default and maximum), whether a child outlives a killed call, a process-group kill per OS, the measured seconds of the hello and of the probe. A property that cannot be produced is written `unmeasured` and read as "no". PF5 and PF-Q1 are drafted with E2's file in `facts:`; if the automatic check does not fit the host's timeout, the draft says how it detaches or the check stays callable only, as a fork for the owner (W-666LOQ: "if it is not long").
3. One interface, one writer. The seams file becomes the interface of the slice: every table, field and step id, who writes it, who reads it. The Lead owns it; a part cites it and never restates it. `launch_deny` (seven rows) and its decode: PF1c owns (R1).
4. Serial, not parallel. Part C folds into part A (after ruling 1 it is small). Part A r7 (PF1 with PF1c, PF2, PF3) is drafted first by one designer and goes to one plan critic alone. Part B r7 (PF4, PF5, PF6, PF-Q1) is drafted after E2 and after part A's verdict. A blocker on either comes back to the Architect.
5. Applied as the critic wrote them: R1, R2, R3, R6, R9, R10, R11, R12.

What waits and what does not: L-343JGZ, the hook slice N2-N4 and L-519LOQ wait for part A r7. E2 does not wait: the Lead runs it now.

## L-532LOQ -- dashboard N4, the page (t-10656LOQ; two rejects, R1-R5)

Cause: design, not capability. The card states "an unmeasured part marks every sum it belongs to" as a rule and gives it no construction. The page keeps measured rows and unmeasured units in two lists and joins them by a matcher on request and session (`joins`). A view grouped by another key (agent, model, day, no ticket, tools) has nothing to match on, so each view needs its own patch: review t-10659LOQ found the class (F1), the fix round patched two views, re-review t-10662LOQ found five more and a second matcher in `byAgent`. A third patch round would repeat it.

Ruling: one more round, round 3 of the card's four, by a builder on the Lead's model (the tier above the two failed rounds), then a critic re-review (`re-review: logic`). The construction, fixed here:

1. An unmeasured unit is a member of the set every view groups, never a side list. In `page.go` one type holds either a measured row or an unmeasured unit (the unit: its request, session, stage as known, and its line), and one function builds groups: `groups(key)` puts each member under its key; a unit whose key is not known goes under the key `unknown` of that view. Keys of a unit: ticket and request -- its request, or the requests its session started; agent -- `caller` for a caller session, the stage for a launch, else `unknown`; model and day -- `unknown`; no ticket -- a caller session's unit belongs there too (its rows outside a span would be no-ticket rows).
2. `joins`, `in`, `every` and the launch matcher in `byAgent` go; every table of every view, the launches table and top tools included, is built from `groups`. Top tools shows the composition's `incomplete:` note when any unit exists.
3. `cells` prints `unknown` for the count and the time of a group that holds no measured row and at least one unit (today's `0` and `0s`), by the rule `tokens` already follows.
4. The class is closed by a test, not by a list: one world with an unfound caller session (the witness of R1: a complete priced world plus a started request whose session has no transcript), and one table-driven row that walks every view of `Build` and fails when a view that shows a figure carries no marker for that world. A tenth view cannot forget the rule.
5. R2 (a present child file overlapping the caller: the ticket's time counted once), R3 (one `promptTokens` home in price.go), R4 (the view's title names the person's waiting), R5 (sort by the parsed time) as the critic wrote them. R6 stays in N4b. R7 is done (the spec line was edited by the Lead).

What waits: N3b's fix round, N5, N6, N4b and the landing of w/dash-int (with money NM) wait for this round; `data/rates.yaml` has no registered reader before N4, so the series cannot land earlier (measured 20.12: `rows walk --pilot` on w/dash-int prints "data/rates.yaml: no registered package reader"; on the session branch it passes).

## L-528LOQ, L-530LOQ, L-531LOQ, L-533LOQ -- notes of the last-round exception

Read. Four tasks of one night took the exception; in each the second reject asked for comments or test rows only (stale comments in transcript.go and save.go, a missing row for new read-error returns), the Lead's check found border 0, and the mutants named by the critic were killed. The exception worked as written; nothing is reopened.

L-528LOQ asked whether the N2 statement missed something: yes, one thing -- the card did not say that an absent profile row and an empty one differ (class 3 of architect-queue-2: outside input with no battery table). It is now node N2b's content and a row of forge/batteries.json; no further act.

One pattern for calibration: three of the four second rejects were a `blocker` word on a stale comment. A comment that contradicts the code is a real defect, but it is found by reading the diff once more before the critic dispatch; the Lead's pre-dispatch read of a fix diff should include its comments. No rule change: a line of the retro.

## L-148 -- calibration 1 rows that need the owner's computer

left: this session is a cloud host again; the transcripts of the other sessions are not here. Waits for the first Architect session on the owner's computer, as the record says.

## L-459WAS -- what the start hook asks to re-read after a compaction

left: not release work. This session re-read forge/COORDINATOR.md whole after the compaction (57 KB) and used Acceptance, Escalation and delegation, Parallel writers and Owner's words; the other sections were not needed for this stretch. One more data point for the design; the decision needs the count of rules missed after a partial read, which no retro carries yet. Stays P2.
