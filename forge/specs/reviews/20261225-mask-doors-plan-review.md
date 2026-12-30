# Plan review: mask doors (t-11097GFU)

Verdict: blocker (F1 to F7 block). failure_class: spec. Subject: `forge/specs/20261225-mask-doors-brief.md` at cfbb7be7.
T, H = the brief's samples. "Prototype" = the coordinator's copy at `PairLevel` 6 in my scratch folder; "today" = level -1.

## Verdict lines

- P1 A1 and I1: blocker -- I1 is broken by the prototype; 4(b) is not enough (F1).
- P2 I2: blocker -- ordinary lines of env, YAML, code and HTTP text are masked (F2).
- P3 secret shape: blocker -- "one digit, any length" is no shape of the table (F2); a leak is missing from the named limits (F8).
- P4 A3 table and doors: fit_with_fixes -- the listed rows are decided correctly; the missing rows are in F1, F2 and F8, a missing caller in F4.
- P5 I4, I5: fit_with_fixes -- both are false as worded, today's table included (F9); no new refusal of a text the reading itself redacted was found.
- P6 probe A4: blocker -- its alphabet cannot make the I1 break (F1).
- P7 section B: blocker -- B1's premise is false, and B2 contradicts ruling item 7 (F5, F6); splitting before redacting leaks (F7). Repeating a number in `answer` is safe for every reader.
- P8 answers and estimates: fit_with_fixes -- `free agent: no worse` fails until F2 is closed; the test tables do not fit 60 and 30 lines (F10).
- P9 cost: blocker -- the premise does not reproduce: 11.05 s, not 838 ms (F3).

## Findings

**F1 (blocks; brief A1 items 3 to 6, A4). The reading shows a secret that today hides.**
- `password:` LF `MY_SECRET_API_KEY=` LF `"`T`"`. Today: `password:` LF `MY_SECRET_<secret>`. Prototype: `password:` LF `<secret>` LF `"`T`"`, T in clear.
- Trace: `MY_SECRET_API_KEY=` passes item 2 (16+ characters, trailing `=` cut), and (a) and (b) both hold. The name is masked before the table runs, so the key-assignment row no longer finds `API_KEY=` before `"`T`"`. 4(b) looks only from the word line to `v`; the lost match starts inside `v` and ends after it.
- A person's own pattern does the same: with `acct[0-9]+\s+\S+`, the text `password:` LF `acct12345` LF `zebra` shows `zebra`, hidden today.
- A4's alphabet has no value line that is itself a key name: 0 breaks of I1 in 60,000 texts. With such words added, 26 in 60,000.
- Fix: make the floor hold by construction. Run `s.Redact(text)` on the untouched text, take its hidden spans, add the spans of the pair values, and mask the union. `knowledge.go::hiddenSpans` and `masked` do this already: move them down to `local`, with no second copy. When `masked(text, spans)` is not today's output, return today's output. Item 4(b) becomes "not inside a span today hides".
- Also: a line ending in `=` after which the table hides a value is a word line, never a value line.
- A4 adds `MY_SECRET_API_KEY=`, `x-api-key: a`, `Cookie: a=b`, `"password":`, a lone `"` and one project pattern that crosses a line end.

**F2 (blocks; A1 item 2, I2, ruling items 5 and 6). Ordinary lines are newly masked.** Each was run on the prototype; today shows the second line whole.

