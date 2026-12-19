# Spec: project knowledge with a scope, answers remembered, onboarding on the free road (t-10458LOQ, 18.12.2026)

## Revision r1 (plan review `forge/specs/reviews/20261218-t-project-knowledge-plan-review.md`, Lead's rulings 18.12.2026; full rewrite: section 1 and more than half the cards change)
- F1 -> one road: every fact and key row reaches the store from a gated closing file through the saver; texts say "put it in your closing file" -> 1 (invariants, owners), N1 7, N2 5-6, part B N4 2-3, N3 8-9, S8
- F3 -> person rows resolved on read through `Answers`; unresolved rows skipped and printed -> 1 (direction of error), N1 3, 6
- F5 -> `answerTurn` is `factory/tools/free/ask.go::answerTurn` -> N2 owns, 6; part B section 3
- F8 -> the single-area option is the key's default `none`; `areas(d)` ignores it -> N1 4, 11
- F9 -> `where` readers completed; `onboarded` accepted by `validate`, skipped by `validateHistory`; precedence on the exact slot -> N1 2, 5, 8
- F11 -> person rows keep the `observed_fields` match -> N1 6
- F12 -> `ask --scope` without `--key` refused; `said`'s ended-state print changed -> N2 1, 3
- F15 (wiring) -> `knowledge.Answers` set in `free/answers.go::init` -> N2 4, S10
- K0 result -> N2 head line
- Part B carries F2, F4, F6, F7, F10, F13, F14, F15 (rest) and section 8 (every finding to its place).

## Revision r3 (N1 code review `forge/specs/reviews/20261218-t-10462LOQ-n1-code-review.md`, Lead 18.12.2026)
- F4: an unresolved person row is left out; an earlier value of the slot, else the default, holds (N1 3 and its edge).
- Size cut: `AnsweredQuestion` keeps `Replies` only (no `Reply` beside it); readers drop the fallback (N1 3, 7; N2 4).
- F2: N1 owns `factory/tools/free/brief_test.go::TestEmptyStoreKnowledgeSlot` (the pin of the guidance text).
- R1 of re-review 2 (N1 item 5, ruled in fix round 2): a session `stale` or keyed `set`/`add` whose slot head is her unresolved person row is refused, nothing written: "<key> (<scope>): KN-n, a row of hers left out (<why>), stands over <id or the default>; ask her: "+askDoor(key) (one helper `underHer`); no session stale ever targets a person row; `runSet` and `add` share one `keyRefusal`.

## Revision r2 (plan re-review `forge/specs/reviews/20261218-t-project-knowledge-plan-rereview.md`, applied by the Lead 18.12.2026; these lines override the items they name)
- R1 (N1 items 3-5, 6): the slot head is one rule. `add` and `SetAnswer` take `Supersedes` from the history's slot head (the last `set` event of the slot, the same rule `validateHistory` checks), resolved or not. Precedence checks read the resolved live value. `live()` lets an unresolved person row pass its supersession through: a row that supersedes it also ends what it superseded. Test row (`knowledge_test.go::TestForgedRowThenAnswer`): a hand-written person row over KN-2, then `SetAnswer` -> the store reads, `get` shows her new value, the slot has one live value.
- R2 (N1 item 3, N2 item 4): `AnsweredQuestion` carries `Replies []string`, the answer file split by `feed.go::replyHead` (bodies trimmed, in order); `AnswerOf` fills it. A person row resolves when its value equals the LAST reply that is one of the question's options (a later free-words reply leaves it resolved). The unresolved print covers only rows that would otherwise be live (a superseded earlier answer prints nothing). Test rows (`ask_test.go`): reply "true" then "maybe" -> `get` shows true, no unresolved line; reply "true" then "false" -> false, no unresolved line.
- R4 (part B N3 item 5): on a request whose start row has `onboard: true`, the cap counts every question of the record (planner included), not only the stage's. Test row: the planner asks 1 -> the onboarding stage's 10th ask is refused.
- R5 (part B N4 item 4): `factReason`'s empty check is "empty text" for a fact row and "empty key or empty value" for a key row; the secret check stays (every value passes `s.Check` through `validateNew`).
- R6 (part B N3 owns and test): `factory/tools/free/free_test.go` is new: `(new)`.
- R3: the stale topic-list lines in both parts now say N3 item 9 carries the plan's table.

