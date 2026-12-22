# Plan review t-10769IMT: draft t-10764IMT (R1, R2, N3) with the Architect's rulings applied

Base: main checkout C:/QAFactory/forge2-repo at fbd147ce (`git rev-parse --short=8 HEAD`), factory/ clean (`git status --porcelain factory forge/tools forge/tests measure/tools` printed nothing).

## Verdict lines
- R1: fit_with_fixes -- every removed name's caller is in the card (grep below); four adapter tests and one free fixture that read `Checked`, `probe_state` or `marker` are unnamed, and the binding checks they hold need a row (F9, F10)
- R2: fit_with_fixes -- complete by grep; one name left lying, `safe_copy` in install_smoke.clean_env (F11)
- N3: blocker -- the check runs before the gate's return turn, so on the launched road the last stage's return-turn writes are never shown (F1); the "cannot list" question passes on free words and gets an answer turn (F2); inherited GIT_* env makes the list fail open (F3)
- tests (Q5): fit_with_fixes -- N3 row 12 cannot be built on Windows as written; the battery rows for baseline.json, the `changes` key and the git env are missing (F7, F8)
- one road: fit -- git-only is the one exclusion that stays: carrier W-689IMT (her "remove it" answered a proposal naming "the project's git") plus ruling Q5; no harness, language or profile is read by N3
- factory node: fit -- R1, R2 and N3 each carry `project differs:`, `free agent:` and the harness answer
- VARIETY: fit -- no git, branch Unknown, and an unreadable store each lead to a line said once, a debt row or "shown"; nothing blocks and nothing defaults silently
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R1 refuses an old receipt's `marker` key, but the same file accepts an old `cost` key into `OldCost` (adapter.go:187-190): two forms for one case (F10). N3 adds no second writer: writeQuestion, opened.Match, opened.Branch and paths.WorkRel are all reused
- CODE QUALITY: fit -- plan gate, no code; `none found: no function or nesting is drafted beyond names`
- overall: blocker -- failure_class: spec (F1-F3 are decisions the card states wrongly; fixes below, no redraft needed)
- class completeness: walked the gate's exits (gate, giveBack, asked, park, carry, planLeft dead end, the stage's own dead end, stop) and both roads (runner, `next`). Every git input surface walked: env, repo config, pathspec, cwd and the output form. Every hash input walked: regular file, symlink, directory, FIFO, large file. For the records the filter trusts I walked who can write them. Neighbour findings: F5, F6, F7, F12.
- probe: none -- plan gate, no code to mutate

## Findings

F1 (N3, blocks). Draft item 7 puts `r.changes` first in run.go::gate (run.go:760). On the launched road, giveBack (run.go:828-861) then resumes the stage's live session (`r.call`, then `r.asked`) and reads the problems again. Writes made in that return turn, or in its answer turns, come after the check. A middle stage's writes are only caught one stage late. The last stage ends in `done`, so they are never shown. Input: the last stage fails a predicate, its return turn writes src/c.go, and the request reaches `done` with nothing asked. Fix: call `r.changes` after the giveBack block, just before the gate row's appendRow (run.go:776). A park and resume re-enters pass, then asked, then gate, with `r.returned` restored from the `waiting` row (run.go:331), so there is no second return. Add a variant to test row 1: a return turn in the last stage writes a file and it is shown.

F2 (N3, blocks). Item 11's "cannot list" question has no options and no `changes`, so `Q.Changes == nil`. When she answers in words, partition (ask.go:438-449) puts it in `pend`, and answerTurn (ask.go:520-545) resumes or relaunches the stage with her words. The gate then goes on because of free words, which goes against the card's own invariant (P13, D-54HOU). Fix: write it as a changes question with a present, empty `changes: {}` and the options keep|undo. keep = "go on; this exit is not checked", undo = "look again at the next exit". readQuestion must tell an absent `changes` from an empty one. This also removes the separate optionless kind (see the less-code list).

F3 (N3, blocks; battery git-child). Item 3 sets GIT_OPTIONAL_LOCKS and GIT_TERMINAL_PROMPT but inherits every other GIT_* key. GIT_DIR or GIT_WORK_TREE (a run under a git hook or a harness that exports them) diffs another repository. GIT_INDEX_FILE reads another index. GIT_LITERAL_PATHSPECS=1 makes `:/` a literal path, so ls-files lists nothing and every untracked write passes unseen. A repo config `diff.relative=true` cuts `git diff` down to the cwd and re-roots it. Fix: drop every inherited key that starts with `GIT_`, then set the two. Run every call after rev-parse with `-C <project>/<cdup>` (the top), so no `:/` and no `--full-name` are needed. Give diff `--no-relative --no-ext-diff --no-color`. Grep `GIT_DIR|GIT_WORK_TREE|GIT_INDEX_FILE` over factory/ gives 0, so there is no helper to reuse. The positive control, the same grep with `exec\.Command\("git"`, hits dashboard/rate_add_test.go:92. Add to the forge/batteries.json git-child kind: "an inherited GIT_LITERAL_PATHSPECS or a repo `diff.relative` config".

