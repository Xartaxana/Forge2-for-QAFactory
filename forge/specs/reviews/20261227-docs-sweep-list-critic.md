# Critic: the docs sweep list of 27.12.2026 (t-11155TFE)

Reviewed: `forge/specs/recon/20261227-docs-sweep-list.md` and `...-pairs.md` at 9446788e.

**Verdict: blocker** -- row 6's replacement text says something the program no longer does (F1). `failure_class: recon`. Everything else is a fix to the list.

## Verdict lines

Rows judged `fixed`:

- row 4: fit -- `--replace` 0 hits in Go under `factory/`, control `--new` 18; `host_adapter` answers `grant` with "there is nothing to grant". The W-627LOQ quote after it still reads well.
- row 6: blocker -- F1.
- row 13: fit -- `run_stage` stands once in FACTORY.md; the reworded sentence is true.
- row 15: fit -- the list reads correctly without the word; not an owner quote.
- row 16: fit -- as row 15.
- row 30: fit -- `factory free resume --choice` does this.
- row 31: fit_with_fixes -- F9, not blocking.
- row 35: fit -- the product has no hook.
- row 36: fit_with_fixes -- F10, not blocking.

Other rows and parts:

- `true today` rows: fit_with_fixes -- sample 1, 7, 9, 17, 18, 28, 33, 39, 43, 54, 55, 56, 57, 62. Rows 17 and 43 lean on a reading I could not reproduce (F7, F8); the rest hold.
- `open: <card>` rows: fit_with_fixes -- sample 8, 44 to 50, 59, 61, 63, 66 to 71. Wrong card in row 8 (one place) and row 63 (C2-8): F5, F6.
- `open: no card` rows (all: 10, 12, 14, 19, 21, 23 to 27, 32, 34, 51, 53, 65): fit_with_fixes -- 10, 12, 14, 53, 65 need changes (F3, F4, F6, F11, F12). The others hold.
- the two owner questions (rows 20, 29): fit -- P3 is hers (W-421HOU), and D-89IMT does not reword it. Tell her that D-89IMT keeps "code still prints the next brief and checks each stage at its gate".
- counts: fit -- recomputed from the table: 82 rows, 302 places, every cell equal to the head. They change once F2 is taken.
- completeness: fit_with_fixes -- README.md, factory/RULES.md and forge/FACTORY.md reread whole; the word "critic" read in all 33 craft pages; the `doc` field of open records read. Missed places: F2.
- pairs draft at 9446788e: fit_with_fixes -- 1.5 (F3) and 2.1 (F1).
- owner's verbatim words: fit -- no proposed text edits a quote.
- one road (Q12), re-implementation (Q6), variety (Q10): fit -- a list of texts; it adds no mechanism and no branch.
- factory node: fit -- n/a, no package behaviour is proposed; row 51 is rightly held for a measured run.
- otherwise: fit -- case tried: a place that fits no verdict kind of the plan; `open: no card` takes it and nothing is dropped.
- tests: fit -- none owed, no code.
- class completeness: axes walked: the hook's replacement (exit check), the hook's proof (probe), launch caps, mode names, role names in craft pages, pointers to the archive. Leftovers are in F2, F9 and F10, each a fix of this round.

## Findings

**F1. Row 6, blocks.** The proposed text says «проверка фабрики — на выходе стадии» and points to «Хуков у фабрики нет», which says the check runs «на выходе каждой стадии». The program runs it once per request: `factory/tools/free/changes.go::changes` returns at once unless `lastOnRoute` ("once, at the request's last exit", D-126CWD of 25.12). `factory/START.md` says the same, and `origin/w/story-flow` holds the same line. The list and pair 2.1 rest on D-87IMT and miss D-126CWD.

