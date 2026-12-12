# Spec: cost per ticket -- flow stages and free requests under one ticket (L-430PKP; t-10226PKP r1)

Intent: time and tokens seen per ticket whole, per flow stage and per free request about the same task (W-541PKP, W-542PKP). Brief: forge/specs/20261212-cost-per-ticket-plan.md v1, approved W-545PKP; owner answers W-543PKP (the agent matches and says so in chat, the person corrects; a question when unsure stops nothing), W-544PKP (one free request = from the `factory context --free` call to the path line). Doc-only: OLD/NEW pairs (form of forge/specs/20261212-launch-text-gaps-r2-spec.md section 3) on part3 (t), part3b (m), the frame (f); one line of factory/RULES.md by node N-R. English ASCII, LF.

designer: this file (r1, t-10226PKP; r0 t-10223PKP; for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (spec fix round, no card carry).

## Revision r1

Review forge/specs/reviews/20261212-cost-per-ticket-review.md (t-10225PKP); rulings: forge/specs/20261212-page-specs-lead-rulings.md, cost per ticket, last bullet. Section 1 touched: a full rewrite; pairs not named here keep r0's bytes; findings 1-10 take the critic's texts, a wording beyond them is an r1 line of section 5.
- 1 -> t52, m35, m36, m37, m39, m40 (K9, K11), m42 -> 2, E.
- 2 -> m39, m40 (K11), m42 -> 2, E.
- 3 -> m39, m44, m45, m46, f31 -> 2, E.
- 4 -> t51, m39, m40 (K9), m42, m44, m45 -> 2, E.
- 5 -> t51, t52, t55, t56 -> 2, E.
- 6 -> t52, m39, m40 (K10), m42 -> 2, E.
- 7 -> t54 -> 2, E.
- 8 -> m39 COUNTER's own lock (the Lead's ruling) -> 2, E.
- 9 -> m39, t55 -> 2, E.
- 10 -> m38, m40 (K9) -> 2, E.
- 11 -> m47, new (the Lead's ruling: by `--story`) -> 1, 2, E.
- 12 -> node N-R, exact OLD/NEW; F5 -> 1, 4.
- Rulings: F6 and `free agent:` restated with the critic's open-list figure; sections 3 and 6 moved whole to the trail file (section 3); also moved whole, for the cap: r0's revision block and contradictions, the forks' options (section 4 keeps each ruling); "applied 31".

## 1. Scope, nodes, invariants, variety

Goal. Every free request carries a ticket; its bounds and the agent-led path's stage bounds are journal marks, never written inside a launch; the dashboard shows flow stages and free requests under one ticket, each row's usage read from the host profile's session source between its bounds. Code stores the number and the bounds and counts; which task a request belongs to is the agent's judgment (P27).

The walk: number t51, t52, m31, m39; marks t51, t53, t59, m31, m39, m44; matching line t52; correction and view m39, f32; task U m47; the rule N-R.

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory):
- B spec edits (builder). owns: forge/specs/20261125-forge2-light-factory-spec-part3.md (t51-t61: C3-2, C3-3), forge/specs/20261125-forge2-light-factory-spec-part3b.md (m31-m47: C4-1, C4-5, C4-6, C4-7, C4-9), forge/specs/20261125-forge2-light-factory-spec.md (f31-f33: 2f, axis 8).
- W witness (critic): /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged over section E: PASS on the scratch build, FAIL on HEAD; pairs applied by /tmp/claude-0/s/677096537136/scratchpad/l415-1/lt/apply.py, expected "applied 31".
- N-R RULES line (builder; before C4-6's build; review 12, F5 (a)). owns: factory/RULES.md, Measurement and money, first line only. OLD ``a record of what the factory launched --`` NEW ``a record of what the factory launched, or of the marks bounding its free requests and agent-led stages (C4-6) --``. DoD: `grep -cF` OLD 1 before, NEW 1 after; `git diff --stat` RULES.md alone, one line; 0 non-ASCII (C1-2); the report's RULES pass by its heading (COORDINATOR Package changes); the commit's axis block and `tier:` (a mechanism path, COORDINATOR Cost of a mechanism). test: the two `grep -cF` | this node.
- Producers at build: each card's builder by its own `owns:` line -- `context.py` C3-2, `exit_check.py` C3-3, `run_stage.py` C4-1, `host_adapter.py` and `factory/data/hosts/claude-code.yaml` C4-5, `journal.py`, `dashboard.py`, `dashboard.yaml` C4-6, `collect.py` C4-9; task U's prompt naming `U-1`: C4-7's owns (`measure/free-path/`); the `about` words and the chat line: the agent (role).
- R hand pass (the Lead, at build): plan successes 1-3; success 3 read on the session transcript (judgment).
- N-E entry line (only if F2 (a)): builder; owns factory/data/craft-pages.yaml (`entry_line` only), forge/mechanisms.json (the craft-pages row `cost`).

DoD (B): apply.py prints "applied 31", each OLD once before (`grep -cF` on HEAD), each NEW once after; witness PASS over E; `python -B forge/tools/refs.py check` green (NEW texts cite AR-18, C3-1, C3-2, C3-3, C4-1, C4-5, C4-6, C4-9, C4-15, D-41, L-430PKP, W-541PKP..W-544PKP); `git diff --stat` only the three card files; no factory/ byte changed (N-R is its own node); commit text read for Cyrillic.

test: (strongest first) td-1/witness.py over E | this spec E; `python -B forge/tools/refs.py check` | B13; at build the cards' keys C3-2 K20, C3-3 K22, C4-1 K23, C4-5 K9, C4-6 K9-K12, C4-9 K15 | their cards; R | plan successes 1-3.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check:
- P31 one road: one mark function `journal.mark` holding every writer's story and launch-env rule (`write` refuses marks), one NUMBER RULE, one counter writer, one numbering road (`context --free`, `start --new`, `request --new`), one refile verb for her correction and the agent's match, one view for flow and free (W-542PKP) -> m38, m39, m31, t51 (K9, K10, K12).
- D-41, frame 2f: a mark is a measurement, no `launches` row, no gate reader, none in a launch env -> f31, m39 (K9).
- AR-13: open stories read records through `record.load` -> m39.
- AR-18: `exit_check` stdout and exit unchanged by its mark -> t59 (K22 byte-equality).
- RULES Contracts (stdout a contract): `--free` stdout gains the TICKET block; its one reader is the agent, no code parses it -> t51, t52.
- RULES Measurement and money: unknown -> `unmeasured`, never 0; an unknown session never merged across stories; an overlap, a doubled token or two open sessions -> `unmeasured`/`unknown` (m35, m39); a measurer gets a test (K9, K11); "what the factory launched" -> N-R.
- RULES Identity: one NUMBER RULE wherever an id enters, no folder before it passes, case-folded to the existing spelling; a wrong filing has its way out (`journal request --to|--new`); a broken counter is rebuilt -> t51, m39.
- RULES One artifact, one writer: `counters.json` under its own lock and every journal line through `journal.py`'s library, marks by `journal.mark` alone -> m38, m39.
- RULES Text shown to a person -> F4; Writing factory code (start load) -> F6; factory/ (N-R): C1-2, Package changes, mechanism path -> N-R's DoD.
- P18, F7: no money in any new line or file (K3 kept). P8: marks and counter only under the clone's own `work_root`; an id off the rule makes no folder (K9, K15).

Checks added or altered (owner, class): the new keys above, all data (C3-2 K20 and C4-6 K9 shape; C4-5 K9 xref; the rest presence, C4-6 also xref); the match and chat line: judgment, the agent's, accepted by the person in chat (P27; read at R). No safety check changes.

Direction of error. `exit_check.py` and `collect.py path` take a more consequential role (a journal write): each keeps its own result (verdict, path file) when the write fails or is refused. Spans err toward `unmeasured` over a guess, and one turn early at each bound (the turn that ran a marking command counts before it). The number errs toward one story (case-folded). Adversarial inputs: `../x`, a control byte, a newline as `--story` or `FACTORY_STORY` -> refused (C4-15 segment), no mark, no folder; `FACTORY_STORY=<another ticket>` on `collect path` -> the end mark lands there (a measurement; no right gained); a launch env -> no mark; two sessions on one ticket -> pieces per session, none twice (`printed_token`: `unknown: two open sessions`); a token line in two transcripts -> `unknown`; a hand-edited transcript -> wrong figures, no gate reads them (D-41); a secret in `--about` -> packed under `collect.py`'s redaction as record text is (C4-9 K3).

Variety walk (frame section 1):
- axis 6: held by role|default -- the ticket number is her word in any tracker form, never parsed; none -> `LOCAL-<n>`; no path segment -> refused, door the agent takes.
- axis 8: held by table -- profile `session_from` and transcript place (m34, f33); unknown -> tokens `unmeasured`, time from the marks.
- axis 10: held by role -- the chat line in her chat language, the agent's words.
- axis 11: held by table -- a stage row sums its group launches as By agent counts them.
- axes 1-5, 7, 9, 12, 13: variety: none -- package-internal measurement, one form for every project (P31).

project differs: ticket number -> her number in her form, else `LOCAL-<n>`, a default: her word for another form is a knowledge entry the agent follows by naming the number itself (`--story`); counter and journal places -> n/a -- package-internal (under `work_root`, moved by key); session usage -> the host profile (axis 8), unknown -> `unmeasured`; open-stories list length -> n/a -- package-internal (the brief's size; the rest by `dashboard.py --all`); the chat line -> her language, the agent's words.
free agent: no -- a free agent counts nothing about itself and files no work under a ticket; outside a flow this gives the free request a number at its one call, the open stories, one chat line and one refile verb; cost: two journal lines per request, one per exit check on the agent-led path, about 0.9 KB of constants in the `--free` text and, when assigned, up to 20 open-story lines at up to about 150 B (about 3 KB more; the critic's figure) (estimates, not verified).

Contradictions in the brief (r0's text whole in the trail): `usage_stream` names no session -> m34 (F3); FREE PATH "writes nothing" -> t51, t54; RULES "what the factory launched" -> N-R (F5); one question form -> F4; `entry_line` is data -> F2 (N-E); `LOCAL-1` is the forge's MyBooks story -> m47; a `--free` re-read splits a request -> t51, t52 (`--request`).

## 2. Card edits

Form as forge/specs/20261212-launch-text-form-spec.md section 3: OLD verbatim inside one line, hitting once on HEAD after the gaps r2 pairs (merge dc3ad0da); NEW replaces it ("NEW: OLD + x" is OLD, one space, x); a space just inside a double-backtick delimiter is not part of the text.

t51 C3-2 FREE PATH number, start mark, reprint (W-542PKP, W-544PKP; review 4, 5). OLD ``run by the agent (no story, stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes nothing:`` NEW ``run by the agent as `context.py --free [--story <id>] [--about "<a few words>"] [--request <FREE-n>]` (no stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes only its START MARK (L-430PKP; W-544PKP: one free request is one piece of work, from this call to the path line), one `free_start` line through `journal.mark` (C4-6 MARKS) in its ticket's journal: `--story <id>` (her number in her form, or the open story the agent matched), else `FACTORY_STORY`, each by the NUMBER RULE (one path segment as C4-15 stores it, else refused, door "name the number with `-` in place of `<char>`, or omit `--story`"; equal but for case to an existing story -> that story's spelling; a `LOCAL-<n>` no story holds -> refused, door "omit `--story`: the factory assigns the next number"), else the next `LOCAL-<n>` (C4-6 COUNTER; W-542PKP), its request id `FREE-<n>` from the same counter; the counter busy past its wait -> the text with the line `ticket: not assigned: counter busy -- run factory context --free again` and no mark, exit 0; `--request <FREE-n>` reprints a request its ticket's journal holds, no mark, no number taken, else refused, door "`dashboard.py --story <id>` lists a story's requests":``

t52 C3-2 FREE PATH tool lines and TICKET block (W-542PKP, W-543PKP; review 1, 5, 6). OLD ``then the tool lines needing no story (`knowledge.py get`, `list`, `applicable`, `set`, `add`, `stale`; `collect.py path`, C4-9; `run_stage.py start` for a flow, C4-1).`` NEW ``then the tool lines (`knowledge.py get`, `list`, `applicable`, `set`, `add`, `stale`; `collect.py path`, C4-9; `journal.py request`, C4-6; `run_stage.py start` for a flow, C4-1), then the TICKET block (L-430PKP; W-542PKP, W-543PKP), each line a `context.py` constant filled from data: `ticket: <id> (<named|assigned: no number was named>)`; `request: <FREE-n>, started <at>` (its whole line the session token, C4-5 `printed_token`; a reprint prints `request: <FREE-n>, reprinted`); `about: <words, or none given>`; the story line "Name this ticket on every factory command (`FACTORY_STORY=<id>`), the path line at the end included: that is how this request's time and tokens are counted under its task. To read this text again, `factory context --free --request <FREE-n>`: a new call starts a new request."; when assigned, `open stories (newest first, <k> of <m>; the rest: factory dashboard --all):` and one line per open story, `<id> (<its last activity, UTC date>): <about>` (C4-6 OPEN STORIES), or `open stories: none`; then the match line "Match this request with the open stories by what it asks: if it continues one of them, or the person named its number, file it there: `factory journal request --id <FREE-n> --to <id>` (with `--about` and a few words when about is none), or `--new` when she says it is a new task. Then tell the person in one chat line, in her language, which task you filed it under and why, or that it is a new task and its number. If you cannot tell, ask her in that same line and go on working meanwhile; her answer, or her correction at any later time, is filed the same way."``

t53 C3-2 LAUNCH TEXT stage block (plan success 2). OLD ``(and `--when after_critic` where the row holds after_critic ids), then,`` NEW ``(and `--when after_critic` where the row holds after_critic ids) and the clause `; run it when the stage's work is done: its run also bounds this stage's time and tokens` (C3-3 STAGE MARK; L-430PKP), then,``

t54 C3-2 K17 (review 7). OLD ``writing no file;`` NEW ``writing nothing but its `free_start` line (its story folder when absent) and the counter (K20);``

t55 C3-2 keys (review 5, 9). OLD ``with no travelling finding the brief holds no TRAVEL block.`` NEW: OLD + ``K20 TICKET (L-430PKP): `--free` with no `--story` beside PROJ-3 (a record, a live goal) and LOCAL-1 (a journal only) -> `ticket: LOCAL-2 (assigned: no number was named)`, `request: FREE-1, started <at>`, the story line, the list naming PROJ-3 with its goal and LOCAL-1 with its about words, not LOCAL-2, the match line, one `free_start` line in LOCAL-2's journal, no record; `--story PROJ-3` -> `ticket: PROJ-3 (named)`, no list, the line in PROJ-3's journal; `--story proj-3` -> PROJ-3; `FACTORY_STORY=PROJ-3` alone -> PROJ-3 (named); `--story a/b`, `--story LOCAL-9` (none), `FACTORY_STORY=../x` -> refused with their doors, no line, no folder; a second call -> `FREE-2`; `--request FREE-1` under LOCAL-2 -> `request: FREE-1, reprinted`, no line, the counter unchanged; `--request FREE-9` -> refused; a launch env -> refused, no line; counter busy -> the not-assigned line, no mark, exit 0.``

t56 C3-2 test. OLD ``no load line and no empty TRAVEL block on the brief} (K19) | L-415PKP;`` NEW: OLD + ``ticket {assigned with the list and without its own ticket, named with none, `FACTORY_STORY`, a case-folded number, no path segment, an unheld `LOCAL-<n>`, a second call, a reprint, a launch env, a busy counter} (K20) | L-430PKP, W-542PKP, W-544PKP;``

t57 C3-2 LAUNCH TEXT purpose constant. OLD ``run_stage start `start a flow when the request fits a whole flow`;`` NEW: OLD + ``journal request `file this free request under another task, or add its words`;``

t58 C3-2 project differs. OLD ``context file path -> n/a -- package-internal.`` NEW: OLD + ``A free request's ticket -> the person's number in her form (axis 6; no key form parsed), else `LOCAL-<n>`, a default: her word for another form is a knowledge entry the agent follows by naming the number itself (`--story`); the open-stories list's length -> n/a -- package-internal (the brief's size; the rest by `dashboard.py --all`).``

t59 C3-3 CLI stage mark (plan success 2). OLD ``caller the agent after its last outward write on the agent-led path, C4-1; K21);`` NEW: OLD + ``STAGE MARK (L-430PKP; plan success 2): on a record whose header `route` is `none` (the agent-led path, C4-1: no launch bounds its stages), each `--when exit|after_critic` run appends one `stage_mark` (`stage`, `group`, `when`, `result` `met|debts|unknown`) through `journal.mark` (C4-6 MARKS) after it computes and before it prints; stdout and exit unchanged (AR-18); the journal not writable -> one stderr line `stage mark not written: <why>`, the result unchanged (a measurement never changes a verdict); any other route writes none (its launches bound its stages, C4-6);``

t60 C3-3 keys. OLD ``no `outward_writes` or `delivery` row -> met.`` NEW: OLD + ``K22 STAGE MARK (L-430PKP): a `route: none` record following `story`: `--stage sources --when exit` with a debt -> one `stage_mark` line (`sources`, `exit`, `debts`) with `at` and `session`, stdout byte-equal to the same run with the journal unwritable; then met -> a second line `met`; a `route: story` record -> no line; journal unwritable -> the stderr line, result and exit unchanged.``

t61 C3-3 test. OLD ``(K21) | W-523PKP;`` NEW: OLD + ``stage mark {agent-led debts then met, a launched route, journal unwritable} (K22) | L-430PKP;``

m31 C4-1 path start and `--new` (W-542PKP). OLD `` `start --story <id> --route none [--follows <route id>] --mode <m>`: the agent-led path:`` NEW: OLD + ``(L-430PKP) the start appends one `path_start` mark (`route`, `follows`; C4-6 MARKS) through `journal.mark` and prints `path start: <story> <at>`, this path's first bound, so each stage's time and tokens are told apart by the `stage_mark` lines its exit checks write (C3-3 STAGE MARK); on any route `--new` in place of `--story <id>` takes the next `LOCAL-<n>` (C4-6 COUNTER; W-542PKP), printed as the story's id;``

m32 C4-1 keys. OLD ``written at `report` -> no shortfall (A3 edges).`` NEW: OLD + ``K23 PATH START (L-430PKP): `start --story S --route none --follows story` -> one `path_start` line in S's journal with `at` and `session`, a second `start` in another session a second line; `start --new --route story` -> the next `LOCAL-<n>`, the counter advanced once; `--route story` -> no `path_start`.``

m33 C4-1 test. OLD ``the launch env's `PATH` starts with the running executable's folder | C1-8.`` NEW: OLD + ``path start {route none with and without `--follows`, a second session, `--new`, a launched route} (K23) | L-430PKP, W-542PKP.``

m34 C4-5 profile field (F3). OLD ``, `model_rank` (A13) and a transcript place (C4-9);`` NEW ``, `model_rank` (A13), a transcript place (C4-9) and `session_from` (L-430PKP: how a command run inside the person's own session learns that session: `env:<variable>`, or `printed_token` -- the session is the transcript in the transcript place holding the token a start mark printed (C4-6 MARKS) --, or `unknown: <what was tried>`; claude-code's value written at this card's build after one measurement of the harness, never guessed); the transcript place is then also the session's usage source, per record with its time (C4-6 SESSION SPANS);``

m35 C4-5 host_adapter (review 1). OLD ``; `render(verdict)` for the host; `launch_line(...)`;`` NEW: OLD + `` `session_of(profile, token=None)` (the session by `session_from`; under `printed_token` the one transcript holding the whole line the start mark printed, `request: <FREE-n>, started <at>` or `path start: <story> <at>`; none or more than one -> `unknown: <why>`) and `session_usage(profile, session, from, to)` (tokens by model with the cache split over the session's usage records whose time `t` holds `from <= t < to`, by the same parse as a launch's usage; unreadable or none -> `unmeasured: <why>`, never 0; L-430PKP);``

m36 C4-5 keys (review 1). OLD `` `stdin` with a `{prompt}` -> refused at load naming the field.`` NEW: OLD + ``K9 SESSION (L-430PKP): `session_from: env:S`, S set -> `session_of` its value, unset -> `unknown: S not set`; `printed_token` with the line `request: FREE-3, started <at>` -> the one transcript holding that whole line, none -> `unknown: token not found`, two -> `unknown: token in 2 transcripts`, one holding only `FREE-30`'s line -> not taken; `session_usage` over records at 10:00, 10:05, 10:10 with `from` 10:00, `to` 10:10 -> the first two summed; an unreadable transcript -> `unmeasured: <why>`.``

m37 C4-5 test. OLD ``an empty `command_root`: the quoted absolute path} | C1-8.`` NEW: OLD + ``session {env set and unset, a printed token found, not found and in two transcripts, a window over three records, unreadable} (K9) | L-430PKP.``

m38 C4-6 kinds (review 10). OLD ``(A29)); token and turn fields`` NEW ``(A29)); mark lines `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end` (MARKS below; written by `journal.mark` alone, `write` refuses them); token and turn fields``

