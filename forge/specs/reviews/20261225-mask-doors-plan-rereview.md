# Plan re-review: mask doors (t-11102GFU)

Verdict: blocker (G1 to G4 block; each has a short ready text below). failure_class: spec. Subject: `forge/specs/20261225-mask-doors-brief.md` at 8c841d78.
T, H = the brief's samples. "Today" = level -1 of the prototype, "the brief" = level 9, "narrowed" = my scratch variant (level 11: the G1 and G2 texts).

## Findings of the first verdict

- F1: not fixed -- closed inside one call of `RedactText`, open at `view`, which calls it twice (G1).
- F2: not fixed -- every line the first review listed is shown; two forms of the same class are still masked and are in no named cost (G2).
- F3: fixed -- A1 item 6 and section 0; re-run: 481 ms today, 801 ms with the reading.
- F4: fixed -- A1 "Also in this node" names `project` and `adapter`; no further raw caller (`s.Redact` searched over `factory/`, tests aside: 10 hits, all read).
- F5: not fixed -- the field `replies` is right for a composed brief; a cut step's brief is not composed (G4).
- F6: not fixed -- both cases of the first review are closed; the option rule now claims words said after the option (G3).
- F7: fixed -- B2 item 5: one redaction, then the cut.
- F8: fixed -- the forms are named in A3; more of the class in G5.
- F9: fixed -- I4 and I5.
- F10: fixed -- the volume sentences and cut orders are there; numbers in N7.

## Verdict lines

- N1 A1 items 1, 5, 6: blocker -- one call is sound: the union shows no byte today hides, no line end is lost, the fallback is right. Two calls in a row are not (G1).
- N2 A1 item 3: fit_with_fixes -- the key rule is right. A bare `Bearer` as last field, then an ordinary token of 20 or more, is masked; named only in part (G2).
- N3 A1 item 4: blocker -- ordinary lines outside the named cost (G2); leaks outside the named limits (G5).
- N4 A3: fit_with_fixes -- all 31 inputs I ran give the stated result, on the brief's reading and on G2's narrowing alike; cost and limits are incomplete (G2, G5).
- N5 B2 against the code: blocker -- G3 and G4. Every other road gets its count: `answerTurn`, `withList` (page, return, hand-out), `final`. `old(rs)` is safe: `startRow` is the only writer of a row with a `brief`. The cut is leak-free: the two parts together are R, and `replyProblem` refuses a reply that holds a head line.
- N6 B3: fit_with_fixes -- rows missing for G3 and G4; one row is true only for a time (G6). Changed tests: `ask_test.go` 446 and 485 (`askedText` with no rows). No test pins a `stage_start` row whole.
- N7 estimates: fit_with_fixes -- A is nearer 120 than 110 (G7).

## Findings

**G1 (blocks; A1 "`view`: no logic change", I1, I3). The doors still show a secret that today hides.**
- Input: `password:` LF `DB1PASSWORD=` LF U+200E `"`T`"`. `view` today: `password:` LF `DB1<secret>`. The brief: `password:` LF `<secret>` LF `"`T`"`, T in clear. U+200B gives the same, and so does `MY2_API_KEY` LF U+200E `= "`T`"`. `Redacted` shows T too, so I3's floor breaks.
- Trace: `view` runs `RedactText` on the raw text. The table cannot match across U+200E there, so `was` is empty, and the pair reading masks the key name. Once `ModelView` drops U+200E, the second run finds no key name before T. I1 holds per call; `view` is two or three calls.
- The brief's probe asks `RedactText` only, so it cannot see this. Mine, through the doors, found one text of 60,000 at `view` and one at `Redacted`. With G2 alone the third input still leaks.
- Fix, run in scratch: every table pass first, the pair reading last. Text for A1, in place of `view` in the "no logic change" line:
  > `view`: when `ModelView(text) == text` and `s.RedactJoined(text) == text`, the result is `s.RedactText(text)`. Else the table passes of today run with the nil-safe `s.Redact` (raw text, then the model view when it differs), then `RedactJoined`, and `RedactText` runs last on the result. The pair reading never runs before a table pass: a value line it masks may be the key name that a later pass needs.
- A4: ask I1 of `view` and `Redacted` as well; add U+200E, U+200B, U+0085, `DB1PASSWORD=` and `MY2_API_KEY` to the alphabet. The doors get a row with the first input.
- With it: 0 of 60,000 texts show a sample more often than today, at `RedactText`, `view`, `Redacted` and `OneLine`; 1 MB of prose through `view` takes 525 ms against 513 ms today; all existing tests of `factory/tools` and `factory/cmd` are green.

