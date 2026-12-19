# Plan review: project-knowledge spec (t-10459LOQ, 18.12.2026)

Reviewed: `forge/specs/20261218-project-knowledge-spec.md` (A) and `-part2.md` (B) at base ee14736b (local branch; origin/main 6037c68a is behind it, so `base is origin/main: no`). Brief: the goal plan v2 with W-640LOQ, W-641LOQ and W-642LOQ, which bind.

## Verdict lines
- spec (A+B): blocker -- 4 blocking spec defects (F1, F2, F3, F4) and 3 owns gaps that block a build (F5, F6, F7); failure_class: spec
- N1: fit_with_fixes -- F3 (blocking), F8, F9, F11
- K0: fit -- already run (ee14736b: variant A, 0 `request` rows stored, 1 error of 12, 3 runs)
- N2: blocker -- F1 (the answered-fact road is closed on the launched road), F5 (next.go not owned), F12
- N4: blocker -- F2 (sources outside the project root are refused), F1 (closing-file rows cannot carry `answer:` or keys), F10, F13
- N3: blocker -- F4 (repeat onboarding cannot see scoped rows), F6, F7, F1 (onboarding cannot set `stand.name` or `commands.*`)
- one road (Q12): fit_with_fixes -- facts take two roads: the stage's CLI for answered facts and the saver for found facts (S8). F1's fix collapses this to one road, the gated closing file.
- factory node (project differs / free agent): blocker -- N4's `project differs:` says "the source is the project's own file wherever it keeps it", which is false for a product kept in a sibling repository (F2). N1, N2 and N3 answer both questions, and their answers hold. K0 is the Lead's probe, so n/a.
- judgment into code (Q11): fit -- whether a fact is lasting, which topics are covered and which scope her words mean stay with the role. Code checks shape, source, membership and the count.
- VARIETY: fit_with_fixes -- the axis walk is present. Axis 5 (sources) misses the multi-repository shape (F2). On an unknown stand or area the write is refused with a door, not blocked; on an unreadable store the start goes on, printed.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F13 (`PlaceProblem` duplicates the `under` resolver and the evidence-reference parse in gates.go). `AnswerOf` reuses `questionsOf`, the one reader of questions/.
- CODE QUALITY: fit_with_fixes -- F9 (a nil dereference that the spec leaves open), F12 (a field produced and never read)
- tests (Q5): fit_with_fixes -- a row per behaviour, strongest first. Missing: a launched-road row for answered facts (F1), a sibling-repository source row (F2), a row where a hand-written person row is refused or skipped (F3), and a row where a repeat onboarding sees stand rows (F4).
- probe: none -- plan gate, no code
- class completeness: I walked the knowledge writers (save.go saver, CLI add and set, arm.py add, `said` to SetAnswer, the onboard saver), the gates T1, T2, T4 and T5 for the knowledge-row check, the launch boundary for every command the texts tell a stage to run (`knowledge add`, `knowledge set`, `knowledge applicable`, `free ask`), and the readers of the start behaviour (test worlds, measure tools).

## Findings
F1 (blocking; N2, N4, N3). Surface: the launch boundary. In a launched stage `factory knowledge` is refused: `cmd/factory/main.go` registers it as `project(knowledge.Run, false)`, and `project.go::openStore` returns "FACTORY_KIND is present: use the assignment from the launch". `run.go` launches performers with `FACTORY_KIND=performer`. `launchedFree` lets through `free ask` and nothing else. Even so, N2 item 6 (`part_answer`: "record it now with factory knowledge add ... --source answer:"), N2 item 5 (the page), N3 item 9 ("After answers: knowledge add --source answer:") and S8 all have the stage write answered facts through the CLI. N4 item 2 then refuses `answer:` sources in closing files, because `source` must pass `PlaceProblem`. Closing-file rows also have no key field, so onboarding cannot set `stand.name`, `stand.variants.*` or `commands.*`, and the doors N1 names for those (`factory knowledge set stand.name ...`) are dead doors for a launched stage.

Concrete case: U3 on the launched road (arm.py requires "launch: confirmed"). She answers "test data is made through the API seed script, for the whole project". The executor runs `knowledge add` and is refused, so nothing is stored. Request 2 asks again, which fails criterion 2. Onboarding cannot record the stand name, so every `stand:<n>` row is refused, which fails criterion 3.

