# Mask doors: what a pair reading in `local.Store.RedactText` newly masks on real project text

Measured 25.12.2026 by the coordinator of session 9cf18f42, before any code, by ruling D-136CWD item 5. The shipped secret table, three candidate readings in turn. The question: if `RedactText` also reads a value on the line after its word, which lines of ordinary project text does it newly mask? A newly masked ordinary line is a defect of the reading.

**In short.**
- The reading the brief takes (width 9 below) newly masks **0 lines** in the four text sets (34,572 lines of 286 files) and **0** in three extra sets (319,954 lines of 7,738 files; the two sets of this repository that hold this work's own files grew between runs).
- Two earlier candidates were dropped by this measurement and by the plan review. The widest (width 0: any line after a word) masks an ordinary `key=value` line of the public project's example-environment file. The first narrow one (width 8) masked one ordinary line of this repository's own `measure/` folder until its test was tightened, and the plan review (`forge/specs/reviews/20261225-mask-doors-plan-review.md`) then showed, on lines it wrote, that it still masked ordinary lines and could show a secret that today's reading hides.
- Real project text almost never holds a value on the line after a secret word: the text sets bound the harm (ordinary lines masked), not the catch. The catch rests on the control table below and on the random probe.
- All existing tests of the eight touched packages stay green on the prototype, the rows of `knowledge.Redacted` included.

## What was measured

The prototype is `store-candidate.diff` (a patch of `factory/tools/local/` and of `knowledge.go::view`, never committed to `factory/`; a probe, not the code to copy; its measuring switch `PairLevel` is 9 for the reading of the brief's third text). Each file is read whole as one text, as a door that prints a document reads it. For every line that is not blank the reading takes the last non-blank line before it as the word line and asks the table whether the pair, written on one line, hides the value. A line is taken as a value at one of three widths:

- width 0: any line.
- width 8 (the first brief's reading): one field, or a scheme word and one field, a lead `- ` aside; the value (its quotes, a closing `,` or `;` and `=` padding aside) is made of the bearer row's characters and holds a digit, or of the key-assignment row's characters and is 16 or longer. The value is masked in the text first, and the table reads the result.
- width 9 (the reading of the brief's second text, section A1): today's reading runs first and its hidden spans are kept; the value has a letter, a digit and 8 or more of the key-assignment row's characters, or is quoted and 16 or longer, or follows a scheme word and has 20 or more of the bearer row's characters; a closing `,` or `;` counts only after a quote, a trailing `=` only as base64 padding; of a word line that does not end with `:` or `=` only the last field is the word. After the second plan review (`forge/specs/reviews/20261225-mask-doors-plan-rereview.md`, G2) the shape was narrowed once more: the two long shapes and a padded value ask for a digit or both letter cases, and a value after a scheme word on its own line takes the long shape without a dot only. That narrowing only takes value lines away. The count table is the run after it (the run before it gave 0 newly masked lines in every set too, with more pairs sent); the control table shows width 9 as narrowed.

The measurement prints file, line number and class, never a line's text; the class is mechanical (`classOf` in `measure_doors_test.go.txt`).

## Counts

Raw output: `sets.txt`. "Pairs sent" is how many lines the reading had to ask the table about, its extra cost.

| text set | files | lines | width 0: pairs sent / newly masked | width 8 | width 9, narrowed |
|---|---|---|---|---|---|
| `factory/data` | 10 | 1,816 | 1,796 / 0 | 15 / 0 | 15 / **0** |
| `measure/mybooks` | 42 | 2,422 | 2,074 / 0 | 17 / 0 | 2 / **0** |
| `forge/tests/fixtures` | 13 | 350 | 286 / 0 | 5 / 0 | 0 / **0** |
| MyBooks, public clone at a25b0801 | 221 | 29,984 | 27,902 / 1 | 155 / 0 | 8 / **0** |
| extra: `factory/` whole | 215 | 45,790 | 41,763 / 0 | 351 / 0 | 276 / **0** |
| extra: `forge/specs` | 1,349 | 138,466 | 107,523 / 0 | 477 / 0 | 120 / **0** |
| extra: `measure/` whole | 6,174 | 135,698 | 120,159 / 1 | 976 / 0 | 305 / **0** |

The one line of width 0: `.env.example:43` of the public project, class `key=value` (an ordinary line: a key and its value, under a secret key left empty). That file holds a real credential; no line of it was printed, stored or used. The one line width 0 masks in `measure/` whole, which the first narrow reading also masked before its test was tightened: `measure/runs/phase4/free-path/three-seeds/runs/u3v2-free.json:49`, a path in a JSON list after a string that ends in `SECRET=` (the quote the word line opens swallowed the value's opening quote). Width 9 on the model view of the files the model view changes: 0 more in every set.

## Controls (synthetic, tokens built from pieces)

`TestMeasureControls`, value hidden or shown per width; today is the shipped reading. T is a 24-letter sample, D a 24-character sample with digits, H `hunter2` twice.

| case | today | width 0 | width 8 | width 9 |
|---|---|---|---|---|
| `password:` / H; the same with CR LF; with a blank line; indented; as a list item | shown | hid | hid | hid |
| `Bearer` / T; `Authorization: Bearer` / T | shown | hid | hid | hid |
| `Authorization:` / `Basic` T; `Authorization:` / D | shown | hid | hid | hid |
| `TEST_SECRET=` / quoted T with a comma; `secret:` / a padded base64 value | shown | hid | hid | hid |
| `password:` / `MY_SECRET_API_KEY=` / quoted T (today hides T) | hid | **shown** | **shown** | hid |
| `Authorization:` / T (no digit); `Authorization: Basic` / T | shown | hid | hid | **shown** (named limit) |
| `Cookie:` / `name=`T; `Authorization:` / `Basic` and 12 letters | shown | hid | **shown** | **shown** (named limit) |
| the second item of a list under one word | shown | shown | shown | **shown** (named limit) |
| nested ordinary keys; one ordinary word; a URL; `KEY=` then `PORT=<number>`; an identifier; `Bearer Token`; an environment reference; a code call; a path | shown | **hid** | shown | shown |
| a path in a JSON list after a string ending in `SECRET=` | shown | **hid** | shown | shown |
| two empty environment keys in a row (two forms); a body `42` or an id after a complete `Set-Cookie` line; `Authorization: none` / `step2` | shown | **hid** | **hid** | shown |
| `Authorization:` / `RFC 7235`, `Section 4.2`, `- Step 2`, `- OAuth2`; a resource name under `credentials:` | shown | **hid** | **hid** | shown |
| an identifier with `;`, bare, and with a digit and a comma; a dotted path; an environment reference with a digit; a date | shown | **hid** | **hid** | shown |
| numbered empty environment keys (`DB1PASSWORD=` three times; `DB_PASSWORD=` / `AUTH0DOMAIN=`); `Authorization:` / a word and a flow name, or a word and a role with a digit; `- Bearer` / a flow name as a list item | shown | **hid** | **hid** | shown |
| `Authorization:` / `See` and a dotted path, or `see` and an environment reference; `type: Bearer` / a dotted path | shown | **hid** | shown | shown |
| a resource name with a version digit under `credentials:`; an identifier with a digit, bare, under `password:` | shown | **hid** | **hid** | **hid** (named cost) |
| a sentence, a placeholder `<token>`, the word `<secret>`, a header word at the very end, a 0-byte text | as today | as today | as today | as today |

The random probe (the plan reviewer's, its word list widened: complete headers, a key name that is itself a value line, quotes, `SECRET=`, a sample with digits): 80,000 texts of 1 to 12 fragments, width 9 against today: 0 texts where a sample is shown more often than today, 0 that change on a second pass, 0 that `Check` newly refuses after redaction, 0 that lose a line end. A project pattern that crosses a line end (`acct[0-9]+\s+\S+`): the same output as today. Run again after the narrowing: the same four zeros.

The door probe (the second plan reviewer's, `doors_probe_test.go.txt`; U+200E and U+200B added to its separators): 60,000 texts through `RedactText`, `view`, `Redacted` and `OneLine`, the narrowed width 9 with the pass order of the brief's A1 against today: 0 texts where a sample is shown more often than today at any of the four; `Redacted` hides a line end it shows today in 26 (a wider mask, no byte shown). Before that pass order (the second review's finding G1) `view` and `Redacted` showed a sample today hides in one text of 60,000 each. 1 MiB of prose through `view`: 492 ms today, 530 ms with the reading.

Cost, one text of 1 MiB, today and width 9: `password:` and a value on every pair of lines 592 ms and 989 ms; a bare word and a value 866 ms and 1,281 ms; a value on every line 586 ms and 1,313 ms; ordinary prose 498 ms and 499 ms. Width 8 took 11 s on the first of these (the plan review's finding F3: it rebuilt the text at every value).

## Command

From a scratch copy of `factory/` outside the repository, with the patch applied and the test file copied to `tools/secret_rows/measure_doors_test.go`:

```
MASK_CORPUS="factory/data=<repo>/factory/data;measure/mybooks=<repo>/measure/mybooks;forge/tests/fixtures=<repo>/forge/tests/fixtures;MyBooks=<clone>;extra:factory(whole)=<repo>/factory;extra:forge/specs=<repo>/forge/specs;extra:measure(whole)=<repo>/measure" GOTOOLCHAIN=go1.26.12 go test ./tools/secret_rows -run TestMeasureDoors -v -timeout 55m
MASK_CONTROLS=1 GOTOOLCHAIN=go1.26.12 go test ./tools/secret_rows -run TestMeasureControls -v
GOTOOLCHAIN=go1.26.12 go test ./tools/knowledge -run 'TestCritFuzz|TestCritCost|TestCritPattern' -v
GOTOOLCHAIN=go1.26.12 go test ./tools/knowledge -run 'TestTwoFuzz|TestTwoDoor' -v
GOTOOLCHAIN=go1.26.12 go test ./tools/local ./tools/knowledge ./tools/secret_rows ./tools/free ./tools/dashboard ./tools/journal ./tools/collect ./cmd/...
```

The clone: `git clone --depth 1 https://github.com/e-semenyuk/mybooks <clone>`, outside the repository tree; nothing of it is committed. The third command is the probe (`probe_test.go.txt`, copied to `tools/knowledge/`); the fourth is the door probe (`doors_probe_test.go.txt`, copied to `tools/knowledge/zz_two_test.go`); the fifth printed eight `ok` lines on the prototype, before and after the narrowing.

## The built code

After the builders handed back, the same text sets were read by the code itself (the merge of both builder branches: commit 185b4b57, and again after the first fix round, commit dc36829d, whose numbers stand below; the later fix rounds change no product file of the mask, `git diff dc36829d e0ef24ef` over `factory/tools/local`, `knowledge`, `secret_rows` and `collect` shows one test file; the two CI fixes after them move code inside `local/store.go` and are read once more, below the table): `Store.RedactText` against the table alone (`Store.Redact`), file by file and once more on the model view of each file, lines compared one by one. Raw output: `built.txt`; the test: `measure_built_test.go.txt`, copied to `tools/secret_rows/` of a scratch copy of that tree.

| text set | text files | lines | newly masked | more on the model view | not stable on a second pass |
|---|---|---|---|---|---|
| control: one file, `password:` and a sample on the next line, then nested ordinary keys | 1 | 6 | 1 (the sample's line) | 0 | 0 |
| `factory/data` | 10 | 1,816 | **0** | 0 | 0 |
| `measure/mybooks` | 42 | 2,422 | **0** | 0 | 0 |
| `forge/tests/fixtures` | 13 | 350 | **0** | 0 | 0 |
| MyBooks, public clone at a25b0801 | 221 | 29,984 | **0** | 0 | 0 |
| extra: `factory/` whole | 215 | 45,790 | **0** | 0 | 0 |
| extra: `forge/specs` | 1,350 | 138,659 | **0** | 0 | 0 |
| extra: `measure/` whole | 6,176 | 135,888 | **0** | 0 | 0 |

```
MASK_CORPUS="control=<a folder with the control file>;<the seven sets as above>" GOTOOLCHAIN=go1.26.12 go test ./tools/secret_rows -run TestMeasureBuilt -v -timeout 55m
```

Read a third time on the head that holds both CI fixes (commit eae12d57: `toLF` built by a named function, `valueOwn` split in two), the same command, raw output `built-ci-fixes.txt`. The sets had grown by then (the merge of `main` and this branch's own documents): the control file 1; `factory/data` 10 files, 1,816 lines; `measure/mybooks` 42, 2,425; `forge/tests/fixtures` 13, 350; MyBooks 221, 29,984; `factory/` whole 215, 46,350; `forge/specs` 1,357, 139,448; `measure/` whole 6,341, 145,010. Every set: **0** newly masked, 0 more on the model view, 0 not stable on a second pass.

## What the measurement does not show

- One run on sets of one kind of project (a TypeScript test project and this repository). Another project's documents can hold a shape these do not; the named cost of the control table is such a shape.
- The text sets hold no true split secret, so they bound only the harm, not the catch.
- The counts of `forge/specs` move with this work's own files (the brief and the review are in it).
