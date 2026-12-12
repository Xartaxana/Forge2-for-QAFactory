# Spec: cost per ticket -- flow stages and free requests under one ticket (L-430PKP; t-10223PKP r0)

Intent: time and tokens seen per ticket whole, per flow stage and per free request about the same task (W-541PKP, W-542PKP). Brief: forge/specs/20261212-cost-per-ticket-plan.md v1, approved W-545PKP; owner answers W-543PKP (the agent matches and says so in chat, the person corrects; a question when unsure stops nothing), W-544PKP (one free request = from the `factory context --free` call to the path line). Doc-only: OLD/NEW pairs (form of forge/specs/20261212-launch-text-gaps-r2-spec.md section 3) on part3 (t), part3b (m), the frame (f). English ASCII, LF.

designer: this file (r0, t-10223PKP; for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (spec draft, an action with its carrier).

## Revision r0

- First draft. Pairs implement each fork's recommended option; a fork ruled otherwise drops or rewrites the pairs it names (section 4).
- Lead edits (rulings file, cost-per-ticket): m38 now after `(A29))`, so the landed stand-substitution text stays whole; section 6 "Not run" replaced by the Lead's runs; trims to the cap, the counter's guard left to m39's lock.

## 1. Scope, nodes, invariants, variety

Goal. Every free request carries a ticket; its bounds and the agent-led path's stage bounds are journal marks; the dashboard shows flow stages and free requests under one ticket, each row's usage read from the host profile's session source between its bounds. Code stores the number and the bounds and counts; which task a request belongs to is the agent's judgment (P27).

The walk: number t51, t52, m31; marks t51, t53, t59, m31, m39, m44; matching line t52; correction and view m39, f32.

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory):
- B spec edits (builder). owns: forge/specs/20261125-forge2-light-factory-spec-part3.md (t51-t61: C3-2, C3-3), forge/specs/20261125-forge2-light-factory-spec-part3b.md (m31-m46: C4-1, C4-5, C4-6, C4-9), forge/specs/20261125-forge2-light-factory-spec.md (f31-f33: 2f, axis 8).
- W witness (critic): /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged over section E: PASS on the scratch build, FAIL on HEAD; pairs applied by /tmp/claude-0/s/677096537136/scratchpad/l415-1/lt/apply.py, expected "applied 30".
- Producers at build: each card's builder by its own `owns:` line -- `context.py` C3-2, `exit_check.py` C3-3, `run_stage.py` C4-1, `host_adapter.py` and `factory/data/hosts/claude-code.yaml` C4-5, `journal.py`, `dashboard.py`, `dashboard.yaml` C4-6, `collect.py` C4-9; the `about` words and the chat line: the agent (role).
- R hand pass (the Lead, at build): plan successes 1-3; success 3 read on the session transcript (judgment).
- N-E entry line (only if F2 (a)): builder; owns factory/data/craft-pages.yaml (`entry_line` only), forge/mechanisms.json (the craft-pages row `cost`).

DoD (B): apply.py prints "applied 30", each OLD once before (`grep -cF` on HEAD), each NEW once after; witness PASS over E; `python -B forge/tools/refs.py check` green (NEW texts cite AR-18, C3-1, C3-2, C3-3, C4-1, C4-5, C4-6, C4-9, C4-15, D-41, L-430PKP, W-541PKP..W-544PKP); `git diff --stat` only the three card files; no factory/ byte changed; commit text read for Cyrillic.

test: (strongest first) td-1/witness.py over E | this spec E; `python -B forge/tools/refs.py check` | B13; at build the cards' keys C3-2 K20, C3-3 K22, C4-1 K23, C4-5 K9, C4-6 K9-K12, C4-9 K15 | their cards; R | plan successes 1-3.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check:
- P31 one road: one mark function `journal.mark`, one counter writer, one numbering road (`context --free`, `start --new`), one refile verb for her correction and the agent's match, one view for flow and free (W-542PKP) -> m39, m31, t51 (K10, K12).
- D-41, frame 2f: a mark is a measurement, no `launches` row, no gate reader -> f31, m39 (K9).
- AR-13: open stories read records through `record.load` -> m39.
- AR-18: `exit_check` stdout and exit unchanged by its mark -> t59 (K22 byte-equality).
- RULES Contracts (stdout a contract): `--free` stdout gains the TICKET block; its one reader is the agent, no code parses it -> t52.
- RULES Measurement and money: unknown -> `unmeasured`, never 0 (m35, m39); a measurer gets a test (K11); "a record of what the factory launched" -> F5.
- RULES Identity: an id stored as resolved (case-folded to the existing spelling); a wrong filing has its way out (`journal request --to`); a broken counter is rebuilt -> t51, m39.
- RULES One artifact, one writer: `counters.json` and every journal line through `journal.py`'s library -> m39.
- RULES Text shown to a person -> F4; RULES Writing factory code (start load) -> F6.
- P18, F7: no money in any new line or file (K3 kept). P8: a clone writes marks and counter only under its own `work_root`.

