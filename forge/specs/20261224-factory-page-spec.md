# The Factory page of the dashboard (L-609IMT)

Owner's words: W-761IMT; W-557AMX, W-558AMX (the old page is the sample); W-676LOQ («а дашборд показывал, сколько было возвратов ворот и по какой причине? Это должно быть во вкладке фабрики»); W-241 (the old "Factory health" view); W-751IMT and W-755IMT (counts, not long texts; the old metrics; the page in English). Old form: `C:/QAFactory/QAFactory/qa-factory/scripts/factory_dashboard.py`, functions `tab_factory`, `factory_health`, `card`, `donut` (take the look and the meaning, not the code). Drafted by the Lead 24.12.2026, revised the same day after `reviews/20261224-codex-factory-page-spec-review.md` (F1-F12 taken). Invariants: AR-27 and AR-28 (an unknown is never 0 and never passes).

project differs: only the factory's own record is read; a project's words appear inside problem texts and are shown as written.
harness: agent sizes come from the captured rows the Cost tab already has; where a harness gives none the card says "not measured".
free agent: it keeps no record; no page.

## What the page answers

Is the factory itself working well: what it sent back, why, what it let through unfinished, what it could not keep, where it stopped, which agents ran too long. It decides nothing, writes nothing, asks nothing. What the old page had and no request records today is left out, not shown as empty: the backlog of findings about the factory and deferred decisions (its own file), unsafe_completion, estimates, repair cost, manifest bookkeeping. The orchestrator's share stands on the Cost tab.

## Source

`journal.StageRows(s, id)` of every request of the journal (the reader `capture.go::windows` uses), rows of `stages.jsonl`:

| Kind shown | Rows | Text |
|---|---|---|
| returned | `gate_return` | each of `problems` |
| let through with a gap | `problems` of the LAST `gate` row of each stage and group; each `debt` whose `problem` stands in no `gate` row of its stage and group | each of `problems`; `problem` |
| not kept | `knowledge_not_written`, `save_note`, `knowledge_dropped` | `reason`, then `place` as `state.go::placeOf`; `what`: `reason`; `problem` |
| stopped | `stopped`, `dead_end` | `why` |
| started again | `stage_start` with `cut` true | the stage's name only |

Not counted twice (review F1, F2, F4):
- a `gate` row followed by `dead_end` or `stopped` of that stage before any later `stage_start` let nothing through: only the stop counts;
- a gate problem that a `knowledge_dropped` row holds counts as not kept only;
- an earlier `gate` row of a stage gated again after an answer counts no more (`state.go::judgedAgain` is the existing rule);
- a `stopped` whose last state row before it is `dead_end` is that same stop; a `save_note` with `what` `path` directly before a `stopped` row is part of the stop.

Stage (F5): the row's own; `knowledge_dropped` takes that of the gate row before it; a `stopped` with none, the last `stage_start`'s; the savers' rows show "after the stages".

One read (F8): `capture.go::windows` reads these rows already: `Span` keeps them and the line of a torn record, `factoryPage` reads them there. Rows out of time order are not unreadable here; a row with no time shows "unknown" and sorts last.

Left out knowingly (F12): `carried` (work went on without an answer: the Testing tab lists the open question), the planner's doubts and the craft gaps of `collect/` (material for the factory's makers), hand-outs per request.

The builder checks each row's fields against its writer in `tools/free` before use and names a difference in the report.

## The page

The same tabs as Testing (`All`, then a tab per request, newest first, the label by `nameRunes`), every request in it, the ones that set the project up too, named "project setup" (`onboard` true in the `start` row, F9). One function `factoryPage`, in a new file `tools/dashboard/factory.go`; it reuses `tab`, `card`, `tbl`, `cell`, `donut`, `say`, `short`, `part`. The placeholder and its field go.

1. Cards, one row of six as on Testing (`.p-testing .card` widened to `.p-factory`), colour by the old rule (green for none, amber for something, red where said):
   - "Returned for rework": the count of `gate_return` rows; under it "<n> of <m> hand-ins" (m = `gate` + `gate_return` rows). Amber.
   - "Let through with a gap": the count of problems. Red.
   - "Not kept": the count. Amber.
   - "Stopped": the count. Red.
   - "Started again": the count. Amber.
   - "Marathon agents": subagents with over 80 model requests (the old `MARATHON_TURNS`), counted by session file in the captured rows, only a file that holds a request of some stage (the person's own agents of the same chat are not the factory's: review t-10937IMT F1), through `partly` with the unmeasured lines of the tab; under it the longest, named by the stage that holds most of its requests: "<stage>, <n> requests, <price>" (`b.price`). Red. "not measured" only when no such file is there. On All a file counts whole, on a request's tab by that request's rows, so All may exceed the tabs (F6).
2. "Problems by kind": the ring of the old page, a part per kind with its count in the legend; not drawn when there is no problem.
3. Table "Why work was returned": Reason | Times | Requests (on All only) | Last. A reason is a returned problem with what is particular taken out: text in backticks (a backticked word of lower-case letters, digits and `_` stays: it is a field, F7), single or double quotes, `found:`/`answer:` values, paths and numbers each become "…", and everything from "; way out:" on is dropped. Equal reasons are one row, most frequent first, then the latest. The cell is cut by `cellRunes`, its title holds one full original text.
4. Table "Problems, line by line", newest first: When | Request (on All only) | Stage | What happened | Problem. The stage by the name the Cost tab shows. The problem cell is cut as above with the whole text in the title. Over 200 rows: the newest 200 and "%d more, not listed".

Nothing recorded: the cards show 0 in green, tables 3 and 4 one line "No problems recorded". No request in the journal: the words the Testing tab uses for an empty project. A request whose record is missing or unreadable: its tab says so in the words `windows` uses, and on All a line names it: its numbers are not 0 but unknown; the cards then say "for requests: n unknown" as Testing does.

Also in `data/dashboard.yaml`: `no_verdict` becomes "no verdict recorded", and the page's title "Factory dashboard" (it named two views of three).

## Edges

- `problems` null, [] or missing on `gate`: passed clean. `problems` a text, or an item that is no text: one problem, shown by `full`.
- A torn line of the file: rows before it count, and the request is named as not read whole.
- A text with HTML, a secret, 10,000 characters, right-to-left or no spaces: escaped, redacted, cut; the table never widens the page.
- The same problem returned in two attempts of one stage: two problems, one reason with Times 2.
- 0 requests, 1 request, 500 requests with 20 problems each: the page builds within the time of today's page plus three seconds (measured +1.7 to +2.9 s, half of it the redaction of 10,000 texts; `end_build_cap_s` is 60; review t-10937IMT F4).
- A record of version 1.0.0 (`stage_session` rows): its known kinds are read, nothing breaks.

## Proof

Table tests per kind, edge, card and rule of "Not counted twice"; `page_test.go` pins the placeholder and changes. a screenshot of All and of one request on a copy of a real run with returns (`C:/QAFactory/mybooks-runs/page2/live17`, `upd-1.2.0/work/upd` with a cut and a stop, `walk11-codex` with a debt and rows not kept, `roads1-launched` of version 1.0.0), looked at by the Lead beside the old page's Factory tab.
