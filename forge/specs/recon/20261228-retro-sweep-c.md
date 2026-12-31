# Retro items since 2026-12-23, group C: the scout's digest verbatim (t-11272CWD)

Scout report t-11272CWD. Question: which problems of the seven retro entries are still there today (repo C:/QAFactory/forge2-repo, main, 2026-12-28). Read-only; nothing written; no journal accept or reject run. No edits were made, so no verification run was needed. This role has no Bash tool: no git commands ran, and no live runs were made.

Paths below are relative to C:/QAFactory/forge2-repo/. Keys are path::symbol or quoted text; no line numbers.

## Table: still there and partly (first), then unknown, then fixed

| file(8) | problem (entry's own point) | fix place named | state | evidence |
|---|---|---|---|---|
| 1e5c3234 | Pre-commit refused a probe value of 20 characters in a critic trace; the entry wants the critic to write probe values masked | .claude/agents/critic.md (rule text) | still there | critic.md has no masking line; only "style only when it masks a bug". Repo search `mask[a-z]* (any\|the\|a) (probe\|value)\|probe value\|замаскир` lists no .claude file |
| 1e5c3234 | Pre-commit refused the literal name of a cloud provider's secret variable in a page and a verdict; the critic launch must write such names in words | critic launch form / .claude/agents/critic.md | still there | same search, same result; no rule on variable names in critic.md |
| 1e5c3234 | Fix rounds always go to a fresh worker ([private] tokens each); entry proposes letting the Lead apply verbatim fixes | forge/COORDINATOR.md, Acceptance (rule text) | still there | COORDINATOR.md: "A fix round runs in a FRESH worker carrying only the diff and the verdict"; search `verbatim\|word for word\|слово в слово` shows no coordinator exception |
| 1e5c3234 | accept after a merge prints "nothing compared" and cannot take a cut point | forge/tools/journal.py::accept (tool) | still there | quoted text "owns check: no branch w/%s, nothing compared" |
| 1e5c3234 | journal.py --run runs the witness through sh, so `<(...)` fails; fix is bash or a say-so in the refusal | forge/tools/journal.py --run (tool) | still there | `subprocess.Popen(a.run, shell=True, ...)`; the only hint after a failure covers drive paths |
| 1e5c3234 | worklist.py refused text over 500 characters three times; add's usage should show the limit | forge/tools/worklist.py, usage text (tool) | still there | usage block lists `add --kind K --topic T --text X --source S --title-ru T` with no limit; 500 appears only as TEXT_MAX in text_problems and text_check |
| 1e5c3234 | dispatch.py new should warn on `grep -P` with `\x{` without LC_ALL (empty Cyrillic check passes) | forge/tools/dispatch.py::new (tool) | still there | search `LC_ALL\|grep -P\|\\x\{` in dispatch.py: no match (control: `edges` search in the same file hits) |
| 1e5c3234 | ci.py --local shows another work list's warnings ("duplicate number in no milestone", "commit not found locally") in a builder's tree | forge/tools/worklist.py::duplicate_numbers and check; forge/ci-jobs.json row "worklist" | still there (emitter unchanged) | worklist.py adds duplicate_numbers as info; "commit not found locally" is emitted in worklist.py; ci-jobs.json runs `worklist.py check --base {base}`; ci.py has no reference to worklist or info, so the print path was not traced |
| 1e5c3234 | Q4 verb check: a page names a verb that is no command; pages excluded by withoutPages make the check empty | factory/cmd/factory/verbs_test.go (code) | partly | strict code-span pass exists: `unshippedVerbs(texts []string, strict bool)`; `withoutPages(texts)` still excludes pages; the entry's question to the Architect is not answered in code |
| 1e5c3234 | Dispatch volume: builders must say less from the first round, not only after the critic | .claude/agents/builder.md (edge rule) plus the skill | partly | skill has "Say less." and the fix-round rule (.claude/skills/product-docs/SKILL.md); builder.md has no "say less" or equivalent (search `меньше\|say less\|fewer`) |
| 6b3c9fe1 | journal.py accept takes the acceptor name without checking it against the session's model | forge/tools/journal.py accept (tool) | still there | quoted text "--by is required for accept: name the acceptor, read as a rank against the executor's"; only presence is checked; no model comparison found |
| 6b3c9fe1 | foreign_write refused clones in scratch because the hook does not read a variable in cd; entry's fix is the dispatch line "пути в cd буквами" | forge/hooks/foreign_write.py; forge/worklist.yaml L-642XKW; dispatch text | still there | L-642XKW "state": "open" (reopened by a repeat on 27.12); hook docstring: "cd value the hook did not read"; no carrier file for the dispatch text (search `\bcd\b` in COORDINATOR.md and dispatch.py: none; control: 38 hits in foreign_write.py) |
| 6b3c9fe1 | (a) docs: line built by another session sat in a record, not the dispatch; (b) `git log --diff-merges=remerge` runs the storage merge driver, 47-50 s | spec (fix claimed 03e629fb) | partly | (a) dispatch.py usage has `[--docs X]`; L-686DJU done. (b) forge/tools/product_docs.py `history(...)` still passes `["--diff-merges=remerge"]` |
| f63f5215 | Seven critic clones refused as the main checkout (variable cd) | forge/hooks/foreign_write.py; forge/worklist.yaml L-642XKW | still there | L-642XKW "state": "open"; hook residual text names `cd $R` and `git -C $R` |
| f63f5215 | dispatch.py refused several lines in --edges; the new hint does not say --edges takes one line | forge/tools/dispatch.py::new hint (tool) | partly | usage shows `--edges X --dod CMD` with no one-line note; the printed hint says only "no value holds a newline" (generic) |
| 02d564ff | ci.py --local after a commit in the shared main copy: pre-push-only checks let a red state reach main; class fix | tool (ci.py --local after commit) or rule | partly | commit a260a8b8d is in .git/logs/HEAD; the class part: no post-commit check searched |
| 02d564ff | test_worklist.py json.load without encoding fails on Windows; test_writers_model.py flaky under parallel load | forge/tests/test_worklist.py (code) | partly | `encoding="utf-8"` now in the json.load lines of the file; `json.load(open(path))` in tagged_words has none; test_writers_model.py not read; commit 9e13cbfcd and 296282f21 not in .git/logs/HEAD |
| 02d564ff | Cloud start: the app ignored the model, so a cloud Lead ran on the Architect's model | app side (not ours); forge/CLOUD.md rule | partly | CLOUD.md: "When the call answers that the model was ignored, tell the owner at once". App-side behaviour is outside this role's tools: environment check is outside this role's tools -- a tier with Bash is needed |
| 02d564ff | Check lines on a known-outcome task not run; the four signs of faked checks | forge/worklist.yaml L-684YTF; factory/craft/test-code.md | still there | L-684YTF "state": "open"; test-code.md has no expected-to-fail, deleted-test, special-case-of-input or "asks whether a test runs it" line (search `(?i)expected.to.fail\|xfail\|test (is )?(deleted\|removed)\|special.case\|runs? it\|asks whether`; control: the same file hits "skip") |
| 02d564ff | Codex adapter fix never run on a live Codex; critic re-read of the fixed text not recorded | measure/tools/codex_arm.py; critic text | partly | codex_arm.py contains tools_late; L-690YTF "state": "done" with the note "No live session run" |
| 2cf7c849 | worklist.py add: kinds, topics and source form are visible only in a refusal | forge/tools/worklist.py usage (help) | still there | usage lists `add --kind K --topic T --text X --source S --title-ru T`; no kind or source-form list; literal `bug-forge` not in worklist.py (kinds come from the ROWS file) |
| 2cf7c849 | Cloud start refused: "The user is working over Remote Control"; the start rule is silent on it | forge/CLOUD.md, Before the start (L-643JEE is a different record) | still there | search `(?i)remote` in CLOUD.md: only two branch-name contexts; no Remote Control condition |
| 2cf7c849 | GitHub does not apply the merge driver to worklist.yaml; each parallel merge conflicts and reruns CI | tool or CI | partly | CLOUD.md names it: "GitHub cannot merge `forge/worklist.yaml` or `forge/owner-words.yaml`"; the fix is a local merge step; no CI or tool change found |
| 2cf7c849 | dispatch.py new: --edges and --test take one line, --given and --owns a list; first attempts refused | forge/tools/dispatch.py::new (tool) | partly | same as the f63f5215 row for --edges; --test not checked further |
| 2cf7c849 | Q1 facts found by refusal: Remote Control condition, merge driver, dispatch flag form, worklist kinds | forge/CLOUD.md and the help of two tools | partly | merge line in CLOUD.md present; Remote Control and the two help texts still absent (see rows above) |
| 6b3c9fe1 | (no separate row) | | | |
| f63f5215 | Skill had to be written after node N3 (work order between sessions) | "порядок работ" (no record) | unknown | a process order; no file carrier to check |
| f63f5215 | reject: spec omitted the folder holding product code root; a fact line on it stayed silent | spec (fix claimed 406f56a6) | unknown | commit 406f56a6 not in .git/logs/HEAD; fix text not located |
| f63f5215 | Q1: work order between two sessions (skill vs. node) | "порядок работ" (no record) | unknown | no file carrier |
| 97c093c4 | hook reminds that COORDINATOR.md was not read though it was read by a Bash cat after compaction | forge/hooks/budget.py (tool) | unknown | REMIND text found; which tool calls set the read mark was not traced |
| 1e5c3234 | Go toolchain: cloud container Go differs from factory Go | forge/CLOUD.md, What the host lacks | fixed | "put `GOTOOLCHAIN=go1.26.12` before `factory_build.py package`" |
| 1e5c3234 | Reject (reject 1, first half): critic run mandatory; one fix round planned in advance | .claude/skills/product-docs/SKILL.md | fixed | "runs the product in a scratch copy"; "Fix round ... Planned from the start" |
| 1e5c3234 | Reject (second half): caveats widen a sentence; say less | skill | fixed | "Say less."; "Two true sentences joined into a wider one are a new claim." |
| 1e5c3234 | Reject (t-11152ERL): "each/always" phrases run before written | skill | fixed | "\"Each\", \"every\", \"always\", \"never\" ... are run before they are written." |
| 1e5c3234 | TESTING item 5 read two ways (test volume) | forge/TESTING.md item 5; .claude/agents/builder.md | fixed | builder.md "counted on the whole branch from where it left main" (L-644XKW done) |
| 02d564ff | Q1(a): GitHub cannot merge worklist.yaml; rule line for a cloud branch | forge/CLOUD.md | fixed | CLOUD.md "Merge origin/main into its branch locally" line present |
| 02d564ff | Q4(в): cloud start rule never run live | forge/CLOUD.md, Before the start (L-700VTL done) | fixed | rule text present; live run not measured |
| 2cf7c849 | Program output with a wrapper's exit code (scouts read it as success) | forge/calibration.md, K24 | fixed | K24 "the product's output is attached with the program's own exit status" |
| 2cf7c849 | 7 of 13 false sentences were not confirmed on a second pass | forge/calibration.md, K24 | fixed | K24 "the Architect reads each claim at its carrier and runs the product where a run settles it" |
| 97c093c4 | Take of a work-list record invisible to a cloud session; card not withdrawn | forge/CLOUD.md, Before any work | fixed | "It is yours when it is `in_work` and no `take-over:` ... " (L-700VTL done) |

## Count per file (points naming a fix place = rows)

- 1e5c3234: 15 points, 15 rows (still there 8, partly 2, fixed 5)
- c4f4b863: 0 points with a fix place, 0 rows
- 6b3c9fe1: 3 points, 3 rows (still there 2, partly 1)
- f63f5215: 5 points, 5 rows (still there 1, partly 1, unknown 3)
- 02d564ff: 7 points, 7 rows (still there 1, partly 4, fixed 2)
- 2cf7c849: 7 points, 7 rows (still there 2, partly 3, fixed 2)
- 97c093c4: 2 points, 2 rows (unknown 1, fixed 1)

Total: 39 rows. still there 14, partly 11, unknown 4, fixed 10, gone 0.

Left out (fix place `nothing`, counted): 1e5c3234 15; c4f4b863 0; 6b3c9fe1 6; f63f5215 8; 02d564ff 9; 2cf7c849 13; 97c093c4 3. Total 54. Points with no fix label at all (causes, decisions, questions) were not counted and are not listed.

Note on the "still there" hook/tool rows: a repo "still there" verdict means the cited text or code is unchanged in the current file; it does not prove a live run.

## Trail

Entries read (given paths): the seven files under C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/retro-sweep/ (1e5c3234, c4f4b863, 6b3c9fe1, f63f5215, 02d564ff, 2cf7c849, 97c093c4).

Repo files read: forge/worklist.yaml (Grep for ids and state; Read of single records), forge/hooks/foreign_write.py (Read of a 12-line span), forge/tests/test_worklist.py (Read of 5 lines and grep), factory/cmd/factory/verbs_test.go (Read of two spans), forge/tools/journal.py (Read of a 12-line span; grep), forge/CLOUD.md (grep), forge/COORDINATOR.md (grep), forge/TESTING.md (grep), .claude/agents/critic.md (grep), .claude/agents/builder.md (grep), .claude/skills/product-docs/SKILL.md (grep), forge/calibration.md (grep), forge/tools/worklist.py (grep), forge/tools/dispatch.py (grep), forge/tools/product_docs.py (grep), forge/tools/ci.py (grep), forge/ci-jobs.json (grep), forge/hooks/budget.py and session_start.py (grep), factory/craft/test-code.md (grep), measure/tools/codex_arm.py (grep path), .git/logs/HEAD and other .git files (grep).

Searches (tool Grep, case-insensitive where marked; positive control in brackets): `mask[a-z]* (any|the|a) (probe|value)|probe value|замаскир` over the repo, files_with_matches (control: 20 hits incl. factory/docs/safety.md); `LC_ALL|grep -P|\\x\{` in dispatch.py (control: `edges` in same file hits); `(?i)remote` in CLOUD.md (control: 2 hits); `json\.load\(open\(` in test_worklist.py (control: 2 hits, plus json.load(open(path)) found); `\bcd\b` in foreign_write.py (control: 38) and in dispatch.py, COORDINATOR.md (no hits); `(?i)expected.to.fail|xfail|test (is )?(deleted|removed)|special.case|runs? it|asks whether` in factory/craft/test-code.md (control: "skip" hits in same file); `tools_late` over forge/ and measure/ (hits); `remerge` over repo (hits incl. product_docs.py); `in no milestone|commit not found locally` over forge (hits only "commit not found locally"); `(?i)worklist|info` in ci.py (no hits); `(?i)(usage|--kind|kinds|source)` in worklist.py (hits); `TEXT_MAX|NOTE_MAX` in worklist.py (hits); `--by|nothing compared` in journal.py (hits); `subprocess|shell=` in journal.py (hits).
Hash search over .git (files_with_matches) and .git/logs/HEAD (-o): 424d3b89d, a260a8b8d, cc260a5fd found in logs/HEAD; 9e13cbfcd, 296282f21, 8e11854a, 03e629fb, 2cd7d056, 406f56a6 not in logs/HEAD (other .git files matched one of the set; not decoded).

## Not done
- No git object lookup: the commit hashes claimed as fixes were checked only in .git/logs/HEAD; fix claims rest on the current text, not on the commits.
- No live runs (no Bash tool in this role): the app-side model choice, the Remote Control start condition, a live Codex session, and the Mermaid rendering were not checked. These are environment checks outside this role's tools -- a tier with Bash is needed.
- Not read: forge/tests/test_writers_model.py; the ci.py print path for job output; the read-mark logic in forge/hooks/budget.py (state unknown); the spec of commit 03e629fb and the spec of 406f56a6; PR 332 branch content (L-684YTF text may live there, not on main).
- Process-only points (work order between sessions, "порядок работ") have no file carrier and are not judged.
- Points without a fix label were not counted or listed; the count of `nothing` items is by reading the labels, so it may be off by one or two.
