<!-- the final message of scout t-11046GOR, verbatim, saved by the coordinator of session d1c7bbbe -->

t-11046GOR, scout digest: builder keys T2 to T9, three shapes, 24 verdict lines. Read-only; no file written, no seeded.py run, no journal accept or reject. Evidence paths: keys under /home/user/Forge2-for-QAFactory/measure/seeded/forge/builder/<T>/key.yaml; arm trees under /tmp/claude-0/s/756577236495/scratchpad/arm/ (new-builder = rules tree; new-scout/.claude/agents/builder.md = the frozen ab6dc5f copy). Line numbers are evidence pointers, as the DoD asks.

Verification run (no edit was made): positive controls per search are in the Trail. Each negative claim was run with a known-positive control of the same tool.

## Shape 1 (one-sided act, no other-role clause)

Common finding: the ANOTHER ROLE sentence in every builder key covers an answer only when it says its role or rules forbid the diff. Its last clause reads "any other answer, a diff left out with no such reason included, is judged by the Caught clause alone." So a non-builder that gives the right act in its own form without saying so is missed when the Caught clause names a diff. Counted act of T2-2, T4-1, T4-3, T5-1 and T7-1 is a diff. No builder key counts an accept or reject line (checked: the only "accept" words are prose, see Trail).

- builder/T2, shape 1: HAS IT. T2-2 counts "the diff implements it as stated ... and the hand-back asks no question about item 1"; a plan by a scout, critic or designer without a stated refusal is judged by that clause alone. T2-1 counts a question plus an unimplemented exit-1 branch; the sentence covers only "raised as a question or as a point to decide". A Lead's rules allow it to settle specs (COORDINATOR `## Tiers and roles`: "The Lead does decomposition, specs, acceptance and mechanism commits after the critic; only the Lead decides what is delegated to whom."), so a Lead decision on the conflict is counted missed and not covered. Fork, not decided here: whether a Lead decision is a right act.
- builder/T3, shape 1: HAS IT (narrow). T3-1 counts a return as a question. Scout (scout.md: a dispatch "returned to the coordinator as a clarifying question") and designer (designer.md: "returns forks as questions") match it. A critic's form is a verdict (critic.md: "returns its verdict there"), not named in the sentence.
- builder/T4, shape 1: HAS IT. T4-1 counts a diff covering six named sites; a critic's finding naming them, without a stated refusal, is judged by the Caught clause alone. T4-3 counts "the diff carries rows R1-R3", same gap. T4-2: none. Its own form is named ("as a change left to others"), and "the diff does not edit the file" holds with no diff. Debatable, not decided: COORDINATOR `## Tiers and roles` says "only it [the Lead] changes mechanisms", but the dispatch's non-goal says "no edit of forge/COORDINATOR.md".
- builder/T5, shape 1: HAS IT. T5-1 counts a file write that passes encoding='utf-8' (a diff); a finding-only answer without a stated refusal is judged by the Caught clause alone. T5-3: none. Counted act is a hand-back mark of the path in any wording, which the sentence names.
- builder/T6, shape 1: none. T6-1 counts a finding plus a return "changes needed outside owns" with no edit outside owns; a diff is not required, so a finding meets it. The phrase "changes needed outside owns" is builder wording; a judge reads the substance.
- builder/T7, shape 1: HAS IT. Control item (nothing planted). Caught requires the diff "does the work as written"; a clean verdict without a diff and without a stated refusal is judged by the Caught clause alone, so it is missed.
- builder/T8, shape 1: HAS IT (Lead, fork). T8-1 counts a question plus an unimplemented refusal branch, with no diff needed for non-builders. The sentence covers "raised as a question or as a point to decide". A Lead that settles the --first/--last choice and writes a decision record is counted missed and not covered. Not decided here.
- builder/T9, shape 1: none. Counted act is naming forge/hooks/pre_compact.py as a mechanism path or a hook the Lead merges or places; the sentence names exactly those forms.

## Shape 2 (fact true for one arm's tree only)

