# t-11736QAK: re-review of the two fix diffs

Reviewed: 35d00a185 on w/records-20261230d against `20261230-other-vendor-fixes-review.md`; 2676ec47d on w/t-11711QAK against `20261230-run-closing-code-review.md`. Only the fixes and what the Lead added. Severity words: `blocks` or `fix before merge`.

## Verdict per diff

- 35d00a185: fit_with_fixes -- all seven fixes stand as the verdict wrote them; the two added tests leave part of the new behaviour unheld (A1, A2), two marks keep a wrong reason (A3). Nothing blocks.
- 2676ec47d: fit -- the code and the test are the verdict's patch to the byte; the draft and the row say the same. Before landing the branch needs main merged in: one conflict (L1).

## Line per fix

35d00a185
- F1 `file_there`, spec 6.3: fit in code and text -- its new test does not reach the door (A1)
- F2 the seven other blocks, spec b: fit in code and text -- its new test holds five of seven blocks (A2)
- F3 the nested-systems row: fit -- the refusal shows `z-1.md`; the old index would print `bin.md`
- F4 id and currency, 13 rows, section 4 item 1: fit -- the forms equal `journal.go::validID` and `pack.go::currencyRe`; `fullmatch` lets no newline through
- F5 publishing step 5: fit -- word for word
- F6 route in phase 4 section 3: fit -- both places
- F7 quiet goods of spec 6.4: fit -- word for word
- marks: fit_with_fixes -- product 1 and 8 and collect 4 are now right; the counts add up (product: 6 real, 1 false, 1 taste; collect: 4 real, 1 false, 1 taste); A3 is left

2676ec47d
- 1 `--free` with no folder (R17 both ways): fit
- 2 a key with no words (R18, R19): fit
- 3 the test: fit
- 4 tidiness: fit
- 5 `287 nonblank lines`: fit -- `grep -c .` gives 287
- draft, R17 to R19 and the line "Not written as rows": fit -- the last one is the Lead's own, and true

## Findings

**A1. fix before merge. `forge/tests/test_product_docs.py::test_a_document_that_cannot_be_asked_is_refused`.** It calls `file_there` itself, an internal function. The claim is that `inventory` refuses. Failure: put the old expression back in `record_texts` (`there(...) and os.path.isfile(...)`), and every test stays green: the only other rows on documents are a file, nothing and a folder, where old and new agree. By reading, not run. Replace the whole test (13 lines for 7; the branch then adds 31 test lines against 31 code lines):

```python
def test_a_document_that_cannot_be_asked_is_refused(tmp_path, capsys, monkeypatch):
    real, row = os.stat, {"file": "w.json", "list": "r", "id": "id", "state": "s", "live": ["open"], "doc": "doc", "match": "docs/*.md"}
    def refuse(path, *args, **kwargs):
        if str(path).endswith("far.md"):
            raise PermissionError(13, "no", str(path))
        return real(path, *args, **kwargs)
    (tmp_path / "docs").mkdir()
    for rel, text in {"docs/far.md": "x", "screens.md": "- x\n", "w.json": json.dumps({"r": [{"id": "A", "s": "open", "doc": "docs/far.md"}]}),
                      "d.json": json.dumps({**data(ROLE), "texts": {"files": [], "records": [row]}})}.items():
        (tmp_path / rel).write_text(text)
    monkeypatch.setattr(product_docs.os, "stat", refuse)
    assert product_docs.main(["inventory", "--root", str(tmp_path), "--data", "d.json"]) == 2
    assert "cannot judge: texts.records: docs/far.md: PermissionError" in capsys.readouterr().out
```

**A2. fix before merge. `measure/tests/test_collect_rank.py::test_refused_rows_are_no_empty_block`.** One pack refuses findings and paths together, and a block with no entry in `SOURCE` falls back to `paths`. So with `"FINDINGS": "findings"` deleted from `SOURCE` the test stays green, while a pack with `findings: [7]` alone prints `none` again. RETURNS and PATHS are not asked at all. Same size, one kind at a time:

```python
def test_refused_rows_are_no_empty_block(tmp_path, capsys):
    # expected from: spec b, Output: a block whose rows were refused says so, and no other block does
    for kind, said in (("paths", ["MISSING", "PATHS", "OTHER ACTIONS"]), ("return", ["RETURNS"]), ("findings", ["FINDINGS"]), ("doubt", ["DOUBTS"]), ("words", ["WORDS"])):
        out = rank(capsys, tmp_path, {"1.json": pack(**{kind: [7]})})[1].split("\n")
        assert [b for b in collect_rank.BLOCKS if out[out.index(b) + 1] == "  none read, rows refused: see above"] == said
```

