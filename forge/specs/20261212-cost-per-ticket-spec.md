# Spec: cost per ticket -- flow stages and free requests under one ticket (L-430PKP; t-10240PKP r2)

Intent: time and tokens seen per ticket whole, per flow stage and per free request about the same task (W-541PKP, W-542PKP), on any harness (W-546PKP). Brief: forge/specs/20261212-cost-per-ticket-plan.md v1, approved W-545PKP; owner answers W-543PKP, W-544PKP; the counting scheme W-552PKP. Doc-only: OLD/NEW pairs (form of forge/specs/20261212-launch-text-gaps-r2-spec.md section 3) on part3 (t), part3b (m), the frame (f); one line of factory/RULES.md (N-R); one line of craft-pages.yaml (N-E). English ASCII, LF.

designer: this file (r2, t-10240PKP; r1 t-10226PKP, r0 t-10223PKP; for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (spec fix round, no card carry).

## Revision r2

Rulings: forge/specs/20261212-page-specs-lead-rulings.md, cost per ticket, last two bullets; reviews r0 (forge/specs/reviews/20261212-cost-per-ticket-review.md) and r1 (-review-r1.md). Section 1 touched: a full rewrite; r1's revision block, contradictions and small choices moved whole to the trail file ("r1 text moved in r2"), with r2's small choices (section 5).
- (1) time by work id (`FREE-<n>`, `PATH-<n>`, `FACTORY_WORK`), WORK SPANS -> t51-t53, t55, t59, t60, m31-m33, m39-m42, m44, m45, f31 -> 1, 2, E.
- (2) tokens by a mark's printed line; `transcript_env` a shortcut; no transcript -> `unmeasured` -> m34-m37, m39-m43, f33 -> 2, E.
- (3) r0 1, r0 2 -> gone at the root: no mark needs a session; two works never share a piece -> m35, m36, m39, m40.
- r0 4 -> m31, K23 (the r1 critic's text) -> 2, E. r1 N1 -> m39 copy road, K10. r1 N2 -> t59, m44, K22, K15. r1 N3 -> t52 -> 2, E.
- W-552PKP (4) reviewer -> `journal.py join`: t52, t57, m38-m40 -> 1a, 2, E. (5) one reader `read_transcript` for L-437PKP -> m35.
- free PDCA spec -> 1a; F8-F10 -> 4. HEAD drift: m46's OLD re-read at HEAD 26624896 -> 2. Nodes as cards; N-E stands (F2 (a)) -> 1.

## 1. Scope, nodes, invariants, variety

Goal. Every free request carries a ticket and a work id; the bounds of a free request, of an agent-led path's stages and of a reviewer's work are journal marks naming their work, never written inside a launch; the dashboard shows flow stages and free requests under one ticket. Time is paired by work id; tokens are read from the transcript holding the marks' printed lines, `unmeasured` where none is readable. Code stores numbers and bounds and counts; which task a request belongs to and whom it names as a reviewer is the agent's judgment (P27).

The walk: number t51, t52, m31, m39; work id and marks t51, t53, t59, m31, m39, m44; transcript reader m34-m37; reviewer t52, t57, m39; matching line t52; correction and view m39, f32; task U m47; the rule N-R; the entry line N-E.

Nodes (work-list cards; disjoint owns; paths from /home/user/Forge2-for-QAFactory):
- B card edits (builder). owns: forge/specs/20261125-forge2-light-factory-spec-part3.md (t51-t61: C3-2, C3-3), forge/specs/20261125-forge2-light-factory-spec-part3b.md (m31-m47: C4-1, C4-5, C4-6, C4-7, C4-9), forge/specs/20261125-forge2-light-factory-spec.md (f31-f33: 2f, axis 8). DoD: on a scratch copy /tmp/claude-0/s/677096537136/scratchpad/l415-1/lt/apply.py prints "applied 31", each OLD once before (`grep -cF` on HEAD), each NEW once after; /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py PASS over E on the build, FAIL on HEAD; the landed specs' witnesses PASS on the build; `python -B forge/tools/refs.py check` green (NEW texts cite AR-18, C3-1, C3-2, C3-3, C4-1, C4-5, C4-6, C4-9, C4-15, D-41, L-430PKP, L-437PKP, W-541PKP..W-546PKP, W-552PKP); `git diff --stat` the three card files alone; no factory/ byte; commit text read for Cyrillic. test: witness over E | this spec E; refs.py check | B13. depends: this spec accepted after its re-review; F8 (order with the free PDCA cards).
- N-R RULES line (builder; review 12, F5 (a)). owns: factory/RULES.md, Measurement and money, first line only. OLD ``a record of what the factory launched --`` NEW ``a record of what the factory launched, or of the marks bounding its free requests and agent-led stages (C4-6) --``. DoD: `grep -cF` OLD 1 before, NEW 1 after; `git diff --stat` RULES.md alone, one line; 0 non-ASCII (C1-2); the report's RULES pass by its heading (COORDINATOR Package changes); the commit's axis block and `tier:` (a mechanism path, COORDINATOR Cost of a mechanism). test: the two `grep -cF` | this node. depends: lands before C4-6's build.
- N-E entry line (builder; F2 (a)). owns: factory/data/craft-pages.yaml (`entry_line` only), forge/mechanisms.json (the craft-pages row `cost`). OLD ``factory context --free` (`<system>` as named under`` NEW ``factory context --free` (add `--story <number>` when the person named her task's number, and `--about` with a few words of what she asks; `<system>` as named under``. DoD: `grep -cF` OLD 1 before, NEW 1 after; the file loads as JSON; 0 non-ASCII, LF; the craft-pages `cost` re-measured by command in the same commit (rulings R5); `git diff --stat` the two files alone; RULES pass, axis block and `tier:` as N-R. test: the two `grep -cF` and the JSON load | this node; the page specs' landed witnesses PASS after it. depends: B landed (the flags exist in C3-2 after t51); one writer of the craft-pages `cost` at a time (rulings R1, R5).
- R hand pass (the Lead; an action, rulings S4). moment: after C3-2, C3-3, C4-1, C4-5, C4-6, C4-9 are built; carrier measure/runs/<date>-cost-per-ticket-hand-pass/notes.md: plan successes 1-3 in one session with a readable transcript, then with the transcript place set `unknown` (tokens `unmeasured`, time kept); a free request with one reviewer joined; success 3 read on the transcript (judgment). depends: those builds.
- W is B's check, not a card: the critic runs apply.py and the witness at the plan gate and at B's accept.
- Producers at build, each by its card's own `owns:`: `context.py` C3-2; `exit_check.py` C3-3; `run_stage.py` C4-1; `host_adapter.py` (`read_transcript`) and `factory/data/hosts/claude-code.yaml` C4-5; `journal.py` (`mark`, `request`, `join`), `dashboard.py`, `dashboard.yaml` C4-6; `collect.py` C4-9; task U's prompt C4-7 (`measure/free-path/`); the trail check reusing the reader: L-437PKP's own card; the `about` words, the chat line and a reviewer's name: the agent (role); a reviewer's two join runs: the reviewer (role), handed them by the agent.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check:
- P31 one road: one mark function `journal.mark` (story rule, launch-env rule, open-work check, printed line, one reason form; `write` refuses marks) for nine kinds and five writers; one transcript reader for every work and harness, reused by the trail check; one counter writer and numbering road (`context --free`, `start --new`, `start --route none`, `request --new`); one refile verb; one join verb for any reviewer; one view (W-542PKP) -> m35, m38, m39, t51, m31 (C4-5 K9, C4-6 K9, K10).
- W-546PKP any harness: time from mark `at`s and work ids alone; tokens from a printed line in any readable transcript; the one harness value, `transcript_env`, is a profile row with a default (absent -> search the place; AR-1) -> m34, m35, f31, f33.
- D-41, frame 2f: a mark is a measurement, no `launches` row, no gate reader, none in a launch env -> f31, m39 (K9).
- AR-13: open stories read records through `record.load` -> m39. AR-18: `exit_check` stdout and exit unchanged, its mark line on stderr -> t59 (K22 byte-equality).
- RULES Contracts (stdout a contract): `--free` stdout gains the TICKET block, read by the agent alone; every mark line and reason on stderr, parsed by no code -> t52, m39, m44.
- RULES Measurement and money: unknown -> `unmeasured`, never 0 (no transcript, line not found or in two, bounds in two, no end); a transcript record counted once per row; two works never share a piece; a measurer gets a test (C4-5 K9, C4-6 K11); "what the factory launched" -> N-R.
- RULES Identity: one NUMBER RULE wherever a story id enters (`--story` of `context`, `start`, `collect`; `FACTORY_STORY`; `--to`; `--new`), no folder before it passes, case-folded to the existing spelling; a wrong filing has its way out (`journal request --to|--new`); a broken counter is rebuilt -> t51, m31, m39.
- RULES One artifact, one writer: `counters.json` under its own lock; every journal line through `journal.py`'s library, marks by `journal.mark` alone -> m38, m39.
- RULES Text shown to a person -> F4; Writing factory code (start load) -> F6; factory/ (N-R, N-E): C1-2, Package changes, mechanism path -> their DoDs.
- P18, F7: no money in any new line or file (K3 kept). P8: marks and counter only under the clone's own `work_root`; an id off the rule makes no folder (K9, K15).

Checks added or altered (owner, class): all data -- C3-2 K20 and C4-6 K9 shape; C4-5 K9 xref (a reader over transcripts); C3-3 K22, C4-1 K23, C4-6 K10-K12, C4-9 K15 presence (C4-6 also xref). Judgment: the match, the chat line and naming a reviewer: the agent's, accepted by the person in chat (P27; read at R). No safety check changes.

Direction of error. `exit_check.py` and `collect.py path` take a more consequential role (a journal write): each keeps its own result when the mark is refused or fails. Tokens err toward `unmeasured` over a guess (a line in two transcripts, bounds in two, an unreadable place); time errs toward per work (never merged across works) and toward partial (an open work stops at its last mark, never the read moment); the marking turn counts before its mark. The number errs toward one story (case-folded). Adversarial inputs: `../x`, a control byte, a newline as `--story` or `FACTORY_STORY` -> refused (C4-15 segment), no mark, no folder; `FACTORY_STORY=<another ticket>` on `collect path` -> not open there, not marked; `FACTORY_WORK=<another session's open work>` -> that chain takes the mark (a measurement, no right gained), its piece across two transcripts `unmeasured`; a launch env -> no mark; a mark line quoted into a second transcript -> `unmeasured: line in 2 transcripts`; a hand-edited transcript -> wrong figures, no gate reads them (D-41); a secret in `--about` -> packed under `collect.py`'s redaction as record text is (C4-9 K3).

Variety walk (frame section 1):
- axis 6: held by role|default -- the ticket number is her word in any tracker form, never parsed; none -> `LOCAL-<n>`; no path segment -> refused, door the agent takes.
- axis 8: held by table -- the profile's transcript place and optional `transcript_env` (m34, f33); none readable -> tokens `unmeasured`, time from the marks.
- axis 10: held by role -- the chat line in her chat language, the agent's words.
- axis 11: held by table -- a stage row sums its group launches as By agent counts them.
- axes 1-5, 7, 9, 12, 13: variety: none -- package-internal measurement, one form for every project (P31).

project differs: ticket number -> her number in her form, else `LOCAL-<n>`, a default: her word for another form is a knowledge entry the agent follows by naming the number itself (`--story`); counter and journal places -> n/a -- package-internal (under `work_root`); a work's usage -> the transcript holding its marks' lines in the profile's transcript place (axis 8), none readable -> `unmeasured`; a reviewer -> whoever the agent names by `join`, counted by its own marks; open-stories list length -> n/a -- package-internal; the chat line -> her language, the agent's words.
free agent: no -- a free agent counts nothing about itself and files no work under a ticket; outside a flow this gives the free request a number and a work id at its one call, the open stories, one chat line, one refile verb and one join verb; cost: two journal lines per request, one per exit check on the agent-led path, three per reviewer, a stderr line of about 60 B per mark, about 1.1 KB of constants in the `--free` text and, when assigned, up to 20 open-story lines at up to about 150 B (about 3 KB more) (estimates, not verified).

Contradictions in the brief (r0 and r1 lists whole in the trail): W-552PKP is recorded with scope `forge` though it decides a factory scheme (applied as the rulings record it; the record's scope is the Lead's); "the path's id" names no form (`PATH-<n>`, section 5); the free PDCA spec's R10 cites "m45" for the launch-env rule, which is m44's text (ids kept); r1 named N-E "only if F2 (a)" though F2 was ruled (a); m46's OLD drifted at HEAD.

## 1a. Intersection with the free PDCA spec on C3-2 FREE PATH

forge/specs/20261212-free-pdca-spec.md and its cards forge/specs/20261212-free-pdca-cards.md (A47-A50; another session's; not edited here).
- The PDCA side: A47 (R1-R3) rewrites the `free` row of factory/data/assignments.yaml, the assignment `--free` prints, and adds nothing to `entry_line`, `path_line` or the pointer; A48 (R4-R6) and A49 (R7-R9) add C3-2 examples under FREE PATH and its references to C3-1 and C3-6; A50 (R10-R11) adds C4-9 PATH LINE examples; R7 leaves the binding, reprint and move of a request to this spec; R10 leaves intervals and overlaps to it, cites t52 for the end form and m45 for no `path_end` inside a launch.
- This side: the FREE PATH sentence (t51 number, work id, start mark, reprint; t52 tool lines and the TICKET block with its story, review and match lines), K17's write clause (t54), K20 (t55), the test line (t56), a purpose constant (t57), project differs (t58); in C4-9 the end mark (m44-m46). No pair touches assignments.yaml, the pointer, `path_line` or a PDCA example.
- Joints: (1) R6's independent review: PDCA's text asks for it; t52's review line and `journal.py join` count it into the request (W-552PKP (4)); a named reviewer that never starts stays visible, `unmeasured: no start mark` (K11). (2) R10's one path line at the end in the original chat: t52 now names `FACTORY_WORK` beside `FACTORY_STORY`, so that line's end mark bounds the request; without it the file is written and `path_end not marked: no work named` printed (K15), which R10 and example 1b already tell apart ("the end mark not confirmed"). (3) m44/m45 keep their ids and the launch-env rule R10 cites. (4) Start load: A47's text grows 728 -> 881 B (their figure) and this spec's TICKET block about 1.1 KB plus the list (F6), both in one `--free` text: the `context.py` row of forge/mechanisms.json records the sum at C3-2's build. (5) Key ids: this spec takes C3-2 K20, C3-3 K22, C4-1 K23, C4-5 K9, C4-6 K9-K12, C4-9 K15; PDCA's cards name none yet: F8.
- Their edit needed: none for this spec to hold; F9 asks whether R10 and example 1b should name `FACTORY_WORK` too.

## 2. Card edits

Form as forge/specs/20261212-launch-text-form-spec.md section 3: OLD verbatim inside one line, hitting once on HEAD 26624896; NEW replaces it ("NEW: OLD + x" is OLD, one space, x); a space just inside a double-backtick delimiter is not part of the text.

t51 C3-2 FREE PATH number, work id, start mark, reprint (W-542PKP, W-544PKP, W-546PKP; review 4, 5). OLD ``run by the agent (no story, stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes nothing:`` NEW ``run by the agent as `context.py --free [--story <id>] [--about "<a few words>"] [--request <FREE-n>]` (no stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes only its START MARK (L-430PKP; W-544PKP: one free request is one piece of work, from this call to the path line), one `free_start` line through `journal.mark` (C4-6 MARKS) in its ticket's journal, the mark's line on stderr: `--story <id>` (her number in her form, or the open story the agent matched), else `FACTORY_STORY`, each by the NUMBER RULE (one path segment as C4-15 stores it, else refused, door "name the number with `-` in place of `<char>`, or omit `--story`"; equal but for case to an existing story -> that story's spelling; a `LOCAL-<n>` no story holds -> refused, door "omit `--story`: the factory assigns the next number"), else the next `LOCAL-<n>` (C4-6 COUNTER; W-542PKP); its work id `FREE-<n>` from the same counter, printed, the id every later mark of this request carries (W-546PKP: bounds paired by id on any harness); the counter busy past its wait -> the text with the line `ticket: not assigned: counter busy -- run factory context --free again` and no mark, exit 0; `--request <FREE-n>` reprints a request its ticket's journal holds, no mark, no number taken, else refused, door "`dashboard.py --story <id>` lists a story's requests":``

t52 C3-2 FREE PATH tool lines and TICKET block (W-542PKP, W-543PKP, W-552PKP; review 1, 5, 6; r1 N3). OLD ``then the tool lines needing no story (`knowledge.py get`, `list`, `applicable`, `set`, `add`, `stale`; `collect.py path`, C4-9; `run_stage.py start` for a flow, C4-1).`` NEW ``then the tool lines (`knowledge.py get`, `list`, `applicable`, `set`, `add`, `stale`; `collect.py path`, C4-9; `journal.py request`, `join`, C4-6; `run_stage.py start` for a flow, C4-1), then the TICKET block (L-430PKP; W-542PKP, W-543PKP, W-552PKP), each line a `context.py` constant filled from data: `ticket: <id> (<named|assigned: no number was named>)`; `request: <FREE-n>, started <at>` (a reprint: `request: <FREE-n>, reprinted`); `about: <words, or none given>`; the story line "Name this ticket and this request on every factory command, the path line at the end included: `FACTORY_STORY=<id> FACTORY_WORK=<FREE-n>`. That is how this request's time and tokens are counted under its task. To read this text again, `FACTORY_STORY=<id> factory context --free --request <FREE-n>`: a new call starts a new request."; the review line "An independent reviewer's work counts into this request: before you hand it the review, run `factory journal join --as <a name for it>` and give it the two command lines that prints, to run first and last."; when assigned, `open stories (newest first, <k> of <m>; the rest: factory dashboard --all):` and one line per open story, `<id> (<its last activity, UTC date>): <about>` (C4-6 OPEN STORIES), or `open stories: none`; then the match line "Match this request with the open stories by what it asks: if it continues one of them, or the person named its number, file it there: `factory journal request --id <FREE-n> --to <id>` (with `--about` and a few words when about is none), or `--new` when she says it is a new task. Then tell the person in one chat line, in her language, which task you filed it under and why, or that it is a new task and its number. If you cannot tell, ask her in that same line and go on working meanwhile; her answer, or her correction at any later time, is filed the same way."``

t53 C3-2 LAUNCH TEXT stage block (plan success 2). OLD ``(and `--when after_critic` where the row holds after_critic ids), then,`` NEW ``(and `--when after_critic` where the row holds after_critic ids) and the clause `; run it with FACTORY_WORK=<PATH-n> when the stage's work is done: its run also bounds this stage's time and tokens` (`<PATH-n>` the id the path's start printed, C4-1; C3-3 STAGE MARK; L-430PKP), then,``

t54 C3-2 K17 (review 7). OLD ``writing no file;`` NEW ``writing nothing but its `free_start` line (its story folder when absent) and the counter (K20);``

t55 C3-2 keys (review 5, 9). OLD ``with no travelling finding the brief holds no TRAVEL block.`` NEW: OLD + ``K20 TICKET (L-430PKP): `--free` with no `--story` beside PROJ-3 (a record, a live goal) and LOCAL-1 (a journal only) -> `ticket: LOCAL-2 (assigned: no number was named)`, `request: FREE-1, started <at>`, the story line naming `FACTORY_STORY=LOCAL-2 FACTORY_WORK=FREE-1`, the review line, the list naming PROJ-3 with its goal and LOCAL-1 with its about words, not LOCAL-2, the match line, one `free_start` line with `work: FREE-1` in LOCAL-2's journal, its `line` on stderr, no record; `--story PROJ-3` -> `ticket: PROJ-3 (named)`, no list, the line in PROJ-3's journal; `--story proj-3` -> PROJ-3; `FACTORY_STORY=PROJ-3` alone -> PROJ-3 (named); `--story a/b`, `--story LOCAL-9` (none), `FACTORY_STORY=../x` -> refused with their doors, no line, no folder; a second call -> `FREE-2`; `FACTORY_STORY=LOCAL-2` with `--request FREE-1` -> `request: FREE-1, reprinted`, no line, the counter unchanged; `--request FREE-9` -> refused; a launch env -> refused, no line; counter busy -> the not-assigned line, no mark, exit 0.``

t56 C3-2 test. OLD ``no load line and no empty TRAVEL block on the brief} (K19) | L-415PKP;`` NEW: OLD + ``ticket {assigned with the list and without its own ticket, named with none, `FACTORY_STORY`, a case-folded number, no path segment, an unheld `LOCAL-<n>`, a second call, a reprint, a launch env, a busy counter} (K20) | L-430PKP, W-542PKP, W-544PKP;``

t57 C3-2 LAUNCH TEXT purpose constants. OLD ``run_stage start `start a flow when the request fits a whole flow`;`` NEW: OLD + ``journal request `file this free request under another task, or add its words`; journal join `name an independent reviewer so its work counts into this request`;``

t58 C3-2 project differs. OLD ``context file path -> n/a -- package-internal.`` NEW: OLD + ``A free request's ticket -> the person's number in her form (axis 6; no key form parsed), else `LOCAL-<n>`, a default: her word for another form is a knowledge entry the agent follows by naming the number itself (`--story`); the open-stories list's length -> n/a -- package-internal (the brief's size; the rest by `dashboard.py --all`).``

t59 C3-3 CLI stage mark (plan success 2; r1 N2). OLD ``caller the agent after its last outward write on the agent-led path, C4-1; K21);`` NEW: OLD + ``STAGE MARK (L-430PKP; plan success 2): on a record whose header `route` is `none` (the agent-led path, C4-1: no launch bounds its stages), each `--when exit|after_critic` run appends one `stage_mark` (`stage`, `group`, `when`, `result` `met|debts|unknown`) for the `PATH-<n>` its `FACTORY_WORK` names through `journal.mark` (C4-6 MARKS) after it computes and before it prints, the mark's line on stderr; stdout and exit unchanged (AR-18); not written (no `FACTORY_WORK`, a work not open, the journal not writable) -> `journal.mark`'s reason as one stderr line, as is (`stage_mark not marked: <why>`), the result unchanged (a measurement never changes a verdict); any other route writes none (its launches bound its stages, C4-6);``

t60 C3-3 keys. OLD ``no `outward_writes` or `delivery` row -> met.`` NEW: OLD + ``K22 STAGE MARK (L-430PKP): a `route: none` record following `story`, PATH-1 open, `FACTORY_WORK=PATH-1`: `--stage sources --when exit` with a debt -> one `stage_mark` line (`sources`, `exit`, `debts`, `work: PATH-1`) with `at` and `line`, the line on stderr, stdout byte-equal to the same run with the journal unwritable; then met -> a second line `met`; no `FACTORY_WORK` -> `stage_mark not marked: no work named` on stderr, result and exit unchanged; a `route: story` record -> no line; journal unwritable -> `stage_mark not marked: <why>`, result and exit unchanged.``

t61 C3-3 test. OLD ``(K21) | W-523PKP;`` NEW: OLD + ``stage mark {agent-led debts then met, no work named, a launched route, journal unwritable} (K22) | L-430PKP;``

m31 C4-1 path start, work id, `--new` (W-542PKP; r0 4). OLD `` `start --story <id> --route none [--follows <route id>] --mode <m>`: the agent-led path:`` NEW: OLD + ``(L-430PKP) on any route `--story` resolves by C3-2's NUMBER RULE before `record.py init` (equal but for case -> that story's spelling), so a free request's ticket and its flow are one story; on `--route none` the start takes the next `PATH-<n>` (C4-6 COUNTER), appends one `path_start` mark (`route`, `follows`, `within`: the open `FREE-<n>` its `FACTORY_WORK` names, when it does; C4-6 MARKS) through `journal.mark`, its line on stderr, and prints `path: <PATH-n>; name FACTORY_WORK=<PATH-n> beside FACTORY_STORY on this path's commands`, so each stage's time and tokens are told apart by the `stage_mark` lines its exit checks write (C3-3 STAGE MARK); on any route `--new` in place of `--story <id>` takes the next `LOCAL-<n>` (C4-6 COUNTER; W-542PKP), printed as the story's id;``

m32 C4-1 keys. OLD ``written at `report` -> no shortfall (A3 edges).`` NEW: OLD + ``K23 PATH START (L-430PKP): `start --story S --route none --follows story` -> `PATH-1`, one `path_start` line (`work: PATH-1`, `at`, `line`) in S's journal, the print naming `FACTORY_WORK=PATH-1`; under `FACTORY_WORK=FREE-2`, open in S -> `within: FREE-2`; a second `start` -> `PATH-2`; `start --story proj-3 --route none` beside a journal-only PROJ-3 -> the record and the `path_start` under PROJ-3; `start --new --route story` -> the next `LOCAL-<n>`, the counter advanced once; `--route story` -> no `path_start`, no `PATH-<n>`.``

m33 C4-1 test. OLD ``the launch env's `PATH` starts with the running executable's folder | C1-8.`` NEW: OLD + ``path start {route none with and without `--follows`, within a free request, a second start, a case-folded story, `--new`, a launched route} (K23) | L-430PKP, W-542PKP.``

m34 C4-5 profile fields (F3; W-546PKP). OLD ``, `model_rank` (A13) and a transcript place (C4-9);`` NEW ``, `model_rank` (A13), a transcript place (C4-9; L-430PKP: also where `read_transcript`, below, finds a mark's printed line, so any harness whose transcripts are readable gives tokens per work; none -> `unknown: <what was tried>`, those tokens `unmeasured`) and an optional `transcript_env` (a variable naming the running session's transcript in that place: only a shortcut the reader tries first, absent -> it searches the place; W-546PKP: no harness value is the road; claude-code's values written at this card's build after one measurement, measure/runs/20261212-claude-code-session-env/notes.md);``

m35 C4-5 the transcript reader (W-552PKP (5); review 1). OLD ``; `render(verdict)` for the host; `launch_line(...)`;`` NEW: OLD + `` `read_transcript(profile, open_line, close_line=None, hint=None)` (L-430PKP; the one transcript reader: it takes no story, journal or record, so the trail check, L-437PKP, reuses it as is): the one transcript in the profile's transcript place holding the whole `open_line` (`hint`, a `transcript_env` value a mark stored, tried first), its records after the record holding `open_line` up to and including the first later record holding `close_line` (to its end when `close_line` is None), and their usage by model with the cache split, by the same parse as a launch's usage; `open_line` in no transcript -> `unknown: line not found`, in two or more -> `unknown: line in <k> transcripts`, twice in one -> its first record; `close_line` not after it there -> `unknown: bounds in two transcripts`; no transcript place, or one unreadable -> `unmeasured: <why>`, never 0;``

m36 C4-5 keys (review 1). OLD `` `stdin` with a `{prompt}` -> refused at load naming the field.`` NEW: OLD + ``K9 TRANSCRIPT READER (L-430PKP): fixture transcripts T1 holding `mark: free_start FREE-3 agent #1 <at>` and later `mark: path_end FREE-3 agent #2 <at>`, T2 holding neither -> T1, the records after the first line's up to and including the second's, usage by model with the cache split equal to the fixture's; no `close_line` -> to T1's end; a line in no transcript -> `unknown: line not found`; in T1 and T2 -> `unknown: line in 2 transcripts`; only `FREE-30`'s line -> not taken; the closing line only in T2 -> `unknown: bounds in two transcripts`; the opening line twice in T1 -> its first record; `hint` naming T1 -> the same answer, T1 read first; no transcript place -> `unmeasured: no transcript place`; T1 unreadable -> `unmeasured: <why>`.``

m37 C4-5 test. OLD ``an empty `command_root`: the quoted absolute path} | C1-8.`` NEW: OLD + ``transcript reader {a pair of lines, to the end, not found, in two transcripts, bounds in two, a near-twin id, a line twice, the env shortcut, no place, unreadable} (K9) | L-430PKP, W-546PKP.``

m38 C4-6 kinds (review 10; W-552PKP). OLD ``(A29)); token and turn fields`` NEW ``(A29)); mark lines `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end`, `join`, `join_start`, `join_end` (MARKS below; written by `journal.mark` alone, `write` refuses them); token and turn fields``

m39 C4-6 marks bullet (W-541PKP..W-546PKP, W-552PKP; review 1-6, 8, 9; r1 N1, N2). OLD ``- Measurement witness: trace one long launch and two short relaunches from raw usage to their rows and totals.`` NEW: this bullet, then that line unchanged on the next line: ``- MARKS, COUNTER, OPEN STORIES, WORK SPANS, TICKET VIEW (L-430PKP; W-541PKP..W-546PKP, W-552PKP; forge/specs/20261212-cost-per-ticket-spec.md). MARKS: one function, `journal.mark(story, kind, work, fields)`, appends every mark: with a launch env (`FACTORY_KIND` set) it writes none (a launch is bounded by its `launch` event), the caller's result unchanged; it resolves the story by C3-2's NUMBER RULE (one C4-15 segment, else refused with its door, nothing written; equal but for case -> that story's spelling; a number this call took from the COUNTER is held); only `free_start` and `path_start` make an absent story folder and `runs/`, never a record, each with its new work id (`FREE-<n>`, `PATH-<n>`, COUNTER); any other kind names a work open in that journal (started there, not ended, not moved out), else not written; it adds `at` (UTC), `by` `session`, `work`, `executor` (`agent`, or the name `join` gave), `line` (`mark: <kind> <work> <executor> #<k> <at>`, `k` the work's mark count, so no two marks print one line) and, where the profile's `transcript_env` is set, `transcript` (its value; C4-5); the caller prints `line` as one stderr line (no stdout contract changes); a mark not written gives one reason, `<kind> not marked: <why>`, which every caller prints as is. Kinds: `free_start` (`about`, `ticket` `named|assigned`; `context.py --free`, C3-2), `free_about`, `free_moved` (`journal.py request`), `path_start` (`route`, `follows`, `within`; `run_stage.py start --route none`, C4-1), `stage_mark` (on a `PATH-<n>`; `exit_check.py`, C3-3), `path_end` (`collect.py path`, C4-9: it ends the work it names, the request that work lies within and every path within that request), `join` (`joined: <name>`), `join_start`, `join_end` (`journal.py join`); a mark is a bound, never a launch: no `launches` row, no gate reads it (D-41). `journal.py request --id <FREE-n> [--to <story>|--new] [--about <words>]`, the story it is under from `FACTORY_STORY` (W-543PKP: the agent's own match, or her answer or later correction, judged by the agent from her words; code reads none): `--to` -> one `free_moved` line there and, in the target's journal (its folder made when absent), a copy of each line of that request and of the paths within it through `journal.mark`'s copy road (a copy keeps every field of its line and adds `moved_from`), so each journal stays whole; `--new` -> the next `LOCAL-<n>` (COUNTER), then as `--to` that story, the print naming it; `--about` -> one `free_about` line where it is held; prints `request <FREE-n> filed under <story>; name it on your commands: FACTORY_STORY=<story> FACTORY_WORK=<FREE-n>`; `--to` the same story -> nothing written, exit 0; `FACTORY_STORY` and `--to` held to the NUMBER RULE; no `FACTORY_STORY`, a launch env, or an id that journal does not hold (or holds moved out) -> refused, door "the story `context --free` printed it under, or its later `--to`; `dashboard.py --story <id>` lists a story's requests"; none of `--to`, `--new`, `--about` -> exit 2. `journal.py join --as <name> [--start|--end]` (W-552PKP: an independent review the free PDCA spec's R6 allows is its own launch, counted into the same request and ticket): under `FACTORY_STORY` and `FACTORY_WORK`, alone -> one `join` mark naming `<name>` and two printed lines for the reviewer, `FACTORY_STORY=<story> FACTORY_WORK=<id> factory journal join --as <name> --start`, to run first, and the same with `--end`, to run last; `--start`, `--end` -> `join_start`, `join_end` with `executor: <name>`; a name that work joined before, or `--start` with no `join` -> refused, door "the agent names you first: `factory journal join --as <another name>`". COUNTER: `<work_root>/counters.json` (`story`: the last `LOCAL-<n>`; `request`: the last `FREE-<n>`; `path`: the last `PATH-<n>`), its one writer this library, under its own lock `<work_root>/counters.json.lock`, by C3-1's lock and wait (`record_lock_wait_s`); each number taken once; a `LOCAL-<n>` whose folder exists -> the next n; unreadable -> rebuilt from the highest `LOCAL-<n>` folder and the highest ids in the journals, the caller printing `counter rebuilt`. OPEN STORIES (`journal.open_stories()`, printed by C3-2's TICKET block): every story under `stories/` but one whose record is done (its route's last stage `exited`, or `stopped`, through `record.load`, C3-1) or that holds no record and only requests moved out, the calling request's own ticket left out; newest activity first, 20 printed with `<k> of <m>`; each with its record's live `understanding.goal` (row id, first 120 characters, `...` marking a cut), else its latest `about`, else `no words recorded`; an unreadable record or journal -> listed with `unreadable: <file>`. WORK SPANS: a request's chain is its marks and those of the paths within it, a path started outside a request its own chain, by `at` (one `at`: line order); a reviewer's `join_start` and `join_end` are a chain of their own; each piece from one mark of a chain to the next goes to one row: the stage of a closing `stage_mark`; else the chain's free request; else the path's row `unstaged`; a moved request's pieces to the story its last `free_moved` names; per piece wall time and the usage `host_adapter.read_transcript(profile, <opening line>, <closing line>, <the opening mark's transcript>)` gives (C4-5), a transcript record counted once per row, so no token counts twice; an `unknown:` or `unmeasured:` answer -> that piece's tokens `unmeasured: <why>`, its time kept; two works on one ticket, in one session or two, never share a piece; a piece counts no turns (the row says so); a work not ended -> `open`, figures to its chain's last mark, partial `no end mark` (its start alone: `unmeasured: no end mark`); a `join` with no `join_start` -> that reviewer `unmeasured: no start mark`; a `join_start` with no `join_end` -> its tokens to its transcript's end, its time `unmeasured: no end mark`. TICKET VIEW: `dashboard.py --story <id>` adds the view `ticket` (a `dashboard.yaml` row): a row per stage (its launches as By agent counts them, or its agent-led pieces), a row per free request filed there (`FREE-n`, about, start, end or `open`, its figures and each reviewer's beside them, `moved from <story>` where so), a line per request moved out (`FREE-n moved to <story>`, no figures), then the ticket total (time summed over rows, tokens by model), partial naming each row it lacks (K7); `--all` prints it per story.``

m40 C4-6 keys (review 1-6, 8, 10; r1 N1). OLD ``the total naming 2 launches of unknown unit.`` NEW: OLD + ``K9 MARKS (L-430PKP): each of the nine kinds -> its line with `at`, `by`, `work`, `executor`, `line`, the line on stderr; no story folder -> `free_start` makes it and `runs/`, no `record.yaml`, `stage_mark` -> `stage_mark not marked: no story <id>`, nothing made; `../x` -> refused, nothing made; `proj-3` beside PROJ-3 -> PROJ-3's journal; `stage_mark` on `PATH-9`, not open -> `stage_mark not marked: PATH-9 not open in <story>`; two marks of FREE-1 in one second -> two lines, `#2` and `#3`; `transcript_env: S`, S set -> `transcript` stored; a launch env -> no line, the caller's result unchanged; `journal.py write --event stage_mark` -> refused; a mark adds no launch (K7 unchanged). K10 COUNTER, REQUEST, JOIN: two `--free` calls at once -> `LOCAL-1`, `LOCAL-2` and `FREE-1`, `FREE-2`, none twice (the counter's own lock); a `LOCAL-2` folder present -> `LOCAL-3`; a broken `counters.json` -> rebuilt, `counter rebuilt` printed; `FACTORY_STORY=LOCAL-2 journal.py request --id FREE-2 --to PROJ-3` -> `free_moved` in LOCAL-2, its lines copied into PROJ-3 with `moved_from: LOCAL-2`, every other field equal; then `--to PROJ-4` under PROJ-3 -> PROJ-4 holds it; `--new` under PROJ-4 -> `free_moved` in PROJ-4, the copies in the next `LOCAL-<n>`, printed; `FREE-9` -> refused with its door, nothing written; `--about` alone -> one `free_about` line; `join --as rev` under FREE-1 -> a `join` line and the two command lines; their runs -> `join_start`, `join_end` with `executor: rev`; `--as rev` again -> refused; `--start --as other` -> refused. K11 WORK SPANS: fixture transcripts T1 (the agent), T2 (reviewer `rev`), T3 (a second session), one usage record a minute; on PROJ-3 FREE-1 `free_start` 09:00, `path_start` PATH-1 within FREE-1 09:10, `stage_mark` sources debts 09:20, sources met 09:30, product met 09:50, `join` rev 09:52, `path_end` on PATH-1 10:00, all in T1; rev's `join_start` 09:53, `join_end` 09:58 in T2; FREE-2 in T3 from 09:05 to its `path_end` 09:40 -> FREE-1 09:00-09:10 and 09:50-10:00, sources 09:10-09:30, product 09:30-09:50, rev 5 minutes beside FREE-1, FREE-2 35 minutes, FREE-1 and PATH-1 ended at 10:00, tokens summing to the fixture's, none twice; no transcript place -> the times kept, tokens `unmeasured`, the total partial; FREE-1's start line also quoted in T3 -> its first piece `unmeasured: line in 2 transcripts`; FREE-3 with its `free_start` alone -> `unmeasured: no end mark`; FREE-4 `free_start` 11:00 and `join` rev2 11:10, no end -> `open`, 10 minutes, partial, rev2 `unmeasured: no start mark`. K12 TICKET VIEW: `--story PROJ-3` over launches `tests/B/1` (cut), `tests/B/2`, `tests/B/3` and requests FREE-1 (named, reviewer rev), FREE-2 (moved from LOCAL-2) -> the stage rows as K7 counts them, two request rows with about, start, end, time, tokens, rev's figures beside FREE-1, FREE-2 `moved from LOCAL-2`, the total partial naming `tests/B/1`; `--story LOCAL-2` -> `FREE-2 moved to PROJ-3`, no figures; `--out` no money key (K3).``

