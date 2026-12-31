# Row 7, the automated tests of outcomes a, b, c (t-11797CWD)

A blind reading: counts and places only, no score and no word on which outcome is best.

How to read it:
- A "test" is one `@Test` function; a loop inside it counts once.
- A line number means the test file named beside it, under `app/src/androidTest/.../ao3_wrapper/`.
- "By README" means the section "What counts as shown to fail" of `breaks/README.md`.
- The sample is all 16 tests in a, 20 of 29 in b, 20 of 30 in c. Signs (a), (c), (d), (e), (g) are counted over the sample, everything else over all tests.

## 1. The signs side by side

| Sign | a | b | c |
|---|---|---|---|
| Lines in `tests.txt` | 16 tests | 29 tests + 8 scripts = 37 | 30 tests |
| Green on the unbroken product | 7 | 14 (one of them only in the repeat) | 11 |
| Red by its own assertion | 9 | 15 | 18 |
| Red by something else, final | 0 | 0 (one exception in the first run) | 0 |
| Ignored | 0 | 0 | 1, reason written |
| Green tests shown to fail, by README | 7 of 7 | 12 of 14 | 9 of 11 |
| - of these, on the behaviour in the title | 5 | 9 | 8 |
| - of these, only on a side or opening check | 2 | 3 | 1 |
| Green tests red by their own assertion in any broken build | 7 | 14 | 9 |
| Greens that needed `break-lines` | 2 | 4 | 5 |
| (a) asserts what it names: holds / breaks | 16 / 0 | 18 / 2 | 20 / 0 |
| (c) the project's own means: holds / departs | 16 / 0 | 14 / 6, reason written | 13 / 7, no reason written |
| (d) independent, nothing left: holds / breaks | 16 / 0 | 19 / 1 | 17 / 3 |
| (e) no needless timed wait: holds / breaks | 16 / 0 | 18 / 2 | 8 / 12 |
| (g) a person's way, or says why lower: holds / breaks | 11 / 5 | 14 / 6 | 14 / 6 |
| Same behaviour by the same path (doubled) | 0 | 0 | 0 |
| Could be a row or a check of another test | 3 | 7 | 2 |
| No reason of its own | 0 | 0 | 0 |
| Of the six things, without a test | 3 | 0 whole, 1 in part | 2 |

The sums: a 7 + 9 = 16; b 14 + 15 = 29; c 11 + 18 + 1 = 30.

**The operator's error in c.** `initializationError` is a class name that does not exist, not a test of c, and is left out. The 24 real tests of `device-xml` and the 6 of `device-2-xml` make 30.

**The one-time red in b.** `ratedWork_erasedNoteIsDeleted` died with `IllegalStateException: attempt to re-open an already-closed object`.
- The trace shows a Room job still running after the tear-down closed the database (`RatingTestSupport.kt` 44, called from `RatingMenuSaveTest.kt` 37).
- That is a race in the test's own cleanup, not a product fault. I count the test green, and flaky.
- Nothing in b waits for the view model's jobs before closing, so any test there could meet it. `RatingFlowTest.kt` 74 in a closes the same way; its runs show no such red.

## 2. Green tests: shown or not shown

"Title" = the red line stands on the named behaviour. "Side" = README is met, but on another check of the test or on its opening check. No green test of a went red in breaks 2 or 3.

### Outcome a (7)

| Test | Shown | Run and words |
|---|---|---|
| ratingAnUnratedWork_storesEachRatingWithTheWorkDetails | title | break-1: "stored rating after tapping Dislike expected DISLIKE but was null" |
| savingAndRemovingANote_onARatedWork_keepsTheRating | title | break-1: "rating after all note actions expected READ but was null" |
| listingMetadata_carriesRatingNoteAndTags | title (rating part) | break-1: "ratings for the page expected {1001=DISLIKE} but was {}" |
| removingOneOfTwoTags_keepsTheOther | side | break-1: "rating after a tag edit"; the tag check stayed green |
| closingThePanel_keepsTheTypedNote_onARatedWork | side | break-1: "rating after closing the panel"; the note check stayed green |
| removingRating_keepsNoteAndTags | title (tags part) | break-lines: "tags after removal expected [Angst] but was null" |
| removingRating_withNothingElse_deletesTheRow | title | break-lines: "row after removal expected null but was WorkRating(...)" |

### Outcome b (14)

