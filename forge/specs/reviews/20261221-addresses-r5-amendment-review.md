# Plan review t-10753IMT of the addresses r5 amendment (re-review: logic)

Reviewed: forge/specs/20261221-addresses-r5-amendment.md (items 1-10, C19-C25, S23-S27), against ruling D-82IMT (architect-queue-4, "What actually holds the release" and L-535LOQ), review t-10680LOQ, the seams file, factory/RULES.md and the factory code the amendment relies on. The threat sentence applies: a "hostile agent could hide X" finding is not raised. Every finding below is about an honest agent or about a door that does not work. The profile r8 amendment is reviewed by another critic and is not judged here.

## Verdict lines
- logic: blocker -- 1, 3 (failure_class: spec; both are text fixes the Lead applies, neither adds a premise)
- edges: fit_with_fixes -- 2, 6, 7, 8
- tests: fit_with_fixes -- 4, 6, 9
- seams: fit_with_fixes -- 3, 10
- rules: fit_with_fixes -- 1, 5, 6
- closed choices: fit_with_fixes -- C19, C20, C21, C22, C23, C24, C25 fit (C21, C20 and C24 checked against the code), S24 fit, S25 fit, S23 fixes 7, S26 fix 5, S27 fix 2
- one road: fit -- the lone rule and `firstWords` are the same on every dialect. Fix 2 keeps that, because the fix is one constant.
- factory node: fit -- the verb carries `project differs:`, `free agent:` and a harness answer. Item 6 closes O1 and O2.
- VARIETY: fit_with_fixes -- 1 (a door command whose free text holds a separator has no move, so a night stage stops)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- 5 (the wrong one of knowledge's text doors); none else found: I grepped `RegularFile\(`, `appendRow|Locked\(`, `func Redacted|Outside|Quoted`
- CODE QUALITY: none found -- plan gate, no code
- class completeness: I walked the separators on sh and PowerShell (`;` `&` `|` LF, backtick, `$(` `<(` `>(` `(` `@(`, `>/dev/tcp`), the executable predicate (extension, a project program named `factory`), the door commands (`ask --blocks`, `names --why`), the port-0 rule on verified rows, named rows and live rows, and the inputs of the rows reader (missing, unreadable, over the bound)
- probe: none -- plan gate, no code

## Findings
1. **(blocking; item 5 with item 4; SURFACE: the factory's own door commands under the lone rule)**
   - Item 5 decides loneness on the raw text, quotes included.
   - The two doors that carry an unverified target by construction are the ask door (`--target`, C14) and move 3 (`names --target`). Each also has a free-text flag: `--blocks` and `--why`.
   - Trace: the write door hands move 3. The agent runs `factory free names --task t-1 --target https://api.stripe.com --in tests/pay.test.js --why "nock double; never contacted"`. The text holds `;`, so it is not lone and is read whole. `Find` gives `{api.stripe.com, 443}`, which is unverified, so exec exits 2. The exec door then names the ask door and "leave it out". The agent's ask, `--blocks "login & checkout"`, is refused the same way. Nothing tells it why. At night it stops on correct work.
   - This breaks RULES "Refusals and doors": the door must be one the refused party can use, and a test opens every door.
   - fixes:
     - (a) T2 exec door, a branch on the existing predicates: "when the first word is the factory executable and the text is not lone: `a factory command is read whole unless it stands alone and its words hold none of ; & | ( backtick, a line break: run it alone and say those words without them`".
     - (b) T2 (1) rows: the `names` call above is refused with that door, and the same call with `--why "nock double, never contacted"` exits 0. `ask ... --blocks "login & checkout"` is refused with that door.
   - Adds: one door branch (product logic, small) and test rows.
2. **(fix before T2; item 5, S27; SURFACE: the separator constant on PowerShell, and the executable predicate used as a sparer)**
   - (i) In PowerShell argument mode, an argument that opens with `(` (or `@(`) is evaluated. Trace: `factory free ask --task t-1 --blocks (Invoke-RestMethod https://prod.example.test/cfg) --file q.md` holds none of the listed characters. It is lone and not read, but it runs the send. This is the PowerShell twin of the `$(curl ...)` row the ruling refuses. The list is complete for sh, where the hook sees `>(`, `<(`, `$(` and backticks, and `>/dev/tcp/...` is a literal word that remainder (4) already names. On PowerShell it is not complete.
   - (ii) "base name `factory` with any extension" is safe for a refuser and too wide for a sparer (review t-10680LOQ finding 5 (ii)). Trace: the project's own `./scripts/factory.sh --url https://prod.example.test` is lone and not read.
   - fixes:
     - The constant reads `;`, `&`, `|`, CR, LF, backtick, `(`. The `(` covers `$(`, `<(`, `>(` and `@(`, so the list stays one row on every dialect.
     - The executable is base name `factory` or `factory.exe`, any path.
     - Remainder (4) reads "a lone factory command's literal words; a project's own program named `factory`".
     - T2 (1) rows: the PowerShell `(` line is refused, and `./scripts/factory.sh --url https://prod.example.test` is refused.
   - Adds: one constant and wording. It changes the ruling's list, so the Lead sends it to the Architect as a note. It holds T2 only.
3. **(blocking T1; item 4 verb, seams; SURFACE: `spare.places` read before its producer exists)**
   - `names` refuses `--in` inside `spare.places`. That row is T2's (r4 T2 owns `data/hook-points.yaml` "point row, `targets.spare.places`"), and T2 is built after T1. Today `hook-points.yaml` holds no `spare`, `places` or `ports` (0 hits; control `id` 6).
   - So T1 (5)'s row "`--in free/t-1/docs/n.md` refused" cannot go green in T1.
   - The row's path is also wrong. `--in` is project-relative, but `spare.places` are under the work root. As written, the row names a project file `free/t-1/docs/n.md` that no place covers.
   - fixes:
     - T1 owns `targets.spare.places` in hook-points.yaml, decoded by `HookRules`, and one matcher `Spared(rel)` in tools/targets. T2 calls it and owns no second matcher.
     - The T1 (5) row reads `--in .light-factory/free/t-1/docs/n.md` (the default work root).
   - Adds: no product logic (ownership moves); a test row corrected.
4. **(fix; item 1 DoD)**
   - "Grep `RegularFile\(` in tools/free non-test: 1 hit, `ProjectFile`" fails on a correct build. free/record.go `craftFiles` already calls `local.RegularFile(pkg, name, 0)` for the package's craft pages. Grep over factory non-test finds 8 call sites, free/record.go among them.
   - fix: "`RegularFile\(` in free/targets.go 1 (`ProjectFile`), in ask.go 0 (control: record.go 1)".
   - Wording only.
5. **(fix; S26, item 4 print; SURFACE: which text door prints a stage's words)**
   - knowledge.go's own rule (the comment on `Outside`) is: "their reply takes `Redacted`"; a field on a line of the factory's own text takes `quoted`. `askedText` uses `Redacted` for her reply, not for stage words (`stageWords` uses `Outside`).
   - `why`, `target` and `file` are the session's words on the factory's line. `Redacted` returns the raw bytes when no secret matches. Trace: `--why "nock double <U+202E>...` passes the one-line and 200-rune checks and reaches `status` unchanged.
   - fix: "S26: `why` and `file` are printed through `knowledge.Quoted` (the one exported view form for a stored name on a factory line)". Add a T1 (5) row: a `why` holding U+202E prints without it.
   - Wording and a test row.
6. **(fix; item 4 doors; SURFACE: one write, several origins)**
   - A new `pom.xml` adds `http://maven.apache.org`, `https://maven.apache.org` (schemaLocation) and `http://www.w3.org`: three targets. r4 says "one refused candidate refuses", and the door names one `<origin>`, so the agent loops refusal by refusal.
   - RULES "One action, one way": "a combined refusal lists every problem".
   - fixes:
     - The write door lists every origin the write adds that is not allowed, one move-3 command line per origin.
     - The pom row asserts three lines in one refusal.
   - T1 (5) also lacks rows for three of its doors (RULES: a test opens every door):
     - `--target` holding a Cyrillic letter gets `Canon`'s door
     - `--target http://localhost:3000` exits 0 with "already allowed: write it" and writes no row
     - a `done` request gets `mayWrite`'s refusal
   - State the order: local or verified first (S24), then live, as `Allowed`. Otherwise a live host she allowed is answered "only the person allows it".
   - Adds: a list in place of one line in the door, plus test rows.
7. **(fix; item 4 reader, S23; SURFACE: the rows file as input of a judge)**
   - (i) The reader's input is unstated. `NamedTargets` does not say what it does when the request is absent, when `stages.jsonl` cannot be read, or when it is over 1 MiB (RULES Continuity: "a new gate read states its behaviour on missing, unreadable and empty input").
   - (ii) S23's "its bound (`room`)" is false for `appendRow`. `room` is checked only by `park` (ask.go), with `rowSlack` 4096. `appendRow` checks no bound. Rows from `names` (about 600 bytes each) can push `stages.jsonl` past `maxRecord`. Then `readRows` refuses and every state row fails, which leaves the request with no door.
   - fixes:
     - "The rows are read only for a write whose target is not otherwise allowed. No request or no file means no rows. An unreadable or over-bound file refuses with fix 11's form naming `free/<task>/stages.jsonl`."
     - "`names` refuses when the row plus `rowSlack` exceeds `room`: `this request's record is full: leave the address out and name it in your answer`."
     - Add one T2 row (a broken rows file) and one T1 row (room).
   - Adds: one refusal, a small piece of product logic.
8. **(fix; item 2; SURFACE: what her `allow` grants)**
   - With "either port is 0", her allow of a bare host (port 0) admits every port: `ssh`, `:5432`, `:22`. Item 2's own trace produces exactly such a row.
   - The question says "send requests and data there". It does not say that "there" now means any port. RULES "Text shown to a person" asks for each option's price.
   - fix: T1's question text gains "for an address without a port: any port of <host>". The T1 (4) row asserts that line in the question built from the `rsync` door.
   - Wording and a row.
9. **(fix; tests, red-before)**
   - Item 5's "against r4's F20 (a) recogniser (each spared)" has an undefined base, because r4's span was undefined (finding 5 (i)). Read: "against a judge that spares any text whose first word, past `env` and assignments, is the factory executable".
   - The rows of item 7 (fixes 8, 9, 11) carry no red-before. Add:
     - fix 8: against r4's O2 door, which has no `SecretDoor` words
     - fix 9: `echo gh` against r4's "a word whose base name"
     - fix 11: against a hook with no unreadable-knowledge door
   - Every other row checks: item 1 (3) is "no such file" under the work root (`access` opens `os.OpenRoot(s.Work)`). Item 2's 443 row is refused by r4's `Allowed`. Item 3's four rows each hit under r4's `Known`, because `/`, `:`, `.`, `"` and a space are not label characters. Item 4 T1 (5) is a usage refusal, which happens at run time, so it is a real red. Item 4 T2 (3) is refused with no reader. The other rows (`fd00::5`, the {443} `rsync`, the live rows) are green before and guard the new branch.
   - Wording only.
10. **(fix; seams, the slice interface)**
    - The table has no rows for three new crossings: `free.ProjectFile` (T1 writes; T2 `readBounded` and O2's body files read), N1b-2's executable predicate (N1b-2 writes; T2 `loneFactory` reads; "called, not copied" needs it exported), and `targets.spare.places` with `Spared` (finding 3).
    - fix: the Lead adds the three rows. Item 4's "Readers" line names `ProjectFile`.
    - Wording only.

Blocking before a builder reads: 1 (T2) and 3 (T1). Fixes 2 and 4-10 are applied by the Lead in the same edit. Nothing is left as a remainder for later.

## Answers to the dispatch's questions
1. `free names`:
   - Honest work: a `nock` double (`api.stripe.com`, 443) goes write door -> move 3 -> `names` (lone, admitted by `launchedFree`, performer check, not live, row written) -> same Write exits 0 (port and file match). An XML namespace in `pom.xml` passes the same way, three calls (finding 6). A frontend mock of the product's own live API is stopped at night; 1.1 names that, as the ruling decided. The other way an honest agent is stopped is finding 1.
   - Opening a road: none. Exec and web never read the rows. A live row is checked first, so a row named before the live host was learned does not pass it. The rows are not knowledge, so `KnownHosts` and `VerifiedTargets` are unchanged. A config that does contact the host falls under remainder (5).
2. Port 0: no send the ruling refuses passes. A named row is write-only and per file. A verified bare host admits every port, and that is the ruling's fix 2 as written; the price is unstated (finding 8). A live host is never passed by a row.
3. Separators: complete on sh; on PowerShell `(` / `@(` grouping is missing (finding 2).
4. `ProjectFile`: no new package edge. hook -> free already exists in r4 (`VerifiedTargets`, `Mode`). free imports host_adapter and rows (Grep), so host_adapter must never import hook. T2's `register.go` and N3 keep reading the served list as data, or through a `cmd/factory` init setter as project.go does for `FreeTools`. That rule is r4's; I note it only.
5. C24 and N5: no conflict. N5 writes `debt` rows, which `endNotes` already prints, and names "product files changed" in `final`. Both nodes edit one function additively; the Lead orders them (interface row). `endNotes` runs only when `stopsHere`, which is "where the request reports".
6. Red-before: see finding 9.

## Spot-checks
- C21: project.go `launchedFree` admits `args[0] == "ask"` alone. Item 4's "could not check" on the lock is answered from the code: the rows lock is taken only in `appendRow` and `claimRows` (state.go). `Locked(` in tools/free has 3 sites (free.go `free-start`, state.go twice). So a performer's `names` waits at most one append.
- C20: answers.go registers `knowledge.Answers = AnswerOf` and refuses at `len(Replies) == 0`, so fix 10's N2 line is needed.
- `parse` refuses a repeated flag (`flagAt`: `got[name] != ""` -> 0). `appendRow`: lock -> `readRows` -> `mayWrite`; claim "" passes `holds`. `stateKinds` excludes the new kind, and no unknown-kind refusal exists (Grep `unknown (row )?kind`: 0 in free; control: the same grep finds secret_rows_test).
- `RegularFile`: absent `(nil,false,nil)`, `Lstat`, so a final link gives `ErrNotRegular`; the read goes through `readLimited`. `ReadBounded` uses `access` on `s.Work`.
- `paths.Resolve` is not built (Grep `func Resolve`: 0; control: `func Rel` found). It is N2's, and N2's row covers "a new file under a link", so a `names --in` for a file not yet written resolves.
- `SecretDoor` is absent today (0; control `Replies` found).

## Trail
- Read:
  - the amendment whole (renamed to "item n" mid-review, otherwise identical)
  - ruling sections "What actually holds the release" and L-535LOQ
  - review t-10680LOQ whole
  - the seams file from "Rulings on the r8 forks" to the end
  - r4 sections 1 and 2 through O2, and F20
  - factory/RULES.md whole
  - the safety draft's N5 and N6 cards
  - the N1b draft (Grep `served|register`)
- Code read:
  - project.go `storeAction`, `launchedFree`
  - state.go `readRows` through `appendRow`, `view`, `endNotes`
  - free.go `Usage`, `subcommands`, `parse`, `flagAt`
  - ask.go `askedText`, `ask`, `askingStage`, `park`
  - record.go `craftFiles`, `room`, `read`
  - answers.go
  - package_data.go `RegularFile`
  - knowledge.go `view` through `Outside`
- Searches, each with its control:
  - `RegularFile\(` over factory non-test: 8
  - `Locked\(`: 3 in free (control: 11 sites over tools)
  - `"factory/tools/(host_adapter|rows|free|hook)"`: free -> rows and host_adapter, rows -> host_adapter, no hook
  - `spare|places|ports` in hook-points.yaml: 0 (control `id`: 6)
  - `\.room\(`: ask.go 1
  - `SecretDoor|Replies`
  - `func Resolve|paths\.Resolve` (-i)
- Traces: the scenarios of findings 1, 2, 3, 6 and 8, and answers 1 and 2.
- `go` is not on this machine (`go: command not found`); nothing was run, and this is a plan gate.