m41 C4-6 edges. OLD ``a `launch` event with no `turn_unit` (written before the field) -> read `unknown: not recorded`, a value of its own (TURN UNIT).`` NEW: OLD + ``Marks (L-430PKP): a moved copy older than the journal's last line -> placed by its `at`; two marks with one `at` in one work -> line order; a `stage_mark` naming a stage outside the record's route -> its own row, named; a transcript unreadable -> that piece `unmeasured: <why>`, its row partial; a path within a request of another story -> its stage pieces in its own story, the request's pieces in the request's; a usage record on the closing line's record -> the piece it closes, so the turn that ran a marking command counts before the mark; a reviewer writing into its agent's own transcript -> its records already in the request's pieces, counted once.``

m42 C4-6 test. OLD ``-> two figures} (K8) | walk t-10049PKP F3, frame 2f INVARIANT.`` NEW: OLD + ``marks, requests and reviewers {nine kinds, a new story folder, an absent story, `../x`, a case-folded id, a work not open, two marks in one second, `transcript_env`, a launch env, `write` refused, concurrent numbers, a held folder, a broken counter, a move and a second move, `--new`, an unknown id, `--about` alone, a join with its start and end, a name joined twice, a start never named} (K9, K10) | L-430PKP, W-542PKP, W-543PKP, W-552PKP; work spans {stage and request pieces, a path within a request, a reviewer's own transcript, two requests on one ticket at once, no transcript place, a line quoted in two transcripts, a start alone, an open request, a named reviewer that never started} (K11) | W-541PKP, W-544PKP, W-546PKP; ticket view {stage and request rows under one story, a reviewer's figures, moved in and out, a partial total} (K12) | W-541PKP, W-542PKP.``

