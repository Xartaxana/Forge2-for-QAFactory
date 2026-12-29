# What a card waits for is said so that code can see it met

Card L-749ZSB (after L-734ZSB). Asked 29.12.2026 after three cards of the first column stood wrong a second time. In work and done follow from
the facts; the condition of a card was still free text. Measured the same day over the 59 cards not closed: 9 hold a
condition, 5 of them the lead's. Of those five one named its card's own first step, one a thing its card does not depend on,
one had been met a day before, one was written with no id though the card it means exists, one is a date said in words.

## A. A lead's condition names a card

`worklist.py set <id> [--state held] --probe-action "<words>" --probe-who lead` is taken only when the words name at least
one other card of the list that is not closed. Else it is refused with one line whose door says all three ways: name the card
(`L-<n>`), or give a date (`--redecide`), or give no condition, since the card's own work holds nothing back.

The reading rule: ids as `cardfacts.ID_RE` reads them, cards only, the card itself aside. A named card is closed
when the list says so or when the facts have finished it (`cardfacts.judge_all`, what the page shows); where main cannot be read
it counts as open. A flag of a condition that the call would drop (beside a state that holds none, words beside a date) is
refused. The rule belongs to the write alone: a condition stored earlier is read, shown and checked as before, and a `set` that says
nothing of the condition leaves it. Another `--probe-who` (`owner`, `architect`, a role, `ci:<job>`) and the owner's own road
(`owner-set`, the board) are not judged: there a person or a job says when.

Direction of error: a condition a person meant well may be refused, with the door; one that nothing can show met is not taken.

## B. An open card for somebody else says that it waits for them

`cardfacts.judge` gives one more line, `{"key": "waits_for", "who": <architect|owner>}`: the record is open, its `for` is not
`lead`, it holds no condition, and no other line stands. The page prints it where the other lines go (`worklist.py list` and `show` print none of these lines, and get none):

| who | ru | en |
|---|---|---|
| architect | Ждёт Архитектора | Waits for the Architect |
| owner | Ждёт вас | Waits for you |

It is a line of what happens now, no doubt: no `Не подтверждено` before it. It is computed at each read and stored nowhere; a
launch, a condition, her answer on the board (the card still open) or a change of `for` ends it.

## C. The first column is `Не начато`

The owner's yes of 29.12.2026 («ок» to the Lead's line: the column becomes «Не начато», a true idea gets a mark on its card).

The column holds every open card with no spec, a bug or a decided task among them, so its name says that. `state.idea` reads
`Не начато` / `Not started` in `forge/board/texts.json`; the key and the value `idea` in the code and the list stay. A card in this column whose
kind is `idea`, or whose stored `stage` is `idea`, shows the word `Идея` / `Idea` on its face, a new text key `card.idea`; the server
says which cards these are, the page draws. No other column shows it.

## Not done

A card named wrongly is not seen: the words name a card that is open and has nothing to do with this one. No code can tell.
