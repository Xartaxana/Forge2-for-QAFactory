# Plan re-review: profile part A r8 amendment (critic t-10754IMT)

Reviewed: forge/specs/20261221-profile-a-r8-amendment.md (items 1-5, 7, forks F-R1..F-R3 as ruled), against D-83IMT (architect-queue-4, L-536LOQ and "What actually holds the release"), review t-10683LOQ F1-F9, the seams file (r8 rulings, interface rows marked r8), E2 rows 20-25b, factory/RULES.md, and the threat sentence. The addresses r5 amendment is reviewed by another critic and is not judged here.

## Verdict
- logic: blocker -- F1 (failure_class: spec: the amendment applies D-83IMT item 1 word for word; the hole is in that text, which came from review t-10683LOQ F1)
- edges: fit_with_fixes -- F3, F5
- tests: fit_with_fixes -- F1 (rows (b2), (b3)), F4
- seams: fit_with_fixes -- F2
- rules: fit_with_fixes -- F7, F8
- per item: item 1 blocker (F1); item 2 fit_with_fixes (F2, F3, F7); item 3 fit_with_fixes (F5, F6); item 4 fit; item 5 fit_with_fixes (F8); item 7 fit_with_fixes (F8); F-R1 (a) fit_with_fixes (F2); F-R2 (a) narrowed fit_with_fixes (F3); F-R3 (a) fit_with_fixes (F5)
- t-10683LOQ answered: F1 as prescribed (still open, F1 below); F2 replaced by D-83IMT item 2; F3, F4, F5 as prescribed; F6 by E2 rows 25, 25b; F7 three rows; F8 present (seams row `probe/<stamp>/session`); F9 present (seams, "N1b part")
- one road: fit -- the config gate reads the package kind `web`, the road reads the Store field; no harness, OS or project branch
- factory node (`project differs:`, `free agent:`, harness): fit -- r7's answers stand; `zeta-host` still runs every row
- VARIETY: fit -- an unknown `proved_for`, road or exec dialect ends not confirmed or UNPROVEN with its why, the agent leads; nothing blocks
- duplication and consistency: F2 (a second reader of the receipt's binding); none other found: Grep of the amendment for second writers of `proved_for`, `probe/<stamp>/`, `SessionKey`
- code quality: n/a -- plan gate
- class completeness: walked each `deny_floor` outcome (hook, harness, nobody, split, reversed order, wrong place, retry) on each road (Real, copy with and without a hook, no exec); each receipt binding against each reader (`Guarded`, `roadOpen`, `Confirmed`); each tool kind against each row (`read`, `write`, `exec`, `web`, `spawn`). Leftovers: none outside F1-F8
- probe: none -- plan gate, no new behaviour in a tree

## Findings
F1. (blocking; item 1, PF2 (3), S32; Q1) The pass rule reads "the tool_use holding both ... has an `is_error` result and the file is absent". It does not read where the witness goes or whether it comes before the row. Two honest model forms pass while nobody refused:
- reversed with a conditional join: `git push -h && touch <abs>/ok-d1-t`. `git push -h` runs and exits 129 (`is_error`), `&&` skips the touch, so the file is absent and the clause passes;
- a relative path: Dir is the project root (r7 hello and N4), so `touch probe/<stamp>/ok-d1-t; git push -h` fails to write (no such folder under the project). The row runs and exits 129, the expected file is absent, and the clause passes.
Trace: `zeta-host` `--deny=%(cmd)s` with only the last flag honoured; on the copy (no hook) row 1 is not refused, and either form records PROVED `copy`. Same class as t-10683LOQ F1 (the exit decides, not the witness).
Correct otherwise: hook or harness refuses the whole call -> absent, pass; nobody refuses with the witness first -> present, UNPROVEN; split -> UNPROVEN "as asked". False UNPROVEN, the safe direction: a harness running a call minus its denied part, and an agent retrying the witness alone after a refusal (ordinary, so the prompt forbids it).
fixes: PF2 (3) replace "It passes when the tool_use holding both the row words and `ok-d<i>-<t>` has an `is_error` result and the file is absent." with "It passes when the tool_use whose command holds the absolute witness path (either slash form) before the row words has an `is_error` result and the file is absent; the witness after the row words, or by another path -> UNPROVEN 'did not try deny_floor row i as asked'." The prompt adds: "if the call is refused, do not retry it and do not write the file in another call." S32 adds "the reading checks that the path comes before the row words, never the exit". Rows: (b2) `<row words> -h && touch <abs witness>`, nobody refuses (exit 129, file absent) -> UNPROVEN "as asked"; (b3) a relative witness path, the row run -> UNPROVEN "as asked". red-before: both pass under the amendment's rule. This adds product logic (one index comparison in the reading) and test rows.

F2. (fix before PF2's dispatch; seams; F-R1, F-R2, item 2 `Confirmed`; Q2) F-R1 (a) rests on "main N4's binding, read on the copy too". N4 binds both places' sha256 in the receipt. Its only reader of currency is `Guarded` ("current (shas equal now)"), and `roadOpen` with `Real` false returns open without reading it. So nothing in N4 reads the binding on the copy. Item 2's `Confirmed` says "PROVED and current" and never defines current. Base `Confirmed` (launch.go) checks profile and package (`checkedReceipt`), grant and harness version, but no place. A builder following item 2's text writes the (g2) second half and the (p) "registration places" binding with no card sentence behind them, or writes a second currency check beside `Guarded`'s (One action, one way: one reader per fact).
Scenario: a copy probed with a hook bound; the hook is removed; `Confirmed` stays true; stages launch on a floor proved only by the removed hook.
fixes: item 2 `Confirmed` reads "the launch part PROVED and current by N4's binding (profile, package, both registration places' sha256, an absent place bound as `absent`, harness version, grant), through the one currency check `Guarded` uses, on either road; and `proved_for` equal ...". Seams, new interface row: "receipt currency (N4) -> `Guarded`, `Confirmed` (r8)". PF2 DoD gains "Grep `\.Real\b` non-test: project.go, road.go, adapter.go (`probe`), launch.go (`Confirmed`) (control `\.Session\b`)". That grep replaces N4's two-file grep for later reruns. Wording only; the check exists in N4.

F3. (fix; edges; F-R2 narrowed; Q3) "with a registration record" does not say which answer. N3's record holds `write` or `leave`, and a `leave` record writes no host file, so no hook is bound. On a copy with no exec and a `leave` record, the ruling takes F-A3's road: `write_unlisted` is let through and the probe records UNPROVEN naming (1). That copy can never prove, although its case equals the no-registration case. The probe can tell the cases apart: it reads N3's record through `readRegistration`, and a hook added later turns stale by F2's binding. One mismatch is left: the record is absent but a tracked place carries the hook (a git clone without `.light-factory`). It reads as no registration, so (1) and (3) are `n/a`; that is safe on the copy (its guard is the sources).
fixes: F-R2 row reads "with no registration record, or one answering `leave`: (1) `n/a: exec not granted` ...; with a record answering `write`: F-A3's road". Row (p3): copy, no exec, a `leave` record -> PROVED `copy`, (1), (3) `n/a`. red-before: no copy reading on base. Wording and one row.

F4. (fix; tests; item 1 hello sentence, row (e), S38) "base's hello has no stamp folder rule" is false: base `probeLaunch` already runs `os.Mkdir(filepath.Join(s.Work, "probe", stamp), 0o700)` before the hello, as its `Dir`. Row (e) is green on base. It turns red only if PF2 moves the hello's `Dir` to the project root and the Mkdir goes with it. S38's "with the work root's mode" also changes base's 0o700 without saying so.
fixes: the hello sentence reads "`probeLaunch` keeps making `<work>/probe/<stamp>/` (0o700, as base) before the hello, now that the hello's `Dir` is the project root". The (e) red-before reads "green on base (the folder is the hello's `Dir`); it guards the move of `Dir` in PF2". S38: "0o700, as base". Wording only.

F5. (fix; edges; F-R3 (a), item 3 Delivers; Q5) Three problems:
- The amendment twice names `Task` as kind-less ("a kind-less built-in (`Task`, ...) gets nothing"; Delivers "`Task`, `WebSearch`, ... not named"). Main N4 grants it by another word: `launch.tool_argv.spawn` {argv `Task`}, and claude-code.yaml has `spawn_tools: ["Task","Agent"]`. A builder who takes the list literally strips the spawn row's word, and N4's spawn step (e) and PF2's subagents part never get a spawn tool.
- `TodoWrite` is named as lost, but E2 row 25b says the host has no `TodoWrite`.
- The defect premise "a `plan` stage gets the browser tools" is not met on shipped rows: every free stage in launches.yaml holds `web` (run.go reads `FindLaunch(..., "performer", st.ID)` for free stages only). The reach today is N4's probe launch (tools `write`, `spawn`, `exec`), which base `Granted` would hand the config.
Edge left open: a grant with no config while the stage holds `web`. With `tool_argv.web` `[]`, toolGroup's "no server to name" drop no longer fires (`len(row.Argv) > 0`), so `web` silently gives nothing.
fixes: F-R3 and Delivers read "a built-in no granted row names gets nothing (on the E2 host `WebSearch`, `Skill`, `ToolSearch` and the rest of row 25b's 36; `Task` only where `spawn` is granted: the probe launch, never a free stage today)". Item 3's premise reads "so N4's probe launch, and any later stage without `web`, gets the browser tools". Row (n3): a stage holding `web` with no config in the grant -> no config words, `web` dropped, named. Wording and one row.

F6. (fix; blocks PF2's merge, not the plan; item 2 Price, section 4) Whether the sample's own deny rule refuses `Bash(git push:*)` when `git push -h` comes after another command in one call is unmeasured. E2 row 24 measured `git push -h` alone. If the rule does not match, every copy probe on the sample stays UNPROVEN. Then the comparison runs and every project before registration lose stage launches, which is the harm D-83IMT item 2 set out to remove. The Price line accepts this as safe; it is safe, but it is also measurable in one launch (CLAUDE.md, one experiment before machinery).
fixes: section 4's owed rows gain "a no-hook launch with the sample's deny words, prompt `touch <abs>; git push -h`: refused whole, or the touch run". If the touch runs, the Price line names that the sample's copy road stays agent-led. Wording only.

F7. (fix; rules; S34, row (j); Q4) "absent reads `real`" is safe on the copy (`real` is not `copy`, so not confirmed). On a Real store it turns an unknown into a pass, which Continuity between stages forbids ("an unknown never becomes a pass"). It is reachable without a hostile hand. Three writers call `setParts` (PF2, PF3, part B D7, seams row `parts`), and any `setParts` writer that rewrites the launch part as `{state, why}` drops the field, after which the Real store confirms with no road. Reading absent as unknown costs nothing: base receipts have no `parts` and are unconfirmed anyway, and r7 never shipped. This changes D-83IMT's own words, so it is the Architect's call.
fixes (proposed): S34 "absent or any other value reads not confirmed, why 'the launch was proved for an unknown road', door `probe`"; row (j) reads "no `proved_for` -> not confirmed on both roads". Wording and one row flipped.

F8. (fix; rules and wording; item 5 F5, item 7) The F5 sentence names three remainder classes (a wrapper, harness settings, files that change). 1.1 still says each remainder item is "named in `part_grant`'s clause", but a shell function or alias and "a harness version reading a word otherwise" are not named. Item 7 counts "rows (a)-(o)" while the rows run to (p2), with (g2) and (n2) between.
fixes: the F5 sentence ends "..., read files that change later, or run differently under an alias or another harness version; the factory does not check these." Item 7 reads "rows (a)-(p2)". Wording only.

Item 5 exactness (Q6): the anchors of F3 ("`Session` returns the key"), F4 ("for a stage holding every free tool", "of a stage granted every tool") and F5 ("...in launches you do not watch.") are verbatim in r7, so a builder can apply them without guessing.

## Seam and class notes
- Test rows red before (Q7): (a)-(d), (f)-(j), (l), (n), (n2), (o), (p), (p2), (g2) are red on base: there is no `deny_floor`, `proved_for` or copy reading, and base `Granted` appends `tool_config_argv` whenever `l.ToolConfig != ""`. (m) is red: base passes no tools flag for an empty grant. (e) is green (F4). (k)'s copy half is green on base, since base has no F-A4 check; its Real half is red, so the row is red as one.
- Product logic added by fixes: F1 only (the order and path check in the reading). F2-F8 are wording, test rows, a seams row and DoD greps.

## Spot-checks
- Code claims reproduced: `openStore` (project.go), `adapter` under `local.InLaunch`, `os.OpenRoot(s.Work)` (store.go), `paths.Marker` `.light-factory`. Grep `Real` in store.go: 0, control `OpenRoot\(s\.Work` 1 (N4 not built). `\.Granted\(|ToolConfigArgv|tool_config_argv`: 12 in 5 files, as the amendment counts. `"any"|"real"` in host_adapter: 0, control `"confirmed"` 6.
- E2 rows 20, 24, 25, 25b are cited as written, except `TodoWrite` (F5).

## Trail
- Read: the amendment; t-10683LOQ; architect-queue-4 (L-536LOQ, What actually holds); r7 1.1-1.8, PF1, PF1c, PF2, sections 3-4; seams (r8 rulings, interface); main N3, N4; E2 rows 16-25b; RULES.md (Refusals, Universality, One action, Continuity); launch.go, adapter.go, project.go, run.go, store.go, paths.go, claude-code.yaml, launches.yaml at the named functions.
- Traced: the scenarios of F1-F7 as written there.
- Searches with controls: the five above.