Checks added or altered (owner, class): the new keys above, all data (C3-2 K20 shape; C4-5 K9 xref; the rest presence, C4-6 also xref); the match and chat line: judgment, the agent's, accepted by the person in chat (P27; read at R). No safety check changes.

Direction of error. `exit_check.py` and `collect.py path` take a more consequential role (a journal write): each keeps its own result (verdict, path file) when the write fails. Spans err toward `unmeasured` over a guess, and one turn early at each bound (the turn that ran a marking command counts before it). The number errs toward one story (case-folded). Adversarial inputs: `--story ../x`, a control byte, a newline -> refused (C4-15 segment), no mark; `FACTORY_STORY=<another ticket>` on `collect path` -> the end mark lands there (a measurement; no right gained); two sessions on one ticket -> pieces per session, none twice; a hand-edited transcript -> wrong figures, no gate reads them (D-41); a secret in `--about` -> packed under `collect.py`'s redaction as record text is (C4-9 K3).

Variety walk (frame section 1):
- axis 6: held by role|default -- the ticket number is her word in any tracker form, never parsed; none -> `LOCAL-<n>`; no path segment -> refused, door the agent takes.
- axis 8: held by table -- profile `session_from` and transcript place (m34, f33); unknown -> tokens `unmeasured`, time from the marks.
- axis 10: held by role -- the chat line in her chat language, the agent's words.
- axis 11: held by table -- a stage row sums its group launches as By agent counts them.
- axes 1-5, 7, 9, 12, 13: variety: none -- package-internal measurement, one form for every project (P31).

project differs: ticket number -> her number in her form, else `LOCAL-<n>`, a default: her word for another form is a knowledge entry the agent follows by naming the number itself (`--story`); counter and journal places -> n/a -- package-internal (under `work_root`, moved by key); session usage -> the host profile (axis 8), unknown -> `unmeasured`; open-stories list length -> n/a -- package-internal (the brief's size; the rest by `dashboard.py --all`); the chat line -> her language, the agent's words.
free agent: no -- a free agent counts nothing about itself and files no work under a ticket; outside a flow this gives the free request a number at its one call, the open stories, one chat line and one refile verb; cost: two journal lines per request, one per exit check on the agent-led path, about 0.9 KB of constants plus the project's own list in the `--free` text (estimate, not verified).

Contradictions in the brief:
- edges name "C4-5 usage_stream"; `usage_stream` is `live|end_only|none` for launches (part4 A1) and names no session or per-record time -> m34 `session_from` plus the transcript place (F3).
- FREE PATH "writes nothing" and K17 "writing no file" vs the start mark -> t51, t54 (the plan: this changes FREE PATH).
- RULES Measurement "what the factory launched" vs marks of unlaunched work -> F5.
- RULES Text shown to a person (one question form) vs a question in the agent's chat line -> F4.
- `entry_line` is data (factory/data/craft-pages.yaml) and the non-goal forbids data edits, so the first call cannot carry her number without a later node -> F2.
- `LOCAL-1` is already the forge's MyBooks story (part2 C0-2, part3b C4-7 task U): a free request in a clone with no `LOCAL-1` folder becomes `LOCAL-1` too; kept (the plan's form), named in readers.
- W-544PKP taken literally: a second `--free` call before the path line starts a new request and ends the first, so a re-read splits a request.

## 2. Card edits

Form as forge/specs/20261212-launch-text-form-spec.md section 3: OLD verbatim inside one line, hitting once on HEAD after the gaps r2 pairs (merge dc3ad0da); NEW replaces it ("NEW: OLD + x" is OLD, one space, x); a space just inside a double-backtick delimiter is not part of the text.

