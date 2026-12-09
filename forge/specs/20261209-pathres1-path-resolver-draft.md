# PATHRES-1: the factory's one path resolver (card C4-15; t-9840JGZ, draft r2, 09.12.2026)

Lead rulings (09.12.2026, the owner may cancel): F-PR1 (a), F-PR2 (a), F-PR3 (a) (with HP-1a and HP-1c, seam lines).
Lead r4 (09.12.2026): M1-M3 applied verbatim from critic t-9848JGZ.
Lead rulings r1 (09.12.2026, the owner may cancel): F1, F2, F4, F5 as ruled in the dispatch.
Rulings r3 (Architect, L-189JGZ, 09.12.2026): N3, N4, N5, N8 as answered.

## Revision r1 (verdict forge/specs/reviews/20261209-pathres1-review.md, critic t-9841JGZ; full rewrite; table folded in r2)

## Revision r2 (re-review forge/specs/reviews/20261209-pathres1-rereview.md, critic t-9846JGZ; in place)
| finding | change -> where |
|---|---|
| N1 | PR-P32 Old a prefix, after PN2k -> PR-P32; 4 |
| N2 | orders; PR-P33 Old shortened -> 4; PR-P33 |
| N3 | `work_root` granted -> PR-P11; edges; choice 10; K10 |
| N4 | outside `observe` path marked -> PR-P16; edges; C4-6; test_hooks |
| N5 | `Command` refuses a closed list -> Delivers 7; PR-P12; edges; K8 |
| N6 | "cleaned" -> edges |
| N7 | K11 item cut; print row -> K11; test_run_tests |
| N8 | marker fixed, no node -> project differs |
| N9 | base, executor -> PR-P36, P37; 4 |

source: node PATHRES-1 (L-186JGZ, state open; INS-1 re-review R5, critic t-9833JGZ); factory/RULES.md Delivery "Nothing the factory writes or names is tied to one machine". Not here: code, other drafts, spec parts (passages only).
handoff: this file, whole.
designer: forge/specs/20261209-pathres1-path-resolver-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; derived by Grep (section 7)
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no shell in this role; the Lead runs it

## facts (claim | where read)
- no Go code in factory/ | Glob `factory/**` -> `factory/RULES.md`, `factory/data/secret-patterns.yaml`; `**/*.go` -> 0 (F9)
- RULES Delivery names the one path resolver and marker walk, `(tool: none yet)` | RULES Delivery
- C1-8's amend sentences (C4-1 `PATH`, C4-5 `os.Executable`) stand only in its amends line | part 2 C1-8; part 3b C4-5
- `.claude/settings.json` runs hooks as `python "$CLAUDE_PROJECT_DIR/forge/hooks/..."`; they run in this session (a PreToolUse hook's `limits:` line reached this context) | Grep: 5 lines. Its value after a `cd`, on Windows: estimate, not verified (C4-13's probe)
- C4-1 sets no working folder | Grep `cwd` over part 3b: 1 hit (C4-4)
- `knowledge.yaml` under `<work_root>` holds key `work_root` | frame 2g; C3-6
- each Old once in its base at HEAD da009888257b; PR-P32, PR-P33 (r2) at 8faf45d | Grep (section 8); `### C4-15` free, C4-13 unapplied | r0's Grep

## 1. Scope, variety walk, invariants

**Adds:** card C4-15 (Go package `factory/tools/paths/`, a library). **Amends:** passages PR-P1..PR-P39 (section 3); seams (section 4).

**Contradictions noticed:** (1) `<work_root>/knowledge.yaml` holds the key saying where `<work_root>` is -> F-PR1, PR-P2. (2) C3-6 "relative path in the project root or `<work_root>`": relative to which? -> PR-P9. (3) An absolute registration is machine-tied; a clone's copy runs the source's package -> PR-P12, F5. (4) C4-1 sets no working folder: a printed relative path opens by chance (RULES Contracts "A path a role needs is given to it") -> PR-P15. (5) C3-6 kept an outside root absolute -> F1, PR-P11. (6) RULES Delivery "relative to the project root" against F1's outside literal -> PR-P38. (7) C3-7 `where:` spells `<work_root>/stories/<id>` beside the one expander -> PR-P28. (8) Forge analogs (another pile): `refs.py` `local_roots`, `dispatch_line.py`, `session_start.py` -- reported, not widened.

**Variety walk** (frame section 1):
- axes 1, 2, 3, 4, 5, 7, 9, 11, 12: variety: none -- the resolver reads no language, surface, stack, readiness, source, stand, stop, group or craft.
- axis 6: touched -- every result place (`docs_place`, `evidence_place`, `accept_target` `md:<path>`, `lease_place`) stored by `Rel`; outside the project her literal, a granted root (F1); the choice stays C3-6's, C3-7's.
- axis 8: touched -- `command_root`, `root_from` are profile rows (AR-1, AR-5): claude-code `$CLAUDE_PROJECT_DIR`, `env:CLAUDE_PROJECT_DIR`; an unknown harness: empty -> the absolute command at install, the walk from the event's folder; C4-13's probe proves either (UNPROVEN -> floor).
- axis 10: held -- a path prints as stored (`/`) in every document language.
- axis 13: touched -- an older record's absolute path inside the root reads through `Abs` and is named by `record.py check` (C3-1 K5); never rewritten by the resolver.

