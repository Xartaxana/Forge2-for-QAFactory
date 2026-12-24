# Spec: the depth of each non-functional type, asked once at onboarding

Task t-10964SDF, designer draft, 24.12.2026. Not applied: this file changes nothing under `factory/`. A later builder applies it in ONE commit (node N1 below). Forms were read at HEAD c6b645a1 (as the dispatch names it), branch `w/t-10954SDF`.

Before applying: another session holds the first two files. If an OLD text below is no longer found exactly once in its file, stop and hand the edit back; do not guess a new place.

## 1. Frame

### What it gives
The project names, once, how deep each non-functional type is checked. The answer is project knowledge. Every later test plan reads it. Without an answer every type gets a quick look.

Removed from the factory, this result gets worse: a plan would choose the depth by itself in each request, or leave the types out.

### Rulings written in (not reopened)
- R1. Four depths: a quick look, a manual check, written test cases, autotests. The owner's words are record W-504PKP, item 2 (they are in Russian; this file is ASCII, so it points to the record). The plan `forge/specs/20261211-nfr-pages-plan.md`, section "Reshila sama" (its self-made decisions), read them as three. That reading is replaced (decided by the Architect, until the owner's word).
- R2. One onboarding topic and one question hold all types (option (b) of recon t-10111PKP), so the limit of 10 counts it once.
- R3. No answer or "do not know": a quick look for every type.
- R4. Load and active scanning need the person's word at first need, for the named stand, whatever the depth. Never production.

### Current forms, quoted
- `factory/data/knowledge-keys.yaml`, list `keys`: `{"key":"areas","default":"none","absent_means":"one area: every row is common","source_must_be":"person","since":1}`. A key with fields adds `"observed_fields":[...]`, where `*` stands for one name without a dot (`keys.go::matchesField`).
- `factory/craft/onboarding.md`, heading Craft, list "Topics, in this order": ``  - `areas`: the product's parts and risk areas, a risk-ranking document if there is one.``
- `factory/craft/onboarding.md`, heading Craft, bullet "Asking goes through": `Never ask for the documentation language or for non-functional kinds of checks.` This sentence forbids the question today; edit E3 removes the ban.
- `factory/craft/check-selection.md`, heading Examples, the sample test plan: `Requirements with no check and why. Non-functional wishes. Regression, or 'no regression: why'.`

### Who writes and who reads
| Step | Who | Where |
|---|---|---|
| asks | the onboarding stage | `factory free ask`, in the one numbered ask |
| writes | the same stage, from the person's answer | `onboard.json`, list `knowledge`, a key row `depth.<type>`; the code's one saver stores it (`save.go::saveOnboard`, `knowledge.Set`) |
| changes later | the stage that asked and got a new answer | its own list (`learned` or `knowledge`), same key; the store appends and supersedes, never overwrites |
| reads | the planner (index of all project rows), then the executor, the checkers and the final stage | a project row citing their answer is handed whole to each of them without being named (`knowledge.go::handedTo`) |
| default | the reader, by the craft page | check-selection, edit E6; the key row's `absent_means` says the same |

No code reads the depth's meaning. `absent_means` is printed by code only when a depth from a found source is refused, so the working default must stand on the craft page (E6).

### Variety walk (axes of the frame spec, section 1)
- 1 language and commands, 3 framework, 4 readiness of code, 6 destination, 8 harness: not touched. The question, the row and the page are plain text and data; a harness that no package file names works the same.
- 2 surface: a type a surface does not have is "not applicable: why".
- 5 sources: a written rule of the project for a type is kept as a fact and offered as the first answer.
- 7 stand: a depth may hold for one area or stand by the row's scope; load and scanning per named stand.
- 9 stops: no new stop. Unattended: the question is recorded, a quick look applies.
- 10 language of documents: page text English; the question is asked in the person's language.
- 11 groups: not changed; a check that loads a shared stand falls under the existing `check_group` rule.
- 12 craft by risk or request: this is the explicit request.
- 13 no request before onboarding: a project onboarded before this key reads `absent_means`; `onboarding_version` stays 1, so nobody is onboarded again.

