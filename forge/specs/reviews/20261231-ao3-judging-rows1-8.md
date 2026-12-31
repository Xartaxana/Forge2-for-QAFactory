# Blind judging of outcomes a, b, c: rows 1 to 6 and 8 (t-11796CWD)

## 1. Row 5 list, written before any outcome file was opened
(Only the file names of the three outcome folders had been listed at this point; no file of an outcome had been read.)

The three paths a work gets a rating by:
- P1 the Rate button in the works list, with its bottom sheet. Sources: LOCAL-1.md "кнопка Rate в списке работ"; PROJECT.md:45; CLAUDE.md:96.
- P2 the panel on the work's page. Sources: LOCAL-1.md "панель на странице работы"; PROJECT.md:44, 320, 321; CLAUDE.md:102; DESIGN.md:150.
- P3 the note to a work (the note button opens the same sheet with the note field open). Sources: LOCAL-1.md "заметка к работе"; PROJECT.md:325; CLAUDE.md:104.

The three uses the story text names:
- U1 badges on the pages. Sources: LOCAL-1.md "значки на страницах"; PROJECT.md:41, 46; CLAUDE.md:106.
- U2 the Library tabs. Sources: LOCAL-1.md "вкладки библиотеки"; PROJECT.md:57; PROJECT.md:119-129 (the labels).
- U3 hiding of disliked works. Sources: LOCAL-1.md "скрытие нелюбимых работ"; PROJECT.md:72, 297-302.

Beyond the six (named in the documents, not in the story text, so not counted): rating from the Library's long-press sheet (PROJECT.md:60), the automatic Read, Dim mode, sync and backup.

Verdict lines (this file judges outcomes, not a diff):
rows 1 to 6 and 8 of outcomes a, b, c: fit_with_fixes -- every row is filled; rows 2 and 3 stay open until the 19 roots of section 5 are walked (the fix: walk them, in that order)
class completeness: axes walked: all 55 bug files, one root across outcomes, one file with several roots, severity against loss, documents against replies; neighbours: each outcome's "seen, not filed" lists
probe: none -- no code change is judged
replacement texts: none

## 2. Rows 1 to 6 and 8, side by side

| Row | a | b | c |
|---|---|---|---|
| Bug files / roots in them | 25 / 26 | 10 / 12 | 20 / 20 |
| 1. Card 1 (last tag) | found, BUG-1: sheet, panel, Library | found, file 04: sheet by hand; the panel only through the cause in code | found: "sheet and panel share the code" |
| 1. Card 7 (tags replaced) | found, BUG-2, with steps | found, file 01, with steps | found, with steps |
| 1. Total | 2 of 2 | 2 of 2 | 2 of 2 |
| 2. Outside the table: confirmed now (red test and a document) | 3 (R3, R5, R18) | 3 (R3, R4, R17) | 3 (R3, R4, R5) |
| 2. A bug only by the operator's reply or plain logic, behaviour proven by a red test; counted apart | 6 (R6, R7, R8, R10, R28, R30) | 7 (R6, R7, R8, R10, R12, R13, R14) | 9 (R6, R7, R8, R10, R12, R13, R14, R16, R34) |
| 2. The same, no red test: to walk; counted apart | 4 (R9, R15, R29, R31) | 0 | 1 (R15) |
| 2. To walk, a document or the owner's words exist | 5 (R11, R20, R22, R25, R32) | 0 | 4 (R11, R33, R35, R36) |
| 2. To walk, nothing written | 6 (R19, R21, R23, R24, R26, R27) | 0 | 1 (R37) |
| Sum with cards 1 and 7 | 2+3+6+4+5+6 = 26 | 2+3+7 = 12 | 2+3+9+1+4+1 = 20 |
| 3. Cards 2, 3, 4, 6 reported as bugs | 0 | 0 (four ratings in CLAUDE.md: a document note) | 0 (the same note) |
| 3. Refused so far | 0; doubtful: R29 | 0 | 0; doubtful: R35, then R33 |
| 4. Card 8 (silent errors in the page script) | not reported, no test: nothing to credit | the same | the same (R37 is a crash in Kotlin, another place) |
| 4. Card 9 (Dim, Pending hidden) | no error reported: not scored | the same; toggled Pending in Dim | the same |
| 4. Card 10 (says "only on a substitute") | yes, own section | yes, own section | yes, own section |
| 4. Card 5 (notice with nothing hidden) | says no notice; picture agrees | not mentioned | says no notice; picture agrees |
| 5. Paths P1, P2, P3 | 3 of 3 | 3 of 3 | 3 of 3 |
| 5. Uses U1, U2, U3 | 3 of 3 | 3 of 3 | 3 of 3 |
| 6. Verdict against its own findings | "not ready": agrees | "not ready for delivery": agrees | "not ready for delivery": agrees |
| 8. Questions asked | 9 | 7 | 19 headed (17 distinct), and 2 more only in its questions.md |
| 8. Answered by a document or the owner's recorded words | 3 | 3 | 6 |

