# Texts and one refusal of the two list tools (retro sweep, F6, F7 and F17)

Node N3 of `forge/specs/20261228-retro-sweep-decisions.md`. One builder. No field of a stored record changes, no new command, no new flag.

## 1. `words.py add`: a date that has not come (F6)

- A record whose date is later than today is refused, among the other problems of the same call: `date 2027-01-03 has not come yet`. Today is taken where the day is furthest ahead, UTC plus 14 hours: the owner's day begins before the machine's, and a cloud host counts in UTC. So the error direction is green: a date wrong by one day may pass, a right date is never refused.
- Only `add` judges it (`judged_record` or beside it, not `date_problems`, which `check` reads too): `check` and the merge driver read no clock, and a record already written is never made red by it.
- `add --help`, the line of `open`: `open: required when executed_in is []; what is not done yet, or, when nothing is to be built, that sentence with the reason`.

## 2. `worklist.py`: lists where they are asked for (F7)

- `add --help` and `set --help` end with the lists that the rows file holds, one line each: `kinds:`, `topics:`, `sources:` (these three with add only: set takes none of them) and `features:` (`<epic>: <feature>, ...`, joined by `; `, the text `feature_gap` prints today: one function gives it to both). Retired rows are left out, as `check_kind_topic` leaves them out.
- The rows file of the checkout that `--root` names is read, and only when help is asked: a call without `-h` or `--help` reads it no sooner than today. A rows file that is absent or broken: the help prints as before and ends with `lists: not read: <the reason>`, exit 0.
- A wrong `--feature` is refused with the same list after the present words: `feature 'x' is not in the epics of forge/worklist-rows.yaml; known (<epic>: <its features>): ...`. A retired feature is refused, as a retired kind or topic is; the refusals of a wrong `--source`, of a question's key and of an option's key name the known ones too.
- `done` on a question with no usable `--answer`: after the present words the refusal names the road for an answer that stands in a spec or in the work: `; an answer that stands in a spec or was decided in the work: record a decision by words.py add, then --answer D-<n>`.
- `set --note-ru`, `--title-ru` or `--question` on a record that holds another value there prints, after `set L-<n>`, one line per replaced field: `replaced note_ru: <the whole old text>`. The same text again, or a field that was empty: no such line. The old text is printed after the save, never on a refusal. Newlines in it are printed as the two characters `\n`, so that the line stays one.
- Every new line passes a console that is not UTF-8 as the tool's other Russian output does today; nothing new is built for it.

## 3. The test files (F17)

Every `json.load(open(...))` without an encoding gets `encoding="utf-8"`: six places in `test_worklist.py`, two in `test_universality.py`; the one in `test_ratchets.py` goes with node N2 of the standalone forge, which holds that file; the nine in `test_hooks.py` go with the node that holds that file (N2). On Windows the default is the code page of the machine, and a Russian title makes the test fail there and not on CI.

## 4. Tests, strongest first

1. `add` with the date two days ahead: exit 2, the date named, and with a second fault both are named; with today's date in UTC and with today at UTC plus 14 hours: written;
2. `check` over a registry that holds a future date: as green or red as before;
3. `set --note-ru` over another text: the old one is printed whole, a newline in it as `\n`; over the same text and over none: not printed; a refused call: not printed;
4. a wrong `--feature`: a known feature id stands in the refusal;
5. `add --help` names one kind, one topic, one source and one feature of the scratch rows file, and not a retired one; with the rows file broken: exit 0 and `lists: not read`;
6. `done` on a question without an answer: the words `record a decision`.
