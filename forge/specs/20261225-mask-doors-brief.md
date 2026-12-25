# Mask doors: the pair reading at one home, and the "reply used" print (brief)

Work-list records L-658VCS, L-659CWD, L-654EEQ (part 2). Ruling: D-136CWD of 25.12.2026 (the Architect's; its text stands in the task of session 9cf18f42 and in `20261225-mask-doors-lead-decisions.md`). Two nodes with disjoint files: A the mask, B the print. Written by the coordinator; no designer (journal `dispatch_skipped`: the reading is the measurement's own prototype, and a designer has no shell).

## 0. Data premise, measured before code

`measure/runs/20261225-mask-doors/README.md`: the narrow reading of section A newly masks 0 lines of 34,572 in the four text sets (and 0 of 183,706 in two extra sets); the wide one-line reading masks 1 ordinary line. All eight packages' existing tests are green on the prototype (`store-candidate.diff` there; it is a probe, not the code to copy). Worst-case cost: 1 MiB, 443 ms today, 838 ms with the reading.

## A. The pair reading in `local.Store.RedactText`

### A1. Statement

The language is the secret table's own: a word, then its value, on one line. This node owns one question only: when are two lines one such line. It adds no word list and no pattern of its own; the table (shipped rows, code rows, the project's `secret_patterns`) judges every pair.

`RedactText(text)` with a nil `Redact` returns `text`. Else:

1. **Lines.** The text is cut at every line end `lineEnds` folds (LF, CR, VT, FF, U+001C to U+001E, U+0085, U+2028, U+2029). No byte is moved or dropped: outside a masked value the text stands byte for byte, its line ends too.
2. **A value line** is a non-blank line that, trimmed and with one lead `- ` dropped (call the rest `v`), is one field, or two fields whose first is a scheme word (starts with a letter; letters, digits, `.`, `_`, `-`). Its value is the last field. The value, less surrounding `"` and `'`, a closing `,` or `;`, and trailing `=`, must be non-empty and have a secret shape of the shipped table: only `A-Z a-z 0-9 . _ ~ + / -` (the bearer row's characters) with at least one digit, or only `A-Z a-z 0-9 + / _ -` (the key-assignment row's) and 16 characters or more.
3. **Its word line** is the last non-blank line before it, trimmed, whatever it holds.
4. **The pair is masked** when both hold: (a) `s.Redact(word + " " + v)` no longer ends with `v`: on one line the table hides the value; (b) `s.Redact` of the text from the word line's first byte through `v`'s last byte still ends with `v`: today's reading leaves it shown. When (b) fails, today's reading already masks there and its output stands untouched.
5. **Masked** means the bytes of `v` are replaced by `local.Mask`; the indent, the lead `- ` and the line end stand. (a) is asked before (b): most lines fail (a) and cost one call.
6. The result is `s.Redact` of the text with those values masked.

Also in this node:
- `local.Mask = "<secret>"`, exported: the one home of the mask word. `secret_rows.go::marker` and `knowledge.go::mask` are defined by it (`secret_rows` and `knowledge` already import `local`).
- `RedactJoined` asks `s.RedactText(j)` where it asks `s.Redact(j)`: a word split by a zero-width character with its value on the next line.
- `collect.go::words` and `cmd/factory/project.go::prepare` call `s.RedactText` where they call the raw `s.Redact`: `words` redacts and then calls `Check`, which now reads pairs, so without this the command would refuse words it has just redacted.
- `knowledge.Redacted`, `OneLine`, `view`: no logic change. Comments of `view`, `Redacted` and `RedactText` say where the pair reading lives.
- `Check`: no code change; it calls `RedactText`.

### A2. Invariants and error direction

- I1 floor: a byte `s.Redact(text)` hides is never shown by `RedactText(text)`. Held by 4(b) and proved by a seeded probe (A4), as the earlier fix was.
- I2 no ordinary line: a line that is not a value line by item 2 is never changed by this reading. Error direction: an opaque value of a secret shape after its word is masked; when in doubt about an ordinary line, it is shown.
- I3 `knowledge.Redacted` and `OneLine`: every existing row of `knowledge_test.go` green with no edit to its expected value.
- I4 idempotent: `RedactText(RedactText(x)) == RedactText(x)`; a text with no line end gives `s.Redact(text)` byte for byte.
- I5 no door refuses what it just redacted: `Check(RedactText(x))` fails only where `Check(s.Redact(x))` fails today.
- I6 AR-15, one secret table: no second table, no data row, no new pattern of words.

