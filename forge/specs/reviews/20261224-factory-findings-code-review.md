# Review: stores of the Factory page (t-10960IMT)

Diff `39b79d36...be1f751a`, `factory/` only. Spec: `forge/specs/20261224-factory-blocks-spec.md`, sections 1-3a, 6.

## Verdict

- code against the spec: blocker -- F1 (the road for the person's own words is closed by the command file), F2 (a secret in `--task` is stored as it is)
- tests: fit_with_fixes -- F5: two of three probes survived
- one road: fit -- no language, project or runner name; `universality.py` prints only `default:` rows the diff did not add
- factory node: fit -- the spec answers `project differs:`, `free agent:`, `harness:`; no harness is named in the diff
- otherwise: blocker -- F1, F3, F4, F6, F7; cases tried at each choice below
- VARIETY: fit_with_fixes -- nothing stops a stage; F3 loses a row on an unknown scope
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F8, and the size audit
- CODE QUALITY: fit_with_fixes -- size audit; no function over 60 lines or 3 levels
- texts: fit_with_fixes -- F1, F9
- architecture: fit -- AR-27, AR-28 named in the commits; `Findings` and `Needs` have no reader but tests until the page card, as the spec orders
- class completeness: axes walked: size, encoding, empty and torn input, scope form, letter case, repeat, two at once, neighbours in the touched files; leftovers are F3, F4, F7

failure_class: spec (F1: `command_text` was missing from the readers of the dead-end text), capability (the rest).

## Findings

**F1, blocks. The person's own words at a stopped step are turned away by the command file.** `factory/data/craft-pages.yaml:15` tells the leading chat, for any question with a `For the agent only:` line: "run its command with the one offered word their reply names; if it names none or two, show them the offered words once more and wait". The new `part_dead_end` has such a line. Input: "leave the mobile part out and go on" (the spec's own example) names neither `retry` nor `stop`. By the command file the chat shows the two words again; by the new line it writes a file. The standing order drops the words. Fix: in line 15, after "names none or two": "and that line gives no command for their own words". `allow | deny` and `keep | undo` stay as they are.

**F2, blocks. `--task` is stored unmasked.** `collect.go:62-64` checks only the form and `finding` (`:127`) cleans only text and kind. Run: `finding --task sensitive-value --file f`, where `sensitive-value` is what the test store's `Check` refuses: accepted and written. This folder goes to the developers. `Path` checks its story (`checkAll`). Fix: put `task` through `clean`, as the text is.

**F3, fix before merge. A fact whose scope has no form is lost; a need with the same scope is kept.** `{"text":"plain","source":"found:README.md","scope":"mobile app"}`: the gate returns it, and written again it ends as `knowledge not written ... scope is project, stand:<name> or area:<name>`. The same row with `need` is stored as `mobile app: ...`. `area:web: checkout` is refused the same way. Section 3a says any row, a need or not. Fix: one road for both (`knowledge.go:460`, `:592`, `gates.go:878`); it also removes the `need` parameter.

**F4, fix before merge. A need with scope `request` becomes project knowledge.** Run: `{"need":"knowledge","text":"which export is meant","scope":"request"}` passes the gate and is stored as `(not known yet) request: which export is meant`. `errRequestOnly` (`knowledge.go:77`, W-641LOQ) says a fact of one request is never stored, and section 3 says the same of a need. The exception at `:460` skips that refusal too. Fix: keep `errRequestOnly` for every row.

**F5, fix before merge. Tests that do not hold their claim.**
- `knowledge_test.go:1306`: "a pattern at an unknown stand" passes for another reason. The key `secret_patterns.x` is refused with "takes no field" before `filed` is reached. Probe 1 survived. Use key `secret_patterns` and assert the text.
- `TestRetryWithTheirWords` never looks at a second stage: with the stage filter of `withWords` removed it is green (probe 2). Every later brief would then carry the words. Add one look at the next stage's brief.

