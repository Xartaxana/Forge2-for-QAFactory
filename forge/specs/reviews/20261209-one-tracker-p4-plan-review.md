# Plan review t-10017JGZ: one tracker phase 4 draft (designer t-10012JGZ, with the Lead's rulings)

Reviewed: forge/specs/drafts/20261209-one-tracker-p4-draft.md at 43e4115 (main checkout, session branch). Brief: forge/specs/20261209-one-work-tracker-plan.md. Plan gate: the probe does not apply.

## Verdict lines

- verdict: blocker -- 4 blocking findings (F1 N7, F2 and F3 N9, F4 N8); failure_class: spec (the F9 (b) ruling was appended without being carried into the body; the N9 and N8 gaps are in the draft's own text)
- N7: blocker -- the body is written for F9 (a). Step 0 stops the builder on the measured exit 1, `git rm` contradicts `git mv`, and K-l, I11, E17, E18 and the second test row assume (a) (F1)
- N8: fit_with_fixes -- the rename, the verbatim block and the README sentence are right; the README status line is a sibling of carrier 8 in a file N8 owns (F4, blocks N8)
- N9: fit_with_fixes -- the gate and the texts are right; the rule-cuts job goes red with no door named (F2, blocks); K-h's `.+` lets state back onto BOOT (F3, blocks); the BOOT_OK claim (F7) does not block
- carriers (8): fit_with_fixes -- 1 decided (b) by the Lead, but sections 2 and 3 still say REMOVED (git rm) (F1); 2, 3 and 7 STAY with their invariant; 4 and 5 go to forge/archive; 6 and 8 become pointers through the Architect's gate
- I10 one place: fit_with_fixes -- the section 7 measure reproduces (6 files). README line 3 is outside the measure and outside N8 (F4)
- I11 history resolvable: blocker -- its text says `git show` from origin/main, which is measured false (exit 1). Under (b) the bytes live in the archive file (F1)
- I12 history untouched: fit -- byte-identical renames, verbatim block, owner-words unedited
- I13 every field has a producer: fit -- `--doc` comes in the same PR before import-board leaves (C12 reproduced: neither the add nor the set parser row takes --doc)
- I14 BOOT stays valid: fit_with_fixes -- the ceiling holds (88 -> 68 bytes, not 72 -> 68; F5); rule-cuts goes red without the commit lines (F2)
- I15 rule files unedited: fit -- no rule file is in the owns; the stale "state line" instructions stay by the owner's word W-474HOU (1), carrier forge/owner-words.yaml (named exclusion)
- I16 one road (axis 1): fit_with_fixes -- choosing a pointer over printing is right (s1); K-h as written does not hold I16 (F3); F14 (a) keeps two order sentences (F8)
- I1, I5 (phases 1-3): fit -- one writer (set through the tool); MERGE_RULES already has `doc`
- one road: fit -- no language, project or case reaches a shared mechanism; one BOARD_ANSWER form (F10 a) keeps one parse road; one store
- factory node: fit -- not a factory node (no factory/ path); `not asked` carries its reason
- VARIETY: fit -- `variety: none` with the reason that no customer project reads these carriers
- tests: fit_with_fixes -- N7's second row follows (a) (F1); the scope row duplicates test_words.py row 78 (F7); N8 `test: none` with a witness is right for documents
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- K-l mirrors the commit info line (one form), but it lies under (b) (F1); CARRIED_PREFIX's only reader is cmd_import_board, so "KEPT" leaves a dead constant (F1)
- CODE QUALITY: fit -- no new function over 60 lines is planned; deleting import-board removes about 150 lines
- class completeness: fit_with_fixes -- walked: the 8 carriers, README, FACTORY section 13's neighbouring paragraphs, the live spec and report texts that state phases, every plan.json reader outside forge/archive and logs, the BOOT pinned values; leftovers F4 (in the round) and F9 (a proposed node)
- readers: fit -- every ctx4 line is answered (counts reproduced: plan.json 148+5, FACTORY 17+4, BOOT 63+20); the blind spots are answered; stale base answered `no`
- probe: none -- plan gate, no diff

## Findings

F1 (blocks N7; sections 1 I11 and K-l, 2 row 1, 3, 4 N7, 5 E17 and E18). The Lead ruled F9 (b), and I re-measured it: `git merge-base --is-ancestor ba28d47ef877 origin/main` exits 1, and the same check against HEAD exits 0. The body was not changed to match, so a builder dispatched from N7 as written runs step 0, gets 1, and hands back `snag ... F9 (b)`; the `git rm` step contradicts the ruled `git mv`. K-l as written checks `git cat-file -e <sha>:forge/board/plan.json`. A CI clone of main lacks ba28d47, so every `worklist.py check` would print `carried ba28d47ef877 not found locally` once for each of the 16 carried records, while the bytes sit in forge/archive/20261209-board-plan.json: a message that says the bytes are missing when they are not. CARRIED_PREFIX is read only by cmd_import_board (worklist.py, N5 head t-10015JGZ, the cmd_import_board body); CARRIED_RE does the record shape check. Fix: rewrite N7 for (b):
- the step becomes `git mv forge/board/plan.json forge/archive/20261209-board-plan.json`, with a byte check: the archive file's sha256 equals that of `git show ba28d47ef877:forge/board/plan.json` (measured equal, 18f6fe5f..., at HEAD, at ba28d47 and at origin/main);
- I11 is restated as "carried names the bytes now at forge/archive/20261209-board-plan.json";
- K-l is dropped (or, if the Lead wants a reader, replaced by "the archive file is present");
- the comment moves to CARRIED_RE and names the archive file; CARRIED_PREFIX is deleted with its only reader;
- test row 2 keeps `import-board` as an invalid choice plus a done record with `carried` passing check;
- E17, E18, section 2 row 1, section 3 and the N7 DoD grep list are redone (F6).

F2 (blocks N9; section 4 N9 DoD). BOOT is a rule-cuts file (forge/rule-cuts.json `files`). I measured it in a scratch clone with the proposed line applied: `rule_cuts.py --base HEAD~1` exits 1 with `cuts: 2 fragments, 0 ids gone, 0 covered`. The spec names no commit line, so the builder meets a red job with no door. Fix: N9's commit message carries both lines, `rule-reworded: "the forge 2 skeleton is being built" -- "order, milestones and priority of work"` and `rule-reworded: "the session moved to forge 2" -- "order, milestones and priority of work"`. Measured: with them the run prints `2 covered` and exits 0. If the Architect changes the line, the gists follow the accepted text.

F3 (blocks N9; section 1 K-h and K-i, section 4 N9). K-h is `fullmatch(r"state: .+ -- forge/worklist\.yaml")`. A Lead following the COORDINATOR trigger line ("the state line to `forge/BOOT.md`") writes `state: phase 2 open, N7 next -- forge/worklist.yaml`. That passes K-h (found 1), K-i (`re.match(r"phase \d+:")` does not fire on a line starting `state:`) and the section 7 marker `^phase [0-9]+: `. So the order is back on BOOT with every check green, while K-i's sentence says it "guards I10 against the rule text that still tells sessions to write a state line". Fix: EXEMPT[1] fully matches the accepted line as a literal (`re.escape` of the Architect's text), so any edit reds as `exempt line 2 ... found 0`. Add that input to test_boot_state_line.

