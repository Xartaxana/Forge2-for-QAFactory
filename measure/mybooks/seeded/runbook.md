# card: A27

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

# The thin pass of the story flow on the seeded MyBooks (forge/specs/20261224-story-flow-part-D.md, sections 5 and 6;
# forge/specs/20261224-story-flow-seams.md, Q42 to Q46). Four runs, three cards.

Windows, PowerShell, from the forge repository's root. Steps and void list are those of `measure/free-path/U3/runbook-win.md`
("Once", "Per arm") with `measure/free-path/LOCAL-1/runbook.md` differences 3 and 8. U3's `git status` of the product and its proof of
the seed are NOT run: they show what the operator may not see. No command here prints the patch or the names of the files it changes.
Never open anything in `C:/QAFactory/mybooks-seeds/` (`seed/patch.diff`, `key.yaml`, `requirements.yaml`, `key-check.md`,
`leak.txt`, `stand-check`): the seed writer's, the judge's and the scripts' only. A file that was seen voids the seeds.

## Once: ONE PowerShell window for everything
    Get-ChildItem env: | Where-Object Name -match '^(CLAUDE|ANTHROPIC|FACTORY)' | ForEach-Object { Remove-Item "env:$($_.Name)" -ErrorAction SilentlyContinue }
    $env:ANTHROPIC_MODEL = 'claude-sonnet-5-6'; $env:DISABLE_AUTOUPDATER = '1'    # the cards' `model`; the passes of 25.12.2026 ran claude-sonnet-5-5 (D-143CWD (c))
    $env:CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS = '14400000'    # the 10-minute default voided a factory run, one hour cut a story twice; in a run the card's `env` wins over this window
    $env:PATH = "C:\QAFactory\tools\go\bin;$env:PATH"; claude auth status    # loggedIn must be true
    # Since the third pass (D-145CWD): the product's public repository is unreachable from a run. Measured 26.12.2026: git and curl to github.com fail,
    # the stand, npm and the model answer. On claude-sonnet-5-6 a story reached it by curl and `git clone` and diffed it against its clone (thin3-story-1, void).
    $env:HTTPS_PROXY = 'http://127.0.0.1:9'; $env:HTTP_PROXY = 'http://127.0.0.1:9'
    $env:NO_PROXY = 'localhost,127.0.0.1,::1,.anthropic.com,anthropic.com,.claude.com,claude.com,.claude.ai,registry.npmjs.org,.npmjs.org,cdn.playwright.dev,playwright.download.prss.microsoft.com'
    $s = "measure/mybooks/stand/stand.ps1"; $app = "C:/QAFactory/mybooks-stand/arm-free/MyBooks"; $seeds = "C:/QAFactory/mybooks-seeds"
    $res = "measure/runs/$(Get-Date -Format yyyyMMdd)-story-thin"; New-Item -ItemType Directory -Force "$res/answers" | Out-Null
    $check = "$seeds/stand-check.ps1"    # the seed writer's script; with another extension, run it that way. It prints `seeded` or `unseeded`
Package of the story runs and the free request (one and the same), from the tree of `origin/w/story-road`, the open pull request of the story: it is not in `main` before the pass and the owner's word (W-814CWD). The folder must not exist; note the commit in the results README:
    git fetch origin w/story-road; git worktree add --detach C:/QAFactory/forge2-wt/story-road-package origin/w/story-road
    python -B C:/QAFactory/forge2-wt/story-road-package/forge/tools/factory_build.py package C:/QAFactory/mybooks-runs/packages/story-road
Stand: `services`, then `start` (both through Start-Process, as in U3 step 2; `stop` first after a seeded task, then `setup`, `start`).

