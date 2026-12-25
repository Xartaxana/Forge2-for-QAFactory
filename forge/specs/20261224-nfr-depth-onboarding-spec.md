# Spec: the depth of each non-functional type, asked once at onboarding

Final form, 25.12.2026. Designer draft t-10964SDF of 24.12.2026, read by critic t-10965SDF (review `forge/specs/reviews/20261224-t-10965SDF-nfr-depth-onboarding-spec-review.md`, 11 findings, all applied: section 9), brought to this form by the Lead of the cloud session e4563ded. Every form quoted here was read at `main` 18a8ecbe (25.12.2026), after the emergency stop and the page stores landed.

Two nodes. N1 is built now: the question, the key, the briefs that may write it, three lines of `forge/FACTORY.md`. N2 is written and NOT built: the rule that sends every plan to the types (the draft's E6). Its two pages are edited by the story-flow build in parallel; its executor is the Lead after the story flow lands.

Before applying an edit: if an OLD text below is not found exactly the stated number of times in its file, stop and hand the edit back; do not guess a new place.

## 1. Frame

### What it gives
The project names, once, how deep each non-functional type is checked. The answer is project knowledge: a key row per type, handed to every later stage. Without an answer a type follows what the project itself does or writes for it where it has such a practice, else a quick look.

Removed from the factory, this result gets worse: each request would choose the depth by itself, and a project that wants autotests for one type and a look for the rest would say so in every request.

### Rulings written in (not reopened)
- R1. Four depths: a quick look, a manual check, written test cases, autotests. The owner's words are record W-504PKP, item 2 (Russian; this file cites the record). The plan `forge/specs/20261211-nfr-pages-plan.md` read them as three; that reading is replaced (decided by the Architect, until the owner's word). The six type pages carry the same four as their sub-headings.
- R2. One onboarding topic and one question hold all types, so the limit of 10 counts it once.
- R3. No answer or "do not know": a quick look (W-504PKP, item 2). One case her words do not name: a type for which the project itself keeps a practice or a written rule follows it (fork F1 (a), section 8; item 1 of `forge/specs/20261224-craft-pages-forks.md`; the Architect's review of 25.12.2026 lets it stand).
- R4. Load and active scanning need the person's word at first need, for the named stand, whatever the depth. Never production.
- R5. The order of depth is the one the six type pages already carry in their sentence "How deep to go": the person's words in the request, else the project's recorded answer for the type, else what the project itself does or writes for it, else a quick look. A request that asks for the type itself and names no depth gets a manual check (F3). N1 changes none of it: it gives the second step its producer.

### Current forms, quoted (read at 18a8ecbe)
- `factory/data/knowledge-keys.yaml`, list `keys`: `{"key":"areas","default":"none","absent_means":"one area: every row is common","source_must_be":"person","since":1}`. A key with fields adds `"observed_fields":[...]`, where `*` stands for one name without a dot (`keys.go::matchesField`).
- `factory/craft/onboarding.md`, heading Craft, list "Topics, in this order", its last item: ``  - `areas`: the product's parts and risk areas, a risk-ranking document if there is one.``
- The same page, bullet "Asking goes through": `Never ask for the documentation language or for non-functional kinds of checks.` This sentence forbids the question today; edit E3 removes the ban.
- `factory/data/assignments.yaml`: four briefs list the keys a stage may write (rows `free_onboard`, `free_execute`, `free_final`, `part_answer`); a key outside the list is written as a text row.
- The six type pages (`factory/craft/performance.md`, `security.md`, `accessibility.md`, `privacy.md`, `localization.md`, `compatibility.md`), under "How deep to go": "the person's words in the request, else the project's recorded answer for this type, else what the project itself does or writes for it, found by you, else a quick look."

### Who writes and who reads
| Step | Who | Where |
|---|---|---|
| finds the project's own practice | the onboarding stage | a fact row per type that has one (E2) |
| asks | the onboarding stage | `factory free ask`, in the one numbered ask (E4) |
| writes | the same stage, from the person's answer | `onboard.json`, list `knowledge`, a key row `depth.<type>`; the code's one saver stores it |
| changes later | a stage that got a new answer of the person (`part_answer`, the executor, the final stage) | its own list, same key (E5 b); the store appends and supersedes, never overwrites |
| reads, with N1 alone | any stage that opens a type's page: the page's order names "the project's recorded answer for this type" | the row reaches it unasked: a project row citing their answer is handed whole to every stage (`knowledge.go::handedTo`), and the planner sees it in its index of rows |
| reads, with N2 | every plan that opens the check-selection page | E6 |
| default | the reader, by the type's page; the key row's `absent_means` says the same | no code reads the depth's meaning |

With N1 alone the recorded depth acts where a type's page is opened: the request names the type, or the planner picks the type's action from the index (the row in its index is what may lead it there). No rule yet makes a plan walk the types; that is N2. The question tells the person "in the tasks of this project"; that promise is kept in full only with N2, so the measured run of N1 reads what a request that names no type does with the rows (section 7), and the pull request says so.

`absent_means` is printed by code only when a depth from a found source is refused; the working default stands on the type pages.

### Variety walk (axes of the frame spec, section 1)
- 1 language and commands, 3 framework, 4 readiness of code, 6 destination, 8 harness: not touched. The question, the row and the page are plain text and data.
- 2 surface: a type a surface does not have is "not applicable: why" on the reader's side (the type's page).
- 5 sources: a rule or practice of the project for a type is kept as a fact, shown above the options, and stands when nobody answers.
- 7 stand: a depth may hold for one area or stand by the row's scope (E4, Recording); load and scanning per named stand.
- 9 stops: no new stop. The question rides in the one onboarding ask. Unattended: the question is recorded, the default applies (R3).
- 10 language of documents: page text English; the question is asked in the person's language.
- 11 groups: not changed.
- 12 craft by risk or request: this is the explicit request.
- 13 no request before onboarding: a project onboarded before this key reads `absent_means`; `onboarding_version` stays 1, so nobody is onboarded again.

