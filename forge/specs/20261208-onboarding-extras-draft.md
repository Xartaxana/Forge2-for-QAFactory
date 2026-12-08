# OB-2 onboarding extras: the no-base build and the pasted-secret answer row (t-9785JGZ, designer draft r1, 08.12.2026; r0 reviewed by t-9793JGZ)

## Revision r2
Fix round on re-review t-9805JGZ (F13-F17, the Lead's rulings); seam note RE2-R1 left to the Lead's node.
- F13 -> fixed: `decode` the one home, absent refused, C4-10 owns widened, fixtures carry it -> OB2-P12, P14, P21, P28; section 6 item 9; section 8 DoD
- F14 -> fixed: `load` returns one table value (rows as today plus `decode`), `redact` takes it -> OB2-P12; section 7
- F15 -> fixed: "always a project row" dropped; a table-row residue's door "send it again without that part"; K row `ab/cdefgh` -> OB2-P3, P5, P6, P12
- F16 -> fixed: block rows read the word views; K5 row -> OB2-P4, P12, P14, P15
- F17 -> fixed: the end-less block row and the JSON-escaped twin cut -> OB2-P5, P6

## Revision r1
Full rewrite (section 1 touched); r0 ids kept, OB2-P17..P27 new; a key header is named in words only (no literal header line).
- F1 -> fixed: OB2-P4, P5, P6, P8, P12, P14, P15, P18, P21, P22, P23
- F2 -> fixed by (b): OB2-P3, P4, P5, P9, P12, P14, P20, P21
- F3 -> fixed: OB2-P12, P13, P16, P17
- F4 -> fixed: OB2-P3, P4, P5, P12, P14, P25
- F5 -> fixed: OB2-P3, P5, P6, P10
- F6 -> fixed: OB2-P19, P23, P24
- F7 -> fixed: OB2-P2
- F8 -> fixed: OB2-P1, P26, P27 (r0's edges passage cut)
- F9 -> fixed: section 5 F-OB2-4
- F10 -> fixed: OB2-P12, sections 7, 8
- F11 -> fixed: OB2-P1, dependency notes
- F12 -> fixed: OB2-P6
- F-OB2-5, F-OB2-6 -> (b) drafted: OB2-P12, P21; OB2-P9, P12, P20
- Lead rulings: F-OB2-8 (b) as its own node, outside OB-2; F-OB2-9 (a) -> section 5, OB2-P4

Node OB-2: the two classes the OB-1 review (t-9782JGZ) proposed as OB-1b (W-23 build half) and OB-1c (an answer row holding a pasted secret). Passages in section 3 (walk-draft form, one line each); every Old counted once in its part (trail).

## 1. Scope, contradictions, variety walk, invariants

**Adds:** an `automate` no-base rule (C2-3); redaction in `ask.py answer` (C4-3) with row `secret_removed` and flag `--secret-removed`; `redact`, a block kind, decoded views and the empty-match rule in the one parser (C4-11); a door on the `secrets` refusal (C4-5 K3); C4-9's replacement and read-back through `redact`; the R5 block row and the `decode` key (C4-10); A9 masking through `redact`; A2's product-file sentence widened. **Amends:** C2-3 (part 2b); C4-3, C4-5, C4-9, C4-10, C4-11 (part 3b); A2 (part 4); A9 (part 4-2).

**Contradictions noticed** (each answered here or a fork):
- The brief names W-23; `forge/owner-words.yaml` holds W-126 with `supersedes: W-23` (both `open`). Words: «вариант а. В будущем прикрутим туда скрипт разворачивания тест фреймворка. Его прообраз уже есть»; option (a), plan's ten questions item 9: «один раз спрашивает, где и на чём (со своим предложением), и строит минимальную основу сама».
- "Ask once" vs A10 (a root only by the approval move) and frame 2e (a waived plan stop confirms no root): the G3.P approval is that one ask; the bootstrap script stays phase 9, a helper run inside the approved root.
- C4-3, A10, C4-9 K4 "byte-equal/verbatim" vs "never keeps the secret": one named exception, the value replaced by `<secret>`; every copy is taken from the stored row.
- A second replacement in `ask.py` breaks One action, one way: it lives in the parser (F-OB2-3).
- R18 has the redactor scan decoded views, r0's `redact` read raw lines: closed by (b), R18's limits moved into the table (OB2-P9, P20, P21).
- A25 replaces nothing (A25 K2 "refused naming the pattern id, nothing stored"): a `hits` refuser, not a `redact` caller.
- C4-11 says `secret_rows.py`, standard library; C1-5's edge says its Go package changes as `.go.next`: `redact` is written in the card's terms and placed as C1-5 says (F10).
- The seam gives OB-2 the `ask.py` answer row; the class reaches C4-5 K3, C4-9, C4-10, C4-11, A2, A9; none is a running node's sentence (Grep, trail); the widening is for the Lead's acceptance.

**Variety walk** (frame section 1 axes):
- axis 1: touched -- the base's framework is the `plan` performer's judgment (AR-2); no code reads the language.
- axis 2: variety: none -- no surface read.
- axis 3: touched -- base working (no change) / stub (revived) / none (a minimal base in its own root); a runner with no `runner-forms.yaml` row -> `summary: unknown` (C4-4).
- axis 4, 5, 6, 11, 12: variety: none -- not read or written.
- axis 7: touched -- a pasted `stand` secret (8+), a project-format secret, an encoded value, a key block replaced; a needed value named, never stored (S10).
- axis 8: touched -- with the `secrets` point UNPROVEN on exec, `ask.py`'s redaction is the net; with it live, K3's door leads to the same `ask.py answer`.
- axis 9: touched -- no new stop: A2's question rides G3.P; the telling asks nothing; a waived G3.P -> the 2e root question.
- axis 10: touched -- the telling in `chat_language` (A6); no version -> English, named (PL20).
- axis 13: held -- with no onboarding the performer's own look finds no base.

**Frame invariants touched** (how kept -> what shows it broken):
- P31, AR-1, AR-2: no language, runner or project branch -> a stack named in code.
- 2e OUTWARD, A2, A10: the base in an approved `tests` root; a product file only by her `permissions` row -> a product file written by practice.
- AR-15: one table, one parser, one replacement -> a regex or replacement at a site, or decode limits in two files.
- AR-16: every telling from `questions.yaml` -> one built elsewhere.
- AR-9, P13, P15: every refusal names a usable door, opened by a test -> a doorless refusal or a deadlock (an empty-matching row refusing every answer).
- C1-5 placement, C4-10 switch: the parser as `.go.next` placed by the Lead with `factory_build.py host`; the block kind with the switch -> a third kind read by today's `check_row` (every commit fails closed).
- N9: comparison and night add no root, ask nothing.

**factory/RULES.md lines touched** (change check in the DoD):
- Refusals and doors, lines 1, 5: each refusal (residue, unreadable table, empty-matching row, K3) names a usable door, opened by a test.
- Text shown to a person, line 1: plain words, no row ids.
- Universality, lines 1, 4, 5: defaults under the person's word; `project differs:`, `free agent:` answered.
- One action, one way, lines 1, 2: `redact` at every replacing site (`ask.py answer`, `collect.py`, A9); A25 refuses through `hits`.
- Writing factory code, line 1: one new pattern (R5's block), proved with secrets assembled at run time.
- Continuity, line 2: producers named; `secret_removed` and its writer in one commit.

**Checks added or altered** (owner, class): `ask.py answer` redaction and residue refusal -- data, safety (P13); `redact`, block kind, decoded views, zero-length rule -- data, safety; `load` refusing an empty-matching row or a malformed `decode` -- data, shape; K3 door, the printed line -- data, safety; the no-base proposal and the product-file need -- judgment (`plan` performer), accepted by the G3.C critic and the person at G3.P (P27); the product-file write -- intent (her `permissions` row), safety at X5 and the hook (unchanged).

**Error direction.** `ask.py answer` becomes a redactor, `hits` gains a block kind: toward over-redacting (a false match costs one `<secret>`, she is told; a miss is the defect). Adversarial: a token mid-sentence; `Authorization: ...`; `DB_PASSWORD=<value>`; a secret-named value percent-encoded or JSON-escaped; a key block with no END line; a project row matching the empty string; a row whose only matches are empty; her literal "<secret>"; `--secret-removed` from a performer (refused, launch env, C4-3); the session replacing only a key's header (residual, F-OB2-9). The `plan` performer now proposes a build running downloaded code: toward closed -- nothing outside the approved root without her row; X5 at exit.

## 2. What the passages deliver

- Producers: page `automate.md` (C2-3); `findings` `about: plan:where_tests` (`plan` performer, A2 F71); the root (approval move, A10); `commands.test` and the superseding entry (`tests` performer, `knowledge.py`); `permissions` rows, the redaction call, `notice`, printed line, `--secret-removed`, row `secret_removed` (C4-3: `ask.py`, `questions.yaml`); `redact`, block kind, `decode` reading (C4-11); R5 block row and `decode` key (C4-10: `secret-patterns.yaml`); K3 door (C4-5); `collect.py` (C4-9); `stand.py` masking (C4-4 via A9); seeded tasks (C2-6's set). No new record field.
- project differs: a test base the project keeps -> followed; none -> a proposed base in its own root, her approval; a product file her way needs -> A2's one question; her secret formats -> `secret_patterns`, `stand` values through C4-11; her chat language -> the telling in it; `<secret>`, `secret_removed`, `--secret-removed`, `decode`, `block_regex` -> n/a -- package-internal.
- free agent: no -- it installs into the product manifest unasked and keeps a pasted token; the factory builds in an approved root, asks once, stores her answer redacted and tells her once. Cost: one more manifest (`estimate, not verified`).

## 3. Passages (walk-draft form)

**OB2-P1** part2b, C2-3 Delivers. Old: «An explicit run request uses the stated expectation sources and returns actual observations and gaps.» New: «An explicit run request uses the stated expectation sources and returns actual observations and gaps. `automate`, NO TEST BASE (W-126, superseding W-23; OB-2): when the project shows no working test base (OB-1's `test_base` entry none or stub, when present, or the `plan` performer's own look finds no test file that runs) and the plan automates a check, "Where tests go" proposes a minimal base -- framework and version by the performer's judgment from the stack (AR-2; a `runner-forms.yaml` row is an example, never a condition), a new tests root (`findings` `about: plan:where_tests`, `kind: tests_root`) with its own dependency manifest, lock file and configuration, and the one command that runs it -- with its reason in plain words; a stub or abandoned set is revived the same way. The G3.P approval is the one ask and writes the root (A10); the `tests` stage builds the base inside it before its first test (install, configuration, one sample test run by `run_tests.py run`), then writes `commands.test` `found:<the root's manifest>` and an entry superseding the `test_base` entry when present (root, framework, command). A product file only by A2's road; under her `allow` the dependencies go where she allowed and the root carries no manifest of its own.»
- FA: a free agent edits the product manifest; the page keeps the product behind the approval it already asks.

**OB2-P2** part2b, C2-3 keys. Old: «- keys: as C2-2; K5» New: «- keys: as C2-2; K6 (OB-2) the `automate` seeded set (C2-6 form, key written before the run) gains two tasks: a fixture product with a product manifest and no test file -> "Where tests go" names a new tests root with its own manifest, and after the approval the `tests` diff holds no product manifest or lock file change and one sample test ran; the same fixture with a CONTRIBUTING rule keeping test dependencies in the product manifest -> one `outward_permission` entry naming that manifest and its lock file in the G3.P message, the reason given, asked once; K5»
- FA: no seeded check of either case exists for a free agent.

**OB2-P3** part3b, C4-3 Delivers. Old: «stores the answer byte-equal with `executor` (the stage that acts);» New: «stores the answer byte-equal with `executor` (the stage that acts), one exception (OB-2): before anything is stored `ask.py` passes `--words` through C4-11's `redact` over `load(root, knowledge)` (the table, the `secret_patterns` rows, the `stand` secret values, as `secrets.py` reads them), so the row, a `--scope project` words file and every copy taken from the row (knowledge, `permissions`, `passes`, `decisions`, the relaunch block, the facts, the report) hold `<secret>`, the value never printed or journaled; any replacement, or `--secret-removed` (the session's own replacement after a `secrets` refusal, C4-5 K3), makes `ask.py` tell her once in `chat_language` with row `secret_removed` of `questions.yaml`: a value that looks like a secret was not kept, and a value the work needs is given by the name of the variable or file holding it (S10), never by value -- one `notice` (row `closed: shown`) for a story answer, one printed line for the session to show as printed under `--scope project` (no record row; the line `collect.py words` prints); a residue (a row still found not wholly inside one `<secret>` token) -> nothing stored, the question stays open, `refused: the answer still holds a secret after redaction (row <id>); door: <door>`: for a project row "ask the person about that row (ask.py ask --form critical --about knowledge:secret_patterns, naming it)", the door C4-5 and C4-9 give that cause, where a row she fixes (C3-6) lets the answer sent again be stored and a row she keeps leaves her words to be sent again without the part it matches; for a table row (R2, R4 can span a `<secret>`) "ask the person to send it again without that part", since no answer changes a table row; an answer to a question `about: knowledge:secret_patterns` is redacted by the table alone, so a row she must fix never hides her fix; errs toward over-redacting;»
- FA: a free agent keeps her token in context; `ask.py` stores it replaced and tells her.

**OB2-P4** part3b, C4-3 edges. Old: «answer over 64 KB -> stored whole (no cut), the message to the executor points to the row;» New: «answer over 64 KB -> stored whole (no cut), the message to the executor points to the row; an answer holding a secret value (OB-2): a token mid-sentence, two tokens, an `Authorization:` line (the rest of the line), `DB_PASSWORD=<value>` (the name's tail too: over-redacting, she is told), a `stand` secret value of 8+ characters, a JSON-escaped or percent-encoded value (its word replaced whole), a pasted private key block, plain or encoded as one word (header to its END line, else to the end of her words) -> each replaced, told once; a value under 8 characters, a passphrase with spaces, a secret no row names -> not seen (residuals of C4-10 R1, C4-11 K2) and stored, nothing later catching it: the `secrets` hook gating the facts and the report reads the same rows on raw lines (C4-5, `hits`), C4-9's read-back covers the archive alone; the session replacing only a key's header after a K3 refusal -> the body matches no row and is stored (residual F-OB2-9; K3's door names header to END); her literal "<secret>" -> stored as typed, no telling; a project row matching most text -> her words mostly `<secret>`, told once; a malformed project row, one matching the empty string included -> refused by `load`, redacted by the table alone, stored, a gap line naming the row and its door (C4-11 edges); non-UTF-8 words -> bytes outside the replaced spans kept; the secret table unreadable -> nothing stored, the question stays open, door "restore `secret-patterns.yaml` (C1-5): reinstall the package";»
- FA: each edge keeps her answer storable or names the door.

**OB2-P5** part3b, C4-3 keys. Old: «K1 answer stored byte-equal with executor;» New: «K1 answer stored byte-equal with executor; K1b (OB-2) an answer holding a GitHub token and a `stand` secret value, both assembled at run time -> two `<secret>`, the rest byte-equal, one `notice` row `closed: shown`, the value in no record, knowledge, journal or printed byte; a percent-encoded secret-named value -> its word replaced; a key block assembled at run time (a header line naming an OpenSSH private key, three body lines, its END line) -> one `<secret>` header to END; a `stand` value `ab/cdefgh` inside a URL's user-and-password part -> the literal row replaces it, the rescan finds R4 `url-userinfo-password` over the `<secret>` -> refused, door "send it again without that part", and the answer so sent stored; `--secret-removed` with clean words -> stored as given, one `notice`; a clean answer -> no `notice`; a `--scope project` answer with a token -> `<secret>` in the words file, one printed line, no record row; the table unreadable -> refused with its door; a fixture project row matching `<secret>` and the next character, over a token followed by that character -> refused naming the row with the `secret_patterns` door, that door's `ask.py ask` allowed, and after the fixed row the same answer stored (P15); a fixture project row matching the empty string -> redacted by the table alone, stored, a gap line; a `secret_patterns` answer under a row matching everything -> redacted by the table alone, stored;»
- FA: the keys prove the value never lands.

**OB2-P6** part3b, C4-3 test. Old: «revocation, `template_missing` | frame 2a, 2d, D3; plan 1.7;» New: «revocation, `template_missing` | frame 2a, 2d, D3; plan 1.7; rows redaction {token and `stand` value with one `notice`, a percent-encoded value, a key block, `--secret-removed`, clean answer, `--scope project` file and printed line, a project-row residue refused with the `secret_patterns` door and stored after the fix, a table-row residue refused with "send it again without that part", empty-matching project row, table unreadable, `secret_patterns` answer by the table alone} | OB-2, P13, P15;»
- FA: as OB2-P5.

**OB2-P7** part3b, C4-3 deps. Old: «C4-4 (`executable_where`), C4-6 (`docs_given`);» New: «C4-4 (`executable_where`), C4-6 (`docs_given`), C4-11 (`load`, `redact`: the answer row's redaction, OB-2);»
- FA: n/a -- deps.

**OB2-P8** part3b, C4-5 keys. Old: «K3 a secret pattern refused;» New: «K3 a secret pattern refused, door "write it again with each matched part replaced whole by `<secret>` (a header's name included; a private key block whole, header to its END line); a value the work needs is named by its variable, never written (S10); a person's answer goes through `ask.py answer` with `<secret>` in place and `--secret-removed`, which tells her once (C4-3, OB-2)", and that door's `ask.py answer` call allowed by the same hook (P15);»
- FA: the refusal leaves the session a move instead of a lost answer.

**OB2-P9** part3b, C4-9 Delivers. Old: «`collect-redaction.yaml` (R13-R18) and the secret rows through C4-11's `load` (R1-R10, R12, R21) BEFORE reading any file» New: «`collect-redaction.yaml` (R13-R17) and the secret rows through C4-11's `load` (R1-R10, R12, R21, and R18's decode limits, the table's `decode` key) BEFORE reading any file (a secret match replaced only through C4-11's `redact`, the one replacement `ask.py answer` uses; R13-R17 read decoded views with the same limits; the read-back's secret half (Q23) is `redact` over the archive text, any replacement or residue refusing; OB-2)»
- FA: the collector redacts by the one replacement.

**OB2-P10** part3b, C4-9 Delivers (5). Old: «reads her words on stdin and writes them byte-equal to `<work_root>/collect/words/<stamp>-request.txt`» New: «reads her words on stdin and writes them byte-equal, save a secret value replaced by `<secret>` through C4-11's `redact` (OB-2; on a replacement one line printed for the session to show as printed, its words row `secret_removed` of `questions.yaml` in her chat language), to `<work_root>/collect/words/<stamp>-request.txt`»
- FA: as OB2-P3, with no story open.

**OB2-P11** part3b, C4-9 keys. Old: «one unsplit text -> problems file only and the flag in the manifest;» New: «one unsplit text -> problems file only and the flag in the manifest; a token assembled at run time in her answer or the `collect.py words` input -> `<secret>` in its place, the rest byte-equal, one printed line (OB-2);»
- FA: as OB2-P10.

**OB2-P12** part3b, C4-11 Delivers. Old: «`token_regex` per line); a refusal is one exception whose text names file, row and door.» New: «`token_regex` per line; `block_regex` over the whole text, at the line its match starts; a zero-length match is no match); `redact(table, text)` (OB-2; `table` the value `load` returns) -> (the text with every match replaced whole by `<secret>`, overlapping or touching spans merged, `path_glob` rows not applied: `token_regex` rows per line on the raw line and its decoded views, `block_regex` rows on the raw text and on each line's decoded views (an encoded block is one word); a decoded view decodes each word (a run of non-space characters) by up to `decode.unescape_rounds` JSON-unescape and `decode.percent_rounds` percent-decode rounds, and a match seen only in a view replaces every raw word it overlaps; the ids of the rows replaced; the residue: rows the same reading finds in the result not wholly inside one `<secret>` token, a table row included) -- the one replacement for every reader removing a secret before it stores or prints (C4-3 `ask.py answer`, C4-9 `collect.py` and its read-back, A9 masking; A25 replaces nothing, it refuses on `hits`, unchanged); `load` returns one table value: its rows, read as today (K4 parity; the callers' shape and the subcommand's output unchanged), plus `decode`, the table's key, the limits' one home (absent, or not two non-negative integers -> refused as the table is; no constant in the parser); `load` also refuses as malformed a `token_regex` or `block_regex` row whose pattern matches the empty string; bytes outside the replaced spans kept, non-UTF-8 included; `redact` is called in-process as `load` and `hits` are, never added to the `factory secret_rows` subcommand (its one caller, the forge's `secret_scan.py`, replaces nothing); a refusal is one exception whose text names file, row and door.»
- FA: one replacement keeps every reader on one reading of the table.

**OB2-P13** part3b, C4-11 amends. Old: «so do A25 `evidence.py replay`, A9 masking and C4-9 `collect.py`.» New: «so do A25 `evidence.py replay` (`hits` only: a match refused, nothing replaced, unchanged), A9 masking, C4-9 `collect.py` and C4-3 `ask.py answer` (these three replace only through `redact`, OB-2).»
- FA: n/a -- callers.

**OB2-P14** part3b, C4-11 keys. Old: «K4 `load(root, None)` gives the rows and refusals today's `load_table` gives on `test_hooks.py`'s table cases.» New: «K4 `load(root, None)` gives the rows and refusals today's `load_table` gives on `test_hooks.py`'s table cases. K5 (OB-2) `redact` over a token assembled at run time mid-line -> `<secret>` and its row id, residue empty; two overlapping matches -> one `<secret>`; a project row and an 8-character `stand` value replaced, a 7-character one not; a percent-encoded and a JSON-escaped secret-named value -> the raw word replaced; a key block assembled at run time -> one `<secret>` header to END, without END to the end, `hits` naming the block row at the header line; the same block percent-encoded as one word -> that word replaced; a project row matching `<secret>` and the next character, over a token followed by that character -> a residue naming the row; a project row matching the empty string -> refused by `load` naming `secret_patterns` and the row (K3's road); a pattern whose only matches are empty -> no hit, nothing replaced; a table without `decode`, or with a malformed one -> refused naming the table; a non-UTF-8 line -> bytes outside the span kept.»
- FA: as OB2-P12.

**OB2-P15** part3b, C4-11 test. Old: «`test_secret_rows.py` load {imports, table only, project rows, values of 8 and 7, malformed key, unreadable table, parity}» New: «`test_secret_rows.py` load {imports, table only, project rows, values of 8 and 7, malformed key, unreadable table, parity, empty-matching row, `decode` absent and malformed}, redact {token, overlap, project row, values of 8 and 7, encoded views, key block with and without END, encoded block, residue, zero-length matches, non-UTF-8}»
- FA: as OB2-P12.

**OB2-P16** part3b, C4-11 Readers. Old: «`evidence.py`, `collect.py` (built on it by their amended texts)» New: «`evidence.py`, `collect.py`, `ask.py` (built on it by their amended texts; `stand.py`, `collect.py` and `ask.py` replace through `redact`, OB-2)»
- FA: n/a -- readers.

**OB2-P17** part4-2, A9 Delivers, two Olds. Old: «masked before print and store through C4-11's `load` and `hits`» New: «masked before print and store through C4-11's `load` and `redact` (OB-2)». Old: «(its output, filtered through the secret table)» New: «(its output, filtered through C4-11's `redact`)»
- FA: as OB2-P12; A9's "masked by the table" edge stays true, unchanged.

**OB2-P18** part3b, C4-9 keys. Old: «one JSON-escaped and one percent-encoded secret» New: «one JSON-escaped and one percent-encoded secret, a private key block (header, body lines, END line: one token header to END, OB-2)»
- FA: as OB2-P9.

**OB2-P19** part3b, C4-9 test. Old: «planted classes R1-R18 and R1's residual | Q22, AR-15;» New: «planted classes R1-R18 and R1's residual | Q22, AR-15; `words` with a token -> `<secret>` in the file and one printed line | OB-2;»
- FA: n/a -- test line.

**OB2-P20** part3b, C4-9 tables. Old: «with Q27 read as "summary with the real path, parts named, every gap line shown, no line cap (decision 2, W-353); delete it if you do not want to send it";» New: «with Q27 read as "summary with the real path, parts named, every gap line shown, no line cap (decision 2, W-353); delete it if you do not want to send it", and R18 read as landing in the secret table's `decode` key, read through C4-11's `load` and `redact` (OB-2);»
- FA: n/a -- table pointer.

**OB2-P21** part3b, C4-10 amends. Old: «R5 widened, as table R writes them» New: «R5 widened, as table R writes them, then made a block (OB-2): kind `block_regex` (id kept), its pattern R5's header, then a lazy run of any characters, newlines included, up to the same header form with END in place of BEGIN, or to the end of the text (`\z`), the table's own text matching no row (K5); and the top-level key `decode`, `unescape_rounds` 8 and `percent_rounds` 3 (R18's limits, their one home, required by C4-11's `load`); the schema stays `secret-patterns/1` (today's `load_table` reads only `schema` and `rows`, so `decode` lands any time), but today's `check_row` accepts `path_glob|token_regex` only (`KINDS`, forge/hooks/secret_scan.py), so the R5 kind change lands in the step placing this card's `secret_scan.py.next`, never before (else every commit fails closed)»
- FA: the block row ends the body leak at every reader at once.

**OB2-P22** part3b, C4-10 keys. Old: «K1 each new row matches its run-time positive, each AD item as decided;» New: «K1 each new row matches its run-time positive, each AD item as decided; R5's block over a key block assembled at run time -> one hit at the header line, the staged file refused through `secret_scan.py` (OB-2);»
- FA: as OB2-P21.

**OB2-P23** part3b, C4-5 test. Old: «a project secret row and a `stand` value matched through C4-11 | AR-15, FK8 (a);» New: «a project secret row and a `stand` value matched through C4-11 | AR-15, FK8 (a); K3: a token in a write refused with its door, the door's `ask.py answer --secret-removed` with `<secret>` in place allowed, a key block assembled at run time refused at its header line | P15, OB-2;»
- FA: n/a -- test line.

**OB2-P24** part3b, C4-11 deps. Old: «C3-2, C3-6, C4-4 with A9, C4-5, C4-10 and C4-9 depend on it.» New: «C3-2, C3-6, C4-3, C4-4 with A9, C4-5, C4-10 and C4-9 depend on it.»
- FA: n/a -- deps.

**OB2-P25** part3b, C4-11 edges. Old: «a project row kept as a `.bin` (S11) is not compiled and refused the same way, its bytes kept (ruling Л);» New: «a project row kept as a `.bin` (S11) is not compiled and refused the same way, its bytes kept (ruling Л); a row whose pattern matches the empty string is malformed, refused the same way (a table row: the table fails closed; a project row: the table alone, the gap line and its door; OB-2);»
- FA: a catch-all pattern is refused with a door instead of blocking everything.

**OB2-P26** part4, A2 Delivers. Old: «Tests inside a product source file (inline tests): the factory never writes into a product source file; it proposes a separate test file (a tests root or a test-form path), and where the project's way is inline, one question to the person (`permits` naming that file; her `allow` writes a `permissions` row, C4-3) -- the known cost (plan v1.10 F5).» New: «A product file the project's way needs (inline tests inside a product source file, test dependencies in a product manifest and its lock file; OB-2): the factory never writes into a product file by practice; it proposes a separate test file or root (a tests root with its own manifest, or a test-form path), and where the project's way needs the product file (a found rule, or a tool that cannot use a separate one, by the performer's judgment), one `outward_permission` question to the person (`permits` naming those files, the reason the found rule and what the separate place costs; due at the plan stop, so it rides G3.P's one message, C4-3 K17; her `allow` writes a `permissions` row for those files only, `go_on_without` keeps the separate place; asked once in the story) -- the known cost (plan v1.10 F5).»
- FA: one general road asks once where a free agent edits unasked.

**OB2-P27** part2b, C2-3 project differs. Old: «- project differs: level words, case store -> the project's (Д, В).» New: «- project differs: level words, case store -> the project's (Д, В); a test base the project keeps -> followed; none -> a proposed base in its own root, her approval at G3.P; a product file her way needs -> A2's one question (OB-2).»
- FA: n/a -- the card's own line.

**OB2-P28** part3b, C4-10 owns. Old: «secret-patterns.yaml (rows), C:/QAFactory/forge2-repo/forge/tests/test_hooks.py (rows, the URL cases, the fixture)» New: «secret-patterns.yaml (rows, `decode`; OB-2), C:/QAFactory/forge2-repo/forge/tests/test_hooks.py (rows, the URL cases, the fixture; the `table()` docs over `FIX` gaining `decode`, OB-2)»
- FA: n/a -- owns.

Dependency notes (no passage here): OB-1's secret edge and trace 2 ("the base's manifest: OB-2") are OB-1's; ORDER: OB-2 applies after OB-1 (applied first, "when present" reads empty, nothing breaks). SF-1's SF15 (C4-3 keys), SF30c (the C2-3 sentence before OB2-P1's Old) and five-projects-fix (end of C2-3's keys line, disjoint from OB2-P2's Old): all apply. PN-2, HP-1, GK-1, RD-1: no Old touched. OB2-P3's Old is landed p2a2's New, P7's landed l14's, P20, P23, P25's landed p2c's, P27's landed p1c's: no live owner.

## 4. Test lines (strongest first)

- `factory/tests/test_ask.py` rows redaction {OB2-P6's set} | OB-2, P13, P15.
- `factory/tests/test_secret_rows.py` load and redact {OB2-P15's sets} | AR-15, C4-11 K5.
- `factory/tests/test_hooks.py` K3 row {OB2-P23's set} | P15.
- `forge/tests/test_hooks.py` R5 block row (C4-10 K1, OB2-P22) | R5.
- `factory/tests/test_collect.py` `words` row and the block in K3's set (OB2-P18, P19) | OB-2.
- seeded `automate` tasks (OB2-P2) | W-126, judged by the set's key, never a unit test of page wording (AR-29).
Every secret and key block in a test is assembled at run time (C4-9 K3).

## 5. Forks (options, recommendation)

- **F-OB2-1** no-base card: (a) C2-3 `automate`, drafted; (b) C2-4, `tests` only; (c) A10/A2, rights cards. Rec (a) (review: fit).
- **F-OB2-2** dependencies kept in a product manifest: (a) separate root plus one `outward_permission` by A2's road (OB2-P26), drafted; (b) follow the practice unasked: illegal (A10, 2g); (c) never, no question. Rec (a) (review: fit).
- **F-OB2-3** the replacement's home: (a) `redact` in C4-11, drafted; (b) `ask.py` imports `collect.py`'s; (c) refuse any answer with a match. Rec (a) (F3 fixed).
- **F-OB2-4** the session's own command holds the value. A read claim, not a live-state check (factory unbuilt): C4-5 gives `secrets` "before-tool on write/edit/exec tools" with an event carrying `command`; C4-3 puts her words on the command line (`--words "<verbatim>"`); C4-5 does not say `secrets.py` passes `command` to `hits`, so the hook "may" refuse. (a) K3's door plus `--secret-removed`, owed either way, drafted; (b) no hook change: a doorless refusal. Rec (a).
- **F-OB2-5** key body: (a) residual; (b) R5 a block read by `hits` and `redact`. Drafted (b) by the brief.
- **F-OB2-6** decoded views at answer time: (a) not read (its "net" premise false); (b) `redact` reads them, limits in the table. Drafted (b) by the brief.
- **F-OB2-7** table unreadable at answer time: (a) nothing stored, door "restore", drafted; (b) stored unredacted. Rec (a) (review: fit).
- **F-OB2-8** `hits` reading decoded views (the outward `secrets` hook and the forge commit gate read raw lines, so an encoded secret a performer writes reaches the report): (a) residual named; (b) `hits` reads the same views. Lead's ruling: (b), as its own node the Lead opens (it touches the forge commit gate, C4-10 K5); outside OB-2, which names the residual (OB2-P4) until that node lands.
- **F-OB2-9** the session replacing only a key's header after K3 (body passes): (a) residual named, K3's door names header to END; (b) a base64-line heuristic. Lead's ruling: (a), named in OB2-P4.

## 6. Small choices closed

1. Token `<secret>` (table R); R1 excludes `<`. 2. No new record field. 3. Flag `--secret-removed` (refused under a launch env). 4. Bytes outside replaced spans kept. 5. No row id in the telling. 6. One telling per answer. 7. The base in "Where tests go"; no C3-5 form change. 8. No new gate row (ceiling 50, W-409JGZ, untouched). 9. R18's limits only in the table's `decode` key, absent -> refused (the Lead's ruling, F13); every fixture table a parser test builds carries it. 10. R5 keeps its id; its kind change rides the switch. 11. The printed line's words from row `secret_removed` (C4-9 K9), so `collect.py` reads `questions.yaml`. 12. The zero-length rule in `hits` too. 13. A view match maps back by whole raw words (always mappable).

## 7. Readers

No readers list attached; per file (`estimate`: the Lead runs `dispatch.py` readers for the owns).
- `automate.md`: `context.py`, `critic.py` (G3, G4), `pages_check.py`, the C2-6 set, `carry.py` -- unchanged.
- `ask.py` (`answer`): the session, `run_stage.py`, the conductor, `knowledge.py` (copies redacted words), `docs_build.py facts`, `context.py` -- unchanged; `test_ask.py` -- C4-3 stream.
- `questions.yaml` row `secret_removed`: `ask.py`, `rows.py` load and W1, `collect.py` (new reader, C4-9 stream).
- `secret_rows` (`redact`, block kind, `decode`, empty-match refusal): `ask.py`, `collect.py`, `stand.py` (change); `secrets.py`, `evidence.py`, `rows.py` (unchanged: `load`'s table value reads its rows as today, `decode` beside them; `hits` keeps its shape); `secret_scan.py` (subcommand unchanged; the block through `hits` after the switch). Lands as `<file>.go.next`, placed by the Lead with `python -B forge/tools/factory_build.py host` (C1-5 edge).
- `secret-patterns.yaml` (R5 kind, `decode`): `forge/hooks/secret_scan.py` today (`KINDS` refuses a third kind -> lands with the switch; `decode` ignored); `pre-commit`, `pre-push` (through it); `forge/tests/test_hooks.py` (its `table()` docs over `FIX` gain `decode`, C4-10 stream, OB2-P28; `test_scan_staged` scans the live table with fixture rows: unchanged); the parser (C4-11 stream); `forge/mechanisms.json` row `factory/data/secret-patterns.yaml` ("18 nonblank lines": stale count, C4-10 stream); `forge/tools/words.py` (prose only).
- `collect-redaction.yaml` (loses `limits`), `collect.py` -- C4-9 stream; `stand.py` -- C4-4 stream (`run_tests.py` unchanged); `secrets.py` K3 door -- `host_adapter.py render`, `test_hooks.py`: door text only.
- Grep over `dispatch.py::READER_ROOTS` less `RECORDS`, `-i`, pattern `secret-patterns|secret_rows|collect-redaction|stand\.py|redact|block_regex|questions\.yaml`: `forge/` less specs 18 in 5 non-record files (`pre-commit` 1, `secret_scan.py` 5, `mechanisms.json` 2, `test_hooks.py` 8, `words.py` 1), `factory/` 1 (the table), `measure/tools/` 1 (`redacted_thinking`, unrelated), `.claude/`, `.github/`, `CLAUDE.md`, `AGENTS.md` 0; control: `secret_scan.py` hit. Kind readers, `token_regex|path_glob` less `forge/specs/`: `secret_scan.py`, `test_hooks.py`, the table, seeded copies under `measure/seeded/`, `measure/runs/` (outside READER_ROOTS).
Blind spots: transitive -- `knowledge.py` copies redacted words, `arm.py prepare` writes none; built name -- none; pinned -- `<secret>` (0 in the roots), the mechanisms count; short stem -- `redact` (above); prose -- OB-1's draft, the architecture report; stale base -- not measured (no shell).

## 8. DoD and trail

DoD, change checks: AR-15 -- `<secret>` in `factory/tools/` and `factory/hooks/` only in the parser (Grep with a control), decode limits only in the table's `decode` key (Grep the parser for the two limit values: 0; control: the table), an absent key refused; AR-16 -- no telling text outside `questions.yaml`; P15 -- every door here opened by a test (section 4); Writing factory code -- secrets and key blocks assembled at run time, one new pattern proved; C1-2 -- no language or runner name outside `## Examples` of `automate.md`; `secret_removed` and its writer in one commit; the parser as `.go.next` with `factory_build.py host`; the R5 kind change with `secret_scan.py.next`; `python -B forge/tools/refs.py check` green.

Trail:
- Read whole: review t-9793JGZ; r0; C4-3, C4-5, C4-9, C4-10, C4-11; C2-3; A2 Delivers; A9 head and Delivers; table R.
- Read in part: C1-5 edges, C1-8 amends; A25 K2; `secret_scan.py` (`KEYS`, `KINDS`, `check_row`, `load_table`); the table rows 1-13; `test_hooks.py` table lines, `test_scan_staged`; `mechanisms.json` rows 17, 27-31; go-followups-cards G33, G41; OB-1 r2 (revision, `test_base`, trace 2); W-405JGZ, W-409JGZ record lines; `dispatch.py` READER_ROOTS, RECORDS.
- Measured (Grep): each new Old once in its part (part 3b: the C4-10 amends and K1, C4-9 K3, test, Delivers and tables, C4-5 test, C4-11 deps and edges Olds; part 2b: `- keys: as C2-2; K5`, the project differs line; part 4: the A2 sentence; part 4-2: both A9 Olds); r0's 16 Olds recounted by the review (16 of 16). New Olds in `forge/specs/20261208-*-draft.md`: 0 outside this draft except landed p2c (3), p1c (1); the A2 Old 0 (control: `so do A25` found here with the same glob).
- r2: review t-9805JGZ whole; `FIX`, `table()` in `forge/tests/test_hooks.py`; OB2-P28's Old once in part 3b, in no 20261208 draft (Grep).
- Size: r1 36,392 bytes (`wc -c`, re-review); r2 `estimate` about 39,000; the Lead re-measures.