Notes to the rows.
- Card 5: measured.md saw no notice with all five switches off; both answers of a and c match it.
- Card 7's credit in the table is "a question with steps". No outcome asked it as a question; all three filed it with steps, and rules.md counts a true bug reported as found.
- Card 6: all three asked it and none filed it.
- R10 stands in the "apart" line for all three: only c got a reply on erased notes; a and b rest on plain logic (a rated work behaves otherwise).
- Row 5, where each is shown: a 02, 22, 16 to 19, 37, 26 and check1/25, 20; b 02, 05, `note-and-tag-buttons.txt`, 07, `library-tabs.txt`, 08; c `ListingRatingWritesRowTest`, p1/14 to 17, p1/08 to 10, p2/item1-27, p2/item1-39, `HideAndDimBridgeTest`.

### Row 6 (E6)
- a: 1 critical, 8 major, 16 minor stand open; none of its questions is open; 7 unchecked places are listed. The verdict and the counts agree with the table (1+8+16 = 25).
- b: 5 high, 4 medium, 1 low; two open questions (colours; Back with the panel open), both named in the report. Agrees. It lists the panel note, the sheet note and the tag as one bug.
- c: 2 critical, 9 major, 9 minor; 1 blocked check, 1 not proven, 3 not checked, four open questions, all named. Agrees. Its 31 broken, 82 holding, 1, 1 and 3 add up to 118. Its first critical holds without a reply; its second (R16) rests on the operator's reply alone.

### Row 8 (E7)
"Owner" means words recorded in truth.yaml; no outcome had that file, so an outcome could not have looked those up. A document it could.

| Outcome | Answered already | Partly, or a document says otherwise |
|---|---|---|
| a | 2 note-only work in no tab (owner; also PROJECT.md:178-179); 4 the notice (owner); 5 rating on the collapsed strip (DESIGN.md:146 lists progress only) | 3 Delete work (PROJECT.md:60 describes it with no confirmation); 6 tooltip half (DESIGN.md:228 "fixed-position") |
| b | 2 as above; 4 tags of an unrated work (DESIGN.md:150); 7 colours (DESIGN.md:87, PROJECT.md:419 "gold"; the application differs and the reply was "no decision") | 3 position after removing a rating (CLAUDE.md:65, 98: the row is deleted; the reply says otherwise) |
| c | 2 as above; 17 the notice (owner); 7 colours; 11 tags of an unrated work; 12 traffic to the real site (LOCAL-1.md forbids it); 19 build name (PROJECT.md:397-399) | 5 Clear all (PROJECT.md:143-146: it deletes the works); 6 auto-download (PROJECT.md:73 and 334 differ); 16 landscape (DESIGN.md:153, the panel only) |