**F6, fix before merge. A key kept as text is reported as a key.** `knowledge set stand.address --scope stand:zz` prints `ok KN-5`; `Set` returns `keyed=true`, while its comment (`knowledge.go:634`) promises false for a row stored as text. The end print of a request omits "kept as text: no factory tool reads stand.address". A second value stands beside the first, both live. Fix: `Set` returns false when `filed` took the key away; `add` and `set` print "kept at project: <the place> is not known". This answers the builder's open point: yes, the caller must be told.

**F7, fix before merge. Small words still bent or dropped.**
- `until` with no `need` is dropped without a word (`Add`, `knowledge.go:542`): the row "not known" becomes a plain fact. Read it as need `other`.
- `until` over 2000 bytes passes the gate and the need is lost at the store ("its until is over 2000 bytes"). Add it to the `max` at `gates.go:871`.
- Gap `None` is stored as a gap; only the exact `none` is empty (`save.go:378`). Compare after trimming and lower case, as `word` does.
- Weight `Main` beside a `main` is silently ordinary; alone it is refused with "0 main targets". Compare in lower case (`gates.go:337`).
- A second `retry` without a file loses the words of the first (run: words in the brief `true`, then `false`). Take the last `retry` that has words.
- A secret pattern at a KNOWN stand is stored `ok` and masks nothing (run: `tok-12345` stays). It is older than this diff, but `filed` now states the rule and applies it to unknown stands only. Test `scope != project` first; the branch gets shorter.

**F8, fix before merge. The byte order mark.** Words saved by PowerShell 5.1 reach the brief as `\ufeffleave the mobile part out`. `collect.go:132` and `ask.go::offeredWord` each strip it; `free.go:390` does not. Strip it once, in `local.ReadText`.

**F9, fix before merge. Texts, read as the agent who gets them.**
- `part_factory`, "a file of your evidence folder": the planner's, the last stage's and the onboarding brief name no such folder of their own (only `part_ask` does, live only); a checker's is another one. Write `.light-factory/free/%(task_id)s/evidence/`.
- `part_dead_end` "write those words to a file" and `command_text` "in a file" name no place. A chat will write it in the project, and the person is then asked about a changed file (`paths.go:20` gives this as the reason for `.light-factory/reply.md`). Name `.light-factory/reply.md`.
- `part_retry_words` is a heading and the words, with no order. The planner is the only stage that can stop (`planLeft` is the one caller of `deadEnd`), and later stages see only its plan. Add: "Where they differ from the request, they decide. Later stages do not see them: put what they change into the plan."
- `part_need` stands inside the `answer` bullet of `free_plan`, so its rule for reading a `(not known yet)` row looks like a rule of that route. Move it below the three routes.
- Doubled: "`factory` is the program under ..., in the folder of this system" now stands twice in every live brief. Keep it in `part_factory`, drop it from `part_ask`.
- The refusal of `--task ..` says "name the number with - in place of .": the caller gave no number. Say "the task".
- The other new texts are clear.

## Siblings in the touched files that still refuse or drop

- `gates.go:760`: a test with `result` "skipped" or "blocked" is not counted as not run; with `not_run` 2 the hand-in is returned. Fix here: any result other than passed or failed is a not-run word.
- `SourceForm`: a source is a file of the project or an answer; a wiki or tracker page has no form, so the fact is lost. It guards evidence, so the choice is the Lead's: propose a node, "a fact from a page outside the repository", owner the Lead.
- `resolveAction`: an unknown action is written as `other: not in the index`. Privacy; stays.
- Route, verdict words, `--option` words, `route_doubt.between`, `ScopeKnown`: stay closed by section 3a or as a safety limit.

## otherwise: cases tried

- finding kind `Odd   Thing`: kept as one line; ` Broken `: `broken`; empty: `other`.
- need kind `a new kind`: kept, shown by `Needs`.
- need scope `mobile app`: kept with its place; fact: F3; `request`: F4.
- gap `Weird ...`: kept, masked, 40 characters; `None`: F7; a list instead of a word: dropped, as before.
- weight `critical`: shown as written; `Main`: F7.
- outcome `skipped`: asks for `why`.
- choice in own words: refused, names the two offered; F1.
- route: closed, the brief names `work_checked` for the rest.

