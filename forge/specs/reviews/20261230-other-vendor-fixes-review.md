# t-11731QAK: the Lead's fixes and marks after the other vendor's two reviews, and the printed form

Reviewed: 8974b8b6f and 5c5f900b2 on w/records-20261230d; ac2a61f8e on w/t-11696QAK (its own section below).
Severity words: `blocks` or `fix before merge`. No finding blocks.

## Verdict lines

- whole (8974b8b6f, 5c5f900b2): fit_with_fixes -- every code change does what it says and the ordinary README is unchanged; two marks are wrong (F4, F5), one sibling is left (F2), one unread state is answered `no` (F1)
- `product_docs.py` systems path: fit_with_fixes -- the code is right, its test row does not hold it (F3)
- `product_docs.py` relink refusal: fit -- `a b`, `a#b`, `a(b)` refused; a link that leaves such a folder still passes
- `product_docs.py` record documents: fit_with_fixes -- F1
- `collect_rank.py` refused rows: fit_with_fixes -- F2
- skill sentence (C.7): fit -- true: `readme` reads the overview inside `--package`
- phase 4 spec: fit_with_fixes -- F6
- marks: fit_with_fixes -- table below
- ordinary release: fit -- old and new tool over one package (`forge/product-docs.json`, notes 1.3.0, three systems) gave the same sha256, 69d6416c...; `inventory` on the tree is the same too

## Findings

**F1. fix before merge. `forge/tools/product_docs.py::record_texts` (the `answers` line).** `os.path.isfile` turns every error into False, and `there` asks only `lstat`. A document that is a link whose target may not be asked (permission, a loop) is printed `no`: an unread thing reported as absent. Tool spec 6.3 orders `cannot judge`, exit 2, for "a document's path that cannot be reached". Before the commit it said `yes`, also wrong. Shown with a stand-in for `stat` (this account may not make links): `docs/far.md: no (far)`; with the fix `REFUSED: docs/far.md: PermissionError`. Fix, with `import stat` at the top:

```python
def file_there(root, rel):
    """True when a file stands at the path. A folder or a link to nothing is none; a target that cannot be asked is a refusal."""
    if not there(root, rel):
        return False
    try:
        return stat.S_ISREG(os.stat(os.path.join(root, rel)).st_mode)
    except FileNotFoundError:
        return False
    except OSError as exc:
        raise ratchets.Refuse("%s: %s" % (rel, ratchets.describe(exc)))
```

and `"yes" if file_there(root, path) else "no"` in `answers`. In spec 6.3 the row "per document" ends: ``or `no` when no file stands there (nothing, a folder, a link to nothing)``.

**F2. fix before merge. `measure/tools/collect_rank.py::render`, the same condition in the seven other blocks.** A pack with `findings: [7], words: 7, return: [{}], doubt: [1], paths: [1]` prints five `rows not read` notes and then `none` under all seven blocks. That is what mark 3 calls real for REQUESTS. Fix (run on: all refused, clean empty, one good beside one refused, no pack; only the first changes):

- beside `JUDGED`: `SOURCE = {"RETURNS": "return", "FINDINGS": "findings", "DOUBTS": "doubt", "WORDS": "words"}  # the other blocks but REQUESTS: paths`
- `read_pack`: `"refused": set()` in the dict `pack`; `pack["refused"].add(kind)` first under `if bad:`
- `report`: `refused = set().union(*(p["refused"] for p in packs))` before the loop over `BLOCKS`, passed to `render` as its last argument
- `render`: `return out if rows else [block, "  none read, rows refused: see above" if SOURCE.get(block, "paths") in refused else "  none"]`
- `20261226-collect-skill-spec-b.md`, the line "each block with `none` when empty": add ``, or `none read, rows refused: see above` when a pack's rows for it were refused and none was read``

**F3. fix before merge. `forge/tests/test_product_docs.py`, row "systems in a nested folder".** It proves that `{systems}` has some value, not the right one: the mutant `p[1]` (the old index, which prints `bin` as a system) survived. Replace its `start` and expected text; the refusal then shows the value (run: `the package holds no z-1.md`):

```python
    ("systems in a nested folder", {**RELEASE, "release": {**RELEASE["release"], "systems": "dist/bin", "start": ["[s]({systems}.md)"]}},  # the refusal shows the value
     {**SHIP, "rel/package/dist/bin/z-1/p": ""}, README, 2, ["the package holds no z-1.md"], []),
```

**F4. fix before merge. Mark 4 of the collect review is wrong.** It says each wrong value stays in that project's own line. Route lines add up all projects: `work: 2 of 2 projects, ... price  5, USD 1` when the second project's currency is empty. `factory/docs/collect.md` also says "You may change text between quotes", so blanking an id is an allowed edit: two requests with `request: ""` are counted as one, `0 not whole`, no note. Real for the id and the currency; `open` above `handed` is a number, so taste stands there. Fix in `collect_rank.py`:

