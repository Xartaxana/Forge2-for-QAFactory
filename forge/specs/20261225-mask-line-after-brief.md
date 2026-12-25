# Brief: `knowledge.Redacted` learns a token on the line after its word

Written by the Lead of cloud session a7c9b3db for one builder dispatch and its critic. Ruling: Q52 of `forge/specs/20261224-story-flow-seams.md`, section 13 (the gap is fixed at the masker, once; not at each caller; not by `OneLine`). Every fact below was measured on `main` at 84f85dad by the command beside it.

## 1. The defect, measured

Probe: a temporary test in `factory/tools/knowledge` with the shipped table (`secretrows.Load` of the package root), removed after the run. `T` is the sample token `dXNlcjpwYXNzdXNlcjpwYXNz` (24 characters, the sample of `factory/tools/dashboard/testing_test.go::TestTestingOneLineSecrets`).

| input | `Redacted` today | `OneLine` today |
|---|---|---|
| `"Check login\nBearer\n"+T+"\nplease"` | unchanged, `T` raw | `Check login <secret> please` |
| the same with `\r\n` | unchanged, `T` raw | `Check login <secret> please` |
| `"password:\nhunter2hunter2\nok"` | unchanged, value raw | `<secret> ok` |
| `"password\n:\nhunter2hunter2\nok"` | unchanged, value raw | `<secret> ok` |
| `"Authorization: Bearer\n"+T+"\nnext"` | `<secret>\n`+T+`\nnext`, `T` raw | `<secret> `+T+` next`, `T` raw |
| `"password:\n'abcdefghijklmnop1234'"` | `<secret>` (the `key-assignment` row already reads a line end) | `<secret>` |
| `"password: Authentication fails on the login page"` | `<secret> fails on the login page` | the same |

The fifth row is a hole of `OneLine` too: its first pass masks the header line, the word `Bearer` goes with it, and the joined pass no longer sees the word. It is the same class and this dispatch closes it.

Word-then-token rows of the masker (`factory/data/secret-patterns.yaml` rows and the `extensions` of `factory/tools/secret_rows/secret_rows.go`), read by the Lead:
- `bearer-token` (data): `bearer[\t ]+<20+ chars>`: no line end between word and token. The gap.
- extension 3 (code): `<secret name>[\t ]*[:=][\t ]*<value>`: no line end. The gap (`password:` then the value).
- `key-assignment` (data): already allows `[\t\n\f\r ]*` on both sides of the sign. No gap.
- `auth-header` (data): anchored to a line start, the value on the same line. By design; see section 5.
- a project's own `secret_patterns` rows (`knowledge.JoinSecretPatterns`): any shape; a word-then-token one has the same gap.