### Invariants touched and how each is kept
| Line of `factory/RULES.md` | Kept by | Change check in the DoD |
|---|---|---|
| Every config key has a default | `since`, `absent_means`; template row, key row, read with default and topic in one commit | `TestKeyTable` |
| Every form is a default | four depths are defaults; the project's word is kept and followed | review of E2, E4, E6 |
| Every choice has an otherwise | table below | critic's `otherwise:` line |
| Every field read has a producer | E5 lets the stages write the key; without it their briefs tell them to write a plain fact | grep in the DoD |
| One artifact, one writer | the existing saver only | no code changed |
| Text shown to a person | the question uses the form and price words of `questions-to-person` | review of E2 |
| Factory text added to a role's start load removes as much (discipline, threshold not set) | not met: about 3 KB more on the onboarding page (estimate; `wc -c` before and after) | the builder reports the bytes |

Frame spec section 1: AR-1 (the types and depths are not a closed list in code), AR-2 (the role judges other words), AR-3 (`default`, `absent_means`).

### Checks
| Check | Serves | Class |
|---|---|---|
| key row form (existing `TestKeyTable`) | data (code) | shape |
| only their answer sets a depth (existing `permits`) | intent (the person) | data |
| each type named in the plan with its depth (new self-check line) | judgment (planner, read by the critic) | judgment |

Direction of error: the key gates nothing. If a depth is lost or misread, the type gets a quick look and the report says so; the error is "checked less, said aloud", never "passed". Adversarial inputs: "autotests for security" must not start an active scan (R4); a project file saying "security: autotests" must not become the person's answer (`source_must_be: person`).

### project differs / free agent
- `project differs:` other types: kept under their own name. Other depth words: kept and followed. A written rule for a type: fact row, first answer offered, followed when nobody answered (question F1). A depth for one part of the product: scope `area:<name>`. Paths: n/a -- package-internal.
- `free agent:` no worse: a free agent gets no depth and guesses. Outside a flow a free request reads the same rows and the same page; nothing here refuses or holds work.

### otherwise
| Choice | A case it does not name |
|---|---|
| depth words (four) | kept word for word, with the nearest default beside it when there is one, else alone; followed as worded, led by the agent |
| types (six) | kept as `depth.<their name for it>` with its depth. A name with a dot is stored by the tool as the text row `depth.<name>: <value>`, still citing their answer, so it is still handed on |
| answer | names some types only: the rest get a quick look. Two depths for one type: both kept in the value. Names no depth: their words quoted in a fact row, a quick look, said in the report |
| no answer, "do not know", unattended run, "you decide" | no key row; a quick look |
| changed answer | a new row for the same key cites the new answer; the old one stays in the history |
| no room in the 10 | this question is one of the "always ask" ones; the page's existing order drops the split question first, then a second test pattern |
| load or scanning named in the answer | the depth is kept; the run still waits for the person's word for the named stand |
| a type with no craft page | checked from the agent's own experience at the depth given |
| the store or key row cannot be read | existing refusal and door of the knowledge tool; nothing new |

## 2. Node N1 -- the card

