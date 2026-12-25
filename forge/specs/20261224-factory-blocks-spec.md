# The Factory page: three blocks of one look (L-640IMT)

designer: t-10945IMT. Owner's words: W-772IMT (findings are what must be fixed; our ring is statistics), W-773IMT (one project; two old blocks and our third in one look), W-774IMT (needs are of the whole factory, never a ticket's question), W-775IMT (a fault of the factory itself goes to the findings), W-776IMT and W-777IMT (the person's words are not shown; a kind says WHAT is wrong, never who noticed), W-242, W-522PKP, W-688IMT. Sketch: `scratchpad/dash/Mock-factory-three.png`; its kind "the person's words" is void.

## 0. In short

- **Findings about the factory, to fix** (blue): rows of one new folder, `collect/findings`, written by one new command form, `factory collect finding`.
- **What the factory still needs from the project** (purple): open rows of `knowledge.yaml` with a mark, "not known yet". No new store, no new way to close one.
- **Quality of the work** (green): today's cards, ring and tables, moved.
- One template draws all three; one new brief part of about 145 words tells every stage what to do with a case no page foresaw and with a fault; the form of a need stands beside the other row forms.

`project differs:` environments, forms, accounts and their names are told by the project's own agent in a free sentence; code reads no wording. The kinds of a need have "other", so no project shape is refused. Paths are the factory's own (n/a -- package-internal).
`free agent:` it keeps no record of either, so it is not better here. On a free request the same part and command work; nothing is refused to an agent that records nothing.
harness: none named. The command is the same executable every stage already runs; with no executable the fault is said in the chat, never in the report (W-235).
variety: none -- no value of a project is read to decide anything. narrows: none.

Invariants touched (`factory/RULES.md`): Refusals and doors (`factory_findings` rows, W-242); Contracts (no phrase list; a required field has a command); Universality; One action, one way (one writer, one reader); Continuity (old files read; each new field has a reader). Each has a test line in section 8.

## 1. Findings: what is one, and its record

A finding is something of the factory that must be repaired. Its kind says what is wrong:

| Kind | Shown as | Colour | Means |
|---|---|---|---|
| `broken` | broken | red | a command of the factory fell or refused wrongly; a brief or a page contradicts itself or names what is not there |
| `poor_result` | poor result | orange | a document or an answer the factory handed over repeats itself, is wrong, unclear or out of form |
| `no_page` | no craft page | amber | no craft page covers an action, or covers it in part |
| `missing` | missing tool, file or access | blue | something the work needed was not there |
| any other word | other; the row shows the word itself | grey | a fault that fits none of the four: the agent names it in a word or two of its own |

Not a finding: a bug of the product, a slow stand, the agent's own slip, a hand-in rightly returned (`collect/return`: quality, block 3), a planner unsure of a route (`collect/doubt`: stays as it is, not shown), a remark of the person with no fault in it (thanks, a wish, a taste).

**Record.** One file a finding, `collect/findings/<stamp>-<n>.json`, through the existing `writeRow`: `{"kind", "text", "task", "factory_version", "at"}`. These are the `factory_findings` rows of RULES.md. The later collect skill (L-379JGZ) takes this folder; it holds every version.

**One writer, the command:** `factory collect finding --kind <kind> --file <file> [--task <id>]`.
- `--file` as for `ask`, `said` and `words`: text with quotes or other alphabets breaks on some command lines.
- The kind is never refused for its word: a fault that fits none of the four is kept under the agent's own word (the owner, 24.12.2026: asked whether such a fault would be lost); one line, through `clean`, at most 40 characters, the rest cut. A known kind is matched after trimming and lower case. No kind given: `other`, so `--kind` is optional in the usage line (W-778IMT). An empty or oversized file is refused by the existing `readInput`. The text goes through the existing `clean`: a secret and a mail address are masked; one line says so.
- `--task` is optional (a fault met outside a request). It is checked for form only (`journal.ValidTicket`); a request nobody knows does not lose the finding.
- It touches no request, no stage and no gate, so a wrong call costs only itself. It works after a stop and at a dead end.
- It does not build the page; the finding shows at the next build.

**No second writer.** The `gap` and `note` of `path` are not turned into findings: 43 real save.json files hold one gap in 137 steps, and a tool missed by a stage that is not the last has no field to reach `path`. Every stage records what it met. `path` stays as it is, but its unfamiliar `gap` word is kept from now on (section 3a).

**Why not a list in save.json (the brief's first candidate).** The factory breaks most often in requests that never reach the last stage, and then the list is lost. It also needs a field, a gate rule and a carry rule for each of five record files, and a malformed row would return the agent's work. The command needs none of this, and a stage that is not the last has nothing to pass on.

**A person's remark (W-777IMT)** is heard by the leading chat alone, so only its text (`command_text` of `craft-pages.yaml`) and START.md speak of it. When the remark names a fault, the chat runs the same command in its own short English line, under the kind of the fault. A stage is told nothing of remarks: planner, executor and final read the same request text and would record it each. `factory collect words` stays and keeps the words verbatim; the page neither reads nor counts that folder.

**No repeats, no noise.** A stage looks into `collect/findings` first and writes nothing a file there already says. `poor_result` stands in the chat's text only: judging what another stage handed over is a checker's normal work. What another stage did badly is no fault of the factory.

## 2. How a finding leaves the page

`Version` is `factory source <sha256 of the package's source>` (`cmd/factory/version.go`, `forge/tools/factory_build.py`): it says same or different, never older or newer. So the rule is by equality:

- Rows whose `factory_version` is that of the running executable are open: they make the ring, the count and the table.
- All others stand under the table in one closed native fold: "7 met on other versions of the factory: may be fixed since", the same table inside. No such row, no fold.
- With no row of this version and a fold that is not empty, the block and its panel say "None met on this version; 7 on other versions, below", never that nothing is recorded: the digest changes at every build.
- A fault met again after an update is a new file with the new version, so it is open again by itself. After a return to an older version its findings open again.

**Same fault, many times.** Rows of one kind whose text is the same after white space is folded are one row, inside one version. Nothing else is joined: two agents word one fault differently, and joining those would be a guess, so such rows stand apart. The Request cell then reads "LOCAL-47 and 2 more", all of them in the hover; Id and Created are those of the newest.

## 3. Needs: open rows of the knowledge store

A need is something every later request of the project will miss: an environment or an access, a fact of the project, the form of a document. A question of this request alone never becomes one.

**Record.** A fact row of `knowledge.yaml` with three more optional fields: `need` (`environment`, `knowledge`, `documents` or `other`), `until` (what is done until it is known), `at` (set by the store). An agent writes `{"need", "text", "until", "scope"}` in the list where its knowledge rows go already.
- `source` is not asked for: nobody has answered and no file shows it. The saver sets `request <id>` over anything the agent wrote there, as the onboarding marker does; so the row is never locked as an answer. `Add` accepts that source only for a row with `need`.
- The gate asks for `text` and an unmixed form (a row that is also a key or a stale row), nothing else: no agent is run again for a cell of a table. The page says "not recorded" for a missing `until`. An unfamiliar kind is "other" in the ring and itself in the row. A stand or an area the store does not know: section 3a.
- `at` is written on need rows only: the store refuses unknown fields (`local.DecodeJSON`), so an older executable reads the store as before until the first need row stands. With one, an older executable says the store cannot be read and works without it: a return to an older version, accepted. That refusal advises moving knowledge.yaml aside, which would drop all project knowledge: the release note says not to move it and to go back to the newer version.

**How it moves.** By the roads that exist: a stage that is not the last writes it in its list and it is a candidate (`owners`), the last stage carries it over once; the work, answer and onboarding routes have their one list. It is ended by a `stale` row whose source is their answer or the place that shows it, and what is true is a row of its own. The text of a live need cannot be written twice (`factReason`).

**How a brief shows it.** `rowText` is the one printer of a row, so index, copy, slot and CLI all read: `(not known yet) <text> Until then: <until>`, the mark before the scope. An unknown cannot be taken for a fact, and the mark stands before the index's cut. Who gets it does not change: the planner sees it in the index and names it only when the request needs it; the others get the named ones. So the person is reminded only by a request that needs the answer.

**Sources.**
- Any question that holds the work up and that later requests will miss too (a stand, an access, a fact, a document's form) is written as a need when it is asked, since the stage may get no further turn when the person goes on without answering. The answer turn takes the row out of the file and writes what is true: nothing was stored yet, so there is no id to end.
- Onboarding: the same for its one ask, and a topic `unavailable`. The catch-all question and the permission asks are no needs. `until` begins "asked on <date>, not answered". `not_applicable` with "first need" is not a need: nobody missed it yet.
- Met in the middle of the work: any stage, in its list.
- Accepted as lost until the next request meets it: the need of a stopped request, and a question of the closing list the person closed unanswered (no brief goes out again).

**Never twice.** What is a need row is not also an entry of `questions_open`, so Testing does not show it. The last stage names it once in its final message. When the verdict or a check of this very request hangs on the answer, it is this request's question, on Testing, and is asked.

**Border with "missing" of block 1.** What only the person or the project can give, and later requests need: a need. Anything else that was not there: a finding.

**Compared with** a file of its own (`needs.json`): it wants its own writer, reader, brief slot and way to close, about twice the code. Key rows `needs.<name>`: less code, but no "until then", no date, and the kind hidden in a name. A text beginning "not known": code would have to read wording, which RULES forbids.

## 3a. No word is lost for being unfamiliar (W-779IMT)

factory/RULES.md, "Every choice has an otherwise" (W-779IMT to W-781IMT). The present code loses or returns work at these places; all are opened here (every choice of the shipped program was listed on 24.12.2026, recon t-10950IMT):

- a path step's unfamiliar `gap` word (`save.go::saveSteps`, `collect.go::ValidGap`): kept as written, `clean` and 40 characters, no `save_note`;
- a knowledge row whose stand or area the store does not know (`knowledge.go::knownScope` at `Add`, any row, a need or not): stored with scope `project`, its text beginning with the place as written (`area basket: ...`); a key row of such a scope the same way, as text. The plan's own `scope` check (`ScopeKnown`) stays: it selects rows, it loses none;
- a target's unfamiliar `weight`: read as ordinary, the word shown in the brief as written; "at least one is main" stays;
- an onboarding topic's unfamiliar `outcome`: asks only for `why`.
- the person's answer at a stopped step (`part_dead_end`: "Answer with one word: retry or stop"): their own words ("leave the mobile part out and go on") have no road today. `resume --choice retry` takes an optional `--file <words file>`: the words, redacted as every reply is, stand on the `resumed` row and in the brief of the step that is run again, under "What the person said when the step stopped"; the text ends "Answer retry or stop, or say in your own words what to do differently". The agent's line names the file form. `stop` takes no file.
- the texts an agent reads: 92 places where a page, a brief or a data row names a few cases were listed on 24.12.2026 (recon t-10951IMT); most say what else to do, about ten say nothing (evidence of a manual pass by kind, the disposition of a check, the outcome of a fix that is partly there, what is left with the person). One paragraph in every brief answers them all, those of pages not written yet included: "What no page foresaw" (section 6). No page is edited for it.

Stay closed, with the reason: `route` and the modes (switches: the word chooses which stages run), but the plan's brief names the position for the rest: "A request none of the three describes is `work_checked`; `route_why` says what it is."; the delivery verdict's four words (the factory's one conclusion; the project's own word stands in `why`, and an unfamiliar word is stored after the one return, as today); the names of commands, flags and fields.

otherwise: kinds of a finding, kinds of a need, gap words, weights, outcomes, stands and areas -> kept and shown as written, treated as the general case.

## 3b. After the code review of the stores (t-10960IMT); where it differs from 3, 3a and 6, this stands

- **Scope, one road for every row** (F3, F4): a scope with no form (`mobile app`) or not known to the store is kept at `project`, the place in front of the text, a need or not; `request` is refused for every row, a need too (it is this request's question); an empty scope is `project` for a need and asked for once for any other row. `project`, `stand:` and `area:` are read trimmed and in any letter case, the name as written (N2). Once its place is known, a row kept at `project` for it and written again stands at the place, a key as the key, and the copy at `project` ends (N1, S4): a key's copy under any value, a need with the day it was first met (K1, K2); so too when it is written again before the place is known (F1). A secret pattern is taken at scope `project` only, at a known stand too, and the refusal says so.
- **The caller is told** (F6): `knowledge add` and `set` print "kept at project: <place> is not known"; `Set` says a key that became text is no key, so the end print names it as it does today.
- **A fact from a page outside the folder** (wiki, tracker, a shared document): the source `page:<its address or name>`, the third form beside `found:` and `answer:`. Kept as written, redacted like every source; it is a place the agent read, never the person's answer, so it locks nothing and sets no key that needs their answer. A path into the factory's records is refused, an address that only looks like one is not (N4). The row forms of the briefs and `onboarding.md` name it. A project whose rules live in a wiki lost each such fact until now, or had it cited to a wrong file.
- **`until` with no `need`** is a need of kind `other` when the row has no source; with one it is a known fact, and the words stand at the end of its text, "Until then: ..." (N8), measured with it at the gate (S2); `until` over the size is returned at the gate as `text` is (F7).
- **Words the factory knows** are compared after trimming and in lower case: gap `None`, weight `Main` (F7). A test's `result` that is neither passed nor failed counts as not run.
- **Their own words at a stopped step**: the last `retry` that has words gives them (F7). `command_text`, after "if it names none or two": "and the line names no command for words of their own" (F1). `part_retry_words` ends: "Where they differ from the request, they decide. Later stages do not see them: put what they change into the plan." (F9)
- **`--task`** of a finding is cleaned as its text is (F2). A byte order mark is taken off once, in `local.ReadText` (F8).
- **Texts** (F9): the finding's file is `.light-factory/free/%(task_id)s/evidence/<name>.md` in a brief; the chat's own files (a finding, their words at a stop) are `.light-factory/reply.md`, the one place it writes already; `part_need` stands below the three routes of `free_plan`; what `factory` is stands once a brief.

## 4. The page

On top "The factory at a glance": three small panels with a ring each. Then three blocks, each a title with its count, an optional line, cards, tables.

| | Block 1, blue `a0` | Block 2, purple `a4` | Block 3, green `a1` |
|---|---|---|---|
| Title | Findings about the factory: 6 to fix | What the factory still needs from the project: 4 open | Quality of the work: 10 recorded |
| Ring centre | 6 / to fix | 4 / open | 10 / recorded |
| Columns | Id, What, Kind, Request, Created, Age | Id, What, Kind, Until then, Since, Age | today's cards, "Why work was returned", "Line by line" |
| Line under the title | none | To give one, tell the agent in any request. | Statistics of normal work: nothing here has to be fixed by itself. |
| Empty | Nothing to fix is recorded (with older ones: section 2). | Nothing is missing. | No problems recorded (today's word) |

- Id of a finding: `F-<n>`, n its place among all files of the folder, all versions, by the stamp and the number in the file's name (the number as a number; a torn file has its place too), so it does not move between builds; the hover is the file's name. Id of a need: its `KN-<n>`, the name an agent ends it by.
- Newest first; tables end at `linesShown` through `rest`. What is cut at `cellRunes`; the hover holds at most 2000 characters. Request shows the ticket, the request id in the hover; none: "outside a request". Age is whole weeks at the time of the build, "3 wk"; a time that cannot be read is "unknown" in both cells and sorts last. The kind is a word in its colour.
- **The two numbers of block 3.** The card: "3", "Hand-ins returned for rework", under it "all hand-ins: 21, reasons: 7". The ring and the table: "reason for a return 7" (label `kind_returned`). One hand-in can come back for several reasons, and the words now say so.
- "Let through with something missing" is the archive card's label; it is used, not changed again.

**One function.** `tab` loses `Ring` and gets `Blocks []block`; `block` is `{Class, Title, Ring, Empty, Notes, Cards, Tables}`. One builder method makes a block from a title key, a class, a count, a ring, cards and tables; three callers fill it. The template has one loop for the glance and one for the blocks. `cards`, `parts`, `donut`, `fold` and `.wcards.mini` are used as they are; `donut` gets a second, small line under its centre. The kinds of all three rings are data of one shape (key, colour) and one ring function, today's `kindRing` made general. New css: about four rules (the coloured left border and tint of a block by its `--c`, equal panels, the coloured word).

**A request's tab.** The same three blocks. Findings: those of this request, open and folded by the same rule. Quality: as today. No block of needs and no third panel: they are the project's.

**What cannot be read.**
- One torn, linked, oversized or unreadable finding file: named with its cause in one line of block 1 ("1 file cannot be read: <name>: <cause>"); the others are shown. A row of an unfamiliar kind is no such file: it is shown as "other" with its own word.
- `collect/findings` itself unreadable, or a knowledge store that cannot be read: the block says "cannot be read: <cause>" and its panel says "unknown". Never "nothing".
- No readable journal: today the whole view gives way to a note. Now that note stands in block 3 alone; blocks 1 and 2 are shown, Request with the request id where no ticket can be looked up.

## 5. The archive

Quality follows the archive: it is built from the capture after the cut. Findings and needs do not: they are still to be fixed or given. Blocks 1 and 2 read the two stores, never the capture; only the ticket's name of a request is looked up in the whole capture, which the archive card keeps at hand. When something is archived, both blocks say "Archived requests are counted here." An archived request has no tab, so its findings stand on All.

## 6. Exact texts

**A new row `part_factory` in `assignments.yaml`** (stage null), added by code to every brief of every stage and mode in `runner.brief`, before `part_ask`:

> ## What no page foresaw
>
> Where a page or this brief names a few cases and what you met is none of them: write it in the same place in your own words, say what you did with it, and go on by your judgment. Nothing is left out or bent into the nearest case because it has no name.
>
> ## A fault of the factory itself
>
> A command, brief or page of the factory that is broken or contradicts itself, an action no craft page covers, a tool or file the factory should have given: go on, and record it once, unless a file of `.light-factory/collect/findings/` already says it. Write one English sentence with no product data and no names in a file of your evidence folder, then run (`factory` is the program under `.light-factory/factory/bin/`, in the folder of this system) factory collect finding --kind <broken, no_page, missing, or a word of your own> --task %(task_id)s --file <file>. Not such a fault: a product's bug, your own slip, work rightly returned, what another stage did badly.

**The need form**, beside the other row forms of `free_execute`, `free_final`, `free_onboard` and of the `answer` line of `free_plan` (there: "in `knowledge` of plan.json" as the builder finds the list to be named; if that route has no list, the row is left out of it and the loss is accepted):

> What only the person or the project can give and later requests will miss too (a stand, an access, a fact of the project, the form of a document): a row {"need": "<environment, knowledge, documents, or a word of your own>", "text": "<what is not known>", "until": "<what is done until then>", "scope": "<as any row>"}; none when a row already says it. It is no entry of `questions_open`, unless this request's verdict or a check rests on it: then ask it as a question. A question you ask that later requests will miss too gets its row at once; take the row out when the answer comes and write what is true. A row that begins `(not known yet)` is no fact: work as its "until then" says, ask for it only when this request cannot be done well without it, saying it was asked before if it was, and end it with a stale row once it is known.

**`free_plan`, in `part_knowledge_field`**, after "leave out what this request does not touch": "; a row that begins (not known yet) only when this request cannot be done well without it".

**`free_final`**: "Name each need row you keep once in your final message."

**`onboarding.md`, Craft**, after the bullet on `not_applicable` and `unavailable`: "- A topic that is `unavailable`, and each question you ask about a stand, an access, a fact or a document's form, is also a need row (its form is in your brief), written at once, its `until` beginning \"asked on <date>, not answered\" when you asked; take it out of onboard.json when the answer comes. A row that begins `(not known yet)` does not make its topic `done`: look again, ask it again in your one ask. A topic left to first need is no need row."

**`command_text` of `craft-pages.yaml`**, one sentence at the step on the end of a request, valid for any message of the person: "When a remark of the person names a fault of the factory (a command that fails, a report that repeats itself or is not in the form they asked for), record it too, in one English sentence of your own: `factory collect finding --kind <broken, poor_result, no_page, missing, or a word of your own> --file <file>`, with `--task <id>` when it was met in a request." The release note says the command file is registered again.

**`START.md`**, after the sentence on `factory collect words`: "A fault of the factory itself: `factory collect finding [--kind <word>] [--task <id>] --file <file>`, one English sentence." The changed bytes of START.md follow its usual release walk.

**`RULES.md`, Refusals and doors**: "is written verbatim as a `factory_findings` row `kind: person_words`" becomes "is kept verbatim by `factory collect words`, and a fault it names is a `factory_findings` row of its own under the kind of the fault (W-776IMT, W-777IMT)"; at the first `factory_findings` of that section add "(a file of `collect/findings`)".

Cost: about 145 words more in each brief; the need form (about 170) only where knowledge rows are written.

## 7. The card

One builder, after the archive (w/dash-archive) is merged. The order inside: store and command, texts, page.

owns, with an estimate of code lines (no tests):

| File | Change | Lines |
|---|---|---|
| `factory/tools/collect/collect.go` | the form of the command, `Finding` (writer), `Findings` (the one reader: rows by time, the files that did not read) | +75 |
| `factory/tools/free/save.go` | the gap word kept; `need`, `until` in `fact`, `factOf`, `factReason`, `writeFact` | +20 |
| `factory/tools/free/gates.go`, `onboard.go` | the need form in `rowFormProblems`, no source for it in `rowWhereProblems`; weight and outcome opened | +10 |
| `factory/tools/free/run.go` | `part_factory` in `brief` | +6 |
| `factory/tools/knowledge/knowledge.go` | three fields, `Add`'s source rule and time, the unknown stand or area (3a), `rowText`, `viewed`, `Needs` (live need rows) | +50 |
| `factory/tools/dashboard/factory.go` | three callers, the general ring, ages, joining, the fold | +150, -45 |
| `factory/tools/dashboard/page.go` | `block`, the build time in `builder`, template, css | +35, -8 |
| `factory/data/assignments.yaml`, `factory/data/dashboard.yaml`, `factory/data/craft-pages.yaml`, `factory/craft/onboarding.md`, `factory/START.md`, `factory/RULES.md` | section 6; about 28 labels | data |

Together about 350 lines more, 50 fewer (estimate; count with the diff's own numbers in the hand-back). Test files beside each are in owns too, and the golden brief of `factory/tools/rows/testdata/briefs/`.

**Seams.**
- Archive: `Build` hands the Factory view the cut capture for block 3 and the map from request id to ticket of the whole one. Its rule "No readable journal is asked of the whole capture" stays, for block 3 only.
- Trends (20261224-dashboard-trends-spec.md, sections 1 and 3) says its block stands on All between cards and tables, "above the ring". The cards are now inside block 3 and the ring in the glance; both Factory trends are quality, so they stand inside block 3 between its cards and its tables. `block` therefore draws cards, then a free slot, then tables: the trends card fills the slot, this card leaves it out. The line of the trends spec is changed by its own card.
- Whichever of this card and the trends is built second rebases on the first; both write `page.go`, `factory.go` and `dashboard.yaml`.

**Readers of what changes.**

| Touched | Who else reads it | |
|---|---|---|
| `collect/findings` | the page; later L-379JGZ | new |
| `collect/words`, `paths`, `return`, `doubt` | none in `factory/` but tests; later L-379JGZ | unchanged |
| `collect.Usage`, `CheckArgs`, `readInput` | `cmd/factory/main.go`, `verbs_test.go` (verbs only) | `CheckArgs` accepts the new form; `readInput` names what it read, not "words" |
| `craft-pages.yaml::command_text` | `host_adapter` (the command file), `pages_check`, `install` | one sentence |
| `knowledge_not_written` rows | `dashboard/factory.go::kept` | fewer of them (3a) |
| save.json `path` | `gates.go::pathProblems`, `save.go::saveSteps` | the gate unchanged; the gap word kept |
| `brief.go::knowledge` | hands every row of a listed scope, needs included; shows the planner scoped rows as a count | unchanged: a need of a named stand reaches the planner when the plan names that stand |
| save.json, work.json, plan.json, onboard.json, ```learned rows | `gates.go::knowledgeRowProblems`, `save.go::factOf`; `testing.go` reads other keys | first two change |
| `knowledge.Entry`, `rowText` | `Context`, `Index`, `Rows`, `Selected`, `Line`, `Ending`, `Texts`, `cli.go::listAll`; through them `brief.go`, `record.go`, `run.go`, `state.go`, `onboard.go` | the mark reaches all of them by `rowText`; ids, counts and `RowLine` unchanged |
| `knowledge.yaml` | an agent with no executable reads it raw (START.md) | the `need` field says it itself |
| `tab.Ring`, `kindRing` | `page.go` template, `factory.go` | changes here |
| `assignments.yaml` | `rows/assignments.go`, `brief.go`, `run.go`, `ask.go`; tests of rows and briefs | a new row |
| `dashboard.yaml` | `page.go::loadConfig`, `Scales` (free's gate) | labels only |
| START.md, onboarding.md | `host_adapter/adapter.go`, `install`, `pages_check`, `verbs_test.go`, `forge/tools/install_smoke.py`, `forge/tests` | text only; the builder runs their narrow tests |

## 8. Edges and tests

| Edge | Decided |
|---|---|
| no record at all | three calm lines, three blocks, no ring |
| an old project | no folder: nothing to fix; no need rows: nothing is missing; old gaps are not taken in afterwards (another version, and their notes were never kept) |
| a torn or unreadable file | section 4: named, the rest shown |
| the same fault in many requests | one row when the text is the same, else apart |
| a need answered later | the stale row ends it, it is gone at the next build |
| a request in the archive | section 5 |
| a secret or a mail address | findings: `clean` at the write; needs: a secret is refused by the store as today, and the page shows both through `full` (redacted again). A mail address in a need stays: an address can be the fact itself |
| a second onboarding | sees need rows of every scope; section 6 says a need does not cover its topic; no second row of the same text |
| a stopped request | its findings stand (the command wrote them), its needs do not |

test: lines, strongest first:
1. `collect`: `finding` with no file or an empty file writes nothing and names the way; an unfamiliar kind is kept as written; a good one holds kind, text, task, version, time; a secret and a mail address are masked.
2. `knowledge`: a need row is printed with the mark by `Index`, `Rows` and `Selected`; a source `request <id>` is refused on a row with no `need`; a stale row ends it; a store with no need row has the bytes it had before (no `at`).
3. `free`: a need in work.json is no row until save.json carries it; one without `until` is stored at once; a need in onboard.json is stored with its source set; a mixed row is refused; a fact and a need of an unknown stand and of an unknown area are both stored as `project` with the place in the text.
4. `free`: a path step with an unfamiliar gap word keeps it in collect/paths; an unfamiliar weight passes the plan gate, an unfamiliar outcome with a `why` the onboarding gate.
5. `dashboard`: rows of another version stand in the fold and in no count, and with no other rows the block says none was met on this version; the same text in two requests is one row; the same text of two kinds is two.
6. `dashboard`: an archived request takes its cases out of block 3 and leaves its finding and need, with its ticket.
7. `dashboard`: one torn file of three: two rows and its name; an unreadable store never says "Nothing is missing"; no journal: blocks 1 and 2 stand.
8. `dashboard`: every tab has three blocks; a request's tab holds only its own findings and no need; two reasons of one return read 1 hand-in and 2 reasons.
9. `free`: `part_factory` stands in the brief of each stage, live and not live.

By a look: a picture of the All tab and a request's tab of a made project beside the sketch, and one with nothing recorded. The two real projects of 23 and 24.12.2026 are built once from a copy; nothing of them is quoted.

DoD: the tests above; `go vet` and the narrow test targets of the five packages; the walk through the headings of RULES.md named in section 0; the pictures; the line counts.

## 9. Forks (decided by the Lead 24.12.2026: F1 (a), F2 (a); the owner was told F1 in chat)

F1. **When a finding leaves the page.** (a) By the version, as in section 2; the older ones stay one click away. (b) It stays until somebody marks it fixed: a new command and a person who does it in each project. (c) Older ones vanish. Recommended (a): no one has to do anything. Its price: an update that did not fix a fault also folds it, until it is met again.

F2. **Is the person asked about a need when a request closes?** (a) No: it is told once in the final message and stands on the page. (b) Yes, in the closing list: more answers, but each request then asks for the project's things too, and Testing shows it as well, against W-774IMT. Recommended (a).

## 10. Small choices closed here

- `need` rows use the store's own ids, not the sketch's `D-<n>`: one id to end it by.
- No column "Times": the Request cell says how many.
- The kinds of a finding and of a need are open alike: the known ones have a colour, any other word is "other" in the ring and itself in the row.
- The word "poor result" is the Lead's proposal, kept.
- No warning for an old need, no owner of a finding, no "next actions" panel and no ages chart of the old page: the age column says it.
- An error the code itself meets (a `save_note`, a debt) stays quality: an agent that sees it as a fault records it.

## 11. Trail

Reviewed by t-10947IMT (blocker, F1 to F14); all fourteen are taken in by the Lead, 24.12.2026.

Read whole: factory.go, page.go, testing.go, collect.go, knowledge.go, keys.go, cli.go, save.go, onboard.go, gates.go, state.go, run.go, brief.go, ask.go, version.go, assignments.yaml, dashboard.yaml, onboarding.md, START.md, RULES.md, the two dashboard specs, three pictures; of one real project (walk14-codex) save.json, onboard.json, the collect files, a part of knowledge.yaml.
Measured there: `factory_version` is "factory source " and 64 hex digits; the one gap of save.json holds a note and the path file does not. `DecodeJSON` refuses unknown fields (`local/json.go`). Readers by Grep over `factory/**/*.go` for the exported functions of `knowledge` and for the data files' names, and over `forge/**/*.py` for the same names.
Not read: the branch w/dash-archive (the seams follow its spec), the frame spec's section 1, the texts of W-242, W-238, W-522PKP and W-574LOQ beyond the brief, the old factory's node K8.
Contradictions of the brief met: "while the installed factory is the version it was met on or no newer" cannot be told from a digest (F1, section 2); the sketch's F-3 is by section 3 a need when only the person can install it.
