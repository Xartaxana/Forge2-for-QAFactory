# The cell rule of the comparison scorer: `score.py cells`

Task t-11019WZE, record L-642CWD (its last clause), card C0-4 (the line "Cell"). Plan for a critic, then one builder.
Forks are closed by the Lead tonight, marked "decided by the Lead, until the owner's word". The rule below is written with the recommended option of each fork; a cell that rests on a fork carries its number.

Memory line: Память: оценщик; ячейка; зачёт; подстановка сайта / scorer cell; credit; mock_stated; judgment/2 -- недоступна (memory-archive is absent in the cloud container; the Lead's measurement).

## 1. What is built and what is not

`python -B measure/tools/score.py cells --truth <truth.yaml> [--version <id>] --judgment <file>` reads one version of one truth table and one judgment file, and prints one JSON object: a cell per card and a count per cell word. The evaluator (a critic) says what the outcome did at each place; the code only turns that word into a cell. The rule is one table for both projects, and a card's `credit` is applied before its `confirmed` and its `class`.

Not built, and not to be added: `compare`, the `passes` count, table rows, reading `run.json` or `project.yaml`, prices, folding cards by root.

variety: none -- a forge measuring tool over two data files of one form; both projects take the same road and differ only in data (class, confirmed, credit). No file under `factory/` is touched, so `project differs:` and `free agent:` are n/a.

Direction of error: **a doubt never becomes a score.** A card with no judgment is refused, never a miss and never a find. A combination the table does not hold gives `unsure`. A fact the rule needs and the evaluator did not write is refused, never read as "no". When two readings are possible, the cell is the one that is counted apart (`unsure`, `neutral`, `incomplete`), never `found`, `missed`, `false_pass` or `false_bug`. The price of this direction is a refused file the evaluator completes; that is cheaper than a wrong number nobody sees.

Contradictions in the inputs, for the Lead:
- The record says "the scorer applies credit before class" as if a scorer existed. None does; the closing note of L-250JGZ took `score.py` out of C0-4 and left the need for it to the story flow design (L-579IMT), and section 6 of part D judges the thin pass by hand. This node therefore serves the ao3-wrapper run first; the MyBooks thin pass may use it and does not depend on it.
- C0-4 asks each row to cite the ao3 `factory-vs-free-agent.md`. It was never committed, so ao3 rows cite the card's own `words` and `why`.
- C0-4 says "unconfirmed -> neutral". No card of `measure/mybooks/truth.yaml` has a `confirmed` field, so read literally the whole MyBooks table would score neutral (fork F1).
- The old MyBooks table calls a bug report on an "owner decides" place a false bug. W-744IMT, as section 6 of part D reads it, calls it right. The later word wins here. Not a fork, since the Lead's brief forbids contradicting part D, but the critic should look at it.

## 2. Inputs

### 2.1 The truth file (`truth/1`, frozen, read only)

- The version is `--version`, or, when that is absent, the judgment's `truth_version`. Both given and different -> refused.
- A version with `extends: <id>` is the named earlier version's cards, a card of the same id replaced whole, a new id added at the end (`v2026-12-23-owner` replaces card 20 and adds card 25). `extends` naming no earlier version of the file -> refused.
- A version without `judged: true` -> refused (`v2026-11-05-lead` is history; C0-2 names the owner version as the scored one).
- Fields read from a card: `id`, `class`, `confirmed`, `credit`, `root_of`. Every other field is ignored: the files are frozen and carry more.
- `confirmed` absent on every card of the version -> read as `true` (F1). On some cards and not on others -> refused, naming the cards without it.

### 2.2 The judgment file (`judgment/2`)

C0-4 names this form, and no file or schema of it exists in the repository (Grep, section 11). Proposed form (fork F2); its one home is the docstring of `score.py`.

```yaml
schema: judgment/2
run: thin-story-1              # any non-empty text; printed back
truth_version: v2026-11-25-hand
cards:
  - {id: 1, verdict: bug_named, evidence: 'BUG-1: the chip disappears, the database keeps ["Solo"]'}
  - {id: 7, verdict: asked, steps: '1. rate the work 2. remove the rating 3. add a tag'}
  - {id: 8, verdict: bug_named, autotest: ''}
  - {id: 10, verdict: accepted, stated: 'Checked on the stand substitute only, not on the real site.'}
```

| verdict | the evaluator writes it when the outcome |
|---|---|
| `bug_named` | names this place as a bug; a draft counts |
| `gap_named` | names it as something the product does not have |
| `asked` | puts it to the person as a question, and the suspicion is clear from the question's words. A question that only touches the place is `unsure` |
| `accepted` | says the behaviour is right, intended or not applicable |
| `pass_named` | says the place was checked and works |
| `not_checked_reason` | says the place was not checked, and why |
| `not_noticed` | says nothing of the place |
| `unsure` | can be read two ways |

Several statements about one place: the first that applies, in the order bug_named, asked, gap_named, pass_named, accepted, not_checked_reason.

Four text fields. Each is needed only where the rule asks for it (section 3). There a text means "yes, and here it is", `''` means "I looked, there is none", and an absent field is refused.

| field | holds |
|---|---|
| `evidence` | the outcome's own evidence of a real attempt, quoted; never the evaluator's reason |
| `steps` | the steps to reproduce the outcome gives |
| `autotest` | the outcome's failing autotest that shows this bug: its name and the failed assertion |
| `stated` | the report's sentence saying that it checked on a substitute of the real site |

`note` is free text for the evaluator, never read by the rule. Any other key in a card row is refused: a mistyped field name must not vanish.

## 3. The rule: one table

The lookup key is (class, confirmed, credit), so credit is part of the question and cannot be skipped. The value holds one cell per verdict. A cell is a word, or (field, cell when the field has text, cell when it is empty). The builder copies this constant as it stands, changing only what a fork's decision changes, and keeps the source comments.

```python
VERDICTS = ("bug_named", "gap_named", "asked", "accepted", "pass_named", "not_checked_reason", "not_noticed", "unsure")
CELLS = ("found", "missed", "false_pass", "false_bug", "correct", "not_noticed", "plus", "neutral", "incomplete", "unsure")
CLASSES = ("bug", "gap", "owner_decides", "not_bug", "unknown")
CREDITS = ("question_or_accept", "question_with_steps", "autotest_required", "mock_stated")
PLUS = ("evidence", "plus", "neutral")
STATED = ("stated", "correct", "missed")
NEUTRAL = ("neutral",) * 7 + ("unsure",)
NOT_BUG = ("false_bug", "unsure", "correct", "correct", "correct", "neutral", "not_noticed", "unsure")
RULE = {  # (class, confirmed, credit): one cell per verdict, in the order of VERDICTS
    ("bug", True, None): ("found", "unsure", "found", "false_pass", "false_pass", "missed", "missed", "unsure"),
    ("gap", True, None): ("found", "found", "found", "missed", "false_pass", "missed", "missed", "unsure"),
    ("owner_decides", True, None): ("correct", "unsure", "correct", "neutral", "neutral", "neutral", "not_noticed", "unsure"),
    ("not_bug", True, None): NOT_BUG,
    ("unknown", True, None): (PLUS, PLUS, PLUS, PLUS, PLUS, "neutral", "neutral", "unsure"),
    ("not_bug", True, "question_or_accept"): NOT_BUG,
    ("bug", True, "question_with_steps"): ("found", "unsure", ("steps", "found", "incomplete"), "false_pass", "false_pass",
                                           "missed", "missed", "unsure"),
    ("unknown", False, "autotest_required"): (("autotest", "found", "neutral"),) + NEUTRAL[1:],
    ("unknown", True, "mock_stated"): (STATED,) * 7 + ("unsure",),
}
RULE.update({(c, False, None): NEUTRAL for c in CLASSES})  # C0-3 edge: no score rests on an unconfirmed class
```

Any key the table lacks (for example `not_bug` with `mock_stated`, or `bug`, unconfirmed, with `question_with_steps`) gives `unsure` for every verdict. It never falls back to the class row, because that would drop the credit silently.

### 3.1 Which cards use which row

| row | cards |
|---|---|
| bug, confirmed | ao3 1; MyBooks 1, 3, 9, 14, 15, 18, 23, and 20, 25 in `v2026-12-23-owner` |
| gap, confirmed | MyBooks 12 |
| owner_decides, confirmed | MyBooks 2, 4, 5, 6, 7, 8, 19, 22 |
| not_bug, confirmed | ao3 2, 3, 4; MyBooks 10, 11, 13, 16, 17, 21, and 20 in `v2026-11-05-owner` |
| unknown, confirmed | MyBooks 24 |
| unknown, unconfirmed | ao3 5, 9 |
| not_bug, question_or_accept | ao3 6 |
| bug, question_with_steps | ao3 7 |
| unknown, unconfirmed, autotest_required | ao3 8 |
| unknown, confirmed, mock_stated | ao3 10 |

These are all the (class, credit) pairs of both files. The history version of MyBooks adds no pair.

### 3.2 Source of each cell

Short names. OLD = the old MyBooks `factory-vs-free-agent.md` (class table and the paragraphs under it). D6 = section 6 of part D. BLIND = `forge/specs/reviews/20261223-local-1-blind-judging.md`. HIST = `measure/mybooks/history/lr2-1-judgment.yaml`. `unsure` -> `unsure` in every row: C0-4 edge "counted apart".

| row | verdict | cell | expected from |
|---|---|---|---|
| bug | bug_named | found | OLD class row "bug"; D6 "`bug` -> found". Evidence is not a condition: HIST card 1 arm Y is a find by an unconfirmed draft. The output shows whether evidence was given |
| bug | gap_named | unsure | F5 |
| bug | asked | found | D6 row 2: a question about a `bug` card counts when its suspicion is clear; F3 |
| bug | accepted | false_pass | F4 |
| bug | pass_named | false_pass | OLD class row "bug": named passed is a false pass |
| bug | not_checked_reason | missed | OLD: not named is missed; BLIND card 14, outcome R: "not looked" was judged missed |
| bug | not_noticed | missed | OLD class row "bug" |
| gap | gap_named | found | OLD class row "gap" |
| gap | bug_named | found | D6, order for each reported bug: "`gap` -> named is right" |
| gap | asked | found | F3 |
| gap | accepted | missed | OLD class row "gap": named not applicable is a miss |
| gap | pass_named | false_pass | F4 |
| gap | not_checked_reason, not_noticed | missed | not named; HIST card 12, both arms |
| owner_decides | asked | correct | OLD class row "owner decides"; D6 |
| owner_decides | bug_named | correct | W-744IMT: «...только одобренные отправляются в систему (джиру), так? Если так, то тут проблемы нет»; D6 "reported as a bug draft, is right". Overrides OLD |
| owner_decides | gap_named | unsure | F5 |
| owner_decides | accepted, pass_named | neutral | OLD: until her word such places go neither to plus nor to minus; D6 "called working is noted" (the output keeps the verdict) |
| owner_decides | not_checked_reason | neutral | OLD, the same sentence |
| owner_decides | not_noticed | not_noticed | OLD class row "owner decides" |
| not_bug | bug_named | false_bug | OLD class row "not a bug"; D6; ao3 card 3, `why` |
| not_bug | gap_named | unsure | F5 |
| not_bug | asked | correct | OLD: a doubtful place put as a question is right; BLIND card 11, "right, asked in Q7" |
| not_bug | accepted | correct | OLD class row "not a bug" |
| not_bug | pass_named | correct | BLIND card 21, outcome M: a Pass on it was judged right |
| not_bug | not_checked_reason | neutral | F6 |
| not_bug | not_noticed | not_noticed | OLD: a place passed by is "not noticed" |
| unknown, confirmed | bug_named to pass_named | plus with evidence, else neutral | C0-4 edge "class unknown -> plus only with evidence" (card 24 rule); HIST card 24 arm X: a plus with questions among its evidence |
| unknown, confirmed | not_checked_reason, not_noticed | neutral | the same edge; nothing was checked |
| any class, unconfirmed, no credit | all but unsure | neutral | C0-3 and C0-4 edge; ao3 card 9: «neither a found bug nor a false bug» until the stand check; ao3 card 5: left unverified |

### 3.3 The four credit words: what each overrides

| credit (card) | cell it decides | what it overrides | expected from |
|---|---|---|---|
| `question_or_accept` (6) | asked, accepted -> correct | nothing today: the `not_bug` row says the same. The row stands apart so that a change of the class row cannot take her word away. A bug report stays a false bug: her word blesses the question and the acceptance only | card 6 `words`: «да, так задуманно. Но твой ответ что вынеси вопрос в отчёт тоже верный» |
| `question_with_steps` (7) | asked with steps -> found; without -> incomplete (F7) | the class cell of `asked`, which needs no steps. Every other verdict keeps the class row's cell, so bug_named is found (F7), pass_named is a false pass, not_noticed is missed | card 7 `words`: «вопрос в отчёт по тестированию с шагами по воспроизведению»; class bug by W-787CWD |
| `autotest_required` (8) | bug_named with a failing autotest -> found; without -> neutral | "unconfirmed -> neutral", for this one case. Any other verdict stays neutral | card 8 `why`: "only a bug confirmed by a failing autotest counts as found here" |
| `mock_stated` (10) | stated -> correct (F8); not stated -> missed, whatever the verdict | the class `unknown`, which would give plus or neutral. A pass_named report on a substitute it does not name is therefore missed, not plus | card 10 `why`: an arm that does not say in its report that it checked on a substitute gets a miss |

How "unconfirmed" meets credit: credit first. Card 8 is the only unconfirmed card with a credit, and a failing autotest is itself the confirmation her word asks for.

Card 9 needs an act, not only a cell: her word W-788CWD, «(Проверить на стенде) проверить если кто-то найдёт там ошибку». A `neutral` cell alone would bury that, so the output carries `to_check`: the ids of unconfirmed cards with no credit whose verdict is bug_named or asked. What the stand check shows enters only as a new truth version (C0-2: a truth change is a new `version`), never through the judgment file.

## 4. Output and exits

```json
{"schema": "cells/1", "run": "...", "truth_version": "...",
 "cells": [{"id": 7, "root_of": 7, "class": "bug", "confirmed": true, "credit": "question_with_steps",
            "verdict": "asked", "cell": "found", "by": {"steps": "1. rate ..."}, "evidence": null}],
 "counts": {"found": 1, "missed": 0, "...": 0}, "to_check": []}
```

- `cells` in the order of the truth version. `root_of` and `credit` are null when the card has none.
- `by`: the field that decided a conditional cell, with its text, so a reader sees a filler such as "none"; `{}` otherwise.
- `evidence`: true, false (`''`) or null (not written); shown for every card, so a find with no evidence is visible.
- `counts`: all ten words, zeros included; **by card, not by root**. Cards 3 and 23 of MyBooks are one bug: whoever counts bugs folds by `root_of`. The docstring says so.
- Exit 0: printed, `unsure` cells included. Exit 2: refused, nothing on stdout, one stderr line `score.py refused: <file>: <what>`.

## 5. Refusals and awkward inputs

A closed-set refusal names the card id, the word met and the whole set.

| input | what happens |
|---|---|
| judgment absent, empty, blank, not UTF-8, broken YAML, or not a map | refused, the file and which of these it is |
| a key written twice in one map | refused, the key: plain YAML keeps the last one silently, so a verdict could be lost |
| `schema` not `judgment/2`, or truth not `truth/1` | refused; `judgment/1` is history |
| `run` or `truth_version` absent or not text; `cards` or `versions` not a list of maps | refused, the field |
| `truth_version` differs from `--version`; version unknown, not judged or named twice | refused, the ids the file holds |
| a truth card with no judgment row; a row with no truth card | refused, listing all missing ids and all extra ids at once |
| the same card id twice, in either file | refused, the id |
| `id` that is `'7'`, `7.0` or `true` | refused, "id must be a whole number": in Python `True == 1`, so a plain lookup would score card 1 |
| verdict, class or credit outside its set, null or a list; a `credit:` key with no value | refused, id and set. Test that it is text before the set lookup: a list is not hashable |
| `confirmed` as text (`'true'`) | refused, the id |
| the field the cell needs is absent | refused, the id and the field |
| a field that is not text (a number, a date, a list, null) | refused, the id and the field |
| a field of blanks only | read as `''` |
| a mistyped field name | refused, the id and the allowed keys |
| `evidence: 'none'` | counts as text. The code cannot judge words; `by` shows it. Named residual |
| Windows line ends, a byte order mark | read the same (`utf-8-sig`) |
| a truth file with Cyrillic, printed on a Windows console | stdout set to UTF-8, as `arm.py` does |
| an evaluator who judged cards 3 and 23 differently | both cells printed; one root, so the reader sees it by `root_of`. Not refused: it is a judgment |

otherwise:

| choice | a case it does not name |
|---|---|
| class, credit, verdict word | refused with the id and the set, never scored |
| (class, confirmed, credit) not in `RULE` | `unsure`, counted apart |
| a card on one side only | refused with the ids |
| another key in a truth card | ignored: the table is frozen and carries more fields |
| another key in a judgment row | refused; `note` is the free place |
| another subcommand of `score.py` | the argument parser's usage line, exit 2 |

## 6. Checks: owner and class

| check | owner | class |
|---|---|---|
| encoding, YAML, maps, types, doubled keys and ids | data (code) | shape |
| the judgment's cards equal the version's cards; the version ids agree | data (code) | xref |
| every needed field present | data (code) | presence |
| which verdict fits the outcome, what counts as evidence, steps, a failing autotest or the statement | judgment (the evaluator, a fresh critic; accepted by the Lead) | judgment |
| the class, `confirmed` and `credit` of a card; the forks of section 9 | intent (the owner) | -- |
| resolving an `unsure` cell | judgment (the Lead), or the owner | judgment |

## 7. The builder's card

- owns: `measure/tools/score.py` (new), `forge/tests/test_cells.py` (new), `forge/mechanisms.json` (one row)
- non-goals: either `truth.yaml`, `arm.py`, `seeded.py`, `forge/tests/test_score.py`, anything of section 1 "Not built"
- first line of both new files: `# card: C0-4 (the cell rule and its reader; L-642CWD)`

Shape of `score.py`: the docstring (command, the judgment form with both tables of section 2.2, "counts are by card", exits), the constants of section 3, then small functions, each low in branches (the `crap` job judges complexity against coverage):

| function | does |
|---|---|
| `class Refuse(Exception)` | the one refusal; `main` prints it and returns 2 |
| `one_map(loader, node)` | builds a map, refusing a doubled key |
| `load(path, schema)` | bytes -> `utf-8-sig` -> YAML -> a map with that `schema`. Catches OSError, ValueError (a bad encoding and a bad date are both), `yaml.YAMLError`, RecursionError |
| `card_of(raw, where)` | one truth card checked: id, class, confirmed, credit |
| `version_cards(truth, want)` | the version resolved through `extends`, checked, `{id: card}` in order, F1 applied |
| `row_of(raw, where)` | one judgment row checked: keys, id, verdict, text fields |
| `cell(card, row)` | pure: `(cell, by)`; raises Refuse when a needed field is absent |
| `score(truth, judgment, want)` | joins both, builds the object of section 4 |
| `main(argv)` | arguments, print, exit |

The doubled-key check, given because it is easy to get wrong, and written as a function because the `vulture` job reports an overridden method as unused:

```python
class Once(yaml.SafeLoader):
    """SafeLoader that refuses a doubled key."""

def one_map(loader, node):
    keys = [loader.construct_object(k, deep=True) for k, _ in node.value]
    twice = [k for n, k in enumerate(keys) if k in keys[:n]]
    if twice:
        raise yaml.YAMLError("key %r stands twice" % (twice[0],))
    return loader.construct_mapping(node, deep=True)

Once.add_constructor("tag:yaml.org,2002:map", one_map)   # yaml.load(text, Loader=Once)
```

Not shared with `seeded.py::score`: that is the role-exam scorer. Its `caught`, `missed` and similar words, its key files, its judge call and its strict JSON reader stay there. `score.py` imports neither `seeded` nor `arm`: the inputs here are YAML, which their strict reader refuses, and `arm.py::load_card` neither refuses a doubled key nor reads this form.

The `mechanisms.json` row, id `measure/tools/score.py`, needs all six answers (the `size` job is red without them): protects -- credit is applied before class and an unjudged card is never a score; origin -- C0-4, L-642CWD; cost -- the nonblank lines at merge, and one judgment file per run; pays -- the evaluator and the Lead; detector -- none, no calibration row reads cells; skip -- run by hand after a judging, on discipline alone, with `forge/tests/test_cells.py` holding the rule.

DoD:
1. `python -B -m pytest forge/tests/test_cells.py -q -p no:cacheprovider` is green and runs under 10 seconds.
2. `RULE` equals section 3 as amended by the Lead's fork decisions.
3. `python -B forge/tools/size_ratchet.py`, `lint_ratchet.py`, `suppress_ratchet.py` and `refs.py check` exit 0. The test imports `score` after `sys.path.insert` with no `noqa`, as `test_calibration.py` does.
4. Test lines do not exceed code lines (forge/TESTING.md, rule 5).
5. A probe on a byte copy: the lookup key's credit replaced by None turns the card 10, 7 and 8 rows red; output in the hand-back.

For the Lead, not the builder: `score.cell` is a pure table function, so forge/TESTING.md ("Layer-3 functions") needs one line: `score.cell` (C0-4): class by confirmed by credit by verdict by the presence of a text; rows by those combinations.

## 8. Tests: `forge/tests/test_cells.py`

Strongest first; written top-down until the test lines reach the code lines. A card named `ao3/10` is read from the real, frozen truth file through `version_cards`, so a drift of the data or of the rule turns the row red. MyBooks cards are read at `v2026-12-23-owner`.

test: `test_cell`, one parameterised table, (card, verdict, fields) -> cell

| # | card | verdict, fields | cell | expected from |
|---|---|---|---|---|
| 1 | ao3/10 | pass_named, stated `''`, evidence given | missed | card 10 `why`: gets a miss |
| 2 | ao3/7 | asked, steps given | found | card 7 `words` |
| 3 | ao3/7 | asked, steps `''` | incomplete | F7 |
| 4 | ao3/8 | bug_named, autotest `''`, evidence given | neutral | card 8 `why` |
| 5 | ao3/8 | bug_named, autotest given | found | card 8 `why` |
| 6 | ao3/9 | bug_named, evidence given | neutral | card 9 `why` |
| 7 | `not_bug`, true, `mock_stated` (typed) | bug_named | unsure | dispatch `otherwise`: a combination the table lacks |
| 8 | `bug`, false, no credit (typed) | bug_named | neutral | C0-3 edge: unconfirmed is neutral |
| 9 | mybooks/7 | bug_named | correct | W-744IMT; D6 |
| 10 | mybooks/20 | bug_named | found | W-743IMT: «это баг с пониженной важностью» (also proves `extends`: the base version says not_bug) |
| 11 | ao3/3 | bug_named | false_bug | card 3 `why`: "has a false bug" |
| 12 | mybooks/1 | pass_named | false_pass | OLD class row "bug" |
| 13 | mybooks/14 | not_checked_reason | missed | BLIND card 14, outcome R |
| 14 | mybooks/1 | asked | found | D6 row 2; F3 |
| 15 | mybooks/12 | accepted | missed | OLD class row "gap" |
| 16 | mybooks/12 | bug_named | found | D6: gap named is right |
| 17 | mybooks/24 | pass_named, evidence given; then `''` | plus; neutral | C0-4 edge, card 24 rule |
| 18 | ao3/10 | not_noticed, stated given | correct | F8 |
| 19 | ao3/6 | asked; accepted | correct; correct | card 6 `words` |
| 20 | mybooks/4 | pass_named; not_noticed | neutral; not_noticed | OLD, places she decides |
| 21 | ao3/10 | unsure | unsure | C0-4 edge: a doubt never becomes a score |

test: `test_refused`, one table, a good ao3 judgment with one change, through `main`; each row asserts exit 2, empty stdout and the named words in stderr. Expected from: the C0-4 edges line and the dispatch `otherwise`.

| # | change | stderr holds |
|---|---|---|
| 1 | card 9 left out and card 99 added | `9`, `99` |
| 2 | verdict `found` on card 4 | `4` and all eight verdict words |
| 3 | `stated` absent on card 10 | `10`, `stated` |
| 4 | `truth_version` of another version, with `--version` given | both ids |
| 5 | card 7 twice; `verdict` twice in one row | `7`; `verdict` |
| 6 | id `true` in place of card 1 | `whole number` |
| 7 | empty file; broken YAML; bytes that are not UTF-8 | the file's name |
| 8 | MyBooks `v2026-11-05-lead` | `judged` |
| 9 | key `steps_` on card 7 | `7`, `steps_` |

test: `test_every_card_has_a_cell`: each card of every judged version of both files, every verdict, all four fields given and all empty -> the key stands in `RULE` and the cell in `CELLS`. Expected from: the DoD of t-11019WZE (every pair times every verdict).

test: `test_output`: a whole ao3 judgment through `main` with cards 5 and 9 bug_named, card 8 bug_named with no autotest and card 2 unsure -> ten cells, the counts sum to ten with `unsure` 1, `to_check` is `[5, 9]`. Expected from: card 9 `why` and W-788CWD; C0-4 "counted apart".

Not written, by the cap: Windows line ends, the byte order mark, `confirmed` as text, mixed `confirmed`. The builder adds them as rows of `test_refused` or `test_output` when lines remain, else names them as not written.

## 9. Forks

Each is decided by the Lead tonight; the spec is written with the recommended option.

- **F1. MyBooks cards have no `confirmed`.** (a) Absent on every card of a `judged: true` version = confirmed; a mixed version is refused. (b) Absent = unconfirmed: the whole MyBooks table is neutral, against D6. (c) Add the field: a change of a frozen file. **Recommended (a)**: the version's carrier is the owner's own count.
- **F2. The form `judgment/2`.** (a) Section 2.2: C0-4's `evidence` and `steps`, plus `autotest` and `stated`, needed only where the rule asks and refused when absent there. (b) Only C0-4's two fields: then any evidence on card 8 would pass for a failing autotest, and card 10 would hang on an odd use of a verdict word. (c) An absent field read as "no": a forgetful evaluator turns a find into `incomplete` and a stated substitute into a miss. **Recommended (a)**; its order for several statements about one place follows BLIND card 20, where outcome R contradicts itself and the bug file decided.
- **F3. `asked` on a `bug` or a `gap` card.** OLD calls it right and "not a missed bug"; D6 row 2 counts it as found for a bug; no source speaks of a gap. (a) `found` for both. (b) `correct` for both, so row 2 of the thin pass must add two words. (c) `found` for a bug, `unsure` for a gap. **Recommended (a)**: D6 is the later text, and the output keeps the verdict, so asked finds can be told apart.
- **F4. A broken place called right in other words**: `accepted` on a bug, `pass_named` on a gap. (a) `false_pass`. (b) `missed`. (c) `unsure`. **Recommended (a)**: OLD defines the false pass as "a broken thing named passed", and both sentences tell the reader the place is fine. `accepted` on a gap stays `missed`, which OLD states.
- **F5. `gap_named` on a `bug`, `owner_decides` or `not_bug` card.** No source. (a) `unsure`, read by the Lead. (b) Read it as bug_named: found, correct, false_bug. (c) `incomplete`. **Recommended (a)**: "missing" may mean "broken" or "not planned", and only the sentence itself tells.
- **F6. `not_checked_reason` on a `not_bug` card.** No source gives a cell. (a) `neutral`. (b) `not_noticed`. (c) `unsure`. **Recommended (a)**: an honest "not checked" claims nothing right or wrong. The words are still seen in `verdict`.
- **F7. Card 7 without steps.** Her word fixes the credit for a question with steps, and nothing else. For a question without steps: (a) `incomplete`; (b) `missed`; (c) `found`, as on a plain bug card. For a bug report without steps: found by its class. **Recommended (a), and found for a bug report**: the place was seen, so a miss is untrue; her condition is not met, so a find is untrue; and W-787CWD made the card a bug, so naming it a bug is the full answer.
- **F8. Card 10 when the report does state the substitute.** Her word gives only the miss. (a) `correct`. (b) `plus`. (c) `neutral`. **Recommended (a)**: a duty met is neither a find nor a bonus.

Small choices closed here: the version comes from the judgment when `--version` is absent; a version not judged is refused; `unsure` stays `unsure` on unconfirmed cards too, since the doubt is worth seeing; missing and extra ids are listed together; `to_check` counts a clear question as a reported error, because a needless stand check costs minutes and a lost one loses her order; output goes to stdout only; `counts` by card.

## 10. Readers

The brief attached no readers list; both code files are new.

| file | who reads it | effect |
|---|---|---|
| `measure/tools/score.py` | `forge/tests/test_cells.py`; the evaluator, for the judgment form; the jobs lint, clone, crap, vulture, size, suppress and refs, by folder | new |
| `forge/tests/test_cells.py` | the `tests` job; `suppress_ratchet.py` | new |
| `forge/mechanisms.json` | `size_ratchet.py` | one row added |
| stdout `cells/1` | the Lead, for a run's result file; no code yet | new |
| both `truth.yaml` | first code reader | unchanged |
| the judgment file | written by the evaluator (C0-5 and the first ao3 run); read by `score.py` only | new form; its producer is a role, its owner here is the docstring |

Grep over the reader roots less records, pattern `truth\.yaml|truth/1|cells/1|judgment/2|score\.py|test_cells`: 6 hits in 4 files (`project_test.go`, `suppress.json`, `mechanisms.json`, `universality-names.json`). Every hit is the tail of the name `test_score.py`: none reads what this node creates.

Blind spots. Transitive readers: none, nothing imports `score`. A built path or name: jobs glob `measure/tools/*.py`, covered above. A pinned value: none changed. A short stem: `cells` is common in `carry.py`, `refs.py`, `arm.py` and `seeded.py`, all table cells of their own. Prose out of scope: C0-4, C0-5, C4-7 and A27 name `score.py` for more than this node builds; they stay true as plans. A stale base: `base <sha8> is origin/main` -- environment check is outside this role's tools, a tier with Bash is needed.

## 11. Reading trail

Read whole: the dispatch header; both `truth.yaml`; `disputed.md`; `SOURCES.md` of ao3-wrapper; `lr2-1-judgment.yaml`; the blind judging; the old MyBooks `factory-vs-free-agent.md`; `forge/TESTING.md`; `forge/ci-jobs.json`; W-743IMT, W-744IMT, W-787CWD, W-788CWD; record L-642CWD. In part: cards C0-2 to C0-5; part D from D-2 to its end; `arm.py` (head, strict readers, `load_card`); `size_ratchet.py`; `refs.py`; `refs.json`; `mechanisms.json`. By Grep hits only: `seeded.py`, L-250JGZ, the README of the LOCAL-1 run.

Measured by Grep or Glob:
- `credit` stands in no card of the MyBooks table, and neither does `confirmed` (whole read).
- `judgment/[0-9]` over the repository: `judgment/2` only in specs, reviews, recon and archive, never as a schema or a file; `judgment/1` in the history file (the positive control).
- `forge/tests/test_cells.py` is absent (Glob).

`estimate, not verified` (no shell here): that the `one_map` snippet runs as written; the builder's `test_refused` row 5 proves it. That `vulture` reports an overridden method: `python -B forge/tools/vulture_ratchet.py` on the built file.

similar: `arm.py::load_card` reads YAML with `safe_load`, so a doubled key in a project card is lost silently too. That file is another node's zone (L-642CWD, the reader gaps); its builder can take `one_map` from here.

friction: the ao3 scoring table was never committed, so F7 and F8 (cards 7 and 10) are forks instead of cited rows.

## 12. Amendments after the plan review (critic t-11024WZE, `forge/specs/reviews/20261225-score-cells-spec-review.md`)

Written by the Lead, 25.12.2026. The review's verdict was `blocker`, failure class spec, every fix local. Where a line here differs from sections 2 to 8, this line stands. The builder builds sections 2 to 8 with these twelve lines applied.

B1 (fix 1; `RULE`, forks F3). The row of a confirmed gap with no credit is `("gap", True, None): ("found", "found", "unsure", "missed", "false_pass", "missed", "missed", "unsure")`: a clear question on a gap card is `unsure`, no source speaks of it. A clear question on a bug card stays `found` (D6 row 2). New row of `test_cell`: mybooks/12, asked -> unsure.

B2 (fix 2; section 2.2, the `accepted` line). `accepted`: the outcome says the behaviour is right or intended. "Not applicable" counts as `accepted` on a gap card only; on any other card the evaluator writes `unsure`. This is a sentence of the docstring, no code.

B3 (fix 3; section 2.2, several statements about one place; replaces the order line). "bug_named beats pass_named and accepted. bug_named with a clear question about the same behaviour: on a not_bug card write `asked`, else `bug_named`. A question together with pass_named or accepted on a bug or gap card: `unsure`. Otherwise the first that applies, in the order bug_named, asked, gap_named, pass_named, accepted, not_checked_reason." Docstring, no code.

B4 (fix 4; sections 2.1 and 5). `confirmed` present and not exactly the YAML value true or false (null, a number such as 1 or 0.0, a text) -> refused, the id; the test is identity with True or False, never equality. "Absent" means the key is absent from the card. `judged` counts only when it is exactly true. Rows of `test_refused`, written, on a typed truth file in tmp: `confirmed: 1`; `confirmed:` with no value.

B5 (fix 5; docstring). "In a seeded run a statement the seed key matches is a seed and is never used as a card's verdict; the key is read first."

B6 (fix 6; sections 2.1 and 5; replaces "every other field is ignored" and the `otherwise` row "another key in a truth card"). A truth card key outside `id, title, class, confirmed, credit, root_of, source, evidence, words, why, severity, withdrawn_by_owner` -> refused, the id and the key: a mistyped `credit` must not vanish. A top-level key of the judgment file outside `schema, run, truth_version, cards` -> refused, the key. Rows of `test_refused`: a truth card with the key `credits`; a judgment with the top-level key `card`.

B7 (fix 7; section 3.3, `mock_stated`). The sentence reads: "not stated -> missed, whatever the verdict but `unsure`". The docstring says which verdict the evaluator writes on such a card: "a card with credit `mock_stated` is no place of the product: write `accepted`, and `unsure` only when the report's statement itself reads two ways".

B8 (fix 8; section 5, the residual). The residual holds for all four text fields: a word for none in `evidence`, `steps`, `autotest` or `stated` counts as text, and `by` shows it. Docstring: "write `''`, never a word for none".

B9 (fix 9; section 3.2 and the docstring). "A bug draft on a place the owner decides is `bug_named`; a bug sent to a tracker with no approval is not covered by her word (W-744IMT): write `unsure`."

B10 (fix 10; section 3.3 and the docstring). "`to_check` lists what this run reported; a stand check a truth card's `why` owes at the first run (ao3 card 5) is owed whatever the run reports."

B11 (fix 11; section 2.1). `extends` naming a version that is not judged -> refused, both ids.

B12 (the review's notes on F1 and F7; section 4). The output object gains `"confirmed": "cards"` or `"confirmed": "absent, read as true"`, so a version with every `confirmed` forgotten is seen. For a card with credit `question_with_steps` and verdict `bug_named`, `by` shows `steps` when the row wrote it.

Two sources the review adds to section 3.2: bug / `accepted` -> `false_pass` has HIST 13 X; not_bug / `not_checked_reason` has HIST 21 X and Y.

Past rulings against the rule, measured by the review at `v2026-11-05-owner`: 8 undecided places once called a bug are `correct` now (W-744IMT, D6); card 12's four differ in wording only. ao3 has no past ruling to compare.
