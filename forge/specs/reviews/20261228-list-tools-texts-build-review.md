# Build review: texts and one refusal of the two list tools (t-11302CWD)

Under review: t-11293CWD, branch w/t-11293CWD, head 728dd735b, against `forge/specs/20261228-list-tools-texts-spec.md`. Paths are of that branch. `WL` = `python -B forge/tools/worklist.py --root <scratch>`; the scratch root holds a copy of the live rows file and registries.

## Verdict lines

- spec section 1 (date, help of `open`): fit_with_fixes -- the code is right on every edge tried; its test cannot see the 14 hours for ten hours of each day (finding 1)
- spec section 2 (lists, refusals, replaced text): fit_with_fixes -- every sentence of the spec is carried out; findings 2 to 8
- spec section 3 (encodings): fit -- six places in `test_worklist.py`, two in `test_universality.py`; the search for `json.load(open(` with no encoding finds only `test_hooks.py` (nine) and `test_ratchets.py` (one), both left out by the spec
- row 1 (date): fit_with_fixes -- finding 1
- row 2 (`check` reads no clock): fit -- date 2999-01-01, exit 0; `judged_record` has one caller, `append`
- row 3 (replaced text): fit_with_fixes -- finding 2
- row 4 (wrong `--feature`): fit -- the whole list is pinned
- row 5 (help): fit -- the probe of the retired filter is killed
- row 6 (`done` on a question): fit

## Findings, numbered

None blocks. All are to be fixed in this round, before the merge.

1. **The row for UTC plus 14 hours tests nothing before 10:00 UTC.** `forge/tests/test_words.py`, table `BAD`, row `day(14)`. Until 10:00 UTC the dates at UTC and at UTC+14 are the same. Probe at 02:45 UTC: `timedelta(hours=14)` -> `hours=0`, `test_add`: 24 passed, **survived**. Second fault of the same rows: `day(0, 2)` stands in the refusal text, a string parameter, so today's date is part of the test's id; CI runs `-n auto`, and workers that collect on two sides of midnight UTC get different lists. Fix: remove the helper `day` and the three rows of `BAD`; keep `import datetime`; after `test_add` add:

   ```python
   @pytest.mark.parametrize("date,code", [("2026-11-28", 0), ("2026-11-29~23:59", 0), ("2026-11-30", 2)])
   def test_add_date_not_come(tmp_path, monkeypatch, date, code):  # expected from: spec N3 row 1; the clock stands at noon UTC of 2026-11-28
       class Noon(datetime.datetime):
           @classmethod
           def now(cls, tz=None):
               return cls(2026, 11, 28, 12, tzinfo=tz)
       monkeypatch.setattr(datetime, "datetime", Noon)
       root = world(tmp_path, [rec(1)])
       got, out = run(root, "add", "-", stdin=json.dumps(issued(2, date=date, scope="x" if code else "forge")).encode("ascii"))
       assert got == code and ("date 2026-11-30 has not come yet\n  - scope 'x'" in out) == bool(code), out
   ```
   Tried: three green; with the offset made 0 the middle row fails at any hour.

2. **No row checks `replaced title_ru`.** `worklist.py::cmd_set`. Probe: `("title_ru", "note_ru")` -> `("note_ru",)`, `test_set_prints_the_replaced_text`: 1 passed, **survived**. The code is right (seen by hand). Fix: replace the last line of that test (it also keeps the check of a note absent before):

   ```python
       assert box("--session", "s", "set", box.add("y"), "--title-ru", "другой", "--note-ru", "новый")[1].split("\n", 1)[1] == "replaced title_ru: заголовок\n"
   ```

3. **`set --help` offers kinds and topics that `set` cannot take.** `worklist.py::help_lists`. The help ends with `kinds:` and `topics:`; a reader who follows it, `WL set L-1NPA --topic gates`, gets `error: unrecognized arguments: --topic gates`. The builder followed the spec, so the fault is the spec's: section 2, line 1 must say `kinds:`, `topics:`, `sources:` (add only) and `features:`. Code:

   ```python
       keys = ("kinds", "topics", "sources") if cmd == "add" else ()  # set takes no --kind, --topic, --source
   ```