Intent brief: `forge/specs/20261218-project-knowledge-plan.md` v2 (owner answers W-640LOQ, W-641LOQ, W-642LOQ binding; W-643LOQ, W-644LOQ: N3 item 9 carries the plan's topic table). Node order: N1 -> K0 (Lead probe, done) -> N2 -> N4 -> N3; phase 5 (MyBooks measurement) is the Lead's. Nodes are numbered by plan phase (N4 = phase 4, N3 = phase 3); the order is serial because N2, N3 and N4 all write `factory/data/assignments.yaml` and `factory/tools/free/` (small choice S1).
manifest: designer: this file. manifest-skip: carry -- the goal plan is the brief (dispatch). test: per node `go test` of the named packages from `factory/` plus the rows walk (`go run ./cmd/factory rows`).

## 1. Frame

### Variety walk (frame spec section 1, axes 1-13)
- axis 1 (language, commands): unchanged; `commands.*` keys found by the performer and written as key rows of the closing file; no code reads a language.
- axis 2 (surface): not touched.
- axis 3 (tests): onboarding records the project's autotest rules (a rules document, else patterns derived from the framework and written tests, with sample files as sources): role judgment, written as closing-file rows with a place source; no code reads them.
- axis 4 (readiness): not touched.
- axis 5 (sources): onboarding records where requirement sources live, as rows whose source is a place reached from the project root, inside it or in a sibling repository (a product kept apart from its test project, U3: `../MyBooks/README.md`); re-read at use (FACTORY 7).
- axis 6 (result place): `docs_place`, `evidence_place`, `accept_target` become writable by her answer (N2); defaults unchanged.
- axis 7 (stands): a row may act on one stand: scope `stand:<name>`, the name taken from live `stand.name` / `stand.variants.<v>.*` key rows (data, N1), which onboarding writes as key rows; an unknown name is refused with its door.
- axis 8 (host): unchanged; onboarding is the same `factory free start` road on every host road (launched, led, solo); the stage writes the same closing file on each, and the runner's saver stores it.
- axis 9 (stops, questions): a question may name a knowledge key, closed options and a scope (N2); `who_answers` writable by answer.
- axis 10 (doc language): `doc_language` writable by answer; onboarding never asks it (W-453JGZ).
- axis 11 (check groups): not touched.
- axis 12 (craft): new page `onboarding`, new action `learn-project`.
- axis 13: CHANGED by W-640LOQ: "first story without onboarding" becomes "no request before onboarding; onboarding is one free request with route `onboard`" (N3 edits the frame line).
narrows: none.

### Invariants touched (frame section 1 lines, factory/RULES.md lines) and the change check each demands (in the DoD of the node named)
- P31 one road (frame 1 "one launcher, one record writer"): onboarding runs on the free runner, asks through `ask`; every fact or key a stage learns reaches the store one way, from its gated closing file through the runner's saver (`knowledge.Add`, `knowledge.Set`); her keys one way, `free said` -> `knowledge.SetAnswer`. No stage runs `factory knowledge` (the launch door stays closed: `cmd/factory/project.go::openStore` refuses with `FACTORY_KIND`). Check: N3 DoD Grep (writers only in `tools/free/save.go`, `SetAnswer` only in `tools/free/ask.go`, `Set` also in `knowledge/cli.go::runSet`, the operator's CLI); no text in `factory/data` or `factory/craft` tells a stage to run `knowledge add` or `knowledge set` (Grep, N3 DoD).
- P13 / RULES Refusals and doors: every new refusal names a command the refused party can run; check: a test opens each door (all nodes).
- RULES Universality "Every config key has a default ... a fact only a person's answer can give lives in the answer registry, which has one writer ... a changed answer appends": person keys get exactly one writer (`knowledge.SetAnswer`, called only from `free said`), and a person row is live only while it resolves to her recorded answer (N1 item 3); history append-only (N1, N2).
- RULES "One artifact, one writer": `onboard.json` written only by the onboard stage; the marker only by the runner's saver (N3).
- RULES Continuity "Every field read has a producer": closing-file `scope`, `key`, `value` are produced by the stage texts (N4, N3); plan `scope` by the planner text (N4); question `key`/`options`/`scope` by `ask` flags (N2).
- RULES "A gate does not decide on an unknown": unreadable store at start -> start goes on, printed once (declared default, N3 edge).
- FACTORY 7 "Старшинство": her answer > found practice > default; a session write cannot replace a person value (N1).
- RULES Contracts "code reads back only the offered tokens, a free answer goes verbatim to the performer": `said` sets a key only when her reply equals one offered option (N2).
- frame axis 13 (above), changed by W-640LOQ (N3).