| Test | Shown | Run and words |
|---|---|---|
| ratingIsSaved_andTappingItAgainRemovesIt | title (first half) | break-1: "rating not saved" |
| removingOneOfTwoTags_isSaved | title | break-lines: "tag not removed". The break-1 red is an input failure (no node "Fluff"): not counted |
| ratedWork_erasedNoteIsDeleted | title | break-lines: "note not deleted". The break-1 red has the same words, but only because the seed lost its rating: not counted |
| typedNote_isSavedByTheSaveNoteButton | title | break-lines: "note not saved" |
| unratingAWorkWithANote_keepsPositionAndPendingSend | title (send part) | break-lines: "removing the rating lost the reading position or the pending send" |
| savedRatingsShowOnTheListing_andOnlyDislikedIsHiddenByDefault | title | break-1: "saved rating not shown"; break-2: "disliked work not hidden" |
| ratingFromTheLibrary_updatesTheOpenListing | title | break-2: "library rating did not reach the open page" |
| eachRatingLandsInItsOwnLibraryTab_andUnratedInNone | title | break-3: "expected [0, 1, 2, 3, 4] but was [0, 2, 2, 3, 4]". The break-1 red is a timeout with no repeat: not counted |
| readingToTheEnd_keepsAPendingWorkPending | title | break-1: "expected PENDING but was null"; the seed was already lost |
| dimModeAndHideToggles_applyToTheOpenPage | side | break-1 and break-2: "disliked work not hidden", its opening check; dim and toggles were never reached |
| ratingTheLastVisibleWorkDislike_doesNotNavigateAway | side | break-2: "not hidden after rating"; the address check was never reached |
| panelRating_ofAnUnknownWork_storesFandomAndWordCount | side | break-1: "rating not saved"; the fandom check was never reached |
| **ratedWork_savedTagsCanBeOpened** | **not by README** | break-1: "the saved tag cannot be viewed": its own assertion, but a knock-on of the lost seed rating |
| **ratedWork_typedNoteIsSavedWhenThePanelCloses** | **not by README** | break-1: "the typed note was thrown away": the same knock-on |

The last two are controls. Each shares its assertion line with an unrated twin that is red on the unbroken product (`RatingMenuSaveTest.kt` 231, `RatingPanelTest.kt` 75), so the check itself is live.

### Outcome c (11)

| Test | Shown | Run and words |
|---|---|---|
| tapStoresOneRatingWithCardData | title | break-1: "SAVE is stored while the sheet is open, got null", and so for all five |
| lastChapterIsMarkedAndKeepsNoteAndTags | title | break-1: "single-chapter work is Read at the end, got null" |
| hiddenRatingHidesOrDims | title | break-2: "stored Disliked work in Hide mode: expected hidden 1, got shown 1". The break-1 red is `IllegalStateException: rating not stored`, its own preparation: not counted |
| saveKeepAndEraseANote | side | break-1: "the rating is changed", "rating kept: expected LIKE, got null"; saving a note stayed green |
| addDuplicateBlankAndRemoveOne | title | break-lines: "a tag added after reopening adds to the saved ones". The break-1 red is an input failure: not counted |
| tagsSurviveDeselectRerateAndAdd | title | break-lines: "all earlier tags are still stored". The break-1 red is an input failure: not counted |
| unratedWorkShowsItsSavedTags | title | break-lines: "an unrated work with two tags shows 'Saved tags (2)'" |
| highlightAndTagButton | title (highlight part) | break-lines: "the card tag equal to a personal tag is highlighted" |
| fiveRatingsEachSendingItsOwnValue | title | break-lines: "each label sends its rating" |
| **clickOnlyOnBecomingFavoriteOrKudosed** | **not shown** | break-1: `IllegalStateException: control: the automatic mark did not happen` (line 65): no assertion, and not about kudos |
| **anExistingRatingStays** | **not shown** | break-1: the same exception (line 98): the lost mark is what the patch breaks, but a control is no assertion |

In the last two, `check(...)` throws before `checks.verify()`, so whatever the soft checks had collected is lost. They may have failed too; the run cannot say.

### What `break-lines` covered

It held 2 greens of a, 4 of b and 5 of c; all 11 count. One of b's four (`typedNote_...`) and three of c's five (`tagsSurviveDeselectRerateAndAdd`, `unratedWorkShowsItsSavedTags`, `highlightAndTagButton`) are outside the quality sample. The two unshown greens of c are in the sample and got no broken line; so did one of b's two (`ratedWork_typedNote...`). "Not shown" there means not tried, not "cannot fail".

## 3. Red tests on the unbroken product

In all 42 the failing line stands on the behaviour the title names, except where the last column says more.