m43 C4-6 project differs. OLD ``money -> only at display from `--rates` (P18);`` NEW: OLD + ``the ticket number -> C3-2's (her form, else `LOCAL-<n>`); a work's usage -> the transcript holding its marks' lines in the profile's transcript place (axis 8, C4-5 `read_transcript`), none readable -> `unmeasured`, time still from the marks;``

m44 C4-9 path end (W-544PKP; review 3, 4; r1 N2). OLD ``, `kind` from the launch env, else `--story`, else null;`` NEW: OLD + ``with a story (`FACTORY_STORY` from the session's own prefix, else `--story`) and no launch env the call then appends one `path_end` mark (`path_file`: the file it wrote) on the work its `FACTORY_WORK` names, through `journal.mark` (C4-6 MARKS), its line on stderr: the end bound of a free request or an agent-led path (W-544PKP; L-430PKP); no story or a launch env -> no mark, the file as before; not marked (no `FACTORY_WORK`, a work not open, C3-2's NUMBER RULE, no such story, the journal not writable) -> the file kept, `journal.mark`'s reason printed as is (`path_end not marked: <why>`), exit 0;``

m45 C4-9 keys (review 3, 4; r1 N2). OLD ``no `collect/paths/` (an older release) -> packed without, summary `paths: none`.`` NEW: OLD + ``K15 PATH END (L-430PKP): `FACTORY_STORY=LOCAL-2 FACTORY_WORK=FREE-1 collect.py path` -> the file and one `path_end` line (`work: FREE-1`) in LOCAL-2's journal naming it; no `FACTORY_WORK` -> the file, `path_end not marked: no work named`, exit 0; no story -> the file, no line; a launch env -> the file, no line; `FACTORY_STORY=../x` or a story with no folder -> the file, `path_end not marked: <why>`, no folder, exit 0; journal unwritable -> the file, `path_end not marked: <why>`, exit 0.``