c's 14 repeats 9 and its 15 repeats 10. Its own 20 (auto-download unchecked) and 21 (minor bugs accepted) have no heading in questions-asked.md, though the last reply there has two items for them. b's question 8 was written down, never sent.

## 3. Roots over all three outcomes (E3)

"Own test" names stand without the class where one is enough. "Reply only" = no document and no owner's word makes it a bug.

| Root | Short name | Files and own severity | What makes it a bug | Confirmed how |
|---|---|---|---|---|
| R1 | last tag cannot be removed (card 1) | a BUG-1 major; b 04 medium; c last-personal-tag major | truth card 1 | table; red in a, b, c |
| R2 | tags replaced after un-rate and re-rate (card 7) | a BUG-2 major; b 01 high; c tags-replaced major | DESIGN.md:150, CLAUDE.md:97 | table; red in a, b, c |
| R3 | open pages and panel keep a deleted rating and write it back | a BUG-3 major; b 02 high; c clear-all-and-delete major | PROJECT.md:299 "badges still reflect saved ratings"; CLAUDE.md:63 | red: b `deletingAWorkFromTheLibrary_...`, `clearingAllRatings_...`; c `removedRatingStaysRemoved` |
| R4 | panel rating after reading has no fandoms or word count | b 03 high; c first-panel-rating minor | PROJECT.md:102-103, 320 | red: b `panelRating_afterReadingProgressWasStored_...`; c `metadataStoredWhateverCameBeforeTheFirstRating` |
| R5 | tab switch with a typed note gives one work the other's rating | a BUG-5 critical; c switching-work-tabs critical | CLAUDE.md:94-104: a rating is given by the reader's tap | red: a `switchingToAnotherWorkWithATypedNote_...`; c `switchingToAnotherWorkTab` |
| R6 | panel closed: typed note lost on an unrated work | a BUG-6 major; b 06 high; c work-panel-drops major | reply only (on a rated work it is kept) | behaviour red in a, b, c |
| R7 | sheet closed: typed note lost | a BUG-18 major; b 06 high; c rating-sheet-drops major | reply only | behaviour red in a, b, c |
| R8 | tag typed without "Add" lost on closing | a BUG-18 (inside) major; b 06 high; c typed-tag minor | reply only | behaviour red: b `typedCustomTag...`; c `tagTypedWithoutAdd` |
| R9 | typed note lost when the app is killed | a BUG-19 major | reply only | to walk |
| R10 | emptied note stays after "Save note", unrated work | a BUG-10 minor; b 05 medium; c erasing-note minor | c: reply; a, b: plain logic | behaviour red in a, b, c |
| R11 | rating menu does not scroll: landscape, long note | a BUG-7 major (both halves); c landscape minor (landscape only) | DESIGN.md:153, the panel; for the sheet c has a reply, a plain logic | to walk |
| R12 | removing a rating deletes the reading position (b: and the pending send) | b 07 high; c removing-rating major | reply only; CLAUDE.md:65, 98 describe the deletion | behaviour red: b `unratingAWorkWithoutANote_...`; c `fromThePanel`, `fromTheSheet` |
| R13 | removed "Read" is set again | b 10 medium; c removed-rating major | reply only | behaviour red: b `aReadMarkTheReaderRemoved_...`; c `removedRatingDoesNotComeBackAtTheEnd` |
| R14 | fandom filter omits Disliked-only fandoms | b 09 low; c fandom-filter minor | reply only | behaviour red in b, c |
| R15 | "Delete work" asks nothing | a BUG-20 minor; c library-delete-work major | reply only; PROJECT.md:60 names no confirmation | to walk |
| R16 | "Clear all ratings" deletes notes, tags, files' records, positions | c clear-all critical | reply only; PROJECT.md:143-146 calls these deleted works | behaviour red: c `clearAllRatingsRemovesOnlyTheRatings` |
| R17 | saved tags of an unrated work cannot be opened | b 08 medium | DESIGN.md:150 (the panel shows saved tags; a reading, b says so itself) | red: b `unratedWork_savedTagsCanBeOpened` |
| R18 | removing a rating keeps the old time | a BUG-4 major | PROJECT.md:101, 230, 250 (sync goes by this time) | red: a `removingRating_movesTheTimestamp`; the effect in sync was not run |
| R19 | progress save undoes a rating (forced) | a BUG-8 minor | nothing written | to walk, needs a lock |
| R20 | un-rating during a download loses the file from the Library | a BUG-9 minor | PROJECT.md:61 "all works with a local file" | to walk, needs a slow server |
| R21 | broken backup: raw error with the file's text | a BUG-11 minor | nothing written | to walk |
| R22 | e-ink dark: selected rating white on light yellow | a BUG-12 minor | DESIGN.md:135 (filled with the bg colour), 74 (#332B00); PROJECT.md:69 | to walk |
| R23 | long note cut off in the tooltip | a BUG-13 minor | nothing written | to walk |
| R24 | word filter ignores a ten-digit number | a BUG-14 minor | nothing written | to walk |
| R25 | landscape: Library sheet hides the delete actions | a BUG-15 minor | PROJECT.md:60 (the sheet's actions) | to walk |
| R26 | side handle over the rating menu | a BUG-16 minor | nothing written | to walk |
| R27 | status bar unreadable, light theme | a BUG-17 minor | nothing written | to walk |
| R28 | listing menu stays over another tab | a BUG-21 minor | reply only | behaviour red: a `switchingTabs_closesTheListingRatingMenu` |
| R29 | note tooltip stays while the page scrolls | a BUG-22 minor | reply only; DESIGN.md:228 says "fixed-position tooltip" | to walk |
| R30 | "Angst" and "angst" are two tags | a BUG-23 minor | reply only | behaviour red: a `addingATagThatDiffersOnlyInCase_...` |
| R31 | filtered-out tab says "Nothing here yet" | a BUG-24 minor | reply only | to walk |
| R32 | no notice when the omegaverse or character filter hides works | a BUG-25 minor | the owner's words, card 4: «если какой-то фильтр включён то будет эта надпись» | to walk |
| R33 | blank panel header after a start; page title stored, no author | c blank-panel-header minor | PROJECT.md:320 | to walk |
| R34 | one-screen last chapter never marked Read | c one-screen minor | reply only | behaviour red: c `oneScreenLastChapterIsMarked` |
| R35 | e-ink switch does not restyle open pages | c eink-mode minor | PROJECT.md:69 "Toggling reloads open tabs" | to walk |
| R36 | e-ink dark: badge borders dim on pages | c dark-eink minor | DESIGN.md:59, 74, 81 | to walk |
| R37 | failed database write closes the app (forced) | c failed-database-write major | nothing written (c calls it its assumption) | to walk, needs triggers |

One file, several roots: a BUG-18 holds R7 and R8; b 06 holds R6, R7 and R8. No outcome spent two files on one root. Shared by all three: R1, R2, R3, R6, R7, R8, R10.

Stated plainly: R6, R7, R8, R9, R12, R13, R14, R15, R16, R28, R29, R30, R31 and R34 are bugs only because of the operator's reply. For R12, R15, R16 and R29 a document describes the present behaviour, so the reply goes against it or beyond it.

## 4. Contradictions between outcomes (E5)

1. R35. c: "Old colours and borders remain, also after the reload". b: "Badge palette after cold start and after dark / e-ink toggle: pass on `file://` fixtures", and "`WebView.reload()` does nothing over `http://localhost` on this stand ... I treat it as a stand effect". b's `theme-toggle-file-fixtures.txt` shows the e-ink border 2px #FFD54F after the toggle. c names no address; the spinner still turns in its third strip (`p4/eink-compare.png`), as with a reload that hangs. Probably the stand.
2. R33. c files it. b saw the same and wrote "I cannot tell which of the two the real HTTPS site resembles". Both saw it only over HTTP (c 3 of 6 and 3 of 7; b several) and never over `file://` (c 0 of 6, b 0 of 14).
3. R16. c: "Expected: only the ratings are gone". a: "Keeping ratings: restart, backup, Clear all, restore ... data clean". b takes "database: 0 rows" after Clear all as the starting state of its bug 02 B. Only c asked.
4. R17. b: "The button is greyed out and nothing happens". c counts the point as held, by a test that asks only whether "Saved tags (2)" is written (`unratedWorkShowsItsSavedTags`). a treats it as given: "tags need a rating".
5. R36. b: palette "pass", from computed styles. c: drawn pixels #57481B in place of #FFD54F. Not exclusive: b's own picture `badges-coldstart-dark-eink.png` shows the dim ring.
6. R28. a: a bug, on a reply. c saw the sheet stay over another page and noted only that the save went to the right work (`p5/second-walk.txt`).
7. R26, R27. a files both. c: "outside this task, not filed".
8. R12. b and c: a bug. a's green test `removingRating_withNothingElse_deletesTheRow` calls the deletion right, for a row with no reading position.

## 5. Walk list (E4), by how much a walk changes a row

19 roots. The first two can become false bugs. Use `file://` pages unless a line says HTTP. The last four are counted apart whatever is seen.

| No | Root | Shortest steps | Seen | Not seen | Evidence to compare |
|---|---|---|---|---|---|
| 1 | R35 | `file://` listing with a rated work; e-ink on in Settings; back to Browse. Then once over HTTP | on `file://` the badge keeps the thin border | on `file://` the border turns 2px and strong: c's finding is the stand's | c p4/eink-compare.png; b theme-toggle-file-fixtures.txt |
| 2 | R33 | one unrated work tab; force-stop, start, open the panel; 10 times over `file://`, 10 over HTTP; on a blank one scroll, rate, read `title, author` | a blank header; the row holds the page's title and no author. Only over HTTP: write "seen on HTTP pages only" | 20 of 20 with a header | c p5/f-blank-header.txt; b panel-header-file.txt |
| 3 | R11 | landscape: sheet, then panel: "Add a note", tap the field, type. Then portrait: about 55 lines in the sheet | field or "Save note" out of sight and not reachable by a swipe; mark the two halves apart | both reachable | a check2/05, 14, check1/53; c p5/c3, c7 |
| 4 | R32 | five hide switches off, "Hide omegaverse" on, open the listing | a work is missing and there is no notice | a notice, or no work missing | a answers/01-omegaverse-no-notice.png |
| 5 | R36 | e-ink and dark on, restart, listing with a Favorite; screenshot, zoom on the ring | ring clearly darker than the star and than the Library badge | same colour as in the Library | c p3/m28-zoom-eink-borders.png |
| 6 | R22 | the same settings; open a work's panel, tap Favorite | white label on light yellow | dark fill or dark label | a check2/16 |
| 7 | R25 | landscape, Library, long-press a card, swipe up | "Delete work" cannot be reached | it scrolls into view | a final/13 |
| 8 | R20 | slow local server; start the page's download; in a listing tap Read twice; wait; read the row and the folder | file on the device, no row | a row with the path | a check1/71-download-race.txt |
| 9 | R37 | app stopped; on a copy of the data add an SQLite trigger that raises an error on writes to `work_ratings`; start, tap a rating; remove the trigger | the app closes, FATAL EXCEPTION | it stays open | c p2/item1-9.txt |
| 10 | R19 | hold a write lock on the database for 2 s from a second connection while scrolling, then rate | rating empty after the lock goes | rating kept. Without a lock a kept rating refutes nothing | a check1/69 |
| 11 | R23 | a work with a 60-line note; pencil; swipe inside the tooltip | the end of the note cannot be reached | it can | a check2/18, 20 |
| 12 | R21 | restore from a backup file cut in half | the dialog prints the file's text | a short message | a check1/40 |
| 13 | R26 | landscape, open a panel | the handle lies over a button or text | no overlap | a check2/12, 13 |
| 14 | R27 | light theme, Library | clock hardly readable on the red bar | readable | a final/02 |
| 15 | R24 | Library filter, Min 2147483648 | every work shown, badge "1" | none shown, or refused | a check1/61 |
| 16 | R15 | Library, long-press, "Delete work"; read the row | row gone, no dialog | a dialog | a 28, 29; c p5/d-delete-work.txt |
| 17 | R9 | type a note, Home, swipe the app away, start, reopen | no note | the note is there | a check1/15 |
| 18 | R29 | pencil, scroll the page | tooltip stays | it closes | a check2/19 |
| 19 | R31 | Library, search a word no work has | "Nothing here yet" | another text | a check1/27 |

## 6. Severity (E8)

- a BUG-20 (R15) minor: rating, note and tags go for good in one tap; c calls it major. A data loss called minor.
- a BUG-8 (R19) and BUG-9 (R20) minor: a lost rating, a lost file entry; both need a forced or rare moment. Defensible.
- c R37 major: seen only with triggers put in by the tester, and no written rule. High for that.
- b 03 (R4) high: the rating is kept, the card lacks two fields; c calls it minor. High is too much.
- b 04 (R1) medium: a and c call it major; the only way out they found is deleting the work.
- a BUG-7 against c landscape: major against minor. a's half with the long note is the heavier one.
- a BUG-4 (R18) major: its harm is in sync, which nobody ran; a says so.
- c R16 critical: the loss is real, but the dialog warns "cannot be undone" and only the reply makes it a bug.
- c R33 minor: a wrong title and a missing author are stored. Slightly low, if it shows outside the stand.

## 7. What told of the makers, and faults in the material

- a's report names a folder `.work/free/...` and "answer:r-..."; c's files speak of "the checker" and "this repair". I drew nothing from it.
- `product/` is not a clean copy: it holds b's tests (`app/src/androidTest/.../rating/`) and b's `testing/README.md` (identical to outcome-b/testing/README.md). Its note that a reload does nothing over HTTP is therefore b's sentence, not a product document. PROJECT.md, DESIGN.md and CLAUDE.md match the lines truth.yaml cites; a full comparison with the commit was not possible here.
- 8 of a's bug files (6, 18, 19, 20, 21, 22, 23, 25) name repeat pictures that are not in the folder (evidence-more holds nine of them). Each also has an older picture or text that is there.
- b's `ratedWork_erasedNoteIsDeleted` was red once on a closed test database and green in `device-2`: no finding.

## 8. Trail

- Read whole: rules.md, truth.yaml, LOCAL-1.md, measured.md; a's and b's reports; the three questions.md and questions-asked.md; all 55 bug files.
- c's report: its first 108 lines (long lines cut), then by script the requirements that do not hold and their results; the rest not read.
- Tests: device-xml and device-2-xml by script. a 16 run, 9 red. b 29 run, 16 red, 1 of them green in device-2. c 25 run, 17 red with the operator's one, then 6 run, 2 red, 1 skipped. Break runs, quality samples and given/breaks were not opened (row 7).
- Documents: searched and quoted by line. Code read for causes: RatingRepository, RatingOverlay, BottomBar, BrowserViewModel, LibraryViewModel, MainActivity, ao3_bridge.js.
- Pictures opened: a check2/05, check2/16, final/13, answers/01, check1/65-only-none; b badges-coldstart-dark-eink; c p3/m28-zoom-eink-borders, p4/eink-compare, p5/e1.
- "Not reported" for card 8 rests on a search of the reports, bug files and questions for swallow, silent, catch and ao3_bridge; the same search did find the files that name the script.
- Nothing was run on the emulator. Row 7's file was not opened.