4. **The refusal of `--feature` denies a word its own list begins with.** `worklist.py::feature_value`. `WL set L-1NPA --feature planning` -> `feature 'planning' is not in the epics of forge/worklist-rows.yaml; known: ...; planning: queue; ...`: the text never says that the word before the colon is an epic and the words after it the answer. Fix: `known: %s` -> `known (<epic>: <its features>): %s`. It changes the spec's quoted text (section 2, line 3) and the pin of `--feature nope` in `test_worklist.py`.

5. **`sources:` lists words that `--source` refuses as they stand.** `worklist.py::option_help`. `WL add ... --source retro` -> `source 'retro' has no value; write kind:value`; the help of `--source` says only `required`. Fix, in the `add` branch:

   ```python
           out["--kind"] = out["--topic"] = "required"
           out["--source"] = "required; %s, the kinds stand in the line sources: below" % SOURCE_FORM
   ```
   and take `told["add", "--source"]` out of the equality with `"required"` in the option help test, with its new text checked instead.

6. **Retired rows: the lists and the judges disagree.** With a feature `oldf` and a source `olds` marked retired in a scratch rows file: `add --source olds:s1 --feature oldf` is **accepted** (exit 0), while the new list leaves both out; the refusal of an unknown source still offers `olds`. A retired kind or topic is refused. No row of the live file is retired today, so nothing is wrong yet. Fix, in `feature_value`:

   ```python
       if not any(feature in live_ids(e, "features") for e in rows["epics"] if not e.get("retired")):
   ```
   and in `source_problem`, both refusals: `ids_of(rows, "sources")` -> `live_ids(rows, "sources")`. Leave the acceptance of a retired source as it is: the same function judges old records in `check`. `feature_ids` stays for `check` and `epics_check`. Test: mark one feature and one source `gone` in the rows of `test_help_ends_with_the_lists_of_the_rows` and add one call with `--feature gone`, exit 2.

7. **Sibling: `set --question -` still replaces Russian text in silence.** Question `{"text":"другой","context":"много"}` replaced by another: the tool prints `set L-2NPA` and nothing else, and the history has no entry. This is F7's own defect on the longest text of the record (500 plus 1500 characters). Fix, in `cmd_set` and `replaced_lines`:

   ```python
           was = {f: rec.get(f) for f in ("title_ru", "note_ru") + (("question",) if a.question is not None else ())}
   ```
   ```python
       return ["replaced %s: %s" % (f, (old if isinstance(old, str) else json.dumps(old, ensure_ascii=False)).replace("\r", "\\r").replace("\n", "\\n"))
               for f, old in was.items() if old and plain.get(f, old) != old]
   ```
   The spec's line on `set --note-ru or --title-ru` gains `or --question`. `--resolve` keeps the old question and prints no line. One test row: a question over another one.

8. **Siblings: two refusals with no list, one stale line of the program's help.** `worklist.py::question_problems` and `option_problems`: `question key 'foo' unknown`, `question option a key 'zz' unknown`; the keys stand in no help. Fix: `; known: ` and `", ".join(Q_KEYS)`; for the option `", ".join(("id", "label", "defer") + OPT_STR)`. The present pins (`key 'zz'`) stay green. The module docstring says `[--answer W-n]`, while the new refusal sends the reader to `--answer D-<n>`: write `[--answer W-n|D-n]`.

replacement texts: 1 to 8 re-read; not re-read: none. Run in scratch, the live tree unchanged: 1 and 2 as tests; 3 to 8 on a patched load of the tool, except the docstring words of 8 (read only). Inputs: `set --help` and `add --help`; features `planning`, `arch`, `queue`, `oldf`; source `zz:1`; questions first, equal, different, resolved, with an unknown key; a note over a note and over none. The test changes named in words only (4, 5, 6, 7) are not written or run.

