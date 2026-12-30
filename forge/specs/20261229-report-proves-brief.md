# Brief: a report proves each of its conclusions (L-740CWD, W-963CWD)

The owner's word (29.12.2026): "есть ли подтверждение каждому багу, есть ли анализ рут кос, есть ли скриншоты и список кейсов которые прошли что бы мы точно знали что работает и было проверено ... Может ли пользователь полагаться на нашу фабрику что бы уверенно сказать что-то о продукте и подтвердить это всё данными из отчёта?"

Measured on the fifth pass and the bugs of the sixth pass's first story: `measure/runs/20261228-story-thin-5/reader-audit.md`. What it shows: every bug has an evidence file and none in the stories is false; the rest comes and goes between runs.

What is wanted, in the project's own form wherever it keeps one:

1. A bug always carries its cause in words, with how far it is established (seen in a run or a place in the code, or "not established" with the readings tried). Today `factory/craft/red-analysis.md` asks for the cause, `factory/craft/bug.md` does not list it among what a bug carries, its example has none, and the story's record keeps only the class (`product`, `test`, ...). Cause in 0 of 24, 1 of 29, 0 of 30, then 25 of 25 files.
2. A bug always says how many times it was tried and how many it showed. The craft page asks for it in a line apart; 4 of 24, 5 of 29, 5 of 30, 0 of 25.
3. A fault that is seen on a screen has a picture that shows it, named in the bug; for one that is not (an answer of the API, two orders in the record) the output that shows it. 18 of 24, 25 of 29, 20 of 30, 17 of 25; which of the rest should have had one is not counted.
4. A passed expected result names what shows it: its test, or the evidence file of the look. In story 1, 14 passed results said "by hand" or "one look was enough", some with no file.
5. A plain request (no story) also leaves the person a list of what was checked and passed, each with what shows it; today there is a table by area and a count of tests. The depth stays the request's own: a one-line question gets no list.
6. A count in the report of how many green tests were shown to fail on a broken product stands beside the count of green tests, in one form. Whether the factory must show it for the main requirements waits for the owner; write item 6 so that a later sentence can be added.

Limits: the owner wants less noise and few rules (W-913CWD, 29.12.2026: "слишком много правил и тестов"), and no line numbers in links (W-944CWD). So: change the sentence that is there before adding one; a self-check line instead of a new gate; no new code unless the record's print cannot carry item 4 otherwise, and then as a proposal with its price in lines; no new stage or file. The three homes: the bug page, the report page, the tester's brief. Say for each item which of the two roads (story, plain request) has it already.

Память: корневая причина; скриншот; воспроизвод; доказательств / root cause; screenshot; reproduc; evidence -- W-142 and W-425JGZ (screenshots serve the person's look at manual cases, and stay out of the repository), W-583PGG (a picture is asked for only where there are screens), W-899CWD (several reds of one cause: rare and allowed), W-759IMT (the words that confirm a bug; read it before wording item 2).