m46 C4-9 test. OLD ``path line {three steps by id, two in one second, unknown action or page, no steps, minimized by default and checked after unpacking, no folder} | K14, W-522PKP;`` NEW: OLD + ``path end {a story and work, no work named, no story, a launch env, a refused id, journal unwritable} | K15, L-430PKP;``

m47 C4-7 task U's ticket (review 11). OLD ``a new free request on MyBooks outside LOCAL-1 (Q1 (a); A30 (d)'s `generality not measured` line stays)`` NEW: OLD + ``-- its prompt, the same in both arms, names its ticket `U-1`, so the C agent files it by `context --free --story U-1` (C3-2; L-430PKP) and the clone's counter never hands it `LOCAL-1`, the MyBooks story's name --``

f31 frame 2f event (review 3; W-546PKP). OLD `` `docs_given` (id, bytes; `ask.py`).`` NEW: OLD + ``Marks (L-430PKP; C4-6 MARKS): `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end`, `join`, `join_start`, `join_end`, each with `at`, `work` (the `FREE-<n>` or `PATH-<n>` its start printed, named by the agent on later commands) and the one line it printed: the bounds of a free request (W-544PKP), an agent-led stage and a reviewer's work, paired by work id on any harness (W-546PKP), usage read between two lines in the transcript holding them (C4-5); a mark is never a launch, none is written inside a launch env, and no gate reads it (D-41).``

