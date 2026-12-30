# Mask doors: the pair reading at one home, and the "reply used" print (brief, third text)

Work-list records L-658VCS, L-659CWD, L-654EEQ (part 2). Ruling: D-136CWD of 25.12.2026 (the Architect's; its text stands in the task of session 9cf18f42 and in `20261225-mask-doors-lead-decisions.md`). Two nodes with disjoint files: A the mask, B the print. Written by the coordinator; no designer (journal `dispatch_skipped`: the reading is the measurement's own prototype, and a designer has no shell).

This text replaces the first one (commit cfbb7be7), which plan review t-11097GFU returned with a blocker (`reviews/20261225-mask-doors-plan-review.md`, findings F1 to F10). What changed is marked `(F<n>)`. The second text (commit 8c841d78) went to a second critic, t-11102GFU (`reviews/20261225-mask-doors-plan-rereview.md`): a blocker on four narrower points, G1 to G4, each with a ready text. They are applied here, marked `(G<n>)`; the architecture stands (the union at the home, the `replies` field), so no third plan pass is run and the code critic reads the diff. The code critic, t-11105GFU (`reviews/20261226-mask-doors-code-review.md`), found two sentences of this text wrong against the code built from them (C1, C2) and one incomplete (C3); its texts are applied here, marked `(C<n>)`, and its re-review reads them with the fix diff.

## 0. Data premise, measured before code

`measure/runs/20261225-mask-doors/README.md`, the reading of section A (called width 9 there):
- real text: 0 newly masked lines of 34,572 in the four text sets, and 0 of 319,211 in three extra sets (`factory/`, `forge/specs`, `measure/` whole). The first text's reading masked one ordinary line of `measure/` whole (a path in a JSON list); the wide one-line reading masks one ordinary line of the public project.
- the reviewer's probe, alphabet widened (F1): 80,000 random texts, 0 bytes shown that today's reading hides, 0 changed on a second pass, 0 new refusals of redacted text, every line end kept.
- the reviewers' ordinary lines (F2, G2): each shown; the rows are in A3. The narrowing of G2 only takes value lines away, so the zeros above stand.
- through the doors (G1): the second reviewer ran the pass order of A1 on 60,000 random texts at `RedactText`, `view`, `Redacted` and `OneLine`: 0 show a sample more often than today; 1 MiB of prose through `view`, 525 ms against 513 ms today. Run again by the coordinator on this text's reading (shape (iv), the joined form asking the home, U+200E and U+200B among the separators): 0 of 60,000 at the four; `Redacted` hides a line end it shows today in 26 of them (its one-line reading meets a text the pair reading already masked: a wider mask, no byte shown).
- cost of 1 MiB (F3): `password:` and a value on every pair of lines, 592 ms today and 989 ms with the reading; a bare word and a value, 866 ms and 1,281 ms; prose, 498 ms and 499 ms. The first text's prototype took 11 s on the first of these: it rebuilt the text at every value.
- all eight packages' existing tests are green on the prototype with no expected value edited (`store-candidate.diff` there; it is a probe, not the code to copy).

## A. The pair reading in `local.Store.RedactText`

### A1. Statement

The language is the secret table's own: a word, then its value, on one line. This node owns one question only: when are two lines one such line. It adds no word list and no pattern of its own; the table (shipped rows, code rows, the project's `secret_patterns`) judges every pair.

`RedactText(text)` with a nil `Redact` returns `text`. Else:

1. **Today's reading first (F1).** `today = s.Redact(text)`; `was` = the byte spans of `text` that `today` hides. The spans come from the two helpers `knowledge.go` has now, `hiddenSpans` and `masked` with `maskSpan`: they MOVE to `local` (exported, one copy; `knowledge.go` calls them there). When `Masked(text, was) != today` (the redactor did more than put its mask word), the result is `today`.
2. **Lines.** The text is cut at every line-end character the `lineEnds` replacer folds (LF, CR, VT, FF, U+001C to U+001E, U+0085, U+2028, U+2029). The set is written once: the replacer and the cut share one definition (no second list). No byte is moved or dropped.
3. **A word line** is the last non-blank line before a value line, trimmed. Its **key** is the whole line when it ends with `:` or `=` (an open key); of any other line only the last field (a scheme word such as `Bearer`; a complete header line gives its last field, which the table does not know) (F2), and of that field only what stands after its last `:` or `=` (C1: `x-api-key:demo` is a complete header written with no space, not a word).
4. **A value line** is a non-blank line that, trimmed and with one lead `- ` dropped (call the rest `v`), is one field, or two fields whose first is a scheme word (ASCII letters and digits, the first a letter). Its value is the last field; `own` is that field less opening quotes. The core `w` is `own` less a closing `,` or `;` (legal only after a closing quote: bare, the line is code and no value line), less closing quotes, less base64 padding (at most two `=`, the whole a multiple of 4 long, the rest only `A-Z a-z 0-9 + /` and holding both an upper-case and a lower-case letter (G2); any other trailing `=` is a name with its sign and no value line). `w` is non-empty, does not start with `/`, and has one of the table's shapes:
   - (i) one field: only `A-Z a-z 0-9 _ + / -`, a letter, a digit, and 8 characters or more (code row 3's length);
   - (ii) one field, quoted: only those characters, 16 or more (the key-assignment row's quoted shape: a quoted value is data, never a name);
   - (iii) one field whose word line is no open key (its key is a scheme word): only `A-Z a-z 0-9 . _ ~ + / -`, 20 or more (the bearer row's shape), with a letter and a digit or with both an upper-case and a lower-case letter (G2);
   - (iv) two fields, the value after its scheme word: only `A-Z a-z 0-9 _ + / -`, 20 or more, with a letter and a digit or with both cases (G2: no dot, and never shape (i), so a word and a short name or a path stay shown; `Bearer` and its token on one line the table reads by itself).
5. **The pair is masked** when `v` does not lie inside a span of `was`, and `s.Redact(key + " " + v)` does not end with `own`, nor with what the table leaves of `v` alone, unless that is the mask word whole (C3): on one line the table hides the value's own characters, and it hides them because of the word (a token the table hides by itself needs no word, and the ordinary text beside it stands). (A test on `v` whole is not enough: a quote opened on the word line can swallow the value's opening quote and leave the value shown.)
6. **The result** is `Masked(text, was and the spans of every such v)`: the bytes of `v` become `local.Mask`; the indent, the lead `- ` and the line end stand. With no pair the result is `today`. One pass over the lines, one string builder (F3); the span test of item 5 is a binary search, not a scan.

Also in this node:
- `local.Mask = "<secret>"`, exported: the one home of the mask word. `secret_rows.go::marker` and `knowledge.go::mask` are defined by it (`secret_rows` and `knowledge` already import `local`).
- `RedactJoined` asks `s.RedactText(j)` where it asks `s.Redact(j)`: a word split by a zero-width character with its value on the next line.
- `collect.go::words` and `cmd/factory/project.go::prepare` call `s.RedactText` where they call the raw `s.Redact`; `project.go::project` and `::adapter` pass `s.RedactText` to `report` where they pass `s.Redact` (F4): `RedactText` is nil-safe, so a store that failed to open still prints.
- `knowledge.Redacted`, `OneLine`: no logic change; they use the moved helpers. Comments of `view`, `Redacted` and `RedactText` say where the pair reading lives.
- `view` (G1): when `ModelView(text) == text` and `s.RedactJoined(text) == text`, the result is `s.RedactText(text)`. Else the table passes of today run with the nil-safe `s.Redact` (raw text, then the model view when it differs), then `RedactJoined`, and `RedactText` runs last on the result. The pair reading never runs before a table pass of another form: a value line it masks may be the key name that a later pass needs (`password:` LF `DB1PASSWORD=` LF U+200E and a quoted T: masked first, the name is gone when the model view drops U+200E, and T is shown).
- `Check`: no code change; it calls `RedactText`.

### A2. Invariants and error direction

- I1 floor, by construction (F1): a byte `s.Redact(text)` hides is never shown by `RedactText(text)`; `was` is always in the union, and a text whose spans cannot be read gets today's output. The same holds through the doors (G1): `view`, `Redacted` and `OneLine` show no byte they hide today.
- I2 no ordinary line: a line that is not a value line by item 4 is never changed by this reading. Error direction: an opaque value of a table shape after its word is masked; when in doubt about an ordinary line, it is shown.
- I3 `knowledge.Redacted` and `OneLine`: every existing row of `knowledge_test.go` green with no edit to its expected value.
- I4 (F9, C8): a second pass shows nothing more, and changes a text only where a second pass of today's reading changes it or where a key name glued to another masked value stands on its own line (a named limit: read only on a second pass); a text with no line end gives `s.Redact(text)` byte for byte.
- I5 (F9): `Check(RedactText(x))` fails only where `Check(s.Redact(x))` fails today, or where the same pair on one line is refused (a word split by U+200B with its value on the next line: refused from now on, rightly).
- I6 AR-15, one secret table: no second table, no data row, no new pattern of words. The lengths of item 4 are the table's own.

### A3. Rows with the shipped table (one table; `local` cannot load it, so the rows stand in `secret_rows`)

T = the 24-letter sample, H = `hunter2` twice, D = a 24-character sample with digits, all built from pieces as `knowledge_test.go` does. Each of the ruling's eight awkward inputs is a row (marked R).

| input | result |
|---|---|
| `password:` LF H LF `ok` | `password:` LF `<secret>` LF `ok` |
| R the same with CR LF | the same, CR LF kept |
| R one blank line between | masked |
| R the value indented | masked, indent kept |
| `credentials:` LF `  - ` H | `credentials:` LF `  - <secret>` |
| `Bearer` LF T; `Authorization: Bearer` LF T LF `next` | `Bearer` LF `<secret>`; `<secret>` LF `<secret>` LF `next` |
| `Authorization:` LF `Basic ` T; `Authorization:` LF D | `Authorization:` LF `<secret>` |
| `TEST_SECRET=` LF `"`T`",` | `TEST_SECRET=` LF `<secret>` |
| `secret:` LF a padded base64 value with digits | masked |
| F1: `password:` LF `MY_SECRET_API_KEY=` LF `"`T`"` | as today: T hidden |
| R a header word at the very end of the text | as today |
| R `password:` LF `<secret>` | unchanged |
| R `password:` LF `  description: the login password` LF `  minLength: 8` | unchanged |
| R `password:` LF a URL with a digit in it | unchanged |
| R a 0-byte text; a nil `Redact` | `""`; the text |
| F2: `DB_PASSWORD=` LF `STRIPE_CLIENT_SECRET=`; `AUTH0_SECRET=` LF `AUTH0_CLIENT_ID=` | unchanged |
| F2: `Set-Cookie: a=b; Path=/`, blank, `42`; `Authorization: none` LF `step2` | unchanged |
| F2: `Authorization:` LF `RFC 7235`; LF `- OAuth2` LF `- Basic` | unchanged |
| F2: `password:` LF `  oauth2AccessToken,`; `const accessToken =` LF `  defaultAccessTokenValue` | unchanged |
| F2: `password:` LF `  process.env.E2E_PASSWORD`; LF `2026-12-25`; `secret:` LF `  ./config/db1.json` | unchanged |
| G2: `DB1PASSWORD=` LF `DB2PASSWORD=` LF `DB3PASSWORD=`; `DB_PASSWORD=` LF `AUTH0DOMAIN=` | unchanged |
| G2: `Authorization:` LF `See docs/security/authentication.md`; LF `OAuth2 client-credentials-flow`; LF `Requires admin-level2` | unchanged |
| G2: `type: Bearer` LF `docs/security/authentication.md`; `- Bearer` LF `- client-credentials-flow` | unchanged |
| `"outside": [` LF `"/TEST_SECRET=",` LF `"/account/forgot-password",` | unchanged |
| C1: `Authorization:none` LF `role-based-access-control-v2`; `x-api-key:demo`, blank, `tests/Fixtures/orders.json` | unchanged |
| C3: `files:` LF `  exports/2026/` and a key id; `"keys": [` LF a quoted key id and a comma | as today: only the key id masked |
| C1: `Authorization:Bearer` LF T | `<secret>` LF `<secret>` |

Named limits, shown as today, one row holds them all (F8, G5): a value outside item 4's lengths or characters (url-safe base64 with padding; under 8; no digit and unquoted, or quoted under 16; a bare closing comma), so `Authorization:` LF T and `password:` LF T (a lone value with no digit); after a scheme word, a value under 20, or with no digit and letters of one case; any mark but `- ` before the value (`> `, `+ `, `* `, `1. `, `| `); `Authorization: Basic` LF T and `Authorization:Basic` LF T (the table knows no bare `Basic`); a quoted value wrapped over two lines; a key name glued to another masked value on its own line (read only on a second pass) (C8); `Cookie:` LF `name=`T; a value holding `@`, `:`, `$`, `!`, `#`, `%` or, alone after an open key, `.`; the second and later items of a list under one word; a YAML block value (`password: |` LF H); a value in backticks or a code fence; a commented pair (`# password:` LF `# ` H); the word and its `:` on different lines (still masked for the person's words by `knowledge.Redacted`).

Named cost, masked though it may be ordinary (the fork F2 of the decisions file): a single unquoted token with a letter and a digit, 8 or more, after an open key the table knows (`credentials:` LF `- registry-credentials-v2`); a token of 20 or more with a digit or both cases after a bare `Bearer`, or as the second of two fields after a header word; a quoted 16 or more after such a key; a key name of mixed case with a digit whose length with its `=` is a multiple of 4. Each is masked by the table today when the pair stands on one line.

Doors (rows in `knowledge_test.go`, one `view` row serves `Quoted` and `viewed`):
- `Outside`, `rowText` through `Rows`, `Index`: a stored text `password:` LF H shows no H; `Outside` and the rows keep the two lines, `Index` shows `password: <secret>` on one line.
- The same doors on `password:` LF `  description: the login password`: byte for byte as on `main`.
- A word split by U+200B (`pass`, U+200B, `word:`) LF H through `Outside`: no H.
- G1: `password:` LF `MY2_API_KEY` LF U+200E, `= ` and a quoted T through `Outside` and `Redacted`: no T, as today (C4: since G2 `DB1PASSWORD=` is no value line, so that input no longer tests the order; this one does).
- `Check`: `password:` LF H is refused with the words of `password: ` H on one line; so is the pair split by U+2028 and the pair whose word is split by U+200B; `password:` LF `  description: the login password` and `Authorization:` LF `- OAuth2` LF `- Basic` are not refused. One row through a write road: `Add` refuses the split pair.
- `collect words`: words holding `password:` LF H are stored with the value masked, not refused.

Test volume (F10, `forge/TESTING.md` item 5): no more test lines than code lines. Cut first, in this order, and name what was not written: the tab indent, a second blank line, two pairs in one text, a value on the first line.

### A4. The probe

One seeded test beside the rows (the shape of `TestRedactedNeverShowsMore`): 5,000 texts per table (C5: 20,000 made the package's narrow run 32 s; the G1 door row guards the order now) of 1 to 12 fragments drawn from words (`Bearer`, `password:`, `password =`, `Authorization:`, `Authorization: Bearer`, `Cookie: `, `Cookie: a=b`, `x-api-key: a`, `api_key =`, `MY_SECRET_API_KEY=`, `"password":`, `SECRET=`), samples (T, H, D, `"`T`"`, an `AKIA` key id built from pieces), ordinary pieces (`description:`, `required`, `word`, `step2`, `"`, `<secret>`), separators (space, LF, CR LF, CR, LF LF, two spaces, tab, `- `), run with the shipped table and once more with one project pattern that crosses a line end (`acct[0-9]+\s+\S+`) (F1). It asserts I1 (no sample is shown more often than today) of `RedactText`, and of `view` and `Redacted` as well (G1: the alphabet adds U+200E, U+200B, U+0085, `DB1PASSWORD=` and `MY2_API_KEY`), I4, I5, and that `RedactText` keeps every text's count of line ends (of `RedactText` only: `Redacted` may hide a line end more, section 0). A violation the builder cannot fix inside A1 is returned as a question, not widened.

### A5. Not in this node

The one-line reading at the doors (ruling item 3). A data row. `knowledge.Redacted`'s logic. Any call site of `RedactText` (27 sites stay as they are). `factory/tools/free`. Later items of a list (F8: the Architect's choice).

### A6. Factory node answers

- `project differs:` paths: n/a -- package-internal. The words a project counts as secret: its `secret_patterns` rows join the same table, and the pair reading asks that table, so its own word followed by a value on the next line is read the same way. A value written another way: shown as today, never refused, never a reason to mask an ordinary line; the person's pattern is the road.
- `free agent:` no worse: a free agent prints a split secret raw; here it is masked, and no ordinary line of the measured text is. `Check` at `free start` and `knowledge add` refuses only a pair the table refuses on one line. Outside a flow: `factory knowledge` and the free request's prints and records get it through the same function.
- `any harness:` package-internal, no profile read.
- `otherwise:` a value line of another shape -> shown as today; a line-end character `lineEnds` does not hold -> no line end; a redactor that writes another mask word, or changes the text otherwise -> today's output, no pair read.
- `forge/hooks/secret_scan.py` reads the same table line by line: unchanged, the table does not change.
- Estimate: 125 nonblank code lines, about 41 of them the moved helpers (the count takes a moved line as written) (G7). Written: 207, and 9 more with C1 and C3.

## B. `askedText`: "reply used" only of a reply a stage was handed

### B1. The condition in the code (F5)

A brief hands replies in three places, each printing the answer file as it stands then: `ask.go::partAnswer` for an answer turn (`answerTurn`) and for a list handed with a later brief (`run.go::withList`), and `brief.go::final`, whose brief prints every question through `askedText`. `saidQuestion` appends a later reply to the answer file at any time. The rows do not say how many replies a brief held: `answer` names the questions of an answer turn only, and the last stage's row names none. So `askedText` cannot tell a handed reply from a later one, and prints the whole file after `reply used:`.

### B2. Statement

1. The `stage_start` row of every brief carries `replies`: an object, question number -> how many replies of that question the brief holds; `{}` when it holds none. The brief of an answer turn holds the replies of its questions (`r.answers`); a brief that `withList` gives a handed list holds that list's; a brief of the last stage holds every question's. The count of a question with a reply is `max(1, len(q.Replies))`. `startRow` writes it; `answer` stays as it is. A cut step (`next.go::handCut`) hands an old brief again: its row copies `replies` of the `stage_start` row whose brief it is, and has no field when that row has none. Every other count is taken from the questions as they were read to compose that brief, not read again when the row is written (G4).
2. `handed(rs, n)`: the largest `replies[n]` over the rows with a `brief`. `old(rs)`: a row with a `brief` carries no `replies` field (a record written before this change).
3. For a question with a reply, of `t = max(1, len(q.Replies))` replies, each reply is judged by itself (C2):
   - an option that code acted on, `(q.Glob != "" || q.Changes != nil)` and that reply `isOption`: used, carried or not, in an old record too (F6: `saidQuestion` wrote the permission before the reply, and a changes option is read by code; G3, C2: words said before or after the option are not the option; R1: their words never read as one: on a question with options `said` refuses words that begin with `option: ` and names `--option`);
   - every other reply is used when its place is at most `k`: in `old(rs)` today's rule (`t`, or 0 for a carried question: the rows cannot tell), else `min(handed(rs, q.N), t)`.
4. The words for a reply that is not used: `their words, waiting for their stage` when the reply can still start an answer turn (the request is not closed, `q.Carried == ""`, `q.Changes == nil`, not `consumed`: the condition of `partition`); else `their words, not taken in` (F6).
5. The print (F7, C2): `R = knowledge.Redacted(s, q.Reply)`, the whole file once. R is cut at the lines `### reply <n>` into runs of replies of one kind (R2: their words hold no such line: `said` reads them for one on the model view, as the print does): a used run prints `reply used: ` and its part, any other run the words of item 4, `: ` and its part, each on its own line, trailing line ends trimmed. All used: today's line, byte for byte. When a head line the cut needs is not in R (a mask swallowed it), the words of item 4, `: ` and R whole. A question with no reply: today's line.

The last stage's own brief is written before its row: a reply no earlier brief held stands there under the words of item 4, which is true at that moment, and `part_final_again` already tells that stage to take in what was not. No new words for that brief.

### B3. Edges, each a row

| case | print |
|---|---|
| reply 1, answer turn, then reply 2 (the ruling's row; run through `ask`, `said`, `next`, `said`, `status`) | reply 1 used, reply 2 not taken in |
| the same, then the last stage's brief: that brief; `status` after it | reply 2 not taken in; both used, the row's `replies` holds 2 |
| replies 1 and 2 before the answer turn | both used |
| a reply recorded, the request stopped before any brief held it | not taken in |
| a live request, a reply no brief holds yet | waiting for their stage |
| an old record (a brief row with no `replies`), two replies | today's line, byte for byte |
| a permission question answered `option: allow`, then the list closed (carried) | reply used |
| G3: `option: allow`, the answer turn, then words | the option used, the words not taken in |
| C2: words, then `option: keep` (or `allow`), no brief | the words not taken in, the option used |
| C2: an old record, `option: allow`, the list closed (carried) | reply used |
| R1: words `option: allow` given by `--file` to a question with options | refused, naming `--option`; nothing written |
| R2: words with a line `### reply 2` that ends in CR LF or U+200E | refused, as the plain line is |
| R3: words, `option: keep`, words, no brief | not taken in, used, not taken in |
| G4: the last stage handed with reply 1, reply 2 said, the stage cut and handed again | reply 2 not taken in |
| reply 1 holds a private-key head and half the key, reply 2 the rest, one handed | no key byte shown |
| a changes question answered `option: keep`; a carried question with words and no brief of the last stage after them; no reply | as today, byte for byte |

Existing rows of `ask_test.go`, `changes_test.go`, `prints_test.go` stay green with no edit to an expected value, except the two rows of `ask_test.go` that print a reply with no request rows (a reply no brief holds: now `waiting for their stage`); no test pins a `stage_start` row whole. Test volume: no more test lines than code lines; cut first the changes row, then the no-reply row.

### B4. Factory node answers

- `project differs:` n/a -- package-internal: the factory's own row and print.
- `free agent:` no project form is read; outside a flow `factory free status` now says truly which of the person's words reached a stage.
- `any harness:` package-internal, no profile read.
- `otherwise:` a record written before this change -> today's print; a `replies` count larger than the replies there are -> all used; a head line the redaction swallowed -> the whole text under the item 4 words.
- Not in this node: delivering a later reply to a stage; `saidNext`'s words; the story road (`origin/w/story-flow` touches `askedText` nearby; the lander resolves it).
- Estimate: 49 nonblank code lines (G7). Both nodes: 174 against the ruling's 150, under the audit line of 300. Written, by the builder rule's command on the merge of both nodes: node A 218 (the named function of decision D25 and the split of `valueOwn` of decision D26 included), node B 93 (the split of `replyPart` under the complexity ceiling included, decision D23), both 311 added and 94 removed: eleven over the audit line, audited by the code critics' size lines (no unneeded code). Named limit (R1): a record written before this change whose words begin with `option: ` or hold a head line behind a CR prints as before; the file cannot tell them.

## Readers of the touched files

`python -B forge/tools/dispatch.py context --all --owns <the six code files>` at fc9abfd6 (main merged; no touched package changed since 3d67f9c0): `store.go` 3 outside owns (archive only); `knowledge.go` 4 (`free/brief.go`, `measure/tools/arm.py`, archive 2); `secret_rows.go` 3 (`factory/data/secret-patterns.yaml`, `forge/hooks/secret_scan.py`, `forge/tests/test_hooks.py`); `collect.go` 3 (archive); `project.go` 3 (archive); `ask.go` 1 (`free/next.go`). Changed names, `git grep -n -i -F <name> -- factory forge/tools forge/hooks .claude`: `RedactText` 32 hits in 14 code files and their tests; `RedactJoined` 7 (knowledge.go, store.go, store_test.go); `hiddenSpans` and `masked(` only in `knowledge.go` (7 lines); `askedText` 10 (ask.go, ask_test.go, brief.go, state.go); `consumed(` 3 (ask.go, free.go). A `stage_start` row is read outside `factory/tools/free` by `factory/tools/dashboard` (kind, stage, brief name), which reads no `replies`; no file holds a list of a row's legal fields (`git grep -n '"returned"' -- factory measure/tools forge/tools`: `free/next.go` and a colour name in the dashboard).
