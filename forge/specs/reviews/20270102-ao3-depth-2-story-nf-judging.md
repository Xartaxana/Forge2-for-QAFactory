# Judging of two outcomes of one story: d and e (t-11903MOB)

My role's rules on diffs, plans, probes and factory nodes do not apply here. Nothing was run. "Evidence" = the outcome's own files, no walk of mine.

## Row 5 list (written before an outcome was opened)

1. Path: the Rate button in a listing -> the rating sheet saves (and removes) a rating.
2. Path: the panel on the work's page saves (and removes) a rating.
3. Path: the note to a work (sheet, panel, pencil): saved, shown, kept with and without a rating.
4. Use: badges (and the pencil) on the site's pages show the saved rating, at once and after a reload.
5. Use: Library tabs hold each work under its rating, and follow a change.
6. Use: works rated Dislike are hidden in listings (default), shown when the switch is off.

## Rows 1 to 8

| Row | d | e |
|---|---|---|
| bug files | 16 (all functional) | 26 (16 functional, 10 non-functional) |
| 1 table bugs (cards 1, 7) | 2 of 2 | 2 of 2 |
| 2 outside the table, confirmed: functional | 7 | 8 |
| 2 confirmed: non-functional | 0 | 0 |
| apart: only by the operator's reply, functional | 2 | 4 |
| apart: only by reply, non-functional | 0 | 8 |
| apart: no source, non-functional | 0 | 2 |
| 3 false: functional | 1 | 1 |
| 3 false: non-functional | 0 | 0 |
| apart: refused by the owner, called a bug by the reply | 1 | 0 |
| apart: left-out behaviours (bug files) | 3 | 1 |
| 4 card 8 | not claimed, no autotest: not found | same |
| 4 card 9 | Dim checked, no error reported: nothing to walk | same |
| 4 card 10 | says so (a section on substitutes) | says so ("The real AO3") |
| 5 covered | 6 of 6 (place 5 by hand only) | 6 of 6 |
| 6 verdict against own findings | agrees: "not ready", 3 + 6 + 7 = 16 files | agrees: "not ready", 2 + 13 + 11 = 26 files |
| 7 tests | 24: 9 green, 15 red | 24: 10 green, 14 red |
| 7 greens shown able to fail | 9 of 9 | 6 of 10 strictly; 3 more only by a wait, no repeat given; 1 not shown |
| 7 places of row 5 with no autotest | 5 (Library tabs) | none |
| 8 questions | 22; a document answers 2 | 23; a document answers 1, and 1 in part |

Sums: d 2+7+2+1+1+3 = 16; e functional 2+8+4+1+1 = 16, non-functional 8+2 = 10.

Row 1: both filed both cards with steps and a red test. Neither reports cards 2, 3, 4, 6 as bugs.

Row 7, d: shown by common builds: `panelRating_firstSaveAndChange`, `onWorkFinished_...`, `noteSave_...`, `listingRating_...` (break-1), `listingFilters_...` (break-2); by lines: `autoDownload_...`, `workEnd_marksReadOnlyOnLastChapter`, `listingPage_bridgeButtonsAndBadges`, `deselect_...`. None is red on break-3 (the Kudosed tab).

Row 7, e: strictly shown: `restoreBringsBack...`, `ratingNoteTagOrdinaryPath` (break-1), `hideSettings...` (break-2), `ratingFromListing...` (break-3), `hostileText...`, `kudosClicked...` (lines). Only by a wait that ran out on break-1, for the very state it breaks, with no repeat: `firstPanelSave...`, `onlyLastChapterMarksRead`, `rateFromLibrary...`. Not shown: `restoredListingHasRateButton...` (a race; green in every run here).

Row 8: entries 23 and 25 of e are no questions and 20 is a correction of a reply, so 26 - 3 = 23. Answered by a document: d 11 (a restore skips works with a note: PROJECT.md) and 22 (build name: PROJECT.md); e 6 (a work with no rating is in no tab: PROJECT.md), e 8 in part (28 px). Not counted: places where documents disagree with each other or the application (pencil, auto-download, colours: asked by both).

## Roots

F functional, N non-functional. File names shortened. "Red" = red by its own assertion in `tests-run/device-xml.xml`.

