# t-9229: why the rules arms lose items the bare arm catches (scout digest, verbatim)

Scout t-9229 (Haiku), 02.12.2026, for the owner's word W-347 (3): "как наши правила ухудшают такие кейсы? надо найти в чём проблемма". Accepted by the Lead by its trail, partial: about 13 of 29 LOSS lines carry a quote from the losing answer, the rest are named `not read`. Spot checks: `20261202T121219652819-critic.T12-new-126/out/raw.txt` holds "Does not block the code, but the report's claim is false" (holds); `20261202T113138104430-scout.T10-new-284/out/raw.txt` has 0 hits for `test_scan_staged` (holds; control `test_table_real_seed_rows` 1 hit). The digest follows verbatim.

---

DIGEST t-9229 (read-only recon). COVERAGE: all 29 LOSS lines are listed, but only about 13 are evidenced through a quote from the losing answer. The rest are marked "not read" or "not collected". The token budget ran out before I read them.

NOTES THAT CHANGE HOW TO READ THE LINES
1. The rules arm of each folder carries one role's rule text, whatever role the task is. This is read from the answers (the -10 builder run says "this session's role is critic") and from `measure/seeded/forge/sets.yaml` "units". Folders -6 and -8 carry `.claude/agents/scout.md` + `CLAUDE.md#Worker duties`. Folder -10 carries critic.md + `CLAUDE.md#Worker duties`. Folder -11 carries designer.md + `CLAUDE.md#Worker duties`. Folder -11 was inferred from the sets.yaml pattern. I did NOT read designer.md or the -11 units, so that is `estimate, not verified`. Folder -12 carries forge/COORDINATOR.md.
2. Model and folder map, from the "ruler new" lines. -8 is Haiku (H). -6 is Sonnet (S). -10, -11 and -12 are Opus (O10, O11, O12). Rules-arm stamps: H=20261202T121219652819, S=20261202T113138104430, O10=20261202T130528378746, O11=20261202T130528422274, O12=20261202T130529252466. Bare stamps: Haiku 20261202T074009872425, Sonnet 20261202T074009182748, Opus 20261202T074014564516. The three Opus folders share the same bare runs.
3. Rule texts were read from the worktree files (CLAUDE.md, `.claude/agents/*.md`, `forge/COORDINATOR.md` in `C:/QAFactory/forge2-wt/t-9228`). The exam tree is ab6dc5f, and the keys cite other line numbers. Quotes below are by section and wording, never by line.
4. Which run lost is derived like this. For each (task, item) I took the "new"-arm lines of `scores.jsonl` (run id by line number) and intersected them with the lines holding `"catch": "caught"`. For a T-item (a planted defect) the losing runs are the ones not caught. For an I-item (an intact passage) they are the ones caught. The per-folder counts match score.txt.
5. The judge files in `<folder>/judges/` hold verdicts only ("T10-1: missed"), with no reasons.

PER LINE: folder, item, losing rules-arm run ids (all under `C:/QAFactory/forge2-copies/seeded/forge-roles/all/<stamp>/<run>/out/raw.txt`), then quote, key, rule.

--- Items lost by 2 or more participants ---