### A3. Awkward inputs, each decided, each a test row with the shipped table

T = the 24-letter sample, H = `hunter2` twice, both built from pieces as `knowledge_test.go` does.

| input | result |
|---|---|
| `password:` LF H LF `ok` | `password:` LF `<secret>` LF `ok` |
| the same with CR LF | the same, CR LF kept |
| `password:`, a lone CR, H; `Bearer`, U+2028 or U+001C, T | masked, the break kept |
| `password:`, U+2028 or U+001C, H | `<secret>`, as today (the code row reads these two as no white space and hides the pair whole: 4(b)) |
| one or more blank lines between | masked |
| the value indented by spaces or a tab | masked, indent kept |
| `credentials:` LF `  - ` H | `credentials:` LF `  - <secret>` |
| `Bearer` LF T | `Bearer` LF `<secret>` |
| `Authorization:` LF `Basic ` T; `Authorization:` LF T | `Authorization:` LF `<secret>` |
| `Authorization: Bearer` LF T LF `next` | `<secret>` LF `<secret>` LF `next` (line 1 is today's mask) |
| `api_key =` LF `"`T`"` | as today (the key-assignment row hides the pair whole: 4(b)) |
| two pairs in one text | both masked |
| a header word at the very end of the text; a value on the first line | as today |
| `password:` LF `<secret>` | unchanged |
| `password:` LF `  description: the login password` LF `  minLength: 8` | unchanged |
| `password:` LF `  description:` | unchanged |
| `password:` LF a sentence; LF `required` | unchanged |
| `password:` LF a URL with a digit in it | unchanged |
| `API_KEY=` LF `PORT=30001234` | unchanged |
| `Authorization:` LF `Bearer Token`; LF `Bearer <token>` | unchanged |
| `password:` LF `  process.env.PASSWORD,`; `const secret =` LF a call with parentheses | unchanged |
| a 0-byte text; a nil `Redact` | `""`; the text |
| named limits, shown as today: `Cookie:` LF `name=`T; `Authorization:` LF `Basic ` and a 12-letter value with no digit; a value holding `@`, `:` or `$`; the word and its `:` on different lines | unchanged (the last is still masked for the person's words by `knowledge.Redacted`) |

Doors (rows in `knowledge_test.go`):
- `Outside`, `rowText` through `Rows` and `Context`, `Index`, `Quoted`, a `viewed` row: a stored text `password:` LF H shows no H; `Outside` and the rows keep the two lines, `Index` and `Line` show `password: <secret>` on one line.
- The same doors on `password:` LF `  description: the login password`: byte for byte as on `main` (the case of D5 of the earlier decisions file).
- A word split by U+200B (`pass`, U+200B, `word:`) LF H through `Outside`: no H.
- `Check`: `password:` LF H is refused with the words of `password: ` H on one line; so is the pair split by U+2028 (model view form) and the pair whose word is split by U+200B (joined form); `password:` LF `  description: the login password` is not refused. One row through a write road: `knowledge add --text` (or `Add`) refuses the split pair.
- `collect words`: words holding `password:` LF H are stored with the value masked, not refused.

### A4. The probe

One seeded test beside the rows (the shape of `TestRedactedNeverShowsMore`): 20,000 texts of 1 to 12 fragments drawn from words (`Bearer`, `password:`, `password =`, `Authorization:`, `Cookie: `, `api_key =`), samples (T, H, `"`T`"`, an `AKIA` key id built from pieces), ordinary pieces (`description:`, `required`, `word`), separators (space, LF, CR LF, CR, LF LF, two spaces, tab, `- `). It asserts I1 (no sample today hides is shown), I4 (idempotent; no line end: as today) and that every text keeps its count of line ends. A violation the builder cannot fix inside A1 is returned as a question, not widened.

### A5. Not in this node

The one-line reading at the doors (ruling item 3). A data row. `knowledge.Redacted`'s logic. Any call site of `RedactText` (27 sites stay as they are). `factory/tools/free`.

### A6. Factory node answers

- `project differs:` paths: n/a -- package-internal. The words a project counts as secret: its `secret_patterns` rows join the same table, and the pair reading asks that table, so its own word followed by a value on the next line is read the same way. A value written another way (a `name=value` under a header, other characters): shown as today, never refused, never a reason to mask an ordinary line; the person's pattern is the road.
- `free agent:` no worse: a free agent prints a split secret raw; here it is masked, and no ordinary line is (0 of 34,572 measured). Outside a flow: `factory knowledge` and the free request's prints and records get it through the same function; `Check` at `knowledge add` is the shared safety mechanism shown on a free request (the write-road row).
- `otherwise:` a value line of another shape -> shown as today; a line-end character `lineEnds` does not hold -> no line end; a redactor that writes another mask word -> the pair's value still carries `local.Mask`.
- Estimate: 60 nonblank code lines.

## B. `askedText`: "reply used" only of a reply a stage was handed

### B1. The condition in the code

A stage is handed replies in one place, `ask.go::answerTurn`: the brief holds `q.Reply`, and `next.go::startRow` writes the question's number into the `answer` list of the `stage_start` row that names the brief. After that row `ask.go::consumed` is true for good, `partition` never takes the question again, and `saidQuestion` still appends a later reply to the answer file. That later reply reaches no stage; `askedText` prints the whole file after `reply used:`. The rows do not say how many replies the brief held.

### B2. Statement

1. `answerTurn` appends `q.N` to `r.answers` once per reply it hands: `max(1, len(q.Replies))` times. `holds` and `consumed` read the list as before. (The story road on `origin/w/story-flow` counts `bug_answer` the same way.)
2. `handed(rs, n)`: how many times `n` stands in the `answer` lists of rows with a `brief`.
3. For a question with a reply, `askedText` counts the replies taken, `k`:
   - carried (`q.Carried != ""`): 0 (as today);
   - `handed > 0`: `handed`, at most the number of replies;
   - else a changes question (`q.Changes != nil`: code reads its option, no stage does) or a request that is not closed (the reply waits for its stage, `asked` hands it): all;
   - else (the request closed and no brief held it): 0.
4. The print: all taken: today's line, byte for byte. None: `their words, not taken in: ` and the replies (today's carried line). Some: `reply used: ` and the answer file up to the head of reply `k+1`, then on a new line `their words, not taken in: ` and the rest; each part through `knowledge.Redacted`, trailing line ends trimmed. A question with no reply: today's line.

### B3. Edges

| case | print |
|---|---|
| reply 1, answer turn, then reply 2 (the ruling's row; run through `ask`, `said`, `next`, `said`, `status`) | reply 1 used, reply 2 not taken in |
| replies 1 and 2 before the answer turn | both used; the row's `answer` holds the number twice |
| a reply recorded, the request stopped before any brief held it | not taken in |
| an old row: `answer` holds the number once, two replies | reply 1 used, reply 2 not taken in (named cost: a record written before this change may say so of a reply that was handed; no reply is lost from the print) |
| `answer` holds the number more often than there are replies | all used |
| a changes question answered `option: keep`; a carried question with a reply; a live request with a reply not yet handed; no reply | as today, byte for byte |
| a reply to the list (`q.List`) | counted like any other |
| an answer file with words before any `### reply` head (`Replies` empty) | one reply: used once handed |

Existing rows of `ask_test.go`, `changes_test.go`, `prints_test.go` stay green with no edit to an expected value, except a row that pins the `answer` list of a turn that handed two replies.

### B4. Factory node answers

- `project differs:` n/a -- package-internal: the factory's own row and print.
- `free agent:` no project form is read; outside a flow `factory free status` now says truly which of the person's words reached a stage.
- `otherwise:` a count the rows cannot explain -> all used (never "not taken in" by guess, except the old row above).
- Not in this node: delivering a later reply to a stage; `saidNext`'s words; the story road.
- Estimate: 30 nonblank code lines.

## Readers of the touched files

`python -B forge/tools/dispatch.py context --all --owns <the six code files>` at 3d67f9c0: `store.go` 3 outside owns (archive only); `knowledge.go` 4 (`free/brief.go`, `measure/tools/arm.py`, archive 2); `secret_rows.go` 3 (`factory/data/secret-patterns.yaml`, `forge/hooks/secret_scan.py`, `forge/tests/test_hooks.py`); `collect.go` 3 (archive); `project.go` 3 (archive); `ask.go` 1 (`free/next.go`). Changed names, `git grep -n -i -F <name> -- factory forge/tools forge/hooks .claude`: `RedactText` 32 hits in 14 code files and their tests; `RedactJoined` 7 (knowledge.go, store.go, store_test.go); `askedText` 10 (ask.go, ask_test.go, brief.go, state.go); `consumed(` 3 (ask.go, free.go). The `answer` list of a `stage_start` row has no reader outside `factory/tools/free` (`git grep '"answer"' -- measure/tools forge/tools factory/tools/dashboard factory/tools/journal`: 0 hits on that row).
