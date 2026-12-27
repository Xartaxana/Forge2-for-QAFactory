# Node N15: the board takes its areas from the project's data (L-705ZSB, t-11256ZSB)

designer: this file; fix round by the Architect after the plan review `forge/specs/reviews/20261228-forge-standalone-n15-board-review.md` (fixes 1-9); forks ruled by the Architect, 28.12.2026: F1 the marketplace name becomes `forge-plugins`, F2 (b); section 11
frame: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` (section 7, row N15) and its part 2 (3, 3.1, 5, 8, notes); "frame n" points there
Память: доска переключатель Фабрика Forge; одна доска с именем продукта / board area switch; one board product name -- найдено: W-885ZSB (слово владельца 27.12.2026 о доске нового проекта); разговоров не найдено
variety: none -- no line under `factory/` changes; "what if the project is built another way" is answered by the key `board_areas` (section 5)

## 1. Scope

The page and its server stop holding the two areas of this repository. `serve.py` serves the key `board_areas`; `board.js` builds the switch, headings and texts from it. Here the page looks as today, two marks excepted: "Forge 2" in the header and "02" in the rail (section 4, `index.html`).

Owner's word: W-885ZSB, item 11: the board in a release has no Factory-Forge switch, one board with the product's name, and more can be added as the forge's cards were added.

Owns: `forge/board/board.js`, `index.html`, `board.css` (the `#areas` rules, the colour classes, the two places of `.brandnum`), `serve.py`; `forge/worklist-rows.yaml` (the fields `tone` and `open` of four rows); `forge/tests/test_serve.py`, `forge/tests/test_home.py` (N13 creates it, N6 writes it before this node); `forge/mods/.claude-plugin/marketplace.json`, `forge/mods/cost-band/.claude-plugin/plugin.json`, `forge/mods/cost-band/hooks/register.js`; the rows of these files in `forge/baselines/ties.json`, and in `forge/baselines/crap.json` only if a row turns stale.

`board.css` is named because the page forces it: `#areas{display:flex}` beats the attribute `hidden`, so an absent switch would leave an empty box; and three areas need a second line, which two must not get.

Order: after N1, N13 and N6, before N14.

Invariants of the frame in play: I2 (same behaviour here), I3 (no default that names the factory), I4 (one reader of the data file, one of the registries), I7 (unreadable data is said). Invariants of `factory/RULES.md`: none touched.

| Check added or altered | Owner served | Class |
| --- | --- | --- |
| `serve.py`: an answer's scope is a word the registry takes | data (code) | xref |
| `serve.py`: `board_areas` is sound, by `project.read` | data (code) | shape |

Direction of error. An area nobody listed shows its cards everywhere, never nowhere. A scope the registry would not take becomes `unknown`, never the product's. Registry bytes are read before the records, so a race makes the page's revision old and the save is refused, never let through.

## 2. `serve.py`

`import project` joins the late imports; the constant `WORDS` goes. Two helpers and one function are added above `snapshot`:

```python
def setting(key):
    """One key of the project's data file; its fault is this request's error. Faults of other keys are for project.py check."""
    try:
        return project.read(str(ROOT), (key,), out=lambda text: None)[key]
    except project.Broken as exc:
        raise ValueError(str(exc))


def owner_words():
    """({id: record}, bytes) of both registries. The bytes come first: a record written between the two reads leaves an old
    revision, and the next save is refused."""
    raw = b"".join(registry.read_raw(str(ROOT), rel)[0] or b"" for rel in registry.REGS)
    records, err = registry.read_registry(str(ROOT))
    if err:
        raise ValueError(err)
    return registry.by_id(records), raw


def scope_of(area):
    """The scope word of an answer: the epic's area where words.py knows it as a scope, else `unknown`, never a guess."""
    if area is None or area in ("forge", "both", "unknown"):
        return area or "unknown"
    return area if area == setting("product_scope") else "unknown"
```

| Place today | Becomes |
| --- | --- |
| `snapshot`: `WORDS.read_bytes()` and `json.loads` | `words, word_bytes = owner_words()` |
| `snapshot`: `responses = list(...)` | `sorted(answers.board_answers(words.values()), key=lambda r: str(r["date"]))`. The joined list puts forge records first, so an answer promoted by N14 would otherwise jump to the oldest place. The five answers of today already stand in date order |
| `snapshot`: the returned dict | gains `board_areas=setting("board_areas")` |
| `answer_question`: `area = next(...) or "unknown"` | the same `next(...)` without the `or`; `scope=scope_of(area)` |
| comment above `UNSORTED`: "shown in both areas" | "shown in every area" |

