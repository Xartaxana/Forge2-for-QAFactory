# Code gate: product documentation tool, node N1 (t-11137OFO, critic, 27.12.2026)

Reviewed: commit 8f2d760a on `w/t-11137OFO` against 1ec5a805, six files, by spec sections 3 to 5, 7, 8, 10. "Run" means run in my own scratch clone.

## Verdict

- node N1: fit_with_fixes -- F1 to F6, none blocks the merge; all are for this round, and all fit inside 340 lines
- `forge/tools/product_docs.py`: fit_with_fixes -- F1 to F4
- `forge/tests/test_product_docs.py`: fit_with_fixes -- F5
- `forge/mechanisms.json`: fit_with_fixes -- F6
- `forge/product-docs.json`, `forge/ci-jobs.json`, `forge/tests/test_ratchets.py`: fit -- as spec 3.2 and 5.6 write them
- Q1 fit to the spec: fit_with_fixes -- F1 (edge 1), F2 (edge 8), F3 (edge 10); the other edges answer as written
- Q2 silent points: fit_with_fixes -- F1 (`timeout_s` of 0), F4; the builder's named settlements are fit (k6)
- Q3 seams: fit -- one row appended, three rows appended, two local edits; nothing reordered
- Q4 class completeness: fit_with_fixes -- line below
- Q5 tests: fit_with_fixes -- 59 nonblank test lines against 280 code lines; two of three mutants survive (F5)
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `subprocess.run(`, a compiled `<!--` pattern, a compiled backtick fence over the tools; the nearest, `rule_cuts.py:33` FENCE_RE, does not measure the run. The clone ratchet is green
- Q7 CODE QUALITY: none found: read whole; longest functions `blocks` and `split`, about 30 lines, nesting 3; complexity 17 and 15 (limit 20)
- Q9 ratchet raises: none -- no ceiling, baseline or allow row changes
- Q10 architecture, VARIETY: fit -- no factory invariant touched; an unknown value is printed, never a silent pass, except F1 and F2
- Q11 role's judgment in code: fit -- the code compares and counts; whether a page is true stays with a role
- Q12 one road: fit -- product facts stand in data rows only; no exclusion added
- factory node: fit -- nothing in `factory/` changes; no harness is named or needed (spec section 1)
- otherwise: fit_with_fixes -- tried: another `from` word (exit 2); another block source key (exit 2); a list line with another bullet (counted, shown); a usage line with no name (not read); a list file spelt `./` (F4); a longer fence run (F2); a mark in another form (finding, or text when foreign)
- probe: 3 mutants, all restored by the runner; each had a green control beside it:
  - `if isinstance(exc, NoList) and quiet:` to `if quiet:` -- killed (`faults under marks`)
  - `if not quiet or name in standing:` to `if not quiet:` -- **survived**
  - `if missed:` to `if False:` in `from_files` -- **survived**
- CI: 0 Actions runs for 8f2d760a; the `product-docs` job itself is not judged until the pull request's run
- replacement texts: F1 to F6 re-read, applied together and run; not re-read: none

## Findings

**F1. Two definition faults end in a traceback, exit 1, which reads as "a finding"; a third is quiet. `product_docs.py:67-74`, `:93`. Edge 1. Not blocking.**
- `"timeout_s": 1000000000000`: `OverflowError`, traceback, exit 1. Must be exit 2 naming the kind.
- `"sub": "(?P<{name}>[a-z]+)"` with a command named `a.b`: the check with `x` passes, the real name does not compile; `re.error`, traceback, exit 1.
- `"timeout_s": 0` or `-5`: `timed out after 0 seconds`, a `NoList`, so under a mark a definition fault is `nothing yet`, exit 0.

**F2. A broken fence is `same:`. `product_docs.py:217`. Edge 8. Not blocking.** Page: the block opened by four backticks and `text`, closed by three. Run: `same: docs/a.md cli`, exit 0. The fence never closes, so the rest of the page is shown as code. A backtick inside the info string passes too. The code follows the words of spec 5.3 ("cuts ... down to them"), but edge 8 allows only the info string to be ignored.

**F3. A source line with an indented fence passes. `product_docs.py:237`. Edge 10. Not blocking.** A role's line `-  ` followed by three backticks gives the item " ```" (one leading space). Run: the block is `same:`, exit 0, though a fence indented by up to three spaces closes the block early.

**F4. A role's list spelt another way is judged as a page. `product_docs.py:174-176`. Not blocking.** `"list": "./docs/s.md"` with `docs/**/*.md`: the list stays among the pages. Run: its marks are judged, exit 1. In N2 it is worse and silent: `complete` would find every item named in its own list, 100 %.

**F5. Load-bearing behaviour with no row. `test_product_docs.py:34-49`. Not blocking.** The two survivors above: a block on a page whose quiet kind has no list must be exit 2 (spec section 7), and with the branch dropped the tool answers exit 0; a path that `item` does not match must be exit 2. Edge 10 has no row either, and "closed with no open block" (edge 6) is never asserted.

