# Spec: the board stays true by the move that changes the facts (27.12.2026, v2)

Written by the Architect (session ca8be048) on the owner's word of 27.12.2026: «Пройдись по всем карточкам и вопросам
борды и проверь их на актуальность, если что-то не актуально, то выясни почему и исправь. Надо что бы борда была
актуальна автамотически без отдельных проходов чистки». The sweep itself is done (decisions D-157CWD, D-158CWD; the
three scout digests `forge/specs/recon/20261227-board-sweep-*.md`). This spec is the second half: the cause.
v2 carries the fixes of the plan critic (`forge/specs/reviews/20261227-board-freshness-spec-review.md`, F1 to F11).

## 1. What the sweep found

Of 96 open records the sweep changed 54: 25 dropped, 10 closed as done or answered, 19 put right
(`python -B forge/specs/recon/20261227-board-sweep-count.py.txt <root>`).

| cause | cards | what happened | reached by |
|---|---|---|---|
| a design or a decision replaced the work, its cards stayed | 25 | W-860CWD replaced the story flow; the record of it named no card | no code; R1, R2, R6 (discipline) |
| the work was done, the card was not named or closed | 7 | exams run on the owner's word, a review written by another session, a release published | H3 for a milestone; G1 or G2 when a record names the card; else nothing |
| a note carried a wait or a measured fact that later changed | 17 | "waits for the third pass", "waits for her two answers" | a wait on a record: G1; a wait on an event or a changed number: nothing (R5) |
| a question stood for the owner that was answered or was the Architect's to check | 3 | W-791CWD is in no rule file | R4 (discipline) |
| wrong or incomplete from its first writing | 2 | a title said "counted twice" where the code loses the line; a card with no milestone | nothing |

Nothing in the tools meets the session at the move that makes a card untrue. `worklist.unclosed_cards` sees only an
accepted task whose dispatch note says `node: <card>`; it printed one card of the 54.

What this build does not reach is said here once: the largest cause is reached by rule text only, and a card that no
record names is seen by no code. The weekly reading of section 6 is what shows how much stays.

## 2. The premise, measured

`python -B forge/specs/recon/20261227-board-freshness-sim.py.txt <root> 220` over the last 220 first-parent commits of
origin/main (12.12 to 27.12.2026), output `forge/specs/recon/20261227-board-freshness-sim-output.txt`; the recount by
the rules of section 3 (whole ids, a card `in_work` not counted):
`python -B forge/specs/recon/20261227-board-freshness-recount.py.txt 220`.

| trigger | flags in 220 ranges | taken |
|---|---|---|
| (a) a record the card names became closed | 8; 13 by the built function | yes: G1 |
| (b) an owner-words record that names the card was added | 41; 45 by the built function; 3 more on cards `in_work` | yes: G2 |
| (c) a file the card names was changed | 120, the same cards up to 14 times | no: a card that names a busy file is flagged at every change of it |

The recount script takes any change of a card as a look and reads two fields. The built function, run over the same
220 ranges by its builder (t-11225CWD, the hand-back), gives 13 and 45: five and four flags more, each a card changed
only in `priority`, `milestones`, `feature` or `repeats` (no look, section 3.1), and one that names the closed record
in its title. G1 and G2 together ask for 58 touches of a card in 15 days, by all sessions. The count takes each commit
as a range, a push may hold several, so it errs high. On the store before the sweep
(`forge/specs/recon/20261227-board-freshness-premise.py.txt <root>`, dates in place of ranges) the two triggers named
12 cards; the sweep changed 7 of them, so the gate would have reached 7 of the 54.

Error direction: a false flag costs the session one `worklist.py set <card> --note "<what was checked>"`; a missed
flag leaves an untrue card on the board, which the owner finds. The gate errs to the flag. It never stops reading,
building or a commit: only the push or merge of a range that closes a record or records a word and leaves a card that
names it as it was.

## 3. What is built

### 3.1 The function

One pure function in `forge/tools/worklist.py`, `named_and_left(head, base, new_words)`: `head` and `base` are the
record lists of the two stores, `new_words` the owner-words records that are at the head and not at the base. It
returns `(red, info)`, two lists of lines.

A card is judged when it is in both stores, not closed at the head, and NOT LOOKED AT in the change. It was looked at
when one of `text`, `title_ru`, `note_ru`, `question`, `probe`, `redecide`, `state` differs between base and head, or
the head has a history entry the base has not that carries a `note` and no `field` key (the entry `set --note`
writes). A change of `priority`, `milestones`, `feature`, `for`, `repeats` or any other field alone is no look.

- G1. Some record whose id stands whole in the card's `text`, `title_ru`, `note_ru`, `question` or `probe.action` is
  closed at the head and was not closed at the base:
  `<card>: names <id>, closed in this change`.
