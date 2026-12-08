OB-2 draft r0 (t-9785JGZ, plan gate): blocker -- 5 blocking findings (F1-F5), failure_class: capability

# Review of the OB-2 onboarding extras draft (t-9793JGZ, critic, 08.12.2026; reviewed state da6ab52)

## Verdict lines
- passages OB2-P1..OB2-P16 (each Old once in its part, no live overlap): fit -- 16 of 16 Old texts counted once (part 2b: 2, part 3b: 14). Overlap by span with every other `20261208-*-draft.md` (38 files, GK-1 and RD-1 included): 2 hits, both already landed (PN-1 c45-door K2 New and go-followups G41 New: each New counted once in part 3b). No PN-2, HP-1, SF-1 or OB-1 Old touches an OB-2 Old.
- key (1) no test framework, W-126/W-23: fit_with_fixes -- the trace holds (below); F8, F11.
- key (2) pasted secret in an answer row: blocker -- F1 (PEM body kept), F2 (decoded views), F4 (residue door), F5 (`--scope project` not told).
- W-405JGZ (no road per case): fit_with_fixes -- F8.
- F-OB2-1 (a) C2-3 `automate`: fit.
- F-OB2-2 (a) one G3.P entry: fit (confirmed by the Lead); A2 already owns the general road (F8).
- F-OB2-3 (a) `redact` in C4-11, past the seam: fit_with_fixes -- the caller list is wrong for A25 and leaves A9 unwired (F3).
- F-OB2-4 (a) K3 door plus `--secret-removed`, past the seam: fit_with_fixes -- F9. The claim that the hook may refuse `ask.py answer` is supported as a read claim (C4-5 and C4-3, F9).
- F-OB2-5 PEM body: blocker -- residual in the text, in reach by No tails (F1).
- F-OB2-6 decoded views: blocker -- (a) contradicts C4-9's R18 and K3 once OB2-P9 lands, and its "net" premise is false (F2).
- F-OB2-7 (a) fail closed: fit -- matches the C4-11 edge and C4-9 Q33.
- tests (Q5, plan): fit_with_fixes -- F6, F12; no unit test of page wording (seeded tasks, AR-29).
- readers (plan gate): fit_with_fixes -- part 2b and part 3b: `forge/board/plan.json` reads `source` paths only; `forge/board/check_coverage.py` reads `^### C\d+-\d+ ` headings, and no passage touches a heading; `refs.py` reads the file names. Additional readers: A9 (F3), C1-5's placement edge (F10), the C4-11 deps line (F6). Base: HEAD contains origin/main d19be45e: yes.
- RULES headings touched: fit -- section 1 walks Refusals and doors, Text shown to a person, Universality, One action one way, Writing factory code and Continuity. One action line 2 is unmet at A9 (F3).
- project differs / free agent per passage group: fit -- no base (section 2 and inside the OB2-P1 New), pasted secret (section 2, `n/a -- package-internal` for the token and flag), and an FA line on each passage.
- one road (Q12): fit_with_fixes -- no language, runner or project branch (runner rows are named as examples only); per-case roads are covered under F8.
- factory node: fit -- `project differs:` and `free agent: no` are answered, and the cost is labelled `estimate, not verified`.
- VARIETY: fit -- unknown framework is judged, unknown runner gives `summary: unknown`, and a waived G3.P uses the 2e root question; no silent default.
- architecture: fit_with_fixes -- AR-1, AR-2, AR-9, AR-15, AR-16, P13, P15, P31 and N9 are named; AR-15 breaks at A9 (F3).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- A9 would get a second replacement (F3); there are two doors for one residue class (F4); A2's inline road is copied for manifests (F8).
- CODE QUALITY: none found: plan gate, no code (grepped the draft for nested backticks in door texts: none).
- class completeness: siblings walked -- C4-9 redaction (F2), C4-11 `secret_patterns` and `redact` (F1, F4, F10), C4-10 table row R5 (F1), A9 masking and A25 replay (F3), A10 `sets_keys` (held: the root comes only from the G3.P approval), X5 at exit (held: product lock or manifest change is a debt), OB-1 secret edge and trace 2 (dependency notes; F11). Neighbours in the same artifacts: C4-5 test line, C4-9 test line, C4-11 deps line (F6), C2-3 keys line (F7).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings
F1 (blocks, OB2-P4, OB2-P8, OB2-P12; F-OB2-5). PEM private key body kept. Input: an answer holding a `BEGIN OPENSSH PRIVATE KEY` header line (five dashes each side; written so here by the Lead, the CI secrets job refuses the literal), three base64 body lines and the END line. `redact` works line by line (OB2-P12), and R5 `private-key-header` matches the header alone, so the stored words are `<secret>`, the body and the END line. The read-back finds nothing, the row is stored, and the `notice` tells her the value was not kept, which is false. The hooked road leaks the same way: K3 refuses the header, OB2-P8's door says "each matched part replaced whole", the session replaces the header line only, and the hook then allows the body. C4-9 leaks too (its K3 plants R5's header only). Fix this round:
- C4-10 table: the private-key row reaches its END line (a block kind read over the whole text, or an end pattern). `check_row` today requires exactly `id, kind, pattern, what` and kinds `path_glob|token_regex` (forge/hooks/secret_scan.py), so name the schema change and the forge reader.
- C4-11: `hits` and `redact` take the block from header to END; with no END line, to the end of the text (over-redacting).
- The OB2-P8 door says "a private key block replaced whole, header to end".
- C4-11 K5, C4-3 K1b, C4-9 K3 and C4-10 K1 gain a block assembled at run time.
- OB2-P4 drops the PEM residual.