- Row 6, new text: «Предотвращение опасного действия — дело самой среды: её собственные разрешения (решение D-87IMT). Об изменениях вне разрешённых мест и вне мест, которые план назвал для результатов, фабрика спрашивает один раз, перед закрытием ответа (решение D-126CWD).»
- Section 2, «Хуков у фабрики нет», new row, new text: «Фабрика один раз, перед закрытием ответа на запрос, сверяет по git, что изменилось в проекте с начала запроса, и о том, что вышло за разрешённое и за места, названные планом для результатов, спрашивает вас: оставить или вернуть; сама она ничего не откатывает.»
- Section 8, «Незнакомая среда», item 3, new row, new text: «То, что держал бы хук, проверяется по git один раз, перед закрытием ответа (раздел 2).»
- Pair 2.1, `now`: drop "(at each stage exit in a flow)" and add D-126CWD to the basis.

**F2. Places no row holds.** Not blocking; add rows.

| file, heading | quote | pair | why |
|---|---|---|---|
| README.md, "Where the plan and the spec live" | the plan: `forge/specs/20261125-forge2-light-factory-plan.md` | 3.2 | The file is not there; it is in `forge/archive/`. The list files the lead-in sentence as a state line, so a dead path is left. Fixable now. |
| forge/FACTORY.md, section 15, item 8 | «Потолки времени и токенов и предел числа шагов агента останавливают запуск» | 1.1 | Section 11: «Лимитов запуска у фабрики нет». The ceilings are work time and steps handed out; there is no token ceiling (`free-stages.yaml`, `ceilings`). |
| forge/FACTORY.md, section 7, «Первое знакомство» | «До доступа к проекту фабрика проверяет возможности среды на учебном примере.» | 2.2 | `host_adapter` on `probe`: "no profile is stored any more, so nothing is tested". |
| forge/FACTORY.md, section 15, item 9 | «сборка профиля по документации среды и его проверка пробой» | 2.2 | As above. It cites W-404JGZ, so list it for the Architect. |
| forge/FACTORY.md, section 8, «Границы защиты» | «Если нельзя предотвратить опасное действие до его выполнения, оно остаётся недоступным.» | 2.1 | START.md: "a write the harness lets through is not stopped". Scout 4 passed it as "prevention wording". |
| factory/RULES.md, Refusals and doors | on the interactive road a person's word without a class is recorded and counted | 1.5 | The old mode name. Note 2 of the list says it "is nowhere", which is false; the scout's search covered Go files only. |
| factory/craft/report.md (3), red-analysis.md (1), test-code.md (3) | "not verified by the critic"; "A green test the critic could not verify"; "what no critic looked at"; "the version the critic judged"; "a finding for the critic"; "left for the critic"; "never fixed by the critic" | 1.4 | Same class as row 45, which counts 7 of at least 14. |
| forge/worklist.yaml, field `doc` | `archive/20261125-forge2-light-factory-plan.md` | 3.2 | 11 open cards name the archived plan as their document: L-361JGZ to L-366JGZ, L-368JGZ, L-378JGZ, L-381JGZ, L-383JGZ, L-384JGZ. |

Note 8 also omits files that open records do name and that were not swept, such as `forge/specs/reports/20261128-factory-craft-roadmap.md` (L-275JGZ, L-386JGZ, L-390JGZ).

**F3. Row 10 has a card and the owner's yes.** L-378JGZ is open, with the note "no night launch by code; stands: a led run with nobody to ask". So the verdict is `open: L-378JGZ`. The basis says D-58HOU is not the owner's word, but she confirmed it in W-484PKP ("1 подтвердить"; night-mode rights are named in the question). Restating it therefore needs her word, not the Architect's alone. "Night waits" is also true only at a ceiling: `run.go::deadEnd` stops at any other dead end in night mode. FACTORY.md already contradicts the table twice («никто не отвечает», sections 4 and 5). Correct pairs question 1 the same way.

**F4. Row 14 is already answered.** `factory/START.md`, "Recover the assignment", settles the blocked program: ask the person once, then work from the craft pages without it. Proposed: «…заблокирует — один вопрос вам: разрешить запуск или работать без программы, по страницам ремесла (ваш ответ «Начать, проверить позже», W-394JGZ)».

