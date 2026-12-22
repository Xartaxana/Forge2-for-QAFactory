# Draft: project knowledge does what the idea says, with less code and one way (designer t-10775IMT, 22.12.2026)

Rests on the owner's words W-692IMT, W-688IMT and W-691IMT (item 2), and on decision D-88IMT. Input: forge/specs/reviews/20261222-knowledge-code-review.md (the review; findings are cited by its numbers 1..12). Two nodes, serial: K1 (findings 1-4) -> K2 (findings 5-12). Both are written on the code as it stands after R1, R2 and N3 of forge/specs/20261222-safety-exit-check-draft.md. R1 already removes the rows hook_registration, closed_points and publish_commands, the `outward_write` pending mark, the reader `outward_write` of docs_place/evidence_place, and the hook's readers of those two keys. This draft does not touch those again.

designer: this file. manifest-skip: none. No shell in this role: every count marked `estimate` carries the command the Lead runs.

## 0. Contradictions and analogs noticed
- C1, finding 5 against RULES: the review drops the `since` column. factory/RULES.md (Universality, "Every config key has a default") says "every template key has `since` and `absent_means`". That is already the owner's word, so K2 keeps `since` and moves its check into the package's Go test. Dropping it needs RULES amended first: fork F5s.
- C2, finding 5 against rows: `pending_readers` in knowledge-keys.yaml is also read by the record-schema walk. rows/walk_data.go::walkReaders accepts a schema field reader with no file when it is pending. record-schema.yaml names `docs_build` (C3-5) and `grounding` (A8), and neither has a package (Glob `factory/tools/{docs_build,grounding}/*.go`: 0 files; positive control `record`, `exit_check`: hits). So removing the walk whole would turn about 80 schema rows into CI findings. K2 moves those two marks into record-schema.yaml. This is a small choice, closed in section 6.
- C3, finding 3 against finding 1/6: under the chosen direction, a removed key's stored row is *skipped*. It then no longer reaches a stage. The write side already stores an unknown key as text ("<key>: <value>", knowledge.go::set). So the read and the write treat one input two ways. The code argues for reading such a row as text: fork F3t. The card follows the Architect's direction.
- C4, finding 10 (`applicable`): the verb has three readers outside the package. measure/tools/arm.py runs `factory knowledge applicable` and cuts its print (FENCE, COMMON). forge/tests/test_score.py fakes the verb and reads host_adapter/testdata/knowledge-applicable.golden as CTX. data/gate-rules.yaml `on_unknown` says "default: knowledge applicable at exit". All of them are in K2's owns.
- C5, finding 6 (`work_root`): dashboard/cmd.go::page refuses with "free the folder or set `work_root`". That door is a refused command (errWorkRoot). It is in the node's reach, so K2 fixes it.
- C6, findings 9/12 against the sibling draft: the sibling free-merge draft (free, journal, collect, secret_rows, paths) shares free/*.go and journal/tickets.go with K1/K2. The Lead orders them serially. Recommendation: K1 and K2 land first, because they remove callers the merge would otherwise carry.
- Analog not among the twelve findings: some key names are branched in code (secretPatternKey, stands, areas). Each is its key's one reader, not closed variety in a second place. It is reported, not widened.
- F2/F3 of the review were traced, not run. The cards' red-before rows are the run.

## 1. Section 1: invariants, variety walk, owners of checks

Invariants touched (factory/RULES.md, by heading):
- Universality, "a project onboarded on an older version runs without re-onboarding". K1 turns the read-time refusal of a narrowed row into a skip. K2 removes key rows and the fields `area`/`by: person` from the code. Change check: the measured store (measure/free-path/onboard/knowledge.yaml, 75 events, read whole) is copied into a test fixture and read after each node (K1 row 6, K2 row 1). K2 step 0 measures whether a release ever wrote `area`.
- Refusals and doors: K1 removes the `startOver` refusal for a narrowed row. K2 removes the install refusal and one dead door (C5). Every refusal left still names a reachable command. Change check: K2 row 5.
- Contracts between code and roles: K1 gives the rights contract its producer (the answer turn already writes answer-cited rows) and gives `stale` its road. Change check: K1 rows 1 and 3.
- Minimal code: K2 removes about 280 lines. Every field read keeps a producer (Continuity): K2 removes keys with no producer and no reader.
- One action, one way: one id list (K1), one scope check, one printer, one `set` behaviour, one store reader, one fence home (K2). Change check: the Grep lines in K2's DoD.
- Writing factory code / W-691IMT item 2: the table's self-checks leave the request path for a Go test (K2).
- Changing the factory: a producer and its readers change in one commit. Each node's readers are listed in section 4.

Variety walk (frame spec section 1, axes 1..13):
- Axes 1-9, 11-13: `variety: none` -- no card adds, reads or changes a command, surface, test form, source route, destination, stand, stop, group or onboarding rule value set. The kept keys (commands, stand, areas, secret_patterns) are read as before.
- Axis 10 (language) narrows only if F6 doc_language (a) is chosen: the key leaves, English stays the default (FACTORY section 7, "Язык документов"), and her word stays a text row that every stage gets. That narrowing is fork F6.

Owners and classes of the checks added or altered:
- K1 "an answer-cited row is always handed" (handedTo): owner intent (FACTORY section 7: "Строки о правах приходят всегда"), class presence.
- K1 read of a row the table no longer permits -> skipped: owner data (code), class shape. The write refusal (same `permits`) is unchanged: data, shape.
- K1 T1 id membership: data, xref (plan id against live ids).
- K1 closing-file `stale` row: data, shape (form) + xref (live id). The answer rule stays safety (P13: only her new answer replaces or stales her answer).
- K2 one scope check: data, xref. K2 table checks -> Go test: data, shape, CI only. K2 install check removed: it was data, shape.

Direction of error and awkward inputs: handedTo takes a more consequential role (it now hands every answer-cited row). See K1, "direction of error".

## 2. Card K1 -- the knowledge code does what the idea says (findings 1, 2, 3, 4)

owns: factory/tools/knowledge/{knowledge.go,keys.go,cli.go,knowledge_test.go}; factory/data/knowledge-keys.yaml (the six rights rows); factory/tools/free/{run.go,gates.go,save.go,state.go,brief.go,run_test.go,gates_test.go,save_test.go,brief_test.go,prints_test.go}; factory/craft/onboarding.md (the "Recording" bullet); factory/data/assignments.yaml (the closing-row form sentences of the rows whose text says "anything else, a permission included"; Grep finds 4); forge/mechanisms.json (row factory/data/knowledge-keys.yaml, `protects`).
Needs: R1, R2 and N3 merged (R1 edits knowledge_test.go, patterns.go and knowledge-keys.yaml). Forks F1 and F4 answered. The card is written on F1 (a) and F4 (a). If either fork comes back (b), the steps it names change, as section 5 prices.

Steps:
1. Finding 1, on F1 (a): in knowledge.go::handedTo the last clause `e.Key != "" && d.rules.lookup(e.Key).Source == "person"` becomes `fromAnswer(e.Source)`. A row of the project, or of a listed scope, that cites the person's answer is always handed, whether it is a note or a key row. Remove `document.rules` and its assignment in keys.go::checkKeys (handedTo is its one reader; the builder confirms with a Grep for `\.rules\b` in the package). Remove the rows access_scope, access_denials, verified_targets, raise_permission, who_answers and stops_waived from knowledge-keys.yaml. Rewrite Selected's doc comment ("the rows that cite the person's answer"). mechanisms.json row `protects`: "Define observed fields and defaults of the keys a tool reads".
2. Finding 2: add `func ids(d document) []string`, every live id in store order, all scopes. `Index` becomes `Index(s) (text string, live []string, err error)` and returns `ids(d)`. ContextWithIDs returns `ids(d)` too, so a key row's id is no longer missing. In free/run.go::problems, the second read `knowledge.ContextWithIDs` goes; `droppedKnowledge` gets Index's `live`. Callers that ignore ids (brief.go, state.go::handed) take `_`.
3. Finding 3: in keys.go::checkSet, a row that `permits` refuses is noted on `d.skipped` like a stray key, never `fileDoor`. `skipped` holds the reason, so the context line says either "names key X, which knowledge-keys.yaml does not list" or "names key X in a form knowledge-keys.yaml no longer permits". The write keeps `keyRefusal` as is (refusals stay on the write).
4. Finding 4, on F4 (a): the closing-file row gains a third form, `{stale: "KN-<n>", why, source}`.
   - free/gates.go::rowFormProblems accepts it: `stale` and `why` non-empty, no text/key/value, `why` within MaxText. `rowWhereProblems` checks its `source` as today; `scope` is not asked.
   - free/save.go: `fact` gains `stale, why`, and factOf reads them. writeFact calls `knowledge.Stale(r.s, f.stale, f.why, f.source)` and writes a `knowledge_staled` row {id, why}. A refusal is a `knowledge_not_written` row with the reason, as today.
   - free/state.go: the end print adds "knowledge marked stale: KN-n (<why>)" next to "knowledge written".
   - knowledge.go: `stale` becomes exported `Stale(s, id, why, source string) error`, with `by` fixed to "session" and scope "". The CLI `stale` keeps `--scope` through a private `staleIn(s, id, why, source, scope)`.
   - craft/onboarding.md Recording, and each of the 4 assignments sentences, gain one clause: "a row that is no longer true is `{stale: KN-<n>, why, source}`; only a row citing their answer stales a row that cites theirs".
   - The `fact.live()` duplicate check skips stale rows.

edges and invariants:
- A stored store reads with no re-onboarding: the event format is unchanged and no new event kind is added, because `stale` events already exist (validateStale).
- Secret masking untouched. The session row of secret_patterns still refuses the file (event.validate). That branch is the masking guard and a non-goal here.
- Every refusal kept names its door.
- An answer-cited row is handed whole (no cut), as named rows are today.
- The T1 leftover text for an id that is not live is unchanged.

direction of error:
- Step 1 hands more: every answer-cited row of the project, plus those of listed scopes. On the measured store that is 13 project rows (seq 3 stand.name, seq 9 areas, KN-57, 59, 60, 65-72) of 64 live project rows (counted on the file read whole; 10 rows are stand:local). A stage gets more tokens. It never misses her permission.
- Step 3 lets a store read that today refuses. The skipped row's content no longer reaches a stage, but it is named in the context and in `list --all`.
- Step 4 adds a road. A session cannot stale her answer (answerRule), so the error stays on the side of keeping her word.

awkward inputs:
- a `found:` note whose text says "you may push": not answer-cited, so it is not always handed (data, not a right; the KnowledgeLabel says so);
- a hand-edited row claiming `answer:x/1`: always handed. The read never checks that the answer exists, the write does. It is her own file;
- 200 answer-cited rows: all handed. There is no cap, by FACTORY section 7 ("Число строк не ограничивается");
- a narrowed row that a later row supersedes: the skipped row ends nothing (ended skips it), so the later row's `supersedes` names a row that is not live. Today that refuses in validateEntry. That runs in parse before the table is read, so it is unchanged and the row stays readable as today;
- `{stale: KN-9}` where KN-9 is a key row: allowed, and the slot falls back to its default;
- a stale row naming another scope's id: allowed, because the id is global;
- a stale row and a key row on the same slot in one file: key rows are written first (save.go order), then stale. The builder pins that order.

test (strongest first):
| # | row | red-before |
|---|---|---|
| 1 | Selected(ids none, scopes none) on a store holding a project note citing `answer:r-1/1` and a `found:` note: the answer note is in `shown`, the found note is not | red: only person-source key rows are handed |
| 2 | knowledge_test: a copy of the key table drops `screenshot` from commands; a store holding `commands.screenshot` reads; Context names it "no longer permits"; `Set commands.build` on the same store succeeds | red: fileDoor refuses read and write |
| 3 | save.json `knowledge: [{stale: KN-2, why, source: found:x}]` over a store whose KN-2 is a found note: the store gains a stale event, Index no longer lists KN-2, the end print names it | red: rowFormProblems refuses the form |
| 4 | the same stale row aimed at an answer-cited KN-3 -> `knowledge_not_written` with answerRule's reason, and KN-3 stays live | red: form refused (passes for the wrong reason before) |
| 5 | T1 over a plan naming a key-row id from the index (KN-3 `commands.test`) -> no `knowledge_dropped`; a plan naming KN-99 -> the leftover, text unchanged | red: KN-3 is dropped today |
| 6 | the measured store (fixture copy of measure/free-path/onboard/knowledge.yaml) reads; Index lists the same project rows as before the node (golden taken on the base) | guard: green before |
| 7 | a store holding a removed rights key row (`raise_permission`, answer-cited) reads; the row is skipped and named | red: today it is live; after step 1 it is a stray key |

DoD: in factory/, `go build ./...`, `go vet ./...`, `go test ./tools/knowledge/ ./tools/free/` green. Checks:
- `Grep "d.rules|Source == \"person\"" factory/tools/knowledge/` (non-test) -> 0 hits; positive control: `Grep "Source != \"any\"" factory/tools/knowledge/keys.go` -> 1.
- `Grep "access_scope|raise_permission|who_answers|stops_waived|access_denials|verified_targets" factory/ -i` (non-test) -> 0; positive control: `Grep "secret_patterns" factory/data/knowledge-keys.yaml` -> 1.
- `Grep "stale: KN" factory/craft factory/data/assignments.yaml` -> 5.
project differs: a project's own words for permissions stay its own text rows, so no form is fixed. A project with no answers gets nothing more. A project with a narrowed or removed key reads its store and sees the skipped row named. `n/a -- package-internal` for the event format.
free agent: not worse. A free agent re-reads her answers whenever it chooses, and K1 makes the factory hand them to every stage. On the agent-led road the same `free next` brief is built by the same Selected, so the agent outside a flow gets the same rows.
harness no package file names (W-662LOQ): works. Nothing here reads a harness or a profile.
estimate: code removed about 12 lines (rights clause, rules field, checkSet refusal, ContextWithIDs call), changed about 15, added about 35 (ids 6, Index 3, stale form 8, writer 10, print 4, Stale export 4). Data: 6 table rows out, 5 instruction clauses in. Tests: about 7 functions added or changed. Expected built: 45-70 lines touched (changed lines took about 2x in the old slice).

## 3. Card K2 -- less code and one way (findings 5 to 12)

owns: factory/tools/knowledge/{knowledge.go,keys.go,cli.go,patterns.go,knowledge_test.go,patterns_test.go}; factory/tools/local/{fence.go (new),fence_test.go (new)}; factory/data/knowledge-keys.yaml; factory/tools/free/{ask.go,brief.go,state.go,run.go,gates.go,onboard.go,save.go and their tests}; factory/tools/install/{state.go,swap.go} (the CheckWork function and call only) and the install test of it; factory/cmd/factory/{project.go,project_test.go,testdata goldens that pin a knowledge print}; factory/tools/journal/tickets.go and local/store.go (field Prefix), only on F6 ticket_prefix (a); factory/tools/dashboard/{page.go,cmd.go,page_test.go} and factory/data/dashboard.yaml (only on F6 doc_language (a), and the C5 door); factory/tools/rows/{walk.go,walk_data.go,package.go,schema.go,walk_test.go}; factory/data/{record-schema.yaml,gate-rules.yaml}; factory/craft/stand.md (the parallel_max line); factory/tools/host_adapter/testdata/knowledge-applicable.golden (renamed knowledge-list.golden); measure/tools/arm.py; forge/tests/test_score.py; forge/mechanisms.json (rows knowledge, knowledge-keys).
Needs: K1 merged. Forks F5s, F6 and F3t answered. Step 0's measurement is in `given`.

Step 0 (measuring step; the card stops here until its file is in `given`): the Lead runs
`git log --oneline -S"\"area,omitempty\"" -- factory/tools/knowledge/knowledge.go` and `git log --oneline -S"personRow" -- factory/tools/knowledge/knowledge.go`, then `git tag --contains <first sha>` for each, and saves the output to a scratch file.
- What I checked without a shell: the one measured store (Glob `**/knowledge.yaml` over the repo: 1 file) holds no `area` and no `by: person`. No current writer sets either: validateNew refuses Area, keyedRow writes none, runAdd/runSet refuse a writer other than session. The fixtures that hold them (knowledge_test.go, free/save_test.go) call them "old rows".
- A tag or release on the list means Area and personRow stay, and only the flags leave.

Steps:
1. Finding 5: from knowledge-keys.yaml remove the columns `asked_when`, `readers` and `pending_readers`. `since` stays per C1/F5s. From keys.go remove keyRule.Asked and Readers, keyTable.Pending and PackageReaders. In rows:
   - walk.go loses the PackageReaders call;
   - walkReaders reads the pending marks from `Schema.Pending` (new field `pending_readers` in record-schema.yaml: `{"docs_build":"C3-5","grounding":"A8"}`);
   - walkPending keeps its "built; drop its mark" and NotBuilt cases over that map and drops `named`;
   - package.go::loadOtherData loses its PackageReaders call (finding 11).
2. Finding 6, per key as recommended in F6:
   - delete the rows work_root, accept_target, linter, repositories, docs_place, evidence_place, parallel_max, test_timeout_s, marathon_minutes, case_id_form, caps, mock_base, change_ref;
   - on F6 (a) also ticket_prefix and doc_language;
   - with them goes the code:
     - errWorkRoot, the work_root branches in event.validate and keyRefusal;
     - keyRule.PlacePrefix, placeValue, the placeValue branch of keyRefusal and of permits;
     - on ticket_prefix (a): Prefix, DefaultPrefix, Store.Prefix, the prefix block of cmd/factory/project.go::prepare, and journal/tickets.go reading a package constant `const ticketPrefix = "LOCAL"`;
     - on doc_language (a): dashboard/page.go::language and its call, and the three `lang_*` texts in dashboard.yaml;
   - craft/stand.md: "is the key `parallel_max`" -> "is a knowledge row: the project's practice or the person's word, else the stage's default";
   - dashboard/cmd.go::page door: "free the folder or set `work_root`" -> "free the folder".
   - The keys left: commands, stand, areas, secret_patterns, plus ticket_prefix/doc_language if their fork goes (b).
3. Finding 7: delete knowledge.CheckWork and install.CheckWork, and the call in install/swap.go::install. cmd/factory/project.go::prepare loses `unread := install.CheckWork(...)` and its early return. A broken store is reported by the first reader: the free brief prints "project knowledge: unavailable -- ..." with startOver, and the knowledge verbs refuse.
4. Finding 8: Context prints `Outside(s, KnowledgeLabel, wholeRows(s, live(d)))`, then the skipped lines, then the guidance (`fenced` keeps the guidance and loses the ids line). Remove the `rank: found` JSON lines, areaLine and `knowledge_given:`. Entry.viewed stays (`list --all`).
5. Finding 9: export `ScopeKnown(s local.Store, w string) error` (knownScope's text and door; it reads the store). free/run.go::unknownScopes calls it per plan scope. `Scopes` goes (run.go was its one caller).
6. Finding 10:
   - `set` loses `strict`, so the CLI stores a field the key does not take as text, as the saver does, and prints "stored as entry KN-n: no factory tool reads <key>";
   - the flags `--by`, `--applies` and `--link` go, with defaults() and the three "writer must be session" checks;
   - the verb `applicable` goes (shapes row, usage text);
   - Area, `where`'s area case, personRow, and validateNew's Area and Applies cases go, subject to step 0;
   - Entry and event keep `by`, `applies` and `link` as stored fields (section 6, S1);
   - state.go prints "judge each: factory knowledge list";
   - gate-rules.yaml `on_unknown` -> "default: knowledge list at exit";
   - arm.py and test_score.py use `knowledge list`, and the golden is renamed knowledge-list.golden in project_test.go and test_score.py.
7. Finding 11: loadTable keeps the file read, the decode and `Version != 1`. The row validity (key, default, absent_means, since == 1, source person|any), the duplicate check, the ticket_prefix row check and the guidance check move to `TestKeyTable` in knowledge_test.go. It reads `../../data/knowledge-keys.yaml` and runs in CI with the package's tests.
8. Finding 12, the merges:
   - `find(d, func(Entry) bool) (Entry, bool)` serves exact, staleTarget, canSupersede and Line;
   - `names(d, func(Entry) []string) []string` serves stands and areas;
   - SecretPatterns sorts with `slices.Sorted(maps.Keys(values))`;
   - `ended` folds into `live`;
   - one `refusal(format, args...)` builds fileDoor, wholeFile and unreadable, with startOver appended once;
   - five views become three: `Quoted` (exported; the private `quoted` and `field` go, and `field` is `flat(view())` at its two sites), `inline` and `flat`;
   - `Context` is the one printer (ContextWithIDs goes; K1's ids come from Index), and `add` is renamed `Add`;
   - free/onboard.go::onboardRefs takes Index's live ids once and checks each ref against them, replacing the Texts probe and Line per ref.
   The fence moves to factory/tools/local/fence.go: view as `View`, Redacted, Outside, fence, dataFence, blank, marked, markers, DataLabel and RowLine. KnowledgeLabel stays in knowledge. Callers in free/ask.go, brief.go and state.go import local. The fence tests move with it.

edges and invariants:
- An existing store reads after K2 with no re-onboarding: a row of a removed key is skipped and named (K1). The event format is unchanged.
- Secret masking untouched: the order inside View is byte-identical, and so is JoinSecretPatterns' door.
- No exported name is left without a non-test caller (go-dead).
- An older binary reads a store written after K2, because the stored fields are unchanged.
- The rows walk still reports a schema reader with neither a file nor a mark.

direction of error:
- Step 3 lets install proceed over a broken store, and the break shows at the first knowledge read instead. The person loses nothing, because the door is the same startOver.
- Step 6 stores more as text where the CLI refused. A wrong field name becomes a note a stage reads, never a key a tool obeys.
- Step 7: a bad table ships only if CI is skipped. The Go test is the guard, by W-691IMT item 2.

awkward inputs:
- a store holding `"area":"web"` (after step 0 says no release wrote it): the whole file refuses with startOver. That is the price F10 accepts, and the test pins the door;
- a store with a `work_root` set event: skipped and named (today it refuses the file);
- `knowledge set commands.nope --value x`: stored as text, exit 0;
- `knowledge add --link a`: a usage refusal naming the form;
- a plan scope `stand:x` where x is unknown: the T1 text is ScopeKnown's, naming the known stands and the stand.name key-row door;
- a fenced text with a line `data from x` or ``` ```` ```: quoted or widened, exactly as before (the moved tests).

test (strongest first):
| # | row | red-before |
|---|---|---|
| 1 | the measured store fixture reads; Context prints `- KN-n: ...` lines (scope-prefixed), no `rank:`, no `knowledge_given:`; arm.py's FENCE/COMMON cut of `knowledge list` finds one fence and the guidance line | red: rank lines, `applicable` verb used |
| 2 | install over a project whose knowledge.yaml is `version: 2` succeeds; then `free start` prints "project knowledge: unavailable -- ... move knowledge.yaml aside" | red: install refuses |
| 3 | CLI `knowledge set commands.nope --value x --source found:README` -> exit 0, "stored as entry"; the saver gives the same store state | red: CLI refuses (strict) |
| 4 | `knowledge applicable`, `add --by session`, `add --applies all`, `add --link x` -> usage refusal exit 2 | red: all accepted |
| 5 | T1 with plan scope `area:nope` -> the problem text equals ScopeKnown's error text | red: two texts today |
| 6 | a store holding a `work_root` set event and a `doc_language` set event reads; both skipped and named | red: work_root refuses the file |
| 7 | TestKeyTable fails on a table copy with a duplicate key, a blank guidance line, `since: 2` | red: the test does not exist (checks live in loadTable) |
| 8 | rows walk on the package: `docs_build` and `grounding` NotBuilt from record-schema.yaml; a mark naming a built reader -> finding | red: marks read from knowledge-keys.yaml |
| 9 | dashboard `page` failure text has no `work_root`; on F6 doc_language (a) the page has no doc_language line | red: both printed |
| 10 | on F6 ticket_prefix (a): `journal start` with no --story assigns LOCAL-1 with no knowledge file and with a broken one, printing no knowledge line | red: broken store prints "unavailable" |

DoD: in factory/, `go build ./...`, `go vet ./...`, `go test ./tools/knowledge/ ./tools/local/ ./tools/free/ ./tools/rows/ ./tools/install/ ./tools/dashboard/ ./tools/journal/ ./cmd/factory/` green; `python -B forge/tools/go_checks.py dead` clean (CI); `python -B -m pytest forge/tests/test_score.py -q` on CI. Checks:
- `Grep "PackageReaders|CheckWork|ContextWithIDs|applicable|asked_when|pending_readers|errWorkRoot|placeValue|personRow|knowledge_given|rank: found" factory/` (non-test Go and data) -> 0. Positive control: `Grep "startOver" factory/tools/knowledge/knowledge.go` -> hits.
- `Grep "func (Outside|DataLabel|View)" factory/tools/` -> hits only in local/fence.go.
- `Grep "knowledge applicable" measure/tools forge/tests` -> 0. Positive control: `Grep "knowledge list" measure/tools/arm.py` -> 1.
project differs: a project that set a removed key keeps its row in the file, skipped and named, and can re-say it as text. A project's ticket form: on F6 ticket_prefix (a), the factory's own assigned id stays LOCAL-n and never takes the project's tracker form (section 5 prices it). `n/a -- package-internal` for the table columns, the fence's home and the verbs.
free agent: not worse. Fewer verbs and one print. A free agent outside a flow reads the store with `factory knowledge list` (it was `applicable`, the same print).
harness no package file names (W-662LOQ): works. Nothing reads a harness name.
estimate (code lines, non-test):
- removed about 280: F5 25, F6 about 45 (with dashboard and prefix), F7 30, F8 45, F9 30, F10 40, F11 22, F12 45;
- added about 35: ScopeKnown export 3, Schema.Pending 2, find/names/refusal 20, ticket const 2, TestKeyTable is test code;
- moved about 90 (the fence into local).
Tests: removed about 300 lines (estimate, not verified), changed about 30 functions. Expected built: 250-320 removed, 40-60 changed.

## 4. Readers (who else reads each touched file; one line each)
- knowledge/knowledge.go, keys.go, cli.go: free (ask, brief, gates, onboard, record, run, save, state, answers), cmd/factory (main, project), dashboard/page.go, install (state, swap), rows (walk, package). Each changes in its node as listed. exit_check's `knowledge.ID` is a pagescheck rule variable, not this package: unchanged.
- knowledge/patterns.go: cmd/factory/project.go::openStore (JoinSecretPatterns). Unchanged in signature; its sort changes in K2.
- data/knowledge-keys.yaml: knowledge/keys.go (K1, K2), rows (K2), knowledge_test/patterns_test (K1, K2), free/brief_test.go (pins the guidance: unchanged), rows_test.go (1 hit: the builder re-runs it), forge/mechanisms.json (K1).
- data/assignments.yaml: rows/assignments.go (shape, unchanged), free/brief.go (prints the text: unchanged code), rows/testdata/briefs/golden.json and the free prints goldens (changed in K1 if they pin the sentence).
- craft/onboarding.md, craft/stand.md: craft-pages.yaml (by name: unchanged); read by roles only.
- free/run.go, gates.go, save.go, state.go, brief.go, onboard.go, ask.go: package-internal plus their tests. The sibling free-merge draft (C6) changes in its own stream.
- local/fence.go (new): readers are knowledge and free (K2). The local package's other readers are unchanged.
- install/state.go, swap.go: cmd/factory/project.go (K2). The sibling install draft owns the rest: unchanged by K2.
- cmd/factory/project.go: R1/R2 owned it before (serial). journal reads Store.Prefix (K2 on F6 (a)).
- journal/tickets.go, local/store.go (Prefix): cmd/factory/project.go, journal tests. Every `Store{...}` literal with Prefix: Grep `Prefix:` in factory tests, by the builder.
- dashboard/page.go, cmd.go, data/dashboard.yaml: dashboard tests (K2).
- rows/walk*.go, schema.go, data/record-schema.yaml: rows tests, record (reads the schema: a new optional field, DecodeJSON strict, so it lands in the same commit), forge/tools that read record-schema (Grep `record-schema` in forge/tools: the builder lists the hits).
- data/gate-rules.yaml `on_unknown`: exit_check (prints it): a text change; the builder greps tests for "knowledge applicable at exit".
- host_adapter/testdata/knowledge-applicable.golden: cmd/factory/project_test.go, forge/tests/test_score.py (CTX) -> both renamed in K2.
- measure/tools/arm.py, forge/tests/test_score.py: CI and measurement only (K2).
- Readers-search blind spots (critic.md, Review form and plan gate), searched over READER_ROOTS less RECORDS (forge/tools/dispatch.py):
  - pinned values: `knowledge-keys|pending_readers|asked_when|place_prefix` -> 65 hits in 12 files, all listed above; `knowledge.applicable|knowledge applicable|knowledge-applicable` (applicable -i over tests, tools, data, START, craft) -> live hits in project_test.go, state.go, gate-rules.yaml, arm.py, test_score.py, all listed; `knowledge_given|rank: found|story area` -> knowledge.go, knowledge_test.go and the golden live, the rest records.
  - transitive readers: free's brief goldens and arm.py's cut read the Context print (listed).
  - built name: the golden filename, renamed in two readers.
  - short stem: `Prefix` (Grep `\.Prefix\b` non-test: project.go, journal/tickets.go, record and rows' own Section.Prefix, which is unrelated).
  - prose out of scope: forge/specs records name these verbs and are unchanged.
  - stale base: no shell, so `base <sha8> is origin/main` is not measured. The Lead checks it at acceptance.

## 5. Forks (for the Lead and the owner; each with its price)
- F1, how a permission she gives always reaches a stage.
  - (a) the rights mark is set from the answer source. The code argues it needs no stored mark, because "set from an answer source" is the source itself, so handedTo hands every answer-cited row. The six keys and the rights clause leave. Price: about 4 code lines out, 1 changed, 6 table rows out, no instruction change, and no store-format change. Every stage gets every answer-cited row (13 of 64 project rows on the measured store). A stored mark `rights: true`, judged by the writing stage, would instead cost a new closing-row field, a gate check, 4 instruction sentences and a new stored field that breaks a rollback (DisallowUnknownFields): about +25 lines.
  - (b) the instructions write the six keys as key rows. Price: 0 code and about 5 instruction clauses. The stage must map each permission onto one of six free-text keys with no fields. A permission that maps onto none of them plainly stays a note that is not always handed: the measured store's KN-69 ("bugs go only into the factory's report") is one.
  - Recommend (a) with the derived mark, the Architect's lean.
- F4, marking knowledge outdated.
  - (a) a `stale:` closing-file row plus one craft clause. Price: about +25 code lines in free, +4 in knowledge, 5 instruction clauses. FACTORY section 7 holds as written.
  - (b) the stale road leaves. Price: about -79 lines (the review's count), less about 10 kept so stored stale events still read. FACTORY section 7 "Устаревшее выводится из оборота" then needs her word. A note can never leave circulation: it can only be outvoted by a newer note.
  - Recommend (a), the Architect's lean. The code does not argue against it.
- F6, keys with no reader or no producer (after R1; positive control: secret_patterns 8 hits, doc_language 3, review spot-check; my Grep over non-test Go and over craft, START and data, with knowledge-keys.yaml as its own control).
  - ticket_prefix. (a) delete it. The project loses nothing it has today, because Prefix returns the package default for every project. What it never gets: factory-assigned ids in its own tracker form (`XPAN-n` instead of `LOCAL-n`). That form would also make an assigned id look like a real tracker ticket, which the person could mistake for one. Price: -25 lines (Prefix, DefaultPrefix, Store.Prefix, the prepare block) +2 (journal constant). (b) use it. Prefix returns the stored value; the onboarding question about the ticket form writes it as a key row (an instruction producer); and a check is needed that it is not a live tracker prefix. Price: about +10 code lines, 2 instruction clauses, and one answer of hers. Recommend (a).
  - doc_language. Today the cost page shows "doc_language is not set: English, printed" for every project. The key is person-only, never asked (craft: "Never ask for the documentation language"), and the instructions write her word as a text row, so it is never set. (a) delete it with the dashboard reader. Price: -16 code lines, -3 data lines; her word "write docs in Russian" stays a text row, which every stage gets through F1 (a). (b) make it producible: an instruction clause allowing it as a key row, and a reader that writes documents (none is built; the dashboard alone prints a line). Price: +2 clauses, and the page keeps a line that informs no decision. Recommend (a).
  - work_root, accept_target: delete (a). work_root exists only to be refused. accept_target has no reader (docs_build, C3-5, not built). Price: -13 lines. (b) keep them for C3-5: the dead code stays until it is built. Recommend (a).
  - linter, repositories, docs_place, evidence_place, parallel_max, test_timeout_s, marathon_minutes, case_id_form, caps, mock_base, change_ref: no Go reader after R1, and no instruction producer (key rows are allowed only for stand, commands, areas or a key already in the brief). (a) delete the rows. A stage keeps writing such a fact as a text row and reads it as text. Price: 11 data rows and the craft/stand.md line; no code. (b) give each a producer and a reader in the same commit (RULES: one commit carries the row, the read and the asking topic): one reader per key in a stage not yet built (C4-1, C4-4, A9 and others). Recommend (a). A key comes back with its reader's card.
  - The six rights keys: they follow F1.
- F5s, the `since` column (C1). (a) keep it. Price: 25 cells stay; its check moves to TestKeyTable; 0 code. (b) drop it. Price: RULES "every template key has `since`" is amended by her word first; -1 field, -25 cells. Recommend (a) until RULES changes.
- F3t, a stored row of a removed or narrowed key (C3). (a) skipped and named, the Architect's direction, which the cards follow. Price: as carded; the row's content stops reaching stages. (b) read as a text note "<key>: <value>", the same as the write does with an unknown key. Price: about -10 lines (the skipped map, noted and the context line go; observation() makes the note); the row keeps reaching stages. Its id stays a KN-n, so a supersession chain between two such rows still holds. Recommend (b), because one input then has one meaning on read and write. If chosen, K1 step 3 and K2 rows 6/K1 row 7 change their expected text.
- Fs, sibling order (C6). (a) K1 and K2 before the free/journal merge draft; (b) after. Price of (b): the merge carries ContextWithIDs, Scopes and unknownScopes, which K1/K2 then delete. Recommend (a).

## 6. Small choices closed by the designer
- S1: the stored fields `by`, `applies` and `link` stay in Entry/event and are still written (`session`, `all`), so a store written after K2 reads in the previous release (a rollback). They lose only their flags.
- S2: the schema's pending marks move to record-schema.yaml as `pending_readers` (C2), rather than dropping the schema readers check.
- S3: the fence goes to local/fence.go. local's `markers` keeps both label starts ("data from ", "project knowledge:").
- S4: the CLI `stale` verb stays as the operator's door. `--by` leaves it too.
- S5: ScopeKnown reads the store once per scope name. A plan has at most one stand plus its areas.
- S6: the golden is renamed knowledge-list.golden; its two readers change in the same commit.

## 7. Reading trail
- Read whole: the review; knowledge.go, keys.go, cli.go, patterns.go; knowledge-keys.yaml; measure/free-path/onboard/knowledge.yaml (75 events; answer-cited project rows counted by eye: seq 3, seq 9, KN-57, 59, 60, 65-72); the safety exit check draft, sections 0-2 (R1 removal list).
- Read in part: FACTORY.md section 7; RULES.md Universality, One action, Continuity and Changing; craft/onboarding.md (the recording rules); free/run.go::problems and unknownScopes; free/gates.go (droppedKnowledge, scopeProblems, knowledgeRowProblems); free/save.go (fact, factOf, knowledge, writeFact, closingFacts); free/brief.go::knowledge; free/onboard.go::onboardRefs; free/state.go::handed; cmd/factory/project.go::prepare; install/state.go::CheckWork; install/swap.go::install; journal/tickets.go::nextTicket; dashboard/page.go::language; rows/walk.go::Walk; walk_data.go; package.go::loadOtherData; schema.go (Field, Schema); local/json.go (DisallowUnknownFields).
- Greps:
  - `knowledge\.[A-Z]\w*` non-test Go: 60 uses, all listed in section 4;
  - the 21 key names in `*.go` and in craft, START and data (positive control: knowledge-keys.yaml rows);
  - `"readers"` in record-schema.yaml: docs_build and grounding;
  - Glob docs_build/grounding packages: 0 (control: record, exit_check);
  - `knowledge applicable|...` and `knowledge-keys|pending_readers|...` (counts in section 4);
  - `"area":|"by": "person"` outside records: test fixtures only;
  - `rights row|always handed`.
- Needed beyond the manifest: free/*.go, cmd/factory/project.go, install, journal/tickets.go, dashboard, rows, record-schema.yaml, gate-rules.yaml, measure/tools/arm.py and forge/tests/test_score.py (read, not written).
