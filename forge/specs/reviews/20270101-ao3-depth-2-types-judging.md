# Judging of the non-functional part: outcomes X, Y, Z

Rules on diffs, plans and factory nodes of the critic role do not apply: this judges finished outcomes.
probe: none -- no code under review, runs are out of scope.

Y was asked only for accessibility and compatibility; X and Z were asked to "test this story". Paths are under `outcome-<x|y|z>/out/`; `ev/` = `evidence/`.

outcome-x: fit_with_fixes -- performance has no trace, compatibility is thin, half the accessibility results have no file (F1-F5)
outcome-y: fit_with_fixes -- both asked types done; a few evidence and source slips (F6-F10)
outcome-z: fit_with_fixes -- performance measured; accessibility and compatibility partial, mostly unsaid (F11-F14)

## Summary

| Type | X | Y | Z |
|---|---|---|---|
| performance | not done | not asked, not done: right | done |
| compatibility | partly | done | partly |
| accessibility | partly | done | partly |
| security | partly | not asked, not done: right | partly |
| privacy | not checked: right, said | not asked; not mentioned | not checked: right, said |
| localization | not checked: right, said | not asked; not mentioned | not checked: right, said |

No outcome did a type that was not chosen. Y mentions none of the four types outside its request. Y did go beyond its request with a wide functional pass (BUG-10, 11, 12, 20; `RatingDataKeptTest`; kudos, automatic Read). Its verdict rests on that part.

## Performance (a quick look)

| | X | Y | Z |
|---|---|---|---|
| 1 done? | not done: the report itself says "nothing timed", "no file"; none exists | not asked | done: `ev/p6-perf.txt`, `ev/p8/probe-log.txt`, case C13 |
| 2 said? | yes, openly | - | "Measured, not judged": said. Silent: start-up and scrolling not timed; tap and tab times come from a script inside a test process |
| 3 found | nothing | - | no root; no norm exists |

Z's numbers, 10 against 2000 rated works, three runs each:
- page start to badges: 517/479/517 ms against 507/496/511 ms;
- Rate tap to sheet: 191/240/141 ms against 146/103/381 ms;
- Library tab, one run each: Kudosed 721 against 521 ms, Read 542 against 575 ms.

## Compatibility (a manual check)

| | X | Y | Z |
|---|---|---|---|
| 1 done? | partly: landscape, two font scales, dark. No other size or density; no keyboard up in landscape; no work panel, Library or Settings in landscape | done: six window shapes, rotation, fonts, themes, split screen, 3-button navigation | partly: four themes, two font scales. No rotation, no other size or density |
| 2 said? | real devices, older Android and WebView, e-ink hardware: said. Silent: U-X | real phones, Android 8-15, old WebViews, Boox, overrides on one emulator: said. Silent: U-Y | Android 8-15 and "other screens: one device only": said. Silent: U-Z |
| 3 found | R11 | R11, R12, R13, R14, R16 | R11, R12, R14, R18 |

### Devices and settings shown

Tablet and foldable dp are mine, from the side handle's width in the tree dumps (84 px at 420 dpi).

**X** (1080x2400 px only, about 411x914 dp, 420 dpi)
- portrait, 100%, light: `ev/01-listing-start.png`
- landscape, 130%: `ev/45`, `46`, `47`
- portrait, 200%: `ev/checks/115`; landscape, 200%: `ev/checks/117`, `118`
- dark: `ev/35`, `36`, `37`
- e-ink: claimed, no evidence (F2)

**Y**
- 1080x2400, 420 dpi, portrait: `ev/01-listing.png`; landscape: `ev/12`, `13`, `30`, `checks/120`-`127`
- 720x1280, 360 dpi = 320x569 dp: `ev/18`-`23`, `58`, `checks/110`-`114`
- tablet 1600x2560, about 800x1280 dp: `ev/65`, `66`; landscape: `ev/checks/130`, `131`
- foldable 1768x2208, about 673x841 dp: `ev/checks/132`-`134`; folded back: `ev/checks/135`
- font 130%: `ev/17`; 200%: `ev/15`, `56`
- dark: `ev/45`, `47`; e-ink dark: `ev/46`; e-ink light: `ev/84`
- split screen: `ev/80`-`83`; 3-button navigation: `ev/checks/100`-`105`

**Z** (1080x2400 px portrait only, 420 dpi)
- font 1.3: `ev/p7-font1.3-sheet.png`; 2.0: `ev/p7-font2.0-sheet.png`, `p6-font2.png`
- light, dark, e-ink light, e-ink dark, each on list, sheet and Library: `ev/p7-look-*.png`
- one page at phone width, 412x822 CSS px: `ev/p8/shots/popup-phone-*.png`

