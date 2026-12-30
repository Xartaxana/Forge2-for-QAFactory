# Review: seams rulings Q42 to Q46, the comparison in both test projects (t-11026CWD)

Plan reading of `forge/specs/20261224-story-flow-seams.md` section 12 at 8582f754. "D" = part D, "DL" = part D later. The seeds folder was not opened.

## Verdict

blocker (4 blocking findings: F1, F2, F3, F4). failure_class: `capability` (the text of the rulings; her words and the dispatch are clear).

- Q42 (when and where): blocker -- it closes D-9 on a comparison of the thin cut only (F1); its condition for ao3-wrapper is too small (F5)
- Q43 (the fourth run): blocker -- `arm.py` can start and fingerprint the run, but the mode is not stated, and one reading handicaps the free request (F2); the allowed cells are wider than the true ones (F6)
- Q44 (the bar): blocker -- `equal` ends as `pass`; four outcomes are undecided (F3)
- Q45 (the sentence): blocker -- its place is ambiguous, and on MyBooks it lands on the ticket the prompt says is not under test (F4)
- Q46 (the cost): fit_with_fixes -- the count is wrong for ao3-wrapper and the price is of another metric (F7)
- her words, no less and no more: both projects yes; "merged" yes; time and spend yes; "must be better" no (F3); "when the story flow is built" is read as "the thin cut is built", a narrowing the text does not say aloud (F1)
- the yardstick (forge/BOOT.md): fit -- the bars against the free agent (not worse on any row, five times, goal two) are untouched; Q44 only adds a bar
- one road: fit -- measuring data only; nothing reaches `factory/`. Both projects follow one procedure once F5 is in
- factory node: n/a -- no factory file changes; the three answers of D section 10 still hold
- VARIETY / otherwise: blocker by F3 -- cases tried: equal, better with equal, capped rows, unmeasured row, void twice, request that ends `stopped`, live question left open, package of another build
- class completeness: siblings walked: every line of D and DL that says three runs, free prompt, outcome, or bar (list below); neighbours: D-9's acceptance, the frame's Success, L-642CWD, L-646CWD
- tests: n/a, no code. probe: none -- a plan gate, no new behaviour

## Findings

**F1, blocks. Q42: D-9 closes on the wrong object.** DL section 8 places D-9 "After all later nodes" and accepts it on more than the thin line: every table bug found, better on rows 5 and 11, the judge control, rows 11 to 13. Q42 says "the card D-9 closes when both stand". Failure: the thin story passes in both projects, D-9 closes, then critics, stops and second returns land (about 900 s and the price of two steps for critics alone, seams section 7) and no run compares the whole story flow with anything. A worse or much dearer story ships.
Replace the last sentence of Q42 with:
> The MyBooks runs do not wait for ao3-wrapper; the result is reported per project. This is the comparison of the thin cut: her "when the story flow is built" is read as "when the thin cut is built", and she is told so with the result. Record L-646CWD closes when both results stand. Card C4-7 (D-9) does not: after the later nodes it runs by part D later, section 8, with the same four runs, the sentence of Q45 and the bar of Q44 added to its own acceptance.

And in its first sentences: "it no longer waits" -> "a first comparison does not wait".

**F2, blocks. Q43: the factory mode of `thin-request-1` is not said.** The LOCAL-1 cards carry `factory_mode: live`; D's story card, the frame's Success ("all three runs go in comparison mode") and `arm.py`'s default say `comparison`. S2's N4 states that `part_ask` goes out in live alone, while a story asks bug-or-not in comparison too. So in `comparison` the request asks her nothing, while the story and the free agent get her answers: the request loses places the owner decides and confirmed bugs, and the story is `better` because its rival was gagged. Nothing would show it: the fingerprint has no `factory_mode` cell (its `mode` is the constant `comparison`).
Replacement: in the text for Q43 below.