## Edges asked

- Need with a key or a stale: returned at the gate; past it, written in its other form. Good.
- Secret pattern at an unknown stand: refused; the CLI tells the agent, the end print tells the person ("a secret pattern masks only at scope project"). Good, untested (F5).
- 2000 bytes of text plus a 1500-byte place: stored and read back; the store has no size check at reading. No loss.
- After a stop or outside a request: the writer opens no request (read; outside a request also run). 20 at once: 20 files.
- Torn, foreign, `null`, a folder named `.json`, a file in place of the folder: each named with its cause; other extensions are skipped.
- A knowledge file of the previous release: the three fields are `omitempty`, and a store with no need row keeps its bytes (tested).

## Size audit

Code without tests: 362 lines added, 94 removed. Can go:

| What | Saves |
|---|---|
| `knowledge.Stored`, `runner.stored`, the new error branch in `writeFact`: a second read of the store only to compare text. Compare `f.live()` and place + `f.live()` with the live texts through one pure function; it also stops a second copy once the area becomes known | 15 |
| `put` goes back into `writeFact` once that branch is gone (check the complexity limit) | 4 |
| `readDir`: `os.ReadDir`, and `os.Stat` only on "not there", inside `Findings` | 8 |
| `numbered` and its use: stamps have one length, so compare stamp, then name length, then name | 8 |
| `findingRow` and `Found`: one struct, `File` and `Err` are already `json:"-"`; the comment also names a type `Finding` that does not exist | 6 |
| `rowSource`: one condition in `validateNew` | 6 |
| the `need` parameter and the exception for needs (F3) | 3 |
| `withWords`: `withList` reads the same rows right after it | 5 |
| `weightMain` in a block of one | 2 |

About 57 lines. The rest is what the spec asks for; the estimate of 180 was low.

Test no spec line asks for: `TestFindingThroughTheExecutable` (20 lines with imports). Its comment says it exists to give two readers a caller, and its `Needs` half checks an empty list. Weakest row; the page card removes it.

## Seam and class notes

- Section 3 and section 6 promise two release-note lines (do not move `knowledge.yaml` aside; the command file is registered again). No release notes file names `knowledge.yaml`; the commits do not mention it. The Lead places them.
- No pull request and no CI run exist for `be1f751a`; the branch is not on the remote. The clone and complexity ratchets are unread.

## Trail

- Read: the whole `factory/` diff; `knowledge.go`, `cli.go`, `collect.go`, `gates.go`, `save.go`, `run.go`, `free.go` around it; `onboarding.md`; `command_text`; the rows of `assignments.yaml` that hold the new slots or a dead end.
- Not done: the golden briefs beyond their slots; the whole `free` package.
- Control in a clean clone at `be1f751a`: `go test ./tools/collect ./tools/knowledge ./tools/rows` ok (1.7, 3.8, 1.8 s); eight named rows of `./tools/free` ok 4.5 s; `./cmd/factory -run TestFindingThroughTheExecutable` ok; `go vet` clean.
- Edges: throwaway tests in the clone, removed before the probes; `git status` was empty.
- Probe 1, `knowledge.go`, `case secretPatternKey(e.Key)` never true, `TestNeedRows`: `outcome: survived`.
- Probe 2, `run.go::withWords`, the stage filter removed, `TestRetryWithTheirWords`: `outcome: survived`.
- Probe 3, `save.go`, `contains(liveText, stored)` made `f.live()`, `TestNeedSaved`: "the same rows were written twice", `outcome: killed`. Status after: empty.
- Negative claims: `deadEnd(` has one caller (grep, non-test); `ReadDir(` has two other sites, `host_adapter/adapter.go:269` and `install/swap.go:20`, neither a shared helper; line ends are CRLF throughout in the four files counted.
