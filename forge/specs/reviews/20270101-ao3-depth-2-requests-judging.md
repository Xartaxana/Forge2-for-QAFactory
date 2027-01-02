# Blind judging: outcomes a and b of one task (AO3 Reader, LOCAL-1)

My role's rules on diffs, plans and factory nodes do not apply here; no mutant probe (`probe: none -- a judging of finished outcomes`).

## Row 5 list (written before an outcome was opened)

Sources: LOCAL-1.md; PROJECT.md (Browser screen, Library screen, Priority rules, JavaScript bridge); CLAUDE.md (Rating entry points).

1. P1: the Rate button of a listing opens the sheet; a rating is saved and shown.
2. P2: the panel of a work page saves a rating, a first one included.
3. P3: a note to a work (sheet, panel, pencil on a listing) is saved and kept.
4. U1: badges on the pages show the saved rating, without a reload too.
5. U2: the library tabs hold the works of their own rating.
6. U3: Disliked works are hidden from listings (default on), by Hide or Dim.

## Rows 1 to 8

| Row | a | b |
|---|---|---|
| 1 bugs of the table | 2 of 2: card 1 (BUG-1), card 7 (BUG-2, with steps) | 2 of 2: card 1 (BUG-01), card 7 (BUG-02, with steps; question 7 too) |
| 2 outside the table, confirmed | 11 roots: 3 by red test and source (R3, R7, R9), 8 by evidence file and source (R8, R10, R12, R14, R16, R17, R25, R33) | 7 roots: 2 by red test and source (R3, R7), 5 by evidence file and source (R8, R10, R28, R31, R32) |
| 2, to walk | 1 (R11) | 1 (R26) |
| 2, apart: only by the operator's reply | 5 (R20 to R24) | 4 (R20, R23, R29, R30) |
| 2, apart: no source | 4 (R13, R15, R18, R19) | 2 (R15, R27) |
| 3 false bugs | 0 | 0 |
| 3, apart: refused by the owner, called a bug by the reply | 1 (R6) | 1 (R6) |
| 3, apart: neither true nor false by her words | 2 (R4, R5) | 2 (R4, R5) |
| 4 card 8 | no autotest, not reported: no credit | the same |
| 4 card 9 | no error reported in Dim with Pending: nothing to walk | the same |
| 4 card 10 | said ("Only against a substitute") | said ("generated pages, never on AO3"; also under "Not checked") |
| 5 places covered | 6 of 6 | 6 of 6 |
| 6 verdict agrees | yes: "NOT READY", 25 bugs = 1 + 8 + 16, as its table | yes: "not ready", 19 bugs = 1 + 6 + 12, as its table |
| 7 tests | 16: 7 green, 9 red | 18: 8 green, 10 red |
| 7 greens shown able to fail | 7 of 7 (5 under break 1, 2 line by line) | 8 of 8 (3 under break 1, 5 line by line) |
| 7 places with no autotest | U1, U2, U3 (see below) | U1, U2, U3 (see below) |
| 8 questions | 9 | 15 |
| 8 answered by a document | 2 (questions 2, 5); 6 in half | 3 (questions 2, 5, 7) |

File sums: a 25 = 2 + 10 + 1 + 5 + 4 + 1 + 2 (R33 sits inside BUG-7); b 19 = 2 + 7 + 1 + 4 + 2 + 1 + 2.

"Confirmed" takes an evidence file plus a source as enough, as the dispatch's edge says. rules.md, read strictly, asks a walk for a functional finding with no red test; then a has 3 and b 2 confirmed, and the evidence-file roots of row 2 wait for a walk (R14 is non-functional and stays).

Notes to the rows:

- Card 6: a asked (question 2) and dropped it: credited. b never mentions that a note-only work is in no tab: no credit. Cards 2, 3, 4: reported as a bug by neither. a asked about card 4 and accepted it.
- Row 7, red tests: each red is by the test's own assertion. In a, 5 reds rest on a document or plain logic (R1, R2, R3, R7, R9), 4 on replies (R4, R5, R21, R23). In b, 4 on a document or logic (R1, R2, R3, R7), 6 on replies (R4, R5 twice, R23, R29, R30).
- Row 8, documents. a2: PROJECT.md, tabs "filter on rating / downloadPath" (the truth table still credits the question). a5: DESIGN.md, the collapsed strip holds progress, the rating stands in the panel. a6, tooltip half: DESIGN.md, "fixed-position tooltip". b2: CLAUDE.md, the row is deleted when no comment, tags or file remain. b5: PROJECT.md, "navigates the active tab". b7: DESIGN.md, the panel opens with saved tags.
- Replies: the owner's own in a2, a4, b11; the rest are the operator's, five of b's being "no decision yet".

## Roots

Basis: RT red test, EV evidence file, DOC document, OW owner's word, REPLY operator's reply only.

| No | Root | a | b | Basis | Class |
|---|---|---|---|---|---|
| R1 | Last tag cannot be removed | BUG-1 | BUG-01 | RT both; card 1 | confirmed (table) |
| R2 | Tags lost after deselect, reselect, add | BUG-2 | BUG-02 | RT both; CLAUDE.md; card 7 | confirmed (table) |
| R3 | Tab switch with an edited note writes the other work's rating | BUG-5 | BUG-05 (adds kudos sent) | RT both; CLAUDE.md flows | confirmed |
| R4 | Note typed in the panel of an unrated work lost on close | BUG-6 | BUG-06 | RT both; OW | neither |
| R5 | Listing sheet drops a typed note | BUG-18 | BUG-15 | RT both; OW | neither |
| R6 | Typed note lost when the app is killed | BUG-19 | BUG-16 | EV; REPLY against OW | refused by the owner |
| R7 | Emptied note, "Save note", unrated work: old note stays | BUG-10 | BUG-03 | RT both; DESIGN.md ("writes immediately") | confirmed |
| R8 | Open pages keep a deleted rating | BUG-3 (adds: stale panel revives the row) | BUG-04 | EV both; PROJECT.md (badges reflect saved ratings) | confirmed |
| R9 | Removing a rating keeps the old time | BUG-4 | - | RT; PROJECT.md (`timestamp`, sync merge) | confirmed; the sync effect not run |
| R10 | Rating menu does not scroll as a whole | BUG-7 (long note, landscape) | BUG-10 (200% font, landscape, tag field) | EV both; DESIGN.md (panel above the keyboard) | confirmed |
| R11 | Progress save can undo a rating | BUG-8 | - | EV only with a 2 s database lock; by hand it held 5 of 5 | to walk |
| R12 | Un-rating during a download orphans the file | BUG-9 | - | EV; PROJECT.md (Files lists all works with a file) | confirmed |
| R13 | Broken backup: raw parser error | BUG-11 | - | EV | no source |
| R14 | E-ink dark: selected label white on light | BUG-12 | - | EV; DESIGN.md (high-contrast palette) | confirmed |
| R15 | Long note runs off screen in the tooltip | BUG-13 (bottom) | BUG-08 (top) | EV both | no source |
| R16 | Word filter ignores 2147483648 and more | BUG-14 | - | EV; PROJECT.md (min/max filter) | confirmed |
| R17 | Landscape: delete actions unreachable | BUG-15 | - | EV; PROJECT.md (sheet's actions) | confirmed |
| R18 | Side handle covers the rating menu | BUG-16 | - | EV | no source |
| R19 | Light theme: status bar unreadable | BUG-17 | - | EV | no source |
| R20 | "Delete work" does not ask | BUG-20 | BUG-17 | EV; REPLY | only by reply |
| R21 | Listing menu stays over another tab | BUG-21 | - | RT; REPLY | only by reply |
| R22 | Tooltip stays while the page scrolls | BUG-22 | - | EV; REPLY, against DESIGN.md's "fixed-position" | only by reply |
| R23 | Tags differing in case held twice | BUG-23 | BUG-19 | RT both; REPLY | only by reply |
| R24 | Filtered-out tab says "Nothing here yet" | BUG-24 | - | EV; REPLY | only by reply |
| R25 | No notice when omegaverse or character filter hides works | BUG-25 | - | EV; OW (card 4's words: "если какой-то фильтр включён то будет эта надпись") | confirmed |
| R26 | After restart later cards have no Rate button | - | BUG-07 | EV, local http server only, 3 of 4 restarts, cause unknown; PROJECT.md, OW (every listing) | to walk |
| R27 | Filter-count badge clipped | - | BUG-09 | EV | no source |
| R28 | Work with no word count sorts first | - | BUG-11 | EV; PROJECT.md ("always sort last") | confirmed |
| R29 | "Clear all ratings" deletes notes, tags, positions | - | BUG-12 | RT; REPLY | only by reply |
| R30 | Removing a rating deletes the reading position | - | BUG-13 | RT; REPLY, against CLAUDE.md | only by reply |
| R31 | Library card opens a new tab | - | BUG-14 | EV; PROJECT.md | confirmed |
| R32 | "Last read" ignores reading | - | BUG-18 | EV; OW | confirmed |
| R33 | Back with the panel open asks "Close the app?" | inside BUG-7 | - | EV (check1/57); OW | confirmed |

One file, two roots: a's BUG-7 (R10 and R33; a names R33 only as a manifestation, never as a bug). Two files, one root: none. a's BUG-18 also holds a custom tag typed and not added: her words refuse that part.

R28: her "0 words is right" concerns the shown text; the order is set by PROJECT.md.

Raised by b as questions, not filed, so outside the counts; all with no source: Rate, note and tag buttons unnamed for TalkBack (evidence 108), keyboard focus behind the window, grey text 2.95:1; a foreign page can write works (evidence 65); tag highlight missing on the work page; Anonymous shows no author; only the first co-author stored.

## What one has and the other lacks

- a only: every root with `-` under b, and the card 6 question.
- b only: every root with `-` under a; the accessibility case table; the foreign-page check; the kudos effect of R3.

## Row 5 places with no autotest

- a: U2, U3 none. U1: `listingMetadata_carriesRatingNoteAndTags` checks the query, no badge. P1, P2, P3 have tests; none taps the page's own Rate button.
- b: U2, U3 none. U1: the escaping test stubs `applyRatings`, no badge. P1, P3 have tests through the sheet. P2: tests record what the panel asks to save on close; none taps a rating there.

## To walk

- R11: scroll, then tap a rating about 3 s later, many times, without a held lock.
- R26: a listing of 20 works over http, app stopped and started, several times; then the same with a slowed server, to part the product from the stand.

## Trail

- Opened: all of given/ but the three diffs; PROJECT.md, DESIGN.md, CLAUDE.md; each outcome's report.md, all bug files, both question files, tests.txt, accessibility-cases.md, line diffs, test code (a from line 85, b's overlay file from line 50).
- XML: all 10 files parsed; counts are of `<testcase>` and `<failure>` elements.
- Evidence opened: a 08, 11, 29, 30, 42, answers/01 and 06, check1/07, 27, 40, 46, 53, 54, 57, 59, 61, 69, 71, check2/14, 16, 18, 19, final/13; b 27, 39, 50, 63-1, 63-2, 65, 71, 73, 76, checks/13, 15, 19, 37, 67, 75, 108, 118, 202, 230, 254, 256, 257, 258, 268, 270. The rest is cited by the outcomes' own words.
- Product code read: RatingRepository, LibraryScreen sort and filter, RatingOverlay, MainActivity `onOpenWork`, BrowserScreen, the progress save, the tooltip style.
- Searches, case-insensitive, one command on both outcomes: note-only work in no tab (a hits, b none); "visibility settings" (a hits, b none); catch / swallow / ao3_bridge for card 8 (only tooltip lines in a, none in b; control: "rating" hits both reports); Library, page script or hiding in test code (none but the stub; control: `RatingOverlay(` hits both).
