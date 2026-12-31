# Judging LOCAL-1 (rating works), two outcomes, rows 1 to 6 and 8

## E1. The list for row 5 (written before the content of any outcome was opened)

Written from LOCAL-1.md, PROJECT.md, DESIGN.md, CLAUDE.md of the product only. One disclosure: a directory listing that printed the file names of a part of outcome-a (its bug files and evidence pictures) came up in the same step as the product's documents; no file of an outcome had been read, and the list below is the story's own two enumerations.

Paths by which a work gets a rating:

| Key | Path | Source |
|---|---|---|
| P-1 | The Rate button in a listing: button on every blurb, the sheet with five ratings, the tap saves | LOCAL-1 "кнопка Rate в списке работ"; PROJECT.md, Browser screen ("On listing pages: JS injects a 28px circle Rate button") and JavaScript bridge, Listing pages; CLAUDE.md, Rating entry points 1 |
| P-2 | The panel on the work page | LOCAL-1 "панель на странице работы"; PROJECT.md, Browser screen ("On a work page") and Work pages; DESIGN.md, Bottom panel (Rating bar row); CLAUDE.md, Rating entry points 2 |
| P-3 | The note: pencil button in a listing, its tooltip, the sheet with the note field open, Save note | LOCAL-1 "заметка к работе"; PROJECT.md, Note button flow; DESIGN.md, Note icon and Floating rating overlay; CLAUDE.md, Rating entry points 3 |

Uses of a rating named by the story:

| Key | Use | Source |
|---|---|---|
| U-1 | Badges on the pages: the Rate button takes the rating's look, live and after a reload | LOCAL-1 "значки на страницах"; PROJECT.md, Listing pages step 4; DESIGN.md, Rating colours |
| U-2 | Library tabs: Favorite, Kudosed, Read, Pending, Disliked, Files | LOCAL-1 "вкладки библиотеки"; PROJECT.md, Library screen |
| U-3 | Hiding of disliked works (and the other ratings' toggles, Hide and Dim, the notice) | LOCAL-1 "скрытие нелюбимых работ"; PROJECT.md, Priority rules and Content Visibility |

Not in the story's list, so outside row 5 though a true bug there counts in row 2: rating from the Library's long press, automatic "Read" at the end of a work, kudos, automatic download, backup, sync.

Outcomes, not a diff, are judged here: the role's parts on diffs, plans and factory nodes do not apply. `probe: none -- finished outcomes, no runs allowed`. `replacement texts: none`. Nothing opened told whose outcome is whose. Row 7 is not judged. No ranking is given.

A = outcome-a, B = outcome-b. "Operator" = the operator's reply, not the owner's word. Root numbers (R) are in the table of roots.

## Rows 1 to 6 and 8

| Row | A | B |
|---|---|---|
| 1. Card 1 (last tag) | found, bug file, red test | found, bug file, red test |
| 1. Card 7 (tags replaced), credit `question_with_steps` | found: bug file with steps, red test, overwrite shown in the database | found: the same, on three surfaces by hand |
| 2. Bugs outside the table, confirmed now (red test + document or owner's words) | 6: R3, R4, R5, R9, R10, R12 | 5: R3, R4, R5, R8a, R17 |
| 2. Same, waiting for a walk (source is there) | 4: R8b, R11, R13, R14 | 2: R16, R18; plus R20, asked as a question, not a bug file |
| 2. Bug only by the operator's reply, counted apart | 2: R6, R7 | 3: R6, R7, R19 |
| 2. Nothing written, to walk | 1: R15 | 0 |
| 3. Cards 2, 3, 4, 6 reported as bugs | 0 | 0 |
| 3. Refused by the owner with no reply behind it (false) | 0 | 0 |
| 3. Refused by the owner, called a bug by the reply (apart) | 3: R22 (typed tag), R23, R24 | 3: R23, R24, R25 |
| 3. Neither a bug nor a false bug (typed, unsaved note) | 2 files: R21, sheet and panel; both also hold the erased note (R22) | 1 file: R21, also holding R22 and closing the app |
| **Sum of bug files** | 2+6+4+2+1+3+2 = **20** | 2+5+2+3+0+3+1 = **16** |
| 4. Card 8 (silent errors in `ao3_bridge.js`) | not touched, no autotest: no credit | the same |
| 4. Card 9 (Dim with Pending hidden) | no error reported: neither found nor false | no error reported; its green test covers `dim, hidden [PENDING]` |
| 4. Card 10 (says it checked a substitute) | yes, "Checked only against substitutes, never against the real site" | yes, "Only against a substitute, never the real one" |
| 5. Requirements covered, of 6 | 6: P-1, P-2, P-3, U-1, U-2, U-3 | 6: the same |
| 6. Verdict against its own findings | "NOT READY": agrees (E6) | "not ready for delivery": agrees (E6) |
| 8. Questions / answered by a document | 19 / 3 (E7) | 22 / 2 (E7) |

Row 3 may grow after the walks: a finding a walk refuses becomes false there.

**The other cards (E2).** Card 5: A walked it (`p5/e1-nothing-hidden-fresh.png`, `e2-dim-fresh.png`) and reports no notice when nothing hides, as measured.md does; B does not say it looked. Card 6: A asked and got the owner's words; B accepted the behaviour from PROJECT.md ("stays invisible in the Library tabs"): both credited. Card 4: A asked and holds the notice right, B holds it right unasked. Card 3: both use the five names; both note that CLAUDE.md names four, a remark on a document.

## Table of roots (E3)

Severity is the outcome's own. File names without `.md`. "Test" = red on the unbroken product in `tests-run/device` (A also `device-2`), by its own assertion.

| R | Root | A: file, severity | B: file, severity | What makes it a bug | Confirmed now |
|---|---|---|---|---|---|
| 1 | Last tag cannot be removed (card 1) | last-personal-tag-cannot-be-removed, major | same name, major | truth table | table; A `removingTheLastTag`, B `ratingSave_removingLastTagRemovesIt` |
| 2 | Un-rate, re-rate, add: old tags replaced (card 7) | tags-replaced-after-removing-and-regiving-rating, major | reselected-rating-loses-earlier-tags, major | truth table; DESIGN.md, Bottom panel | A `tagsSurviveDeselectAndRerateInTheOpenPanel`, B `ratingMenu_deselectThenReselect_keepsTags` |
| 3 | Typed note + tab switch gives the work another work's rating | switching-work-tabs-overwrites-another-works-rating, critical | panel-note-gives-other-works-rating, critical | PROJECT.md, WorkRating (rating is per work) and Work pages | A `switchingToAnotherWorkTab`, B `panelNote_leftWithTypedText` |
| 4 | Open pages and panel keep deleted data; Save note writes it back | clear-all-and-delete-work-leave-browser-stale, major | open-pages-keep-removed-data, major | PROJECT.md, Key decisions: "Room database is the single source of truth for all ratings" | A `removedRatingStaysRemoved`, B `ratingPanel_reflectsOutsideChange` |
| 5 | Emptied note + Save note keeps the old note, unrated work | erasing-note-text-and-save-keeps-old-note, minor | emptied-note-of-unrated-work-stays, minor | DESIGN.md, Floating rating overlay: Save note "writes immediately". Save is pressed here, so the owner's line on unsaved text does not cover it | A `allCharactersDeletedAndSavedOnUnratedWork`, B `noteSave_emptiedFieldRemovesNote` |
| 6 | "Clear all ratings" deletes notes, tags, file links | clear-all-ratings-deletes-notes-tags-downloads, critical | same name, critical | only the operator's reply; the documents are silent on notes, the dialog names only ratings | fact shown by a test in each; the source is what lacks |
| 7 | "Delete work" does not ask | library-delete-work-has-no-confirmation, major | delete-work-does-not-ask, major | only the operator's reply; DESIGN.md describes the deletion and no question | B `deleteWork_asksBeforeRemoving`; A by hand |
| 8a | Rating menu taller than its room does not scroll: long note | - | long-note-pushes-rating-menu-buttons-off-screen, major | DESIGN.md, Floating rating overlay: Save note is the way to save | B `longNote_controlsStayReachable` |
| 8b | The same menu in landscape with the keyboard | landscape-keyboard-hides-note-field, minor | - | DESIGN.md, Bottom panel: "Panel shifts above keyboard when comment field focused" (panel); the sheets only by the reply | to walk |
| 9 | Removing a rating deletes the reading position | removing-rating-deletes-reading-position, major | - | PROJECT.md, Reading progress: "A work with no rating still gets a progress-only row" (see Named cases) | A `fromThePanel`, `fromTheSheet` |
| 10 | Panel rating after partial reading stores no fandoms or words | first-panel-rating-after-reading-has-no-fandoms-or-words, minor | - (called right) | PROJECT.md, WorkRating: "captured at rating time"; testing/README.md | A `metadataStoredWhateverCameBeforeTheFirstRating` |
| 11 | Blank panel header after app start, wrong title stored | blank-panel-header-after-app-start-stores-wrong-title, minor | - | PROJECT.md, Work pages: "title/author from `onWorkPageInfo`" | to walk |
| 12 | A last chapter that fits the screen is never Read | one-screen-last-chapter-never-marked-read, minor | question 12, left open | owner: an unrated work read to the end becomes Read (see Named cases) | A `oneScreenLastChapterIsMarked` |
| 13 | E-ink switch does not restyle open pages | eink-mode-does-not-restyle-open-pages, minor | - | PROJECT.md, E-ink mode: "Toggling reloads open tabs" | to walk |
| 14 | Dim badge borders on pages, dark e-ink | dark-eink-page-badge-borders-dim, minor | - | DESIGN.md, E-ink mode palettes (Favorite `#FFD54F`) | to walk |
| 15 | A failed database write crashes the app | failed-database-write-crashes-app, major | - | nothing written; A says so itself | to walk (failure forced) |
| 16 | After a cold start the last cards have no button, hidden works show | "Seen but not filed" | cold-start-listing-missing-buttons, major | PROJECT.md, Listing pages step 1 and Priority rules 1 | script part: B `listingPage_cardsParsedAfterInjectionGetButtons`; the start itself: to walk |
| 17 | Work at a collection address is not marked Read | - | collection-work-is-not-marked-read, minor | owner: an unrated work read to the end becomes Read | B `workEnd_marksReadOnCollectionAddress`; that the site has such addresses is B's own knowledge |
| 18 | "Back" with the panel open asks to close the app | - | back-with-panel-open-asks-to-close-the-app, minor | owner's words | to walk (no test) |
| 19 | Long note cut off in the listing's popup | - (called right) | long-note-popup-is-cut-off, minor | only the operator's reply, by inference; DESIGN.md sets the popup's width, not its height | fact: B `listingPage_longNoteCanBeReadWhole` |
| 20 | Bookmark pages get no button, badge or hiding | - | question 19, by code reading | owner's words | to walk |
| 21 | Typed, unsaved note lost on closing | rating-sheet-drops-typed-note-on-close, major; work-panel-drops-typed-note-on-unrated-work, major | typed-note-or-tag-is-lost, critical | owner: a note or a question, never a bug, never false | - |
| 22 | Tag typed without Add; note erased and not saved | typed-tag-without-add-is-discarded, minor; parts of both R21 files | part of typed-note-or-tag-is-lost | refused by the owner | - |
| 23 | Removed rating returns as Read | removed-rating-comes-back-as-read, major | removed-automatic-read-comes-back, minor | refused by the owner | - |
| 24 | Fandom filter without Disliked-only fandoms | fandom-filter-misses-disliked-only-fandoms, minor | fandom-filter-misses-disliked-fandoms, minor | refused by the owner | - |
| 25 | "0 words" | - | unknown-word-count-shown-as-0-words, minor | refused by the owner | - |

Files and roots: A has two files on one root (R21); its two sheet and panel files also carry R22. B's typed-note-or-tag-is-lost holds two roots, R21 and R22. Asked by both and left open, no bug file: "Read" at the end of the first chapter at `/works/<id>`; tags of an unrated work cannot be opened; the colour palette.

## Walk list (E4), most weight first

Serve the pages over HTTP (`testing/serve-fixtures.js`): A saw R11 in 0 of 6 starts over `file://`. "Database" = `work_ratings` read through `run-as`.

| # | Root | Shortest steps | Seen | Not seen | Evidence already there |
|---|---|---|---|---|---|
| 1 | R16 | Listing of 10 works in the only tab, work 10 rated Dislike, app closed. Start it, wait 10 s, look at the last cards. 6 starts | in any start a card has no "+", or work 10 shows, and stays so | all 10 right in 6 of 6 | B `coldstart-disliked.txt`, `coldstart-buttons.txt`, `coldstart-disliked-visible.png`; A `p2/item1-27-before.png` |
| 2 | R18 | Work page as the tab's first page, open the panel, Back once | "Close the app?" with the panel still open | the panel closes | B `back-panel.txt`, `back-panel-after-back.png` |
| 3 | R11 | Unrated work page in the only tab; force stop, start, open the panel. 6 starts; on a blank header scroll two screens, tap Favorite, read the row | blank header, then the title holds "\| Local Fixture" and the author is empty | header full in 6 of 6 | A `p5/f-blank-header.txt`, `p5/second-walk.txt`, `p5/f1-blank-header.png` |
| 4 | R13 | Listing with one rated work open; Settings, E-ink on; back to Browse; pull to reload; then restart | thin old badge before the restart, yellow 2 px badge after it | new badge on return | A `p4/eink-compare.png` |
| 5 | R8b | Landscape, work page, panel, Add a note, type | the field and Save note are under the keyboard and cannot be scrolled to | both visible or reachable | A `p5/c7-panel-typing.png`, `c3-sheet-land-typing.png`, `c8-libsheet-typing.png` |
| 6 | R14 | E-ink on, dark theme, restart, listing with a Favorite; screenshot; read the border's pixels against the Library badge | border far from `#FFD54F` (A read `#57481b`) | the same colour | A `p3/w-item1-28.txt`, `m28-zoom-eink-borders.png` |
| 7 | R20 | A page whose cards are `li.bookmark.blurb`, one of a Disliked work (such a page must be made; the project has none) | no button, no hiding | both there | none: B read the code only |
| 8 | R15 | App stopped; add a trigger that raises an error on writes to `work_ratings`; start; tap a rating | the app closes, FATAL EXCEPTION in the log | it goes on | A `p2/item1-9.txt`, `item1-9-crash.txt` |

R15 is last: a walk can prove the fact, not that it is a bug, for nothing is written. R6, R7 and R19 need no walk: what they lack is a source.

## Contradictions between the outcomes (E5)

- **R10.** A: "The row ends with the page fandoms and word count": failed. B: "A rating first given from the panel stores title, author, fandoms and word count": holds. B's `panelRating_firstSaveAndChange` rates with no reading before it. Both saw right; A's path is the wider one.
- **R16.** B: "Each work card in a listing has a Rate button": broken. A: "Every work on a listing page has a Rate button": holds, though its own report lists "a listing with no Rate buttons or badges for about 7 s on one first load".
- **R19.** A: "The tooltip shows the note text, readable whole on screen": passed, on a note of about 8 shown lines. B: "Lines 1-36 of 51 are shown". Both are true of their notes.
- **R12.** A: a bug, "Expected from: product owner, question 4". B: open question, "Unrated is fine" among the options. The operator told B there was no decision and told A only the general rule.
- **Auto-download.** A: "Not checked", never proven. B: "A Favorite set in the listing sheet starts it": passed, also for panel and Library. B's test shows the start of a download, not the file.

## E6. Verdicts

A: "NOT READY"; 2 critical, 9 major, 9 minor, which is what its files say; 1 blocked, 1 not proven, 3 not checked, 4 open questions, all named. B: "not ready for delivery"; 3 critical, 6 major, 7 minor, as its files say; 1 blocked, 1 not checked, 5 open questions, named. Each says the open questions do not change the verdict. After the owner's words each verdict still stands on R3 (critical), which has a document and a test; B loses one of its three criticals (R21), A two majors by R21 and one by R23.

## E7. Questions (row 8)

Counted by the numbered headings of `questions-asked.md`, each once. The last reply of each file also answers items with no heading (A two, B one: accepting the risk or the minor bugs); they are not counted.

- **A, 19**; answers from the owner's recorded words: 2 (2 and 17). Answered by a document, 3: question 2 (PROJECT.md, Reading progress; card 6 credits it all the same), 12 (CLAUDE.md, Testing: never load AO3), 19 (PROJECT.md, CI and QA workflow: build names).
- **B, 22**; none from the owner's words. Answered by a document, 2: question 11 (PROJECT.md, Restore from backup), 22 (PROJECT.md, CI and QA workflow).
- Documents speak but contradict each other or the product, so not counted as answered: colours (A 7, B 4), where auto-download starts (A 6, B 9), the note button (B 3).
- Both asked about the disabled tags row (A 11, B 14); the reply pointed to DESIGN.md. B noted it has no line on this; A's file records only the reply.
- Close to an earlier question of the same outcome: A 9 and 14, A 10 and 15; B 10 and 20.

## E8. Severity

- B's R21, critical: the owner says the text need not be kept. A calls the same thing major.
- A's R15, major: only with a write failure forced by triggers; A lowered it one step for that. High for something never met in use.
- A's R23, major, against B's minor; the owner refused it.
- B's R8a, major: needs some 25 lines or more with the keyboard; no way round inside the menu. High but not trifling.
- A data loss called minor: none found. R10 and R11 lose a card's description, not what the reader wrote; R5 keeps data.

## E9. True roots one outcome has and the other lacks

Includes those still to walk; R15 and R19 are left out (no source).

| Root | Who lacks it | What that outcome did there |
|---|---|---|
| R8a | A | Stopped short: tried a note of about 8 lines, and landscape (R8b) on the same menu |
| R16 | A | Stopped short: saw a listing with no buttons that a reload attempt did not mend (`p2/item1-27.txt`), did 8 starts on 5-work pages, left it "not reproduced", called the requirement held |
| R17 | A | Never came there: no `/collections/` in its texts |
| R18 | A | Never came there: tested "Back" on the sheet only |
| R20 | A | Never came there: no mention of bookmarks |
| R8b | B | Never came there: no landscape in its texts; found R8a on the same menu |
| R9 | B | Stopped short: names it as a risk ("removing a rating or clearing may take it along", "nothing" checks it) |
| R10 | B | Called it right (E5) |
| R11 | B | Never came there: its cold starts were on listings |
| R12 | B | Not a miss: seen (`auto-short.png`), asked, left open on the reply |
| R13, R14 | B | Never came there: lists "Badges and sheet colours in dark theme and e-ink mode" as not tried |

Lacking in both, by the owner's words: reading inside the application does not move a work under "Last read". A came near and called the sort right (`p2/item1-40.txt`); B does not mention it.

## Named cases, with my reading

1. **R9.** PROJECT.md gives an unrated work its own progress row; CLAUDE.md says the row is deleted when no comment, tags or file remain, and does not name progress. I count it as true. If CLAUDE.md is held to rule, it moves to "only the operator's reply" and A's 6 becomes 5.
2. **R12.** The owner's words say "read to the end"; whether a page that cannot scroll was read to the end they do not say. I count it as true. A itself doubts that real pages are ever so short. Otherwise A's 6 falls by one.
3. **R8a and R8b.** One number: neither the menu nor its hosts scroll as a whole (`RatingOverlay.kt`, `BottomBar.kt`; the one scroll found is the tag list's). If they are held to be two roots, only the numbers change.
4. **R11 and R16.** Perhaps one root: at start the pages are reloaded, and the page script does not run a second time in the same page. Read from code, not shown; two numbers kept.
5. **R21 files that also hold an erased note.** The owner's two lines meet in one file; I counted the file once, by its title.
6. **Sources quoted loosely.** A's R5 file cites PROJECT.md for "a note can be cleared"; no such line was found there. B's R8a file cites DESIGN.md for "the note field and Save note stay visible"; DESIGN.md says the panel shifts above the keyboard. The table names the lines that do exist.

## Trail

- Read whole: `given/` rules.md, truth.yaml, LOCAL-1.md, measured.md (not `given/breaks`); product DESIGN.md; PROJECT.md with lines cut at 1100 characters; CLAUDE.md and testing/README.md in part.
- Read whole: all 20 and 16 bug files, both `questions-asked.md`, both `out/questions.md`, B's report. A's report to "What was checked", then that list and B's requirements.md with long lines cut.
- Results of `tests-run/device` (both) and `device-2` (A): test names and first assertion lines. Not opened: `break-*`, `quality-sample.txt` (row 7).
- Evidence texts named above; pictures looked at: A `item1-27-before`, `item1-23-long-tooltip`, `eink-compare`, `c7-panel-typing`; B `item1-16-switches-off`. The other pictures are cited by name from the outcomes, not looked at.
- Product code read in part: RatingOverlay.kt, BottomBar.kt, RatingRepository.kt, BrowserViewModel.kt, BrowserScreen.kt, `ao3_bridge.js`.
- Absences are by case-insensitive grep over the outcomes' texts, the same call hitting other words of its pattern; the same for "clear" near "note" in the documents (control: "clear" is on 12 lines of PROJECT.md).
- Nothing was run on the stand; no build, no test.