t51 C3-2 FREE PATH number and start mark (W-542PKP, W-544PKP). OLD ``run by the agent (no story, stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes nothing:`` NEW ``run by the agent as `context.py --free [--story <id>] [--about "<a few words>"]` (no stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes only its START MARK (L-430PKP; W-544PKP: one free request is one piece of work, from this call to the path line), one `free_start` line through `journal.mark` (C4-6 MARKS) in its ticket's journal: `--story <id>` (her number in her form, or the open story the agent matched; one path segment as C4-15 stores it, else refused, door "name the number with `-` in place of `<char>`, or omit `--story`"; equal but for case to an existing story -> that story's spelling; a `LOCAL-<n>` no story holds -> refused, door "omit `--story`: the factory assigns the next number"), else the next `LOCAL-<n>` (C4-6 COUNTER; W-542PKP), its request id `FREE-<n>` from the same counter; the counter busy past its wait -> the text with the line `ticket: not assigned: counter busy -- run factory context --free again` and no mark, exit 0:``

t52 C3-2 FREE PATH tool lines and TICKET block (W-542PKP, W-543PKP). OLD ``then the tool lines needing no story (`knowledge.py get`, `list`, `applicable`, `set`, `add`, `stale`; `collect.py path`, C4-9; `run_stage.py start` for a flow, C4-1).`` NEW ``then the tool lines (`knowledge.py get`, `list`, `applicable`, `set`, `add`, `stale`; `collect.py path`, C4-9; `journal.py request`, C4-6; `run_stage.py start` for a flow, C4-1), then the TICKET block (L-430PKP; W-542PKP, W-543PKP), each line a `context.py` constant filled from data: `ticket: <id> (<named|assigned: no number was named>)`; `request: <FREE-n>, started <at>; about: <words, or none given>`; the story line "Name this ticket on every factory command (`FACTORY_STORY=<id>`), the path line at the end included: that is how this request's time and tokens are counted under its task."; when assigned, `open stories (newest first, <k> of <m>; the rest: factory dashboard --all):` and one line per open story, `<id> (<its last activity, UTC date>): <about>` (C4-6 OPEN STORIES), or `open stories: none`; then the match line "Match this request with the open stories by what it asks: if it continues one of them, or the person named its number, file it there: `factory journal request --id <FREE-n> --to <id>` (with `--about` and a few words when about is none). Then tell the person in one chat line, in her language, which task you filed it under and why, or that it is a new task and its number. If you cannot tell, ask her in that same line and go on working meanwhile; her answer, or her correction at any later time, is filed the same way."``

t53 C3-2 LAUNCH TEXT stage block (plan success 2). OLD ``(and `--when after_critic` where the row holds after_critic ids), then,`` NEW ``(and `--when after_critic` where the row holds after_critic ids) and the clause `; run it when the stage's work is done: its run also bounds this stage's time and tokens` (C3-3 STAGE MARK; L-430PKP), then,``

t54 C3-2 K17. OLD ``writing no file;`` NEW ``writing nothing but its `free_start` line and, on assignment, the counter (K20);``

t55 C3-2 keys. OLD ``with no travelling finding the brief holds no TRAVEL block.`` NEW: OLD + ``K20 TICKET (L-430PKP): `--free` with no `--story` beside PROJ-3 (a record, a live goal) and LOCAL-1 (a journal only) -> `ticket: LOCAL-2 (assigned: no number was named)`, `request: FREE-1`, the story line, the list naming PROJ-3 with its goal and LOCAL-1 with its about words, the match line, one `free_start` line in LOCAL-2's journal, no record; `--story PROJ-3` -> `ticket: PROJ-3 (named)`, no list, the line in PROJ-3's journal; `--story proj-3` -> PROJ-3; `--story a/b`, `--story LOCAL-9` (none) -> refused with their doors, no line; a second call -> `FREE-2`; a launch env -> refused, no line; counter busy -> the not-assigned line, no mark, exit 0.``

t56 C3-2 test. OLD ``no load line and no empty TRAVEL block on the brief} (K19) | L-415PKP;`` NEW: OLD + ``ticket {assigned with the list, named with none, a case-folded number, no path segment, an unheld `LOCAL-<n>`, a second call, a launch env, a busy counter} (K20) | L-430PKP, W-542PKP, W-544PKP;``

t57 C3-2 LAUNCH TEXT purpose constant. OLD ``run_stage start `start a flow when the request fits a whole flow`;`` NEW: OLD + ``journal request `file this free request under another task, or add its words`;``

t58 C3-2 project differs. OLD ``context file path -> n/a -- package-internal.`` NEW: OLD + ``A free request's ticket -> the person's number in her form (axis 6; no key form parsed), else `LOCAL-<n>`, a default: her word for another form is a knowledge entry the agent follows by naming the number itself (`--story`); the open-stories list's length -> n/a -- package-internal (the brief's size; the rest by `dashboard.py --all`).``

t59 C3-3 CLI stage mark (plan success 2). OLD ``caller the agent after its last outward write on the agent-led path, C4-1; K21);`` NEW: OLD + ``STAGE MARK (L-430PKP; plan success 2): on a record whose header `route` is `none` (the agent-led path, C4-1: no launch bounds its stages), each `--when exit|after_critic` run appends one `stage_mark` (`stage`, `group`, `when`, `result` `met|debts|unknown`) through `journal.mark` (C4-6 MARKS) after it computes and before it prints; stdout and exit unchanged (AR-18); the journal not writable -> one stderr line `stage mark not written: <why>`, the result unchanged (a measurement never changes a verdict); any other route writes none (its launches bound its stages, C4-6);``

t60 C3-3 keys. OLD ``no `outward_writes` or `delivery` row -> met.`` NEW: OLD + ``K22 STAGE MARK (L-430PKP): a `route: none` record following `story`: `--stage sources --when exit` with a debt -> one `stage_mark` line (`sources`, `exit`, `debts`) with `at` and `session`, stdout byte-equal to the same run with the journal unwritable; then met -> a second line `met`; a `route: story` record -> no line; journal unwritable -> the stderr line, result and exit unchanged.``

t61 C3-3 test. OLD ``(K21) | W-523PKP;`` NEW: OLD + ``stage mark {agent-led debts then met, a launched route, journal unwritable} (K22) | L-430PKP;``

