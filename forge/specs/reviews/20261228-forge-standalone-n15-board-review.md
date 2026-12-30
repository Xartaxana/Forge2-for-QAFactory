# Review: node draft of N15, the board's areas from the project's data (plan gate, t-11257ZSB)

Reviewed: `forge/specs/20261228-forge-standalone-n15-board-spec.md` at 2c0b6afea326 (25,108 bytes). The frame and the two rulings are taken as given.

**node draft N15: blocker -- the design holds when built, but one CSS line changes today's page, the factory's epic ids stay in shared code, and two texts stop or mislead a builder who follows them literally; all are text fixes**
failure_class: spec
blocking: 4 (fixes 1 to 4)

How it was checked: I built sections 2 to 4 and 6 in a scratch copy, with a stand-in for N6's `REGS`, `read_raw(root, rel)` and joined `read_registry`. I ran both servers, opened every route of section 5 in headless Edge, and compared before and after.

## Findings

1. **Section 4, row `board.css`; section 1, the paragraph on `board.css`. Blocks. `flex-wrap:wrap` breaks today's switch at a window width of 1050 and less.** "Фабрика" and "Forge" stand one under the other; today they stand side by side.
   - Measured, tops of the two links, before / after: 1440 px 91, 91 / 91, 91; 1050, 1000 and 800 px 91, 91 / 91, 127. V1 itself expects one line at 1000,800, so the builder would fail his own view.
   - The row becomes: "`board.css`, rule `#areas` | stays with `flex-wrap:nowrap`; two rules follow it: `#areas[hidden]{display:none}` and `#areas:has(a:nth-child(3)){flex-wrap:wrap}` (with wrap for two areas the links would stack at a width of 1050 and less)".
   - Section 1: "and `nowrap` leaves no room for a third area" becomes "and three areas need a second line, which two must not get".
   - Run: two areas at 1000 px on one line; three areas on two lines.

2. **Section 3, row `expanded`; section 4, row of colours. Blocks (Q12). The factory's own epics stay named in shared code.** `accept`, `req` and `measure` are epics of area `factory` in `forge/worklist-rows.yaml`; `manual`, which the draft does not mention, is a feature of `accept`. No epic is called `forge`: that rule is dead. A new project's epic `payments` can get neither a colour nor an open branch, and one called `measure` gets the factory's amber. The ties check cannot see it.
   - Section 1, owns gain: "`forge/worklist-rows.yaml` (the fields `tone` and `open` of four rows)".
   - Section 3, the row becomes: "`expanded`: the ids `accept` and `manual` | `new Set(["held"])`; in `install`, after `takeAreas` and before `data=payload`: `if(!data) for(const e of payload.epics) for(const row of [e,...e.features]) if(row.open) expanded.add(row.id);`. The first reply only: a reload must not reopen what the owner folded".
   - Section 3, new row: "classes by epic id in `tag` and `sidebar` | `node("span",e.tone?"tag "+e.tone:"tag")`; `button(e.tone||"","",...)`".
   - Section 4, the row becomes: "`board.css`, colours `.accept .req .measure .forge` | renamed `.violet .green .amber`, values unchanged; the rule `.forge` goes, no epic has that id. `forge/worklist-rows.yaml`: epic `accept` gains `"tone": "violet", "open": true`, its feature `manual` `"open": true`, epic `req` `"tone": "green"`, epic `measure` `"tone": "amber"`. An epic without `tone` takes the default colour".
   - Section 7, V1: after "the brand number" add ", the class names of epic tags and epic buttons".
   - Section 10, new row: "`worklist-rows.yaml`: `worklist.py`, `digest.py` | unchanged: `epics_check` asks for its fields and lets others stand; `snapshot` passes the rows whole".
   - Run: colours of all tags and epic buttons and the open branches are the same before and after on `factory/board`, `factory/tree`, `forge/tree`; the rows file is read, 20 epics.

3. **Sections 6 and 8. Blocks. The DoD's "green" cannot be reached on this machine.** `test_serve.py` is red today in the main checkout: `2 failed, 12 passed`, `forge/worklist.yaml:7: not UTF-8` and `:3:`. Two tests write Russian through `write_text` with no encoding. Both survive the node: `test_snapshot_from_store`, and `test_coverage_on_store` in its new file.
   - Section 6, after the sentence on `test_coverage_on_store`, add: "Both writers of the work list, in `world` and in the moved test's `store`, pass `encoding="utf-8"` to `write_text`: without it the two tests are red on Windows, today too."
   - Run with it: `test_serve.py` with T1 to T3 green; the coverage test `1 passed`.