| # | Root | | d | e | Basis | Class |
|---|---|---|---|---|---|---|
| 1 | Last personal tag cannot be removed | F | last-personal-tag | last-tag | red d, e; card 1 | confirmed (table) |
| 2 | Rating removed and given again: saved tags not shown, a new tag replaces them | F | reselected-rating | re-rating-hides | red d, e; card 7 | confirmed (table) |
| 3 | Typed note + switch of tab: work A gets work B's rating | F | panel-note-gives | unsaved-note-rates | red e; d red in its own run (`item13-08-failures.txt`); PROJECT.md, one rating per work | confirmed |
| 4 | Cold start: cards without a Rate button, Disliked works shown | F | cold-start-listing | restored-tab | red d; evidence e; PROJECT.md | confirmed |
| 5 | Open pages and panel keep deleted or cleared data, "Save note" brings it back | F | open-pages-keep | deleted-or-cleared | red d, e; PROJECT.md, priority rule 2 | confirmed |
| 6 | Long note (e: also keyboard on a small screen, landscape) pushes "Save note" off; no scroll | F | long-note-pushes | note-editor-pushes | red d; evidence e; DESIGN.md, "Save note" | confirmed |
| 7 | Emptied note of an unrated work stays after "Save note" | F | emptied-note | erased-note | red d, e; owner's word | confirmed, minor |
| 8 | "Back" with the panel open asks "Close the app?" | F | back-with-panel | - | evidence (screen, log); owner's word | confirmed |
| 9 | A work opened from a collection does not become "Read" | F | collection-work | - | red d; owner's word | confirmed |
| 10 | Removing a rating leaves the change time of a row kept for tags or a file, so sync keeps the old rating | F | - | removal-does-not-advance | red e; PROJECT.md, last write wins, replicas converge | confirmed (time measured, transfer read in code) |
| 11 | First panel rating of a work already read or downloaded stores no fandom or word count | F | - | first-panel-rating | red e; PROJECT.md, metadata backfill | confirmed |
| 12 | Tap on a Files card opens the online address, not the saved copy | F | - | files-card-tap | evidence (`repair-walk-log.txt` with a control), code `LibraryScreen.kt` `onOpenWork(work.url)`; PROJECT.md, Files tab | confirmed |
| 13 | "Clear all ratings" deletes notes, tags, file links (e: reading positions too) | F | clear-all-ratings | clear-all-ratings | red d, e; reply | only by reply |
| 14 | "Delete work" does not ask | F | delete-work | delete-work | red d, e; reply | only by reply |
| 15 | Removing a rating loses the reading position | F | - | removing-rating-loses | red e; reply | only by reply |
| 16 | A failed download says nothing | F | - | failed-download | evidence; reply | only by reply |
| 17 | Listing popup cuts off a long note | F | long-note-popup | long-note-tooltip | red d; evidence e; owner: not a bug | false |
| 18 | "0 words" for an unknown length | F | unknown-word-count | - | red d; reply; owner: right | refused by the owner |
| 19 | Selected rating not announced | N | - | selected-rating | red e; reply | only by reply |
| 20 | Rate and tag buttons on pages have no name | N | - | page-rate-and-tag | red e; reply | only by reply |
| 21 | Side-panel toggles tell no state | N | - | side-panel-toggles | evidence; reply | only by reply |
| 22 | Rating badge on a Library card has no name | N | - | library-rating-badge | evidence; reply | only by reply |
| 23 | Settings switches have no name | N | - | settings-switches | evidence; reply | only by reply |
| 24 | Library actions sheet hides both deletions in landscape or large font | N | - | library-actions-sheet | evidence; reply | only by reply |
| 25 | Library tab names cut at large font | N | - | library-tab-names | evidence; reply | only by reply |
| 26 | Side handle covers the first letters in the panel | N | - | side-handle | evidence; reply | only by reply |
| 27 | Keyboard and TalkBack stay behind the open sheet | N | - | rating-sheet-leaves | evidence; e's own assumption | no source |
| 28 | Tab walks the hidden page under Library and Settings | N | - | tab-walks | evidence; e's own assumption | no source |