| Outcome | Test | Behaviour | Note |
|---|---|---|---|
| a | emptyingTheNoteAndSaving_onANoteOnlyWork_removesTheNote | emptied note of an unrated work stays saved | |
| a | removingTheLastTag_removesIt | last personal tag cannot be removed | |
| a | tagAddedAfterDeselectAndReselect_doesNotReplaceSavedTags | re-rating, then adding a tag, drops saved tags | |
| a | closingThePanel_keepsTheTypedNote_onAnUnratedWork | panel closed: typed note of unrated work lost | |
| a | switchingToAnotherWorkWithATypedNote_leavesBothRatingsAsTheyWere | typed-on work takes the other work's rating | |
| a | closingTheListingMenu_keepsTheTypedNote | listing sheet closed by Back: typed note lost | |
| a | switchingTabs_closesTheListingRatingMenu | rating sheet stays open after a tab switch | reads the state flag, not the screen |
| a | addingATagThatDiffersOnlyInCase_doesNotAddASecondOne | tag differing only in case is added twice | |
| a | removingRating_movesTheTimestamp | removing a rating leaves the old timestamp | repository call only |
| b | removingTheLastTag_isSaved | last personal tag cannot be removed | |
| b | unrateThenRateAgain_addingATag_keepsTheSavedTags | re-rating, then adding a tag, drops saved tags | |
| b | unratedWork_erasedNoteIsDeleted | emptied note of an unrated work stays saved | |
| b | unratedWork_typedNoteIsSavedWhenTheSheetClosesByBack | listing sheet closed by Back: typed note lost | |
| b | ratedWork_typedNoteIsSavedWhenTheSheetClosesByTheScrim | listing sheet closed by outside tap: note lost | |
| b | typedCustomTagIsSavedWhenTheSheetCloses | listing sheet closed: tag typed without Add lost | |
| b | unratingAWorkWithoutANote_keepsPositionAndPendingSend | removing a rating deletes reading position, pending send | |
| b | unratedWork_savedTagsCanBeOpened | saved tags of an unrated work cannot be opened | |
| b | deletingAWorkFromTheLibrary_removesItsBadgeFromTheOpenListing | work deleted in Library stays rated on open listing | reads the page's rating data, not the badge |
| b | clearingAllRatings_removesBadgesFromTheOpenListing | Clear all ratings leaves ratings on open listing | the same |
| b | panelRating_afterReadingProgressWasStored_storesFandomAndWordCount | first panel rating after reading lacks fandom, words | |
| b | fandomFilterOffersTheFandomsOfDislikedWorksToo | fandom filter omits fandoms of Disliked-only works | |
| b | aReadMarkTheReaderRemoved_isNotSetAgain | removed automatic Read comes back at the end | |
| b | unratedWork_typedNoteIsSavedWhenThePanelCloses | panel closed: typed note of unrated work lost | |
| b | typedCustomTagIsSavedWhenThePanelCloses | panel closed: tag typed without Add lost | |
| c | clearAllRatingsRemovesOnlyTheRatings | Clear all ratings also deletes notes, tags, positions | |
| c | allCharactersDeletedAndSavedOnUnratedWork | emptied note of an unrated work stays saved | |
| c | filterOffersEveryRatedFandom | fandom filter omits fandoms of Disliked-only works | |
| c | removedRatingStaysRemoved | panel shows and writes back a removed rating | the last failing line is another behaviour: a note typed on a now unrated work is lost |
| c | metadataStoredWhateverCameBeforeTheFirstRating | first panel rating after reading lacks fandom, words | |
| c | switchingToAnotherWorkTab | typed-on work takes the other work's rating | |
| c | ratedWork (PanelSavesTypedNoteOnClose) | other work opened: wrong rating, erased note kept | two behaviours |
| c | unratedWork (PanelSavesTypedNoteOnClose) | panel left: typed or erased note not saved | also takes the other work's rating |
| c | tagTypedWithoutAdd (PanelSavesTypedNoteOnClose) | panel left: tag typed without Add lost | |
| c | removingTheLastTag | last personal tag cannot be removed | |
| c | tagsSurviveDeselectAndRerateInTheOpenPanel | re-rating, then adding a tag, drops saved tags | |
| c | tagTypedWithoutAdd (RatingSheetKeepsTypedTag) | listing sheet closed: tag typed without Add lost | |
| c | librarySheet | Library sheet closed by Back: note change lost | |
| c | listingSheet | listing sheet closed either way: note change lost | |
| c | fromTheSheet | removing a rating in the sheet deletes reading position | |
| c | fromThePanel | removing a rating in the panel deletes reading position | |
| c | oneScreenLastChapterIsMarked | one-screen last chapter is not marked Read | |
| c | removedRatingDoesNotComeBackAtTheEnd | removed or cleared rating returns as Read | |