## Seam and class notes (standing questions)

- Fit to the spec (Q1): fit -- section 1: today at UTC, at UTC+14 and with `~23:59` written; one day later, with `~00:00` and `9999-12-31` refused; a malformed date is named once, by its form. Section 2: refused sets print no old text; a take-over with a state move prints it.
- Silent points (Q2): fit_with_fixes -- a retired feature or source is still accepted (6). An absent `epics` key gives an empty `features:` line, exit 0.
- Seams (Q3): fit -- additive; `git merge-tree` with main is clean, and main has no later commit in the four files.
- class completeness: fit_with_fixes -- walked: replaced texts (7), refusals with no list (8), retired rows (6), encodings (section 3). Already with a list: milestone, priority, release, state, stage, for, kind, topic, source; in `words.py`: kind, scope, scope_by, decided_by. An unknown field of a `words.py` record has no list in the refusal, but `add --help` prints every field: no fix. `list --topic nope` prints nothing, exit 0: a filter, not a refusal, outside the class.
- Tests (Q5): fit_with_fixes -- 1 and 2; expected values come from the spec; no duplicate row. The rows 3 to 6 not run on the old code: they ask for words the old code does not contain, so they would fail there (by reading). Volume by `git diff --numstat`: 45 test lines against 50 code lines added.
- DUPLICATION AND CONSISTENCY (Q6): fit -- `feature_list` and `live_ids` replace two inline forms; grepped `retired`, `epics`, `known:`: the leftover is `ids_of` in the source refusals (6).
- CODE QUALITY (Q7): fit -- none found: the changed functions read, all under 60 lines and 3 levels.
- Hygiene (Q8): fit -- no package file touched.
- Ratchets (Q9): fit -- no row added or raised in the diff.
- Architecture (Q10): fit -- by reading, no record form, seal or merge rule changes; the commit names no AR and I found none it touches. `check`, `promote` and the merge driver do not reach the clock. Readers of what `set` prints, searched over forge and .claude: none parses it; the board calls `owner-set`.
- VARIETY: fit -- a broken rows file costs the help nothing; an unknown value gets the list.
- Role judgment in code (Q11): fit -- dates and closed lists only.
- One road (Q12): fit -- no project, language or host name added; the board's answers go through the same `add`, dated by the machine's local clock, which is never ahead of UTC+14.
- Factory node: not applicable -- forge tools only.
- otherwise: fit_with_fixes -- date: malformed, null, a number -> refused by form; help: `-h`, `--hel`, `--help` before the subcommand, `list --help`, rows absent, no epics -> exit 0, lists only for `add` and `set`; feature: an epic's name -> 4, a retired one -> 6; replaced text: a console set to cp1251 -> printed.
- Builder's `axis 1: covered`: true for the lists of features; not for the sources' refusal (6).

## Spot-checks

- "one feature_list for the refusals and the help": confirmed, three callers.
- "the road serve.py takes too": confirmed, `serve.py` runs `words.py add -`.
- No test writes a record with a date to come: search for years 2027 and later and for 2026-12-29 to 31 in `forge/tests` finds only `--redecide` values (the search's positive control).
- CI: `gh pr list --head w/t-11293CWD` is empty, so no CI run was read. Request to the coordinator: a draft pull request after the fixes.

## Trail

- Read: the spec; the whole diff; `worklist.py` (docstring, rows, checks, `set`, parser, `main`); `words.py` (docstring, validators, `append`, `main`); the changed tests; F6, F7, F17 of the decisions file.
- Control: the three changed or new `test_worklist.py` rows, 3 passed.
- Probes, `forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11293CWD`, each with a green control: title dropped -> `outcome: survived`; retired filter dropped -> `outcome: killed` (`'gone' is contained here`); 14 hours -> 0 -> `outcome: survived` at 02:45 UTC.
- After the probes `git status --porcelain` of the worktree is empty, head 728dd735b; every add and set went to the scratch root.

fit_with_fixes