F4 (N3, fix in card). Take caps the baseline at 5000 paths, but baseline.json is read through rec.read (record.go:118-124), which is bounded by maxRecord = 1 MiB (gates.go:23). 5000 paths of about 140 bytes, each with a 64-hex hash and JSON quoting, come to over 1 MiB. At exit that baseline is "unreadable", and the whole request falls to the no-baseline debt while being under its stated cap. Fix: cap by the encoded size (the baseline must fit maxRecord, otherwise `none` with that reason), and read it with local.DecodeJSON (strict: duplicate and unknown keys are refused). Test row 7 uses long names.

F5 (N3, fix in card). Item 4 opens anything that is not a directory or a symlink. An untracked FIFO (unix) blocks os.Open forever, and no cap covers hashing, so the gate hangs. Fix: hash only `Lstat().Mode().IsRegular()`, use Readlink for a symlink, and give anything else "" (unknown).

F6 (N3, fix in card). A path whose hash is "" can never be dropped. The keep match needs "the same non-empty hash" (item 6), and "" at start never equals "" now. Her submodule, nested repository or large file that was dirty at start is shown at every stage exit, and on the live road every stage parks. Fix: drop the 64 MiB cap and stream the file through sha256 with io.Copy; memory stays flat. Let a keep of an unknown path hold while it stays unknown, so it is shown once.

F7 (tests, fix in card). Row 12's newline, `"` and symlink cases cannot be created on Windows (the go-windows job). Make them unix-only with a skip that says why; keep non-ASCII and the leading dash on both. Add these rows:
- one table for baseline.json: empty, `{`, `dirty` null, `dirty` a string, a duplicate key, an unknown key, over maxRecord. Each gives the no-baseline debt.
- the question's `changes` key null or a string: no option passes and no opened row is written.
- `said --option keep --option undo` and `--option ""`: refused by the existing parser.
- an inherited GIT_DIR, GIT_LITERAL_PATHSPECS and `diff.relative` with a subfolder project (F3).

F8 (battery mapping). Record-file rows: absent (row 16), and empty, null, wrong type, very large, duplicate, unknown key and out of range (F7 table). For the new key through an existing reader, F7's `changes` row. cli-args rows: empty argument and flag twice are F7's row. Quotes, spaces, non-ASCII and a config-document argument are not applicable: `keep` and `undo` are closed tokens through the existing `said` parser, and no path or user text reaches a git command line (item 3, -z). git-child: F3's row.

F9 (R1, fix in card). Item 16 does not name four tests. TestInvalidTrustedProfilesAndReceipt (adapter_test.go:345-374) calls `Checked` and `probe_state`. TestBindingAndSessionIntegrity (:376-419) calls `Checked`. TestHostileOutputCannotLeak (:325-343) uses a receipt holding `marker` and runs `probe_state`. TestOldReceiptRefused (:447-456) runs `probe_state`. Item 12 names stub_test.go's profile map, but stub_test.go:231-234 also writes a receipt with `marker` and the marker file. TestBindingAndSessionIntegrity holds three behaviours that must stay: a receipt from an older package is refused, a receipt for another profile is refused, and an ambiguous `Profile`/`profile` key is refused. Fix: name these files, and add an R1 row "Confirmed is false for a receipt of another package digest, another FACTORY_HOST_PROFILE, or a doubled profile key", or name the file::row that keeps it.

F10 (R1, consistency, fix in card). R1 refuses an old receipt holding `marker`, so every project that has probed must probe again, and each probe is a paid hello launch. In the same struct, an old `cost` key is accepted into `OldCost`, "which nothing reads or writes" (adapter.go:187-190). Fix: one field, `OldMarker json.RawMessage `json:"marker,omitempty"``, with the same comment. R1 row 2's "marker -> false" then becomes "an old receipt with `marker` still confirms". Otherwise the card must state why refusal is better here. The choice is the Lead's.

F11 (R2, fix before merge). After R2, install_smoke.clean_env's parameter `safe_copy` (install_smoke.py:37-40) is only HOME, so the name lies. Rename it `home` in its callers in install_smoke.py and test_install_smoke.py.