| text | newly hidden |
|---|---|
| `DB_PASSWORD=` LF `STRIPE_CLIENT_SECRET=` (an env template with empty values) | the second key name |
| `Set-Cookie: a=b; Path=/`, blank line, `42` (an HTTP log) | the body `42` |
| `Authorization: none` LF `step2` | `step2` |
| `Authorization:` LF `RFC 7235`; `Section 4.2`; `- Step 2`; `OAuth2` | the line |
| `credentials:` LF `  - github-registry-credentials` | the resource name |
| `const accessToken =` LF `  defaultAccessTokenValue;` | the identifier |
| `secret:` LF `  ./config/db1.json` | the path |
| `password:` LF `  process.env.E2E_PASSWORD` (the plan's own row, with a digit) | the reference |

- `Check` makes this a refusal: a request holding `Authorization:` LF `- OAuth2` LF `- Basic` passes today and is refused by the prototype. `free.go::start` calls that `Check`, so `factory free start` would turn the person's request away.
- 0 of 34,572 lines is true of those sets only; the README says so itself.
- Cause: the bearer row needs 20 characters, the key-assignment row 16, code extension 3 needs 8. "One digit" at any length is new, so it is not the "secret shape of the shipped table" of ruling item 5.
- Fix, tried in scratch: with a digit, 8 characters or more; 20 or more when the value holds `.` or `~`; never starting with `.` or `/`. Without a digit, 16 or more of `A-Z a-z 0-9 + /` only. No `;` is cut off. Add F1's word-line rule.
- With it the rows above stay shown, except `process.env.E2E_PASSWORD`. All of the plan's positive cases I ran are still masked.
- Left over: that reference, a date (`2026-12-25`) and a camel-case identifier with no `;` stay masked. Ruling item 5 calls each a defect. Narrow further, or get the Architect's word for each as a named cost before code.

**F3 (blocks; section 0). The worst case is not the worst case.** 1 MiB of `password:` LF H pairs: today 516 ms, prototype 11.05 s, `Check` 8.96 s.
- The prototype rebuilds the whole text at every masked value, so the cost is quadratic. The measured text had no word the table knows, so it never took that path.
- With one string builder the same text takes 913 ms (`Check` 1.10 s); in F1's form 837 ms (`Check` 769 ms). That is acceptable.
- Fix: the brief demands one pass over the values, and section 0 carries this measurement.

**F4 (blocks; A1 "Also in this node", ruling item 1). A raw caller is missed.** `cmd/factory/project.go::project` and `::adapter` pass `s.Redact` to `report`, which prints every command's error to stderr. An error quoting a split pair stays raw. The brief names only `prepare`. Fix: pass `s.RedactText`; it is nil-safe, so a store that failed to open still prints.

**F5 (blocks; B1, B2 item 2). "That later reply reaches no stage" is false.** `brief.go` puts `askedText` of every question into the last stage's brief ("Questions asked through ask"), and the comment of `run.go::listPart` says so.
- Input: reply 1, answer turn, reply 2, then the last stage. That stage reads reply 2, yet its brief and every later status say "not taken in".
- Fix: `startRow` writes, for each question its brief holds, how many replies it holds, in a field of its own (`replies`): the answer turn for its questions, the last stage for all. `handed` is the largest such count.
- `answer` then stays as it is. An old row has no such field, so its print stays today's: that removes the "named cost" of B3, a claim made by guess, which B4 itself rules out.
- The last stage's own brief needs words that fit the moment it is read, for example: `said after the stage had its answer; take it in: `.

**F6 (blocks; B2 item 3, B3). Two cases print something untrue.**
- A live request with a reply no stage has been handed prints "reply used" ("as today"). Ruling item 7 allows those words only for a handed reply. Give it words of its own (`their words, waiting for their stage: `), or quote the Architect's exception. The first edits two rows of `ask_test.go` that pass no request rows, so B3's "no edit" sentence changes too.
- A permission question (`Glob`) answered `option: allow`, then the request stopped: B2 prints "not taken in". But `saidQuestion` wrote the allow through `opened.Add` before the reply, and it holds in later requests. Fix: a chosen option counts as taken whenever code acts on it, `Glob` as well as `Changes`. The carried line has the same fault (`closeList` carries a question that has a reply): fix it in the same round.

**F7 (blocks; B2 item 4). Redacting each part alone shows what the whole hides.** Reply 1 holds a private-key head and half the key; reply 2 holds the rest. `Redacted` of the whole file hides both; `Redacted` of part 2 alone shows its half (run). Fix: redact the whole file once, then cut the result at the head of reply `k+1`. If that head is no longer there, print the whole redacted text under the not-taken words.

**F8 (fix before code, not blocking; A3 named limits).** Shown today and by the prototype, and not named:
- the second and later items of a list under one word (`credentials:` LF `- ` H LF `- ` T shows T): the one that matters most;
- a YAML block value (`password: |` LF H);
- a value in backticks or a code fence; a word in Markdown bold; a single-quoted key (`'password':`);
- a commented pair (`# password:` LF `# ` H);
- a value with `!`, `#` or `%`; a value under 16 characters with no digit.

Name them in A3. The list item could be closed cheaply (a run of `- ` value lines shares its word line), but that widens the reading, so it is the Architect's choice.

**F9 (fix before code, not blocking; I4, I5).**
- I4 is false for today's table: `password:` CR LF `Cookie:   api_key =` CR `"`T`"- ` changes again on a second pass, at level -1 too. The probe as written would go red. Word it: a second pass changes the text only where a second pass of today's reading does.
- I5 contradicts the doors row on U+200B: `pass` U+200B `word:` LF H passes `Check` after redaction today and is refused after the change. That refusal is right (the one-line form gets it), and `collect words` will refuse it too. Word it: `or where the same pair on one line is refused`.
- Roads that redact and then check: `collect.go::words`; `collect.go::clean` (`Doubt`, `Return`). `free::openList` and `changes.go` redact, then write a question with no `Check`. `knowledge add` checks and does not redact.

**F10 (fix before code, not blocking; tests against `forge/TESTING.md` item 5).** Estimate, both branches adding nothing over main yet.
- A: about 28 table rows, 25 lines of doors, 25 of probe and 12 of set-up make 90 test lines against 60 code lines. Cut, weakest first: the 0-byte and nil row; a value on the first line; two pairs in one text; a header word at the end; the tab indent; the `Quoted` and `viewed` door rows (one `view` serves both).
- B: about 35 against 30. Cut: `answer` holding more than the replies; words before any head; the list row.
- With F1 the moved helpers are no new code; the 60 stays plausible.

## Seam and class notes

- class completeness: walked line-end kinds, blank lines, indent, quoting, list items, comment marks, value length and characters, complete header lines as word line, value lines that are themselves words, table and project patterns, size; in B: carried, list, permission, changes, old row, cut step, last stage. Leftovers are F8's named limits.
- one road: fit -- no language, project or runner name; one function for every door.
- a factory node: fit_with_fixes -- all answers stand but `free agent`, which waits on F2; the harness answer is missing: add `any harness: package-internal, no profile read`.
- otherwise: fit_with_fixes -- tried: a complete header as word line (F2), a value line that is a name (F1), a pattern across lines (F1), a chosen permission (F6), an old row (F5), a redactor with another mask word (kept).
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- `hiddenSpans` and `masked` exist in `knowledge.go`; move, do not copy. `local.Mask` rightly joins two copies. The line-end set must come from the one behind `lineEnds`, not a second list as in the prototype.
- CODE QUALITY (Q7): fit -- none found in the plan; keep line walk, shape and union as three functions.
- moving judgment into code (Q11): fit -- code judges shape only.
- VARIETY and AR-15 (Q10): blocker through F2 -- an unknown shape stops `free start`. No second table if F2's lengths are the table's own.
- seams (Q3): fit -- the files of A and B are disjoint; nothing is reordered.
- readers: fit_with_fixes -- `forge/hooks/secret_scan.py` reads the same table and stays line by line; say `unchanged: the table does not change`. base 3d67f9c0 is this clone's origin/main; `git ls-remote` shows fc9abfd6, so the base is stale: re-run the search after the merge.
- probe: none -- plan gate.
- replacement texts: F1, F2 (run in scratch), F5, F6, F7, F9 re-read; not re-read: none. F5 to F7 were not run as code.

## Spot-checks

- Premise "worst case 838 ms": not reproduced (F3). Premise "one place hands replies": refuted by `brief.go` (F5).
- `answer` list readers: `consumed`, `listPart` (both ask only for membership), `startRow` (writer). A cut step or a return is a new `next` whose row carries no `answer`, so a number is not counted twice.
- F1 and F2 fixes together, scratch `PairLevel` 7: 0 breaks of I1 and I5 in 80,000 texts, against 26 breaks of I1 in the prototype's 60,000 with the wider alphabet. I4 changed twice: one is F9's example, the other I did not trace.
- Existing tests of `local`, `knowledge`, `secret_rows` and `collect` are green on that variant, no expected value edited.

## Trail

- Read: the brief, README and diff whole; `store.go` 1 to 160; `knowledge.go` 780 to 1080; `secret_rows.go`, `secret-patterns.yaml`; `ask.go` 1 to 800; `run.go` 325 to 440; `next.go` 140 to 318; `brief.go`, `feed.go`, `state.go`, `save.go`, `free.go`, `collect.go`, `project.go` in part; `20261225-mask-fix-lead-decisions.md`; `forge/TESTING.md`; `factory/RULES.md` by search.
- Not done: the corpus measurement was not re-run, no public clone was read, and the `free`, `dashboard`, `journal` and `cmd` tests were not run on my variant.
- Run in `/tmp/claude-0/s/875345977703/scratchpad/t-11097GFU-1/factory` with go1.26.12: `go test ./tools/knowledge -run 'TestCrit...' -v`, tests in `tools/knowledge/zz_critic_test.go` and `zz_b_test.go`, variant in `tools/local/zz_union.go`. Verbatim:
  - `brief map[I4:1 checkfail:1005]`, `extra map[I1:26 I4:2 RedactedCheck:5 checkfail:2243 lines:22 viewCheck:1]` (`checkfail` and `RedactedCheck` also occur at level -1)
  - `pw -1 redact 516.193624ms check 479.669905ms`, `pw 6 redact 11.05082829s check 8.963284286s`
  - `pattern -1 "password:\n<secret>"`, `pattern 6 "password:\n<secret>\nzebra"`
  - `whole shows body: false  part 2 alone shows body: true`
  - `6 zw one-line true zw split true start request refused: true`; level -1: `start request refused: false`
- The repository tree was not touched but for this file.
