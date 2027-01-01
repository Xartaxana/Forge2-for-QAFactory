t-11840CWD | critic | reviewed: 7edfbf2c7d | verdict: fit_with_fixes

One new finding, a text; it does not block, fix before the merge. CI of this commit is green (run 53130208739).

## The ten findings
1. Gate advice: fixed. An obeyed line now gives the defect its own row's id and file.
2. `part_stop`: fixed; `TestShippedStoryWalk` passes.
3. Stop at a write question: fixed; "no" alone still goes to the question's command. The text we gave opens N1.
4. The last lost question: fixed. 421 real and test requests here with 195 `waiting` rows: no false gap. A person's own file stops nothing.
5. Masking: fixed. 60,000 random texts: never shows the test value where the earlier order or the knowledge view hid it.
6. `--chain`, `--trace`: fixed. 13 real records that load print the same bytes as at 12620c68b in all four forms.
7. `docs/story.md`: fixed.
8. Words with no step left: fixed in all three places.
9. Notes, `qa-collect`: fixed, agrees with `docs/collect.md`.
10. Notes, "Owed" 2: fixed.

## Left knowingly: the reason holds
- Knowledge view: in the same 60,000 texts it shows more than the new masking in 104, each with an invisible mark. The function is the same in 1.3.0 (056748d1).
- A stop's list: with today's patterns the write check refuses all three marked shapes I tried, so only a pattern newer than the row is left.

## New finding
**N1. An answer given together with "close it" is lost at the final list.** `factory/data/craft-pages.yaml`, `command_text`, fifth item; `START.md`, "when they ask to end the request". Case: the finished work shows its list; the person writes "1 yes, a bug; 2 as intended; close it". The new sentence orders `--choice stop` "before anything else". `free.go::closeList` then closes the request and takes no reply in; a later `said` answers "no stage reads them". Before this commit the list's own order came first ("if they want it taken in, run `next` instead"). Not blocking: none of the 21 real replies to a list asks to close; but it cannot be undone.

Command text, after "ask them in one line which, and wait." (the golden follows):
```
A reply that also answers a question of the finished work's list is given to the `free said` command of that print instead, and then you run `<factory> free next --task <id>`: a stop would take no answer in, and the list is not shown again.
```
`START.md`, in place of the brackets:
```
(a no to the question alone is not that; a reply that also answers a question of the finished work's list goes with `said`, then `next`, since a stop takes no answer in)
```

## Standing questions
- Spec and edges: fit but N1. Question file there: no gap. Row with no fields, list with no text: as before. Failed load: its error, no panic (7 old records). Mark inside an innocent word: the word stays. "stop" as an offered word of a dead end, a ceiling or the list: the same command the print gives.
- Tests: fit. They would have shown each effect failing: three mutants killed.
- Duplication: none found (`masked` uses `HiddenSpans`, `hide` replaces the old loop). Code quality: none found.
- Seams, one road, VARIETY: fit.
- otherwise: a word neither stop nor answer goes to the work in their words; at a question with offered words these are shown once more; "may mean either" is asked; stop with an answer: N1.
- class completeness: stop (write question, dead end, ceiling, list, story stop), masking (row, chain, trace, view, stop list), lost file (middle, last, stray).
- replacement texts: N1 both re-read; traced on "close it", "1 yes, close it", "no", "deny, and stop"; a near-identical wording ran green in a clone (`host_adapter`, `pages_check`, `rows`).

## Trail
Read: the diff whole; the code and prints around each change.
Ran: `TestRecordVerb`, `TestShippedStoryWalk`, `TestAskAndSaidRefusals` green on the worktree.
probe (`mutate_once.py`, in my clone, control green each time): the wait's numbers ignored: killed; any file kind counted: killed; the reading as shown dropped from `masked`: killed.