### Invariants touched and how each is kept
| Line of `factory/RULES.md` | Kept by | Check |
|---|---|---|
| Every config key has a default | `since`, `absent_means`; the key row, the topic that asks it, the briefs that may write it and the read (already on the six pages) land in one commit | `TestKeyTable` |
| Every form is a default | the four depths are defaults; the project's word and the project's practice are kept and followed | review of E2, E4 |
| Every choice has an otherwise | table below | critic's `otherwise:` line |
| Every field read has a producer; every field produced has a reader | producer: E4 with E5; reader: the six type pages (in `main` since 24.12.2026) | grep in the DoD |
| One artifact, one writer | the existing saver only | no code changed |
| Text shown to a person | the question uses the form and price words of `questions-to-person`; one sentence states the default everywhere | review of E4 |
| A change finds its twins | the four briefs that list writable keys all change (E5); the golden file that pins them changes with them | DoD 4 |
| Factory text added to a role's start load removes as much (discipline, threshold not set) | not met, said aloud. `onboarding.md` grows from 10,417 bytes to the figure in DoD 7 (the Lead's scratch copy: section 6); the page is injected into the onboarding stage only, once per project. Three briefs grow by one clause each on every request | the builder reports the bytes before and after |

Frame spec section 1: AR-1 (the types and depths are not a closed list in code), AR-2 (the role judges other words), AR-3 (`default`, `absent_means`).

### Checks
| Check | Serves | Class |
|---|---|---|
| key row form (existing `TestKeyTable`) | data (code) | shape |
| only their answer sets a depth (existing `permits`, crossed by `TestWriteEqualsRead`) | intent (the person) | data |
| the briefs carry the key (existing brief tests over `golden.json`) | data | shape |
| the question's form and the recording (critic, by the onboarding page) | judgment | judgment |

Direction of error: the key gates nothing. If a depth is lost or misread, the type gets the default and the report says what was not checked; the error is "checked less, said aloud", never "passed". Adversarial inputs: "autotests for security" must not start an active scan (R4; the security page says so itself); a project file saying "security: autotests" must not become the person's answer (`source_must_be: person`: code refuses it and names the default).

