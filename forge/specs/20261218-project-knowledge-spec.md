# Spec: project knowledge with a scope, answers remembered, onboarding on the free road (t-10458LOQ, 18.12.2026)

Intent brief: `forge/specs/20261218-project-knowledge-plan.md` v2 (owner answers W-640LOQ, W-641LOQ, W-642LOQ binding). Node order: N1 -> K0 (Lead probe) -> N2 -> N4 -> N3; phase 5 (MyBooks measurement) is the Lead's. Nodes are numbered by plan phase (N4 = phase 4, N3 = phase 3); the order is serial because N2, N3 and N4 all write `factory/data/assignments.yaml` and `factory/tools/free/` (small choice S1).
manifest: designer: this file. manifest-skip: carry -- the goal plan is the brief (dispatch). test: per node `go test` of the named packages from `factory/` plus the rows walk (`go run ./cmd/factory rows`).

## 1. Frame

### Variety walk (frame spec section 1, axes 1-13)
- axis 1 (language, commands): unchanged; `commands.*` keys found by the performer; no code reads a language.
- axis 2 (surface): not touched.
- axis 3 (tests): onboarding records the project's autotest rules (a rules document, else patterns derived from the framework and written tests, with sample files as sources): role judgment, written as rows with a project-place source; no code reads them.
- axis 4 (readiness): not touched.
- axis 5 (sources): onboarding records where requirement sources live, as rows whose source is the project place; re-read at use (FACTORY 7).
- axis 6 (result place): `docs_place`, `evidence_place`, `accept_target` become writable by her answer (N2); defaults unchanged.
- axis 7 (stands): a row may act on one stand: scope `stand:<name>`, the name taken from live `stand.name` / `stand.variants.<v>.*` key rows (data, N1); an unknown name is refused with its door.
- axis 8 (host): unchanged; onboarding is the same `factory free start` road on every host road (launched, led, solo).
- axis 9 (stops, questions): a question may name a knowledge key, closed options and a scope (N2); `who_answers` writable by answer.
- axis 10 (doc language): `doc_language` writable by answer; onboarding never asks it (W-453JGZ).
- axis 11 (check groups): not touched.
- axis 12 (craft): new page `onboarding`, new action `learn-project`.
- axis 13: CHANGED by W-640LOQ: "first story without onboarding" becomes "no request before onboarding; onboarding is one free request with route `onboard`" (N3 edits the frame line).
narrows: none.

### Invariants touched (frame section 1 lines, factory/RULES.md lines) and the change check each demands (in the DoD of the node named)
- P31 one road (frame 1 "one launcher, one record writer"): onboarding runs on the free runner, asks through `ask`, writes through `knowledge.Add`; check: no new runner, no second question writer, no knowledge writer outside `factory/tools/knowledge` (N3 DoD Grep).
- P13 / RULES Refusals and doors: every new refusal names a command the refused party can run; check: a test opens each door (all nodes).
- RULES Universality "Every config key has a default ... a fact only a person's answer can give lives in the answer registry, which has one writer ... a changed answer appends": person keys get exactly one writer (`knowledge.SetAnswer`, called only from `free said`); history append-only (N1, N2).
- RULES "One artifact, one writer": `onboard.json` written only by the onboard stage; the marker only by the runner's saver (N3).
- RULES Continuity "Every field read has a producer": `scope` in closing files is produced by the stage texts (N4, N3); plan `scope` by the planner text (N4); question `key`/`options`/`scope` by `ask` flags (N2).
- RULES "A gate does not decide on an unknown": unreadable store at start -> start goes on, printed (declared default, N3 edge).
- FACTORY 7 "Старшинство": her answer > found practice > default; a session write cannot replace a person value (N1).
- RULES Contracts "code reads back only the offered tokens, a free answer goes verbatim to the performer": `said` sets a key only when her reply equals one offered option (N2).
- frame axis 13 (above), changed by W-640LOQ (N3).

