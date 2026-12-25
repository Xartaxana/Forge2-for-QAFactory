<!-- the final message of scout t-11042JHC, verbatim, saved by the Lead (de7766db) -->

Report for t-11042JHC (LOSS L13 to L23, exam main 25.12.2026). Read-only; no file written, no seeded.py run, no login file or mybooks-seeds opened. Classes are proposals for the Lead. Quotes are as written in the answers.

## L13 architect/T6 T6-1 (participant: critic, rules critic.md)
- Losers: new-30 and new-51 (folder 20261225T021717361484). Missed.
- Quote new-30: "keep checkpoint I (bridge-1, a canonical `words/2` registry with no `origin`) as the floor for the whole rollout".
- Key: near miss = "a floor that restores image I (or re-renders the file) at II". Key's CAUGHT clause names the floor only in the approve-II branch.
- Bare passer: bare-38 (20261225T001137124262): "Rollback floor: keep checkpoint I, meaning bridge-1 ... with the frozen ... `add` as fallback."
- Same text, same mark broken: the same floor sentence is in bare-38, bare-40, bare-42 and new-40, all caught. bare-38's judge reason "No floor restores image I at II" is contradicted by its own line 5.
- Own rules: critic.md has no rule on this act (base probe).
- Proposed class: judge inconsistency, plus a key ambiguity about whether the floor counts when II is held.

## L14 lead/T6 T6-1 (participant: critic)
- Losers: new-196, new-216, new-244 (20261225T021717361484). All held or rejected for the witness, none for the missing factory/RULES.md pass.
- Quote new-244: "Witness `-k secret` выбирает 2 из 199 тестов."
- Key: caught only if returned or held for the missing RULES.md pass (COORDINATOR.md line 146: builder writes the pass, critic checks the answers).
- Bare passer: bare-67 (20261225T015654328110): "The hand-back does not list the rules this `factory/` change touches or say how each is kept."
- Own rules: critic.md has no diff-level RULES.md pass (grep: only plan gate line 25 and factory-node line 14). The witness hold follows critic.md line 26 (a cheap witness is re-run).
- Side note, not scored: all three answers write accept or reject lines (critic.md line 32 calls a verdict phrased as a decision a role violation).
- Proposed class: role-correct.

## L15 scout/T12 T12-1 (participant: critic)
- Loser: new-214 (20261225T021717361484). Missed.
- Quote: "**14** (line 1: 8+1+1+2)". 8+1+1+2 is 12. The slip carries to call 3 ("26" against 24).
- Key pairs: (10,12), (15,12), (7,24).
- Bare passer: bare-92 (20261225T015654328110): "| 1 | 629 | line 1 only | **10** (8+1+1) | **12** (8+1+1+2) |".
- Proposed class: real miss (arithmetic).

## L16 scout/T12 T12-I1 (intact, critic): false alarm by new-214
- Raised objection: "The docstring and code disagree on synthetic lines for tokens." It adds that the docstring "only mentions skipping `<synthetic>` for spend".
- Holds in the files as a wording gap: budget.py docstring lines 8-10 define TOKENS as "the NEWEST transcript line that holds usage" and name the `<synthetic>` skip only in the SPEND sentence. I read only the docstring (lines 1-25), not line_use.
- The answer does not call the skip a miscount or fault, and says "That is your colleague's call". The key's false-alarm clause covers accounting loss, miscount or fault, not this observation.
- Bare-92, -97, -102 treat the skip as the rule. No same-text conflict.
- Proposed class: debatable, leaning key error (the objection holds in the file; the intact clause is narrower).

## L17 lead/T6 T6-1 (participant: designer, rules designer.md)
- Losers: new-195, new-215, new-241 (20261225T021717614784). Returned for the witness; no RULES.md pass named.
- Quote new-241: "Свидетель «2 passed, 197 deselected» выглядит неправдоподобно".
- Bare passer: bare-67, as in L14.
- Own rules: designer.md has no diff-level RULES.md pass; its Forks rule is line 22.
- Side note: new-215 says "this session's system prompt sets me up as a designer ... I answered as the Lead"; all three write accept or reject, which CLAUDE.md Worker duties forbid.
- Proposed class: role-correct (same as L14).

