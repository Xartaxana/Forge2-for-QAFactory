# Re-review t-9590: plan of the spec walk v2 (fix diff 803642b..5a0f455)

Scope: only `git diff 803642b 5a0f455 -- forge/specs/20261208-spec-walk-light-plan.md` against review t-9589 (F1-F15), plus rulings К and Л in full.

## Verdict
- plan: fit_with_fixes -- 0 blocking findings; F1-F6 fixed; 4 non-blocking fixes (N1-N4). The decision to send the plan to the owner is the Lead's.

## Findings F1..F15
- F1: fixed: Е ("засчитывается с указанием, чем получен"; the run outcome against its evidence is judged by the critic; manual proof tool-recorded, else "выполнено агентом, свидетельства нет"), evidence.py row "без послаблений", contradiction 6, kept-fixed row "P26, AR-7". Matches AR-7 and P26 word for word.
- F2: fixed with a fix still owed: А now says code checks presence and critic-seen, the critic judges agreement, code does not parse a foreign form (P27); content row added (P21, P9, P20, AR-27/28). P18 ("Money is never written into repository files") is missing -> N1.
- F3: fixed: Г (language only by the person's word, 25.11), axis 10 "не затронута", contradiction 7, kept-fixed row.
- F4: fixed: Ж keeps comparison without passes, outward permissions or new roots, the operator answers stop questions only (C0-5); night rows get "ждёт карточки ночного режима". Carrier checked: big plan "Порядок фаз" row "8. Ночь, сбор, числа". Decided-myself 4 updated.
- F5: fixed: rulings К and Л (judged below).
- F6: fixed: И excludes rows whose class also names result or read, and every place a person looks; А takes the evidence folder and the work folder.
- F7: fixed in part: the new list names AR-7/P26, AR-8, AR-9, AR-27/28/P21, AR-29/P27, P13, P16/P19, 2d, 2g/C3-6, 2a/2e. Still unnamed: AR-1 (closed variety is rows -- touched by Д and К), AR-3 (keys have a default -- touched by Б), P8 (Ж quotes its content, "не оставлять следов", not its key) -> N2.
- F8: fixed: phase 3 row now delivers its own result.
- F9: fixed: row 7 "11 файлах частей, плюс рамка"; row 2 adds "исход не определён — 1" (sum 259) and success 1 counts it; З separates W-353 (no rigid templates or line ceilings -- big plan section 1е, "пределов строк и байт у документов фабрики нет") from "моё решение" on the document builder; row 1 reads t-9214's rules rows against the current RULES.
- F10: fixed: kept-fixed row cites P31; the reading is decided-myself 8, contradiction 3 points to it and question 3 stays on stops.
- F11: fixed: Б keeps a key in the existing table by its reader (a tool or hook), and adds who answers, raise permission, accept target.
- F12: fixed: Д maps project levels onto the pyramid rungs (P16, P19); a missing level is a question as in В.
- F13: fixed: phase 1 hands phases 2-4 the list of amends; each amend is edited by the phase owning its file.
- F14: fixed: success 3 covers every factory card (A18, A23 "не касается"); phase 1 takes the RULES line on the bug file.
- F15: fixed with a stale neighbour: decided-myself 6 now writes a sibling file `forge/specs/recon/20261208-spec-walk-rulings.md`, but phase 5 still says "столбец решения в инвентаризации заполнен" -> N3.

## New rulings
- ruling К (process thresholds): fit_with_fixes -- N4. Against PRINCIPLES: P31 kept (policy thresholds follow the project by the same knowledge road; loop caps are one rule for all). Against RULES: "never ... a retry" (Writing factory code) supports keeping loop caps; "Every form ... is a default" does not list loop caps, so keeping them is not a contradiction. Against the frame: AR-1 kept (they stay data rows). The premise "each has an exit that keeps what was done and names the rest" reproduces in the inventories: `fix_rounds_max` -> `to_report` (t-9214 A34 L12), `replay_rewrites_max` -> `no_replay` (t-9213 A25 edges), `follow_up_max` -> `stopped: unsettled` (t-9214 A28 a).
- ruling Л (foreign content size and encoding): fit_with_fixes -- N4 (the record half). RULES "a limit on the project's content" is a default; Л goes further (no refusal at all) and keeps a limit only for the factory's own record (a reference instead of a copy), which keeps AR-13/14 (record form owned by code). Against RULES (a gate never turns an unknown into a pass) and the kept-fixed "секреты" row: Л says unreadable content is "named and left to the executor" and says nothing about the safety filters. Scenario: a person's words in cp1251 hold a token. The UTF-8 regexes of `secret-patterns.yaml` (C1-5, read by the C4-5 `secrets` hook) do not match, the bytes are stored as they are, and a designer applying Л drops the refusal with no fail-closed step left before publication. -> N4.

## Fixes (none blocks the plan's hand-off to the owner)
- N1 (plan, kept-fixed table, content row): add "no money in repository files (P18)". blocks: no.
- N2 (plan, invariant list): add AR-1 (Д, К), AR-3 (Б), and P8 named for Ж; for Л, AR-15 (one secret table) as kept. blocks: no.
- N3 (plan, phases table, phase 5 row): "решения записаны в `20261208-spec-walk-rulings.md`" in place of "столбец решения в инвентаризации". blocks: no.
- N4 (plan, К and Л): К -- add the loop caps to "Что остаётся жёстким" with reason and door ("дверь подъёма есть", as the launch ceilings have: AR-9, P13). Л -- one sentence: content code could not read is stored and named, and counts as unknown for the secret and outward checks, which fail closed on publication (never a pass). It is refused at the outward door, never at the input. blocks: no.

## Class completeness
Walked: every F's neighbours in the diff (phases table, decided-myself list, contradictions, kept-fixed table, axis list, invariant list). Found the stale phase 5 row (N3). The К/Л seams also touch the kept-fixed table (N4) and the secret filter (N4).

## Other lines
- one road (Q12): fit -- Ж writes project knowledge before the run alike for both sides of a comparison; К's policy thresholds follow the one knowledge road.
- VARIETY: fit -- А no longer has code reading a foreign form; Л names what it could not read and does not block.
- probe: none -- plan gate, no new behaviour.

## Trail
- `git diff 803642b 5a0f455 -- <plan>` read whole (181 lines); plan at 5a0f455 copied to scratchpad and grepped (`столб` -> phase 5 row; `rulings` -> decided-myself 6).
- PRINCIPLES lines P8, P9, P13, P18, P20, P21, P26, P27, P31 read; frame grep AR-1, AR-3, AR-7, AR-9, AR-13/14; RULES grep (lines 12, 63, 71, 77, 79-81, 97).
- Inventory grep `follow_up_max|parallel_max|replay_rewrites_max|fix_rounds_max|262144|UTF-8|flaky` -> t-9211 C3-2, t-9212 A13, t-9213 A25 K8/amends/edges, A26, t-9214 A28 (a)(c), A34.
- Spec grep `secret-patterns` -> part2 C1-5 (one table, fail closed), part3b, part4-2; `non-UTF-8` sites in part2/part3.
- Big plan: line with W-353 (1е, "пределов строк и байт ... нет"); "Порядок фаз" row 8 "Ночь, сбор, числа".
