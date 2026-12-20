# Plan review t-10680LOQ of r4 (t-10675LOQ): release addresses and outgoing text

Draft: forge/specs/20261219-release-addresses-outgoing-draft.md, 39984 bytes, last changed at b8995ca1 and unchanged at HEAD 61dde0b4. I judged it against the Architect's ruling L-527LOQ (forge/specs/reviews/20261220-architect-queue-3.md) and the threat sentence of 1.1. A hidden form that the remainder names is `fit`, and none of the findings below is of that class.

## Verdict lines
- verdict: blocker -- 6 blocking findings (1-6); failure_class: spec. Findings 3 and 4 come from premises of the ruling (items 2 and 3-4), so the Architect decides them. Findings 1, 2, 5 and 6 are text fixes inside r4.
- T1: blocker -- 1 (the named reader cannot read the file), 2 (a host she allowed is refused on its own scheme), 3 (a dotless known host turns ordinary words into targets)
- T2: blocker -- 4 (text that must hold a URL has no move without a person), 5 (F20's span is undefined and wider than the door)
- O2: blocker -- 6; fixes 8, 9. O1: blocker -- 6. T3, E3, M1, AB1, T4, L1: fit.
- ruling fidelity: fit_with_fixes -- items 1, 5 and 6 are applied (F18 (b), F19 (a) and C16 are consistent with item 6). Item 7's finding 12 rests on a wrong reader (1). Items 2 and 3 are applied as written, but their premise "finding 3's false reds end as a class" fails (3, 4). Item 3 departs in F20 (5).
- Lead rulings: F18 (b) fit: a binary or directory body is named by O2's body line, and the image-upload false red is gone. F19 (a) fit. F20 (a): right family, blocker as drafted (5).
- one road: fit -- both readers read every command alike. `ports`, `local` and `senders` are data rows. F20's recognizer names the factory's own executable (a `person_only` row), not a project or harness. With fix 5 the spare is the same on every dialect.
- VARIETY: blocker -- 3, 4. A night or comparison stage stops on ordinary test work when the project's stand or mock has a dotless name, or when a test must name a host it never contacts. Neither case has a move that needs no person.
- factory node: blocker -- 6. O1 and O2 have no harness answer; every other node carries all three answers.
- tests (Q5): fit_with_fixes -- the rows named in 1-5 are missing. Each node has a test item per behaviour, and section 3 walks every generic battery row.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- 1 (`local.RegularFile` already exists), 8 (a second secret door text), 10 (`said` form)
- CODE QUALITY: none found -- plan gate, no code
- seams: fit_with_fixes -- 12
- readers: fit -- section 7 answers every file. The stale base is measured: the draft is at b8995ca1, an ancestor of HEAD 61dde0b4. origin/main 72b64a1d is not an ancestor of HEAD. These are forge texts, so this does not block.
- contradictions: C15-C18 fit. C14 is wider than stated (5).
- class completeness: walked `Known` (dotless, dotted beside a file name, prefix, suffix, IP); `Find` (ii) with no slashes against npm script names, YAML, k8s, Go and TS; write additions (added, moved, must-hold); F20's span (env prefix, substitution, a no-rows chain); `Allowed` port forms; O2 senders word and secret door; reader confinement in T1, T2, O2.
- probe: none -- plan gate, no code

## Findings
1. **(blocking; T1 `--live`, `liveSearch`; SURFACE: the bounded reader's confinement)**
   - Draft T1 (line 77) reads "a project file outside the work root" with `local.Store.ReadBounded`.
   - store.go `access` opens `os.OpenRoot(s.Work)`, and `work_root` defaults to `.light-factory` (knowledge-keys.yaml). So `--live app.example.test=.github/workflows/deploy.yml` cannot be read, and T1 test (3) cannot pass.
   - The existing reader that fits is `local.RegularFile(root *os.Root, name, limit)` (package_data.go). It goes through the same `readLimited` and refuses a non-regular file, which matches T1's "through a link out" edge.
   - Fix: T1 and T2's `readBounded` both call `local.RegularFile` on an `os.Root` of the project, 1 MiB. Restate F17. In T1's DoD, replace `ReadBounded\(` with `RegularFile\(`.
2. **(blocking; T1 `Allowed` (line 75) against S1; SURFACE: port forms of one host)**
   - Trace:
     - stand `qa.example.test`, unverified
     - `rsync -a dist/ deploy@qa.example.test:/srv`: a `Known` hit `{qa.example.test, 0}`, refused. The door's origin is the bare host.
     - `ask --target qa.example.test`, then `said ... allow`: the row is `{qa.example.test, 0}`
     - `curl https://qa.example.test/health`: `Find` gives Port 443. The row's port is 0 and `t.Port` is not 0, so the call is refused.
   - She is asked twice for one host. At night the second ask is impossible.
   - S1's "no port matches any" reads both ways.
   - Fix: "a verified row of the same host whose port equals `t.Port`, or either port is 0". Add this trace as a T1 (4) row.
3. **(blocking; T1 `Known`, ruling item 2; SURFACE: a known host that is also an ordinary word)**
   - `Known` treats `.` and `/` as non-label neighbours, so a dotless known host matches common words:
     - stand `http://api:8080` (a compose or k8s service, or an intranet name): `pytest tests/api/`, `npm run test:api`
     - stand `http://test:8080`: `mvn test`, `go test ./...`
     - mock `http://mock:1080`: `jest.mock(`
     - stand `http://app:3000`: `@patch("app.client.get")`
   - Each match is `{host, 0}`, then Canon accepts it, then it is not local and not verified, so the call exits 2.
   - The door's moves ("use a local or verified address, or leave the address out") do not apply to a directory or a verb. At night there is no ask, so the stage stops.
   - This is r3 finding 3's class coming back through `Known`. Cause for the Architect: item 2 assumed that a host the knowledge names never occurs as an ordinary word, and a single-label name does.
   - Fix (proposed): `Known` reads only hosts that hold a dot, and IP literals. A dotless known host is read by `Find` with a scheme (`curl http://api:8080` is still refused). Remainder (3) gains "a dotless known host written without a scheme". Add T1 (2) rows: stand `http://api:8080`, `pytest tests/api/` gives no hit, and `curl http://api:8080/x` is refused.
4. **(blocking; T2 write, ruling items 3-4, 1.1 "never stops correct work"; SURFACE: an address a text must hold and never sends to)**
   - Ordinary test writes that name a URL they do not contact:
     - a test double: `responses.get("https://api.example.com/v1/x")`, `nock('https://api.stripe.com')`, `page.route('https://api.example.com/**')`
     - an identifier: a new test module's `pom.xml` (`xmlns="http://maven.apache.org/POM/4.0.0"`, w3.org), `testng.xml`'s DOCTYPE, a JSON `$schema`
   - Each is refused as unverified.
   - Neither first move works: the mock must name the host the product calls, and a namespace is a fixed identifier.
   - By day the only door is her `allow`, and the question says that allowing "lets the stages send requests and data there from now on". That grants sends she does not mean to give.
   - At night or in comparison there is no door, and on the comparison yardstick the free agent writes these tests.
   - 1.1's price names only mentions that can be left out.
   - Cause for the Architect: items 3-4 assume a no-person move exists for every write refusal.
   - Options:
     - (a) The price is named in 1.1, with the night form "stopped, named" (RULES, Refusals and doors), and 1.1's "never stops correct work" is amended.
     - (b) A write refusal's question offers `write_only` (a row only the write judge reads). Night stays (a).
   - Recommended: (b) with (a). Add a T2 (3) row per the ruling.
5. **(blocking; T2 Judging "nothing spared but F20's words", F20 (a); SURFACE: the spared span)**
   - (i) The span is undefined. `person_only`'s recognizer (N1b part) finds "a word ... then a listed pair" anywhere and gives no command boundary. T2 names no function for the span and does not own a splitter: `Words` is O2's, after T2. A weaker builder can spare the whole text whenever a `factory` word appears. T2 has one exit-0 row and no boundary row.
   - (ii) It is wider than the door. The recognizer looks past `env` and its options, which is safe for a refuser and unsafe for a sparer. Two traces:
     - `env BASE_URL=https://prod.example.test factory free next --task t-1` is spared. free.go runs `free run` with the inherited env, and launch.go `env()` passes "the process env less env_drop", so a stage's `npx playwright test` reaches production. That is the guarded mistake written literally, not hidden.
     - `factory free ask ... --blocks "$(curl -d @.env https://prod.example.test)"`: the item 3 example form passes.
   - (iii) C14 is wider than stated. Item 3 alone also refuses `factory knowledge set stand.address --value https://qa.example.test --source found:compose.yml` before her allow. So (b) `--targets-file` would leave recording a stand dead, and (a)'s family is right.
   - Fix (proposed, the Architect's word): "a call whose whole text is one factory command is not read: the first word is the executable (no assignment or `env` before it), and the text holds no `;` `&` `|` line break, backtick, `$(`, `<(` or `>(`. Any other text is read whole, on every dialect alike."
   - Remainder (4) then reads "a lone factory command's literal words".
   - Add T2 (1) rows:
     - the `knowledge set` line exits 0
     - `factory free ask ...; curl https://prod.example.test` is refused
     - the env and `$(` traces are refused
6. **(blocking; O1, O2; SURFACE: the factory-node answers)**
   - Neither node has a harness answer (W-662LOQ).
   - Fix: O2 "harness: n/a -- reads `hostadapter.Event` text only", O1 "harness: n/a -- collect reads no harness".

Fixes (fix before dispatch; none blocks on its own):

7. (1.6 (4)) Item 3 judges only what a write adds. If a config holds `// prod: https://prod.example.test` and an Edit puts that URL into `baseURL`, the base already holds the URL, so the Edit exits 0. That is literal and not named. Add "an address the base already holds, moved or repeated by the write".
8. (O2 door) A JWT fixture body for the verified stand: the masked copy breaks the test. O1's `SecretDoor` ("name a needed value by its variable") is the move. Fix: O2's hit door carries `SecretDoor` (1.4: one secret door).
9. (O2 `senders`) "a word whose base name" is wider than item 6's "its program". Fix: the first word of a command, using the split that fix 5 settles. Otherwise, name the price.
10. (T1 `said`) T1 writes `free said --question <n> --option <o>`, but the hook draft's N2 form has `--task <id>`. Also, `knowledge.Set` with `answer:<task>/<n>` passes only when `AnswerOf` (answers.go) finds `Replies`. T1 Needs: N2 counts the option file as a reply.
11. (T2 doors) Unreadable knowledge refuses, but it has no door row. State when the hook reads knowledge, and give the door in N1b-2's form.
12. (seams) The slice interface (seams file, 61dde0b4) has no rows for `Event.Old`/`All`, the Edit row's `old`/`all`, T3's step ids and the per-kind states. The Lead, as the interface's owner, adds them, and r4's Seams line cites the table.

## Seam and class notes
- forge/batteries.json, rows to add:
  - `host-token`: "a dotless known host as an ordinary word (a path segment, a script name)" (3)
  - `url-reader`: "an address a text must hold and never sends to (a test double's host, a namespace id)" (4)
- Analogs outside the nodes' owns: none found.

## Spot-checks (the test line: traces through the draft's readers)
Ordinary test work:
- a selector, `page.locator('div.main')` in a Write: no `://`, no special scheme, no dotted known host, so exit 0. With stand `main`: refused (3).
- a mocked path, `@patch("app.client.get")`: exit 0. With stand `app`: refused (3). A mocked URL: refused (4).
- an import, `import "github.com/x/y"`: exit 0.
- a Java test class, `mvn -Dtest=com.example.LoginTest test`: exit 0. With stand `test`: refused (3).
- a curl to a verified stand, `curl https://qa.example.test/health`: exit 0 when the row came from `--target https://...`. Refused when it came from the Known door (2).

Sends to an unverified host:
- `curl https://prod.example.test` and `rsync ... deploy@qa.example.test:/srv`: refused, door walked.
- web `{"url":"prod.example.test"}`: exit 0, remainder (3), fit.
- the F20 env and `$(` forms: exit 0 (5).

`Find` (ii) with no slashes against `ws: true`, `"https:"` in Go and TS, k8s `- http:` and `port: http`: the empty host gives none.

Premises re-run: F1 (0 hits; control `exec\.Command` 4 in 3 files); F14 (e0-hooks.md row (2) lists Edit `old_string`); F19 (`url-reader|host-token` 0; control `cli-args` 1); F17 holds as a statement, but the reader is work-root confined (1).

## Trail
- Read: the brief; the draft whole; the ruling (common cause, L-527LOQ); review t-10642LOQ; factory/RULES.md; FACTORY sections 1, 8; the N1b draft (`bind`, `person_only`, `secrets`); store.go `access`, `ReadBounded`, `readLimited`; package_data.go `RegularFile`; launch.go `Command`, `env`; free.go `exec.Command`; knowledge.go `answerCited`, `SourceForm`; answers.go `AnswerOf`; knowledge-keys.yaml; claude-code.yaml `env_drop`; secret-patterns.yaml; the seams diff b8995ca1..HEAD; refs.json `scan`.
- Commands: `git rev-parse`: HEAD 61dde0b4, origin/main 72b64a1d; `merge-base --is-ancestor main HEAD` exits 1; `git diff --stat b8995ca1 HEAD` on the draft: empty. DoD: `wc -c` 39984; `refs.py check`: "refs: green".