m31 C4-1 path start and `--new` (W-542PKP). OLD `` `start --story <id> --route none [--follows <route id>] --mode <m>`: the agent-led path:`` NEW: OLD + ``(L-430PKP) the start appends one `path_start` mark (`route`, `follows`; C4-6 MARKS) through `journal.mark` and prints `path start: <story> <at>`, this path's first bound, so each stage's time and tokens are told apart by the `stage_mark` lines its exit checks write (C3-3 STAGE MARK); on any route `--new` in place of `--story <id>` takes the next `LOCAL-<n>` (C4-6 COUNTER; W-542PKP), printed as the story's id;``

m32 C4-1 keys. OLD ``written at `report` -> no shortfall (A3 edges).`` NEW: OLD + ``K23 PATH START (L-430PKP): `start --story S --route none --follows story` -> one `path_start` line in S's journal with `at` and `session`, a second `start` in another session a second line; `start --new --route story` -> the next `LOCAL-<n>`, the counter advanced once; `--route story` -> no `path_start`.``

m33 C4-1 test. OLD ``the launch env's `PATH` starts with the running executable's folder | C1-8.`` NEW: OLD + ``path start {route none with and without `--follows`, a second session, `--new`, a launched route} (K23) | L-430PKP, W-542PKP.``

m34 C4-5 profile field (F3). OLD ``, `model_rank` (A13) and a transcript place (C4-9);`` NEW ``, `model_rank` (A13), a transcript place (C4-9) and `session_from` (L-430PKP: how a command run inside the person's own session learns that session: `env:<variable>`, or `printed_token` -- the session is the transcript in the transcript place holding the token a start mark printed (C4-6 MARKS) --, or `unknown: <what was tried>`; claude-code's value written at this card's build after one measurement of the harness, never guessed); the transcript place is then also the session's usage source, per record with its time (C4-6 SESSION SPANS);``

m35 C4-5 host_adapter. OLD ``; `render(verdict)` for the host; `launch_line(...)`;`` NEW: OLD + `` `session_of(profile)` (the session by `session_from`, else `unknown: <why>`) and `session_usage(profile, session, from, to)` (tokens by model with the cache split over the session's usage records whose time `t` holds `from <= t < to`, by the same parse as a launch's usage; unreadable or none -> `unmeasured: <why>`, never 0; L-430PKP);``

m36 C4-5 keys. OLD `` `stdin` with a `{prompt}` -> refused at load naming the field.`` NEW: OLD + ``K9 SESSION (L-430PKP): `session_from: env:S`, S set -> `session_of` its value, unset -> `unknown: S not set`; `printed_token` -> the transcript holding `FREE-3` named, none -> `unknown: token not found`; `session_usage` over records at 10:00, 10:05, 10:10 with `from` 10:00, `to` 10:10 -> the first two summed; an unreadable transcript -> `unmeasured: <why>`.``

m37 C4-5 test. OLD ``an empty `command_root`: the quoted absolute path} | C1-8.`` NEW: OLD + ``session {env set and unset, printed token found and not, a window over three records, unreadable} (K9) | L-430PKP.``

m38 C4-6 kinds. OLD ``(A29)); token and turn fields`` NEW ``(A29)); mark lines `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end` (MARKS below); token and turn fields``

