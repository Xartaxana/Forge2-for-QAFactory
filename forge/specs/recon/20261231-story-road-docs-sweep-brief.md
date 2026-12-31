# Brief: the sections of forge/FACTORY.md that tell of the story, written anew (L-768HIC, 31.12.2026)

Goal: the owner opens forge/FACTORY.md and reads how the story goes TODAY, with no sentence of the six old stages left, and with
every intent called an intent. Measure: a critic who rereads whole files finds no sentence about the story that the package
contradicts, and no place of the list left as it was.

Reader: the owner, not a programmer, addressed as «вы»; Russian; the document's voice as it is now (short declarative sentences, plain
words first, a name of a file or command after them, an owner's word cited by its id where the document does so today). Numbers stand
with the place where they are written. The document is rewritten, not patched: no "раньше было", no remark on what changed. No amount
of money or tokens. A diagram is Mermaid.

## Seams

- Part A (designer 1): section 3 with its subsection on the gates, section 4, section 9. Whole new text of each.
- Part B (designer 2): section 5 with "Три режима", section 6, section 10, section 11: whole new text. Then small edits, each as a pair
  "old text, verbatim" / "new text", for: the paragraph "Состояние" at the top, sections 1, 2, 13, 14 and, where a place needs one,
  12, 15, 16.
- Sections 7 and 8 belong to another session (L-370JGZ): not touched, nor quoted as if they were changed.
- Shared facts have one home. The steps, who does them and the table of what each gate asks: section 3. When and what the person is
  asked, and how an answer is given: section 4. What happens to a step that lacks something, the return from the check, the ceiling,
  a cut, the modes: section 5. Who writes which part of the record: section 6. Numbers: section 11. Elsewhere one clause and
  "(раздел N)". Section headings stay `## N. ...`; section 3 is `## 3. Маршрут истории: шесть шагов`.
- Words: «шаг» for a step of the story, «стадия» for a stage of the free request; «второй читатель плана», «тестировщик», «второй
  тестировщик», «критик», «автор отчёта», «остановка», «долг», «ведущий агент».

## Rulings on the forks (decided by the Lead, until the owner's word)

1. The paragraph "Что есть в пакете сегодня" at the head of section 3 leaves; the section itself says it.
2. An intent stays, and is called «замысел, не построено», when it does not lean on the six stages: direct entry with material that is
   ready, the state of delivery by address (L-368JGZ), the lease of a stand and its wait (section 10). An intent that only made sense on
   the old road leaves: fix rounds after a critic, a case returned to its author, three clarifying questions on one thing, the dead end on a
   second timeout of tests, reopening an early stage from the report, a waiver of a named debt, tools that record a run by themselves.
3. Two groups of testing at once: a row of section 11 and one sentence in section 3: «замысел, не построено: две группы одновременно, если у
   проекта есть второй стенд», carrier «ваше слово от 31.12.2026» (no id: its record is not on origin/main yet). Beside it, as
   an intent too, the checkers side by side with two stands (W-745IMT, L-619IMT). Never `stages.yaml` as a carrier.
4. `stages.yaml` and branch `w/story-flow`: section 2 may keep one sentence that the code of the earlier flow lies on that branch
   (W-748IMT); nothing else leans on it.
5. The owner's words that spoke of a stop or a critic the road does not have are not quoted as rules in force (W-459HOU to W-462HOU on
   returns from the report and on the report's critic, W-374 on lifting any stop, W-396JGZ on the report of the manual pass). What
   still holds is said as the package does it: what to automate is decided at the second stop (W-397JGZ); one bug a cause
   (W-406JGZ); by default nothing goes out, one question at the end, and your request can ask otherwise (W-400JGZ).
6. The nine provisions of forge/BOOT.md are the owner's: where the document cites a provision whose words the road contradicts, the
   sentence says what the package does and cites nothing.
7. Cards C3-x, C4-x, A-x as carriers of what is built are replaced by the file that holds it (`factory/data/free-stages.yaml`, ...); they
   may stay only beside an intent.

## Facts measured by the Lead (read again what you lean on)

- Steps, stops, asks, checkers, `returns` 2, ceilings: `factory/data/free-stages.yaml`.
- What each step is told to do: the rows of `factory/data/assignments.yaml` whose `stage` is a story step (json: one long line a row; Grep
  `"stage": "story_` and read around it).
- Sections of the record and the steps that may write each: `factory/data/record-schema.yaml`; keys that lift a stop:
  `factory/data/knowledge-keys.yaml`; the page for the person: `factory/docs/story.md`, `factory/docs/free-request.md`.
- One return of a step from its gate: `factory/docs/free-request.md`, What each gate checks; no named number in data.
- The text "This step has 30 minutes" goes to the sources, plan, second reading and report steps; testing and its two checkers get no limit
  (`factory/tools/rows/brief.go::STAGE_MINUTES`; W-1015CWD).
- The runs of the story are made on both projects: `measure/runs/20261229-story-thin-6/README.md`, `measure/runs/20261230-ao3-1/README.md`;
  the design document does not retell their results; section 13 may point to them.

## Readers of forge/FACTORY.md

forge/BOOT.md (links to sections 1 and 16), README.md (section 1), the key `product_design` of forge/project/project.json (whole file);
anchors used inside the file: `#1-что-это-такое`, `#16-что-проверить-до-начала-кода`. Section numbers and these two headings stay.