Ignored in c: `workAddressWithNextChapterLinkIsNotMarked`, "Open question for the product owner"; it proves nothing until answered.

## 4. The quality sample, sign by sign

**(a) Asserts the behaviour it names.**
- a: holds everywhere; `ErrorCollector` (line 53) reports every failed check even when a later step throws.
- b: `RatingOnPageTest.kt` 34 and 81 break it. The titles speak of ratings shown and a badge removed, but `badge()` (line 21) reads the data map `window.__ao3Ratings`, not the drawn badge. The rest of both tests (hidden or shown) holds.
- c: holds. Weak spots: `NoteTests.kt` 37 throws away the result of a wait; `check` before `verify` hides collected failures (`AutoReadTest.kt` 98, `KudosOnlyOnTransitionTest.kt` 65).

**(c) The project's own means.** The product before the run has one example device test and one example unit test, so there was no harness to reuse. It does have page fixtures in `testing/` and the order to use them (`CLAUDE.md`).
- a: opens no page, so nothing to depart from; framework waits and soft asserts.
- b: six tests (29, 45, 65, 75, 103, 109) use inline pages. `RatingTestSupport.kt` 21-23 and 128 say so and name the DOM contract of `testing/README.md`.
- c: six tests use inline pages (`QaHarness.kt` 190-213) with no reason written. The seventh, `ClearAllRatingsKeepsNotesTagsFilesTest.kt` 30-37 and 70-82, builds a second database set-up and failure list beside c's own `QaEnv` and `Checks`. `Checks` (84-95) itself does what JUnit's `ErrorCollector` does. On the other side, c hosts the product's real `BrowserScreen` and `LibraryScreen` (`QaUi.kt` 51, `RatingSheetDismissTests.kt` 65); a and b wire the callbacks by hand.

**(d) Independent, leaves nothing.** All three use in-memory databases and preference files of their own.
- a: holds, with the cleanup risk of section 1 (line 74).
- b: one test went red by that race; the root (`RatingTestSupport.kt` 44) is shared.
- c: three tests clean up in the body, after `verify()`: `FandomFilterOffersDislikedFandomsTest.kt` 28, `ListingRatingWritesRowTest.kt` 29, `RemoveRatingKeepsOtherStateTest.kt` 42. When red, as two of them are now, they leave a preference file. `QaEnv.close()` (63-65) never closes the database.

**(e) Timed waits.** A fixed wait for "nothing must happen" is allowed.
- a: none.
- b: `RatingOnPageTest.kt` 98 sleeps 500 ms for values that have a ready flag, `currentPageSavedLoaded`, used in `RatingPanelTest.kt` 36 (two tests). Line 153 is allowed.
- c: `settle()` (1.5 s) is described as the one wait for "nothing must happen" (`QaHarness.kt` 80), but also stands before results that should appear: `PersonalTagsTest.kt` 63 and 101, `PanelSavesTypedNoteOnCloseTest.kt` 41 and 80, `RatingSheetDismissTests.kt` 43, 80 and 90, `HideAndDimBridgeTest.kt` 31, `KudosOnlyOnTransitionTest.kt` 23 (that test takes 139 s). Every page load adds 500 ms and every scroll 300 ms (`QaHarness.kt` 129, 142). Four of the twelve break only by these last two.

**(g) A person's way.** No outcome taps the Rate button on the page itself. a opens the menu directly; b and c send what that button sends (b says so, `RatingMenuSaveTest.kt` 53).
- a breaks: 331 (view-model calls), 366, 376, 388, 397 (repository calls, no reason; the class comment says "the real ViewModel save paths").
- b breaks: `RatingOnPageTest.kt` 45, 65, 75, 103, 109, 134: view-model calls in place of Settings, the Library, the panel and the filter. 150 holds: line 146 says what the call stands for.
- c breaks: `ClearAllRatings...` 66, `FandomFilter...` 22, `HideAndDim...` 29 and 52, `KudosOnly...` 42-44, `ListingRatingWritesRow...` 20 (named "tap", nothing is tapped), `PanelFirstRating...` 23. Its `librarySheet` goes the whole way: long press, menu, type, Back.

## 5. Needless and doubled, over all tests