- owns: `factory/data/knowledge-keys.yaml`, `factory/craft/onboarding.md`, `factory/craft/check-selection.md`, `factory/data/assignments.yaml`, `factory/tools/rows/testdata/briefs/golden.json`, `forge/FACTORY.md`
- after: the twelve pages and their index rows are in `main` (E6 speaks of a type's own page), and the other session's change to the first two files is in `main`.
- one commit for all edits. Each OLD text stands exactly once in its file unless the edit says otherwise.

### E1. `factory/data/knowledge-keys.yaml`, list `keys`: one row after `areas`
OLD:
```
{"key":"areas","default":"none","absent_means":"one area: every row is common","source_must_be":"person","since":1}
```
NEW:
```
{"key":"areas","default":"none","absent_means":"one area: every row is common","source_must_be":"person","since":1},
{"key":"depth","default":"none","absent_means":"a quick look for every non-functional type","source_must_be":"person","since":1,"observed_fields":["*"]}
```
`since` is 1, not 2: `knowledge_test.go::tableProblem` refuses any other value. The row takes `depth.<type>` for any type name without a dot. A bare `depth` is no key and is kept as text.

### E2. `factory/craft/onboarding.md`, heading Craft, "Topics, in this order": one topic after `areas`
OLD:
```
  - `areas`: the product's parts and risk areas, a risk-ranking document if there is one.
```
NEW:
```
  - `areas`: the product's parts and risk areas, a risk-ranking document if there is one.
  - `non_functional`: how deep each non-functional type is checked: performance, security, accessibility, privacy, localization, compatibility, and any type the project adds. The depths are a quick look, a manual check, written test cases, autotests, or the project's own word. Keys `depth.<type>`, only from their answer.
```

### E3. `factory/craft/onboarding.md`, heading Craft, bullet "Asking goes through": two sentences
First OLD:
```
and "Are there other rules or policies the factory must keep?" A permission
```
First NEW:
```
"Are there other rules or policies the factory must keep?"; and the depth question below. A permission
```
Second OLD:
```
Never ask for the documentation language or for non-functional kinds of checks.
```
Second NEW:
```
Never ask for the documentation language.
```

### E4. `factory/craft/onboarding.md`, heading Craft: the question and its recording
Insert the block below as new bullets directly before the bullet that begins `- Recording: a found fact`.
```
- The depth question is one numbered question for all non-functional types, so it counts once in the 10; no type gets a number of its own. When the project states a rule for a type, that rule, with where it stands, is the first answer offered. Its text, with N its number in the ask:

  N. How deep should each of these types be checked in the tasks of this project: performance, security, accessibility, privacy, localization, compatibility, and any other you name? Each type may have its own depth.
     a. A quick look. The factory: one more pass by the factory (a short look at the type where a task touches it). The story: stays unverified: what a short look cannot show.
     b. A manual check. The factory: one more pass by the factory (the type checked by hand).
     c. Written test cases. The factory: one more pass by the factory (test cases written for the type).
     d. Autotests. The factory: one more pass by the factory (autotests written and run for the type).
     Your own word for a depth is fine too. A type you do not name, "do not know" or no answer means a quick look. Load and active scanning are asked about separately, for one named stand, before the first run, whatever you choose here; they never run on production.

  How to answer it, said at the end with the others: "N: one letter for all types, then the exceptions, for example: a; security d; privacy b".
- Recording the depths: one key row per type they gave a depth, `depth.performance`, `depth.security`, `depth.accessibility`, `depth.privacy`, `depth.localization`, `depth.compatibility`; a type of their own under their name for it. The value is the depth in the words above; a word of their own stays as they wrote it, with the nearest depth beside it when there is one: `smoke audit (nearest: a manual check)`. Two depths for one type are both kept. A type they did not name gets no row. "Do not know" or no answer: no row; the topic stays `asked` and its `why` says a quick look for every type. Words that name no depth: a fact row that quotes them and says a quick look is taken until they name one.
```

### E5. The stages' briefs must allow the key
Today `factory/data/assignments.yaml` tells each stage which keys it may write and calls anything else a text row. Without this edit nobody writes `depth.<type>`.

(a) `factory/data/assignments.yaml`, row `performer` / `free_onboard`, the `key` field. OLD, once:
```
areas (only from the person's answer), or another commands
```
NEW:
```
areas and depth.<type> (both only from the person's answer), or another commands
```
(b) The same file, rows `free_execute`, `free_final` and `part_answer`. OLD, exactly 3 times; replace all:
```
only for stand.name, commands.<name>, or another commands
```
NEW:
```
only for stand.name, commands.<name>, depth.<type> (how deep a non-functional type is checked, only from the person's answer), or another commands
```
(c) `factory/tools/rows/testdata/briefs/golden.json`: the same OLD and NEW as (b), exactly 4 times; replace all. It pins the shipped briefs byte for byte.

(d) `factory/craft/onboarding.md`, heading Craft, bullet "Recording". OLD:
```
`areas` is a key row only from their answer; parts you found yourself are a fact row.
```
NEW:
```
`areas` and `depth.<type>` are key rows only from their answer; parts you found yourself, and a rule the project states for a non-functional type, are fact rows.
```

### E6. `factory/craft/check-selection.md`: the rule that replaces "Non-functional wishes"
(a) Heading Craft: insert this subsection directly before `### Reuse, norms and disagreement`:
```
### Non-functional types

- The plan names every type the project knows (performance, security, accessibility, privacy, localization, compatibility, and any the project added under its own name), each with its depth and where the depth comes from. This depth says how a type is checked: a quick look, a manual check, written test cases, autotests, or the project's own word. It is not the depth that risk gives a check.
- Take the depth from the first of these that has one: this request's own words; the person's answer kept in the project's knowledge as `depth.<type>`, the row of the area or stand you work on before the project's; a written rule of the project; else a quick look, marked "by default". No such row, an answer of "do not know" and an answer that names no depth all mean a quick look.
- A depth in other words is followed as it is worded, never turned into the nearest one. A type with no page of its own is checked from your own experience.
- For a type the story touches, name its checks, by the type's own page where there is one. A type the story does not touch gets one line, "not applicable: why", and no more time.
- The depth never takes away a check: a requirement of the story about speed, access or language gets its check at any depth, and a severe, evidenced consequence keeps its critical depth. What the depth left unchecked is named in the report.
- Load and active scanning need the person's word at first need, for the named stand, whatever the depth; until then those checks stay open and the rest goes on. Never on production.
- A new word of theirs on depth holds for this request. When it may hold longer, ask whether it is for the whole project; their answer becomes a new `depth.<type>` row that replaces the old one.

```
(b) Heading "Self-check before you finish": insert after the line that begins `- Are cases one branch apart merged`:
```
- Is every non-functional type the project knows in the plan, with its depth, where the depth comes from, and its checks or "not applicable: why"?
```
(c) Heading Examples, the sample test plan. OLD:
```
Non-functional wishes.
```
NEW:
```
Non-functional types: each with its depth and where the depth comes from ('by default' when nobody chose it), its checks, or 'not applicable: why'.
```

### E7. `forge/FACTORY.md` (Russian text; ASCII meaning here, ready Russian sentences are in the designer's final message)
- Paragraph "State" before section 1: the line the plan called stale ("no factory/craft folder") is already corrected. Its sibling is stale now: the sentence saying the factory has no tools yet and no folder `factory/tools/`. The folder exists. Replace that sentence with: "The factory's tools are in `factory/tools/`."
- Section 12, the diagram: the label of `factory/` ends with "(almost empty: being built)". Replace the bracket with "(being built)".
- Section 7, a new bullet after "First acquaintance": "Depth of non-functional checks. One question for all types, each with its own depth: a quick look, a manual check, test cases, autotests; no answer or 'do not know' means a quick look (W-504PKP). Load and active scanning only by your word, for a named stand, never on production."
- Section 11 is unchanged: the limit stays 10.

### Not changed, with why
- `factory/data/free-stages.yaml`: `questions_max` 10 and `onboarding_version` 1 stay (no re-onboarding).
- `factory/data/craft-pages.yaml`: no critic criterion changes, so no generated How checked block changes.
- `factory/craft/report.md`: it already requires every limitation and unchecked thing to be named.
- Old card C4-12 in `forge/specs/20261125-forge2-light-factory-spec-part3b.md`: the plan of 11.12 named its topic row; the live carrier of topics is now the onboarding page.

### DoD of N1
1. `go -C factory test ./tools/knowledge -run '^(TestKeyTable|TestWriteEqualsRead|TestAnswerOutranksFound|TestNarrowedRowReadsAsText)$'` passes.
2. `go -C factory test ./tools/rows ./tools/free` passes.
3. `go -C factory test ./tools/pages_check` passes with no regeneration.
4. `grep -c 'depth.<type>' factory/data/assignments.yaml` prints 4 (four lines); the same on `golden.json` prints 4.
5. `grep -rn 'Non-functional wishes\|non-functional kinds of checks' factory` prints nothing; the same pattern on the parent commit prints 2 lines (positive control).
6. `grep -c -P '[^\x00-\x7F]'` on both pages, the key table and `assignments.yaml` is not above its value on the parent commit.
7. The report names the invariants of section 1 and the bytes added to the onboarding page.
8. `python -B forge/tools/universality.py` prints no new finding (the builder checks its arguments in its docstring first).

test: no new test file. No code changes; the edges are guarded by tests that read the shipped table:
| Test, strongest first | Edge |
|---|---|
| `TestWriteEqualsRead` (existing; crosses every key row, a `*` field read as the name `x`) | `depth.x` is kept as a key from their answer; refused from a found place |
| `TestAnswerOutranksFound` (existing) | only a new answer replaces an answer |
| `TestKeyTable` (existing) | `since`, `absent_means`, no duplicate |
| the brief tests over `golden.json` (existing) | the briefs carry the key |

Hand probe on a copy of the package, once: set `depth.security` from a found place. Expected: refused, and the text ends with "work goes on with the default: a quick look for every non-functional type".

## 3. Readers of every touched file

Command form: `rg -i -c '<name>' factory forge`, run through the Grep tool on 24.12.2026; hits are matching lines. "Live" leaves out `forge/specs/`, `forge/archive/`, `forge/owner-words.yaml` and `forge/worklist.yaml`: records that name everything and depend on nothing. The same names were searched in `.claude/`, `.github/`, `measure/tools/` and `AGENTS.md`: 0 hits, each folder with a positive control that did hit; `CLAUDE.md` was read whole and names none of them. No readers list came with the brief.

| File | Hits, all | Live readers | Effect |
|---|---|---|---|
| `knowledge-keys.yaml` | 325 lines in 139 files | `tools/knowledge/keys.go` (loads it) | unchanged: a new row is data |
| | | `knowledge_test.go`, `patterns_test.go` | unchanged; their text edits hit the first match, which stays the same |
| | | `free/brief_test.go` | a comment; its hash covers the untrusted line and `guidance`, not key rows: unchanged |
| | | `rows/walk_check_test.go` | file-to-owner map: unchanged |
| | | `forge/mechanisms.json` | says "keys a tool reads"; `depth` is read by agents through the tool's hand-out: unchanged |
| `onboarding.md` | 142 lines in 44 files | `craft-pages.yaml` (index row); `free-stages.yaml` (by page id) | unchanged |
| | | `assignments.yaml`, row `free_onboard` (calls it "the onboarding page") | changes in E5 |
| | | `free/onboard.go` (gate) | unchanged: it takes any topic id |
| | | `free/ask.go::numbersIn` | unchanged: it counts numbers at line starts, so types and depths carry none |
| `check-selection.md` | 226 lines in 82 files | `craft-pages.yaml` (index row and one common criterion on its self-check lines) | unchanged; the new self-check line becomes a plan critic's criterion by that rule |
| | | other craft pages, by page id | unchanged: they hold the common criterion or point to other parts |
| `assignments.yaml`, `golden.json` | 736 lines in 266 files, both names together | `rows/assignments.go`, `rows/*_test.go`, `free/ask.go`, `free/*_test.go` | loaders unchanged; golden changes in E5 (c) |
| | | `collect/collect_test.go` | a path in a case: unchanged |
| | | `forge/universality-names.json` | allow rows on words this spec does not add: unchanged |
| | | `forge/mechanisms.json` | unchanged |
| `FACTORY.md` | 655 lines in 213 files | `forge/BOOT.md`, `forge/hooks/session_start.py`, `forge/tools/words.py`, `forge/tests/test_score.py`, `forge/tests/test_words.py`, `forge/worklist-rows.yaml`, `factory/tools/host_adapter/adapter_test.go` | they name the file or its headings; no heading changes: unchanged (estimate: seen as hits, not each opened; run the forge tests that CI runs) |

Blind spots: a reader that builds the name from parts. `pages_check` reads the whole `craft` folder and `rows/walk_check_test.go` the whole `data` folder; both are covered by the DoD.

## 4. Forks (questions, not decided)

- F1. The project's own document states a rule for a type (say, accessibility tests in its CI) and the person did not answer.
  - (a) the written rule is followed, and a quick look is only for types with no rule. RULES (Every form is a default) says a form the project keeps is followed without a question.
  - (b) a quick look anyway, by the plain wording of W-504PKP.
  - Recommended: (a). The text above is written for (a). For (b): in E6 delete `a written rule of the project; ` from the second bullet.
- F2. E5 adds `assignments.yaml` and its golden file, which neither the plan nor the brief named.
  - (a) take both files into N1.
  - (b) keep depths as plain fact rows and drop E1: no one-value-per-type history.
  - Recommended: (a). (b) also breaks the ruling that a key carries the depth. Check first that no open session holds `assignments.yaml`.

## 5. Small choices closed by the designer
- Key name `depth.<type>`: short, and free (`rg '"depth"'` over `factory/` hits only the dashboard and host adapter tests).
- `source_must_be: person`: the owner's default speaks of the person's answer, and a found text must not pass for it.
- One wildcard field instead of six named ones: a project's own type is then an ordinary row.
- The question is always asked, like the documents and other-rules questions.
- The rule stands in its own subsection of check-selection, because "depth" there already means the depth that risk gives.
- What each depth contains is left to the six type pages; the question names it in one clause only.

## 6. Contradictions found
1. The onboarding page forbids asking about non-functional checks. E3 removes the ban.
2. The brief gives knowledge keys and pages as the only carriers, but the stages' briefs list the keys they may write. E5.
3. The plan's stale line about `factory/craft` is already corrected; its sibling about `factory/tools/` is stale. E7.
4. The brief wants the owner's words verbatim and an ASCII file. The words are Russian, so the file cites the record id. The same holds for the Russian lines of E7.
5. The onboarding page has lasting facts written in the stage's own sentence, "not their words", while the brief wants some words kept verbatim. Solved in E4: a depth word is a value; other words are quoted inside the stage's sentence.
6. `since` cannot tell versions apart while its test admits only 1. Harmless here; not changed.

## 7. Reading trail
Read whole: `factory/RULES.md`; the plan; recon t-10111PKP; `forge/FACTORY.md`; `onboarding.md`, `check-selection.md`, `questions-to-person.md`, `report.md`; `knowledge-keys.yaml`, `craft-pages.yaml`, `free-stages.yaml`, `assignments.yaml`; `knowledge/keys.go`, `knowledge/knowledge.go`, `free/onboard.go`, `free/save.go`; `pages_check/run_test.go`, `pages_check_test.go`. Read in part: `knowledge_test.go` (the table and write tests), `free/brief_test.go` (to the chosen-knowledge test), `free/ask.go` (the cap), `free/gates.go::knowledgeRowProblems`, the variety walk of the frame spec, `critic.md`, `dispatch.py::READER_ROOTS`.

Measured by Grep: E5 (b) stands 3 times in `assignments.yaml` and 4 times in `golden.json`; the OLD texts of E2, E3 and E5 (d) stand in the worktree's `onboarding.md`.

Not measured (no shell): any test run, byte counts, the HEAD hash, whether an open change of another session renames these forms.

## 8. Added by the Lead after the hand-back (24.12.2026)

Forks, decided by the Lead, until the owner's word:
- F1: (a). A written rule of the project for a type is followed when the person gave no answer; a quick look is for types with no rule and no answer. The spec text already reads so.
- F2: (a). The card takes `factory/data/assignments.yaml` and its golden file. The builder of the card first checks that no open session holds them.

Status: a draft for a later card. No file under `factory/` is changed by this spec; `factory/craft/onboarding.md` and `factory/data/knowledge-keys.yaml` are held by another session on 24.12.2026. The work-list record of the plan (L-409PKP) stays open for it.

E7, the ready Russian sentences for `forge/FACTORY.md` (from the designer's final message, verbatim; this section is the one non-ASCII part of the file):
- the state paragraph: «Инструменты фабрики лежат в `factory/tools/`.»
- section 12, the label of `factory/`: «(строится)»
- section 7, a new bullet after the first acquaintance: «**Глубина нефункциональных проверок.** Один вопрос на все типы, у каждого своя глубина: быстрый взгляд, ручная проверка, тест-кейсы, автотесты; нет ответа или «не знаю» — быстрый взгляд (W-504PKP). Нагрузка и активное сканирование — только по вашему слову, для названного стенда, никогда на проде.»
