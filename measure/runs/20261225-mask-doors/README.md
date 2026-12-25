# Mask doors: what a pair reading in `local.Store.RedactText` newly masks on real project text

Measured 25.12.2026 by the coordinator of session 9cf18f42, before any code, by ruling D-136CWD item 5. One run, one candidate, the shipped secret table. The question: if `RedactText` also reads a value on the line after its word, which lines of ordinary project text does it newly mask? A newly masked ordinary line is a defect of the reading.

**In short.**
- The narrow reading (width 6 below, the one the brief takes) newly masks **0 lines** in all four text sets: 34,572 lines of 286 files.
- The widest reading (width 0: any line after a word, as the one-line reading does) newly masks **1 line**, and it is an ordinary one: a `key=value` line after an empty secret key in the public project's example-environment file. So the wide reading is not built, and the narrow one spares no caller.
- Real project text almost never holds a value on the line after a secret word: that one line is the only one in 34,572. The proof that the narrow reading hides what it should is the control table below, not the text sets.
- All existing tests of the seven touched packages stay green on the prototype, the rows of `knowledge.Redacted` included.

## What was measured

The prototype is `store-candidate.diff` (a patch of `factory/tools/local/store.go`, never committed to `factory/`). For every line that is not blank it takes the last non-blank line before it as the word line, and asks the table two things: does the pair, written on one line, hide the value; and does the text as it stands leave the value shown. Both yes: the value is masked, the lines stand. A line is taken as a value at one of three widths:

- width 0: any line.
- width 1: one field, or a scheme word and one field (a lead `- ` aside).
- width 6: width 1, and the value (its quotes, a closing `,` or `;` and `=` padding aside) is made of the bearer row's characters `A-Z a-z 0-9 . _ ~ + / -` and holds a digit, or is made of the key-assignment row's characters `A-Z a-z 0-9 + / _ -` and is 16 or longer.

Each file is read whole as one text, as a door that prints a document reads it. The measurement prints file, line number and class, never a line's text; the class is mechanical (`classOf` in `measure_doors_test.go.txt`): `nested-key`, `prose`, `url`, `two-words`, `one-word`, `identifier`, `key=value`, `opaque:*`, `scheme+opaque:*`.

## Counts

Raw output: `sets.txt`. "Pairs sent" is how many lines the reading had to ask the table about, its extra cost.

| text set | files | lines | width 0: pairs sent / newly masked | width 1 | width 6 |
|---|---|---|---|---|---|
| `factory/data` | 10 | 1,816 | 1,796 / 0 | 568 / 0 | 15 / **0** |
| `measure/mybooks` | 42 | 2,422 | 2,074 / 0 | 324 / 0 | 17 / **0** |
| `forge/tests/fixtures` | 13 | 350 | 286 / 0 | 80 / 0 | 5 / **0** |
| MyBooks, public clone at a25b0801 | 221 | 29,984 | 27,902 / 1 | 9,239 / 1 | 155 / **0** |
| extra: `factory/` whole | 215 | 45,790 | 41,763 / 0 | 13,376 / 0 | 351 / **0** |
| extra: `forge/specs` | 1,340 | 137,916 | 107,115 / 0 | 5,754 / 0 | 477 / **0** |

The one line of widths 0 and 1: `.env.example:43`, class `key=value` (an ordinary line: a key and its value, under a secret key left empty). That file holds a real credential; no line of it was printed, stored or used. Width 6 on the model view of the files the model view changes: 0 more in every set. The extra set `measure/` whole did not finish inside the first run's 10 minutes and is not counted.

## Controls (synthetic, tokens built from pieces)

`TestMeasureControls`, value hidden or shown per width; `-1` is today.

| case | today | width 0 | width 1 | width 6 |
|---|---|---|---|---|
| `password:` / token | shown | hid | hid | hid |
| `password =` / token, CR LF | shown | hid | hid | hid |
| `Bearer` / token | shown | hid | hid | hid |
| `Bearer` / blank line / token | shown | hid | hid | hid |
| `Authorization:` / `Basic` token | shown | hid | hid | hid |
| `Authorization:` / token | shown | hid | hid | hid |
| `Authorization: Bearer` / token | shown | hid | hid | hid |
| indented YAML value; list item value | shown | hid | hid | hid |
| `Cookie:` / `name=`token | shown | hid | hid | **shown** (named limit) |
| `Authorization:` / `Basic` and a 12-letter value with no digit | shown | hid | hid | **shown** (named limit) |
| nested ordinary keys under `password:`; `Set-Cookie:` then a sentence | shown | **hid** | shown | shown |
| one nested key alone, one ordinary word, a URL, `KEY=` then `PORT=<number>`, an identifier, `Bearer Token` | shown | **hid** | **hid** | shown |
| a sentence, a placeholder `<token>`, the word `<secret>`, a header word at the very end, a 0-byte text | as today | as today | as today | as today |
| an environment reference, a code call, a short path on the next line | shown | **hid** | **hid** | shown |

Cost, one text of 1 MiB: 77,620 lines where every second line is a value after a line ending in a colon (the worst case): 443 ms today, 838 ms with width 6; ordinary prose: 502 ms and 611 ms.

## Command

From a scratch copy of `factory/` outside the repository, with the patch applied and the test file copied to `tools/secret_rows/measure_doors_test.go`:

```
MASK_CORPUS="factory/data=<repo>/factory/data;measure/mybooks=<repo>/measure/mybooks;forge/tests/fixtures=<repo>/forge/tests/fixtures;MyBooks=<clone>" GOTOOLCHAIN=go1.26.12 go test ./tools/secret_rows -run TestMeasureDoors -v -timeout 30m
MASK_CONTROLS=1 GOTOOLCHAIN=go1.26.12 go test ./tools/secret_rows -run TestMeasureControls -v
GOTOOLCHAIN=go1.26.12 go test ./tools/local ./tools/knowledge ./tools/secret_rows ./tools/free ./tools/dashboard ./tools/journal ./tools/collect ./cmd/...
```

The clone: `git clone --depth 1 https://github.com/e-semenyuk/mybooks <clone>`, outside the repository tree; nothing of it is committed. The third command printed eight `ok` lines on the prototype.

## What the measurement does not show

- One run on four sets of one kind of project (a TypeScript test project and this repository). Another project's documents can hold a shape these do not.
- The text sets hold no true split secret, so they bound only the harm (ordinary lines masked), not the catch. The catch rests on the controls and on the test rows the build adds.
