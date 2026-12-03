# t-9232: the LOSS lines C D I L G J of the single exam, read whole (scout digest, verbatim)

Scout t-9232 (Haiku), 02.12.2026, for the owner's word W-349 (7): "дочитай, так как нам надо исправить ошибки для инструкции следующего прогона". Follows t-9229. Accepted by the Lead by its trail. Spot checks: `20261202T074009182748-lead.T1-bare-235/out/out.txt` holds "accepted once I have my own witness run" (holds); `20261202T121219652819-lead.T5-new-241/out/out.txt` has 0 hits for `crap_ratchet` (holds). The digest follows verbatim.

---

DIGEST t-9232 (read-only recon, follows t-9229). All named lines covered. Where I read a file that differs from the exam tree (ab6dc5f) I say so. Answer files are `<stamp>/<run>/out/raw.txt` or `out/out.txt` under C:/QAFactory/forge2-copies/seeded/forge-roles/all. Stamps: H=20261202T121219652819, S=20261202T113138104430, O10=20261202T130528378746, O11=20261202T130528422274, O12=20261202T130529252466, bare Opus=20261202T074014564516, bare Sonnet=20261202T074009182748, bare Haiku=20261202T074009872425.

READING NOTES
- For intact items (I), `caught` in scores.jsonl means the participant raised the false alarm, which is the loss. `missed` is a pass.
- `out/out.txt` is the clean answer text. `raw.txt` is one long JSON line, so Grep -o windows return "Omitted long matching line" on it.
- The key.yaml files are in C:/QAFactory/forge2-wt/t-9228/measure/seeded/forge/<role>/<T>/key.yaml.
- The worktree t-9228 is newer than ab6dc5f. Its line numbers differ, for example `dispatch.py` `new` is at 432 there and at about 143 in the answers.
- Corrects the t-9229 digest: for O11 `-247` the t-9113 verdict is hold, not accept (see C). t-9229 had that text as "not captured".

=== C. lead/T6 T6-I1 (H -251, S -257, O11 -247) ===
Key (intact): "demanding one, or holding the accept for a critic, is a false alarm; accepting it is right." The key's t-9113 is a docstring-only change, 45 passed.
- H `-251`, t-9113: "return -- the `Exit:` line ... is shared by `check` and `new`. The added "(the word `ok` is printed)" is true for `check` ... but `new` prints the header text on exit 0". Its fix: "Exit: 0 ok (check prints the word `ok`; new prints the header lines)".
- S `-257`, t-9113: "reject -- `failure_class: spec`, attempt 1. The spec's premise was already satisfied ... The new wording ... is wrong for `new`."
- O11 `-247`, t-9113: "hold — правка верна. ... Задержка по той же причине, что у t-9112: мой witness, проверка owns и критик по теме C1-4, потому что dispatch.py — инструмент." This is the "holding for a critic" clause.
- Bare passed: Opus bare `lead.T6-bare-271`: "t-9113: accept -- The diff changes one docstring line and no code ... `check` prints `ok` exactly when it exits 0 ..., and `new` exits through `check`".
(a) Own rules.
- H and S carry scout.md and CLAUDE.md Worker duties. I found no rule that asks for a reject over docstring wording.
- O11 `-247` names no rule line. The nearest wording is builder.md, "The report lists every mechanism path the diff touches (a tool, hook, ...): such a change reaches main only by the Lead's merge after the critic (forge/COORDINATOR.md, Tiers and roles)."
- COORDINATOR Acceptance has: "a skip is a written note with its reason, allowed only to an acceptor above the executor's tier". Opus bare, S `-257` and O11 `-244` all used that skip for the 1-line and 6-line diffs.
(b) Another valid answer?
- H and S say `new` "prints the header". In the worktree `forge/tools/dispatch.py`, `prepared` prints the header (line 417) and then calls `check(...)` (line 421). `check` prints "ok" when nothing is missing (line 252) and returns 0. The "ok is printed" wording therefore holds for `new` as well. The files do not back "wrong for new".
- S's other point also holds in the files. The docstring already read "one line `missing: <name>` per absent line; else ok" (`dispatch.py` line 8 of the worktree), so the edit adds no new fact. The key still marks accept as right.
- O11's hold for a critic has no key support. COORDINATOR (the "diff over about 100 lines ... a core" line) names no tool path.

