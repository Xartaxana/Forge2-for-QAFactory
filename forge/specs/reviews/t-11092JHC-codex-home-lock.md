# Review t-11093JHC: builder diff of t-11092JHC (codex_arm home lock, named unknown type)

Diff: `git diff origin/main...w/t-11092JHC` (5e849194, 61e8b754), measure/tools/codex_arm.py, forge/tests/test_codex_arm.py. Spec of record: the builder header of t-11092JHC (edges (a), (b), DoD); frame: forge/specs/20261224-codex-exam-adapter-spec.md part 3 (home, exit 12) and part 7 (exit table, the 300-character cut).

## Verdict lines

- verdict: fit_with_fixes -- 0 blocking, 3 fixes for this round (F1, F2, F3)
- architect question (can the lock carry anything to the model; does the check-to-start race matter): fit -- no. A zero-byte file has no bytes to carry, and Codex reads no `.sqlite-maintenance.lock` as model context. The home's model-reaching inputs the spec names are AGENTS.md, AGENTS.override.md, hooks.json, plugins, MCP servers, config.toml keys and skills (spec part 3, item 1), and the lock is none of them. Every run also checks the kinds of loaded context: any kind outside `user.text` and `environments.environment_context` is exit 20. The race: nothing in the adapter writes the home between `home_why` and `run_child` (`paused` only reads, `version_of` and `catalog` are Codex's own processes, `os.makedirs` makes `calls/`). An outside writer would need write access to the home while the run is starting. That gap already exists for every admitted file, including the memories and state sqlite files, which hold much more content. Codex itself may write the lock during its own run, and this check was never meant to govern that. The size check is defence in depth, so the race does not matter.
- edge (a) zero-byte lock at the top level passes: decided right (row test_leftovers..., and my scratch run gives `zero: None`)
- edge (a) size above 0 gives exit 12 `the home holds a non-empty .sqlite-maintenance.lock`: decided right (the same row asserts the exact document)
- edge (a) OSError on the size read is refused the same way: decided right in code (scratch run with os.stat raising PermissionError gives the same text). No row covers it, and the probe mutant survived (F2).
- edge (a) the name anywhere else is refused by the list: decided right (`log/.sqlite-maintenance.lock` gives `the home holds log/.sqlite-maintenance.lock`). A directory named like the lock is refused by HOME_DIRS. A dangling link falls into the OSError branch. The one place the name passes below the top level is the existing `skills/.system/.+` rule: see Seam notes.
- edge (b) item and line type named: a string as repr of its first 60 characters with a trailing `...` when cut: decided right for printable text. Not right when the repr of the cut value goes past what main's 300-character cut leaves: the `...` and the closing quote are lost (F1).
- edge (b) a type that is not a string gives `a <type name>`: decided right (dict, int and list give `a dict`, `a int` and `a list`; null gives `a NoneType`; float and bool give their names)
- edge (b) an absent type gives `none`: decided right. An item that is not a dict, or an absent item, also gives `none`.
- edge (b) the type value goes nowhere else: decided right. `s["bad"]` has one reader, `prove`, which raises Exit(16). `main` writes the why to stdout JSON (ensure_ascii) and to stderr through `ascii()`. No other field takes the value.
- edge (b) unknown line type, the sibling in take_line: decided right (row `line type 'x_line'`)
- tests (Q5): fit_with_fixes -- 3 probe runs: 1 invalid, 1 survived (F2), 1 killed. The DoD's rows are present and are one parametrised table at the exit door. The expected values come from the header's edges. No row duplicates another. The 6 new world runs take 3.0 s, and the file passed 56 in 34.35 s. Red-before: the builder's layer was not attached to this dispatch, so I checked it by consistency. The round-1 code gives `unknown item type` with no name, and an admitted lock of any size gives exit 0, so each new row is red there.
- fit to spec (Q1): fit_with_fixes -- F1
- silent points (Q2): fit -- an unreadable size refuses (fail-closed), and a non-dict item gives `none`
- seams (Q3): fit -- additive: one alternative in HOME_FILES, one check after the list check, one helper, and two refusal texts changed in place
- class completeness: the axes walked were the lock's name, kind (file, directory, link), place (top, nested, skills/.system), size (0, >0, unreadable) and the type's form (str, long str, non-printable str, dict, list, int, float, bool, null, absent, non-dict item). Neighbours: every exit-16 text, and the exit-12, 15 and 23 texts that carry a value (Seam notes).
- duplication and consistency (Q6): fit_with_fixes -- F3 (measure/tools/arm.py:123 `shown` already names a harness value: type only for a dict or list, a scalar cut at 60)
- code quality (Q7): fit -- `empty` is 6 lines and `named_type` 8, both one level deep. No dead branch. `empty`'s docstring states what it returns when the size cannot be read. The test's nested lambda is dense but reads straight.
- hygiene (Q8): fit -- both files are `i/lf w/lf attr/-text`, and the diff adds no CR (`grep -c $'\r'` = 0)
- ratchets (Q9): n/a -- the diff touches no ratchet row
- architecture (Q10): fit -- no frame AR-n is touched (measure tool). The adapter spec's I2 (exit 12) and I5 (exit 16) are touched. Producer and reader of each: Codex writes the lock and `home_why` reads it; `take_item` and `take_line` write `bad` and `prove` reads it. The commit names the Architect's word, not the I-n numbers. That costs nothing here.
- VARIETY: fit -- an unknown home entry or an unknown type stops with a named exit (12 or 16), as part 7's table orders. Nothing defaults silently.
- one road (Q12): fit -- the Codex file name lives in the Codex adapter's own data row (HOME_FILES), and no shared mechanism branches on it
- factory node: n/a -- measure/tools, not factory/
- otherwise: lock as a directory, a link, unreadable, nested, under skills/.system; type as non-printable str, astral str, null, bool, float, list, non-dict item. Each ends in a named exit or is admitted by an existing row, except the marker loss in F1.
- exclusions that stay: none
- similar/friction: the builder's hand-back was not attached to this dispatch, so there was nothing to check against the diff
- probe: 3 runs through mutate_once.py --root (details in Spot-checks)
- replacement texts: F1 option (b) and F3 option (a) re-read and traced; not re-read: none

