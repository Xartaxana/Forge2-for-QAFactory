# t-9171: fix round of archive.py by verdict t-9168 -- the dispatch items and the builder's hand-back

The code lies outside git: `C:/QAFactory/memory-archive/tools/archive.py`, `tools/common.py`, `tools/tests/test_archive.py`, `README.md`.
The reviewed base is the byte copy `C:/QAFactory/memory-archive/reviewed/t-9168/`. The verdict that is the spec: `forge/specs/reviews/20261201-memory-archive-tools.md` (findings F1-F4, F13, F14, the VARIETY line).

## Dispatch items (verbatim from the dispatch of t-9171)

Error direction for every decision the text leaves silent: a kept byte too many is harmless, a lost or altered archived byte is a defect; nothing in the archive folder is ever deleted or overwritten by the code except a `.tmp` file it wrote itself.

1. F1 + F2, one keep-old rule. Before a changed source is re-packed, the existing archive file is KEPT (renamed to `<name>.<first 8 hex of the old row's sha256>.xz`, as now) whenever the first `row["size"]` bytes of the present source do not hash (sha256) to `row["sha256"]`; a source shorter than `row["size"]` is such a case. Only a pure append (the old bytes are a prefix of the new) lets the new file replace the old one. Rows: pure append -> replaced, no kept-old file; same-size rewrite -> old kept; larger rewrite with a changed prefix -> old kept; shrink -> old kept; the F2 scenario of the verdict -> old kept.
2. E2, kept-old name taken. If `<name>.<sha8>.xz` already exists, it is never overwritten: when its bytes equal the file being kept, the duplicate is dropped only by not renaming (the current file is then replaced as usual); when they differ, use the first 16 hex, then the full sha256. One row.
3. E3, filter change. A change of the `FILTER` name on a source is treated as a rewrite: the old archive file is kept under `<name>.<old filter or "raw">.<sha8>.xz`. One row.
4. E4. A source that vanished between `plan` and `pack` is counted and printed (`vanished: <n>`), the run continues, exit code unchanged. One row.
5. F3, `--check`. It verifies (a) the last manifest row of every key against its .xz, as now; (b) every kept-old file against the manifest row whose sha256 starts with the hex in its name (a kept-old file that matches no row is listed as an orphan); (c) lists every other .xz under the store folders that no last row names (`orphans: <n>` and up to 10 paths); (d) prints one coverage line from a dry `plan` that writes nothing: `unarchived: new <n>, changed <m>, rewritten <k>`. Exit codes: 0 all verified; 1 any bad, orphan or unreadable; 2 the manifest is missing or holds no readable row. Coverage does not change the exit code unless the new flag `--coverage` is given with `--check`: then any unarchived source gives exit 1. The docstring's exit list equals what the code returns. Rows: a damaged .xz -> 1; a missing .xz -> 1; an altered `kept_sha256` -> 1; an empty manifest -> 2; a kept-old file verified; an orphan .xz -> 1; an unarchived source: exit 0 without `--coverage`, 1 with it.
6. E5, manifest. A line of manifest.jsonl that does not parse (a killed write) never crashes: `read_manifest` returns the readable rows and the count of unreadable lines; a run prints `manifest: <n> unreadable lines` and goes on (it only appends; if the file does not end with a newline, the first append starts with one); `--check` with unreadable lines exits 1. One row for each mode.
7. E6, a kill between the file replace and the manifest append. The row "an .xz exists with no manifest row -> the next run re-packs that source and ends consistent, nothing kept is lost". If the present order can lose a kept byte, fix the order and say so.
8. E7 + E8, silent unknowns. A store root that does not exist prints `store <name>: root missing` (for claude-app-sessions also the sibling folders found under `Claude-Data`); `os.walk` errors are collected with `onerror`, counted and printed (`walk errors: <n>`), and make `--check` exit 1. The hard-coded app id stays (changing it would change manifest keys). One row for a missing root.
9. F4. Remove the check that cannot fire and make README rule 3 ("Правила архива", third item) say exactly what the code compares; the README stays Russian; no other README sentence changes except: "Как запускать" gains the `--coverage` flag and the exit codes.
10. F13 + F14, shape. `common.py` holds what the scripts share: `ARCHIVE`, `DB`, `STORES`, one `lp(path)` (the long-path prefix on Windows only), and a reader of the archive: `last_rows(archive_root) -> dict key -> row` and `open_archived(archive_root, row) -> a binary file object of the decompressed archived bytes`. `pack`, `plan` and `check` are split so that no function is over 60 lines or over 3 nesting levels. Every function that touches the archive takes the archive root and the stores as arguments (defaults: the real ones), so that every test runs in a temporary folder with its own fake stores. `drop_kind` keeps its behaviour byte for byte.
Also the verdict's test list: `drop_kind` rows (each of the five listed kinds dropped; a user or assistant line that merely names a kind kept; an unlisted attachment kind, a non-JSON line, a truncated line, a nested `type` and a JSON array line kept), `pack` round trips (an unfiltered store byte-equal after decompression; a filtered file equals the source minus the dropped lines; the manifest counts), a non-ASCII file name, and a path longer than 260 characters.
Tests: one file, stdlib `unittest` only, small inputs written by the test itself, the expected value of every row derived from the rule text above, no row reads real transcripts.

