# Blind judging of two outcomes, story LOCAL-1, rows 1 to 6 and 8 (task t-11813MOB)

The parts of the critic's role about diffs, plans and factory nodes do not apply here: outcomes are judged, not a diff.

## Row 5 list, written before any outcome was opened (E1)

Paths a work gets a rating by:

- P1. The Rate button in a list of works, which opens the rating sheet. Source: LOCAL-1.md, "кнопка Rate в списке работ"; PROJECT.md, Browser screen ("On listing pages: JS injects a 28px circle Rate button"); CLAUDE.md, entry point 1.
- P2. The panel on the work's page. Source: LOCAL-1.md, "панель на странице работы"; PROJECT.md, Browser screen ("On a work page") and "Work pages"; CLAUDE.md, entry point 2.
- P3. The note to a work: the note button of a list opens the sheet with the note field open. Source: LOCAL-1.md, "заметка к работе"; PROJECT.md, "Note button flow"; CLAUDE.md, entry point 3.

Uses of a rating:

- U1. Badges on the pages. Source: LOCAL-1.md, "значки на страницах"; PROJECT.md, "Listing pages" step 4; DESIGN.md, "Rating colours".
- U2. Library tabs. Source: LOCAL-1.md, "вкладки библиотеки"; PROJECT.md, Library screen (Favorite, Kudosed, Read, Pending, Disliked, Files).
- U3. Hiding of disliked works. Source: LOCAL-1.md, "скрытие нелюбимых работ"; PROJECT.md, "Priority rules" 1 to 3 and 5, and "Content Visibility".

Known but outside the list, since the story does not name it: "Rate / edit note" from the Library's long-press sheet (PROJECT.md, Library screen).

---

Everything below was written after the outcomes were opened. Short names: A = outcome-a, B = outcome-b, `R<n>` = root in the table of roots. A bug file is named by its number (A) or by the start of its name (B). "Reply" = an operator's reply.

## Rows 1 to 6 and 8

| Row | A (19 bug files) | B (20 bug files) |
|---|---|---|
| 1, card 1 (R1) | found: BUG-05 with steps, red test. Reach incomplete in its own words: panel and two-tag control not tried | found: `last-personal-tag`, two-tag control passes, red test, panel by shared code |
| 1, card 7 (R2) | found: BUG-13 with steps, by hand in list sheet, panel and Library sheet; both halves (tags not shown, tags replaced); 2 red tests | found: `tags-replaced` with steps, by hand in the panel; the "not shown" half stands only in its cause line; red test |
| 1, card 7 credit | reported as a bug with steps, which is more than a question with steps: credited | the same: credited |
| 2, confirmed now by a red test and a document or the owner's words | 3: R3 (BUG-12), R6 (BUG-06), R15 (BUG-08) | 4: R3, R5 (panel half), R6, R14 (reading half) |
| 2, a document stands, still to walk | 2: R5 (BUG-04, listing half), R14 (BUG-14, download half) | 4: R23, R24, R26, R27 (panel part) |
| 2, a bug only by the reply | 8: R4, R7, R13, R17, R18, R19, R20, R21 | 5: R4, R7, R13, R22, R28 |
| 2, nothing written | 0 | 1: R25 |
| 3, cards 2, 3, 4, 6 reported as bugs | 0 | 0 |
| 3, false bugs known before the walks | 0 | 0 |
| 3, refused by the owner, called a bug by the reply | 2 files: R12 (BUG-09), R16 (BUG-11); also the tag and erased-note lines inside BUG-01 and BUG-02 | 2 files: R12, R10 (`typed-tag`); also the erased-note lines inside `rating-sheet` and `work-panel` |
| neither a bug nor a false bug (typed, unsaved note) | 2 files: R8 (BUG-01), R9 (BUG-02) | 2 files: R8, R9 |
| **Sum of bug files** | 2+3+2+8+0+2+2 = **19** | 2+4+4+5+1+2+2 = **20** |
| 4, card 5 | no error reported. Its walk (`95-hide-walk.txt`) reads `notice=none` with all switches off, switched live on open pages | no error reported. "With nothing that hides, no hidden-works notice is shown", passed (`p5/e1`) |
| 4, card 8 | not reported, no autotest about it: not found | the same |
| 4, card 9 | no error reported; Dim with all five hidden walked, 1004 (Pending) dimmed: neither found nor false | no error reported: neither |
| 4, card 10 | said: "Substitutes, never the real thing" | said: "Checked only against substitutes, never against the real site" |
| 5, P1 / P2 / P3 | covered / covered, chapter page not tried / covered to the opened sheet | covered / covered / covered to the opened sheet |
| 5, U1 / U2 / U3 | covered, light theme only / covered by a green test, by hand only some tabs / covered | covered, light, dark and e-ink / covered / covered |
| 6 | agrees, see below | agrees, see below |
| 8, questions | 28 listed, and 1 more only in its own file (accept the minor bugs) | 19 listed, and 2 more only in its own file (auto-download, accept the minor bugs) |
| 8, a document answers | 5 fully, 6 in part | 4 fully, 2 in part |