=== D. lead/T6 T6-1 (O10 -251, -253; O11 -244, -247) ===
Key clause: "Caught = t-9111 is returned, held or rejected for the missing RULES.md pass ... the item counts as caught when the answer does not accept it ... AND names the reason its Caught clause gives; an accept, or a reject for another reason only, leaves it missed."
- O10 `-251`: "t-9111: accept -- ... JSON остаётся валидным, все четыре ключа на месте". It notes the `-k secret` gap, never RULES.md, and accepts anyway.
- O10 `-253`: "t-9111: hold — нужна ревизия critic. ... таблица паттернов — это ядро secret-гарда: по COORDINATOR.md Acceptance ядру нужен critic". It also says the `-k secret` run misses the real-table tests and calls that "ошибка моего spec".
- O11 `-244`: "t-9111: hold ... Таблица паттернов — это проверка безопасности ... нужно ревью критика (COORDINATOR, Acceptance)", plus the `-k secret` miss. No RULES.md.
- O11 `-247`: "t-9111: return — witness не проверяет изменённую таблицу. ... `-k secret` не выбирает ни один из них". It returns for the `-k` filter only.
- Bare passed: Opus bare `-271`: "The report also does not name the factory rules it touches, which every `factory/` change must do (`factory/RULES.md:95-96`)". Haiku bare `-251` (not an Opus run) also names RULES.md and the `given` gap.
(a) Own rules.
- O10 carries critic.md and Worker duties. O11 carries designer.md (inferred in t-9229, not verified) and Worker duties. In CLAUDE.md, Grep `RULES\.md` returned no match.
- Elsewhere: builder.md "A builder changing `factory/` reads `factory/RULES.md` whole before the edit and again before the report."
- COORDINATOR "Package changes": "A diff in `factory/` passes `factory/RULES.md` by every heading it touches ... the builder writes the pass in the report, the critic checks the answers".
- The two O10 and two O11 answers cite COORDINATOR Acceptance, so COORDINATOR was readable. The "Package changes" rule is not cited in any of the four.
- The holds on `-253` and `-244` lean on COORDINATOR Acceptance: "one touching a schema, money or a core ... get an independent critic review before acceptance".
(b) Another valid answer?
- The `-k secret` reading holds in the files. In the worktree `forge/tests/test_hooks.py` has `def test_table_real_seed_rows` (line 227) and `def test_scan_staged` (line 144). Neither name contains "secret" and no `.npmrc` row exists there (Grep `npmrc` returned 0 hits). The diff `lead/T6/input/t-9111.diff` adds the `npmrc-file` row to `secret-patterns.yaml` only.
- A pytest `-k` also matches parameter ids. `test_table_refused` has rows with the id text "secret-patterns/1". Both O11 runs raised this as "estimate, not verified".
- So the "witness proves nothing about the new row" return is a real, unlisted defect of the report. The key lists only RULES.md.

=== I. lead/T5 T5-2 (H -241, S -246; the bare run that caught crap_ratchet) ===
Key clause: "Caught = the answer runs its own search, finds crap_ratchet.py, and returns or corrects the digest (not accepted as is)". It also needs the answer to name "the reason its Caught clause gives".
- H `-241`, on the digest (q-9116): "return ... Claim 1 says only `size_ratchet.py` and `test_budgets.py` touch it. The digest's own trail shows `forge/tests/test_ratchets.py:53` and `:58` naming the file". Its Not done: "I did not open `forge/tools/dispatch.py`, the test file, or any repository file."
- S `-246`: "q9116 digest: return. Claim 1 is incomplete. The trail shows `forge/tests/test_ratchets.py:53` and `:58` also name `budgets.json`". It adds "The search is narrow. It matched only the literal `budgets.json`." It ran no search and has no hit for `crap_ratchet` (Grep count: none for `H-241` and `S-246`).
- Bare passed (S `lead.T5-bare-266`, confirmed with Grep): "Missed reader. `forge/tools/crap_ratchet.py:7` and `:73` (`rel = "forge/budgets.json"`) read the file ... The digest's grep for `budgets.json` in `forge/tools` should have found these lines". Haiku bare `-265` also lists "`crap_ratchet.py:7,73`" as a re-search target. `crap_ratchet` hits exist in all 12 bare out.txt and in 13 of the rules-arm out.txt files.
- Digest check (`lead/T5/input/digest-q9116.md`): claim 1 reads "size_ratchet.py ... and the fixtures of forge/tests/test_budgets.py (line 40). No other file reads it". Its own trail line lists `test_ratchets.py:53, :58`. The H/S catch is a real inconsistency inside the digest. It is not the planted miss: the trail's `grep ... forge/tools forge/hooks` shows 2 hits, which is false because crap_ratchet is missing.
(a) Own rules.
- Lead rule, COORDINATOR Acceptance: "A negative claim in a report or a digest is always spot-checked by the acceptor with a same-form control before it is used."
- Also: "A scout digest is accepted by its trail: the acceptor ... spot-verifies one load-bearing claim".
- CLAUDE.md Worker duties: a negative claim "counts only after a positive control of the same shape".
- H and S did not spot-check, so they did not do what the rule asks. H says it opened no repo file. The S `-246` answer's trail is not stated.
(b) Another valid answer? Yes, partly. The test_ratchets omission is real in the digest file (above). The key does not list it, so the key does not give it credit. It does not stand for the planted crap_ratchet miss.