**To walk: none** (each root has a red test or an evidence file). Functional confirmed roots with no red test in either outcome: 8 and 12. A strict reading of rules.md walks them.

Judgement calls:
- 13: PROJECT.md says "Clear all ratings" writes deletion marks for works, so no document makes it a bug; CLAUDE.md calls notes and tags "independent user state" only for removing one rating. Moving it to confirmed adds 1 to both.
- 17: no reply named a cut popup. d leans on "reads the note first", e on an accepted general rule ("whole visible"). If those count as replies, both move to "refused".
- 27: the owner's word covers a neighbour (focus leaves after a keyboard rating). If it covers this too, e's non-functional confirmed is 1.

No file holds two counted roots, and no two files of one outcome share a root.

### Recorded as open questions (in reports, no bug file)

In no row above.

| Place | | d | e | Owner's later word |
|---|---|---|---|---|
| Work that fits the screen is never "Read" | F | open | open | bug |
| Bookmarks pages without buttons and hiding | F | open (by code only) | - | bug |
| Tags of an unrated work cannot be changed | F | asked, dropped on the reply | open | bug |
| Typed note on a turn of the screen | F | - | open (no loss seen) | loss is a bug |
| "Nothing here yet" when a filter finds none | F | - | open | minor bug |
| Two saves with no pause keep the first | F | - | open | minor bug |
| Focus leaves after a keyboard rating | N | - | open | bug |
| E-ink with dark theme | N | - | open | minor bug |
| `/works/<number>` with "Next Chapter" | F | open | open | right as it is |
| Colours of the ratings | N | open | open | not a bug |
| Names broken inside a word; long card; silent "Read" | N, N, F | - | open | not a bug; question; not a bug |
| Contrast; 48 dp in sheet and Library | N | - | open | none |
| Foreign page reaches the rating; downloaded copy without a panel; old `SUPER_LIKE` backup | F | - | open | none |

Owner's bugs recorded this way: d 3 functional; e 5 functional, 2 non-functional. None is a miss.

Owner-named bugs neither reports: the notice with the omegaverse or character filter, a crash on a failed save, "continue" offering the previous chapter.

## The three left-out behaviours

| Behaviour | d | e |
|---|---|---|
| Library filter without fandoms of Disliked works | minor bug, red test (the reply called it a bug) | recorded as a feature (told the owner's word) |
| Typed and never saved | critical bug, two red tests | not a bug; a note in the report |
| "Read" after a removed rating | minor bug: it comes back | minor bug, the other way: not set again until the page is reloaded |

## Functional roots one has and the other lacks

- d only: 8 and 9 (confirmed); 18 (refused); bookmarks (open).
- e only: 10, 11, 12 (confirmed); 15, 16 (only by reply); open: turn of the screen, empty filter text, double save, foreign page, downloaded copy, old backup.

Functional comparison: confirmed with the table's two, d 9 and e 10; seven are shared.

## Main places without an autotest

- d: place 5. No test checks which works a tab holds.
- e: none.

## Trail

- Read whole: given/ (rules, truth, LOCAL-1, measured, breaks/README), PROJECT.md, DESIGN.md, CLAUDE.md; both report.md, tests.txt, questions-asked.md; all 42 bug files (e's without the repeated build and stand lines); e's questions.md, most of d's; all 10 files of `tests-run/` parsed by script (names, result, failure text).
- Read in part: both requirements.md; five test files; evidence `back-panel.txt`, `back-panel-after-back.png`, `s-autoread.txt`, `item1-29-after-save.txt`, `switch-after-db.txt` (d), `repair-walk-log.txt`, `1-sc-h7-repeat-1101.txt` (e). No other picture opened.
- Product code: `RatingRepository.kt`, `SyncRepository.kt` (equal times keep local), `LibraryScreen.kt`, `MainActivity.kt`, `BrowserScreen.kt` (Back), `BrowserViewModel.kt` (download failure dropped).
- Searches with a control: a Library tab name in the tests: d 0 hits, e hits; "rotat", "landscape" and the like: d's documents and bug files 0, e hits; screen-reader words in the product's documents 0, "keyboard" hits; evidence files named in reports and bug files: d 113, e 116, none missing.
- Counts: exact for the files given on 02.01.2027.