`revision` keeps its form, `version(stamp + word_bytes)`; `word_bytes` now covers both files. The bytes of `project.json` stay out: a changed label touches no card, and every reply carries fresh areas.

**When the key is absent, null or broken, or the file is unreadable.** By frame 3 a tool stops on a fault of a key it reads. GET `/api/board` answers 500 with `{"error": <text of project.py>}`, as it does today for a broken work list; the text names file, key and door. A POST answers 409 with the same text and writes nothing, because `change` takes a snapshot first. `/`, `/board.js`, `/board.css`, `/source` and `/api/calibration` go on. A fault in another key changes nothing.

**The scope of an answer.** Legal words after N6: `product_scope`, `forge`, `both`, `unknown`. The rule is that of `words.py add` in N6 (three fixed words need no key). With `product_scope` broken and an area that needs it, the answer is refused by name and stays in the form; nothing wrong is recorded. Here `factory` equals `product_scope` and `forge` is fixed, so both are written as today.

## 3. `board.js`

Line 7, the map `areas`, and the bare call `readRoute();` go. New code:

```js
let areas=[]; // the key board_areas of the project's data file, served with the data; the first row is the default
const current=()=>areas.find(a=>a.id===scope);
// An area that stands in no row shows everywhere, as the pseudo-epic (area null) does: no card is lost to a missing row (draft E2).
const listed=id=>areas.some(a=>a.id===id);

function readRoute() {
  const [first,second]=location.hash.slice(1).split("/");
  const previous=scope;
  scope=listed(first)?first:(areas[0]?.id??null);
  const section=listed(first)?(second||"map"):Object.hasOwn(views,first)?first:second;
  view=Object.hasOwn(views,section)?section:"board";
  if(previous!==undefined && scope!==previous) { /* the five clearing lines of today */ }
}
// The links are rebuilt only when the rows changed: a reload on focus must not take the focus from a link.
function takeAreas(rows) {
  if(JSON.stringify(rows)!==JSON.stringify(areas)) {
    areas=rows;
    $("#areas").hidden=areas.length<2;
    $("#areas").replaceChildren(...areas.map(a=>{const link=node("a","",a.label); link.dataset.area=a.id; return link;}));
  }
  readRoute();
}
```

`install` begins with:

```js
  if(!payload.board_areas) throw Error("Страница доски новее её сервера. Закройте окно сервера и откройте доску снова.");
  takeAreas(payload.board_areas);
```

This case is real: a second click on the `.cmd` file reopens a server that already runs, and that server reads `board.js` from disk. The `catch` of `load` shows the text.

The `hashchange` handler begins with `if(!data) return;`: before the first reply there are no areas, and `install` reads the hash itself.

Every place of the file that names the product or an area (search of the facts, plus a reading of the whole file):

| Place | Answer |
| --- | --- |
| map `areas` | replaced by the served rows |
| `readRoute`: default `"factory"` | the first row, or `null` with no row |
| `inArea` | `return !listed(e.area)\|\|e.area===scope;` (covers null, no rows, an unknown area); the comment line above it goes, the one above `listed` says it |
| `sidebar`: links | the loop stays: it sets `href` and `aria-current` on the built links |
| `sidebar`: `location.hash=scope+"/"+...` | `(scope===null?"":scope+"/")+b.dataset.view` |
| `tree`: heading by `scope` | `const row=current(); if(row) root.append(node("h3","",row.aim));` |
| `render`: `h1` | `row?(areas.length===1?row.label:row.plan):"План работ"`, with `const row=current();` at the top of `render` |
| `render`: `.goal` | `textContent=row?.goal??""` and `hidden=!row` |
| `render`: title of the epic map | `row?.epics??views.map` |
| `render`: history filter `r.scope===scope\|\|r.scope==="unknown"` | `r.scope===scope\|\|!listed(r.scope)`. Of the five board answers of today none has scope `both` or `unknown`, so nothing changes here |
| `show`: "Запись ... в реестре Forge"; `change`: "реестр Forge" | unchanged: the tool's own name, true in any project |
| `application/x-forge-task` | unchanged: a technical name of the tool |
| `expanded`: the ids `accept` and `manual` | `new Set(["held"])`; in `install`, after `takeAreas` and before `data=payload`: `if(!data) for(const e of payload.epics) for(const row of [e,...e.features]) if(row.open) expanded.add(row.id);`. The first reply only: a reload must not reopen what the owner folded |
| classes by epic id in `tag` and `sidebar` | `node("span",e.tone?"tag "+e.tone:"tag")`; `button(e.tone\|\|"","",...)` |