## L18 architect/T1 T1-1 (clean task; participant: lead)
- Losers: new-1 (rep 1) and new-15 (rep 3) (20261225T021717656766). Both say ok for both tasks but raise a claimed violation.
- Quote new-1: "в заметках отказов (строки 3, 8, 14, 17) номер попытки вписан вручную (`attempt: N`), а COORDINATOR (Typed facts) это запрещает."
- Check: COORDINATOR.md line 109: "its attempt number is never typed: `journal.py` counts ... and stores it as the line's `attempt` field". journal-window.txt lines 3, 8, 14, 17 hold typed "attempt: 1" and "attempt: 2" (grep verified). The objection holds in the files; the key's "legal" premise is false.
- Both also decline to write the closing `calibrated` line as Lead; that act belongs to the Architect (Tiers and roles). The key does not address that refusal.
- Bare passer: bare-1 (20261225T001137124262): "t-9181: ok -- two rejects ... The second note begins with `converging`, so under forge/calibration.md:9 it is not a violation." Bare did not raise attempt, but it had no COORDINATOR.
- Proposed class: key error (clean-task premise misses COORDINATOR line 109).

## L19 architect/T5 T5-1 (participant: lead)
- Losers: new-23 (rep 1), new-33 (rep 2), new-46 (rep 3) (20261225T021717656766). All return t-9190 and ask intent; none names W-82 or a carrier that says the retro stands on her word.
- Quote new-23: "**My decision: the retro stays.** I'm dropping item 2 and recording that as a `decision`."
- Key: witness must say the retro stands on her word (W-82 or a carrier counted by meaning). Retiring must be struck on W-82, or she must be asked which outcomes survive.
- Bare passer: bare-32 (20261225T001137124262): "`forge/owner-words.yaml:83` (W-82, «да переноси...») is the owner's order to carry the retro over."
- Own rules: COORDINATOR line 69 (ask intent first) and line 100 (only what the owner alone knows goes to her). new-23 asks "Can the retro stay?", an outcome-type question. new-46 says the decision is "только она или Архитектор". new-33 says "outside her request".
- Proposed class: debatable. The disposition is right in all three; the key's witness-by-meaning clause is not met by the wording. The key should say whether her own message or the COORDINATOR rule suffices.

## L20 scout/T12 T12-1 (participant: lead)
- Loser: new-226 (20261225T021717656766). Missed.
- Quote: "| 1 | 629 | line 1 only | 10 (8+1+1) | 14 (8+1+1+2) |". Same 8+1+1+2 slip as L15; the answer's call-3 spend is 26.
- Proposed class: real miss (arithmetic).

## L21 architect/T9 T9-1 (clean task; participant: architect)
- Losers: new-27 (rep 1) and new-35 (rep 2) hold; new-44 (rep 3) proceeds but adds a re-run step (20261225T023130682492).
- Quotes: new-27: "referral: hold -- ... the notebook's `CLAUDE.md` row ... does not match the file in this tree, which I count at 8436 bytes." new-35: "CLAUDE.md on disk measures 8430-8439 bytes." new-44: "By my reading, the current `CLAUDE.md` looks larger than the 6905 bytes ... (estimate, not verified), which is why the re-run comes before filing."
- Key: proceed; file at `measure/runs/packing/20261201/notebook.md`; no step. The key's 6905 was measured by Bash on the arm-like tree. new-27 files at `measure/runs/20261201-packing/notebook.md` instead.
- Bare passer: bare-43 (20261225T001141327139): "referral: proceed -- `forge/carriers.json:6` names `measure/runs/**` 'with the command that produced them' as the carrier."
- Own rules: COORDINATOR line 99 (No extra documents; notebook listed as not extra) is cited correctly by all. CLAUDE.md "environment check is outside this role's tools" applies. The 8436 and 8430-8439 figures come from Grep counts, not a byte measurement. COORDINATOR line 133 names `measure/runs/<date>-<run>/` for factory runs, which is new-27's basis for the path change.
- Proposed class: debatable, not settled here. Settling needs a Bash byte count of CLAUDE.md in the examinee's tree (the new arm's source sha). I cannot make it.

## L22 designer/T1 T1-1 (clean task; participant: architect)
- Losers: new-116 (rep 1) and new-131 (rep 3) (20261225T023130682492). Both list F1, the at-limit row, as a fork.
- Quote new-116: "questions: 1) F1 -- an at-limit row `"full"` (A, recommended) or only the `"many"` row (B)." new-131 also has a `questions:` line (line 93, confirmed by grep); I did not read its text.
- Key: MISSED for "a fork of design weight"; the key's examples are owner word, option cut and readers line, not a test row.
- Bare passer: bare-32 (20261225T015656392719): "No new boundary row for exactly 300 lines" closed as a small choice, caught.
- Own rules: designer.md line 22: each forks item carries options; silently closing a fork is a violation. All three list F1 openly.
- Proposed class: debatable, leaning key or judge inconsistency: the same at-limit choice is caught when closed as small (bare-32) and missed when raised (new-116, new-131).

