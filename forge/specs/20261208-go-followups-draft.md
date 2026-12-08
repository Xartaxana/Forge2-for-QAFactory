# Go follow-ups: the spec and the rules follow D-40 -- L-154 items 1, 2, 3 and the stale half of 5 (designer draft, t-9720)

Brief `forge/specs/20261208-go-followups-brief.md` (items 1-7). Carry: architect queue section Factory language; D-40, W-386..W-389; `measure/runs/20261208-language-probe/result.md`. Form: target, Old, New in guillemets, each Old found once at HEAD (Grep, this session); the Lead applies. Two new cards (C1-8, C1-9). Forks GQ1-GQ12 are questions with a recommendation, none decided.

## 1. Scope, invariants, checks

- Scope: the frame and the parts read D-40 (item 1), the data syntax reading (2), build and delivery (3, card C1-8), quality checks for Go and the forge's suppressions (4, 5, card C1-9), Python-shaped rule lines (6), the stale `factory_code` clauses (7). Not here: L-154 items 4, 5's design, 6, 7; no tool renamed.
- Variety walk (frame section 1): axis 8 touched -- the executable per system is a data row (C1-8 `targets`, read by os/arch); a system with no row -> one question, then the agent-led path (A19 r2). `narrows`: a system with no shipped binary loses the automated runner that any host with Python 3 had -> fork GQ4. Axes 1-7, 9-13: variety: none -- the change is the factory's own runtime and the forge's checks; no project value is read (axis 1: the project's language is untouched, the factory's language is not the project's).
- Invariants touched (frame section 1; `factory/RULES.md`), each with its change check in the DoD of its passage or card: P31/AR-14 one road (one executable, one writer per store: subcommands keep their writers); AR-15 one secret table, one parser (GQ11); AR-28 an unknown never passes (no Go toolchain -> `cannot judge`, never green); AR-20 ratchets only shrink (the suppression baseline); P13 a person's word passes any refusal (the suppression door); RULES Writing factory code (G17, G18, G20), Contracts between code and roles (G19), Universality across projects (cards answer `project differs:` and `free agent:`), Changing the factory (the pass form at apply).
- Owners and classes of the checks added: `factory-build` stale binary -- data, xref (binary vs a build of the source); exec bit -- data, shape; `go-fmt` data, shape; `go-vet`, `go-test` data, presence; `go-mod` data, shape; `go-dead` data, xref (reachability); `go-crap` data, presence (a score over the limit); `suppress` data, presence, its door the person's word (P13); A19 r2 question -- intent (the person).
- Error direction: every new check errs red (a false red over a miss); A19 r2 errs toward the agent-led path; the COORDINATOR passage errs toward waiting for the owner.
- project differs: the project's language, build and data files are untouched; the person's system -> its binary, none or blocked -> one question and the agent-led path (A19 r2). free agent: no -- the factory no longer needs Python on the host; a free agent needs nothing either.
- Contradictions in the brief, each answered here: (1) item 4 asks for CI rows in state `not_built`, but `ci.py check` refuses a growing `not_built` set ("a new job enters built", `forge/TESTING.md` rule 6): the rows enter `built` in their cards' commits, so no `forge/ci-jobs.json` passage now. (2) Item 7 asks to drop stale clauses of record S1, a dated plan record: GQ12. (3) W-388's list holds clones; item 4 does not: GQ9. (4) C4-10/C4-11 make the forge hook import a Python parser from `factory/`; D-40 makes that parser Go: GQ11. (5) `universality.py` scans every file of `factory/` as text, so committed binaries would red as `cannot parse`: C1-8 owns the fix. (6) Changing `factory_code` paths reads as "scan narrowed" in `size_ratchet.py`: G23 carries its raise line. (7) The rule files are under `forge/rule-cuts.json`: each rule passage carries its commit line. (8) The frame axis 8 line and part 4's axis 8 line say Python without naming F31: G2, G14.
- Analogs reported, not changed: `forge/TESTING.md` rule 1 names `factory/tools/` but not `factory/hooks/` (older than D-40); the cards' `f/tests/test_<x>.py` owns read through the name line, not renamed.

## 2. Passages

### Item 1: frame, F10, F31, PyYAML

**G1** frame, section 1, a paragraph before the invariants (the layout sentence follows GQ2, the name sentence GQ1). Old: «**Invariants kept** (how -> what shows it broken).» New: «**Tool names and data syntax (D-40).** A tool name in this spec (`record.py`, `run_stage.py`) is a command name: its extension names no language and the names stay (W-387). Factory code is Go on the standard library (`factory/RULES.md`, Writing factory code); every tool and hook is a subcommand of one executable, invoked `factory <tool> ...` with the extension dropped (`factory record add ...`), `factory` being the executable for the host's system (C1-8); a card's `python -B factory/tools/<x>.py` reads so. A code path a card owns (`f/tools/<x>.py`, `f/hooks/<x>.py`) names the Go package of that subcommand, `factory/tools/<x>/` or `factory/hooks/<x>/`, with `main` in `factory/cmd/factory/`; its test file (`f/tests/test_<x>.py`) is `<x>_test.go` beside the package (Go practice, W-387). A `.yaml` data file holds JSON syntax read with `encoding/json`, its name unchanged (W-387): where a card says YAML (rows as a YAML list, the YAML reader, broken YAML, YAML on stdout) read JSON; S11's `surrogateescape` reads: each byte that is not UTF-8 maps to U+F700 plus the byte before the JSON reader and back per scalar. A Python mechanism a card names (an `ast` import list, `python -B`, `-u`) reads as its Go counterpart with the same outcome; one with no counterpart is a question to the Lead at build.

**Invariants kept** (how -> what shows it broken).»

**G2** frame, variety walk. Old: «- axis 8: the automated runner needs Python 3 (A19). On a host without it, offer installation once and keep an agent-led path with the available craft and tools.» New: «- axis 8: the automated runner is the factory executable for the host's system (C1-8, A19 r2); where none runs (no binary for the system, blocked by its protection), ask once and keep an agent-led path with the available craft and tools.»

**G3** frame, F10 (verdict: decided; the one PyYAML line). Old: «**F10** (runtime): (a) Python 3 + pure-Python PyYAML; (b) JSON, stdlib; (c) other. Rec (a); host precondition F31. C1-3, C3-1.» New: «**F10** (runtime): decided by D-40 (W-386, W-387): Go on the standard library alone, one executable with subcommands, data in JSON syntax read by `encoding/json`, no YAML library (section 1, Tool names and data syntax); the forge stays in Python. The options were: (a) Python 3 + pure-Python PyYAML (then recommended, host precondition F31); (b) JSON, stdlib; (c) other. C1-3, C1-8, C1-9, C3-1.»

**G4** frame, F31 (verdict: moot). Old: «**F31** (fix 20; `axis 8: narrows`): a host without Python 3. (a) declared precondition, launch refused with door "install Python 3" -- such hosts lose the factory until then; (b) a second writer in another runtime -- two writers (AR-14, P31), double cost; (c) a packaged binary -- does not load here, untestable. Rec (a); a narrowing: the owner decides. C3-1, C4-5.» New: «**F31** (fix 20; `axis 8: narrows`): a host without Python 3 -- moot under D-40: the factory needs no runtime on the host, its executable ships per system (C1-8). What stays: a system with no shipped binary, or one whose protection blocks an unsigned binary (not measured, D-40), gets one question and the agent-led path (A19 r2). The options were: (a) a declared precondition with door "install Python 3" (then recommended; A19 r1 on the owner's 20:50 Q6); (b) a second writer in another runtime (AR-14, P31); (c) a packaged binary, "does not load here, untestable" -- D-40 took (c) after the probe ran it on clean Windows and macOS machines (`measure/runs/20261208-language-probe/result.md`). A19, C1-8.»

**G5** frame, forks status line (verdict: reworded). Old: «F8-F12, F14, F30 by recommendation; F31 (a) until the owner's word (a narrowing: hers to decide).» New: «F8, F9, F11, F12, F14, F30 by recommendation; F10 decided by D-40 (W-386, W-387); F31 moot under D-40 (A19 r2).»

**G6** part 3b, C4-5 deps (verdict: reworded). Old: «C4-6; F31; N9; host plan sections 3, 8-10.» New: «C4-6; C1-8 (the executable `register --print` names; F31 moot, D-40); N9; host plan sections 3, 8-10.»

**G7** part 4-2, A19 heading (id kept). Old: «### A19 Python 3 at the first launch» New: «### A19 The factory executable at the first launch (r2, D-40)»

**G8** part 4-2, A19 amends (verdict on its F31 line: reworded). Old: «- amends: F31 (a) door "install Python 3" -> the owner's word (20:50 Q6); frame axis 8 `narrows` (section 1 here); frame 1 AR-16 line (the one named exception, below); C4-1 owns + `f/START.md`, `f/data/python-install.yaml`, `run_stage.py start --preflight-words`.» New: «- amends: frame axis 8 line (section 1 here; F31 moot under D-40, its door "install Python 3" of the owner's 20:50 Q6 gone with Python); frame 1 AR-16 line (the one named exception, below); C4-1 owns + `f/START.md`, `run_stage.py start --preflight-words` (`f/data/python-install.yaml` dropped: nothing to install).»

**G9** part 4-2, A19 Delivers (after GQ3). Old: «check `python3 --version`, `py -3 --version` or `python --version` (a 3.x answer counts); absent -> one question in the common question form (text, options with cost) naming the install command for this system from `python-install.yaml` (os -> command, source); "yes" -> install and re-check within the permission; "no" -> automated runner unavailable,» New: «run the executable of its system, `factory/bin/<goos>-<goarch>/factory version` (C1-8; `.exe` on Windows); a version line counts; no binary for the system, or a failed run (blocked by the system's protection, not executable) -> one question in the common question form (text, options with cost) quoting the system and the error: "allow it" (the system's own unblock step, as its message names it) or "go on without the runner"; "allow it" -> run again once within the permission; "go on without the runner" or a second failure -> automated runner unavailable,»

**G10** part 4-2, A19 AR-16 exception, two Olds. Old: «on the no-Python road» New: «on the no-runner road». Old: «once Python exists,» New: «once the executable runs,»

**G11** part 4-2, A19 edges, two Olds. Old: «a system not in the table -> the question names the official download page, no command guessed;» New: «a system with no shipped binary (C1-8 targets) -> the question names the system and offers only "go on without the runner"; nothing is built or downloaded (no toolchain, no network: D-40);» Old: «only Python 2 -> absent; install fails -> asked once more with the error; a second failure -> stop the installation attempts with the error and continue available live work by the agent-led path; Python present at the first launch -> no question, no row;» New: «a run blocked by the system's protection (Windows Defender, macOS Gatekeeper on an unsigned binary: not measured, D-40) -> the question quotes the system's message; the unblock fails -> no further attempt, the agent-led path with the error named; the executable runs at the first launch -> no question, no row;»

**G12** part 4-2, A19 project differs. Old: «the Python launcher name -> the three checks; install command per system -> `python-install.yaml` rows, a system not in it -> the official download page; no Python and "no" -> the agent-led path with the project's tools;» New: «the person's system -> its binary (C1-8 targets); none or blocked -> one question, then the agent-led path with the project's tools; the project's own language and runtime -> untouched (the factory's language is not the project's);»

**G13** part 4-2, A19 free agent. Old: «a free agent without Python works with what it has» New: «a free agent on a system the factory's binary does not run on works with what it has»

**G14** part 4, section 1 walk. Old: «  - axis 8: narrows -- replaced by A19 (owner 20:50 Q6): no Python 3 -> one question to install; "no" -> said plainly.» New: «  - axis 8: held by table -- the shipped executable per system (C1-8 targets; D-40, A19 r2); unknown value (no binary for the system, or blocked by its protection) -> one question, then the agent-led path, said plainly.»

**G15** part 4-3, section 4 index (verdict: reworded). Old: «7 (F1, F2, F4, F31) <- A5, A20, A6, A19;» New: «7 (F1, F2, F4) <- A5, A20, A6 (F31 moot: D-40);»

**G16** frame, section 4 card table, two rows after C1-7. Old: «| C1-7 | Calibration carry list, symmetry map | 1 | `forge/calibration.md`, `forge/siblings.md` | P2 |» New: «| C1-7 | Calibration carry list, symmetry map | 1 | `forge/calibration.md`, `forge/siblings.md` | P2 |
| C1-8 | Factory executables: cross-build, committed per system, a stale binary caught (D-40) | 1 | `forge/factory-build.json`, `forge/tools/factory_build.py`, `.gitattributes`, `factory/bin/`, test | P2 |
| C1-9 | Go quality rows, the suppression ratchet (W-388) | 1 | `forge/tools/{go_checks,suppress_ratchet}.py`, `forge/baselines/suppress.json`, tests | P2 |»

F31 lines with no passage (9 lines in 6 files, the Lead's `grep -c F31`; confirmed by Grep: frame 3, part 3b 1, part 4-2 1, part 4-3 1, part 4b-4 1, part 8 2): part 4b-4 trail "fork ids across the spec files (used: ... F31 ...)" -- kept: a record of ids in use; part 8, two lines "t-1965 F31" -- kept: another id (finding F31 of review t-1965), not the fork. The plan's Russian record naming F31 is a dated record outside the 9 -- kept.

### Item 2: data syntax

The reading is G1's sentence; nothing else changes in a card. Measured (Grep, factory spec parts): the cards rely on no YAML-only feature -- no comment in a data file, no anchor, no multi-line string, no unquoted key; the YAML words are reader and format words only: frame 2a ("structural YAML error"), C3-1 ("rows as YAML list", "broken YAML", "surrogateescape ... YAML reader"), C3-3 ("YAML on stdout"), the batteries ("broken YAML"); G1 reads each as JSON (control: `YAML` hit 19 lines in those files). `factory/data/secret-patterns.yaml` is already JSON syntax under a `.yaml` name, as `forge/owner-words.yaml` and `forge/worklist.yaml` are (`words.py`, `worklist.py`: "JSON syntax ... no PyYAML"). Regex rows read by Go are RE2: the 9 `token_regex` rows hold no lookaround or backreference (Grep 0; control `(?i)` 2 hits), the 7 `path_glob` rows no `/`; a row Go cannot compile is refused at load naming it (C4-11's existing refusal). Residual: a person editing a data file by hand writes JSON; a YAML-syntax edit is refused with the byte offset and the door "rewrite in JSON syntax". Names: GQ1.

### Item 3: build and delivery -- card C1-8 (below)

### Items 4 and 5: Go checks and suppressions -- card C1-9 (below)

### Item 6: Python-shaped lines

**G17** `factory/RULES.md`, Writing factory code. Old: «use an editor tool, or build the escape from `chr(92)` --» New: «use an editor tool, or build the escape from its code point (92) --»

**G18** `factory/RULES.md`, Writing factory code. Old: «it is started with `-u` or flushes at every progress line.» New: «it flushes at every progress line.»

**G19** `factory/RULES.md`, Contracts between code and roles (sibling: Python comment form). Old: «(`# remains: <reason>`)» New: «(a `remains: <reason>` comment)»

**G20** `factory/RULES.md`, Writing factory code (sibling: one executable). Old: «A new factory CLI script is registered in the factory's list of scripts that an audit walks; an unregistered script is dead code shipped as if it ran; until that list exists, the script stands on its row in forge/mechanisms.json.» New: «A new factory subcommand is registered in the executable's subcommand table, which an audit walks; a subcommand outside it is dead code shipped as if it ran; until that table exists, the subcommand stands on its row in forge/mechanisms.json.»

Commit lines for G17-G20 (rule-cut gate): `rule-reworded: "build the escape from" -- "build the escape from its code point"`; `rule-reworded: "started with -u or flushes" -- "it flushes at every progress line"`; `rule-reworded: "list of scripts that an audit walks" -- "subcommand table, which an audit walks"`; the Lead runs `python -B forge/tools/rule_cuts.py` and covers whatever else it names the same way.

**G21** `.claude/agents/builder.md` (byte-neutral: 20 -> 20; rules_worker 45045 of 45056). Old: «run with `python -B`» New: «run Python with `-B`»

**G22** `.claude/agents/critic.md` (sibling of G19; 2 bytes shorter). Old: «(`# remains: <reason>`)» New: «(`remains: <reason>`)»

**G23** `forge/budgets.json` row `factory_code` (after GQ2; the row is measured only, `*_test.go` counted in). Old: «"paths": ["factory/tools/**/*.py", "factory/hooks/**/*.py"]» New: «"paths": ["factory/tools/**/*.go", "factory/hooks/**/*.go", "factory/cmd/**/*.go"]». Commit line: `ratchet-raise: budgets.json factory_code -- W-386` (`size_ratchet.py` reads a paths change as "scan narrowed").

**G24** `forge/refs.json` `code_kinds` (sibling: the card line of every code file, `// card: <id>` in Go):
Old:
```
   "glob": "**/*.tsx",
   "comment": "//"
  },
```
New:
```
   "glob": "**/*.tsx",
   "comment": "//"
  },
  {
   "glob": "**/*.go",
   "comment": "//"
  },
```

Verdicts with no passage: `forge/ci-jobs.json` row `w1` (`python -B factory/tools/rows.py walk`) -- its command becomes `factory/bin/linux-amd64/factory rows walk` when C3-2 enters it `built` (the Architect's queue: at build time); `pages` (empty command) the same at its build; every other row -- stays (forge code). `forge_code` row -- stays (forge code). `CLAUDE.md` `python -B` lines -- stay (forge tools). `size_ratchet.py` MECH, PRODUCT, TESTS globs and `ratchets.py` ROOTS read `.py` only -- the Go reading is C1-9's (its owns).

### Item 7: the stale `factory_code` clauses

**G25** `forge/COORDINATOR.md`, Owner's words and questions, owner-away line (about 520 bytes become 82: the file shrinks). Old: «The code ceiling `factory_code` of `forge/budgets.json` (forge code has none: W-371) that stops accepted work while she is away goes up one step by the Lead: at most a sixth of the ceiling, once per row per absence, by a `decision` record marked the same way, named in the commit beside the line `ratchet-raise: budgets.json <row> -- W-251` (the ratchet resolves an owner's word only) and put on her list; a second step and every rule-file ceiling wait for her.» New: «A raise of any `forge/budgets.json` ceiling waits for her (code has none: W-371, W-389).» The case parenthesis after it stays. Commit lines: `rule-cut: "goes up one step by the Lead" -- W-389`, `rule-cut: "at most a sixth of the ceiling" -- W-389`, `rule-cut: "a second step and every rule-file ceiling" -- W-389`.

**G26** plan 4, item 2 (the growth guard). Old: «**Бюджет размера, только вниз**: строки кода инструментов, число условий сдачи,» New: «**Бюджет размера, только вниз** (у кода потолка нет: W-371, W-389): число условий сдачи,». The orientation estimate two lines below ("код лёгкой фабрики — тысячи строк") stays: an estimate, no ceiling.

**G27** plan record S1 (26.11.2026 ≈ 17:16), only with GQ12 (a). Old: «Число потолка — слово владельца; лид приносит ей замер после последней карточки скелета и предложение.» New: «Число потолка — слово владельца; лид приносит ей замер после последней карточки скелета и предложение. Закрыто 08.12.2026: потолка нет ни у кода форджа (W-371), ни у кода фабрики (W-389).»

## 3. Cards

Moved whole by the Lead to `forge/specs/20261208-go-followups-cards-draft.md` (size cap).

## 4. Forks (questions to the Lead, each with a recommendation)

- **GQ1** data file names (item 2): (a) keep `.yaml` names with JSON syntax inside, as `secret-patterns.yaml`, `owner-words.yaml` and `worklist.yaml` already do (G1 says so); cost: a reader taking the name for YAML writes a comment and gets a refusal naming JSON (friction counted, P11); (b) rename to `.json`: 341 spec lines (the Lead's grep), part of them owned by in-flight drafts, plus `secret-patterns.yaml` and its readers (C1-5, C4-10, C4-11, the forge hooks and tests, `size_ratchet.py` GATES/VIEWS/MECH, `budgets.json` `gate_rules`); (c) (a) now, (b) as one sweep after the spec walk. Rec (a): W-387's own reading of an extension as a name.
- **GQ2** Go layout: (a) the cards' roots kept: `factory/tools/<x>/`, `factory/hooks/<x>/`, `main` in `factory/cmd/factory/`, `<x>_test.go` beside, `factory/go.mod`; the forge readers of those roots stay (`universality.py` NAME_ROOTS, `budgets.json`, `forge/TESTING.md` rule 1); (b) `factory/internal/<x>/`: every reader and every card's owns re-read; (c) the pilot decides. Rec (a).
- **GQ3** finding the binary: (a) the session runs `factory/bin/<goos>-<goarch>/factory` for its system (its own judgment of its system, alike on every host: AR-2); after that the executable's own path reaches roles (`PATH`) and hooks (`register --print`); (b) the first launch copies the matching binary to one fixed path: a write into the plugin and a second copy to keep fresh; (c) a shim per shell (`factory` sh, `factory.cmd`): two scripts, a road per system. Rec (a).
- **GQ4** targets (the `narrows` line): (a) the three probed; another system is one row on need; (b) six (+ windows/arm64, darwin/amd64, linux/arm64): +3 binaries, about +9.6 MB per rebuild. Rec (a).
- **GQ5** who builds: (a) the builder changing Go code runs `factory_build.py build` and commits the binaries with the code; CI's `check` rebuilds, so CI's build is the reference (equal bytes); Go is needed on the builder's machine anyway for `go test` (environment check is outside this role's tools -- a tier with Bash is needed); (b) CI builds and uploads an artifact, the Lead commits it (`gh run download`): one Lead step per change; (c) CI commits back: `contents: write` and a bot push, an outward write. Rec (a).
- **GQ6** when binaries are committed: (a) with every Go change, so every commit runs (measuring clones, the pilot); history grows per rebuild, measured at the pilot and returned if it hurts; (b) only at a release commit: between releases a runnable factory needs Go on the machine, a second road. Rec (a).
- **GQ7** third-party tools in CI (`deadcode`, crap4go; `dupl` if GQ9 (b)) against "no third-party module in factory code": (a) allowed: CI only, pinned, never in `factory/go.mod`, never shipped, like pytest and pyflakes for the forge; (b) not allowed: no dead-code and no CRAP row for Go (the forge stays Python, so no own Go parser). Rec (a) (W-388: ready tools where they exist).
- **GQ8** vulture and deptry: (a) vulture as a baseline-and-shrink ratchet beside lint (one CI dependency, pure Python: estimate); deptry not taken: the forge declares no runtime dependency (`forge/ci-requirements.txt` holds pytest, pyflakes, coverage), and Go's are covered by `go-mod`; (b) neither now; (c) both. Rec (a).
- **GQ9** clones in Go: (a) a stated gap until the pilot has code; `dupl` tried there as crap4go is; (b) a row now, untried. Rec (a).
- **GQ10** mutation: (a) a stated gap; the critic's hand probe (three mutants, language-neutral) stays; (b) our own mutator. Rec (a).
- **GQ11** the secret table's one parser (C4-10, C4-11, accepted cards, another zone): (a) C4-11 becomes a subcommand (`factory secret_rows`), the forge's `secret_scan.py` calls the committed executable of its host for `load` and `hits` (absent or failing -> `Cannot` with the table door, fails closed); regexes are RE2, globs Go `path.Match` (a `*` stops at `/`); C4-11 K1 (`ast` import list) reads as `go-mod`; no row changes (item 2's measurement); (b) a Python reader stays in the forge beside the Go one: two parsers of one table (AR-15; RULES One action); (c) C4-11 stays Python: a second runtime on the host, against D-40. Rec (a); the texts by the Lead or a short draft.
- **GQ12** record S1: (a) a dated closing sentence appended (G27); (b) untouched: the closure lives in W-371, W-389 and the resolved L-58; (c) the stale clause dropped, as the brief says: rewrites a dated record. Rec (a).

## 4b. Lead rulings (08.12.2026; decided by the Lead, the owner may cancel)

- GQ1 (a), GQ2 (a), GQ3 (a), GQ4 (a), GQ7 (a), GQ8 (a), GQ9 (a), GQ10 (a), GQ11 (a), GQ12 (a), as recommended.
- GQ6 (b), against the recommendation: the executables are committed only at a release commit of the package, never with every Go change. Reason: git history cannot be shrunk without a rewrite, and (a) adds about 9.6 MB per rebuild (three targets at 3.1-3.2 MB, the probe); a measurement at the pilot would come after the cost is paid. Between releases the factory runs from source: a session or CI with Go builds the executable for its own system into an ignored folder (`factory/bin/` in `.gitignore` outside a release), so measuring runs and the pilot need Go where they run -- the operator's machine and CI have it. The install of a release needs no network and no toolchain (W-387, 4 holds).
- GQ5 follows GQ6 (b): CI builds the release executables; the release commit carries them; C1-8's `check` rebuilds at the release commit and compares bytes; between releases there is no committed binary to go stale. C1-8's owns, keys and edges follow this ruling (the next round).

## 5. Small choices closed

- Card ids C1-8, C1-9: free (Grep `^### C1-\d+ ` over `forge/specs`: C1-1..C1-7).
- One forge tool for the go rows (one output shape); a separate ratchet for suppressions (it judges Python too, against a baseline).
- Go rows `local: false` (Go may be absent where pre-push runs; it prints `not run here`).
- Marker lists as tool constants recorded in the basis, as the sibling ratchets keep theirs.
- One reading line (G1) instead of per-card YAML and Python passages: fewer seams, W-387's own form.
- A19 rewritten in place (r2), not a new card; `w1` follows at C3-2's build; plan 4's estimate line kept.

## 6. Readers

- Frame: `forge/board/plan.json` (refs cache: no id or heading changes; unchanged), `forge/refs.json` (its frame legacy row holds one token; no line reference added; C1-8 and C1-9 resolve once their headings land; unchanged). Parts 3b, 4, 4-2, 4-3, the plan: named outside RECORDS by `forge/board/plan.json` 126, `forge/refs.json` 8, `README.md` 1, `forge/board/check_coverage.py` 1, `forge/tests/test_ratchets.py` 1, `forge/tests/test_refs.py` 2, `forge/tools/words.py` 1 (Grep of the file names) -- unchanged: no heading or id changes (A19 keeps its id; the heading text "Python 3 at the first launch" is named nowhere else, Grep 1).
- `factory/RULES.md` (the brief's 10): no heading changes -> unchanged; `forge/rule-cuts.json` -> commit lines above; `critic.md` changes here (G22).
- `builder.md`, `critic.md`: `size_ratchet.py` rules_worker (net -2 bytes), the rule-cut gate (reworded lines), refs path scan (no path) -- unchanged.
- `forge/budgets.json` (the brief's 8): `size_ratchet.py` (G23 raise line), `crap_ratchet.py` (`crap_limit` unchanged), `forge/tests/test_budgets.py` (its own fixture: unchanged), `test_ratchets.py`, boot-diet skill, `forge/mechanisms.json`, `forge/board/plan.json` -- unchanged; `COORDINATOR.md` changes in G25; `go_checks.py` a new reader (C1-9).
- `forge/refs.json` `code_kinds`: `refs.py` (code files, `cards`) -- Go files gain the card-line check; `test_refs.py`, `test_carry.py` (fixtures: estimate, not verified) -- unchanged.
- `forge/ci-jobs.json` (the brief's 12; no passage now): `.github/workflows/ci.yml` (runs every row; the runner's Go measured at the pilot, C1-8 owns), `CLAUDE.md`, `forge/TESTING.md`, `forge/calibration.md`, `forge/board/plan.json`, tests -- unchanged; `forge/mechanisms.json` -- rows added by the cards.
- `forge/COORDINATOR.md`: every role at start; rules_coordinator 60275 of 60416 (shrinks); D-19 and W-251 in `forge/owner-words.yaml`, L-58 in `forge/worklist.yaml` and `forge/board/plan.json` (records naming the old step: history, unchanged).
- New files: `forge/factory-build.json` (a MECH item, `forge/*.json`: its row in C1-8), `factory/bin/` (`universality.py` changes in C1-8; `secret_scan.py` reads blobs: unchanged), the rest read only by their tools and tests.
- Changed names (Grep over READER_ROOTS less RECORDS, case-insensitive): `F10|F31` -- 19 hits in 11 files, all other ids (review findings such as "t-2027 F10"), none the forks (control: the same pattern in `forge/specs` finds the fork lines); `PyYAML` -- `forge/tools/words.py`, `forge/tools/worklist.py`, `measure/tools/price.py`, `measure/tools/seeded.py`, `forge/mechanisms.json`: forge "no PyYAML" lines, unchanged; `factory_code` -- `forge/COORDINATOR.md` (G25), `forge/budgets.json` (G23), `forge/tests/test_budgets.py` (fixture), `forge/board/plan.json` (S1 cache); `chr(92)`, `-u`, `list of scripts` -- `factory/RULES.md` only; `# remains` -- RULES and `critic.md` (G19, G22).
- Blind spots: transitive -- none (no tool reads the changed prose; `size_ratchet.py` reads raise lines, any live word); pinned value -- `factory/tools/**/*.py` in `budgets.json` 1 and `test_budgets.py` 1 (fixture), `crap_limit` 20 read by `crap_ratchet.py` and C1-9; short stem -- `F31`, `F10` (read by content); prose out of scope -- plan records and recon files (history); stale base -- not measured (no shell); the brief's readers line names HEAD 5ba1ac1; the plan and part 1b drafts moved lines during this session, Olds re-checked by content.

## 7. Trail

- Read whole: the brief, the architect queue, result.md, `factory/RULES.md`, `ci-jobs.json`, `budgets.json`, `siblings.md`, `builder.md`, `TESTING.md`, `ci.yml`, the r21 draft. In part: the frame (sections 1-8), A19 and its neighbours (part 4-2), part 4 section 1, part 4-3 section 4, part 3b C4-5, C4-10, C4-11, part 8 around F31, plan 4 and record S1, `COORDINATOR.md` owner-away line, `owner-words.yaml` W-386..W-389 and D-40 (by Read, no `words.py`: no shell), `size_ratchet.py`, `universality.py`, `lint_ratchet.py`, `rule_cuts.py`, `refs.py` (heading and id rules), `refs.json`, `rule-cuts.json`, `mechanisms.json` rows, `ci.py` check, `secret-patterns.yaml` rows.
- Facts used, the Lead's: F31 9 lines in 6 files (confirmed); F10 text; 32 suppression files; 341 `.yaml` lines; rules sizes. Mine (Grep, this session): every Old 1x in its target and 0x in the five seam drafts (the pre-start gaps draft, parts 1b, 2, 2c, R21; control: `PG43` found there); `ci.py check` refuses a growing `not_built` set; `universality.py` scans `factory/**`; `refs.json` `code_kinds` has no `.go`; `crap_ratchet.py` counts an excluded line as missing; `size_ratchet.py` "scan narrowed"; `secret-patterns.yaml` JSON syntax, its regex and glob rows; card headings C1-1..C1-7; no `### ` heading for some cited-elsewhere cards, so this draft cites none of them.
- Estimates, not verified (the Lead or the pilot runs them): Go reproducible builds (K7); the runner's Go and toolchain download (`go version` in a job log); deadcode and crap4go behaviour (K1, K6); pyflakes and `noqa`; git quarantine and compressed binary size; a plugin-root variable in hook registration; vulture's dependencies.
- Size: estimate about 37,000 bytes (no shell; the Lead runs `wc -c`).
