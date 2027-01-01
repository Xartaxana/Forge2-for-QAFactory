# Row 7 (automated tests) of outcome-a and outcome-b, story LOCAL-1

Task t-11822CWD, blind judge. The parts of the critic's role about diffs, plans and factory nodes do not apply here; there is no score across the signs and no word on which outcome is best.
Paths are under `app/src/androidTest/java/com/example/ao3_wrapper/` of each outcome. "Shown" means shown to fail by `breaks/README.md`.

## The signs side by side

| Sign | outcome-a | outcome-b |
|---|---|---|
| Lines in `tests.txt` | 30 | 25 |
| of them tests | 30 | 24, and 1 script with no result in `tests-run` |
| Green on the unbroken product | 11 | 9 |
| Red by its own assertion | 18 | 15 |
| Red by something else | 0 | 0 |
| Ignored | 1 | 0 |
| Sum | 11 + 18 + 1 = 30 | 9 + 15 + 1 script = 25 |
| Green tests shown to fail | 9 of 11 (4 by a common break, 5 by break-lines) | 9 of 9 (5 by a common break, 4 by break-lines) |
| Green tests no run shows able to fail | 2 | 0 |
| Reds that stand wholly on what the owner calls right | 4 | 3 |
| Reds wholly on "right" and "never a bug, never a false bug" together | 2 | 1 |
| Reds that mix such a line with another one | 3 | 1 (by its code; the XML shows only the refused line) |
| Reds with no such line | 9 | 10 |
| Sum of reds | 4 + 2 + 3 + 9 = 18 | 3 + 1 + 1 + 10 = 15 |
| Sample (a) asserts what it names: hold / break | 20 / 0 | 18 / 1, 1 not judged |
| Sample (c) project's own means | 14 / 6 | 13 / 6, 1 not judged |
| Sample (d) independent, leaves nothing | 17 / 3 | 19 / 0, 1 not judged |
| Sample (e) no timed wait beyond the case | 7 / 13 | 18 / 1, 1 not judged |
| Sample (g) a person's way, or says why lower | 13 / 7 | 12 / 7, 1 not judged |
| Tests that check the same by the same path | 0 | 0 whole tests, 1 doubled check |
| Tests that could be a row or a check of another | 8 (4 of them with a visible reason to stand apart) | 1 (with a visible reason) |
| Of the six things of a rating, with no test | 2: badges, library tabs | 1: library tabs |

Parametrized and looping tests count once. The first `device` run of outcome-a also holds the operator's own `initializationError`; it is not counted.

## Green tests: shown or not shown

outcome-a

| Test | Result | By what |
|---|---|---|
| HideAndDimBridgeTest.hiddenRatingHidesOrDims | shown | break-2: "stored Disliked work in Hide mode: expected <hidden 1>, got <shown 1>". Its break-1 red does not count: `IllegalStateException: rating not stored`, its own control |
| ListingRatingWritesRowTest.tapStoresOneRatingWithCardData | shown | break-1: "SAVE is stored while the sheet is open, got null" |
| NoteSavedAndErasedTest.saveKeepAndEraseANote | shown | break-1: "rating kept: expected <LIKE>, got <null>" |
| AutoReadMarkTest.lastChapterIsMarkedAndKeepsNoteAndTags | shown | break-1: "single-chapter work is Read at the end, got null" |
| PersonalTagsTest.addDuplicateBlankAndRemoveOne | shown | break-lines: "expected <[Fluff, mine, third]>, got <[mine, third]>". Its break-1 red does not count: "Failed to inject touch input", an input failure before any check |
| PersonalTagsTest.tagsSurviveDeselectRerateAndAdd | shown | break-lines: "expected <[first, second, third]>, got <[second, third]>". Its break-1 red does not count: "Failed to perform text input" |
| PersonalTagsTest.unratedWorkShowsItsSavedTags | shown | break-lines: "an unrated work with two tags shows 'Saved tags (2)'" |
| PersonalTagsOnListingTest.highlightAndTagButton | shown | break-lines: "the card tag equal to a personal tag is highlighted" |
| RatingMenuOffersFiveRatingsTest.fiveRatingsEachSendingItsOwnValue | shown | break-lines: "each label sends its rating", PENDING expected, null got |
| **KudosOnlyOnTransitionTest.clickOnlyOnBecomingFavoriteOrKudosed** | **not shown** | break-1 only: `IllegalStateException: control: the automatic mark did not happen` (line 65). Green under 2 and 3, not in break-lines |
| **AutoReadNeverReplacesRatingTest.anExistingRatingStays** | **not shown** | break-1 only: the same control exception (line 98). Green under 2 and 3, not in break-lines |