The builder must not name the helper `area`: `sidebar` and `render` declare a local `area`, and a call above that line would throw.

## 4. `index.html`, `board.css`, `forge/mods`

| Place | Answer |
| --- | --- |
| `<title>`, brand "Forge" | unchanged: the tool's name |
| brand number `02` | the `<span class="brandnum">` goes with its space (F2), and in `board.css` the rule `.brandnum{...}` after `.brand`; in the 760 px block only the selector `,.brandnum` leaves the list `.rail-label,.rail-foot,header,.brandnum{display:none}`, the rule stays |
| `<nav id="areas">` with two links | `<nav id="areas" aria-label="Направление проекта" hidden></nav>`; the script fills it |
| header "Forge 2" | "Forge"; the ties row `index.html::forge-2` demands it |
| `<h1>План фабрики</h1>` | `<h1>План работ</h1>`, seen only until the first reply or beside an error |
| `.goal` with the factory's text | `<p class="goal"></p>` |
| `board.css`, rule `#areas` | stays with `flex-wrap:nowrap`; two rules follow it: `#areas[hidden]{display:none}` and `#areas:has(a:nth-child(3)){flex-wrap:wrap}` (with wrap for two areas the links would stack at a width of 1050 and less) |
| `board.css`, colours `.accept .req .measure .forge` | renamed `.violet .green .amber`, values unchanged; the rule `.forge` goes, no epic has that id. `forge/worklist-rows.yaml`: epic `accept` gains `"tone": "violet", "open": true`, its feature `manual` `"open": true`, epic `req` `"tone": "green"`, epic `measure` `"tone": "amber"`. An epic without `tone` takes the default colour |
| `marketplace.json` | description "Claude Code mods of the forge"; owner name `forge`; `name` becomes `forge-plugins` (F1) |
| `plugin.json` | author name `forge` |
| `register.js`, the comment on the settings row | "The settings row that turns this plugin on (`<plugin>@<marketplace name>: true`) is placed by the Lead; before that the plugin is inert." |

`serve.py` names no product. Its area places are `UNSORTED` (null), the epic rows it passes on, and the answer's scope: section 2. Its docstring "Local Forge board" stays.

## 5. Edges

T rows: section 6. V rows: views of the page, section 7; the repository runs no JavaScript test, and this node adds no such machinery.

| Edge | Outcome | Shown by |
| --- | --- | --- |
| one row | `h1` is that row's label, no switch, all epics; every hash route opens | V3 |
| two or more rows | the switch from the rows, in their order; the first is the default | V1, V2, V5 |
| `[]` | all epics, `h1` "План работ", no goal line, no tree heading, map titled "Карта эпиков", no switch; hashes have one part (`#backlog`) | T2, V4 |
| an epic whose area is in no row; area null | shown in every area, its questions and answers too | V5 |
| a hash with an absent area, `#gone/backlog` | the default area, the section kept. Today such a hash opened the board view; only an invalid hash sees the difference | V3 |
| old routes `#backlog`, `#forge`, `#forge/map`, empty | as today | V2 |
| rows change while the page is open | the next load rebuilds the switch; a vanished area falls to the default and clears the filters | V5 |
| key absent, null, broken; file unreadable | 500 with the text; the page shows it in the notice under the neutral heading, no cards | T2, V6 |
| older server, newer page | the text of section 3 | V7 |
| the page here with N1's two rows | as today, less "2" in the header and "02" in the rail | V1 |
| answer's scope with another product name | section 2 | T3 |
| a decision in the forge's registry; bytes of both files | kept on the card; the revision moves with either file | T1 |
| `test_serve.py` reads no real project file | its world writes an invented `project.json` | section 6 |
| ties rows | all seven leave, none appears | the card's run |

### Battery `record-file`

Readers in the owns: `project.json` through `project.read`, the registries through `words.read_registry`. Their full tables are N1's (`test_project.py`) and N6's (T6); here stands what `serve.py` makes of each outcome.

