# SD-1 the secret rows' `hits` reads the decoded views `redact` reads (t-9824JGZ, designer draft r2, 08.12.2026)

## Fix round r2 (Revision r2)

Re-review `forge/specs/reviews/20261208-sd1-secret-decoded-rereview.md` (t-9832JGZ). id -> change -> where:
- F1 -> a `secret_write` `paths` entry is one literal file, one ending in `/` refused by `ask.py` (K18 row) -> SD1-P20; sections 4, 7 (12).
- F2 -> the hook's door gains the file road for a command, with a test row -> SD1-P21, P15; section 4.
- F3 -> a `stand` literal row's id is built from the secret's name -> SD1-P6.
- F4 -> parity over C4-11 K5's (OB-2) set and K2b's words -> SD1-P4, P5; section 4.
- F5 -> the `.bin` door's readers line -> section 6.
- N1-N4 not applied (the dispatch carries F1-F5 only); N5 needs none. Prose trimmed to fit the cap: the r1 lines below, SD1-P21's stream note (in section 8), section 6's opening.

## Fix round r1 (Revision r1)

Full rewrite (section 1 touched). Review: `forge/specs/reviews/20261208-sd1-secret-decoded-review.md` (t-9828JGZ). id -> change -> where:
- B1 -> the `secret_write` road -> SD1-P18 to P21, P14, P15; sections 1, 2, 4-7, 9.
- B2 -> lenient rounds -> SD1-P1, P4, P6; sections 1, 5, 7.
- F3 -> A25 gets the same road -> SD1-P22.
- F4 -> the witness greps call shapes and names both decode calls -> section 8.
- F5 -> K2b 1 MB row, timed -> SD1-P4, P5.
- F6 -> callers name, refusers refuse -> SD1-P7.
- F7 -> parity over `token_regex`/`block_regex` ids on a path no `path_glob` row matches -> SD1-P4, P5.
- N8 applied -> section 1.
- N9 applied -> section 8, SD1-P10.
- N10 applied -> section 9.
- N11 applied -> split context residual -> SD1-P6, section 5.
- N12 not applied: the record is the Lead's; the road reuses K2's, no road per answer.
- N13 applied -> the critic's 0-hit experiment cited -> section 1.

Node SD-1 (L-175JGZ, P2), fork F-OB2-8 of OB-2 (`forge/specs/20261208-onboarding-extras-draft.md`), ruled (b). C4-11's `hits` reads every line raw and in the decoded views `redact` reads, through one view reader, so the `secrets` hook (C4-5), A25 `evidence.py replay` and the forge commit gate (`secret_scan.py` through the subcommand, C4-10) refuse an encoded secret. Her word opens the two factory gates for a value she needs as written. No private-key header line and no secret sample stands here.

Lead rulings (08.12.2026, the owner may cancel): F-SD1-1 (a) base64 and hex a named residual; F-SD1-2 (a) her word opens K3 through K2's permissions road (P13). r0 measured: 32032 B, refs green, 18 Olds once each.

## 1. Scope, findings, variety walk, invariants

**Amends:** part 3b C4-11 (Delivers, keys, test, edges, Readers), C4-10 (Delivers, owns, keys, test, edges, Readers), C4-5 (edges, test), C4-3 (PERMISSIONS, K18); frame 2a (the permission row); part 3 C3-1 (`permitted`, K14); part 5 A25 (edges, K2, test); OB-2 News of OB2-P4, OB2-P8 (two disjoint spans), OB2-P12, each after its OB-2 passage. **Adds:** the `action` value `secret_write`; no table row or key, no field, no file.

**What `redact` reads** (carriers: R18 in `forge/specs/20261130-collector-card-draft.md` section 5; OB2-P12, P20, P21):
- JSON-unescape up to `decode.unescape_rounds` (8) and percent decode up to `decode.percent_rounds` (3), per word (a run of non-space characters); a view-only match replaces every raw word it overlaps.
- No base64, hex, HTML-entity or `\x` view: Grep `unquote|unescape|base64|b64decode|percent_rounds` -i over the repo finds no second decoder (critic: 6 files); control R18.
- OB2-P12 is silent on an invalid escape; SD-1 sets the rule once in the one view reader, so `redact` follows it (B2).
- Today `secret_scan.py` reads `token_regex` per raw line, `path_glob` on the path. OB-2 is not at HEAD: `redact\(|block_regex|` plus backticked `decode` in part 3b: 0; control `hits`: 12.

**Contradictions noticed:**
- OB2-P12 keeps `hits(rows, ...)` and "the subcommand's output unchanged"; views need `decode`: SD1-P1 to P3.
- OB2-P4's residual says "raw lines": SD1-P17. F-OB2-8 closes when SD-1 lands (the Lead's record).
- C4-11's DoD "K1-K4" misses K5 and K2b: in reach, fixed (SD1-P5).
- Base64, URL or hex: only percent and JSON views exist; the rest is F-SD1-1.
- The forge gate reads views only after C4-10's switch (residual node C4-10); a decoder in today's hook would be a second parser (AR-15).
- K3's door was a rewrite only, while P13 and the RULES ban line ("the person's word, which the ban accepts and records") ask for her word: ruled (a), SD1-P18 to P21; sibling A25, SD1-P22. The forge gate keeps rewording or run-time assembly, no person's word (N8): P13 binds the factory's gates; a forge commit is the Lead's.
- "Frozen guard rows": the 11 of 16 rows whose `what` begins "frozen package guard_secrets.py default"; none changes.