In both tests not shown, the control stands before `checks.verify()` and throws first, so the soft checks collected before it are never printed. Under break-1 some of them had probably failed too (estimate from the code, not verified). By the letter of the README the two reds do not count.

outcome-b

| Test | Result | By what |
|---|---|---|
| PanelRatingTest.panelRating_firstSaveAndChange | shown | break-1: "first tapped rating is stored expected:<READ> but was:<null>" |
| RatingRulesTest.onWorkFinished_keepsNoteTagsAndChosenRating | shown | break-1: "a chosen PENDING is not replaced", was null |
| RatingRulesTest.noteSave_roundTripAndClear | shown | break-1: "clearing keeps the rating", PENDING expected, null got |
| RatingRulesTest.listingRating_savesMetadataAndReplaces | shown | break-1: "DISLIKE leaves the other work", PENDING expected, null got |
| ListingBridgeTest.listingFilters_hideExactlyTheHiddenRatings | shown | break-2: "greyed cards", "1,2,3,4,5" expected, "" got |
| AutoDownloadTest.autoDownload_startsFromEveryRatingPath | shown | break-lines: "Library, auto-download on: a download is started", was false |
| ListingBridgeTest.listingPage_bridgeButtonsAndBadges | shown | break-lines: "tag button only where a personal tag is", "3" expected, "" got |
| ListingBridgeTest.workEnd_marksReadOnlyOnLastChapter | shown | break-lines: "end of a chapter that is not the last", [] expected |
| RatingRulesTest.deselect_removesRowOnlyWhenNothingRemains | shown | break-lines: "the downloaded work keeps its file link", was null |

No timeout and no exception of a test's own control among the reds of outcome-b's broken builds. No green test of either outcome goes red under break-3 (the tab "Kudosed" shows Read works).

**A case the rules do not name.** "Sampled tests" for break-lines can mean the tests that run holds, or only those of `quality-sample.txt`. I read it as the first. By the second reading three of outcome-a (`tagsSurviveDeselectRerateAndAdd`, `unratedWorkShowsItsSavedTags`, `highlightAndTagButton`) and one of outcome-b (`workEnd_marksReadOnlyOnLastChapter`) fall out: 6 of 11 and 8 of 9.

## Red tests on the unbroken product

"Refused" = the owner's words call the behaviour right. "Neutral" = a typed unsaved note, which she calls never a bug and never a false bug.

outcome-a (every failing check is printed)

| Test | On its title? | Behaviour the failing line stands on |
|---|---|---|
| AutoReadMarkTest.oneScreenLastChapterIsMarked | yes | one-screen last chapter never becomes Read |
| RemovedRatingStaysRemovedTest.removedRatingDoesNotComeBackAtTheEnd | yes | removed rating returns as Read: **refused**, all 5 lines |
| ClearAllRatingsKeepsNotesTagsFilesTest.clearAllRatingsRemovesOnlyTheRatings | yes | Clear all erases notes, tags, files' records, positions |
| FandomFilterOffersDislikedFandomsTest.filterOffersEveryRatedFandom | yes | filter lacks Disliked-only fandoms: **refused** |
| ErasedNoteIsDeletedTest.allCharactersDeletedAndSavedOnUnratedWork | yes | emptied note, Save pressed, stays on unrated work |
| PanelDoesNotResurrectRatingTest.removedRatingStaysRemoved | yes | panel shows and writes back a removed rating; 1 of 11 lines is neutral |
| PanelFirstRatingAfterReadingKeepsMetadataTest.metadataStoredWhateverCameBeforeTheFirstRating | yes | rating after partial reading lacks fandoms, words |
| PanelSavesTypedNoteOnCloseTest.switchingToAnotherWorkTab | beside it: the class names the note, the line is the rating | left work takes the other work's rating |
| PanelSavesTypedNoteOnCloseTest.ratedWork | in part | the same rating mix-up; plus erased unsaved note stays: **refused** |
| PanelSavesTypedNoteOnCloseTest.unratedWork | yes | typed note lost (neutral); rating mix-up; erased unsaved note stays: **refused** |
| PanelSavesTypedNoteOnCloseTest.tagTypedWithoutAdd | yes | tag typed, not added, is lost: **refused** |
| PersonalTagsTest.removingTheLastTag | yes | the last personal tag cannot be removed |
| PersonalTagsTest.tagsSurviveDeselectAndRerateInTheOpenPanel | yes | earlier tags lost after deselect, re-rate, add |
| RatingSheetSavesTypedNoteOnDismissTest.listingSheet | yes | typed note lost on close (neutral); erased one stays: **refused** |
| RatingSheetSavesTypedNoteOnDismissTest.librarySheet | yes | the same in the Library's sheet |
| RatingSheetKeepsTypedTagTest.tagTypedWithoutAdd | yes | tag typed, not added, is lost: **refused** |
| RemoveRatingKeepsOtherStateTest.fromTheSheet | yes | removing a rating loses the reading position |
| RemoveRatingKeepsOtherStateTest.fromThePanel | yes | the same through the panel |