4. **Section 4, row "brand number"; sections 1 and 8. Blocks. "Every `.brandnum` rule goes" deletes too much when read literally.** The second place is a list: `.rail-label,.rail-foot,header,.brandnum{display:none}` inside `@media(max-width:760px)`. Deleting that rule brings the rail labels, the foot and the header back on a narrow window, and no V row looks at one.
   - "and with it every `.brandnum` rule of `board.css`" becomes: "and in `board.css` the rule `.brandnum{...}` after `.brand`; in the 760 px block only the selector `,.brandnum` leaves the list `.rail-label,.rail-foot,header,.brandnum{display:none}`, the rule stays".
   - Section 1: "the `.brandnum` rules" becomes "the two places of `.brandnum`". Section 8: "the `.brandnum` rules are removed" becomes "`.brandnum` leaves its two places".

5. **Section 7. Fix before the build, does not block. The road works, but a capture can be empty without a word.** With four browsers at once, several page texts were taken before the data or with "Failed to fetch"; one at a time, four of four were whole. The very first call took 87 s, later ones 3 to 7 s.
   - "is `estimate, not verified`; the first call below shows it" becomes "was tried on 28.12.2026: it writes both; the first call may take a minute and a half. Run the calls one after another".
   - The last two lines of the script become:
     ```python
     for attempt in range(5):  # headless Edge may hand over the page before its data, or cut the request
         page = subprocess.run(base + ["--dump-dom", url], check=True, timeout=120, capture_output=True).stdout
         if b"Failed to fetch" not in page and (b'aria-pressed="' in page or b'class="error"' in page):
             break
     else:
         sys.exit("no data on the page: " + out)
     open(out + ".html", "wb").write(page)
     ```
   - After the script add: "The picture is a call of its own: look at each one, and take again a picture without cards or an error text."

6. **Section 6, T1. Fix before the build, does not block. The safety claim of section 1, bytes before records, has no row.** With the two lines of `owner_words` swapped, T1 to T3 stay green.
   - Add to T1: "a record written between the two reads (`registry.read_registry` patched to write the project's file, then read): the record is served, and the next `snapshot` has another revision". Eight lines. Run: green as drafted, red with the lines swapped.

7. **Section 3, row `inArea`. Does not block.** The comment above it, "shows in both areas", becomes false. Add to the row: "the comment line above it goes; the one above `listed` says it".

8. **Section 10. Does not block. A reader of the old marketplace name is missing.** `forge/specs/20261125-forge2-light-factory-spec-part4b-4.md` says `.claude/settings.json` gains `extraKnownMarketplaces.forge2-mods`.
   - New row: "`forge2-mods` in `20261125-forge2-light-factory-spec-part4b-3.md` and `-4.md`, and in the done record L-60 | unchanged: history; whoever places the settings row takes the name from `marketplace.json`".

9. **Section 8, estimate. Does not block.** "53 nonblank code lines added (...)" becomes "about 69 nonblank code lines added (`board.js` 29, `serve.py` 26, `index.html` 5, `board.css` 5, mods 4)"; "45 test lines" becomes "about 59 test lines".

## Verdict lines