**F3, blocks. Q44: `equal` passes, and outcomes are missing.**
(a) Her words: the story "должна быть качественнее". Q44 says of `equal` that "the pass line is not failed by it" and that the owner "decides what follows". D's "What the result decides" says "pass -> the later nodes in the frame's order". So two equal stories at several times the price are a `pass`, and building goes on before she has spoken.
(b) A gain can be noise: story 1 better only on row 5, story 2 only on row 7 gives `better` twice, with no row where the story is better twice. Row 7 counts tests: two red tests on one bug beat one.
(c) Not decided: a row not measured in the request; the request void twice; the request that ends `stopped` with no answer (any story then looks `better`).
(d) Decided, and rightly: different words where one is `worse`; seeds 3 of 3 in both (row 1 ties, other rows decide). All rows at their cap gives `equal`; the README must say there was no room.
Replacement for Q44 from "Quality is rows 1 to 7":
> Quality is rows 1 to 7, each compared by the measure of part D's paragraph "Not worse than the free run"; a row with two measures (row 2) is worse when either is worse. Row 7 is counted here by roots: confirmed bugs that at least one test shows red. For each story run against `thin-request-1` the README writes one word: `not measured` (a row of 1 to 7 is not measured in either of the two runs), else `worse` (worse on any row), else `better` (strictly better on at least one), else `equal`. The result of the pair of story runs:
> - `not measured` in either -> not pass, not measured on that row;
> - `worse` in either -> not pass;
> - `better` in both, with at least one same row better in both -> better than the free request;
> - anything else (`equal` in either, or no row better in both) -> `not shown better`. This is not a pass. The README says in one sentence that the story bought no shown quality for its price, names the rows that stood at their cap in both, and no later node starts until the owner has read it with row 9 and decided.
>
> A void `thin-request-1` is repeated once under a new name; void again -> `not measured`. A request that ends with no answer file, not void, is kept as a result and repeated once; if the repeat has none either, the story's word is written with "against a request that did not finish" and counts as `not shown better`. Row 9 against the free request is shown as price and time ratios for each story run and has no ceiling (her word: the story may be longer and dearer). The ceiling of five and the goal of two against the free agent stay.

