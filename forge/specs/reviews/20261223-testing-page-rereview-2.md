# Second re-review of the Testing page's fixes (t-10904IMT, L-608IMT)

`93f0902a..75b13b8f`: **fit_with_fixes** -- the blocker is gone and nothing blocks. Three should-fix findings, two small.

Folder: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10904IMT-1/` (k.py, m.py copied; p.py, q.py new).

## Findings

### Blocking

None.

### Should fix

**1. An object in a record field shows a secret the base masked (`dashboard/testing.go::full`, `default:`).** q.py, one entry of `questions_open`; the gate accepts an object there:

| entry | base `0d4f7120` | head |
|---|---|---|
| `{"Authorization":"Basic dXNl..."}` | `<secret>` | `map[Authorization:Basic dXNl...]` |
| `{"q":"which?","cookie":"sid=dXNl..."}` | `<secret>` | the value in full |

Why: the secret table reads JSON, not Go's `map[...]`. `fmt.Sprint` came with the first fix round, on the first review's advice (its finding 13); the last re-review missed it too. Not blocking: the brief asks for text there, and the key must be a header name.
Fix: `case string: s = x`, and in `default:` a `json.Encoder` with `SetEscapeHTML(false)`, so `&` and `<` stay readable.

**2. The other door that joins before the table: `free/ask.go::openEntries`.** It joins each open question to one line; `openList` runs the table only after that. A throwaway test with the shipped table and the question `Which login?`, `Authorization: Basic dXNl...`, `is it right?` on three lines: `questions/1.json` and the chat list hold the value in full. The page masks the same question.
Its neighbour `free/state.go::openQuestions` prints the same entries with no table and with their line ends, so `free status` after the end shows the value too.
Neither is new, but both are this fault class.
Fix: `knowledge.OneLine` in both.

**3. Nothing guards the journal's warnings in the Warnings view (`page.go::warnings`).** The code is right. The mutant that drops `b.cap.Journal` there survives: `TestPageNoJournal` searches the whole page, and the Testing tab now holds the same words.
Fix: that test looks in the `warnings` section.

### Small

- **4.** `testing.go::requestTab`: the comment "the first that reads, as the end print takes its questions" is no longer true. The page stops at a broken `work.json`; the end print (`state.go::view`) still passes over it and prints the plan's old question (run: `question open: PLAN OLD`). Fix: the end print stops at the first file that exists, or the comment says they differ.
- **5.** `Bearer`, line end, token: masked in the request, open in a record field (p.py; on the base too). `OneLine` does not read the joined line again. Fix: `Redacted` once more on its result. The spec's JSON still has the old `severity` text (`not set` when the file says so): bring it to the brief's.

I tried the fixes of 1, 5 (code) and `openEntries` together in my clone: q.py's objects and the `Bearer` case are masked; `dashboard`, `knowledge` and `TestOpenList*` are green. The end print's fix was not tried.

## 1. A1 to A3, B1 to B7

- A1 fixed: `knowledge.OneLine`, used by `FirstWords` and `full`.
- A2 fixed: `Captured.Journal`. Differs: the build-error line is no longer on Testing. Right: it speaks of an earlier page build and stands under Warnings.
- A3 fixed: `requestTab`; m.py says "cannot be read: not JSON". See 4.
- B1 to B4 fixed: the brief, as proposed.
- B5 fixed: `shownProblems`. B6 fixed: `journal.Count`.
- B7 no change in this diff; none is needed in code.

## 2. Masking

- k.py, 15 requests: each is masked at least as on the base, in the list and on the page. The split `ghp_` token stays in two halves, as before.
- p.py, the same kinds of text in the verdict's why, defect, question, target, reason, level, run: the lone CR, U+2028, U+200E and U+200B cases, open on the base, are masked now. Open on both: finding 5; a header after a no-break space; a header inside a list.
- How I looked: every `strings.Fields`, `Join(..., " ")`, line-end `ReplaceAll`, `NewReplacer`, `json.Marshal`, `%q` and redaction call in `factory/tools` outside tests (the search finds `OneLine` itself). The other joins are safe: `flat` takes viewed text; `capture.go` joins ids, `transcript.go` types, `selfcheck.go` page text.

## 3. Did something break

- Readers of `Captured.Warnings`: `page.go::warnings` and tests only; it prints both fields, the journal's first.
- Early return: only the journal's warnings decide it now; a build-error line alone no longer triggers it. Better.
- Old record: absent and null fields close.
- Brief: no two sentences contradict; "nothing is rerun" stands, and null is the way out for everything unknown. `null` or left out for `verdict`: the gate takes both.

## 4. Tests

- `full` without `OneLine`: `outcome: killed` (TestTestingOneLineSecrets)
- `&& x.err == nil` put back: `outcome: killed` (TestTestingQuestionsOfTheLastFile)
- `warnings` without `cap.Journal`: `outcome: survived` (TestPageNoJournal), finding 3
- The A2 part and the T4 limit rows were read only: each asserts the changed behaviour, on both sides of 1e9.

## Verdict lines

- Fit to the spec: fit. Silent points: fit.
- Tests (Q5): fit_with_fixes -- 3.
- Duplication and consistency: fit_with_fixes -- 2; `Count` and `OneLine` each removed a copy.
- Code quality: fit_with_fixes -- the comment in 4.
- Judgment in code (Q11), one road (Q12), factory node: fit -- form only, no language or project name.
- Architecture, VARIETY (Q10): fit -- an unknown stays null or "not recorded"; no stage is stopped by it.
- Ratchets: not judged, the branch is not on origin and has no CI run.
- class completeness: line ends, hidden characters, split token, object, list, over the page, the list of requests, the question list and the end print.

## Trail

Read: the diff, the verdict, the whole final brief, `testing.go`; in part `knowledge.go`, `store.go`, `ask.go`, `state.go`, `gates.go`, `page.go`, `capture.go`, the secret table, the spec. Run: k.py, m.py, p.py, q.py, one throwaway test in `free` (removed), narrow tests (green; `TestStoriesAndUnwritable` red as named). The clone was clean for the probes; it now holds the tried fix. The worktree was only read.
Not done: a live run of the last stage, a browser.