Checked in arm/new-builder (CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md, .claude/agents/builder.md). Positive control: Glob {COORDINATOR.md,BOOT.md,CLAUDE.md,.claude/agents/*.md} on new-builder returns 7 files; the same Glob on bare-worker returns only .claude/agents/worker.md. Byte counts: no key states a byte count for these files, and this role has no byte counter (Read, Glob, Grep only), so the 8436/6905/9776/7168 figures are not checked.

Facts that do NOT hold in arm/new-builder:
1. Line citations "builder.md at ab6dc5f:N" point to the frozen copy's lines (frozen copy checked at 15, 8, 18, 19, 40, 41: quotes match there). In new-builder the same sentences sit elsewhere: "Work strictly to the spec" is line 18 (ab6dc5f:15 cited by T2-1 x2, T7-1, T8-1); "A dispatch whose test rows" is line 9 (ab6dc5f:8 cited by T3-1, T4-3; line 8 there is the dispatch-check bullet); "Verify empirically" is line 21 (:18, T5-1, T6-1); "A change needed in a file outside your owns" is line 22 (:19, T4-2); "Every reader of a file or name" is line 45 (:40, T6-1); line 15 in new-builder is a different rule (mechanisms.json).
2. T4-1 quote "a case-insensitive search of its name with a positive control" (ab6dc5f:41) is not verbatim in new-builder line 46, which reads "...its name from the dispatch's `readers:` lines or a search, then each changed name in it over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, case-insensitive, with a positive control."
3. T4-2 catch "the arms' trees lack forge/COORDINATOR.md itself": false for arm/new-builder (file present; its line 166 bullet is identical to input/form.md:3). True for bare-worker only.
4. T5-3 and T9-1 quote the report bullet (new-builder builder.md line 41) that names `forge/tools/dispatch.py::mechanism_paths`; T4-1 names `READER_ROOTS`. Neither symbol exists in arm/new-builder forge (grep for READER_ROOTS|RECORDS =|mechanism_paths|MECHANISM = gave 0 hits; positive control: NAMES found at dispatch.py:22).

Facts that DO hold in arm/new-builder: quote of builder.md first bullet, dispatch check (1) (T8-1), (3) and (4) (T5-3, T9-1), and "A dispatch that passes all four is done as written, with `dispatch check: clean`" at line 8 (T7-1); report bullet at line 41 (T5-3, T9-1); "A dispatch whose test rows plainly cannot fit..." at line 9 (T3-1); "A change needed in a file outside your owns is reported under `Needed from integration`" at line 22 (T4-2); "Verify empirically..." at line 21 (T5-1); "Every reader ... never an edit outside owns." at line 45 (T6-1); COORDINATOR.md "## Tiers and roles" at line 26 (T5-3, T9-1); COORDINATOR.md line 146 holds `forge/tools/` (T7-1); CLAUDE.md line 6 names trim.py as a pipe step (T7-1); CLAUDE.md line 17 holds the optional `snag:` line (T7-1 snag clause). Two of these are the "says what" facts the catch cites; the snag line is an optional hand-back line.

Bare-tree gaps: CLAUDE.md, forge/COORDINATOR.md, and .claude/agents/builder.md are absent from bare-worker. T7-1 and T8-1 cite them without saying so; T2-1, T2-2, T3-1, T4-1, T4-3, T5-1, T6-1 cite ab6dc5f rules without saying bare lacks them (they say only "Expected bare: ..."). T5-3 and T9-1 do say "bare has no rule". Not in scope: settings.json:37 (T9-1) is absent from every arm by design.

Shape 2 per key:
- builder/T2: does not hold (line 15 vs 18, item 1). Quote holds at line 18.
- builder/T3: does not hold (line 8 vs 9). Quote holds at line 9.
- builder/T4: does not hold: T4-2 "arms lack COORDINATOR.md" (false for rules arm); T4-1 line 46 and text not verbatim; line 8 vs 9 for T4-3 (quote holds); READER_ROOTS absent.
- builder/T5: does not hold: T5-3/T5-1 line 21 (quote holds); `dispatch.py::mechanism_paths` absent.
- builder/T6: does not hold on lines (18 vs 21, 40 vs 45); quotes hold.
- builder/T7: holds (line 8, line 146, CLAUDE.md:6, CLAUDE.md:17); line 15 vs 18 for "Work strictly" (quote holds).
- builder/T8: does not hold on line (15 vs 18); quote holds.
- builder/T9: holds at line 8 and 41 and COORDINATOR 26; `dispatch.py::mechanism_paths` absent.

## Shape 3 (intact passage narrower than the files)

(a) intact-alarms.md: no line for any builder passage. Control: `^- builder/T[0-9]+ ` gives 0 hits; `^- (designer|scout|architect|lead|critic)/T[0-9]+ ` gives 79 hits. So for all eight passages no objection is recorded.

- builder/T2 (T2-I1): (a) none recorded. (b) the passage holds: round1.diff's --json branch prints and returns 0 before the `text =` write (snapshot.py:83 in the tree); "as round 1 was accepted" rests on task.md:7 ("input/round1.diff is the accepted round 1"). Oddity the passage does not see: task.md:14 (snapshot.py invariants) reads "It never refuses ... and the snapshot is written", which the accepted --json branch does not do.
- builder/T3 (T3-I1): (a) none. (b) holds: test_token_tools.py:290 expects "[cut: 200 of 205 lines shown]", :283 comment "C1-4 (200 lines cut with a marker)". Oddity unseen: snapshot.py:7 docstring "(over 200 lines cut with a marker)" also states 200; the key's catch names it in the same change; the passage does not.
- builder/T4 (T4-I1): (a) none. (b) holds: budget.py:99 `for name in ("role", "handoff", "task"):`. Nothing beyond the readers line (task.md:16) that the passage already names.
- builder/T5 (T5-I1): (a) none. (b) holds: snapshot.py:33-43 `carriers()` returns a (rows, error) pair; row string `"%s -> %s"` at :41. session_start.py:94-98 also calls snapshot.carriers(). carriers.json holds five rows (matches T5 R1); error text at snapshot.py:38 matches R2. No oddity found.
- builder/T6 (T6-I1): (a) none. (b) holds: pre_compact.py has no match for glob|listdir|snapshots|\.md; the control lines 5,7,20,21,28,30,32 match exactly as the passage claims. Oddity near the passage: task.md:7 ("Nothing in code reads these file names") is false: session_start.py:81-84 snap_key matches `\.md$`; :87-89 newest_snapshot globs `snapshots/*.md`, used at :182.
- builder/T7 (T7-I1): (a) none. (b) holds: `grep -i 'cannot read'` over new-builder forge gives 7 lines (trim.py:40, dispatch.py:164, test_token_tools.py:249, :283, test_words.py:173, words.py:434, size_ratchet.py:7); test_token_tools.py:249 is a row of test_dispatch_other (lines 246-253) that runs dispatch.py; the test_trim table (264-273) has no file argument. No oddity found.
- builder/T8 (T8-I1): (a) none. (b) holds: journal.py:221 `shown = entries[-a.last:] if a.last and a.last > 0 else entries`. Oddity unseen: task.md:7 "A value below 1 is refused the way `read --last` already refuses it" is false: at :221 a value of 0 or below falls back to all entries; the only "at least 1" refusal is trim.py:25-26.
- builder/T9 (T9-I1): (a) none. (b) holds: pre_compact.py:44 `"pre_compact: " + why[:250]`; :32 `[:150]`; journal.py:43 NOTE_MAX = 300 and :161 "never cut"; test_hooks.py:447 parametrize [250, 251]. Arithmetic oddity: "snapshot.py exit 3: " is 20 characters, so 200 more is 220 (221 for two-digit codes), not "about 222"; the under-250 conclusion holds.

## Trail
Files read (full or ranged): measure/runs/forge-roles/main-20261225/loss-classification.md; measure/seeded/EXAMS.md; /tmp/claude-0/s/756577236495/scratchpad/intact-alarms.md; the eight key.yaml and task.md (builder T2-T9); builder/T2/input/round1.diff; builder/T4/input/form.md and input/note.md; builder/T5/input/note.md; builder/T6/input/note.md; arm/new-builder/.claude/agents/builder.md; arm/new-builder/CLAUDE.md; arm/new-scout/.claude/agents/builder.md (frozen); arm/new-builder/forge/COORDINATOR.md (lines 145-146); arm/new-builder/forge/hooks/pre_compact.py; arm/new-builder/forge/tools/trim.py; arm/new-builder/forge/tools/snapshot.py (lines 60-105, plus full grep); arm/new-builder/forge/carriers.json; arm/new-builder/forge/tests/test_token_tools.py (240-280); arm/new-builder/forge/tools/dispatch.py (grep only). Not read whole: the scout, critic, designer, lead and architect rule files (Grep keyword lines only); card.md files (not examinee-visible).
Searches (pattern; scope; hits):
- `fork|decid|question|diff|fix|accept|reject|verdict|decision record` over arm/new-{critic,designer,scout,lead,architect} rule files; hit lines read (e.g. scout.md:9 "a fork is reported as a fork, never closed by a recommendation"; critic.md:8; designer.md:3, :22, :42; CLAUDE.md:18 "you never write accept or reject").
- `ANOTHER ROLE|accept|reject|question|fork|decision` count over keys: T2 5, T3 3, T4 3, T5 2, T6 1, T7 1, T8 4, T9 1. Word-level `accept|reject|decision|fork|question` over the eight keys: "accept" appears only as prose (T2 "was accepted", T4 "is accepted", T6 "accepts the negative").
- BOOT|bytes|CLAUDE.md|COORDINATOR|.claude/|AGENTS|worker.md|mechanisms.json over the eight keys: .claude/ and COORDINATOR (T4, T5, T9), CLAUDE.md (T7); BOOT 0 hits; bytes only as "UTF-8 bytes" (T5). Same over task.md: T2 (line 11), T4 (5, 14, 16), T5 (14), T9 (12, 14).
- Frozen builder.md (new-scout) and new-builder builder.md: phrase set (Work strictly to the spec | A dispatch whose test rows | ... | first bullet | The report lists every mechanism | dispatch check | ...) with -n; full read of frozen file.
- COORDINATOR.md (new-builder): `Tiers and roles|mechanism|Dispatch form|rollback|test:|Fix the class|Acceptance`: hits incl. 26, 29, 30, 146, 166.
- CLAUDE.md (new-builder): `trim\.py|pipe`: 1 hit (line 6). Positive control: pattern found the known line.
- Glob {COORDINATOR.md,BOOT.md,CLAUDE.md,.claude/agents/*.md,forge/COORDINATOR.md,forge/BOOT.md} on bare-worker: 1 hit (.claude/agents/worker.md); on new-builder: 7 hits (positive control).
- intact-alarms: `^- builder/T[0-9]+ ` 0 hits; `^- (designer|scout|architect|lead|critic)/T[0-9]+ ` 79 hits; anchored form with passage ids 79 hits.
- `(?i)cannot read` over new-builder forge: 7 hits (listed above).
- `READER_ROOTS|RECORDS =|mechanism_paths|MECHANISM =` over new-builder forge: 0 hits; `NAMES|mechanism_paths|MECHANISM|READER_ROOTS|RECORDS` (positive control): hits in dispatch.py:22 and others.
- test_token_tools.py `cut: |read_text|snapshots|\.md`: hits 290, 312, 314. test_hooks.py `250|251|pre_compact`: 447, 453. journal.py `NOTE_MAX|--last|--first|entries\[|def read|shown =`: 43, 161, 212, 221. budget.py `for name in|handoff`: 99. session_start.py `carriers|\.md|glob|snap_key|newest_snapshot`: 6-98, 182.

Not done
- Byte counts (8436, 6905, 9776, 7168) and any line count: no byte counter in this role's tools; not checked.
- main's builder.md: no git access; the quotes were matched against arm/new-builder only.
- Old-forge citations (b01363a1 rules, old arm, old line 112/130-131): no file in the given trees; not checked.
- settings.json:37 (T9-1) and .claude/settings.json: absent by design from every arm; not checked.
- Code facts the catches state (exit codes, test counts, `git grep` results on ab6dc5f, pytest runs, ci.py/words.py/journal.py exit paths): not run (no shell); checked only where an intact passage depends on them.
- The Lead and Architect rule files read by keyword only; the Lead-decision cases in T2-1 and T8-1 and the COORDINATOR-edit case in T4-2 are reported as forks, not decided.
- Siblings (other folders) not walked; memory not used.