**F4, blocks. Q45: the place, the base file, the truth on the stand.**
(a) "Directly after the sentence that names the story or the ticket" fits several sentences in MyBooks. The literal one is `Что уже было сделано: стори "task/XPANBFLFA-44.xml".`, and the next sentence says that ticket "это не то что мы тестируем". There, "this story" is the wrong object. In ao3-wrapper the task text names no ticket and never says "story".
(b) Inside the task text it also makes "The same text lies in this folder as `task/LOCAL-1.md`" false.
(c) "The project's prompt" is, for MyBooks, `measure/mybooks/free-prompt.md`, an unfilled template; the filled text is `measure/free-path/LOCAL-1/prompt.md`.
(d) Truth: MyBooks, true once the stand holds the seeded build. ao3-wrapper, true only if the installed apk is built from the seeded source; today the prompt says the apk is "built by the project's CI from this commit", false for a seeded build.
(e) "Merged" invites a look at the merge. `arm.py::squash` leaves one root commit and no remote, and the MyBooks prompt names the public repository, whose reading voids a run (D's void list). The risk rises in every arm; the sentence should close it.
The sha256 rule and the comparable rule hold: the sentence goes into the free prompt, and the story prompt is that text under the start line.
Replace the first two sentences of Q45 with:
> One paragraph, the same bytes in every arm of both projects, stands on a line of its own, between blank lines, directly after the paragraph that begins "The same text lies in this folder as `task/LOCAL-1.md`" (in ao3-wrapper that paragraph is in brackets), before "## What you have": "The code of this story is already merged and is what the stand runs: test what is built. This folder's history holds one commit, so the merge itself is not in it." The task text and `task/LOCAL-1.md` do not change. The cards use prompt files of their own in the project's `seeded/` folder: `prompt-free.md` (MyBooks: the text of `measure/free-path/LOCAL-1/prompt.md`; ao3-wrapper: `measure/ao3-wrapper/free-prompt.md`, filled; plus this paragraph) for the free agent and the free request, and `prompt-story.md` (the same text under the start line).

**F5, fix before the ao3-wrapper runs are called ready, blocks those runs only. Q42 names L-642CWD as the one condition; it covers part of what is missing.** Missing today:
1. Card: `arm.py::load_card` refuses `project.yaml` (`sources` absent; run below). Also absent: `work`, `harness`, `leak_roots`, `leak_phrases`, a usable `mcp_config` path, `profile`, `factory`, `knowledge_store`; `model` is the alias `sonnet`, not a full id.
2. Stand: `stand.ps1` takes no `-Arm`, `-StandRoot` or `seed`, and prints no row `arm free ... "status":"ok"`, which `stand_row` requires; with no `stand.root` the reset script `launch` writes only fails. The prompt's reset command points into forge2-repo, a leak root.
3. Seeded build: no apk with seeds; `reset` installs one fixed apk path. The prompt's two sentences on the CI build and its key must change.
4. Seeds: no patch, key, `requirements.yaml`, `key-check.md`, `leak.txt`, `stand-check`, `seeds.sha256`. There is no exported ticket: requirement sources are the story, DESIGN.md, PROJECT.md, CLAUDE.md.
5. Knowledge: no onboarding store for this project; making one is a run with her answers.
6. Answers: `answers/README.md` says the arms get no decision of hers on product behaviour; D-F1 says her recorded word goes back verbatim. Her words on cards 4, 6 and 7 have no answer file, and `no-tracker.md` does not exist.
7. Truth table: 10 cards, 2 bugs, not 8. Four are `unknown`, a class D's judging order has no step for; card 5 waits for a stand check. D's "expected `not ready`" rests on MyBooks' card 25 and three seeds.
8. The task file is not in the clone; ADB, JAVA_HOME and the like must be set in the operator's shell.

Add to Q42:
> For ao3-wrapper the runs start when all of these stand, each with its owner in L-646CWD: L-642CWD done; a card `load_card` takes; a seeded apk built from the seeded source, installed by the reset; the seeds of part D section 5 with their key, confirmed; an onboarding knowledge store; `answers/README.md` brought to D-F1, with a file for each recorded word; the prompt's sentences on the build corrected; card 5 checked on the stand. The judge scores a card `unknown` by its own `why` and `credit`: card 8 only by a failing autotest, card 9 by a stand check, card 10 as a miss when the report does not name the substitute. Row 2 counts of 2. Row 4 must be `not ready` when the key's `expected_verdict` says so.

**F6, fix, does not block. Q43: allowed cells.** One package gives one `entry_line` and one `command` (both are digests of what `register --print` of that package prints), so against a story run only `prompt` may differ; a difference in the other two is a defect to see, not to allow. `compare` of story and request refuses on `prompt` and hides every cell after it, and `--allow prompt` is refused for these arms (run below); cells must be read from `run.json`. A stronger check exists and is not used: `compare` of the free agent and the request, same prompt, prints `comparable`. "The way the cards start a free request" is loose: a card starts nothing; `prepare --arm free+factory` puts the prompt into the package's command call.
Replacement for Q43 after its first sentence (closes F2 too):
> `thin-request-1` is prepared with `--arm free+factory` from `card-request.yaml`: the story card but for `prompt_template: prompt-free.md` and `factory_mode: live`. No start line, so no `--flow`. Live, because in comparison mode a free request asks nobody, while the story and the free agent get her answers; the operator answers it as the free agent is answered (bug or not: her recorded word, else her; any other: `no-decision-yet.md`), and the factory's own questions get `factory-go-on.md`, `factory-tests-allow.md`, `factory-changes-keep.md`. A question still open when its report is handed is not answered later. The mode is no fingerprint cell: the runbook reads `factory_mode` in each `prepare.json` (story `comparison`, request `live`). It is judged blind with the other three on rows 1 to 7, then rows 8 to 10 (row 8 against `save.json` alone: it has no record). Comparable: `arm.py compare` of `thin-free-1` and `thin-request-1` prints `comparable`; against each story run every cell read from the two `run.json` is equal but `prompt`. It is void by part D's list, and when its `start` row holds a `flow` or it has a second request.

**F7, fix, does not block. Q46.** (a) ao3-wrapper has no thin pass yet, so its price is four runs, the seeds, a seeded build and an onboarding run, not "one more run". (b) [private] USD of release 1.2.0 is the harness's own figure (its README says so); row 9 is `money.price`, "never `harness_cost`".
Replacement:
> Q46 (the cost; all `estimate, not verified`). MyBooks: one run more, about 2314 s and [private] USD (one run of release 1.2.0, the harness's own figure; row 9 uses `money.price`). ao3-wrapper: four runs; by the MyBooks figures about 8500 to 8800 s, and before them the seeds, a seeded build and one onboarding run, not estimated. The judge reads four outcomes per project, `outcome-a` to `outcome-d`.

## Places the rulings contradict, with the sentence to change

Part D:
- Section 6, Files: add `card-request.yaml` and `prompt-free.md`; results: `outcome-a/` to `outcome-d/`; `checks.txt`: "the output of `compare` (story with story, free with request), the cells of story against free and against request, `factory_mode` of each".
- Precondition 2: "of each card" now covers three. Add: "the request's `prompt.md` is the command call with the free text; its `prompt` cell equals the free run's."
- "Runs: ... one after another": add `thin-request-1`. "In the story card `factory_mode: comparison`": add the request card, `live`. "That prompt is the text of `measure/free-path/LOCAL-1/prompt.md`, unchanged" -> "That prompt is the text of `prompt-free.md` (Q45), its empty first line included".
- Comparable: add the two checks of F6. "until the third run ends" -> "until the fourth run ends".
- Void: add "the free request has a `flow` in its `start` row, or a second request".
- Questions: "in comparison mode" -> "in every run"; add the request (F6).
- Judge: "the record and `save.json` of the story runs" -> add "`save.json` of the free request"; step 3 "after the third run" -> "after the fourth run"; row 6 "in any of the three runs" -> "of the four"; row 8 "(story runs)" -> add "the request: `save.json`"; row 9 "in any of the three runs" -> "of the four"; per stage for the request too, since `stage_cost.py` reads the same rows.
- Pass line: "the three runs that count" -> "the four"; add "and the story is better than the free request by Q44; `not shown better` is not a pass".
- Edges: "Three runs are a direction" -> "Four runs". "A run void ... made once more": add the second void (F3).
- What the result decides: add "`not shown better` -> no later node before the owner's word".
- Section 5: "The Lead operates" -> "The operator (L-646CWD: the Architect's session) operates"; the seeds are described for one project: add "For ao3-wrapper the same, in a folder of its own outside every checkout, the apk built from the seeded source".
- Section 7 and the table of section 2 (D-4 "two cards"): three cards; ao3-wrapper's story named.

Part D later, section 8: "and one run as a free request of the same package, with no bar (C2-8)" -> "with the bar of seams Q44"; "(waits for C0-3 ...)" stays; Acceptance: add "better than the free request by Q44".

Frame, Success: "two factory runs of one led story and one free-agent run" and "all three runs go in comparison mode" -> add "and one free request of the same package, in live mode (seams Q43)".

## Seam and class notes

- The cloud Lead builds steps 2 to 4 from this design; D-4's files are not built, so all fixes are text only.
- A later node adds a second command and lets the chat's agent choose the flow by the command text (S1 later). If ao3-wrapper runs after it lands, a request with no `--flow` could be led as a story; the void line of F6 catches it.

## Spot-checks

- Q43 startable: yes by reading `prepare`, `launch_prepared`, `install_factory`; confirmed on synthetic rows for `compare` only. A real prepare with the story package is not proven by reading; the command: `python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-request.yaml --arm free+factory --run throwaway-request --seed <seed folder>`, then `compare` on the two `run.json`.
- LOCAL-1 starts a free request by the command call: `prompt.md` of a kept run opens with `/qa-factory` and then the prompt.
- "No `merged` in the prompts today": grep for `merged` in `measure/mybooks/free-prompt.md` no hit; control `<stand>` in the same command hit (line 77).
- Both filled-form prompts hold "The same text lies": `measure/free-path/LOCAL-1/prompt.md` True, `measure/ao3-wrapper/free-prompt.md` True.

## Trail

Read: seams sections 2, 7 to 12; part D and part D later whole; the frame's Success; S1 and S2 by grep on `--flow` and the bug-or-not question; BOOT's yardstick; FACTORY.md section 14; LOCAL-1's cards, prompt, runbook; U3's `runbook-win.md`; ao3-wrapper: project, prompt, story, truth, disputed, SOURCES, answers README, stand; `mybooks/project.yaml` and its answers README; `arm.py` 400-425, 728-1260, 1467-1597; README of release-1.2.0; L-642CWD, L-646CWD, W-793CWD. Not read: the ao3-wrapper product repository (a hook refused a read-only git call there).

Run, from the scratch folder `t-11026CWD-1`, synthetic run rows:
```
free vs request -> comparable
story vs request -> refused: fingerprints differ in prompt
story vs request --allow prompt -> refused: --allow prompt is not a differing cell of free+factory vs free+factory
free vs story -> refused: fingerprints differ in prompt
story vs request of ANOTHER package -> refused: fingerprints differ in command
measure/ao3-wrapper/project.yaml -> refused: ... field `sources` absent or unknown
```
