# Go follow-ups: the spec and the rules follow D-40 -- L-154 items 1, 2, 3 and the stale half of 5 (designer draft, t-9720, r2)

status 09.12.2026: applied to spec part 2 at 3b4f30b (C1-8, C1-9, G1-G41; last round ffe6306, D-44); archived as history. The cards' builds stay with L-154.

## Revision r2

Verdict `forge/specs/reviews/20261208-go-followups-review.md` (critic t-9728, unfit: N1 blocking) and the Lead's rulings of 08.12.2026 (section 4b). A full rewrite: section 1 and both cards are touched; passages G1-G3, G5-G15, G17-G27 are byte-identical to r1.
- N1 -> C1-8 rewritten whole under GQ6 (b): `check` judges only at a release commit, C1-5's `v*` tag or branch `release` (K9); off a release exit 0, a tracked file under `factory/bin/` red (K8; exit 0 not 3: `ci.py` reds an exit 3 on Actions); `.gitignore` owned; `release.yml` and the release commit (GQ5 re-posed); `host` build between releases; edges re-read (stale only at a release, history per release, K6 tracked or ignored) -> cards C1-8; G16 row "at a release" -> section 2.
- N2 -> the `version` subcommand delivered with its key (C1-8 (2), K10); C4-1 (`PATH`) and C4-5 (`register --print`) amend sentences -> cards C1-8 amends.
- N3 -> a block measured on the pilot's clean machines or a measuring run returns D-40 to the owner -> cards C1-8 edges.
- N4 -> G28 new -> section 2.
- N5 -> G29 (A19 board title) and G30 (board rows C1-8, C1-9 for `check_coverage.py`) new -> section 2, section 6.
- N6 -> C1-9: vulture ratchet (Delivers (3), K7, test, CI row, mechanisms row), K3 test row, the tools' own mechanisms rows -> cards C1-9.
- N7 -> C1-9 suppression files named by glob (`**/*.py` tokenized, `**/*.go`), baseline facts 99 in 32 -> cards C1-9.
- N8 -> `factory/cmd` joins `universality.py` NAME_ROOTS and its mechanisms row (C1-8), `size_ratchet.py` MECH, PRODUCT, TESTS and `rule_cuts.py` CODE (C1-9); G31 `forge/TESTING.md` rule 1 with `factory/hooks/` and `factory/cmd/`; the analog line of section 1 removed -> section 1, section 2, cards.
- N9 -> G33-G41 new: C1-5 placement edge, C4-10, C4-11 under GQ11 (a) and GQ6 (b) (the host build path; the fail-closed message names it) -> cards file section 3b; GQ11 text -> section 4.
- N10 -> GQ4 ruled (b), six targets, cost per release; the `narrows` line removed (section 1) and G4's label reads "was `axis 8: narrows`" -> section 1, section 2, sections 4, 4b, cards C1-8.
- New fork GQ14 (who runs `host` before a measuring run or pilot story), G32 written under its recommendation -> section 4, section 2.
- Size -> section 6 Readers moved whole to the cards file (section 6 there), not trimmed -> section 6.

Brief `forge/specs/20261208-go-followups-brief.md` (items 1-7). Carry: architect queue section Factory language; D-40, W-386..W-389; `measure/runs/20261208-language-probe/result.md`. Form: target, Old, New in guillemets, each Old found once at HEAD (Grep, this session); the Lead applies. Two new cards (C1-8, C1-9) and the passages G33-G41 in `forge/specs/20261208-go-followups-cards-draft.md`. Forks GQ1-GQ12 and GQ14 (GQ13 unused) are questions with a recommendation; the Lead's rulings are in section 4b.

## 1. Scope, invariants, checks