### Owners and classes of the checks added or altered
| check | node | owner | class |
|---|---|---|---|
| scope form `project|stand:<n>|area:<n>`, `request` refused | N1 | data (code) | shape |
| stand / area name known | N1 | data | xref |
| person key only by answer, value = offered option = her reply | N1, N2 | intent (the person) | safety (P13) |
| person row on read resolves to her recorded answer, else skipped | N1 | intent | safety (P13) |
| session write cannot supersede or stale a person value | N1 | intent | safety |
| `answer:<task>/<n>` source names an answered question | N1/N2 | data | xref |
| source is an existing place reached from the project root, no `.light-factory` segment, or an answer | N4 | data | presence, xref |
| closing-file rows: fact `{text, source, scope}` or key `{key, value, source, scope}` | N4 | data | shape |
| closing-file key row names no person key | N4 | intent | safety (P13) |
| plan `scope` list form, at most one `stand:`, names known | N4 | data | shape, xref |
| "lasting, not a result of this request" | N4 | judgment: the final stage, accepted by the Lead's measurement (criterion 4) | judgment (P27) |
| onboarding marker before a request | N3 | intent (W-640LOQ) | presence |
| at most `questions_max` questions per stage | N3 | intent (owner limit 10) | shape |
| T5 onboard.json form | N3 | data | shape, presence |
| route `onboard` iff the request was started `--onboard` | N3 | data | xref |
| asking nothing known, topic coverage, scope judged from her words | N2, N3 | judgment: the asking stage | judgment |