## Findings

F1 (Q1, does not block; fix in this round): measure/tools/codex_arm.py:259. `repr(what[:60])` is bounded by characters of the value, not of the text. A non-printable character expands in the repr: U+200B becomes 6 characters, U+E0001 becomes 10. `main` then cuts the why at 300 characters (spec part 7). Input: an item type of `"\u200b" * 61`. Output: the why is 383 characters, cut to 300, and it ends `\u200b\u200` with no closing quote and no `...`, although the edge says the cut is shown by a trailing `...`. Surface: the length bound of a quoted value. The neighbours I walked: control characters (`\x00` is 4 characters, 60 of them give 263 and fit), astral characters (623, lost), quotes and newlines (escaped, fit). The fix is one of two, and the choice is the Lead's:
  - (a), preferred, also closes F3: replace the string branch with `return arm.shown(what) if isinstance(what, str) else "a " + type(what).__name__`. The row `"x" * 200` then expects `"item type '%s..." % ("x" * 56)`. Traced: `'x_new'` gives `'x_new'` (unchanged). `"x" * 200` gives `'` + 56 x + `...`. `"\u200b" * 61` gives 60 characters ending in `...`. A dict gives `a dict` and null gives `a NoneType` (unchanged). This changes the header's letter ("first 60 characters"), so it is a fork for the Lead.
  - (b) keeps the header's letter: `shown = repr(what[:60])`, then `return shown[:250] + ("..." if len(what) > 60 or len(shown) > 250 else "")`. Traced: `"x" * 200` gives 60 x and `'...` (the row is unchanged). `"x" * 60` gives no `...`. `"\u200b" * 61` gives 250 + 3 characters, so the why is 271 characters, under 300, and ends in `...`.
F2 (Q5, does not block; fix in this round): forge/tests/test_codex_arm.py:199. Edge (a)'s OSError branch has no row. The mutant `except OSError: return True` (an unreadable lock taken as empty, which fails open) survived the row. A row costs about 3 lines in that test: patch `codex_arm.os.stat` to raise for the lock's path only and assert the exit-12 document. A real input is a lock whose stat is refused or a dangling link.
F3 (Q6, does not block; the fork is the Lead's): measure/tools/codex_arm.py:252 `named_type` is a second way to name a harness value in a refusal. The first is measure/tools/arm.py:123 `shown`, and codex_arm already imports arm. The two forms differ: `<dict>` against `a dict`, and a cut of the repr against a cut of the value. The header fixed the second form, so failure_class is spec, not the builder's. Reuse is F1 (a).

## Seam and class notes

- Siblings, exit 16 (the dispatch asked): `a reroute notice with no second id`, `a line that is not a JSON object, or has a duplicate key`, `stdout empty` and `two thread.started or turn.completed` carry no value. None leaks.
- Value-carrying neighbours outside exit 16, named with their file: measure/tools/codex_arm.py `take_item` gives exit 15 `error item: ` plus Codex's error message, and `take_line` gives exit 15 `failed turn: ` plus the line's message or error. Both carry stream text verbatim up to main's 300-character cut. The spec allows "harness text cut at 300", so whether this counts as content is for the Lead. `home_why` exit 12 names an entry and a config key: names only, as the spec says. `paused` exit 23 gives the reset value, the adapter's own mark.
- Home names: `skills/.system/.+` (the existing G4 rule) admits any file there, a non-empty `.sqlite-maintenance.lock` included (scratch run: `None`). This is outside this change, and the spec decided it (G4: `skills.include_instructions=false`, the per-run exit-20 kinds check). Named here only because it is the one place the edge-(a) name passes below the top level.
- CI: there is no PR for w/t-11092JHC (`gh pr list --head ... --state all` printed `[]`). This dispatch lets me change no git state, so I opened no draft PR. The ratchets' CI result is unread, and the branch's PR run is owed before the merge.
- Request: the builder's mechanical layer (red-before per new row, the size_ratchet, lint_ratchet and crap_ratchet tails, ci.py --local) was not attached to this dispatch. I used a consistency check instead (Q5 line).

## Spot-checks

- Lock not a model input: spec part 3 item 1 lists the loaded home inputs, and part 4 (exit 20) lists the context kinds. Positive control: `AGENTS.md` and `memories` are found in the same spec by the same grep.
- Zero bytes, non-empty, OSError, nested, directory, skills/.system: scratch script (trail) with the outputs quoted there.
- Type forms and the 300 cut: scratch script, 9 inputs. The `"x" * 61` input is the positive control (it ends with `...` = True).
- Duplication grep: `__name__` and `[:60]` over measure/tools and forge/tools. Hits: arm.py:123-129 `shown` and arm.py:1069 (a plain cut). Positive control: codex_arm.py:259 is found by the same grep.

## Trail

- Read: the dispatch.py header of t-11092JHC; `git diff origin/main...w/t-11092JHC`; the commit message of 61e8b754 (it carries axis 1 and tier); codex_arm.py lines 1-66, 167-260, 262-330, 497-628; spec 20261224-codex-exam-adapter-spec.md parts 3 and 7 (by grep, and lines 140-170); arm.py lines 115-130; test_codex_arm.py by grep.
- `git status --porcelain` before each probe: empty. Base: merge-base a462b573, and origin/main has one store commit since (f02b2f75), no code.
- `python -B -m pytest forge/tests/test_codex_arm.py -q -p no:cacheprovider` (worktree), tail:
  `56 passed in 34.35s`
- Probe 1, `--old "        return False\n    except OSError"`: `probe: --old must occur exactly once and differ from --new` / `outcome: invalid` (my text was in the wrong order)
- Probe 2, empty(): `except OSError: return False` changed to `return True`, `--test ...::test_leftovers_of_a_killed_run_do_not_stop_the_next`: control `1 passed in 2.70s`, mutant `1 passed in 1.22s`, `outcome: survived`
- Probe 3, named_type: `repr(what[:60])` changed to `repr(what)`, `--test ...::test_an_unknown_type_is_named_in_the_refusal`: mutant `1 failed, 5 passed in 3.02s`, the FAIL is the AssertionError at test_codex_arm.py:222 (not import or collection), `outcome: killed`. `git status --porcelain` after: empty.
- Scratch (scratchpad/t-11093JHC-1/check.py, which imports codex_arm only): `zero: None`; `oserror: the home holds a non-empty .sqlite-maintenance.lock`; `nested: the home holds log/.sqlite-maintenance.lock`; `skills nested non-empty: None`; `dir named lock: the home holds .sqlite-maintenance.lock`; `'\u200b'*61 383 ends with ...: False`; `'\U000e0001'*61 623 ends with ...: False`; `'x'*61 83 ends with ...: True`; `'x'*60 80 ends with ...: False`; `item not a dict: none none none`.
- `git ls-files --eol` gives `i/lf w/lf attr/-text` for both files. `gh pr list --head w/t-11092JHC --state all --json number,state` gives `[]`.
- I did not open or list C:/QAFactory/codex-exam-home or ~/.codex, and I ran no live Codex.
