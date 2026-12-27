# Spec: the board stays true by the move that changes the facts (27.12.2026)

Written by the Architect (session ca8be048) on the owner's word of 27.12.2026: «Пройдись по всем карточкам и вопросам
борды и проверь их на актуальность, если что-то не актуально, то выясни почему и исправь. Надо что бы борда была
актуальна автамотически без отдельных проходов чистки». The sweep itself is done (decisions D-157CWD, D-158CWD; the
three scout digests `forge/specs/recon/20261227-board-sweep-*.md`). This spec is the second half: the cause.

## 1. What the sweep found

Of 96 open records, 49 were untrue in some part: 25 closed as dropped, 10 as done, 14 notes or titles put right.

| cause | cards | what happened |
|---|---|---|
| a design was replaced, its node cards stayed | 24 | W-860CWD replaced the story flow; the record of it named no card |
| the work was done, the card was not named or closed | 7 | exams run on the owner's word, a review written by another session, a release published |
| a note carried a wait or a measured fact that later changed | 14 | "waits for the third pass", "waits for her two answers" |
| a question stood for the owner that was answered or was the Architect's to check | 3 | W-791CWD is in no rule file |
| wrong from its first writing | 1 | a title said "counted twice" where the code loses the line |

Nothing in the tools meets the session at the move that makes a card untrue. `worklist.unclosed_cards` sees only an
accepted task whose dispatch note says `node: <card>`; it printed one card of the 49.

## 2. The premise, measured

`python -B forge/specs/recon/20261227-board-freshness-sim.py.txt <root> 220` over the last 220 first-parent ranges of
origin/main (12.12 to 27.12.2026), output `forge/specs/recon/20261227-board-freshness-sim-output.txt`. A card is
flagged when it is open at the head, unchanged between base and head, and in the range:

| trigger | flags in 220 ranges | taken |
|---|---|---|
| (a) a record its text or note names became closed | 8 | yes: G1 |
| (b) an owner-words record that names it was added | 46 | yes: G2 |
| (c) a file its text or note names was changed | 120, the same cards up to 14 times | no: a card that names a busy file is flagged at every change of it |

With (c), 69 of the 220 ranges carry a flag. G1 and G2 together ask for 54 touches of a card in 15 days, by all
sessions. On the store of 27.12.2026 before the sweep (`forge/specs/recon/20261227-board-freshness-premise.py.txt
<root>`, dates in place of ranges) the two triggers named 12 cards; the sweep changed 7 of them (L-1, L-133,
L-579IMT, L-646CWD, L-668CWD, L-690ALQ, L-696ERL).

Error direction: a false flag costs the session one `worklist.py set <card> --note "<what was checked>"`; a missed
flag leaves an untrue card on the board, which the owner finds. The gate errs to the flag. It never stops reading,
building or a commit: only the push or merge of a range that closes a record or records a word and leaves a card that
names it as it was.

## 3. What is built

One pure function in `forge/tools/worklist.py`, `named_and_left(head, base, new_words)`, returns one line a card.
A card is judged when it is in both stores, not closed at the head, not `in_work` at the head (its holder keeps it;
another session cannot write to it), and equal in base and head (no field and no history entry differs).

- G1. Some record whose id stands whole in the card's `text` or `note_ru` is closed at the head and was not closed at
  the base: `<card>: names <id>, closed in this change: set the card (its state, or --note "<what you checked>")`.
- G2. The card's id stands whole in a record of `forge/owner-words.yaml` that is at the head and not at the base:
  `<card>: named by <W- or D-id> of this change: set the card (...)`.

An id is matched whole (`L-70` is not in `L-701YTF`): the tool's own `ID_RE` with a boundary on both sides.

`base_check` calls it with the base store it already reads and the owner-words ids of both sides (the blob reader
`git_list`, the parser of `forge/tools/words.py`); its lines are red, after the lines of `base_problems`, with one door
line after them all. With no base, or a base with no list or no owner-words file, the function is not called (the
`born` line stands). No new CI job: the row `worklist` of `forge/ci-jobs.json` already runs `check --base {base}`, on a
pull request and before a push.

Three prints, no refusal:

- H1. `worklist.py set <id> --state done|dropped` prints, after `set <id>`, the open cards that name the id whole:
  `names it: <card>, <card>` (nothing when none).