### project differs / free agent
- `project differs:` other types: kept under the project's name for them, `depth.<their name>`. Other depth words: kept word for word and followed. A written rule or a practice for a type: a fact row, shown above the options, followed when nobody answered. A depth for one part of the product or one stand: the row's scope. Paths: n/a -- package-internal.
- `free agent:` no worse in result: a free agent gets no depth and guesses it in each request. Outside a flow a free request reads the same rows and the same pages; nothing here refuses or holds work. Cost, not measured: one more question in the onboarding ask (once per project), about 2,900 bytes on the onboarding page (read by the onboarding stage only), one clause in three briefs and up to one short row per type in every later brief. The change is accepted only with a run on a measured project against the free agent (section 7; the run is the owner's to order).

### otherwise
| Choice | A case it does not name |
|---|---|
| depth words (four) | kept word for word, with the nearest default beside it when there is one, else alone; followed as worded, led by the agent |
| types (six) | kept as `depth.<their name for it>` with its depth. A name with a dot is stored by the tool as a text row, still citing their answer, so it is still handed on |
| answer | names some types only: the rest get the default (R3). Two depths for one type: both kept in the value. Names no depth: no row; the topic stays `asked` and its `why` says so in the stage's own sentence; the default applies |
| no answer, "do not know", unattended run, "you decide" | no key row; the default (R3): the project's own practice for the type, else a quick look |
| changed answer | a new row for the same key cites the new answer; the old one stays in the history |
| no room in the 10 | this question is one of the "always ask" ones; the page's existing order drops the split question first, then a second test pattern |
| load or scanning named in the answer | the depth is kept; the run still waits for the person's word for the named stand |
| a type with no craft page | checked from the agent's own experience at the depth given |
| the store or key row cannot be read | existing refusal and door of the knowledge tool; nothing new |

## 2. Node N1 -- the card built now

- owns: `factory/data/knowledge-keys.yaml`, `factory/craft/onboarding.md`, `factory/data/assignments.yaml`, `factory/tools/rows/testdata/briefs/golden.json`, `forge/FACTORY.md`
- estimate: none (no code line changes; data and page text only)
- one commit for all edits. Each OLD text stands exactly once in its file unless the edit says otherwise.
- accepted as built by its witness and a critic's reading of the page text; accepted as a behaviour change only with the measured run of section 7. Until that run the card is "coded, not measured", and the hand-back says so.

### E1. `factory/data/knowledge-keys.yaml`, list `keys`: one row after `areas`
OLD:
```
{"key":"areas","default":"none","absent_means":"one area: every row is common","source_must_be":"person","since":1}
```
NEW:
```
{"key":"areas","default":"none","absent_means":"one area: every row is common","source_must_be":"person","since":1},
{"key":"depth","default":"none","absent_means":"what the project itself does or writes for the type, else a quick look","source_must_be":"person","since":1,"observed_fields":["*"]}
```
`since` is 1, not 2: `knowledge_test.go::tableProblem` refuses any other value (measured: with 2, `TestKeyTable` fails "invalid or duplicate key row depth"). The row takes `depth.<type>` for any type name without a dot. A bare `depth` is no key and is kept as text.

### E2. `factory/craft/onboarding.md`, heading Craft, "Topics, in this order": one topic after `areas`
OLD:
```
  - `areas`: the product's parts and risk areas, a risk-ranking document if there is one.
```
NEW:
```
  - `areas`: the product's parts and risk areas, a risk-ranking document if there is one.
  - `non_functional`: how deep each non-functional type is checked: performance, security, accessibility, privacy, localization, compatibility, and any type the project adds. Look first for what the project itself does or writes for a type (a rule in its documents, a step of its pipeline, tests of that type): a fact row each. Then the depth question below. The depths are a quick look, a manual check, written test cases, autotests, or the project's own word. Keys `depth.<type>`, only from their answer.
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
Insert the block below as new bullets directly before the bullet that begins `- Recording: a found fact`. The block is two bullets; the question's own lines are indented under the first, exactly as here.
```
- The depth question is one numbered question for all non-functional types, so it counts once in the 10; no type gets a number of its own. Its text, with N its number in the ask. The line "Your project already states" stands only when you found a rule or a practice of the project for a type, one line per such type, above the options; it is not an option and takes no letter:

  N. How deep should each of these types be checked in the tasks of this project: performance, security, accessibility, privacy, localization, compatibility, and any other you name? Each type may have its own depth. Each depth includes the ones before it.
     Your project already states: <type>: <its rule or practice, in its words> (<the document or pipeline that holds it>). It stands unless you say otherwise.
     a. A quick look: a short look at the type where a task touches it. The story: stays unverified: what a short look cannot show.
     b. A manual check: the type is checked by hand.
     c. Written test cases.
     d. Autotests: written and kept running.
     Your own word for a depth is fine too. For a type you do not name, for "do not know" and for no answer, what your project already states for it stands; where it states nothing, a quick look. Load and active scanning are asked about separately, for one named stand, before the first run, whatever you choose here; they never run on production.

  How to answer it, said at the end with the others: "N: one letter for all types, then the exceptions, for example: a; security d; privacy b".
- Recording the depths: one key row `depth.<type>` per type they gave a depth; a type of their own under their name for it. The value is the depth in the words above; a word of their own stays as they wrote it, with the nearest depth beside it when there is one: `smoke audit (nearest: a manual check)`. Two depths for one type are both kept. A depth they gave for one area or stand is a row with that scope. A type they did not name gets no row. "Do not know", no answer, or words that name no depth: no row; the topic stays `asked`, and its `why` says in your own sentence what they answered and what applies now (the project's own practice for a type that has one, else a quick look). What you chose because they left it to you is not their answer: no row gives it their answer as its source.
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
(c) `factory/tools/rows/testdata/briefs/golden.json`: the same OLD and NEW as (b), exactly 4 times; replace all. It pins the shipped briefs byte for byte. The OLD of (a) does not stand in it (0 times, measured).

(d) `factory/craft/onboarding.md`, heading Craft, bullet "Recording". OLD:
```
`areas` is a key row only from their answer; parts you found yourself are a fact row.
```
NEW:
```
`areas` and `depth.<type>` are key rows only from their answer; parts you found yourself, and a rule the project states for a non-functional type, are fact rows.
```

### E7. `forge/FACTORY.md` (Russian text; every OLD and NEW verbatim in section 10)
- Paragraph "State" before section 1: the sentence saying the factory has no tools yet and no folder `factory/tools/` is stale (the folder exists). Replace it; add the tools to the exception in the paragraph's last sentence.
- Section 12, the diagram: the label of `factory/` ends with "(almost empty: being built)". Replace the bracket with "(being built)".
- Section 7, a new bullet after "First acquaintance": the depth question, its default and the load and scanning limit.
- Section 11 is unchanged: the limit stays 10.

(The draft's E6 is node N2, section 4. There is no edit named E6 in N1.)

### Not changed, with why
- `factory/data/free-stages.yaml`: `questions_max` 10 and `onboarding_version` 1 stay (no re-onboarding).
- `factory/data/craft-pages.yaml`: no critic criterion changes, so no generated How checked block changes.
- `factory/craft/report.md`: it already requires every limitation and unchecked thing to be named.
- The six type pages: their order already names the recorded answer (R5).
- `factory/craft/check-selection.md`, `factory/craft/manual-pass.md`: node N2.
- `factory/data/dashboard.yaml`: it holds no list of onboarding topics (its `team_rules` hits are `default_of` marks).

### DoD of N1
1. `go -C factory test ./tools/knowledge -run '^(TestKeyTable|TestWriteEqualsRead|TestAnswerOutranksFound|TestNarrowedRowReadsAsText)$'` passes.
2. `go -C factory test ./tools/rows ./tools/free` passes.
3. `go -C factory test ./tools/pages_check` passes with no regeneration.
4. `grep -c 'depth.<type>' factory/data/assignments.yaml` prints 4 (four lines); the same on `factory/tools/rows/testdata/briefs/golden.json` prints 4.
5. `grep -rn 'non-functional kinds of checks' factory` prints nothing; the same pattern on the parent commit prints 1 line (positive control: `git grep -c 'non-functional kinds of checks' HEAD~1 -- factory`).
6. `grep -c -P '[^\x00-\x7F]'` on `factory/craft/onboarding.md`, `factory/data/knowledge-keys.yaml` and `factory/data/assignments.yaml` is not above its value on the parent commit.
7. The report names the invariants of section 1 and the bytes of `onboarding.md` before and after (`wc -c`; the Lead's scratch copy with these edits: section 6).
8. `python -B forge/tools/universality.py` (Python 3.12; the builder reads its arguments in its docstring first) prints no new finding.
9. `factory/RULES.md` pass by every heading the diff touches, in the report.

test: no new test file. No code changes; the edges are guarded by tests that read the shipped table and briefs:
| Test, strongest first | Edge |
|---|---|
| `TestWriteEqualsRead` (existing; crosses every key row, a `*` field read as the name `x`) | `depth.x` is kept as a key from their answer; refused from a found place |
| `TestAnswerOutranksFound` (existing) | only a new answer replaces an answer |
| `TestKeyTable` (existing) | `since`, `absent_means`, no duplicate |
| the brief tests over `golden.json` (existing: `rows/brief_test.go`, `free/brief_test.go`) | the briefs carry the key; a brief and its golden text that disagree turn `./tools/rows` red (measured, section 6) |

No hand probe in the DoD: `factory knowledge set` answers only from an installed copy ("run the installed factory copy"), which a builder's tree is not. The refusal of a found depth and its default text were shown by critic t-10965SDF on a throwaway test; the run of section 7 sees them live.

## 3. Readers of every touched file (N1)

Command: `python -B forge/tools/dispatch.py context --all --owns <the five files>`, run by the Lead on 25.12.2026 at 18a8ecbe (scope: `dispatch.py::READER_ROOTS` less `RECORDS`). Readers outside the owns: `knowledge-keys.yaml` 29, `onboarding.md` 5, `assignments.yaml` 15, `golden.json` 3, `forge/FACTORY.md` 46. Mechanism paths among them: `knowledge-keys.yaml`, `assignments.yaml`, `forge/FACTORY.md`. Changed names: `depth` as a key has no user in `factory/` (`grep -rIl '"depth' factory`: `host_adapter/transcript_test.go` and `dashboard/capture_test.go` only, their own fields); `non_functional`: 0 files in `factory`, `forge/tools`, `forge/hooks`, `.claude`, `.github`, `measure/tools`.

| File | Live readers | Effect |
|---|---|---|
| `knowledge-keys.yaml` | `tools/knowledge/keys.go` (loads it) | unchanged: a new row is data |
| | `knowledge_test.go`, `patterns_test.go` | unchanged; the table tests cross the new row |
| | `free/brief_test.go` | a comment; its hash covers the untrusted line and `guidance`, not key rows: unchanged |
| | `rows/walk_check_test.go` | file-to-owner map: unchanged |
| | `forge/mechanisms.json` | says "keys a tool reads"; `depth` is read by agents through the tool's hand-out: unchanged |
| `onboarding.md` | `craft-pages.yaml` (index row); `free-stages.yaml` (by page id) | unchanged |
| | `assignments.yaml`, row `free_onboard` (calls it "the onboarding page") | changes in E5 |
| | `free/onboard.go` (gate) | unchanged: it takes any topic id; outcome `asked` needs the question's number, `done` its rows |
| | `free/ask.go::numbersIn` | unchanged: it counts numbers at line starts, so types and depths carry none |
| `assignments.yaml`, `golden.json` | `rows/assignments.go`, `rows/*_test.go`, `free/ask.go`, `free/*_test.go` | loaders unchanged; golden changes in E5 (c) |
| | `collect/collect_test.go` | a path in a case: unchanged |
| | `forge/universality-names.json` | allow rows on words this spec does not add: unchanged |
| `FACTORY.md` | `forge/BOOT.md`, `forge/hooks/session_start.py`, `forge/tools/words.py`, forge tests, `forge/worklist-rows.yaml`, `factory/tools/host_adapter/adapter_test.go` | they name the file or its headings; no heading changes: unchanged (estimate, not verified: seen as hits, not each opened; the forge tests run on CI) |

Neighbours on 25.12.2026 (`git diff --name-only origin/main...<branch>` over the unmerged branches): `origin/w/story-flow` and `origin/w/t-11012CWD` add 70 lines of new rows near the top of `assignments.yaml` (none repeats the key sentence: 0 hits of `stand.name` in their diff) and change two other lines of `forge/FACTORY.md` (the routes paragraph and one row of the numbers table). No line of N1 is theirs; git merges both sides.

## 4. Node N2 -- written, not built: every plan names the types (the draft's E6)

- owns: `factory/craft/check-selection.md`; `factory/craft/manual-pass.md` only if (d) below is taken
- executor: the Lead, after the story flow lands (work-list record: section 8). The story-flow build edits both pages now; no session writes them for this spec before that.
- after: N1 in `main`; the story flow's edits of the two pages in `main`.
- The OLD anchors below were read at `main` 18a8ecbe. The executor reads them again; a moved or reworded anchor is placed by meaning by the executor, who is a Lead, not a builder following OLD texts.
- accepted only with a measured run: E6 adds lines to every plan that opens the check-selection page, so it changes every story's cost (section 7, run B).

### E6. `factory/craft/check-selection.md`: the rule that replaces "Non-functional wishes"
(a) Heading Craft: insert this subsection directly before `### Reuse, norms and disagreement`:
```
### Non-functional types

- The plan names every type the project knows (performance, security, accessibility, privacy, localization, compatibility, and any the project added under its own name), each with its depth and where the depth comes from, in the text of the plan's action that chooses the checks: whoever executes the plan reads it there. This depth says how a type is checked: a quick look, a manual check, written test cases, autotests, or the project's own word; each includes the ones before it. It is not the depth that risk gives a check.
- Take the depth from the first of these that has one: this request's own words (a request that asks for the type itself and names no depth gets a manual check); the person's answer kept in the project's knowledge as `depth.<type>`; what the project itself does or writes for the type, found by you; else a quick look, marked "by default". "Do not know", an answer that names no depth and no answer at all are not an answer: the next step of this order applies. A rule or practice you found is a fact row; name its row in the plan so that it is handed on.
- A plan that runs in one area or on one stand names that scope, and that scope's `depth.<type>` row wins over the project's row and over a depth the plan wrote from it.
- A depth in other words is followed as it is worded, never turned into the nearest one. A type with no page of its own is checked from your own experience.
- For a type the story touches, name its checks, by the type's own page where there is one. A type the story does not touch gets "not applicable: why" and no more time; such types may share one line.
- The depth never takes away a check: a requirement of the story about speed, access or language gets its check at any depth, and a severe, evidenced consequence keeps its critical depth. What the depth left unchecked is named in the report.
- Load and active scanning need the person's word at first need, for the named stand, whatever the depth; until then those checks stay open and the rest goes on. Never on production.
- A new word of theirs on depth holds for this request. When it may hold longer, ask whether it is for the whole project; their answer becomes a new `depth.<type>` row that replaces the old one.

```
(b) Heading "Self-check before you finish": insert after the line that begins `- Are cases one branch apart merged`:
```
- Is every non-functional type the project knows in the plan, with its depth, where the depth comes from, and its checks or "not applicable: why"?
```
(c) Heading Examples, the sample test plan. OLD (once at 18a8ecbe):
```
Non-functional wishes.
```
NEW:
```
Non-functional types: each with its depth and where the depth comes from ('by default' when nobody chose it), its checks, or 'not applicable: why'.
```
(d) `factory/craft/manual-pass.md`: no text is owed. The draft held no sentence for this page. The "sentence on manual-pass" of the craft-pages work was another rule (its brief's fork F3: the control of a tool's clean answer), dropped there knowingly because each type page carries it. E6 sends the executor to a type's page through the plan's action, not through `manual-pass`. Only if run B shows an executor on a manual pass of a type that did not open the type's page, add to heading Craft of `manual-pass.md`, as its own bullet:
```
- A pass that checks a non-functional type (performance, security, accessibility, privacy, localization, compatibility, or one the project added) follows that type's own page where there is one: its way of walking and its known-bad case.
```

What E6 costs and what it must not break (for its executor):
- Readers: `craft-pages.yaml` holds one common criterion on check-selection's self-check lines, so the new line (b) becomes a plan critic's criterion by that rule; no generated block changes unless the index row changes.
- Byte figure of the draft's round (critic t-10965SDF, scratch copy of 24.12.2026): `check-selection.md` 18,982 -> 21,015 bytes. The page is read by every plan that picks `choose-checks`.
- Twin to check when the story flow is in `main`: its new rows in `assignments.yaml`; a story brief that lists the keys a stage may write gets the `depth.<type>` clause of E5 (b) (today none does: section 3).
- `project differs:` and `free agent:` of section 1 hold for N2; its `free agent:` cost is the plan lines above, measured by run B.

DoD of N2: `go -C factory test ./tools/pages_check ./tools/rows` passes; `grep -rn 'Non-functional wishes' factory` prints nothing with a positive control on the parent commit; the bytes of `check-selection.md` before and after; a critic reads the page text; run B of section 7.

## 5. Small choices closed (designer, kept; Lead's additions marked)
- Key name `depth.<type>`: short, and free (section 3).
- `source_must_be: person`: the owner's default speaks of the person's answer, and a found text must not pass for it. A rule the stage found is a fact row.
- One wildcard field instead of six named ones: a project's own type is then an ordinary row.
- The question is always asked, like the documents and other-rules questions.
- What each depth contains is left to the six type pages; the question names it in one clause only.
- Lead: the topic line of E2 tells the stage to look for the project's own practice first (a fact row each). Without it the line "Your project already states" of the question has no producer.
- Lead: a depth given for one area or stand is recorded with that scope (E4, Recording); the store already holds scopes.
- Lead: the draft's hand probe left the DoD (it needs an installed copy).

## 6. Measured by the Lead on 25.12.2026 (scratch copy of `factory/` at 18a8ecbe, outside the repository)
- OLD texts: E1 1; E2 1; E3 1 and 1; E5 (a) 1 in `assignments.yaml` and 0 in `golden.json`; E5 (b) 3; E5 (c) 4; E5 (d) 1 (`str.count` in a script that asserts each count before it replaces).
- With E1 and E5 (a)-(c) applied: `go test ./tools/knowledge ./tools/rows ./tools/free ./tools/pages_check`: ok, 4 packages. With E2-E4 and E5 (d) applied too: the same four, ok; `onboarding.md` 10,417 -> 13,329 bytes (`wc -c`).
- Positive controls on that copy: the `depth` row with `"since":2` -> `TestKeyTable` fails ("invalid or duplicate key row depth"); the briefs changed and `golden.json` left as in `main` -> `./tools/rows` fails ("FINAL: not byte-equal to the mock"). Both restored by byte copy.
- `go version`: go1.27.5 linux/amd64 (the module asks 1.26.0).
- Not measured: `universality.py` on the diff (DoD 8; CI judges it too); anything on a stand.

## 7. The measuring plan (not run here: this session has no stand)

Stand and carriers: the MyBooks stand; the onboarding run of `measure/free-path/onboard/` (its `prompt.md`, `card.yaml`, `answers/`); the story run of `measure/free-path/LOCAL-1/runbook.md`; the truth table `measure/mybooks/truth.yaml`, version `v2026-12-23-owner` (8 bugs by root: cards 1, 3/23, 9, 14, 15, 18, 20, 25; not bugs: 10, 11, 13, 16, 17, 21; gap: 12); the free agent's prompt `measure/mybooks/free-prompt.md`. A fresh package of this branch first (`factory_build.py package`, COORDINATOR, Measuring runs).

Run A (N1 as built, before it lands):
1. Onboarding on an empty store, twice, once per answer to the depth question. The answer is the product owner's; until her word the operator gives, marked as its own: first "do not know" (the default path, the conservative reading), second "a; accessibility b" (a recorded answer). Read: the ask holds the depth question once, numbered, with the four lettered depths and the answer line; the count of questions is within 10 and no question of the old onboarding store (`measure/free-path/onboard/knowledge.yaml` and its ask) is lost; with "do not know" the store has no `depth.` row and the topic is `asked` with its `why`; with the second answer it has `depth.accessibility` citing the answer and no row for the other five; no depth row cites a found place.
2. The story LOCAL-1, the factory arm on the store of each onboarding against the free agent, by the runbook's order and scoring. Read against the truth rows: the 8 bug roots found or missed, and every reported bug outside them (a false bug: the not-bug cards and anything about a non-functional type the story does not ask for).
3. One free request that names a type on the same stand, on the second store: "check the accessibility of the cart page". Read: the plan or the work takes "a manual check" from the recorded answer and says so; with the first store it takes the request's rule (a manual check, R5) or the default, and says which.

What refutes N1 (any one): the factory arm misses a truth bug the same arm found on `main`'s package (the last LOCAL-1 run on 1.2.0 is the comparison), or reports a false bug that run did not; a depth row written without the person's answer, or a default reported as their choice; the onboarding ask over 10 questions, or one of its earlier questions dropped for this one; an active scan or load started from a depth alone; the story's wall time or cost with the depth rows over the ceiling of `forge/BOOT.md` (five times the free agent), or worse than `main`'s package by more than the spread of that package's own two runs.

What it may cost against the free agent, to be read from the run, not promised: the onboarding gains one question and its answer (once per project; the free agent has no onboarding at all); a story gains up to one short row per recorded type in each brief and may gain work when the planner, seeing a recorded depth above a quick look, opens a type's page for a story that touches the type. That added work is the change's purpose when the story touches the type and a loss when it does not; run A reads which happened.

Run B (N2, after the story flow lands, on the same stand): LOCAL-1 again with E6 applied, both stores. Read: every plan names the six types with depth and source; types the story does not touch share one line; the truth rows as in run A; the plan stage's time and tokens against run A. Refuted by the same lines as N1, and by a plan that spends checks on a type the story does not touch.

## 8. Forks and decisions

Decided before this session (not reopened): F1 (a) the project's own practice stands when nobody answered; F2 (a) the card takes `assignments.yaml` and its golden file; F3 a request that asks for the type itself and names no depth gets a manual check. All three are on the owner's list as record L-641SDF, and the Architect's review of 25.12.2026 lets them stand.

Decided by the Lead of this session, until the owner's word: the list is `forge/specs/20261225-nfr-depth-lead-decisions.md` (one file, with the work-list record that carries it to her).

## 9. Fix rounds
After critic t-10965SDF (verdict blocker, 11 findings), made by the Lead of 24.12.2026: 1 the default with a project practice in one wording everywhere; 2 the type pages carry the same four steps; 3 the project's rule has its own line above the options, no letter; 4 repeated price lines cut, "each depth includes the ones before it" said once; 5 words that name no depth give no row; 6 the planner's carrier named (E6); 7 a scoped plan names its scope (E6); 8 the cost named and the measured run made a condition; 9, 10 stale pointers and the Russian texts of E7 corrected; 11 both byte figures named.

Made by the Lead of 25.12.2026: the draft split into N1 and N2; every OLD text and count measured again at 18a8ecbe (section 6); DoD 5 corrected (N1 no longer removes "Non-functional wishes", so its control is one line, not two); the hand probe dropped; E2 and the Recording bullet completed (section 5); the byte figure measured again on today's page; the readers list run again by the tool (section 3); the measuring plan written (section 7). The plan critic's reading of this form and its fixes: the review named in the decisions file.

## 10. E7, the Russian texts for `forge/FACTORY.md`, verbatim (the one non-ASCII part of this file; OLD read at 18a8ecbe, each once)
- the state paragraph, OLD: «Инструментов фабрики ещё нет (папки `factory/tools/` нет).» NEW: «Инструменты фабрики лежат в `factory/tools/`.»
- the same paragraph, its last sentence, OLD: «Всё ниже, кроме страниц и данных, — то, что говорит спека.» NEW: «Всё ниже, кроме страниц, данных и инструментов, — то, что говорит спека.»
- section 12, the label of `factory/`, OLD: «(почти пусто: строится)» NEW: «(строится)»
- section 7, a new bullet directly after the bullet that begins «- **Первое знакомство.**»: «- **Глубина нефункциональных проверок.** Один вопрос на все типы, у каждого своя глубина: быстрый взгляд, ручная проверка, тест-кейсы, автотесты; нет ответа или «не знаю» — быстрый взгляд (W-504PKP), а где у проекта есть своё правило для типа — оно (решено Лидом, до слова владельца). Нагрузка и активное сканирование — только по вашему слову, для названного стенда, никогда на проде.»