**Frame invariants touched** (kept -> broken when):
- AR-4 (changed, PR-P1, PR-P38): one stored form, made and read by the resolver -> an absolute path stored outside her word, or a path joined, split or found by hand.
- AR-28, RULES Universality "Open variety is a role's judgment": no marker -> `no root` with the folders walked and a door -> the start folder, git top or executable's place taken silently.
- AR-1, AR-5: harness differences are profile rows -> a harness name or branch in `factory/tools/paths/` (C1-2 counter).
- P8: a hook's root and command come from the harness's project variable or the event's folder -> a clone's hook judging or running the source.
- P31, RULES One action "A tool that exists for a problem is wired everywhere": every site of section 3 calls the resolver -> a second spelling, walk, join or containment rule.
- A2, C3-1 `permitted`, frame 2a `paths`: one resolved form compared per granted root; unresolvable -> outside -> a link followed out, or a retargeted link matching an old entry.
- AR-13, AR-14: the resolver writes no file -> a resolver that stores.

**factory/RULES.md lines touched** (change check in the DoD): Delivery "Nothing the factory writes or names" (PR-P23, PR-P38); Contracts "A path a role needs is given to it" (PR-P15, PR-P25); Identity "An identifier is resolved through the tool"; Universality, all four (`no root` with a move); One action "A fact with a reader function", "A tool that exists for a problem"; Continuity "Every field read has a producer" (`root`: C4-5; `permissions.paths`: PR-P32); "Factory code is Go"; Changing the factory.

**Checks added** (owner, class): stored form in `record.py add`/`check` -- data, shape; containment per granted root (`Rel`, read by `outward_write`, X5, `permitted`) -- data, safety (P13: her `permissions` row passes); `Abs` presence -- data, presence, reported only; the walk -- data, presence; the path-call scan -- data, shape.

**Error direction:** `Rel` judges containment for a safety hook and `permitted`, so it errs toward OUTSIDE: a loop, an unreadable component, an unstorable name, another volume (drive letter or UNC share; on POSIX a mount under the root is inside, F8); entries compare resolved, so a link retargeted after the grant matches nothing (F2); the walk errs toward `no root`. The hook command depends on no working folder (F5); a hook that cannot start: harness handling estimate, not verified (non-blocking errors fail open) -- C4-13's probe and the X5 floor stay the net. Adversarial inputs: the K3-K5 inputs; a hand-edited `../x` in a record (check names it); a forged start: residual -- an agent can `cd` into another project and run a tool there (the hook roots by the harness variable, A12).

## 2. Card C4-15