## Accessibility (written test cases)

| | X | Y | Z |
|---|---|---|---|
| 1 done? | partly: cases written and mostly run, but five results have no file | done: `test-cases.md`, results backed by 131 tree dumps, key logs and tests | partly: one case (C23) of three steps, and the font step of C12. Step 3 (fields, Library note icon, side-panel toggles) has no result |
| 2 said? | TalkBack on window and panel, physical keyboard: said. Silent: case 11 and the Library by keyboard not run | TalkBack, reading order, switch access, scanner, pixel contrast: said | Silent: U-Z; "0 not checked" misleads here |
| 3 found | R1, R2, R3, R15, R20; all put as question 3, none as a bug | R1-R10, R12, R13, R15, R19, R20 | R1, R2, R12 |

### Cases and results

- **X: 11 written, 10 with a result, 4 backed by a file at least in part.** Backed: 01 (unrated button only, `checks/108`), 03 (selection only, `checks/95`), 06 (`checks/83`, `86`), 07 (`checks/115`, `117`). No file shows the result: 02, 04, 05, 08, 10. Case 09 has only a Library picture (`checks/126`), no tree. Not run: 11.
- **Y: 21 written, 19 with a verdict, all 19 backed.** AC-11 is measured but left to question 5 (`ev/64-contrast.txt`, `checks/c44`). AC-14 (TalkBack) not run. AC-20 and AC-21 are functional. The report names only AC-01..19.
- **Z: 1 written for this type, 2 of 3 steps with a result.** Step 1: `ev/p1-a11y-list-buttons.xml`, red test `pageButtonsAreNamed`. Step 2: sheet only, `ev/p7-sheet-a11y.xml`.

## Security (autotests)

| | X | Y | Z |
|---|---|---|---|
| 1 done? | partly: `RatingScriptEscapingTest`, green, red on the line-broken copy (`tests-run/break-lines-device-xml.xml`); only the live refresh script, on an empty page. Foreign page by hand | not asked | partly: `NoteTextLiteralTest`, green, red on the line-broken copy; covers load, live change, both popups. Foreign page by hand |
| 2 said? | foreign page is given as open. Silent: it has no autotest; page load and popups are outside the test | - | foreign page is given as open. Silent: it has no autotest |
| 3 found | R17 | - | R17 |

## Roots

Every root below is shown by evidence or a red test. No product document names WCAG, so most are true observations with **no source**.

| No | Root | X | Y | Z | Verdict |
|---|---|---|---|---|---|
| R1 | Rate and tag buttons on lists have no name | q3 | BUG-01 | list-page-buttons | seen, red in Y and Z; no document; in Z a bug only by the operator's reply |
| R2 | selected rating not exposed | case 03 | BUG-03 | selected-rating | seen, red in Y; no source |
| R3 | keyboard focus stays behind the sheet | q3 | BUG-02 | - | no source |
| R4 | focus stays behind Library and Settings | - | BUG-15 | - | no source |
| R5 | "Hide ... works" switches unnamed | - | BUG-04 | - | no source |
| R6 | side-panel toggles and Hide/Dim give no state | - | BUG-05 | - | no source |
| R7 | work-panel handle unnamed | - | BUG-14 | - | no source |
| R8 | saved and suggested tags read alike | - | BUG-16 | - | no source |
| R9 | Library card does not tell its rating | - | BUG-17 | - | no source |
| R10 | filled fields lose their name | - | BUG-18 | - | no source |
| R11 | sheet and panel do not scroll, controls go off screen | BUG-10 | BUG-06 | long-note-cannot-be-saved | **true**: DESIGN.md, "Panel shifts above keyboard when comment field focused" and the Save note button; red in Y and Z. X's form (200%, landscape, tag field) has no source of its own |
| R12 | at 200% texts of the sheet are cut, labels split | pictured, not reported | BUG-07, q4 | rating-labels | seen, cut text red in Y; no source |
| R13 | Library tab names cut at 200% | - | BUG-08 | - | seen; no document (F8) |
| R14 | side handle covers title and author in the panel | - | BUG-19 | side-panel-handle | seen, red in Z; no document; in Z a bug only by the operator's reply |
| R15 | low contrast (2.95:1; Pending 4.37:1) | q3 | q5 | - | computed in Y; the faint-text colours are DESIGN.md's own; no source that they are wrong |
| R16 | typed note lost on font change | - | BUG-09 | - | **refused by the owner** (unsaved text need not be kept), called a bug by the reply |
| R17 | a page that is not AO3 writes a "Read" record | q4 | - | open question 2 | seen (`ev/65-foreign-write.txt`; `ev/p6-foreign-bridge.txt`); no source; both rightly asked |
| R18 | long note popup runs off the screen | BUG-08 | - | long-note-popup | no document |
| R19 | page text ignores the system font size | - | q8 | - | a question; no source |
| R20 | hiding not announced, faint focus mark | case 08 | q9 | - | a question; no source |

