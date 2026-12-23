# Review t-10823VHO: tagged record ids in the memory index (W-390)

Reviewed: `C:/QAFactory/memory-archive/reviewed/tagged-ids-r1` against `before-tagged-ids` and `tagged-ids.diff`.

## Verdict

tagged-ids diff: fit_with_fixes -- it does what it claims on real data; one non-blocking fix (F1).
build_index.py ID_RE: fit -- all 800 tagged ids of the 1360 registry ids match whole; before the diff none did.
ask.py record_order: fit_with_fixes -- correct order; F1.
tests: fit -- both new rows fail on the old code by value, not by import; no duplicate row; within the two existing files.
DUPLICATION AND CONSISTENCY: F1.
CODE QUALITY: none found: read both changed places; no new function, branch nesting or dead code.
one road: fit -- no language, project or case branch; the id grammar is the forge's own.
factory node: n/a -- a forge-side tool outside git; nothing under `factory/` changes.
VARIETY: fit -- an unknown id form gives no link, as before; nothing blocks or is handed to a person.
AR-n invariants: none touched. Writer (`link_targets`) and readers (`traverse`, `newest_of`, `recall --id`) take the same whole id.
class completeness: walked tag length (2, 4), letter case, untagged prefixes (FR-, FH-, B-, wl-), Cyrillic suffix, hyphen or slash after the id, sorting ties; neighbours: every regex in the six archive modules.
probe: none -- the snapshot is not a git tree and the venv has no pytest; `mutate_once.py` needs both. An old-vs-new run stands in its place (Trail 2).

## The question: does any other place still mishandle a tagged id?

No.

- build_index: `ID_RE` is the only id parser. Registry pieces carry the record's `id` as given. `TAG_RE` there is about markup tags, unrelated to the session tag.
- ask: T0 reads the question through `ID_RE`; verdicts, chains and known records use exact strings; `re.match(r"[WDL]-", t)` looks at the prefix only. `record_order` was the one other place, and is fixed.
- recall: `--id` is an exact match; the word search turns `W-694IMT` into the quoted term `"w-694imt"`, the same road as a plain id.
- embed_index, common, archive: no id parsing. `KEPT_HEX` in archive is about hex file names.

## Findings

1. `ask.py:175` and `build_index.py:62`: the tag form is now written three times in the archive tools (twice in `ID_RE`, once in `record_order`), while `journal.py` has it once and `journal.idnum` already gives the number of a tagged id. Failure scenario: the tag form changes; `ID_RE` is updated and `record_order` is not; tagged ids again count as number 0 and sort before every plain id, with no error. Smallest fix: one constant in `build_index.py` (for example `SESSION_TAG = "[A-Z]{3}"`, named apart from the existing `TAG_RE`), used by `ID_RE` and by `ask.record_order` through `bi`. Severity: fix before merge; does not block the index rebuild, since behaviour stays the same.

## Seam and class notes

- The links live in the index, so older pieces get their tagged links only after the full rebuild. Vectors survive it: they are keyed by the text, which the diff does not touch.
- A question naming `W-694` without its tag does not reach `W-694IMT`. This is right: the grammar treats plain and tagged as different ids. `test_index.py` does not pin it, and need not.
- Digit limits (`t-` 2 to 5, W/D/L 1 to 4) are unchanged. The largest series now is in the t-10800s, so there is room.
- `_` directly after an id stops the match here, while `journal.TID` allows it. Old behaviour for plain ids too; no such id in the scanned files.

## Spot-checks

- "Links and verdicts of newer records were lost": confirmed. On the old code a piece naming `W-694IMT` and `t-10816IMT` gives 0 links and no record; on the new code 2 links, verdict `live`, and `t-10816IMT` among the other ids.
- "FR-/FH-/B-/wl- carry no tag": confirmed by a wide scan (any 1 to 6 letters, digits, 3 capitals) over 1854 tracked files under `forge`, `logs/journal`, `docs`, `.claude` and `CLAUDE.md`. Positive control: it finds t 4580, W 2844, L 2454, D 503 (distinct ids per file, summed). Every id it finds that `ID_RE` misses is a test placeholder or an escape artefact (`t-9KQZ`, `L-999999PKP`, `nL-414PKP`).
- 2-letter, 4-letter and lower-case tags, and tagged FR-, FH-, B-, wl-: no match.
- Line endings: LF before and after in both changed modules.

## Trail

1. DoD command: `Ran 84 tests in 3.846s`, `OK`.
2. Old-vs-new script (read-only, in-memory database, real registries):
   - before: ids `['L-158', 'L-97']`; order `D-57HOU, L-158, W-694IMT, W-9HOU, W-90`; registry ids not matched whole 800; links 0.
   - r1: ids all five; order `D-57HOU, L-158, W-9HOU, W-90, W-694IMT`; not matched whole 0; links 2.
3. `cmp` of r1 with `C:/QAFactory/memory-archive/tools`: all nine files identical, so the reviewed code is already the live code.
4. Read: the diff; `ask.py` 25-58 and 60-260; `recall.py` 35-105 and 285-325; `build_index.py` 420-447 and 475-537; a regex and id grep over all six modules; `journal.py` 55-72 and 262-310; id lines of the memory-ask spec.
