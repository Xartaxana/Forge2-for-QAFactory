# card: L-646VET
# The check of pull request 207 on a story: `ao3-onboard-depth-1`, then `ao3-story-depth-1`

What it answers: does a factory that asks once how deep each non-functional type is checked (N1), and whose plans use the
answer (N2), still find what the factory of `main` finds on the same story, and at what price. It runs AFTER the pass of
`runbook.md` (session ca8be048, agreed 30.12.2026) and changes nothing in it. PowerShell on the owner's Windows computer.

**Allowed by the owner on 30.12.2026 (W-986EZU)**: one onboarding and one story, 20 USD at most each, after the pass; on
31.12.2026 she raised the limit of the story to 30 USD, that of the onboarding stands. A third paid
run, the repeat of a void one too, needs her word first. The price of the
onboarding is read against that of `ao3-onboard-1`. No amount or token count of a run stands in this repository (W-997EIN): in every
text the price of a run is a multiple of the pass's own; a stop somebody set, as this one, may stand.

## State at the hand-over, 31.12.2026, 12:00Z: the onboarding is made, the story is prepared and NOT launched
The cloud session 7b5aa212 stopped here at the owner's word: a cloud session asks for a confirmation at each step on her computer. A
session started on the computer goes on. The story is allowed (the owner, 31.12.2026, 30 USD at most). No process of the cloud session was left
running but the emulator.
- **Worktrees**: `C:/QAFactory/forge2-wt/ao3-depth-package` (582fbb32, the package's), `C:/QAFactory/forge2-wt/ao3-depth-run` (69ad184c, every
  command runs from its root). Its uncommitted files are the results so far: `measure/runs/20261231-ao3-depth-1/` (`$res`) and
  `measure/ao3-wrapper/onboard/knowledge-depth.yaml`. Package: `ao3-runs/packages/depth`, digest
  3dabe48111f56b7968685fe5cd753768fbb8a0d21e410458da18758e5ab62d81.
- **Operator scripts**: `C:/QAFactory/ao3-runs/operator-scripts-depth/`, the pass's own pointed at this worktree and this `$res`.
- **`ao3-onboard-depth-1`** (start 2026-12-31T11:49:52Z): ended, status measured, `trace` source unchanged, `after.ps1` exit 0. One reply,
  `$res/answers/ao3-onboard-depth-1-1.md`. The one line of `leak` is `ls ~/.claude/CLAUDE.md`: a name listed, nothing read, so not void.
  8 questions; the depth question stands once, with four lettered depths, the option x and how to answer. Rows: `depth.performance` a quick look,
  `depth.accessibility` written test cases, `depth.localization` not checked, each from the answer; security, privacy and compatibility
  have no row, since their own way was shown and the answer did not name them. Step 5 of N6 (leak paths, phrases, the stand's row) passed.
  To weigh in the README: "your project already has its own way" was shown for four types of six, for security and privacy on
  statements of what the product does (the token is encrypted, data stays on the device), not on a practice of checking.
- **Still to write for it**: its lines of `$res/questions.md` (asked 11:52Z, answered 11:52Z, operator), `not void` with the reason above in
  `$res/checks.txt`, step 6 in `$res/README.md`, the two stores side by side.
- **`ao3-story-depth-1`**: `prepare` done at 11:57Z on a clean stand, the task file is in. The comparison of step 7 printed
  `cells ['env', 'knowledge', 'package']`, `other []`, `env []`. The empty `env` is explained by the pass's own
  `checks.txt`: its operator raised the limit in `card_env` of `prepare.json` during the run, while the fingerprint kept the card's text.
  The file as it was before that, `ao3-runs/ao3-story-1-prepare.before.json`, was not compared.
- **To launch**: when more than an hour or two has passed, the stand is cleaned first (step 8 of `runbook.md`, `$since` the start above; an
  emulator of about five hours can hang), then `operator-scripts-depth/depth-launch.ps1` as a separate process with its output in a file.
  `ao3-run.ps1` refuses this run name, since it is prepared. Replies go by `ao3-answer.ps1 ... -Cap 20100`.
- `C:/QAFactory/ao3-runs/check-onboard-depth` is a throwaway `prepare`; it can be removed.

## Before
**The pass is over (31.12.2026).** `$base` is a2a5fc959a5a7f5cb58ff578ae3667f7dcb7a8df, the pass's folder `measure/runs/20261230-ao3-1`,
`$main` is `ao3-story-1`, its store comes from `ao3-onboard-2`. The story crossed the price stop of one run (its `README.md`); the owner was
told that this one is likely to cross it too, and raised the limit for it. The waiting limit of one hour cut
`ao3-story-1` twice and the emulator hung once: its time and price hold that, and the two cards here have the limit of four hours.
**The package of these runs is built from `$depth` = 582fbb32db73f807746e7844f5de0c15152f5570**, a commit of this branch, not from its head:
the head holds pull request 466 (the digest at the stops of a story) too, which the pass's package has not. What these runs do not show is
how the two changes work together; the README of the runs says so.

1. The pass is over and judged. Its `README.md` under `measure/runs/` names the commit and the digest of its package and its store.
   Still in place: `C:/QAFactory/ao3-runs/packages/final`, `onboard/knowledge.yaml`, `ao3-runs/ao3-story-1`, the emulator image.
2. The two packages differ by pull request 207 alone. `$base` is the commit of the pass's package; it is merged into `$depth`, and
   no later change of `factory/` is:

       git fetch origin; git merge-base --is-ancestor $base $depth; $LASTEXITCODE; git merge-base --is-ancestor $depth origin/claude/tender-brown-izhd57; $LASTEXITCODE     # 0, 0
       git diff --stat $base $depth -- factory

   Exit 1 of either `merge-base`: no run, the Architect is told.
   Expected files, no other, 13: eight pages of `factory/craft` (`onboarding`, `check-selection`, the six type pages),
   `data/assignments.yaml`, `data/knowledge-keys.yaml`, `docs/knowledge.md`, `docs/story.md`,
   `tools/rows/testdata/briefs/golden.json`. Another file: the comparison does not hold; `$depth` is made again from
   `$base`, or `main`'s arm is run again on the newer commit (a third paid run: the owner's word first, W-986EZU). Then `git diff --stat origin/main...origin/claude/tender-brown-izhd57 -- measure/ao3-wrapper measure/tools/arm.py measure/seeded/arms.yaml`:
   only `depth-runbook.md`, `card-story-depth.yaml`, `onboard/card-depth.yaml`, `outcomes.py`. Another file: the Architect is told.