F4 (blocks N8; section 4 N8, section 6 README row). README.md line 3 reads "Status: the plan is approved; phase 0 is in work." (main and N5 head t-10015JGZ). It is a stale phase-state line of the same class as carrier 8. N8 owns README.md and drops only the do-koda sentence. Fix: N8 drops "phase 0 is in work" or replaces it with the store pointer, and the section 7 measure or the N8 witness gains the marker `phase [0-9]+ is in work`.

F5 (does not block; sections 1 I11, 3, 6, 9). Two measured facts do not reproduce:
- "394 records" carrying the sha: `forge/board/plan.json@ba28d47ef877` sits on 394 lines but in 595 places. 16 are `carried`, 2 are `reason` and 577 are history `note`s (I counted 16 records with `carried` through json).
- The BOOT line is 88 bytes, not 72, so BOOT gets 20 bytes shorter, not 4.

Fix the text.

F6 (does not block; N7 DoD). The expected-hit list of the N7 Grep `(?i)plan\.json` leaves out lines the draft itself adds: the new answers.py comment ("kept after plan.json left"), the CARRIED comment (`git show <sha>:forge/board/plan.json`) and K-l's git argument. Run as written, the DoD reads red. Redo the list after F1.

F7 (does not block; N7 and N9 tests).
- The N7 scope row (a fixture forge/board/plan.json citing an owner-scoped factory record) repeats test_words.py row 78 (forge/COORDINATOR.md, "only forge/worklist.yaml is skipped") once the literal is gone. It is the weakest row: cut it, the before and after run is the witness.
- N9's "one constant edit" holds only if the new BOOT_OK state line keeps the word `build`, because rows 96 and 99 use `BOOT_OK.replace("build", ...)` to put an id on line 2. Name the constant, or have those rows replace a word of the accepted line.

