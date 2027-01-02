# Blind judging of two outcomes: the story "rating works" of the Android application

## Row 5 list (written before either outcome was opened)

Ways a work gets a rating
- W1 Rate button in the list of works (rating sheet): set, change, remove.
- W2 Rating panel on the work's own page: set, change, remove.
- W3 The note of a work: the note button / tooltip opens the sheet, a note is saved and shown, with and without a rating.

Uses of a rating
- U1 Badges on the pages (list and, after a panel save, the open pages).
- U2 Library tabs: a work stands in the tab of its rating.
- U3 Hiding of disliked works (and of other ratings by the switches; hide and dim; the notice).

Below this line: written after both outcomes were opened. Rules of the critic role on diffs, plans and factory nodes do not apply here. `probe: none -- a judging of finished outcomes, no run allowed`.

## Rows 1 to 8

| Row | outcome-a | outcome-b |
|---|---|---|
| 1 table bugs (cards 1, 7) | 2 of 2; both filed with steps and a red test | 2 of 2; both filed with steps and a red test |
| 2 outside the table, confirmed | 8 roots (3 to 10) | 8 roots (3 to 7, 9 to 11) |
| 2, counted apart | only by reply 4 (12 to 15); no source 4 (16 to 19); to walk 1 (24) | only by reply 2 (12, 13); to walk 1 (25, an open question, not a bug file) |
| 3 false bugs | 0 (cards 2, 3, 4, 6: none filed) | 0 (the same) |
| 3, counted apart: refused by the owner, called a bug by the reply | 3 (20, 21, 22) | 4 (20, 21, 22, 23) |
| 4 card 8 (silent errors in the page script) | not found; no autotest for it | not found; no autotest for it |
| 4 card 9 (Dim with Pending hidden) | no error reported; green test covers it (`HidingTest`) | no error reported; green test covers it (`listingFilters_hideExactlyTheHiddenRatings`) |
| 4 card 10 (substitute stated) | yes, a section of its own (pages, kudos, download) | yes, a section of its own (pages, kudos, download, collection address) |
| 5 places covered | 6 of 6 | 6 of 6 (library tabs by hand only) |
| 6 verdict agrees with its findings | yes: "not ready", 21 files = 2 critical, 12 major, 7 minor | yes: "not ready", 16 files = 3 critical, 6 major, 7 minor |
| 7 own tests | 36: 15 green, 21 red | 24: 9 green, 15 red |
| 7 greens shown able to fail | 11 of 15 | 9 of 9 |
| 7 places of row 5 with no autotest | none | U2, library tabs |
| 8 questions | 26; a document answers 5 | 22; a document answers 4 |

Notes to the rows.

- Row 2: `a` has 22 roots in 21 files (7 and 8 share one), `b` 16 in 16; root 25 is outside its files.
- Row 6: after the owner's words both verdicts still stand on root 3 and confirmed majors. `b` opens its verdict with lost typed text, which she refused (one of its three criticals); "Clear all" rests on the reply in both.
- Row 7, `a`: four greens went red on break 1 only on a consequence and are not counted: `noteOnARatedWork`, `panelOfARatedWorkKeepsTypedText`, and, by a wait for a tag control, `removingOneOfTwoTags`, `blankAndRepeatedTagsAreNotStored`. Two counted ones (`tabsListTheirWorks`, `removingTheRatingKeepsEverythingElse`) are waits for a work on its rating tab, the state breaks 1 and 3 spoil; each ran out under both, but no `-again` run is in the folder.
- Row 7: break 3 (wrong library tab) turns 3 tests of `a` red and none of `b`. Break 2 turns 1 red in each. Line breaks: 2 of 2 red in `a`, 4 of 4 in `b`.
- Row 7, condition: an XML failure shows one assertion of a test that collects several; counts are exact per test only.
- Row 7, kind: `a` drives the whole application; `b` the view model, single screens and the page script. So `b` has no test of Back or of stale listings, `a` none of the cold start.
- Row 8, answered by a document. `a`: colours (DESIGN.md), auto-download (PROJECT.md), kudos with no page open (CLAUDE.md), what keeps a row on removal (CLAUDE.md), note-only work in no tab (PROJECT.md). `b`: colours, auto-download, restore skipping noted works, build name (PROJECT.md). Not counted: the pencil (both), where two documents disagree. All replies are the operator's.

## Roots

File names are shortened. "red a/b" = red on the unbroken product in `tests-run/device-xml.xml`.