- Q1 spec fit: blocker -- the frame's row N15 is covered; "looks as today" fails on fix 1
- Q2 silent points: fit_with_fixes -- choices go the safe way; fix 4 leaves one open
- Q3 seams: fit -- additive; N13's and N6's files are entered after them; fix 2 adds one project file
- class completeness: (Q4) blocker -- axis 1 walked: one reader of the data file, one of the registries, one scope rule that repeats `words.py add`. The sibling the draft does not list, the class names by epic id, is the miss (fix 2)
- Q5 tests: fit_with_fixes -- T1 to T3 cover the server's edges; one row missing (fix 6). Volume, `estimate` from my build with the fixes: 59 test lines against 69 code lines; the branch is not cut and adds none. No row to cut
- Q6 duplication: fit -- `project.read`, `read_registry`, `by_id`, `doc` reused; searched `project.read(` and `read_registry` over `forge/`
- Q7 code quality: fit_with_fixes -- fix 7; helpers short, `node --check` passes
- Q8 hygiene: fit -- no package file
- Q9 raises: fit -- none; the seven ties rows are in the baseline and my build holds no name of the `names` list in the eight files of the node that carry one or could
- Q10 architecture and VARIETY: fit -- I2 to I4 and I7 walked both ways; an unknown area or scope stops nothing
- Q11 judgment in code: fit -- both checks judge shape
- Q12 one road: blocker -- fix 2
- factory node: n/a -- nothing under `factory/`
- otherwise: fit -- tried: hash `#zzz` (board), `#gone/tree` (default area, tree), three areas, an epic area in no row, scope `both` (shown everywhere), an area without `product_scope` (`unknown`), a key broken while the page is open (cards stay, the text shows)
- edges, section 5: fit_with_fixes -- one row, `[]`, absent, null, broken, old and lost hashes, rows changed on focus, older server: each as the table says
- names taken from unbuilt drafts: fit -- `REGS`, `read_raw(root, rel=REG)`, `read_registry` stand in N6 section 2; `by_id`, `project.read(root, keys, rev, out)`, `Broken`, `test_project.doc` in today's code; `test_home.py` in N13 and its worktree
- `scope_of`: fit -- gives only `forge`, `both`, `unknown` or the value of `product_scope`
- bytes before records: fit_with_fixes -- the order is right, shown by a race (fix 6)
- F1: fit_with_fixes -- possible and breaks no setting; fix 8
- F2: fit_with_fixes -- fix 4
- screenshot road: fit_with_fixes -- works (fix 5)
- card for a weaker model: blocker -- fixes 3 and 4
- readers, blind spots: transitive, `digest.py` and `answers.py` read no area; built paths, none; pinned values, no test expects a text of the page; prose, fix 8 and `README.md`, whose sentence on the two areas stays true; `base 2c0b6afea is origin/main: no` (local main is ahead)
- probe: none -- plan gate; the swap of fix 6 was made in the scratch copy only

replacement texts: fixes 1 to 9 re-read; not re-read: none. Run: 1, 2, 3, 5 (a page with data, a page with the error text), 6. By reading only: 4, 7, 8, 9

## Seam and class notes

- By the frame, `start_project.py` writes `product_scope` as null, so answers on a new project's board get the scope `unknown` until the key is set. Safe, and shown everywhere.
- V5's last step needs no Lead: Node 26 here drives Edge through its debugging port. Row `oven` removed and the window focused: area `factory`, filter and search cleared.
- With the data file broken, a second click on the `.cmd` says "Port is busy", as today with a broken work list.

## Spot-checks

- V1: ten pairs of page texts differ only in "Forge 2" / "Forge" and the brand number.
- V3 `bakery/map` 21 cards; V5 `forge/map` 21, `oven/map` 13; V4 heading "План работ", map "Карта эпиков", links without an area.
- V6: 500 with the key's name; POST 409; `/`, `/board.js`, `/source`, `/api/calibration` 200.
- Epics: 12 `factory`, 8 `forge`. Board answers: five, in date order, scopes `forge` and `factory`.
- `forge2-mods`: no hit in `.json` files under the user's `.claude`, in `.claude.json`, or in the repository's `.claude/`; control `forge-mods` hits the first two. `forge-plugins` is registered nowhere; one hit is the public directory's cache, a stranger's GitHub repository of that name.
- The DoD's grep prints nine lines before and none after.

## Trail

- Read whole: the draft, N6's draft, `board.js`, `index.html`, `serve.py`, `answers.py`, `test_serve.py`, `project.py`, the three plugin files. In part: both frame parts and N1's and N13's drafts (lines naming the board, areas or these tests), `board.css`, `words.py`, `worklist.py::epics_check`, `test_project.py`, `TESTING.md`, `ties.json`, `crap.json`, N13's worktree (`test_home.py` head).
- Runs: `python -B -m pytest forge/tests/test_serve.py -q -p no:cacheprovider`: main checkout `2 failed, 12 passed`; with `PYTHONUTF8=1` `14 passed`; my build `17 passed`; swapped lines `1 failed, 16 passed`.
- Not run: `ties.py --home --update` and the ratchets on the build (the scratch copy is no git tree); `test_home.py`; `test_board_digest.py` had one failure there, because the copy lacks `.github/`.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11257ZSB-1` (`apply.py`, `view2.py`, `cdp.mjs`, `wid.mjs`, `tone.mjs`, `shots/`). Both servers stopped by process id. Nothing in the repository changed but this file.