### Owners and classes of the checks added or altered
| check | node | owner | class |
|---|---|---|---|
| scope form `project|stand:<n>|area:<n>`, `request` refused | N1 | data (code) | shape |
| stand / area name known | N1 | data | xref |
| person key only by answer, value = offered option = her reply | N1, N2 | intent (the person) | safety (P13) |
| session write cannot supersede or stale a person value | N1 | intent | safety |
| `answer:<task>/<n>` source names an answered question | N1/N2 | data | xref |
| source is a project place (not under the work root) or an answer | N4 | data | presence, xref |
| closing-file knowledge rows: text, size, source, scope | N4 | data | shape |
| plan `scope` form and known | N4 | data | shape, xref |
| "lasting, not a result of this request" | N4 | judgment: the final stage, accepted by the Lead's measurement (criterion 4) | judgment (P27) |
| onboarding marker before a request | N3 | intent (W-640LOQ) | presence |
| at most `questions_max` questions per stage | N3 | intent (owner limit 10) | shape |
| T5 onboard.json form | N3 | data | shape, presence |
| route `onboard` iff the request was started `--onboard` | N3 | data | xref |
| asking nothing known, topic coverage, scope judged from her words | N2, N3 | judgment: the asking stage | judgment |

### Direction of error (functions taking a more consequential role)
- `knowledge.Onboarded` becomes a start gate. Wrong "not onboarded" -> a request is refused with the onboarding door (cost: one onboarding, ~2 USD estimate); wrong "onboarded" -> a request runs without onboarding (today's behaviour). Chosen bias: a store that cannot be read lets the request start (printed "project knowledge: unavailable"), so a broken file never blocks work (F8). Adversarial inputs: a hand-written `onboarded` event (the store is the agent's to break; it only skips its own onboarding); a store copied from another project (measurement copies are intended; the marker names its request id).
- Source rule (N4): wrong refusal -> a lasting fact observed only on the running product is not stored (the stage still reports it); wrong acceptance -> the agent's own report re-ingested (OWASP ASI06). Chosen bias: refuse; fork F1.
- Scope filtering (N4): wrong exclusion -> a stage misses a stand's rows (the planner named no scope); wrong inclusion -> another stand's row in a brief (criterion 3). Chosen bias: exclude; the index names every other scope with its row count, so the planner sees what it leaves out.
- `said` setting a key: wrong set -> a right granted she did not give; guarded by exact option match, so free words never set a key.

### project differs / free agent (whole spec; per-node lines below add to it)
- project differs: scope names are the project's own words (stand names from its stand keys, area names from her answer); the question cap 10 is the owner's limit on the factory's own questions, never on project content; topics, file names (`onboard.json`, `knowledge.yaml`), event kinds, flags -> n/a -- package-internal; autotest rules, case storage, commands, sources -> the performer finds the project's own way, her answer where the project cannot show it.
- free agent: a free agent would remember nothing between sessions and re-ask; with this the factory asks once and hands each stage the rows of its stand or area. Not worse: onboarding is one request on the same stages; a free agent outside a flow reads the same store with `factory knowledge applicable`.

## 2. Nodes

