# Slimming pass over C4-1, C4-3, C3-1, C4-5 (L-194JGZ, W-418JGZ) -- draft by the Architect, 09.12.2026

source: the owner's word W-418JGZ ("slimming now plus a signal"); work list L-194JGZ; measure/runs/20261209-code-size/result.md. Decision D-52HOU.
handoff: this file, whole. Apply: the Lead, after one critic pass as a plan (each Old once in its base; the seams of section 4).
DoD (this draft): `python -B forge/tools/refs.py check`; each Old counted once in its base (section 6).

## 1. The rule of the pass

A refusal or a mechanism of code stays only when it is (a) a gate or security (BOOT "What light means": minimum code), (b) an owner's word, or (c) a help the agent cannot give itself (a fresh context, a launch, one writer of a shared file). It goes when a free agent with the craft page does the same unaided, or when it only measures.

The four cards were read whole at HEAD c9be083 (bodies 43,730 / 41,676 / 21,963 / 21,406 bytes). Most of their weight is (a) and (b): the pass cuts eight mechanisms and names what it kept and why. The text shrinks little (9,606 -> 4,003 bytes over the passages); the code shrinks more, because each cut removes a branch with its states, relaunch kinds and test rows.

## 2. What is cut

| cut | card | mechanism | why it goes | what stands instead |
|---|---|---|---|---|
| 1 | C4-1 | at delivery a case changed after its row: author relaunch, a critic round, a delivery retry, the stage held meanwhile (the Lead's R16) | a defect road after G6.P built as a second small flow; no owner's word asks for it | the hash check stays (she gets what the critic judged); the item is `not_sent`, named in the report |
| 2 | C4-1 | after her answer on a write made without permission: a `report` relaunch, a critic round, D1 again (my D-49HOU, clause on the report) | every other delivery state is told by a message, not by a rewritten report | facts rewritten by code, one `notice` naming the row and her answer |
| 3 | C4-1 | resume with an unmeasured build: a relaunch to look for a build command, a second probe, a question at first need | saves reruns only; a rerun is the safe side and what a free agent does | nothing reused, rows rerun; her word only at a stop that is due |
| 4 | C4-3 | SHAPE ADVICE: a presence check of wording on every message, `shape_breaks` in the journal | it never refuses and helps no one at run time; it only counts | the `questions` page's rule, judged by the critic |
| 5 | C3-1 | content that is not UTF-8: transparent escape, private-use mapping, `.bin` files written by code, the 65,536-byte split | the performer writes its batch itself and can save raw bytes as a file; the factory code is Go (D-40), where this Python-shaped machinery has no base | a non-UTF-8 batch is refused with a door (save the bytes as a file, name its path); any size is stored whole |
| 6 | C3-1 | the batch cap of 500 rows | a limit on the factory's own write that protects nothing | no cap |
| 7 | C4-1 | an `ask` unknown nobody asked about: one relaunch made for it, then `no_move` | asking is the performer's craft; the verdict is never `met` either way | printed as a `default` unknown, named in the report |
| 8 | C3-1, C4-1 | `bind`: an artifact kept with `bind.yaml` when the record is busy, re-hashed and landed later with its input checks | a rare event (the lock waits 10 s) served by a second landing road with its own hash and freshness rules | the tool prints where the output is kept and the door: run again, or `run_tests.py record --output` |

## 3. What is kept, and by what

- C4-1: the launcher, states and stops (BOOT provisions 1, 4, 7; W-353); the agent-led path (W-403JGZ); stage-4 order and case returns (W-413JGZ, W-415JGZ, W-417JGZ, D-51HOU); waivers (D-38, D-41); the pass binding and X5 on a delivery row (gates; D-49HOU but for cut 2); words riding an option (W-405JGZ); the resume check itself (W-225); the conductor seam (free words classed by a fresh launch, W-401JGZ).
- C4-3: `ask.py` as the one writer of answers, passes and permissions (a gate on writers); DISAGREEMENT (W-401JGZ); the environment options (W-231, W-234); the redaction of her answer (security, OB-2); the two-step G1.P (W-395JGZ); the question cap (BOOT provision 6); the registration answer file (W-408JGZ).
- C3-1: one writer under a lock, the schema check, writer-bound sections, `permitted` with its `at` (X5, D-47HOU), `group_checks` and `stage_groups` (L-190JGZ), the `cases` hash.
- C4-5: nothing is cut. The card is the write fence and the secret gate; every clause read is a refusal with its door or a profile row. Its length is door text, not branches.

## 4. Passages (walk-draft form; base HEAD c9be083)

**SL-1** part 3b, C4-1 `at_stop`, the delivery launch (cut 1). Old: «(a case item whose file's bytes differ from its live `cases` row's `sha256` is left off it and refused on the line `refused: <CASE id> changed after its row; door: the case author relaunched for it`; the door is reached by code: at the delivery launch's return `run_stage.py` relaunches the case author for that case (kind `cases`, its block naming the case and the hash, cause `case changed after its row`), G4.C re-reads the revised case in one fix round (F8) where only findings `about` that case count (a finding `about` another row of that round is named in the report, never a relaunch), then one delivery `retry` launch for that item alone; while this door runs the stage is `held` on that case as on an open `delivery_blocked` entry, never `exited`, and the case has no `delivery` row; a finding `about` the case still open after that round, or a mismatch again at the retry -> the delivering performer writes its `delivery` row `not_sent` with that `why`, named in the report; R15, R16)» New: «(a case item whose file's bytes differ from its live `cases` row's `sha256` is left off it: the delivering performer writes its `delivery` row `not_sent`, `why` `changed after its row`, named in the report; no relaunch and no critic round after G6.P, the case is revised and judged again in a story she starts for it; R15, L-194JGZ)»

**SL-2** part 3b, C4-1 K15 (cut 1). Old: «at G6.P a case file whose bytes differ from its live row's `sha256` -> its upload refused, at the delivery launch's return the case author relaunched for that case, the stage `held` on it, not `exited`, no `delivery` row for it, one G4.C round where a finding about a test of it does not count, named in the report, never a relaunch, then one delivery `retry` for that item, delivered; changed again at the retry -> the item `not_sent`, named in the report (R16).» New: «at G6.P a case file whose bytes differ from its live row's `sha256` -> left off the `deliver:` line, its `delivery` row `not_sent` with `why` `changed after its row`, named in the report, no launch made for it (L-194JGZ).»

**SL-3** part 3b, C4-1 test line (cut 1). Old: «a case hash mismatch at delivery {author relaunch and retry, held meanwhile, test finding not counted, changed again} (K15) | W-415JGZ, W-417JGZ, R15, R16, R18;» New: «a case hash mismatch at delivery {`not_sent`, no launch} (K15) | W-415JGZ, W-417JGZ, R15, R18;»

**SL-4** part 3b, C4-1 `at_stop`, after her answer on a write made without permission (cut 2). Old: «the report is told after the launch by the steps of a fix round (performer, facts, critic, D1) with no move to `fix_round`: the stage stays where the pass left it (C4-1 `refused`: continues where it was refused), with no return to G6.P (her approval stands: the revision adds only what the launch did, C3-7): the `report` performer relaunched once with those answers verbatim and their row ids (not a refusal relaunch, never counted toward `refusal_relaunch_max`) revises the report's Goes outward with the states the launch left, naming each such row written without her permission with its state from the facts (C3-5 `unpermitted`), and records its `delivery` row; facts rewritten (`docs_build.py facts`); the critic re-reads document and facts (C4-2, F8 as at any round); D1 over the revised file; then one `notice` carrying that report (`ask.py ask --form notice --doc`), then the move:» New: «facts are rewritten (`docs_build.py facts`, C3-5 `unpermitted`) and `run_stage.py` sends one `notice` whose text code fills from those rows and her answers, naming each row written without her permission, its state and whether she accepted it; no `report` relaunch and no critic round (her approval stands; every other delivery state is told by a message too; L-194JGZ); then the move:»

**SL-5** part 3b, C4-1 `refused`, WRITTEN WITHOUT PERMISSION (cut 2). Old: «(at the delivery launch's return: the report told after the launch, then as met, C4-1 `at_stop`)» New: «(at the delivery launch's return: the `notice` of C4-1 `at_stop`, then as met)»

**SL-6** part 3b, C4-1 `refused`, WRITTEN WITHOUT PERMISSION (cut 2). Old: «named in the report (at the delivery launch's return the report is told after the launch first, C4-1 `at_stop`), the story» New: «named in the facts and in the `notice` of C4-1 `at_stop`, the story»

**SL-7** part 3b, C4-1 K14 (cut 2). Old: «then one `report` launch with the answer (the relaunch count still unchanged) whose revised Goes outward names I1 written without permission and accepted afterwards, facts rewritten with `unpermitted: accepted <answer id>`, one critic round row with the revised file's `doc_sha256`, one `notice` carrying the report, `exited`; `leave_open` -> the same revision naming I1 not accepted (`unpermitted: open`), then» New: «then facts rewritten with `unpermitted: accepted <answer id>`, one `notice` naming I1 written without permission and accepted afterwards, no `report` launch and no critic round, `exited`; `leave_open` -> facts `unpermitted: open`, the `notice` naming I1 not accepted, then»

**SL-8** part 3b, C4-1 test line (cut 2). Old: «`accept` -> a pass, the report revised and shown by one `notice`, `exited`; `leave_open` -> the report revised and shown,» New: «`accept` -> a pass, one `notice` naming it, no `report` launch, `exited`; `leave_open` -> the `notice` naming it,»

**SL-9** part 3b, C4-1 `stopped`, resume with an unmeasured build (cut 3). Old: «unmeasured -> the stage is relaunched with the unidentified variants named, and its performer first tries every other source it has (the runner's own version output, the project's build files, a version endpoint), each as a build-identity command set `found:<how>` in key `stand` (A9 edges) and measured by `stand.py probe` again; still unmeasured -> nothing is reused, the saved rows stay open named "build not identified", their checks rerun where the stand allows, and the person is asked at the next stop that is due whether the build is the one the saved results name (C4-3: confirmation of a current input); with no stop due (route `none`, or the next due stop past the dependent work) she is asked at first need through `ask.py`, for the dependent checks only, independent work going on; her yes is `person_confirmed`, bound to that build and the rows it names (A9); in `mode: comparison|night`, or while she has not answered, no question: the open rows are rerun or stay open in the report.» New: «unmeasured -> nothing is reused: the saved rows stay open named "build not identified", their checks rerun where the stand allows, the relaunch block naming the unidentified variants (a build-identity command the performer finds is set as A9 says and serves the next probe); the person is asked whether the build is the one the saved results name only at a stop that is due (C4-3; her yes is `person_confirmed`, A9), never by a launch or a question made for it; in `mode: comparison|night` no question (L-194JGZ).»

**SL-10** part 3b, C4-1 keys, resume (cut 3). Old: «unmeasured -> the performer's found build command measured by the probe, else nothing reused, the rows open "build not identified", her word asked at the next due stop, or at first need through `ask.py` when none is due (route `none`), the independent work going on; comparison mode -> no question, the rows rerun;» New: «unmeasured -> nothing reused, the rows open "build not identified" and rerun, her word asked only at a due stop; comparison mode -> no question, the rows rerun;»

**SL-11** part 3b, C4-1 test line (cut 3). Old: «unmeasured -> a found command measured, still unmeasured -> no reuse and asked at the next stop,» New: «unmeasured -> no reuse, rerun, asked only at a due stop,»

**SL-12** part 3b, C4-3 One message per stop, SHAPE ADVICE (cut 4). Old: «SHAPE ADVICE: before a message goes out `ask.py` runs the presence check of RULES Text shown to a person over its body -- form-field names (`record-schema.yaml` `fields`), plugin paths (the factory package's root), dispatch ids (the story journal's `launch` ids), internal row ids (a `record-schema.yaml` `prefix` with its number) not explained at first mention (an id followed by its words in brackets is no break, the `questions` page) -- each token list from its existing table, never a second pattern list; and the `class` presence; the message goes out whatever it finds, never a refusal on wording (F13 (a)); the `docs_given` event of that message (K4) carries `form` and `shape_breaks` (the rule ids found, empty when none), so the share of breaking questions is counted from the journal (C4-6). » New: «The wording of a message is the `questions` page's rule, judged where a critic reads the message; `ask.py` runs no check of wording and journals none (L-194JGZ). »

**SL-13** part 3b, C4-3 Delivers, person classes (cut 4). Old: «a `critical` with no class -> asked, the miss a shape break (below);» New: «a `critical` with no class -> asked as `other`;»

**SL-14** part 3b, C4-3 K15 (cut 4). Old: «K15 a body with an unexplained row id -> shown, named in `shape_breaks`; "TS-14 (the import size limit)" -> no break; class `frobnicate` -> `other`;» New: «K15 class `frobnicate` -> `other`; a `critical` with no class -> `other`;»

**SL-15** part 3b, C4-3 test line (cut 4). Old: «shape breaks shown and journaled, explained row id no break, » New: «»

**SL-16** part 3b, C4-3 error direction (cut 4). Old: «a shape break never holds a message, » New: «»

**SL-17** part 3, C3-1 edges, content the reader cannot decode (cut 5). Old: «a batch that fails strict UTF-8 decoding is decoded with `surrogateescape`, each escaped byte (U+DC80..U+DCFF) mapped to U+F780..U+F7FF before the YAML reader and restored per scalar after it; a batch that decodes is read as is; a failing batch that already holds a code point in U+F780..U+F7FF is kept whole as one `.bin`, each scalar of its rows holding `bytes: <path> sha256:<h>` of that `.bin`, none restored, never refused (S11); a scalar holding escaped bytes, or over 65536 bytes, is written byte for byte to `<story>/bytes/<row-id>-<field>.bin` beside the record, the field holds `bytes: <path> sha256:<h>`, the `ok` line names it, never refused (ruling Л); only a structural YAML error refuses the batch, naming the byte offset, door "rewrite the batch";» New: «a scalar of any size is stored whole in the record (no split, no cap); a batch that is not UTF-8 is refused naming the byte offset, door "save those bytes as a file under the story folder and name its path in the row; write the batch itself in UTF-8"; a structural YAML error is refused the same way, door "rewrite the batch" (L-194JGZ);»

**SL-18** part 3, C3-1 K9 (cut 5). Old: «K9 a non-UTF-8 scalar lands as a `.bin` whose sha256 matches its input bytes, the batch accepted;» New: «K9 a non-UTF-8 batch refused with its door, the same bytes saved as a file and named by path accepted; a 70,000-byte scalar stored whole;»

**SL-19** part 3, C3-1 project differs (cut 5). Old: «size and encoding of content -> kept (Л).» New: «size of content -> kept; content that is not UTF-8 -> kept as the performer's own file, named by path (L-194JGZ).»

**SL-20** part 3, C3-1 test line (cut 5, cut 6). Old: «level word, rung rows, undecoded and oversize scalars,» New: «level word, rung rows, a non-UTF-8 batch and an oversize scalar,»

**SL-21** part 3, C3-1 edges, the batch row cap (cut 6). Old: «batch over `record_batch_max` (data, 500) rows -> refused naming the count, door "split the batch" (a limit on the factory's own write, never on content; AT 500 accepted); » New: «»

**SL-22** part 3, C3-1 test battery (cut 6). Old: «battery (empty, 500/501 rows, deep nesting,» New: «battery (empty, deep nesting,»

**SL-23** part 3b, C4-1 `open`, an `ask` unknown nobody asked about (cut 7). Old: «with no such question (the performer asked none, C3-3) the step waits for one relaunch of the performer with the unknown in its block (relaunch block; not counted toward `refusal_relaunch_max`), and the same unknown at the return of that relaunch (its relaunch file's cause naming that rule) with still no such question -> `no_move` (the conductor may ask, K5);» New: «with no such question (the performer asked none, C3-3) it is printed as a `default` one: asking is the performer's craft, never a launch made by code (L-194JGZ);»

**SL-24** part 3b, C4-1 Relaunch block (cut 7). Old: «, for an unknown relaunch (`open`, exit 3) every such `unknowns` entry as printed with its rule's `door` words and the cause `unknown <rule id>[, <rule id>]` naming every `ask` unknown with no such question, and the line "make readable what `why` names, or ask: `ask.py ask --form critical` with the rule's rows in the question's `holds`"» New: «»

**SL-25** part 3b, C4-1 K3 (cut 7). Old: «an unknown relaunch every `unknowns` entry it names byte-equal; » New: «»

**SL-26** part 3b, C4-1 test line (cut 7). Old: «with none -> one relaunch naming it, the same at its return -> `no_move`; two with none -> one relaunch naming both, both entries byte-equal;» New: «with none -> printed as a `default` one, no relaunch;»

**SL-27** part 3, C3-1 CLI, `bind` (cut 8). Old: «; `bind <artifact-id>|--all`: reads `<story>/runs/<artifact-id>/bind.yaml` (C4-4), re-hashes the artifact and, when the hash matches and the inputs still apply (checks and obligations live; build identity equal to the live one when recorded), adds the kept batch once, its rows carrying `bound_late: <capture time>`; otherwise, or when the record now refuses the batch's content (any refusal but busy or unreadable), adds one `findings` row naming the gap (`artifact`, kept path, why: artifact missing, hash differs, which input changed, or the refusal text) and no result row, so the debt stays (G4.2) until a new run, evidence or reason; either way `bind.yaml` is then removed; a live row already naming that `artifact` -> no-op, named; the record still busy or unreadable -> nothing written, exit 3, door `record.py bind <artifact-id>`; `--all` prints each artifact still unbound.» New: «.»

**SL-28** part 3, C3-1 K12 (cut 8). Old: «K12 `bind` of a kept artifact with a matching hash lands its rows once, a second `bind` is a no-op, a changed hash or a batch refused for its content writes the gap row and no result, `bind.yaml` removed; » New: «»

**SL-29** part 3, C3-1 edges (cut 8). Old: «a row untaken (busy, unreadable) whose artifact is on disk -> `bind.yaml` (C4-4), `bind` lands it once or writes the gap; content refused -> the gap row, no `bind.yaml`;» New: «a row untaken (busy, unreadable) -> the tool prints where its artifact is kept and the door (C4-4: run the same command again, or bring a kept test output in by `run_tests.py record --output <path>`);»

**SL-30** part 3, C3-1 test line (cut 8). Old: «, `bind` (match, changed hash, content refusal) and the artifact no-op» New: « and the artifact no-op»

**SL-31** part 3b, C4-1 Delivers, the agent-led brief (cut 8). Old: «(AR-8; `knowledge.py` among them as C3-2 gives it; the last `record.py bind --all`)» New: «(AR-8; `knowledge.py` among them as C3-2 gives it)»

**SL-32** part 3b, C4-1 `no_move`, kept output (cut 8). Old: «a tool refused by a busy record keeps its artifact with `bind.yaml` (C4-4), and no stage exit runs X3 on this path, so the brief's last step is `record.py bind --all`; what stays unbound, and any file» New: «a tool refused by a busy record prints where its artifact is kept and its door (C4-4); what stays unrecorded, and any file»

**SL-33** part 3b, C4-1 K6 (cut 8). Old: «a run refused by a busy record -> `bind.yaml` kept, the closing `bind --all` binds it, or the closing print and a `findings` row name it;» New: «a run refused by a busy record -> its output kept and the door printed, the closing print and a `findings` row naming what stays unrecorded;»

## 5. Seams: the same cuts in text outside the four cards (executor: the Lead, in the apply of this draft)

- cut 1: TC-1a2's delivery passages and C3-7 where they name the author relaunch at delivery; the seams file R16 is superseded by D-52HOU.
- cut 2: C3-7's clause that the report is revised after the launch; C3-5 keeps the facts item `unpermitted`; C4-3's `accept` and `leave_open` texts say "the report names it": they read "the delivery message names it". D-49HOU's report clause is amended by D-52HOU.
- cut 3: A9 keeps `person_confirmed` and the `found:` build command; only C4-1's launch and question made for them go.
- cut 4: C4-6's `docs_given` field `shape_breaks` and its count; the L-14 draft's SHAPE lines (applied text in part 3b is in SL-12..SL-16). RULES "Text shown to a person" stays a rule of the page.
- cut 5: frame 2a's ruling L (Cyrillic letter) and S11 lines on the `.bin` scalar; C4-5 edges "content the code could not read (a `.bin`, frame 2a)" reads "a file that is not UTF-8" (the rule itself stays: allowed inside the roots, refused at the outward exit); parts 5, 6, 7 one mention each.
- cut 7: C3-3's line that the launcher relaunches for an `ask` unknown; the gate-rules-knowledge draft's F-GK1 (a) relaunch clause.
- cut 8: C4-4 (the `bind.yaml` writer: 9 mentions in part 3b less SL-31..SL-33), the p2a1 and p2b walk drafts where unapplied, PATHRES-1's one mention.
- Each seam is the same ruling in another holder, not a new cut. A holder whose Old no longer stands after this draft is rebased by its own applier.

## 6. Estimates (nonblank Go lines of production code per card; `estimate, not verified`)

Counted by mechanism, not by bytes: each state move, command and refusal with its door taken as a branch of 15 to 40 lines, shared readers once. The first code node measures the ratio and corrects these.

| card | before the pass | after | removed by |
|---|---|---|---|
| C4-1 `run_stage.py` | 1,900 | 1,600 | cuts 1, 2, 3, 7, 8 |
| C4-3 `ask.py` | 1,200 | 1,100 | cut 4 |
| C3-1 `record.py` | 1,150 | 900 | cuts 5, 6, 8 |
| C4-5 hooks and `host_adapter.py` | 800 | 800 | none |
| the four | 5,050 | 4,400 | |

Tests about as many lines again. The signal of L-193JGZ reads the "after" column: a card past twice its number goes to the owner.

Check of the Olds at draft time: a script took each Old as a byte span of its base file between two markers and counted it there -- 33 Olds, each once, none spanning a line. The critic recounts.

## 7. Not cut here, candidates for a second pass (outside the four cards or needing her word)

- C4-4 as a whole after cut 8 (what `bind.yaml` leaves behind there).
- C3-3: the `ask` kind of unknown itself, once cut 7 makes it print as `default`.
- The conductor as a separate launch for one `decisions` row: it is how free words are classed (W-401JGZ); a lighter form needs her word.
- The next heaviest cards by the measurement were not walked: this pass covers 36% of the code-card text.