- Scope: the frame and the parts read D-40 (item 1), the data syntax reading (2), build and delivery (3, card C1-8), quality checks for Go and the forge's suppressions (4, 5, card C1-9), Python-shaped rule lines (6), the stale `factory_code` clauses (7); in r2 also the forge secret hook under GQ6 (b) (N9) and the readers of the factory code roots (N8). Not here: L-154 items 4, 5's design, 6, 7; no tool renamed.
- Variety walk (frame section 1): axis 8 touched -- the executable per system is a data row (C1-8 `targets`, six systems by GQ4 (b), read by os/arch); a system with no row -> one question, then the agent-led path (A19 r2); another system is one row and one build (AR-1). Axes 1-7, 9-13: variety: none -- the change is the factory's own runtime and the forge's checks; no project value is read (axis 1: the project's language is untouched, the factory's language is not the project's).
- Invariants touched (frame section 1; `factory/RULES.md`), each with its change check in the DoD of its passage or card: P31/AR-14 one road (one executable, one writer per store: subcommands keep their writers; one build path read by A19 r2 and the forge hook; one release carrier, C1-5's); AR-15 one secret table, one parser (GQ11, G33-G41); AR-28 an unknown never passes (no Go toolchain -> `cannot judge`, never green; no executable -> the secret hook fails closed); AR-20 ratchets only shrink (the suppression and vulture baselines); P13 a person's word passes any refusal (the suppression door); RULES Writing factory code (G17, G18, G20), Contracts between code and roles (G19), Universality across projects (cards answer `project differs:` and `free agent:`), Changing the factory (the pass form at apply).
- Owners and classes of the checks added: `factory-build` stale binary at a release -- data, xref (binary vs a build of the source); tracked binary off a release -- data, presence; exec bit -- data, shape; `host` freshness -- data, xref (embedded hash vs the tree); `go-fmt` data, shape; `go-vet`, `go-test` data, presence; `go-mod` data, shape; `go-dead` data, xref (reachability); `go-crap` data, presence (a score over the limit); `suppress` data, presence, its door the person's word (P13); `vulture` data, presence; the secret hook's absent executable -- safety (P13 class, fails closed); A19 r2 question -- intent (the person).
- Error direction: every new check errs red (a false red over a miss); `check` off a release judges only what exists there (no tracked binary) and says the rest is not judged; A19 r2 errs toward the agent-led path; the COORDINATOR passages err toward waiting for the owner (G25) and toward a fresh build (G32).
- project differs: the project's language, build and data files are untouched; the person's system -> its binary, none or blocked -> one question and the agent-led path (A19 r2). free agent: no -- an installed release needs no runtime on the host; a free agent needs nothing either.
- Contradictions in the brief and the rulings, each answered here: (1) item 4 asks for CI rows in state `not_built`, but `ci.py check` refuses a growing `not_built` set ("a new job enters built", `forge/TESTING.md` rule 6): the rows enter `built` in their cards' commits, so no `forge/ci-jobs.json` passage now. (2) Item 7 asks to drop stale clauses of record S1, a dated plan record: GQ12. (3) W-388's list holds clones; item 4 does not: GQ9. (4) C4-10/C4-11 make the forge hook import a Python parser from `factory/`; D-40 makes that parser Go: GQ11, texts G33-G41. (5) `universality.py` scans every file of `factory/` as text, so binaries would red as `cannot parse`: C1-8 owns the fix. (6) Changing `factory_code` paths reads as "scan narrowed" in `size_ratchet.py`: G23 carries its raise line. (7) The rule files are under `forge/rule-cuts.json`: each rule passage carries its commit line. (8) The frame axis 8 line and part 4's axis 8 line say Python without naming F31: G2, G14. (9) N1 (a) asks `check` to exit 3 off a release, but `ci.py` reds an exit 3 on Actions (its docstring: "a token with no value is exit 3 (not judged here, red on Actions)"; the run loop prints FAIL for 3 when on Actions): `check` exits 0 off a release with the not-judged line, having judged the one thing judgeable there.
- Analogs reported, not changed: the cards' `f/tests/test_<x>.py` owns read through the name line, not renamed.

## 2. Passages

### Item 1: frame, F10, F31, PyYAML

**G1** frame, section 1, a paragraph before the invariants (the layout sentence follows GQ2, the name sentence GQ1). Old: «**Invariants kept** (how -> what shows it broken).» New: «**Tool names and data syntax (D-40).** A tool name in this spec (`record.py`, `run_stage.py`) is a command name: its extension names no language and the names stay (W-387). Factory code is Go on the standard library (`factory/RULES.md`, Writing factory code); every tool and hook is a subcommand of one executable, invoked `factory <tool> ...` with the extension dropped (`factory record add ...`), `factory` being the executable for the host's system (C1-8); a card's `python -B factory/tools/<x>.py` reads so. A code path a card owns (`f/tools/<x>.py`, `f/hooks/<x>.py`) names the Go package of that subcommand, `factory/tools/<x>/` or `factory/hooks/<x>/`, with `main` in `factory/cmd/factory/`; its test file (`f/tests/test_<x>.py`) is `<x>_test.go` beside the package (Go practice, W-387). A `.yaml` data file holds JSON syntax read with `encoding/json`, its name unchanged (W-387): where a card says YAML (rows as a YAML list, the YAML reader, broken YAML, YAML on stdout) read JSON; S11's `surrogateescape` reads: each byte that is not UTF-8 maps to U+F700 plus the byte before the JSON reader and back per scalar. A Python mechanism a card names (an `ast` import list, `python -B`, `-u`) reads as its Go counterpart with the same outcome; one with no counterpart is a question to the Lead at build.

**Invariants kept** (how -> what shows it broken).»

**G2** frame, variety walk. Old: «- axis 8: the automated runner needs Python 3 (A19). On a host without it, offer installation once and keep an agent-led path with the available craft and tools.» New: «- axis 8: the automated runner is the factory executable for the host's system (C1-8, A19 r2); where none runs (no binary for the system, blocked by its protection), ask once and keep an agent-led path with the available craft and tools.»

**G3** frame, F10 (verdict: decided; the one PyYAML line). Old: «**F10** (runtime): (a) Python 3 + pure-Python PyYAML; (b) JSON, stdlib; (c) other. Rec (a); host precondition F31. C1-3, C3-1.» New: «**F10** (runtime): decided by D-40 (W-386, W-387): Go on the standard library alone, one executable with subcommands, data in JSON syntax read by `encoding/json`, no YAML library (section 1, Tool names and data syntax); the forge stays in Python. The options were: (a) Python 3 + pure-Python PyYAML (then recommended, host precondition F31); (b) JSON, stdlib; (c) other. C1-3, C1-8, C1-9, C3-1.»

**G4** frame, F31 (verdict: moot; r2: the label no longer claims a live narrowing, N10). Old: «**F31** (fix 20; `axis 8: narrows`): a host without Python 3. (a) declared precondition, launch refused with door "install Python 3" -- such hosts lose the factory until then; (b) a second writer in another runtime -- two writers (AR-14, P31), double cost; (c) a packaged binary -- does not load here, untestable. Rec (a); a narrowing: the owner decides. C3-1, C4-5.» New: «**F31** (fix 20; was `axis 8: narrows`): a host without Python 3 -- moot under D-40: the factory needs no runtime on the host, its executable ships per system at a release (C1-8). What stays: a system with no shipped binary, or one whose protection blocks an unsigned binary (not measured, D-40), gets one question and the agent-led path (A19 r2). The options were: (a) a declared precondition with door "install Python 3" (then recommended; A19 r1 on the owner's 20:50 Q6); (b) a second writer in another runtime (AR-14, P31); (c) a packaged binary, "does not load here, untestable" -- D-40 took (c) after the probe ran it on clean Windows and macOS machines (`measure/runs/20261208-language-probe/result.md`). A19, C1-8.»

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

**G16** frame, section 4 card table, two rows after C1-7 (r2: "at a release", the new files). Old: «| C1-7 | Calibration carry list, symmetry map | 1 | `forge/calibration.md`, `forge/siblings.md` | P2 |» New: «| C1-7 | Calibration carry list, symmetry map | 1 | `forge/calibration.md`, `forge/siblings.md` | P2 |
| C1-8 | Factory executables: cross-build, committed per system at a release, a host build between releases, a stale binary caught (D-40) | 1 | `forge/factory-build.json`, `forge/tools/factory_build.py`, `factory/cmd/factory/version.go`, `.gitattributes`, `.gitignore`, `.github/workflows/release.yml`, `factory/bin/` at a release, tests | P2 |
| C1-9 | Go quality rows, the suppression ratchet, vulture (W-388) | 1 | `forge/tools/{go_checks,suppress_ratchet,vulture_ratchet}.py`, `forge/baselines/{suppress,vulture}.json`, tests | P2 |»

F31 lines with no passage (9 lines in 6 files, the Lead's `grep -c F31`; confirmed by Grep: frame 3, part 3b 1, part 4-2 1, part 4-3 1, part 4b-4 1, part 8 2): part 4b-4 trail "fork ids across the spec files (used: ... F31 ...)" -- kept: a record of ids in use; part 8, two lines "t-1965 F31" -- kept: another id (finding F31 of review t-1965), not the fork. The plan's Russian record naming F31 is a dated record outside the 9 -- kept.

**G28** part 4-2, A19 AR-16 exception (sibling of G10, N4). Old: «the session asks the installation question» New: «the session asks the runner question»

### Item 2: data syntax

The reading is G1's sentence; nothing else changes in a card. Measured (Grep, factory spec parts): the cards rely on no YAML-only feature -- no comment in a data file, no anchor, no multi-line string, no unquoted key; the YAML words are reader and format words only: frame 2a ("structural YAML error"), C3-1 ("rows as YAML list", "broken YAML", "surrogateescape ... YAML reader"), C3-3 ("YAML on stdout"), the batteries ("broken YAML"); G1 reads each as JSON (control: `YAML` hit 19 lines in those files). `factory/data/secret-patterns.yaml` is already JSON syntax under a `.yaml` name, as `forge/owner-words.yaml` and `forge/worklist.yaml` are (`words.py`, `worklist.py`: "JSON syntax ... no PyYAML"). Regex rows read by Go are RE2: the 9 `token_regex` rows hold no lookaround or backreference (Grep 0; control `(?i)` 2 hits), the 7 `path_glob` rows no `/`; a row Go cannot compile is refused at load naming it (C4-11's existing refusal). Residual: a person editing a data file by hand writes JSON; a YAML-syntax edit is refused with the byte offset and the door "rewrite in JSON syntax". Names: GQ1.

### Item 3: build and delivery -- card C1-8 (cards file)

### Items 4 and 5: Go checks and suppressions -- card C1-9 (cards file)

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

**G31** `forge/TESTING.md` rule 1 (N8: the factory code roots; `factory/hooks/` was missing before D-40). Old: «files under `forge/tools/`, `forge/hooks/`, `factory/tools/`, `measure/tools/`.» New: «files under `forge/tools/`, `forge/hooks/`, `factory/tools/`, `factory/hooks/`, `factory/cmd/`, `measure/tools/`.» A pure addition: no rule-cut line.

Verdicts with no passage: `forge/ci-jobs.json` row `w1` (`python -B factory/tools/rows.py walk`) -- its command becomes `factory/bin/linux-amd64/factory rows walk` when C3-2 enters it `built` (the Architect's queue: at build time; between releases that path is the CI host build, C1-8 (5) and `host`); `pages` (empty command) the same at its build; `secrets` -- its command changes in C4-10 (G36); every other row -- stays (forge code). `forge_code` row -- stays (forge code). `CLAUDE.md` `python -B` lines -- stay (forge tools). `size_ratchet.py` MECH, PRODUCT, TESTS globs and `rule_cuts.py` CODE -- C1-9 (N8); `universality.py` NAME_ROOTS -- C1-8 (N8); `refs.py` CODE_DIRS -- G24 covers Go (`code_kinds` glob wins outside CODE_DIRS, critic t-9728 N8); `ratchets.py` ROOTS holds `factory` whole and its ratchets read `.py` only -- stays (C1-9 judges Go).

### Item 7: the stale `factory_code` clauses

**G25** `forge/COORDINATOR.md`, Owner's words and questions, owner-away line (about 520 bytes become 82: the file shrinks). Old: «The code ceiling `factory_code` of `forge/budgets.json` (forge code has none: W-371) that stops accepted work while she is away goes up one step by the Lead: at most a sixth of the ceiling, once per row per absence, by a `decision` record marked the same way, named in the commit beside the line `ratchet-raise: budgets.json <row> -- W-251` (the ratchet resolves an owner's word only) and put on her list; a second step and every rule-file ceiling wait for her.» New: «A raise of any `forge/budgets.json` ceiling waits for her (code has none: W-371, W-389).» The case parenthesis after it stays. Commit lines: `rule-cut: "goes up one step by the Lead" -- W-389`, `rule-cut: "at most a sixth of the ceiling" -- W-389`, `rule-cut: "a second step and every rule-file ceiling" -- W-389`.

**G26** plan 4, item 2 (the growth guard). Old: «**Бюджет размера, только вниз**: строки кода инструментов, число условий сдачи,» New: «**Бюджет размера, только вниз** (у кода потолка нет: W-371, W-389): число условий сдачи,». The orientation estimate two lines below ("код лёгкой фабрики — тысячи строк") stays: an estimate, no ceiling.

**G27** plan record S1 (26.11.2026 ≈ 17:16), only with GQ12 (a). Old: «Число потолка — слово владельца; лид приносит ей замер после последней карточки скелета и предложение.» New: «Число потолка — слово владельца; лид приносит ей замер после последней карточки скелета и предложение. Закрыто 08.12.2026: потолка нет ни у кода форджа (W-371), ни у кода фабрики (W-389).»

### r2: the board and the host build

**G29** `forge/board/plan.json`, row A19 (N5; the title follows G7). Old: «"title": "Проверять наличие Python при первом запуске"» New: «"title": "Запускать исполняемый файл фабрики при первом запуске"»

**G30** `forge/board/plan.json`, two rows after C1-7 (N5: `check_coverage.py` expects one row per `### C1-n` heading of the canonical parts; applied with C1-8 and C1-9's homes in part 2, in the same commit). Old: «{"id": "План 3.8", "source": "specs/20261125-forge2-light-factory-plan.md", "title": "Чего в фордже-2 нет с начала"}]},» New: «{"id": "План 3.8", "source": "specs/20261125-forge2-light-factory-plan.md", "title": "Чего в фордже-2 нет с начала"}]},
    {"id": "C1-8", "feature": "ci", "title": "Собирать исполняемые файлы фабрики к релизу", "source": "specs/20261125-forge2-light-factory-spec-part2.md", "state": "specified", "milestones": ["phase-1"]},
    {"id": "C1-9", "feature": "ci", "title": "Проверять код на Go и считать подавления", "source": "specs/20261125-forge2-light-factory-spec-part2.md", "state": "specified", "milestones": ["phase-1"]},»

**G32** `forge/COORDINATOR.md`, before the measuring-run line (only with GQ14 (a); +338 bytes, rules_coordinator 60240 of 60416 after G25 (-373), measured on a scratch apply of G1-G41). Old: «- A measuring run does not stop for the owner: the operator answers» New: «- A measuring run or a pilot story between releases starts on a fresh host build: before its first story step `python -B forge/tools/factory_build.py host` is run in the run's tree (exit 2: the run does not start) and its `fresh` or `built` line stands in the hand-back (C1-8). (case: D-40, GQ6 (b): no committed binary between releases)
- A measuring run does not stop for the owner: the operator answers» A pure addition: no rule-cut line.

## 3. Cards

In `forge/specs/20261208-go-followups-cards-draft.md`: C1-8 and C1-9 (section 3) and the passages G33-G41 for C1-5, C4-10, C4-11 (section 3b, N9).

## 4. Forks (questions to the Lead, each with a recommendation)

- **GQ1** data file names (item 2): (a) keep `.yaml` names with JSON syntax inside, as `secret-patterns.yaml`, `owner-words.yaml` and `worklist.yaml` already do (G1 says so); cost: a reader taking the name for YAML writes a comment and gets a refusal naming JSON (friction counted, P11); (b) rename to `.json`: 341 spec lines (the Lead's grep), part of them owned by in-flight drafts, plus `secret-patterns.yaml` and its readers (C1-5, C4-10, C4-11, the forge hooks and tests, `size_ratchet.py` GATES/VIEWS/MECH, `budgets.json` `gate_rules`); (c) (a) now, (b) as one sweep after the spec walk. Rec (a): W-387's own reading of an extension as a name.
- **GQ2** Go layout: (a) the cards' roots kept: `factory/tools/<x>/`, `factory/hooks/<x>/`, `main` in `factory/cmd/factory/`, `<x>_test.go` beside, `factory/go.mod`; the forge readers of those roots follow (`universality.py` NAME_ROOTS, `size_ratchet.py`, `rule_cuts.py`, `budgets.json`, `forge/TESTING.md` rule 1: N8); (b) `factory/internal/<x>/`: every reader and every card's owns re-read; (c) the pilot decides. Rec (a).
- **GQ3** finding the binary: (a) the session runs `factory/bin/<goos>-<goarch>/factory` for its system (its own judgment of its system, alike on every host: AR-2); after that the executable's own path reaches roles (`PATH`, C4-1) and hooks (`register --print`, C4-5); (b) the first launch copies the matching binary to one fixed path: a write into the plugin and a second copy to keep fresh; (c) a shim per shell (`factory` sh, `factory.cmd`): two scripts, a road per system. Rec (a).
- **GQ4** targets: (a) the three probed; another system is one row on need; (b) six (+ windows/arm64, darwin/amd64, linux/arm64): +3 binaries, about +9.6 MB raw per release under GQ6 (b) (six in all about 18.6-19.2 MB per release, nothing between releases). Ruled (b) (section 4b): no system the owner may use is left out, so no narrowing stands.
- **GQ5** (re-posed under GQ6 (b), N1 (d)) who makes the release commit, CI building the binaries in both: (b) CI's `release.yml` uploads an artifact, the Lead downloads it (`gh run download`), force-adds it on branch `release`, commits with `owner-word:`, tags `v<n>` and pushes: one Lead step per release, no outward write by a bot; (c) the release job commits and pushes back: `contents: write` and a bot push, an outward write that bypasses the local pre-push gate (the tag's `owner-word:` then comes from the dispatch input). Rec (b): releases are rare and the release push stays behind C1-5's local gate. C1-8 (4) is written for (b) with (c)'s difference named.
- **GQ6** when binaries are committed: (a) with every Go change; (b) only at a release commit. Ruled (b) (section 4b); its release commit is C1-5's `v*` tag or branch `release` (N1).
- **GQ7** third-party tools in CI (`deadcode`, crap4go; `dupl` if GQ9 (b)) against "no third-party module in factory code": (a) allowed: CI only, pinned, never in `factory/go.mod`, never shipped, like pytest and pyflakes for the forge; (b) not allowed: no dead-code and no CRAP row for Go (the forge stays Python, so no own Go parser). Rec (a) (W-388: ready tools where they exist).
- **GQ8** vulture and deptry: (a) vulture as a baseline-and-shrink ratchet beside lint (one CI dependency, pure Python: estimate); deptry not taken: the forge declares no runtime dependency (`forge/ci-requirements.txt` holds pytest, pyflakes, coverage), and Go's are covered by `go-mod`; (b) neither now; (c) both. Rec (a); C1-9 (3) executes it.
- **GQ9** clones in Go: (a) a stated gap until the pilot has code; `dupl` tried there as crap4go is; (b) a row now, untried. Rec (a).
- **GQ10** mutation: (a) a stated gap; the critic's hand probe (three mutants, language-neutral) stays; (b) our own mutator. Rec (a).
- **GQ11** the secret table's one parser (C4-10, C4-11, accepted cards, another zone): (a) C4-11 becomes a subcommand (`factory secret_rows`), the forge's `secret_scan.py` runs the executable of its own repository for `load` and `hits` -- under GQ6 (b) the host build between releases (absent or failing -> `Cannot` naming the table door and the build door `factory_build.py host`, fails closed); regexes are RE2, globs Go `path.Match` (a `*` stops at `/`); C4-11 K1 (`ast` import list) reads as `go/parser` (G1); no row changes (item 2's measurement); (b) a Python reader stays in the forge beside the Go one: two parsers of one table (AR-15; RULES One action); (c) C4-11 stays Python: a second runtime on the host, against D-40. Rec (a); the texts are G33-G41 (cards file, section 3b).
- **GQ12** record S1: (a) a dated closing sentence appended (G27); (b) untouched: the closure lives in W-371, W-389 and the resolved L-58; (c) the stale clause dropped, as the brief says: rewrites a dated record. Rec (a).
- **GQ14** (new, N1 (e)) who runs `host` before a measuring run or a pilot story between releases: (a) whoever runs it, as the run's first act in the run's own tree before its first story step, its `fresh` or `built` line in the hand-back (D-44), a COORDINATOR line (G32, +338 bytes); (b) `measure/tools/arm.py` runs it when arming a clone: the measure zone, another owner, and a pilot story is not armed by it; (c) the factory session at first launch builds when it finds source newer than the binary: the factory then names a forge tool and needs Go on a person's machine (against W-387, 4). Rec (a); the forge secret hook's door (G35) and A19 r2's no-binary branch catch a missing build, a stale one only `host` catches.

## 4b. Lead rulings (08.12.2026; decided by the Lead, the owner may cancel)

- GQ1 (a), GQ2 (a), GQ3 (a), GQ7 (a), GQ8 (a), GQ9 (a), GQ10 (a), GQ11 (a), GQ12 (a), as recommended.
- GQ4 (b), against the r1 recommendation (r2 round, N10): six targets; under GQ6 (b) the cost is about +9.6 MB per release, not per rebuild, and the `narrows` line goes.
- GQ6 (b), against the recommendation: the executables are committed only at a release commit of the package, never with every Go change. Reason: git history cannot be shrunk without a rewrite, and (a) adds about 9.6 MB per rebuild (three targets at 3.1-3.2 MB, the probe); a measurement at the pilot would come after the cost is paid. Between releases the factory runs from source: a session or CI with Go builds the executable for its own system into an ignored folder (`factory/bin/` in `.gitignore` outside a release), so measuring runs and the pilot need Go where they run -- the operator's machine and CI have it. The install of a release needs no network and no toolchain (W-387, 4 holds). r2 round (N1): the release commit is C1-5's `v*` tag or branch `release`, no second release notion.
- GQ5 follows GQ6 (b): CI builds the release executables; the release commit carries them; C1-8's `check` rebuilds at the release commit and compares bytes; between releases there is no committed binary to go stale. Who makes the release commit is re-posed in section 4 (GQ5 (b) or (c)), open.
- r2 round: N2 -- C1-8 delivers the `version` subcommand as a key, plus amend sentences for C4-1 (`run_stage.py` `PATH`) and C4-5 (`register --print`); N8 -- `factory/cmd` joins `universality.py` NAME_ROOTS (C1-8), `size_ratchet.py` MECH and PRODUCT and `rule_cuts.py` CODE (C1-9), `forge/TESTING.md` rule 1 by a passage here, `factory/hooks/` included (G31); N9 -- fixed in this round, not a new node: G33-G41.
- r2 forks (the Lead, after t-9720 r2): GQ5 (b), the Lead commits CI's artifact on branch `release` at the owner's word; GQ14 (a), G32 stands (rules_coordinator measured at apply); contradiction (9) accepted: off a release `check` exits 0 and prints the build state, since `ci.py` reds exit 3.
- Last round (the Lead, D-44, after critic t-9734): R1 in D-44's words (G32, GQ14 (a), the C1-8 edge); R2-R9 by the critic's wording, R6 with measured figures.

## 5. Small choices closed

- Card ids C1-8, C1-9: free (Grep `^### C1-\d+ ` over `forge/specs`: C1-1..C1-7).
- One forge tool for the go rows (one output shape); a separate ratchet for suppressions (it judges Python too, against a baseline); a separate one for vulture (another tool's output, its own baseline).
- Go rows and `vulture` `local: false` (Go or vulture may be absent where pre-push runs; it prints `not run here`).
- Marker lists as tool constants recorded in the basis, as the sibling ratchets keep theirs.
- One reading line (G1) instead of per-card YAML and Python passages: fewer seams, W-387's own form.
- A19 rewritten in place (r2), not a new card; `w1` follows at C3-2's build; plan 4's estimate line kept.
- r2: `check` off a release exits 0, not 3 (contradiction (9)); the release build is its own workflow `release.yml`, because `ci.yml`'s header says it names no job; the source hash is computed by `factory_build.py` alone and only printed by the executable (one definition); a placed change of the Go parser comes as `<file>.go.next` (the go tool builds only `.go` files), mirroring `secret_rows.py.next`; the `secrets` row builds the host executable first (`host &&`), so pre-push and CI meet the same build; `scan` runs one process per call with stdin JSON; vulture at `--min-confidence 60` (its default); board titles of C1-8, C1-9 and A19 in Russian like their neighbours (feature `ci`, phase-1 like C1-2, C1-3).

## 6. Readers

Moved whole to `forge/specs/20261208-go-followups-cards-draft.md`, section 6 (size cap: this file measured about 42,000 characters before the move, Grep chunk count, section 7).

## 7. Trail

- Read whole (r1): the brief, the architect queue, result.md, `factory/RULES.md`, `ci-jobs.json`, `budgets.json`, `siblings.md`, `builder.md`, `TESTING.md`, `ci.yml`, the r21 draft. In part: the frame (sections 1-8), A19 and its neighbours (part 4-2), part 4 section 1, part 4-3 section 4, part 3b C4-5, C4-10, C4-11, part 8 around F31, plan 4 and record S1, `COORDINATOR.md` owner-away line, `owner-words.yaml` W-386..W-389 and D-40 (by Read, no `words.py`: no shell), `size_ratchet.py`, `universality.py`, `lint_ratchet.py`, `rule_cuts.py`, `refs.py` (heading and id rules), `refs.json`, `rule-cuts.json`, `mechanisms.json` rows, `ci.py` check, `secret-patterns.yaml` rows.
- Read in r2: the verdict whole; both drafts whole; part 2 C1-5; part 3b C4-1 Delivers, C4-5 Delivers, C4-10 and C4-11 whole; `forge/hooks/git/pre-push` release lines (`release_refusal`, the `v.*|release` pattern); `ci.py` docstring and run loop (exit 3 on Actions); `ci.yml` whole; `.gitignore`; `forge/board/plan.json` rows C1-1..C1-7, A19, the phases; `check_coverage.py` (`spec_ids`); `universality-names.json` basis; `mechanisms.json` row `forge/tools/universality.py`; the NAME_ROOTS, MECH, PRODUCT, TESTS, CODE, CODE_DIRS, ROOTS constants (Grep over `forge/tools`).
- Facts used, the Lead's: F31 9 lines in 6 files (confirmed); F10 text; 341 `.yaml` lines; rules sizes. The critic's (t-9728): 99 suppression sites in 32 files and their codes (my Grep `#\s*noqa` over `{forge,measure}/**/*.py`: 99 lines in 32 files); the simulated apply of G1-G27 (rule_cuts and size_ratchet green). Mine (Grep count, this session, each new Old in its target): G28 1 (part 4-2), G29 1 and G30 1 (`plan.json`), G31 1 (`TESTING.md`), G32 1 (`COORDINATOR.md`), G33 1 (part 2), G34-G41 each 1 (part 3b), the C4-1 and C4-5 amend anchors 1 each (part 3b); r1's Olds unchanged.
- Estimates, not verified (the Lead or the pilot runs them): Go reproducible builds (K7); the runner's Go and toolchain download (`go version` in a job log); deadcode and crap4go behaviour (K1, K6); pyflakes and `noqa`; git quarantine and compressed binary size; a plugin-root variable in hook registration; vulture's dependencies; the CI checkout holding the tag and `release` refs (K9); the rules_coordinator and `TESTING.md` sizes after G31, G32 (`size_ratchet.py --base HEAD`).
- Size: no shell; characters measured by a Grep chunk count (`(?s).{500}`, multiline, `-o`, count: matches x 500, the remainder under 500 not counted; bytes run higher by the Cyrillic and guillemet bytes, estimate about +1,500): see the hand-back for the final counts; the Lead runs the DoD command.