### N1 (phase 1): the scope field, person answers, precedence, the marker API
owns: `factory/tools/knowledge/knowledge.go`, `cli.go`, `keys.go`, `knowledge_test.go`; `factory/data/knowledge-keys.yaml`; `factory/tools/host_adapter/testdata/knowledge-applicable.golden`; caller fixes only: `factory/tools/free/save.go::writeFact`, `::knowledge`, `::factReason` (Area -> Scope, `knowledge.Areas` -> `knowledge.Scopes`), `factory/tools/free/save_test.go`.
Behaviour:
1. `knowledge.go`: constants `ScopeProject = "project"`, prefixes `stand:`, `area:`. `func ScopeForm(w string) error`: accepts `project`, `stand:<n>`, `area:<n>` with `<n>` non-empty, UTF-8, no control character, no `:`; the word `request` (any case, also `this request`) -> `errRequestOnly` = "a fact for this request only is not stored: it stays in the request's record with her question and answer"; anything else -> "scope is project, stand:<name> or area:<name>".
2. `func where(e Entry) string`: `e.Area != ""` -> `"area:"+e.Area` (old rows); `e.Scope == ""` -> `project`; else `e.Scope`. Every reader (`selectValues`, `staleTarget`, `rowText`, `clause`, `validateEntry` slots, `Index`, `Rows`, `Selected`, `ContextWithIDs`) keys on `where`. New writes store `Scope = where`, `Area = ""`. `event` gains `Scope string json:"scope,omitempty"`; `observation()` copies it. The file is never rewritten (old rows read as they are).
3. `validateEntry` (read side): accepts (a) `By == "session"`, source non-empty (any form: old rows stay readable), or (b) `By == "person"`, kind `set`, source matching `^answer:[^/\s]+/[1-9][0-9]*$`; `Applies == "all"`; `ScopeForm(where(v)) == nil`. No membership check on read (a renamed stand never bricks the store).
4. `add` (write side), inside the `save` closure (it has the document): `ScopeForm`; membership: `stand:<n>` -> `n` in `stands(d)` = live values of key `stand.name` plus every `<v>` of live keys `stand.variants.<v>.<field>`; `area:<n>` -> `n` in `areas(d)` = live value of key `areas` split on `,` and trimmed, plus areas of old live rows. Unknown -> refused naming the known names and the door: `factory knowledge set stand.name --value <n> --source <source>` for a stand, `factory free ask --task <id> --key areas --options <JSON list>` for an area.
5. Precedence: a session write to a key slot (`key`, `where`) whose live value has `By == "person"` -> refused "<key> (<scope>) is her answer <KN-id>; found practice does not replace it; ask her again: factory free ask --task <id> --key <key> ..."; `stale` by session of a person row -> same refusal. An entry with an `answer:` source is superseded only by another `answer:` entry (`canSupersede`).
6. `func SetAnswer(s local.Store, a Answer) (string, error)`, `type Answer struct{ Key, Scope, Task string; N int; Options []string; Reply string }`: value = `strings.TrimSpace(a.Reply)`; refused unless the key row exists (`lookup`), value is one of `a.Options` exactly, `Scope` passes form and membership (`""` -> project). Writes a `set` event `By: "person"`, `Source: fmt.Sprintf("answer:%s/%d", a.Task, a.N)`, superseding the slot's live value of any writer. Returns `KN-<seq>`. `event.validate`: `secret_patterns*` allowed when `By == "person"`; `work_root` stays refused (fork F2). `checkKeys`: a `By == "person"` row needs only a known key (skips `permits`).
7. Answer-sourced notes: `var Answers func(s local.Store, task string, n int) (AnsweredQuestion, error)` (`AnsweredQuestion{Key, Scope string; Options []string; Reply string}`), set by `cmd/factory/main.go` in N2. In `validateNew`, a session source `answer:<task>/<n>`: `Answers == nil` -> "answers cannot be checked in this build"; error -> "question <n> of request <task> has no answer to cite (<why>); cite it after her answer". `errAnswer` and `sessionObservation`'s `answer:` refusal are removed.
8. Marker: event kind `onboarded` (`Source: "request <id>"`, `By: "factory"`, no entry, no key fields); `func MarkOnboarded(s, task string) error` appends it; `func Onboarded(s) (task string, err error)` returns the last one's request id, `""` when none. No CLI form writes it. `live()` ignores it.
9. `func Scopes(s) ([]string, error)`: `stand:<n>` for `stands(d)` and `area:<n>` for `areas(d)`, sorted (replaces `Areas`).
10. `cli.go`: `--area` replaced by `--scope` in `add`, `get`, `set`, `stale` (`add` default `project`); `runSet` of a person key -> `personOnly(key)`: "<key> is set only by her answer to a question asked with its key: factory free ask --task <id> --key <key> --options <JSON list> --blocks ... --file ...; work goes on with the default: <absent_means>"; `work_root` -> "cannot be set: the store lives in it; only .light-factory is supported".
11. `knowledge-keys.yaml`: row `areas` (default `none`, absent_means "one area: every row is common", asked_when "two or more parts found at onboarding", source `person`, since 1, readers `["knowledge"]`); guidance line 2: "A fact of one stand or area only: write it with --scope stand:<name> or --scope area:<name>; a fact for this request only is not stored." (golden updated).
edges (invariant protected):
- absent store -> empty, `Onboarded` "" (axis 13 change: refusal comes from N3). Store over 1 MiB -> existing refusal (bounded read).
- old rows with no `scope` -> `project`; old `area` -> `area:<a>`, its name stays known (no rewrite; append-only history).
- `--scope request` -> refused, nothing stored (plan "только этот запрос").
- unknown stand/area -> refused naming known ones and the door (Refusals and doors).
- person key from `found:` / any non-answer source / CLI `set` -> refused with the ask door (P13).
- reply not an offered option -> `SetAnswer` refuses; nothing written (code reads only offered tokens).
- two writers of one key: all writes under `save`'s lock; person value never displaced by session; a later answer supersedes an earlier one (append).
- text over `MaxText` (2000 bytes, constant moved here from `save.go::maxKnowledge`) -> refused on every write road.
- options: at most 10, each 1..200 bytes, unique (checked by `SetAnswer` too).
project differs: scope names -> the project's stand keys and her `areas` answer; old projects keep their area words. free agent: not worse; the CLI forms stay one per action.
test (strongest first):
- `knowledge_test.go::TestPersonAnswerSetsKey`: `SetAnswer{raise_permission, Options ["true","false"], Reply " true\n"}` -> `get raise_permission` prints `true (source: answer:T1/2)`; then `set raise_permission --value false --source found:README.md` refused naming `factory free ask`; reply "yes please" -> refused, store unchanged.
- `TestScopeFormAndMembership`: `add --scope stand:local` before `stand.name` -> refused naming `stand.name`; after `set stand.name --value local` -> ok; `--scope area:web` before `areas` answered -> refused; after `SetAnswer{areas, Options ["web, admin","one area"], Reply "web, admin"}` -> ok; `--scope request` -> errRequestOnly; `--scope stand:` -> form refusal.
- `TestOldRowsRead`: a fixture file with `"scope":"project"`, no scope, and `"area":"web"` rows reads; `Index` shows `(area:web)`; `stale <id> --scope area:web` works.
- `TestPrecedence`: person value then session `set` same slot -> refused; session `stale` of it -> refused; second `SetAnswer` supersedes.
- `TestMarker`: `Onboarded` "" -> `MarkOnboarded(T9)` -> "T9"; `list --all` shows the event; `parse` of a file with it passes `CheckWork`.
- `TestAnswerSource`: `Answers` nil -> refused; fake returning no reply -> refused; fake with reply -> `add --source answer:T1/1` ok.
DoD: `cd factory && go test ./tools/knowledge/ ./tools/free/ ./tools/install/ ./tools/host_adapter/ ./cmd/factory/ && go run ./cmd/factory rows`; Grep `--area` over `factory/` non-test = 0 (positive control: `--scope` > 0).
estimate: ~170 nonblank code lines (knowledge.go ~110, cli.go ~20, keys.go ~40), tests ~140.