F2 (blocks, OB2-P9, OB2-P4; F-OB2-6). Decoded views. Table R18 (collector card) says "the redactor and the read-back (Q23) scan the text and its unescaped and percent-decoded views". OB2-P9 makes `redact` the only replacement in `collect.py`, and `redact` reads raw lines. C4-9 K3 ("one JSON-escaped and one percent-encoded secret -> each replaced by its token") then needs one of two things: a second replacement in `collect.py`, against OB2-P9's own "only", or K3 goes red, because the read-back deletes the archive and refuses. OB2-P4's premise "C4-9's read-back ... stays the net before anything leaves the machine" covers the archive only. Her words reach the facts' "What you decided" (draft section 7) and the report delivered at G6.P, whose outward gate is the `secrets` hook through `hits` on raw lines. Input: an answer holding `access_token%3Dabcdefgh1234`. R1 needs `[:=]`, so the raw line has no match; the value is stored, printed in the facts and published. Fix this round, option (b):
- `redact` takes the decode rounds as data: R18's limits moved into the parser's data, or one data row read by every caller.
- A match seen in a decoded view replaces the raw span covering it, or the whole word when it cannot be mapped (over-redacting).
- C4-9 R18's redactor half reads through `redact`.
- K5 and K1b gain a percent-encoded and a JSON-escaped value.

F3 (blocks, OB2-P12, section 1 One action). The caller list for `redact` is wrong at A25 and leaves A9 unwired. A25 `evidence.py replay` replaces nothing: a match is "refused naming the pattern id, nothing stored" (A25 K2 and edges), so listing it as a `redact` reader claims more than A25 does. A9 (part 4-2) still reads "masked before print and store through C4-11's `load` and `hits`" (count 1; no draft touches it). After apply, C4-11 says A9 replaces through `redact` while A9 says `load` and `hits`, so A9's builder writes a second replacement (AR-15; RULES "a helper wired into three of four sites is not adopted"). Fix: one passage on A9's sentence (masked through `redact`), and A25 named as a `hits` refuser, unchanged, with that reason.

F4 (blocks, OB2-P3). The residue door. Every residue comes from a project row, because the table's value classes exclude `<`. Two cases:
- (i) A project row that matches the empty string, e.g. `[0-9]*`. `check_row` checks only that it compiles. `redact` over empty matches is undefined, and a residue "outside the tokens" is found in every answer, so every answer is refused. "Send it again without the value" can never pass: a dead end (P15). Only a `secret_patterns` answer escapes, and the door does not lead there.
- (ii) C4-9 and C4-5 give the same cause the door `ask.py ask --form critical --about knowledge:secret_patterns` naming the row, so one class gets two doors.

Fix: a residue naming a project row takes the C4-5/C4-9 door. C4-11 `load` refuses a token row matching the empty string as malformed (the existing road: table alone, gap line), with a K5 row.

F5 (blocks, OB2-P3, OB2-P5). `--scope project` answers tell her nothing. C4-3 makes `--scope project` form `collect` only, with no record row, and a `notice` writes "its question row with `closed: shown`". Input: `ask.py answer --scope project --words "<token> broke it"`. The words file holds `<secret>`, and the `notice` has no record to land in, so it is refused or silent (undefined). K1b checks the file only. Fix: under `--scope project`, one printed line for the session to show as printed, the same as OB2-P10's `collect.py words` line, plus a K1b row.

F6 (fix before merge). Section 4's `test_hooks.py` K3 row and `test_collect.py` words row have no passage into the C4-5 `test:` line or C4-9's `test (strongest first):` line. After apply, the K3 door's test (P15) is absent from the card the builder reads. The C4-11 deps line ("C3-2, C3-6, C4-4 with A9, C4-5, C4-10 and C4-9 depend on it") lacks C4-3. Fix: three passages.

F7 (fix before merge, OB2-P2). Key K6 is written into C2-3's `edges:` line. A key outside `keys:` is invisible to a reader of the keys. Fix: anchor on «- keys: as C2-2; K5», or have the Lead sequence it after SF30c / five-projects-fix land.