**The person's word road (B1).**
- Why no field existed: the permission row's scope fields (`paths`, `target`) name where a write goes, built for the outward fence (frame 2a, X5, K2), none what it holds; a `passes` row needs a refused step's debt, and a hook refuses before any write (C4-3 "A permission needs no refused step (unlike a pass)"); `action: write` would merge scopes C4-3 keeps apart ("Permission to write, permission to pass a named gate ... have separate scopes").
- Smallest addition: one `action` value, `secret_write`; the row id rides in `target`, the per-action field `branch_switch` uses; `paths` and `target` must both hold. It names the row, never the word: a word or its hash in the record would leak or confirm a guess.
- Asked by the existing `outward_permission` question, written only by `ask.py` from her `allow`, read only through `record.permitted`, never in `mode: comparison|night`.

**Frozen guard rows and their road.** They change only by a reviewed commit of `secret-patterns.yaml` (the found door of `forge/hooks/git/pre-commit`; C1-5 K4). The hook changes only as `<name>.next`, the package as `<file>.go.next` with `python -B forge/tools/factory_build.py host`, placed by the Lead (C1-5 edges). SD-1 adds and edits no row; the wider reading reaches the forge only in C4-10's `.next` files at the switch.

**What a false refusal costs:**
- Forge commit or push: one refused commit, the finding naming path, line and row, never the word; both doors gain "that whole word leaves too"; pre-push scans only commits on no remote ref (B8). Critic t-9828JGZ (N13; Python `re`, `estimate, not verified` for RE2): today's 16 rows over every tracked file, 11607 words decoded, 0 new view hits, control hit; K5 measures on RE2. Time: up to 11 rounds per word with `%` or a backslash; past pre-commit's 120 s or the pre-push scan's 300 s the step refuses; K5 and K2b report times.
- Outward write (C4-5): one performer turn, counted as friction (C4-6); door the rewrite or her `secret_write` word.
- A25 replay: refused; door the `--needs-env` road or her `secret_write` word.

**Variety walk** (frame section 1 axes):
- axis 7, touched: a `stand` secret kept encoded is refused at every gate on `hits`; under 8 characters still not matched (C4-11 K2).
- axis 8, touched: no profile change; an UNPROVEN `secrets` point keeps its exit floor.
- axes 1-6, 9-13: variety: none -- the reading and the permission are byte-level and read no language, surface, runner, readiness, source, destination, stop, document language, group, craft or onboarding state.

**Frame invariants touched** (how kept -> what shows it broken):
- AR-15, P31: one parser, one view reader for `hits` and `redact`, one permission reader -> a decode call at a second site, or a gate reading fewer views than the redactor.
- AR-9, P15: every door opened by a test -> a doorless refusal.
- AR-27, AR-28: `decode` absent -> `load` refuses, gates fail closed; an invalid escape stays as written, the rest decodes -> a crash, an empty hit list, or a word left undecoded on one bad escape.
- P13: her word opens K3 and A25 and is recorded -> a secret gate with no person's door.
- AR-29: the scope (file, row) is the performer's judgment shown to her; code reads no words -> a scope derived from her words.
- Error direction (C4-5, C4-10, C4-11 edges): a false red over a miss.

**`factory/RULES.md` lines touched** (change check in the DoD): Refusals and doors, lines 1 and 5 (doors opened by tests; the ban records her word); One action, one way, lines 1 and 2 (one view reader, one permissions road); Writing factory code, line 1 (no new regex, escapes from code points); Measurement and money, the friction line; Changing the factory, line 2 (producer and readers in one commit per card).

**Checks altered** (owner, class): `hits` over views -- data, safety (P13); the printed table value -- data, shape; the door clauses -- data, safety; `permitted` both-match for `secret_write` -- data, xref; her `secret_write` allow -- intent, safety.

**Error direction.** `hits` gates outward writes, replays and forge commits, so a wider reading moves it toward false reds: one rewrite or one question to her; a miss is the defect. Her word opens one row on one file, never a gate. Adversarial inputs (assembled at run time):
- a token percent-encoded whole, as JSON `\u` escapes, or encoded twice -> hit; four times -> no hit (as `redact`)
- the whole-encoded token in a word ending in a stray `%`; a `\u`-escaped token beside a Windows `\U` in one word -> hit (B2)
- a key block percent-encoded as one word -> the block row; raw and encoded on one line -> one hit
- a lone `%`, a `%FF` triplet -> no hit, no crash; a 1 MB word of triplets -> returns, timed (K2b)
- a URL query decoding to a secret-named key and an 11-character placeholder -> a false red: rewording or her word
- her `secret_write` row, the value written to another file or a second row matching in that file -> refused
- the value in an exec command -> refused, no file so no `secret_write`; the door writes it to a file first
- base64 or hex -> no hit (F-SD1-1); a file name holding `%2E` -> the path never decoded; the live table staged -> no hit