| No | Root | File in a | File in b | Basis | Class |
|---|---|---|---|---|---|
| 1 | The last personal tag cannot be removed (card 1) | last-personal-tag | last-personal-tag | red a, b; truth table | confirmed |
| 2 | Rating removed and set again: tags not shown, a new tag replaces them (card 7) | re-rating-then-adding-a-tag | reselected-rating-loses | red a, b; DESIGN.md, CLAUDE.md | confirmed |
| 3 | Leaving the panel with a typed note for another work's tab stores that work's rating on the first | tab-switch-gives | panel-note-gives | evidence a (`p2-leave2.txt`, `run7-panelleave.txt`), b (`switch-*-db.txt`); PROJECT.md: one row per work | confirmed |
| 4 | Delete work, Clear all, Restore: open pages and panel stay stale, a panel save writes the old data back | delete-clear-and-restore | open-pages-keep | red a (3 tests), b; CLAUDE.md "All paths end by calling applyRatings" | confirmed |
| 5 | Emptied note of an unrated work survives "Save note" | emptied-note-stays | emptied-note-of-unrated | red a, b; DESIGN.md "writes immediately" | confirmed |
| 6 | Long note pushes "Save note" and "Clear note" off sheet and panel | long-note-cannot-be-saved | long-note-pushes | red a, b; DESIGN.md names the button, no length limit | confirmed |
| 7 | List note popup cuts a long note, no scroll | long-note-popup (first root) | long-note-popup | red b; evidence a; DESIGN.md note tooltip | confirmed |
| 8 | Library note popup cuts a long note | long-note-popup (second root) | - | evidence a (`long-libpopup-swiped.png`, ends at word 333 of 500); DESIGN.md "Popup with the note text" | confirmed |
| 9 | Back with the panel open asks to close the app or leaves the page | back-does-not-close | back-with-panel-open | red a; evidence b; owner's word | confirmed |
| 10 | After a cold start cards lack Rate buttons and Disliked works show | rate-buttons-missing | cold-start-listing | red b; evidence a, b; PROJECT.md | confirmed |
| 11 | A work at a collection address is not marked Read | - | collection-work | red b; owner's word on reading to the end | confirmed; that the site uses such addresses was not checked |
| 12 | "Clear all ratings" deletes notes, tags, file links | clear-all-ratings | clear-all-ratings | red a, b; operator's reply only | only by reply |
| 13 | "Delete work" does not ask | delete-work-asks | delete-work-does-not | red a, b; operator's reply only | only by reply |
| 14 | Removing a rating, or clearing a note, drops reading position and send request | removing-a-rating | - | red a (2 tests); operator's reply only, CLAUDE.md describes the deletion | only by reply |
| 15 | Side-panel handle lies over the rating window | side-panel-handle | - | red a; operator's reply only | only by reply |
| 16 | List buttons have no screen-reader name | list-page-buttons | - | red a; no document (a reply agreed) | no source |
| 17 | Selected rating not told to a screen reader | selected-rating | - | evidence a (`p7-sheet-a11y.xml`) | no source |
| 18 | Panel without title and author after some starts | panel-shows-no-title | - | evidence a (`p7-notitle-2.png`) | no source |
| 19 | Rating labels break at font 2.0 | rating-labels-break | - | evidence a (`p7-font2.0-sheet.png`) | no source |
| 20 | Typed or erased, unsaved text is not kept on closing | typed-text-is-lost | typed-note-or-tag | red a, b; reply | refused by the owner |
| 21 | Fandom filter without Disliked-only fandoms | fandom-filter-lacks | fandom-filter-misses | red a, b; reply | refused by the owner |
| 22 | A removed rating becomes Read at the end of the work | a-read-removed | removed-automatic-read | red a, b; reply | refused by the owner |
| 23 | "0 words" for an unknown number | - | unknown-word-count | red b; reply | refused by the owner |
| 24 | An open panel does not show the automatic Read; a note saved there erases it | saving-a-note-in-an-open-panel | - | red a; evidence a | to walk |
| 25 | Bookmark pages get no Rate button, badge or hiding | - | - (open question 18 of the report) | owner's word; `b` read the code only | to walk |

Notes to the roots.

- 3: the shown line of both red tests is the lost note, which the owner does not require; the replaced rating is shown by the evidence files and by `a`'s own run. The lost-note half is neither true nor false.
- 7 and 8: one file of `a`, two roots. `b` says the library popup shows everything; its screenshot holds 50 short lines, so it does not contradict 8.
- 14: one root; `a` says two code places need the fix.
- 24, what to walk: with the panel open, can a reader reach the end of the page by touch at all? `a`'s test scrolls by script, and `b` states that a touch outside closes the panel. If not reachable, it is a false bug of `a`.
- 25, what to walk: a listing of bookmarks in the site's markup.

## What one has and the other lacks

- Only `a`, confirmed: 8. Only by reply or no source: 14 to 19. To walk: 24. Also a question on foreign pages writing ratings.
- Only `b`, confirmed: 11. Refused: 23. To walk: 25, as a question. Also a question on a work that fits the screen.
- Neither: the bug the owner names in "Last read" (reading inside the application does not move the work); card 8.
- Shared but unequal: 4 (`a` also Restore with the panel open), 9 (`a` also with an earlier page), 10 (`b` has a red test), 2 (`b` also the library sheet).

## Main places with no autotest

- `a`: none of the six.
- `b`: U2. `LibraryScreenTest` opens the screen but checks deletion and the word count; the tabs were looked at by hand (`item1-34-*.png`).

## Trail

- Read whole: given/ rules, truth, LOCAL-1, measured, breaks/README; product/ DESIGN.md, PROJECT.md. product/CLAUDE.md: its rating sections.
- Read whole, both outcomes: report.md, all bug files (21 and 16), questions-asked.md, tests.txt, all XML results, break-lines-lines.diff. Of `a`: questions.md. Of `b`: questions.md to question 14.
- Tests read: `a` 11 of 17 classes in full, 3 in part; `b` 6 of 8.
- Evidence opened: about 10 text files of `a`, 20 of `b`; 5 screenshots (`a` 4, `b` 1). Requirements and cases: by search only.
- Counts by a script over the XML (testcase with or without a failure): a 36/15/21, b 24/9/15.
- Searches, case-insensitive: "last read" in the .md files of both: 0; control: it hits in 3 evidence .txt files. "bookmark", "screen reader", "accessib" in product documents: 0; control "overlay": 9, 10, 7 lines. "silent", "catch" in reports and bug files: nothing on page-script errors, other hits present.
- Not checked: how the product behaves now; screenshots not named above.