F8 (fix before merge, W-405JGZ). Two per-case roads where one general sentence does:
- OB2-P1's manifest clause copies A2's general road ("Tests inside a product source file ... one question to the person (`permits` naming that file ...)").
- OB2-P2's edges script four performer situations (workspace glob, postinstall, tests beside product code, "install at the root"). Each is covered by "nothing outside the approved root without her `permissions` row; X5 at exit".

The page also restates frame 2e (waived G3.P), `env_missing` and N9. Fix: widen A2's sentence to "a product file the project's way needs (inline tests, test dependencies in a product manifest)". The page then says once: the base goes in its own approved root, product files only by that road (under `allow` the root carries no manifest). Cut P2's edges to the K6 tasks. A page read on every `plan`/`tests` run is added tersely (RULES Writing factory code).

F9 (fix before merge, F-OB2-4). This is a read claim, not a live-state check. C4-5 gives `secrets` "before-tool on write/edit/exec tools", and the neutral event carries `command`. C4-3 puts her words on the command line (`--words "<verbatim>"`). C4-5 does not say that `secrets.py` passes `command` to `hits`, so "may" holds. The label "environment check is outside this role's tools" is misplaced: the factory is unbuilt and there is nothing to measure. Fix: label it a read claim with these two quotes; the door is owed either way.

F10 (fix before merge, OB2-P12 seam). C1-5's edge (part 2) says that once C4-10's switch is placed, `secret_rows` "changes only as `<file>.go.next` ..., placed by the Lead, who runs `python -B forge/tools/factory_build.py host`". `redact` is such a change, and neither the DoD nor section 7 names it. Also say whether `redact` joins the `factory secret_rows` subcommand, which today exposes `load` and `hits` only (no forge caller needs it).

F11 (fix before merge, OB2-P1). OB2-P1 reads and supersedes OB-1's `test_base` entry (0 hits in the spec parts; control `commands` hits C3-6). OB-1 r2 is still under review. Fix: name the order, or word it "superseding OB-1's `test_base` entry when present".

F12 (fix before merge, tests). The `test_ask.py` redaction row "non-UTF-8 bytes kept outside the span" duplicates the `test_secret_rows.py` redact non-UTF-8 row (OB2-P15) and C4-3's existing `--words` battery non-UTF-8 row. Cut it from `test_ask.py` (weakest).

## Seam and class notes
- The widening past the seam (C4-5 K3, C4-9, C4-11) collides with no live Old. The PN-2 publication clause and HP-1's host-profile sentences are untouched.
- The fix round adds part 4-2 (A9, F3) and C4-10's table row (F1) to the reach. No other draft touches either.

## Spot-checks
Traces:
- No-framework project. OB-1 `test_base` none leads to "Where tests go" naming `qa-tests/` with its own manifest (a `findings` row `kind: tests_root`). The G3.C critic reads the facts list. G3.P approve writes `repositories` (A10 `sets_keys`). The `tests` install writes under the root, which A2 allows. A changed product lock file is refused by the hook as outward (A2's amended 2e) or becomes an X5 debt. Holds.
- Practice in the product manifest. G3.P's one message carries approve plus one `outward_permission` (C4-3 K17). `allow` writes a `permissions` row for the manifest and lock file, so X5 owes nothing on them. Asked once. Holds.
- Pasted token. Unhooked: `redact` gives `<secret>` and one `notice`. Hooked: K3 refuses, the door leads to `<secret>` plus `--secret-removed`, and one `notice`. Holds. R1's value class excludes `<` (table R1, read).
- PEM key. The body is kept (F1).

Premises re-run: R18's "redactor" wording; A25 K2 refuses; A9's `load`/`hits` sentence; C4-5 "before-tool on write/edit/exec tools"; C1-5 `.go.next` edge.

## Trail
- Read: the draft whole; the OB-1 review; C2-3 (part 2b); C4-3, C4-5, C4-9, C4-10, C4-11 (part 3b); A2 (part 4); A9 Delivers (part 4-2); A25 keys and edges (part 5); frame 2e, 2f; C1-5 edge (part 2); C3-6 `commands` row; table R R1-R21 (collector card); RULES sections touched; owner-words W-23, W-62, W-126, W-405JGZ, W-408JGZ (yaml load); `forge/hooks/secret_scan.py` `check_row`, `load_table`; `forge/board/check_coverage.py` heading regex.
- Commands:
  - `scratchpad/t-9793JGZ-1/olds.py` (16 Olds, each count 1)
  - `overlap.py` (span overlap over 38 drafts: 2 landed hits), run at da6ab52 and again at HEAD 7b938f2a; `git diff --stat da6ab52 HEAD` over the draft, part 2b, part 3b, part 4-2 and RULES is empty
  - `git merge-base --is-ancestor origin/main HEAD` -> yes
  - `wc -c` draft -> 33,295 bytes
  - `python -B forge/tools/refs.py check` (result in the hand-back)