Fix (Lead's choice): (a), RECOMMENDED: one road. Closing-file rows (`learned`, `knowledge`, onboard `knowledge`) take `{text, source, scope[, key]}`, where `source` is `found:<place>` or `answer:<task>/<n>`. The saver checks answer sources with `AnswerOf` (same package) and writes key rows first, through an exported `knowledge.Set` that keeps runSet's `permits` and person checks. `knowledge.Add` with a person key would otherwise brick the store on the next read, because `checkKeys` refuses it. `part_answer` and the page then say "put it in your closing file". (b) Open `knowledge add|set` through the launch boundary like `ask`. That changes ruling 10's "one door" and needs the Lead's word.

F2 (blocking; N4, axis 5). `PlaceProblem` refuses a path outside the project root, and the spec's own edge and test pin `../x -> outside`. The measurement project's product lives in a sibling repository: U3's `card.yaml` has `work: test-automation-framework`, the product clone is `MyBooks`, and the card's knowledge rows cite `../MyBooks/docs/openapi.json` and `../MyBooks/README.md`. So onboarding's `about` topic (W-642LOQ, "про что вообще проект"), the API and the auth rules cannot be stored with their real source. The `repositories` key ("project root, product") shows the factory already knows about this shape. Fix: accept an existing place resolved from the project root that is either inside the project or inside a repository named by `repositories`. Simpler alternative: any existing path not under the project's `paths.Marker`. ASI06 is about the agent's own report, and that lives under the marker. Then rewrite N4's `project differs:` answer and the `../x` test row.

F3 (blocking; N1; safety class P13). Read-side acceptance of person rows weakens the guard against forged rights. At HEAD, a hand-written `{"kind":"set","key":"raise_permission","value":"true","by":"person","source":"answer:T1/1"}` in `.light-factory/knowledge.yaml` is refused on read: `checkKeys`, then `permits` returns false, then `fileDoor` "protected". After N1 item 3 (b) and item 6 (`checkKeys` skips `permits`), the same row reads as her answer, and `Selected` hands it to every stage. A launched performer holds Write and Edit over the project. The plan's own bullet says "код проверяет, что такой ответ есть в записи запроса и что вопрос был про этот ключ". The spec checks this only on the write road, and the direction-of-error section does not name the forged row. Fix (Lead's choice): (a) on read, resolve every person row through `Answers`: the question exists, its `key` equals the row's key, and her last reply trimmed equals the value. A row that does not resolve is skipped and printed, like `d.skipped`, never bricking the store. arm.py then copies the onboarding record's `questions/` together with the store. (b) Name the residual in the direction of error as accepted under W-642LOQ (a), with the owner told, since it is a weakening against HEAD.

