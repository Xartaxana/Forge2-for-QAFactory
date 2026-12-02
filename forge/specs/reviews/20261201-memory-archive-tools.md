# t-9168 critic: memory-archive tools (W-277)

archive.py: blocker -- an equal-or-larger rewrite of a source (live for claude-app-sessions) overwrites the old archive file, which contradicts "nothing is deleted from the archive"; --check passes with 27 sources unarchived and checks no kept-old file
build_index.py: blocker -- it reads the host folders, not the archive, so every rebuild after host cleanup silently loses those sessions, and `line n` does not point into the filtered archive copy; MIN=40 drops 161 owner messages; dispatches and Codex tool output are labelled owner
recall.py: fit_with_fixes -- the stem cut misses inflections of 5-letter words, contrary to its docstring; `semantic` trusts meta.vector_model without checking the vectors' model; an unknown --kind silently returns 0 hits
embed_index.py: blocker -- a change of MODEL or HEAD writes the new model into meta and embeds 0 pieces (each has a vector), so old-model vectors are silently compared against new-model queries

q1 loss or corruption: answered -- F1, F2 (overwrite on rewrite, a stat_size vs size compare); a killed run, a live append, a shrink and long or non-ASCII paths lose nothing today (max path 226); the read-back compares what the README says, but the "adds up to the source" check is a tautology (F4)
q2 filter A1: answered -- drop_kind drops exactly the listed kinds; 14 traced inputs, none dropped outside the list; theoretical only: a duplicate `type` key (the last one wins)
q3 check: answered -- F3: it detects a damaged or missing .xz and an altered kept_sha256/kept_size; it misses coverage, kept-old files, orphans, altered stat fields, a missing manifest and a source deleted before its first run
q4 build_index: answered -- F5-F9
q5 recall/embed: answered -- F10-F12
q6 standing: answered -- DUPLICATION AND CONSISTENCY and CODE QUALITY lines below
DUPLICATION AND CONSISTENCY: findings -- F13 (lp twice with different behaviour, source roots twice with one store missing, ORDER twice in two different orders, no archive reader so the index re-reads the host)
CODE QUALITY: findings -- F14 (nesting over 3 in pack, plan, claude_pieces and build_index.main; pack is 65 lines; a dead check; docstrings that claim more than the code does)
VARIETY: findings -- an unknown or missing value passes silently: a missing store root (archive.py:174), a hard-coded app id (archive.py:36), os.walk errors ignored (archive.py:176), an empty manifest gives a passing --check (archive.py:198-212), an unknown --kind (recall.py:115), a model mismatch (embed_index.py:28)
class completeness: surfaces walked in all four scripts -- (a) source enumeration: archive STORES vs build_index CLAUDE/CODEX (the codex archived store is missing, F8); (b) silent skip on unreadable or unknown input: archive 174/183/176, build_index 97-99/105-107/187-189, recall 115, embed 28; (c) derived data left stale after a parameter change: archive handles it (the `filter` field triggers a re-archive), embed does not (F11), build_index rebuilds whole (fine); (d) old content replaced in place: archive dst (F1); embed `INSERT OR REPLACE` meta (F11)
probe: none -- the code lies outside git, there is no runner with `--root` and the dispatch forbids mutation; claims were proven by pure-function calls and read-only queries instead

## Findings

F1 (blocks, capability) archive.py:187-194, 111-112, 151. keep_old is set only when `stat.st_size < row["stat_size"]`. A source rewritten at the same or a larger size (a JSON record of claude-app-sessions; a later FILTER change) is re-packed and `os.replace(tmp, dst)` overwrites the only archived copy of the previous bytes. README rule 1 says "Из архива ничего не удаляется". The case is live: a dry `plan()` today lists claude-app-sessions changed 1 and shrank 1, so this store does rewrite its files. Fix: keep the old file whenever the first `row["size"]` bytes of the source do not hash to `row["sha256"]`. One rule then covers shrink, rewrite and F2.

F2 (fix before merge) archive.py:192 compares against `stat_size` (taken before the read, at archive.py:109), while the archive holds `size` bytes (the bytes actually read). Scenario: a live file is read with stat 100 B and 150 B archived; the host later rewrites it to 120 B; 120 > 100, so there is no keep_old and 30 archived bytes are lost. F1's fix removes this.