**G2 (blocks; A1 item 4, I2, the named cost). Ordinary lines are masked and not named.** Each passes `Check` today and is refused by the brief's reading, so `free start` would turn the request away.

| text | masked by | narrowed |
|---|---|---|
| `DB1PASSWORD=` LF `DB2PASSWORD=` LF `DB3PASSWORD=` (an empty env template) | "padding": 12 characters, one `=` | shown |
| `DB_PASSWORD=` LF `AUTH0DOMAIN=` | the same | shown |
| `Authorization:` LF `See docs/security/authentication.md` | (iii): any word counts as a scheme word | shown |
| `Authorization:` LF `OAuth2 client-credentials-flow`; `- Requires role-based-access-control` | (iii) | shown |
| `type: Bearer` LF `docs/security/authentication.md`; `- Bearer` LF `- client-credentials-flow` | (iii) | shown |
| `Authorization:` LF `Requires admin-level2` | (i) | masked |
| `Authorization:` LF `see process.env.API_AUTHORIZATION_HEADER` | (iii) | masked |

- The first two contradict item 4's own words (a trailing `=` "is a name with its sign").
- Fix, run in scratch. In the padding clause, after "the rest only `A-Z a-z 0-9 + /`", add: `and holding both an upper-case and a lower-case letter`. In (iii), after "20 or more", add: `, with a letter and a digit or with both an upper-case and a lower-case letter`.
- It only narrows the shape, so section 0's zeros stand. No masked row of A3 is lost.
- Then name what stays, in A3 and in fork F2 of the decisions file: `two fields after a header word, the second of shape (i) or (iii)` (the last two rows above); `a key name of mixed case with a digit whose length with its "=" is a multiple of 4 (dbPassword12=)`. Name as a limit: `after a scheme word, a value with no digit and letters of one case`.

**G3 (blocks; B2 item 3, second bullet; ruling item 7). Words said after the option are called used.**
- Input: a permission question, `option: allow`, the answer turn, then the plain words "only for this folder". `optionOffered` sends the person down exactly this road ("pass their new words with --file"). `partition` no longer hands them: the question is `consumed`. B2 gives `k = t`, so status prints `reply used` over words no stage had. `keep` and then words on a changes question does the same.
- Fix, text for the bullet:
  > an option that code acted on, `(q.Glob != "" || q.Changes != nil)` with a reply that `isOption`: the larger of the place of the last such reply in `q.Replies` (1 for the first) and `min(handed(rs, q.N), t)`, carried or not;
- Traced: allow alone, 1 of 1, used; allow, turn, words, 1 of 2, the words `not taken in`; words then allow, 2 of 2, used; allow and words before the turn, 2 of 2 after it.
- B3 row: `allow, the answer turn, then words` -> `option used, the words not taken in`.

**G4 (blocks; B1, B2 item 1). A cut step's brief is the old file, not a new one.**
- `next.go::handCut` hands the text of `row["brief"]` again and calls neither `brief` nor `withList`. B1's three places miss it.
- Input: the last stage is handed with reply 1 in its brief; the person adds reply 2 to an earlier stage's question; `next` finds no record file and cuts. By "a brief of the last stage holds every question's" the row says 2, while the brief holds 1. Status then prints `reply used` of a reply nobody was handed: the untruth this node removes.
- Fix, text to add to B2 item 1:
  > A cut step (`handCut`) hands an old brief again: its row copies `replies` of the `stage_start` row whose brief it is, and has no field when that row has none. Every other count is taken from the questions as they were read to compose that brief, not read again when the row is written.
- B3 row: `the last stage cut after a reply 2` -> `reply 2 not taken in`.

**G5 (fix before code, not blocking; A3 named limits). Still shown and not named.** All run.
- A url-safe base64 value with padding (`-` or `_` inside, `=` at the end), quoted or bare: the usual form of a generated `SECRET_KEY`. It matters most.
- `password:` LF T: the limit names a lone value with no digit only after `Authorization:`.
- `Authorization:` LF `Basic ` and 12 letters (the README names it, the brief does not); a value under 8 characters; a quoted one under 16 with no digit.
- `password:` LF H`,` with a bare comma.
- Any mark but `- ` before the value: `> `, `+ ` (a diff), `* `, `1. `, `| `. The brief names `# ` only.

Text: `a value outside item 4's lengths or characters (url-safe base64 with padding; under 8; no digit and unquoted, or quoted under 16; a bare closing comma); any mark but "- " before the value`.

**G6 (fix before code, not blocking; B3).** "A carried question with words: as today, byte for byte" holds only until a last-stage brief holds the reply; after it, item 3 rightly says used. Write: `a carried question with words, no brief of the last stage after them`.

