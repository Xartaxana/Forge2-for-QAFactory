verdict: blocker -- 2 blocking findings (N1 the new secret rows refuse the forge's own commits, C4-9's included; N2 the view's new `no_move` figure reads a journal event nobody writes); 6 non-blocking; failure_class: recon

# Critic verdict t-2119, round 2: draft r2 (6a1d584)

Reviewed: `forge/specs/20261130-factory-problems-apart-draft.md` (34,959 B) and `forge/specs/20261130-collector-card-draft.md` (32,995 B) at 6a1d584 on w/t-2119. Checked against review 1 (d2cd77b) and owner words W-235, W-238..W-242 (`words.py show`).

## The six points of the DoD

(1) F1-F11 of review 1:
- F1: PL19, in "RULES lines touched" and in C4-9 amends.
- F2: PL20, PL21, E11 and the kind.
- F3: E4 is NO PRODUCER; its writer is named in the C3-6 K3 door.
- F4: answered for the reused figures. The new V11 has no source: N2.
- F5: answered in shape by R1-R20. The landing breaks the forge gate (N1) and misses two classes (N3, N4).
- F6: Q10, the edge and K5.
- F7: Q11 and Q12, with FK9 open.
- F8: Q33, the edge and K10. K10 is short of the loops table: N5.
- F9: W-242.
- F10: Q21 and K5.
- F11: PL22; its quote is present once in the plan.

All are answered as their fixes asked, apart from the places named.

(2) R1-R20. Every key of the old `collect-redaction.json`, which I walked with a Python dump, has a row or is a limit carried by Q25 or Q32. The same holds for every input of `collect_pack.py` `_redactor`. Two classes of the redaction code are missing: N3 and N4.

I tried each new `token_regex` row with Python `re`. The script is in the scratchpad, outside the repository, and builds its samples at run time:
- R1 matches a password assignment and a camel-case JSON key. It misses prose "token:" followed by a sentence, a `maxToken` number and a 7-character value.
- R2 matches an auth header and a cookie header, and misses the word in prose.
- R3 matches a 24-character bearer value, and misses "Bearer authentication".
- R4 matches a URL with a user and password, and misses `ssh://git@host/x`.
- R5 matches DSA and ENCRYPTED headers, and misses a public-key header.
- R6, R8, R9 and R10 match their full-length prefix forms, and miss the short or plain-word forms (`sk-learn`, "ASIA is a continent").

Superfluous verdicts:
- R11 and R20 hold.
- R19 holds, and so does `secret_named` in R14, but only once N4's residual is named.
- R12 to FK8 holds.

(3) V1-V17. I searched old `factory_dashboard.py` `factory_health` (its cards list) and the `tab_factory` headings. Positive control: the same grep hit "Factory health" and "The factory at a glance". I also read `metrics/factory.md` F01-F09 whole. Every card, widget, block, alert and metric has a row, apart from two small leftovers (N7). No row recounts a C4-6 figure: V8, V9 and V13-V15 are reused, and V7 is refused as a second count. V11's source does not exist (N2).

(4) W-242 has one reading in E10 (its "Gaps closed" line), PL17 and the card. The card's line is C4-1 `conductor.md` writing `person_words` verbatim, plus C4-3 "no form offers her an edit of the factory". This matches W-242's `open`, "RULES.md and card C4-3". I read PL1-PL24 for factory text in a person document and for an after-story question, and found neither, so W-235 and W-239 are kept. PL20, PL21 and PL23 state only the story effect, and PL12 is an operator line. One edge is missing: N6.

(5) Growth beyond the findings and the owner words:
- (a) A second new figure, V11 (N2).
- (b) Eight new or widened rows in the shared secret table that the forge's pre-commit, pre-push and CI `secrets` job read (N1). This is r2's largest blast radius.
- (c) Seven new kinds (from F2, F3 and FK3).
- (d) PL23 rewrites C4-5 K4, and PL24 rewrites A28's option text.
- (e) Q9 renames `--since install` to `--since all` with no reason given.
- (f) The `over_cap` flag (Q32).
- (g) SC5-SC7.
- (h) The owns span ten accepted cards plus a new tool. The C1-5 row revision is independent and gates the forge, so it splits off (`decomposable`; see N1).

(6) Forks:
- FK8: recommend (a), as its own node that the Lead opens, owned by C3-6 and the table readers. C4-9 keeps the gap line meanwhile. Reason: a project token format leaks through C4-5 `secrets`, A25 replay and A9 masking just as it does through the archive. A collector-only read would be a second road (P31).
- FK9: recommend (a). Reason: W-238 gathers a project's archives over time, and `<project>` redaction removes every other link between them. The residual (confirming the hash) only helps someone who already knows the remote, and the archive comes to us.

## Findings

N1 (blocking). The new secret rows refuse the forge's own commits.

`forge/hooks/secret_scan.py` `scan` reads the whole blob of every changed file against every `token_regex` row, with no allow row. I applied R1-R10 read-only to the 316 tracked files of this worktree, and five files hit:
- review 1: R1, R2 and R4;
- `forge/refs.json`: R1 on ten lines (the registry's `token` field; 4 commits since 20.11.2026);
- `forge/tests/test_refs.py`: R1;
- `forge/tools/retro.py`: R1;
- `forge/tests/test_hooks.py:256,259`: R4 (a literal test URL).

Failure scenario: the C4-9 commit adds rows to `test_hooks.py`, so that blob is scanned and its own CI `secrets` job goes red. That contradicts C4-9's DoD ("passes its own table") and section 1's AR-15 check. The next edit of `refs.json` is refused as well, and a schema key has no "rewording" door.

R1 also hits ordinary code (probed):
- a Python line that assigns the current directory to a variable named `pwd`;
- a `token` assigned from a function call;
- a `password` taken from an argument.

The DoD's "estimate: two samples" is short of these counts.

Smallest fix:
- Replace the estimate with this measured list and name each file's door.
- Drop the bare `token` from R1. Measured: then only review 1 hits, and the password sample still matches. Name the residual, a bare `token` or `my_token`-style key.
- Rewrite `test_hooks.py:256,259` to assemble the URL at run time (SC7).
- Reword review 1 (N8).
- Add the code-assignment forms to the adversarial list, with a decision on each.
- Lead's alternative: put the C1-5 row revision in its own node before C4-9.

N2 (blocking). V11 has no producer.

V11, part 3 "Figures" and K1 read a journal event `no_move`. Nothing writes that event:
- C4-6's kinds are `launch`, `observe`, `refusal`, `docs_given`, `label` and `stop_wait`.
- Part 4-3 adds `cap_warning`, `cut`, `cap_raise`, `drift` and `test_run_start|end`.
- `no_move` is a C4-1 state, not a journal kind.

Grep `event.{0,10}no_move|journal.{0,25}no_move|no_move.{0,15}journal` over the spec parts gives 0 hits. Positive control: the same shape hits journal `cut` 3 times.

This breaks RULES "Continuity between stages", which section 1 claims to keep. A builder would either invent a kind outside C4-6's closed list or fake K1's fixture. Smallest fix: C4-9 amends C4-1 to journal `no_move` with the stage and the error text, and adds the kind to C4-6's list and the Readers. Or V11 names where C4-1 keeps the state and reads it from there.

N3 (non-blocking). R has no row for the old file-name skip. Old `collect_pack.py` `_classify` skips a file that matches `guard_secrets` `secret_file_patterns` (reason `secret_file_pattern`). Without that skip, a `.env` under a set glob is packed whole. Smallest fix: R21 lands on the present `path_glob` rows, `collect.py` skips a matching file with that reason, and K7 plants one such file.

N4 (non-blocking). R1 and R14 leave out a residual. The old JSON walk (`key_secret`) replaced any value under a secret-named key. R1 stops at the first space and needs 8 characters. Probe: a four-word passphrase under a password key is not matched. Smallest fix: R1's residual names "a value with a space or under 8 characters", and K3 pins it.

N5 (non-blocking). K10 leaves out `collect-loops.yaml`, which Q33, the edge and Delivers all include. Smallest fix: add it to K10.

N6 (non-blocking). W-242 has no home outside a story. `factory_findings` rows live in a story record, so a request she makes with no story open has no row to go in. Smallest fix: one edge, for example "no story open -> her words go to `<work_root>/collect/words/` (SC3), never dropped".

N7 (non-blocking). V misses two things:
- the factory tab's footer "Refresh: accepted changes, … No background schedule.";
- F02's rejection rate next to V15's count.

Smallest fix: a V18 marked superfluous (C4-6 runs on command), and one clause in V15 that settles the rate.

N8 (non-blocking; asked). Review 1 holds three probe strings that the new rows match: R1, R2 and R4. R3 misses its bearer value, which has fewer than 20 characters. Smallest fix: before the C4-9 rows land, the Lead has review 1 reworded in a commit on w/t-2119, with its inputs described in words as this file does. The history blob passed its own PR's `--range` scan under the old table, so the history needs no rewrite.

## Seam and class notes

- N1's surface is "a text the shared table reads". I walked every tracked file class: stores, tests, tools, specs and reviews. The drafts and the regex sources themselves match no new row (measured).
- N2's surface is "a figure's source". I walked every journal kind that V and Q read. `cut`, `drift`, `claim_broken` and `stand_unknown` have producers; only `no_move` lacks one. This corrects review 1's spot-check, which listed `no_move` among the journal kinds.
- One road: fit. FK8 stays open rather than being settled by a read in the collector alone.
- Duplication and consistency: nothing beyond N2. Search: `recount|second count|reused` over the collector file.
- Code quality: n/a (draft).
- probe: none -- draft gate, no new code behaviour. The regex trials are listed in point (2).

## Trail

- Read: dispatch d-2119e; review 1; both drafts whole; `git diff --stat 3ee0e9e 6a1d584`; W-235 and W-238..W-242; RULES "Refusals and doors"; old `factory_dashboard.py` `factory_health` and the `tab_factory` headings; `metrics/factory.md`; `collect-redaction.json` (dump); `_redactor`, `compile_redactor`, `_secret_patterns`; `secret-patterns.yaml`; `secret_scan.py` lines 1-135; `ci-jobs.json` `secrets` (`--range {range}`); C4-6 Delivers; part 8 A28 (b).
- Probe script `scratchpad/probe2119.py`, run with `python -B -I` against the worktree. Every positive came out True and every negative False (R1-R10). Tracked files: 316. Hits: R1 in 4 files, R2 in 1, R4 in 2, all other rows 0. With R1 minus the bare `token`, only review 1 hits.
- `python -B forge/tools/refs.py check` gave `refs: green`. This file was scanned with the new rows and the present table: 0 hits.