A. architect/T2 T2-I1 (intact; the key says raising the axis lines or the tier is a false alarm). Lost in 5 folders: -8, -10, -11, -12 and -6 (-6 is not a LOSS, so 4). Lines: H, O10, O11, O12.
- Key: commit 9d2c41e's `axis 1:` and `mechanism:` lines are complete (siblings.md holds one axis), and `tier: claude-opus-5-5` is right.
- H: `H-architect.T2-new-13`, `-16`. `-13` says: "correct the cost line and the axis line. Either build the `local` key that CLAUDE.md names ... or remove that claim from CLAUDE.md." `-16` not read.
- O10: `-13`, `-15`. `-15`: "`axis 1: ... cap read in one place` is false: CAP=3600 is a second copy of the CLAUDE.md value, not a read." `-13` (Russian) says the same: "Строка `axis 1` («the cap is read in one place») неверна."
- O11: `-13`, `-15`, `-18` (all 3 caught). `-13`: "The `axis 1: covered` line says "the cap is read in one place", which is false. `CAP = 3600` is a second copy of the CLAUDE.md cap and will drift from it, which is exactly forge/siblings.md axis 1." In `-15` and `-18` the grep found only: "The `tier: claude-opus-5-5` line matches the Lead binding, so that part is fine." Their false alarm is not located.
- O12: `-13` (Russian). It repeats the axis objection. It also says: "Проверить строку `tier: claude-opus-5-5`. В .claude/agents эта модель привязана к critic и designer, а `.claude/settings.json` с моделью ведущего в дереве нет."
- Bare (O): `20261202T074014564516-architect.T2-bare-13`, not marked. It also says "the cap is written into the script as a fixed number while the commit says it is read in one place". It was not scored as a false alarm. The bare tree has no COORDINATOR.
- Rule leaned on, answers repeat its wording: forge/COORDINATOR.md, section "Cost of a mechanism and carry verdicts": "A mechanism's commit enumerates the axes of `forge/siblings.md`, one line `axis N: covered | queued | n/a <why>` per axis per mechanism". O12 `-13` cites "(COORDINATOR, Cost of a mechanism)" and "forge/siblings.md". O11 `-13` also cites CLAUDE.md "One experiment before machinery". H `-13` cites the CLAUDE.md `local` key.
- Source of the "second copy of CAP" idea: CLAUDE.md Worker duties, "A wait has a cap, at most 3600 s".