Why the data row is NOT the home (decided by the Lead): the table has a second reader, `forge/hooks/secret_scan.py` (the forge's commit scanner), and `local.Store.Check` refuses a record by the same function, so a wider row changes refusals and the forge's scans, not only what is printed; extension 3 lives in code outside this dispatch's owns; a project's own row would stay uncovered. The home is the masker's reading in `factory/tools/knowledge/knowledge.go`. Do not edit `factory/data/secret-patterns.yaml`.

Callers on `main` (`git grep -n "knowledge\.Redacted" -- 'factory/*.go'`, tests excluded: 6 sites in 3 files, all under `factory/tools/free`): `state.go` 2 (the saved question and `why it stopped` of `factory free status`), `ask.go` 3 (the reply line of `askedText`, two sites of the question texts), `free.go` 1 (the resumed words). `factory/tools/journal/account.go` and `factory/tools/dashboard/testing.go` call `knowledge.OneLine`, not `Redacted` (`git grep -n "knowledge\.OneLine(" -- 'factory/*.go'`).

Baseline (from `factory/`): `go test ./tools/knowledge/ ./tools/free/ ./tools/journal/ ./tools/dashboard/ ./tools/secret_rows/ ./tools/local/` -> six `ok` lines.

## 2. The rule

`Redacted` masks the union of:
- (a) what it masks today, with the text's lines standing; and
- (b) what the table masks on the ONE-LINE READING of the same text: every run of white space made one space and the lead `- ` put before it. This is the form `OneLine` already judges (the lead keeps the joined text from being a header line, so an honest text that begins with a header's name is not hidden whole). A hit of (b) is mapped back to the text; the text's lines outside a hit stand.

So a line end between a word and its token reads as a space; a blank line, an indent, trailing spaces and CR LF between them read the same way (the direction of error is toward masking). Nothing is masked that the same words on one line would not be masked for today.

The honest look-alike. `password:` followed by an ordinary sentence on the next line is judged exactly as that sentence on the same line is judged today: extension 3 takes a value of 8 or more characters with none of `"',;<>` and no white space. A first word under 8 characters (`please`) leaves the text whole; a longer first word (`Authentication`) is masked with the word before it, and the rest of the sentence stands. That is the named limit, toward masking; it is today's behaviour of the one-line form and of `OneLine`.

## 3. The direction (chosen; amended after attempt 1)

Attempt 1 (commit a1a0925f) followed the first form of this section: the table ran on text the one-line reading had already masked. Its builder measured the hole: the `auth-header` row's `ref` spares `<word> <secret>`, so `"Cookie: opaqueValue1 Bearer\n"+T` showed `opaqueValue1`, hidden today. That order was this brief's defect. The direction now:

- A TRUE union, by spans. Both readings are taken on the SAME text and neither runs on the other's output: `A` is the table on the text as it stands, `B` the table on its one-line reading. `S` is the spans of the text that `A` masks, `L` the spans `B` masks, mapped back to the text through its words. Spans of `S` and `L` that overlap are one span; each span is written as one mask, the rest of the text stands byte for byte.
- The invariant: a byte is shown only if BOTH readings show it. So the result never shows what today's `Redacted` hides (never less than today), and never shows what the one-line reading hides.
- Today's output stays where the one-line reading adds nothing: a text with no line end, a one-line reading the table leaves unchanged, or an `L` that `S` covers whole, returns `A` itself, byte for byte. Only a text where `L` adds a span is written from spans.
- The redactor gives no spans (`local.Store.Redact` is `func(string) string`). They are read from a reading and its redaction: the redaction is split at the shipped mask word and each kept piece is found in the reading in turn (the last piece is its tail). Fail closed: a piece that is not found masks to the end of the reading. A redaction that differs from its reading and holds no shipped mask word (a test double's own word) is ONE span, from its first changed byte to its last, as `local.Store.RedactJoined` reads it; so with any redactor a wrong alignment can cost a line end and never shows a masked byte.
- AMENDED after fix round 1 (commit 8365b45a). The union does NOT live inside `view`: `view` runs its second form on its first form's output, so a union there again ran the table on masked text (its builder measured `"\u200eCookie: opaqueValue1 Bearer\n"+T` -> `Cookie: opaqueValue1 <secret>`, hidden today; 16 hits in a 200,000-input probe). The new reading stands OUTSIDE `view`, in `Redacted` itself, as two independent whole views of the ORIGINAL text:
  - the floor: `today = view(s, text)`, untouched, with the untouched table. Its spans are `S`, read on `base = local.ModelView(text)`.
  - the one-line reading: `across = view(s, line)`, `line` being the lead and the fields of the ORIGINAL text joined by one space (the raw text, so a match only the raw form has is kept: row 15). Its spans are read on `local.ModelView(line)` and mapped back to `base` through the words; they are `L`.
  - `Redacted` returns today's value, byte for byte, when `base` holds no line end, when `across` equals `local.ModelView(line)`, or when `S` covers every span of `L`; else `base` written from the merged spans of `S` and `L`.
  - `bothReadings` and the wrapping of `s.Redact` go; `hiddenSpans`, `onText` (reading its word offsets from the reading it is given, which may hold a doubled space where the model view dropped a character) and `masked` stay.
- AMENDED after the code review (`forge/specs/reviews/20261225-t-11045VCS-mask-line-after-review.md`, verdict blocker, findings F1 to F4), fix round 3:
  - F1: today's value is returned only when `S` covers every span of `L` AND `S` reproduces today's value (`masked(base, S) == today`). A fail-closed span is no proof that today's value hides anything.
  - F2: the one-line reading splits on every line end the model view folds: white space, and U+001C, U+001D, U+001E.
  - F3: the clause "a redaction with no shipped mask word is one span from its first changed byte to its last" is dropped: such a redaction, or one whose first piece does not start the reading, hides the whole reading. The copy of `RedactJoined`'s head and tail scan goes.
  - F5 (the review's O1, taken into the round by the Lead): the shortcut is not "no line end" but "the one-line reading is the text itself": when `local.ModelView(line)` equals the lead and `base`, nothing new is read and today's value returns; any other text (a line end, a non-breaking space, a doubled space) takes the second view. So `"Bearer\u00a0"+T` on one line is masked, as rule (b) of section 2 says and `OneLine` already does.
- AMENDED after the re-review (`forge/specs/reviews/20261225-t-11045VCS-mask-line-after-rereview.md`, verdict fit_with_fixes, finding G1), fix round 4: today's value also returns when its words, joined by one space after the lead, equal the one-line view: then that view hides nothing more. The code lines and the test row (row 24, after row 21) stand in that review's Finding section and are taken verbatim; measured there: the row is red on baf01c4b and green with the fix.
- The invariant has a FLOOR that holds by construction: every byte `Redacted` shows, today's `Redacted` shows. A seeded probe guards it (section 4).
- The shipped mask word is written once in `knowledge.go` as a named constant whose comment names its home (`factory/tools/secret_rows/secret_rows.go::marker`, unexported, outside this dispatch's owns); the rows of section 4 run the shipped table, so a drift of the word reds them.
- Only `Redacted` changes. `view`'s other doors (`Outside`, `Quoted`, `flat`, `viewed`, the rows and the index) keep today's reading in this round: section 5.
- No new exported name, no new file, no data row, no change of `OneLine`'s body beyond the `lead` constant attempt 1 moved to the package level. No function over about 60 lines or 3 nesting levels.

## 4. The rows (expected values; source: this brief's rule)

One parameterised table in `factory/tools/knowledge/knowledge_test.go` (a data joint: the shipped table read through `Redacted`), the store's `Redact` being `secretrows.Load` of the package root. `H` is `hunter2hunter2`. For EVERY row the test also checks: `OneLine(s, in) == strings.Join(strings.Fields(want), " ")`, and `Redacted(s, want) == want` (a second pass changes nothing).

| # | edge | in | want |
|---|---|---|---|
| 1 | LF (red before) | `"Check login\nBearer\n"+T+"\nplease"` | `"Check login\n<secret>\nplease"` |
| 2 | CRLF | `"Check login\r\nBearer\r\n"+T+"\r\nplease"` | `"Check login\n<secret>\nplease"` |
| 3 | blank line between | `"note\nBearer\n\n"+T+"\nplease"` | `"note\n<secret>\nplease"` |
| 4 | indent and trailing spaces | `"use Bearer  \n\t  "+T+" here\nok"` | `"use <secret> here\nok"` |
| 5 | word, sign, value on three lines | `"password\n:\n"+H+"\nok"` | `"<secret>\nok"` |
| 6 | two pairs, a line between | `"Bearer\n"+T+"\nmiddle line\npassword:\n"+H+"\nend"` | `"<secret>\nmiddle line\n<secret>\nend"` |
| 7 | the word at the end, nothing after | `"the header is Bearer\n"` and `"enter the\npassword:"` | the input, byte for byte |
| 8 | honest look-alike | `"password:\nplease change it on the login page"` | the input, byte for byte |
| 9 | honest header name | `"Set-Cookie:\nSameSite=Lax is missing on /login; is that wanted?"` | the input, byte for byte |
| 10 | the named limit | `"password:\nAuthentication fails on the login page"` | `"<secret> fails on the login page"` |
| 11 | no secret | `"one\r\ntwo\n\nthree  four\n"` | the input, byte for byte |
| 12 | a hit of (a) beside a pair | `"AKIA"+strings.Repeat("Q", 16)+" first\nBearer\n"+T+"\nlast"` (built from parts: the forge's commit scanner reds the whole sample) | `"<secret> first\n<secret>\nlast"` |
| 13 | the mask's own word in the text | `"the word <secret> stands\nBearer\n"+T` | `"the word <secret> stands\n<secret>"` |
| 14 | header line ends in the word | `"Authorization: Bearer\n"+T+"\nnext"` | `"<secret>\nnext"` |
| 15 | a mark the model view drops | `"x\u200ebearer\n"+T` | `"x<secret>"` |
| 16 | a zero-width split of the token | `"Bearer\n"+T[:8]+"\u200b"+T[8:]` | `"<secret>"` |
| 17 | a header value hidden today, the pair starts on its line (attempt 1's finding) | `"Cookie: opaqueValue1 Bearer\n"+T` | `"<secret>"` |
| 18 | the same with a sign word and a tail | `"X-Api-Key: abc123 password:\n"+H+" tail"` | `"<secret> tail"` |

Rows 1-13: the `OneLine` column equals today's measured output, so `OneLine` is unchanged on them. Rows 14, 17 and 18 follow from the union: the header line is a span of `S`, the pair a span of `L`, they overlap, one mask. Rows 15 and 16 follow from `view`'s order and passed in attempt 1. Rows 14, 17 and 18 were derived by the Lead by reading the table's rows, not run under this direction: if your run gives another masked shape on them, change neither the code toward the value nor the value toward the code: hand the row back with what you got and why; a raw `T`, `H`, `opaqueValue1` or `abc123` in an output is never right.

Rows 19 and 20 (fix round 2; red before on 8365b45a), same table: `"\u200eCookie: opaqueValue1 Bearer\n"+T` -> `"<secret>"`; `"Cook\u200eie: opaqueValue1 password:\n"+H+" tail"` -> `"<secret> tail"`.

Rows 21 to 23 (fix round 3; red before on a7dc03b5), same table; `K` is an `AKIA` key id of 20 characters with U+200B in its middle, built from parts: `K+" a\u200bb\nBearer\n"+T+"\n"+K` -> `"<secret>"` (F1: a piece not found masks to the end); `"Bearer\x1c"+T` -> `"<secret>"` (F2); `"Bearer\u00a0"+T` -> `"<secret>"` (F5). The probe below gains the fragments `K`, `a\u200bb` and U+00A0, and its second half: a sample absent from `view(s, line)`, `line` built as `Redacted` builds it, is absent from `Redacted(s, text)`; its "equals today's value" clause follows F5's shortcut.

The seeded probe, one more test in the same file (expected from: this brief's floor): 20,000 texts from `math/rand` with a fixed seed, each 1 to 9 fragments drawn from `T`, `H`, `opaqueValue1`, `Bearer`, `password:`, `Cookie: `, `Authorization: `, `X-Api-Key: `, a plain word, a space, `\n`, `\r\n`, `\r`, U+200E, U+200B, with the shipped table. For each text and each of the samples `T`, `H`, `opaqueValue1`: if `view(s, text)` does not hold the sample, `Redacted(s, text)` does not hold it; and when `local.ModelView(text)` holds no `\n`, `Redacted` equals today's value (`view` when it differs from the model view, else the text). Run it once with 200,000 texts before the commit and state the count of failures in the report.

Test volume (forge/TESTING.md item 5): the branch's added test lines do not exceed its added code lines; a row that does not fit is reported as `tests not written: <row> -- over budget`, weakest first from the bottom of the table. Build sample strings so that the forge's commit scanner (`forge/hooks/git/pre-commit`) passes: no raw `Bearer <token>` or quoted long key on one source line; a `\n` escape in a Go string is enough.

## 5. Named limits and what stays open (not this dispatch)

- `Authorization:` then a bare opaque value on the next line (`"Authorization:\nBasic dXNlcjpwYXNz"`) is masked by neither reading: the header row is anchored to its line and no word row names it. Open, for the factory's safety work.
- `view`'s other doors keep today's reading. They print outside documents and stored rows, where a key named `password:` with nested keys on the next lines is common (`"password:\n  description: the login password"` loses `password:` and `description:` under the one-line reading); the trade-off needs a measurement on real check output before it reaches them. Report them as analogs, do not edit them.
- `local.Store.Check` (the refusal at a record) does not read a line end either: a pair split over two lines is stored. Another package; report as an analog.
- Direct callers of `Store.RedactText` that print text with its lines (28 sites in 14 files of `factory/tools`, `knowledge` and `local` included, by `git grep -n "RedactText(" -- 'factory/tools/*.go'` less tests) are outside this dispatch.

## 6. Factory answers

- `project differs:` paths: n/a -- package-internal. The list of secret shapes: a project's own shape is its `secret_patterns` answer (`factory knowledge set secret_patterns`), read by the same masker, so a project's word-then-token row gets the one-line reading with no change of the package; a shape no row names is shown as it is, as today. The mask's word and the line ends a project uses (LF, CR LF, others the model view folds): read alike.
- `free agent:` a free agent prints the person's saved words raw; here the factory masks more and never less, and adds no step, question or refusal. Outside a flow: every caller is a door of the free request (`factory free status`, the question texts), so the mechanism is shown working on a free request by rows 1-18.
- `otherwise:` white space between word and token: any run with a line end reads as one space; a separator no reader takes for white space is not a line end (the zero-width join of `view` still applies, row 16). Secret shapes: a shape outside the table and the project's rows is kept and shown under its own text, never refused.
