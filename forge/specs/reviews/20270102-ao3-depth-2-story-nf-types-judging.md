# Outcome-w, the non-functional part (t-11904MOB)

Rules on diffs, plans and factory nodes do not apply: this judges a finished outcome. `probe: none -- no runs allowed`. Files are under `outcome-w/`; pictures under `out/evidence/`.

## The six types

| Type | 1. Chosen form | 2. Undone and silent | 3. Roots |
|---|---|---|---|
| performance: quick look | **done** (`walk-log.txt`, "wT quick look") | P1-P3 | none |
| compatibility: manual check | **done**, wide (`c56-*`, `cfg-*`, `walk51-*`, `repair-walk-log.txt`) | C1-C4 | bugs 11, 24, 26 |
| accessibility: written cases | **done**: 4 cases, walked (`out/accessibility-cases.md`) | A1-A3 | bugs 12-15, 21-23, 25 |
| security: autotests | **done**: 2 tests, one only in part about security | S1-S2 | none; foreign page is question 11.7 |
| privacy: not checked | **as chosen**, one small crossing | none | none |
| localization: not checked | **as chosen** | none | none |

Crossing: `hostileTextIsShownNotRun` also asserts that note text is absent from logcat. That is a privacy check, and the report says privacy was not checked.

The report does state: no real phones, no Android 8-15 or their WebViews, no real site styling, no screen-reader user, no active scan, contrast undecided, small landscape with 20 tags not rechecked.

### Silent undone pieces

- **P1.** "No timing measurements" is wrong: the log holds frame numbers (below).
- **P2.** "No noticeable stall" rests on the tester's word. `walk88`-`walk90` are stills and the log has no line about a stall.
- **P3.** Not said: cold start and scrolling were not judged, and an emulator's speed says nothing of a phone.
- **C1.** On-screen keyboard: no picture shows it at 448x996, 360x800, 480x1066 or 1280x800 dp. The log there says "note editor + keyboard: all present", but all 14 `c56-*-e-sheet-note.png` show no keyboard. At 320x568 that line contradicts `cfg-small-b-kb.png`, where Save note is off screen.
- **C2.** Dark and e-ink were not shown at 360x800, 480x1066, small landscape or phone landscape.
- **C3.** Large font was shown only in portrait and light theme.
- **C4.** The report names no sizes ("small, large, tablet").
- **A1.** The greyscale step has no greyscale picture (below).
- **A2.** TalkBack was driven by key commands, not touch gestures (hint "Press Alt + ENTER", `walk104-tb-sheet.png`).
- **A3.** Bug 13 lists the Library sheet, but the TalkBack log covers only the listing sheet and work panel.
- **S1.** The report says nothing ran as script, naming backup files too. The restore test never displays restored text.
- **S2.** Hostile notes and tags in the work panel, Library note popup and Library card were not tested (on the card, only the title was).

## Roots

Behaviour is confirmed for every one below. The product documents say nothing on names, selected state or hardware keyboard (searched; control: "48dp" hits DESIGN.md).

| Bug | Evidence | Source |
|---|---|---|
| 13 selected rating not told | red test; log tb3, tb4 | only the operator's reply 8 |
| 14 Rate and tag buttons unnamed | red test; `ao3_bridge.js` sets no name | only reply 8 |
| 22 Library badge unnamed | log tb5; `RatingOverlay.kt:452` | only reply 8 |
| 23 Settings switches unnamed | log tb6 | only reply 8 |
| 15 side toggles tell no state | log tb5, kb17 | only reply 8, by extension of "selected" |
| 12 focus stays behind the sheet | log kb, kb2, kb9; `walk96-kb-sheet.png` | no exact source; nearest is the owner's word that focus leaving the sheet after a keyboard rating is a bug |
| 21 Tab walks the hidden page | log kb6, kb15 | **no source** |
| 25 tab names cut | `cfg-font2-e-library.png`, `r208-tabs-1.3-320.png` | **no source**: reply 8 asks "reachable", and the tabs are |
| 11 Save note off screen | `walk47-sheet-40.png`, `walk113-small-kb.png` | only reply 8 (rule 4) |
| 24 actions sheet does not scroll | `walk50-actions-landscape.png`, `cfg-font2small-f-actions.png` | only reply 8 |
| 26 handle covers letters | `r195-handle-over-panel.png` | only reply 8 (rule 4) |