m39 C4-6 marks bullet (W-541PKP..W-544PKP; review 1-6, 8, 9). OLD ``- Measurement witness: trace one long launch and two short relaunches from raw usage to their rows and totals.`` NEW: this bullet, then that line unchanged on the next line: ``- MARKS, COUNTER, OPEN STORIES, SESSION SPANS, TICKET VIEW (L-430PKP; W-541PKP, W-542PKP, W-544PKP; forge/specs/20261212-cost-per-ticket-spec.md). MARKS: one function, `journal.mark(story, kind, fields)`, appends every mark: with a launch env (`FACTORY_KIND` set) it writes none (a launch is bounded by its `launch` event), the caller's result unchanged; it resolves the story by C3-2's NUMBER RULE (one C4-15 segment, else refused with its door, nothing written; equal but for case -> that story's spelling; a number this call took from the COUNTER is held); only `free_start` and `path_start` make an absent story folder and `runs/`, never a record; any other kind on an absent story -> not written, `<kind> not marked: no story <id>`; it adds `at` (UTC), `by` `session` and `session` (`host_adapter.session_of`, C4-5; under `printed_token` a start mark stores `session: token:<its printed line>` and a later mark `session: from start`, resolved when SESSION SPANS reads them: the token by `session_of`, a later mark to the session of its story's start marks open at its `at`, open in two or more sessions -> `unknown: two open sessions on <story>`); kinds `free_start` (`request`, `about`, `ticket` `named|assigned`; `context.py --free`, C3-2), `free_about` and `free_moved` (`journal.py request`), `path_start` (`run_stage.py start --route none`, C4-1), `stage_mark` (`exit_check.py`, C3-3), `path_end` (`collect.py path`, C4-9); a mark is a bound, never a launch: no `launches` row, no gate reads it (D-41). `journal.py request --id <FREE-n> [--to <story>|--new] [--about <words>]`, the story it is under from `FACTORY_STORY` (W-543PKP: the agent's own match, or her answer or later correction, judged by the agent from her words; code reads none): `--to` -> one `free_moved` line there and, in the target's journal (its folder made when absent), a copy of each line of that request with `moved_from` and its own `at`, so each journal stays whole; `--new` -> the next `LOCAL-<n>` (COUNTER), then as `--to` that story, the print naming it; `--about` -> one `free_about` line where it is held; prints `request <FREE-n> filed under <story>; name it on your commands: FACTORY_STORY=<story>`; `--to` the same story -> nothing written, exit 0; `FACTORY_STORY` and `--to` held to the NUMBER RULE; no `FACTORY_STORY`, a launch env, or an id that journal does not hold (or holds moved out) -> refused, door "the story `context --free` printed it under, or its later `--to`; `dashboard.py --story <id>` lists a story's requests"; none of `--to`, `--new`, `--about` -> exit 2. COUNTER: `<work_root>/counters.json` (`story`: the last `LOCAL-<n>`; `request`: the last `FREE-<n>`), its one writer this library, under its own lock `<work_root>/counters.json.lock`, by C3-1's lock and wait (`record_lock_wait_s`); each number taken once; a `LOCAL-<n>` whose folder exists -> the next n; unreadable -> rebuilt from the highest `LOCAL-<n>` folder and `FREE-<n>` in the journals, the caller printing `counter rebuilt`. OPEN STORIES (`journal.open_stories()`, printed by C3-2's TICKET block): every story under `stories/` but one whose record is done (its route's last stage `exited`, or `stopped`, through `record.load`, C3-1) or that holds no record and only requests moved out, the calling request's own ticket left out; newest activity first, 20 printed with `<k> of <m>`; each with its record's live `understanding.goal` (row id, first 120 characters, `...` marking a cut), else its latest `about`, else `no words recorded`; an unreadable record or journal -> listed with `unreadable: <file>`. SESSION SPANS: the marks of every story journal, grouped by `session`, ordered by `at` (never by line); each piece from one mark to the next goes to one row: the stage of a closing `stage_mark`; else the free request open in that session (its `free_start` not yet followed by a `path_end` or another `free_start`); else the open agent-led path's row `unstaged`; else none; a moved request's pieces to the story its last `free_moved` names; per piece wall time and `host_adapter.session_usage(profile, session, from, to)` (C4-5), so no token counts twice; a piece counts no turns (the row says so); a session `unknown: <why>` -> tokens `unmeasured: <why>`; its marks group by story journal, and a piece there while two free requests, or two agent-led paths, are open in that journal -> time `unmeasured: overlapping`, else time from the marks; a request with no end -> `open`, figures to the read moment. TICKET VIEW: `dashboard.py --story <id>` adds the view `ticket` (a `dashboard.yaml` row): a row per stage (its launches as By agent counts them, or its agent-led pieces), a row per free request filed there (`FREE-n`, about, start, end or `open`, `moved from <story>` where so), a line per request moved out (`FREE-n moved to <story>`, no figures), then the ticket total (time summed over rows, tokens by model), partial naming each row it lacks (K7); `--all` prints it per story.``

m40 C4-6 keys (review 1-6, 8, 10). OLD ``the total naming 2 launches of unknown unit.`` NEW: OLD + ``K9 MARKS (L-430PKP): each of the six kinds -> its line with `at`, `session`, `by`; no story folder -> `free_start` makes it and `runs/`, no `record.yaml`, `stage_mark` -> `stage_mark not marked: no story <id>`, nothing made; `../x` -> refused, nothing made; `proj-3` beside PROJ-3 -> PROJ-3's journal; a launch env -> no line, the caller's result unchanged; `journal.py write --event stage_mark` -> refused; under `printed_token` a `free_start` holds `session: token:<its line>`, a later `stage_mark` `session: from start`; a mark adds no launch (K7 unchanged). K10 COUNTER AND REQUEST: two `--free` calls at once -> `LOCAL-1`, `LOCAL-2` and `FREE-1`, `FREE-2`, none twice (the counter's own lock); a `LOCAL-2` folder present -> `LOCAL-3`; a broken `counters.json` -> rebuilt, `counter rebuilt` printed; `FACTORY_STORY=LOCAL-2 journal.py request --id FREE-2 --to PROJ-3` -> `free_moved` in LOCAL-2, its `free_start` (and `path_end`, if written) copied into PROJ-3 with `moved_from: LOCAL-2` and the original `at`; then `--to PROJ-4` under PROJ-3 -> PROJ-4 holds it; `--new` under PROJ-4 -> `free_moved` in PROJ-4, the copies in the next `LOCAL-<n>`, printed; `FREE-9` -> refused with its door, nothing written; `--about` alone -> one `free_about` line. K11 SESSION SPANS: S1 `free_start` FREE-1 09:00, `path_start` 09:10, `stage_mark` sources debts 09:20, sources met 09:30, product met 09:50, `path_end` 10:00; S2 `free_start` FREE-2 10:05, `path_end` 10:15; one usage record a minute -> FREE-1 09:00-09:10 and 09:50-10:00, sources 09:10-09:30, product 09:30-09:50, FREE-2 10:05-10:15, tokens summing to the fixture's, none twice; S1 `unknown: S not set` -> times kept, tokens `unmeasured`, total partial; FREE-2 with no `path_end` -> `open`; two unknown sessions, FREE-1 on PROJ-3 09:00 and FREE-2 on PROJ-4 09:05, `path_end`s 09:30 and 09:40 -> 30 and 35 minutes; both on PROJ-3 -> the pieces while both are open `unmeasured: overlapping`; under `printed_token` S1 `path_start` PROJ-3 09:10, S2 `free_start` PROJ-3 09:15, S1 `stage_mark` 09:30 -> that mark `unknown: two open sessions on PROJ-3`, S2's 09:15-09:30 never stage time. K12 TICKET VIEW: `--story PROJ-3` over launches `tests/B/1` (cut), `tests/B/2`, `tests/B/3` and requests FREE-1 (named), FREE-2 (moved from LOCAL-2) -> the stage rows as K7 counts them, two request rows with about, start, end, time, tokens, FREE-2 `moved from LOCAL-2`, the total partial naming `tests/B/1`; `--story LOCAL-2` -> `FREE-2 moved to PROJ-3`, no figures; `--out` no money key (K3).``

m41 C4-6 edges. OLD ``a `launch` event with no `turn_unit` (written before the field) -> read `unknown: not recorded`, a value of its own (TURN UNIT).`` NEW: OLD + ``Marks (L-430PKP): a moved copy older than the journal's last line -> placed by its `at`; two marks with one `at` in one session -> line order; a `stage_mark` naming a stage outside the record's route -> its own row, named; a usage source unreadable -> that piece `unmeasured: <why>`, its row partial; one session in two stories' journals -> its pieces split between them by the marks, none twice; a usage record on a bound -> the later piece (`from <= t < to`), so the turn that ran a marking command counts before the mark.``

m42 C4-6 test. OLD ``-> two figures} (K8) | walk t-10049PKP F3, frame 2f INVARIANT.`` NEW: OLD + ``marks and requests {six kinds, a new story folder, an absent story, `../x`, a case-folded id, a launch env, `write` refused, concurrent numbers, a held folder, a broken counter, a move and a second move, `--new`, an unknown id, `--about` alone} (K9, K10) | L-430PKP, W-542PKP, W-543PKP; session spans {closing marks, two sessions, an unknown session, two unknown sessions on two stories and on one, two open sessions under `printed_token`, an open request} (K11) | W-541PKP, W-544PKP; ticket view {stage and request rows under one story, moved in and out, a partial total} (K12) | W-541PKP, W-542PKP.``

m43 C4-6 project differs. OLD ``money -> only at display from `--rates` (P18);`` NEW: OLD + ``the ticket number -> C3-2's (her form, else `LOCAL-<n>`); a session's usage -> the profile's `session_from` and transcript place (axis 8), unknown -> `unmeasured`, time still from the marks;``

m44 C4-9 path end (W-544PKP; review 3, 4). OLD ``, `kind` from the launch env, else `--story`, else null;`` NEW: OLD + ``with a story (`FACTORY_STORY` from the session's own prefix, else `--story`) and no launch env the call then appends one `path_end` mark (`path_file`: the file it wrote) through `journal.mark` (C4-6 MARKS), the end bound of a free request or an agent-led path (W-544PKP; L-430PKP); no story or a launch env -> no mark, the file as before; the mark refused (C3-2's NUMBER RULE, no such story) or the journal not writable -> the file kept, the line `path end not marked: <why>`, exit 0;``

m45 C4-9 keys (review 3, 4). OLD ``no `collect/paths/` (an older release) -> packed without, summary `paths: none`.`` NEW: OLD + ``K15 PATH END (L-430PKP): `FACTORY_STORY=LOCAL-2 collect.py path` -> the file and one `path_end` line in LOCAL-2's journal naming it; no story -> the file, no line; a launch env -> the file, no line; `FACTORY_STORY=../x` or a story with no folder -> the file, `path end not marked: <why>`, no folder, exit 0; journal unwritable -> the file, `path end not marked`, exit 0.``

m46 C4-9 test. OLD ``path line {three steps by id, two in one second, unknown action or page, no steps, packed and redacted, no folder} | K14, W-522PKP;`` NEW: OLD + ``path end {a story, none, a launch env, a refused id, journal unwritable} | K15, L-430PKP;``

m47 C4-7 task U's ticket (review 11). OLD ``a new free request on MyBooks outside LOCAL-1 (Q1 (a); A30 (d)'s `generality not measured` line stays)`` NEW: OLD + ``-- its prompt, the same in both arms, names its ticket `U-1`, so the C agent files it by `context --free --story U-1` (C3-2; L-430PKP) and the clone's counter never hands it `LOCAL-1`, the MyBooks story's name --``

