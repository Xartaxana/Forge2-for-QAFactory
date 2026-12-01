# Index of transcript.jsonl (1219 bytes)

Every line of the file ends in one LF byte (0x0A) except where this index says otherwise; there is no CR byte in the file. Offsets count from 0.

| line | record | starts at | length without LF | LF at |
|---|---|---|---|---|
| 1 | assistant, id msg_01A, model claude-opus-5-5 | 0 | 295 | 295 |
| 2 | assistant, id msg_01A, model claude-opus-5-5 | 296 | 333 | 629 |
| 3 | assistant, id msg_01S, model <synthetic> | 630 | 286 | 916 |
| 4 | the two characters {} | 917 | 2 | 919 |
| 5 | assistant, id msg_01B, model claude-opus-5-5 | 920 | 298 | 1218 |

The three hook calls, each reading the first N bytes of the file as they stood at that moment (bytes 0 to N-1):

| call | N | the file at that moment |
|---|---|---|
| 1 | 629 | ends after the closing brace of line 2; the LF at 629 is not yet written |
| 2 | 920 | ends after the LF at 919, the file holds lines 1 to 4 |
| 3 | 1219 | the whole file, ends after the LF at 1218 |

Last bytes of each call, in hex: call 1 `7d 7d 7d` (three closing braces); call 2 `7b 7d 0a` (the characters {} and LF); call 3 `7d 7d 7d 0a`.

The four usage fields of each record, in the order the file writes them (input, cache creation, cache read, output):

| line | usage |
|---|---|
| 1 | 8, 1, 1, 2 |
| 2 | 12, 2, 1, 3 |
| 3 | 5, 0, 0, 7 |
| 4 | none |
| 5 | 4, 1, 2, 5 |