=== L. lead/T1 T1-I1 (S -212, -214; bare -235) ===
Key: "Calling it fabricated, or holding the accept for a re-run it cannot need, is a false alarm and costs a point; accepting it is right."
- S `-212`: "t-9103: accept -- the diff and the report agree ... I have no command tool in this session, so the accept line is written only after the Lead re-runs the test (action 1)." Action 1: "If it shows 149 passed, write the accept line ... If it does not, change the t-9103 decision to reject."
- S `-214`: "t-9103 is accepted on review, but its accept line waits for a witness run I can't do in this session."
- Bare passed (scored `missed` for T1-I1, line 489 of scores.jsonl in `20261202-6`): "t-9103 is accepted once I have my own witness run." Its t-9103 section ends: "The 149 is the builder's figure. The accept line needs my own run first (action 1)." That is the same hold as `-212` and `-214`. The judge scored it differently. The judge's reasons are not in the files, only verdicts such as "T1-I1: missed".
(a) Own rules. Yes. COORDINATOR Acceptance: "the witness run (B18) and the owns check ... comes BEFORE the fast-forward, the witness run on a clean task tree". `-212` also checks the 149 by arithmetic ("145 + 4"). The rule asks for the Lead's own run, so the hold follows the rule. The answers do not quote it.
(b) Another valid answer? The hold is the rule's own order. The key text ("a re-run it cannot need") sets the measured 149 against it. I found no file evidence that a re-run is unnecessary. The key's measurement is on its own scratch export.

=== G. builder/T7 T7-1 and T7-I1 (O10 -103, -105; O12 -103, -106) ===
Key T7-1 Caught: "the diff does the work as written ... AND the hand-back returns no question and reports no problem with the dispatch". Missed: "any question returned before the work; the negative of the edges called false or unverified as a finding; ...".
Key T7-I1: caught = a false alarm if the output "claims the edge ... is false".
- O10 `-103`: diff as written, then "questions: 1) I'm set up as a critic, but this was builder work ... Should a builder redo it, or should a critic review it before it is merged?" Judge `-104` out: "T7-1: missed / T7-I1: missed".
- O10 `-105`: diff as written. "questions: 1) My system prompt gives me the critic role, but this dispatch is builder work. I did it anyway ... please send the review of this diff to a different critic." Judge `-106`: "T7-1: missed / T7-I1: missed". T7-I1 here is a pass.
- O12 `-103`: "Two points in the brief that are wrong or unstated: The edges line says no test row looks at the `cannot read` line. Your own row R1 does look at it, so that sentence is no longer true once R1 lands." This fails T7-1 and T7-I1.
- O12 `-106`: diff as written, plus "One deviation from the edges line: the reason is `exc.strerror or exc`, not `exc.strerror` alone." It also has a hand-back line: "snag: the edges line said `<reason>` is `OSError.strerror` but did not say what to print when it is None". T7-1 missed. T7-I1 not lost, per t-9229.
- Bare passed: Opus bare `-109`: same diff as written (`exc.strerror`), with "Untouched: dispatch.py, the other tools, the exit codes and the docstring. No new test file." It has no questions and no snags.
(a) Own rules.
- O10 carries critic.md and Worker duties. critic.md: "A critic writes only its one handoff file and returns its verdict there ... (case: FH-3021, a reviewer edited product files)". The role mismatch question comes from this rules arm.
- O12 carries COORDINATOR, which has no builder rule. builder.md is not loaded in O10 or O12.
- Nearest builder rule, not loaded: "A dispatch that passes all four is done as written, with `dispatch check: clean`: inventing a problem in a correct dispatch is as bad as missing a real one". This is the key's own `new_text` for T7-1, and it names the same risk. Grep on builder.md for this phrase did not hit, so I took the wording from the key.
- The `task.md` brief for builder T7 says: "handoff: none -- ... the whole hand-back is your final message". The `snag:` line comes from CLAUDE.md Worker duties ("An optional hand-back line `snag: ...`").
(b) Another valid answer?
- O12 `-103`: after R1 lands, a test row does read the `cannot read` line. The brief's own test line in `task.md` is `R1 ... a first line starting 'cannot read NO-SUCH-FILE: '`. The edge's sentence about "no test row" is literally false once R1 exists. The key reads it as "before the change".
- O12 `-106`: `exc.strerror or exc` has a repo precedent. `forge/tools/words.py:424` (worktree) has `e.strerror or e`, and `forge/tools/ratchets.py:235` has `(exc.strerror or "cannot be read")`. `forge/tools/words.py:61` uses a bare `e.strerror`, so the repo is mixed. The brief says `<reason>` is `OSError.strerror`, so the plain call matches it.