## 2. What the passages deliver

- Producers, each with an owning card: C4-11 (`hits`' views, the printed value); C4-10 (`load_table`, `scan`, door clauses, `.next`); C4-5 (K3's door, the hook's `permitted` call); C3-1 (`secret_write` in `record-schema.yaml`, `permitted` both-match); C4-3 (`ask.py` copying `paths` and `target`); A25 (`evidence.py replay`'s `permitted` call).
- project differs: a secret kept encoded -> refused at every gate, as `redact` replaces it; her formats -> `secret_patterns` rows, read in the same views; base64 or hex -> not seen (F-SD1-1); a secret-shaped fake her product test needs as written -> her `secret_write` word on that file and row (K3, A25); comparison or night -> refused, nothing asked, named in the report; `decode`, door clauses, `hits`' signature, the subcommand's JSON -> n/a -- package-internal; the forge gate -> n/a, reads no project.
- free agent: no. A free agent has no secret gate and can ship an encoded token unasked; the gates see what the redactor sees, and her word opens what she judges harmless.

## 3. Passages (walk-draft form)

ORDER: after OB-2 (OB2-P12, P14, P15, P21, P28; OB2-P8; OB2-P4); in the forge at C4-10's switch; independent of t-9823JGZ (RE2-R1) and of pending PN-2 (`forge/specs/20261208-agent-path-publish-draft.md`): PN2k and PN2m touch other spans of the texts SD1-P19 and P20 amend (disjoint, trail).

**SD1-P1** part3b, C4-11 Delivers (applies after OB2-P12; disjoint from its Old). Old: «`hits(rows, path, text)` -> (row id, line) by `secret_scan.py`'s rule» New: «`hits(table, path, text)` (SD-1: `table` the value `load` returns; every line read as `redact` reads it, raw and in its decoded views within the table's `decode` limits, by the one view reader both call; each round decodes every valid percent triplet or JSON escape and keeps an invalid one as written, so one bad escape never stops the rest of its word decoding, and a round that changes nothing ends that word's rounds; a match seen only in a view is reported at the raw line its word stands on, a row found raw and in a view of one line is one hit, the path never decoded) -> (row id, line) by `secret_scan.py`'s rule»
- FA: one reading at every gate. test: K2b (SD1-P4).

**SD1-P2** part3b, C4-11 Delivers, the subcommand. Old: «`load` prints the table's rows as JSON on stdout, `hits` reads rows and a batch of (path, text) as JSON on stdin» New: «`load` prints the table value as JSON on stdout (its rows and `decode`, SD-1), `hits` reads that value and a batch of (path, text) as JSON on stdin»
- FA: n/a -- package-internal. test: K5b.

**SD1-P3** inside OB2-P12's New (0 at HEAD). Applies after OB2-P12. Old: «(K4 parity; the callers' shape and the subcommand's output unchanged)» New: «(K4 parity; the in-process callers' shape unchanged; the subcommand's `load` prints the whole value, SD-1)»
- FA: n/a. test: none, text only.

**SD1-P4** part3b, C4-11 keys. Old: «K2 a project row and a `stand` value of 8+ characters found by `hits`, a 7-character value not (residual);» New: «K2 a project row and a `stand` value of 8+ characters found by `hits`, a 7-character value not (residual); K2b (SD-1) `hits` over a token assembled at run time and percent-encoded whole, the same token as JSON `\u` escapes, and a `stand` value percent-encoded inside a URL -> each row named at its raw line; the whole-encoded token in one word with a stray `%` after it, and a `\u`-escaped token beside an invalid escape in one word -> hit; the token encoded one round past `decode.percent_rounds` -> no hit, as `redact` replaces nothing there; a key block percent-encoded as one word -> the block row at that line; the token raw and encoded on one line -> one hit; a lone `%` alone or a `%FF` triplet -> no hit, no crash; a 1 MB word of triplets -> `hits` returns, no crash, its time in the hand-back; over every text of C4-11 K5's (OB-2) encoded set and K2b's words, on a path no `path_glob` row matches, the `token_regex` and `block_regex` ids `hits` names equal the ids `redact` replaces;»
- FA: the gate and the redactor read alike. test: SD1-P5.