**G7 (fix before code, not blocking; estimates).** The prototype's own file has 131 nonblank non-comment lines, 41 of them moved helpers; with switches off and the call sites added, about 115 to 120, and G1 adds about 5. B: 45 stands, G3 and G4 add about 4. Sum about 170 against the ruling's 150 and the audit line of 300: correct A6, B4 and D15. Tests, both branches adding none yet: A about 90 lines (26 row inputs, 9 doors, 35 of probe, 12 of set-up) against 120; B about 45 against 49. Both fit; B is tight and its cut order is right.

## Seam and class notes

- class completeness: walked for G1 every caller of two redactions (`view`, `Redacted`, `OneLine`, `RedactJoined`, `Check`: `Check` judges each form alone, so it is safe); for G2 empty env names, scheme pairs, paths, references, list items, prose ending in a colon; for G3 option before, after and without words, both kinds; for G4 hand-out, page, return, answer turn, cut, retry.
- one road: fit -- no language, project or runner name; one function for every door.
- a factory node: fit_with_fixes -- `project differs`, `any harness` and `otherwise` stand; `free agent: no worse` waits on G2 (a refused start).
- otherwise: fit_with_fixes -- tried: a redactor that changes more than its mask (today's output), a value line that is a name (G1, G2), words after an option (G3), a cut brief (G4), a record without the field (today's print), a swallowed head (whole text).
- DUPLICATION AND CONSISTENCY (Q6): fit -- helpers move, one line-end set, one mask word; `consumed` and `handed` ask different things (which question, how many replies).
- CODE QUALITY (Q7): fit -- none found in the plan; keep line walk, shape and union as three functions (the prototype nests five deep).
- moving judgment into code (Q11): fit. seams (Q3): fit -- A and B stay disjoint; G1 is inside A's file.
- VARIETY (Q10), AR-15: blocker through G2 -- an ordinary line stops `free start`. No second table.
- fork decisions: D1 and D2 are contradicted as written by G1 and G2; D12 by G3. Forks F1 and F2 are fairly put once G2 and G5 are added.
- readers: fit -- `replies` has no reader outside `free`. Residuals outside this round: none.
- replacement texts: G1, G2 re-read and run (T, H, D, the A3 inputs, the three G1 inputs, prose); G3, G4, G5, G6 re-read, G3 and G4 traced by hand, not run as code; not re-read: none.
- probe: none -- plan gate.

## Spot-checks

- Section 0, "0 bytes shown that today's reading hides": reproduced at `RedactText` (80,000 texts); refuted at the doors (G1).
- "`old(rs)`": `"brief"` searched over `free`, `dashboard` and `journal`, tests aside: 5 hits; the only written row is in `startRow`.
- My wider probe also lost a line end at `Redacted` in 9 of 40,000 texts (23 of 60,000 with G1's text): a wider mask, no byte shown. A4 should ask for line ends of `RedactText` only, as it does.

## Trail

- Read: brief, first review, decisions, README, diff and probe whole; `store.go` 34 to 150; `knowledge.go` 760 to 1090; `secret_rows.go` and the table whole; `ask.go` 80 to 167 and 394 to 712; `next.go` 60 to 318; `run.go` 255 to 440; `brief.go` 96 to 156 and 225 to 330; `feed.go` 120 to 148; `state.go` 560 to 625; `collect.go::words`; `project.go`; `ask_test.go` in part; `forge/TESTING.md` item 5.
- Not done: the corpus measurement was not re-run; section B was not run as code; `factory/RULES.md` and the frame spec were not re-read.
- `git diff cfbb7be7..HEAD --stat -- forge/specs/20261225-mask-doors-brief.md`: `1 file changed, 91 insertions(+), 71 deletions(-)`
- Run in `/tmp/claude-0/s/875345977703/scratchpad/t-11102GFU-1/factory`, go1.26.12, tests `tools/knowledge/zz_two_test.go`, `tools/secret_rows/zz_rows_test.go`:
  - `extra map[RedactedCheck:1 checkfail:1994]` (the brief's probe: no I1, I4, I5, lines)
  - `bad map[OneLine:1 Redacted:1 Redacted lines:10 view:1]` (level 9 through the doors)
  - `9 ... view "password:\n<secret>\n\"T\""`; level -1: `view "password:\nDB1<secret>"`
  - `9 pass=false "DB1PASSWORD=\n<secret>\n<secret>"`; level -1: `pass=true`
  - `bad 11 map[Redacted lines:23]` (narrowed: no sample shown)
  - `ok factory/tools/free 17.300s`, `ok factory/cmd/factory 0.591s`; 16 packages `ok` with the narrowed variant
- The repository tree was not touched but for this file.