F3 (blocks the W-277 check, capability) archive.py:198-212 `check`. It verifies only the last manifest row per key against its .xz. What it misses, with measurements:
- coverage: the dry `plan()` gives 27 new and 9 changed sources outside the archive, yet `--check` printed `bad 0`, exit 0;
- kept-old files: 1 `.347581e6.xz` file is named by no last row and is never verified;
- orphan .xz files and a deleted manifest row;
- altered stat_size, mtime or sha256 of a filtered row;
- a missing or empty manifest: `checked 0 ... bad 0`, exit 0. The docstring's "2 cannot run" is never returned.
- A malformed manifest line (a kill mid-write followed by an append) crashes read_manifest (archive.py:86), so both modes die with a traceback.

A source deleted before its first run cannot be known by any code here. For W-277, a `--check` should add a coverage pass (plan() as a dry run: every source has a current row), verify every row ever written (not only the last), list orphans, and fail with 2 on an empty manifest or a missing store root.

F4 (fix before merge, dead branch) archive.py:148-150. kept_size plus the dropped bytes equals `size` by construction, because every line read is either kept or dropped. The check cannot fire. README rule 3 says the sum must equal the "размер исходника", but the code never compares with stat.st_size. The sentence claims more than the body checks.

F5 (blocks, capability) build_index.py:31-32, 87-152. The index reads `~/.claude/projects` and `~/.codex/sessions`, not the archive. W-277 lets the host delete old transcripts, so each whole rebuild silently drops them. Also `loc "line n"` counts lines of the host file, while `source "claude-projects/..."` names the archive store. In the archive the A1 filter removed lines: in one manifest row, 52748 lines became 44377. After host cleanup the pointer leads to the wrong line.

F6 (blocks, capability) build_index.py:112, 148. `MIN = 40` applies to the owner's messages. "давай такой фильтр добавим" (W-272, 26 chars) -> not indexed. Measured over 151 main transcripts: 161 owner-typed rows are under MIN, 448 are at or over it. That is 26 % of what she typed, silently lost to search (W-265).

F7 (fix before merge) typed_by_owner (build_index.py:71-76). "<- вот это место..." -> False, so her own text is dropped. Dispatch prompts are labelled owner: 49 chat/owner pieces start with "Task: " (a Lead dispatch to a headless session). codex_pieces: 632 of 1222 chat-codex/owner pieces start with "{" or "["; 3 of 4 sampled are tool output (`{"chunk_id":...`, `[62] tool exec call`). That is an estimate, not a full classification. L-86 already owes the Codex owner filter; the Claude side is not owed anywhere.

F8 (fix before merge) build_index.py:32, 130. `codex-archived-sessions` (archive.py:34) is never indexed. It is empty today, so the miss is latent.

F9 (fix before merge) build_index.py:37, 55-60. ID_RE misses forms this repository uses: cards `B<n>` (B5, B14) and principles `P<n>` (P27). The links table holds 0 rows for P27/B14/B5 (the control, W-264, holds 3). In registries and journals, unmatched `B#` tokens number 514 and `P#` 87 (both include noise). chunks hard-cuts a paragraph over MAX in mid-word ("абвгдеж|зик"), so that word is lost to FTS. The text itself is kept (the join is equal).

F10 (fix before merge) recall.py:9, 34. Words of 5 characters or fewer are kept whole as a prefix: "ветка" -> `"ветка"*` (1082 hits) against `"ветк"*` (2370), so "ветки/ветке" are missed. Words of 6 characters lose 2: "архива" -> `"архи"*` (911 hits, architecture included). Tokens under 3 characters are dropped: "CI и QA" -> empty query. The docstring's "Russian endings do not matter" is false for these words.

F11 (blocks, capability) embed_index.py:27-34 and recall.py:63-72. Line 28 writes MODEL into meta before any vector of that model exists. `todo` excludes every piece that already has a vector, so after a MODEL or HEAD change (both owed by L-86) the run prints `to embed: 0`. All 51753 vectors (all 1536 B, 384 dims) stay from the old model. recall then embeds the query with the new model. If the dimensions match, the similarities are silently wrong. If they differ, `reshape` or `mat @ q` raises. Fix: store the model (and HEAD) per vector, or delete the vectors when meta differs; recall filters by model.