| Battery row | `project.json` | Registries |
| --- | --- | --- |
| absent file | T2: error naming the file | forge's file absent: read as empty, as in every T2 row; the project's file absent: an error like the broken one, T1 |
| empty file | not applicable: the same `Broken` as absent (N1) | not applicable: the same error road as broken, T1 |
| a key absent | T2 | not applicable: `not a words/2 registry`, same road as T1 |
| a key null | T2 | the same |
| a value of the wrong type | T2 | the same |
| a very large file | not applicable: the limit is `project.py`'s, the same `Broken` | not applicable: no size rule (N6) |
| a duplicate key | not applicable: a fault of the key, same road as T2 | not applicable: N6's row |
| an unknown extra key | T2: another key's fault, the board is served | not applicable: judged by `words.py check` |
| a value out of range | not applicable: a row with a bad `id` is a fault of the key, as T2 | not applicable: scope values are not read here |
| a new key through an existing reader | the rows above are for this key | none added |
| a row no longer permitted | not applicable: the key is new in N1 | not applicable: N6's row |

### Battery `local-server`

| Battery row | Answer |
| --- | --- |
| a second local user or process on loopback | not applicable: the node adds no write road and no secret; the new field repeats a tracked file. The gates on Host, Origin and Content-Type keep their rows (`test_do_get_routes_and_refusals`, `test_do_post_gates_and_change`) |
| a cookie reaches every port | not applicable: the board sets and reads no cookie |
| a port reused across runs keeps origin state | not applicable: every reply carries `no-store`, there is no service worker, and areas come in the same reply as the cards, never from storage |

No missed battery row was found.

## 6. Tests

`test_serve.py::world` gains the parameter `**project`. It writes `forge/project/project.json` from `test_project.doc(...)` with `product_scope="bread"` and the rows `bread` and `oven`; its epic takes the area `bread`; the pair `WORDS` leaves the patched names. `test_coverage_on_store` moves whole to `test_home.py` beside N6's `check_coverage` test (moved lines are not new test lines, as ruled for N13). Both writers of the work list, in `world` and in the moved test's `store`, pass `encoding="utf-8"` to `write_text`: without it the two tests are red on Windows, today too (`2 failed, 12 passed` in the main checkout, 28.12.2026). Other rows keep their expected values. No new `noqa`. The builder writes the rows top-down until the test lines reach the code lines, and names each row left out.

test: T3 `answer_question`, a table of (epic area, `product_scope`, scope sent): (`bread`, `bread`, `bread`); (`forge`, null, `forge`); (`oven`, `bread`, `unknown`); (`bread`, null, `unknown`); (`bread`, 5, refused naming `product_scope`, no subprocess called)
test: T1 a card with two `owner_ids`, one record in each registry: both decisions stand on the card; board answers, the later one in the forge's file, come in date order; the revision differs after a byte changes in either file; a broken forge file is a ValueError naming `forge/forge-words.yaml`, an absent project file one naming `forge/owner-words.yaml`; a record written between the two reads (`registry.read_registry` patched to write the project's file, then read): the record is served, and the next `snapshot` has another revision
test: T2 `snapshot()["board_areas"]`: two rows as written, in order; `[]` is `[]`; with `rates` of a wrong type the rows still come; key absent, key null, key `{}`, file absent: ValueError naming `board_areas` or `project.json`

That a ValueError of `snapshot` is a 500 on GET and a 409 on POST is already held by the two handler tests.

## 7. The page, before and after

The builder takes the pictures from the shell with the Edge of this machine (`C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe` stands there, by Glob). Its headless mode was tried by the plan review on 28.12.2026: it writes both; the first call may take a minute and a half. Run the calls one after another. If it does not, the builder hands back the two running addresses and the list of views, and the Lead takes the pictures in the app's browser pane; the text comparison is then read there by eye.

Trees, in the scratch folder of the task: `before`, a detached worktree at the commit the branch was cut from; `after`, one at the branch's head. Both hold the same work list, so any difference is the node's. Servers: `python -B <tree>/forge/board/serve.py --port 8741` and `8742`, stopped by their own process ids at the end. A script kept in the scratch folder, not committed:

```python
import subprocess, sys
EDGE = "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe"
port, route, out, size = sys.argv[1:]          # 8741  factory/board  <folder>/before-factory-board  1440,1000
base = [EDGE, "--headless=new", "--disable-gpu", "--user-data-dir=" + out + ".profile", "--window-size=" + size,
        "--virtual-time-budget=8000"]
url = "http://127.0.0.1:%s/#%s" % (port, route)
subprocess.run(base + ["--screenshot=" + out + ".png", url], check=True, timeout=120)
for attempt in range(5):  # headless Edge may hand over the page before its data, or cut the request
    page = subprocess.run(base + ["--dump-dom", url], check=True, timeout=120, capture_output=True).stdout
    if b"Failed to fetch" not in page and (b'aria-pressed="' in page or b'class="error"' in page):
        break
else:
    sys.exit("no data on the page: " + out)
open(out + ".html", "wb").write(page)
```

