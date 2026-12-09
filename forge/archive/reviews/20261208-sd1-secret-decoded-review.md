# SD-1 plan review: `hits` reads the decoded views (critic t-9828JGZ, draft r0 of t-9824JGZ at 2d10deb24c30)

Verdict: unfit -- 2 blockers, 5 fixes, 6 notes. failure_class: spec (B1: the Lead's F-SD1-2 (a) ruling has no passage); capability (B2: the designer's undecodable-word rule).

## Verdict lines

- Olds (18): fit -- 15 HEAD Olds once each in part3b and 0 in the other `2026112*-spec*` parts; SD1-P3, P16, P17 once each in OB-2's News, 0 at HEAD; after a simulated apply of every OB-2 part3b passage, each of the 18 is still found once; no Old of a 20261205..20261209 draft overlaps an SD-1 Old span (trail).
- SD1-P1, P2, P3, P5, P8, P9, P10, P11, P12, P13, P15, P16, P17: fit.
- SD1-P4: fit_with_fixes -- F7 (parity row), F5 (1 MB row).
- SD1-P6: blocker -- B2.
- SD1-P7: fit_with_fixes -- F6.
- SD1-P14: blocker -- B1 (no person's-word door).
- F-SD1-2 (a), ruled: blocker -- B1.
- F-SD1-1 (a), ruled: fit, with N10 -- a named residual, the same for `hits` and `redact`.
- frozen guard rows: fit -- 11 of 16 rows start "frozen package guard_secrets.py default" (measured); no row is added or edited; the reading reaches the forge only through the `.next` files the Lead places (C1-5 edge); the patterns' road stays "a reviewed commit of secret-patterns.yaml".
- doors (P13, P15): blocker -- B1; sibling F3.
- false-refusal cost: fit -- named for commit, push, outward write and replay; my measurement, N13, puts the forge cost at 0 on today's table.
- tests: fit_with_fixes -- F5, F7, N9; every passage has its row or is text-only (spot-checks).
- readers: fit_with_fixes -- F6; door literals 2 hits (1 per hook), `DOORS[...]` reads 3 (pre-commit plus two test asserts), as claimed.
- one road (Q12): fit -- one view reader called by `hits` and `redact`; the forge gate reads raw until C4-10's switch, a named residual with node C4-10; no second decoder is added to today's hook.
- factory node: fit -- `project differs:` and `free agent:` on each passage and in section 2.
- VARIETY: fit -- axes 7 and 8 walked; the reading is byte-level and reads no axis value; an unknown never passes.
- architecture: fit_with_fixes -- AR-15, AR-27, AR-28 and P31 are named and kept; AR-9 and P13 fail on B1.
- DUPLICATION AND CONSISTENCY: none found: I grepped `unquote|unescape|base64|b64decode|percent_rounds` over the repo (6 files, none a second decoder).
- CODE QUALITY: n/a -- plan gate, no code.
- class completeness: I walked the axis "refusers on `hits`" (secrets.py K3, `evidence.py replay` A25, the forge's secret_scan.py): K3 is B1, A25 is F3, and the forge gate's rewrite door is usable (N8). I also walked the axis "decode failure" across both views (B2).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings

**B1 (blocker) F-SD1-2 (a) is ruled, but no passage carries it.** The draft head records the Lead's ruling. Section 3 still says "F-SD1-2 (a), if the Lead rules it, adds one passage ... not drafted". So SD1-P14's New ("a false red ... K3's door") and SD1-P16's door clause name only the rewrite door. Failure scenario: a product test must send URL-encoded form data that decodes to a secret-named key and an 11-character placeholder (the draft's own adversarial row). K3 refuses it. The only door is rewriting the data the test needs, which the ban line of `factory/RULES.md` (Refusals and doors) forbids as a workaround. The person's word does not open it. That breaks P13, AR-9 and the Universality line "a person's word still passes any gate". The fork's text is also not a complete road. Today `permits` carries `action` and `paths` or `target` (C4-3), and a `permissions` row carries `action`, `paths`/`target`, `story`, `question`, `words` and `speaker`. Nothing in either names "the row". Fix in this round: draft the passage on K3's door (C4-5 keys). It must name the `permits` and `permissions` shape the hook reads: a new field or action value with its C3-1 and C4-3 amends and readers, or an explicit reuse of `action: write` for the exact path, stating that this opens every row on that path. It also needs a C4-5 test row: the encoded harmless write refused, her `allow` given, the same write allowed and journaled with the row id. The comparison and night lines need a row too: refused, nothing asked, named in the report (P15).

**B2 (blocker) A word with one bad escape hides an encoded secret.** SD1-P6 New says "a word a round cannot decode (a lone `%`, a bad escape) -> its last decoded form stands, for `hits` and `redact` alike". Section 5 says the same. Read word-level, as a strict decoder implements it, the input `https://h/x?k=<token percent-encoded whole>&d=50%` is one word. The round fails at `50%`, the raw word matches no row, and there is no hit and no redaction. The encoded secret reaches the report. A JSON-escaped token beside a Windows path fragment (`\U`) in one word behaves the same. The edges' own direction is "a false red over a miss". Fix: each round decodes every valid triplet or escape and keeps an invalid one as written, so a bad escape never stops the rest of the word from decoding. Add K2b rows: the whole-encoded token plus a stray `%` in one word -> hit; a `\u`-escaped token beside an invalid escape -> hit. Keep "a lone `%` alone -> no hit, no crash".

**F3 (fix) A25 replay is a sibling: the widened refusal has no person's word.** SD-1 widens `evidence.py replay`'s refusal (section 1, SD1-P6). Its door is "read it from an environment variable named by `--needs-env`" (A25). That door does not fit harmless test data, which is no `stand` secret name. F-SD1-2 covers K3 only. Fix: add one passage giving A25's secret refusal the same person's-word road. Alternatively the Lead opens a node with an id and an owner. A line for somebody to pass on does not count.

**F4 (fix) The DoD witness premise does not reproduce.** The DoD expects "a case-insensitive grep of `forge/hooks/` for `unquote|unescape` gives 0". At HEAD it gives 2, both the word "unquoted" in `forge/hooks/foreign_write.py` (its docstring and its line-continuation comment). Fix: grep a call shape, for example the decode function names the package uses with an opening parenthesis. Also name the JSON-unescape call beside the percent one in the one-site witness: today the DoD counts only the percent-decoding call.

**F5 (fix) The 1 MB edge has no test.** The adversarial row "a 1 MB word of triplets -> decoded within the step's time (K5 witness)" cites K5. K5 is a scan of the tracked files, and they hold no such word. Neither K2b, K5b nor section 4 carries it. Fix: add a K2b row (a 1 MB word of triplets -> `hits` returns, no crash, its time in the hand-back), or drop the claim.

**F6 (fix) SD1-P7's Readers text misdescribes callers.** It says "every in-process caller of `hits` ... refuses an encoded secret too". `stand.py` masks, `collect.py` uses `hits` for the R21 path check and `redact` otherwise, and `ask.py` redacts: none of these refuses. Reword: "names an encoded secret as it names a raw one; the refusers (`secrets.py`, `evidence.py replay`) refuse it".

**F7 (fix) The parity row can go red on a correct build.** SD1-P4's last K2b row compares the row ids `hits` names with the ids `redact` replaces. `hits` applies `path_glob` rows and `redact` does not (OB2-P12). Given a path such as `.env.test`, `hits` names `env-file` and the parity fails. Fix: name a path no `path_glob` row matches, or compare `token_regex` and `block_regex` ids only.

## Notes

- N8: the forge gate's door is rewording or run-time assembly, with no owner-word door, as today. P13 binds the factory's gates, so this is named, not raised.
- N9: K5b fits as rows of the existing `test_scan_staged` table and `test_pre_commit_judges_git_index_file` (forge/tests/test_hooks.py), with no new world. The manifest puts SD1-P16 both in the C4-5 stream and in the Lead's OB-2 News list. Say that the Lead applies the text and the C4-5 stream builds the door string.
- N10: F-SD1-1's "how often her projects keep base64 secrets elsewhere is the owner's knowledge" has no carrier. The Lead opens a question row or records the residual as accepted with no node.
- N11: SD1-P6's residual list leaves out a secret context split over two words of an encoded text (an escaped JSON pair with a space after the colon: each word decodes alone, for both readers). Add it to the list.
- N12: L-175JGZ's `source` is `owner:W-405JGZ`, an owner word about environments added at a stop. The record is the Lead's to correct. B1's passage reuses K2's road and adds no road per answer, which keeps it in line with that word.
- N13: experiment: today's 16 rows over every tracked file, with lenient percent decoding for 3 rounds and strict JSON unescaping for 8 rounds. 11607 words were decoded, with 0 new view hits; the positive control, a percent-encoded AWS-form token built at run time, was a hit. Python `re`, not RE2: `estimate, not verified` for table R's rows, which K5 measures.

## Spot-checks

- Per-passage tests: P1, P4, P6 -> K2b in `test_secret_rows.py` (SD1-P5). P2's subcommand shape -> K5b through `secret_scan.py --staged`, which runs the built executable rather than the stand-in. P8, P10 -> K5b. P12's timeout edge -> the existing `test_run_steps_order_code_and_names` timeout case (forge/tests/test_hooks.py). P14, P16 -> SD1-P15's C4-5 row. P3, P7, P9, P11, P13, P17 are text-only.
- Callers pass `load_table`'s value unread: `pre-commit` `step_body`, `pre-push` `step_scan`, and in `test_table_real_seed_rows`; `test_table_refused` reads only the exception.
- Timeouts: `pre-commit` `body` 120 s and `pre-push` `STEP["scan"]` 300 s, as claimed.
- `hits` in part3b: 12 lines; `redact(|block_regex|` plus backticked `decode` gives 0. Control: `hits` hit.
- Base: 2d10deb is not on origin/main (origin/main d19be45c is 270 commits behind it), so "base is origin/main" is no.

## Trail

Read: the draft (whole); part3b C4-5, C4-10, C4-11; OB-2 (head, OB2-P4, P8, P12, P14, P15, P16, P20, P21, P28, F-OB2-8); `factory/RULES.md` (whole); the frame's section 1; PRINCIPLES P13, P15, P31; the secret-parser draft (whole); `forge/hooks/secret_scan.py` and `forge/hooks/git/pre-commit` (whole); `pre-push` DOORS, `step_scan`, `STEP`; `forge/tests/test_hooks.py` (FIX, `tok`, `table`, the scan, table and run_steps tests); part5 A25; part4-2 A9; C3-1 and C4-3 `permits`/`permissions` text; collector card R18; owner-words D-8, W-334, W-405JGZ; worklist L-175JGZ; `factory/data/secret-patterns.yaml` (counted).

Commands (scratchpad t-9828JGZ-1):
- `olds.py`: per-Old counts. All 15 HEAD Olds give `spec {part3b: 1}`; P3, P16 and P17 give `spec {} | ob2 1`.
- `sim.py`: all OB-2 part3b passages applied, then every SD-1 Old counted 1.
- `overlap.py`: no output. Control (sd1 kept in the glob): 15 overlaps.
- `views.py`: `words decoded 11607 new view hits 0`. Control: `True False`.
- `grep -rIn -i "unquote\|unescape" forge/hooks`: 2 lines, both in foreign_write.py.
- `grep -rIl -i` of the two door literals: pre-commit and pre-push only.
- `git diff --stat 2d10deb HEAD` over the inputs: empty.