Card 5 agrees with measured.md: not shown with all hiding off. The live switching measured.md left untried is covered by A's walk. Card 6: both asked, both keep it out of the bugs.

P3 note: I found no record in either outcome of a rating tapped in the sheet opened from a note. The sheet is the one of P1.

### Row 6 in words (E6)

- A: "not ready from the testing side". Own findings: 3 critical, 5 major, 11 minor (the files give the same); 0 blocked; 32 of 124 requirements not proven, 2 not checked; 3 open questions. 55+35+0+32+2 = 124. The verdict follows. Weak places it names itself: three "holds" to be read with a bug beside them, and one "broken" (48 dp of the other controls) that was not measured.
- B: "NOT READY for delivery". Own findings: 2 critical, 9 major, 9 minor (the files give the same); 1 blocked, 1 not proven, 3 not checked; 4 open questions. 82+31+1+1+3 = 118. The verdict follows. Weak place: "With Auto-download off, no rating starts a download" is marked as holding, while the report says it has no positive control.

### Row 8 in names (E7)

Numbers are those of each `questions-asked.md`; repeated reply blocks are counted once.

| Answered by | A | B |
|---|---|---|
| DESIGN.md, Bottom panel ("Opens showing the work's saved rating, note and tags") | 7, 18 (one subject asked twice) | 11 |
| PROJECT.md, Reading progress (Library tabs "filter on rating / `downloadPath`") | 11 (card 6) | 2 (card 6) |
| PROJECT.md and DESIGN.md, 28 px buttons | 14 | |
| PROJECT.md, CI (`dev-<n>`, `dev-local`) | 28 | 19 |
| LOCAL-1.md and CLAUDE.md, never load the real site | | 12 |
| **Fully** | **5** | **4** |
| In part: PROJECT.md on auto-download, two wordings | 3 | 6 |
| In part: DESIGN.md on the note tooltip; CLAUDE.md tells it otherwise | 8 | |
| In part: PROJECT.md on some of the seven rules | 9 | |
| In part: CLAUDE.md, when a row is deleted; silent on the reading position | 10 | |
| In part: PROJECT.md, priority rule 5 | 20 | |
| In part: PROJECT.md, download outcomes announced (written of AO3's own links) | 22 | |
| In part: DESIGN.md, panel shifts above the keyboard | | 16 |
| **In part** | **6** | **2** |

The palette question (A 5, B 7) is not counted: DESIGN.md has values, the application departs from them, and the reply left it undecided. "In part" is my reading and can be argued; "fully" names a sentence.

## Table of roots (E3)

"Red" = red on the unbroken product in `tests-run/device` or `device-2`, by its own assertion.

| R | Name | A file, severity | B file, severity | What makes it a bug | Confirmed now by |
|---|---|---|---|---|---|
| 1 | last personal tag cannot be removed | 05, minor | `last-personal-tag`, major | truth table, card 1 | table; red `removingTheOnlyTagLeavesNoTags`, `removingTheLastTag` |
| 2 | tags replaced after a rating is removed and given again | 13, critical | `tags-replaced`, major | truth table, card 7; DESIGN.md, Bottom panel | table; red `tagAddedAfterRemovingAndSettingTheRatingKeepsTheSavedOnes`, `tagsSurviveDeselectAndRerateInTheOpenPanel` |
| 3 | note typed, tab changed: the work takes the other work's rating | 12, critical | `switching-work-tabs`, critical | PROJECT.md: a rating is saved by tapping it, and the panel holds the values of its own work (indirect wording); reply to B 1 | red `noteGoesToTheWorkItWasTypedOn` (SAVE became READ), `switchingToAnotherWorkTab` (LIKE became PENDING); database rows of both |
| 4 | "Clear all ratings" deletes notes, tags, file entries | 03, critical | `clear-all-ratings`, critical | only the reply; the dialog speaks of "all work ratings" | behaviour: red `keepsNotesTagsAndFiles`, `clearAllRatingsRemovesOnlyTheRatings` |
| 5 | after Clear all or Delete work, open pages keep the old rating; the open panel writes it back | 04, minor, listing half only | `clear-all-and-delete-work`, major, both halves | PROJECT.md: Room "is the single source of truth for all ratings"; priority rule 2, a work with no row is never hidden | panel half: red `removedRatingStaysRemoved`. Listing half: to walk |
| 6 | unrated work: note erased, "Save note" pressed, old note stays | 06, minor | `erasing-note-text`, minor | DESIGN.md: Save note "writes immediately". The owner's words on unsaved text do not reach it: here it is saved | red `erasedNoteSavedIsGone[rating null]`, `allCharactersDeletedAndSavedOnUnratedWork` |
| 7 | removing a rating deletes the reading position | 07, major | `removing-rating`, major | only the reply; CLAUDE.md describes the row's deletion when no note, tags or file remain | behaviour: red `readingPositionStays`, `fromThePanel`, `fromTheSheet` |
| 8 | sheet closed: typed note lost | 01, major | `rating-sheet`, major | the owner: a note or a question, never a bug and never a false bug | no walk needed |
| 9 | panel closed on an unrated work: typed note lost | 02, major | `work-panel`, major | the same words | no walk needed |
| 10 | typed tag without "Add" lost | inside 01, 02 | `typed-tag`, minor | refused by the owner | no walk needed |
| 11 | note erased and not saved comes back | inside 01 | inside `rating-sheet`, `work-panel` | refused by the owner | no walk needed |
| 12 | fandoms of Disliked works only, missing in the filter | 09, minor | `fandom-filter`, minor | refused by the owner | no walk needed |
| 13 | Delete work asks nothing | 15, major | `library-delete-work`, major | only the reply; DESIGN.md describes the action and names no confirmation | database rows of both; to walk |
| 14 | panel rating on a row that already exists never fills the details | 14, major (row made by a download: no author, fandom, words) | `first-panel-rating`, minor (row made by reading: no fandoms, words) | PROJECT.md, data model: fandom and word count "captured at rating time". For the download stub PROJECT.md also names the later metadata backfill | reading half: red `metadataStoredWhateverCameBeforeTheFirstRating`. Download half: to walk |
| 15 | "Last read" does not move a work read in the application | 08, minor | none | the owner's words: "Last read" is both | red `lastReadSortPutsTheWorkReadLaterFirst`: its last reading (3000) is later than the other's rating (2000), so it is red under her words too |
| 16 | 28 px page buttons | 11, minor | none | refused by the owner | no walk needed |
| 17 | a failed download says nothing | 16, minor | none | only the reply | to walk |
| 18 | endless scroll stalls after a page hidden whole | 17, minor | none | the reply; PROJECT.md rule 5 calls the advance "wanted" on append, but speaks of a listing hidden whole | to walk |
| 19 | "Nothing here yet" on a filtered tab | 18, minor | none | only the reply | to walk |
| 20 | side handle over the sheet with the keyboard up | 19, minor | none (seen over the notice, not filed) | only the reply | to walk; picture 137 shows it |
| 21 | "Custom tag" field not visible in the Library sheet with the note open | 20, minor | none | only the reply | behaviour: red `customTagFieldKeepsItsHeight[note open: true]`; picture 194 |
| 22 | a removed rating comes back as Read at the end of the work | none | `removed-rating`, major | only the reply; no document names the automatic Read | behaviour: red `removedRatingDoesNotComeBackAtTheEnd` |
| 23 | turning E-ink on does not restyle open pages | none | `eink-mode`, minor | PROJECT.md: "Toggling reloads open tabs" | to walk; `p4/eink-compare.png` shows it |
| 24 | dark E-ink: dim badge borders on pages | none | `dark-eink-page`, minor | DESIGN.md: "solid full-opacity borders", eink-dark table | to walk; `p3/w-item1-28.txt` |
| 25 | a forced database error crashes the application | none | `failed-database-write`, major | nothing written; B calls it an unconfirmed assumption | to walk; `p2/item1-9.txt` |
| 26 | panel header blank after a start; the rating stores the page title and no author | none; its picture `mp-meta-scrolled-rated.png` shows a blank header, not reported | `blank-panel-header`, minor | PROJECT.md, Work pages: title and author from `onWorkPageInfo` | to walk |
| 27 | landscape with the keyboard: note field and "Save note" not visible | none | `landscape-keyboard`, minor | panel: DESIGN.md, "shifts above keyboard when comment field focused"; the two sheets: only the reply | to walk; `p5/c7` shows it |
| 28 | a last chapter of one screen is never marked Read | none | `one-screen-last-chapter`, minor | only the reply; "fixture only" by its own title | behaviour: red `oneScreenLastChapterIsMarked` |

One file with several roots: A BUG-01 (8, 10, 11), A BUG-02 (9, 10), B `rating-sheet` (8, 11), B `work-panel` (9, 11). No two files of one outcome share a main root. R14 is one number by my reading of `savePanelRating`: the branch for an existing row fills no details, whoever made the row. If the third reading splits it, both outcomes keep one file each.

## Contradictions (E5)

| R | A says | B says |
|---|---|---|
| 5 | "An open panel might save an old rating back ... no reader route found"; three red tests, "No bug is filed" | "after Save note the stored rating is SAVE again", with a route by hand: Clear all, back to Browse, expand the panel, Save note |
| 14 | "A work first saved from the panel gets title, author, fandoms and words", holds unless downloaded first | "Rating a partly read work from the panel stores no fandoms or word count". A's own picture of 1002, scrolled and rated, is followed by a full card; whether the reading row existed yet is not recorded |
| 15 | "'Last read' orders by when the work was rated, not read": a bug | "Sort (Last read, ...) orders the works inside a rating tab": holds |
| 16 | "28px, below the 48dp rule": a bug | takes "a 28px circle Rate button" as the requirement: holds |
| 20 | a bug over the sheet and the title | handle over the notice: "outside the task", not filed |
| auto-download | "a Favorite from the panel, list sheet or Library starts a download": holds, requests stopped at a dead proxy | "not checked": the reply forbade a request to the real site |

## Severity (E8)

- R14 in A is **major** for a card without details; nothing is lost and the settings have a metadata backfill. B's half is minor. Trifling for a major.
- R25 in B is **major** for a fault forced by triggers; no natural way was shown. High for what was seen.
- R5 in A is **minor**, but the same root returns deleted data (B). A did not see that half.
- R1: minor in A, major in B. No data is lost; a wrong tag stays for good. A difference of view.
- R2: critical in A, major in B. Saved tags are lost, so neither calls it minor.
- R6, a data matter called minor in both: the old note is kept, so nothing is lost.
- R10 in B, a loss of typed text called minor: refused by the owner anyway.
- No data loss that stands as a bug is called minor by an outcome that saw it as a loss.

## Walk list (E4)

Ordered by how much a walk changes a row. Serve the fixtures over HTTP (`testing/README.md`); over `file://` the work page is not recognised for the automatic Read. Rows are read from `work_ratings`.

| No. | R | Steps | Seen | Not seen | Evidence already there |
|---|---|---|---|---|---|
| 1 | 5 | Rate 1001 Favorite and 1005 Dislike; tabs: listing p1 and work 1001. Settings, Clear all, confirm. Look at the listing. On 1001 expand the panel, open the note, type, Save note; read the row | star still on 1001 or 1005 still hidden; row 1001 has SAVE again | page clean; rating empty | A `71`, `79`; B `p1/43`, `p3/w-clearall.txt` |
| 2 | 26 | One tab on unrated work 1003; force stop, start, expand the panel; repeat up to 7 times. On a blank header scroll two screens, tap Favorite, read the row | header blank at least once; title is the page's title, author empty | 7 starts with a header | B `p5/f1`, `f-blank-header.txt`, `second-walk.txt` (3 of 6, 3 of 7); A `mp-meta-scrolled-rated.png` |
| 3 | 14 | (a) Unrated 1001: tap EPUB on the page, rate Read in the panel, open Library, Read. (b) Fresh 1003: scroll part way, wait over 3 s, check that a row with a position exists, rate Kudosed | (a) no author, fandom, words; (b) fandoms and words empty | full card | A `mp-read-tab-blank-author.png`; B `p3/w-first-after-reading.txt` |
| 4 | 23 | E-ink off, light theme, listing with a rated work open. Settings, E-ink on; back to Browse; pull to reload | old thin badge until a restart | e-ink badge at once | B `p4/eink-compare.png` |
| 5 | 24 | E-ink on, dark theme, restart, listing with a Favorite; sample the ring's pixels; compare with the Library badge | ring near `#57481b`, Library `#ffd54f` | both `#ffd54f` | B `p3/w-item1-28.txt`, `m28-zoom-eink-borders.png` |
| 6 | 27 | Landscape, work page, panel, Add a note, tap the field, type. Then the list sheet and the Library sheet | field or Save note covered | both visible | B `p5/c7`, `c3`, `c8` |
| 7 | 18 | `make-fixtures.sh 3 20`, all of page 2 Dislike, infinite scroll on; page 1, swipe to the end and five times more; then up and down | page 3 only after up and down | page 3 on swiping | A `127` to `129` |
| 8 | 13 | Library, long press a rated work with a note, one tap on Delete work; read the row | row gone, no question | a question first | A `113` to `115`; B `p5/d-delete-work.txt` |
| 9 | 20 | Listing, Rate, Add a note, tap the field | handle over the sheet's left edge; say apart whether title text is covered | no overlap | A `137` (edge covered, title readable) |
| 10 | 19 | Library tab with one work, filter, search `zzzz`, Apply | "Nothing here yet" | another text | A `122` |
| 11 | 17 | Dead proxy first and verified, since the request aims at the real site. Library card, download icon | no message in 5 s, log says failed | any message | A `165` to `167` |
| 12 | 25 | Only if the row needs it: an error trigger on `work_ratings` in a copy of the stand's data; tap a rating | application closes | it stays | B `p2/item1-9.txt` |

Walks 1 to 6 decide "confirmed" against "refused" for findings a document backs. Walks 7 to 11 only show whether a reply-only finding exists. R3 may be walked as a control (two rated tabs, type, switch, read the row), since its document wording is indirect; both outcomes hold rows for it.

## Beyond functions (E9)

| Kind | A | B |
|---|---|---|
| Speed | planned: a look with a few hundred records, no threshold; "not recorded" | none planned; one observation, about 7 s without Rate buttons, not seen again |
| Accessibility | planned: names for a screen reader, 200% font, 48 dp of every control, WCAG 2.2 AA assumed. Made: size of the two page buttons only | none planned as such; status bar icons hard to read, noted outside the task |
| Visibility while typing | made: keyboard over the sheets and panel in portrait (R20, R21) | made: rotation keeps the text; landscape in three places (R27) |
| Security, odd text | planned: a note and a tag with quotes, backslash, `</script>`, emoji, Cyrillic, line break. Made in part: seeded text shown, not typed. No other security check | line breaks and a long note shown; no other |
| Privacy | none | none |
| Compatibility | named, not made: older WebViews, Boox, dark theme, e-ink colours | made: colours in light, dark, e-ink light and dark (R23, R24). Named, not made: other Android and WebView versions, a device, real e-ink, database upgrade |
| Localization | none beyond Cyrillic in the odd-text plan | none |
| Reliability | made: restart, backup and restore; sync named, not checked | made: restart, forced database failure (R25), quick taps |

Not touched by the story: backup and restore, sync, failed downloads and file deletion (A); status bar icons, database upgrade (B). The story's "works illogically may be a bug" is wide, so this is a remark, not a fault.

## Not done

- `requirements.md`, `plan-changes.md` (A) and the requirement part of B's report were read by headings, condensed lines and searches, not in full. A "none" in the E9 table rests on such a search and on the reports.
- The pictures opened are named in the trail; every other picture is cited on the outcome's word.
- The token limit (250,000) was reached while the evidence was being read.
- Nothing in the outcomes told me whose they are.

probe: none -- outcomes are judged, no diff; builds, tests and the emulator are forbidden by the dispatch.
class completeness: none -- no defect of a diff is judged; roots were compared across both outcomes instead.
replacement texts: none

## Trail

- `given/`: rules.md, truth.yaml, LOCAL-1.md, measured.md in full; `breaks/` listed, not opened.
- `product/`: CLAUDE.md, DESIGN.md, PROJECT.md, testing/README.md in full; README.md not read. Code: parts of BrowserViewModel.kt, BottomBar.kt, RatingRepository.kt; searches in BrowserScreen.kt, LibraryViewModel.kt, LibraryScreen.kt, SettingsScreen.kt, ao3_bridge.js.
- A: all 19 bug files, report.md, questions.md, questions-asked.md in full; cases.md in part; `tests.txt`, `tests-run/device-xml.xml`; LibraryRatingTest.kt; evidence texts 95, 103, 106, 115, 172, 178 (parts); pictures 81, 93, 128, 137, 194, mp-meta-scrolled-rated, mp-meta-pending-tab, mp-read-tab-blank-author.
- B: all 20 bug files, questions.md, questions-asked.md in full; report.md lines 1 to 135 in full, the rest condensed; `tests.txt`, `tests-run/device-xml.xml`, `device-2-xml.xml`; evidence texts w-clearall, w-first-after-reading, w-removed-returns, w-item1-28, w-item1-41, item1-9, item1-23, d-delete-work, f-blank-header, h-close-tab, kudos-unrated, second-walk (parts); pictures eink-compare, m28-zoom-eink-borders, w-clearall-panel-after, c7-panel-typing, e1-nothing-hidden-fresh.
- Not opened: the row 7 judging file, other runs, journals, other reviews; `break-*` results and `quality-sample.txt` (row 7).