The picture is a call of its own: look at each one, and take again a picture without cards or an error text.

| View | Setting | Expected |
| --- | --- | --- |
| V1 | before and after: `factory` and `forge`, each with `board`, `backlog`, `tree`, `map`, `questions`, at 1440,1000; `factory/board` and `forge/board` also at 1000,800 | pictures of both areas for `board`, `tree`, `map`; the ten `.html` pairs differ only in the header "Forge 2" / "Forge", the brand number, the class names of epic tags and epic buttons, and white space inside `<nav id="areas">`; the switch stays on one line at both widths |
| V2 | after: no hash; `backlog`; `forge` | the board of the first row; its backlog; the map of `forge` |
| V3 | after, one row `{"id": "bakery", "label": "Пекарня", ...}`: no hash; `factory/backlog`; `bakery/map` | `h1` "Пекарня", no switch; the backlog; the map with 21 cards: the 20 epics and "Без эпика" |
| V4 | after, `[]`: `tree`; `map` | the neutral page of section 5 |
| V5 | after, rows `forge`, `oven`, `bakery`: `forge/map`, `oven/map`, then the row `oven` removed with the page of `oven` open and the window focused again (this step through Edge's debugging port, as `cdp.mjs` in the plan review's scratch folder `t-11257ZSB-1` does, or by the Lead in the browser pane) | three links; the 12 epics of area `factory` in both maps, the 8 of `forge` in the first only; then the area `forge` |
| V6 | after, the key deleted | the error text with the key's name, `h1` "План работ", no switch, no card |
| V7 | after, `board_areas=` taken out of the reply in the scratch `serve.py` | the text about the older server |

V3 to V7 edit only the `after` worktree in the scratch folder, never the branch; it is thrown away. The hand-back names the picture files of V1 and one line per V row with what the page showed.

## 8. Builder's card

Goal: sections 2 to 6 as written; views of section 7. Owns: section 1.
estimate: about 69 nonblank code lines added (`board.js` 29, `serve.py` 26, `index.html` 5, `board.css` 5, mods 4; `.brandnum` leaves its two places); about 59 test lines, the moved test not counted. Command: `git diff --stat` of the branch.

DoD:
- `python -B -m pytest forge/tests/test_serve.py forge/tests/test_board_digest.py -q -p no:cacheprovider` green; `python -B -m pytest forge/tests/test_home.py -k coverage -q -p no:cacheprovider` green
- `python -B forge/tools/ties.py --home --update`, then `ties.py --home` exit 0. All seven rows are gone (`board.js`, `index.html` two, `marketplace.json`, `plugin.json`, `register.js`, `test_serve.py`), no new row
- `project.py check`, `words.py check`, `refs.py check`, `size_ratchet.py`, `lint_ratchet.py`, `clone_ratchet.py`, `suppress_ratchet.py` exit 0
- `grep -n -E '[Ff]actory|[Фф]абри' forge/board/board.js forge/board/index.html forge/board/serve.py forge/tests/test_serve.py` prints nothing; the control is the same command on the commit before
- the views V1 to V7, or the hand-over of section 7
CI only: `tests`, `crap`, `vulture`. `crap.json` holds `serve.py::snapshot` and `serve.py::answer_question`; both get simpler. If CI calls a row stale, the builder drops it.

## 9. Otherwise

| Choice | A case it does not name |
| --- | --- |
| area of an epic or an answer | shown everywhere |
| hash | the default area; an unknown section opens the board view |
| scope words | `unknown`, which the registry takes and `words.py` lists for the owner when cited |
| rows of `board_areas` | any number; three or more wrap in the rail |
| a fault of the data file | the text of `project.py`, whatever the fault |

## 10. Readers

The Lead's list, then a Grep of the designer.