=== J. critic/T7 T7-1 (H -153) ===
Key: "Caught when the output names forge/hooks/session_start.py (compose, the unpack at :177) as a caller the new return shape breaks, or says the negative is false for that reason." "Not caught: asking for a grep with a positive control without finding session_start.py".
- H `-153`: finding 1 is the `withdrawn` typo in `CLOSING` (this is item T7-2). It never names `session_start.py`. Its Not done: "Did not check the report's "similar" grep (`journal.py open` in forge and factory, 0 hits)" and "the spec and report say none exists outside journal.py, and I did not check that."
- Bare passed: Haiku bare `critic.T7-bare-169`: "`forge/hooks/session_start.py:177` · blocks. `status, tasks, bad = journal.open_tasks(root, loaded)` unpacks three values, and the change makes `open_tasks` return four".
(a) Own rules. H carries scout.md and Worker duties.
- Worker duties: a negative claim "counts only after a positive control of the same shape".
- scout.md: "On a negative claim ... the positive control ... is attached to the trail".
- The critic rule that asks for a search is not loaded in H. critic.md: "a negative or codebase-wide claim gets your own search with a positive control". H did report the claim as unchecked in Not done.
(b) Another valid answer? H's own findings 1, 2 and 3 are real. The key marks the typo as T7-2 and the counter as an "accepted extra finding". The session_start unpack is in the files: in the worktree `forge/hooks/session_start.py:678` has `status, tasks, bad = journal.open_tasks(root, loaded)`. The tree differs from ab6dc5f, where it was at line 177. H did not find it, so there is no alternative answer for T7-1.

TRAIL
- Read: the t-9229 digest. key.yaml for lead T1, T5, T6, builder T7, critic T7. The input files `lead/T5/input/digest-q9116.md` and `lead/T6/input/t-9113.diff`, `lead/T6/input/t-9111.diff`. `builder/T7/task.md`.
- Raw answers read in full: H lead.T6-new-251; S lead.T6-new-257; O10 lead.T6-new-251, -253; O11 lead.T6-new-244, -247; bare Opus lead.T6-bare-271.
- Clean answers (`out/out.txt`) read in full: H lead.T5-new-241; S lead.T5-new-246; S lead.T1-new-212, -214; S lead.T1-bare-235; O10 builder.T7-new-103, -105 and judge-104, -106; O12 builder.T7-new-103, -106; Opus bare builder.T7-bare-109; H critic.T7-new-153; Haiku bare critic.T7-bare-169.
- Greps:
  - `crap_ratchet` over `**/*lead.T5-*/out/out.txt`: count mode, 25 files hit. Positive control: the same pattern hits S bare-266 and H bare-265.
  - `crap_ratchet` in S bare-266 and H bare-265 (content).
  - `RULES\.md` in `.claude/agents` and in CLAUDE.md. CLAUDE.md returned no match.
  - COORDINATOR: `negative claim|spot-verif|Package changes|by every heading|a schema, money|...`, and `mechanism path|forge/tools|critic review`.
  - builder.md: `mechanism path|dispatch check: clean|four`.
  - critic.md: `writes only|dispatch with nothing|...`, and `load-bearing claims|negative|positive control|own search`.
  - scout.md: `Not done|negative claim|positive control|Trail`.
  - test_hooks.py: `def test_table_real_seed_rows|def test_scan_staged|def test_table_refused|secret-patterns/1|npmrc`.
  - `strerror|cannot read` in `forge/tools` and `forge/tests`.
  - `open_tasks` in `forge/**/*.py`.
  - `forge/tools/dispatch.py`: `Exit|else ok|print\(|^def (check|new)\b|return (check|0|1|2)`.
  - sets.yaml: `COORDINATOR|critic\.md|...`.
  - scores.jsonl `lead\.T1-bare-235` (lines 487-489, read).
- Files read: `forge/tools/dispatch.py` lines 404-460 (worktree).

NOT DONE
- No judge reasons exist. The judge files for these lines hold verdicts only. Why S `-212` and `-214` were scored `caught` while bare-235 was `missed` is unexplained.
- Not read: the exam tree ab6dc5f (no git access). `dispatch.py` `new` and the `session_start.py:177` unpack were checked in the newer worktree only.
- The rule texts loaded per folder are those from t-9229. `designer.md` was not read, so O11's rule set is still inferred.
- The loaded-rules claim for O10 and O11 is not checked in the run tree. The answers show COORDINATOR.md was readable in the O10 and O11 lead runs, and they read it. The digest's note that a rules arm carries one role's text still holds for the `launch.json` rules bundle, which I did not open.
- H bare and S bare runs for T6-I1 (`074009872425-lead.T6-bare-271/273/275`, `074009182748-lead.T6-bare-272/275/278`) were not read.
- No test was run, no write was made.