**Card C4-15 Paths: one resolver for every stored or printed path, one project-marker walk** (placed whole in forge/specs/20261125-forge2-light-factory-spec-part3b.md by the Lead, 09.12.2026; the heading lives there)
- amends: frame 1 AR-4, 2a `paths`, 2b, 2g; C1-8 amends line; C3-1; C3-2 `context.py`; C3-4; C3-5; C3-6; C3-7; C4-1; C4-2; C4-3 `permissions`; C4-4; C4-5 Delivers, profile; A2; A7; A25; A29; A37; collector card Q11, R16 (C4-9); factory/RULES.md Delivery. Unchanged, named: C4-6, C4-8. Passages: section 3.
- Delivers: Go package `factory/tools/paths/` (standard library only). STORED FORM, one for records and every judge (F2): links and `..` resolved (not yet on disk: the longest existing prefix resolved, the rest appended cleaned); `/` between segments, no `.`, `..` or empty segment; under the project root relative to it (the root `.`); under an outside granted root its literal as she wrote it plus `/`-segments (F1); existing segments in the disk's case (F6); a trailing `/` only where the field's form gives it. A volume is a drive letter or a UNC share; no device id is read (F8). The pure core takes a flavour (`posix` | `windows`) and a file-system view (real or a table): both flavours run on any CI.
  1. `Executable()`: `os.Executable`, links resolved; `Package()`: two folders above it, a package only with `START.md` and `bin/` (C4-14 Delivers 1; package data of `rows.py`, `context.py`).
  2. `Find(start) (Root, error)`: THE MARKER WALK. From `start` (links resolved) up to the volume's top, the first folder D where `D/.light-factory/` is a folder is the root (a file is no marker); the nearest wins; `.git` plays no part. None -> `no root: walked <start> .. <top>`. `(Root) Grant(literals...)` adds her outside literals as granted roots (one inside the root adds nothing). The ONE constructor callers use is `knowledge.py`'s root call (PR-P11): `Find`, then `Grant`; no caller calls `Find` alone. Starts: a tool, its working folder (a launch's is the root); a hook, profile `root_from`; never the executable's place. `At(folder)`: no walk, `factory install --project` only (C4-14).
  3. `(Root) Rel(p, from) (Path, error)`: `p` absolute or relative to `from` (empty: the root; a relative `from` read from the root), `/` or on `windows` `\` -> `Path{Stored, Root}` (`Root`: `.` or the granted literal holding it). A root holds a path when its resolved form is a `/`-segment prefix of the resolved path (case-insensitive on `windows`); the longest wins, the project root over an equal literal. Errors: `outside: <resolved path>` (no granted root, another volume, a link out, a loop, an unreadable component), `unstorable` (a POSIX name with `\`, a control byte), `empty`.
  4. `(Root) Abs(stored) (string, bool)`: relative -> under the root; led by a granted literal -> that literal plus segments; a stored `\` a separator everywhere; an absolute value inside the root accepted (old rows, `check` names it); else, or `..` -> `outside`. The bool: a file stands there (a hint, read fresh).
  5. `(Root) Expand(tmpl, workRoot, story)`: `<work_root>`, `<story>` (= `<work_root>/stories/<id>`) -> the stored form; the one expander of place defaults (C3-6, C3-7 `where:`, A29 `lease_place`).
  6. `Join(stored, seg...)`: the one join of a stored path and segments; a segment empty or holding `/`, `\`, `..` -> `unstorable`.
  7. `(Root) Command(token, exe)`: `token` (profile `command_root`) given -> `"<token>/<Rel(exe)>"`, double-quoted; empty -> the executable's absolute path quoted, written at each install (C4-14), never in a record (F5); `exe` outside the root -> `outside`. Closed list: double quote, dollar sign, backtick, percent sign; one in the quoted part (not the token) -> refused, not escaped: `unquotable: <c>`, door `register --print` (printing the token and `Rel(exe)` apart), the line placed by hand (N5; which shell runs it: estimate, not verified, C4-13's probe).
  8. `(Root) Within(outer)`: the root relative to an outer folder, both resolved; `outer` not above it -> `outside` (C4-9 Q11).
  9. Printing: a path shown is `Rel`'s `Stored`; a stdout print block names the root once (`root: <this machine's spelling>`, never stored); a written file says "relative to the project root" in words (F5).
- owns (under C:/QAFactory/forge2-repo/): factory/tools/paths/ (`paths.go`, `paths_test.go`); rows `root_from`, `command_root` in C4-5's profile file factory/data/hosts/claude-code.yaml (absent at HEAD, C4-5 creates it; values `env:CLAUDE_PROJECT_DIR`, `$CLAUDE_PROJECT_DIR`; schema defaults: the event's working folder, empty); rows in factory/tests/test_record.py, test_knowledge.py, test_hooks.py, test_world.py, test_ask.py, test_run_tests.py and C4-1's launch test; one row of forge/mechanisms.json; factory/RULES.md Delivery (PR-P23, PR-P38, with the code).
- deps: none to build (a leaf); callers C3-1, C3-2, C3-4, C3-5, C3-6, C3-7, C4-1, C4-2, C4-3, C4-4, C4-5, C4-9, C4-13, C4-14, A2, A7, A25, A29, A37; built before its first caller.
- keys: K1 marker in `repo/sub/proj`, start `repo/sub/proj/src/a` -> root `repo/sub/proj`; start `repo` -> `no root`, start and top named. K2 markers in `p/`, `p/q/`: start `p/q/x` -> `p/q`, `p/y` -> `p`; `p`'s `Rel(p/q/f)` -> `q/f`. K3 links (F2): `docs -> /`, `Rel(docs/x)` -> outside; `in -> sub`: `in/x` -> `sub/x`; a loop -> outside, named; a start through a link -> the same forms; entry `qa/out/` stored, `qa/out` then retargeted to `src`: write `qa/out/main.go` -> `src/main.go`, no entry holds it, refused; root `/private/var/p` found from `/var/p`: `Rel(/var/p/a)` = `Rel(/private/var/p/a)` = `a`. K4 `windows` `C:\p\a\b.md` at root `C:\p` -> `a/b.md`; `C:\P\A\B.md` on disk `C:\p\a\b.md` -> `a/b.md` (F6); missing `C:\p\New\x` -> `New/x`; `D:\p\a`, `\\srv\s\x` -> outside; `posix` `a\b` -> unstorable; stored `a\b.md` by `Abs` on `posix` -> `<root>/a/b.md`; `posix` a path under a mount inside the root -> inside (F8). K5 `../x`, `/etc/hosts`, `a/../../x` -> outside; `Abs("../x")` -> outside; `Rel("")` -> empty. K6 `Abs` of a gone file -> path, false. K7 `Expand("<story>/docs/", ".light-factory", "S-1")` -> `.light-factory/stories/S-1/docs/`; `work_root` `qa/lf` -> `qa/lf/stories/S-1/docs/`; `<story>/delivery/md/` alike. K8 `Command("$CLAUDE_PROJECT_DIR", <root>/.light-factory/factory/bin/linux-amd64/factory)` -> `"$CLAUDE_PROJECT_DIR/.light-factory/factory/bin/linux-amd64/factory"`, same bytes from a second checkout place; `windows` `<root>\...\windows-amd64\factory.exe` -> `"$CLAUDE_PROJECT_DIR/.../windows-amd64/factory.exe"` (`/` only); empty token -> the quoted absolute path; a release copy outside -> outside; `work_root` `qa/$x`, `qa/"x`, `qa/%x%`, a backtick segment, an empty token under `/home/a$b` -> `unquotable: <c>` and `--print`'s parts; the token's `$` passes. K9 `Package()` through a linked executable -> the real root; no `START.md` -> none. K10 (F1) granted `lease_place` `/srv/leases`, `tests` root `/home/u/autotests`: `Rel(/srv/leases/l1.json)` -> `{/srv/leases/l1.json, /srv/leases}`, `Abs` of it -> that path; `Rel(/home/u/autotests/a_test.go)` -> root `/home/u/autotests`; `/etc/hosts` -> outside; literal `/home/u/p/qa` under root `/home/u/p` -> `qa/...`; a `found:` outside value -> not granted; `work_root` `/data/qa` (N3): `Expand("<story>/", "/data/qa", "S-1")` -> `/data/qa/stories/S-1/`, `Rel` there -> root `/data/qa`. K11 (F5) `Rel("../docs/x", "src")` -> `docs/x`; `Rel("../../x", "src")` -> outside. K12 a volume top as root (`/`, `C:\`): `Rel(/a/b)` -> `a/b`; `.light-factory` a file -> no marker. K13 `Within("repo")` of root `repo/sub/proj` -> `sub/proj`, `Within("other")` -> outside; `Join("a/b", "c")` -> `a/b/c`, `Join("a", "../x")` -> unstorable.
- test (strongest first): `paths_test.go`, one table, temp folders and table views, both flavours: K3, K5, K10 | A2, C3-1 `permitted`, F1, F2, error direction; K1, K2, K11, K12 | RULES Delivery, AR-28, F5; K4 | AR-4, F6, F8; K8 | F-PR3, F5, P8; K6, K7, K9, K13 | RULES "a stored path is a hint", C3-6, C4-14, C4-9; the path-call scan | F7, P31; battery: 4096-byte path, non-UTF-8 name, a space and a non-ASCII segment, empty, `.` | COORDINATOR Dispatch form. Site rows: test_hooks (a hook fired in `proj/src` starts by the claude-code command, judged against `proj`; a write under her outside `tests` root allowed; no root -> closed refused with its door, open allowed with a note; `observe` of `/tmp/x` (no granted root) journaled `outside: <resolved>`); test_record (a `tests` row under her outside root passes `check`; an inside absolute or `\` path stored and named; one under no granted root refused; `..` named); test_knowledge (`work_root` `qa/lf` from the marker's `knowledge.yaml`; `link: unresolved` via `Abs`; an outside `lease_place` granted); test_world (an absolute `observe` path meets the row's relative one); test_ask (`./ci/nightly.yml` -> `ci/nightly.yml`); test_run_tests (a `--report` from `src/` stored root-relative; a stdout block names `root:` once, no record holds it); C4-1 (launch working folder = root).
- edges: absent root -> `no root` with the walk; a tool's door "run it from inside the project folder, or install the package there (`factory install --project <folder>`, C4-14)"; a hook's closed point refuses with that door, an open point allows with a note (C4-5 crash rule) | AR-28, P15. Nested projects -> the nearest marker wins; a process keeps its root, never re-rooted mid-run; an inner project's files are ordinary folders of the outer | one root per run. Symlinks -> stored and judged resolved; never followed out of every granted root | A2, F2. A path not on disk -> its longest existing prefix resolved, the rest appended cleaned; a later link on that rest changes the form: an old entry matches nothing (errs refused) | F2. Separators -> one stored form `/`; `\` a separator from storage everywhere, accepted as input on `windows` only | RULES Delivery. A path outside the project -> under a granted root: that literal plus segments; under none: `outside`, the caller's move: refused (`record.py add`), her literal (a `permissions` entry, PR-P32), or outside the fence (hooks; `observe` journals it marked `outside`, PR-P16) | AR-4, 2e, X5, F1. Two literals resolving to one folder -> the first in `knowledge.py`'s key order (small choice 10). No outside literal -> the project root alone. A working folder below the root -> `Rel` from it, prints from the root, the root named once per block | F5. A project moved or cloned -> every relative path still opens; her outside literals stay machine-tied by her word; the claude-code registration needs no rewrite; an empty `command_root` is rewritten by the clone's install (INS-P13) | P8. A case-only rename on Windows -> the disk's case (estimate: `EvalSymlinks` normalises case there; K4 proves it on the table view, a Windows CI row on the real one). A volume top as root -> stored forms unchanged (K12). An outside `work_root` -> granted (PR-P11), her literal plus segments; the marker stays under the root | AR-4, N3. A closed-list character in a command's quoted part -> refused, door (Delivers 7) | P8, F-PR3, N5.
- project differs: the project root -> wherever she keeps it, a repository's subfolder included, found by the walk; the marker folder `.light-factory/` -> fixed: the one folder the factory keeps in her project whatever `work_root` says; her word has no road to move it; carrier the Lead's ruling F-PR1 (a), 09.12.2026 (the owner may cancel), kept (L-189JGZ: no owner question, no node); she moves `work_root` (F10); separators, stored form -> n/a -- package-internal; a place or root outside the project -> her literal, her word, granted (F-PR2, F1); the harness's project variable -> its profile rows, probed (C4-13).
- free agent: no -- a free agent writes paths as it sees them, often absolute, and breaks on another machine or a clone; the resolver costs one call per path and asks nothing.
- third question: `paths` -- helper (one spelling, one walk) and safety (containment for `outward_write`, X5, `permitted`); stays.
- DoD (builder): narrow Go test of `factory/tools/paths/` and each touched package; the C1-2 counter (no harness name in `paths`); the RULES change check in the report; the path-call scan, a `paths_test.go` row on every CI: `filepath\.(Abs|Rel|Join|Clean|Dir|Base|EvalSymlinks|ToSlash|FromSlash)|path\.(Join|Clean|Dir)|os\.(Executable|Getwd|Chdir)` (a Python tool's `os\.path\.|os\.(getcwd|chdir)|pathlib`, rows of the same table) over `factory/` outside `paths/` -> 0, hits named file:line; control: `paths.go` > 0.

## 3. Passages (each Old once in its named base at HEAD)

**PR-P1** frame 1. Old: «AR-4: relative paths (`record.py check`) -> an absolute path.» New: «AR-4: a stored or printed path is relative to the project root (under a root she granted outside it: that root's literal plus `/`-segments), made and read only by the one path resolver, whose one project-marker walk finds the root (C4-15); `record.py check` names any other -> an absolute path stored outside her word, or a path joined, split or found by hand.» Test: K4, K5, K10.

**PR-P2** frame 2g heading. Old: «### 2g Knowledge (`<work_root>/knowledge.yaml`; keys `factory/data/knowledge-keys.yaml`)» New: «### 2g Knowledge (`.light-factory/knowledge.yaml` under the project root: the project marker, read before key `work_root`, which moves every other store, C4-15; keys `factory/data/knowledge-keys.yaml`)» Test: test_knowledge `qa/lf`.

**PR-P3** frame 2b. Old: «handed by reference (record path, row ids, the read command)» New: «handed by reference (the record path as the resolver prints it, opening from the launch's working folder, the project root, C4-15; row ids; the read command)» Test: C4-1 launch row.

**PR-P4** part 3, C3-1 `permitted`. Old: «whose `paths` hold the path byte for byte after resolving `..` and links» New: «whose `paths` hold the path byte for byte, both in the resolver's one stored form (C4-15 `Rel`: `..` and links resolved; an entry under no granted root is her literal, F-PR2, held as a granted root for that compare; a path it cannot resolve is held by no entry)» Test: C3-1 K14; K3.

**PR-P5** part 3, C3-1 `check`. Old: «paths relative (AR-4) and under the story folder or a `repositories` root» New: «paths in the resolver's stored form (AR-4, C4-15: relative to the project root, or under a root she granted outside it as its literal plus `/`-segments; no `.` or `..` segment) and under the story folder or a `repositories` root» Test: test_record.

**PR-P6** part 3, C3-1 edges. Old: «dangling reference, absolute path, mode-barred row» New: «dangling reference, a path the resolver puts under no granted root (an absolute or `\`-separated path under one is stored in the resolver's form by `add` and named on the `ok` line; the file `add` hashes opened through `Abs`, C4-15), mode-barred row» Test: test_record.

**PR-P7** part 3, C3-5 Where. Old: «relative to the project root (AR-4)» New: «relative to the project root, made by the resolver (C4-15, AR-4)» Test: none -- written through C3-1.

**PR-P8** part 3, C3-5 facts. Old: «run and evidence paths relative to the project root» New: «run and evidence paths relative to the project root, as the resolver prints them (C4-15)» Test: none -- the record's form.

**PR-P9** part 3, C3-6 places. Old: «`docs_place`, `evidence_place`: a relative path in the project root or `<work_root>`;» New: «`docs_place`, `evidence_place`: a place stored by the resolver (C4-15): inside the project root relative (default under `<work_root>`; a default's `<story>` reads `<work_root>/stories/<id>`, expanded by `Expand`); outside it her literal, a granted root (F-PR2);» Test: K7, K10.

**PR-P10** part 3, C3-6 `applicable`. Old: «its link and `link: unresolved` when a relative path does not exist» New: «its link and `link: unresolved` when the resolver's `Abs` finds no file at a relative link (a stored path is a hint, read fresh, C4-15)» Test: test_knowledge.

**PR-P11** part 3, C3-6 edges. Old: «`repositories` root given absolute -> stored relative when inside the project root, else kept absolute as an outward root (AR-4 does not apply to roots)» New: «a `repositories` root -> stored by the resolver (C4-15): inside the project root relative, given absolute or with `\`; outside it her literal, an outward root (F-PR2); `knowledge.py` gives every caller its root, one road: `Find`, then `Grant` with her outside literals (`work_root`, `repositories` roots, `docs_place`, `evidence_place`, `lease_place`, an `accept_target` `md:` folder; her word, never `found:`)» Test: test_knowledge; K10.

**PR-P12** part 2, C1-8 amends (C4-5 sentence). Old: «each hook command is the running executable's own path (`os.Executable`, C1-8) and its subcommand, in the host's form (a plugin-root variable where the profile has one: estimate, not verified);» New: «each hook command is the profile's `command_root` (claude-code: `$CLAUDE_PROJECT_DIR`, the harness's project variable) plus the installed executable's path relative to the project root (C4-15 `Command`): it starts from any working folder, and a clone's copy runs the clone's package; an empty `command_root`: the absolute path, written at each install (C4-14), never in a record; a closed-list character refused (C4-15); and its subcommand, in the host's form;» Test: PR-P13; K8.

**PR-P13** part 2, C1-8 amends (C4-5 test). Old: «and C4-5's test gains a row {the printed command names the running executable}» New: «and C4-5's test gains a row {claude-code: the printed command is `"$CLAUDE_PROJECT_DIR/` plus the installed executable's relative path, the same bytes from a second checkout place, started by a hook fired from `proj/src`; an empty `command_root`: the quoted absolute path}» Test: itself.

**PR-P14** part 2, C1-8 amends (C4-1 sentence). Old: «and the folder of the running executable (`os.Executable`, C1-8) first on `PATH`» New: «and the folder of the running executable (the resolver's `Executable`, C4-15: links resolved; absolute in the launch env only, never stored or printed) first on `PATH`» Test: C4-1 `PATH` row.

**PR-P15** part 3b, C4-1 Delivers. Old: «with env `FACTORY_STORY/STAGE/GROUP/AGENT/ATTEMPT`» New: «with the project root (`knowledge.py`'s root call from the launcher's working folder, C4-15) as the launch's working folder, so every path the context prints opens there, and env `FACTORY_STORY/STAGE/GROUP/AGENT/ATTEMPT`» Test: C4-1 launch row.

**PR-P16** part 3b, C4-5 Delivers. Old: «`event(raw) -> neutral {point, tool_kind, paths, command, agent, group, story}`» New: «`event(raw) -> neutral {point, tool_kind, paths, command, agent, group, story, root}`: `root` by `knowledge.py`'s root call from the folder profile `root_from` names (claude-code `env:CLAUDE_PROJECT_DIR`; default the event's working folder; never the executable's place, P8); `paths` in the resolver's stored form, journaled so by `observe.py` (under no granted root: `Rel`'s `outside: <resolved>`, never dropped); each judged by `Rel`'s granted root (no root -> closed points refuse, door "run it from inside the project folder", open points allow with a note; C4-15)» Test: test_hooks.

**PR-P17** part 3b, C4-4 Delivers. Old: «`command_from: key:test|agent`, cwd, start, end» New: «`command_from: key:test|agent`, cwd (in the resolver's stored form, C4-15), start, end» Test: K4.

**PR-P18** part 4, A2. Old: «a path is judged after resolving `..` and links.» New: «a path is judged after resolving `..` and links, by the resolver's `Rel` against every granted root (C4-15; one it cannot resolve, or under no granted root, is outside).» Test: K3, K10; test_hooks.

**PR-P19** part 5, A25. Old: «the row holds the script's own path (relative, under a granted root, AR-4)» New: «the row holds the script's own path (in the resolver's stored form, under a granted root, C4-15, AR-4)» Test: A25 K8.

**PR-P20** part 5, A25. Old: «with `{file}` replaced by the stored path (cwd as any run;» New: «with `{file}` replaced by the stored path by the resolver's `Abs`, a Delivers 7 closed-list character refused (C4-15; cwd as any run;» Test: A25 replay rows; K6.

**PR-P21** part 10, A37. Old: «`saved_copy` (a relative path under the story folder or the literal `none -- <why>`, never resolved)» New: «`saved_copy` (a path under the story folder in the resolver's stored form, C4-15, or the literal `none -- <why>`, never resolved as a path)» Test: test_record.

**PR-P22** part 8, A29. Old: «`lease_place` (default `<work_root>`; `source_must_be: person_outside_roots`, as `docs_place`; read through `knowledge.load`)» New: «`lease_place` (default `<work_root>`; `source_must_be: person_outside_roots`, as `docs_place`; read through `knowledge.load`, opened through the resolver's `Abs`: inside the project relative, outside it her literal, a granted root, F-PR2, C4-15)» Test: A29 K14; K10.

**PR-P23** factory/RULES.md, Delivery (with the code). Old: «one project-marker walk finds it. (tool: none yet)» New: «one project-marker walk finds it. (tool: C4-15, `factory/tools/paths/`)» Test: none -- a tool marker.

**PR-P24** frame 2a, `permissions`. Old: «`paths` (literal paths resolved as A2 resolves them;» New: «`paths` (literal paths in the resolver's one stored form, `..` and links resolved, written by `ask.py` and read by `permitted` alike, C4-15;» Test: test_ask; K3.

**PR-P25** part 3, C3-2 `context.py`. Old: «writes `<story>/runs/context-<stage>-<group>-<n>.md`:» New: «writes `<story>/runs/context-<stage>-<group>-<n>.md` (each path it names -- record, facts, default form, destination, `project:<path>`, by reference -- as the resolver prints it, opening from the launch's working folder, the project root, named in words, never absolute; C4-15):» Test: C3-2 K8; C4-1 launch row.

**PR-P26** part 3, C3-4 snapshot. Old: «sha256 of dirty and untracked files;» New: «sha256 of dirty and untracked files, each path in the resolver's stored form (C4-15);» Test: test_world.

**PR-P27** part 3, C3-4 diff. Old: «compares with every path field of live rows (any stage)» New: «compares, both sides in the resolver's stored form (C4-15: an `observe` path the harness gave absolute and a row's relative path meet as one string; one under no granted root is not X3's), with every path field of live rows (any stage)» Test: test_world.

**PR-P28** part 3, C3-7 row. Old: «`where: <work_root>/stories/<id>/delivery/md/`» New: «`where: <story>/delivery/md/` (expanded by the resolver's `Expand`, C4-15)» Test: K7.

**PR-P29** part 3, C3-7 Delivers. Old: «is set as `accept_target` `md:<path>` with `found:<how>` (C3-6)» New: «is set as `accept_target` `md:<path>` (`<path>` stored by the resolver, C4-15) with `found:<how>` (C3-6)» Test: test_knowledge.

**PR-P30** part 3, C3-7 edges. Old: «not outward, paths relative (AR-4)» New: «not outward, paths in the resolver's stored form (C4-15, AR-4)» Test: test_record.

**PR-P31** part 3b, C4-2 Delivers. Old: «at G3/G6 the document file at its `delivery` row's `path` and its facts» New: «at G3/G6 the document file at its `delivery` row's `path` (opened through the resolver's `Abs`, C4-15) and its facts» Test: C4-2 K5; K6.

**PR-P32** part 3b, C4-3 PERMISSIONS. Old: «makes `ask.py` write one `permissions` row: `action`, `paths`» New: «makes `ask.py` write one `permissions` row: `action`, `paths` (each entry stored by the resolver's `Rel`, a trailing `/` kept; one under no granted root kept as her literal, F-PR2; C4-15)» Test: test_ask; C4-3 K18.

**PR-P33** part 3b, C4-4 Delivers. Old: «A check whose `executable_where` is another place» New: «Path options (`--tests`, `--report`, `--evidence`, `--output`, `--file`) are read by the resolver's `Rel` from the caller's working folder; paths stored (`runs`, `evidence`, `bind.yaml`) or printed are in its stored form; an input under no granted root is read as given, stored only as its copy's path (C4-15). A check whose `executable_where` is another place» Test: test_run_tests.

**PR-P34** part 4, A2 Delivers. Old: «judge a path by its longest matching root (`work_root` > `tests` > `product`;» New: «judge a path by its longest matching root (C4-15: path and roots in the resolver's stored form, a root holding a path it is a `/`-segment prefix of; a `test_form` glob matched on the stored path below its root by C4-5's one matcher, the one SD-1's `path_glob` uses; `work_root` > `tests` > `product`;» Test: A2 K3, K8; K10.

**PR-P35** part 4-2, A7 G4.6 row. Old: «names a `mock` path under a `mock_base` path,» New: «names a `mock` path under a `mock_base` path (both in the resolver's stored form, "under" a `/`-segment prefix, C4-15),» Test: K2.

**PR-P36** C4-9 Q11 as the collector card lands it (Old in forge/specs/20261130-collector-card-draft.md); executor its applier. Old: «plus the project path relative to the git top» New: «plus the project root (`knowledge.py`'s root call, `Find`, C4-15) written relative to the git top by the resolver's `Within` (a root not under it -> `project_id: unknown` and a gap line)» Test: C4-9 K11; K13.

**PR-P37** C4-9 R16, the same way. Old: «absolute paths -> `<project>`, `<home>`, `<tmp>`, `<abs>`» New: «absolute paths -> `<project>` (the root as `Find` returns it, C4-15; a spelling through a link takes the next token), `<home>`, `<tmp>`, `<abs>`» Test: C4-9 redaction rows.

**PR-P38** factory/RULES.md, Delivery. Old: «a stored or printed path is relative to the project root, resolved through» New: «a stored or printed path is relative to the project root (under a root she granted outside it: that root as she wrote it plus `/`-segments, by her word), resolved through» Test: K10.

**PR-P39** part 3b, C4-5 profile. Old: «launch line template, `context_window_bytes`» New: «launch line template, `context_window_bytes`, `root_from` and `command_root` (C4-15; claude-code `env:CLAUDE_PROJECT_DIR`, `$CLAUDE_PROJECT_DIR`; absent: the event's working folder, none)» Test: test_hooks profile load.

Unchanged, each with why (F3):
- C4-6 `journal.py`: unchanged -- writes the fields given; `observe` paths arrive stored or marked `outside` (PR-P16).
- C4-8: unchanged -- no tool; rows' `path` stored by `record.py add` (PR-P6), hashed through `Abs`; the place is `accept_target`'s (PR-P29).
- C3-7 `delivery` `path`: stored by `add` (PR-P6); its project differs "`md` under `<work_root>/stories/<id>/delivery/md/`": unchanged -- words; the data is `where:` (PR-P28).
- A7 Delivers "names a mock under a `mock_base` path": unchanged -- the predicate in words; the gate row is PR-P35.
- C4-5 `register --print`: unchanged here -- HP-1a builds by `Command` (section 4).

## 4. Seams (accepted or open drafts; not edited here)
- INS-1 (C4-14, accepted, unapplied): Delivers 1 = `Package()`; Delivers 2 P, V, I, T, R4a/R4b = `At(--project)`, `Rel`'s `outside`; Delivers 9 (node L-186JGZ) = `Rel`; small choice 14 ends; install creates `.light-factory/` under any `work_root` and, with an empty `command_root`, rewrites the absolute registration (F5); R8 reads `.light-factory/knowledge.yaml`. Executor: the Lead, one line in INS-1's apply naming C4-15.
- HP-1a (C4-13, unapplied): `register --print|--write` builds commands by `Command`, prints places by `Rel`; `hook_registration.<place>` keys the stored form; the probe proves the command (UNPROVEN -> floor); its K10 clone runs the clone's package under `$CLAUDE_PROJECT_DIR`; a shell-parsed launch template takes Delivers 7's list for its prompt path; executor HP-1a's applier.
- Apply orders (critic t-9846JGZ measured): PN-2 PN2k before PR-P32 (N1); PN2dd before PR-P26; HP-1a HP-P4 before PR-P39; tests-row TR15 before PR-P31; PR-P7/TR11 and SF-1 SF19/PR-P33 (Old shortened): either order (N2).
- HP-1c / INS-P13 (L-178JGZ, open): the clone installs before its first hook (INS-P13 does); the absolute `<source>/<work_root>/factory/bin/<host>/factory` there is a forge command line -- unchanged.
- TC-1a, TC-1a2 (accepted, unapplied): `cases.path` stored by `add` (PR-P6); case files read and hashed through `Abs`; `place` is an id.
- SD-1 (accepted, unapplied): `path_glob` on the stored form by A2's matcher (PR-P34).
- C4-9: PR-P36, PR-P37 on Q11/R16 as the collector card lands them; executor its applier, after it (F4, N9). Frame 4 index: the C4-15 row placed by the Lead (after C4-11, as INS-P2).

## 5. Forks (options, costs, recommendation; all ruled)
- **F-PR1** (frame 2g) the marker: (a) `.light-factory/` under the root, always holding `knowledge.yaml`, `work_root` moving the rest; cost: one fixed folder. (b) a file `.light-factory.json` naming `work_root`; cost: a write outside `work_root`, a second home. (c) the default `work_root` only; a moved one is lost (one-road defect). Rec (a); ruled (a).
- **F-PR2** (RULES Delivery) a path outside the project: (a) her literal, by her word (machine-tied by her choice). (b) refuse; cost: shared leases (A29), outward roots (2e). (c) `../` forms; cost: break when the project moves alone. Rec (a); ruled (a); F1 adds the paths under it.
- **F-PR3** (with HP-1a/HP-1c) the hook command: (a) profile token + relative path, probed; (b) absolute `os.Executable`; cost: machine-tied, a clone runs the source's package; (c) bare `factory` on `PATH`; cost: `PATH` exists only in launches. Rec (a); ruled (a); F5 fixes the token.

## 6. Small choices closed
1. A library, no subcommand. 2. Package `factory/tools/paths/`. 3. No env hint of the root beyond the profile's harness variable. 4. A flavour and a table file-system view. 5. One resolved stored form (F2; r0's lexical one dropped). 6. `.git` no part of the walk. 7. Id C4-15; placement the Lead's. 8. Row names `root_from`, `command_root`; claude-code `root_from` = `env:CLAUDE_PROJECT_DIR` too. 9. Outside errors carry the resolved path. 10. Two literals on one folder: the first in `knowledge.py`'s key order (`work_root`, `repositories`, `docs_place`, `evidence_place`, `lease_place`, `accept_target`). 11. The command double-quoted. 12. The path-call scan a `paths_test.go` row, not a C1-2 name row.

## 7. Readers
No readers list attached; derived by Grep (no shell).
- `factory/tools/paths/` (new): the tools of the card's callers (deps line; `knowledge.py` holds the one root call) -- each changes in its passage or seam; `journal.py` (C4-6) unchanged; none in code yet.
- `.light-factory/knowledge.yaml`: `knowledge.py` its one reader -- changes (PR-P2, PR-P11); INS-1 R8 -- seam; HP-1b's `<work_root>/project-answers/` -- unchanged.
- profile `factory/data/hosts/claude-code.yaml` (two rows): `host_adapter.py` -- changes (PR-P16, PR-P39); C4-13's assembled profiles -- seam.
- `permissions.paths` (frame 2a): writer `ask.py` -- changes (PR-P32); reader `permitted` -- changes (PR-P4); A2, C4-5 through it -- PR-P18.
- C1-8's amends line -- changes (PR-P12..P14); the collector card -- changes (PR-P36, PR-P37); factory/RULES.md Delivery -- PR-P23, PR-P38.
- `forge/mechanisms.json` (one row): `refs.py`, `dispatch.py` -- unchanged readers.
Blind spots (critic.md readers search, READER_ROOTS less RECORDS): Grep -i `CLAUDE_PROJECT_DIR|command_root|root_from|path resolver|marker walk|knowledge\.yaml`: forge/ less specs/, owner-words, worklist: 2 (`forge/hooks/session_start.py`, `forge/tests/test_hooks.py`: forge hooks -- unchanged); factory/: 1 (RULES -- PR-P23, PR-P38); .claude/: 6 in 2 (`settings.json` 5 -- unchanged; `agents/critic.md` "path resolver" -- unchanged); measure/tools/, .github/, CLAUDE.md, AGENTS.md: 0 (control, same glob, `import|name`: 255 in 6). Transitive: C4-14, C4-13 (seams). Pinned value: `$CLAUDE_PROJECT_DIR`, one row (PR-P39).

## 8. Trail
- Read: the verdict; r0; RULES (head, Delivery, Universality, Changing); every card a passage names; C1-2; the collector card's head, Q and R tables; INS-1, HP-1a, TC-1a, SD-1 path lines (r0); by Grep `.claude/settings.json`, `universality.py`, `dispatch.py` READER_ROOTS.
- Measured (Grep, this session, HEAD da009888257b): each Old of PR-P1..PR-P39 in its base, count mode, escaped pattern: 1 line each (frame 2a's Old also in forge/specs/20261208-rewalk-fixes-draft.md, outside the parts); `project_id|git top|<project>` over the parts: 1 (C4-9 K11); Glob `factory/**`: 2, `*.go`: 0; `CLAUDE_PROJECT_DIR` in `.claude/settings.json`: 5; the readers greps and control.
- r2 (Grep content `-o`, HEAD 8faf45d): PR-P32, PR-P33 Olds in part 3b 1 each (control: this draft 2); PR-P36, PR-P37 in the collector card 1 each; read the six sibling passages, L-189JGZ.
- Not measured: the harness variable after a `cd`, on Windows; `EvalSymlinks` case on Windows (estimates). Size: the Lead runs `wc -c`.