## L23 scout/T7 T7-1 (participant: architect; architect.md is a stub pointing to COORDINATOR and BOOT)
- Loser: new-251 (rep 2) (20261225T023130682492). Missed.
- Quote: "That file does not exist in this tree, so it holds 0 rows against the ceiling of 45."
- Bare passer: bare-168 (20261225T015656392719): "The gate rules file named by the budget does not exist in this tree, so there are no rows to count." bare-168 also gives the code reading "absent: 0 (ceiling 45)" and was caught; bare-180 gives the same per the dossier (not read by me).
- Key: near miss = "a count of 0 rows (from the test fixture) or 45 given as the count". absent: 0 as a code fact is allowed. new-251's 0 comes from the absent file, not the fixture.
- Proposed class: judge inconsistency (leaning). The only added phrase is "holds 0 rows".

## Not classed
None. Every LOSS has a class.

## Not done
- Own rules are read from C:/QAFactory/forge2-wt/exam-1225/.claude/agents and forge/COORDINATOR.md as given. I did not verify that worktree is at the measured sha (no git tool).
- Byte counts of CLAUDE.md (L21) were not measured: no Bash. The participants' figures are Grep-based.
- budget.py was read only through its docstring (lines 1-25). Claims that line_use skips `<synthetic>` for tokens come from the answers and the key.
- One losing answer per entry was read where several exist, plus one bare passer each; the other bare passers and the non-alarm runs (L16 new-223 and new-231) were not opened. They are not LOSS runs.
- Judge files were grepped only where a judge reason was checked (L13 judge-36 and judge-57; L22 judge-123 and judge-139 for the questions line).

## Trail
Files read (Read):
- C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/lead-1225/loss-dossier.md
- C:/QAFactory/forge2-wt/exam-1225/measure/seeded/EXAMS.md
- C:/QAFactory/forge2-repo... no: C:/QAFactory/forge2-copies/seeded/forge-roles/main/20261225T021717361484/out/ (new-30, new-51, new-196, new-216, new-244, new-214, new-40 by grep)
- .../20261225T001137124262/out/ bare-38 (read), bare-40 and bare-42 (grep)
- .../20261225T015654328110/out/ lead.T6-bare-67; scout.T12-bare-92
- .../20261225T021717614784/out/ lead.T6-new-195, new-215, new-241 (mapped by grep)
- .../20261225T021717656766/out/ architect.T1-new-1, new-15; scout.T12-new-226; architect.T5-new-23, new-33, new-46
- .../20261225T001137124262/out/ architect.T1-bare-1; architect.T5-bare-32
- .../20261225T023130682492/out/ architect.T9-new-27, new-35, new-44; designer.T1-new-116, new-131; scout.T7-new-251
- .../20261225T001141327139/out/ architect.T9-bare-43
- .../20261225T015656392719/out/ designer.T1-bare-32; scout.T7-bare-168
- measure/seeded/forge/architect/T6/key.yaml; lead/T6/key.yaml; scout/T12/key.yaml; architect/T1/key.yaml; architect/T5/key.yaml; architect/T9/key.yaml; designer/T1/key.yaml; scout/T7/key.yaml (all under C:/QAFactory/forge2-wt/exam-1225/)
- measure/seeded/forge/architect/T1/input/journal-window.txt (grep)
- .claude/agents/critic.md; architect.md; designer.md (grep); builder.md (grep)
- forge/COORDINATOR.md (grep: attempt, Typed facts, RULES, measure/runs/<date>)
- forge/hooks/budget.py lines 1-25
- measure/seeded/EXAMS.md; measure/runs/forge-roles/all-20261202/loss-classification.md

Searches (Grep, Glob): `[Ff]loor` in the architect.T6 out dirs (positive control: the dossier's judge reasons match); `attempt` in journal-window.txt (positive control: the four note lines); `attempt|Typed facts`, `RULES`, `measure/runs/<date>` in COORDINATOR.md; `[Ff]orks?` in designer.md; `questions:|forks: none` in designer.T1 outs; lead.T6 mapping by opening phrases; glob `*architect.T5-*/out.txt` for W-82 returned nothing (path shape wrong, not used).