F8 (does not block; F14 a, the Architect's gate). Section 13 keeps "Раньше ворот строится тонкий проход" and "Отложено ... до последней фазы", order statements whose placement records A27 and A25 already carry. That is a second copy against I16, and "до последней фазы" sits next to the proposed "Своей нумерации фаз в этом документе нет". Proposed: offer F14 (b) to the Architect with this reason. The decision is the Lead's and the Architect's.

F9 (does not block; F16 premise). F16 (a) leans on "the specs-cleaning work row", but L-216HOU and L-217HOU are `done` (state field read through json). forge/specs/reports/20261128-factory-craft-roadmap.md (scout table (1): "refers to plan phases 0-10") is live and not in F16's list. Proposed node: owner the Lead; the Lead either widens the F16 ruling to it by name or makes it a work row. The spec-walk plan's line naming `forge/board/plan.json` as a code reader of spec parts goes stale after N7; it belongs on the same node.

## Seam and class notes

- N7 and N9 share words.py and test_words.py, and N9 goes after N7 as the draft says. N7 is cut after N5: at N5 head, serve.py reads `worklist.column_of` and no import-board name (measured), so the deletion list is safe.
- L-204HOU (FACTORY approval) is `done`, so N8's open-item map falls to its `add` branch for that item. The road exists.
- check_coverage after the move: it reads only doc and ref sources and the archive light-factory-plan.md. `20261208-spec-walk-light-plan-remaining.md` and `20261209-board-plan.json` do not match its glob `*light-factory-plan.md`. Run at the base: `375 queue records, 86 canonical specs, 17 phases, ...`, green.

## Spot-checks

- Section 7 measure: `git grep -cE <pattern> -- . <exclusions>` gives BOOT 1, FACTORY 1, plan.json 184, spec-walk 1, do-koda 1, worklist 183. Reproduced.
- E21: `"(doc|source)": "[^"]*(board/|do-koda|spec-walk-light-plan|FACTORY|BOOT)` gives 1 (`"doc": "board/plan.json"`); control `specs/` 314. Reproduced.
- C11: words.py check in a scratch clone with the pointer line gives `exempt line 2 must stand exactly once, found 0`. Reproduced.
- F9 ruling: is-ancestor against origin/main gives 1 and against HEAD gives 0; cat-file gives 0; the repo is shallow (1000 commits on main). The plan.json sha256 is the same at origin/main, ba28d47 and HEAD.
- N5 heads (t-10009JGZ and t-10015JGZ): `git grep -i plan.json` hits nothing in README, serve.py or test_serve.py; control: answers.py, words.py and worklist.py hit with the same command.
- Section 3 reader list against the live tree (`git grep -c -i plan.json` outside forge/archive and logs): code readers answers.py, serve.py, test_serve.py, test_worklist.py, words.py, worklist.py; data owner-words.yaml 5, worklist.yaml 394; prose in specs and reviews. Every one is named.

## Trail

- Read: the draft whole; the brief whole; carriers table (1); ctx4.txt; p1-3 draft (I1-I9, K-a..K-g, phase-4 lines); words.py (rule_files, cite_findings, boot_line, boot_findings, archive_twin, twin_state); check_coverage.py whole; worklist.py at N5 head (doc_problem, parser rows, import section names); answers.py; rule_cuts.py docstring; refs.py head; BOOT.md lines 40-49; FACTORY.md section 13; COORDINATOR trigger line; session-handoff SKILL line; carriers.json; test_words.py BOOT rows; W-474HOU record.
- Commands (verbatim results): `merge-base --is-ancestor ba28d47ef877 origin/main` gives anc_main=1 and anc_head=0; `sha256sum` of the three plan.json versions gives 18f6fe5f6b92... three times; `grep -o '"[a-z_]*": "[^"]*plan\.json@...'` gives 16 carried, 577 note, 2 reason; `wc -c` of the BOOT line gives 88, the new line 68.
- In the scratch clone /tmp/claude-0/s/162320899550/scratchpad/t-10017JGZ-1/c: `rule_cuts.py --root . --base HEAD~1` gives `cuts: 2 fragments, 0 ids gone, 0 covered` and exit 1; with the two rule-reworded lines it gives `2 covered` and exit 0. `python -B forge/board/check_coverage.py` (main) gives the green line above.