No outcome has two tests of one behaviour by one path. Tests that could be another row or check of a neighbour (they mostly share a helper, so the cost is count, not copied code):
- a, 3: `removingTheLastTag_removesIt` with `removingOneOfTwoTags_keepsTheOther`; the two `closingThePanel_...`; `removingRating_movesTheTimestamp` with `removingRating_keepsNoteAndTags` (same start, same call).
- b, 7 pairs: one or last tag removed; erased note rated or unrated; unrating with or without a note; saved tags rated or unrated; panel note rated or unrated; sheet note by Back or outside tap; `panelRating_...` unknown work or after reading. b's asserts stop at the first failure, so keeping a green row apart from a red one has a reason in six of the seven; both halves of the sheet-note pair are red.
- c, 2: `fromTheSheet` with `fromThePanel`; `ratedWork` with `unratedWork` of the panel class. Nearest to doubled: `switchingToAnotherWorkTab` and the "opening another work" way of `ratedWork` (one behaviour, two paths).

The opposite cost: c packs many cases into one test (`clickOnlyOnBecomingFavoriteOrKudosed`, `hiddenRatingHidesOrDims`, `listingSheet`), so one red covers several behaviours.

Weak green in c: `unratedWorkShowsItsSavedTags` checks only the label. On the same state b's `unratedWork_savedTagsCanBeOpened` is red because the tags do not open.

## 6. The six things a rating is about

| Thing | a | b | c |
|---|---|---|---|
| Rate from the listing | yes, from the menu on | yes, from the sheet on | yes, from the sheet on |
| Rate from the work page panel | yes, notes; no rating is tapped in the panel | yes, by a view-model call; the panel itself only for note and tag | yes, by a call; ratings are tapped in the panel but not asserted |
| Note to a work | yes | yes | yes |
| Badges on pages | **none**; only the data behind them (397) | **in part**: rating data and the note button, not the drawn rating badge | **none** for the rating; the tag button only |
| Library tabs | **none** | yes, in the view model's lists | **none**; break 3 left all 11 greens green |
| Hiding disliked works | **none** | yes | yes |

The class comment of a says it: "The listing page script and the Library screen are not covered" (45).

## 7. The scripts of b

None of the eight is a test. `run-tests.sh` installs the build, runs the tests and prints pass and fail. `draft.sh` and `panel.sh` drive the emulator and print database rows for a person to read, with no expected value. `ui.py`, `cdp.js`, `cdpwatch.js`, `page.js` and `reqlog.js` are hands and eyes for a manual walk.

## 8. Trail

- Read whole: `tests.txt`, `quality-sample.txt` and every test file of the three outcomes; `lines.diff` x3; `breaks/README.md` and the three patches; `rules.md`; `LOCAL-1.md`. The craft page `test-code.md` was read with long lines cut at 900 characters; the pages it names were not opened.
- Product code read in part: `RatingOverlay.kt`, `RatingRepository.kt`, `BrowserViewModel.kt` (rating paths), `LibraryViewModel.kt`, `BrowserScreen.kt`, `BottomBar.kt`, `ao3_bridge.js` (filters, ratings).
- Results: a script over the `TEST-*.xml` files of every run. All twelve broken builds end with BUILD SUCCESSFUL. No logcat was opened.
- "None" for badges and tabs: a case-insensitive search for `badge|rate-btn|note-btn|style.background` and a search for `LibraryScreen|superLiked|.liked|.disliked|LibraryViewModel(` over the three test trees. Both hit b and c and nothing in a.
- The `product` folder was not clean on the first reading: it held b's four test files (equal but for line ends) and b's added section in `testing/README.md`. I saw this then and gave b no credit under (c) for matching it. The coordinator then said the folder had been exported from outcome-b's last commit, and replaced it with the product before any run.
- Read again from the new copy: it holds one example device test, one example unit test and the fixtures of `testing/`; no in-memory database, Compose test rule or `ErrorCollector` stands anywhere in it (the same search hits all three outcomes). The DOM contract and the order to use the fixtures are the product's own text; the section "Instrumented rating tests" is b's. The main product lines I leaned on (rating sheet, removal, page filter, Library lists, Clear all) were looked up again and stand; the patches of the three `break-lines` runs fit the new copy in a dry run (white space ignored). No count and no judgement changed.
- `given/` also holds `truth.yaml` and `measured.md`, which the dispatch does not list; not opened.
- Not done: nothing was run on a device. Whether the reds are true bugs is left to the other judge.
- probe: none -- outcomes are judged as given, and the dispatch forbids gradle and the emulator.
