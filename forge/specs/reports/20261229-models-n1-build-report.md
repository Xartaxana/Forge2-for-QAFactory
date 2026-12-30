# Build report: t-11555ZSB, models one file, node 1

Branch `w/t-11555ZSB` in `C:/QAFactory/forge2-wt/t-11555ZSB`: ab6ca7347, 48117e854. Not pushed. Base 76a79a8e4 (origin/main has since moved to d9901b863).

## Needed from integration

`forge/worklist.yaml`: the record `L-737ZSB` is uncommitted in the main checkout and is neither in this branch nor on origin/main. `ci.py --local` is red on `refs` alone, two findings:
`card line names L-737ZSB: not in the work list` (`forge/tools/models.py`, `forge/tests/test_models.py`). The record has to reach the branch or main before the push.

## dispatch check

1. Claims: `models` stands in neither workflow file -- holds (grep `.github`: 0; control `project`: 4). `spend.py::posts` reads the line with its quotes and `budget.py` strips them -- holds. One `rule-reworded` line makes `rule_cuts.py` green -- holds (CI row ok). `seeded.py` reads a role page at a commit -- holds. Draft 5.x was not checked (nodes 2, 3).
2. Parts: fit, except that the card line the dispatch orders names a record the branch does not hold (above). Silent edges, all taken the simplest way:
   - `models.json` with a UTF-8 mark: refused, as the reader the draft names (`project._parse`) refuses it for `project.json`. A Windows editor may write one.
   - A place holds a key-like value: printed as `(looks like a key, not printed)` (I1).
   - `null` place that cannot be read: `left as it is: none`.
   - `apply` with nothing to change still prints the "start a new session" line.
   - `show` with a `null` scout: the whole gateway line is left out.
3. Outside owns: `forge/worklist.yaml`, the record above.
4. Mechanism line of the dispatch: not printed. Mechanism paths touched (`dispatch.mechanism_paths`), all in ab6ca7347: `forge/COORDINATOR.md`, `forge/ci-jobs.json`, `forge/mechanisms.json`, `forge/project/models.json`, `forge/tools/models.py`, `forge/tools/rule_cuts.py`, `forge/tools/spend.py`.

## Plan

| Item | State | Files |
|---|---|---|
| 3.1 the program | DONE | `forge/tools/models.py` |
| 3.2 the home's file, CI row, three mechanism rows | DONE | `forge/project/models.json`, `forge/ci-jobs.json`, `forge/mechanisms.json` |
| 3.3 `spend.py::posts` | DONE (no test row) | `forge/tools/spend.py` |
| 3.4 texts | DONE | `forge/COORDINATOR.md`, `forge/docs/checks.md`, `forge/docs/roles.md` |
| 3.5 tests | DONE | `forge/tests/test_models.py` |
| 3.6 the head's model line | DONE | `forge/tools/rule_cuts.py`, `forge/tests/test_rule_cuts.py` |

## Deviations from the draft

- Key-like net: the id pattern anchors `sk-` at the start or after `/`, so a key pasted as a service name (`services: sk-...: lacks ...`) was printed; a test row went red on it. `parse` now tests every word of the whole fault and replaces the fault with `a name in it looks like a key; it is not printed`.
- The upstream fault reads `services: first: upstream must be https://host/path (...)`: it has the `services: ` prefix of the shape chain.
- A TOML that does not parse says `not valid TOML`, without the parser's text, which may quote the file.
- `check` door: `bring it back from git` for an absent place and for `holds no model`, `mend it` for an unreadable one.
- The home's `codex.scout` is `gpt-6-luna`, the value that stands; the draft's example has `null`.
- Size: `models.py` has 298 nonblank lines against the estimate of 175. Branch count: 224 added test lines against 365 added code lines.

## Verification (after the last commit, 48117e854)

`python -B -m pytest forge/tests/test_models.py forge/tests/test_rule_cuts.py forge/tests/test_spend.py -q -p no:cacheprovider`:

```
168 passed in 31.06s
```

`python -B forge/tools/ci.py --local --head HEAD`:

```
ok lint, clone, size, suppress, secrets, words, rule-cuts, worklist, landing, project, models, universality, carry, rates, ties
FAIL refs (exit 1)   -- the two findings above
failed: refs
```

`vulture_ratchet.py`: exit 0, so `made` and `text_of` are not called unused (the tests use them).

Can fail: with `HEAD_MODEL` made to match nothing (in process), the head row gives `cuts: 1 fragments`; with the JSON form broken, `swapped` raises; the service-name row was red before its fix.

Complexity (`crap_ratchet.py --local --list`, no coverage), none above 20: `models.py` `_head` 13, `_joints` 12, `check` 8, `swapped` 8, `_services` 7, `apply` 7, all others 6 or less; `rule_cuts.read` 4; `spend.posts` 5.

## Effect claimed

`apply` carries the file into the twelve places and changes the model's bytes alone. Least check that could refute it: change one value in `forge/project/models.json`, run `apply`, read `git diff` (expected: one value on one line).
Unproven: that a host reads the written value (in particular the quoted `@` id in a role page); `apply` on the real checkout with a changed value; Linux; `os.replace` keeps no file mode of the old file (no spec line on it); CI with coverage.

For node 3: a freshly started or updated project has no `models.json` on this branch alone, so the new CI row is red there until node 3 lands (read from draft 5, not run).

similar:
- `grep -rnE 're\.(search|match).*model:|\["model"\]|get\("model"\)|tomllib\.load' forge/tools forge/hooks measure/tools` -> `spend.posts`: changed too; `budget.astray`: differs, already strips quotes, a hook that stays quiet on doubt; `other_vendor.py` over `critic.toml`: differs, `tomllib` on one file; `seeded.py` `MODEL_LINE`: differs, rewrites a fixture page, outside owns. Control: the same command finds the new `models.py` lines.
- `grep -rn "os\.replace(" forge/tools forge/hooks` -> `install.py` `.forge-new`: differs, node 3's file, and `_write` also keeps a link; the other writers: differs, their own stores.
- front matter (`grep` for `---` in `forge/tools`, `forge/hooks`) -> `codex_arm.py`: differs, it cuts the head off, reads no key.

friction: n/a for existing tools. New: `models.py show | apply | check`, one call each, no earlier tool.

tests not written: `spend.posts` with a quoted id -- `test_spend.py` is not in owns.

carry: none (no carry row in the dispatch).

Needed beyond `given:`: `spend.py`, `budget.py` (lines of `astray`), `COORDINATOR.md`, `checks.md`, `test_rule_cuts.py`, `test_home.py`, `TESTING.md`, `siblings.md`, `ROLES.md`, the role and Codex files.

snag: `models.json` saved with a UTF-8 mark is refused with `not valid JSON (Unexpected UTF-8 BOM ...)` -> a Windows editor user gets a red row -> cut the mark in `parse`, one line, if the Lead wants it.

Processes left running: none. Temporary files: `scratchpad/t-11555ZSB-edit.py`, `scratchpad/t-11555ZSB-ci.log`.
