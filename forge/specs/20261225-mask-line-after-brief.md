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

## 3. The direction (chosen)

- The one-line reading is composed INTO the masking function that `view` is given inside `Redacted`, so every form `view` judges (the raw text, the model view, the zero-width-joined form of `local.Store.RedactJoined`) is read both ways, in `view`'s one order. It is not a post-pass on `view`'s output, and it is not run on text that pass (a) already masked (that is the fifth row's hole).
- One mask per hit. A hit that spans a line end takes the line end with it, as `key-assignment` does today (row 6 of section 1). White space outside a hit stands byte for byte in the view's form (line ends `\n` once anything is masked, as today).
- The redactor gives no spans (`local.Store.Redact` is `func(string) string`). How a hit of the one-line reading is mapped back to the text is yours. The invariant: every non-blank byte shown comes from the redactor's output, so a wrong alignment can cost a line end, never show a masked byte. The generic battery row applies: a character the judging form drops (here a line end) between two hits stays shown.
- Only `Redacted` changes. `view`'s other doors (`Outside`, `Quoted`, `flat`, `viewed`, the rows and the index) keep today's reading in this round: section 5.
- No new exported name, no new file, no data row, no change of `OneLine`'s body unless a row of section 4 needs it (say so).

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
| 14 | header line ends in the word (derived) | `"Authorization: Bearer\n"+T+"\nnext"` | `"Authorization: <secret>\nnext"` |
| 15 | a mark the model view drops (derived) | `"x\u200ebearer\n"+T` | `"x<secret>"` |
| 16 | a zero-width split of the token (derived) | `"Bearer\n"+T[:8]+"\u200b"+T[8:]` | `"<secret>"` |

Rows 1-13: the `OneLine` column equals today's measured output, so `OneLine` is unchanged on them. Rows 14-16 were derived by the Lead by reading the rows of the table, not run: row 14 leaves `Authorization: <secret>` because the `auth-header` row's `ref` spares a value of the placeholder form `<word>`; rows 15 and 16 follow from `view`'s order. If your run gives another masked shape on rows 14-16, change neither the code toward the value nor the value toward the code: hand the row back with what you got and why; a raw `T` in any output is never right.

Test volume (forge/TESTING.md item 5): the branch's added test lines do not exceed its added code lines; a row that does not fit is reported as `tests not written: <row> -- over budget`, weakest first from the bottom of the table. Build sample strings so that the forge's commit scanner (`forge/hooks/git/pre-commit`) passes: no raw `Bearer <token>` or quoted long key on one source line; a `\n` escape in a Go string is enough.

## 5. Named limits and what stays open (not this dispatch)

- `Authorization:` then a bare opaque value on the next line (`"Authorization:\nBasic dXNlcjpwYXNz"`) is masked by neither reading: the header row is anchored to its line and no word row names it. Open, for the factory's safety work.
- `view`'s other doors keep today's reading. They print outside documents and stored rows, where a key named `password:` with nested keys on the next lines is common (`"password:\n  description: the login password"` loses `password:` and `description:` under the one-line reading); the trade-off needs a measurement on real check output before it reaches them. Report them as analogs, do not edit them.
- `local.Store.Check` (the refusal at a record) does not read a line end either: a pair split over two lines is stored. Another package; report as an analog.
- Direct callers of `Store.RedactText` that print text with its lines (28 sites in 14 files of `factory/tools`, `knowledge` and `local` included, by `git grep -n "RedactText(" -- 'factory/tools/*.go'` less tests) are outside this dispatch.

## 6. Factory answers

- `project differs:` paths: n/a -- package-internal. The list of secret shapes: a project's own shape is its `secret_patterns` answer (`factory knowledge set secret_patterns`), read by the same masker, so a project's word-then-token row gets the one-line reading with no change of the package; a shape no row names is shown as it is, as today. The mask's word and the line ends a project uses (LF, CR LF, others the model view folds): read alike.
- `free agent:` a free agent prints the person's saved words raw; here the factory masks more and never less, and adds no step, question or refusal. Outside a flow: every caller is a door of the free request (`factory free status`, the question texts), so the mechanism is shown working on a free request by rows 1-16.
- `otherwise:` white space between word and token: any run with a line end reads as one space; a separator no reader takes for white space is not a line end (the zero-width join of `view` still applies, row 16). Secret shapes: a shape outside the table and the project's rows is kept and shown under its own text, never refused.