- `request_form`: after the type test of `request` add `and re.fullmatch("r-[0-9a-f]{8}", row["request"])`
- `price_form`: after the type test of `currency` add `and re.fullmatch("[A-Z]{3}", row["currency"])`
- test: `bad += [asked("x", request="hidden"), asked("x", price=[("", "1", "1")])]`, and `11 in 5.json` becomes `13 in 5.json`
- spec section 4 item 1: `request` of the form `r-` and 8 hex, `currency` of three capital letters

These are the writer's own forms (`journal.go::validID`, `pack.go::currencyRe`). The reader's 23 tests pass over the code of F2 and F4 together; the two new test rows were not run.

**F5. fix before merge. Mark 8 of the product-docs review is wrong.** Its reason: such a merge changes nothing the files' own commits do not tell. Counter-case, run in a scratch repository: C0 changes the package and is released; a side branch cut before C0 changes the same file; the merge takes the side's file. C0 is undone. The log of step 5 prints only the side's commit; the merge and its `docs:` line are missing. `--merges --full-history` lists it. So the last sentence of step 5 in `forge/specs/20261222-first-release-notes.md` ("so a merge's own edit of the package is listed") claims too much. Replace the sentence that begins "Merges are not filtered out":

> With the path limit git shows a merge only when it differs from each of its parents on those paths. A merge that took one parent's package whole is not shown, though it may undo a released change: the same command with `--merges --full-history` after `git log` lists it, among merges that only brought others' commits.

That second list is long: 110 merges in cf768857..origin/main. The same claim in `20261227-release-readme-spec.md` section 6 is a built node's record.

**F6. fix before merge. `forge/specs/20261227-collect-phase4-spec.md` now contradicts itself.** Section 2.1 puts the flow first; two places still say otherwise.
- Section 3 item 2: "(`b.plan(id)` first; no plan read:" becomes "(the request's flow first, then `b.plan(id)`; no plan read:".
- Section 3, `otherwise`, row `route word`, known cases: put "a flow of the table; with no flow, " before "a read plan's word"; in the last cell "`other` (outside the list)" becomes "`other` (a flow or a word outside the list)".

**F7. fix before merge. Mark 1 of the product-docs review: real as a text, not taste.** Run: a landing that changes mapped code and deletes its page is a `miss`; after a later commit brings the page back the same landing reads `good 1 of 1`. Spec 6.4 says "a deleted page is no edit" and lists its accepted quiet goods; this one is not there. No code is owed for a weekly count. In `20261227-product-docs-tool-spec.md`, after "Quiet and accepted:" add:

> a landing that deleted its page, once a later commit brought the page back (`there` asks the checkout, not the landing's tree);

## The marks

| review | mark | right? |
|---|---|---|
| product 1 | taste | no: F7 |
| product 2 | taste | yes: only a page named `none` meets it, and it is a loud miss |
| product 3 | false | yes for a folder that exists (`hit("src/ui", "src/ui/", True)` is True); for a mapped folder not yet on disk the flag is False and the page is not named |
| product 4, 5 | real | yes, both fixed |
| product 6 | real; the folder entry taste | yes with F1; `blocks` names it only for a block with the key `page`, otherwise exit 0 and `not placed yet` |
| product 7 | half real | yes; the sentence on writing nothing stands in A of the skill, not in C |
| product 8 | taste | no: F5 |
| collect 1 | false as a leak | yes; two carriers are off: a currency can come from the person's own rate correction, held to three capitals; the closed lists of route and stage stand in `numbers.go`, `sift` checks a word form |
| collect 2 | real as a text | yes: `windows` gives none, `found` counts the rows read |
| collect 3 | half real | yes, with F2; after the fix the older row stands beside `not counted in 1 pack` |
| collect 4 | taste | no: F4 |
| collect 5 | taste | yes: it needs ten packs of one project in one second; that a pack takes longer is `estimate, not verified` |
| collect 6 | real | yes, with F6 |

The counts under the marks then read: product docs, of eight: 6 real, 1 false, 1 taste; collect, of six: 4 real, 1 false, 1 taste.

## Q1 to Q12

- Q1 fit to the spec: fit_with_fixes -- F1
- Q2 silent points: fit -- `bin/` is now accepted, `./bin` and an empty value still refuse
- Q3 seams: fit -- edits are local, nothing reordered
- Q4 class: fit_with_fixes -- F2, F6
- Q5 tests: fit_with_fixes -- F3. The folder row and the `a b` row would have shown the old fault (old tool: `yes`; README written). The refused-rows row would too: the old code gives `2 packs`. No test holds `requests: []` -> `none`; the code is right there (run). Volume: 7 test lines added, 7 code lines.
- Q6 duplication: none found: grepped `isfile`, `there(` and the note `rows not read` in both tools
- Q7 quality: fit -- no new function, no nesting
- Q8 line ends: fit -- no CR in the six files, before or after
- Q9 ratchets: not judged -- no pull request found for w/records-20261230d, so no CI run to read; open one before the merge
- Q10 architecture, variety: fit_with_fixes -- F1 is an unknown given a silent answer; no stage is stopped
- Q11 judgment in code: fit -- presence and shape only
- Q12 one road: fit -- no language, project or harness name enters
- factory node: n/a -- forge tools, no package file changed
- otherwise: fit_with_fixes -- tried: a system folder with a loose file (skipped), a target not askable (F1), a blank id (F4)
- class completeness: walked file kinds (file, folder, dangling link, target not askable), path depth and spelling, link characters, all seven other blocks, all refused / some refused / empty / absent

probe: `p[len(under)]` -> `p[1]`, `test_table`: control 39 passed, mutant 39 passed, `outcome: survived` (F3). Two earlier calls were refused for the form of `--test` before any mutant was made (`outcome: invalid`), so the three runs are spent.
replacement texts: F1 to F7 re-read; code of F1, F2, F4 and the row of F3 run in memory or scratch; not re-read: none

## ac2a61f8e, the printed form

**Verdict: fit_with_fixes** -- no requirement is lost, nothing blocks the landing; three lines read less clearly than before.

- Lost or changed: none in substance. `--cause` for a reject, `--by` and `--run` for an accept, the 18 edges and the attribution line all stand. Gone: the retro id (its origin stays in `20261225-forge-fixes-lead-decisions.md`) and "not a refusal". The commit message is off: the text still begins with `reminder:`.
- Still true: yes. "since the session's start, a compaction or a clear" says what the old words said.
- Quoted elsewhere: no test, tool or page of `forge/docs`, `.claude` or `forge/COORDINATOR.md` quotes the old words; only records under `forge/specs` and `forge/archive` do. Control: the same grep finds the new words in `budget.py` and `dispatch.py`.

**P1. fix before merge.** `not judged` alone does not say by whom; a reader can take "not judged: state a defect class by its cause" as optional. Key K6 of `20261228-retro-n1-dispatch-hints-review.md` asked for these words for that reason. Say it once, in the head line:
``"requirements of `dispatch.py new`, before the first attempt (`not judged`: `new` does not check it):",``

**P2. fix before merge.** "not judged: no attribution line ... in the dispatch: the builder's" lost its verb. Write:
`"- not judged: write no attribution line (Co-Authored-By and the like) in it: the builder's duties line rules it",`

**P3. fix before merge.** The journal line lost the option name `--event`, and `--run` can be read as owed by a reject, which `journal.py::vet_b18` refuses. Write:
`"- journal.py: --note at most %d characters; --event reject needs --cause, --event accept --by, and after a builder --run" % journal.NOTE_MAX,`

Size, measured in the test's own world: 9,432 bytes now; 9,465 by count with P1 to P3; the limit is below 9,500. Each line is ASCII and under 200 characters. The test copies the real `forge/COORDINATOR.md`, so about 34 more bytes in its Dispatch form section turn it red again.

Tests: `test_hooks.py -k "form or remind"` 26 passed; `test_dispatch_paths.py -k "requirement or ascii or form or printed or line"` 48 passed. The size test would show the claimed fault: it asserts the byte count of the whole context. No test reads the meaning of the words.
probe: none -- wording only, no new behaviour.
Q6: none found (old words grepped). Q7, Q8: fit, no CR, no Cyrillic. Q9: the run of pull request 429 was not read. Q12: fit. Other questions: n/a, words only.
replacement texts: P1 to P3 re-read.

## Trail

- Read: both reviews with their marks; both diffs; `product_docs.py` and `collect_rank.py` whole; the rows of `test_product_docs.py`; `test_requests_ranked`; `numbers.go`; `capture.go::windows`; `factory.go::found`; `journal.go::StageRows`, `validID`; `pack.go::sift`; `collect.go::create`; `dispatch.py::hit`, `product_owns`, `docs_lines`; tool spec 6.3, 6.4; release spec 2, 3, 6; phase 4 spec 2 to 4; `forge/TESTING.md`; ROLES.md, critic.
- `python -B -m pytest -q forge/tests/test_product_docs.py measure/tests/test_collect_rank.py`: `103 passed in 28.15s`, tree clean before and after.
- Scratch, all under the session scratchpad `t-11731QAK-1`: old tool against new (`edges.py`), git histories (`hist.py`), the fixes (`fixes.py`), the byte count (`size.py`).
- Not done: links on disk (no right to make them here); Go tests (no Go file changed).