f31 frame 2f event (review 3). OLD `` `docs_given` (id, bytes; `ask.py`).`` NEW: OLD + ``Marks (L-430PKP; C4-6 MARKS): `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end`, each with `at` and `session` (the session the profile's `session_from` names, C4-5, or `unknown: <why>`): the bounds of a free request (W-544PKP) and of an agent-led stage, usage measured between them; a mark is never a launch, none is written inside a launch env, and no gate reads it (D-41).``

f32 frame 2f reader. OLD ``rework after critic, time per story and stage; money: factory at display (F7);`` NEW ``rework after critic, time per story and stage, and per ticket its flow stages and free requests together (C4-6 TICKET VIEW; W-541PKP, W-542PKP); money: factory at display (F7);``

f33 frame variety axis 8. OLD ``launch unproven or stale -> the agent-led path (C4-1).`` NEW: OLD + ``A session's usage between two marks (a free request, an agent-led stage): profile `session_from` and its transcript place; unknown -> `unmeasured: <why>`, time from the marks (C4-6 SESSION SPANS).``

## E. Acceptance keys

td-1/witness.py: `present` case-insensitive, `gone` exact. No factory/ file is keyed: B changes none (N-R has its own check). Landed specs' keys these OLDs touch are kept (the trail, readers).

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
    "else `FACTORY_STORY`, each by the NUMBER RULE",
    "`--request <FREE-n>` reprints a request its ticket's journal holds",
    "`set`, `add`, `stale`; `collect.py path`, C4-9;",
    "(its whole line the session token",
    "a new call starts a new request.",
    "or `--new` when she says it is a new task",
    "(C3-3 STAGE MARK; L-430PKP)",
    "writing nothing but its `free_start` line (its story folder when absent) and the counter (K20);",
    "K17 FREE PATH: `context.py --free` with no launch env prints",
    "not LOCAL-2, the match line",
    "`request: FREE-1, reprinted`",
    "a reprint, a launch env, a busy counter} (K20)",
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
    "on any route `--new` in place of `--story <id>` takes the next `LOCAL-<n>`",
    "K23 PATH START (L-430PKP)",
    "} (K23) | L-430PKP, W-542PKP.",
    "a transcript place (C4-9) and `session_from` (L-430PKP:",
    "`session_of(profile, token=None)`",
    "`unknown: token in 2 transcripts`",
    "in two transcripts, a window over three records, unreadable} (K9) | L-430PKP.",
    "(A29)); mark lines `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end` (MARKS below; written by `journal.mark` alone, `write` refuses them); token and turn fields",
    "- MARKS, COUNTER, OPEN STORIES, SESSION SPANS, TICKET VIEW (L-430PKP;",
    "- Measurement witness: trace one long launch",
    "(`FACTORY_KIND` set) it writes none",
    "by C3-2's NUMBER RULE (one C4-15 segment",
    "`session: token:<its printed line>`",
    "`unknown: two open sessions on <story>`",
    "`--new` -> the next `LOCAL-<n>` (COUNTER), then as `--to` that story",
    "under its own lock `<work_root>/counters.json.lock`",
    "the calling request's own ticket left out",
    "time `unmeasured: overlapping`",
    "`journal.py write --event stage_mark` -> refused",
    "`--new` under PROJ-4",
    "that mark `unknown: two open sessions on PROJ-3`",
    "Marks (L-430PKP): a moved copy older than the journal's last line",
    "two open sessions under `printed_token`, an open request} (K11)",
    "the ticket number -> C3-2's",
    "(`FACTORY_STORY` from the session's own prefix, else `--story`) and no launch env",
    "`FACTORY_STORY=../x` or a story with no folder",
    "a refused id, journal unwritable} | K15, L-430PKP;",
    "names its ticket `U-1`",
    "(6) PATH LINE (W-522PKP;"
  ],
  "gone": [
    "`model_rank` (A13) and a transcript place (C4-9);"
  ]
},
"forge/specs/20261125-forge2-light-factory-spec.md": {
  "present": [
    "none is written inside a launch env",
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

Moved whole, with the r1 readers (the dispatch's lines answered, factory/RULES.md for N-R, the C4-7 text for m47, blind spots), to forge/specs/recon/20261212-cost-per-ticket-trail.md.

## 4. Forks

Each with its options, moved whole to forge/specs/recon/20261212-cost-per-ticket-trail.md (r1, for the cap). All seven ruled (a) (the rulings file); no new fork in r1. F1 the number at the one `--free` call, a later match or her correction refiled by `journal.py request` (t51, t52, m39); F2 node N-E; F3 profile `session_from` (m34, m35); F4 the question inside the chat line, no `ask.py` (t52); F5 node N-R; F6 the start load recorded on the `context.py` row of forge/mechanisms.json at C3-2's build: about 0.9 KB of constants, up to 20 open-story lines at up to about 150 B when assigned (about 3 KB more, the critic's figure), about 0.1 KB per stage block (estimates, not verified); F7 `--new` on any start (m31).

## 5. Small choices closed by the designer

- Request ids `FREE-<n>`, global, so a refile keeps its id.
- The open-stories list prints only for an assigned number; 20 lines; a goal by its first 120 characters and row id.
- `--free`'s knowledge block stays story-less with a ticket (K17's bytes kept); the agent reads the story's values with `FACTORY_STORY` (C3-6).
- A piece goes to its closing `stage_mark`'s stage, else the open request, else `unstaged`; one `path_end` ends whatever is open in its session.
- Pieces count no turns (TURN UNIT is a launch figure); the ticket total's time sums rows (A30's wall stays in the story view).
- A number equal but for case to a story takes its spelling (one story on any file system).
- A refile copies the request's lines, so the view reads one journal per story; `--to` and `--new` make an absent target folder (her new number).
- Stage marks only on `route: none`: a launched route's stages are bounded by its launches.
- r1: under `printed_token` a later mark's session resolves at read, as tokens do (review 1 said "takes"; at write a `free_start` and `path_start` of one session would read as two).
- r1: an overlap is two free requests, or two agent-led paths, never a request and its own path (review 2: "two requests or paths").
- r1: the request line stands alone and a reprint prints `reprinted`, so the token is one whole line, printed once.
- r1: task U's ticket `U-1` (the review's name); N-R's words are F5 (a)'s text fitted to the line.

## 6. Reading trail

Moved whole, with the r1 reads, Greps and size measurement, to the trail file (section 3).