## The builder's hand-back (verbatim, 01.12.2026)

t-9171 done. All 10 items done. The archive code is outside git, so nothing was committed.

dispatch check: (1) claims about the code hold. Positive control: the `size`/`sha256` reads and the verdict line numbers matched. (2) fit; tests are about 280 lines against about 430 lines of code. (3) none needed outside owns, but see snag 2. `tools/tests/` did not exist; I created it with `test_archive.py`. (4) no mechanism paths.

Items:
1. done. One rule, `is_rewrite`: a prefix hash mismatch, a source shorter than `size`, or a filter change keeps the old file. Pack tallies the prefix while it reads, so there is no second read and no race.
2. done. `park_file` never overwrites a kept-old name. Equal bytes: not renamed. Other bytes: 8, then 16, then 64 hex.
3. done. After a filter change the old file is `<name>.<old filter or raw>.<sha8>.xz`.
4. done. A vanished source is returned as a vanished row, `vanished: n` is printed, exit code unchanged. `job_size` no longer crashes on it.
5. done. `--check` does (a) to (d) as specified. It also takes `--coverage`, and the docstring exit list matches the code.
6. done. `read_manifest` returns the rows and the unreadable-line count. The run prints `manifest: n unreadable lines`, and a first append starts with a newline if the file was cut. `--check` with such lines exits 1.
7. done. See the order below. No kept byte is lost. I added one rule: a file at `dst` that matches no manifest row and differs from the new bytes is kept as `<name>.unrecorded.<hex>.xz`. `--check` lists that file as an orphan, so it exits 1 until someone looks.
8. done. `store <name>: root missing`, with the sibling folders under `Claude-Data` for claude-app-sessions. `walk errors: n` is counted via `onerror`, and `--check` exits 1 on it. A source whose `stat` or prefix read fails in plan is counted in the same walk errors, not skipped silently. I added that.
9. done. The dead check is removed. README rule 3 now says what the code compares: the read-back by sha256 and size, with no comparison to the stat size. "Как запускать" has `--coverage` and the exit codes.
10. done. `common.py` holds `ARCHIVE`, `DB`, `STORES`, `lp`, `read_manifest`, `last_rows` and `open_archived`. Every archive function takes the archive root and stores as arguments. The longest function is about 30 lines. I read the nesting by eye (at most 3 levels), not with a tool. `drop_kind` is unchanged.

Item 1 field answer: `sha256` is the sha256 of every source byte read (`size` bytes). `stat_size` is the `stat` taken before the read. `kept_sha256` and `kept_size` are the bytes written into the `.xz`, after the drops.

Item 7 order, before and after.
- Before: rename the old `dst` first, write `tmp`, read back, replace, and the manifest row is appended by main afterwards.
- Now: write `tmp` and read it back; park the old file; replace; append the row. A kill after the park leaves no `dst`, and the next run packs again. A kill after the replace leaves an `.xz` with no row, and the next run re-packs, replaces equal bytes and keeps different ones. The test row "an .xz exists with no manifest row" ends with `--check` at 0 and the kept-old bytes still present.

Witness (both DoD commands, run after the last edit):
```
python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_archive.py
Ran 21 tests in 6.127s
OK

python -B C:/QAFactory/memory-archive/tools/archive.py --check
checked 8674 archive files; bad 0
kept-old files verified 1; bad 0
orphans: 0
unarchived: new 37, changed 6, rewritten 3
exit=0
```
The kept-old file `.347581e6.xz` now verifies.