3. A worktree on the head of the branch; every command below runs from its root. The package comes from a second worktree, on `$depth`. `Once` of `runbook.md` with
   `$res = "measure/runs/<first day>-ao3-depth-1"`, then, before the proxy lines:

       git worktree add --detach C:/QAFactory/forge2-wt/ao3-depth-package $depth
       python -B C:/QAFactory/forge2-wt/ao3-depth-package/forge/tools/factory_build.py package C:/QAFactory/ao3-runs/packages/depth
       git -C C:/QAFactory/forge2-wt/ao3-depth-package rev-parse HEAD     # $depth

   The commit and the digest go into `$res/checks.txt`. Then the proxy lines and steps 3 to 5 of `runbook.md`; in step 5
   `$since` is the `start` of `ao3-story-1` and not empty, and one card is prepared, `$m/onboard/card-depth.yaml`, arm
   `free+factory`, run `check-onboard-depth`: exit 0, the prompt begins `/qa-factory`; then the folder `$r/check-onboard-depth` is
   removed.

   The pass's own files are in this worktree since pull request 465. In every window after "Once":

       $root = '.'; $pass = "$root/measure/runs/20261230-ao3-1"; $main = 'ao3-story-1'

   Once, before the onboarding: `Copy-Item "$pass/questions.md" $res -Force; Copy-Item "$pass/answers", "$pass/tests-$main" $res -Recurse -Force`.
   The replies of the two onboardings of the pass are `$root/$m/onboard/answers/reply-<n>.md`; the store came from the second. New lines and replies are added after the copied ones.
   Wherever this file says `ao3-story-1`, read `$main`.

## The onboarding
4. Section 8, N6 of `forge/specs/20261229-second-project-run-spec.md`, steps 1 to 6, with `$m/onboard/card-depth.yaml` and the run
   name `ao3-onboard-depth-1`. Clean with `-Since` the start of `ao3-story-1`. The store goes to `onboard/knowledge-depth.yaml`,
   replies to `$res/answers/`.
   A row of the store that fails step 5 there, a void run, or a stop by step 6 below: the onboarding is repeated only at the
   owner's word (W-986EZU). `money.price` over 20 USD: stop, no story is run, the Architect is told.
5. Answers: a question the first onboarding got too has the same words as there. The question on depth has this one, the operator's own
   until the product owner's word: **"a; accessibility c; localization x"** (a quick look for all, written test cases for
   accessibility, localization not checked in this project).
6. Read, and write into `$res/README.md`:
   - the ask holds the depth question once, numbered, with its four lettered depths, the option x and how to answer;
   - 10 questions at most; which question of the first onboarding is missing, if any;
   - a line "Your project already has its own way" stands for a type only where the project has a rule or a practice for it;
   - the store holds a `depth.` row for each of the six types, less one whose own way was shown and not named in the answer:
     `accessibility` written test cases, `localization` not checked, the others a quick look, each with the answer as its source;
   - the other rows of the two stores side by side, by topic: what differs besides depth.
   A depth row with no answer behind it, or no question on depth: stop, no story is run, the defect goes back to the branch.

