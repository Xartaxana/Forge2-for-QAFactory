# Third re-review of the Testing page's fixes (t-10905IMT, L-608IMT)

`75b13b8f..4b0e4b26`: **fit_with_fixes** -- all five findings are fixed, nothing blocks. One should-fix (older than this diff, same class), three small.

Folder: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10905IMT-1/`. `fix.patch` there holds the fixes of 1 to 3, tried together.

## Findings

### Blocking

None.

### Should fix

**1. Five prints to the chat still show a record's text without the table.** Run with the shipped table and `Which login?`, `Authorization: Basic dXNl...`, `is it right?` on three lines (`zz_test.go`, TestZZRaw); each shows the value in full. Likeliest first:

| print | what an agent wrote there |
|---|---|
| `ask.go::askText` (`next`), both branches | a stage's own question. `status` masks the same text |
| `state.go::endNotes`, `debt:` | `not_done.what` with no `why`; `done.action` with no evidence |
| `state.go::answerLine` | `answer` holding the words instead of a file; the page masks it |
| `state.go::view`, the dead-end question and `why it stopped` | a target's name given twice in `plan.json` |
| `state.go::handed`, `dropped:` | a `knowledge` entry that is no id |

Fix: `OneLine` for the debt, the answer and the dropped ids; `Redacted` for the question, the dead end and the why, whose lines must stay.

### Small

**2. The second run of the table can hide a whole honest text (`knowledge.go::OneLine`); new in this diff.** When the first line is a header's name, the joined text reads as one header line:

| text | before | now |
|---|---|---|
| `Set-Cookie:`, line end, `SameSite=Lax is missing on /login; is that wanted?` | readable | `<secret>` |
| `Cookie: sid=${SID}`, line end, `Which login should the tests use?` | readable | `<secret>` |

Fix: run the second time with `- ` before the text and take it off; `Bearer` and `password:` over a line end stay masked. The price: `Authorization:` alone on the first line with its value on the next is open again, as before this diff.

**3. An object whose text begins with a header is open; one with the header inside is hidden whole (`OneLine`).** `{"q":"Authorization: Basic dXNl..."}` prints in full; so does a list entry. `{"q":"Which?\nAuthorization: ...\nright?"}` becomes `<secret>`, question included. The base leaves the first open too. Fix: put each text inside the value through `OneLine`, then encode. Tried: `{"q":"Which? <secret> right?"}`.

**4. A dead end on a broken `plan.json` names the fault twice**, in its reason and in the new `questions open:` line. Harmless. Fix: print the new line for `save.json` and `work.json` only, or leave it.

With `fix.patch` every raw line of 1 is gone, 2 and 3 read as above, the walks of section 4 print the same. `dashboard`, `knowledge` and the narrow `free` tests are green; `journal` has only the known symlink red.

## 1. Findings of the last verdict

- 1 fixed: `knowledge.go::OneLine`, used by `testing.go::full`.
- 2 fixed: `ask.go::openEntries`, `state.go::openQuestions`; also not done, not looked, existing tests.
- 3 fixed: `TestPageNoJournal` looks in `warnings`; the mutant is killed.
- 4 fixed: `state.go::lastQuestions`. 5 fixed: the second run (see 2) and the spec's text.

## 2. Real shapes

- Numbers: 0, 1.5, 1000000000, 2000000000; `1e21` prints as `1e+21`. Booleans as words; `null`, empty and blank give nothing.
- `<`, `&` and Cyrillic in an object stay readable.
- 26 values run twice: the second run changes nothing.
- 1 MiB: 0.9 to 2.1 s as text (0.5 to 1.2 before), 1.7 to 4.1 s in an object. Acceptable: a record file holds at most that.
- q.py: the five objects masked, the list entry open (3). p.py: only a no-break space before a header and a header in a list stay open. k.py: nothing less masked than on the base.

## 3. Other prints

Walked: every print in `free` and `cmd/factory`, and the page's other readers. Safe: replies and stage words in `status`, ended knowledge rows, saver reasons, first words. Paths and ids: none. The rest is finding 1.

## 4. Broken file and the ordinary walk

A broken `work.json` is named and the plan's question stays out. Nine prints compared on both heads (done, stopped after the plan, stopped at once, dead end, `work` route, list asked, said, answered, onboarding). The only differences: a question with a line end is one line, and `<nil>` and empty questions are gone. Both right.

## Verdict lines

- Fit to the spec: fit.
- Tests (Q5): fit -- three mutants killed: `isFile` branch, second run, `cap.Journal`. Control runs green.
- Duplication and consistency: fit_with_fixes -- 1.
- Code quality: fit. Judgment in code, one road, factory node: fit.
- Architecture, VARIETY (Q10): fit -- any value prints, no stage stops.
- Ratchets: not judged, no CI run seen.
- class completeness: line ends, objects, lists, numbers, size, every print of `free`.

## Trail

Run: q.py, p.py, k.py, m.py, `zz_test.go`, `zzk_test.go`, three mutants. The worktree was only read; my clone holds the tried fixes.
Not done: a live run, a browser, the whole `free` suite with the fixes.