- G2. The card's id stands whole in the text of a record of `new_words` (its dump as one JSON string):
  `<card>: named by <W- or D-id> of this change`.

`discovered_from` and `history` are not read: they name where a card came from, not what it waits for.

An id stands whole when it is neither preceded nor followed by a word character, a hyphen or a slash: the form of
`words.CITE_RE` with the same guard after the id. `L-70` is not in `L-701YTF`, nor in `t-L-70x`, nor in `a/L-70/b`.

A judged card that is `in_work` at the head gives its line to `info`, never to `red`, ending
`, held by <holder>` (the holder as the tool's take-over refusal names it): another session cannot write to the card,
and silence would let the range pass with nobody told.

### 3.2 `base_check`

`base_check` calls the function with the base store it already reads and the owner-words records of both sides:
the base by `git_list(root, ref, words.REG, ...)`, the head from the same tree the work-list head is read from (the
working tree, never the HEAD blob). Red lines print after the lines of `base_problems`. `BASE_DOOR` stays where it is,
after the `base_problems` lines only. After the last G line one door line, once:
`door: python -B forge/tools/worklist.py set <card> --note "<what you checked>" (or its new state), commit the store, run again`.
Info lines print with the tool's other info lines and never change the exit code.

- No base, or a base with no work list: the function is not called (the `born` line stands).
- A base with a work list and no owner-words file: G1 is judged, G2 is not, one info line
  `named_and_left: no owner-words at the base, G2 not judged`.
- Owner-words unreadable at the base or at the head: cannot judge, exit 2, as an unreadable work list today.

No new CI job: the row `worklist` of `forge/ci-jobs.json` already runs `check --base {base}`, on a pull request and
before a push.

### 3.3 Three prints, no refusal

- H1. `worklist.py set <id> --state done|dropped` prints, after `set <id>`, the cards not closed that name the id
  whole in the fields of G1: `names it: <card>, <card>` (nothing when none).
- H2. `words.py add` prints, after `added <id>`, the cards not closed that the new record names:
  `open cards it names: <card>, ...` (nothing when none). `worklist` is imported inside the function (it imports
  `words`). When the work list cannot be read the record is written all the same, exit 0, and the line is
  `open cards it names: unknown -- <why>`.
- H3. One selection function in `worklist.py`, `closed_milestones(records)`: a record of kind `milestone` that is not
  closed, with at least one card that carries its key in `milestones` and none of those cards open. `cmd_unclosed`
  prints each after the cards, `<milestone id> (all <n> cards closed)`, and the start print's line
  `cards to close or note` counts and lists them by the same function, so its cut form still points to a command that
  prints what it counts.

### 3.4 Rule text, the exact sentences

Each is ADDED where named; only R4 replaces words. The commit carries for R4 the line
`rule-reworded: "the list of decisions goes to the owner on a record for owner" -- "the list goes on a record for architect, who gives her only what she alone can decide"`.

- R1. `.claude/skills/product-docs/SKILL.md`, D step 2, after its last sentence: "The open work-list records are
  texts of intent of the sweep: `worklist.py list --state open --grep <file name of each replaced spec>` (the same
  with `held` and `in_work`), then by the pair's words; each found gets a row and a verdict, and the record of the
  change names by id the cards it replaces (`worklist.py check --base` is red on a named card left as it was)."
- R2. `.claude/skills/idea-goal/SKILL.md`, the template, under the section on work in flight, after "Ideas and specs
  in flight; who does what.": "The work-list cards the idea replaces or changes, by id: `worklist.py list --state open
  --grep <file name of each spec it replaces>`, then two words in both languages; the record of the owner's yes names
  them." And in the self-check, the line on intersections becomes: "- [ ] Intersections written, the cards the idea
  replaces listed by id, or "no intersections: <where looked>"."
- R6. The same skill, its first paragraph, after "nodes are opened at step 7, from the accepted spec.": "A node of a
  large idea is a line of its spec and a dispatch, not a work-list record: the idea keeps its one record (D-157CWD)."
- R3. `.claude/skills/product-docs/SKILL.md`, C step 7, after its last sentence: "In the move of the publication the
  Lead of the release closes the release's milestone record with the commit of the release notes."
- R4. `forge/COORDINATOR.md`, Owner's words and questions, the line "Owner away": the words "put on her list as a
  work-list record `--for owner` naming the option taken; the Lead gives her that list as one list when she is back,
  so each decision can be undone." become "put on a work-list record `--for architect` naming the option taken; the
  Architect checks it and gives her, as one list, only what she alone can decide (W-791CWD); her word undoes any
  decision." That is 26 bytes more; the file has 77 to its ceiling (`python -B forge/tools/size_ratchet.py`:
  rules_coordinator 63110 of 63187, COORDINATOR.md and BOOT.md together).