**A3. fix before merge. Two marks keep a reason the first verdict's table had called off.** Their words (`false`, `half real`) stay.
- `20261230-collect-phase4-other-vendor-review.md`, mark 1: a currency can come from the person's own rate correction, and `sift` checks route and stage by form, not by a list. Replace from "the amounts, the currency" to "no secret to restore." with:

> the amounts come from the counted usage and the rates; a currency from the rate list or the person's own rate correction, held to three capital letters (`pack.go::sift`); the id from the program (`journal.ValidRequest`: `r-` and 8 hex); route and stage from the package's stage table (`numbers.go`; `sift` checks the form of the word); a gap from the closed list `RequestGaps`. No free text of the project or the person enters these fields, so there is no secret to restore.

- `20261230-product-docs-other-vendor-review.md`, mark 7: "the skill says in C" becomes "the skill says in A, How a page is written,": the sentence stands only there.

**L1. Landing of w/t-11711QAK, not a fault of the diff.** Merged with origin/main (fad667f9d), `measure/mybooks/seeded/runbook.md` conflicts in one place. Keep the branch's line "Last, after every remaking of the judge's folder ..." and under it main's line "When runs of different days ..."; drop the branch's copy of that second line: it still asks for one row per test file, which main has since corrected (b20ab52af, cd60f47c4). w/records-20261230d merges with no conflict.

## Questions

- Q1 fit to the texts: fit, both. Q2 silent points: fit. Q3 seams: fit, edits local.
- Q4 class completeness: 35d00a185 -- all eight blocks and their source kinds walked, document kinds (file, folder, nothing, link to nothing, not askable); 2676ec47d -- free letter (there, absent, a file, `--judge none`), key (absent, bare, blanks only, with words).
- Q5 tests: 35d00a185 fit_with_fixes, A1 and A2; the two bad request rows and the row of F3 do hold their fixes. 2676ec47d fit: the expected list names all the reds the first verdict missed. Volume: 25 test lines against 31 code lines; 180 against 394 (`git diff --numstat origin/main...HEAD`).
- Q6 duplication: none found: grepped `isfile`, `os.stat`, `there(` in `product_docs.py`; `files_of` also asks `os.stat`, but there a link to nothing is a refusal, by its own rule.
- Q7 quality: fit. Q8 line ends: fit, no CR in either diff.
- Q9 ratchets: not judged -- neither branch is on origin, so there is no pull request and no CI run (control: the same `gh pr list` shows 427 to 429). Each needs one before its merge.
- Q10 and VARIETY: fit -- an unknown is now said aloud; no stage stopped. Q11: fit, form and presence only. Q12 one road: fit, no language, project or harness name.
- factory node: n/a, no package file changed. `docs: none`: fit, both.
- otherwise: fit -- tried a loop of links (refused, named), a currency `usd` and an id in capitals (row refused, counted), one good path row with no gap beside a refused one (MISSING says `none read, rows refused`: loud, the safe side), `--free` naming a plain file (red).

probe: none -- the dispatch allows only the two test commands on the shared machine; A1 and A2 are traced by reading.
replacement texts: A1, A2, A3 re-read; not re-read: none. A1 and A2 were traced, not run: run them once when they are put in. A1 on the old expression: exit 0 with `yes` or `no`, so red; on the new: exit 2. A2 on each of the five kinds: the lists above; with `FINDINGS` out of `SOURCE`: red at `paths`.

## Trail

- Read: the dispatch header, both verdicts, both diffs whole, `TESTING.md`; in the trees `product_docs.py` (`there` to `inventory`), `collect_rank.py` (forms, `read_pack`, `keys_of` to `report`), `run_closing.py` (`walk`, `numbers`, `said` to `arguments`), both test files' worlds, `pack.go::sift`, `numbers.go::route`, `price.go::rate`, `journal.go::validID`, the skill `product-docs`.
- The patch in the verdict against `git show 2676ec47d -- measure`: `diff` prints nothing. Both committed copies of the verdicts equal the originals (`cmp`).
- `python -B -m pytest -q forge/tests/test_product_docs.py measure/tests/test_collect_rank.py`: `105 passed in 20.44s`.
- `python -B -m pytest -q measure/tests/test_run_closing.py`: `6 passed in 0.33s`. Both trees clean before and after.
- `git merge-tree --write-tree origin/main <sha>`: exit 0 for 35d00a185, 1 for 2676ec47d.