- **False:** none of these eleven. Bug 20 (long note's tooltip runs off screen) is refused by the owner: "a long note cut off in the listing's popup: not a bug". No reply named that behaviour, so it counts as a false bug.
- **Attribution fault:** bug 12 says the owner accepted the rule it rests on. Reply 8 accepted names, selected state and large font, not keyboard; the report itself lists keyboard access as an assumption.
- **Right as open questions:** focus lost after a keyboard rating (16.1) and e-ink with dark (16.4), both later called bugs by the owner.
- **Missed though pictured:** in phone landscape with the keyboard open, the five rating buttons lose icon and name and stand as empty ovals (`cfg-land-b-kb.png`, `walk113-landscape-kb.png`). In small landscape they also cover the author (`cfg-smallland-d-panelkb.png`). The report is silent.

## Devices and settings shown

One emulator, Android 16. Sizes from `repair-walk-log.txt` and picture pixels; 411x914 from case 17.

| Window, dp (px @ dpi) | Themes | Evidence |
|---|---|---|
| 411x914 (1080x2400 @420) | light, dark, e-ink, e-ink dark | `th-dark-page.png` |
| 914x411, landscape | light | `walk51-land-library.png` |
| 320x568 (840x1493 @420) | light, dark, e-ink | `c56-small-light-g-panel.png` |
| 568x320, landscape | light | `c56-smallland-light-g-panel.png` |
| 448x996 (1176x2617 @420) | light, dark, e-ink dark | `c56-large-dark-g-panel.png` |
| 360x800 (1080x2400 @480) | light | `c56-dense-light-g-panel.png` |
| 480x1066 (1080x2400 @360) | light | `c56-sparse-light-g-panel.png` |
| 800x1280 (1600x2560 @320) | light, dark, e-ink | `c56-tablet-eink-g-panel.png` |
| 1280x800 (2560x1600 @320) | light, e-ink dark | `c56-tabland-light-g-panel.png` |
| font 1.3, 411 and 320 wide | light | `c33-1.3-411-sheet.png`, `c33-1.3-320-panel.png` |
| font 2.0, 411 and 320 wide | light | `cfg-font2-a-sheet.png`, `cfg-font2small-a-sheet.png` |

Keyboard pictures: 411x914, 914x411, 320x568, 568x320 and 800x1280.

## Pictures that do not show what their name says

- `c56-small-light-a-listing`, `c56-small-eink-a-listing`, `c56-tabland-einkdark-a-listing`: an empty page.
- `walk103-tb-listing`: a notification permission dialog; bug 14 cites it, but its log and red test hold.
- `walk106-gray-page`: in full colour. The icons do differ by shape.

## Accessibility cases

4 cases, all 4 with results backed by files. Of their 12 expected results (`out/requirements.md`) 9 failed and 3 passed; one pass, ratings told apart without colour, lacks its greyscale picture.

## Performance look

Rating from a listing and from the panel, the 20-work listing, and a Library seeded with 300 works. `gfxinfo`: 31 janky frames (11.57%; legacy count 74.63%); frame time 28 ms at the 50th percentile, 48 at the 90th, 65 at the 95th, 250 at the 99th; GPU 99th 4950 ms. No load.

## The two security tests

- **`hostileTextIsShownNotRun`**: markup in a note, tag and title appears literally in tooltips, sheet and Library card (title only), and sets no script flag; a control proves the flag can be set. Green on the product; **red** when the tooltip used `innerHTML` ("script ran"). Only the tooltip part is shown able to fail; the logcat part has no control.
- **`restoreBringsBackRatingsAndKeepsLocal`**: markup in a backup is stored unchanged, and a broken file gives an error and adds nothing. It proves data handling, not that restored text is harmless on screen. It went red on break 1 because ratings were lost, not on its markup checks.

The report says itself that neither was shown able to fail.

## Trail

- Read: the given rules; report, questions, accessibility cases, the twelve bug files, contrast table, both tests, `tests-run/`; parts of both walk logs. Product documents and code were searched, not read whole.
- Opened as scaled montages: over 100 of the pictures, every window size above, all 14 `c56` `a-listing` and `e-sheet-note`. The rest were not opened.
- `class completeness:` all six types walked; window, density, font, theme, orientation and keyboard crossed for compatibility.