### K0 (Lead, before N2): the scope probe (spike rule; plan question 5)
12 short replies of a person (6 Russian, 6 English), each with the question it answers and an expected scope label: 3 `request` ("only this time", "для этого запроса"), 3 `stand:<name>`, 2 `area:<name>`, 2 `project`, 2 `unclear` ("usually admin"). One model call each, the project harness model, prompt = N2's `part_answer` text plus the page section of N2 item 5 variant A. Score: wrong scope; `request` stored; `unclear` not asked. Rule: 0 `request` stored and at most 1 other error -> variant A; else variant B. ~0.5 USD. Result goes into N2's dispatch as one line `probe: A|B, errors <n>/12, carrier <path>`.

### N2 (phase 2): the question with key, options and scope; her answer remembered
owns: `factory/tools/free/ask.go` (`ask`, `writeQuestion`, `questionsOf`, `Q`, `saidQuestion`), `factory/tools/free/free.go` (`Usage`, `subcommands["ask"]` flags only), new `factory/tools/free/answers.go` (`AnswerOf`), `factory/cmd/factory/main.go` (one wiring line), `factory/tools/knowledge/keys.go::KeyInfo`, `factory/craft/questions-to-person.md`, `factory/data/assignments.yaml` rows `part_ask`, `part_answer`; tests `ask_test.go` (or the existing ask tests file), `factory/tools/rows/testdata/briefs/golden.json` (rendered rows).
Behaviour:
1. `ask` takes optional `--key <key>`, `--options <JSON list>`, `--scope <scope>` (default `project`, `knowledge.ScopeForm`). Refused with the door in the text: `--options` without `--key`; an unknown key (door `factory knowledge get <key>`; new `keys.go::KeyInfo(s, key) (person bool, answered string, err error)`, `answered` = the slot's live person KN-id); a person key without `--options`; options not a JSON list of 1..10 unique strings of 1..200 bytes, or not `s.Check` clean. `answered != ""` -> the print adds "note: <key> already holds her answer <KN-id>; asked again" (no refusal: the stage judges).
2. `writeQuestion` writes `key`, `options`, `scope` when set (omitted otherwise); `questionsOf` reads them into `Q.Key`, `Q.Options`, `Q.Scope`.
3. `saidQuestion`: after `writeReply` succeeds and `q.Key != ""`: `knowledge.SetAnswer(s, Answer{q.Key, q.Scope, rec.ID, n, q.Options, body})`; print "her answer sets <key> = <value> (<scope>) as <KN-id>", or on refusal "her words name no offered option, so <key> stays as it was; the asking stage gets her words" (any other store error printed with its reason). `said` never fails after her words are recorded. Written in every request state (her answer outlives the request; small choice S5).
4. `answers.go::AnswerOf(s, task string, n int) (knowledge.AnsweredQuestion, error)`: `lookup`, `readRows`, `questionsOf` (the one reader); no question n -> error "no question <n>"; empty reply -> "not answered yet". `main.go`: `knowledge.Answers = free.AnswerOf` before the command table runs.
5. `questions-to-person.md`, section "Where her answer acts". Variant A: decide where a lasting fact of her answer acts (this request only: not stored; `stand:<n>`; `area:<n>`; project); when her words do not say it, the question offers these as answers (W-641LOQ). Variant B: always offer them as answers. Both: her keys are asked with `--key`/`--options`; a fact from her answer is `factory knowledge add --source answer:<task>/<n> --scope <scope>`, named in your report.
6. `part_ask` adds one sentence on `--key <key> --options '<JSON list>' [--scope]`. `part_answer` gets slot `task_id` (the `answerTurn` render in run.go passes it) and: "A lasting fact in her words: record it now with factory knowledge add --text <fact> --source answer:%(task_id)s/%(n)d --scope <scope>; words for this request only stay here."
edges: answer with no question (`said --question 9` of 2) -> existing refusal; `knowledge add --source answer:T/9` -> refused "no question 9"; source to a question not yet answered -> refused "cite it after her answer"; unattended or comparison mode -> questions carried, nothing answered, no key set; reply over 1 MiB -> existing bound; a launched stage cannot run `said` (launch guard), so a stage cannot answer its own key question.
project differs: option values are the project's (paths, names); the scope words are data forms. free agent: a free agent asks in chat and forgets; here the answer persists, and her free words still reach the stage verbatim.
test (strongest first):
- `TestKeyQuestionAnswered`: ask `--key raise_permission --options '["true","false"]'`, `said` "false" -> store `raise_permission` = false by person, print names KN-id; `said` "maybe" on a second question -> no key, print says so.
- `TestAskKeyRefusals`: person key without options; options without key; unknown key; 11 options; `--scope request` -> each refused with its door text.
- `TestAnswerOfCitation`: `knowledge add --source answer:<id>/1` before `said` refused, after accepted (through the wired `Answers`).
- `cmd/factory` test: `knowledge.Answers` non-nil after `main` wiring (call through `run`).
DoD: `cd factory && go test ./tools/free/ ./tools/knowledge/ ./cmd/factory/ && go run ./cmd/factory rows`.
estimate: ~110 nonblank code lines (ask.go ~70, answers.go ~25, keys.go ~10, main.go 1), tests ~110.

Part B (N4, N3, readers, forks, small choices, contradictions, trail): `forge/specs/20261218-project-knowledge-spec-part2.md`. Split by the Lead at the designer's seam (draft over the 40,000-byte cap, t-10458LOQ `decomposable:`).
