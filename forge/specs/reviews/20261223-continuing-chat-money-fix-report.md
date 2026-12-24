# t-10909IMT fix round: report

Verdict (builder): done. Branch `w/t-10909IMT`, not pushed: `851b33ed` (findings), `1c70bed9` (no-flow leftover).

dispatch check: conflict -- "a row per finding" does not fit "test lines never exceed code lines": commit 1 adds 40 nonblank test lines to 32 code lines (net 27 to 23). I kept the rows.
(1) claims hold; (3) none needed, one leftover below; (4) `mechanism:` not printed; `mechanism_paths` gives `factory/data/assignments.yaml`, `forge/mechanisms.json`, both in `1c70bed9`.

## Findings (all DONE)
| F | fixed | test, red without the change |
|---|---|---|
| 1 | `dashboard/capture.go::closeAtEnds` | `TestCaptureGoesOn`: `a9`, `b9` stood in the ended request |
| 2 | `free/ask.go::askedText`, `Q.wordsOnly` (shared with `wordsNote`) | `TestStageWordsAndRowLineRedacted`: "closed" for words only |
| 3 | `craft/manual-pass.md`, three sentences | n/a, text |
| 4 | `ask.go::saidQuestion`, `next.go::said` | `TestAnotherChatGoesOn`: got `chat-x chat-y` |
| 5 | `journal.go::GoOn` reads silently | `TestGoOn`: `invalid line 1 skipped` |
| 6 | `capture.go::end` | `TestCaptureGoesOn`: `open, until ...10:04:10` |
| 7 | `START.md` | n/a, text |
| 8 | `askedText` takes the rows; done or stopped is closed (`brief.go`, `state.go`) | same test as F2: `open` on a stopped request |
| 9 | AR-27, AR-28 named in `851b33ed` | n/a |

## Commit 2, cut word for word
- Line: "This build runs no flow: every request goes as a free request with its record. When the request's goal and scope match a whole flow, say so to the person in one chat line and go on."
- From `text`: "A flow fits only when the goal and scope of the request match the whole flow; a request for part of it keeps its own scope, and the word bug alone is no reason to run a whole route."

Also gone: `FreeLineNoFlow`, its two prints, `noFlowFirst`, their test lines. New sha256 `6d448693...e156`. No `rule-cut:` asked.

## Verification (after the last commit)
- `go_checks.py` cognitive, errcheck, dead, clone: 0 findings, rc=0 each
- `universality.py`, `size_ratchet.py`, `rule_cuts.py` (0 cuts): rc=0
- `go vet ./...` and `go test`: `ok` journal, dashboard, rows, pages_check, free (90.7s), cmd/factory; rc=0

Code lines, `git diff -U0` nonblank `+`/`-` over `factory/tools/*.go` without tests: commit 1 +32 -9, commit 2 +3 -21. estimate: none in the dispatch (spec: 55). New config keys: none.

Unproven: no live chat, no page in a browser, the F3 wording not walked, no CI.

Needed from integration: `factory/RULES.md`, "Universality"/"Writing factory code" line on routes still says "a request in chat stays a free request unless its goal and scope match a whole flow"; no flow is in the package now.

similar: grep `questionsOf(|\.open()|isOption` in `factory/tools/free` -> `partition`, `openNums`, `optionOffered`, `wordsNote`, `askedText`; `wordsNote` reused the helper, `askedText` changed, others differ: they ask whether a reply exists or an option stands, not what the head says. grep `Ends\[` / `ended(` -> `capture.go::end` and `GoOn` already read ends; `closeAtEnds` is the only labeller.
friction: `free said`, `free next`: before/after not measured: no live run.