Tests not written: the walk-errors row (needs a mocked `os.walk`; the dispatch asked for the missing-root row only). I did not run a red-before pass against the old code: the old module has none of the new API.

similar: `grep -nE "os.walk|glob.glob|isdir|json.loads|def lp|except .*:" build_index.py recall.py embed_index.py` -> 8 hits. Positive control: that grep hit `json.loads` and `except` as expected. Each hit is not fixed:
- `build_index.py:43` has its own `lp`, which prefixes on every OS (F13).
- `build_index.py:92` and `:130` use `glob.glob` on the host folders, which does not report walk errors or a missing root silently.
- `build_index.py:98` is `except OSError` followed by a silent skip.
- `build_index.py:106` and `:138` are `except Exception` followed by a silent skip of a non-JSON line.
- `build_index.py:188` is `except OSError` followed by a silent skip.
- `recall.py` and `embed_index.py` each redefine `ARCHIVE` and `DB`, which `common.py` now holds.

friction: `python -B ... --check` ran once on the real archive, about 3 minutes; the DoD command with 600000 ms was enough. The dispatch's DoD does not cover long-path test cleanup: `tempfile` cannot delete the long-path row's folder without the `lp` prefix (fixed in the test).

snag 1: a PowerShell/Windows console may fail on a non-ASCII path printed in orphans lines (cp1251) -> a crash in `--check` output -> set `PYTHONIOENCODING=utf-8` or reconfigure stdout in `main`.
snag 2: README rule 2 ("Если исходник стал меньше...") is now incomplete. The code keeps the old file on any rewrite or filter change. I left it, as ordered.

needed beyond the manifest: none (read `build_index.py`, `recall.py` and `embed_index.py` for `similar:`).

carry: skip -- the code lies outside the repository and belongs to no card.

## Fix round 2: the builder's hand-back (verbatim, 01.12.2026)

The spec of the round is the verdict `forge/specs/reviews/t-9171-archive-fix.md`, fixes F-A..F-G. The state the critic reviewed is `C:/QAFactory/memory-archive/reviewed/t-9171-r1/`; the state handed back is `C:/QAFactory/memory-archive/reviewed/t-9171-r2/`.

t-9171 fix round 2 of archive.py is done: F-A..F-G are all fixed. The unittest run ends OK (23 tests) and `archive.py --check` exits 0. I ran no git command and no real-store write; I ran `--check` only.

dispatch check: clean.

Baseline before any edit: `Ran 21 tests ... OK`.

Fixes:
- F-A: fixed in archive.py. `pack` takes `have = archived_now(dst)`, a small helper around `unxz_sha(dst)` that returns None on a raise or a missing file. `write_tmp` has a new 5th argument `kept_prefix_len`, so the kept tally is `Tally(have[1] if have else 0)`. `keep_label(..., have)` computes `superset` and uses the exits the finding gives. `settle` gets `have` too.
- F-B: fixed by the `superset` branch of F-A. Its row is `Recovery.test_killed_run_then_source_grows_ends_with_one_file`.
- F-C: all five test changes applied, including the cut of `test_clean_is_0`.
  - (1) The kept-old file is decompressed and compared to `first`.
  - (2) The equal-copy row sets utime (1,1) and asserts the mtime is still 1.
  - (3) The unrecorded row asserts the name `f.txt.unrecorded.<sha8 of b"stray bytes">.xz` and `check_()[0] == 1`.
  - (4) New row `Check.test_walk_error_is_counted_and_fails`, with `prefix_scan` patched to raise OSError.
  - (5) The F-A row is `KeepOld.test_filtered_append_completing_a_cut_line_keeps_the_old_kept_bytes`. The F-B row is named above.
- F-D: fixed, `sys.stdout.reconfigure(errors="backslashreplace")` is the first line of `main`.
- F-E: fixed. README rule 2 is the finding's sentence verbatim, and rule 3 now reads "по sha256 и размеру". No other README change.
- F-F: fixed. `kept_of(row)` is defined once and used in `keep_label` and `verify_row`. `unxz_sha` feeds a `Tally`. `note_unreadable(count)` is the one helper for the "unreadable lines" print.
- F-G: fixed. `tag = (...) + "." if ... else ""` is followed by `return tag, old["sha256"]`.