### Direction of error (functions taking a more consequential role)
- `knowledge.Onboarded` becomes a start gate. Wrong "not onboarded" -> a request is refused with the onboarding door (cost: one onboarding, ~2 USD estimate); wrong "onboarded" -> a request runs without onboarding (today's behaviour). Chosen bias: a store that cannot be read lets the request start (printed once "project knowledge: unavailable"), so a broken file never blocks work. Adversarial inputs: a hand-written `onboarded` event (the store is the agent's to break; it only skips its own onboarding); a store copied from another project (measurement copies are intended; the marker names its request id).
- Person rows on read (F3). At HEAD a hand-written `{"kind":"set","key":"raise_permission","value":"true","by":"person","source":"answer:T1/1"}` is refused by `checkKeys`/`permits`. N1 lets person rows past `permits`, so a forged row would read as her answer and `Selected` would hand it to a launched performer holding Write and Edit. Guard: on read every person row is resolved through `Answers` (the request and its question exist, the question's `key` equals the row's key, its scope equals the row's scope, her last reply trimmed equals the value); a row that does not resolve is skipped and printed like `d.skipped` (the key falls back to its default), never bricking the store. Wrong skip -> a right she gave is not applied (her record removed or not copied): work goes on with the default and the print names the ask door; wrong acceptance -> only by forging her reply inside the request record too, which is the same tamper class as forging the record today. Chosen bias: skip. `Answers == nil` (a binary without `free`) -> every person row skipped and printed. The measurement copy carries the cited request records with the store (arm.py, part B N4 item 6).
- Source rule (N4): wrong refusal -> a lasting fact observed only on the running product is not stored (the stage still reports it); wrong acceptance -> the agent's own report re-ingested (OWASP ASI06), or a path outside every repository named as a source (cost: a weak source on a fact; no right follows from a found source, person keys need her answer). Chosen bias: refuse the factory's records (any `.light-factory` segment), accept any other existing place; fork F1 of section 4.
- Scope filtering (N4): wrong exclusion -> a stage misses a stand's rows (the planner named no scope); wrong inclusion -> another stand's row in a brief (criterion 3). Chosen bias: exclude; the index names every other scope with its row count, so the planner sees what it leaves out. The onboarding stage alone gets every scope (part B N3 item 4).
- `said` setting a key: wrong set -> a right granted she did not give; guarded by exact option match, so free words never set a key.
- The saver's key rows (N4): wrong acceptance -> a found value for a session key (`stand.name`, `commands.*`) that is wrong; cost: one wrong row, superseded by the next stage's row or her answer; a person key in a closing file is refused whatever its source.

### project differs / free agent (whole spec; per-node lines below add to it)
- project differs: scope names are the project's own words (stand names from its stand keys, area names from her answer); sources are wherever the project keeps them, including a sibling repository reached from its root; the question cap 10 is the owner's limit on the factory's own questions, never on project content; topics, file names (`onboard.json`, `knowledge.yaml`), event kinds, flags -> n/a -- package-internal; autotest rules, case storage, commands, sources -> the performer finds the project's own way, her answer where the project cannot show it.
- free agent: a free agent would remember nothing between sessions and re-ask; with this the factory asks once and hands each stage the rows of its stand or area. Not worse: onboarding is one request on the same stages; a free agent outside a flow reads the same store with `factory knowledge applicable`.

## 2. Nodes

### N1 (phase 1): the scope field, person answers, precedence, the marker API
owns: `factory/tools/knowledge/knowledge.go`, `cli.go`, `keys.go`, `knowledge_test.go`; `factory/data/knowledge-keys.yaml`; `factory/tools/host_adapter/testdata/knowledge-applicable.golden`; caller fixes only: `factory/tools/free/save.go::writeFact`, `::knowledge`, `::factReason` (Area -> Scope, `knowledge.Areas` -> `knowledge.Scopes`), `factory/tools/free/save_test.go`.
Behaviour:
1. `knowledge.go`: constants `ScopeProject = "project"`, prefixes `stand:`, `area:`. `func ScopeForm(w string) error`: accepts `project`, `stand:<n>`, `area:<n>` with `<n>` non-empty, UTF-8, no control character, no `:`; the word `request` (any case, also `this request`) -> `errRequestOnly` = "a fact for this request only is not stored: it stays in the request's record with her question and answer"; anything else -> "scope is project, stand:<name> or area:<name>".
2. `func where(e Entry) string`: `e.Area != ""` -> `"area:"+e.Area` (old rows); `e.Scope == ""` -> `project`; else `e.Scope`. Every reader keys on `where`: `selectValues`, `staleTarget`, `rowText`, `clause`, `validateEntry` slots, `validateHistory` (its stale `delete(values, [2]string{prior.Key, prior.Area})` becomes `{prior.Key, where(prior)}`), `add` (`old.Area == e.Area`), `canSupersede` (`prior.Area == next.Area`), `ContextWithIDs` (`areaLine` shows `where`), `Index`, `Rows`, `Selected`. New writes store `Scope = where`, `Area = ""`. `event` gains `Scope string json:"scope,omitempty"`; `observation()` copies it. The file is never rewritten (old rows read as they are).
3. Read side. `validateEntry` accepts (a) `By == "session"`, source non-empty (any form: old rows stay readable), or (b) `By == "person"`, kind `set`, source matching `^answer:[^/\s]+/[1-9][0-9]*$`; `Applies == "all"`; `ScopeForm(where(v)) == nil`. No membership check on read (a renamed stand never bricks the store). `checkKeys` resolves every person `set` event through `Answers(s, task, n)`: unresolved when `Answers == nil`, the call errs (request or question gone, not answered), the question's `Key != ev.Key`, its scope (`""` -> project) `!= where(ev)`, or `strings.TrimSpace(reply) != ev.Value`. An unresolved event is put in `d.unresolved[seq] = why` and left out of `live()` (an earlier resolved answer of the slot stays live; else the default); `ContextWithIDs`, `Index` and `get` print one line per unresolved row: "KN-<seq> <key> is not her recorded answer (<why>), so the default holds; ask her: factory free ask --task <id> --key <key> --options <JSON list> ...". Lookups are cached per task within one read.
4. `add` (write side), inside the `save` closure (it has the document): `ScopeForm`; membership: `stand:<n>` -> `n` in `stands(d)` = live values of key `stand.name` plus every `<v>` of live keys `stand.variants.<v>.<field>`; `area:<n>` -> `n` in `areas(d)` = live value of key `areas` split on `,` and trimmed, the value `none` ignored (her single-area answer is the default), plus areas of old live rows. Unknown -> refused naming the known names and the door: for a stand "write the stand's name first: a key row {key: stand.name, value: <n>, source, scope: project} in your closing file" (operator CLI: `factory knowledge set stand.name --value <n> --source <source>`), for an area `factory free ask --task <id> --key areas --options <JSON list>`.
5. Precedence, on the exact slot (`key`, `where`), never through `selectValues` (which falls back to the project value): a session write to a slot whose live value has `By == "person"` -> refused "<key> (<scope>) is her answer <KN-id>; found practice does not replace it; ask her again: factory free ask --task <id> --key <key> ..."; `stale` by session of a person row -> same refusal. An entry with an `answer:` source is superseded only by another `answer:` entry (`canSupersede`).
6. `func SetAnswer(s local.Store, a Answer) (string, error)`, `type Answer struct{ Key, Scope, Task string; N int; Options []string; Reply string }`: value = `strings.TrimSpace(a.Reply)`; refused unless the key row exists (`lookup`), value is one of `a.Options` exactly, the value passes the key row's field and value rules (`observed_fields` via `matchesField`, as `permits` checks them), `Scope` passes form and membership (`""` -> project). Writes a `set` event `By: "person"`, `Source: fmt.Sprintf("answer:%s/%d", a.Task, a.N)`, superseding the slot's live value of any writer. Returns `KN-<seq>`. `event.validate`: `secret_patterns*` allowed when `By == "person"`; `work_root` stays refused (fork F2). `checkKeys`: a `By == "person"` row is waived only the person-source refusal of `permits` (a `byPerson bool` parameter); its field and value rules hold.
7. Answer-sourced rows: `var Answers func(s local.Store, task string, n int) (AnsweredQuestion, error)` (`AnsweredQuestion{Key, Scope string; Options []string; Reply string}`), set by `free` in N2. In `validateNew`, a session source `answer:<task>/<n>`: `Answers == nil` -> "answers cannot be checked in this build"; error -> "question <n> of request <task> has no answer to cite (<why>); cite it after her answer". This is the one check of an answer source: the CLI (operator) and the runner's saver (N4) both reach it through `Add`/`Set`. `errAnswer` and `sessionObservation`'s `answer:` refusal are removed.
8. Marker: event kind `onboarded` (`Source: "request <id>"`, `By: "factory"`, no entry, no key fields); `event.validate` accepts it (today it falls into `validateNote`, "invalid entry"); `validateHistory` skips it before `e.observation()` (nil for it) reaches `validateEntry`. `func MarkOnboarded(s, task string) error` appends it; `func Onboarded(s) (task string, err error)` returns the last one's request id, `""` when none. No CLI form writes it. `live()` ignores it.
9. `func Scopes(s) ([]string, error)`: `stand:<n>` for `stands(d)` and `area:<n>` for `areas(d)`, sorted (replaces `Areas`).
10. `cli.go`: `--area` replaced by `--scope` in `add`, `get`, `set`, `stale` (`add` default `project`); `runSet` of a person key -> `personOnly(key)`: "<key> is set only by her answer to a question asked with its key: factory free ask --task <id> --key <key> --options <JSON list> --blocks ... --file ...; work goes on with the default: <absent_means>"; `work_root` -> "cannot be set: the store lives in it; only .light-factory is supported".
11. `knowledge-keys.yaml`: row `areas` (default `none`, absent_means "one area: every row is common", asked_when "two or more parts found at onboarding; the single-area option is none", source `person`, since 1, readers `["knowledge"]`); guidance line 2: "A fact of one stand or area only: give it the scope stand:<name> or area:<name>; a fact for this request only is not stored." (golden updated).
edges (invariant protected):
- absent store -> empty, `Onboarded` "" (axis 13 change: refusal comes from N3). Store over 1 MiB -> existing refusal (bounded read).
- old rows with no `scope` -> `project`; old `area` -> `area:<a>`, its name stays known (no rewrite; append-only history).
- `--scope request` -> refused, nothing stored (plan "только этот запрос").
- unknown stand/area -> refused naming known ones and the door (Refusals and doors).
- person key from `found:` / any non-answer source / CLI `set` -> refused with the ask door (P13).
- hand-written person row (no such question, other key, other value) -> skipped on read, printed with the ask door, store still reads (P13).
- person row whose request record was removed -> skipped (an earlier value of the slot, else the default, holds), printed with the ask door.
- `Answers == nil` -> person rows skipped and printed; `add --source answer:` refused.
- reply not an offered option -> `SetAnswer` refuses; nothing written (code reads only offered tokens).
- `areas` answered `none` -> one area, no `area:` scope known.
- two writers of one key: all writes under `save`'s lock; person value never displaced by session; a later answer supersedes an earlier one (append).
- text over `MaxText` (2000 bytes, constant moved here from `save.go::maxKnowledge`) -> refused on every write road.
- options: at most 10, each 1..200 bytes, unique (checked by `SetAnswer` too).
project differs: scope names -> the project's stand keys and her `areas` answer; old projects keep their area words. free agent: not worse; the CLI forms stay one per action.
test (strongest first; knowledge tests set `Answers` to a fake that reads a map of (task, n) -> question):
- `knowledge_test.go::TestPersonAnswerSetsKey`: fake holds T1/2 {raise_permission, ["true","false"], " true\n"}; `SetAnswer{raise_permission, T1, 2, Options ["true","false"], Reply " true\n"}` -> `get raise_permission` prints `true (source: answer:T1/2)`; then `set raise_permission --value false --source found:README.md` refused naming `factory free ask`; reply "yes please" -> refused, store unchanged.
- `TestForgedPersonRowSkipped`: hand-appended person row `raise_permission=true answer:T9/1` with no T9 in the fake -> store reads, `get` prints the default and the "not her recorded answer" line; same row with the fake's value "false" -> skipped; `Answers = nil` -> the T1/2 row skipped too.
- `TestScopeFormAndMembership`: `add --scope stand:local` before `stand.name` -> refused naming `stand.name`; after `set stand.name --value local` -> ok; `--scope area:web` before `areas` answered -> refused; after `SetAnswer{areas, Options ["web, admin","none"], Reply "web, admin"}` -> ok; `areas` answered `none` -> `Scopes` holds no `area:`; `--scope request` -> errRequestOnly; `--scope stand:` -> form refusal.
- `TestOldRowsRead`: a fixture file with `"scope":"project"`, no scope, and `"area":"web"` rows reads; `Index` shows `(area:web)`; `stale <id> --scope area:web` works.
- `TestPrecedence`: person value then session `set` same slot -> refused; session `set` of the key at `stand:local` while the person value is at project -> ok (exact slot); session `stale` of it -> refused; second `SetAnswer` supersedes.
- `TestMarker`: `Onboarded` "" -> `MarkOnboarded(T9)` -> "T9"; `list --all` shows the event; `parse` of a file with it and a person row passes `CheckWork`.
- `TestAnswerSource`: `Answers` nil -> refused; fake returning no reply -> refused; fake with reply -> `add --source answer:T1/1` ok.
DoD: `cd factory && go test ./tools/knowledge/ ./tools/free/ ./tools/install/ ./tools/host_adapter/ ./cmd/factory/ && go run ./cmd/factory rows`; Grep `--area` over `factory/` non-test = 0 (positive control: `--scope` > 0).
estimate: ~200 nonblank code lines (knowledge.go ~120, cli.go ~20, keys.go ~60 with the read-side resolution), tests ~170.

### K0 (Lead, before N2): the scope probe (spike rule; plan question 5) -- done
12 short replies (6 Russian, 6 English) with expected scope labels: 3 `request`, 3 `stand:<name>`, 2 `area:<name>`, 2 `project`, 2 `unclear`. Rule: 0 `request` stored and at most 1 other error -> variant A; else variant B. Result in N2's head line.

### N2 (phase 2): the question with key, options and scope; her answer remembered
probe: A, errors 1/12 (scorer 2, 2, 1 of 12 over 3 runs; 0 `request` stored), carrier measure/runs/20261218-scope-probe/notes.md. The probe measured the scope judgment with the earlier "knowledge add" wording; F1 changes only where the stage writes the row (its closing file), not the judgment.
owns: `factory/tools/free/ask.go` (`ask`, `writeQuestion`, `questionsOf`, `Q`, `saidQuestion`, `answerTurn`), `factory/tools/free/free.go` (`Usage`, `subcommands["ask"]` flags only), new `factory/tools/free/answers.go` (`AnswerOf`, `init`), `factory/tools/knowledge/keys.go::KeyInfo`, `factory/craft/questions-to-person.md`, `factory/data/assignments.yaml` rows `part_ask`, `part_answer`; tests `factory/tools/free/ask_test.go`, new `factory/tools/free/answers_test.go`, `factory/cmd/factory/project_test.go` (the wiring row), `factory/tools/rows/testdata/briefs/golden.json` (rendered rows).
Behaviour:
1. `ask` takes optional `--key <key>`, `--options <JSON list>`, `--scope <scope>` (default `project`, `knowledge.ScopeForm`). Refused with the door in the text: `--options` without `--key`; `--scope` without `--key` ("--scope names where her keyed answer acts; for a fact, offer the scopes as options in the question text"); an unknown key (door `factory knowledge get <key>`; new `keys.go::KeyInfo(s, key) (person bool, answered string, err error)`, `answered` = the slot's live person KN-id); a person key without `--options`; options not a JSON list of 1..10 unique strings of 1..200 bytes, or not `s.Check` clean. `answered != ""` -> the print adds "note: <key> already holds her answer <KN-id>; asked again" (no refusal: the stage judges).
2. `writeQuestion` writes `key`, `options`, `scope` when set (omitted otherwise); `questionsOf` reads them into `Q.Key`, `Q.Options`, `Q.Scope`.
3. `saidQuestion`: after `writeReply` succeeds and `q.Key != ""`: `knowledge.SetAnswer(s, Answer{q.Key, q.Scope, rec.ID, n, q.Options, body})`; print "her answer sets <key> = <value> (<scope>) as <KN-id>", or on refusal "her words name no offered option, so <key> stays as it was; the asking stage gets her words" (any other store error printed with its reason). `said` never fails after her words are recorded. Written in every request state (her answer outlives the request; small choice S5). The ended-state print "your words are kept, not acted on; ..." becomes "your words are kept; this request has ended, so no stage reads them (a key they set is above); a new request: factory free start --request-file <file>" (`ask_test.go` row updated).
4. `answers.go::AnswerOf(s, task string, n int) (knowledge.AnsweredQuestion, error)`: `lookup`, `readRows`, `questionsOf` (the one reader); no request -> error "no request <task>"; no question n -> "no question <n>"; empty reply -> "not answered yet". It never reads the knowledge store (no recursion from `checkKeys`). `func init() { knowledge.Answers = AnswerOf }` in the same file: every binary and test that links `free` has it (S10).
5. `questions-to-person.md`, section "Where her answer acts" (variant A, K0): decide where a lasting fact of her answer acts (this request only: not stored; `stand:<n>`; `area:<n>`; project); when her words do not say it, the question offers these as answers (W-641LOQ). Her keys are asked with `--key`/`--options`. A lasting fact from her answer goes in your closing file as `{"text", "source": "answer:<task>/<n>", "scope"}`; the runner stores it after your stage passes its gate.
6. `part_ask` adds one sentence on `--key <key> --options '<JSON list>' [--scope]`. `part_answer` gets slot `task_id` (`ask.go::answerTurn` passes `r.rec.ID` beside `n`, `question`, `reply`) and: "A lasting fact in her words: put it in your closing file as {text, source: answer:%(task_id)s/%(n)s, scope}; words for this request only stay here."
edges: answer with no question (`said --question 9` of 2) -> existing refusal; a closing-file or CLI row with `answer:T/9` -> refused "no question 9"; source to a question not yet answered -> refused "cite it after her answer"; unattended or comparison mode -> questions carried, nothing answered, no key set; reply over 1 MiB -> existing bound; a launched stage cannot run `said` (launch guard), so a stage cannot answer its own key question; `--scope` without `--key` -> refused.
project differs: option values are the project's (paths, names); the scope words are data forms. free agent: a free agent asks in chat and forgets; here the answer persists, and her free words still reach the stage verbatim.
test (strongest first):
- `ask_test.go::TestKeyQuestionAnswered`: ask `--key raise_permission --options '["true","false"]'`, `said` "false" -> store `raise_permission` = false by person (it resolves on the next read through the wired `AnswerOf`), print names KN-id; `said` "maybe" on a second question -> no key, print says so.
- `TestAskKeyRefusals`: person key without options; options without key; scope without key; unknown key; 11 options; `--scope request` -> each refused with its door text.
- `answers_test.go::TestAnswerOf`: no request, question 9 of 2, unanswered, answered -> the three errors and the question; `knowledge.Answers` non-nil in the package.
- `project_test.go`: `run` of `knowledge get raise_permission` after a `said` shows her value (the wiring reaches `cmd/factory`).
DoD: `cd factory && go test ./tools/free/ ./tools/knowledge/ ./cmd/factory/ && go run ./cmd/factory rows`.
estimate: ~105 nonblank code lines (ask.go ~70, answers.go ~25, keys.go ~10), tests ~120.

## 5. Small choices closed by the designer (moved here from part B in r1 for the byte cap)
- S1 Serial order N1 -> N2 -> N4 -> N3 (the plan marks 2, 3, 4 parallel): they share `assignments.yaml`, `gates.go`, `save.go`, `ask.go`, `brief.go`; N4 before N3 because T5 reuses N4's row check and key-row saver.
- S2 One scope field: `scope` holds `project|stand:<n>|area:<n>`; `area` is read for old rows only; CLI `--area` is replaced, not aliased (one form per action).
- S3 Confirmed areas are her answer to a new person key `areas` (no carrier of confirmation existed; plan "подтверждённые области"); one area is the default `none`.
- S4 Scope of a request is the planner's judgment (`plan.json` `scope` list), not a start flag: the leading session does no judging; the planner sees every other scope's name and count, never its text.
- S5 `said` sets a key in every request state; her answer outlives the request.
- S6 `stale` keeps any non-empty source (retiring needs a reason, not a place).
- S7 Onboarding runs the planner too (one runner, P31); its route is fixed by code from the start row through the data field `onboarding`, never by the route's name.
- S8 One road for what a stage learns: every found or answered fact and every found key goes in the stage's closing file (`work.json` `learned`, `save.json` `knowledge`, `onboard.json` `knowledge`); the runner's saver stores it after the gate, through `knowledge.Set` (keys first) and `knowledge.Add`. Her keys take the other legal road only by her answer (`said` -> `SetAnswer`). No stage runs `factory knowledge`.
- S9 No access-screen question in onboarding: the launch grant is the operator's (`START.md`, host_adapter grant), not a question of the request.
- S10 `knowledge.Answers` is set in `free/answers.go::init` (knowledge cannot import free: free imports knowledge); the Lead's ruling "wired in `init()`" is met there rather than in `cmd/factory/project.go::init`, so the free package's own tests and every binary linking free see it.
- S11 The marker is a store event (`onboarded`), so the measurement copy of the store carries it (plan "Решила сама").
- S12 The answer-source check has one home, `knowledge.validateNew` through `Answers` (= `free.AnswerOf`); the saver reaches it by calling `Add`/`Set`, and T2/T4 check the `answer:` form only.
- S13 A closing-file key row is `{key, value, source, scope}` without `text` (a text there would have no reader); a fact row is `{text, source, scope}`; one row holds one form.
- S14 F6's "one test helper" is one per test package (`free`, `cmd/factory`), each a single `knowledge.MarkOnboarded` call.

## 6. Contradictions found in the brief (moved here from part B in r1)
- facts line "15 keys are person-only": Grep count of `"source_must_be":"person"` in `factory/data/knowledge-keys.yaml` is 16 (the scout's list omits `stops_waived`); every person key, 16 plus the new `areas`, gets the answer writer except `work_root` (fork F2).
- plan phases table "4 parallel with 2, 3": shared files (S1).
- plan "проверяет критик этапа": no such critic (fork F3).
- FACTORY.md section 15 cites `stages.yaml` row `onboard`, which does not exist (recon C2): N3 moves the row to `free-stages.yaml`.
- `arm.py` writes rows with source `found:project.yaml`, which N4's source rule refuses: N4 replaces it by the store copy the plan decided.
- Brief "readers" list names no reader of `gates.go` and misses `rows/testdata/briefs/golden.json`, `forge/tests/test_score.py`, `host_adapter/testdata/knowledge-applicable.golden` (added in part B section 3).
- Review F6 names `free/entry_test.go::say`: `say` is in `free/run_test.go` (`func say(t *testing.T, s local.Store, args ...string)`); `entry_test.go` has a start wrapper calling it. Both files are in N3's owns.
- Review F15 "wire `Answers` in `init()`": the only `init` in `cmd/factory` is in `project.go`, not `main.go` (the first draft named `main.go`); S10 places it in `free`.

Part B (N4, N3, readers, forks, trail, finding map): `forge/specs/20261218-project-knowledge-spec-part2.md`. Split by the Lead at the designer's seam (draft over the 40,000-byte cap, t-10458LOQ `decomposable:`).