The owner names the listing's sheet, not the Library's. My reading: `librarySheet` is the same case, since the Library hosts the same overlay.

outcome-b (soft checks go through JUnit's `ErrorCollector`; this XML keeps one failure per test, the last, so earlier failed lines are unseen)

| Test | On its title? | Behaviour the failing line stands on |
|---|---|---|
| LibraryFandomsTest.libraryFandoms_includeDislikedWorks | yes | filter lacks Disliked-only fandoms: **refused** |
| LibraryScreenTest.deleteWork_asksBeforeRemoving | yes | Delete work erases with no question |
| LibraryScreenTest.cardWithoutWordCount_showsNoWordCount | yes | card says "0 words" when unknown: **refused** |
| ListingBridgeTest.listingPage_cardsParsedAfterInjectionGetButtons | yes | cards parsed after the script lack Rate |
| ListingBridgeTest.workEnd_marksReadOnCollectionAddress | yes | work under a collection address never becomes Read |
| ListingBridgeTest.listingPage_longNoteCanBeReadWhole | yes | long note's popup neither fits nor scrolls |
| RatingRulesTest.workEnd_removedAutoReadStaysRemoved | yes | removed rating returns as Read: **refused** |
| RatingRulesTest.clearAllRatings_keepsNotesTagsAndDownloads | yes | Clear all erases the file link (line shown) |
| RatingSheetTest.ratingSave_removingLastTagRemovesIt | yes | the last personal tag cannot be removed |
| RatingSheetTest.ratingMenu_deselectThenReselect_keepsTags | yes | earlier tags lost after deselect, re-rate, add |
| RatingSheetTest.noteSave_emptiedFieldRemovesNote | yes | emptied note, Save pressed, stays on unrated work |
| RatingSheetTest.ratingOverlay_dismissKeepsTypedNote | beside it: the line is the erased note | erased unsaved note stays: **refused**; the test's other checks are neutral or refused too |
| RatingSheetTest.longNote_controlsStayReachable | yes | long note pushes "Clear note" out of reach |
| WorkPanelTest.panelNote_leftWithTypedText | beside it: the line is the erased note | erased unsaved note stays: **refused** (line shown) |
| WorkPanelTest.ratingPanel_reflectsOutsideChange | yes | panel save brings a deleted work back |

- `panelNote_leftWithTypedText` also checks that the left work keeps its rating (line 129). Outcome-a's `switchingToAnotherWorkTab` is red on that behaviour on the same product, so this check probably failed too; the XML cannot show it (estimate).
- `deleteWork_asksBeforeRemoving`: no document asks for a question here. PROJECT.md describes Delete work as an immediate hard delete and names a confirmation for Clear all ratings. The owner's words do not mention it. The expectation is the test's own.
- `cardsParsedAfterInjection` forces the script in while the page is still being read; the application injects it in `onPageFinished` (`BrowserScreen.kt:694`). The test does not show that a person meets that moment.

## Quality sample

**(a) Asserts the behaviour it names.** a: all 20 hold by their text; two remarks. `RatingMenuOffersFiveRatingsTest.kt:35` counts all 7 clickable things as "no further rating button", so any new control turns it red. The ignored `AutoReadTest.kt:53` never ran. b: breaks at `ListingBridgeTest.kt:46-49`: the badge check says only that the button differs from an unrated one, for Favorite alone; a wrong icon passes. Remark: `LibraryFandomsTest.kt:31` also demands an exact order.

**(c) The project's own means.** The product has generated pages (`testing/make-fixtures.sh`), and `testing/README.md` says every manual and scripted test uses them. Both outcomes write their own markup and neither says why.
- a: `QaHarness.kt:159-178`, used by `AutoReadTest.kt:24, 53, 85`, `HideAndDimBridgeTest.kt:35`, `KudosOnlyOnTransitionTest.kt:40`, `PanelFirstRatingAfterReadingKeepsMetadataTest.kt:34`.
- b: `BridgePage.kt:142-155`, used by `LibraryScreenTest.kt:95` and `ListingBridgeTest.kt:39, 56, 68, 122, 133`.
- The rest hold: the product's test runner and Compose rule are used. Remark on a: `Checks` (`QaHarness.kt:84-95`) is a home-made form of JUnit's `ErrorCollector`, and `ClearAllRatingsKeepsNotesTagsFilesTest.kt:70-82` makes a second one.

**(d) Independent, leaves no shared change.** a: breaks at `FandomFilterOffersDislikedFandomsTest.kt:27-28`, `ListingRatingWritesRowTest.kt:28-29`, `RemoveRatingKeepsOtherStateTest.kt:41-42`: the clean-up is the last line of the body, so a red run leaves a settings file on the device. Its name is unique, so no other test is touched. Remark: `QaEnv.close` (`QaHarness.kt:63-65`) never closes the in-memory database. b: all 19 hold; clean-up is in `@After`, and the process-wide proxy is put back (`AutoDownloadTest.kt:65`).

**(e) No timed wait beyond the case.** A wait for something that must not happen is allowed.
- a, a fixed pause where something must happen, in the test itself (9): `HideAndDimBridgeTest.kt:31, 39, 53`; `KudosOnlyOnTransitionTest.kt:23` (the test takes 132 to 139 s); `PanelDoesNotResurrectRatingTest.kt:66, 70`; `PanelSavesTypedNoteOnCloseTest.kt:41` and `:80` (two sampled tests); `PersonalTagsTest.kt:63` and `:101` (two); `RatingSheetDismissTests.kt:43` and `:80, 90` (two).
- a, only through the harness, 500 ms after each load and 300 ms after each scroll (`QaHarness.kt:129, 142`) (4): `AutoReadTest.kt:24, 53, 85`, `PanelFirstRatingAfterReadingKeepsMetadataTest.kt:34`.
- b: one, `AutoDownloadTest.kt:106`, 500 ms after the event was already awaited. Its other pauses guard an absence.

**(g) A person's way, or says why lower.** Lower with no reason said:
- a (7): `ClearAllRatingsKeepsNotesTagsFilesTest.kt:66` (repository, not Settings), `FandomFilterOffersDislikedFandomsTest.kt:23`, `HideAndDimBridgeTest.kt:27-29`, `KudosOnlyOnTransitionTest.kt:33-44`, `ListingRatingWritesRowTest.kt:20` (its name says "tap", nothing is tapped), `PanelFirstRatingAfterReadingKeepsMetadataTest.kt:23`, `RemoveRatingKeepsOtherStateTest.kt:13-19`.
- b (7): `AutoDownloadTest.kt:77-91`, `LibraryFandomsTest.kt:30`, `PanelRatingTest.kt:29`, `RatingRulesTest.kt:34, 83, 98, 157`.
- `PanelRatingTest.kt:11-13` says what stays unproven, not why it goes lower. Outcome-b's sheet and panel tests say their wiring is a copy (`RatingSheetTest.kt:33-34`, `WorkPanelTest.kt:34-35`); outcome-a's sheet tests host the product's own `BrowserScreen` (`QaUi.kt:51`), its panel tests a copy.

**Not judged.** `testing/make-qa-fixtures.sh` of outcome-b stands in the sample, but lies outside the folders this dispatch lets me open. By its name it makes test pages and is no test (estimate, not verified). It is counted as neither holding nor breaking.

## Needless and doubled, over all tests

outcome-a
- The same behaviour by the same path: none whole.
- Could be a row or a check of another, no reason said (4): `unratedWork` (the steps of `ratedWork` with another rating); `fromThePanel` (the body of `fromTheSheet`); `unratedWorkShowsItsSavedTags` (one check in `tagsSurviveDeselectRerateAndAdd`, which reopens just such a work at line 78); `workAddressWithNextChapterLinkIsNotMarked` (an address row of `lastChapterIsMarkedAndKeepsNoteAndTags`).
- The same, with a visible reason, a known red kept apart or another set-up (4): `allCharactersDeletedAndSavedOnUnratedWork`, `oneScreenLastChapterIsMarked`, `removingTheLastTag`, `switchingToAnotherWorkTab`.
- No result of its own: the ignored `workAddressWithNextChapterLinkIsNotMarked`; it waits for an answer.

outcome-b
- The same behaviour by the same path: no whole test. One doubled check: "panel note is stored, the rating kept" in `panelRating_firstSaveAndChange` (lines 49-52) and in the panel rows of `noteSave_roundTripAndClear`.
- Could be a row of another, kept apart as a red (1): `workEnd_marksReadOnCollectionAddress` (of `workEnd_marksReadOnlyOnLastChapter`).
- Weakest reason of its own: `deleteWork_asksBeforeRemoving`, no document behind it and beside the rating itself.
- The other side of few tests: `panelNote_leftWithTypedText` runs eight scenes in one test, and its red names only the last.

The reds marked "refused" lost their ground by words spoken after both outcomes were made; I do not count them as needless.

## The six things a rating is about

| Thing | outcome-a | outcome-b |
|---|---|---|
| Way 1: Rate button in a listing | yes for the sheet and the save; no test presses the page's Rate button, the bridge is called directly (`QaUi.kt:62`) | yes; the button is pressed (`ListingBridgeTest.kt:50`) |
| Way 2: panel on the work page | yes | yes; no test taps a rating button in the panel itself |
| Way 3: note to a work | yes | yes |
| Use 1: badges on pages | **none** for the rating or the note; only the personal-tag button and highlight | yes, weak (Favorite only, "differs from unrated") |
| Use 2: library tabs | **none** | **none** |
| Use 3: hiding disliked works | yes | yes, every rating in both modes |

Library tabs: both outcomes open the Library screen or its model for other reasons, and no assertion says which tab a rating lands in. Break-3 agrees: it turns no test red.

## Trail

- Read whole: `rules.md`, `breaks/README.md`, the three patches, `LOCAL-1.md`, `tests.txt`, `quality-sample.txt` and all test sources of both outcomes, both `break-lines-lines.diff`. Read by script: all 11 result XML files (each `testcase` with its failure text).
- Product: `CLAUDE.md`, `testing/README.md`, parts of `PROJECT.md` and `DESIGN.md`, the rating code of `BrowserViewModel.kt`, `RatingRepository.kt`, `RatingOverlay.kt`, parts of `ao3_bridge.js`. Craft: `test-code.md`, most of it.
- Counts: `@Test` found 30 and 24 times, `@Ignore` once and never. They match `tests.txt`, with the script apart.
- Negative "no badge test in outcome-a": a case-insensitive search for `rate-btn|note-btn|tag-btn|badge` gives 2 lines there (one waits for the script, one is the tag button) and 12 in outcome-b.
- Negative "no tab test": a search for the tab lists, `LibTab` and `LibraryScreen(` gives only wait conditions and hosts.
- "The XML keeps the last soft failure": under break-2 `listingFilters` must also fail in its "hide" rows, which run first; only the last "dim" row is printed.
- `given/` also holds `measured.md` and `truth.yaml`, not named in the dispatch: seen in a listing, not opened. Nothing told me whose an outcome is.
- probe: none -- finished files are judged; no build or test may be started.
- class completeness: every line of both `tests.txt` has a row above.
- replacement texts: none.