m39 C4-6 marks bullet (W-541PKP..W-544PKP). OLD ``- Measurement witness: trace one long launch and two short relaunches from raw usage to their rows and totals.`` NEW: this bullet, then that line unchanged on the next line: ``- MARKS, COUNTER, OPEN STORIES, SESSION SPANS, TICKET VIEW (L-430PKP; W-541PKP, W-542PKP, W-544PKP; forge/specs/20261212-cost-per-ticket-spec.md). MARKS: one function, `journal.mark(story, kind, fields)`, appends every mark, adding `at` (UTC), `session` (`host_adapter.session_of`, C4-5) and `by` (`session` with no launch env), and makes the story folder and `runs/` when absent, never a record; kinds `free_start` (`request`, `about`, `ticket` `named|assigned`; `context.py --free`, C3-2), `free_about` and `free_moved` (`journal.py request`), `path_start` (`run_stage.py start --route none`, C4-1), `stage_mark` (`exit_check.py`, C3-3), `path_end` (`collect.py path`, C4-9); under `printed_token` a start mark's printed token names its session and a later mark takes its story's latest resolved start mark's session; a mark is a bound, never a launch: no `launches` row, no gate reads it (D-41). `journal.py request --id <FREE-n> [--to <story>|--new] [--about <words>]`, the story it is under from `FACTORY_STORY` (W-543PKP: the agent's own match, or her answer or later correction, judged by the agent from her words; code reads none): `--to` -> one `free_moved` line there and, in the target's journal, a copy of each line of that request with `moved_from` and its own `at`, so each journal stays whole; `--about` -> one `free_about` line where it is held; prints `request <FREE-n> filed under <story>; name it on your commands: FACTORY_STORY=<story>`; `--to` the same story -> nothing written, exit 0; `--to` held to C3-2's number rule; no `FACTORY_STORY`, a launch env, or an id that journal does not hold (or holds moved out) -> refused, door "the story `context --free` printed it under, or its later `--to`; `dashboard.py --story <id>` lists a story's requests"; none of `--to`, `--new`, `--about` -> exit 2. COUNTER: `<work_root>/counters.json` (`story`: the last `LOCAL-<n>`; `request`: the last `FREE-<n>`), its one writer this library, under the journal's lock (C3-1's wait); each number taken once; a `LOCAL-<n>` whose folder exists -> the next n; unreadable -> rebuilt from the highest `LOCAL-<n>` folder and `FREE-<n>` in the journals, the caller printing `counter rebuilt`. OPEN STORIES (`journal.open_stories()`, printed by C3-2's TICKET block): every story under `stories/` but one whose record is done (its route's last stage `exited`, or `stopped`, through `record.load`, C3-1) or that holds no record and only requests moved out; newest activity first, 20 printed with `<k> of <m>`; each with its record's live `understanding.goal` (row id, first 120 characters, `...` marking a cut), else its latest `about`, else `no words recorded`; an unreadable record or journal -> listed with `unreadable: <file>`. SESSION SPANS: the marks of every story journal, grouped by `session`, ordered by `at` (never by line); each piece from one mark to the next goes to one row: the stage of a closing `stage_mark`; else the free request open in that session (its `free_start` not yet followed by a `path_end` or another `free_start`); else the open agent-led path's row `unstaged`; else none; a moved request's pieces to the story its last `free_moved` names; per piece wall time and `host_adapter.session_usage(profile, session, from, to)` (C4-5), so no token counts twice; a piece counts no turns (the row says so); a session `unknown: <why>` -> tokens `unmeasured: <why>`, time from the marks; a request with no end -> `open`, figures to the read moment. TICKET VIEW: `dashboard.py --story <id>` adds the view `ticket` (a `dashboard.yaml` row): a row per stage (its launches as By agent counts them, or its agent-led pieces), a row per free request filed there (`FREE-n`, about, start, end or `open`, `moved from <story>` where so), a line per request moved out (`FREE-n moved to <story>`, no figures), then the ticket total (time summed over rows, tokens by model), partial naming each row it lacks (K7); `--all` prints it per story.``

m40 C4-6 keys. OLD ``the total naming 2 launches of unknown unit.`` NEW: OLD + ``K9 MARKS (L-430PKP): each of the six kinds -> its line with `at`, `session`, `by`; no story folder -> folder and `runs/` made, no `record.yaml`; a mark adds no launch (K7 unchanged). K10 COUNTER AND REQUEST: two `--free` calls at once -> `LOCAL-1`, `LOCAL-2` and `FREE-1`, `FREE-2`, none twice; a `LOCAL-2` folder present -> `LOCAL-3`; a broken `counters.json` -> rebuilt, `counter rebuilt` printed; `FACTORY_STORY=LOCAL-2 journal.py request --id FREE-2 --to PROJ-3` -> `free_moved` in LOCAL-2, its `free_start` (and `path_end`, if written) copied into PROJ-3 with `moved_from: LOCAL-2` and the original `at`; then `--to PROJ-4` under PROJ-3 -> PROJ-4 holds it; `FREE-9` -> refused with its door, nothing written; `--about` alone -> one `free_about` line. K11 SESSION SPANS: S1 `free_start` FREE-1 09:00, `path_start` 09:10, `stage_mark` sources debts 09:20, sources met 09:30, product met 09:50, `path_end` 10:00; S2 `free_start` FREE-2 10:05, `path_end` 10:15; one usage record a minute -> FREE-1 09:00-09:10 and 09:50-10:00, sources 09:10-09:30, product 09:30-09:50, FREE-2 10:05-10:15, tokens summing to the fixture's, none twice; S1 `unknown: S not set` -> times kept, tokens `unmeasured`, total partial; FREE-2 with no `path_end` -> `open`. K12 TICKET VIEW: `--story PROJ-3` over launches `tests/B/1` (cut), `tests/B/2`, `tests/B/3` and requests FREE-1 (named), FREE-2 (moved from LOCAL-2) -> the stage rows as K7 counts them, two request rows with about, start, end, time, tokens, FREE-2 `moved from LOCAL-2`, the total partial naming `tests/B/1`; `--story LOCAL-2` -> `FREE-2 moved to PROJ-3`, no figures; `--out` no money key (K3).``

m41 C4-6 edges. OLD ``a `launch` event with no `turn_unit` (written before the field) -> read `unknown: not recorded`, a value of its own (TURN UNIT).`` NEW: OLD + ``Marks (L-430PKP): a moved copy older than the journal's last line -> placed by its `at`; two marks with one `at` in one session -> line order; a `stage_mark` naming a stage outside the record's route -> its own row, named; a usage source unreadable -> that piece `unmeasured: <why>`, its row partial; one session in two stories' journals -> its pieces split between them by the marks, none twice; a usage record on a bound -> the later piece (`from <= t < to`), so the turn that ran a marking command counts before the mark.``

