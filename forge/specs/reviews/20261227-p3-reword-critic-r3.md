# Critic, round 3: principle P3 in the owner's own words (commit 9ffeb572), t-11161TFE

**Verdict: fit_with_fixes, 0 blocking.** The P3 line is a faithful rendering of W-860TFE. The clause of `factory/RULES.md` that cites it says slightly more than she did, and one record still waits for an answer she has given.

## Findings

**F1. Does not block; fix in this round. factory/RULES.md:17, "predictable routine is run by code".** Two faults in one clause:

- It is harder than her words. She said «всё ещё лучше отдать коду», "still better given to code": a preference. "Is run by code" is a flat statement, and it is not wholly true of the shipped program: the agent itself calls `factory free next` and `factory free said`, and writes the person's reply to a file (`factory/START.md:31`). Failure: a critic who reads the rule literally calls each of these a breach.
- `(P3)` now stands after the gate check and the print. The new P3 says nothing about either; they come from D-89IMT ("code still prints the next brief and checks each stage at its gate"). Failure: a reader who opens P3 for that fact does not find it.

Replace from "the agent starts the stages" up to and including "what comes next (P3);" with:

> the agent starts the stages, and predictable routine is better given to code (P3): at a stage transition code checks the finished stage at its gate and prints what comes next (D-89IMT);

Row 39 of the sweep list quotes the clause and must follow it.

Why it does not block: the direction is hers, and the clause it replaces on main ("routine commands are run by code") was just as flat.

**F2. Does not block; fix in this round. `forge/worklist.yaml:746`, L-689TFE.** `note_ru` still says «формулировка ждёт её согласия», and the last history note says "the wording waits for her agreement". She answered with W-860TFE. Fix: `worklist.py set L-689TFE` with `--note` saying that W-860TFE gave the wording, and `--note-ru`:

> Список мест первого прохода (336 мест) и черновик пар ждут проверки Архитектора: 26 мест без карточки, 10 побочных находок. Принцип P3 записан словами владельца (W-859TFE, W-860TFE).

The `open` field of W-859TFE has the same phrase. That store is append-only and W-860TFE, the next record, answers it: nothing is owed there.

## Edges

- **E1: holds.** «стадии запускает агент» -> "Stages are started by the agent". «предсказуемую рутину всё ещё лучше отдать коду» -> "predictable routine is still better given to code". Both clauses, "predictable", "still" and "better" are kept; nothing is added.
- **E2: holds.** W-859TFE asked for the rewrite, W-860TFE gives the words and is named as deciding, and W-421HOU's wording is the one replaced. The form follows the head of the file and its neighbours P1, P18 and P31.
- **E3: holds in part (F1).** The agent starts the stages: true, `next` writes a brief and prints the door to it (`next.go`, `hand`). Code checks the finished stage, then prints what comes next: true (`leadOn`: `gateHanded`, then `stages`). The sentence is grammatical.
- **E4: holds.** P1 (the role calls the script and decides), P22, P26 and P27 (code owns data, the role owns judgement) agree: "predictable routine" takes no judgement from a role. D-89IMT agrees: the agent leads the stages. What it says of printing and gates is not in P3 now, but stays in D-89IMT and in the RULES.md clause.
- **E5: holds.** No live text carries either rejected wording. What is left is history: the `asked` field of W-860TFE, row 30's account of the day, and the earlier verdicts. "Code starts no stage" in pair 1.1 and in FACTORY.md is not a rejected wording and is true.
- **E6: holds.** Rows 30 and 39 quote both texts exactly; item 5 names W-860TFE as the line's wording and quotes her Russian words, not the English line. Recount from the 97 rows: 336 places, fixed 21, true today 32, history 18, with a card 239, no card 26, questions 0. The head agrees and was not changed.

## The first verdict's findings

- **F1 ("no command" is false): moot.** The line makes no claim about commands.
- **F2 (subagents, who calls): moot.** The line does not say who calls commands. "The agent" starts the stages, as in D-89IMT, which still holds the subagent clause.
- **F3 (order, other results, the question's way back): moot for P3**, which no longer describes the transition. Met in RULES.md: check first, then "what comes next".
- **F4 (what decides): met.** W-860TFE is named as deciding.

## Verdict lines

- forge/PRINCIPLES.md P3: fit -- faithful to W-860TFE
- annotation of P3: fit -- names the words, what decides and what is replaced
- factory/RULES.md clause: fit_with_fixes -- a preference made flat, `(P3)` on a fact of D-89IMT (F1)
- forge/owner-words.yaml W-860TFE: fit -- her words match the reply quoted in this review's launch context
- sweep list rows 30 and 39, pairs item 5: fit -- quotes and counts agree; row 39 follows F1
- record L-689TFE: fit_with_fixes -- still waits for her agreement (F2)
- Q1 fit to the spec: fit_with_fixes -- E3 in part
- Q2 silent points: fit -- the commit left none open
- Q3 seams: fit -- one line or clause per place, nothing reordered
- class completeness: axes walked: both rejected wordings in English and Russian, citations of P3, "waits for her agreement"; neighbours: P1-P32, the Refusals and doors bullet, FACTORY.md on who starts stages; leftover: F2
- Q5 tests: n/a -- no behaviour and no test changed
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped as in the trail; FACTORY.md agrees
- Q7 CODE QUALITY: none found: no code in the diff
- Q8 hygiene: fit -- no CR in the two rule files, `git diff --check` empty
- Q9 ratchets: none raised in the diff
- Q10 architecture and VARIETY: fit -- wording only; AR-11, AR-12, AR-25 named as read, none changed; no unknown value touched
- Q11 judgment into code: fit -- only predictable routine goes to code
- Q12 one road: fit -- no harness, language or project named
- factory node: n/a -- wording only, no program behaviour; it holds on any harness, since none is named
- otherwise: fit -- choice: routine to code or not; case tried: work that is not predictable stays with the role (P1, P27). Choice: what follows a stage; case tried: a failed gate, taken by "what comes next"
- replacement texts: F1, F2 re-read; not re-read: none
- probe: none -- a wording diff, no new behaviour

## Trail

- Read: the diff of 9ffeb572 (the journal part not read); PRINCIPLES.md whole; the Refusals and doors bullet; both earlier verdicts; `factory/tools/free/next.go` lines 1-230; START.md:31; FACTORY.md lines 40-62; the list's head and rows 30 and 39; pairs item 5.
- Records: W-860TFE, W-859TFE, W-421HOU, D-89IMT by `words.py show`; L-689TFE by `worklist.py show`.
- Searches: `git grep -nIiE`, without `logs`, `measure` and `forge/archive`. "commands the work needs|call the commands|calls the commands": two hits, both history. "code starts no|starts no command|starts nothing": no live rule text; its hits in code comments, specs and the pairs draft are the positive control. Russian, "код не запускает|запускает код|вызывают агенты" and like forms: hits only in records and dated specs, which are the control.
- F1's replacement tried in a scratch clone: `words.py check` exit 0, `rule_cuts.py` still 1 covered.
- `python -B forge/tools/words.py check; echo exit $?` -> `exit 0`; `python -B forge/tools/rule_cuts.py | tail -1` -> `cuts: 1 fragments, 0 ids gone, 1 covered`.
- Not done: full test sets and CI, by the dispatch.
