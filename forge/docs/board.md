# The work list and the board

Where you see the planned work, and what you can change there yourself. The other pages start at [README.md](README.md). "The session" below is the one you talk to.

## The work list and its cards

The work list is one file, `forge/worklist.yaml`, written by the program `forge/tools/worklist.py`. Each entry in it is a **card**. A new project has five kinds of card: task, bug, idea, question and milestone. A **milestone** is a stop on your timeline, such as a first release. A card of the kind task is planned work; the numbered tasks that the session hands to workers are kept apart from it, in the journal, `logs/journal/`.

A card has an id, a short title, a full text, where it came from, a state and a history, and it can have a note. The board shows the title; open a card to read its text and its note. The field names of the title and the note end in `_ru`, whatever language they are written in. A card other than a milestone also has:

- a **feature**: a part of an **epic**, which is a large part of the product. Both are listed in `forge/worklist-rows.yaml`, edited by hand. A new project starts with one of each, to replace with yours;
- a **priority**: P1 means the goal is not reached without it, P2 noticeably better, P3 desirable.

The states are open, in work, held, done and dropped. Held means waiting for a named condition or a date.

An open card can have a condition to start, and a held one a condition to return. When the session sets a condition that it has
to meet itself (`--probe-who lead`), the words have to name another card that is not closed, as `L-<n>`, so that the forge can
see it met. Else the session gives a date, or no condition. A condition for somebody else to answer is not checked, and neither
is one you give on the board.

**In work and done follow from the work; nobody has to type them.** When the board or `worklist.py` is read, the forge
looks at the journal and at the commits of the main version (`main`):

- a builder or a designer launched for the card puts it in work. A critic or a scout does not: the card only says who is at it;
- a card is done when the session, accepting a builder's work, said that nothing of the card is left, all the work accepted
  for it is in the main version, no worker is at the card, and nothing newer speaks against it: a launch, a rejection, or
  an accept that says what is left. A line `done: L-<n>` in a commit message of the main version stands for that word of
  the session, which is how work done without a worker is closed;
- a held or dropped card stays as it is, whatever the work does. A state a session or you set is moved only by what happens after it.

The usual paths of a card:

```mermaid
flowchart TD
  new["Added: open"] -- "a builder or designer is launched" --> work["In work"]
  new -- "a question, answered" --> done["Done"]
  new -- "a commit in main says done" --> done
  new -- "it has to wait" --> held["Held"]
  work -- "it has to wait" --> held
  held -- "taken up again" --> new
  work -- "put back" --> new
  work -- "accepted as finished and in main, or the answer" --> done
  new -- "not wanted, with a reason" --> dropped["Dropped"]
  held -- "not wanted, with a reason" --> dropped
  work -- "not wanted, with a reason" --> dropped
  done -- "it comes up again" --> new
  dropped -- "it comes up again" --> new
```

## Starting the board

The board is a page in your browser over the same file. In the project folder run:

```text
python -B forge/board/serve.py
```

and open the address it prints, `http://127.0.0.1:8733/` by default. It answers on your own computer only. With `--open` it opens the browser itself; on Windows a double click on `forge/board/open-board.cmd` does that.

If the port is taken, it prints that and stops; choose another with `--port`. With `--open`, a board already running from the same folder is opened again.

## What is on the screen

The screen follows `chat_language` in `forge/project/project.json`: Russian for `ru`, and also when that file
does not say, cannot be read when the page opens, or holds a value the forge refuses: a language is two or three lower-case letters, so
`en` and not `en-US`. Another language, such as `en` or `de`, gives English. The texts stand in
`forge/board/texts.json`, a column per language; another column, named by its code, adds a language: copy `en` whole
and translate it, for a text the column lacks shows as its key. Your cards, epics and milestones are shown as written. A new project shows your product's name as the heading, and on the left:

| Part | What it does |
|---|---|
| Epic map | the epics and their goals |
| Board | columns: not started, spec ready, in work, done (folded); held and dropped cards stand below |
| Backlog | unfinished cards in working order, grouped by milestone |
| Goal tree | unfinished cards under their epics and features |
| Questions | what waits for your answer, with a count |
| Epic buttons | narrow the board, the backlog or the goal tree to the epics you press; an epic with no card has no button. Each epic of one area has a colour of its own, given by the board |

A card says what is happening with it: who is at it and since when, that the work waits to be accepted, what was left
after the last acceptance, or that finished work was not found in the main version. Times are those of the computer that
serves the page. An open card that is for you or for the Architect, with no condition and nothing else happening to it,
says that it waits for you or for the Architect. A question that you have answered no longer says so, even while its card is open.

The column **Not started** holds every open card with no spec, bugs and decided tasks too. A card there that is an idea, by its
kind or its stage, shows the word **Idea**.

A card marked **not confirmed** has something the forge cannot settle itself; open the card to read it:

