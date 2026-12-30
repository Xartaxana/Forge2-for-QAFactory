# t-10911IMT: re-review of the fix diff `ca8e6c56..1c70bed9`

Verdict: fit_with_fixes

- money (`closeAtEnds`, `end`): fit
- question heads (`askedText`): fit_with_fixes -- N1
- `goOn` after the write: fit
- no-flow line: fit_with_fixes -- N3, one stale rule line
- `craft/manual-pass.md`, `START.md`: fit -- N4 is small

## Findings

Blocking: none.

Should fix (does not block the merge):

**N1. A question settled by a later one is still headed "show the offered words once more".** `free/ask.go::askedText`. Three runs of `free status`:
- Exit check: question 1 answered "leave it for now"; `next` asks the same files as question 2; the person chooses `keep`. Status: question 1 "answered in words, no option chosen: show the offered words once more", question 2 "closed".
- Permission: question 1 answered in words, question 2 for the same glob answered `allow`. Question 1 still says to show it again.
- After `resume --choice without` (the `unattended` row), when nobody is to be asked: the same head.

So a chat that takes over asks a settled question again, the fault L-614IMT was opened for. `brief.go::final` also puts this head into the final stage's brief, and that stage cannot show anything to the person.
Fix, tried in a copy: the words-only head stands only when `!unattended(rs)` and no later question holds the same thing (both have `Changes` and the same stage, or the same `Glob`). All three then read "closed"; the plain words-only case keeps its head. The test's words-only row passes nil rows, which read as unattended: give it a `start` row with mode `live`. Add a row for the later question.

Small:

- **N2.** No row says that a chosen option closes the head. The mutant that drops the `isOption` part of `wordsOnly` survived `TestStageWordsAndRowLineRedacted`. The behaviour is right (run: `keep` and `allow` read "closed"). Fix: a row with `Replies: ["option: keep"]`, closed.
- **N3.** `factory/RULES.md`, "Writing factory code", the line "What binds a stage is its brief": "unless its goal and scope match a whole flow" is the rule behind the deleted line. The builder left it for integration; cut the clause in this round.
- **N4.** `manual-pass.md`: Playwright spends the delay twice. Delay 75 gave 159 ms between the clicks, 100 gave 219, 200 gave 408. Fix: "(a click count of 2 with a delay of half that pause)".

## F1-F9

- F1, F3, F4, F5, F6, F7, F8: fixed
- F2: fixed for the reported case; N1 is its remainder
- F9: fixed (AR-27 and AR-28 in `851b33ed`)
- no-flow line: gone from the package's data and code

## Answers

1. **Money.** Real data on this head: 1aff74a0 [private] (152 requests), 7a212b57 [private] (33), 082981c0 [private] (66); [private] in all, nothing under `no ticket`, no key twice. Ten made cases, each with every request counted exactly once:
   - Work in the same turn after an end elsewhere is the request's tail; after the person's next message it goes to `no ticket`.
   - First request ended elsewhere before or after the second begins: the second keeps its own work.
   - Equal timestamps: the start, then its end; a second request's start at that instant wins.
   - Two ends: the first closes; after the chat's own later end, only that turn's tail returns.
   - An end from a printed session names no request, so the request stays "open" and later work stays in it, as on the base.
2. **Heads.** Right by run for open, waiting, answered, words only, stopped. Done, carried and a dead end: by reading the code. Wrong for N1.
3. **`goOn`.** Accepted `said --question`, `next` and `resume` write one line; a repeat writes none. Six refused `said` and `resume` calls and a `next` after the end write none. An accepted `said --checker`: by code only.
4. **No flow.** No reader of a third line is left (grep `FreeLine`, `.Lines[`). `free start` and the first `next` read complete. 1.1.0 updated in the middle of a stage with an open question: `status`, `next`, `said`, `next`, `stop` all work.
5. **`manual-pass.md`.** True in Chromium: two separate clicks gave no `dblclick`; a click count of 2 with a delay gave one.

## Standing questions

- tests: fit_with_fixes -- N2. Commit 1 has 40 test lines to 32 of code; the weakest row is F5's in `TestGoOn`.
- one road: fit (Playwright is an example beside a general rule). Factory node: fit.
- DUPLICATION AND CONSISTENCY: none found: grepped `Ends[`, `wordsOnly`, `isOption`; the helper is shared.
- CODE QUALITY: none found: every changed function read; no CRLF in the diff.
- VARIETY: fit -- nothing blocks. Ratchet raises: none seen. Judgment moved into code: none.
- CI: no pull request and no run for this branch; the ratchets are unproven.
- class completeness: heads walked over every request state and question kind; ends over order, equality, number and session kind.

## Trail

- Clone, probes (`zz/`), fix trial (`fixtry/`) and projects are in `scratchpad/t-10911IMT-1/`.
- Control: dashboard, journal, rows whole and six narrow `free` tests green.
- Mutant 1, `closeAtEnds` without its next-bound guard: `outcome: invalid` (did not compile). So F1's test has no kill of mine; the builder's red-before line stands for it.
- Mutant 2, `wordsOnly`: `outcome: survived` (N2).
- I edited the earlier review's `scratchpad/t-10910IMT-1/dbl.js` in place by mistake and put its text back.
- Not run: the whole `free` package, live chats, the page in a browser.