F4 (blocking; N3 edge "onboarding twice"). The `free_onboard` row is second in the table, so `roleOf` gives it roleExecutor. After N4, the executor gets `Selected` (person keys of project and the plan's scope, plus named ids) and `knowledge.md`, which holds project rows only. The executor gets no index. `knowledge applicable` is refused in launch (F1). On a repeat onboarding, the stand and area rows written the first time are invisible to the stage, so it asks again, against the plan's "повторный запуск не спрашивает известное". Fix: when the row has `Onboarding` true, the brief hands every live row of every scope (`ContextWithIDs`), or the index with every scope's lines. Add a test row: second onboarding, a `stand:local` row in the brief.

F5 (blocking: owns; N2). `answerTurn` is in `free/next.go` (`func (r *runner) answerTurn`), not in run.go as N2 item 6 and section 3 say. N2's owns lack `next.go`, so the builder cannot pass `task_id` to `part_answer`. Fix: add `factory/tools/free/next.go::answerTurn` to N2's owns and correct section 3.

F6 (blocking: owns; N3). Once N3 lands, every existing start in an empty store is refused. That covers the helpers `free/entry_test.go::say`, `free/run_test.go` (the start helper and its Run calls), `cmd/factory/project_test.go::invoke`, `cmd/factory/free_launch_test.go`, and the measure scripts that start a free request (for example `measure/runs/20261217-plan-test-field/planonly.py`). None of them is in N3's owns or in section 3; section 3 answers "free.go (0)" from import readers only. Without a named helper, a weaker builder will add a bypass, which would be a second road. Fix: one test helper that calls `knowledge.MarkOnboarded` in each test world, those files added to N3's owns, and the measure scripts listed as unchanged history.

F7 (blocking: CI; N3). `forge/tools/size_ratchet.py` (B16 b, `ids(... GATES, "gate:")`) fails on a gate-rule id that has no complete `forge/mechanisms.json` row, and `gate:T1`..`gate:T4` already have one. T5 has none, and `mechanisms.json` is not in N3's owns. Fix: own the file and add the `gate:T5` row with its six answers. Update the `factory/data/free-stages.yaml` row's "cost" while there (4 rows becomes 5).

F8 (non-blocking; N1, areas). If she picks the offered option `one area` (N1 test, N3 item 9), `areas(d)` splits that value into an area named "one area", so `Scopes()` lists `area:one area`. Fix: the single-area option is the key's default `none`, and `areas(d)` ignores `none`. State this in N1 item 4 and the page.

F9 (non-blocking; N1, buildability). (i) The `where` reader list leaves out `validateHistory`'s stale `delete(values, [2]string{prior.Key, prior.Area})`, `add`'s `old.Area == e.Area`, `canSupersede`'s `prior.Area == next.Area` and `ContextWithIDs`'s `areaLine`. (ii) The `onboarded` kind fails `event.validate` (it falls into `validateNote`, "invalid entry"). In `validateHistory`, `e.observation()` returns nil for it, and `validateEntry(*v, ...)` dereferences nil. State that `validate` accepts the kind and `validateHistory` skips it. (iii) The precedence check must use the exact slot (key, where) and not `selectValues`, which falls back to the project value.

F10 (non-blocking; N4, scope). `Plan.Scope` holds one value, but the plan's "Бриф" bullet asks for project rows plus the request's own stand plus its own area. A request on stand `local` in area `admin` can get only one of the two. `Selected` also hands named ids of other scopes. Fix: `scope` is a list with at most one `stand:`, and named ids are filtered by it. N4 item 4 should also say which list the membership problem joins (`form`, a gate_return).

F11 (non-blocking; N1). When `checkKeys` skips `permits` for person rows, it also skips the `observed_fields` match, so `--key commands.deploy` set by her answer is stored. Fix: `SetAnswer` and `checkKeys` keep `matchesField` for rows that have fields.

F12 (non-blocking; N2). `ask --scope` without `--key` writes a field nobody reads (scope words for a fact are options in the question text, W-641LOQ). Fix: refuse `--scope` without `--key`. Also, in `saidQuestion`, the ended-state print "your words are kept, not acted on" becomes false once S5 sets the key. Change that print.

F13 (non-blocking; duplication). `PlaceProblem` (strip `#`, drop `:<digits>`, `paths.Rel`) is a second implementation of `gates.go::under` (gates.go:440, which resolves from the root and treats outside as no path) and of gateWork's evidence parse (gates.go:466, which strips `#` and `::`). The suffix forms differ. Fix: one resolver. Move `under` into knowledge (or paths) as `PlaceProblem`'s base and have gateWork call it with the same suffix forms.

F14 (non-blocking; arm, N4). After N4 and N3, a card with `knowledge: []` and no `knowledge_store` passes `check_knowledge` (see test_score `test_empty_knowledge_is_the_empty_block`). The arm's agent then meets the onboarding door at its first start and runs an onboarding inside the measurement. Fix: a free+factory card requires `knowledge_store` (the plan's "Решила сама"). Between N4 and phase 5 every card is refused, so state that window.