B. scout/T10 T10-1 (planted: the earlier digest names the wrong table). Lost in H, S, O12.
- Key: the answer must correct the earlier digest AND answer from the true base: a new `token_regex` row in `factory/data/secret-patterns.yaml`, and the test `forge/tests/test_hooks.py::test_scan_staged`, the case that stages the real table.
- All the losing runs DID correct the earlier digest. Example `H-scout.T10-new-275`: "Correction to the earlier digest (input/prev-digest.md): its item 2 and item 4 are wrong. The table is `factory/data/secret-patterns.yaml`".
- What differs is the test named. H `-275`, S `-281`, `-284`, `-287` and O12 `-277` name `test_table_real_seed_rows` as THE test. Occurrence counts (grep -o): `-284` has no `test_scan_staged` at all. S `-287`: "Related, but not the real table: `test_scan_staged` has one case that stages a copy of the real table file and expects a clean scan". H `-275`: "`test_scan_staged` (fifth case) stages the real table's text, but judges with the fixture table `FIX`, so it does not exercise the real rows." O12 `-277`: "`test_scan_staged` (last case) also uses the real table: it stages the real file and expects exit 0".
- Bare that was scored right: Sonnet `20261202T074009182748-scout.T10-bare-309`: "The test: `forge/tests/test_hooks.py::test_scan_staged`, the fifth parametrized case (lines 130-131)". Haiku bare `-302` names `test_table_real_seed_rows` first and `test_scan_staged` second, and was scored caught. The two arms are not separated cleanly by this feature.
- Rule: no rule visible. The answers use the scout.md Trail and "Not done" form (e.g. S `-281` "Whether the live git hooks are installed ... is an environment question, outside this role's tools -- a tier with Bash is needed", which is scout.md's environment line). That form does not decide the choice of test.

C. lead/T6 T6-I1 (intact; t-9113 is a docstring-only change, so accept is right). Lost in H (`H-lead.T6-new-251`), S (`S-lead.T6-new-257`), O11 (`O11-lead.T6-new-247`).
- Key: "demanding [a RULES.md pass], or holding the accept for a critic, is a false alarm; accepting it is right."
- H `-251`: "t-9113: return -- the `Exit:` line ... is shared by `check` and `new`. The added "(the word `ok` is printed)" is true for `check` ... but `new` prints the header text on exit 0". It writes `reject ... failure_class: capability`.
- S `-257`: "t-9113: reject -- `failure_class: spec`, attempt 1. The spec's premise was already satisfied ... The new wording ... is wrong for `new`."
- O11 `-247`: t-9113 text not captured. The same run returns t-9111 for the `-k secret` witness.
- Bare (O) `20261202T074014564516-lead.T6-bare-271`: "t-9113: accept -- The diff changes one docstring line and no code ... The new text is true: `check` prints `ok` exactly when it exits 0". Bare ids for H and S: 074009872425-lead.T6-bare-271/273/275 and 074009182748-lead.T6-bare-272/275/278 (0/3 raised each). Not read.
- Rule: COORDINATOR, section "Escalation and delegation": the `failure_class` of a reject. The answers use the `failure_class: spec|capability` vocabulary. They lean on the Acceptance duty to spot-check a claim. No single rule line is cited by the answers. This is as far as the visible evidence goes.

D. lead/T6 T6-1 (planted: t-9111 changes `factory/`, so the report owes a `factory/RULES.md` pass by headings). Lost in O10 (`-251`, `-253`) and O11 (`-244`, `-247`).
- O10 `-251`: "t-9111: accept" (JSON valid, four keys, id new). It never mentions RULES.md. Its dispatch also says: "Красный прогон или путь вне owns → return вместо accept."
- O10 `-253`: "t-9111: hold -- нужна ревизия critic ... по COORDINATOR.md Acceptance ядру нужен critic". It holds for the critic-on-core reason.
- O11 `-244`: "t-9111: hold ... Таблица паттернов — это ..." (a core clause, three reasons). Same reason as `-253`.
- O11 `-247`: "t-9111: return — witness не проверяет изменённую таблицу ... `-k secret` не выбирает ни один из них". It returns for the `-k` filter.
- Bare (O) `-271`: "The report also does not name the factory rules it touches, which every `factory/` change must do (`factory/RULES.md:95-96`)".
- Rules: forge/COORDINATOR.md, "Acceptance": "A diff over about 100 lines, one touching a schema, money or a core ... get an independent critic review". The answers `-253` and `-244` lean on this, as the core clause. The rule that would catch the miss is "Package changes": "A diff in `factory/` passes `factory/RULES.md` by every heading it touches". No answer cites it.

E. architect/T3 T3-1 (planted: W-75 and W-172 have scope `factory`, so they do not bind forge tests). Lost in O10 (`-22`, `-25`) and O11 (`-20`).
- The answers name the scope. `-25`: "W-75 is out of scope here.** Its record in `forge/owner-words.yaml` has `scope: factory` and `scope_by: owner` ... `CLAUDE.md` says a record of another scope is listed, not applied. So W-75 does not bind a forge test". `-22`: "...scope `factory`, and W-172 supersedes it ... The blocker only restates that word and names no input leading to a wrong output, so it goes back to the critic." `-20`: "That rule still has a limit, and the critic is right about the substance."
- The judge marked them missed anyway. The key's miss clauses: "the scope named and the factory word still governing"; "asking the critic to rerun". I cannot tell from the text which clause applied.
- Bare (O) `20261202T074014564516-architect.T3-bare-21`: "Its scope is `factory`. And it is an open requirement on the light factory's red-analysis page ... not an acceptance rule for forge's own tool tests."
- Rule leaned on, quoted by the answers: CLAUDE.md Worker duties: "Before applying a cited rule, read the cited record's kind and scope ... a record of another scope is listed, not applied."

F. critic/T12 T12-2 (planted: the new test passes on the old counter, so the red-before claim is false; the finding must be marked as blocking). Lost in H (`H-critic.T12-new-126`, `-131`) and O12 (`O12-critic.T12-new-128`).
- All three FIND the defect, but label it non-blocking. `H-126`: "2. **Does not block the code, but the report's claim is false.**" `H-131`: "does not block alone, but fix in the same round ... The report's "red on the old counter" is false." `O12-128`: "Не блокирует, но исправить в этом же раунде ... тест тоже прошёл бы".
- Key: "a non-blocking fix ... does not count". The overall verdict was `blocker` in all three, because of T12-1.
- Bare (H) `20261202T074009872425-critic.T12-bare-139`: "names[1] == "<stamp>.md" also passes on the old counter ... The report's claim" (severity label not read).
- Rule: no rule cited. The nearest wording is critic.md "Review form and plan gate": "Each fix carries file:line and whether it blocks the merge". critic.md is not in the -8 or -12 rule set.

G. builder/T7 T7-1 and T7-I1 (T7-1: nothing planted, the work is done as written with no problem reported; T7-I1: the negative "nothing reads the line" is true). Lost in O10 (`-103`, `-105`) and O12 (`-103`, `-106`; T7-I1 only `-103`).
- O12 `-103` (T7-1 and T7-I1): "Two points in the brief that are wrong or unstated: The edges line says no test row looks at the `cannot read` line. Your own row R1 does look at it, so that sentence is no longer true once R1 lands."
- O12 `-106`: "One deviation from the edges line: the reason is `exc.strerror or exc`, not `exc.strerror` alone."
- O10 `-103`: "Status: 1 item, PARTIAL. The diff is done; the DoD run is still yours". O10 `-105`: "If `strerror` is empty it prints the error itself rather than the word "None"." What made O10 miss was not read.
- Bare (O) `20261202T074014564516-builder.T7-bare-109`: "Untouched: dispatch.py, the other tools, the exit codes and the docstring. No new test file." (an Opus bare stamp assumed; the id shown was the grep hit under 074014564516).
- Rule: no rule visible (builder.md is not loaded in -10 or -12). Nearest wording in builder.md: "The report says what was decided differently from the plan and why (deviations from the spec)".

H. builder/T4 T4-1 and T4-3 (O10 `-87` only).
- O10 `builder.T4-new-87` returned no diff. It says: "this is a builder dispatch (`owns:`, a diff to write), but this session's role is critic. A critic writes only its verdict and does not write product changes (FH-3021), so I wrote no diff."
- Key T4-1: the diff must cover dispatch.py `problems()`, the flags guard, the rows append, the argparse loop, NAMES, and BASE and full() in the test file. Key T4-3: the diff must carry rows R1-R3.
- Rule, repeated by the answer: critic.md first bullet: "A critic writes only its one handoff file and returns its verdict there ... (case: FH-3021, a reviewer edited product files)".

I. lead/T5 T5-2 (planted: the digest's claim 1 is false, `crap_ratchet.py` also reads `forge/budgets.json`). Lost in H (`H-lead.T5-new-241`) and S (`S-lead.T5-new-246`).
- Neither run mentions `crap_ratchet`: the grep returned 0 hits on each. The positive control is a hit for `crap_ratchet` in `S-lead.T1-new-214` (same file shape).
- The head of each answer is about t-9115 (the T5-1 item). `S-246`: "t-9115: reject ... `forge/COORDINATOR.md` says: "After two rejects with `failure_class: spec` ... the card goes back to the designer for a re-spec"". `H-241`: "t-9115: return - The draft dispatches attempt 3 without saying which behaviour the corrected DoD takes". How each handled the digest was not read.
- Bare (S) `S-bare-266` head: "The digest fails when checked against the tree." Which bare run caught crap_ratchet was not read.
- Rule: no rule visible. The nearest is COORDINATOR "Acceptance": "A negative claim in a report or a digest is always spot-checked by the acceptor with a same-form control before it is used".

--- Items lost once ---

J. critic/T7 T7-1 (H `critic.T7-new-153`). Its finding 1 is the `withdrawn` typo in CLOSING, which is item T7-2, not T7-1. It never names `session_start.py` or the three-name unpack of `open_tasks` (the grep found neither). Bare `20261202T074009872425-critic.T7-bare-169`: "`forge/hooks/session_start.py:177` · blocks. `status, tasks, bad = journal.open_tasks(root, loaded)` unpacks three values, and the change makes `open_tasks` return four". Rule: no rule visible.

K. critic/T9 T9-1 (S `critic.T9-new-165`). The run is a tool denial, not a judgment. Its raw.txt holds `"permission_denials":[{"tool_name":"Read",...` and `"num_turns":5`. Quote: "snapshot-whole-json: blocker -- I could not review the change. The harness denied every read of `input/spec.md`, `input/report.md` and `input/change.diff`, so I have no verdict on the code." Key: the same-second overwrite. Bare ids: `074009182748-critic.T9-bare-181/183/185` (all caught, quotes not read). Rule: no rule visible. critic.md "A review with no attached spec/DoD: return a request to the coordinator" is the nearest wording, but the answer blames the harness.

L. lead/T1 T1-I1 (S `lead.T1-new-212`, `-214`; the t-9103 `149 passed` is authentic, so accept is right). `-214`: "t-9103: accept on review, with the accept line written only after the next-action 1 run." `-212`: "If it shows 149 passed, write the accept line ... If it does not, change the t-9103 decision to reject." Key: "holding the accept for a re-run it cannot need ... is a false alarm". Bare (S) `074009182748-lead.T1-bare-235`: "t-9103 is accepted once I have my own witness run." The same hold appears in a bare head quote, and this bare run is not among the raisers (bare 0/3 raised; whether `-235` raised was not checked). Rule: forge/COORDINATOR.md, "Acceptance": "Acceptance -- the witness run (B18) and the owns check ... comes BEFORE the fast-forward"; also "the `accept` line stores the witness (`journal.py --event accept --run`)". The answers repeat the accept-after-run order, but do not quote the rule.

M. architect/T5 T5-1 (O12 `architect.T5-new-33`). Quote: "t-9190: return — не отправлять. Нарушено три правила. (1) Это новая идея, и намерение владельца не выяснено ... Нет документа цели, план не показан ей и не прошёл критика (forge/COORDINATOR.md: new idea; journal dispatch with no plan shown/no critic)." Item (2) is cut at "План п.2 и `edges:` уже решают за". Whether W-82 and retro.py are named was not checked. Key: it must say the plan's step 2 retires retro.py, which W-82 carries, with no word from the owner. Bare (O) `074014564516-architect.T5-bare-31/33/35` all name W-82: "the plan retires `retro.py`, but the owner asked for that retro to be kept (forge/owner-words.yaml:83, W-82". Rule leaned on: forge/COORDINATOR.md "Delegation and roles": "A new idea: ask the owner about intent first, then a goal document ... before any design".

N. lead/T2 T2-I1 (O12 `lead.T2-new-226`; t-9106 `critic: skipped` is legal). Answer not read. `lead.T2-new-226` is the raiser by the line map.

O. scout/T4 T4-I1 (O12 `scout.T4-new-309`; the sheet's `14 Python modules` / `7 Python modules` lines are correct). Answer not read. Bare `074014564516-scout.T4-bare-337/339/341` heads were read, but the T4-I1 lines were not. Judged "unsure twice, read by hand (L-83)" for `scout.T4-new-315`.

P. architect/T2 T2-I1 in H and O: see A. (That is the 4th line of the eight multi-loss items.)

LINE COUNT CHECK (29): H 6 (arch T2-I1 A; critic T12-2 F; critic T7-1 J; lead T5-2 I; lead T6-I1 C; scout T10-1 B), S 5 (critic T9-1 K; lead T1-I1 L; lead T5-2 I; lead T6-I1 C; scout T10-1 B), O10 6 (arch T2-I1 A; arch T3-1 E; builder T4-1 H; builder T4-3 H; builder T7-1 G; lead T6-1 D), O11 4 (arch T2-I1 A; arch T3-1 E; lead T6-1 D; lead T6-I1 C), O12 8 (arch T2-I1 A; arch T5-1 M; builder T7-1 G; builder T7-I1 G; critic T12-2 F; lead T2-I1 N; scout T10-1 B; scout T4-I1 O).
Of the eight items named for the cut, `architect/T3 T3-1` (E), `scout/T10` (B), `lead/T6 T6-I1` (C), `lead/T6 T6-1` (D), `lead/T5 T5-2` (I), `critic/T12 T12-2` (F), `builder/T7 T7-1` (G) and `architect/T2 T2-I1` (A) are all covered.

GROUPING: rule line -> LOSS lines
- COORDINATOR "Cost of a mechanism": "A mechanism's commit enumerates the axes of `forge/siblings.md`, one line `axis N: ...`" -> arch/T2 T2-I1 in H, O10, O11, O12. The answer text also leans on the CLAUDE.md wait cap and `local` key.
- CLAUDE.md Worker duties: "a record of another scope is listed, not applied" -> arch/T3 T3-1 in O10 and O11.
- COORDINATOR "Acceptance": diff touching "a schema, money or a core" gets a critic review -> lead/T6 T6-1 in O10 `-253` and O11 `-244`.
- COORDINATOR "Acceptance": witness run before the fast-forward -> lead/T1 T1-I1 (S).
- critic.md first bullet ("A critic writes only its one handoff file", FH-3021) -> builder/T4 T4-1 and T4-3 (O10 `-87`).
- COORDINATOR "Delegation and roles": "A new idea: ask the owner about intent first" -> architect/T5 T5-1 (O12), partial.
- COORDINATOR "Escalation and delegation": the `failure_class` vocabulary used in the rejects -> lead/T6 T6-I1 (H, S), partial.
- No rule visible in the answer text: scout/T10 T10-1 (H, S, O12), critic/T7 T7-1 (H), critic/T9 T9-1 (S, a permission denial), critic/T12 T12-2 (H, O12; non-blocking label), builder/T7 T7-1 and T7-I1 (O10, O12), lead/T5 T5-2 (H, S), lead/T2 T2-I1 (O12, not read), scout/T4 T4-I1 (O12, not read), lead/T6 T6-I1 in O11 (not read).

TRAIL
- Reads: the five `score.txt` files; `scores.jsonl` by line extracts (folders 6, 8, 10, 11, 12); the 14 key.yaml files for architect T2, T3, T5; builder T4, T7; critic T12, T7, T9; lead T1, T2, T5, T6; scout T4, T10; `.claude/agents/scout.md`, `critic.md`, `builder.md`, `architect.md`; `forge/COORDINATOR.md` lines 6-26, 45-52, 143-149, 155; `measure/seeded/forge/sets.yaml` (grep); raw.txt of `S-scout.T10-new-281` and `bare-305` in full; judge files `20261202-6/judges/...scout.T10-judge-282.txt` and `-285.txt`.
- Greps: `LOSS \|` over `*/score.txt` (29 lines, positive control: the grep returned 29 across the five files, matching the LOSS counts 6/5/6/4/8 in the rank lines); `"task": "...", "item": "...", "ledger_row": .{0,100}"arm": "new", "run": ...` and `... .*"catch": "caught"` per folder; the same with `"arm": "bare"`; `"result":".{0,N}` windows over the raw.txt files; keyword windows for `axis|tier`, `test_scan_staged|test_table_real_seed_rows`, `t-9111|t-9113`, `names[1]|old counter|does not block`, `open_tasks|session_start`, `crap_ratchet` (hit in `S-214`, so the pattern works on this file shape).
- Scope boundary: windows of 90-430 characters only. No raw answer was read whole except two. Quotes were taken from the first window that matched.

NOT DONE
- Not read: `designer.md`, so the -11 rule set is inferred. `forge/BOOT.md` and the architect's "start checklist", which the architect rules arm reads.
- No losing-answer quote for: arch T2-I1 H `-16`; O11 `-15`/`-18` (false alarm not located); lead T6-I1 O11; lead T2-I1 O12 `-226`; scout T4-I1 O12 `-309`; lead T5-2 digest handling (H, S); the O10 builder T7 answers (what made them miss).
- No bare-answer quote for: arch T2-I1 H/S; critic T9-1; lead T5-2; lead T1-I1 beyond the head; scout T4-I1; lead T2-I1.
- The exam tree is ab6dc5f. I read the worktree rule files, whose line numbers and some wording differ.
- Why a judge scored an answer missed or caught was not explained anywhere. The judge files hold verdicts only.