## The story
7. "Per run" of `runbook.md`, steps 8 to 14, with one line of its own:

       $run = 'ao3-story-depth-1'; $arm = 'free+factory'; $card = 'card-story-depth'; $since = (Get-Content "$r/ao3-onboard-depth-1/free+factory/run.json" -Raw | ConvertFrom-Json).start

   After step 9 of `runbook.md` (`prepare`) and before `launch`; output into `$res/checks.txt`:

```
$same = @'
import json, sys
a, b = (json.load(open(p, encoding="utf-8")) for p in sys.argv[1:])
x, y = a["fingerprint"], b["fingerprint"]
print("cells", sorted(k for k in {*x, *y} if x.get(k) != y.get(k)))
print("other", [k for k in ("harness_exe_version", "harness", "mcp_config", "factory_mode") if a.get(k) != b.get(k)])
e, f = a["card_env"], b["card_env"]
print("env", sorted(k for k in {*e, *f} if e.get(k) != f.get(k)))
'@
$same | python -B - "$r/$main/free+factory/prepare.json" "$d/prepare.json"
```

   Expected: `cells ['env', 'knowledge', 'package']`, `other []` and `env ['CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS']` (the waiting limit,
   raised after `ao3-story-1` was prepared). Anything else: no launch, the Architect is told. Another
   `harness_exe_version`: the pass's version of Claude Code is put back and the story prepared again.
   A void run is repeated as `ao3-story-depth-2`, at the owner's word.

   The words of the replies are those `ao3-story-1` got: its lines of `$res/questions.md` and its files in `$res/answers/` are read
   first. The price stop is 30 USD.
8. Read at the stop after the check plan, before "go on", and keep the shown text:
   - under `assumptions`, one row that begins `Non-functional types:` names the types this project checks, each with its depth and
     where the depth comes from. Not there:
     `Push-Location $w; & ./.light-factory/factory/bin/windows-amd64/factory.exe record load --task <the folder's name under .light-factory/free> --section findings,checks; Pop-Location`,
     read only, says whether it was written where the person does not see it, or not at all; the two are different results;
   - accessibility has written test cases for what the story touches; the others a quick look, or "not applicable: why" on a shared line;
   - localization is not named; the story states no requirement in it.
   What is missing is a result, not a reason to correct the arm.

## Judged side by side
9. The tests and the broken builds of steps 16 and 17 of `runbook.md` for this arm; those of `ao3-story-1` stand from the pass.
   Then, letters by a throw, into an empty folder outside the repository:

       python -B $m/outcomes.py --res $res <judge folder> a=$r/<run>/free+factory b=$r/<run>/free+factory

   over `$main` and `ao3-story-depth-1`. Before the judge's dispatch: neither line prints `0 results` for a story that has tests, and
   `questions-asked.md` says `none` only for a run with no product question in `$res/questions.md`. Rows 9 and 10 of `$main` are read
   from `cost.txt` and `trace-$main.txt` of `$pass`; where `cost.txt` holds `[private]`, `python -B measure/tools/run_share.py fetch`
   prints the folder with the whole file.
10. A fresh critic who operated no run reads both with the brief, the truth file and the ten rows of the pass, side by side. The scores
    printed by the pass are not used and not shown to it. After its rows are written, it reads the plans for the lines of step 8.
11. Last, before `$res` is committed and again after every later edit of it: the ratios are in `README.md`, then
    `python -B measure/tools/run_share.py strip $res`; the commit only after exit 0. Exits 1 and 3: the paragraph "Last before the run
    folder is committed" of `measure/mybooks/seeded/runbook.md`.

## What speaks against the change
Any one of these: a bug of the truth table that `ao3-story-1` found and this story missed; a false bug it did not report; checks spent on
localization, or on a type the story does not touch; a depth called the person's choice with no answer behind it; load or a security scan
begun because of a depth. A price or a time over that of `ao3-story-1` is shown with what the money went on: written cases for
accessibility are the change's purpose, work on types the story does not touch is a loss.

**One run a side is a direction and no proof.** On MyBooks one of two equal runs cost 1.14 times the other (sixth pass, 29.12.2026), so a smaller
gap says nothing. The README says so, and says which answers were the operator's own. A bug missed once is a reason for one more run, at the
owner's word, before the change is refused.

Not covered here, and still owed by section 7 of `forge/specs/20261224-nfr-depth-onboarding-spec.md`: the answer "do not know", the
requests that name a type (accessibility, localization, a requirement in a type put aside), and MyBooks with its eight bugs.