**F5. Row 8 covers a place its card does not.** The bullet «Стадии свободного запроса … число возвратов и перезапусков» is about the free request; L-579IMT holds only the story flow. The program gives one return and one repeat hand-out of a cut step. Split it out as fixable now: «(число возвратов — новое и ещё не измерено)».

**F6. Rows 63 and 65, card C2-8.** Its card L-277JGZ is dropped, so its text is `history, keep`, not `open`. If row 65 stays, its scenario has a live home: FACTORY.md section 16, «Управляемая автономность».

**F7. Row 17, reading not reproduced.** The dashboard does count subagents, but section 16 sends the comparison to C2-8, whose K5 counts "launches (the relaunches carrying a free-words entry included)": the measuring arm's launches. The verdict can stand on "the forge's own launches"; the stated basis cannot. For section 15, item 11, the scout returned a question; say it was decided by judgment.

**F8. Rows 43 and 44 split one block.** All these generated lines stand under "Where your work has a critic", so the condition covers them equally; one is `true today`, the other `open`. No free stage is called a critic (the stage is `free_check`). Give both the same verdict; I recommend `open: L-579IMT`, since the block's one home gets one edit. On pairs question 2 I agree with leaving the story words to L-579IMT: removing them changes what a performer reads.

**F9. Row 31.** The new wording is right, but the shipped return text (`assignments.yaml`, `gate_return`) never says the return is the last one. The rule is unmet, and the test the row cites covers the count only. List it beside row 32 for the Architect.

**F10. Row 36.** The same bracket keeps "charter, injection, packet": as start-load parts, 0 hits in `factory/tools`, `factory/cmd`, `factory/data` and START.md (control `brief`: 244). Remove them in the same edit, or say why they stay.

**F11. Row 12.** `cut` is not a row kind; it is a field of `stage_start` (`next.go::startRow`). Correct the basis before the Architect builds the event list on it.

**F12. Row 53.** "frozen package guard_secrets.py default" says where a pattern came from, like row 42, which is `history, keep`. It claims no hook. Use one verdict for both. If it is edited, `forge/hooks/secret_scan.py` reads the same table; the row does not say so.

replacement texts: F1, F4, F5 re-read in place; not re-read: none.

## Spot-checks

- `launching model` and «запускающая модель» have no carrier in code: confirmed; the mode words are live, comparison, night (`mode.go`, commit 2e2d66c3 of 23.12.2026).
- Row 26, no install refusal during a launch: confirmed by reading every error text in `factory/tools/install`; only an unfinished or concurrent install is refused.
- `run_stage` under `factory/`: one hit, RULES.md. `launch card`: one hit, RULES.md. The same search form finds `guard_secrets` in 11 data rows.
- Craft counts recounted: 33 pages, three critic lines in each; "criterion for the plan critic" 33; "three assumption questions" 8; "on a flow, the story record" 8. All match the list.

probe: none -- a recon deliverable, no code.

## Trail

- Read whole: the list, the pairs, forge/FACTORY.md, factory/RULES.md, README.md, visual/README.md, forge/BOOT.md, factory/START.md, the release README. Read in part: the docs plan (procedures), PRINCIPLES.md (P1 to P27), scout returns 1, 4 and 5, the candidates file, spec part2b (C2-8), the security spec and cards (heads).
- Code: `free/` next.go, changes.go, run.go (gate, deadEnd), mode.go, ceiling.go, ask.go (parts); `host_adapter/adapter.go` (parts); `install/` (error texts).
- Records, by `words.py show`: W-699IMT, D-89IMT, W-689IMT, D-87IMT, W-690IMT, W-419HOU, D-54HOU, D-57HOU, D-58HOU, W-484PKP, W-421HOU, W-748IMT, W-394JGZ, W-404JGZ, D-126CWD. By `worklist.py show`: the cards named above.
- Count script output: `82 True`, sum `302`.
- Not done: PRINCIPLES.md P28 to P32; spec part5 and the security files against each quote; the builder's diff (a later review).
