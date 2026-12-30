# Spec: the depth of each non-functional type, asked once at onboarding

Final form, 25.12.2026. Designer draft t-10964SDF of 24.12.2026, read by critic t-10965SDF (review `forge/specs/reviews/20261224-t-10965SDF-nfr-depth-onboarding-spec-review.md`, 11 findings), brought to this form by the Lead of the cloud session e4563ded and read once by plan critic t-11017VET (review `forge/specs/reviews/20261225-t-11017VET-nfr-depth-onboarding-spec-final-review.md`, 12 findings); both reviews are applied: section 9. Every form quoted here was read at `main` 18a8ecbe (25.12.2026), after the emergency stop and the page stores landed; `main` moved to 1d5c06ff during the work with no change under `factory/`.

Two nodes. N1 is built now: the question, the key, the briefs that may write it, one sentence of the six type pages, four places of `forge/FACTORY.md`. N2 is written and NOT built: the rule that sends every plan to the types (the draft's E6). Its two pages are edited by the story-flow build in parallel; its executor is the Lead after the story flow lands (work-list record L-646VET). No release is cut with N1 and without N2.

Before applying an edit: if an OLD text below is not found exactly the stated number of times in its file, stop and hand the edit back; do not guess a new place.

## 1. Frame

### What it gives
The project names, once, how deep each non-functional type is checked. The answer is project knowledge: a key row per type, handed to every later stage. Without an answer a type follows what the project itself does or writes for it where it has such a practice, else a quick look.

Removed from the factory, this result gets worse: each request would choose the depth by itself, and a project that wants autotests for one type and a look for the rest would say so in every request.

### Rulings written in (not reopened)
- R1. Four depths: a quick look, a manual check, written test cases, autotests. The owner's words are record W-504PKP, item 2 (Russian; this file cites the record). The plan `forge/specs/20261211-nfr-pages-plan.md` read them as three; that reading is replaced (decided by the Architect, until the owner's word). The six type pages carry the same four as their sub-headings.
- R2. One onboarding topic and one question hold all types, so the limit of 10 counts it once.
- R3. No answer or "do not know": a quick look (W-504PKP, item 2). One case her words do not name: a type for which the project itself keeps a practice or a written rule follows it (fork F1 (a), section 8; item 1 of `forge/specs/20261224-craft-pages-forks.md`; the Architect's review of 25.12.2026 lets it stand).
- R6. A type may be put aside: "not checked in this project" (the owner's word W-795CWD of 25.12.2026, relayed by the Architect session with its rulings; her example is the mode "not ours" of `forge/specs/recon/20261211-t-10102PKP-ideal-test-factory-nfr-charters.md`, part Q1). The record W-795CWD was in no pushed branch when this was written (searched `forge/owner-words.yaml` of `origin/main` and the eight newest branches, 0 hits; control W-504PKP hits): this file applies the Architect's message, and the pull request says so. The record landed in `main` at 24e2c6b9 before the session ended; her words there equal the relayed ones, and no text here changed for it. Rulings: putting aside is no depth and stands apart from the four; it is recorded as the type's `depth.<type>` row in the person's words; only the person's words (their answer; their words in a request, for that request), or, when the person gave no answer for the type, a written statement of the project itself that the onboarding stage found and showed in the question, puts a type aside; the default never does, finding no checks of a type is no statement, and a statement a later stage finds itself puts nothing aside (plan critic t-11018VET, finding 1) (R3 stands: "do not know" or no answer is a quick look). A type put aside is checked only when a request asks for it. A story's own requirement that falls in a type put aside, in a request that does not ask for the type, is a clash with testing logic: one question to the person with the reason, never a silent skip and never a silent check (`forge/BOOT.md`, What "light" means).
- R4. Load and active scanning need the person's word at first need, for the named stand, whatever the depth. Never production.
- R5. The order of depth is the one the six type pages already carry in their sentence "How deep to go": the person's words in the request, else the project's recorded answer for the type, else what the project itself does or writes for it, else a quick look. A request that asks for the type itself and names no depth gets a manual check (F3). The pages left open where that sentence stands in the order when a depth is recorded (plan critic t-11017VET, finding 2: with autotests recorded and the request "check accessibility", two readings). Ruled here, decided by the Lead, until the owner's word: such a request gets a manual check, or what the order gives when that goes deeper. So F3 holds as written wherever the order gives a quick look, and a recorded answer or a practice deeper than a manual check is not lowered by the request. N1 writes that into the six pages (E8) and gives the second step its producer; the order itself does not change.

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
| reads, with N1 alone | any stage that opens a type's page: the page's order names "the project's recorded answer for this type" | a project row citing their answer reaches it unasked: it is handed whole to every stage (`knowledge.go::handedTo`), and the planner sees it in its index of rows. A depth kept for one area or stand reaches a stage only when the plan names that scope (the planner's index shows such rows as a count, "name it in plan.json `scope`") |
| reads, with N2 | every plan that opens the check-selection page | E6 |
| default | the reader, by the type's page; the key row's `absent_means` says the same | no code reads the depth's meaning |

With N1 alone the recorded depth acts where a type's page is opened: the request names the type, or the planner picks the type's action from the index (the row in its index is what may lead it there). No rule yet makes a plan walk the types; that is N2. The question tells the person "in the tasks of this project" and, for a type nobody named, "a quick look"; with N1 alone nobody is made to take that look when a story touches a type and no type page is opened. So N1 carries a landing condition: no release is cut with N1 and without N2 (it stands on N2's record L-646VET and in the pull request), the measured run of N1 reads what a request that names no type does with the rows (section 7), and the description of the factory says the rule is not built yet (E7).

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
| A change finds its twins | the four briefs that list writable keys all change (E5); the golden file that pins them changes with them; the six type pages change the same sentence (E8) | DoD 4, DoD 10 |
| Factory text added to a role's start load removes as much (discipline, threshold not set) | not met, said aloud. `onboarding.md` grows from 10,417 bytes to the figure of section 6 (the Lead's scratch copy); the page is injected into the onboarding stage only, once per project. Three briefs grow by one clause each on every request | the builder reports the bytes before and after |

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
- `free agent:` no worse in result: a free agent gets no depth and guesses it in each request. Outside a flow a free request reads the same rows and the same pages; nothing here refuses or holds work. Cost, not measured: one more question in the onboarding ask (once per project; where the ten are already used, as on MyBooks, another question is left to first need), the bytes of section 6 on the onboarding page (read by the onboarding stage only), one clause in three briefs and up to one short row per type in every later brief. The change is accepted only with a run on a measured project against the free agent (section 7; the run is the owner's to order).

### otherwise
| Choice | A case it does not name |
|---|---|
| a type put aside | kept as the type's row in their words; checked only when a request asks for it; a story's own requirement in it is one question with the reason, unless the request asks for the type. Put aside by nobody's word (a default, a stage's own reading, finding no checks of the type, a statement a later stage finds itself): never. A depth and "not checked" for one type: the depth holds, the value keeps both |
| depth words (four) | kept word for word, with the nearest default beside it when there is one, else alone; followed as worded, led by the agent |
| types (six) | kept as `depth.<their name for it>` with its depth. A name with a dot is stored by the tool as a text row, still citing their answer, so it is still handed on |
| answer | names some types only: the rest get the default (R3). A letter for all types beside a project's own way for one type: that type keeps its way and gets no row, unless they named it. Two depths for one type: both kept in the value. Names no depth: no row; with no depth row at all the topic stays `asked` and its `why` says so in the stage's own sentence; the default applies |
| no answer, "do not know", unattended run, "you decide" | no key row; the default (R3): the project's own practice for the type, else a quick look |
| changed answer | a new row for the same key cites the new answer; the old one stays in the history |
| no room in the 10 | this question is one of the "always ask" ones; the page's existing order leaves the split question to first need first, then a second test pattern. Measured: the MyBooks onboarding of 19.12.2026 asked 10 of 10 (`measure/runs/20261219-onboarding/notes.md`; `measure/free-path/onboard/answers/reply-2.md` answers 1 to 10), so there one earlier question gives way; section 7 reads which |
| load or scanning named in the answer | the depth is kept; the run still waits for the person's word for the named stand |
| a type with no craft page | checked from the agent's own experience at the depth given |
| the store or key row cannot be read | existing refusal and door of the knowledge tool; nothing new |

## 2. Node N1 -- the card built now

- owns: `factory/data/knowledge-keys.yaml`, `factory/craft/onboarding.md`, `factory/data/assignments.yaml`, `factory/tools/rows/testdata/briefs/golden.json`, `factory/craft/performance.md`, `factory/craft/security.md`, `factory/craft/accessibility.md`, `factory/craft/privacy.md`, `factory/craft/localization.md`, `factory/craft/compatibility.md`, `forge/FACTORY.md`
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
  - `non_functional`: how deep each non-functional type is checked: performance, security, accessibility, privacy, localization, compatibility, and any type the project adds. Look first for what the project itself does or writes for a type (a rule in its documents, a step of its pipeline, tests of that type): a fact row each. A written statement that a type is not checked here is such a rule; finding nothing for a type is not one and makes no row. Then the depth question below. The depths are a quick look, a manual check, written test cases, autotests, or the project's own word; a type may also be put aside ("not checked in this project"). Keys `depth.<type>`, only from their answer.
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
- The depth question is one numbered question for all non-functional types, so it counts once in the 10; no type gets a number of its own. Its text, with N its number in the ask. The line "Your project already has its own way" stands only when you found a rule or a practice of the project for a type (a written statement that the type is not checked is such a rule; finding no checks of it is not), one line per such type, above the options; it is not an option and takes no letter:

  N. How deep should each of these types be checked in the tasks of this project: performance (speed), security, accessibility (use by people with disabilities), privacy (personal data), localization (languages and regional formats), compatibility (browsers, devices, versions), and any other you name? Each type may have its own depth. Each depth includes the ones before it.
     Your project already has its own way for <type>: <its rule or practice, in its words> (<the document or pipeline that holds it>). It stands unless you name <type> in your answer; a letter for all types does not change it.
     a. A quick look: a short look at the type where a task touches it. The story: stays unverified: what a short look cannot show.
     b. A manual check: the type is checked by hand.
     c. Written test cases.
     d. Autotests: written, and left in your project for later runs.
     Or put a type aside: x. Not checked in this project: nobody looks at the type in a task unless you ask for it by name. If a story itself states a requirement of that type, you get one question about it. The story: stays unverified: that type.
     Your own word for a depth is fine too. For a type you do not name, for "do not know" and for no answer, your project's own way for it stands; where it has none, a quick look. A type is put aside only by your answer or by your project's own written statement shown above, never otherwise. Heavy load and security scans that send attack-like traffic are asked about separately, for one named stand, before the first run, whatever you choose here; they never run on production.

  How to answer it, said at the end with the others: "N: one letter for all types, then the exceptions, for example: a; security d; privacy b; localization x".
- Recording the depths: one key row `depth.<type>` per type they gave a depth; a type of their own under their name for it. A letter for all types is a row for each of the six, less a type whose own way you showed and they did not name. A type they put aside is a row too, its value `not checked in this project` or their own words for it; you never put a type aside yourself, and no default does. A project's written statement that a type is not checked is a fact row whose text says it was shown in this question. The value is otherwise the depth in the words above; a word of their own stays as they wrote it, with the nearest depth beside it when there is one: `smoke audit (nearest: a manual check)`. Two depths for one type are both kept; a depth and "not checked" for one type: the depth holds, and the value keeps both. A depth, or a type put aside, for one area or stand is a row with that scope. A type their answer does not cover gets no row. "Do not know", no answer, or words that name neither a depth nor a type to put aside: no row, and no need row for this question at any time, since what applies without an answer is already settled. With at least one `depth.<type>` row the topic is `done` and names its rows; with none it stays `asked`, even when you kept a practice as a fact row, and its `why` says in your own sentence what they answered and what applies now (the project's own way for a type that has one, else a quick look). What you chose because they left it to you is not their answer: no row gives it their answer as its source.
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
only for stand.name, commands.<name>, depth.<type> (how deep a non-functional type is checked, or that it is not checked in this project, only from the person's answer), or another commands
```
(c) `factory/tools/rows/testdata/briefs/golden.json`: the same OLD and NEW as (b), exactly 4 times; replace all. It pins the shipped briefs byte for byte. The OLD of (a) does not stand in it (0 times, measured).

(d) `factory/craft/onboarding.md`, heading Craft, bullet "Recording". OLD:
```
`areas` is a key row only from their answer; parts you found yourself are a fact row.
```
NEW:
```
`areas` and `depth.<type>` are key rows only from their answer; parts you found yourself, and a rule or practice of the project for a non-functional type, are fact rows.
```

(e) `factory/data/assignments.yaml`, row `performer` / `free_onboard`, the form of a topic's `why`: today the form gives `why` to `not_applicable` only, and E4 asks it of an `asked` topic too. OLD, once (0 times in `golden.json`):
```
<why the project has none; for not_applicable>
```
NEW:
```
<why the project has none, for not_applicable; what they answered and what applies now, for asked when no answer settled it>
```

### E8. The six type pages: where the manual check stands in the order (R5)
Files: `factory/craft/performance.md`, `security.md`, `accessibility.md`, `privacy.md`, `localization.md`, `compatibility.md`, each under "How deep to go". In each file `<type>` below is that page's own type word, as it stands in the sentence today. OLD, once in each file:
```
A request that asks for <type> itself and names no depth gets a manual check.
```
NEW:
```
A request that asks for <type> itself and names no depth gets a manual check, or what this order gives when that goes deeper. Where their recorded answer puts <type> aside ("not checked in this project"), or, when they gave no answer for <type>, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find.
```
Second OLD, once in each file (the next bullet's end):
```
how deep to go decides only what is looked at beyond it.
```
Second NEW:
```
how deep to go decides only what is looked at beyond it. Where <type> is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check.
```
Nothing else on the six pages changes. The open pull request 202 (the pages' last wording round) changes other lines of four of them.

### E7. `forge/FACTORY.md` (Russian text; every OLD and NEW verbatim in section 10)
- Paragraph "State" before section 1: the sentence saying the factory has no tools yet and no folder `factory/tools/` is stale (the folder exists). Replace it; add the tools to the exception in the paragraph's last sentence.
- Section 12, the diagram: the label of `factory/` ends with "(almost empty: being built)". Replace the bracket with "(being built)".
- Section 7, a new bullet after "First acquaintance": the depth question, its default, the load and scanning limit, and that the rule walking every plan over the types is not built yet.
- Section 11 is unchanged: the limit stays 10.

(The draft's E6 is node N2, section 4. There is no edit named E6 in N1.)

### Not changed, with why
- `factory/data/free-stages.yaml`: `questions_max` 10 and `onboarding_version` 1 stay (no re-onboarding).
- `factory/data/craft-pages.yaml`: no critic criterion changes, so no generated How checked block changes.
- `factory/craft/report.md`: it already requires every limitation and unchecked thing to be named.
- `factory/craft/check-selection.md`, `factory/craft/manual-pass.md`: node N2.
- `factory/data/dashboard.yaml`: it holds no list of onboarding topics (its `team_rules` hits are `default_of` marks).

### DoD of N1
1. `go -C factory test ./tools/knowledge -run '^(TestKeyTable|TestWriteEqualsRead|TestAnswerOutranksFound|TestNarrowedRowReadsAsText)$'` passes.
2. `go -C factory test ./tools/rows ./tools/free` passes.
3. `go -C factory test ./tools/pages_check` passes with no regeneration.
4. `grep -c 'depth.<type>' factory/data/assignments.yaml` prints 4 (four lines); the same on `factory/tools/rows/testdata/briefs/golden.json` prints 4. `grep -c 'for asked when no answer settled it' factory/data/assignments.yaml` prints 1.
5. `grep -rn 'non-functional kinds of checks' factory` prints nothing; the same pattern on the parent commit prints 1 line (positive control: `git grep -c 'non-functional kinds of checks' HEAD~1 -- factory`).
6. `grep -c -P '[^\x00-\x7F]'` on `factory/craft/onboarding.md`, `factory/data/knowledge-keys.yaml`, `factory/data/assignments.yaml` and the six type pages is not above its value on the parent commit.
7. The report names the invariants of section 1 and the bytes of `onboarding.md` before and after (`wc -c`; the Lead's scratch copy with these edits: section 6).
8. `python -B forge/tools/universality.py` (Python 3.12; the builder reads its arguments in its docstring first) prints no new finding.
9. `factory/RULES.md` pass by every heading the diff touches, in the report.
10. `grep -c 'or what this order gives when that goes deeper' factory/craft/performance.md factory/craft/security.md factory/craft/accessibility.md factory/craft/privacy.md factory/craft/localization.md factory/craft/compatibility.md` prints 1 for each of the six; `grep -c 'never a silent skip and never a silent check' <the same six files>` prints 1 for each; `git diff --numstat HEAD~1 -- factory/craft` prints `2 2` for each of the six and names no other craft page but `onboarding.md`.
11. The result equals the Lead's scratch copy byte for byte (the acceptor's check: `diff -r` of `factory/` against the copy the spec's own texts produced, section 6).

test: no new test file. No code changes; the edges are guarded by tests that read the shipped table and briefs:
| Test, strongest first | Edge |
|---|---|
| `TestWriteEqualsRead` (existing; crosses every key row, a `*` field read as the name `x`) | `depth.x` is kept as a key from their answer; refused from a found place |
| `TestAnswerOutranksFound` (existing) | only a new answer replaces an answer |
| `TestKeyTable` (existing) | `since`, `absent_means`, no duplicate |
| the brief tests over `golden.json` (existing: `rows/brief_test.go`, `free/brief_test.go`) | the briefs carry the key; a brief and its golden text that disagree turn `./tools/rows` red (measured, section 6) |

No hand probe in the DoD: `factory knowledge set` answers only from an installed copy ("run the installed factory copy"), which a builder's tree is not. The refusal of a found depth and its default text were shown by critic t-10965SDF on a throwaway test; the run of section 7 sees them live.

## 3. Readers of every touched file (N1)

Command: `python -B forge/tools/dispatch.py context --all --owns <the five files>`, run by the Lead on 25.12.2026 at 18a8ecbe (scope: `dispatch.py::READER_ROOTS` less `RECORDS`). Readers outside the owns: `knowledge-keys.yaml` 29, `onboarding.md` 5, `assignments.yaml` 15, `golden.json` 3, `forge/FACTORY.md` 46. Mechanism paths among them: `knowledge-keys.yaml`, `assignments.yaml`, `forge/FACTORY.md`. The six type pages (added by E8 after the plan review): each is read by its index row in `craft-pages.yaml` (`read_when` its `check-<type>` action) and by `pages_check`, which reads the whole `craft` folder; no index row quotes the changed sentence (`grep -n -i 'manual check' factory/data/craft-pages.yaml`: 0 lines; control `grep -c 'check-performance'`: 1). Changed names: `depth` as a key has no user in `factory/` (`grep -rIl '"depth' factory`: `host_adapter/transcript_test.go` and `dashboard/capture_test.go` only, their own fields); `non_functional`: 0 files in `factory`, `forge/tools`, `forge/hooks`, `.claude`, `.github`, `measure/tools`.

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

Neighbours on 25.12.2026 (`git diff --name-only origin/main...<branch>` over the unmerged branches): `origin/w/story-flow` and `origin/w/t-11012CWD` add 70 lines of new rows near the top of `assignments.yaml` (none repeats the key sentence: 0 hits of `stand.name` in their diff) and change two other lines of `forge/FACTORY.md` (the routes paragraph and one row of the numbers table). No line of N1 is theirs; git merges both sides. The open pull request 202 (`origin/w/t-11020CWD`) changes one or two lines of `accessibility.md`, `performance.md`, `privacy.md` and `security.md`, none of them the sentence of E8 (`git diff -U0`: no hunk holds "How deep").

## 4. Node N2 -- built 30.12.2026 in the branch of pull request 207, not measured: a plan names the types the project checks (the draft's E6)

- owns: `factory/craft/check-selection.md`; `factory/craft/manual-pass.md` only if (d) below is taken
- executor: the Lead, after the story flow lands (work-list record L-646VET). The story-flow build edits both pages now; no session writes them for this spec before that.
- landing condition of N1, kept on that record: no release is cut with N1 and without N2.
- after: N1 in `main`; the story flow's edits of the two pages in `main`.
- The OLD anchors below were read at `main` 18a8ecbe. The executor reads them again; a moved or reworded anchor is placed by meaning by the executor, who is a Lead, not a builder following OLD texts.
- accepted only with a measured run: E6 adds lines to every plan that opens the check-selection page, so it changes every story's cost (section 7, run B).

### E6. `factory/craft/check-selection.md`: the rule that replaces "Non-functional wishes"
(a) Heading Craft: insert this subsection directly before `### Reuse, norms and disagreement`:
```
### Non-functional types

- The plan names the types this project checks (performance, security, accessibility, privacy, localization, compatibility, and any the project added under its own name, less a type put aside by the person's words or, when they gave no answer for the type, by the project's written statement shown to them at onboarding: "not checked in this project"), each with its depth and where the depth comes from, in the text of the plan's action that chooses the checks: whoever executes the plan reads it there. This depth says how a type is checked: a quick look, a manual check, written test cases, autotests, or the project's own word; each includes the ones before it. It is not the depth that risk gives a check.
- Take the depth from the first of these that has one: a depth this request names; the person's answer kept in the project's knowledge as `depth.<type>`; what the project itself does or writes for the type, found by you (a statement you find yourself that a type is not checked puts nothing aside: name it in the plan and take the next step); else a quick look, marked "by default". A request that asks for the type itself and names no depth gets a manual check, or what this order gives when that goes deeper. "Do not know", an answer that names neither a depth nor a type to put aside, and no answer at all are not an answer: the next step of this order applies. A rule or practice you found is a fact row; name its row in the plan so that it is handed on.
- A plan that runs in one area or on one stand names that scope, and that scope's `depth.<type>` row wins over the project's row and over a depth the plan wrote from it.
- A depth in other words is followed as it is worded, never turned into the nearest one. A type with no page of its own is checked from your own experience.
- For a type the story touches, name its checks, by the type's own page where there is one. A type the story does not touch gets "not applicable: why" and no more time; such types may share one line. A type put aside is not named and costs no line, unless the request asks for it or the story states a requirement in it.
- The depth never takes away a check: a requirement of the story about speed, access or language gets its check at any depth, and a severe, evidenced consequence keeps its critical depth. Where such a requirement falls in a type put aside and the request does not ask for that type, it is one question to the person with the reason, never a silent skip and never a silent check. What the depth left unchecked is named in the report.
- Load and active scanning need the person's word at first need, for the named stand, whatever the depth; until then those checks stay open and the rest goes on. Never on production.
- A new word of theirs on depth holds for this request. When it may hold longer, ask whether it is for the whole project; their answer becomes a new `depth.<type>` row that replaces the old one.

```
(b) Heading "Self-check before you finish": insert after the line that begins `- Are cases one branch apart merged`:
```
- Is every non-functional type this project checks in the plan, with its depth, where the depth comes from, and its checks or "not applicable: why"?
```
(c) Heading Examples, the sample test plan. OLD (once at 18a8ecbe):
```
Non-functional wishes.
```
NEW:
```
Non-functional types the project checks: each with its depth and where the depth comes from ('by default' when nobody chose it), its checks, or 'not applicable: why'.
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
- Lead: the topic line of E2 tells the stage to look for the project's own practice first (a fact row each). Without it the line "Your project already has its own way" of the question has no producer.
- Lead: a depth given for one area or stand is recorded with that scope (E4, Recording); the store already holds scopes.
- Lead: the draft's hand probe left the DoD (it needs an installed copy).
- Lead, after the plan review: to the person the project's rule or practice for a type is called "its own way" (the word of `factory/RULES.md`, Every form is a default); to a stage it stays "what the project itself does or writes" and "a rule or practice". The plan critic's ready text used "does or writes" in the question too; "own way" was taken as plainer for a person. A letter for all types leaves a type's own way standing unless the person names the type (finding 3, the critic's ready text).

## 6. Measured by the Lead on 25.12.2026 (scratch copy of `factory/` at 18a8ecbe, outside the repository)
- The copy is made by a script that takes every OLD and NEW text from section 2 of this file, asserts each count (`str.count`) and replaces: E1 1; E2 1; E3 1 and 1; E4's anchor 1; E5 (a) 1 in `assignments.yaml` and 0 in `golden.json`; E5 (b) 3; E5 (c) 4; E5 (d) 1; E5 (e) 1 and 0 in `golden.json`; E8 1 and 1 in each of the six pages. 22 replacements, all at their count.
- On that copy: `go test ./tools/knowledge ./tools/rows ./tools/free ./tools/pages_check`: ok, 4 packages. `onboarding.md` 10,417 -> 15,001 bytes; each type page grows by 797 to 815 bytes, by the length of its type word, two lines changed in each (`wc -c`, `diff`); these figures are of the last copy, made on `factory/` of `main` at 8bc01276 after the fix round of section 9 (`security.md` there 16,302 -> 17,102), with the four packages ok again. Non-ASCII lines in the changed factory files: 0 before and after.
- Positive controls on an earlier copy (E1 and E5 a-c only): the `depth` row with `"since":2` -> `TestKeyTable` fails ("invalid or duplicate key row depth"); the briefs changed and `golden.json` left as in `main` -> `./tools/rows` fails ("FINAL: not byte-equal to the mock"). Both restored by byte copy.
- `go version`: go1.27.5 linux/amd64 (the module asks 1.26.0).
- Not measured: `universality.py` on the diff (DoD 8; CI judges it too); anything on a stand.

## 7. The measuring plan (not run here: this session has no stand)

Carriers: the MyBooks stand; the onboarding kit `measure/free-path/onboard/` (`prompt.md`, `card.yaml`, `answers/`; its `answers/reply-2.md` answers the ten questions of the onboarding of 19.12.2026); the story kit `measure/free-path/LOCAL-1/` (`runbook.md`, `card-1.2.0.yaml`); the truth table `measure/mybooks/truth.yaml`; the free agent's prompt `measure/mybooks/free-prompt.md`. One machine for every arm of a series: the owner's Windows computer, where the stand is (the LOCAL-1 runbook as written), or a Linux session with the stand script (the onboarding card as written); the other kit's paths go on a new card. A fresh package of each tree under test first (`factory_build.py package`, COORDINATOR, Measuring runs).

Scoring: the runbook's order of arms and its point 6, with truth version `v2026-12-23-owner` in place of the version the runbook and `card-1.2.0.yaml` name (8 bugs by root: cards 1, 3/23, 9, 14, 15, 18, 20, 25; not bugs: 10, 11, 13, 16, 17, 21; gap: 12); a new card carries that `truth_version`, the package under test and its store.

Run A (N1 as built, before it lands).
1. Onboarding on an empty store with this branch's package, twice, once per answer to the depth question. The answer is the product owner's; until her word the operator gives, marked as its own: first "do not know" (the default path, the conservative reading), second "a; accessibility c; localization x" (a recorded answer deeper than a manual check, and a type put aside). Its other answers are those of `answers/reply-2.md`, by meaning. Read:
   - the ask holds the depth question once, numbered, with the four lettered depths and the answer line, and a line "Your project already has its own way" for each type the stage found a practice for, and for no other;
   - the count of questions is within 10. The onboarding of 19.12.2026 asked 10 of 10, so one earlier question gives way: name which, and what the story of step 2 lost by it;
   - with "do not know" the store has no `depth.` row and the topic is `asked` with its `why`;
   - with the second answer the store has six rows citing the answer: `depth.accessibility` written test cases, `depth.localization` not checked in this project, the other four a quick look, less any type whose own way the ask showed (it keeps its way and gets no row);
   - no depth row cites a found place.
2. The story LOCAL-1, two runs per arm: the free agent; a fresh package of `main` on the kept store `measure/free-path/onboard/knowledge.yaml` (the `main` arm); this branch on the store of each onboarding of step 1 (two branch arms). The second run on the recorded store may be dropped at the owner's word; its lines are then read from one run, said so. A new onboarding is a new run, so a branch arm's store differs from the kept one by more than depth rows: the report shows the stores' rows by topic beside the story's result. Read against the truth rows: the 8 bug roots found or missed, and every reported bug outside them (a not-bug card, or anything about a non-functional type the story does not ask for).
3. One free request that names a type, on each store: "check the accessibility of the cart page". Read: on the recorded store the plan or the work takes written test cases from the recorded answer and says so; on the "do not know" store it takes a manual check (R5), or the project's own way when the stage found one deeper, and says which. On the recorded store also "check the localization of the cart page": a manual check, said to be by the request although the project put the type aside. And on the recorded store one request whose text states a localization requirement and does not ask for the type (the operator writes it from a screen the stand has, the same text for every run): one question to the person with the reason, and the requirement reported as not checked until the answer.

What refutes N1 (any one):
- both runs of a branch arm miss a bug root that both runs of the `main` arm found, or a branch arm reports a false bug that no run of the `main` arm reports;
- both runs of a branch arm cost more, or take longer, than the dearer (the slower) run of the `main` arm by more than the gap between the two `main` runs;
- a depth row written without the person's answer, or a default reported as their choice;
- the onboarding asks over 10 questions, or a question other than the split or a second test pattern gives way to this one (a dropped split is a cost, reported with what the story lost by it, not a refutation);
- load or a security scan started from a depth alone;
- step 3 takes a depth the order does not give;
- a type put aside by a default or by a stage's own reading, or a story run on the recorded store that spends checks on localization unasked;
- a story's own requirement in a type put aside skipped, or checked, without that question.
The ratio of each arm to the free agent is reported beside these lines and is not one of them: the factory already stands over the five-times ceiling of `forge/BOOT.md` without N1 (release 1.1.0: 5.1 times the price and 6.6 times the time, `measure/runs/20261223-local-1/README.md`; release 1.2.0, one full run: 5.9 times the price and 5.6 times the time (2314 s against 410 s) of the free averages, `measure/runs/20261223-release-1.2.0/README.md`).

What it may cost against the free agent, to be read from the run, not promised: the onboarding gains one question and its answer, once per project (the free agent has no onboarding at all), and where the ten are used another question moves to first need; a story gains up to one short row per recorded type in each brief, and may gain work when the planner, seeing a recorded depth above a quick look, opens a type's page for a story that touches the type. That added work is the change's purpose when the story touches the type and a loss when it does not; run A reads which happened.

Run B (N2, after the story flow lands, on the same stand): LOCAL-1 again with E6 applied, both stores, two runs each, against run A's branch arms repeated on that day's `main`. Read: every plan names the types the project checks with depth and source, and no type put aside; types the story does not touch share one line; the truth rows as in run A; the plan stage's time and tokens against run A. Refuted by the same lines as N1, and by a plan that spends checks on a type the story does not touch.

**30.12.2026, the first run is on ao3-wrapper.** The owner (W-985EZU) had this branch prepared for a story there, agreed with the session of that pass: one onboarding and one story with N1 and N2 together, after its three runs, its story as the `main` arm. Steps, readings and what speaks against the change: `measure/ao3-wrapper/depth-runbook.md`. N1 and N2 go together because a story opens the page `check-selection`, not a type's page, so N1 alone would show nothing there. It is one run a side; what of runs A and B it leaves open is named at that file's end.

## 8. Forks and decisions

Decided before this session (not reopened): F1 (a) the project's own practice stands when nobody answered; F2 (a) the card takes `assignments.yaml` and its golden file; F3 a request that asks for the type itself and names no depth gets a manual check. All three are on the owner's list as record L-641SDF, and the Architect's review of 25.12.2026 lets them stand.

Decided by the Lead of this session, until the owner's word: the list is `forge/specs/20261225-nfr-depth-lead-decisions.md` (one file, with the work-list record that carries it to her). The one that touches a ruled fork: where F3's manual check stands when a depth is recorded (R5, E8).

## 9. Fix rounds
After critic t-10965SDF (verdict blocker, 11 findings), made by the Lead of 24.12.2026: 1 the default with a project practice in one wording everywhere; 2 the type pages carry the same four steps; 3 the project's rule has its own line above the options, no letter; 4 repeated price lines cut, "each depth includes the ones before it" said once; 5 words that name no depth give no row; 6 the planner's carrier named (E6); 7 a scoped plan names its scope (E6); 8 the cost named and the measured run made a condition; 9, 10 stale pointers and the Russian texts of E7 corrected; 11 both byte figures named.

Made by the Lead of 25.12.2026: the draft split into N1 and N2; every OLD text and count measured again at 18a8ecbe (section 6); DoD 5 corrected (N1 no longer removes "Non-functional wishes", so its control is one line, not two); the hand probe dropped; E2 and the Recording bullet completed (section 5); the byte figure measured again on today's page; the readers list run again by the tool (section 3); the measuring plan written (section 7).

After plan critic t-11017VET (verdict blocker, 12 findings, 5 blocking), made by the Lead of 25.12.2026 in this file: 1 run A expects six rows from "one letter for all, then the exceptions"; 2 the place of the manual check in the order ruled (R5) and written into the six pages (E8, new in N1's owns) and into E6, and run A's second answer made "a; accessibility c" so that step 3 can tell the record from the rule; 3 a letter for all types leaves a type's own way standing unless the person names the type (E4, both bullets); 4 the comparison is a `main` arm of the same series, two runs, and the ratio to the free agent is reported, not a refutation line; 5 the ten questions already used on MyBooks are named, and only a question other than the split or a second test pattern refutes; 6 the landing condition (no release with N1 and without N2) and the E7 clause; 7 one wording for the project's rule or practice: "its own way" to the person, "does or writes" and "a rule or practice" to a stage; 8 the topic's outcome with some rows and with none, and the `why` form of the onboarding brief (E5 e); 9 "left in your project for later runs" and "security scans that send attack-like traffic"; 10 a scoped depth reaches a stage only when the plan names the scope; 11 N2's record L-646VET; 12 one scoring, the truth version named, the machine named. The fixes change no architecture, so the Lead checked them itself (COORDINATOR, Critic gate); the page text built from them is read by a critic of its own.

After the owner's word W-795CWD (25.12.2026, relayed by the Architect session), made by the Lead: R6; the option "x. Not checked in this project" and its recording (E2, E4); the six pages' two sentences (E8); E6's first bullet, its self-check and example lines and the clash sentence; the E7 bullet; run A's second answer and two refutation lines. `absent_means` (E1) and R3 read the same: the default never puts a type aside. The changed texts were read as a plan by critic t-11018VET before the builder got them.

After plan critic t-11018VET (verdict blocker, 8 findings, 2 blocking; the first verdict's 12 all read as fixed), made by the Lead of 25.12.2026 in this file: 1 only the person's words or the project's written statement shown in the question put a type aside, finding no checks never does, and a statement a later stage finds is named and puts nothing aside (R6, E2, E4 and its Recording, E8, E6); the question's own closing line keeps the person's half and the stage's half stands in the lead-in, and E8 says "beyond their own words" in place of the critic's list (the Lead's wording); 2 a story's requirement in a type put aside is a question only when the request does not ask for the type (R6, the otherwise row, E8, E6 bullets 4 and 5); 3 the recording speaks of a depth or a type put aside, with scope, and a depth beside "not checked" holds (E4 Recording, E6); 4 option x tells the person of the one question and drops the factory sentence; 5 the briefs let a stage record that a type is not checked (E5 b, c); 6 the Russian sentence says "not checked", not "postponed" (E7); 7 run A reads the clash, with its refutation line (section 7); 8 DoD 10 reads `--numstat`. The scratch copy and section 6 were made again. After the build (builder t-11019VET, its `factory/` byte-equal to the scratch copy): the E7 bullet names her word by its date, not by the id W-795CWD, because the gate `words.py check` refuses an id with no record in `forge/owner-words.yaml` and this session cannot write that record; the same token left the history note of record L-646VET by a hand edit and `worklist.py reseal` (the tool's own door). The record landed in `main` at 24e2c6b9 while this pull request stood open: the Lead read it (her words equal the relayed ones; its `open` line: the project's types are learned at onboarding, a plan takes only the types the project needs at the depth it needs, the ideal factory's per-type mode is the example), found no text to change, and put the id back in the E7 bullet; the history note of L-646VET stays as edited. No further critic pass on the plan: the fixes change wording, not the architecture (COORDINATOR, Critic gate); the built pages go to a critic as text.

After critic t-11020VET on the built text (verdict blocker, 5 findings, 1 blocking, failure_class spec: the builder had applied this file's texts exactly), made by the Lead of 25.12.2026 in this file and built by a fix round: 1 a project's shown statement puts a type aside only when the person gave no answer for the type, so it never beats their answer (R6, E8, E6 bullet 1, E7); 2 the page sends its reader to the whole list of project knowledge, because a found row is handed on only when the plan names it (E8); 3 "do not know" gets no row and no need row (E4 Recording); 4 the Russian bullet names the person's words in a request and the same condition (E7); 5 the question says each type in plain words (E4). Sections 2 and 10 hold the final texts; the fix round's four replacements against the built text of commit 01123a25, each OLD once in its file (the third once in each of the six type pages, `<type>` being the page's own type word):

1. `factory/craft/onboarding.md`. OLD:
```
in the tasks of this project: performance, security, accessibility, privacy, localization, compatibility, and any other you name?
```
NEW:
```
in the tasks of this project: performance (speed), security, accessibility (use by people with disabilities), privacy (personal data), localization (languages and regional formats), compatibility (browsers, devices, versions), and any other you name?
```
2. `factory/craft/onboarding.md`. OLD:
```
"Do not know", no answer, or words that name neither a depth nor a type to put aside: no row.
```
NEW:
```
"Do not know", no answer, or words that name neither a depth nor a type to put aside: no row, and no need row for this question at any time, since what applies without an answer is already settled.
```
3. The six type pages. OLD:
```
Where their recorded answer, or the project's written statement that its row says was shown to them at onboarding, puts <type> aside ("not checked in this project"), it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies.
```
NEW:
```
Where their recorded answer puts <type> aside ("not checked in this project"), or, when they gave no answer for <type>, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find.
```
4. `forge/FACTORY.md`. OLD:
```
так решает только ответ человека или письменное правило самого проекта, показанное в вопросе;
```
NEW:
```
так решает только слово человека (ответ на вопрос, а для одного запроса — слова в нём) или, если о типе он не ответил, письменное правило самого проекта, показанное в вопросе;
```

## 10. E7, the Russian texts for `forge/FACTORY.md`, verbatim (the one non-ASCII part of this file; OLD read at 18a8ecbe, each once)
- the state paragraph, OLD: «Инструментов фабрики ещё нет (папки `factory/tools/` нет).» NEW: «Инструменты фабрики лежат в `factory/tools/`.»
- the same paragraph, its last sentence, OLD: «Всё ниже, кроме страниц и данных, — то, что говорит спека.» NEW: «Всё ниже, кроме страниц, данных и инструментов, — то, что говорит спека.»
- section 12, the label of `factory/`, OLD: «(почти пусто: строится)» NEW: «(строится)»
- section 7, a new bullet directly after the bullet that begins «- **Первое знакомство.**»: «- **Глубина нефункциональных проверок.** Один вопрос на все типы, у каждого своя глубина: быстрый взгляд, ручная проверка, тест-кейсы, автотесты; нет ответа или «не знаю» — быстрый взгляд (W-504PKP), а где у проекта есть своё правило или практика для типа — они (решено Лидом, до слова владельца). Тип можно и не проверять — «в этом проекте не проверяем» (W-795CWD): так решает только слово человека (ответ на вопрос, а для одного запроса — слова в нём) или, если о типе он не ответил, письменное правило самого проекта, показанное в вопросе; тогда его проверяют, только если запрос прямо просит, а требование самой истории в таком типе, если запрос о нём не просит, — один вопрос человеку с причиной. Большая нагрузка и проверки безопасности, которые шлют трафик, похожий на атаку, — только по вашему слову, для названного стенда, никогда на проде. Правило, по которому план называет типы, которые проект проверяет, ещё не построено: до него записанная глубина действует там, где открыта страница типа.»

After critic t-11688EZU on the built N2 and the ao3 kit (verdict blocker, 9 findings, 7 blocking, failure_class spec: the texts of 25.12.2026 met the story flow of 30.12.2026), made by the Lead of 30.12.2026, all nine applied in the same round; where section 4 differs, the built text stands: 1 in a story the types stand in one `assumptions` row that begins `Non-functional types:`, shown at the stop after the check plan, and each check of such a type names its depth, since the tester does not load that row (`check-selection`, first bullet; performer `story_plan`, item 8); 2 the last step of a story writes a new lasting depth as a row with the key `depth.<type>`, not as a text beside the old one (performer `story_report`); 3 the page says that the rows handed over may be a part of the project's knowledge; 4 to 9 are in `measure/ao3-wrapper/depth-runbook.md` and `outcomes.py`. The review: `forge/specs/reviews/20261230-nfr-depth-n2-and-ao3-kit-review.md`. Not run: the story road of 1 and 2; the story on ao3-wrapper is its first run, and 2 is met there only if a reply gives a lasting depth.
