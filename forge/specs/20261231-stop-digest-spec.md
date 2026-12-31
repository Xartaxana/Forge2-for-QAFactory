# The stops of the story: a digest for the person, the full list by a link (L-761CWD)

Words: W-1007CWD, W-1010CWD. State: built (pull request 466); version 2 of 31.12.2026, after the plan review
`forge/specs/reviews/20261231-stop-digest-plan-review.md` (blocker; F1 to F11 all taken, fixes applied by Lead).
estimate: 12 lines of Go.

## What is wrong, measured
On the second project (`ao3-story-1`, 31.12.2026) the story printed 93,003 characters to the person. The four stop
questions of its record hold 30,912, 14,776, 28,832 and 8,875 characters (`text` of `questions/9.json`, `10.json`,
`12.json`, `13.json`): two stops and the repeat of each. The questions were in the person's language, the rows in
English. The texts order the agent to show all of it.

## What the person gets
About one screen in their language, then the path of the whole list, then how to answer. The whole list is a file in
the order of today's print. `go_on` holds for the whole list, and the digest says so.

## 1. The list as a file (`factory/tools/free/stop.go`)
A short function writes `questions/<n>.txt` from the question's own `text`: the same bytes without the lines that begin
`For the agent only:`. It is called in `writeStop` after the question, for first stops and repeats alike, and in
`openStop` where the step's last stop is still open, so that a cut between the two writes is healed by the next `next`.
"Exists already" is no error. The question's `text` and `shown` stay as they are. `liftStop`'s print names the `.txt`.

## 2. The texts of the stop (`factory/data/assignments.yaml`)
In each row the paragraph `For the agent only: if this print reached you cut ...` is replaced by ONE line, below. The
last paragraph keeps its commands; "after they were shown this print" becomes "after they were shown the digest of this
print", "Show it, end your turn" becomes "Show the digest, end your turn".

`story_sources`:
> For the agent only: do not paste this text to the person. Read it whole (when the print was cut: the field `text` of `%(task)s/questions/<n>.json`), then write them a digest of it in their language. Aim at one screen; nothing named EVERY below is left out or folded into a count, so shorten the groups first. In this order: what they are asked, in one sentence; what the story is about, in two or three; the sources read, EVERY source not reached or read in part, and EVERY thing left out, in a few words with its reason; the requirements in groups, each with its count and the numbers of its rows; EVERY assumption; EVERY requirement whose own words say that no source states it, that sources differ or that an answer is awaited; what stands under "Still open", in plain words; the path of the full list, `%(task)s/questions/<n>.txt`, as a link where your harness makes one; that go_on agrees to the full list and not to the digest alone; both ways to answer, each with what it leads to and costs as this text says. When they cannot open the file or ask for the list, show it in the chat.

`story_plan_check`: the same frame; its middle is:
> the requirements this list holds, in groups with their numbers; the checks in groups, each with the numbers of its rows and how many are autotests, walked by hand, left to the person or done by any other performer under its own word; EVERY thing that will not be checked, with its reason; EVERY limit a check states of itself; EVERY changed or ended row, with what it stands in place of; EVERY assumption in the list; EVERY thing they are asked to look at themselves; where each kind of result will be written;

`part_stop` with no step: the same frame; its middle is:
> each part of the list in a line or two with the numbers of its rows; EVERY thing it says was not read, assumed, left unchecked or ended;

`part_stop_again`: nobody is waited for, so no ask and no `go_on`. Its line:
> For the agent only: do not paste this text to the person. Read it whole (when the print was cut: the field `text` of `%(task)s/questions/<n>.json`; if the way on after this print was cut too, factory free status --task %(task_id)s names the brief), then tell them in their language, in a few lines: EVERY row changed, added or ended and what it stands in place of, or in one line that their words changed nothing in the list; what stands under "Still open", in plain words; the path of the list, `%(task)s/questions/<n>.txt`, as a link where your harness makes one; that the work goes on and they may say at any time what is not as they meant. When they cannot open the file or ask for the list, show it in the chat.

Its last paragraph loses "show the person this word for word, without the lines that begin `For the agent only:`, and".

## 3. The other texts that order the whole list
- `part_ask_led`; the chat command's page in `factory/data/craft-pages.yaml` (and its copy
  `factory/tools/host_adapter/testdata/register-claude-code.golden`): after "word for word", one clause: a question
  whose `For the agent only:` line orders a digest is shown as that digest. A permission question also has such a
  line and stays word for word. A stop written by an older package orders no digest and is shown as before.
- `factory/START.md`, the two stops: "show the whole text" becomes: show the digest the print orders.

## 4. The docs
`factory/docs/story.md`, "The two stops": the digest, the file, what consent covers. `factory/docs/free-request.md`,
where it describes `questions/`: the file. `factory/README.md`: the line on the two stops.

## Edges
- E1 a repeat writes its own `.txt`; the earlier file is untouched.
- E2 nobody is asked (`comparison`, `night`) or the stop is lifted: the file is written, nothing more is shown.
- E3 a secret in a row: the file holds the question's redacted bytes.
- E4 a list over the record's bound: refused as today, no file.
- E5 a cut after the question: the next `next` writes the missing file; two at once: the second finds it, no error.
- E6 the digest leaves something out: no code checks wording. The door is the path and the sentence on `go_on`; the
  detector is the judge of the next run, who holds the digest in the run's chat transcript against the list.

## What this does not do
- No digest written by code or by the step: a field of the record would be one more thing to fill and to gate.
- No translation of the record: its language is a standing rule (`part_language`).
- `part_ask_list` and `changes_question` stay: in that run they held 558 and 1,767 characters. The report's length is
  L-767CWD.

## Tests
One table row or case in `stop_test.go`: the first stop and its repeat each leave their `.txt` equal to the text less
the agent's lines, a secret masked; the file removed while the stop is open is written again. The golden files are
regenerated and read. No test pins wording.

## Acceptance
Code: the tests and a critic of the diff, who reads the texts too. Behaviour: the next run of the story, when it is
ordered: each digest, its length, and every item named EVERY found in it.

project differs: the person's language and the project's row wording come from the record; no project field is read.
free agent: a free agent shows a short plan by itself; today the story is worse than it here.
harness: a path in plain text works everywhere, a link only where the harness makes one, the chat is the third way.
otherwise: a step with no text of its own takes the general row; a performer with an unknown word is counted under it.