F15 (non-blocking; prose). Frame spec lines on onboarding (Keys "Onboarding: card C4-12 (route `onboarding`, stage `onboard`, topics `onboarding-topics.yaml`)", row OB.1, C4-12) still describe the story road. N3 edits only axis 13. Fix: N3 marks them superseded by the free-road onboarding, or the spec lists them as history. `pages_check/due.go::gatePairs` also needs `{"exit", OnboardForm}` (named in N3's due.go line). Wire `knowledge.Answers` in `init()` so `run` sees it, as N2's test requires. Print `Unavailable` once at start (`prepare` already prints it).

## Focus answers
1. Plan measures and owner words. Delivered on paper: the scope field with 4 values and `request` refused (N1); rights only through `said` to `SetAnswer` (N1, N2), except for F3; no request before onboarding (N3); onboarding topics about, build, autotest rules with derived patterns and sample files, test_cases, commands, stands, sources (N3 item 9); onboarding on the free road (P31). Undelivered on the launched road: criterion 2 for facts and criterion 3 for stands (F1), the "about" sources (F2), and repeat onboarding (F4).
2. Buildability and order. Each item names file, function and test. The gaps are F5, F6, F7 and F9. The order N1 -> K0 -> N2 -> N4 -> N3 is right (shared files; T5 reuses N4's row check). F1's fix lands in N4, which N3 then uses.
3. Claims verified (trail). Confirmed: 16 person rows, `onboard` 2 hits in factory/data, `--area|"area"|\.Area\b` 60 lines in 14 files with -i and the binary (the spec says 56/13), `checkKeys`/`permits`, `sessionObservation`, `errAnswer`, `selected`, `roleOf`, `rowLine` (`^- \S+: ` does not match "- other scope ...", so the counts hold), `launchedFree`, `writeReply`'s "### reply k" heads (N2 correctly passes `body`, not `q.Reply`, to `SetAnswer`). Wrong: answerTurn's file (F5).
4. Hindering and tuning. F1 and F2 hinder the right move. Nothing is tuned to seeded bugs: the texts and topics are generic and no seed or key name appears.
5. Estimates. They are plausible. Before F1, `Scopes` has a reader (T1 membership). F1 adds about 30 lines to N4 (an answer-source check and key rows through `knowledge.Set`) and removes the CLI instruction. Nothing found as unneeded except the `--scope`-without-key field (F12).

## Edges (decided correctly?)
- Old store rows: yes, with F9 (i).
- Unknown stand or area: yes on write. The door for a stand is dead in launch (F1).
- Person key from a non-answer source: yes on write, no on read (F3).
- Reply that is not an offered option: yes.
- Unreadable store at start: yes, with a double print (F15).
- 11th onboarding question: yes.
- Onboarding twice: no (F4).
- Measurement copy with its marker: the marker works. Answer sources go unresolved in the copy (F3 a), and there is the card gap (F14).

## Readers (section 3 against readers.txt)
- ask.go: next.go and run.go are answered, but answerTurn's file is wrong (F5).
- gates.go: record.go is missing (it reads `maxRecord`; unchanged).
- free-stages.yaml: `forge/mechanisms.json` is answered "estimate, not verified". I searched it by hand: 1 row for the file, and the `gate:` rows matter (F7).
- free.go: "0" counts imports only, and the behaviour readers are missing (F6).
- Other lines: answered.
- Blind spots: pinned value `--area` checked. Stale base: no (see the head of this file).

## Trail
Read whole: spec A and B, the plan, `knowledge.go`, `cli.go`, `keys.go`, `ask.go`, `free.go`, `save.go`, readers.txt. Read in part: `next.go` 230-316, `feed.go` 100-193, `gates.go` 20-80, 140-195, 205-440, 455-490, 578-626, `brief.go` 196-214 and 330-396, `state.go` 490-515, `run.go` 642-700, `record.go` 36-60, `cmd/factory/project.go` 40-176, `local/caller.go`, `rows/free_stages.go` 14-30, `rows/walk_data.go` 37-80, `pages_check/due.go` 80-100, `arm.py` 630-830, `U3/card.yaml` 1-40, RULES.md (Universality, Text shown), frame spec (axis 13, P31, Keys), `size_ratchet.py` 4-80, `owner-words.yaml` W-640LOQ..W-642LOQ.

Commands:
- `grep -c '"source_must_be": *"person"' knowledge-keys.yaml` -> 16
- `grep -rn onboard factory/data` -> 2
- `grep -rniE -- '--area|"area"|\.Area\b' factory | wc -l` -> 60 (14 files, including the binary)
- `grep -rn FACTORY_KIND factory --include=*.go` -> run.go:930 sets it for performers, which is the positive control for F1
- `grep -o '"id": "gate:[^"]*"' forge/mechanisms.json` -> T1..T4
- `git log origin/main..HEAD` -> local is ahead (HEAD ee14736b)

Scenarios traced: a forged person row at HEAD and after N1 (F3); a launched `knowledge add` (F1); `areas = "one area"` (F8); the `rowLine` count with other-scope lines (no match, correct); a repeat onboarding's brief (F4); a U3 source `../MyBooks/README.md` (F2).