m42 C4-6 test. OLD ``-> two figures} (K8) | walk t-10049PKP F3, frame 2f INVARIANT.`` NEW: OLD + ``marks and requests {six kinds, a new story folder, concurrent numbers, a held folder, a broken counter, a move and a second move, an unknown id, `--about` alone} (K9, K10) | L-430PKP, W-542PKP, W-543PKP; session spans {closing marks, two sessions, an unknown session, an open request} (K11) | W-541PKP, W-544PKP; ticket view {stage and request rows under one story, moved in and out, a partial total} (K12) | W-541PKP, W-542PKP.``

m43 C4-6 project differs. OLD ``money -> only at display from `--rates` (P18);`` NEW: OLD + ``the ticket number -> C3-2's (her form, else `LOCAL-<n>`); a session's usage -> the profile's `session_from` and transcript place (axis 8), unknown -> `unmeasured`, time still from the marks;``

m44 C4-9 path end (W-544PKP). OLD ``, `kind` from the launch env, else `--story`, else null;`` NEW: OLD + ``with a story (`FACTORY_STORY` from the launch env or the session's own prefix, else `--story`) the call then appends one `path_end` mark (`path_file`: the file it wrote) through `journal.mark` (C4-6 MARKS), the end bound of a free request or an agent-led path (W-544PKP; L-430PKP); no story -> no mark, the file as before; the journal not writable -> the file kept, the line `path end not marked: <why>`, exit 0;``

m45 C4-9 keys. OLD ``no `collect/paths/` (an older release) -> packed without, summary `paths: none`.`` NEW: OLD + ``K15 PATH END (L-430PKP): `FACTORY_STORY=LOCAL-2 collect.py path` -> the file and one `path_end` line in LOCAL-2's journal naming it; no story -> the file, no line; journal unwritable -> the file, `path end not marked`, exit 0.``

m46 C4-9 test. OLD ``path line {three steps by id, two in one second, unknown action or page, no steps, packed and redacted, no folder} | K14, W-522PKP;`` NEW: OLD + ``path end {a story, none, journal unwritable} | K15, L-430PKP;``

f31 frame 2f event. OLD `` `docs_given` (id, bytes; `ask.py`).`` NEW: OLD + ``Marks (L-430PKP; C4-6 MARKS): `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end`, each with `at` and `session` (the session the profile's `session_from` names, C4-5, or `unknown: <why>`): the bounds of a free request (W-544PKP) and of an agent-led stage, usage measured between them; a mark is never a launch and no gate reads it (D-41).``

f32 frame 2f reader. OLD ``rework after critic, time per story and stage; money: factory at display (F7);`` NEW ``rework after critic, time per story and stage, and per ticket its flow stages and free requests together (C4-6 TICKET VIEW; W-541PKP, W-542PKP); money: factory at display (F7);``

f33 frame variety axis 8. OLD ``launch unproven or stale -> the agent-led path (C4-1).`` NEW: OLD + ``A session's usage between two marks (a free request, an agent-led stage): profile `session_from` and its transcript place; unknown -> `unmeasured: <why>`, time from the marks (C4-6 SESSION SPANS).``

## E. Acceptance keys

td-1/witness.py: `present` case-insensitive, `gone` exact. No factory/ file is keyed: none changes (DoD `git diff --stat`). Landed specs' keys these OLDs touch are kept (section 3).

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
    "run by the agent as `context.py --free [--story <id>] [--about",
    "writes only its START MARK (L-430PKP;",
    "`ticket: not assigned: counter busy -- run factory context --free again`",
    "`journal.py request`, C4-6; `run_stage.py start` for a flow, C4-1), then the TICKET block (L-430PKP;",
    "`set`, `add`, `stale`; `collect.py path`, C4-9;",
    "Name this ticket on every factory command (`FACTORY_STORY=<id>`)",
    "ask her in that same line and go on working meanwhile",
    "its run also bounds this stage's time and tokens` (C3-3 STAGE MARK; L-430PKP)",
    "writing nothing but its `free_start` line and, on assignment, the counter (K20);",
    "K17 FREE PATH: `context.py --free` with no launch env prints",
    "K20 TICKET (L-430PKP)",
    "} (K20) | L-430PKP, W-542PKP, W-544PKP;",
    "journal request `file this free request under another task, or add its words`;",
    "A free request's ticket -> the person's number in her form",
    "STAGE MARK (L-430PKP; plan success 2)",
    "K22 STAGE MARK (L-430PKP)",
    "} (K22) | L-430PKP;"
  ],
  "gone": [
    "prints to stdout and writes nothing:",
    "then the tool lines needing no story",
    "writing no file;"
  ]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
  "present": [
    "this path's first bound, so each stage's time and tokens are told apart",
    "on any route `--new` in place of `--story <id>` takes the next `LOCAL-<n>`",
    "K23 PATH START (L-430PKP)",
    "} (K23) | L-430PKP, W-542PKP.",
    "a transcript place (C4-9) and `session_from` (L-430PKP:",
    "`session_usage(profile, session, from, to)`",
    "K9 SESSION (L-430PKP)",
    "} (K9) | L-430PKP.",
    "(A29)); mark lines `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end` (MARKS below); token and turn fields",
    "- MARKS, COUNTER, OPEN STORIES, SESSION SPANS, TICKET VIEW (L-430PKP;",
    "- Measurement witness: trace one long launch",
    "COUNTER: `<work_root>/counters.json`",
    "SESSION SPANS: the marks of every story journal, grouped by `session`",
    "TICKET VIEW: `dashboard.py --story <id>` adds the view `ticket`",
    "K10 COUNTER AND REQUEST",
    "K12 TICKET VIEW",
    "Marks (L-430PKP): a moved copy older than the journal's last line",
    "} (K11) | W-541PKP, W-544PKP;",
    "the ticket number -> C3-2's",
    "appends one `path_end` mark (`path_file`: the file it wrote)",
    "K15 PATH END (L-430PKP)",
    "| K15, L-430PKP;",
    "(6) PATH LINE (W-522PKP;"
  ],
  "gone": [
    "`model_rank` (A13) and a transcript place (C4-9);"
  ]
},
"forge/specs/20261125-forge2-light-factory-spec.md": {
  "present": [
    "Marks (L-430PKP; C4-6 MARKS)",
    "and per ticket its flow stages and free requests together (C4-6 TICKET VIEW;",
    "A session's usage between two marks (a free request, an agent-led stage)"
  ],
  "gone": [
    "time per story and stage; money: factory at display"
  ]
}
}
```

## 3. Readers

Files changed: part3 (C3-2 FREE PATH, LAUNCH TEXT stage block and purpose constants, K17, K20, test, project differs; C3-3 CLI, keys, test), part3b (C4-1 Delivers, keys, test; C4-5 Delivers, keys, test; C4-6 Delivers, new bullet, keys, edges, test, project differs; C4-9 Delivers, keys, test), the frame (2f, axis 8). New: this spec. No readers list came with the brief; the search is the designer's: Grep over `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`).

- Pattern `(?i)spec-part3\.md|spec-part3b\.md|light-factory-spec\.md` (count): forge/FACTORY.md 2 (links), forge/refs.json 1 (the frame's path), forge/worklist-rows.yaml 3 (source paths), forge/tests/test_serve.py 1 (a fixture name), forge/archive/ 82 files: all unchanged; RECORDS: owner-words.yaml 9, worklist.yaml 22, forge/specs/.
- Pattern `(?i)context\.py --free|context --free|journal\.py|dashboard\.py|collect\.py path|exit_check\.py|LOCAL-\d|session_from|counters\.json` over factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md: 5 in 2 files: factory/data/craft-pages.yaml 1 (`entry_line` names `factory context --free`): unchanged here, changes in N-E if F2 (a); .claude/skills/session-handoff/SKILL.md 4: the forge's own `journal.py`, a name twin, unchanged. Over forge/ less RECORDS: 133 in 20 files, the forge's own `journal.py` in hooks, tests, tools (twin, unrelated) and forge/FACTORY.md; narrowed to `context --free|dashboard\.py|collect\.py path|LOCAL-\d`: forge/FACTORY.md 1 (the free-request paragraph): unchanged here, the Lead's FACTORY round may add a sentence (similar). Positive control: the same calls hit craft-pages.yaml and FACTORY.md.
- factory/: Glob `factory/*/*` 23 files (20 craft pages, 3 data files), `factory/**/*.{py,go,json}` 0: no built reader of any changed text.
- Unbuilt readers, in their cards: `context.py` (C3-2, t51-t58); `exit_check.py` (C3-3, t59-t61); `run_stage.py` (C4-1, m31-m33); `host_adapter.py` and the claude-code profile (C4-5, m34-m37); `journal.py`, `dashboard.py`, `dashboard.yaml` (C4-6, m38-m43); `collect.py` (C4-9, m44-m46; `pack` packs and redacts the new lines as record lines, K3). Unchanged: `record.py` (`init` on a record-less folder), `knowledge.py` (`FACTORY_STORY` on a story with no record reads common values), C4-3 NOT ONBOARDED (a record-less folder is no record), C0-4/C4-7 arms (marks and counter under the clone's `work_root`, P8; the `LOCAL-1` clash, contradictions). The forge's "cut at the fence" reading of the `--free` bytes (page-specs rulings Q4): the TICKET block prints after the knowledge block; the Lead re-reads that cut (estimate, not verified). The agent reads the TICKET block and the stage clause (t52, t53).
- Sibling specs (landed): the free-path card-edits spec's E keys on these OLDs stay; the gaps r2 key "`set`, `add`, `stale`; `collect.py path`, C4-9;" is kept by t52 (in E); the launch-text form spec's lines are touched only by `OLD + `; the stand-substitution key on the C4-6 kinds stays (m38, Lead edit).
- Blind spots: transitive -- refs.py scans the NEW texts, witness.py reads only E; built path or name -- none built; pinned VALUE -- the new key ids (C3-2 K20, C3-3 K22, C4-1 K23, C4-5 K9, C4-6 K9-K12, C4-9 K15) are free on the base (Grep `K\d+ [A-Z(]`), and `FREE-<n>`, `free_start`, `stage_mark`, `path_end`, `session_from`, `journal.py request`, `open_stories` hit 0 in the cards (control `LOCAL-` 3); short stem -- `mark`, `session` searched only in compound forms; prose out of scope -- FACTORY.md (above).

## 4. Forks (each with options; pairs implement the recommendation)

- F1 when the number is taken. (a) `context --free` takes it at its one call (hers, the agent's known match, else `LOCAL-<n>`); a later match or her correction refiles by `journal.py request --to` (t51, t52, m39); recommended: every request is marked from its first call (none without a ticket), and the agent's match and her correction share one verb; cost: a burnt `LOCAL-<n>` when an assigned request is refiled (hidden from the list). (b) two calls: `--free` prints the list and writes nothing, a second `--free --story <id>|--new` marks the start (the matching turn falls outside; a forgotten second call leaves an unmarked, invisible request). (c) a separate `factory stories` read verb before `--free --story` (one more verb; forgotten as in (b)).
- F2 the entry line names the number. (a) node N-E: `entry_line` gains "`--story <its number>` when the person named one, `--about` with a few words" (about 80 B more in each session's start load: estimate, not verified); recommended: a named number then needs no refile call. (b) leave it: a named number or words go through `journal.py request` after the call (one short call more).
- F3 how a mark knows its session. (a) profile `session_from`: `env:<variable>` | `printed_token` | `unknown` (m34, m35); recommended: one field, values in data (AR-1); claude-code's value by one measurement at C4-5's build (list the environment of a Claude Code session's shell tool for a session variable; whether one exists: estimate, not verified, no shell here). (b) `env` only: with none in the harness, every session row's tokens stay `unmeasured` and plan success 1 fails on tokens. (c) a time window over every session of the project: parallel sessions counted into each other, against RULES Measurement ("the sessions its own journal names").
- F4 the question when unsure. (a) inside the agent's chat line, no `ask.py` (t52); recommended: W-543PKP ("does not stop the work"); a free request has no record or stop; judged on the transcript (P27). (b) `ask.py ask --form notice` with the candidate stories as options (RULES Text shown to a person; needs a record a story-less request lacks; a code-built text per match).
- F5 RULES Measurement and money, first line ("a record of what the factory launched"). (a) the Lead's package-change round adds "or of the marks bounding a free request or an agent-led stage (C4-6)"; recommended: the rule names what this spec counts. (b) leave: "the sessions its own journal names" read as covering marks (a later reader may refuse marks as spend).
- F6 start load (RULES Writing factory code: added text removes at least as much). (a) the TICKET constants (about 0.9 KB) and the stage clause (about 0.1 KB per stage block; both estimates) recorded on the `context.py` row of forge/mechanisms.json at C3-2's build, as the free-path spec did for `path_line`; recommended: `stage_start_load` is unset, no threshold to compare yet. (b) cut an equal amount from the `--free` text now (no candidate found).
- F7 `--new` on launched starts. (a) on any `start` (m31; recommended: one numbering road, W-542PKP); (b) `--route none` only; (c) none: a flow's number stays the caller's.

## 5. Small choices closed by the designer

- Request ids `FREE-<n>`, global, so a refile keeps its id.
- The open-stories list prints only for an assigned number; 20 lines; a goal by its first 120 characters and row id.
- `--free`'s knowledge block stays story-less with a ticket (K17's bytes kept); the agent reads the story's values with `FACTORY_STORY` (C3-6).
- A piece goes to its closing `stage_mark`'s stage, else the open request, else `unstaged`; one `path_end` ends whatever is open in its session.
- Pieces count no turns (TURN UNIT is a launch figure); the ticket total's time sums rows (A30's wall stays in the story view).
- A number equal but for case to a story takes its spelling (one story on any file system).
- A refile copies the request's lines, so the view reads one journal per story.
- Stage marks only on `route: none`: a launched route's stages are bounded by its launches.

## 6. Reading trail

Read: the plan v1, the gaps r2 spec, part3 C3-2, part3b C4-6 and C4-9, factory/RULES.md, whole; C3-3, C4-1, C4-5 heads, keys and tests; C4-15 Delivers 1-3; frame section 1 and 2f; craft-pages.yaml `path_line`, `entry_line`; the free-path card-edits spec E; FACTORY.md free-request lines; dispatch.py READER_ROOTS, RECORDS; lt/apply.py, td-1/witness.py.
Greps: every OLD of section 2 with `-o` over its file, 1 each; part4 `usage_stream` (A1); the card-local key ids above; W-541PKP..W-545PKP in owner-words.yaml, L-430PKP in worklist.yaml; `LOCAL-` in part2 C0-2 and part3b C4-7; the sibling specs' E keys for the touched OLDs: none removed.
Not read: A1, A30 beyond Grep lines; C4-13 beyond the entry line.
Run by the Lead (scratch build): apply.py "applied 30"; witness PASS on the build, FAIL on HEAD; the landed specs' witnesses (gaps r2, knowledge area, launch-text form, c04 arms, comparison, stand substitution, page self-check, free-path blocks) PASS on the build; `wc -c` under 40,000.