Red-before, against the unedited code:
- `test_archive.py:202 AssertionError: Lists differ: ['a.jsonl.xz'] != ['a.jsonl.7e8a0866.xz', 'a.jsonl.xz']` (the F-A row).
- The F-B row failed too, at line 243: `['f.txt.unrecorded.1200d291.xz', 'f.txt.xz'] != ['f.txt.xz']`.

Witness, after the last edit:
- `python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_archive.py` printed `Ran 23 tests in 6.000s` then `OK`.
- `python -B C:/QAFactory/memory-archive/tools/archive.py --check` printed these lines and exited 0 (exit code from PIPESTATUS):
```
checked 8674 archive files; bad 0
kept-old files verified 1; bad 0
orphans: 0
unarchived: new 48, changed 6, rewritten 3
```

similar: `grep -n -i "hexdigest\|iter(lambda" archive.py` -> 3 read loops (`unxz_sha` 76, `prefix_scan` 108, `write_tmp` 125) and the raw-sha read in `keep_label` 165; each: `unxz_sha` changed too (Tally); `prefix_scan` differs: it reads the source, not an xz; `write_tmp` differs: it compresses while reading; the `keep_label` raw read differs: it hashes a damaged file that cannot be decompressed. `grep -n "kept_sha256"` over archive.py, common.py, build_index.py and recall.py -> 2 hits, both in archive.py: `kept_of` (line 115), and the manifest row written by `pack` (line 220). The other files have none; control: the same grep on archive.py shows both.

friction: archive.py `--check` and unittest: 1 run each, 0 refusals; before-edit calls not measured.

needed beyond the manifest: none. The tests rely on `lzma` imported in test_archive.py, which is in the owned file.

Edit left a line-ending note: the files are LF, as in the reviewed copy.

## Fix round 3: the builder's hand-back (verbatim, 01.12.2026)

The spec of the round is the verdict `forge/specs/reviews/t-9171-archive-fix-r2.md`, findings 1 and 2. The state that verdict judged is `C:/QAFactory/memory-archive/reviewed/t-9171-r2/`.

dispatch check: clean (code behaved as the verdict expected; no difference to hand back).
Finding 1: fixed -- C:/QAFactory/memory-archive/tools/tests/test_archive.py. test_unrecorded_other_bytes_are_kept is now two subTests ("damaged", "valid xz": stray = lzma.compress(b"stray bytes"), source b"a longer new source", expects f.txt.unrecorded.<sha8(b"stray bytes")>.xz). The F-A row has a second subTest, "and one long user line" (t = "b"*80 appended after the completed line), which expects the same two names and the old kept file equal to `first`. Each subTest calls self.setUp(), so each has its own store and archive.
Finding 2: fixed -- C:/QAFactory/memory-archive/README.md:45, the sentence is replaced exactly as written; no other README change.
Red-before, on a throwaway copy in the scratchpad (scratchpad/t-9171-3/m1 and m2; archive.py in the real folder untouched):
- Mutant `superset = kept.size >= have[1]` (hash compare dropped): test_archive.py line 207, AssertionError: Lists differ: ['a.jsonl.xz'] != ['a.jsonl.7e8a0866.xz', 'a.jsonl.xz'] [and one long user line]. Also line 264, AssertionError: Lists differ: ['f.txt.xz'] != ['f.txt.unrecorded.13f9af11.xz', 'f.txt.xz'] [valid xz]. 2 failures.
- Mutant `if True:` at the superset branch: test_archive.py line 264, AssertionError: Lists differ: ['f.txt.xz'] != ['f.txt.unrecorded.13f9af11.xz', 'f.txt.xz'] [valid xz]. 1 failure. The long-line subTest passes under this mutant.
Witness: `python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_archive.py`, run on the real files after the last edit. Tail:
.......................
Ran 23 tests in 8.258s

OK
similar: Grep "subTest" in test_archive.py -> the same pattern (loop, subTest, self.setUp()) exists in test_rewrites_and_shrink_keep_old; reused. No new function or helper.
friction: n/a -- no tool a role calls.
needed beyond the manifest: none (archive.py and common.py read and copied to temp only; the verdict is the only given besides the owned files).
carry: skip -- as in the dispatch.
Left running: nothing. The throwaway folder scratchpad/t-9171-3 stays in the scratchpad.