**SD1-P5** part3b, C4-11 test and DoD (disjoint from OB2-P15's Old). Old: «| D-8, FK8 (a), AR-15, AR-28. DoD: K1-K4 green on CI;» New: «| D-8, FK8 (a), AR-15, AR-28; `test_secret_rows.py` hits {`token_regex` and `block_regex` ids equal `redact` ids over C4-11 K5's (OB-2) encoded set and K2b's words on a path no `path_glob` row matches, percent-encoded token, `\u`-escaped token, encoded `stand` value, a stray `%` and an invalid escape inside an encoded word, one round past the limit, encoded block, raw and encoded on one line, undecodable words, 1 MB word} | SD-1, AR-15. DoD: every key of this card green on CI (OB-2's K5 and SD-1's K2b included);»
- FA: n/a -- test line.

**SD1-P6** part3b, C4-11 edges. Old: «a `stand` secret absent -> no literal row, nothing asked;» New: «a `stand` secret absent -> no literal row, nothing asked; a `stand` literal row's id (SD-1) is built from the secret's name (`stand-<name>`), never from its value or position, so a `secret_write` row keeps its row when the list is reordered; an encoded secret (SD-1: a word whose decoded view, within the `decode` limits, matches a row) -> named by `hits` as a raw match is, so every refuser on `hits` (C4-5 `secrets.py`, A25 `evidence.py replay`, the forge's `secret_scan.py` through the subcommand) refuses it; an invalid triplet or escape (a lone `%`, a trailing `50%`, a Windows `\U`) -> kept as written while the rest of its word decodes, for `hits` and `redact` alike, never a refusal or a crash; base64, hex, HTML entities, `\x` escapes, a value encoded past the limits, and a secret context split over two words of an encoded text (an escaped JSON pair with a space after the colon: each word decodes alone) -> seen by neither (residual, one reading); a harmless word whose view matches -> a false red, the refuser's own door;»
- FA: the residual is one for every reader. test: K2b.

**SD1-P7** part3b, C4-11 Readers (disjoint from OB2-P16's Old). Old: «`secret_rows.py` (new) -- `secret_scan.py` (changes in C4-10);» New: «`secret_rows.py` (new) -- `secret_scan.py` (changes in C4-10; with SD-1 it passes the table value the subcommand's `load` prints to `hits`); every in-process caller of `hits` passes `load`'s value whole, its text unchanged, and names an encoded secret as it names a raw one; the refusers (`secrets.py`, `evidence.py replay`) refuse it (SD-1);»
- FA: n/a. test: none, readers text.

**SD1-P8** part3b, C4-10 Delivers, two Olds. Old: «`load_table(root)` runs `factory secret_rows load` (GQ11 (a)) and re-raises its refusal» New: «`load_table(root)` runs `factory secret_rows load` (GQ11 (a)), returns the table value it prints (rows and `decode`, SD-1; `pre-commit`, `pre-push` and the tests pass it to `scan` unread) and re-raises its refusal». Old: «`scan` matches through `factory secret_rows hits`, one process per `scan` call, its input on stdin as JSON» New: «`scan` matches through `factory secret_rows hits`, one process per `scan` call, its input on stdin as JSON (the table value and the batch, so each line is matched raw and in its decoded views, SD-1); the found door of `pre-commit` and the scan door of `pre-push` each gain one clause, "a match may sit in a word's percent-decoded or JSON-unescaped form: that whole word leaves too" (SD-1), their keys and the hooks' API unchanged»
- FA: n/a -- the forge's gate. test: K5b.

**SD1-P9** part3b, C4-10 owns (disjoint from OB2-P28's Old). Old: «C:/QAFactory/forge2-repo/forge/hooks/secret_scan.py as `secret_scan.py.next`, placed by the Lead (C1-5 edge),» New: «C:/QAFactory/forge2-repo/forge/hooks/secret_scan.py as `secret_scan.py.next`, placed by the Lead (C1-5 edge), C:/QAFactory/forge2-repo/forge/hooks/git/pre-commit and pre-push as `pre-commit.next` and `pre-push.next` (the door clause only, SD-1), placed by the Lead in the same step,»
- FA: n/a -- owns.

**SD1-P10** part3b, C4-10 keys. Old: «K5 a read-only scan of the tracked files: no hit, else each listed before the push;» New: «K5 a read-only scan of the tracked files, each line raw and in its decoded views (SD-1): no hit, else each listed before the push, its run time beside the base's; K5b (SD-1; rows of the existing `test_scan_staged` table and `test_pre_commit_judges_git_index_file`) a staged file holding the fixture token percent-encoded whole, and one holding it as JSON `\u` escapes, both assembled at run time -> exit 1 naming `fixture-key`, neither form printed, `pre-commit` refusing with its found door; the token percent-encoded one round past the limit, and a percent-encoded harmless word -> exit 0;»
- FA: n/a -- the forge's gate.

**SD1-P11** part3b, C4-10 test. Old: «`test_hooks.py` rows {positive, AD items}, the two URL cases, the fixture,» New: «`test_hooks.py` rows {positive, AD items}, the two URL cases, the fixture, the encoded rows (K5b, SD-1),»
- FA: n/a -- test line.

**SD1-P12** part3b, C4-10 edges. Old: «a present but stale host build -> the local scan runs the old parser, and the CI `secrets` row rebuilds first and judges;» New: «a present but stale host build -> the local scan runs the old parser, and the CI `secrets` row rebuilds first and judges; a staged harmless word whose percent-decoded or JSON-unescaped form matches a row (SD-1) -> the commit refused as for a raw match, the finding naming row and line, never the word, door the found door with its clause (the word leaves the commit, a text describes it in words, a test assembles it at run time; patterns change only by a reviewed commit of `secret-patterns.yaml`); history already on a remote ref is not scanned again (pre-push scans commits on no remote ref, B8), so the wider reading meets new and changed blobs and K5's one scan; a scan past its step's timeout (`pre-commit` 120 s, the `pre-push` scan 300 s) -> that step's refusal, never a pass;»
- FA: n/a. test: K5b; the timeout by the existing `test_run_steps_order_code_and_names` case.

**SD1-P13** part3b, C4-10 Readers. Old: «: unchanged, the API kept;» New: «: the API kept; each passes `load_table`'s value to `scan` unread, so SD-1's table value changes neither; their found and scan door texts gain SD-1's clause (`.next`, this card), `test_hooks.py` reading them by key;»
- FA: n/a -- readers.

**SD1-P14** part3b, C4-5 edges. Old: «paths only literal in commands -> errs GREEN on indirect writes, X5 floor at exit is the second net;» New: «paths only literal in commands -> errs GREEN on indirect writes, X5 floor at exit is the second net; a write holding an encoded secret (SD-1: a word whose percent-decoded or JSON-unescaped form matches a row through C4-11's `hits`) -> refused as a raw match is, K3's door naming that whole word; a harmless word whose view matches (a test's URL-encoded form data, an escaped JSON fixture) -> a false red, one performer turn counted as friction (C4-6), K3's door: the rewrite, or the person's `secret_write` word for that file and row (K3, C4-3); base64 or hex -> not seen (C4-11 residual);»
- FA: the gate sees the encoded token a free agent would ship. test: SD1-P15.

**SD1-P15** part3b, C4-5 test. Old: «battery on event JSON (empty, 1 MB, deep nesting, non-UTF-8 path) | rule 11;» New: «battery on event JSON (empty, 1 MB, deep nesting, non-UTF-8 path) | rule 11; a write holding a token percent-encoded whole, assembled at run time -> refused with K3's door, the same write with that word as `<secret>` allowed; a percent-encoded harmless word -> allowed; a write holding a harmless token-shaped value a product test needs -> refused, the door's `ask.py ask` (`secret_write`, that file, that row id) allowed from the launch, her `allow` given by the session -> the same write allowed and journaled with the row id and the `permissions` row id; a second row matching in that file, or the value in another file -> refused; a command holding a token-shaped fake -> refused, the door naming the file road; that file written under her row and the command reading it -> allowed; in `mode: comparison` -> refused, nothing asked, the door naming no permission, named in the report | SD-1, P13, P15;»
- FA: n/a -- test line.

**SD1-P16** inside OB2-P8's New (0 at HEAD). Applies after OB2-P8. Old: «(a header's name included; a private key block whole, header to its END line)» New: «(a header's name included; a private key block whole, header to its END line; a match seen in a word's percent-decoded or JSON-unescaped form: that whole word, SD-1)»
- FA: the refused session knows which part to replace. test: SD1-P15.

**SD1-P17** C4-3 edges, inside OB2-P4's New (0 at HEAD). Applies after OB2-P4. Old: «reads the same rows on raw lines (C4-5, `hits`)» New: «reads the same rows and decoded views (C4-5, `hits`, SD-1)»
- FA: n/a. test: none, residual wording.

**SD1-P18** frame, 2a typed fields (permission), two Olds. Old: «`action` (`write|publish|branch_switch`)» New: «`action` (`write|publish|branch_switch|secret_write`)». Old: «`branch_switch`: a named working tree and branch)» New: «`branch_switch`: a named working tree and branch; `secret_write`, SD-1: the id of the secret row `hits` named, held together with `paths`, the one file on which it opens that row, never the value)»
- FA: her word on a harmless value is recorded, never a workaround. test: C3-1 K14 (SD1-P19).

**SD1-P19** part3, C3-1 Delivers and keys, three Olds. Old: «or whose `target` equals the target;» New: «or whose `target` equals the target (`action: secret_write`, SD-1: both, `paths` holding the path and `target` equal to the target);». Old: «it reads no `words` (AR-29); readers the `outward_write` hook (C4-5;» New: «it reads no `words` (AR-29); readers the `secrets` hook (C4-5 K3) and `evidence.py replay` (A25) for `secret_write` (SD-1), the `outward_write` hook (C4-5;». Old: «K14 a performer `add` of a `permissions` row refused with its door;» New: «K14 a performer `add` of a `permissions` row refused with its door; a `secret_write` row (SD-1) returned by `permitted` only for its file and its row together, another row on that file or that row on another file -> `none`;»
- FA: n/a -- the one reader. test: K14 in `test_record.py`.

**SD1-P20** part3b, C4-3 Delivers and keys, two Olds. Old: «A permission needs no refused step (unlike a pass) and opens only its scope.» New: «A permission needs no refused step (unlike a pass) and opens only its scope. A `secret_write` entry (SD-1) asks leave to write, as written, a value a secret row refuses (C4-5 K3, A25 `evidence.py replay`): `permits` `action: secret_write`, `paths` the one literal file the refused write or script names (an entry ending in `/` refused, door: name one file), `target` the row id `hits` named (one entry per row); its text names file, row and line, never the value (a batch holding the value is itself refused by K3); `ask.py` copies `paths` and `target` both into the row, which opens that row on that file only and is never a `write` or `publish` (the scopes stay apart, Live decisions); an exec command holding a match names no file and has no `secret_write`: its door is the value written to a file first, whose write her word may open.» Old: «history kept; comparison -> no `allow` option.» New: «history kept; comparison -> no `allow` option; a `secret_write` entry (a table row id, `tests/fixtures/form.txt`) answered `allow` -> one row holding both `paths` and `target`; one whose `paths` ends in `/` -> refused, door naming one file (SD-1).»
- FA: one question road for every leave. test: K18 in `test_ask.py`.

**SD1-P21** C4-5 keys, inside OB2-P8's New (0 at HEAD, once in OB-2; disjoint from SD1-P16). Applies after OB2-P8. Old: «and that door's `ask.py answer` call allowed by the same hook (P15);» New: «and that door's `ask.py answer` call allowed by the same hook (P15); a value the work needs as written (a product test's secret-shaped fake) -> door "ask the person (`ask.py ask` with `permits` `action: secret_write`, the file and the row id, never the value, C4-3); a command holding it: write the value to a file first (that write may take her word), then pass the file", that call allowed by the same hook; before refusing, the hook calls `record.permitted(story, "secret_write", path=<file>, target=<row id>)` per hit and allows the write when every hit has a live row, journaled with each row id, the `permissions` row ids and the latest `seq`, as K2; in `mode: comparison|night` nothing is asked, the door names no permission, the write stays refused and is named in the report (SD-1);»
- FA: the refused session has her word as a door. test: SD1-P15.

**SD1-P22** part5, A25 edges, keys and test, three Olds (lands with A25, deferred to the last phase). Old: «and refuses a match, door "read it from an environment variable named by `--needs-env` (key `stand` names the secret names, A9)"» New: «and refuses a match, door "read it from an environment variable named by `--needs-env` (key `stand` names the secret names, A9); a value the replay needs as written (a secret-shaped fake the product test sends) -> ask the person (`ask.py ask` with `permits` `action: secret_write`, `paths` the `--file` script, `target` the row id, C4-3)"; before refusing, `evidence.py replay` calls `record.permitted(story, "secret_write", path=<--file>, target=<row id>)` per hit and stores the script when every hit has a live row (her word that the value is no secret, P13), printing the `permissions` row ids; a later write of the stored copy is judged at its own path (C4-5 K3); in `mode: comparison|night` nothing is asked (SD-1)». Old: «-> refused naming the pattern id, nothing stored;» New: «-> refused naming the pattern id, nothing stored; the same script under a live `secret_write` row for that `--file` and row -> stored, the row id printed; that row for another file -> refused (SD-1);». Old: «stand secret value, through C4-11 `load` and `hits`: K2;» New: «stand secret value, through C4-11 `load` and `hits`: K2; stored under a live `secret_write` row for its file and row, refused for another file (SD-1);»
- FA: the replay keeps a harmless fake she approved. test: A25 K2 in `test_run_tests.py`.

## 4. Test lines (strongest first)

- `factory/tests/test_secret_rows.py` (where C1-8 places it) hits {parity ids over C4-11 K5's set and K2b's words, B2 words, SD1-P5's rows} | AR-15, C4-11 K2b.
- `factory/tests/test_hooks.py` C4-5 {encoded write refused, `<secret>` rewrite and harmless twin allowed; `secret_write`: door's `ask.py ask` allowed, her `allow`, the write allowed and journaled, another row or file refused, a command refused with the file road and allowed reading that file, comparison refused, nothing asked} | P13, P15, SD-1.
- `forge/tests/test_hooks.py` K5b in `test_scan_staged` and `test_pre_commit_judges_git_index_file`; the row staging the live table proves no view of it matches | C4-10.
- `factory/tests/test_record.py` K14 both-match | C3-1. `factory/tests/test_ask.py` K18 both fields, a `/` entry refused | C4-3. `factory/tests/test_run_tests.py` A25 K2 | A25 (last phase).
- No row for `rows.py`, `stand.py`, `collect.py`, `ask.py` redaction: each passes `load`'s value, and the parity row proves the one reading (OB-2 review F17).

Every token is assembled at run time; every backslash escape is built from code points.

## 5. Edges with invariants

- `decode` absent or malformed -> `load` refuses, every gate fails closed | AR-28.
- The printed value carries `decode`. A stand-in fixture printing rows only stays self-consistent: `secret_scan.py` passes the value unread | API kept.
- Raw and view match on one line -> one hit, at its word's raw line | one finding per row and line.
- An invalid triplet or escape -> kept as written, the rest of the word decoded, the same in `redact` | AR-15, AR-28, no miss on one bad escape.
- Non-UTF-8 text or a decoded `%FF` -> matched as bytes, no crash | AR-28.
- Past the limits, base64, hex, a context split over two words -> no hit, the same in `redact` | one reading, residual named.
- The forge before the switch -> raw lines | the residual's node is C4-10.
- A false red at a factory gate -> rewording, a run-time value in a test, or her `secret_write` word on that file and row | AR-9, P13, P15.
- `secret_write` for another file or row, an exec command, comparison or night -> refused, the door kept (a file write, the report) | one scope per word.
- A false red at the forge gate -> rewording or run-time assembly, no person's word (N8) | the Lead's commit.
- Scan time past a step's timeout -> that step refuses | a false red over a miss.

## 6. Readers

No readers list was attached. Readers and their state:
- `secret_rows` (`hits(table, ...)`, the views, the printed value):
  - changes: `secret_scan.py` (C4-10, SD1-P8)
  - unchanged text, wider refusal: `secrets.py` (C4-5), `evidence.py replay` (A25)
  - unchanged (they pass `load`'s value): `rows.py`, `stand.py`, `collect.py`, `ask.py`
- `forge/hooks/secret_scan.py` (`.next`):
  - changes: `forge/tests/test_hooks.py` (K5b)
  - unchanged (the value passed unread): `pre-commit`, `pre-push`, and the existing test rows
  - unchanged: `foreign_write.py` (imports it for `git` only); `forge/ci-jobs.json` `secrets`; `forge/mechanisms.json` rows `ci:secrets` and the table (prose); `forge/board/plan.json` (a title)
- `DOORS["found"]` and `DOORS["scan"]` (text):
  - unchanged: `test_hooks.py` (reads them by key; 3 hits); `hio.refuse_git`; the `git-hooks.jsonl` line
  - the literals stand only in their hooks (2 hits)
- The permission row (`secret_write`, its `target`), `record-schema.yaml`:
  - changes: `record.py` `permitted` and K14 (C3-1, SD1-P19); `ask.py` (C4-3, SD1-P20)
  - new readers: `secrets.py` (C4-5, SD1-P21); `evidence.py replay` (A25, SD1-P22)
  - unchanged:
    - the `outward_write` hook and X5 `outward_permitted`: they call `write` or `publish`, and a `secret_write` row never matches
    - the `.bin` door (frame 2a, C4-5 edges, A25 Delivers): unchanged, it asks `permitted` for `write`, a `secret_write` row never matches
    - a `delivery` row's `permission`
    - part 4 ("opens only its `action` and `paths`", still true)
    - part 4-2 (fetched content never grants)
    - part 10 A35 `branch_switch`
    - PN-2's `opens` (pending, `publish` only, disjoint spans)
- K3's door text: `host_adapter.py render` (unchanged); `factory/tests/test_hooks.py` (C4-5 stream).
- `secret-patterns.yaml`: unchanged.

Greps over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, case-insensitive:
- pattern `secret_rows|secret_scan|secret-patterns|decoded|unescape` (r0):
  - `forge/` less records: 32 hits in 11 files. `secret_scan.py` 7, `test_hooks.py` 11, `mechanisms.json` 4, `pre-commit` 2; `pre-push`, `foreign_write.py`, `_io.py`, `ci-jobs.json`, `words.py`, `plan.json` 1 each; `ratchets.py` 2 (unrelated)
  - `factory/` 1; `measure/tools/` 1 (unrelated); `.claude/`, `.github/`, `CLAUDE.md`, `AGENTS.md` 0
- pattern `permitted|secret_write|branch_switch|permissions` (r1):
  - `forge/` less records: 1 (`COORDINATOR.md`, a worker's role permissions, unrelated)
  - `factory/`: 4 (`RULES.md`, "permitted set/tool", unrelated)
  - `.github/`: 1 (`ci.yml`, the workflow key `permissions:`)
  - `measure/tools/`, `.claude/`, `CLAUDE.md`, `AGENTS.md`: 0
  - control: `RULES.md` hit
  - none of these reads the record: `record.py` and `ask.py` are unbuilt

Blind spots:
- transitive: `foreign_write.py` through `secret_scan`'s `git`; the factory callers through `load` and `permitted`, unbuilt
- built name: `factory/bin/<goos>-<goarch>/factory`, unchanged
- pinned value: the door texts, pinned by key; `decode` 8 and 3 (OB-2's)
- short stem: `hits` (12 in part 3b); `target`, read per action by `permitted` alone
- prose: OB-2 F-OB2-8 (the Lead closes it); R18 (unchanged)
- stale base: the critic measured 2d10deb as not on origin/main, so "base is origin/main" is no

## 7. Small choices closed

1. `hits` returns (row id, line), no view marker; the doors name encoded words.
2. Raw and view match of one row on one line: one hit, at the word's raw line.
3. Paths are never decoded.
4. Lenient rounds: an invalid triplet or escape stays as written; a round changing nothing ends the rounds (B2).
5. The forge clause sits in the two door texts, keys unchanged.
6. No per-caller test rows beyond the gates.
7. K2b beside C4-11 K2, K5b beside C4-10 K5.
8. The limits stay the table's `decode`.
9. Name `secret_write`, not "pass" (`passes` is another section).
10. The row id rides in `target` (as `branch_switch`'s object): no new field; one entry per row.
11. Her question reuses cause `outward_permission` and its fixed options: no new cause.
12. A `secret_write` `paths` entry is one literal file, `ask.py` refusing one ending in `/` (F1); which file and row is the performer's judgment shown to her (AR-29).

## 8. DoD and trail

**DoD** (change checks):
- AR-15: in its hand-back the builder names the view reader and its two decode functions (percent, JSON-unescape). A grep of the package for each name followed by `(` shows one definition, called only inside the view reader. A grep of `forge/hooks/` for those names and for `unquote\(|unescape\(`, case-insensitive, gives 0. Control: the same grep over the package hits both. A bare `unquote|unescape` gives 2 at HEAD, the word "unquoted" in `foreign_write.py`, so it is not used.
- P13, P15: K3's door (the rewrite and `secret_write`), A25's door and the forge found door are each opened by a test (section 4).
- K5: both outputs and run times, head and base, in the hand-back; K2b's 1 MB time in the hand-back.
- The RULES lines of section 1 walked; tokens assembled at run time.
- The `.next` files placed by the Lead with `factory_build.py host` at the switch step.
- `python -B forge/tools/refs.py check` green.

Dispatch manifest for the builders:
- `designer: forge/specs/20261208-sd1-secret-decoded-draft.md` (after acceptance)
- C4-11 stream: SD1-P1 to P7 (the parser package, its test)
- C4-10 stream: SD1-P8 to P13 (`secret_scan.py.next`, `pre-commit.next`, `pre-push.next`, `forge/tests/test_hooks.py`)
- C4-5 stream: SD1-P14, P15, and the door string and `permitted` call of P16 and P21 (`secrets.py`, `factory/tests/test_hooks.py`)
- C3-1 stream: SD1-P18's enum value and SD1-P19 (`record-schema.yaml`, `record.py`, `test_record.py`)
- C4-3 stream: SD1-P20 (`ask.py`, `test_ask.py`)
- A25 stream (last phase): SD1-P22
- the Lead: every spec text; P3, P16, P17, P21 inside OB-2's News
- `manifest-skip: none`

**Trail:**
- Read whole (r0): OB-2; C4-5, C4-10, C4-11; C1-5; `secret_scan.py`; `pre-commit`; `secret-patterns.yaml`; `factory/RULES.md`; table R and AD1-AD17.
- Read in part (r0): `forge/tests/test_hooks.py`; `pre-push`; the frame's section 1; the secret-parser, factory-problems-apart and go-followups drafts; the OB-2 rereview; `mechanisms.json`; A25; A9; part 3; `refs.py`; `refs.json`; `dispatch.py`; `critic.md`; L-175JGZ, L-176JGZ; W-405JGZ.
- Read (r1): the review; frame 2a (the permission row); C3-1 Delivers, `permitted`, K14; C4-3 whole (PERMISSIONS, Live decisions, K18); C4-4; A25 whole; OB2-P8 and P12; RULES Refusals and doors; PN-2 PN2i to PN2m and its head; rewalk-fixes RF15 and RF16 (landed: their News stand at HEAD); c45-door PN1p (landed); `dispatch.py` READER_ROOTS and RECORDS.
- Measured (Grep counts):
  - r0 Olds: SD1-P1, P2, P4 to P15 once each in part 3b; P3, P16, P17 once each in OB-2, 0 at HEAD. The critic's `olds.py`, `sim.py` and `overlap.py` agree.
  - r1 Olds, each once in its part and 0 in the other `2026112*-spec*` parts:
    - main spec: `action` (`write|publish|branch_switch`); `branch_switch`: a named working tree and branch)
    - part 3: `or whose `target` equals the target;`; `it reads no `words` ...`; `K14 a performer `add`...`
    - part 3b: `A permission needs no refused step...`; `history kept; comparison -> no `allow` option.`
    - part 5: the A25 door; `-> refused naming the pattern id, nothing stored;` (line of K2); the test's `...: K2;`
    - OB-2: `and that door's `ask.py answer` call allowed by the same hook (P15);`, once
    - Other hits stand only in landed rewalk drafts.
  - Overlap: Grep for an Old containing any r1 anchor (`permitted\(`, `the literal scope`, `one `permissions` row`, `branch_switch`, `reads no `words``, `ask.py answer` call allowed`, `needs-env`) over `2026120*-draft*.md` gives 2 hits, both PN-2 (PN2k, PN2m), and both on spans SD-1 does not touch. The same shape for `K14 a performer`, `no `allow` option`, `equals the target`, `A permission needs no refused`, `AR-29\); readers` gives 0. Control: the first Grep's PN-2 hits.
  - `secret_write`: 0 hits before this draft. Control: `branch_switch` hit.
  - The reader and blind-spot Greps of section 6.
- Not measured (no shell): `wc -c` of this file (`estimate, not verified`: about 39,600 bytes after r2; the Lead runs `wc -c`; over 40,000 -> `decomposable:` SD1-P18 to P22 as their own part); `refs.py check` (the Lead runs it); live hook state: environment check is outside this role's tools -- a tier with Bash is needed.

## 9. Forks (options, ruling)

- **F-SD1-1** other encodings (base64, hex, HTML entities, `\x` escapes). Ruled (a) by the Lead on 08.12.2026: a named residual, the same for `hits` and `redact` (SD1-P6), accepted with no node. (b), new view kinds in `decode`, would decode every long base64-alphabet word on every commit, write and replay. It becomes a node only on the owner's word. R1 already catches a secret-named key with a base64 value, and R2 a Basic header line.
- **F-SD1-2** a person's-word door for a harmless value a secret gate refuses. Ruled (a): drafted as SD1-P18 to P22 (the `secret_write` road; K3 and A25). (b), rewrite only, and (c), a finding to C4-5's owner, are closed by the ruling.
- Open forks: none.