- a change that names the card reached the main version, and nobody said whether the card is finished;
- a card that this one waits for is closed;
- the project's history could not be read (no git, a shallow clone, a fault), so readiness was not checked.

The first two go away with the next change a session or you make to the card. The main version is read as your
computer last fetched it: the board does not fetch the project. Work launched in a cloud session is seen once its branch is in the
main version.

The board, backlog and goal tree also have a search field, a milestone selector, a line of milestones and buttons P1, P2 and P3 that filter. The top line is about the calibration, the weekly reading of how the work went.

## Token spend

The button **Refresh token spend** at the top counts the tokens used by the sessions on this computer and makes a page of them. While it works, the line beside it says since when; the first count takes minutes, and a run is stopped after 30 minutes. Then the link **Token spend**, with the time of the page, opens it in a new tab.

This button is the board's only step to the network, and only with a setting: when the file `~/.forge/spend/setting.json` names a private git repository, the press also sends the counts of this computer there and fetches those of your other computers. With no such file the page shows this computer alone.

- **The page is new, but not shared**: the page was made, the exchange with the repository failed, and the rest of the line says why.
- **Not refreshed**: no new page was made, and the rest of the line says why. With no memory folder, for instance, the line says how to make one.

The reason is shown as the program printed it, in English.

## What you can set

Click a card to open it. There you can choose its milestones and its priority, change its state and, while it is unfinished, its place in the queue. In the backlog you can also drag a row. If you drop it among the cards of another milestone, or into an empty one, the card takes that milestone and loses the one it stood under, and any that comes before the new one.

A priority is written when you choose it, and a dragged row when you drop it. Milestones ticked in the card, and a place typed there, wait until you press their button. Each is written into `forge/worklist.yaml`, marked as yours. After that `worklist.py set`, the command agents use to change a card, refuses to overwrite that value.

The state buttons depend on the card:

| The card is | You can |
|---|---|
| open | pause it or drop it |
| held | give it a new condition, return it to open or drop it |
| dropped | return it to open |
| in work or done | nothing: a session changes the state |

A pause asks what the card waits for, or a date to come back to it: one of the two. The date is after today and at most 366 days ahead. A drop asks for a reason. A card with no priority can be returned only after you set one. The history of the card records that the change came from the board, and when. A state is not locked as yours: a session can still change it with `worklist.py set`, and later work moves an open card to in work or done. A session that is already running is not told, so tell it.

The board does not change a card's text or title. Tell the session. By rule, when the session writes a priority, milestone, place or state on your word, it uses `worklist.py owner-set` with the id of your recorded words. Code checks that such a record exists, not that it says this. In Claude Code and in Codex a hook also refuses an agent's shell command that passes itself off as the board (`--by pane`).

## Questions to you

A question for you is a card, or stands on a card of another kind, and it appears under Questions. You type an answer, or pick one of the offered variants where there are some; a variant may ask for a comment. A preliminary decision has two buttons instead: approve, or send a clarification.

Your answer is saved in `forge/owner-words.yaml`, the record of your words. **It does not close the card.** A plain answer or an approval takes the question off the Questions view, while its card keeps its state; after a clarification, or a variant that means "later", it stays. `worklist.py view` prints answers under the open and in-work cards they belong to, `view --for owner` also those of held cards; `list` and `show` print none. The start text of the next session counts the unfinished cards that hold an answer and names at most three of them. A session that is already running is not told, so tell it that you have answered. To mark a question done, the session has to name a recorded answer or decision.

## Who changes what

| What | You, on the board | Agents, through `worklist.py` |
|---|---|---|
| Add a card | no | yes |
| State: held, open, dropped | yes, unless the card is in work or done | yes |
| State: in work, done | no | yes; the work moves them too |
| Title, note | no | yes |
| Priority, milestones, place | yes | yes, unless the value is recorded as yours |
| Record your words | your answer to a question | what you say in chat, with `words.py` |

## Areas

One board serves the project. To split it, for example into the product and its website, add a row with the same fields to `board_areas` in `forge/project/project.json`, and give epics in `forge/worklist-rows.yaml` that area's id. With two or more areas the board shows a switch at the top left.

## Several writers

The board and several sessions can use one file. A save from a board page that is out of date, also one on which a card's state has moved since, is refused: reload the page. A command that finds another write running waits, and after some seconds is refused as busy. A card that one session has in work is refused to another, unless that one takes it over with a reason, which the history keeps. The list is written in the main checkout only: in a linked worktree (a second folder of the repository, for one task) `worklist.py` refuses.

The board does not commit. By rule the session commits the list together with your words. When two branches are merged, the forge's merge rule, set at a session start, joins changes to different cards; a title given a different text on each side, for example, is a conflict.

## After an update of the forge

A board that is running keeps the program it started with. End it with Ctrl+C and start it again.
