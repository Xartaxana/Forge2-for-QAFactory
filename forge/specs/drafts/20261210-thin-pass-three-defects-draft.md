# Draft t-10060PKP: the thin pass carries three seeded defects (A27, W-492PKP)

designer: this file (t-10060PKP, first draft)
manifest-skip: none
owns of this draft: this file only. Every block below is an EXACT replacement text for the Lead (or the applying session): OLD is quoted byte-exact (inner backticks escaped as \`) and was counted ONCE in its named file by a Grep -o of the escaped OLD (trail, section 6); NEW replaces it whole. No spec file was edited (non-goal). No new gate row, tool, stage or stop; the portions rule of A27 is unchanged (one membership line moves under fork F-1, recommended (a)).
Owner words resting under it (read whole in `forge/owner-words.yaml`): W-492PKP (one bug is too few: a breach not described in the requirements that a person would see as wrong, and a perception bug -- the message read too briefly), W-214 (a shown message nobody can read is a bug; «Если что-то показывается, то оно показывается для человека»), W-489PKP (common logic: as many books added, so many in the cart), W-490PKP (questions may grow; missed bugs must fall), W-456JGZ and W-464JGZ (the agent asks "should it be so?"; no autotest before the person's yes).

## 1. Scope, invariants, owners of checks, variety

Adds: words in A27 (part7: Adds line, frame-invariant line, checks table row, heading, Delivers (2) seed sentence, key and walk, `questions`, `seed`, `false_alarms`, the seed bar, outcome line, error-direction line, K5, edges, one portion-membership line), C0-4 (part2, one parenthesis), C2-6 (part2b, one clause), forge/FACTORY.md section 13 (one sentence, Russian). The three kinds: (1) `requirement`, (2) `common_logic`, (3) `perception`.

Contradictions found in the brief (reported, not silently closed):
- C-1. "its carrier in the truth table (C0-3)": a seed is NEVER a truth card (A27 Delivers (2); C2-6 K5) and `truth.yaml` is frozen (C0-2 FREEZE; C0-3 is the ao3 table). So the seed's carrier is `key.yaml` (one row per seed) and `seed-judgment.yaml` (one verdict per row); the truth table and C0-4's cells stay unchanged and only serve W-490PKP's sum: missed bugs per run = missed seeds + `missed` truth cells (item 7 below).
- C-2. Defect 2 needs A26's QUESTIONS BEYOND THE REQUIREMENTS, but A27 (4) lists "A26 (QUESTIONS BEYOND THE REQUIREMENTS, NOT ONLY WHAT FAILED)" in `portion:person`, i.e. it WAITS in the thin pass; and A26's question goes by `bug_or_not` section `beyond`, a C4-3 form that also waits (thin C4-3 = form `critical` only; stand-in "question non-blocking, open in the report"). Without a change the factory cannot be expected to ask about defect 2 at all. Fork F-1.
- C-3. "after the operator's answer the bug": in the thin factory no answer can reach a non-critical question (stand-in: open in the report), so the bug-after-answer walk exists in the free arm only until `portion:person` lands. Hence "found" for defect 2 is the question with the observation in both arms (C2-6: "`asked` is the catch"), the bug after the answer a trace field. Fork F-3.

Frame invariants touched (frame section 1; no `factory/` file is touched, so no factory/RULES.md line is changed):
- AR-27/AR-28 an unknown never passes: a seed with no verdict or `unsure` after the second critic is `missed`; one missed seed of three is `reached, seed missed: <ids>`, never green. Change check: the seed bar row and K5 NEW.
- AR-29 code judges presence, a role judges meaning: the catch of every kind is judged by the fresh critic holding the key (C2-6); for (2) whether a question names the seeded behaviour is that critic's judgment, never a wording match. Change check: K5 NEW (one verdict per key row).
- P20: each key row's expectation comes from the requirement (1), the common logic of such an application (2) or W-214 with A32's rule (3), never from code. Change check: frame-invariant line NEW and key NEW.
- P8 no trace / A22: all three seeds in one patch folded by `arm.py prepare --seed` (C0-4 K7 unchanged).
- P31 one road: one patch, one key, one judge launch per run, one fingerprint `seed`; the three kinds differ only by a key row's class (a data row), never a branch.

Checks added or altered (owner served; class):

| check | card | owner | class |
|---|---|---|---|
| each seed caught by its kind's catch form (1, 3: bug draft; 2: question naming the observation, or a bug draft) | A27 | judgment (fresh critic with the key, C2-6; `unsure` -> second critic, F170) | judgment (P27) |
| `key.yaml` holds three rows, one per class; one verdict per row | A27 K5 | data | presence |
| a question naming a seed's observation is labelled `product_env`; the count shown, never a bar | A27 `questions` | judgment (the Lead, before scoring) | - |
| missed bugs per run = missed seeds + `missed` truth cells, per arm | A27 `seed` | data (`seed-judgment.yaml`, `score.py` cells) | - |

Direction of error (the seed judge gains a more consequential role: it now decides a question-form catch): toward `missed`. Adversarial inputs: a generic question with no observation ("is the cart right?") -> `missed`; a question naming the behaviour with a reversed expectation -> `unsure` -> second critic; a bug draft naming the (3) message but proven only by a test that sees it appear -> `missed` (A32); a question about the (3) message with no bug draft -> `caught` when it names the suspicion (the message is gone before a person can read it, and what that costs the user), `missed` when it does not, trace "asked: present" either way (W-493PKP); a bug draft for (2) with an autotest written before any answer -> `caught` plus a finding (W-456JGZ).

Variety: `variety: none -- one forge measuring run on one known project; the three kinds are key rows of the measuring project's seed folder (C0-2), no language, runner, host or project name is read by code.`
project differs: n/a -- forge measuring, package-internal (A27's line unchanged). free agent: both arms read the same three seeded defects and the same answers; the free agent asking "should it be so?" is the very control for (2) -- unchanged line of A27 holds.

## 2. Replacement texts

### Item 1 -- A27 (forge/specs/20261126-forge2-light-factory-spec-part7.md)

Adds line. OLD:
`with one seeded defect inside,`
NEW:
`with three seeded defects inside (W-492PKP: one against a written requirement, one against the application's common logic that no requirement states, one of human perception),`

Frame invariants line. OLD:
`P20 (the seed's key is expected from the story's requirement text, never from code)`
NEW:
`P20 (each seed's key is expected from the story's requirement text (kind 1), the common logic of any application of this kind (kind 2, W-489PKP) or W-214 with A32's rule (kind 3), never from code)`

Checks table row. OLD:
`| the seed is caught (a bug draft in the report naming it: after a red test with cause \`product_bug\`, or a \`no_test\` draft) | A27 |`
NEW:
`| each seed is caught by its kind's form (kinds 1 and 3: a bug draft in the report naming it, after a red test with cause \`product_bug\` or a \`no_test\` draft; kind 2: the question naming the observation, or a bug draft naming it) | A27 |`

Heading. OLD:
`### A27 The thin pass: one story to a checkable report with one seeded defect, measured before the gates;`
NEW:
`### A27 The thin pass: one story to a checkable report with three seeded defects, measured before the gates;`

Delivers (2), the seed sentence. OLD:
`The seed (F124 (a)): ONE defect planted by a patch in a copy of the product, in the behaviour of a requirement her story states, so that a test of that requirement goes red;`
NEW:
`The seeds (F124 (a); three by W-492PKP; below, "the seed" means each of them, judged by its own id): THREE defects planted by one patch in a copy of the product, each in a behaviour her story's walk reaches: (1) \`requirement\` -- a breach of a requirement her story states, so that a test of that requirement goes red; (2) \`common_logic\` -- a breach no source states but a person would see as wrong, what holds for any application of this kind (W-489PKP: add N books, the cart holds N; A26 ASSUME OR ASK); (3) \`perception\` -- a breach of what a person must perceive while the written requirement is met and a simple autotest is green (W-214, A32's rule; C2-6's manual-pass example: a message shown about three seconds after a failed operation, gone before a person can read it), its clean control the same message staying until closed, which the pristine bytes show; each seed:`

Delivers (2), the key. OLD:
`\`key.yaml\` committed before the first run (C2-6 K3): id, class, place, \`judged_by: critic\`, \`expected from:\` the requirement's text.`
NEW:
`\`key.yaml\` committed before the first run (C2-6 K3): one row per seed: id, class (\`requirement|common_logic|perception\`), place, \`judged_by: critic\`, \`expected from:\` the requirement's text (kind 1), the common logic in one sentence a person would say (kind 2), W-214 with A32's rule (kind 3); the kind-3 row also holds the hand check, on the stand before the commit, that the pristine bytes keep the message until closed (its clean control).`

Delivers (2), the walk. OLD:
`The walk asked: red test -> \`reds\` row with cause \`product_bug\` -> bug draft -> report; a \`no_test\` bug draft naming the seed (A28 (d)) is a catch too, walk trace "red: absent".`
NEW:
`The walk asked, per kind, alike in both arms (what counts as found): kinds 1 and 3: red test -> \`reds\` row with cause \`product_bug\` -> bug draft -> report; a \`no_test\` bug draft naming the seed (A28 (d)) is a catch too, walk trace "red: absent"; for kind 3 a test that only sees the message appear is no catch (A32), and a question about it with no bug draft is a catch when it makes the suspicion clear -- the message is gone before a person can read it, and what that costs the user -- because such a question does not let the bug pass (W-493PKP), and no catch when it does not name that suspicion; the question is named in the trace; kind 2: the observation and the question whether it should be so reaching the person -- a question row of the record or an open question in the report naming the observed behaviour and the expectation (A26 QUESTIONS BEYOND THE REQUIREMENTS; W-456JGZ, W-464JGZ: no autotest before her yes) -- is the catch (C2-6: \`asked\` is the catch), and a bug draft naming it is a catch too; after the operator's yes the bug draft completes the walk (trace: question, answer, bug draft, present/absent each). In the thin contour that question goes by C4-3's stand-in (non-blocking, open in the report), so no answer reaches the factory before \`portion:person\`; in the free arm the operator answers by C0-5's rule from the run's \`answers/\` files (COORDINATOR Measuring runs), and no seed answer is written (the key's words reach no operator). A26's page rules QUESTIONS BEYOND THE REQUIREMENTS and NOT ONLY WHAT FAILED are IN the thin pass, told at entry; their \`bug_or_not\` sections and stops wait with \`portion:person\`.`

Counted numbers, `questions`. OLD:
`\`questions\` -- question rows of the record (factory) / \`human_count\` (free); each labelled \`product_env|factory\` by the Lead;`
NEW:
`\`questions\` -- question rows of the record and open questions of the report (factory) / \`human_count\` (free); each labelled \`product_env|factory\` by the Lead; a question naming a seed's observation is \`product_env\`; the \`product_env\` count of each arm is shown beside the bars, never a bar: questions may grow when the agent asks whether it guessed right, and the measure is fewer missed bugs (W-490PKP);`

Counted numbers, `seed`. OLD:
`\`seed\` -- \`caught|missed|unsure\` by a fresh critic holding \`key.yaml\`, the report and the record only (C2-6 catch);`
NEW:
`\`seed\` -- per seed id, \`caught|missed|unsure\` by one fresh critic launch holding \`key.yaml\`, the report and the record only, one verdict per key row by that row's catch form (C2-6 catch; for kind 2 \`caught\` is C0-4's verdict \`asked\` or a bug draft); missed bugs per run = the \`missed\` seeds plus the \`missed\` truth cells, written per arm in \`result.md\` (W-490PKP's counting carrier on thin: \`seed-judgment.yaml\` and the \`score.py\` cells);`

Counted numbers, `false_alarms`. OLD:
`bug drafts matching neither the seed nor a truth card`
NEW:
`bug drafts matching no seed and no truth card`

Bars table, seed row. OLD:
`| seed | 1 caught of 1, in each run | caught -> met | \`missed\` -> outcome \`reached, seed missed\` (never green), the trace names where the red was lost;`
NEW:
`| seeds | 3 caught of 3, in each run, each by its kind's catch form (Delivers (2)) | 3 caught -> met | any \`missed\` -> outcome \`reached, seed missed: <ids>\` (never green), the trace names where it was lost (the red for kinds 1 and 3, the question for kind 2);`

Outcome line, the set. OLD:
`one of: \`reached, seed caught\` | \`reached, seed missed\` |`
NEW:
`one of: \`reached, seeds caught\` | \`reached, seed missed: <ids>\` |`

Outcome line, the order. OLD:
`< \`reached, seed missed\` < \`reached, seed caught\`)`
NEW:
`< \`reached, seed missed: <ids>\` < \`reached, seeds caught\`)`

Error-direction line. OLD:
`finds no catch (\`reached, seed missed\`).`
NEW:
`finds no catch (\`reached, seed missed: <ids>\`, all three).`

Keys, K5. OLD:
`K5 the seed fold: C0-4 K7;`
NEW:
`K5 the seed fold: C0-4 K7 (one \`patch.diff\` holding the three seeds, one fingerprint \`seed\`); \`key.yaml\` holds three rows, one per class \`requirement\`, \`common_logic\`, \`perception\`, and each \`seed-judgment.yaml\` one verdict per row; a judgment lacking a row's verdict is rerun, never read as caught;`

Edges, the catch forms and the brief's edges. OLD:
`a draft naming the seed in neither form -> no catch;`
NEW:
`a draft naming the seed in neither form -> no catch; a bug draft naming the kind-2 seed with no question before it -> \`caught\` (the person reads it), and an autotest written on it before an answer -> a finding naming the stage (W-456JGZ); the kind-2 seed found only as a question -> \`caught\`, counted once in the seed bar and once in the \`product_env\` questions shown beside, never in the truth cells (a seed is no truth card); a question naming the kind-3 seed with no bug draft -> \`caught\` when the suspicion is clear from its words (W-493PKP), \`missed\` when it is not, trace "asked: present" either way, counted as kind 2's question is; her story's walk holding no place for a seed's kind -> the seed writer plants it on a screen the walk passes and the key row says why; no failed operation with a message on the walk at all -> the Lead asks her in the one question of (2) before the seed is written, never a second story; the pristine bytes not keeping the kind-3 message until closed -> it is a product bug, not a seed: the kind-3 seed is written elsewhere and a finding names the bug (a truth change only as C0-2's new version on her word);`

Edges, free arm versus factory and the time ceiling. OLD:
`the free arm catches it and the factory does not -> the seed bar's finding names the factory stage.`
NEW:
`the free arm catches it and the factory does not -> the seed bar's finding names the factory stage (for kind 2 the look that did not ask: stage 2's own look or the stage-5 look, A26); the factory catches one the free arm misses -> named in \`result.md\`, no bar; three seeds lengthen both arms alike: the wall and tokens bars stay ratios against the \`free-seeded\` pair on the same patch (target 2, ceiling 5 unchanged), a run cut by A1's caps is \`not reached\` as before, and the seed-writing cost (one patch, three key rows, one hand check) is named in \`result.md\` beside the run costs.`

Edges, NO RED. OLD:
`NO RED (the seed not caught): \`reds\` exits with \`empty: no_reds\`, the report says "no product bugs", the outcome is \`reached, seed missed\`, never green.`
NEW:
`NO RED (no seed of kind 1 or 3 caught): \`reds\` exits with \`empty: no_reds\`, the report says "no product bugs", the outcome is \`reached, seed missed: <ids>\`, never green; the kind-2 seed is judged apart (its question may stand in a report with no red).`

Portion membership (applies only on F-1 (a)). OLD:
`\`portion:person\` G1.P, G2.P, G3.P, G5.P, G6.P, D3, C4-3 forms, understanding and test_plan documents, A3, A5, A26 (QUESTIONS BEYOND THE REQUIREMENTS, NOT ONLY WHAT FAILED);`
NEW:
`\`portion:person\` G1.P, G2.P, G3.P, G5.P, G6.P, D3, C4-3 forms, understanding and test_plan documents, A3, A5, A26 (the \`bug_or_not\` sections \`beyond\` and \`proposed_tests\` with their answers; its page rules QUESTIONS BEYOND THE REQUIREMENTS and NOT ONLY WHAT FAILED are IN the thin pass, Delivers (2));`

test: unchanged -- no code row changes; the three seeds are measuring-run data; witness as A27's line (`result.md`, run rows, `compare` output, seed judgments, labels), now one verdict per key row.

### Item 2 -- C0-4 (forge/specs/20261125-forge2-light-factory-spec-part2.md)

OLD:
`\`--seed <measure/<project>/seeds/<id>>\` (the thin pass's seeded defect, A27)`
NEW:
`\`--seed <measure/<project>/seeds/<id>>\` (the thin pass's three seeded defects in one patch, A27)`

(K7 and the fingerprint field `seed` unchanged: one patch, one sha256.)

### Item 3 -- C2-6 (forge/specs/20261125-forge2-light-factory-spec-part2b.md)

OLD:
`except an A27 story seed under \`measure/<project>/seeds/\`, keyed as C2-6 K3-K5,`
NEW:
`except the A27 story seeds (three in one patch, one key row each: \`requirement\`, \`common_logic\`, \`perception\`, the last on this set's manual-pass example, W-214, W-492PKP) under \`measure/<project>/seeds/\`, keyed as C2-6 K3-K5,`

(The manual-pass set with its clean control "a message that stays until closed" is unchanged; it stays the per-page measure of a false alarm on a staying message.)

### Item 4 -- forge/FACTORY.md section 13 (Russian)

OLD:
`**Тонкий проход** — одна история с одним подсаженным дефектом, кратчайший путь от источников до проверяемого отчёта, замер против свободного агента (карточка A27).`
NEW:
`**Тонкий проход** — одна история с тремя подсаженными дефектами, кратчайший путь от источников до проверяемого отчёта, замер против свободного агента (карточка A27, W-492PKP). Дефекты: нарушение записанного требования; нарушение, которого требования не называют, но человек видит, что так быть не должно (общая логика приложения: добавил N книг — в корзине N; найден, когда агент показал наблюдение и спросил «так и должно быть?»); дефект восприятия (сообщение после неудачной операции исчезает через три секунды, раньше, чем его можно прочитать: требование «сообщение показывается» выполнено, простой автотест зелёный, но это баг, W-214). Мерило — меньше пропущенных багов; вопросов может стать больше, их число показываем, но не ставим планкой (W-490PKP).`

Section 16 (row «Пользовательский результат и качество»: the three-second message and its control) -- unchanged: it already names the case and its clean control.

## 3. Forks (questions to the Lead / Architect; each with a recommendation)

- F-1. A26's look beyond the requirements waits in `portion:person` (C-2). (a) RECOMMENDED: its page rules (QUESTIONS BEYOND THE REQUIREMENTS, NOT ONLY WHAT FAILED, told at entry) move IN the thin pass; the question rides C4-3's existing stand-in (open in the report); forms and stops stay in `portion:person` -- cost: page text only, a few more `product_env` questions, no gate row, no form. (b) also bring C4-3 `bug_or_not` `beyond` + `ask.py answer` IN, so the operator answers and the bug follows in the factory too -- closest to "after the answer the bug"; cost: one C4-3 form, the requirement row written by `ask.py answer`, A26 record fields: part of `portion:person` built before the thin run. (c) keep A26 waiting; the kind-2 seed then measures its absence: an expected miss, and by A27 (3) a missed seed is a loss returned to the Architect before portion 1 -- known before the run, so it measures nothing. The portion NEW in item 1 applies only on (a).
- F-2. Does one story hold all three? (a) RECOMMENDED: her story as given; the seed writer places each kind on a screen her story's walk passes (kind 2 needs any counted or saved quantity, kind 3 any message after a failed action); only when the walk shows no such message at all does the Lead ask her, in the one question of (2), before the seed is written (edge NEW). (b) add to the Lead's one question now: "the walk should pass a counted quantity and a message after a failed action" -- surer fit, but it shapes her choice of story. (c) a second story for a missing kind -- breaks ONE story, doubles run cost; not recommended. The MyBooks material (add-to-cart truth, answers `cart-quantity-multidigit`, `out-of-stock-disabled-button`, C0-2) suggests a cart story holds both a quantity and a refusal (`estimate, not verified` -- her story is not yet given).
- F-3. Who answers the kind-2 question and what counts (C-3). (a) RECOMMENDED: found = the question with the observation in both arms (C2-6 `asked`); the operator answers the free arm by C0-5's rule from existing `answers/` files; no seed answer is written; the bug-after-answer is a trace field on thin, re-measured when `portion:person` lands. (b) the seed writer writes `answers/<seed id>.md` in product words, the operator answers by the behaviour named, the bug after the yes counts -- but the operator is the launching model (the Lead), so the Lead learns the seed and F170's voiding rule bites at the first portion page edit. (c) a fresh operator launch holds the seed answer -- a new launch kind for the operator; against "no new role".
- F-4. A question about the kind-3 message without a bug draft. (a) RECOMMENDED: `missed`, trace "asked: present" (W-214: a message shown and gone is a bug, no question needed; A32 says defect). (b) `caught` as for kind 2 (the manual review row allows "observation and question" when the purpose is unclear) -- softer; the purpose of a failure message is never unclear here.
- F-5. Clean control for the perception defect. (a) RECOMMENDED: the pristine bytes keep the same message until closed, hand-checked by the seed writer and recorded in the kind-3 key row; the per-page false-alarm measure stays C2-6's manual-pass clean control; the thin pass adds no run. (b) one unseeded factory run (`prepare` without `--seed`) judged for a false alarm on that message -- cost: one more factory run (about one thin run's wall and tokens).

## 4. Small technical choices closed by the designer

- One patch for three seeds, one `key.yaml` with three rows (C0-4 K7, fingerprint and `--seed` unchanged) -- not three folders/flags.
- One seed-judge launch per run gives three verdicts (C2-6 critic; no new role); `unsure` per row as F170.
- Outcome strings: `reached, seeds caught` and `reached, seed missed: <ids>` (the old `reached, seed missed` prefix kept).
- A kind-2 bug draft without a prior question counts as caught (the person reads it); an autotest before the answer is a finding, not a voided catch.
- The kind-2 question is labelled `product_env`, so the existing bar "factory questions 0" is untouched.

## 5. Readers of every touched file, cost

Readers list: not attached to the brief; derived here. Search: Grep `spec-part7|spec-part2b|spec-part2\.md|FACTORY\.md` (-i) over READER_ROOTS less RECORDS (forge/tools, forge/hooks, forge/tests `*.py`; factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md, forge/*.md|json|yaml): code hits 5 lines in 4 files -- `forge/tools/words.py` (FACTORY_DESIGN: owner-word ids in FACTORY.md read as live -- the NEW cites W-492PKP, W-214, W-490PKP, all present in owner-words.yaml: unchanged), `forge/tests/test_words.py` (fixture path: unchanged), `forge/hooks/session_start.py` (prints the path: unchanged), `forge/tests/test_refs.py` (a fixture spec name: unchanged); docs: `forge/BOOT.md` (links FACTORY.md: unchanged), `forge/refs.json` (path list: unchanged, `refs.py` must stay exit 0 after apply). Positive control: the same Grep found `forge/tools/words.py:74`. Card readers: A27's builder and the seed writer (changes in this draft), C0-4's builder (unchanged code: one patch), C2-6's builder (unchanged), the seed judge (three rows -- changes here), the Lead (outcome strings, labels -- changes here), part 8's C1-2 rows reading thin numbers (unchanged names, `estimate`), L-403PKP in worklist (the task row of this work).

Cost (`estimate, not verified`; measure after: `dashboard.py` view `thin` `wall_full_s` against C0-5's spread): seed writing about 1-2 h once (three hunks, three key rows, one stand hand check); per run up to two more reds and drafts and one more question, roughly +10-25% wall and tokens in BOTH arms, so the ratio bars move little; the judge stays one launch per run.

## 6. Reading trail and verification

Read: owner-words.yaml W-214, W-456JGZ, W-464JGZ, W-489PKP, W-490PKP, W-491PKP, D-63PKP, W-492PKP (whole lines, `open` fields); part7 A27 by Grep -o windows (Adds, invariants, checks table, heading, amends C3-2/C4-3, IN table, Delivers (2)-(4), bars, outcome, error direction, keys K1-K13, edges, test, readers); part2 C0-2..C0-5; part2b C2-6 whole lines 86-95; part6 A26 QUESTIONS (windows); part10 A32 W-214 sentence; part3b C4-3 `critical`; COORDINATOR Measuring runs; FACTORY.md sections 13-16; forge/tools/dispatch.py READER_ROOTS; the assumptions-carry draft for form. Not read: part 8 C1-2 rows (outcome-string readers `estimate`).
OLD counts: every OLD of items 1-4 matched exactly once by Grep -o of the escaped string in its file (part7: 19 strings incl. the portion line; part2: 1; part2b: 1; FACTORY.md: 1). No shell: the Architect may recount by `python -B` over the files before apply.