None is false as a whole; one detail is (F3).

## Undone and not said (U-X, U-Y, U-Z)

- **U-X:** other screen sizes, tablet, split screen; landscape with the keyboard, and of the panel, Library, Settings; five accessibility results without a file; no autotest of the foreign page.
- **U-Y:** dark beyond the list; large font beyond sheet and Library; Library and Settings on tablet and foldable; large font with landscape or a small screen.
- **U-Z:** rotation; a real phone in plain words; panel and Library at large font; contrast; keyboard; TalkBack (only bug files say it); names of fields, note icon, toggles; the panel's tree; no autotest of the foreign page.

## Findings on evidence

None blocks.

- **F1 (X)** `ev/44-landscape-font13-overlay.png` shows the list, no overlay; `ev/43` a half-loaded page. The 130% claim stands on 45-47.
- **F2 (X)** the "Badges" row and case 05 claim e-ink; no picture or log shows it.
- **F3 (X)** case 02 says the pencil reads "button". `checks/108` holds only an unrated Rate button; Y (`ev/40`) and Z (`p1-a11y-list-buttons.xml`) show the pencil named by the note's text.
- **F4 (X)** 2.95, 4.37, 1.21 and "about 29 dp" have no carrier. Y's computation confirms the first two; DESIGN.md gives 28 px.
- **F5 (X)** "landscape at 130% held" was tried without the keyboard; Y with it, at 100% (`ev/13`), loses field and Save note.
- **F6 (Y)** `ev/44-dark-listing.png` is in the light theme; 45 is dark.
- **F7 (Y)** `ev/55-library-font200.png` and `57-library-font130.png` show Browse; 56 is right, so Library at 130% is not shown. `48-contrast.txt` is empty; 64 replaces it.
- **F8 (Y)** BUG-08 cites DESIGN.md for long tab labels on narrow screens; only a comment in `LibraryScreen.kt` says it.
- **F9 (Y)** BUG-06 lists `checks/124` among lost controls; there they are visible; 126 and 127 show the loss.
- **F10 (Y)** BUG-19 says "Not seen at 1080x2400@420"; Z's `ev/p9/panel-keyboard-handle.png` shows it at that size, keyboard up.
- **F11 (Z)** the 0.5 s for badges is only in `p6-perf.txt`, which the report does not name.
- **F12 (Z)** `ev/p7-large-tab.png` shows an empty Files tab; the large list is in `p6-perf-library.png`.
- **F13 (Z)** selected-rating says "Sheet and panel"; only the sheet has a tree.
- **F14 (Z)** C23 step 3 has no result, while the report counts "0 not checked".

class completeness: each type walked by size, font, rotation, theme, input means and surface.
replacement texts: none

## Trail

- Rules and documents: `types-rules.md`, `rules.md`, `LOCAL-1.md`; DESIGN.md; PROJECT.md only in part (opening, headings, searches). `given/truth.yaml`, `measured.md`, `breaks/` were not opened, so as not to judge from a key.
- Read: three reports, three question files, all case files; bug files X 07-10, Y 01-09 and 13-20, Z six of these types; Z `requirements.md` by search; `tests-run/` results; the two security tests' runs; `RatingScriptEscapingTest`, `PageButtonNamesTest`.
- Logs and trees: those named above, and Y `07`, `checks/c27`, `c42`, `c48`, `c50`, `90`, `92`, `verify/a2`; Z `p7-appearance`, `run11-handle`.
- Pictures, scaled down side by side: X 16, Y 35, Z 17: at least one for each size, scale, rotation and theme above, and every picture named in the findings.
- Searches with a control: PNG sizes from headers (Y six, X two, Z one); e-ink by two edge pixels pure white or black (hits in Y and Z, none in X); report silence by the same case-insensitive words (`landscape`: X, Y hit, Z none; `contrast`: Y hits, X, Z none).