F12 (fix before merge) recall.py:115-118. `--kind decisions` (a typo) -> "hits: 0" with no word that the kind is unknown. Use `choices=ORDER`. recall.py:96 `sqlite3.connect(DB)` creates an empty file when the index is missing; open it `mode=ro`.

F13 (fix before merge, duplication) There are two `lp`: archive.py:47 (Windows only) and build_index.py:43 (prefixes on every OS). Source roots are defined twice, archive.py:31-38 and build_index.py:31-32, and that divergence is F8. ORDER appears at recall.py:21 and embed_index.py:20 in different orders. ARCHIVE/DB are defined in three files. There is no shared reader of the archive (.xz lines), and that gap is the cause of F5. Converge on one module when L-76 moves the code into forge/tools.

F14 (fix before merge, quality) Nesting: pack archive.py:108-130 (5 levels; the function at 104-168 is 65 lines), plan archive.py:173-193 (5), claude_pieces build_index.py:88-121 (6), build_index.main 246-258 (4). archive.py:224 calls `os.path.getsize` on every job after plan(), so a source the host deletes in between crashes the whole run. Lying text: the archive.py:16 exit 2, the recall.py:9 endings claim, the README rule 3 sum (F4).

## Spot-checks
- "No transcript line is serialised as `"type": "`": spaced form 0 within the first 200 bytes; control: the compact form counts 41787, equal to every line of 6 recent files.
- "No `instructions` attachment carries anything but rule files": the keys are only (files, type) in 28 of 28.
- "No walk error, no path over 260": walk errors 0 (onerror collected); max path 226. Control: the same walk counts 8614/50/37 files.
- "codex-archived-sessions is empty": 0 files; control: codex-sessions 50 files with the same walk.
- "P27/B14/B5 are not linked": 0 rows; control: W-264 has 3.
- "The FTS id search works": `"w-264"` gives 4; `"w-277"` gives 0 because the record is newer than the build at 20:51.
- "`--- foo` does not crash": `"   "*` gives 0 rows with no error.

## tests owed at L-76
- drop_kind: each of the five listed kinds dropped; a user/assistant line that names a kind kept; unlisted attachment, non-JSON, truncated, nested-type and array lines kept.
- pack: unfiltered round trip byte-equal; the filtered archive equals the source minus the dropped lines; manifest counts.
- plan: unchanged skipped; grown re-packed; shrunk or rewritten keeps the old file (F1); a filter-name change re-packs.
- a kill between rename/replace and the manifest write: the next run heals it.
- check: a damaged .xz, a missing .xz, an altered row, an empty manifest, a kept-old file, an unarchived source (coverage).
- a long path (over 260) and a non-ASCII path.

## Trail
- sha256: archive.py 88000440b4beda4f..., build_index.py 335db6e6646c41e5..., recall.py 056bf76bae7bcb29..., embed_index.py 2b0a131bc89369e5.... All four match the dispatch.
- Read whole: README.md (1-47), archive.py (1-264), build_index.py (1-282), recall.py (1-144), embed_index.py (1-52). Read by id: W-264, W-265, W-272, W-277, D-32, D-35, L-76, L-86.
- `archive.py --check` -> `checked 8674 archive files; bad 0` / `exit 0`
- dry `plan()` -> `plan: jobs 36 skipped 8665 {('claude-projects','changed'): 7, ('claude-projects','new'): 27, ('claude-app-sessions','shrank'): 1, ('claude-app-sessions','changed'): 1}`; `archive files 8675 not named by a last manifest row 1`
- drop_kind: 14 inputs, the output is in the record above (drops only api-request*, attachment:instructions|prompt_snapshot).
- chunks/typed_by_owner/ID_RE calls: `para>MAX parts [4000, 1000] joined== True`; `cut word at border: 'бвгдеж' | 'зик аб'`; `'давай такой фильтр добавим' True False`.
- Index (mode=ro): `chat owner Task: 49`, `codex owner json-ish 632` of 1222, `vectors (51753, 1536, 1536)`.
- Scan of owner rows: `main files 151 owner-typed user rows: under MIN 161 at or over MIN 448`.
- Manifest: `rows 11405 keys 8674 files with drops 2758`; `example lines 52748 dropped lines 8371 archive lines 44377`.
- `recall.py --stats` tail: `links: 313835 | distinct targets: 13644 | pieces with a link: 38504 of 51753`.