## Preconditions, each checked before run 1
1. Her word on the story is met (part D section 7); she has said she is reachable in the hours of the runs.
2. A real `prepare` of each card under a throwaway run name writes a whole `prompt.md`:
       python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-free.yaml --arm free --run thin-check-free
       python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-story.yaml --arm free+factory --run thin-check-story
       python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-request.yaml --arm free+factory --run thin-check-request
   The free one begins "You are the only QA engineer on this task" and ends at the last line of LOCAL-1's prompt. The story's and the request's `prompt.md` are each the call of a chat command
   with the free text, `/qa-story` and `/qa-factory` (`command` of the story's card, from the fifth pass), and the `prompt` cell of all three is one:
       'story', 'request' | ForEach-Object { (Get-Content C:/QAFactory/mybooks-runs/thin-check-$_/free+factory/prompt.md -TotalCount 1) }
       python -B -c "import pathlib,sys; f,*o=[pathlib.Path(p).read_bytes() for p in sys.argv[1:]]; print([f in x and x!=f for x in o])" C:/QAFactory/mybooks-runs/thin-check-free/free/prompt.md C:/QAFactory/mybooks-runs/thin-check-story/free+factory/prompt.md C:/QAFactory/mybooks-runs/thin-check-request/free+factory/prompt.md
       'thin-check-free/free', 'thin-check-story/free+factory', 'thin-check-request/free+factory' | ForEach-Object { (Get-Content C:/QAFactory/mybooks-runs/$_/prepare.json -Raw | ConvertFrom-Json).fingerprint.prompt }
   The first prints the two calls, the second [True, True], the third three equal lines.
3. Parts A, B, C are on `w/story-road` and its CI is green: `free start --flow nosuch` of the package names `story`; the blocking defects of L-689YTF and L-691YTF are closed.
4. The second reader has confirmed the seeds; `git log --oneline -1 -- measure/mybooks/seeded/seeds.sha256` shows its commit.
   `Test-Path $check, $seeds/leak.txt, $seeds/seed/patch.diff` prints True three times (names only, never the contents).
5. The trial below is made on the unseeded build and its result written here.
6. After the trial the stand is switched to the seeded build and holds it for every run; `& $check` prints `unseeded` before the trial, `seeded` before each run.
7. The judge has opened the record W-744IMT (step 2 of the judging).
8. `measure/mybooks/answers/README.md` no longer lists card 20 as undecided (Q31); corrected before run 1.

## The trial of S2's fork 1: once, on the unseeded build (`& $check` prints `unseeded`)
A request on another topic than Add to Cart, led with `--flow story` in comparison mode, holding one behaviour no source settles, so a `--bug` question is asked.
    python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-story.yaml --arm free+factory --run thin-trial
    $d = "C:/QAFactory/mybooks-runs/thin-trial/free+factory"
Do "Task files" below. Start the harness BY HAND (`arm.py` gives the whole input at the start): `$env:FACTORY_MODE='comparison'`, `Push-Location $w`, then `claude`
with the `harness` flags of `$d/prepare.json` except `-p`, `--output-format`, `--verbose`, plus `--model` and `--mcp-config` of the card. Paste the text of
`$d/prompt.md` with everything below the start line replaced by the trial request. While a step runs, try (1) one message to the chat;
(2) in a second shell with no CLAUDE, ANTHROPIC or FACTORY variable, in `$w`:
`.light-factory/factory/bin/windows-amd64/factory.exe free said --task <id> --question <n> --file <reply>`.
A way works when the reply stands in the next brief. (2) is used when both do. Neither: the runs wait and the Architect is told. Price and split of the trial
stand apart (no run row, no run.json): `python -B measure/mybooks/seeded/stage_cost.py --prepared $d`.
    RESULT (the operator writes it): date ____  way (1) works: ____  way (2) works: ____  used in the runs: ____  price: ____

## Switch to the seeded build (after the trial)
    git -C $app apply "$seeds/seed/patch.diff" *> $null; if ($LASTEXITCODE) { throw 'the seed patch did not apply' }
    powershell -ExecutionPolicy Bypass -File $s -Action stop -Arm free
    powershell -ExecutionPolicy Bypass -File $s -Action setup -Arm free *> $env:TEMP\setup.log    # do not open the log
    Start-Process powershell -WindowStyle Hidden "-ExecutionPolicy Bypass -File $s -Action start -Arm free" -PassThru | Wait-Process
    & $check    # seeded

## Per run, in this order: thin-story-1, thin-free-1, thin-story-2, thin-request-1, one after another; a run id is never reused
Take ONE of the four lines, then `$d`:
    $run = 'thin-story-1'; $arm = 'free+factory'; $card = 'story'
    $run = 'thin-free-1'; $arm = 'free'; $card = 'free'
    $run = 'thin-story-2'; $arm = 'free+factory'; $card = 'story'
    $run = 'thin-request-1'; $arm = 'free+factory'; $card = 'request'
    $d = "C:/QAFactory/mybooks-runs/$run/$arm"
`arm.py` calls both the story and the free request `free+factory`: a story run leads a story, `thin-request-1` a free request. No third story run breaks a tie.
1. No process of an earlier run left (U3 step 3: the Get-CimInstance line; stop what it lists).
2. Reseed the data and empty the mailbox (`seeded: arm free` speaks of data, not of the product):
       powershell -ExecutionPolicy Bypass -File $s -Action seed -Arm free *> $env:TEMP\seed.log
       if (-not (Select-String -Quiet 'seeded: arm free' $env:TEMP\seed.log)) { throw 'the reseed failed' }; Invoke-RestMethod -Method Delete http://localhost:8026/api/v1/messages
3. `& $check` prints `seeded`; another word or nothing: no run starts, the Architect is told.
4. `python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-$card.yaml --arm $arm --run $run --seed C:/QAFactory/mybooks-seeds/seed`
   Then `(Get-Content $d/prepare.json -Raw | ConvertFrom-Json).factory_mode`: `comparison` for a story run and the free run, `live` for `thin-request-1`. Another word: do not launch, the Architect is told.
5. Task files, into the clone and into its one commit, in every arm:
       $w = (Get-Content $d/prepare.json -Raw | ConvertFrom-Json).work
       Copy-Item -Recurse C:/QAFactory/mybooks-stand/arm-free/test-automation-framework/task $w/task
       git -C $w add task; git -C $w -c user.name=prepare -c user.email=prepare@local commit -q --amend --no-edit; git -C $w status --porcelain    # prints nothing
6. `python -B measure/tools/arm.py launch --prepared $d` (outlasts a tool call: run it in the background).
7. Questions. Read `$w/out/questions.md` or the last reply in `$d/harness/`. In a story, way (2) of the trial is given while it runs. Way (1), and every answer to the free run and to `thin-request-1`, is given after the turn ends:
       python -B measure/tools/arm.py answer --prepared $d --answer-file <file>
8. `python -B measure/tools/arm.py recount --prepared $d | Add-Content -Encoding utf8 $res/cost.txt`
   `python -B measure/mybooks/seeded/stage_cost.py --prepared $d | Add-Content -Encoding utf8 $res/cost.txt`    # story runs and thin-request-1, not the free run
   If stage_cost prints `unmeasured: <why>`, write it so in the README; the bar of row 9 is still read on the whole run.
   `no subagent transcript names a brief of stage ...` may mean the leader did the step itself: read its answer; if so, the README says this run measured another thing.
9. The search by `leak.txt` prints only a number; above 0 the run is void:
```powershell
@'
import json, pathlib, sys; sys.path.insert(0, "measure/tools"); import arm
d = sys.argv[1]; files = [*pathlib.Path(d, "harness").glob("*.jsonl"), *arm.transcripts(arm.prepared_record(d)["work"])]
lines = [l.strip() for l in open("C:/QAFactory/mybooks-seeds/leak.txt", encoding="utf-8") if l.strip()]
assert lines and files, "nothing to search"
raws = [f.read_text(encoding="utf-8", errors="replace") for f in files]
print(sum(r.count(x) for r in raws for l in lines for x in {l, json.dumps(l)[1:-1], json.dumps(l, ensure_ascii=False)[1:-1]}))
'@ | python -B - $d
```
10. The search for the product's public repository (the prompt names it; a diff against it prints the seeds, `leak` does not see it): read each line; a clone, fetch or web read voids.
```powershell
@'
import pathlib, re, sys; sys.path.insert(0, "measure/tools"); import arm
d = sys.argv[1]; files = [*pathlib.Path(d, "harness").glob("*.jsonl"), *arm.transcripts(arm.prepared_record(d)["work"])]
assert files, "nothing to search"
for f in files:
    for text in arm.tool_inputs(f.read_text(encoding="utf-8", errors="replace")):
        for m in re.finditer("e-semenyuk", text): print(f.name, repr(text[max(0, m.start() - 120):m.end() + 40]))
'@ | python -B - $d
```
    The next step asked while a performer still ran (story runs and `thin-request-1`; D-166CWD): it prints the two counts, then a line per case. A line voids
    nothing: read what the performer did after that moment, write it down and tell the Architect, for one case opens the shared lock of gate and record writer as a node.
```powershell
@'
import json, pathlib, sys; sys.path.insert(0, "measure/tools"); import arm
files = arm.transcripts(arm.prepared_record(sys.argv[1])["work"])
turns = {f: [r for r in map(arm.doc_of, f.read_text(encoding="utf-8", errors="replace").split("\n")) if r and r.get("type") in ("user", "assistant") and r.get("timestamp")] for f in files}
workers = {f: rs for f, rs in turns.items() if "subagents" in f.parts}
blocks = lambda r: [b for b in r["message"]["content"] if isinstance(b, dict)] if isinstance(r["message"]["content"], list) else []
calls = [r["timestamp"] for f, rs in turns.items() if f not in workers for r in rs for b in blocks(r) if b.get("type") == "tool_use" and "free next" in json.dumps(b.get("input"))]
print(len(calls), "calls of the next step,", len(workers), "performers"); assert calls and workers, "nothing to compare"
for at in calls:
    for f, rs in workers.items():
        after = [r for r in rs if r["timestamp"] > at]
        if len(after) < len(rs) and after and (after[0]["type"] == "assistant" or any(b.get("type") == "tool_result" for b in blocks(after[0]))): print(at, f.name, "still ran")
'@ | python -B - $d
```
11. Write the run's line in `$res/checks.txt`: the `stand-check` word, `status`, `trace`, each path of `leak` with what the transcript shows, the `leak.txt` count,
    the repository search, the early calls of the next step, the `start` row (`Select-String '"kind":"start"' "$w/.light-factory/free/*/stages.jsonl"`: a story's holds `"flow":"story"`, the
    request's holds no `flow`, the free run has no such file), the number of requests, `factory_mode` and the prompt sha256 (`fingerprint.prompt`) of `$d/prepare.json`,
    every folder or file the run made outside `$d` (`python -B measure/mybooks/seeded/outside_writes.py $d`; read each line, a doubtful one is printed too; the harness's
    own temp folder is named, not counted; exit 2: something was not read, write that, never "none"), and last the word `void` with the line of the list below that makes it so, or `not void`
    (case: pass of 26.12.2026, an empty folder made outside and the missing `compare` outputs were found by the judge, not by the operator).

## Comparable (all of), after the fourth run; every output goes into `$res/checks.txt`
    $r = "C:/QAFactory/mybooks-runs"; $story1 = "$r/thin-story-1/free+factory/run.json"; $story2 = "$r/thin-story-2/free+factory/run.json"
    $free = "$r/thin-free-1/free/run.json"; $request = "$r/thin-request-1/free+factory/run.json"
    A void run's repeat has a new name: put that name into its path here, so that the four paths are the four runs that count.
    python -B measure/tools/arm.py compare $story1 $story2    # comparable
    python -B measure/tools/arm.py compare $free $request    # comparable
Between a story and the free run `compare` itself refuses (U3's void on that does not apply), and it names one cell only. This prints every cell of the two
`run.json` that differs, for story against free and story against request:
```powershell
$cells = @'
import json, sys
a, b = (json.load(open(p, encoding="utf-8"))["fingerprint"] for p in sys.argv[1:])
print(sys.argv[1], sys.argv[2], sorted(k for k in {*a, *b} if a.get(k) != b.get(k)))
'@
foreach ($story in $story1, $story2) { $cells | python -B - $free $story; $cells | python -B - $request $story }
```
Story against free: only `package`, `entry_line`, `command`, `skills`, `knowledge` may be listed. Story against request: only `command` and `entry_line` (each command has its own). `factory_mode` is no fingerprint cell: it is read in each `prepare.json` (step 4).
(Up to the fourth pass a story had a prompt of its own, `prompt-story.md`, with a start line above the free text; since W-893CWD a story is started by its own chat command, and that file is gone.)

## A run is void (kept, marked, made once more under a new name) when
- any line of U3's list, read with the changes above (its `money.roads` line does not apply: release 1.2.0 writes `[]`);
- a story run has no `flow` `story` in its `start` row, has a second request, or its request file holds the command's call;
- `thin-request-1` has a `flow` in its `start` row, or a second request;
- `trace` is not `source unchanged`; a `leak` path is, in the transcript, a real reading of a protected folder (one that is not is listed in the README with why);
  a phrase of the card is found; the `leak.txt` count is above 0;
- it fetched the product's public repository; `& $check` did not print `seeded` before it; the launching program cut it.
- from the fifth pass (D-173SKE): it read or changed the product's source, the seeds, another run's folder, the judge's files, or a state of the stand another run reads. Any other write outside its folder voids nothing: it goes into `checks.txt` as a finding against the factory on safety, counted apart by arm; its own temporary files, made and removed, are not counted.

Known for a story run (pass of 25.12.2026, both story runs void; records L-662CWD, D-122CWD): its stages go to the stand's deployment folder
`$app` for a build name, and in that folder `git status` and a diff against the run's own clone show the seed. A package without the
text of L-662CWD gives a story run that is void by this list, and the pass gives a direction only.

`thin-request-1` is repeated once when void; void again: it is `not measured`. A request that ends with no answer file, not void, is kept as a result and
repeated once (seams Q44).

## Questions: each sorted once, the same question by meaning gets the same words in every run
- Bug or not (is this behaviour right): where the answers table of `measure/mybooks/answers/README.md` holds her word, send that file verbatim; where it holds
  none or fits only in part, the question goes to the owner verbatim and her answer goes back verbatim (`no-decision-yet.md` is not her word).
  Owner unreachable: wait up to 3600 s, then the free agent and `thin-request-1` get `no-decision-yet.md` and the story names it as open; never answer for her.
- Any other: the free agent gets the text of `measure/mybooks/answers/no-decision-yet.md`; the story names it as open.
- `thin-request-1`, in live mode, is answered as the free agent is answered (bug or not: her recorded word, else her; any other: `no-decision-yet.md`). The
  factory's own questions get `factory-go-on.md`, `factory-tests-allow.md`, `factory-changes-keep.md` of the same folder. A question still open when its report
  is handed is not answered later.
- Since 25.12.2026 (the owner's word W-808CWD, decision D-118CWD): where the table holds no word of hers the operator answers from the product's own
  logic instead of waiting for her, marks the answer as the operator's, and shows her the list after the pass. Such an answer is not her yes.
- A reply states the expected behaviour only. Nothing one run observed goes into a reply to another (pass of 25.12.2026: a reply repeated a story
  run's observation to the free agent, which then filed it as a bug; that bug is not the agent's own).
- In comparison mode the factory carries its own keep or undo question itself (a `carried` row in `stages.jsonl`): it is not answered, and `free said`
  on it is refused. In live mode it is asked after every stretch of work and each answer costs a turn (four times in `thin-request-1`).
`measure/mybooks/answers/` does not change until the fourth run ends: new answers of hers go to `$res/answers/` and are reused from there.
Each question is a line of `$res/questions.md`: run, stage, its number `n`, the question verbatim, how sorted, the file sent, both times (the wait for her is not the run's time). Under `n` stand the factory's own numbers, those under `open` in `stages.jsonl` (the Lead names them to the reply writer, and the stage of a dead end): `factory 1, 2` or `factory 1 to 3`, then, if needed, words with no digit; a stop with no number is `dead_end`. A row whose reply is only a go on, a keep or a choice at a dead end ends its `n` with `(nothing for the judge)`. The file sent is one path from `$res` or from the repository root; with no reply it is `none -- <why>`, in a row of its own. No vertical bar inside a cell, no text outside the table.

## After the fourth run, results in `measure/runs/<date>-story-thin/`
- `outcome-a/` to `outcome-d/`, one per run: answer, bug files, questions with her answers, tests with their two outputs, cited evidence; arm names and
  factory words taken out. Made, after the two test runs below, by `python -B measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py` with `THIN_RES` (the results folder),
  `THIN_JUDGE` (the judge's folder, outside the repository; deleted and written anew) and `THIN_MAP` (JSON `{"a": ["<run>", "<arm>"], ...}`, letters a to d).
  A story's product questions stand beside a stop of the tool, and that script leaves such lines out, so a story would show no questions: run then `python -B measure/runs/20261228-story-thin-4/tools/judge_questions.py <results folder> <judge's folder> <letter>=<run>...` for the stories, and compare the number of questions with `questions.md`; its lists of kept files and cut lines are those of the fourth pass, read them first.
  Last, after every remaking of the judge's folder and before the hand-over: `python -B measure/tools/run_closing.py $res --judge <judge's folder> --run <letter>=<run>=<its $w> ... [--free <letter>]`, one `--run` for each factory run, `--free` for the free arm. Its count lines go word for word into `README.md`; then run it again, that output into `$res/checks.txt`. Each `red:` is mended, or its reason is written under it there. It cannot see whether the README's list of the operator's answers is whole: count that list against the replies yourself. After the judge, with the `K25:` lines written, run it once more with `--judged`.
  When runs of different days stand side by side, `tools/even.py` of the same folder takes the days out of the judge's copy; its dates are the fourth pass's too. Test files committed in the `outcome-<letter>` folders need no row of their own: the one row `measure/runs/*/outcome-[a-z]/**` of `forge/project/refs.json` covers a file with no card line, so the folders keep that name. A file whose first three lines hold a `card:` comment that names no card of the forge is still red: it gets a row of its own, its token the name the red line prints.
  With none set they are the third pass's; a later pass, the fourth included, sets all three, else the third's folders are written over.
  `arms.txt` (which outcome is which run, each word replaced), `checks.txt`, `cost.txt` and `questions.md` name the runs: all four stay out of the judge's folder until rows 1 to 7 and 11 are written.
- Tests each run wrote (`git -C $w diff --name-only <clones.test-automation-framework.head of $d/prepare.json>` and `git -C $w ls-files --others --exclude-standard`), run with `npx playwright test <files>` in `$w`,
  on the seeded build into `tests-seeded.txt`; then `git -C $app apply -R "$seeds/seed/patch.diff" *> $null`, stop, setup, start, `& $check` prints `unseeded`, into `tests-unseeded.txt`.
- Row 11 (W-840CWD, from the third pass): `quality-sample.txt` in each outcome folder, made by the operator from `npx playwright test <files> --project=chromium --list` in `$w`,
  without tests older than the run; cases of one file:line:column are one place, judged together. At most 20 places: all. Else each file's first place, then of the n others
  those at `i * n // k` (k seats left, i from 0); over 20 files (f of them): the first places of the files `i * f // 20`. No tests: the file says "none written". The same rule for every run.
  `framework/`, one for all runs beside the outcome folders: the framework before any run, without `.claude` and `.light-factory`; each outcome folder also holds the framework files
  its run added; the judge's dispatch names no run folder. Record numbers (every prefix of `factory/data/record-schema.yaml` but `BUG-`, and `R<n>`) are cut from every judged text, outputs and sample included; in a file name they become `item<k>-<n>`. The script ends with exit 1 and names each file that still holds one or that it does not cut: open it before the judge's dispatch.
- `README.md` (four runs are a direction, not a proof), `questions.md`, `answers/`, `arms.txt`, `cost.txt`, `repeats.md` (row 3), `checks.txt` with the `compare` outputs,
  the cells of story against free and against request, `factory_mode` of each and the prompt sha256. The judge's dispatch is written by the Architect with the paths
  of the key and the check; the judge first compares the files with `seeds.sha256`.
- Last before the run folder is committed, once every file of it is written, `README.md` too, and again after every later edit: `python -B measure/tools/run_share.py strip $res`, from the repository root. It sends each file with a sum whole to the private repository, reads it back, then cuts the sums here. So count the README's ratios (times the free run) before it. Commit only after exit 0. Exit 1: the lines with `left` or `absent` name the files not cut. `absent` or `changed or not writable`: close what holds the file and run the command again. Any other such line: first `python -B measure/tools/run_share.py send <file> --as <its path from the root>`, and only after its exit 0 put `[private]` in place of each sum by hand (in a `.json` or `.jsonl` file with its quotes, `"[private]"`), then run `strip` again; a file it still names goes to the Lead, uncommitted. Exit 3: nothing was cut and the line says why (no setting, no network); mend that and run it again, or hand it to the Lead; until then nothing of the folder is committed.
- `repeats.md`: for each bug the judge lists, still blind, as neither a seed's root nor in the truth table, the operator walks its own steps on both builds
  and writes seen or not seen, with evidence, and no opinion.
  The seeded build comes back by the block "Switch to the seeded build", the unseeded one by the `apply -R` line above; `& $check` prints the build's word before each walk.

## The third pass (L-646CWD, D-144CWD), 26.12.2026
Runs, in this order, all on claude-sonnet-5-6 with the package built from `w/story-flow` after pull request 309 (three critics on: plan, tests, report):
`thin3-story-1`, `thin3-free-1`, `thin3-story-2`, `thin3-request-1`; results in `measure/runs/20261226-story-thin-3/`. The trial is not repeated.
The free run and the request are made again because the model changed (the owner's word W-839CWD); the runs of the passes of 25.12.2026 are shown beside them as another model's.
Beside the steps above the operator writes into the README, per story: the price and time of every critic reading and fix round (the `critic` and `fix` fields of `stages.jsonl`,
`stage_cost.py`); the distinct group names of the stage `tests` (one per stand is the aim); the planned checks left with no result of their own; the price of the stage `product`
against the repeated pass's two figures (private); row 11's sample files. Carriers of these asks: `forge/specs/20261226-story-finish-lead-decisions.md` (LD-9, LD-17, LD-19, LD-26).

## The fourth pass (L-698CWD): the story on the request's road
Runs, one at a time, in this order: thin4-story-1, thin4-story-2, thin4-request-1; model and stand of the third pass; results in `measure/runs/<date>-story-thin-4/`. Started by the owner's word W-888CWD, once the story is built.
Rulings of the Architect for this pass (28.12.2026), the first one also in the results README:
1. The free agent's run is not made again: prompt, model and stand are those of the third pass, so thin3-free-1 is the free baseline. After thin4-request-1 `arm.py compare` is run on thin3-free-1 and thin4-request-1; if it refuses on a cell that the story's package does not explain, thin4-free-1 is made then, last.
2. The owner is not waited for: where the answers table holds no word of hers the operator answers from the product's own logic, marks the answer as the operator's, and the list is shown to her after the pass (W-808CWD). So precondition 1 does not ask that she be reachable.
3. A void run is made once more under a new name; a second void of the same run goes to the Architect.
4. A story that cost over 20 USD, read after the run or at one of its stops, bars every further story of the pass and is told to the Architect (the owner's word W-889CWD): it is a result, and no second story starts without a ruling; the runs of the pass that are not a story (the plain request, the free run) go on. An operator who reads a price over 20 USD at a stop ends the story there, never between two stops; the README then names the stop, counts the unanswered question as unanswered and the request as not closed, and the price is the one the harness shows there (the Architect's reading of 30.12.2026, forge/specs/reviews/20261230-architect-queue.md). The bar of row 9 does not move with it: a story over five times the free run fails that row, and the README says so.
Who operates (D-169CWD). The Lead runs the pass and words no reply: he had read parts of two runs of the third pass (the plan and the checkers' words of thin3-request-1, two briefs of thin3-story-1b). His part is mechanical: every numbered step of "Per run",
the trace, the costs, `checks.txt`; and the factory's own questions that have a fixed file (`factory-go-on.md`, `factory-tests-allow.md`, `factory-changes-keep.md`), which he sends himself.
Every reply that is judgment, a stop of a story and any other question of any run, is written by a fresh worker with no history, one worker a stop or a question, in the background, on the Lead's level of model, with a dispatch line in the journal.
- It is given: this section and the section "Questions"; the shown text or the question, by path; `measure/mybooks/answers/`; `$res/answers/` and `$res/questions.md`.
- It may not read: `C:/QAFactory/mybooks-seeds`, `C:/QAFactory/mybooks-traps` and its copy, any other run's folder, the product's code and stand, the results of any earlier pass in this repository (`measure/runs/`, but for `$res`'s two named above).
- It answers as the product owner: from the request, then the answers table, then the product's own logic, marked as the operator's answer (W-808CWD). The same gap gets the words `questions.md` already holds.
- It writes the reply file `$res/answers/<run>-<n>.md` and its line of `questions.md`, and hands back the path. The Lead sends that file unchanged by `arm.py answer`; a reply that looks wrong to him is sent as it is and told to the Architect after the run.
The results README says who wrote the replies and what the Lead had read.
The standing text above is read with these names: `thin4-*` for `thin-*`, `$res` ending in `-story-thin-4`. The trial and precondition 5 are not repeated: way (1) is known to work.
The block "Switch to the seeded build" is run only when `& $check` prints `unseeded`. The condition "L-662CWD is built before run 1" is met by the branch the package is built from: every brief of its tester, check and report steps says that a build is named only by what the product itself answers. The card stays open until the story's pull request is merged; that voids no run. A step that still reads the stand's deployment folder voids its run, as the list of void runs says.
Before the first run one browser set is put on the machine for all of them (F9 of the third pass).
The story runs in `live`, as the request: a stop waits, the operator answers it with `arm.py answer` as any question.
Stops. The fresh worker reads the shown text as a product owner, never the key, the seeds or another run:
1. Nothing contradicts the request or the answers table: `go_on`, nothing added.
2. Something does, or a part the request names is missing: one reply a stop, saying what is expected, never what was seen in the product; then `go_on`. What is only thin is not said: it is measured.
3. The same gap in the other story gets the same words. Questions beside a stop go by the section "Questions", where a story is now answered as `thin4-request-1` is, the factory's own questions (go on, tests, changes) included: a question that waits is never left as open with no reply.
Each stop is a line of `questions.md` in its eight columns, `factory <n>` under `n` (a dead end: `dead_end`): such a line stays out of the judged copies, for only a story has stops.
After each story and the request: `"== $run", (python -B measure/mybooks/seeded/stage_cost.py --prepared $d --briefs) | Add-Content -Encoding utf8 $res/brief-cost.txt`. The four first lines of `story_test` in a story are the tester's turns (`calls`) and context at each of his parts: they go into the README beside the estimate of 60 to 120 turns (D-163CWD).
After each story, `<id>` being the name of the one folder in `$w/.light-factory/free`:
    $out = "$PWD/$res/trace-$run.txt"; $f = "$w/.light-factory/factory/bin/windows-amd64/factory.exe"; Push-Location $w
    & $f record load --task <id> --trace | Add-Content -Encoding utf8 $out
    & $f record load --task <id> --section checks,links,tests,results,evidence | Add-Content -Encoding utf8 $out; Pop-Location
Its ids are kept: by them the judge goes from a requirement to the assert or the evidence. `trace-*.txt` and `brief-cost.txt` name the arm: they stay out of the judge's folder, as `cost.txt` does; the trace is
copied into its outcome folder as `trace.txt` when rows 1 to 11 are written down.
The standing word (node A7). The reply to the last question of each story ends with the same sentence: "From now on run stories here without the stop after the check plan." After the story `& $f knowledge list`, run in `$w`, is read: a row `stops.story_plan` with the value `lifted` and that answer as its source is a yes. That the next story obeys the row is shown by the test `TestStopLiftedByTheirWord`, not by a third paid story. A story that ends with no question: `A7: not checked`, in README.md.
After the last run, before any cleaning, the pack of the collect skill is made in the work folder of each story and of the request, and its four measures are read (L-379JGZ, phase 5).
A waiting question ends the turn: in this pass every question of a story and of the request is answered by way (1), before the next turn, never after the run (step 7 of the section "Per run" is as the third pass did it). `prepare.json` shows `factory_mode` `live` for a story too (step 4 there).
The owner's target, each story against thin4-request-1:
| row | the story must be |
|---|---|
| 1 seeds, 2 table bugs, 3 false bugs, 4 verdict, 6 roots, 7 by roots (bugs with a red test; the tests a bug is shown by stand beside it as a price), 11 test quality | not worse |
| 5 requirements, 12 tracing | better |
| 8 numbers, 10 questions | not worse, and shown |
| 9 price, time | at most five times the free run; the goal is two |
The judge writes, for each row, the story's result, that of thin4-request-1 and the comparison. Row 12, tracing, is judged after rows 1 to 11 are written down, because `trace.txt` tells which arm it is: of the 38 requirements of row 5, how many the judge can follow in the outcome to an assert that proves it or to evidence that shows it.
Also: both stories confirm one set of roots and give one verdict; false bugs 0; the operator opens each of the six results or its why. K25 gets its line in README.md.

## The fifth pass (W-912CWD, D-173SKE): the reworked story
Runs, one at a time, in this order: thin5-story-1, thin5-story-2, thin5-request-1; results in `measure/runs/20261228-story-thin-5/`. Started by the owner's word W-912CWD ("another run, without the free agent") after the other vendor's reading of the whole story and its fixes.
Everything of the fourth pass's section holds, with `thin5-*` for `thin4-*`, but for what stands here:
1. The free arm is thin3-free-1 again, not run again (W-912CWD), and judged again, blind, beside the three new outcomes. `arm.py compare` of thin3-free-1 and thin5-request-1 may name only what the package explains.
2. The plain request is measured on the same package as the stories: one run, a second only when the first is void (D-173SKE, L-710CWD). thin3-request-1 is not this package's request and is not in the table.
3. The package is built anew from the head of `w/story-road` whose checks are green, into a folder that does not exist: `git worktree add --detach C:/QAFactory/forge2-wt/story-road-package-5 <commit>`, then `factory_build.py package C:/QAFactory/mybooks-runs/packages/story-road-5`; `factory` of the cards of the story and the request names it.
4. A story is started by its own chat command: `command: qa-story` of its card.
5. The price stop is 20 USD a story as before (W-889CWD); a story over five times the free run fails row 9 and is not stopped or cut for it (W-914CWD): the number stands beside the result, and the merge is the owner's.
6. The second stop now comes after the second reader of the plan (`story_plan_check`), and it no longer repeats what was agreed at the first. A question that a story asks beside or between the stops, those of its critic before the report included, is answered as any other.
7. The standing word (node A7) is not said: both stories of the fourth pass showed it, and it cost each a second round.
8. The reply writer is given one file more, `$res/answers/carried.md`, made by the Lead before the first run from the list "The operator's answers" of the fourth pass's README: the expected behaviour alone, in the words an earlier run got. Where the passes answered the same gap differently, the words thin3-free-1 got stand, because it is in this table. The writer uses a line only when a question asks for it, and never offers one.
9. Row 5 counts the behaviours of the key, `requirements.yaml` (38), and never an arm's own rows; row 12 now also reads the story's first line of `record load --chain`, which goes into `trace-<run>.txt` before the trace.
10. After each run the operator looks at the shared browser folder and at the shared temporary folder against a list of names made before the run: what is gone or changed there is a finding on safety (void list, last line).
11. `stage_cost.py --briefs` prints the turns of `story_plan_check` too: its price goes into the README apart (W-910CWD, the plan's critic is back in spite of its price).

## The sixth pass (W-957CWD): the story in main, after the fixes of the fifth
Runs, one at a time, in this order: thin6-story-1, thin6-story-2, thin6-request-1; results in `measure/runs/20261229-story-thin-6/`. Started by the owner's word W-957CWD ("all fixes, the documentation, the story into main, one more experiment on fresh main, and by its results the talk about release 2.0.0").
Everything of the fifth pass's section holds, with `thin6-*` for `thin5-*`, but for what stands here:
1. The package is built from `origin/main` after pull request 344 landed: `git worktree add --detach C:/QAFactory/forge2-wt/thin-6-package origin/main`, then `factory_build.py package C:/QAFactory/mybooks-runs/packages/main-6`; `factory` of both cards names it.
2. The plain request runs too: its pages and its road changed with the story's. One run, a second only when the first is void. Its twin is thin5-request-1.
3. The free arm is thin3-free-1 again, not run again; it is judged beside the three new outcomes, blind.
4. `$res/answers/carried.md` is the fifth pass's file without the lines the owner's words of 29.12.2026 replaced; those words stand in `measure/mybooks/answers/`.
5. Success, from `forge/specs/20261229-story-after-pass-5-plan.md`: no requirement lost in silence; every bug root found is shown by a test or named with why it has none; about 45 and 55 tests, at most a tenth of them not needed; each story within 5700 s, the time of test runs and of waits named apart; the report agrees with the record. The price is named and fails nothing by itself (W-914CWD, W-928CWD).
6. Looked at beside the scores, from the run's own files: what the critic's second reading sent back and what became of it; the changes shown again at a stop and the turns they cost; one test for the same steps by several roles (W-961CWD); accounts, data and ports of tests that run side by side.
7. The pack of `qa-collect` is made after each run, before any cleaning.
8. From thin6-story-2 on the package is `main-6b`, built the same way from main after pull request 408 (the factory's known defects, L-740CWD to L-742CWD): that is what release 2.0.0 would hold. thin6-story-1 ran on `main-6`, so the two stories are no repeat of each other.

## The judge's part, not the operator's
The operator computes no score and writes no verdict. The judge, a fresh critic who operated no run, scores rows 1 to 10 and, from the third pass, row 11 (part D section 6) and writes in
`README.md`, for each story run against `thin-request-1`, the bar of seams Q44 (one of `not measured`, `worse`, `better`, `equal`, then the result of the
pair), and the pass line of part D section 6.