- R5. The docstring of `worklist.py`, the line of `--probe-action`, gains: "a wait names the record it waits for here
  (check --base reads this field); with --redecide name it in --note-ru (--note goes to history, which is not read)".

## 4. Awkward inputs, each a test row of `named_and_left`

| input | outcome |
|---|---|
| the card names `L-70`, the change closes `L-701YTF` | no line |
| the card's text holds `t-L-70x` or `a/L-70/b`, the change closes `L-70` | no line |
| the card is new in the change, or closed in it | no line |
| the card is `in_work` at the head and named | an info line with its holder, no red |
| the card got a `--note` in the change | no line |
| the card changed only in `priority`, `milestones` or `feature` | a line: no look |
| the named record was closed at the base already | no line |
| the named record is closed and opened again inside the change | no line (open at the head) |
| an owner-words record of the base is edited in the change and now names the card | no line: only an added record counts |
| one decision names 30 cards, 28 looked at | two lines |
| a card names itself | no line |
| a held card whose `probe.action` names a record the change closes | a line |
| the card names the closed record only in `question`, or only in `title_ru` | a line |
| the card names the closed record only in `discovered_from` | no line |
| a new card names a record that main closed before it was written | no line; a known residual |

And of `base_check`, in a real two-commit repository: G1 and G2 red, then green after `set --note`; a base with no
owner-words file (G1 judged, the info line); owner-words unreadable (exit 2); uncommitted stores (the new word and
the untouched card are both read from the working tree).

## 5. Edges and invariants

- One writer of the store stays `worklist.py`; the function reads and writes nothing.
- Who meets a red line: a pull request meets its own range. The main checkout's local range is the merge base with
  origin/main, so whoever pushes or runs `ci.py --local` there meets every session's lines; the door is open to each
  (`set --note` works on any card not held by another session).
- Two pull requests, one closing a record and one adding a card that names it, are each green; after both land, the
  run on main can be red once. The door is the next store commit; that run stays red. Accepted: it is rare and it is
  the truth.
- A merge of main into a branch joins two green ranges into a green one: the touch is inside the joined range.
- The neighbour: `words.py check` is already red on an open card that cites a superseded W- or D-id. No range tool
  (`landing.py`, `rule_cuts.py`, `refs.py --base`, `product_docs.py changes`) judges a card left as it was.
- No language is read: ids only. A wait written in prose, or on an event, is not seen by code.
- Not built, with the reason: trigger (c), measured as noise; a flag on a commit message that names a card (64 flags,
  3 of the cards the sweep closed, the critic's measurement); a search of cards by likeness of words (no measured
  precision); closing a card by code (a close is a judgment); a new CI job or a new store field.

## 6. Mechanism row and detector

No new row: the existing row `forge/tools/worklist.py` of `forge/mechanisms.json` is extended. `protects` gains "an
open card that a closed record or a new owner's word or decision names is looked at in the same change (check --base,
named_and_left)"; `origin` gains "the owner's word of 27.12.2026: 54 of 96 open cards changed by one sweep"; `cost`
gains "one `set` call a flagged card, 58 flags in 15 days measured"; `detector` gains the calibration row below.

One new row in `forge/calibration.md`, the next free K id: origin "the owner's word of 27.12.2026: the board must stay
true without sweeps; 54 of 96 open cards changed by the sweep"; failure "an open card says what is no longer true";
reading "weekly: the ten open cards with the oldest last change are read against today's records, words and code;
each untrue one is named with its cause (the five of the spec's section 1); more than two of ten is a finding;
baseline 54 of 96 on 27.12.2026".

Axes of `forge/siblings.md`: the builder writes one line an axis in the commit, as COORDINATOR (Cost of a mechanism)
asks.

## 7. Size and tests

Estimate: 60 nonblank code lines in `forge/tools/worklist.py`, 10 in `forge/tools/words.py`, 6 in
`forge/hooks/session_start.py`. Tests: the table of section 4 as one parametrized test of the pure function in
`forge/tests/test_worklist.py`; the `base_check` rows of section 4 there too; H1 and H3 in `test_worklist.py`, H2 in
`forge/tests/test_words.py`, the start line in `forge/tests/test_start_tools.py`. Narrow run:
`python -B -m pytest forge/tests/test_worklist.py forge/tests/test_words.py forge/tests/test_start_tools.py -q`.
Over budget on tests: cut H3's row, then H2's.

## 8. Done when

- the narrow run above is green;
- `python -B forge/tools/worklist.py check --base origin/main` exits 0 on the branch;
- the recount script, pointed at the branch's `named_and_left` instead of its own `judge`, is run over 220 ranges and
  its numbers stand in the hand-back, each difference from 8 and 41 explained by a rule of section 3 (done: 13 and 45);
- `python -B forge/tools/size_ratchet.py` is green and `python -B forge/tools/refs.py check` is green;
- the six rule sentences stand in their files, word for word.
