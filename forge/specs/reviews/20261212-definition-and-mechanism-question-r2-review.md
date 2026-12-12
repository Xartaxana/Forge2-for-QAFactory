# Re-review r2: definition and mechanism question spec (t-10166PKP r2, fix t-10181PKP), critic t-10185PKP

Spec: forge/specs/20261212-definition-and-mechanism-question-spec.md at 8e4bff32. Diff: 79178cc8..8e4bff32 on the spec, byte-equal to the given def-r2.diff (sha256 `533a5787...` both). The checkout HEAD is 8484b0d7. Only a journal line differs from 8e4bff32 (`git diff --stat 8e4bff32 HEAD`), and no N1 file changed since 79178cc8. Earlier review: forge/specs/reviews/20261212-definition-and-mechanism-question-review.md. Rulings: forge/specs/20261212-page-specs-lead-rulings.md (F1 re-ruled (b), F7 (a), c8 kept). Owner's word: W-525PKP (kind word, "Вариант б.").

## Verdict lines

- overall: fit -- 0 blocking findings; every r1 finding is fixed or resolved by the ruling; the scratch build of all pairs passes the witness, Q and size_ratchet with the raise lines
- F-1 (rules_coordinator over its ceiling): fit -- resolved under F1 (b), W-525PKP. g1/g2 set the ceilings to measured size + 128 (DoD bullet 5, section 3). Measured: boot_page 5976 -> ceiling 6104, rules_coordinator 62081 -> ceiling 62209, both exactly as the spec estimated. The raise lines match RAISE_RE and W-525PKP resolves. Without the lines the row is red, with them green (trail).
- F-2 (pinned counts): fit -- r1 and f1 NEW pin no count, DoD bullet 3 is only `ls factory/tools`, c4 is gone, and the Readers line names the factory/tools owner
- F-3 (negative free-request definition): fit -- q2 NEW as proposed, with its RULES E key. Sibling: the free-path card-edits spec's b5 NEW now reads "a request in chat stays a free request unless its goal and scope match a whole flow". The blocks spec's reader line now says RULES "changes in the definition spec t-10166PKP (F6 (a))". Closed in its zone.
- F-4 (b3 second home): fit -- b3 is the short form (+43 B, measured inside the +1161 total). The BOOT E key matches.
- F-5 (third label): fit -- the section-1 `free agent:` line is the proposed one. Only two labels remain.
- F-6 (F1 costs): fit -- F1 (a) carries its costs in the Forks, and F1 is RULED (b) with its carrier
- F-7 (visual/README second definition): fit -- v1 pair plus E key. The link resolves (refs green).
- F-8 (agent-led head): fit -- f5 pair plus E present/gone keys. The rest of the paragraph is unchanged (the E key "Агентский путь, но почему без этапов и критика?" holds).
- F1 (b) per W-525PKP: fit -- the quote in BOOT What we build and in FACTORY section 1 is byte-equal to the audit lines (Q `[True, True]`; a line-level byte compare is True for both, followed by an empty line). FACTORY's carrier line binds a change to both copies and names W-525PKP. BOOT carries no W id (words green).
- ceilings: fit -- each is measured + 128 B (the dispatch's maximum). Each raise line matches `RAISE_RE` and its id resolves. The form proposed in r1's F-1, "60928 -> 61184", would NOT match RAISE_RE (reproduced: 2 matches of 3 lines). The spec's trail is right to drop it.
- byte check Q: fit -- it prints `[True, True]` on the build and `[False, False]` on HEAD. Its slice covers the three lines (`'флоу сам.'` is 9 characters).
- E keys: fit -- PASS on the build, exit 0. The negative control on HEAD FAILs with 49 lines, and every file's keys fire. BOOT `absent_re` `(?m)^(?!>).*[А-яЁё]` does not match on the build. Control: Cyrillic put into the b1 suffix line matches (True).
- Readers: fit -- the budgets.json reader line is new and answered. session_start is measured on the copies: HEAD 7725 B, build 8886 B (+1161) against CAP 9500, 0 `[cut` lines, and the quote and the "We build" line are printed. The r1 non-blocking note (no `base <sha8>` line) still stands. DoD bullet 1 covers it in substance: each OLD counts 1 before the edit, else the node returns.
- class completeness: walked the two copies (BOOT, FACTORY) against the audit; the ratchet raise both ways (no lines red, lines green, a fake id red); the F-3 sibling in both free-path specs; the start text that prints BOOT; the words, rule_cuts and refs readers of the six files
- one road: fit -- one quote form, one link form, one label set. The BOOT copy is the owner's word with its carrier (W-525PKP, owner-words.yaml), named in FACTORY's carrier line.
- factory node: fit -- `project differs:` and `free agent:` are both answered (section 1)
- VARIETY: fit -- the axis 10 line names the BOOT quote as the one Cyrillic in BOOT. Nothing narrows, and no code check is added.
- tests: fit -- witness first, then Q, then the size_ratchet with `--base`. No key pins a new ceiling number (the budgets `gone` keys hold only the old values). No duplicate key.
- ratchet raises (named): `forge/budgets.json::boot_page` 5120 -> 6104 (+984) and `forge/budgets.json::rules_coordinator` 60928 -> 62209 (+1281), reason W-525PKP, the definition verbatim in BOOT. The rules_coordinator raise passes "about 1 KB" by its 128 B margin. The Lead's c8 ruling reads +1281 as "about 1 KB", and the spec says so (section 3). The reading is the Lead's.
- DUPLICATION AND CONSISTENCY: fit -- the only second copy is the owner-chosen BOOT quote, guarded at landing by Q and afterwards by no code (F7 (a), the Lead's ruling, cost written in Forks F7). No reader, writer or table is re-implemented.
- CODE QUALITY: none found: texts-only spec, no code in the diff
- probe: none -- plan gate on a spec; no new behaviour in code (the scratch build and the witness/ratchet controls stand in, trail)

## Findings

None blocking, none open. The r2 diff introduces no defect that the build or the controls show.

## Seam and class notes

- F7 (a) leaves the drift of the two copies to readers. A later edit of one copy turns no check red. That cost is written in Forks F7 and ruled by the Lead. No node is owed while the rule "changes only on her word, in both places" stands.
- rules_coordinator keeps 128 B of room after N1. Any COORDINATOR edit that lands after N1 and is longer than that needs its own raise or cut. The size_ratchet "green before N1, else the node returns" in DoD bullet 5 stops a mis-attributed raise: at most 8 B of the current room can be absorbed under W-525PKP.
- The free-path N4 (F2 (a)) writes FACTORY section 2 after this lands. f4's anchors are gone after N1, as the E `gone` keys show, so N4 has to re-grep against the new heading "## 2. Кто выбирает путь и кто ведёт флоу".
- The session_start measurement ran in a copy (its open list and facts are those of the copy). Live starts with a longer open list have 614 B of room before `fit` drops the open list (`estimate, not verified` for the live session).

## Spot-checks

- Every OLD and anchor of r1-r4, b1-b3, f1-f5, v1, q1, q2, g1, g2 counts 1 at HEAD. Control: `## What we build and why` 1, a one-letter mutant 0.
- After the build, the b1 OLD stays at 1 (its NEW holds it, DoD bullet 1). `git diff --stat` shows the six N1 files only.
- `ratchets.resolve(build, "W-525PKP")` -> None. Control `W-999999PKP` -> "cannot resolve ... not in forge/owner-words.yaml".
- rule_cuts pairs q2 with its old line at 0.95, so no `rule-reworded` is owed. words lists three pre-existing RULES scope notes (lines 12, 43, 44), none from this spec.

## Trail

Read: the r2 spec whole; the r1 review; def-r2.diff (removed lines); the rulings (Definition spec); owner-words W-525PKP; budgets.json rows; ratchets.py RAISE_RE, resolve, judge_raises; size_ratchet.py raised, run; session_start.py enc, emitted, fit; witness.py; apply.py (r1); the free-path blocks and card-edits specs (grep b5, the reader line).

Scratch: /tmp/claude-0/s/677096537136/scratchpad/t-10185PKP-1/repo (build) and .../t-10185PKP-1/head (untouched), both `cp -a` of the checkout at 8484b0d7. Script: /tmp/claude-0/s/677096537136/scratchpad/t-10185PKP-2/apply2.py. It extends the r1 apply.py and reads every pair from the r2 spec: 11 text blocks. b1 and f2 take the three audit lines by bytes, plus f5, v1, and g1/g2 by mode `ceil`.
- `apply2.py <spec> <repo> count` -> 20 rows `1 ...`, `control+ 1 control- 0`, `b1 suffix starts with OLD: True`
- size_ratchet at HEAD -> `rules_coordinator: 60920 bytes (ceiling 60928)`, `boot_page: 4815 bytes (ceiling 5120)`, exit 0
- witness on HEAD -> 49 failure lines (first `forge/FACTORY.md: missing '> Лёгкая тестовая фабрика помогает агенту качественно'`), exit 1
- `apply2.py ... apply` -> `block README.md 7 9 3 lines`, `block README.md 44 50 7 lines`, `block forge/FACTORY.md 31 39 9 lines`, `applied 15`. size_ratchet -> `rules_coordinator: 62081 bytes (ceiling 60928)` / `new: forge/budgets.json::rules_coordinator value 62081 > ceiling 60928`. `wc -c` -> BOOT 5976, COORDINATOR 56105
- `apply2.py ... ceil 5976 62081` -> `"ceiling": 5120} -> 6104`, `"ceiling": 60928} -> 62209`
- witness on build -> `PASS`, exit 0. Q -> `[True, True]`. Q on HEAD -> `[False, False]`
- `size_ratchet.py --base 8484b0d7`, before a commit (control) -> `new: forge/budgets.json::rules_coordinator ceiling 60928 -> 62209 needs ...`, `new: forge/budgets.json::boot_page ceiling 5120 -> 6104 needs ...`, exit 1
- commit in the copy with `ratchet-raise: budgets.json boot_page -- W-525PKP` and `ratchet-raise: budgets.json rules_coordinator -- W-525PKP` (240503d1) -> `size_ratchet.py --base 8484b0d7` -> `rules_coordinator: 62081 bytes (ceiling 62209)`, `boot_page: 5976 bytes (ceiling 6104)`, exit 0
- `words.py check` exit 0; `rule_cuts.py --base 8484b0d7` -> `cuts: 0 fragments, 0 ids gone, 0 covered`, exit 0; `refs.py check` -> `refs: green`, exit 0; witness after the commit -> `PASS`, exit 0
- session_start on head/build copies -> `head exit 0 bytes 7725 cut-lines 0`, `repo exit 0 bytes 8886 cut-lines 0`; quote and "We build" line printed on the build only