F12 (N3, must be named; the Lead decides the form). The filter trusts opened.jsonl rows and questions/<n>.answer.md, and both sit under the work root that the filter excludes. Without the hook, a stage's own write tools can append an opened row or write `option: keep`, and its changes then pass with nothing shown. A launched stage can also clear its launch fields and run `free said` itself. The draft names neither. The package under `.light-factory/factory/` is also excluded and is guarded only by install.Verify's digest check; if L-567IMT removes that check, package writes become invisible too. Fix (0 code): put it in the card's Limits and in START.md's "Not guarded:" ("a stage that writes the factory's own records can pass its own changes; the harness's permission questions guard them"). Also add "a push, a new branch, tag or stash": the draft's own adversarial line shows that a commit, push and reset to the start commit leaves no difference.

F13 (N3, fix in card). A stage that dies twice reaches dead_end (run.go:607-609) without a gate. Its writes are shown only at a retry's gate or at a stop; if she leaves the request, they are never shown. Fix: the dead-end print runs the same filter and stop line as item 9 (about 3 lines), or name it under Limits.

## Less code (W-688IMT), each with no loss in what she is shown
1. The optionless "cannot list" kind folded into a changes question with `{}` (F2): about -8 lines.
2. The no-baseline branch folded into `Base.None` (a missing or unreadable baseline gets a reason string; one debt path): about -5 lines.
3. One question per exit instead of one per 20 paths: the first 20 paths plus "and N more, asked after these", with the next 20 at the next pass. This removes the per-20 loop and the exit's 5000-candidate case (the 8 MiB output cap still bounds it): about -8 lines.
4. The 64 MiB cap and its unknown case replaced by a streamed hash (F6): about -3 lines and one test row.
5. `:/`, `--full-name` and the prefix arithmetic for the list replaced by running at the top (F3): about -2 lines, and it removes a failure.
6. Q2 (b) price "about 133 lines" contradicts (a) "about 12 lines beyond (b)": restate it or drop it.
Smallest honest form: changes package about 60 lines, free/changes.go about 35, ask.go 8, free.go 10 (start plus stop), run.go 2. That is about 115 card lines, about 195 built at 1.7x, against 145/250.

## Seam and class notes
- R1 and N3 both edit ask_test.go (the Allows rows) and ask.go's neighbours. The R1 -> R2 -> N3 order keeps them additive.
- N3 reads opened.Standing and opened.Match on project-relative paths (sibling line: the opened rows package is read by the new check). The launch grant and the probe receipt stay for the launched road (adapter.go: probeLaunch, checkedReceipt, Confirmed).

## Spot-checks (claims with carriers; each negative with its positive control)
- Removed hostadapter names' callers outside tools/hook: Grep `hostadapter\.[A-Za-z]+` -o over factory/. Checked at project.go:113, Proven at brief.go:24, HookTable at rows/package.go:85, MaxEvent only in hook_test.go: all in R1 owns. Positive control, same grep: CheckProfile at rows/package.go:98 (kept).
- `opened.Allows` callers: ask_test.go:622-691 only (R1 item 8). `OpenRequest`: journal.go:552 and journal_test.go:1044 only. `HostIDs`: hook_test.go and adapter_test.go:1092 only.
- `FACTORY_SAFE_COPY` (git grep over the repo minus logs, specs, archive, runs): START.md:13, project.go:83,87, project_test.go (8 lines), test_install_smoke.py:68, test_score.py:474,784,804,873,879, install_smoke.py:41,103, arm.py:23,65,813,1082 -- all in R2 owns. Positive control: the same output line test_install_smoke.py:68 carries FACTORY_TRUST_SHA256.
- `UNPROVEN|...|outward_write` count over the repo minus records: the only hits outside owns are craft/check-selection.md:33, craft/requirements.md:25, stages.py:175 and builder.md:10, all the plain word "unproven" (read) -- not hook text.
- Ratchet baselines (crap, suppress, vulture, budgets, caps): no row names a touched file. `tools/hook` occurs in forge/*.json only at mechanisms.json:147 (R1 item 18).
- The resume path re-enters the gate: run.go:283-336 (entry, afterWaiting sets back), run.go:618-636 (pass), next.go:121-175 (leadOn, gateHanded). Traced, and it holds for F1's fix.

## Trail
Read: the draft whole; the rulings whole; readers file sections 7 (lines 5-25); safety-code-review grep; owner-words W-688..690IMT, D-87IMT. Code read: adapter.go 1-158, 160-219, 400-689, 689-888; project.go 55-134; project_test.go 260-291; stub_test.go 205-249; adapter_test.go 325-457; run.go 275-429, 580-640, 700-903; next.go 90-209; ask.go 20-189, 270-633; opened/branch.go 1-80; local/store.go Check/Write/Create; record.go 118-124; install_smoke.py 35-45, 98-112; arm.py 670-683; test_score.py 676-697; universality.py docstring; universality-names.json keys.
Ran: the Grep and git grep commands named above; `git rev-parse --short=8 HEAD` -> fbd147ce; status -> empty.