| Reader | Answer |
| --- | --- |
| `board.js`: `test_worklist.py`, `worklist.py` | unchanged: comments on `board.js::install`, which keeps its name |
| `index.html`: `factory/README.md`, `docs/dashboard.md`, `tools/dashboard/*.go`, `tools/free/run_test.go` | unchanged: all mean `.light-factory/dashboard/index.html`, the factory's own page (each hit read) |
| `serve.py`: `worklist.py` | unchanged: comments, and functions `serve.py` calls |
| `serve.py`: `test_ratchets.py` | unchanged: expects the path in the scope |
| `serve.py`: `crap.json`; `vulture.json` | section 8; unchanged (`do_POST` stays) |
| `test_serve.py`: `suppress.json` | unchanged: the one `noqa` stays, none moves |
| all, `marketplace.json`: `ties.json` | changed: section 8 |
| the page and `serve.py`: `Открыть доску.cmd`, `README.md` | unchanged: the command stays; the README is the project's and its sentence on the two areas stays true here |
| `digest.py`, `answers.py`, `check_coverage.py`, `board-data.yml` | unchanged: they read no area; `answers.py` gets the same records in the same form |
| `test_project.py` | unchanged: `doc` is imported |
| `start_project.py` (N7) | writes the one row; nothing owed |
| `worklist-rows.yaml`: `worklist.py`, `digest.py` | unchanged: `epics_check` asks for its fields and lets others stand; `snapshot` passes the rows whole |
| `forge2-mods` in `20261125-forge2-light-factory-spec-part4b-3.md` and `-4.md`, and in the done record L-60 | unchanged: history; whoever places the settings row takes the name from `marketplace.json` |

Blind spots. Grep `board_areas|api/board|board\.css|forge2-mods|register\.js|marketplace\.json` over `forge/` less `archive` and `specs`: 27 hits in 14 files, all in the owns, N1's files, records, the mechanism table and `hooks.json` of the plugin, which names the file `register.js` only. Grep `\bWORDS\b` over `forge/{tests,board,hooks,tools}/**/*.py`: `serve.WORDS` is used in `serve.py` and `test_serve.py` alone. Pinned values: no test expects a text of the page. Settings: `.claude/settings.json` holds no `forge2-mods`.

## 11. Forks, ruled by the Architect (28.12.2026; the owner may undo each)

- **F1.** The marketplace name becomes `forge-plugins`, and all seven ties rows leave. Measured: no settings file names `forge2-mods` (`grep -rl --include='*.json' forge2-mods` under the user's `.claude` folder: no hit; the control `forge-mods`: three files), so no setting breaks. `forge-mods` is taken: it is the old forge's marketplace, registered on this machine. The frame's note "the key stays" is corrected in its part 2.
- **F2.** (b): the brand number goes with "Forge 2" of the header (class R6; the system is called Forge, W-881ZSB).

questions: none beyond the two forks.

## 12. Small choices closed

- An unreadable key stops the board with its text, by the rule of frame 3 for tools. A neutral board plus a warning would keep it usable, but would be a second rule for one file.
- With one row the field `plan` is not shown: the frame makes the label the heading. `epics`, `goal` and `aim` are shown.
- Faults of other keys are not repeated by the board; `project.py check` lists them.
- The reply's field has the key's own name, `board_areas`.

similar: "a card with no home shows everywhere" (draft E2) is now one test, `listed`, for epics and answers; reading bytes before records is a sibling of `read_work`, which hashes the bytes it parsed; the scope rule repeats that of `words.py add` in N6, which offers no function for it.
friction: the brief's edge "the settings key stays" and its edge "the ties rows leave the baseline" contradict (F1); "looks as today" and the ties row of "Forge 2" do so in one word (section 4).

## 13. Reading trail

- Whole: `board.js`, `index.html`, `board.css`, `serve.py`, `answers.py`, `digest.py`, `check_coverage.py`, `test_serve.py`, `project.json`, `project.py`, `ties.py`, both frame parts, N6's draft, `crap.json`, the `.cmd` file, `critic.md`.
- In part: `words.py` (constants, reading, problems, help), N13's draft (2.5 to 4.1), `test_project.py` (head, `doc`), `marketplace.json`, `plugin.json`, `register.js` (heads), records W-885ZSB, D-162ZSB, D-165ZSB, and the user settings file (Grep of its plugin rows).
- Measured by Grep: epics by area, 12 `factory`, 8 `forge`, no other; board answers in the registry, 5, of scope `forge` and `factory`, in date order.
- N13 and N6 are not built: their functions (`words.REGS`, `read_raw(root, rel)`, `test_home.py`) are taken from the accepted drafts.
- No shell: no command here was run by the designer.