- H2. `words.py add` prints, after `added <id>`, the open cards the new record names: `open cards it names: <card>, ...`.
- H3. The start print's line `cards to close or note` also lists a milestone record that is not closed, has at least
  one card and no open one: `<milestone id> (all <n> cards closed)`. Same line, same cut form.

Rule text, one line each, where the move is made:

- R1. `.claude/skills/product-docs/SKILL.md`, D step 2: the open work-list records are texts of intent of the sweep;
  each that names what left gets a row and a verdict (closed as replaced with the place that carries it, pointed at the
  new work, or true today), and the record of the change names them by id, so G2 holds the rest.
- R2. `.claude/skills/idea-goal/SKILL.md`, the template's section on work in flight and its self-check line: the
  cards the idea replaces or changes are listed by id (`worklist.py list --grep`, two words, both languages).
- R3. `.claude/skills/product-docs/SKILL.md`, C step 7: the Lead of the release closes the release's milestone record
  with the commit of the release notes, in the move of the publication.
- R4. `forge/COORDINATOR.md`, Owner's words and questions, the line "Owner away": the list of decisions taken goes on
  a record `--for architect`; the Architect checks it and gives the owner, as one list, only what she alone can decide
  (W-791CWD). The file has 77 bytes to its ceiling (`python -B forge/tools/size_ratchet.py`: rules_coordinator 63110
  of 63187): the new wording stays inside it; the commit carries `rule-reworded: "<old gist>" -- "<new gist>"`.
- R5. The help of `worklist.py set` (the tool's own text): a card that waits is `held` with `--redecide <date>` or a
  probe, and names the record it waits for; the note of an open card carries no wait.

## 4. Awkward inputs, each a test row of `named_and_left`

| input | outcome |
|---|---|
| the card names `L-70`, the change closes `L-701YTF` | no line |
| the card is new in the change, or closed in it | no line |
| the card is `in_work` at the head | no line |
| the card changed in the change by a `--note` alone | no line (a history entry differs) |
| the named record was closed at the base already | no line |
| the named record is closed and opened again inside the change | no line (open at the head) |
| an owner-words record of the base is edited in the change and now names the card | no line: only an added record counts |
| one decision names 30 cards, 28 changed | two lines |
| a card names itself | no line |
| a held card names a record the change closes | a line |
| the card's `text` names the id inside a path or a longer word (`t-L-70x`) | no line: boundary on both sides |
| base store unreadable | cannot judge, exit 2, as today |

## 5. Edges and invariants

- One writer of the store stays `worklist.py`; the function reads and writes nothing.
- The gate holds no session other than the one whose range closes or decides: a pull request sees its own range; the
  main checkout's local range is the pusher's, and a commit left there is checked by its author (`ci.py --local`).
- No language is read: ids only. A wait written in prose is not seen by code (R5 is the rule; no detector).
- Not built, with the reason: trigger (c), measured as noise; a search of cards by likeness of words (no measured
  precision); closing a card by code (a close is a judgment); a new CI job or a new store field.

## 6. Mechanism row and detector

`forge/mechanisms.json`, one row: id `board-named-and-left`; protects: an open card stays true when a record it names
is closed or an owner's word or decision names it; origin: the owner's word of 27.12.2026, 49 of 96 open cards untrue
(this spec, section 1); cost: one `set` call a flagged card, 54 flags in 15 days measured; pays: the session whose
change closes or decides; detector: the weekly calibration runs `worklist.py check --base <sha of the last
calibration>` and reads its G1 and G2 lines as misses of the gate (one row in `forge/calibration.md`); skip: the job
`worklist` of CI and the pre-push hook run it on every range.

## 7. Size and tests

Estimate: 45 nonblank code lines in `forge/tools/worklist.py`, 8 in `forge/tools/words.py`, 10 in
`forge/hooks/session_start.py`. Tests: the table of section 4 as one parametrized test of the pure function in
`forge/tests/test_worklist.py`; one test of `base_check` with a real two-commit repository (G1 and G2 red, then green
after `set --note`); one row each for H1, H2, H3 in the tool's existing tests. Narrow run:
`python -B -m pytest forge/tests/test_worklist.py forge/tests/test_words.py forge/tests/test_session_start.py -q -k "named or freshness or milestone"`.

## 8. Done when

`python -B forge/tools/worklist.py check --base origin/main` is green on the branch; the simulation script, pointed at
the branch's function instead of its own copy, gives the same 8 and 46; `python -B forge/tools/ci.py --local --head
HEAD` exits 0; `size_ratchet.py` green; the five rule lines stand in their files.
