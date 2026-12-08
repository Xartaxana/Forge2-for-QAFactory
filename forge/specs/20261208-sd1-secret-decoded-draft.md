# SD-1 the secret rows' `hits` reads the decoded views `redact` reads (t-9824JGZ, designer draft r0, 08.12.2026)

Node SD-1 (work list L-175JGZ, P2): fork F-OB2-8 of `forge/specs/20261208-onboarding-extras-draft.md` (OB-2), ruled (b) by the Lead as its own node. C4-11's `hits` reads every line raw and in the same decoded views `redact` reads, through one view reader. So the outward `secrets` hook (C4-5), A25 `evidence.py replay` and the forge commit gate (`forge/hooks/secret_scan.py` through the subcommand, C4-10) refuse an encoded secret, not only a raw line. Passages are in section 3, in walk-draft form. Each Old was counted by Grep (trail). No literal private-key header line stands in this file, and no secret sample does either: test values are described in words.

Lead rulings and measurement (08.12.2026, decided by the Lead, the owner may cancel): F-SD1-1 (a) (base64 and hex stay a named residual: `redact` has no such views today), F-SD1-2 (a) (the person's word opens K3 through K2's permissions road, P13). Measured by the Lead: 32032 B by wc -c; refs green; 18 Olds: 15 once in `forge/specs/2026112*-spec*.md`, 3 once in OB-2's News (applies after); no Cyrillic, no key header line.

## 1. Scope, findings, variety walk, invariants

**Amends:** C4-11 Delivers, keys, test, edges, Readers; C4-10 Delivers, owns, keys, test, edges, Readers; C4-5 edges, test (all in part 3b). It also amends three OB-2 passages' News (OB2-P4, OB2-P8, OB2-P12). Each of those applies after its OB-2 passage. **Adds:** no row, no table key, no new file. The reading widens; the table and its rows stay byte-equal.

