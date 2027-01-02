# Row 7 (tests) of two outcomes for LOCAL-1, judged blind

This judges outcomes: the parts of the critic's role about diffs, plans and factory nodes do not apply. `probe: none -- the dispatch forbids builds and test runs; the operator's runs are the evidence`. No score across signs, no ranking.

**Counting.** A test is one line of `tests.txt`; a parametrized or looping test counts once. In outcome-a four parametrized tests have a green and a red row on the unbroken product. They are called "split" and appear in both lists below. "Line" is the line in the outcome's test file. "Break-lines" is a run on a copy with several product lines changed together (`lines.diff`).

## The signs side by side

| Sign | outcome-a | outcome-b |
|---|---|---|
| S1 written | 29 | 30 |
| green in every row | 10 | 11 |
| split | 4 | 0 |
| red in every row | 15 | 18 |
| ignored | 0 | 1 |
| sum | 10 + 4 + 15 = 29 | 11 + 18 + 1 = 30 |
| rows run, green / red | 41: 14 / 27 | 29: 11 / 18 |
| red by its own assertion / by something else | 19 / 0 | 18 / 0 |
| S2 tests with a green row | 14 | 11 |
| shown to fail | 8 (6 by an assertion, 2 by a repeated wait) | 9 (all by an assertion) |
| not shown | 6 | 2 |
| S3 reds the owner's words wholly refuse | 6 | 3 |
| reds only about a typed, unsaved note ("a note or a question") | 2 | 2 (both hold refused erased-note checks too) |
| other reds, on another behaviour | 11 (1 mixed) | 13 (3 mixed) |
| S4 sample of 20, hold / break: (a) asserts what it names | 20 / 0 | 20 / 0 (1 of them never runs) |
| (c) the project's own means | 18 / 2 | 14 / 6 |
| (d) independent, nothing left | 16 / 4 | 17 / 3 |
| (e) no needless timed wait | 16 / 4 | 7 / 13 |
| (g) a person's way, or the reason said | 10 / 10 | 12 / 8 |
| S5 same behaviour by the same path | 0 | 0 |
| could be a check or a row of another test | 3 | 2 |
| no reason of its own | 0 (2 lie outside the story) | 0 (1 gives no result: ignored) |
| S6 of the six things, with no automated test | 4 | 2 |

The `initializationError` in outcome-b's first run is the operator's wrong class name, not a test. It is left out of every count.

## S2. Green tests: shown to fail or not

### outcome-a (14)

| Test | Shown | By what |
|---|---|---|
| LibraryFiltersTest.eachTabListsExactlyItsWorks | yes | break 3: `KUDOSED=[Kudo]` expected, `KUDOSED=[Seen]` got |
| LibraryFiltersTest.eachFilterNarrowsTheTab | yes, by the wait rule only | break 1 and its repeat: the wait for "Alpha" (line 53) ran out |
| LibraryFiltersTest.sortsPutTheMissingValueLast | yes, by the wait rule only | the same |
| PanelNoteFlushTest.typedNoteIsSaved, row READ | yes | break-lines: "note saved on collapse", `typed note` expected, `null` got |
| RatingMenuTagsTest.tagAddedAfterChangingTheRatingKeepsTheSavedOnes | yes | break-lines: `[t1, t2, t3]` expected, `[t2, t3]` got |
| RatingOverlayKeyboardSpaceTest.customTagFieldKeepsItsHeight, row "note open: false" | yes | break-lines: height 34 expected, 0 got |
| RatingSaveRemovalTest.erasingTheNoteKeepsTheReadingPosition, row READ | yes | break-lines: 40 expected, `null` got |
| RemoveRatingTest.workWithNothingElseLosesItsRecord | yes | break-lines: null expected, a row got |
| PanelNoteFlushTest.erasedNoteIsRemoved | **no** | green under breaks 1 to 3; not in break-lines |
| RatingMenuTagsTest.unratedWorkShowsItsSavedTags | **no** | the same |
| RatingMenuTagsTest.repeatedAndBlankTagsAreNotStored | **no** | the same |
| RatingOverlayDismissTest.saveNoteButtonSaves | **no** | the same |
| RemoveRatingTest.noteAndTagsStay | **no** | the same |
| RatingSaveRemovalTest.erasedNoteSavedIsGone, row READ | **no** | green in all four broken runs; its row `null` is red on the unbroken product by the same assertion |

- **The two waits.** Patch 1 empties the rating tabs. "Alpha" on the Favorite tab is the state it breaks, and the wait ran out twice, so the README's rule counts it. But the wait stands in the common preparation. It shows that the tests notice lost ratings, not that a wrong filter or sort would turn them red. Counting assertions only, outcome-a has 6 of 14.
- `eachTabListsExactlyItsWorks` also ran out at that wait under break 1; break 3 is its proof.

### outcome-b (11)

| Test | Shown | By what |
|---|---|---|
| AutoReadMarkTest.lastChapterIsMarkedAndKeepsNoteAndTags | yes | break 1: "single-chapter work is Read at the end, got null" |
| HideAndDimBridgeTest.hiddenRatingHidesOrDims | yes | break 2: `hidden 1` expected, `shown 1` got |
| ListingRatingWritesRowTest.tapStoresOneRatingWithCardData | yes | break 1: "SAVE is stored while the sheet is open, got null", and so for all five |
| NoteSavedAndErasedTest.saveKeepAndEraseANote | yes | break 1: "the rating is changed"; "rating kept: expected LIKE, got null" |
| PersonalTagsTest.addDuplicateBlankAndRemoveOne | yes | break-lines: `[Fluff, mine, third]` expected, `[mine, third]` got |
| PersonalTagsTest.tagsSurviveDeselectRerateAndAdd | yes | break-lines: `[first, second, third]` expected, `[second, third]` got |
| PersonalTagsTest.unratedWorkShowsItsSavedTags | yes | break-lines: "shows 'Saved tags (2)'" |
| PersonalTagsOnListingTest.highlightAndTagButton | yes | break-lines: "the card tag equal to a personal tag is highlighted" |
| RatingMenuOffersFiveRatingsTest.fiveRatingsEachSendingItsOwnValue | yes | break-lines: `PENDING` expected, `null` got |
| KudosOnlyOnTransitionTest.clickOnlyOnBecomingFavoriteOrKudosed | **no** | see below |
| AutoReadNeverReplacesRatingTest.anExistingRatingStays | **no** | see below |

The five reds of break 1 that were no plain assertion of the behaviour, one by one:

- `clickOnlyOnBecomingFavoriteOrKudosed`: `IllegalStateException: control: the automatic mark did not happen` (line 65). Does not count: it is the test's own control, not a check of kudos clicks. The control stands before `verify()`, so any click checks that had failed were not printed.
- `anExistingRatingStays`: the same exception (line 98). Does not count. Patch 1 does break this very rating, and the check in the loop (line 93) may have failed too, but the control threw first.
- `hiddenRatingHidesOrDims`: `rating not stored` (line 30). Does not count; break 2 is its proof.
- `tagsSurviveDeselectRerateAndAdd`: "Failed to perform text input". Does not count; break-lines is its proof.
- `addDuplicateBlankAndRemoveOne`: "Failed to inject touch input". Does not count; break-lines is its proof.

**Limits.** "Not shown" means that no run showed it, not that the test cannot fail. Break-lines tried 5 green tests that breaks 1 to 3 had left unproven in outcome-b and turned all 5 red. In outcome-a it tried 6 and turned 5 red; the other 5 not shown were never tried there. Break-lines also ran tests outside `quality-sample.txt` (two in outcome-a, three in outcome-b). They are counted, since the README asks only for a patched copy and an own assertion.

## S3. Red tests on the unbroken product

Every red is an `AssertionError` raised by the test's own check, and every failing line stands on what the title (or the class name with it) says.

### outcome-a (15 red, 4 split)

| Test | Behaviour of the failing line | Owner's words |
|---|---|---|
| BridgeButtonSizeTest.rateButtonIsAtLeast48 | Rate button measures 28x28, not 48 | **refused** |
| BridgeButtonSizeTest.noteButtonIsAtLeast48 | note button measures 28x28, not 48 | **refused** |
| LibraryRatingTest.fandomOfADislikedWorkIsOffered | filter lacks a Disliked-only fandom | **refused** |
| PanelNoteFlushTest.tagTypedWithoutAddIsSaved | tag typed, not added, lost on collapse | **refused** |
| RatingOverlayDismissTest.tagTypedWithoutAddIsSavedOnClose | tag typed, not added, lost on close | **refused** |
| RatingOverlayDismissTest.erasedNoteIsRemovedOnClose | note erased, not saved, comes back | **refused** |
| RatingOverlayDismissTest.typedNoteIsSaved (4 rows) | unsaved typed note lost when sheet closes | a note or a question |
| PanelNoteFlushTest.typedNoteIsSaved, row null | unsaved typed note lost, unrated work's panel | a note or a question |
| PanelNoteFlushTest.noteGoesToTheWorkItWasTypedOn (4 rows) | first work gets the second work's rating | mixed: rows to READ stand; rows to null are the lost unsaved note |
| ClearAllRatingsTest.keepsNotesTagsAndFiles | Clear all also deletes notes, tags, file records | -- |
| LibraryRatingTest.lastReadSortPutsTheWorkReadLaterFirst | reading later does not move the work up | agrees with her words |
| PanelExternalChangeTest.savingANoteKeepsTheNewRating (3 rows) | Save note sends the rating held before | -- |
| RatingMenuTagsTest.tagAddedAfterRemovingAndSettingTheRatingKeepsTheSavedOnes | saved tags lost after tap off, re-rate, add | -- |
| RatingMenuTagsTest.savedTagsStayInViewAfterTheRatingIsRemoved | tags vanish from sheet after tap off | -- |
| RatingMenuTagsTest.removingTheOnlyTagLeavesNoTags | the last tag cannot be removed | -- |
| RatingOverlayKeyboardSpaceTest.customTagFieldKeepsItsHeight, row "note open: true" | tag field squeezed to 0 px in small space | -- |
| RatingSaveRemovalTest.erasedNoteSavedIsGone, row null | erased and saved note stays, unrated work | -- (this one was saved) |
| RatingSaveRemovalTest.erasingTheNoteKeepsTheReadingPosition, row null | Clear note drops the reading position | -- |
| RemoveRatingTest.readingPositionStays | removing the rating drops the reading position | -- |

6 refused + 2 note-or-question + 11 others = 19.

### outcome-b (18 red)

| Test | Behaviour of the failing line | Owner's words |
|---|---|---|
| FandomFilterOffersDislikedFandomsTest.filterOffersEveryRatedFandom | filter lacks a Disliked-only fandom | **refused** |
| PanelSavesTypedNoteOnCloseTest.tagTypedWithoutAdd | tag typed, not added, lost on leaving panel | **refused** |
| RatingSheetKeepsTypedTagTest.tagTypedWithoutAdd | tag typed, not added, lost on close | **refused** |
| RatingSheetSavesTypedNoteOnDismissTest.listingSheet | unsaved typed note lost when sheet closes | 8 lines a note or a question, 2 (erased) **refused** |
| RatingSheetSavesTypedNoteOnDismissTest.librarySheet | the same in the Library's sheet | 1 line a note or a question, 1 (erased) **refused** |
| PanelSavesTypedNoteOnCloseTest.ratedWork | work gets the next work's rating | mixed: the erased-note line is **refused** |
| PanelSavesTypedNoteOnCloseTest.unratedWork | unrated work gets the next work's rating | mixed: that is 1 line of 6; 2 are a note or a question, 3 (erased) **refused** |
| PanelDoesNotResurrectRatingTest.removedRatingStaysRemoved | panel shows and writes back a removed rating | mixed: the last line of 11 is a lost unsaved note |
| PanelSavesTypedNoteOnCloseTest.switchingToAnotherWorkTab | work gets the other tab's rating | -- |
| AutoReadMarkTest.oneScreenLastChapterIsMarked | one-screen last chapter not marked Read | -- |
| RemovedRatingStaysRemovedTest.removedRatingDoesNotComeBackAtTheEnd | removed rating returns as Read at the end | -- |
| ClearAllRatingsKeepsNotesTagsFilesTest.clearAllRatingsRemovesOnlyTheRatings | Clear all also deletes notes, tags, positions | -- |
| ErasedNoteIsDeletedTest.allCharactersDeletedAndSavedOnUnratedWork | erased and saved note stays, unrated work | -- (this one was saved) |
| PanelFirstRatingAfterReadingKeepsMetadataTest.metadataStoredWhateverCameBeforeTheFirstRating | fandoms, word count missing after partial reading | -- |
| PersonalTagsTest.removingTheLastTag | the last tag cannot be removed | -- |
| PersonalTagsTest.tagsSurviveDeselectAndRerateInTheOpenPanel | saved tags lost after tap off, re-rate, add | -- |
| RemoveRatingKeepsOtherStateTest.fromTheSheet | removing the rating drops the reading position | -- |
| RemoveRatingKeepsOtherStateTest.fromThePanel | the same, by the panel's function | -- |

3 refused + 2 note-or-question + 13 others = 18. "--" says only that rules.md holds no word of hers on it; whether each is a bug belongs to the other rows.

In outcome-a the green `PanelNoteFlushTest.erasedNoteIsRemoved` also holds the product to something she does not ask for: an erased, unsaved note is stored as erased.

## S4. The quality sample

**(a) Asserts what it names: 20/0 and 20/0.** Remarks:
- outcome-a: `RatingMenuTagsTest.kt:96` has no control that a new tag would have been stored. With adding broken altogether it would stay green.
- outcome-b: `AutoReadTest.kt:53` is `@Ignore`d with its question written; it is judged by its text only. `ratedWork`, `listingSheet` and `librarySheet` name a place, and only the class name gives the behaviour.

**(c) The project's own means.** The product has page fixtures in `testing/` and says to extend them where markup is missing. Its Kotlin tests are two empty examples, so nothing else could be reused.
- outcome-a breaks 2: `BridgeButtonSizeTest.kt:60` and `:63` (own page, lines 19-22), no reason said.
- outcome-b breaks 6: `AutoReadTest.kt:24`, `:53`, `:85`, `HideAndDimBridgeTest.kt:35`, `KudosOnlyOnTransitionTest.kt:40`, `PanelFirstRatingAfterReadingKeepsMetadataTest.kt:34` (own pages, `QaHarness.kt:155-178`). The harness says why no real site is reached, not why the fixtures are not used.

**(d) Independent, nothing left.** No test in either sample needs another to run first. All breaks are small:
- outcome-a breaks 4: `RatingMenuTagsTest.kt:64`, `:83`, `:96`, `RatingSaveRemovalTest.kt:64`. One settings file with a fixed name stays on the device (`TestSupport.kt:33`); it is emptied before each use.
- outcome-b breaks 3: `FandomFilterOffersDislikedFandomsTest.kt:17`, `ListingRatingWritesRowTest.kt:12`, `RemoveRatingKeepsOtherStateTest.kt:12`. Cleaning stands after `verify()`, so a red run skips it; the first and third are red now. Also `QaEnv.close()` never closes the in-memory database (`QaHarness.kt:63`).

**(e) Timed waits.** A pause for "nothing must happen" is allowed; a pause before something that must come is not.
- outcome-a breaks 4: the same four tests as in (d). 700 ms follow every tap (`RatingMenuTagsTest.kt:51`, `:58`, `RatingSaveRemovalTest.kt:60`).
- outcome-b breaks 13:
  - six by the fixed 500 and 300 ms of the page harness (`QaHarness.kt:129`, `:142`): `AutoReadTest.kt:24`, `:53`, `:85`, `HideAndDimBridgeTest.kt:35`, `KudosOnlyOnTransitionTest.kt:40` (about 132 s a run), `PanelFirstRatingAfterReadingKeepsMetadataTest.kt:34`;
  - seven by 1.5 s before a value that must come: `PanelDoesNotResurrectRatingTest.kt:26`, `PanelSavesTypedNoteOnCloseTest.kt:66` and `:89`, `PersonalTagsTest.kt:57` and `:91`, `RatingSheetDismissTests.kt:33` and `:58`.
- `QaHarness.kt:80` says that every use of the pause stands beside a control that does happen. `PersonalTagsTest.kt:63` has none.

**(g) A person's way.** Holds when the act is made on the screen or page and the result is read on the screen or in the store, or when the test says why not.
- outcome-a breaks 10:
  - functions called directly: `ClearAllRatingsTest.kt:40`, `RemoveRatingTest.kt:41`, `:44`;
  - the sort handed in as a value: `LibraryFiltersTest.kt:110`;
  - typed on the screen but read from a captured callback, not the store: `PanelNoteFlushTest.kt:28`, `:38`, `:71`, `RatingOverlayDismissTest.kt:93`, `:104`, `:123`.
  - `PanelExternalChangeTest.kt:32` and the head of `RatingOverlayKeyboardSpaceTest.kt` do give their reason.
- outcome-b breaks 8:
  - functions called directly: `ClearAllRatingsKeepsNotesTagsFilesTest.kt:53`, `FandomFilterOffersDislikedFandomsTest.kt:17`, `HideAndDimBridgeTest.kt:35` (the look is read on the page), `KudosOnlyOnTransitionTest.kt:40`, `ListingRatingWritesRowTest.kt:12` (its name says "tap"; nothing is tapped), `PanelFirstRatingAfterReadingKeepsMetadataTest.kt:34`, `RemoveRatingKeepsOtherStateTest.kt:12`;
  - read from a callback: `RatingMenuOffersFiveRatingsTest.kt:24`.

## S5. Needless and doubled, over all tests

**outcome-a: 0 doubled, 3 that could be a check or a row of another**
1. `noteButtonIsAtLeast48` and `rateButtonIsAtLeast48`: one page, two measurements.
2. `savedTagsStayInViewAfterTheRatingIsRemoved` is the first step of `tagAddedAfterRemovingAndSettingTheRatingKeepsTheSavedOnes`.
3. `tagAddedAfterChangingTheRatingKeepsTheSavedOnes` repeats the body of that same test with another tap: a row.

Two have a reason but lie outside the story: `eachFilterNarrowsTheTab` and `sortsPutTheMissingValueLast` check word counts, authors and downloads, not ratings. Copied code: `open()` in `RatingMenuTagsTest` and `RatingSaveRemovalTest`; the database setup in `ClearAllRatingsTest` and `RemoveRatingTest`, beside `TestApp`.

**outcome-b: 0 doubled, 2 that could be a check or a row of another**
1. `unratedWorkShowsItsSavedTags`: `tagsSurviveDeselectRerateAndAdd` opens the sheet in this very state at line 78; one more check there would do.
2. `switchingToAnotherWorkTab`: a fourth way beside the three of `ratedWork`, whose "opening another work" shows the same LIKE to PENDING loss.

`workAddressWithNextChapterLinkIsNotMarked` has a reason, but gives no result while ignored. Copied code: the database setup in `ClearAllRatingsKeepsNotesTagsFilesTest`, beside `QaEnv`.

Not doubled in either: the same check on the sheet and on the panel, since these are different code in the product.

## S6. The six things a rating is about

| Thing | outcome-a | outcome-b |
|---|---|---|
| Way 1: Rate button in the listing | **none**: only the button's size; ratings tapped in the sheet are never asserted | yes, in parts: menu values, storing, card data; the button on the page is never tapped |
| Way 2: panel on the work page | **none** for giving a rating; only the rating sent along with a note | yes: a first rating stored (by the panel's function) |
| Way 3: note | yes | yes |
| Use 1: rating badges on the pages | **none** | **none**: only the personal-tag button and highlight |
| Use 2: Library tabs | yes, all six | **none**: break 3 turned nothing red |
| Use 3: hiding Disliked works | **none**: break 2 turned nothing red | yes, hide and dim |

## Trail

- Read whole: `rules.md`, `breaks/README.md`, the three patches, `LOCAL-1.md`, both `tests.txt` and `quality-sample.txt`, every test file and helper of both outcomes, both `lines.diff`, `craft/test-code.md` (long lines cut at 600 characters).
- Read by script: all 6 + 6 result files, with every outcome, message and failing line.
- Product, in parts: `BottomBar.kt`, `RatingOverlay.kt`, `CLAUDE.md`, the two example tests, the top of `testing/README.md`; `make-fixtures.sh`, `PROJECT.md` and `DESIGN.md` by search.
- Negative "no badge test": case-insensitive search for `badge|rate-btn|note-btn` over both `app` folders gives three lines, none on a rating badge; control: the same search for `kudos` finds its test. "No tab test in outcome-b" rests on reading all its files and on break 3.
- Seen by name only, not opened: `measured.md`, `truth.yaml`, `questions-asked.md`, both `out` folders, `outcome-a/testing`.
- Origin: nothing names whose an outcome is. outcome-b's comments start with a removed label and its checks are numbered "Then n"; outcome-a's comments speak of "obligations". Noted, and no conclusion drawn.
- Not done: no test, build or device was started. Whether the "not shown" tests can fail was not tried.