**F6. A mechanism row says more than N1 does. `mechanisms.json`, row `forge/product-docs.json`, `pays`. Not blocking.** "the author of a new page, kind or code folder, who adds its row": the file holds no `code` key until N2, and the tool reads none.

## fixes:

All of them applied together in a scratch clone: `16 passed`; tool 280, test 60, sum 340; lint, clone, vulture, suppress and size exit 0; `inventory` still 24, 8 and 2 items, `blocks` the same three lines. On the old tool, the new rows `changed line`, `timeout is no limit` and `source breaks a block` fail by assertion.

1. F1, line 67: `if not command or limit < 1:`; line 68, the message: `"%s: command is empty or timeout_s is below 1" % where`.
2. F1, line 72: `except (ValueError, OverflowError) as exc:`.
3. F1, line 93: `finds = [] if sub is None else rx(sub.replace("{name}", re.escape(name)), where + ".sub", 1).finditer(hit.group(2) or "")`.
4. F2, lines 217-218: `if lines:` and under it `lines[0] = re.sub(r"^```[^`]*$", "```", lines[0])  # a longer run is another fence: it differs`.
5. F3, line 237: `if line.lstrip().startswith("```") or LOOSE.search(line):`.
6. F4, line 174: `lists = {os.path.normpath(need(kind, "list", str, "kinds." + name)) for name, kind in ...`; line 176: `if os.path.normpath(page) not in lists]`.
7. F5, row `absent program`: `data({**CLI, "command": ["no-such-program"]}, built=False)`. `no known line` keeps the unmarked case.
8. F5, row `faults under marks`: add the kind `c={"from": "files", "files": ["*.md"], "item": "^(x)$"}` and the text `"kinds.c.item"`.
9. F5, `LOOSE`: put `"<!-- /generated -->\n" + ` in front; row `bad marks`: add the text `"closed with no open block"`.
10. F2, row `changed line`: add the page `"docs/b.md": BLOCK.replace("```text", "````text")` and the text `"docs/b.md::cli differs"`.
11. F1, replace the row `timeout is text` by `("timeout is no limit", data(a={**CLI, "timeout_s": "300"}, b={**CLI, "timeout_s": 0}, built=False), {}, "inventory", 2, ["kinds.a: key timeout_s", "kinds.b: command"], []),`.
12. F3, new row: `("source breaks a block", data(ROLE), {"screens.md": "-  ```\n"}, "blocks", 2, ["would break the block"], []),`.
13. F6: `"pays": "the author of a new page, kind or block, who adds its row."`. The `280` in the tool's row stays true after the fixes; measure it again.

Traced old against new: the whole adversarial set. Only the answers named in F1 to F4 changed, and the wording of two messages.

## Answers

- **k1.** 1: F1, otherwise right (16 faults, each unmarked, under `built` false, under `nothing_yet`: 48 runs, exit 2). 2, 3, 4, 5, 7, 9, 11, 13, 14: right. 6: right. 8: F2. 10: F3. Right with no row: 10 and "closed with no open" (cheap, fixes 9 and 12); both marks at once; edge 11; edge 13, whose reader is `ratchets.read_json` and `text_file`; a real timeout (costs a second, leave it out).
- **k2.** Plan gate inputs: F1, quiet misspelt `from` and bad pattern: exit 2. F2, three bullets: 1 item, 2 not read, both shown. F9, `up-all | up-one | v2 | V3 | _x`: five items; `--dry add` and `[add` are lost, as the spec states. F12, `"timeout_s": "300"`, `"named": 5`: exit 2. F13, `built` false, `page` given, program absent: `not placed yet`, exit 0. F15: a fenced block and a foreign comment are text. F18: the message names the mark that is set, or both.
- **k3.** No. `grep -ci factory`: tool 0, control on the data file 7. Outside the data file only the CI row's `setup: ["go"]`, which the spec prescribes.
- **k4.** The `34` edit, the CI row and both test edits are right; the tool's row was truthfully cut after `complete` left; F6 is the one untrue phrase. In the clone, exit 0: size (`101 of 149`), refs, lint, suppress, vulture, clone, universality, rule_cuts, landing, `ci.py check`; `test_ratchets.py`: 252 passed. Not run: `crap_ratchet.py`, which runs the whole test set; by its own `function_rows` the highest complexity is 17, and coverage of the tool by its test is 95 %. That job is for CI.
- **k5.** Strongest first, yes; every expected value stands in spec 5.1 to 5.5 or 10. The data-joint row is weak but prescribed. Weakest rows, first to cut: `timeout is text`, then `one list empty`. Add one row (fix 12). Not named by the builder: the world is built per row, not once per module (spec 5.5). Rows need different pages and the file takes 0.3 s, so I propose no change.
- **k6.** All fit. The two added parameters serve messages the spec demands; `matched` removes a copy. A block's `kind` checked even when quiet is the loud direction; an empty group 1 as unread is too. `split` without `prose` is right while nothing reads it.
- **k7.** Extended, not rewritten: `split` (third value), `survey`, `inventory`, `run`. Edited in place: `check_named` must return the pattern, and its default `{item}` is a placeholder, not the default of spec 5.4; `source_of` and `wanted` know only `kind` and always add a fence; `(<n> lines ready)` subtracts two fence lines, wrong for a table; `compare` must hand positions to `--write`.
- **k8.** By run: CRLF page `same:`; ASCII locale prints escapes, no crash; a script with no execute bit or of an unknown format is exit 2 with the system's error; a page with a byte order mark is exit 2 naming the file. By reading, Windows: `files_of` gives forward slashes, and fix 6 normalises both sides alike; a `.cmd` or a shebang script does not start without a shell (exit 2, but `nothing yet` under a mark); a relative `command[0]` is looked up from the caller's folder, not `cwd`; a program that prints in a local code page gives replacement characters; a hung grandchild may hold the tool, as spec 5.1 states. The first product's `go` meets only the last. Nothing ran on Windows.

## Seam and class notes

- A fence opened on a list bullet's own line (`- ` and three backticks) is not seen as an opening, so its closing line opens one, and a block below is reported as `closed with no open block`. Loud, and the pattern is the spec's; a fence on its own line avoids it.
- `blocks` with `built` true and empty `kinds` is exit 0; spec 5.2 gives that refusal to `inventory`.

class completeness: walked axis 1 (`factory_build.py`, `install_smoke.py`, `verbs_test.go`: other actions, unchanged); definition faults across every key of the three `from` words and three mark states; numbers; sixteen mark spellings; fence forms; path spellings of `list` and `page`; encodings and line ends.

## Spot-checks

- Coordinator's layer: `15 passed`, both command outputs, 280 + 59 lines: reproduced. Session A's pages in a second clone: `same: factory/README.md commands`, `1 compared, 0 different`, exit 0.
- Builder's complexity 17 and 15, coverage 95 %: reproduced. "Six mutations each turned a row red": not contradicted, but two of mine survive.

## Trail

- Read whole: the spec, the plan verdict, `TESTING.md`, the tool, its test, the data file, the diff, `mutate_once.py`. In part: `ratchets.py` (the helpers used), `install_smoke.py`, `crap_ratchet.py` (names), `siblings.md` (axis 1).
- Not opened: `forge/specs/recon/20261227-factory-usage-output.txt` (the real program was run instead).
- Run, scratch `t-11137OFO-3`: `adv.py`, `adv2.py` (the adversarial set), `fix.py` (the fixes, applied in clone `fixed`), the ratchets and tests named in k4, `mutate_once.py` three times on `clone`, `gh api .../actions/runs?head_sha=...`: 0.
- The builder's worktree: status empty, HEAD 8f2d760a.

## Fix round 1, checked by the coordinator (27.12.2026)

Base: the reviewed head 8f2d760a, an ancestor of the fix commit eaba1386. The fix diff: tool 9 lines changed for 9, test 8 for 7, one mechanism row. Border 0: no new function, branch of logic, state or write path; every changed line is one the `fixes:` list writes.

- fix 1: fixed -- `output`, `if not command or limit < 1`, the new message
- fix 2: fixed -- `output`, `except (ValueError, OverflowError)`
- fix 3: fixed -- `from_command`, `sub` compiled through `rx` with the real name
- fix 4: fixed -- `plain`, the first line cut only when it is three backticks and an info string with no backtick
- fix 5: fixed -- the source check, `line.lstrip().startswith`
- fix 6: fixed -- `pages`, `os.path.normpath` on both sides
- fix 7: fixed -- row `absent program`, `built=False`
- fix 8: fixed -- row `faults under marks`, kind `c`, text `kinds.c.item`
- fix 9: fixed -- `LOOSE` fixture and the text `closed with no open block`
- fix 10: fixed -- row `changed line`, page `docs/b.md`
- fix 11: fixed -- row `timeout is no limit` in place of `timeout is text`
- fix 12: fixed -- new row `source breaks a block`
- fix 13: fixed -- `pays` of the row `forge/product-docs.json`; the tool is still 280 lines

- Q1 fit to the spec: the three edges the verdict named now answer as the dispatch wrote them; the spec's sentences in 5.1 and 5.3 are brought in line by the coordinator in the same commit
- Q2 silent points: `timeout_s` below 1 is a definition fault under any mark
- Q3 seams: no row moved, no file added
- Q4 class completeness: the verdict's class walk stands; the fixes add no new class
- Q5 tests: 16 rows; the two surviving mutants now have rows (fixes 7 and 8)
- Q6 duplication: none added
- Q7 quality: touched functions 3 to 12, limit 20 (the builder's list)
- Q9 ratchet raises: none
- Q10 architecture: unchanged
- Q11 role's judgment in code: unchanged
- Q12 one road: unchanged

Run by the coordinator on eaba1386: `python -B -m pytest forge/tests/test_product_docs.py -q -p no:cacheprovider`: `16 passed in 0.33s`; `inventory`: 24, 8 and 2 items; nonblank lines 280 and 60.

Dropped knowingly (seam notes of the verdict): a fence opened on a list bullet's own line is loud already and follows the spec's pattern; `blocks` with `built` true and empty `kinds` is exit 0 because spec 5.2 gives that refusal to `inventory`.