**What `redact` reads (established by reading, carriers):**
- `redact` reads two decoded views: JSON-unescape, up to `decode.unescape_rounds` rounds (8), and percent (URL) decode, up to `decode.percent_rounds` rounds (3). Each word (a run of non-space characters) is decoded. A match seen only in a view replaces every raw word it overlaps. Block rows read the views too, since an encoded block is one word.
- Carriers: table R row R18 (`forge/specs/20261130-collector-card-draft.md` section 5: "the text and its unescaped and percent-decoded views"); OB2-P12's New (`redact`); OB2-P21's New (the table's `decode` key, values 8 and 3, its one home); OB2-P20 (R18 lands in `decode`).
- No base64 view, no hex view, and no other view (HTML entities, `\x` escapes) exists. Grep `unescape_rounds|percent_rounds|base64|b64decode`, case-insensitive, over the repo hits five files. None defines a base64 or hex view. The base64 mentions are F-OB2-9's declined "base64-line heuristic" and an unrelated chat-gateway review. Control: the same Grep hits R18 in the collector card.
- Today: `secret_scan.py` reads `token_regex` rows per raw line and `path_glob` rows on the path (`scan`, `KINDS = ("path_glob", "token_regex")`). C4-11's `hits` at HEAD is "by `secret_scan.py`'s rule ... `token_regex` per line". OB-2 is not at HEAD: Grep of `redact\(|block_regex|` + "`decode`" in part 3b gives 0. Control: `hits` in the same file gives 12.

**Contradictions noticed** (each answered here or a fork):
- OB2-P12 keeps `hits(rows, path, text)` and says "the callers' shape and the subcommand's output unchanged". Views need the `decode` limits, and the forge reaches `hits` only through the subcommand. So `hits` takes the table value `load` returns (SD1-P1), and the subcommand's `load` prints that value (SD1-P2, P3). The in-process callers' texts say "through `load` and `hits`" and pass `load`'s value whole, so none changes.
- OB2-P4 names the residual as "reads the same rows on raw lines". This node makes that false, so SD1-P17 rewords it. F-OB2-8 (OB-2 section 5) closes when SD-1 lands; that is the Lead's record line, not a passage.
- C4-11's DoD reads "K1-K4 green on CI", while OB2-P14 adds K5 and this node adds K2b. This analog is in this node's reach, so it is fixed: "every key of this card" (SD1-P5).
- The brief asks whether the views are base64, URL or hex. Only URL (percent) and JSON-unescape views exist (above). Other encodings: F-SD1-1.
- The forge gate reads views only once C4-10's switch is placed. Today's `secret_scan.py` holds its own `check_row` and reads raw lines. Until the switch, the forge gate stays raw. That residual's node is C4-10, a named node of the same spec. A view reader added to today's hook would be a second parser (AR-15), so this node does not add one.
- C4-5 K3's door is a rewrite only. P13 and `factory/RULES.md` (Refusals and doors, the ban line) name the person's word as every ban's door. A harmless value a product test needs, refused through a view, has no such door: F-SD1-2.
- The brief's "frozen guard rows": read as the 11 of the table's 16 rows whose `what` begins "frozen package guard_secrets.py default" (Read of `factory/data/secret-patterns.yaml`). SD-1 changes none of them (below).

**The frozen guard rows and their road.** The rows change only by a reviewed commit of `secret-patterns.yaml`. That is the found door of `forge/hooks/git/pre-commit`, "patterns change only by a reviewed commit of secret-patterns.yaml". C1-5 K4 says the hook holds no pattern of its own, and C4-10 lands every row with its table R line and a run-time positive in `forge/tests/test_hooks.py`. The hook itself changes only as `<name>.next`, placed by the Lead (C1-5 edges, "an unreviewed hook never gates work"). The parser package changes only as `<file>.go.next`, placed by the Lead, who runs `python -B forge/tools/factory_build.py host` in the same step. SD-1 adds no row and edits none. It widens the reading of every row, the frozen ones included. That reading reaches the forge only inside C4-10's `secret_scan.py.next` and the two door `.next` files, placed by the Lead at the switch step.

**What a false refusal costs, and how the door names it:**
- Forge commit or push: one refused commit. The finding names the path, line and row, never the word. The found door (pre-commit) and the scan door (pre-push) gain one clause: "a match may sit in a word's percent-decoded or JSON-unescaped form: that whole word leaves too". The author removes the word, describes it in words, or has a test assemble it at run time. Patterns still change only by the reviewed table commit.
  - pre-push scans only commits on no remote ref (B8), so history already pushed is not judged again. The wider reading meets new and changed blobs, plus K5's one read-only scan.
  - Measured candidates among tracked texts (Grep):
    - One review text quotes an access-token name joined to a 12-character value by a percent-encoded equals sign. Whether it hits depends on R1's RE2 form (t-9823JGZ, L-176JGZ). R1 as table R writes it ends in a lookahead that the trailing backtick and period fail.
    - JSON-escaped secret-named keys (`(password|passwd|pwd|secret|api_key|access_token|auth_token|credentials)` followed by an escaped quote): 0 hits repo-wide.
    - Percent triplets: 103 in 35 files, mostly format strings, `estimate, not verified` as no hit. K5 measures.
  - Time: every word with a `%` or a backslash is decoded up to 11 rounds. pre-commit's one step has 120 s, pre-push's scan 300 s (`forge/hooks/git/pre-commit` `body`, `pre-push` `STEP`). Past them, the step's own refusal fires, never a pass. K5 reports both run times.
- Outward write (C4-5): one performer turn. `factory/RULES.md` (Measurement and money) counts a hook refusal as friction, and C4-6 counts it on every run. K3's door gains the clause "that whole word". For a project row, the door is C4-5's `secret_patterns` door. With F-SD1-2 (a), her word also opens it.
- A25 replay: the script is refused, with A25's own door, "read it from an environment variable named by `--needs-env`".

**Variety walk** (frame section 1 axes):
- axis 7: touched. A `stand` secret value kept percent-encoded (a password inside a connection URL) or JSON-escaped is now refused at every gate on `hits`, as `redact` replaces it. A value under 8 characters is still not matched (C4-11 K2).
- axis 8: touched. The views change nothing in the host profile. With the `secrets` point UNPROVEN on exec, the floor at stage exit stays, as today.
- axes 1-6, 9-13: variety: none. The reading is byte-level over every word and reads no language, surface, runner, readiness, source, destination, stop, document language, group, craft or onboarding state.

**Frame invariants touched** (how kept -> what shows it broken):
- AR-15, P31: one table, one parser, one view reader called by `hits` and `redact` -> a decode call at a second site, or a gate reading fewer views than the redactor.
- AR-9, P15: every door named here is opened by a test -> a doorless refusal of an encoded word.
- AR-27, AR-28: `decode` absent -> `load` refuses (OB-2), and every gate fails closed. An undecodable word keeps its last form, never a pass of the whole text -> a crash or an empty hit list on a bad escape.
- P13: the person's word stays a door (F-SD1-2) -> an unpassable secret gate on a harmless value.
- Error direction (C4-5, C4-10, C4-11 edges): a false red over a miss, kept.

**`factory/RULES.md` lines touched** (change check in the DoD):
- Refusals and doors, lines 1 and 5: K3's door names the encoded word and is opened by a test. The ban names the person's word (F-SD1-2).
- One action, one way, lines 1 and 2: `hits` and `redact` share one view reader. Every refuser on `hits` sees the views: `secrets.py`, `evidence.py replay`, `secret_scan.py`.
- Writing factory code, line 1: no new regex. Test strings with backslash escapes are built from code points or written with an editor tool.
- Measurement and money, the friction line: a false red is a friction turn, counted.
- Changing the factory, line 2: the producer (`hits`, the subcommand's `load`) and its readers land in one commit per card.

**Checks altered** (owner, class): `hits` over views -- data, safety (P13); the subcommand printing the table value -- data, shape; the door clauses -- data, safety; F-SD1-2's pass -- intent (her word), safety.

**Error direction.** `hits` gates outward writes, replays and forge commits, so a wider reading moves it toward false reds. A false red costs one rewrite with a door. A miss is the defect. Adversarial inputs (each assembled at run time in its test, described here in words):
- a token percent-encoded whole (every character a triplet) -> hit
- the token as JSON `\u` escapes -> hit
- the token percent-encoded twice -> hit; four times -> no hit (past 3 rounds, as `redact`)
- a key block percent-encoded as one word -> the block row, at that line
- the token raw and encoded on one line -> one hit
- a lone `%`, a `%FF` triplet, a bad backslash escape -> no hit, no crash
- a URL query decoding to a secret-named key and an 11-character placeholder -> hit: an accepted false red, door rewording or F-SD1-2
- a `stand` value percent-encoded inside a connection URL -> the literal row hits
- base64 or hex of the token -> no hit (F-SD1-1)
- a file name holding `%2E` -> the path is never decoded, `path_glob` reads it as given
- the live table staged -> no hit (its own text in no view matches a row)
- a 1 MB word of triplets -> decoded within the step's time (K5 witness)

## 2. What the passages deliver

- Producers: the view reading in `hits` and the table value printed by the subcommand's `load` (C4-11 stream, `factory/tools/secret_rows/`); `load_table` returning that value and `scan` passing it (C4-10 stream, `secret_scan.py.next`); the forge door clauses (C4-10 stream, `pre-commit.next`, `pre-push.next`, owns widened by SD1-P9); K3's clause and its test row (C4-5 stream). Every producer has an owning card. No record field.
- project differs:
  - a project secret kept percent-encoded or JSON-escaped -> refused at every gate, as `redact` replaces it
  - her own formats -> `secret_patterns` rows, read in the same views (C4-11)
  - secrets kept in base64 or hex -> not seen (residual, F-SD1-1)
  - project test data decoding to a secret shape -> a false red with K3's door, and her word (F-SD1-2)
  - the `decode` limits, the door clauses, `hits`' signature, the subcommand's JSON -> n/a -- package-internal
  - the forge gate -> n/a, it reads no project
- free agent: no. A free agent has no secret gate and can write an encoded token into a report unasked. The factory's gates now see what its own redactor sees, and a false red costs one rewrite with a door.

## 3. Passages (walk-draft form)

ORDER: SD-1 applies after OB-2 (its `decode`, `redact` and views: OB2-P12, P14, P15, P21, P28; its K3 door: OB2-P8; its residual line: OB2-P4). It lands in the forge at C4-10's switch step. It is independent of t-9823JGZ (RE2-R1): no row changes here.

**SD1-P1** part3b, C4-11 Delivers (applies after OB2-P12; Old disjoint from OB2-P12's Old, which starts at the next "`token_regex` per line"). Old: «`hits(rows, path, text)` -> (row id, line) by `secret_scan.py`'s rule» New: «`hits(table, path, text)` (SD-1: `table` the value `load` returns; every line read as `redact` reads it, raw and in its decoded views within the table's `decode` limits, by the one view reader both call; a match seen only in a view is reported at the raw line its word stands on, a row found raw and in a view of one line is one hit, the path never decoded) -> (row id, line) by `secret_scan.py`'s rule»
- FA: one reading of the table at every gate; a free agent has none.

**SD1-P2** part3b, C4-11 Delivers, the subcommand. Old: «`load` prints the table's rows as JSON on stdout, `hits` reads rows and a batch of (path, text) as JSON on stdin» New: «`load` prints the table value as JSON on stdout (its rows and `decode`, SD-1), `hits` reads that value and a batch of (path, text) as JSON on stdin»
- FA: n/a -- package-internal shape.

**SD1-P3** OB2-P12's New (part3b once OB2-P12 is applied; 0 at HEAD, once in OB2-P12's New). Applies after OB2-P12. Old: «(K4 parity; the callers' shape and the subcommand's output unchanged)» New: «(K4 parity; the in-process callers' shape unchanged; the subcommand's `load` prints the whole value, SD-1)»
- FA: n/a -- keeps OB-2 and SD-1 saying one thing.

**SD1-P4** part3b, C4-11 keys. Old: «K2 a project row and a `stand` value of 8+ characters found by `hits`, a 7-character value not (residual);» New: «K2 a project row and a `stand` value of 8+ characters found by `hits`, a 7-character value not (residual); K2b (SD-1) `hits` over a token assembled at run time and percent-encoded whole, the same token as JSON `\u` escapes, and a `stand` value percent-encoded inside a URL -> each row named at its raw line; the token percent-encoded one round past `decode.percent_rounds` -> no hit, as `redact` replaces nothing there; a key block percent-encoded as one word -> the block row at that line; the token raw and encoded on one line -> one hit; a lone `%`, a `%FF` triplet or a bad escape -> no hit, no crash; over every text of K5's encoded set the row ids `hits` names equal the ids `redact` replaces;»
- FA: the keys prove the gate and the redactor read alike.

**SD1-P5** part3b, C4-11 test and DoD (Old disjoint from OB2-P15's, which ends just before it). Old: «| D-8, FK8 (a), AR-15, AR-28. DoD: K1-K4 green on CI;» New: «| D-8, FK8 (a), AR-15, AR-28; `test_secret_rows.py` hits {`hits` ids equal `redact` ids over the encoded set, percent-encoded token, `\u`-escaped token, encoded `stand` value, one round past the limit, encoded block, raw and encoded on one line, undecodable words} | SD-1, AR-15. DoD: every key of this card green on CI (OB-2's K5 and SD-1's K2b included);»
- FA: n/a -- test line.

**SD1-P6** part3b, C4-11 edges. Old: «a `stand` secret absent -> no literal row, nothing asked;» New: «a `stand` secret absent -> no literal row, nothing asked; an encoded secret (SD-1: a word whose decoded view, within the `decode` limits, matches a row) -> named by `hits` as a raw match is, so every refuser on `hits` (C4-5 `secrets.py`, A25 `evidence.py replay`, the forge's `secret_scan.py` through the subcommand) refuses it; a word a round cannot decode (a lone `%`, a bad escape) -> its last decoded form stands, for `hits` and `redact` alike, never a refusal; base64, hex, HTML entities, `\x` escapes and a value encoded past the limits -> seen by neither (residual, one reading); a harmless word whose view matches -> a false red, the refuser's own door;»
- FA: the residual is one for every reader, named.

**SD1-P7** part3b, C4-11 Readers (Old disjoint from OB2-P16's, later in the same line). Old: «`secret_rows.py` (new) -- `secret_scan.py` (changes in C4-10);» New: «`secret_rows.py` (new) -- `secret_scan.py` (changes in C4-10; with SD-1 it passes the table value the subcommand's `load` prints to `hits`); every in-process caller of `hits` passes `load`'s value whole and refuses an encoded secret too, its text unchanged (SD-1);»
- FA: n/a -- readers.

**SD1-P8** part3b, C4-10 Delivers, two Olds. Old: «`load_table(root)` runs `factory secret_rows load` (GQ11 (a)) and re-raises its refusal» New: «`load_table(root)` runs `factory secret_rows load` (GQ11 (a)), returns the table value it prints (rows and `decode`, SD-1; `pre-commit`, `pre-push` and the tests pass it to `scan` unread) and re-raises its refusal». Old: «`scan` matches through `factory secret_rows hits`, one process per `scan` call, its input on stdin as JSON» New: «`scan` matches through `factory secret_rows hits`, one process per `scan` call, its input on stdin as JSON (the table value and the batch, so each line is matched raw and in its decoded views, SD-1); the found door of `pre-commit` and the scan door of `pre-push` each gain one clause, "a match may sit in a word's percent-decoded or JSON-unescaped form: that whole word leaves too" (SD-1), their keys and the hooks' API unchanged»
- FA: n/a -- the forge's gate (not shipped).

**SD1-P9** part3b, C4-10 owns (Old disjoint from OB2-P28's). Old: «C:/QAFactory/forge2-repo/forge/hooks/secret_scan.py as `secret_scan.py.next`, placed by the Lead (C1-5 edge),» New: «C:/QAFactory/forge2-repo/forge/hooks/secret_scan.py as `secret_scan.py.next`, placed by the Lead (C1-5 edge), C:/QAFactory/forge2-repo/forge/hooks/git/pre-commit and pre-push as `pre-commit.next` and `pre-push.next` (the door clause only, SD-1), placed by the Lead in the same step,»
- FA: n/a -- owns.

**SD1-P10** part3b, C4-10 keys. Old: «K5 a read-only scan of the tracked files: no hit, else each listed before the push;» New: «K5 a read-only scan of the tracked files, each line raw and in its decoded views (SD-1): no hit, else each listed before the push, its run time beside the base's; K5b (SD-1) a staged file holding the fixture token percent-encoded whole, and one holding it as JSON `\u` escapes, both assembled at run time -> exit 1 naming `fixture-key`, neither form printed, `pre-commit` refusing with its found door; the token percent-encoded one round past the limit, and a percent-encoded harmless word -> exit 0;»
- FA: n/a -- the forge's gate.

**SD1-P11** part3b, C4-10 test. Old: «`test_hooks.py` rows {positive, AD items}, the two URL cases, the fixture,» New: «`test_hooks.py` rows {positive, AD items}, the two URL cases, the fixture, the encoded rows (K5b, SD-1),»
- FA: n/a -- test line.

**SD1-P12** part3b, C4-10 edges. Old: «a present but stale host build -> the local scan runs the old parser, and the CI `secrets` row rebuilds first and judges;» New: «a present but stale host build -> the local scan runs the old parser, and the CI `secrets` row rebuilds first and judges; a staged harmless word whose percent-decoded or JSON-unescaped form matches a row (SD-1) -> the commit refused as for a raw match, the finding naming row and line, never the word, door the found door with its clause (the word leaves the commit, a text describes it in words, a test assembles it at run time; patterns change only by a reviewed commit of `secret-patterns.yaml`); history already on a remote ref is not scanned again (pre-push scans commits on no remote ref, B8), so the wider reading meets new and changed blobs and K5's one scan; a scan past its step's timeout (`pre-commit` 120 s, the `pre-push` scan 300 s) -> that step's refusal, never a pass;»
- FA: n/a -- the forge's gate.

**SD1-P13** part3b, C4-10 Readers. Old: «: unchanged, the API kept;» New: «: the API kept; each passes `load_table`'s value to `scan` unread, so SD-1's table value changes neither; their found and scan door texts gain SD-1's clause (`.next`, this card), `test_hooks.py` reading them by key;»
- FA: n/a -- readers.

**SD1-P14** part3b, C4-5 edges. Old: «paths only literal in commands -> errs GREEN on indirect writes, X5 floor at exit is the second net;» New: «paths only literal in commands -> errs GREEN on indirect writes, X5 floor at exit is the second net; a write holding an encoded secret (SD-1: a word whose percent-decoded or JSON-unescaped form matches a row through C4-11's `hits`) -> refused as a raw match is, K3's door naming that whole word; a harmless word whose view matches (a test's URL-encoded form data, an escaped JSON fixture) -> a false red, one performer turn counted as friction (C4-6), K3's door; base64 or hex -> not seen (C4-11 residual);»
- FA: the gate sees the encoded token a free agent would ship.

**SD1-P15** part3b, C4-5 test. Old: «battery on event JSON (empty, 1 MB, deep nesting, non-UTF-8 path) | rule 11;» New: «battery on event JSON (empty, 1 MB, deep nesting, non-UTF-8 path) | rule 11; a write holding a token percent-encoded whole, assembled at run time -> refused with K3's door, the same write with that word as `<secret>` allowed; a percent-encoded harmless word -> allowed | SD-1, P15;»
- FA: n/a -- test line.

**SD1-P16** C4-5 keys, inside OB2-P8's New (0 at HEAD, once in OB2-P8's New). Applies after OB2-P8. Old: «(a header's name included; a private key block whole, header to its END line)» New: «(a header's name included; a private key block whole, header to its END line; a match seen in a word's percent-decoded or JSON-unescaped form: that whole word, SD-1)»
- FA: the refused session knows which part to replace.

**SD1-P17** C4-3 edges, inside OB2-P4's New (0 at HEAD, once in OB2-P4's New). Applies after OB2-P4. Old: «reads the same rows on raw lines (C4-5, `hits`)» New: «reads the same rows and decoded views (C4-5, `hits`, SD-1)»
- FA: n/a -- residual wording.

F-SD1-2 (a), if the Lead rules it, adds one passage on K3's door (C4-5). Its text is in the fork, not drafted as a passage before the ruling.

## 4. Test lines (strongest first)

- `factory/tests/test_secret_rows.py` (the parser's test, wherever C1-8 places it) hits {ids equal `redact`'s over the encoded set, then SD1-P5's rows} | AR-15, C4-11 K2b.
- `forge/tests/test_hooks.py` K5b encoded rows through `secret_scan.py --staged` and `pre-commit` | C4-10, SD-1. The existing `test_scan_staged` row staging the live table now also proves that no view of its text matches a row.
- `factory/tests/test_hooks.py` C4-5 encoded write refused, its `<secret>` rewrite allowed, the harmless twin allowed | P15, SD-1.
- No row for A25, `rows.py`, `stand.py`, `collect.py`, `ask.py`. Each passes `load`'s value, so the signature forces the views, and the parity row proves the one reading (as OB-2's review cut duplicate rows, F17).

Every token in a test is assembled at run time, and every backslash escape is built from code points.

## 5. Edges with invariants

- `decode` absent or malformed -> `load` refuses (OB-2), and every gate fails closed with the table door | AR-28.
- The subcommand's printed value carries `decode`. A stand-in fixture (C4-10's `test_git_launches_hook_interpreter`) that prints rows only stays self-consistent: `secret_scan.py` passes the value unread | API kept.
- A row matched raw and in a view on one line -> one hit; a view match is reported at its word's raw line | one finding per row and line.
- An undecodable round -> the last decoded form stands, the same in `redact` | AR-15, never a crash.
- Non-UTF-8 text or a decoded `%FF` -> matched as bytes, no crash | AR-28.
- Past the round limits, base64, hex -> no hit, the same in `redact` | one reading, residual named.
- The forge before the switch -> raw lines (today's hook) | the residual's node is C4-10, no second view reader.
- A false red at any gate -> its refuser's door: rewording, a run-time value in a test, the person's word (F-SD1-2) | AR-9, P13, P15.
- Scan time past a step's timeout -> that step refuses | a false red over a miss.

## 6. Readers

No readers list was attached to the brief. Each changed thing, its readers, and their state:
- `secret_rows` (`hits(table, ...)`, the view reading, the subcommand's `load` value):
  - changes: `secret_scan.py` (C4-10 stream, SD1-P8)
  - unchanged text, wider refusal: `secrets.py` (C4-5; test row in the C4-5 stream), `evidence.py` replay (A25)
  - unchanged (pass `load`'s value): `rows.py` (C3-2); `stand.py` (A9; `redact` after OB-2); `collect.py` (C4-9; its R21 path check and `redact`); `ask.py` (C4-3; `redact` and residue)
- `forge/hooks/secret_scan.py` (`.next`):
  - changes: `forge/tests/test_hooks.py` (new K5b rows, C4-10 stream)
  - unchanged, the value passed unread: `forge/hooks/git/pre-commit`, `forge/hooks/git/pre-push`; `test_hooks.py`'s existing rows, which pass `load_table`'s value to `scan`
  - unchanged: `forge/hooks/foreign_write.py` (imports it for `git` only); `forge/ci-jobs.json` `secrets` (command unchanged); `forge/mechanisms.json` rows `ci:secrets` and the table (prose); `forge/board/plan.json` (a title)
- `pre-commit` `DOORS["found"]`, `pre-push` `DOORS["scan"]` (text):
  - unchanged: `forge/tests/test_hooks.py` (reads them by key; Grep `DOORS\[.(found|scan).\]`: 3 hits, the hook and two test asserts); `hio.refuse_git` (prints them); the `git-hooks.jsonl` refusal line (shape)
  - the door literals stand only in their hooks (Grep: 2 hits, 1 each)
- K3's door text (C4-5): `host_adapter.py render` (unchanged); `factory/tests/test_hooks.py` (C4-5 stream).
- `secret-patterns.yaml`: unchanged by SD-1.

Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, case-insensitive, pattern `secret_rows|secret_scan|secret-patterns|decoded|unescape`:
- `forge/` less records: 32 hits in 11 files (`secret_scan.py` 7, `test_hooks.py` 11, `mechanisms.json` 4, `pre-commit` 2, `pre-push`, `foreign_write.py`, `_io.py`, `ci-jobs.json`, `words.py`, `plan.json` 1 each, `ratchets.py` 2 for "decoded", unrelated)
- `factory/`: 1 (the table)
- `measure/tools/`: 1 (`arm.py`, "decoded", unrelated)
- `.claude/`, `.github/`, `CLAUDE.md`, `AGENTS.md`: 0
- control: `secret_scan.py` hit.

Blind spots:
- transitive: `foreign_write.py` through `secret_scan`'s `git`; the factory callers through `load`, unbuilt
- built name: the executable `factory/bin/<goos>-<goarch>/factory`, resolved at run time, unchanged
- pinned value: the door texts, pinned by key only (above); the `decode` values 8 and 3, OB-2's
- short stem: `hits`, a common word: counted in part 3b (12)
- prose: OB-2 section 5 F-OB2-8 (the Lead closes it); table R R18 (unchanged)
- stale base: `base is origin/main: estimate, not verified` (no shell)

## 7. Small choices closed

1. `hits` returns (row id, line) unchanged, with no view marker. Every caller and the subcommand keep their shape, and the doors name encoded words instead.
2. A raw and a view match of one row on one line make one hit.
3. A view match is reported at its word's raw line.
4. Paths are never decoded.
5. An undecodable round keeps the last form, in both readers.
6. The forge clause goes in the two door texts (keys unchanged), not on each finding line.
7. No per-caller test rows beyond the three gates (section 4).
8. Key names: K2b sits next to C4-11 K2 and K5b next to C4-10 K5 (both concern `hits` and the scan).
9. The limits stay the table's `decode` (OB-2's one home), with no new key.

## 8. DoD and trail

**DoD** (change checks):
- AR-15: the decode calls of the `secret_rows` package sit in one function called by `hits` and `redact`. Builder's witness: a grep of the package for its percent-decoding call gives one site; control: the same grep finds the call. A case-insensitive grep of `forge/hooks/` for `unquote|unescape` gives 0; control: the same grep over `forge/specs/20261130-collector-card-draft.md` hits R18's `unescape_rounds`.
- P15: K3's door and the forge found door are each opened by a test (section 4).
- K5: both outputs and run times, head and base, in the builder's hand-back.
- RULES lines of section 1 walked; tokens assembled at run time.
- The `.next` files placed by the Lead with `factory_build.py host` in the switch step.
- `python -B forge/tools/refs.py check` green.

Dispatch manifest for the builders:
- `designer: forge/specs/20261208-sd1-secret-decoded-draft.md` (after acceptance)
- C4-11 stream: SD1-P1 to P7 (the parser package, its test)
- C4-10 stream: SD1-P8 to P13 (`secret_scan.py.next`, `pre-commit.next`, `pre-push.next`, `forge/tests/test_hooks.py`)
- C4-5 stream: SD1-P14 to P16 (`secrets.py`, `factory/tests/test_hooks.py`)
- the Lead: the spec texts, P3, P16, P17 inside OB-2's News
- `manifest-skip: none`

**Trail:**
- Read whole: OB-2 (`forge/specs/20261208-onboarding-extras-draft.md`); C4-5, C4-10, C4-11 in part 3b; C1-5 in part 2; `forge/hooks/secret_scan.py`; `forge/hooks/git/pre-commit`; `factory/data/secret-patterns.yaml`; `factory/RULES.md`; table R and AD1-AD17 (collector card).
- Read in part: `forge/tests/test_hooks.py` (secret rows, `FIX`, `table()`, the scan and table tests); `pre-push` (DOORS, `step_scan`, `STEP`); the frame spec's section 1 (invariants, variety walk); `forge/specs/20261130-secret-parser-draft.md` (home moved to part 3b); `forge/specs/20261130-factory-problems-apart-draft.md` (SC10, SC12); `forge/specs/20261208-go-followups-cards-draft.md` (G33-G41, landed); `forge/specs/reviews/20261208-onboarding-extras-rereview.md` (F13-F17, seam notes); `forge/mechanisms.json` (the table and `ci:secrets` rows); part 5 A25 and part 4-2 A9 (`hits` sites); part 3 (`secret_patterns` row); `forge/tools/refs.py` (`check`); `forge/refs.json` (scan globs); `forge/tools/dispatch.py` (READER_ROOTS, RECORDS); `.claude/agents/critic.md` (readers line); work list rows L-175JGZ, L-176JGZ; W-405JGZ (its record line).
- Measured (Grep, counts):
  - Each HEAD Old of SD1-P1, P2, P4 to P15 is once in part 3b. Its other hits stand only in landed or superseded sources: the secret-parser file (home moved), go-followups-cards (landed), p2c (landed).
  - SD1-P3, P16, P17's Olds are once each in OB-2 and 0 elsewhere.
  - No other unapplied 20261208 draft touches these Olds (the same Greps over `forge/specs`).
  - Headings of every card id cited: one each.
  - The reader and blind-spot Greps of section 6.
- Not measured (no shell): `wc -c` of this file (`estimate` about 33,000 bytes; the Lead runs `wc -c`); `refs.py check` (the Lead runs it; this file is untracked until committed, and `check` scans tracked `forge/specs/*.md`); live hook state.

## 9. Forks (options, recommendation)

- **F-SD1-1** other encodings: base64, hex, HTML entities, `\x` escapes.
  - (a) A residual named in C4-11's edges, alike for `hits` and `redact` (drafted, SD1-P6).
  - (b) New view kinds in the table's `decode`, read by the one view reader. Cost: every base64-alphabet word above a length decoded on every commit, write and replay. Hashes and ids decode to noise. Gain: base64 tokens outside secret-named keys (container auth files, manifests).
  - R1 already catches a secret-named key followed by a base64 value on the raw line, and R2 catches a Basic header line.
  - How often her projects keep base64 secrets elsewhere is the owner's knowledge.
  - Rec (a) now; (b) as its own node if the owner wants it.
- **F-SD1-2** a person's-word door for a harmless value a secret gate refuses (wider with SD-1, true for raw matches today).
  - (a) K3's door gains "or ask the person (`ask.py ask` with `permits` naming the file and the row; her `allow` writes a `permissions` row the hook reads live, as K2 does for a path)". In `mode: comparison|night` nothing is asked: the write stays refused and is named in the report.
  - (b) Rewrite only, as today. A product test that must hold a secret-shaped fake value has no door but a workaround, which the ban line forbids.
  - (c) A finding to C4-5's owner.
  - Rec (a): P13, and RULES' ban line names the person's word. It reuses K2's road, so no new road.