f32 frame 2f reader. OLD ``rework after critic, time per story and stage; money: factory at display (F7);`` NEW ``rework after critic, time per story and stage, and per ticket its flow stages and free requests together (C4-6 TICKET VIEW; W-541PKP, W-542PKP); money: factory at display (F7);``

f33 frame variety axis 8. OLD ``launch unproven or stale -> the agent-led path (C4-1).`` NEW: OLD + ``A work's usage between two marks (a free request, an agent-led stage, a reviewer): the transcript holding both marks' lines in the profile's transcript place; none readable -> `unmeasured: <why>`, time from the marks (C4-6 WORK SPANS).``

## E. Acceptance keys

td-1/witness.py: `present` case-insensitive, `gone` exact. No factory/ file is keyed: B changes none (N-R and N-E have their own checks). Landed specs' keys these OLDs touch are kept (the trail, readers).

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
    "else `FACTORY_STORY`, each by the NUMBER RULE",
    "its work id `FREE-<n>` from the same counter, printed",
    "`--request <FREE-n>` reprints a request its ticket's journal holds",
    "`set`, `add`, `stale`; `collect.py path`, C4-9;",
    "`journal.py request`, `join`, C4-6;",
    "`FACTORY_STORY=<id> FACTORY_WORK=<FREE-n>`",
    "`FACTORY_STORY=<id> factory context --free --request <FREE-n>`",
    "a new call starts a new request.",
    "An independent reviewer's work counts into this request",
    "or `--new` when she says it is a new task",
    "run it with FACTORY_WORK=<PATH-n> when the stage's work is done",
    "C3-3 STAGE MARK; L-430PKP), then,",
    "writing nothing but its `free_start` line (its story folder when absent) and the counter (K20);",
    "K17 FREE PATH: `context.py --free` with no launch env prints",
    "the story line naming `FACTORY_STORY=LOCAL-2 FACTORY_WORK=FREE-1`",
    "not LOCAL-2, the match line",
    "`request: FREE-1, reprinted`",
    "a reprint, a launch env, a busy counter} (K20)",
    "journal request `file this free request under another task, or add its words`;",
    "journal join `name an independent reviewer so its work counts into this request`;",
    "A free request's ticket -> the person's number in her form",
    "STAGE MARK (L-430PKP; plan success 2)",
    "for the `PATH-<n>` its `FACTORY_WORK` names",
    "K22 STAGE MARK (L-430PKP)",
    "`stage_mark not marked: no work named`",
    "} (K22) | L-430PKP;"
  ],
  "gone": [
    "prints to stdout and writes nothing:",
    "then the tool lines needing no story",
    "writing no file;",
    "printed_token",
    "session_from"
  ]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
  "present": [
    "on any route `--story` resolves by C3-2's NUMBER RULE before `record.py init`",
    "on `--route none` the start takes the next `PATH-<n>`",
    "on any route `--new` in place of `--story <id>` takes the next `LOCAL-<n>`",
    "K23 PATH START (L-430PKP)",
    "`start --story proj-3 --route none` beside a journal-only PROJ-3",
    "} (K23) | L-430PKP, W-542PKP.",
    "and an optional `transcript_env`",
    "`read_transcript(profile, open_line, close_line=None, hint=None)`",
    "`unknown: line in <k> transcripts`",
    "K9 TRANSCRIPT READER (L-430PKP)",
    "the env shortcut, no place, unreadable} (K9) | L-430PKP, W-546PKP.",
    "(A29)); mark lines `free_start`, `free_about`, `free_moved`, `path_start`, `stage_mark`, `path_end`, `join`, `join_start`, `join_end` (MARKS below; written by `journal.mark` alone, `write` refuses them); token and turn fields",
    "- MARKS, COUNTER, OPEN STORIES, WORK SPANS, TICKET VIEW (L-430PKP;",
    "- Measurement witness: trace one long launch",
    "(`FACTORY_KIND` set) it writes none",
    "by C3-2's NUMBER RULE (one C4-15 segment",
    "`mark: <kind> <work> <executor> #<k> <at>`",
    "a copy keeps every field of its line and adds `moved_from`",
    "`<kind> not marked: <why>`, which every caller prints as is",
    "`journal.py join --as <name> [--start|--end]`",
    "`--new` -> the next `LOCAL-<n>` (COUNTER), then as `--to` that story",
    "under its own lock `<work_root>/counters.json.lock`",
    "the calling request's own ticket left out",
    "a transcript record counted once per row",
    "two works on one ticket, in one session or two, never share a piece",
    "`journal.py write --event stage_mark` -> refused",
    "`--new` under PROJ-4",
    "rev 5 minutes beside FREE-1, FREE-2 35 minutes",
    "Marks (L-430PKP): a moved copy older than the journal's last line",
    "a named reviewer that never started} (K11)",
    "the ticket number -> C3-2's",
    "(`FACTORY_STORY` from the session's own prefix, else `--story`) and no launch env",
    "`path_end not marked: no work named`",
    "`FACTORY_STORY=../x` or a story with no folder",
    "a refused id, journal unwritable} | K15, L-430PKP;",
    "names its ticket `U-1`",
    "(6) PATH LINE (W-522PKP;"
  ],
  "gone": [
    "`model_rank` (A13) and a transcript place (C4-9);",
    "printed_token",
    "session_from",
    "SESSION SPANS"
  ]
},
"forge/specs/20261125-forge2-light-factory-spec.md": {
  "present": [
    "none is written inside a launch env",
    "paired by work id on any harness (W-546PKP)",
    "and per ticket its flow stages and free requests together (C4-6 TICKET VIEW;",
    "A work's usage between two marks (a free request, an agent-led stage, a reviewer)"
  ],
  "gone": [
    "time per story and stage; money: factory at display"
  ]
}
}
```

## 3. Readers

In forge/specs/recon/20261212-cost-per-ticket-trail.md: r0 and r1 readers, and section "3 r2" (the dispatch's two readers lines answered, the r2 names, N-E's files, the PDCA cards, blind spots).

## 4. Forks

F1-F7 ruled (a) (the rulings file; options whole in the trail): F1 the number at the one `--free` call, refiled by `journal.py request`; F2 node N-E; F3 the profile names the session source (r2: the transcript place plus the optional `transcript_env` shortcut, W-546PKP); F4 the question inside the chat line; F5 node N-R; F6 the start load recorded on the `context.py` row of forge/mechanisms.json at C3-2's build: about 1.1 KB of TICKET constants, up to 20 open-story lines at up to about 150 B when assigned (about 3 KB more), about 0.12 KB per stage block, with A47's `free` text +153 B in the same print (estimates, not verified); F7 `--new` on any start.

New in r2, for the Lead (another session's spec on the same passages):
- F8 landing order on C3-2 and C4-9 with the PDCA cards A48, A49, A50. (a) B lands first: its 31 OLDs hit HEAD now; the PDCA editor writes its examples on the cards as B left them and numbers keys after C3-2 K20 and C4-9 K15; recommended: B's pairs are exact and fail on a moved OLD, PDCA's cards are written in place by a builder who re-reads the card anyway (rulings R1, S3 form). Cost: PDCA's part3 and part3b cards wait for this spec's re-review. (b) PDCA first: B re-greps its OLDs (t54 `writing no file;` sits in K17, an "acceptance under FREE PATH" A48 may touch) and renumbers K20/K15 if taken; cost: an r3 if any OLD moved.
- F9 the PDCA spec's R10 and example 1b name `FACTORY_STORY` for the end form. (a) No edit: R10 defers to t52, which now names `FACTORY_WORK` beside it; one carrier; recommended. (b) The PDCA session adds "and `FACTORY_WORK`" to R10 and example 1b (their edit; two carriers of one form).
- F10 the stream of a mark's printed line. (a) stderr for every marking command: no stdout contract changes (RULES Contracts, AR-18), one form; a harness whose transcript drops stderr reads `line not found`, tokens `unmeasured` (visible); recommended. (b) stdout, but stderr for `exit_check` (AR-18): two forms by tool. (c) both streams: the line twice in one record, stdout contracts changed.

## 5. Small choices closed by the designer

- Work ids `FREE-<n>` and `PATH-<n>`, global per `work_root`, from one counter: a refile keeps the id; "the path's id" read as `PATH-<n>`.
- `FACTORY_WORK=<id>` beside `FACTORY_STORY=<id>`: the env-prefix form every factory command already takes (gaps r2 F4).
- The mark line `mark: <kind> <work> <executor> #<k> <at>`: unique by id and count; it names no session and no story.
- Records half-open (opening line, closing line]: the turn that ran a marking command counts before its mark.
- A request's chain holds its paths' marks; a piece no `stage_mark` closes goes to the request, else `unstaged` (r1's order); a `path_end` on a path ends its request too (W-544PKP; PDCA R10: one path line per request).
- An open work's figures stop at its chain's last mark, never the read moment (r1 review finding 1's direction).
- A reviewer is named by the agent first (`join`), then runs its own start and end: W-552PKP "named on the request's marks"; an unnamed start is refused, so every counted reviewer is visible and a silent one reads `unmeasured`.
- A flow the request starts on a launched route counts by its launches (stage rows); its launches write no mark, so nothing counts twice.
- `read_transcript` takes the profile and two lines (`hint` optional) and no story, so a forge tool can call it (L-437PKP); whether the forge imports the factory function or keeps its own copy is that card's spec.
- Kept from r1: the open-stories list (assigned only, 20 lines, 120 characters, row id); K17's knowledge block bytes; a case-folded number takes the story's spelling; a refile copies the request's lines; stage marks only on `route: none`; task U `U-1`; N-R's words.

## 6. Reading trail

In the trail file: r0, r1 and section "6 r2" (reads, Greps with controls, size, what was not run).
